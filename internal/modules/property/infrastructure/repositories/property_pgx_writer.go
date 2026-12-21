package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	propertyDomain "maagi/internal/modules/property/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// property_pgx_writer.go — ADDITIVE pgx write primitives for PropertyRepository,
// added ALONGSIDE the GORM Create/Save in property_repository.go (untouched). No
// caller is flipped in this stage; these are dormant primitives.
//
// They let a property write enlist in a caller's pgx unit-of-work (via
// database.InTenantTx, which reuses an ambient pgx tx from ctx) so that a pgx
// write in another module can see the property it FK-references. Raw pgx (not
// sqlc) mirrors the engagement/expense/disbursement writers and keeps the
// property module free of new sqlc scaffolding for these tables.
//
// Column parity: the INSERT/UPDATE write the SAME columns GORM persists for the
// Property aggregate. Notably `version` is embedded on domain.AggregateRoot with
// a gorm:"-" tag, so GORM never persists it — this writer omits it too (the DB
// default of 0 applies). location_data/import_metadata carry a GORM
// default:'{}' tag, so an empty value defaults to '{}' here to match GORM;
// legal_restrictions has no default tag, so an empty value is written as NULL.

// CreateOnTx inserts a new property on a pgx transaction. Mirrors the GORM
// Create's column set (single INSERT only — the GORM path's owner.property_owners
// side-effect is intentionally NOT reproduced here; the caller owns that).
// created_at/updated_at are stamped if zero (GORM relied on autoCreateTime).
func (r *PropertyRepository) CreateOnTx(ctx context.Context, tx pgx.Tx, p *propertyDomain.Property) error {
	now := time.Now().UTC()
	if p.CreatedAt.IsZero() {
		p.CreatedAt = now
	}
	if p.UpdatedAt.IsZero() {
		p.UpdatedAt = now
	}

	cols, args, err := propertyColumnsAndArgs(p, true)
	if err != nil {
		return err
	}

	placeholders := make([]string, len(args))
	for i := range args {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
	}
	q := fmt.Sprintf(
		"INSERT INTO property.properties (%s) VALUES (%s)",
		strings.Join(cols, ", "),
		strings.Join(placeholders, ", "),
	)
	if _, err := tx.Exec(ctx, q, args...); err != nil {
		return fmt.Errorf("create property (pgx): %w", err)
	}
	return nil
}

// UpdateOnTx persists changes to an existing property on a pgx transaction,
// scoped by id AND tenant_id (RLS also scopes tenant). Mirrors the GORM Save's
// mutable column set (id/tenant_id/created_at/created_by excluded) and stamps
// updated_at, matching autoUpdateTime.
func (r *PropertyRepository) UpdateOnTx(ctx context.Context, tx pgx.Tx, p *propertyDomain.Property) error {
	p.UpdatedAt = time.Now().UTC()

	cols, args, err := propertyColumnsAndArgs(p, false)
	if err != nil {
		return err
	}

	// $1 is reserved for id (WHERE); mutable columns start at $2; tenant_id last.
	setClauses := make([]string, len(cols))
	for i, c := range cols {
		setClauses[i] = fmt.Sprintf("%s = $%d", c, i+2)
	}
	q := fmt.Sprintf(
		"UPDATE property.properties SET %s WHERE id = $1 AND tenant_id = $%d",
		strings.Join(setClauses, ", "),
		len(args)+2,
	)
	execArgs := make([]interface{}, 0, len(args)+2)
	execArgs = append(execArgs, p.ID.String())
	execArgs = append(execArgs, args...)
	execArgs = append(execArgs, p.TenantID.String())

	ct, err := tx.Exec(ctx, q, execArgs...)
	if err != nil {
		return fmt.Errorf("update property (pgx): %w", err)
	}
	if ct.RowsAffected() == 0 {
		return sharedDomain.NewNotFoundError("Property", p.ID.String())
	}
	return nil
}

