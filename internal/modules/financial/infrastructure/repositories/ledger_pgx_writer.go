package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	domain "maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// ledger_pgx_writer.go — Phase B (Bundle 5a-1), ADDITIVE foundation for the
// GORM-exit: pgx write primitives for LedgerRepository, alongside (not
// replacing) the GORM PostEntry/PostEntries methods in ledger_repository.go.
// Nothing in this file is wired to a live caller yet.

// PostEntryOnTx inserts one ledger entry on a pgx transaction — the pgx write
// path for the GORM-exit. It writes EXACTLY the columns the GORM model
// (db.Create, invoked via LedgerRepository.PostEntry) writes, so a
// pgx-created row is byte-identical to a GORM-created one (proven by the
// column-by-column parity test in internal/shared/integration_tests/sqlc_pilot).
//
// A unique-violation on uq_ledger_entries_tenant_source_idempotent — a
// charge/allocation for this exact source already posted, by a concurrent
// caller or a redelivered event — maps to domain.ErrDuplicateSourcePosting,
// parity with PostEntry's GORM error handling (ledger_repository.go:45).
func (r *LedgerRepository) PostEntryOnTx(ctx context.Context, tx pgx.Tx, e *domain.LedgerEntry) error {
	params, err := ledgerEntryToCreateParams(e)
	if err != nil {
		return err
	}
	if err := financialsqlc.NewQuerier(tx).CreateLedgerEntry(ctx, params); err != nil {
		if isPgUniqueViolation(err, uqLedgerEntriesSourceIdempotent) {
			return domain.ErrDuplicateSourcePosting
		}
		return fmt.Errorf("post ledger entry (pgx): %w", err)
	}
	return nil
}

// PostEntriesOnTx inserts every entry in the batch on tx — atomicity comes
// from the caller's transaction (a database.RunInTenantTx closure), matching
// PostEntries' GORM behaviour of running the whole batch inside one
// transaction (ledger_repository.go:55).
//
// Two distinct unique-violation outcomes, both DB-level idempotency guards:
//
//   - uq_ledger_entries_transaction_leg (transaction_id, leg_index): this
//     exact leg of this exact transaction was already projected — an
//     idempotent no-op (skip this entry, continue the batch), matching
//     LedgerProjector.insertEntries' isUniqueConstraintViolation skip
//     (infrastructure/events/ledger_projector.go) — the production
//     double-entry posting path this batch primitive backs.
//   - uq_ledger_entries_tenant_source_idempotent (tenant_id, source_type,
//     source_id): a charge/allocation for this exact source was already
//     posted — the whole batch is rejected as domain.ErrDuplicateSourcePosting,
//     parity with PostEntries' GORM error handling.
//
// Each insert runs inside its own pgx pseudo-nested transaction (tx.Begin on
// an already-open pgx.Tx — implemented by pgx as a SAVEPOINT under the hood).
// Without it, a unique-violation on entry N would abort the WHOLE outer
// Postgres transaction (SQLSTATE 25P02 on every statement after), making the
// leg-skip impossible within the caller's single tx; ROLLBACK TO SAVEPOINT
// (via spTx.Rollback) undoes only that one failed INSERT and leaves tx usable
// for the remaining entries.
func (r *LedgerRepository) PostEntriesOnTx(ctx context.Context, tx pgx.Tx, entries []*domain.LedgerEntry) error {
	for _, entry := range entries {
		params, err := ledgerEntryToCreateParams(entry)
		if err != nil {
			return err
		}

		spTx, err := tx.Begin(ctx)
		if err != nil {
			return fmt.Errorf("post ledger entry in batch (pgx): open savepoint: %w", err)
		}
		if createErr := financialsqlc.NewQuerier(spTx).CreateLedgerEntry(ctx, params); createErr != nil {
			_ = spTx.Rollback(ctx) // rollback to savepoint only — tx itself stays usable
			if isPgUniqueViolation(createErr, uqLedgerEntriesTransactionLeg) {
				continue
			}
			if isPgUniqueViolation(createErr, uqLedgerEntriesSourceIdempotent) {
				return domain.ErrDuplicateSourcePosting
			}
			return fmt.Errorf("post ledger entry in batch (pgx): %w", createErr)
		}
		if err := spTx.Commit(ctx); err != nil {
			return fmt.Errorf("post ledger entry in batch (pgx): release savepoint: %w", err)
		}
	}
	return nil
}

