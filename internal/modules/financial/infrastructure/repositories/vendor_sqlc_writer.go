package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// vendor_sqlc_writer.go holds the sqlc/pgx WRITE implementations for
// VendorRepository (Phase B — GORM-exit, mirroring the disbursement pilot
// template). Vendor has no BeforeCreate/BeforeUpdate GORM hooks, so Create
// mirrors a plain db.Create(vendor) exactly. Update, however, DOES need one
// behavioral reproduction: GORM's autoUpdateTime tag stamps updated_at on
// every Save() regardless of the struct's current value, and no domain
// method on Vendor sets UpdatedAt itself (unlike Disbursement) — so
// updateSQLC stamps it here, mutating the caller's aggregate to match what
// was persisted, exactly as GORM's in-place struct mutation would.

// createSQLC inserts a new Vendor over the pilot pool. Mirrors
// VendorRepository.Create's plain db.Create(vendor) — see CreateVendor in
// queries/vendor.sql for the exact column parity notes.
func (r *VendorRepository) createSQLC(ctx context.Context, vendor *domain.Vendor) error {
	userRole := database.UserRoleFromContext(ctx)
	err := database.InTenantTx(ctx, r.pilotPool, vendor.TenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			return financialsqlc.NewQuerier(tx).CreateVendor(ctx, vendorToCreateParams(vendor))
		})
	if err != nil {
		return sharedDomain.NewDomainError("vendor_create_failed", fmt.Sprintf("failed to create vendor: %s", err.Error()))
	}
	return nil
}

// updateSQLC persists changes to an existing Vendor over the pilot pool.
// Stamps updated_at = now() (mirroring GORM's autoUpdateTime tag, the only
// mechanism that stamped it on the GORM path) and mutates vendor.UpdatedAt to
// match, so the caller observes the same value that was persisted.
func (r *VendorRepository) updateSQLC(ctx context.Context, vendor *domain.Vendor) error {
	vendor.UpdatedAt = time.Now().UTC()
	userRole := database.UserRoleFromContext(ctx)
	var rows int64
	err := database.InTenantTx(ctx, r.pilotPool, vendor.TenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := financialsqlc.NewQuerier(tx).UpdateVendor(ctx, vendorToUpdateParams(vendor))
			rows = n
			return err
		})
	if err != nil {
		return fmt.Errorf("failed to update vendor: %w", err)
	}
	if rows == 0 {
		return sharedDomain.NewDomainError("vendor_not_found_or_stale", "vendor not found or has been modified by another operation")
	}
	return nil
}

// vendorToCreateParams maps a domain.Vendor onto CreateVendor's params,
// mirroring GORM's column set exactly (all columns are always sent; Vendor
// has no hooks to replicate). `version` is intentionally omitted — it is
// gorm:"-" on AggregateRoot, so GORM never wrote it either; the DB DEFAULT 1
// applies both before and after this migration.
func vendorToCreateParams(v *domain.Vendor) financialdb.CreateVendorParams {
	return financialdb.CreateVendorParams{
		ID:        idToPgUUID(v.ID),
		TenantID:  idToPgUUID(v.TenantID),
		CreatedAt: pgTimestamptzFromTime(v.CreatedAt),
		UpdatedAt: pgTimestamptzFromTime(v.UpdatedAt),
		CreatedBy: idToPgUUID(v.CreatedBy),
		UpdatedBy: idToPgUUID(v.UpdatedBy),

		VendorKind:   string(v.VendorKind),
		DisplayName:  v.DisplayName,
		LegalName:    pgText(v.LegalName),
		BusinessType: pgText(v.BusinessType),
		TaxID:        pgText(v.TaxID),
		Email:        pgText(v.Email),
		Phone:        pgText(v.Phone),
		Address:      jsonMapToBytes(v.Address),
		BankDetails:  vendorBankDetailsToRawMessage(v.BankDetails),
		PaymentTerms: pgText(v.PaymentTerms),
		Status:       string(v.Status),
		Notes:        pgText(v.Notes),
		Metadata:     v.Metadata,
	}
}

// vendorToUpdateParams maps a domain.Vendor onto UpdateVendor's params — same
// field set as Create minus the immutable id/tenant_id/created_at/created_by
// (id/tenant_id are used for the WHERE, not SET).
func vendorToUpdateParams(v *domain.Vendor) financialdb.UpdateVendorParams {
	return financialdb.UpdateVendorParams{
		ID:        idToPgUUID(v.ID),
		TenantID:  idToPgUUID(v.TenantID),
		UpdatedAt: pgTimestamptzFromTime(v.UpdatedAt),
		UpdatedBy: idToPgUUID(v.UpdatedBy),

		VendorKind:   string(v.VendorKind),
		DisplayName:  v.DisplayName,
		LegalName:    pgText(v.LegalName),
		BusinessType: pgText(v.BusinessType),
		TaxID:        pgText(v.TaxID),
		Email:        pgText(v.Email),
		Phone:        pgText(v.Phone),
		Address:      jsonMapToBytes(v.Address),
		BankDetails:  vendorBankDetailsToRawMessage(v.BankDetails),
		PaymentTerms: pgText(v.PaymentTerms),
		Status:       string(v.Status),
		Notes:        pgText(v.Notes),
		Metadata:     v.Metadata,
	}
}

// jsonMapToBytes serializes a JSONMap to raw jsonb bytes, preserving GORM's
// NULL semantics: a nil map ⇒ nil (SQL NULL, matching JSONMap.Value()'s `if j
// == nil { return nil, nil }`); a non-nil map (even empty) ⇒ its JSON bytes.
// This is the write-side mirror of jsonMapFromBytes (vendor_sqlc_reader.go).
func jsonMapToBytes(m sharedDomain.JSONMap) []byte {
	if m == nil {
		return nil
	}
	b, err := json.Marshal(m)
	if err != nil {
		return nil
	}
	return b
}

// vendorBankDetailsToRawMessage serializes *VendorBankDetails to raw jsonb
// bytes, preserving GORM's serializer:json NULL semantics: a nil pointer ⇒
// nil (SQL NULL). This is the write-side mirror of decodeVendorBankDetails
// (vendor_sqlc_reader.go).
func vendorBankDetailsToRawMessage(bd *domain.VendorBankDetails) json.RawMessage {
	if bd == nil {
		return nil
	}
	b, err := json.Marshal(bd)
	if err != nil {
		return nil
	}
	return b
}
