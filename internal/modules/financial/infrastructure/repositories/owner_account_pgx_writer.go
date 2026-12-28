package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// owner_account_pgx_writer.go — Bundle 5a-2 (ADDITIVE — no caller flipped yet):
// the pgx `*OnTx` write primitives for OwnerAccountRepository, added ALONGSIDE
// the existing GORM Create/Update in owner_account_repository.go (untouched).
// Nothing in this bundle switches a caller to use these methods; they exist so
// the LedgerProjector's account-write path (fetchAccountBalance /
// persistAccountBalances) can eventually move onto a single pgx transaction
// without the GORM-tx coupling documented at ledger_projector.go:481.
//
// CreateOnTx/UpdateOnTx mirror OwnerAccountRepository.Create (plain
// db.Create(account)) and .Update (db.Save(account), with UpdatedAt stamped at
// call time — none of OwnerAccount's domain methods (UpdateBalance,
// UpdateStatus, Reopen, RecordPayout) set UpdatedAt themselves; GORM's
// autoUpdateTime tag was the sole stamping mechanism on the GORM path).
//
// GetByIDForUpdateOnTx is the deadlock-guard read the LedgerProjector needs:
// SELECT ... FOR UPDATE scoped by id AND tenant_id, released automatically on
// the caller's tx commit/rollback — the pgx equivalent of the
// Clauses(clause.Locking{Strength: "UPDATE"}) GORM query fetchAccountBalance
// runs today.

// CreateOwnerAccountOnTx inserts a new owner account on a pgx transaction.
// Mirrors OwnerAccountRepository.Create's plain db.Create(account) — no GORM
// hooks besides autoCreateTime/autoUpdateTime, both already satisfied by the
// values NewOwnerAccount's NewAggregateRoot sets at construction time.
func (r *OwnerAccountRepository) CreateOnTx(ctx context.Context, tx pgx.Tx, a *domain.OwnerAccount) error {
	params, err := ownerAccountToCreateParams(a)
	if err != nil {
		return err
	}
	if err := financialsqlc.NewQuerier(tx).CreateOwnerAccount(ctx, params); err != nil {
		return fmt.Errorf("failed to create owner account (pgx): %w", err)
	}
	// A caller that sends no name, email or phone (the advance flow, or a bare
	// POST /accounts/owners) would leave the account anonymous, and every funds
	// list, payment batch and bank file reads the name from here. Fill the blanks
	// from the owner record; fields the caller did send are kept.
	if _, err := tx.Exec(ctx, ownerAccountFillIdentitySQL, a.ID.String(), a.TenantID.String()); err != nil {
		return fmt.Errorf("failed to fill owner account identity (pgx): %w", err)
	}
	return nil
}

// ownerAccountFillIdentitySQL fills a new account's blank name, email and phone
// from owner.owners. Same expression as the 20261228100000 backfill migration.
const ownerAccountFillIdentitySQL = `
UPDATE financial.owner_accounts oa
SET owner_name  = COALESCE(NULLIF(oa.owner_name, ''),  NULLIF(CASE WHEN COALESCE(NULLIF(o.owner_type, ''), 'individual') = 'individual'
                      THEN TRIM(BOTH ' ' FROM COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, ''))
                      ELSE COALESCE(o.company_name, '') END, '')),
    owner_email = COALESCE(NULLIF(oa.owner_email, ''), NULLIF(o.email, '')),
    owner_phone = COALESCE(NULLIF(oa.owner_phone, ''), NULLIF(o.phone, ''))
FROM owner.owners o
WHERE oa.id = $1::uuid AND oa.tenant_id = $2::uuid
  AND o.id = oa.owner_id AND o.tenant_id = oa.tenant_id`