// PostEntriesCtx is the ctx-only sibling of PostEntriesOnTx: it wraps the batch
// insert in database.InTenantTx so a driver-free caller (LedgerAdjustmentService.
// Reverse) can post the mirror entries inside its unit-of-work (when the ctx
// already carries a pgx tx) without ever naming pgx.Tx. All entries in a batch
// share one tenant, so the tenant scope is taken from the first entry; an empty
// batch is a no-op.
func (r *LedgerRepository) PostEntriesCtx(ctx context.Context, entries []*domain.LedgerEntry) error {
	if len(entries) == 0 {
		return nil
	}
	tenantID := entries[0].TenantID
	return database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.PostEntriesOnTx(ctx, tx, entries)
		})
}

// LedgerEntriesExistForTransactionOnTx reports whether this transaction already
// has at least one projected ledger leg. The projector uses it to short-circuit
// a re-projection (async redelivery of a transaction already projected inline,
// or vice-versa) BEFORE recomputing and re-applying account balances: the
// per-leg unique index dedups the leg rows, but not the balance deltas, so
// without this guard a resolving category (owner_period_payout) would move the
// owner/agency balances a second time.
func (r *LedgerRepository) LedgerEntriesExistForTransactionOnTx(ctx context.Context, tx pgx.Tx, transactionID, tenantID sharedDomain.ID) (bool, error) {
	exists, err := financialsqlc.NewQuerier(tx).LedgerEntriesExistForTransaction(ctx, financialdb.LedgerEntriesExistForTransactionParams{
		TransactionID: idToPgUUID(transactionID),
		TenantID:      idToPgUUID(tenantID),
	})
	if err != nil {
		return false, fmt.Errorf("check ledger entries exist for transaction (pgx): %w", err)
	}
	return exists, nil
}

// CountProjectionLegsByTenantOnTx counts projector-owned ledger legs
// (transaction_id IS NOT NULL) for a tenant on the caller's pgx tx — the pgx
// twin of LedgerRebuildService's GORM COUNT before it deletes them. Legacy rows
// written before the projector existed (transaction_id IS NULL) are excluded.
func (r *LedgerRepository) CountProjectionLegsByTenantOnTx(ctx context.Context, tx pgx.Tx, tenantID sharedDomain.ID) (int64, error) {
	n, err := financialsqlc.NewQuerier(tx).CountProjectionLegsByTenant(ctx, idToPgUUID(tenantID))
	if err != nil {
		return 0, fmt.Errorf("count projection legs by tenant (pgx): %w", err)
	}
	return n, nil
}

// DeleteProjectionLegsByTenantOnTx deletes projector-owned ledger legs
// (transaction_id IS NOT NULL) for a tenant on the caller's pgx tx and returns
// the rows affected — the pgx twin of LedgerRebuildService's GORM DELETE.
func (r *LedgerRepository) DeleteProjectionLegsByTenantOnTx(ctx context.Context, tx pgx.Tx, tenantID sharedDomain.ID) (int64, error) {
	n, err := financialsqlc.NewQuerier(tx).DeleteProjectionLegsByTenant(ctx, idToPgUUID(tenantID))
	if err != nil {
		return 0, fmt.Errorf("delete projection legs by tenant (pgx): %w", err)
	}
	return n, nil
}

// CountLegsByTransactionOnTx counts ledger legs for a single transaction on the
// caller's pgx tx — the pgx twin of LedgerRebuildService's per-transaction
// before/after COUNT tally.
func (r *LedgerRepository) CountLegsByTransactionOnTx(ctx context.Context, tx pgx.Tx, transactionID, tenantID sharedDomain.ID) (int64, error) {
	n, err := financialsqlc.NewQuerier(tx).CountLedgerEntriesByTransaction(ctx, financialdb.CountLedgerEntriesByTransactionParams{
		TransactionID: idToPgUUID(transactionID),
		TenantID:      idToPgUUID(tenantID),
	})
	if err != nil {
		return 0, fmt.Errorf("count ledger legs by transaction (pgx): %w", err)
	}
	return n, nil
}

