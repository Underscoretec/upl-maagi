package repositories

import (
	"context"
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

// vendor_account_pgx_writer.go — Bundle 5a-5 (ADDITIVE — no caller flipped yet):
// the pgx `*OnTx` write primitives for VendorAccountRepository, added ALONGSIDE
// the standalone createSQLC/updateSQLC in vendor_account_sqlc_writer.go
// (untouched, still the live path behind Create/Update). Nothing in this bundle
// switches a caller to use these methods; they exist so a later ledger-flip
// bundle can compose the vendor-account write into the caller's single pgx.Tx
// (alongside ledger-entry inserts + account balance updates), mirroring the 5a
// owner-account writer (owner_account_pgx_writer.go).
//
// CreateOnTx/UpdateOnTx reuse the existing params mappers
// (vendorAccountToCreateParams / vendorAccountToUpdateParams). UpdateOnTx stamps
// a.UpdatedAt = now() before mapping — mirroring updateSQLC exactly, because
// none of VendorAccount's domain methods (Credit, Debit, transitionStatus) set
// UpdatedAt themselves (GORM's autoUpdateTime tag was the sole stamping
// mechanism on the old GORM path).
//
// GetByIDForUpdateOnTx / GetByVendorIDForUpdateOnTx are the row-locked reads a
// later flip needs: SELECT ... FOR UPDATE scoped by id/vendor_id AND tenant_id,
// released automatically on the caller's tx commit/rollback. buildVendorEntry
// in ledger_adjustment_service.go reads the vendor account by BOTH account-id
// and vendor-id (GetByID then GetByVendorID fallback), so both variants exist.
// The row→domain mapping is the same vendorAccountRowToDomain the reader uses.

// CreateOnTx inserts a new vendor account on a pgx transaction. Mirrors
// createSQLC's CreateVendorAccount call (reusing vendorAccountToCreateParams);
// no GORM hooks to replicate — VendorAccount's NewAggregateRoot sets id/audit/
// timestamps at construction time.
func (r *VendorAccountRepository) CreateOnTx(ctx context.Context, tx pgx.Tx, a *domain.VendorAccount) error {
	if err := financialsqlc.NewQuerier(tx).CreateVendorAccount(ctx, vendorAccountToCreateParams(a)); err != nil {
		return sharedDomain.NewDomainError("vendor_account_create_failed",
			fmt.Sprintf("failed to create vendor account: %s", err.Error()))
	}
	return nil
}

// UpdateOnTx persists changes to an existing vendor account on a pgx
// transaction, scoped by id AND tenant_id. Stamps a.UpdatedAt = now() before
// mapping (mirroring updateSQLC / GORM's autoUpdateTime tag) and mutates the
// caller's aggregate to match what was persisted. rows == 0 →
// vendor_account_not_found_or_stale (parity with updateSQLC and the other
// account writers).
func (r *VendorAccountRepository) UpdateOnTx(ctx context.Context, tx pgx.Tx, a *domain.VendorAccount) error {
	a.UpdatedAt = time.Now().UTC()
	rows, err := financialsqlc.NewQuerier(tx).UpdateVendorAccount(ctx, vendorAccountToUpdateParams(a))
	if err != nil {
		return fmt.Errorf("failed to update vendor account (pgx): %w", err)
	}
	if rows == 0 {
		return sharedDomain.NewDomainError("vendor_account_not_found_or_stale", "vendor account not found or has been modified by another operation")
	}
	return nil
}

// GetByIDForUpdateOnTx fetches a vendor account with a SELECT ... FOR UPDATE
// row lock, scoped by id AND tenant_id. The lock is released automatically when
// the caller's tx commits or rolls back.
func (r *VendorAccountRepository) GetByIDForUpdateOnTx(ctx context.Context, tx pgx.Tx, id, tenantID sharedDomain.ID) (*domain.VendorAccount, error) {
	row, err := financialsqlc.NewQuerier(tx).GetVendorAccountByIDForUpdate(ctx, financialdb.GetVendorAccountByIDForUpdateParams{
		ID:       idToPgUUID(id),
		TenantID: idToPgUUID(tenantID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewDomainError("vendor_account_not_found", "vendor account not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get vendor account for update (pgx): %w", err)
	}
	return vendorAccountRowToDomain(row), nil
}

// GetByVendorIDForUpdateOnTx fetches a vendor account by vendor_id with a
// SELECT ... FOR UPDATE row lock, scoped by vendor_id AND tenant_id — the
// GetByVendorID fallback buildVendorEntry uses. The lock is released
// automatically when the caller's tx commits or rolls back.
func (r *VendorAccountRepository) GetByVendorIDForUpdateOnTx(ctx context.Context, tx pgx.Tx, vendorID, tenantID sharedDomain.ID) (*domain.VendorAccount, error) {
	row, err := financialsqlc.NewQuerier(tx).GetVendorAccountByVendorIDForUpdate(ctx, financialdb.GetVendorAccountByVendorIDForUpdateParams{
		VendorID: idToPgUUID(vendorID),
		TenantID: idToPgUUID(tenantID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewDomainError("vendor_account_not_found", "vendor account not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get vendor account by vendor ID for update (pgx): %w", err)
	}
	return vendorAccountRowToDomain(row), nil
}

// ─── ctx-only (driver-free) siblings ──────────────────────────────────────────
//
// These wrap the *OnTx primitives above in database.InTenantTx so the vendor
// account read/write composes into a caller's unit-of-work (when the ctx already
// carries a pgx tx — e.g. LedgerAdjustmentService.WithinTenantTx) AND stands
// alone otherwise. No pgx.Tx appears in their signatures, so the calling
// application service stays driver-free — the same pattern as the
// owner/renter/agency writers. GetByIDForUpdate / GetByVendorIDForUpdate keep
// the bare name (no GORM twin); Update carries the Ctx suffix because the GORM
// domain-interface twin Update still exists on the repo.

// GetByIDForUpdate is the ctx-only sibling of GetByIDForUpdateOnTx (row-locked read).
func (r *VendorAccountRepository) GetByIDForUpdate(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.VendorAccount, error) {
	var result *domain.VendorAccount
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

// GetByVendorIDForUpdate is the ctx-only sibling of GetByVendorIDForUpdateOnTx
// (row-locked read by vendor_id — the buildVendorEntry fallback).
func (r *VendorAccountRepository) GetByVendorIDForUpdate(ctx context.Context, vendorID, tenantID sharedDomain.ID) (*domain.VendorAccount, error) {
	var result *domain.VendorAccount
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			a, lockErr := r.GetByVendorIDForUpdateOnTx(ctx, tx, vendorID, tenantID)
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
func (r *VendorAccountRepository) UpdateCtx(ctx context.Context, a *domain.VendorAccount) error {
	return database.InTenantTx(ctx, r.pilotPool, a.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.UpdateOnTx(ctx, tx, a)
		})
}
