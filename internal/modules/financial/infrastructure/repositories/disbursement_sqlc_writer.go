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

// disbursement_sqlc_writer.go holds the sqlc/pgx WRITE implementations for
// DisbursementRepository (Phase B pilot — the GORM-exit template). Disbursement
// has no BeforeCreate/BeforeUpdate GORM hooks and no repo-level event
// publishing, so unlike invoice_pgx_writer.go (which participates in a
// caller-supplied tx for atomicity with numbering/outbox), each method here
// opens its OWN database.RunInTenantTx — Create and Update are standalone
// mutations at every call site (see disbursement_service.go and
// owner_disbursement_import_processor.go; the one call site that shares a tx
// with other writes, DisbursementService.Transition's mark_deposited branch,
// wraps a GORM tx for the ledger/transaction writers — that GORM tx and this
// pgx tx are now two SEPARATE transactions on two separate pools for that one
// call path, matching the documented coexistence trade-off in
// pgx_unit_of_work.go until the ledger/transaction writers migrate too).

// createSQLC inserts a new Disbursement over the pilot pool. Mirrors
// DisbursementRepository.Create's plain db.Create(d) — see CreateDisbursement
// in queries/disbursement.sql for the exact column parity notes.
func (r *DisbursementRepository) createSQLC(ctx context.Context, d *domain.Disbursement) error {
	userRole := database.UserRoleFromContext(ctx)
	err := database.RunInTenantTx(ctx, r.pilotPool, d.TenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			return financialsqlc.NewQuerier(tx).CreateDisbursement(ctx, disbursementToCreateParams(d))
		})
	if err != nil {
		return sharedDomain.NewDomainError(
			"disbursement_create_failed",
			fmt.Sprintf("failed to create disbursement: %s", err.Error()),
		)
	}
	return nil
}

// updateSQLC persists state changes to an existing Disbursement over the pilot
// pool. Mirrors DisbursementRepository.Update's column set; see
// UpdateDisbursement in queries/disbursement.sql for why the WHERE clause is
// id+tenant_id only (a faithful reproduction of what GORM's Update has
// ACTUALLY enforced — its documented updated_at optimistic-lock is dead code).
// It runs via database.InTenantTx (not RunInTenantTx) so DisbursementRepository.Update
// is ctx-composable: it enlists in the caller's unit-of-work when the ctx already
// carries a pgx tx (the driver-free DisbursementService.Transition case — the
// aggregate write must commit atomically with the ledger transaction + inline
// projection), and opens its own tenant-scoped tx otherwise (standalone callers
// such as UpdateDraft / the import processor).
func (r *DisbursementRepository) updateSQLC(ctx context.Context, d *domain.Disbursement) error {
	userRole := database.UserRoleFromContext(ctx)
	var rows int64
	err := database.InTenantTx(ctx, r.pilotPool, d.TenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := financialsqlc.NewQuerier(tx).UpdateDisbursement(ctx, disbursementToUpdateParams(d))
			rows = n
			return err
		})
	if err != nil {
		return fmt.Errorf("failed to update disbursement: %w", err)
	}
	if rows == 0 {
		return domain.ErrDisbursementConcurrentUpdate
	}
	return nil
}

// disbursementToCreateParams maps a domain.Disbursement onto CreateDisbursement's
// params, mirroring GORM's column set exactly (all 36 columns are always sent;
// Disbursement has no hooks to replicate).
func disbursementToCreateParams(d *domain.Disbursement) financialdb.CreateDisbursementParams {
	return financialdb.CreateDisbursementParams{
		ID:        idToPgUUID(d.ID),
		TenantID:  idToPgUUID(d.TenantID),
		CreatedAt: pgTimestamptzFromTime(d.CreatedAt),
		UpdatedAt: pgTimestamptzFromTime(d.UpdatedAt),
		CreatedBy: idToPgUUID(d.CreatedBy),
		UpdatedBy: idToPgUUID(d.UpdatedBy),

		PayeeType:     string(d.PayeeType),
		PayeeID:       idToPgUUID(d.PayeeID),
		PayeeSnapshot: jsonRawMessageFromBytes(d.PayeeSnapshot),

		Amount: d.Amount,
		Method: string(d.Method),

		DestinationID:       optionalPgUUID(d.DestinationID),
		DestinationSnapshot: jsonRawMessageFromBytes(d.DestinationSnapshot),

		Status: string(d.Status),

		SignatureRequestedAt: pgTimestamptzFromPtr(d.SignatureRequestedAt),
		SignatureRequestedBy: optionalPgUUID(d.SignatureRequestedBy),

		DepositedAt:       pgTimestamptzFromPtr(d.DepositedAt),
		DepositedBy:       optionalPgUUID(d.DepositedBy),
		DepositDocumentID: optionalPgUUID(d.DepositDocumentID),

		ConfirmedAt:            pgTimestamptzFromPtr(d.ConfirmedAt),
		ConfirmedBy:            optionalPgUUID(d.ConfirmedBy),
		ConfirmationDocumentID: optionalPgUUID(d.ConfirmationDocumentID),

		ValidatedAt: pgTimestamptzFromPtr(d.ValidatedAt),
		ValidatedBy: optionalPgUUID(d.ValidatedBy),

		CancelledAt:        pgTimestamptzFromPtr(d.CancelledAt),
		CancelledBy:        optionalPgUUID(d.CancelledBy),
		CancellationReason: pgText(d.CancellationReason),

		FailedAt:      pgTimestamptzFromPtr(d.FailedAt),
		FailedBy:      optionalPgUUID(d.FailedBy),
		FailureReason: pgText(d.FailureReason),

		SourceType:          pgText(d.SourceType),
		SourceID:            optionalPgUUID(d.SourceID),
		LedgerTransactionID: optionalPgUUID(d.LedgerTransactionID),

		Notes:     d.Notes,
		Reference: d.Reference,
		Metadata:  jsonRawMessageFromBytes(d.Metadata),

		DepositReference:      d.DepositReference,
		ConfirmationReference: d.ConfirmationReference,
	}
}