// CountProjectionLegsByTenant is the ctx-only sibling of
// CountProjectionLegsByTenantOnTx: it enlists in the pgx transaction carried by
// ctx (database.InTenantTx → the ambient WithinTenantTx unit-of-work), so the
// application layer need not hold a pgx.Tx.
func (r *LedgerRepository) CountProjectionLegsByTenant(ctx context.Context, tenantID sharedDomain.ID) (int64, error) {
	var n int64
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var e error
			n, e = r.CountProjectionLegsByTenantOnTx(ctx, tx, tenantID)
			return e
		})
	return n, err
}

// DeleteProjectionLegsByTenant is the ctx-only sibling of
// DeleteProjectionLegsByTenantOnTx (enlists in the ctx tx).
func (r *LedgerRepository) DeleteProjectionLegsByTenant(ctx context.Context, tenantID sharedDomain.ID) (int64, error) {
	var n int64
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var e error
			n, e = r.DeleteProjectionLegsByTenantOnTx(ctx, tx, tenantID)
			return e
		})
	return n, err
}

// CountLegsByTransaction is the ctx-only sibling of CountLegsByTransactionOnTx
// (enlists in the ctx tx).
func (r *LedgerRepository) CountLegsByTransaction(ctx context.Context, transactionID, tenantID sharedDomain.ID) (int64, error) {
	var n int64
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var e error
			n, e = r.CountLegsByTransactionOnTx(ctx, tx, transactionID, tenantID)
			return e
		})
	return n, err
}

// RecomputeOwnerBalanceFromLedgerOnTx recomputes an owner account's balance as
// the unconditional ledger-derived sum of every leg posted against it
// (financial.ledger_entries WHERE account_type='owner' AND account_id=$1 AND
// tenant_id=$2), on the caller's already-open pgx tx. This is the
// authoritative projection financial.owner_accounts.balance must match —
// see applyRentCollectionSplit (ledger_service_rent.go), which recomputes and
// persists this value AFTER inserting the owner leg (via PostEntriesOnTx) so
// the sum includes the leg just written, rather than relying on fragile
// incremental ownerAccount.Balance.Add() arithmetic that silently dropped
// prior rent_income legs whenever the owner-account row was re-read through a
// fresh RunInTenantTx transaction that could not see this tx's own
// not-yet-committed prior writes.
func (r *LedgerRepository) RecomputeOwnerBalanceFromLedgerOnTx(ctx context.Context, tx pgx.Tx, ownerAccountID, tenantID sharedDomain.ID) (sharedDomain.Money, error) {
	row, err := financialsqlc.NewQuerier(tx).SumOwnerLedgerBalance(ctx, financialdb.SumOwnerLedgerBalanceParams{
		TenantID:  idToPgUUID(tenantID),
		AccountID: idToPgUUID(ownerAccountID),
	})
	if err != nil {
		return sharedDomain.Money{}, fmt.Errorf("recompute owner balance from ledger (pgx): %w", err)
	}
	return sharedDomain.NewMoneyFromMinorUnits(row.Total, row.Currency), nil
}

// RecomputeOwnerBalanceFromLedger is the ctx-only sibling of
// RecomputeOwnerBalanceFromLedgerOnTx: it enlists in the pgx transaction
// carried by ctx (database.InTenantTx → the ambient WithinTenantTx
// unit-of-work, via a SAVEPOINT on the SAME underlying tx/connection) so it
// sees writes the ambient transaction has already made but not yet committed
// — notably the owner leg(s) PostEntriesCtx just inserted earlier in the same
// closure. With no ambient tx it opens its own tenant-scoped tx.
func (r *LedgerRepository) RecomputeOwnerBalanceFromLedger(ctx context.Context, ownerAccountID, tenantID sharedDomain.ID) (sharedDomain.Money, error) {
	var result sharedDomain.Money
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var e error
			result, e = r.RecomputeOwnerBalanceFromLedgerOnTx(ctx, tx, ownerAccountID, tenantID)
			return e
		})
	if err != nil {
		return sharedDomain.Money{}, err
	}
	return result, nil
}

