package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// UnitRepository is the sqlc/pgx implementation of domain.UnitRepository over the
// RLS-fenced pilot pool. property.units is FORCE row-level security; every method
// runs inside database.InTenantTx (enlist-or-open). Writes reuse the primitives in
// unit_pgx_writer.go (CreateOnTx/UpdateOnTx). The legacy import_metadata column
// (no struct field) keeps its DB default.
type UnitRepository struct {
	pilotPool *pgxpool.Pool
}

// NewUnitRepository creates a new pgx-backed unit repository.
func NewUnitRepository(pilotPool *pgxpool.Pool) *UnitRepository {
	return &UnitRepository{pilotPool: pilotPool}
}

// --- shared property-package read helpers ---

// nullableID maps a nullable uuid::text column to *domain.ID (nil on NULL/blank).
func nullableID(ns sql.NullString) (*domain.ID, error) {
	if !ns.Valid || ns.String == "" {
		return nil, nil
	}
	id, err := domain.ParseID(ns.String)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

// moneyPtrFromBytes unmarshals a nullable jsonb Money column into *domain.Money.
func moneyPtrFromBytes(b []byte) *domain.Money {
	if len(b) == 0 {
		return nil
	}
	var m domain.Money
	if err := json.Unmarshal(b, &m); err != nil {
		return nil
	}
	return &m
}

const unitColumns = `id::text, tenant_id::text, created_at, updated_at, version, property_id::text,
	unit_number, unit_type, floor_number, total_area, bedrooms, bathrooms, status,
	current_lease_id::text, owner_id::text, furnishing, market_rent, features, description,
	created_by::text, updated_by::text`

// unitColumnsU is unitColumns qualified with the `u` table alias, for joins.
const unitColumnsU = `u.id::text, u.tenant_id::text, u.created_at, u.updated_at, u.version, u.property_id::text,
	u.unit_number, u.unit_type, u.floor_number, u.total_area, u.bedrooms, u.bathrooms, u.status,
	u.current_lease_id::text, u.owner_id::text, u.furnishing, u.market_rent, u.features, u.description,
	u.created_by::text, u.updated_by::text`

func scanUnit(row pgx.Row) (*propertyDomain.Unit, error) {
	var (
		u                            propertyDomain.Unit
		idStr, tenantIDStr           string
		propertyIDStr, createdByStr  string
		currentLeaseStr, ownerStr    sql.NullString
		updatedByStr                 sql.NullString
		unitType, status, furnishing string
		floorNumber                  *int
		totalArea                    *float64
		marketRent, features         []byte
	)
	if err := row.Scan(&idStr, &tenantIDStr, &u.CreatedAt, &u.UpdatedAt, &u.Version, &propertyIDStr,
		&u.UnitNumber, &unitType, &floorNumber, &totalArea, &u.Bedrooms, &u.Bathrooms, &status,
		&currentLeaseStr, &ownerStr, &furnishing, &marketRent, &features, &u.Description,
		&createdByStr, &updatedByStr); err != nil {
		return nil, err
	}
	var err error
	if u.ID, err = domain.ParseID(idStr); err != nil {
		return nil, err
	}
	if u.TenantID, err = domain.ParseID(tenantIDStr); err != nil {
		return nil, err
	}
	if u.PropertyID, err = domain.ParseID(propertyIDStr); err != nil {
		return nil, err
	}
	if u.CreatedBy, err = domain.ParseID(createdByStr); err != nil {
		return nil, err
	}
	if u.CurrentLeaseID, err = nullableID(currentLeaseStr); err != nil {
		return nil, err
	}
	if u.OwnerID, err = nullableID(ownerStr); err != nil {
		return nil, err
	}
	if u.UpdatedBy, err = nullableID(updatedByStr); err != nil {
		return nil, err
	}
	u.UnitType = propertyDomain.UnitType(unitType)
	u.Status = propertyDomain.UnitStatus(status)
	u.Furnishing = propertyDomain.FurnishingType(furnishing)
	u.FloorNumber = floorNumber
	u.TotalArea = totalArea
	u.MarketRent = moneyPtrFromBytes(marketRent)
	if len(features) > 0 {
		u.Features = json.RawMessage(features)
	}
	return &u, nil
}

func (r *UnitRepository) oneUnit(ctx context.Context, tenant, where string, args ...interface{}) (*propertyDomain.Unit, error) {
	var out *propertyDomain.Unit
	err := database.InTenantTx(ctx, r.pilotPool, tenant, database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		u, e := scanUnit(tx.QueryRow(ctx, "SELECT "+unitColumns+" FROM property.units WHERE "+where, args...))
		if e != nil {
			return e
		}
		out = u
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *UnitRepository) manyUnits(ctx context.Context, tenant, sqlText string, args ...interface{}) ([]propertyDomain.Unit, error) {
	var out []propertyDomain.Unit
	err := database.InTenantTx(ctx, r.pilotPool, tenant, database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := tx.Query(ctx, sqlText, args...)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			u, e := scanUnit(rows)
			if e != nil {
				return e
			}
			out = append(out, *u)
		}
		return rows.Err()
	})
	return out, err
}

