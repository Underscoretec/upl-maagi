package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	ownerDomain "maagi/internal/modules/owner/domain"
	ownerdb "maagi/internal/modules/owner/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/database/pgconv"
)

// owner_pgx_writer.go — ADDITIVE pgx write primitives for ownerRepository, added
// ALONGSIDE the GORM Create/Update in owner_repository.go (untouched). No caller
// is flipped in this stage; these are dormant primitives.
//
// They let an owner write enlist in a caller's pgx unit-of-work (via
// database.InTenantTx, which reuses an ambient pgx tx from ctx) so an owner
// created on the pgx pilot pool is visible to sibling pgx writes in the same
// transaction — mirroring engagement_pgx_writer.go.
//
// Raw pgx (not sqlc) mirrors the expense/disbursement/engagement repos and keeps
// the owner module free of new sqlc scaffolding for one table.

// CreateOnTx inserts a new owner on a pgx transaction. Mirrors the GORM Create's
// persisted column set (all non-“ fields). created_at/updated_at are
// stamped here defensively if zero (the GORM path relied on the struct being
// pre-populated by NewOwner). updated_by defaults to created_by when empty.
func (r *ownerRepository) CreateOnTx(ctx context.Context, tx pgx.Tx, o *ownerDomain.Owner) error {
	now := time.Now().UTC()
	if o.CreatedAt.IsZero() {
		o.CreatedAt = now
	}
	if o.UpdatedAt.IsZero() {
		o.UpdatedAt = now
	}
	updatedBy := o.UpdatedBy
	if updatedBy.IsEmpty() {
		updatedBy = o.CreatedBy
	}

	if err := ownerdb.New(tx).CreateOwner(ctx, ownerdb.CreateOwnerParams{
		ID:                      pgconv.IDToPgUUID(o.ID),
		TenantID:                pgconv.IDToPgUUID(o.TenantID),
		CreatedBy:               pgconv.IDToPgUUID(o.CreatedBy),
		UpdatedBy:               pgconv.IDToPgUUID(updatedBy),
		CreatedAt:               pgconv.PgTimestamptz(o.CreatedAt),
		UpdatedAt:               pgconv.PgTimestamptz(o.UpdatedAt),
		Version:                 int32(o.Version),
		FirstName:               pgconv.PgText(o.FirstName),
		LastName:                pgconv.PgText(o.LastName),
		CompanyName:             pgconv.PgText(o.CompanyName),
		ManagerName:             pgconv.PgText(o.ManagerName),
		Email:                   o.Email,
		Phone:                   pgconv.PgText(o.Phone),
		SecondaryPhone:          pgconv.PgText(o.SecondaryPhone),
		OriginalEmail:           pgconv.PgText(o.OriginalEmail),
		EmailIsSynthetic:        pgconv.PgBool(o.EmailIsSynthetic),
		OwnerCode:               pgconv.PgTextFromPtr(o.OwnerCode),
		OwnerCodeVersion:        pgconv.PgInt4Ptr(o.OwnerCodeVersion),
		OwnerType:               o.OwnerType,
		Status:                  pgconv.PgText(ownerOrDefault(o.Status, "active")),
		VerificationStatus:      pgconv.PgText(ownerOrDefault(o.VerificationStatus, "pending")),
		IDVerificationStatus:    pgconv.PgText(ownerOrDefault(o.IDVerificationStatus, "pending")),
		UserID:                  pgconv.IDPtrToPgUUID(o.UserID),
		InvitationStatus:        pgconv.PgText(ownerOrDefault(o.InvitationStatus, "none")),
		Profession:              pgconv.PgText(o.Profession),
		Nationality:             pgconv.PgText(o.Nationality),
		DateOfBirth:             pgconv.PgDatePtr(o.DateOfBirth),
		PlaceOfBirth:            pgconv.PgText(o.PlaceOfBirth),
		PassportNumberEncrypted: o.PassportNumberEncrypted,
		NationalIDEncrypted:     o.NationalIDEncrypted,
		TaxIDEncrypted:          o.TaxIDEncrypted,
		IdentityKeyVersion:      pgconv.PgInt4Ptr(o.IdentityKeyVersion),
		AddressStreet:           pgconv.PgText(o.AddressStreet),
		AddressCity:             pgconv.PgText(o.AddressCity),
		AddressPostalCode:       pgconv.PgText(o.AddressPostalCode),
		AddressCountry:          pgconv.PgText(o.AddressCountry),
		TaxManagementPreference: pgconv.PgText(ownerOrDefault(o.TaxManagementPreference, "agency")),
		DefaultCommissionType:   pgconv.PgText(ownerOrDefault(o.DefaultCommissionType, "percentage")),
		DefaultCommissionValue:  pgconv.PgNumeric(o.DefaultCommissionValue),
		Metadata:                ownerMetadataOrEmpty(o.Metadata),
		Salutation:              pgconv.PgText(o.Salutation),
		ManagerSalutation:       pgconv.PgText(o.ManagerSalutation),
		LegalForm:               pgconv.PgText(o.LegalForm),
		PostalAddress:           encodePostalAddress(o.PostalAddress),
		DisplayName:             pgconv.PgText(o.DisplayName),
	}); err != nil {
		return fmt.Errorf("create owner (pgx): %w", err)
	}
	return nil
}

