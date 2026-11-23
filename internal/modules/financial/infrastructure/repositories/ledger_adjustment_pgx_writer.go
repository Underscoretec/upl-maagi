package repositories

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"

	"maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// ledger_adjustment_pgx_writer.go — Bundle 5a-4 (additive): pgx write
// primitives for LedgerAdjustmentRepository, alongside the existing GORM
// writers (Create/Update) in ledger_adjustment_repository.go — untouched,
// still the live path; nothing is flipped by this file. Mirrors
// invoice_pgx_writer.go's CreateOnTx/UpdateOnTx shape: the caller supplies a
// tx (from database.RunInTenantTx) so the write commits atomically with
// whatever else runs in the same transaction.
//
// version has a DB DEFAULT 1 and is never populated by the GORM path either
// (AggregateRoot.Version is gorm:"-", in-memory only), so it is left out of
// both mappers below and the table default applies.

// CreateOnTx inserts a ledger adjustment on a pgx transaction. Mirrors
// LedgerAdjustmentRepository.Create's GORM db.Create(adj).
func (r *LedgerAdjustmentRepository) CreateOnTx(ctx context.Context, tx pgx.Tx, adj *domain.LedgerAdjustment) error {
	if err := financialsqlc.NewQuerier(tx).CreateLedgerAdjustment(ctx, ledgerAdjustmentToCreateParams(adj)); err != nil {
		return sharedDomain.NewDomainError(
			"ledger_adjustment_create_failed",
			fmt.Sprintf("failed to create ledger adjustment: %s", err.Error()),
		)
	}
	return nil
}

// UpdateOnTx persists state changes to an existing ledger adjustment on a pgx
// transaction, scoped by id AND tenant_id. Mirrors
// LedgerAdjustmentRepository.Update's GORM
// `.Where("id = ? AND tenant_id = ?", ...).Save(adj)`, preserving the same
// optimistic-concurrency check: rows == 0 → ledger_adjustment_not_found_or_stale
// (parity with ledger_adjustment_repository.go:47).
func (r *LedgerAdjustmentRepository) UpdateOnTx(ctx context.Context, tx pgx.Tx, adj *domain.LedgerAdjustment) error {
	rows, err := financialsqlc.NewQuerier(tx).UpdateLedgerAdjustment(ctx, ledgerAdjustmentToUpdateParams(adj))
	if err != nil {
		return fmt.Errorf("failed to update ledger adjustment: %w", err)
	}
	if rows == 0 {
		return sharedDomain.NewDomainError(
			"ledger_adjustment_not_found_or_stale",
			"ledger adjustment not found or has been modified by another operation",
		)
	}
	return nil
}

// ─── ctx-only (driver-free) siblings ──────────────────────────────────────────
//
// These wrap CreateOnTx/UpdateOnTx in database.InTenantTx so the ledger
// adjustment write composes into a caller's unit-of-work (when the ctx already
// carries a pgx tx — the LedgerAdjustmentService WithinTenantTx case) AND stands
// alone otherwise. No pgx.Tx appears in their signatures, so
// LedgerAdjustmentService stays driver-free. The Ctx suffix distinguishes them
// from the GORM domain-interface twins Create/Update (ledger_adjustment_repository.go),
// which the not-yet-flipped GORM callers still enlist.

// CreateCtx is the ctx-only sibling of CreateOnTx.
func (r *LedgerAdjustmentRepository) CreateCtx(ctx context.Context, adj *domain.LedgerAdjustment) error {
	return database.InTenantTx(ctx, r.pilotPool, adj.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.CreateOnTx(ctx, tx, adj)
		})
}

// UpdateCtx is the ctx-only sibling of UpdateOnTx.
func (r *LedgerAdjustmentRepository) UpdateCtx(ctx context.Context, adj *domain.LedgerAdjustment) error {
	return database.InTenantTx(ctx, r.pilotPool, adj.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.UpdateOnTx(ctx, tx, adj)
		})
}

