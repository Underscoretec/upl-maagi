package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	domain "maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// disbursement_pgx_writer.go — tx-composable pgx primitives for DisbursementRepository,
// alongside (not replacing) the standalone createSQLC/updateSQLC/findByIDSQLC methods
// which open their own RunInTenantTx. These OnTx variants accept the caller's pgx.Tx so
// DisbursementService.Transition can update the disbursement AND post its ledger
// transaction atomically on ONE pgx unit-of-work.

// GetByIDForUpdate is the ctx-only (driver-free) row-locked read used by the
// driver-free DisbursementService.Transition. It runs GetByIDForUpdateOnTx via
// database.InTenantTx, so it BOTH composes into a caller's unit-of-work (when
// the ctx already carries a pgx tx — the WithinTenantTx case) AND stands alone
// (opening its own tenant-scoped tx otherwise). No pgx.Tx appears in its
// signature, keeping the calling service driver-free.
func (r *DisbursementRepository) GetByIDForUpdate(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Disbursement, error) {
	var result *domain.Disbursement
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			d, err := r.GetByIDForUpdateOnTx(ctx, tx, id, tenantID)
			if err != nil {
				return err
			}
			result = d
			return nil
		})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetByIDForUpdateOnTx reads a disbursement with a SELECT … FOR UPDATE row lock on the
// caller's tx, so Transition's read-modify-write (status transition + inline ledger
// projection) serializes against concurrent workers on the same row.
func (r *DisbursementRepository) GetByIDForUpdateOnTx(ctx context.Context, tx pgx.Tx, id, tenantID sharedDomain.ID) (*domain.Disbursement, error) {
	row, err := financialsqlc.NewQuerier(tx).GetDisbursementByIDForUpdate(ctx, financialdb.GetDisbursementByIDForUpdateParams{
		ID:       idToPgUUID(id),
		TenantID: idToPgUUID(tenantID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewNotFoundError("Disbursement", id.String())
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get disbursement for update (pgx): %w", err)
	}
	return disbursementRowToDomain(row), nil
}

// UpdateOnTx persists a disbursement on the caller's pgx tx. Mirrors updateSQLC's
// column set (id/tenant_id/created_at/created_by immutable, WHERE id+tenant_id).
// rows == 0 → the row does not exist for this tenant.
func (r *DisbursementRepository) UpdateOnTx(ctx context.Context, tx pgx.Tx, d *domain.Disbursement) error {
	n, err := financialsqlc.NewQuerier(tx).UpdateDisbursement(ctx, disbursementToUpdateParams(d))
	if err != nil {
		return fmt.Errorf("failed to update disbursement (pgx): %w", err)
	}
	if n == 0 {
		return sharedDomain.NewDomainError("disbursement_not_found_or_stale",
			"disbursement not found or has been modified by another operation")
	}
	return nil
}

// LockOwnerGate takes a transaction-scoped Postgres advisory lock keyed on
// (tenantID, ownerID) — F2b-A's concurrency guard for
// DisbursementService.Create's clearance gate. pg_advisory_xact_lock
// auto-releases when the enclosing transaction commits or rolls back, so no
// explicit unlock is needed; two concurrent calls for the SAME
// (tenantID, ownerID) serialize, with the second blocking until the first's
// transaction ends. Runs via database.InTenantTx so it enlists in the
// caller's ambient tx (the normal case — DisbursementService.Create wraps
// the check+insert in one persistence.TxManager.WithinTenantTx block) as a
// SAVEPOINT that does NOT itself release the advisory lock, or opens its own
// tenant-scoped tx otherwise (in which case the lock is released immediately
// after this call returns, providing no protection — callers should only
// invoke this inside a tx they intend to hold for the full gated
// check-then-insert).
//
// hashtextextended produces a 64-bit hash, matching
// pg_advisory_xact_lock(bigint)'s single-key overload. A hash collision
// across two different (tenant, owner) pairs only costs an unnecessary
// serialization between unrelated owners — never a correctness issue.
func (r *DisbursementRepository) LockOwnerGate(ctx context.Context, tenantID, ownerID sharedDomain.ID) error {
	userRole := database.UserRoleFromContext(ctx)
	lockKey := tenantID.String() + ":" + ownerID.String()
	return database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, lockKey)
			if err != nil {
				return fmt.Errorf("failed to acquire owner disbursement gate lock: %w", err)
			}
			return nil
		})
}