// uqLedgerEntriesTransactionLeg is the projector-idempotency partial unique
// index on financial.ledger_entries(transaction_id, leg_index) — see migration
// 20260519000002. A violation means this exact leg of this exact transaction
// was already projected (event redelivery); PostEntriesOnTx treats it as a
// no-op, matching LedgerProjector.insertEntries.
const uqLedgerEntriesTransactionLeg = "uq_ledger_entries_transaction_leg"

// ledgerEntryToCreateParams maps a domain.LedgerEntry onto the generated
// INSERT params, mirroring GORM's column set exactly (see the query in
// queries/ledger_entry.sql).
func ledgerEntryToCreateParams(e *domain.LedgerEntry) (financialdb.CreateLedgerEntryParams, error) {
	return financialdb.CreateLedgerEntryParams{
		ID:        idToPgUUID(e.ID),
		TenantID:  idToPgUUID(e.TenantID),
		CreatedAt: pgTimestamptzFromTime(e.CreatedAt),
		UpdatedAt: pgTimestamptzFromTime(e.UpdatedAt),
		CreatedBy: idToPgUUID(e.CreatedBy),
		UpdatedBy: idToPgUUID(e.UpdatedBy),

		AccountID:    idToPgUUID(e.AccountID),
		AccountType:  string(e.AccountType),
		AgencyBucket: agencyBucketPtrToPgText(e.AgencyBucket),
		OwnerBucket:  ownerBucketPtrToPgText(e.OwnerBucket),
		EntryType:    string(e.EntryType),
		Category:     pgText(e.Category),
		Description:  e.Description,
		Amount:       e.Amount,
		Balance:      e.Balance,

		CounterpartyAccountID:   optionalPgUUID(e.CounterpartyAccountID),
		CounterpartyAccountType: accountTypePtrToPgText(e.CounterpartyAccountType),

		SourceType: pgText(e.SourceType),
		SourceID:   optionalPgUUID(e.SourceID),

		TransactionID: idToPgUUID(e.TransactionID),
		PropertyID:    optionalPgUUID(e.PropertyID),

		OccurredAt: pgTimestamptzFromTime(e.OccurredAt),
		PostedAt:   pgTimestamptzFromTime(e.PostedAt),
		PostedBy:   idToPgUUID(e.PostedBy),

		Notes:        pgText(e.Notes),
		EngagementID: optionalPgUUID(e.EngagementID),
		LegIndex:     pgInt2FromPtr(e.LegIndex),
		Metadata:     jsonRawMessageFromBytes(e.Metadata),
	}, nil
}

// ownerBucketPtrToPgText maps a nullable *domain.OwnerBucket to pgtype.Text (nil is SQL NULL).
func ownerBucketPtrToPgText(b *domain.OwnerBucket) pgtype.Text {
	if b == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: string(*b), Valid: true}
}

// agencyBucketPtrToPgText maps a nullable *domain.AgencyBucket to pgtype.Text
// (nil ⇒ SQL NULL), the write-side twin of pgTextToAgencyBucketPtr in
// ledger_sqlc_reader.go. Set only on agency legs.
func agencyBucketPtrToPgText(b *domain.AgencyBucket) pgtype.Text {
	if b == nil {
		return pgtype.Text{}
	}
	return pgText(string(*b))
}

// accountTypePtrToPgText maps a nullable *domain.AccountType to pgtype.Text
// (nil ⇒ SQL NULL), the write-side twin of ledgerEntryRowToDomain's read from
// row.CounterpartyAccountType.
func accountTypePtrToPgText(t *domain.AccountType) pgtype.Text {
	if t == nil {
		return pgtype.Text{}
	}
	return pgText(string(*t))
}

// pgInt2FromPtr maps a nullable *int16 (LedgerEntry.LegIndex) to a
// pgtype.Int2 (nil ⇒ SQL NULL), the write-side twin of pgInt2ToInt16Ptr in
// ledger_sqlc_reader.go.
func pgInt2FromPtr(i *int16) pgtype.Int2 {
	if i == nil {
		return pgtype.Int2{}
	}
	return pgtype.Int2{Int16: *i, Valid: true}
}