// GetByIDForUpdateOnTx fetches an owner account with a SELECT ... FOR UPDATE
// row lock, scoped by id AND tenant_id (RLS also scopes tenant, but the
// explicit predicate matches the GORM path's Where clause exactly). The lock
// is released automatically when the caller's tx commits or rolls back.
func (r *OwnerAccountRepository) GetByIDForUpdateOnTx(ctx context.Context, tx pgx.Tx, id, tenantID sharedDomain.ID) (*domain.OwnerAccount, error) {
	row, err := financialsqlc.NewQuerier(tx).GetOwnerAccountByIDForUpdate(ctx, financialdb.GetOwnerAccountByIDForUpdateParams{
		ID:       idToPgUUID(id),
		TenantID: idToPgUUID(tenantID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewNotFoundError("OwnerAccount", id.String())
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get owner account for update (pgx): %w", err)
	}
	return ownerAccountRowToDomain(row), nil
}

// UpdateOnTx persists changes to an existing owner account on a pgx
// transaction. Stamps a.UpdatedAt = now() before mapping (mirroring GORM's
// autoUpdateTime tag, the only mechanism that stamped it on the GORM path —
// see owner_account_repository.go:105) and mutates the caller's aggregate to
// match what was persisted, exactly as GORM's in-place struct mutation would.
func (r *OwnerAccountRepository) UpdateOnTx(ctx context.Context, tx pgx.Tx, a *domain.OwnerAccount) error {
	a.UpdatedAt = time.Now().UTC()
	params, err := ownerAccountToUpdateParams(a)
	if err != nil {
		return err
	}
	rows, err := financialsqlc.NewQuerier(tx).UpdateOwnerAccount(ctx, params)
	if err != nil {
		return fmt.Errorf("failed to update owner account (pgx): %w", err)
	}
	if rows == 0 {
		return sharedDomain.NewDomainError("owner_account_not_found_or_stale", "owner account not found or has been modified by another operation")
	}
	return nil
}

// ─── ctx-only (driver-free) siblings ──────────────────────────────────────────
//
// These wrap the *OnTx primitives above in database.InTenantTx so the owner
// account writes compose into a caller's unit-of-work (when the ctx already
// carries a pgx tx — the OwnerAccountService WithinTenantTx case) AND stand
// alone (opening their own tenant-scoped tx otherwise). No pgx.Tx appears in
// their signatures, so the calling application service stays driver-free — the
// pattern the disbursement/agency/renter writers established.
//
// Naming: *OwnerAccountRepository still carries the GORM domain-interface twins
// Create/Update (owner_account_repository.go) because the GORM-transaction
// callers (LedgerService / LedgerAdjustmentService, via the exported OnTx
// OwnerAccountPgxWriter port) enlist them in their own units-of-work; those two
// names therefore cannot be reused for the pgx ctx siblings. Hence the Ctx
// suffix on Create/Update. GetByIDForUpdate has no GORM twin, so it keeps the
// bare name (matching the agency/renter/disbursement writers).

// CreateCtx is the ctx-only sibling of CreateOnTx.
func (r *OwnerAccountRepository) CreateCtx(ctx context.Context, a *domain.OwnerAccount) error {
	return database.InTenantTx(ctx, r.pilotPool, a.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.CreateOnTx(ctx, tx, a)
		})
}

// GetByIDForUpdate is the ctx-only sibling of GetByIDForUpdateOnTx (row-locked read).
func (r *OwnerAccountRepository) GetByIDForUpdate(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.OwnerAccount, error) {
	var result *domain.OwnerAccount
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			a, lockErr := r.GetByIDForUpdateOnTx(ctx, tx, id, tenantID)
			if lockErr != nil {
				return lockErr
			}
			result = a
			return nil
		})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateCtx is the ctx-only sibling of UpdateOnTx.
func (r *OwnerAccountRepository) UpdateCtx(ctx context.Context, a *domain.OwnerAccount) error {
	return database.InTenantTx(ctx, r.pilotPool, a.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.UpdateOnTx(ctx, tx, a)
		})
}