// CreateCtx is the ctx-only sibling of CreateOnTx: it composes into a caller's
// ambient pgx tx when present, else opens its own tenant-scoped tx.
func (r *PropertyRepository) CreateCtx(ctx context.Context, p *propertyDomain.Property) error {
	return database.InTenantTx(ctx, r.pilotPool, p.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.CreateOnTx(ctx, tx, p)
		})
}

// UpdateCtx is the ctx-only sibling of UpdateOnTx.
func (r *PropertyRepository) UpdateCtx(ctx context.Context, p *propertyDomain.Property) error {
	return database.InTenantTx(ctx, r.pilotPool, p.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.UpdateOnTx(ctx, tx, p)
		})
}

// persistPropertyChildren upserts the property's Documents and Images, mirroring
// GORM's cascade-save-associations on Create/Save. Called inside the property
// write tx. Rows are keyed by id (ON CONFLICT DO UPDATE) so re-saving is
// idempotent. Child PropertyID is assumed already set (AddDocument/AddImage set it).
func persistPropertyChildren(ctx context.Context, tx pgx.Tx, p *propertyDomain.Property) error {
	now := time.Now().UTC()
	for i := range p.Documents {
		d := &p.Documents[i]
		if d.PropertyID.IsEmpty() {
			d.PropertyID = p.ID
		}
		if d.CreatedAt.IsZero() {
			d.CreatedAt = now
		}
		d.UpdatedAt = now
		if _, err := tx.Exec(ctx, `
			INSERT INTO property.property_documents
				(id, tenant_id, property_id, document_type, title, file_name, file_size, mime_type,
				 file_url, uploaded_by, uploaded_at, expires_at, is_verified, verified_by, verified_at,
				 created_at, updated_at, created_by, updated_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19)
			ON CONFLICT (id) DO UPDATE SET
				document_type = EXCLUDED.document_type, title = EXCLUDED.title,
				file_name = EXCLUDED.file_name, file_size = EXCLUDED.file_size,
				mime_type = EXCLUDED.mime_type, file_url = EXCLUDED.file_url,
				uploaded_by = EXCLUDED.uploaded_by, uploaded_at = EXCLUDED.uploaded_at,
				expires_at = EXCLUDED.expires_at, is_verified = EXCLUDED.is_verified,
				verified_by = EXCLUDED.verified_by, verified_at = EXCLUDED.verified_at,
				updated_at = EXCLUDED.updated_at, updated_by = EXCLUDED.updated_by`,
			d.ID.String(), d.TenantID.String(), d.PropertyID.String(), string(d.DocumentType), d.Title,
			d.FileName, d.FileSize, d.MimeType, d.FileURL, d.UploadedBy.String(), d.UploadedAt, d.ExpiresAt,
			d.IsVerified, idPtrArg(d.VerifiedBy), d.VerifiedAt, d.CreatedAt, d.UpdatedAt,
			d.CreatedBy.String(), idValOrNil(d.UpdatedBy)); err != nil {
			return fmt.Errorf("persist property document: %w", err)
		}
	}
	for i := range p.Images {
		img := &p.Images[i]
		if img.PropertyID.IsEmpty() {
			img.PropertyID = p.ID
		}
		if img.CreatedAt.IsZero() {
			img.CreatedAt = now
		}
		img.UpdatedAt = now
		if _, err := tx.Exec(ctx, `
			INSERT INTO property.property_images
				(id, tenant_id, property_id, image_type, title, description, file_name, file_size,
				 image_url, thumbnail_url, width, height, is_primary, sort_order, uploaded_by, uploaded_at,
				 file_id, is_active, created_at, updated_at, created_by, updated_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22)
			ON CONFLICT (id) DO UPDATE SET
				image_type = EXCLUDED.image_type, title = EXCLUDED.title,
				description = EXCLUDED.description, file_name = EXCLUDED.file_name,
				file_size = EXCLUDED.file_size, image_url = EXCLUDED.image_url,
				thumbnail_url = EXCLUDED.thumbnail_url, width = EXCLUDED.width, height = EXCLUDED.height,
				is_primary = EXCLUDED.is_primary, sort_order = EXCLUDED.sort_order,
				uploaded_by = EXCLUDED.uploaded_by, uploaded_at = EXCLUDED.uploaded_at,
				file_id = EXCLUDED.file_id, is_active = EXCLUDED.is_active,
				updated_at = EXCLUDED.updated_at, updated_by = EXCLUDED.updated_by`,
			img.ID.String(), img.TenantID.String(), img.PropertyID.String(), string(img.ImageType), img.Title,
			img.Description, img.FileName, img.FileSize, img.ImageURL, img.ThumbnailURL, img.Width, img.Height,
			img.IsPrimary, img.SortOrder, img.UploadedBy.String(), img.UploadedAt, idPtrArg(img.FileID), img.IsActive,
			img.CreatedAt, img.UpdatedAt, img.CreatedBy.String(), idValOrNil(img.UpdatedBy)); err != nil {
			return fmt.Errorf("persist property image: %w", err)
		}
	}
	return nil
}

