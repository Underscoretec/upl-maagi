package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// vendor_account_sqlc_writer.go holds the sqlc/pgx WRITE implementations for
// VendorAccountRepository (Phase B — GORM-exit, mirroring the disbursement
// pilot template). VendorAccount has no BeforeCreate/BeforeUpdate GORM hooks,
// so Create mirrors a plain db.Create(account) exactly. Update stamps
// updated_at itself (see updateSQLC) because no domain method on VendorAccount
// (Credit, Debit, transitionStatus) sets UpdatedAt — GORM's autoUpdateTime tag
// was the sole stamping mechanism on the GORM path.

// createSQLC inserts a new VendorAccount over the pilot pool. Mirrors
// VendorAccountRepository.Create's plain db.Create(account) — see
// CreateVendorAccount in queries/vendor_account.sql for the column parity notes.
func (r *VendorAccountRepository) createSQLC(ctx context.Context, account *domain.VendorAccount) error {
	userRole := database.UserRoleFromContext(ctx)
	err := database.InTenantTx(ctx, r.pilotPool, account.TenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			return financialsqlc.NewQuerier(tx).CreateVendorAccount(ctx, vendorAccountToCreateParams(account))
		})
	if err != nil {
		return sharedDomain.NewDomainError("vendor_account_create_failed", fmt.Sprintf("failed to create vendor account: %s", err.Error()))
	}
	return nil
}

// updateSQLC persists changes to an existing VendorAccount over the pilot
// pool. Stamps updated_at = now() (mirroring GORM's autoUpdateTime tag) and
// mutates account.UpdatedAt to match, so the caller observes the same value
// that was persisted.
func (r *VendorAccountRepository) updateSQLC(ctx context.Context, account *domain.VendorAccount) error {
	account.UpdatedAt = time.Now().UTC()
	userRole := database.UserRoleFromContext(ctx)
	var rows int64
	err := database.InTenantTx(ctx, r.pilotPool, account.TenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := financialsqlc.NewQuerier(tx).UpdateVendorAccount(ctx, vendorAccountToUpdateParams(account))
			rows = n
			return err
		})
	if err != nil {
		return fmt.Errorf("failed to update vendor account: %w", err)
	}
	if rows == 0 {
		return sharedDomain.NewDomainError("vendor_account_not_found_or_stale", "vendor account not found or has been modified by another operation")
	}
	return nil
}

// vendorAccountToCreateParams maps a domain.VendorAccount onto
// CreateVendorAccount's params, mirroring GORM's column set exactly (all
// columns are always sent). `version` is intentionally omitted — it is
// gorm:"-" on AggregateRoot, so GORM never wrote it either; the DB DEFAULT 1
// applies both before and after this migration.
func vendorAccountToCreateParams(a *domain.VendorAccount) financialdb.CreateVendorAccountParams {
	return financialdb.CreateVendorAccountParams{
		ID:        idToPgUUID(a.ID),
		TenantID:  idToPgUUID(a.TenantID),
		CreatedAt: pgTimestamptzFromTime(a.CreatedAt),
		UpdatedAt: pgTimestamptzFromTime(a.UpdatedAt),
		CreatedBy: idToPgUUID(a.CreatedBy),
		UpdatedBy: idToPgUUID(a.UpdatedBy),

		VendorID: idToPgUUID(a.VendorID),
		Balance:  a.Balance,
		Currency: a.Currency,
		Status:   string(a.Status),
	}
}

// vendorAccountToUpdateParams maps a domain.VendorAccount onto
// UpdateVendorAccount's params — same field set as Create minus the immutable
// id/tenant_id/created_at/created_by (id/tenant_id are used for the WHERE,
// not SET).
func vendorAccountToUpdateParams(a *domain.VendorAccount) financialdb.UpdateVendorAccountParams {
	return financialdb.UpdateVendorAccountParams{
		ID:        idToPgUUID(a.ID),
		TenantID:  idToPgUUID(a.TenantID),
		UpdatedAt: pgTimestamptzFromTime(a.UpdatedAt),
		UpdatedBy: idToPgUUID(a.UpdatedBy),

		VendorID: idToPgUUID(a.VendorID),
		Balance:  a.Balance,
		Currency: a.Currency,
		Status:   string(a.Status),
	}
}