// ledgerAdjustmentToCreateParams maps a domain.LedgerAdjustment onto
// CreateLedgerAdjustment's params, mirroring GORM's column set exactly
// (version excluded — see the file comment above).
func ledgerAdjustmentToCreateParams(adj *domain.LedgerAdjustment) financialdb.CreateLedgerAdjustmentParams {
	return financialdb.CreateLedgerAdjustmentParams{
		ID:       idToPgUUID(adj.ID),
		TenantID: idToPgUUID(adj.TenantID),

		TargetAccountID:         idToPgUUID(adj.TargetAccountID),
		TargetAccountType:       adj.TargetAccountType,
		CounterpartyAccountID:   optionalPgUUID(adj.CounterpartyAccountID),
		CounterpartyAccountType: optionalPgTextPtr(adj.CounterpartyAccountType),

		Amount:      adj.Amount,
		EntryType:   string(adj.EntryType),
		Description: adj.Description,

		Reason:                string(adj.Reason),
		ReferencedEntryID:     optionalPgUUID(adj.ReferencedEntryID),
		SupportingDocumentIds: marshalJSONSliceMust(adj.SupportingDocumentIDs),

		Status:    string(adj.Status),
		CreatedBy: idToPgUUID(adj.CreatedBy),

		ApprovedBy:       optionalPgUUID(adj.ApprovedBy),
		ApprovedAt:       pgTimestamptzFromPtr(adj.ApprovedAt),
		SecondApproverID: optionalPgUUID(adj.SecondApproverID),
		SecondApprovedAt: pgTimestamptzFromPtr(adj.SecondApprovedAt),

		RejectedBy:      optionalPgUUID(adj.RejectedBy),
		RejectedAt:      pgTimestamptzFromPtr(adj.RejectedAt),
		RejectionReason: pgText(adj.RejectionReason),

		PostedAt:            pgTimestamptzFromPtr(adj.PostedAt),
		PostedTransactionID: optionalPgUUID(adj.PostedTransactionID),

		ReversedAt:           pgTimestamptzFromPtr(adj.ReversedAt),
		ReversedBy:           optionalPgUUID(adj.ReversedBy),
		ReversesAdjustmentID: optionalPgUUID(adj.ReversesAdjustmentID),

		CreatedAt: pgTimestamptzFromTime(adj.CreatedAt),
		UpdatedAt: pgTimestamptzFromTime(adj.UpdatedAt),
		UpdatedBy: idToPgUUID(adj.UpdatedBy),
	}
}

// ledgerAdjustmentToUpdateParams maps a domain.LedgerAdjustment onto
// UpdateLedgerAdjustment's params — the same column set as
// ledgerAdjustmentToCreateParams, minus the immutable
// id/tenant_id/created_at/created_by (id/tenant_id are used for the WHERE).
func ledgerAdjustmentToUpdateParams(adj *domain.LedgerAdjustment) financialdb.UpdateLedgerAdjustmentParams {
	return financialdb.UpdateLedgerAdjustmentParams{
		ID:       idToPgUUID(adj.ID),
		TenantID: idToPgUUID(adj.TenantID),

		TargetAccountID:         idToPgUUID(adj.TargetAccountID),
		TargetAccountType:       adj.TargetAccountType,
		CounterpartyAccountID:   optionalPgUUID(adj.CounterpartyAccountID),
		CounterpartyAccountType: optionalPgTextPtr(adj.CounterpartyAccountType),

		Amount:      adj.Amount,
		EntryType:   string(adj.EntryType),
		Description: adj.Description,

		Reason:                string(adj.Reason),
		ReferencedEntryID:     optionalPgUUID(adj.ReferencedEntryID),
		SupportingDocumentIds: marshalJSONSliceMust(adj.SupportingDocumentIDs),

		Status: string(adj.Status),

		ApprovedBy:       optionalPgUUID(adj.ApprovedBy),
		ApprovedAt:       pgTimestamptzFromPtr(adj.ApprovedAt),
		SecondApproverID: optionalPgUUID(adj.SecondApproverID),
		SecondApprovedAt: pgTimestamptzFromPtr(adj.SecondApprovedAt),

		RejectedBy:      optionalPgUUID(adj.RejectedBy),
		RejectedAt:      pgTimestamptzFromPtr(adj.RejectedAt),
		RejectionReason: pgText(adj.RejectionReason),

		PostedAt:            pgTimestamptzFromPtr(adj.PostedAt),
		PostedTransactionID: optionalPgUUID(adj.PostedTransactionID),

		ReversedAt:           pgTimestamptzFromPtr(adj.ReversedAt),
		ReversedBy:           optionalPgUUID(adj.ReversedBy),
		ReversesAdjustmentID: optionalPgUUID(adj.ReversesAdjustmentID),

		UpdatedAt: pgTimestamptzFromTime(adj.UpdatedAt),
		UpdatedBy: idToPgUUID(adj.UpdatedBy),
	}
}

// marshalJSONSliceMust marshals a serializer:json []ID slice field
// (supporting_document_ids) to json.RawMessage exactly as GORM's json
// serializer does. Unlike marshalJSONSlice (invoice_pgx_writer.go), this
// never returns an error path to the caller — json.Marshal on a []ID slice
// cannot fail — keeping the *ToParams mappers above error-free, matching the
// disbursement/owner_advance writer convention (jsonRawMessageFromBytes).
func marshalJSONSliceMust(v any) json.RawMessage {
	b, err := marshalJSONSlice(v)
	if err != nil {
		// Unreachable for []sharedDomain.ID — ID marshals as a plain string.
		return nil
	}
	return b
}