// idValOrNil renders a value-typed domain.ID for a nullable uuid column (NULL when empty).
func idValOrNil(id sharedDomain.ID) interface{} {
	if id.IsEmpty() {
		return nil
	}
	return id.String()
}

// propertyColumnsAndArgs builds the ordered column list and matching arg slice
// for the property write. When includeIdentity is true (INSERT), it prepends the
// immutable identity/audit columns (id, tenant_id, created_by, created_at); for
// UPDATE those are excluded (id/tenant_id go in the WHERE, created_by/created_at
// are immutable). Column order between the two paths is otherwise identical.
func propertyColumnsAndArgs(p *propertyDomain.Property, includeIdentity bool) ([]string, []interface{}, error) {
	addrJSON, err := json.Marshal(p.Address)
	if err != nil {
		return nil, nil, fmt.Errorf("marshal property address: %w", err)
	}
	featuresJSON, err := json.Marshal(p.Characteristics.Features)
	if err != nil {
		return nil, nil, fmt.Errorf("marshal property features: %w", err)
	}
	purchasePrice, err := marshalMoneyPtr(p.PurchasePrice)
	if err != nil {
		return nil, nil, fmt.Errorf("marshal purchase_price: %w", err)
	}
	currentValue, err := marshalMoneyPtr(p.CurrentValue)
	if err != nil {
		return nil, nil, fmt.Errorf("marshal current_value: %w", err)
	}

	var latitude, longitude interface{}
	if p.GPS != nil {
		latitude = p.GPS.Latitude
		longitude = p.GPS.Longitude
	}

	var managerID interface{}
	if p.ManagerID != nil && !p.ManagerID.IsEmpty() {
		managerID = p.ManagerID.String()
	}

	updatedBy := p.UpdatedBy
	if updatedBy.IsEmpty() {
		updatedBy = p.CreatedBy
	}

	cols := make([]string, 0, 66)
	args := make([]interface{}, 0, 66)
	add := func(col string, val interface{}) {
		cols = append(cols, col)
		args = append(args, val)
	}

	if includeIdentity {
		add("id", p.ID.String())
		add("tenant_id", p.TenantID.String())
	}
	add("title", p.Title)
	add("description", p.Description)
	add("property_type", string(p.PropertyType))
	add("property_status", propertyOrDefault(string(p.PropertyStatus), "available"))
	add("address", addrJSON)
	add("neighborhood", p.Neighborhood)
	add("city", p.City)
	add("region", p.Region)
	add("country", p.Country)
	add("latitude", latitude)
	add("longitude", longitude)
	add("total_area", p.Characteristics.TotalArea)
	add("living_area", p.Characteristics.LivingArea)
	add("land_area", p.Characteristics.LandArea)
	add("bedrooms", p.Characteristics.Bedrooms)
	add("bathrooms", p.Characteristics.Bathrooms)
	add("floors", p.Characteristics.Floors)
	add("parking_spaces", p.Characteristics.ParkingSpaces)
	add("year_built", p.Characteristics.YearBuilt)
	add("condition", propertyOrDefault(string(p.Characteristics.Condition), "good"))
	add("furnishing", propertyOrDefault(string(p.Characteristics.Furnishing), "unfurnished"))
	add("features", featuresJSON)
	add("utilities_electricity", p.Characteristics.Utilities.Electricity)
	add("utilities_water", p.Characteristics.Utilities.Water)
	add("utilities_gas", p.Characteristics.Utilities.Gas)
	add("utilities_internet", p.Characteristics.Utilities.Internet)
	add("utilities_cable_tv", p.Characteristics.Utilities.CableTV)
	add("utilities_waste_collection", p.Characteristics.Utilities.WasteCollection)
	add("owner_id", idValOrNil(p.OwnerID))
	add("manager_id", managerID)
	add("purchase_price", purchasePrice)
	add("current_value", currentValue)
	if includeIdentity {
		add("created_by", p.CreatedBy.String())
	}
	add("updated_by", updatedBy.String())
	if includeIdentity {
		add("created_at", p.CreatedAt)
	}
	add("updated_at", p.UpdatedAt)
	add("title_deed_number", p.LegalInfo.TitleDeedNumber)
	add("title_deed_date", p.LegalInfo.TitleDeedDate)
	add("land_certificate", p.LegalInfo.LandCertificate)
	add("tax_id", p.LegalInfo.TaxID)
	add("zoning_type", p.LegalInfo.ZoningType)
	add("building_permit", p.LegalInfo.BuildingPermit)
	add("compliance_status", p.LegalInfo.ComplianceStatus)
	add("legal_restrictions", jsonbOrNil(p.LegalInfo.LegalRestrictions))
	add("last_inspection_at", p.LastInspectionAt)
	add("property_code", p.PropertyCode)
	add("property_code_version", p.PropertyCodeVersion)
	add("municipality", p.Municipality)
	add("department", p.Department)
	add("district", p.District)
	add("estate", p.Estate)
	add("lot_number", p.LotNumber)
	add("section", p.Section)
	add("parcel", p.Parcel)
	add("block", p.Block)
	add("land_registry_ref", p.LandRegistryRef)
	add("address_description", p.AddressDescription)
	add("plus_code", p.PlusCode)
	add("what3words", p.What3Words)
	add("landmark", p.Landmark)
	add("virtual_tour_url", p.VirtualTourURL)
	add("location_data", jsonbOrEmpty(p.LocationData))
	add("import_metadata", jsonbOrEmpty(p.ImportMetadata))
	add("is_multi_unit", p.IsMultiUnit)
	add("total_units", p.TotalUnits)
	add("ownership_model", propertyOrDefault(string(p.OwnershipModel), "single_owner"))

	return cols, args, nil
}