func (r *UnitRepository) count(ctx context.Context, tenant, sqlText string, args ...interface{}) (int64, error) {
	var n int64
	err := database.InTenantTx(ctx, r.pilotPool, tenant, database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx, sqlText, args...).Scan(&n)
	})
	return n, err
}

// Save creates or updates a unit (upsert — the domain uses Save for both). Mirrors
// the GORM Save column set via the writer's helpers.
func (r *UnitRepository) Save(ctx context.Context, unit *propertyDomain.Unit) error {
	if unit.ID.IsEmpty() {
		unit.ID = domain.NewID()
	}
	if unit.CreatedAt.IsZero() {
		unit.CreatedAt = time.Now().UTC()
	}
	unit.UpdatedAt = time.Now().UTC()
	marketRent, err := marshalMoneyPtr(unit.MarketRent)
	if err != nil {
		return err
	}
	return database.InTenantTx(ctx, r.pilotPool, unit.TenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		_, e := tx.Exec(ctx, `
			INSERT INTO property.units
				(id, tenant_id, created_at, updated_at, version, property_id, unit_number,
				 unit_type, floor_number, total_area, bedrooms, bathrooms, status,
				 current_lease_id, owner_id, furnishing, market_rent, features, description,
				 created_by, updated_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21)
			ON CONFLICT (id) DO UPDATE SET
				updated_at = EXCLUDED.updated_at, version = EXCLUDED.version,
				property_id = EXCLUDED.property_id, unit_number = EXCLUDED.unit_number,
				unit_type = EXCLUDED.unit_type, floor_number = EXCLUDED.floor_number,
				total_area = EXCLUDED.total_area, bedrooms = EXCLUDED.bedrooms,
				bathrooms = EXCLUDED.bathrooms, status = EXCLUDED.status,
				current_lease_id = EXCLUDED.current_lease_id, owner_id = EXCLUDED.owner_id,
				furnishing = EXCLUDED.furnishing, market_rent = EXCLUDED.market_rent,
				features = EXCLUDED.features, description = EXCLUDED.description,
				updated_by = EXCLUDED.updated_by`,
			unit.ID.String(), unit.TenantID.String(), unit.CreatedAt, unit.UpdatedAt, unit.Version, unit.PropertyID.String(),
			unit.UnitNumber, unitOrDefault(string(unit.UnitType), "apartment"), unit.FloorNumber, unit.TotalArea, unit.Bedrooms, unit.Bathrooms,
			unitOrDefault(string(unit.Status), "available"), idPtrArg(unit.CurrentLeaseID), idPtrArg(unit.OwnerID),
			unitOrDefault(string(unit.Furnishing), "unfurnished"), marketRent, jsonbOrEmpty(unit.Features), unit.Description,
			unit.CreatedBy.String(), idPtrArg(unit.UpdatedBy))
		return e
	})
}

// idPtrArg renders an optional *domain.ID for a nullable uuid column arg.
func idPtrArg(id *domain.ID) interface{} {
	if id == nil || id.IsEmpty() {
		return nil
	}
	return id.String()
}

func (r *UnitRepository) FindByID(ctx context.Context, id domain.ID) (*propertyDomain.Unit, error) {
	return r.oneUnit(ctx, database.TenantFromContext(ctx), "id = $1", id.String())
}

func (r *UnitRepository) FindByPropertyID(ctx context.Context, propertyID domain.ID) ([]propertyDomain.Unit, error) {
	return r.manyUnits(ctx, database.TenantFromContext(ctx),
		"SELECT "+unitColumns+" FROM property.units WHERE property_id = $1 ORDER BY floor_number ASC, unit_number ASC", propertyID.String())
}

func (r *UnitRepository) FindByPropertyAndNumber(ctx context.Context, propertyID domain.ID, unitNumber string) (*propertyDomain.Unit, error) {
	return r.oneUnit(ctx, database.TenantFromContext(ctx), "property_id = $1 AND unit_number = $2", propertyID.String(), unitNumber)
}