// UpdateOnTx persists changes to an existing owner on a pgx transaction, scoped
// by id AND tenant_id (RLS also scopes tenant). Mirrors the GORM Save's mutable
// column set (id/tenant_id/created_* are immutable) and stamps updated_at.
func (r *ownerRepository) UpdateOnTx(ctx context.Context, tx pgx.Tx, o *ownerDomain.Owner) error {
	o.UpdatedAt = time.Now().UTC()
	updatedBy := o.UpdatedBy
	if updatedBy.IsEmpty() {
		updatedBy = o.CreatedBy
	}

	n, err := ownerdb.New(tx).UpdateOwner(ctx, ownerdb.UpdateOwnerParams{
		ID:                      pgconv.IDToPgUUID(o.ID),
		UpdatedBy:               pgconv.IDToPgUUID(updatedBy),
		UpdatedAt:               pgconv.PgTimestamptz(o.UpdatedAt),
		Version:                 int32(o.Version),
		FirstName:               pgconv.PgText(o.FirstName),
		LastName:                pgconv.PgText(o.LastName),
		CompanyName:             pgconv.PgText(o.CompanyName),
		ManagerName:             pgconv.PgText(o.ManagerName),
		Email:                   o.Email,
		Phone:                   pgconv.PgText(o.Phone),
		SecondaryPhone:          pgconv.PgText(o.SecondaryPhone),
		OriginalEmail:           pgconv.PgText(o.OriginalEmail),
		EmailIsSynthetic:        pgconv.PgBool(o.EmailIsSynthetic),
		OwnerCode:               pgconv.PgTextFromPtr(o.OwnerCode),
		OwnerCodeVersion:        pgconv.PgInt4Ptr(o.OwnerCodeVersion),
		OwnerType:               o.OwnerType,
		Status:                  pgconv.PgText(ownerOrDefault(o.Status, "active")),
		VerificationStatus:      pgconv.PgText(ownerOrDefault(o.VerificationStatus, "pending")),
		IDVerificationStatus:    pgconv.PgText(ownerOrDefault(o.IDVerificationStatus, "pending")),
		UserID:                  pgconv.IDPtrToPgUUID(o.UserID),
		InvitationStatus:        pgconv.PgText(ownerOrDefault(o.InvitationStatus, "none")),
		Profession:              pgconv.PgText(o.Profession),
		Nationality:             pgconv.PgText(o.Nationality),
		DateOfBirth:             pgconv.PgDatePtr(o.DateOfBirth),
		PlaceOfBirth:            pgconv.PgText(o.PlaceOfBirth),
		PassportNumberEncrypted: o.PassportNumberEncrypted,
		NationalIDEncrypted:     o.NationalIDEncrypted,
		TaxIDEncrypted:          o.TaxIDEncrypted,
		IdentityKeyVersion:      pgconv.PgInt4Ptr(o.IdentityKeyVersion),
		AddressStreet:           pgconv.PgText(o.AddressStreet),
		AddressCity:             pgconv.PgText(o.AddressCity),
		AddressPostalCode:       pgconv.PgText(o.AddressPostalCode),
		AddressCountry:          pgconv.PgText(o.AddressCountry),
		TaxManagementPreference: pgconv.PgText(ownerOrDefault(o.TaxManagementPreference, "agency")),
		DefaultCommissionType:   pgconv.PgText(ownerOrDefault(o.DefaultCommissionType, "percentage")),
		DefaultCommissionValue:  pgconv.PgNumeric(o.DefaultCommissionValue),
		Metadata:                ownerMetadataOrEmpty(o.Metadata),
		Salutation:              pgconv.PgText(o.Salutation),
		ManagerSalutation:       pgconv.PgText(o.ManagerSalutation),
		LegalForm:               pgconv.PgText(o.LegalForm),
		PostalAddress:           encodePostalAddress(o.PostalAddress),
		DisplayName:             pgconv.PgText(o.DisplayName),
		TenantID:                pgconv.IDToPgUUID(o.TenantID),
	})
	if err != nil {
		return fmt.Errorf("update owner (pgx): %w", err)
	}
	if n == 0 {
		return domain.NewNotFoundError("Owner", o.ID.String())
	}
	return nil
}

// CreateCtx is the ctx-only sibling of CreateOnTx: it composes into a caller's
// ambient pgx tx when present, else opens its own tenant-scoped tx.
func (r *ownerRepository) CreateCtx(ctx context.Context, o *ownerDomain.Owner) error {
	return database.InTenantTx(ctx, r.pilotPool, o.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.CreateOnTx(ctx, tx, o)
		})
}

// UpdateCtx is the ctx-only sibling of UpdateOnTx.
func (r *ownerRepository) UpdateCtx(ctx context.Context, o *ownerDomain.Owner) error {
	return database.InTenantTx(ctx, r.pilotPool, o.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.UpdateOnTx(ctx, tx, o)
		})
}

// ownerOrDefault mirrors GORM's `default:` tag behavior: GORM omits an empty
// string field that has a default tag, so the DB default applies. The pgx writer
// sends every column explicitly, so an empty value would be written literally and
// violate the CHECK constraints on status/verification_status/id_verification_status/
// invitation_status/tax_management_preference/default_commission_type. Coalescing
// empty → the column's DB default reproduces the GORM-persisted value.
func ownerOrDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

// ownerMetadataOrEmpty guarantees a non-nil JSONMap so the jsonb column is written
// as '{}' rather than SQL NULL (matching the prior writer's '{}' default).
func ownerMetadataOrEmpty(m domain.JSONMap) domain.JSONMap {
	if m == nil {
		return domain.JSONMap{}
	}
	return m
}