// propertyOrDefault mirrors GORM's `default:` tag behavior: GORM omits an empty
// string field that has a default tag, letting the DB default apply. This raw-pgx
// writer sends every column explicitly, so an empty value would be written
// literally. For property_status (enum property.property_status) and
// ownership_model (CHECK properties_ownership_model_check) an empty ” is not a
// valid value and would fail (invalid enum literal / CHECK violation); for
// condition/furnishing it would store ” instead of the DB default. Coalescing
// empty → the column's DB default reproduces the GORM-persisted value.
func propertyOrDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

// marshalMoneyPtr renders a nullable *Money for a jsonb column: nil → NULL,
// otherwise json.Marshal (matching domain.Money's Value()).
func marshalMoneyPtr(m *sharedDomain.Money) (interface{}, error) {
	if m == nil {
		return nil, nil
	}
	b, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	return b, nil
}

// jsonbOrEmpty renders a json.RawMessage for a jsonb column that carries a
// GORM default:'{}' tag, defaulting empty/nil to '{}'.
func jsonbOrEmpty(j json.RawMessage) []byte {
	if len(j) == 0 {
		return []byte("{}")
	}
	return []byte(j)
}

// jsonbOrNil renders a json.RawMessage for a nullable jsonb column with no GORM
// default, matching GORM by writing NULL when empty.
func jsonbOrNil(j json.RawMessage) interface{} {
	if len(j) == 0 {
		return nil
	}
	return []byte(j)
}