func (r *UnitRepository) FindAvailableByPropertyID(ctx context.Context, propertyID domain.ID) ([]propertyDomain.Unit, error) {
	return r.manyUnits(ctx, database.TenantFromContext(ctx),
		"SELECT "+unitColumns+" FROM property.units WHERE property_id = $1 AND status = $2 ORDER BY floor_number ASC, unit_number ASC",
		propertyID.String(), string(propertyDomain.UnitStatusAvailable))
}

func (r *UnitRepository) FindByStatus(ctx context.Context, propertyID domain.ID, status propertyDomain.UnitStatus) ([]propertyDomain.Unit, error) {
	return r.manyUnits(ctx, database.TenantFromContext(ctx),
		"SELECT "+unitColumns+" FROM property.units WHERE property_id = $1 AND status = $2 ORDER BY floor_number ASC, unit_number ASC",
		propertyID.String(), string(status))
}

func (r *UnitRepository) FindByOwnerID(ctx context.Context, ownerID domain.ID) ([]propertyDomain.Unit, error) {
	return r.manyUnits(ctx, database.TenantFromContext(ctx),
		"SELECT "+unitColumns+" FROM property.units WHERE owner_id = $1 ORDER BY property_id ASC, unit_number ASC", ownerID.String())
}

func (r *UnitRepository) UpdateStatus(ctx context.Context, unitID domain.ID, status propertyDomain.UnitStatus, updatedBy domain.ID) error {
	return database.InTenantTx(ctx, r.pilotPool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		_, e := tx.Exec(ctx,
			"UPDATE property.units SET status = $2, updated_at = now(), updated_by = $3, version = version + 1 WHERE id = $1",
			unitID.String(), string(status), updatedBy.String())
		return e
	})
}

func (r *UnitRepository) Delete(ctx context.Context, id domain.ID) error {
	return database.InTenantTx(ctx, r.pilotPool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		_, e := tx.Exec(ctx, "DELETE FROM property.units WHERE id = $1", id.String())
		return e
	})
}

func (r *UnitRepository) CountByPropertyID(ctx context.Context, propertyID domain.ID) (int64, error) {
	return r.count(ctx, database.TenantFromContext(ctx), "SELECT count(*) FROM property.units WHERE property_id = $1", propertyID.String())
}

func (r *UnitRepository) CountAvailableByPropertyID(ctx context.Context, propertyID domain.ID) (int64, error) {
	return r.count(ctx, database.TenantFromContext(ctx),
		"SELECT count(*) FROM property.units WHERE property_id = $1 AND status = $2", propertyID.String(), string(propertyDomain.UnitStatusAvailable))
}

func (r *UnitRepository) CountByPropertyIDAndStatus(ctx context.Context, propertyID domain.ID, status propertyDomain.UnitStatus) (int64, error) {
	return r.count(ctx, database.TenantFromContext(ctx),
		"SELECT count(*) FROM property.units WHERE property_id = $1 AND status = $2", propertyID.String(), string(status))
}

func (r *UnitRepository) ExistsByPropertyAndNumber(ctx context.Context, propertyID domain.ID, unitNumber string) (bool, error) {
	n, err := r.count(ctx, database.TenantFromContext(ctx),
		"SELECT count(*) FROM property.units WHERE property_id = $1 AND unit_number = $2", propertyID.String(), unitNumber)
	return n > 0, err
}

func (r *UnitRepository) CountByTenantID(ctx context.Context, tenantID domain.ID) (int64, error) {
	return r.count(ctx, tenantID.String(), "SELECT count(*) FROM property.units WHERE tenant_id = $1", tenantID.String())
}

func (r *UnitRepository) CountByTenantIDAndStatus(ctx context.Context, tenantID domain.ID, status propertyDomain.UnitStatus) (int64, error) {
	return r.count(ctx, tenantID.String(),
		"SELECT count(*) FROM property.units WHERE tenant_id = $1 AND status = $2", tenantID.String(), string(status))
}

func (r *UnitRepository) CountManagedByTenantID(ctx context.Context, tenantID domain.ID) (int64, error) {
	return r.count(ctx, tenantID.String(), `
		SELECT count(*) FROM property.units u
		JOIN property.properties p ON p.id = u.property_id
		WHERE u.tenant_id = $1 AND p.property_status::text <> ALL($2::text[])`,
		tenantID.String(), excludedPropertyStatusStrings())
}

func (r *UnitRepository) CountManagedByTenantIDAndStatus(ctx context.Context, tenantID domain.ID, status propertyDomain.UnitStatus) (int64, error) {
	return r.count(ctx, tenantID.String(), `
		SELECT count(*) FROM property.units u
		JOIN property.properties p ON p.id = u.property_id
		WHERE u.tenant_id = $1 AND u.status = $2 AND p.property_status::text <> ALL($3::text[])`,
		tenantID.String(), string(status), excludedPropertyStatusStrings())
}