// disbursementToUpdateParams maps a domain.Disbursement onto UpdateDisbursement's
// params — same field set as Create minus the immutable id/tenant_id/created_at/
// created_by (id/tenant_id are used for the WHERE, not SET).
func disbursementToUpdateParams(d *domain.Disbursement) financialdb.UpdateDisbursementParams {
	return financialdb.UpdateDisbursementParams{
		ID:        idToPgUUID(d.ID),
		TenantID:  idToPgUUID(d.TenantID),
		UpdatedAt: pgTimestamptzFromTime(d.UpdatedAt),
		UpdatedBy: idToPgUUID(d.UpdatedBy),

		PayeeType:     string(d.PayeeType),
		PayeeID:       idToPgUUID(d.PayeeID),
		PayeeSnapshot: jsonRawMessageFromBytes(d.PayeeSnapshot),

		Amount: d.Amount,
		Method: string(d.Method),

		DestinationID:       optionalPgUUID(d.DestinationID),
		DestinationSnapshot: jsonRawMessageFromBytes(d.DestinationSnapshot),

		Status: string(d.Status),

		SignatureRequestedAt: pgTimestamptzFromPtr(d.SignatureRequestedAt),
		SignatureRequestedBy: optionalPgUUID(d.SignatureRequestedBy),

		DepositedAt:       pgTimestamptzFromPtr(d.DepositedAt),
		DepositedBy:       optionalPgUUID(d.DepositedBy),
		DepositDocumentID: optionalPgUUID(d.DepositDocumentID),

		ConfirmedAt:            pgTimestamptzFromPtr(d.ConfirmedAt),
		ConfirmedBy:            optionalPgUUID(d.ConfirmedBy),
		ConfirmationDocumentID: optionalPgUUID(d.ConfirmationDocumentID),

		ValidatedAt: pgTimestamptzFromPtr(d.ValidatedAt),
		ValidatedBy: optionalPgUUID(d.ValidatedBy),

		CancelledAt:        pgTimestamptzFromPtr(d.CancelledAt),
		CancelledBy:        optionalPgUUID(d.CancelledBy),
		CancellationReason: pgText(d.CancellationReason),

		FailedAt:      pgTimestamptzFromPtr(d.FailedAt),
		FailedBy:      optionalPgUUID(d.FailedBy),
		FailureReason: pgText(d.FailureReason),

		SourceType:          pgText(d.SourceType),
		SourceID:            optionalPgUUID(d.SourceID),
		LedgerTransactionID: optionalPgUUID(d.LedgerTransactionID),

		Notes:     d.Notes,
		Reference: d.Reference,
		Metadata:  jsonRawMessageFromBytes(d.Metadata),

		DepositReference:      d.DepositReference,
		ConfirmationReference: d.ConfirmationReference,
	}
}

// jsonRawMessageFromBytes converts a JSONRaw ([]byte) field to
// json.RawMessage for the generated params, preserving the NULL semantics:
// an empty/nil slice ⇒ nil (SQL NULL), matching JSONRaw.Value()'s
// `if len(j) == 0 { return nil, nil }`. A non-empty slice is passed through.
func jsonRawMessageFromBytes(b []byte) json.RawMessage {
	if len(b) == 0 {
		return nil
	}
	return json.RawMessage(b)
}
