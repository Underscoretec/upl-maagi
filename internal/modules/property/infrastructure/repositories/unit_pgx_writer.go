package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	propertyDomain "maagi/internal/modules/property/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// unit_pgx_writer.go — ADDITIVE pgx write primitives for UnitRepository, added
// ALONGSIDE the GORM Save in unit_repository.go (untouched). No caller is
// flipped in this stage; these are dormant primitives that let a unit write
// enlist in a caller's pgx unit-of-work (via database.InTenantTx).
//
// Column parity: the INSERT/UPDATE write the SAME columns GORM persists for the
// Unit struct. The table also has an `import_metadata jsonb NOT NULL DEFAULT
// '{}'` column with no matching struct field — GORM never writes it, so this
// writer omits it too and relies on the DB default. Unit.Features carries a
// GORM default:'{}' tag, so an empty value defaults to '{}' here to match GORM.
// Unlike Property, Unit.Version is a persisted field (no gorm:"-"), so it is
// written.

// CreateOnTx inserts a new unit on a pgx transaction. Mirrors the GORM Save's
// column set. id and created_at/updated_at are stamped if zero (GORM's Save/
// autoCreateTime path did the equivalent).
func (r *UnitRepository) CreateOnTx(ctx context.Context, tx pgx.Tx, u *propertyDomain.Unit) error {
	if u.ID.IsEmpty() {
		u.ID = sharedDomain.NewID()
	}
	now := time.Now().UTC()
	if u.CreatedAt.IsZero() {
		u.CreatedAt = now
	}
	if u.UpdatedAt.IsZero() {
		u.UpdatedAt = now
	}

	marketRent, err := marshalMoneyPtr(u.MarketRent)
	if err != nil {
		return fmt.Errorf("marshal unit market_rent: %w", err)
	}

	var ownerID interface{}
	if u.OwnerID != nil && !u.OwnerID.IsEmpty() {
		ownerID = u.OwnerID.String()
	}
	var currentLeaseID interface{}
	if u.CurrentLeaseID != nil && !u.CurrentLeaseID.IsEmpty() {
		currentLeaseID = u.CurrentLeaseID.String()
	}
	var updatedBy interface{}
	if u.UpdatedBy != nil && !u.UpdatedBy.IsEmpty() {
		updatedBy = u.UpdatedBy.String()
	}

	const q = `
		INSERT INTO property.units
			(id, tenant_id, created_at, updated_at, version, property_id,
			 unit_number, unit_type, floor_number, total_area, bedrooms, bathrooms,
			 status, current_lease_id, owner_id, furnishing, market_rent, features,
			 description, created_by, updated_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21)`
	if _, err := tx.Exec(ctx, q,
		u.ID.String(), u.TenantID.String(), u.CreatedAt, u.UpdatedAt, u.Version, u.PropertyID.String(),
		u.UnitNumber, unitOrDefault(string(u.UnitType), "apartment"), u.FloorNumber, u.TotalArea, u.Bedrooms, u.Bathrooms,
		unitOrDefault(string(u.Status), "available"), currentLeaseID, ownerID, unitOrDefault(string(u.Furnishing), "unfurnished"), marketRent, jsonbOrEmpty(u.Features),
		u.Description, u.CreatedBy.String(), updatedBy,
	); err != nil {
		return fmt.Errorf("create unit (pgx): %w", err)
	}
	return nil
}

// UpdateOnTx persists changes to an existing unit on a pgx transaction, scoped
// by id AND tenant_id (RLS also scopes tenant). Mirrors the GORM Save's mutable
// column set (id/tenant_id/created_at/created_by excluded) and stamps updated_at.
func (r *UnitRepository) UpdateOnTx(ctx context.Context, tx pgx.Tx, u *propertyDomain.Unit) error {
	u.UpdatedAt = time.Now().UTC()

	marketRent, err := marshalMoneyPtr(u.MarketRent)
	if err != nil {
		return fmt.Errorf("marshal unit market_rent: %w", err)
	}

	var ownerID interface{}
	if u.OwnerID != nil && !u.OwnerID.IsEmpty() {
		ownerID = u.OwnerID.String()
	}
	var currentLeaseID interface{}
	if u.CurrentLeaseID != nil && !u.CurrentLeaseID.IsEmpty() {
		currentLeaseID = u.CurrentLeaseID.String()
	}
	var updatedBy interface{}
	if u.UpdatedBy != nil && !u.UpdatedBy.IsEmpty() {
		updatedBy = u.UpdatedBy.String()
	}

	const q = `
		UPDATE property.units SET
			updated_at = $2, version = $3, property_id = $4, unit_number = $5,
			unit_type = $6, floor_number = $7, total_area = $8, bedrooms = $9,
			bathrooms = $10, status = $11, current_lease_id = $12, owner_id = $13,
			furnishing = $14, market_rent = $15, features = $16, description = $17,
			updated_by = $18
		WHERE id = $1 AND tenant_id = $19`
	ct, err := tx.Exec(ctx, q,
		u.ID.String(), u.UpdatedAt, u.Version, u.PropertyID.String(), u.UnitNumber,
		unitOrDefault(string(u.UnitType), "apartment"), u.FloorNumber, u.TotalArea, u.Bedrooms,
		u.Bathrooms, unitOrDefault(string(u.Status), "available"), currentLeaseID, ownerID,
		unitOrDefault(string(u.Furnishing), "unfurnished"), marketRent, jsonbOrEmpty(u.Features), u.Description,
		updatedBy, u.TenantID.String(),
	)
	if err != nil {
		return fmt.Errorf("update unit (pgx): %w", err)
	}
	if ct.RowsAffected() == 0 {
		return sharedDomain.NewNotFoundError("Unit", u.ID.String())
	}
	return nil
}

// CreateCtx is the ctx-only sibling of CreateOnTx: it composes into a caller's
// ambient pgx tx when present, else opens its own tenant-scoped tx.
func (r *UnitRepository) CreateCtx(ctx context.Context, u *propertyDomain.Unit) error {
	return database.InTenantTx(ctx, r.pilotPool, u.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.CreateOnTx(ctx, tx, u)
		})
}

// UpdateCtx is the ctx-only sibling of UpdateOnTx.
func (r *UnitRepository) UpdateCtx(ctx context.Context, u *propertyDomain.Unit) error {
	return database.InTenantTx(ctx, r.pilotPool, u.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.UpdateOnTx(ctx, tx, u)
		})
}

// unitOrDefault mirrors GORM's `default:` tag behavior: GORM omits an empty
// string field that has a default tag, letting the DB default apply. This
// raw-pgx writer sends every column explicitly, so an empty value would be
// written literally — for unit_type/status (both NOT NULL) that stores ” rather
// than the DB default, and for furnishing likewise. Coalescing empty → the
// column's DB default reproduces the GORM-persisted value.
func unitOrDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}