// ListManagedByTenantIDAndStatusPaged returns a page of units (each enriched
// with its property's name/code) with a given status across a tenant's managed
// properties, plus the total matching count — backs the dashboard portfolio
// drill-down (GET /units?status=&page=&limit=). Same "managed" definition as the
// counts (excludes terminated/inactive/sold properties).
func (r *UnitRepository) ListManagedByTenantIDAndStatusPaged(ctx context.Context, tenantID domain.ID, status propertyDomain.UnitStatus, limit, offset int) ([]propertyDomain.UnitWithProperty, int64, error) {
	total, err := r.CountManagedByTenantIDAndStatus(ctx, tenantID, status)
	if err != nil {
		return nil, 0, err
	}

	var out []propertyDomain.UnitWithProperty
	err = database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := tx.Query(ctx, `
			SELECT `+unitColumnsU+`, COALESCE(p.title, ''), COALESCE(p.property_code, '')
			FROM property.units u
			JOIN property.properties p ON p.id = u.property_id
			WHERE u.tenant_id = $1 AND u.status = $2 AND p.property_status::text <> ALL($3::text[])
			ORDER BY p.title ASC, u.unit_number ASC
			LIMIT $4 OFFSET $5`,
			tenantID.String(), string(status), excludedPropertyStatusStrings(), limit, offset)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			item, e := scanUnitWithProperty(rows)
			if e != nil {
				return e
			}
			out = append(out, *item)
		}
		return rows.Err()
	})
	return out, total, err
}

// scanUnitWithProperty scans a unit row joined with its property name/code.
func scanUnitWithProperty(row pgx.Row) (*propertyDomain.UnitWithProperty, error) {
	var (
		u                            propertyDomain.Unit
		idStr, tenantIDStr           string
		propertyIDStr, createdByStr  string
		currentLeaseStr, ownerStr    sql.NullString
		updatedByStr                 sql.NullString
		unitType, status, furnishing string
		floorNumber                  *int
		totalArea                    *float64
		marketRent, features         []byte
		propertyName, propertyCode   string
	)
	if err := row.Scan(&idStr, &tenantIDStr, &u.CreatedAt, &u.UpdatedAt, &u.Version, &propertyIDStr,
		&u.UnitNumber, &unitType, &floorNumber, &totalArea, &u.Bedrooms, &u.Bathrooms, &status,
		&currentLeaseStr, &ownerStr, &furnishing, &marketRent, &features, &u.Description,
		&createdByStr, &updatedByStr, &propertyName, &propertyCode); err != nil {
		return nil, err
	}
	var err error
	if u.ID, err = domain.ParseID(idStr); err != nil {
		return nil, err
	}
	if u.TenantID, err = domain.ParseID(tenantIDStr); err != nil {
		return nil, err
	}
	if u.PropertyID, err = domain.ParseID(propertyIDStr); err != nil {
		return nil, err
	}
	if u.CreatedBy, err = domain.ParseID(createdByStr); err != nil {
		return nil, err
	}
	if u.CurrentLeaseID, err = nullableID(currentLeaseStr); err != nil {
		return nil, err
	}
	if u.OwnerID, err = nullableID(ownerStr); err != nil {
		return nil, err
	}
	if u.UpdatedBy, err = nullableID(updatedByStr); err != nil {
		return nil, err
	}
	u.UnitType = propertyDomain.UnitType(unitType)
	u.Status = propertyDomain.UnitStatus(status)
	u.Furnishing = propertyDomain.FurnishingType(furnishing)
	u.FloorNumber = floorNumber
	u.TotalArea = totalArea
	u.MarketRent = moneyPtrFromBytes(marketRent)
	if len(features) > 0 {
		u.Features = json.RawMessage(features)
	}
	return &propertyDomain.UnitWithProperty{Unit: u, PropertyName: propertyName, PropertyCode: propertyCode}, nil
}

// excludedPropertyStatuses lists property statuses that should not be counted as managed.
var excludedPropertyStatuses = []propertyDomain.PropertyStatus{
	propertyDomain.PropertyStatusTerminated,
	propertyDomain.PropertyStatusInactive,
	propertyDomain.PropertyStatusSold,
}

func excludedPropertyStatusStrings() []string {
	out := make([]string, len(excludedPropertyStatuses))
	for i, s := range excludedPropertyStatuses {
		out[i] = string(s)
	}
	return out
}

// Ensure UnitRepository implements the interface
var _ propertyDomain.UnitRepository = (*UnitRepository)(nil)