// ownerAccountToCreateParams maps a domain.OwnerAccount onto
// CreateOwnerAccount's params, mirroring GORM's column set exactly (all
// columns are always sent). `version` is intentionally omitted — it is
// gorm:"-" on AggregateRoot, so GORM never wrote it either.
func ownerAccountToCreateParams(a *domain.OwnerAccount) (financialdb.CreateOwnerAccountParams, error) {
	commissionRate, err := pgNumericFromFloat(a.CommissionRate)
	if err != nil {
		return financialdb.CreateOwnerAccountParams{}, fmt.Errorf("owner account commission_rate: %w", err)
	}
	return financialdb.CreateOwnerAccountParams{
		ID:        idToPgUUID(a.ID),
		TenantID:  idToPgUUID(a.TenantID),
		CreatedAt: pgTimestamptzFromTime(a.CreatedAt),
		UpdatedAt: pgTimestamptzFromTime(a.UpdatedAt),
		CreatedBy: idToPgUUID(a.CreatedBy),
		UpdatedBy: idToPgUUID(a.UpdatedBy),

		OwnerID:    idToPgUUID(a.OwnerID),
		OwnerName:  pgText(a.OwnerName),
		OwnerEmail: pgText(a.OwnerEmail),
		OwnerPhone: pgText(a.OwnerPhone),
		Status:     string(a.Status),
		Balance:    a.Balance,
		Currency:   a.Currency,

		CommissionType:       pgText(a.CommissionType),
		CommissionRate:       commissionRate,
		PaymentScheduleID:    optionalPgUUID(a.PaymentScheduleID),
		PrimaryBankAccountID: optionalPgUUID(a.PrimaryBankAccountID),
		TaxManagement:        pgText(a.TaxManagement),
		LastStatementID:      optionalPgUUID(a.LastStatementID),
		LastPayoutDate:       pgTimestamptzFromPtr(a.LastPayoutDate),

		OpenedAt: pgTimestamptzFromTime(a.OpenedAt),
		ClosedAt: pgTimestamptzFromPtr(a.ClosedAt),

		Notes:    pgText(a.Notes),
		Metadata: json.RawMessage(a.Metadata),
	}, nil
}

// ownerAccountToUpdateParams maps a domain.OwnerAccount onto
// UpdateOwnerAccount's params — the same column set as
// ownerAccountToCreateParams, minus the immutable
// id/tenant_id/created_at/created_by (id/tenant_id are used for the WHERE).
func ownerAccountToUpdateParams(a *domain.OwnerAccount) (financialdb.UpdateOwnerAccountParams, error) {
	commissionRate, err := pgNumericFromFloat(a.CommissionRate)
	if err != nil {
		return financialdb.UpdateOwnerAccountParams{}, fmt.Errorf("owner account commission_rate: %w", err)
	}
	return financialdb.UpdateOwnerAccountParams{
		ID:        idToPgUUID(a.ID),
		TenantID:  idToPgUUID(a.TenantID),
		UpdatedAt: pgTimestamptzFromTime(a.UpdatedAt),
		UpdatedBy: idToPgUUID(a.UpdatedBy),

		OwnerID:    idToPgUUID(a.OwnerID),
		OwnerName:  pgText(a.OwnerName),
		OwnerEmail: pgText(a.OwnerEmail),
		OwnerPhone: pgText(a.OwnerPhone),
		Status:     string(a.Status),
		Balance:    a.Balance,
		Currency:   a.Currency,

		CommissionType:       pgText(a.CommissionType),
		CommissionRate:       commissionRate,
		PaymentScheduleID:    optionalPgUUID(a.PaymentScheduleID),
		PrimaryBankAccountID: optionalPgUUID(a.PrimaryBankAccountID),
		TaxManagement:        pgText(a.TaxManagement),
		LastStatementID:      optionalPgUUID(a.LastStatementID),
		LastPayoutDate:       pgTimestamptzFromPtr(a.LastPayoutDate),

		OpenedAt: pgTimestamptzFromTime(a.OpenedAt),
		ClosedAt: pgTimestamptzFromPtr(a.ClosedAt),

		Notes:    pgText(a.Notes),
		Metadata: json.RawMessage(a.Metadata),
	}, nil
}
