package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	propertyDomain "maagi/internal/modules/property/domain"
	propertydb "maagi/internal/modules/property/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
)

// property_pgx_reader.go — pgx read path for PropertyRepository. The wide
// property.properties row is scanned by sqlc (propertydb.PropertyProperty) and
// mapped to the domain here; association preloads (images/documents/units) and
// the dynamic/aggregate queries live in property_repository.go.

// ---- pgtype → domain converters ----

func ppID(u pgtype.UUID) domain.ID {
	if !u.Valid {
		return domain.ID{}
	}
	id, err := domain.ParseID(uuid.UUID(u.Bytes).String())
	if err != nil {
		return domain.ID{}
	}
	return id
}

func ppIDPtr(u pgtype.UUID) *domain.ID {
	if !u.Valid {
		return nil
	}
	id := ppID(u)
	return &id
}

// ppToUUID maps a domain.ID to a pgtype.UUID for sqlc param binding.
func ppToUUID(id domain.ID) pgtype.UUID {
	var out pgtype.UUID
	u, err := uuid.Parse(id.String())
	if err != nil {
		return out
	}
	out.Bytes = u
	out.Valid = true
	return out
}

func ppText(t pgtype.Text) string {
	if !t.Valid {
		return ""
	}
	return t.String
}

func ppTextPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	s := t.String
	return &s
}

func ppInt(i pgtype.Int4) int {
	if !i.Valid {
		return 0
	}
	return int(i.Int32)
}

func ppIntPtr(i pgtype.Int4) *int {
	if !i.Valid {
		return nil
	}
	v := int(i.Int32)
	return &v
}

func ppBool(b pgtype.Bool) bool {
	return b.Valid && b.Bool
}

func ppTsPtr(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time
	return &v
}

func ppTsVal(t pgtype.Timestamptz) time.Time {
	if !t.Valid {
		return time.Time{}
	}
	return t.Time
}

func ppTimestampPtr(t pgtype.Timestamp) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time
	return &v
}

func ppDatePtr(t pgtype.Date) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time
	return &v
}

func ppNumF(n pgtype.Numeric) float64 {
	if !n.Valid {
		return 0
	}
	f, err := n.Float64Value()
	if err != nil || !f.Valid {
		return 0
	}
	return f.Float64
}

func ppNumFPtr(n pgtype.Numeric) *float64 {
	if !n.Valid {
		return nil
	}
	v := ppNumF(n)
	return &v
}

func ppJSON(b []byte) json.RawMessage {
	if len(b) == 0 {
		return nil
	}
	return json.RawMessage(b)
}

// ---- row → domain ----

func propertyToDomain(m propertydb.PropertyProperty) (*propertyDomain.Property, error) {
	p := &propertyDomain.Property{
		Title:              m.Title,
		Description:        ppText(m.Description),
		PropertyType:       propertyDomain.PropertyType(m.PropertyType),
		PropertyStatus:     propertyDomain.PropertyStatus(m.PropertyStatus.PropertyPropertyStatus),
		Neighborhood:       ppText(m.Neighborhood),
		City:               m.City,
		Region:             ppText(m.Region),
		Country:            m.Country,
		Municipality:       ppText(m.Municipality),
		Department:         ppText(m.Department),
		District:           ppText(m.District),
		Estate:             ppText(m.Estate),
		LotNumber:          ppText(m.LotNumber),
		Section:            ppText(m.Section),
		Parcel:             ppText(m.Parcel),
		Block:              ppText(m.Block),
		LandRegistryRef:    ppText(m.LandRegistryRef),
		AddressDescription: ppText(m.AddressDescription),
		PlusCode:           ppText(m.PlusCode),
		What3Words:         ppText(m.What3words),
		LocationData:       ppJSON(m.LocationData),
		ImportMetadata:     ppJSON(m.ImportMetadata),
		PropertyCode:       ppTextPtr(m.PropertyCode),
		OwnerID:            ppID(m.OwnerID),
		ManagerID:          ppIDPtr(m.ManagerID),
		IsMultiUnit:        ppBool(m.IsMultiUnit),
		TotalUnits:         ppIntPtr(m.TotalUnits),
		OwnershipModel:     propertyDomain.OwnershipModel(ppText(m.OwnershipModel)),
		PurchasePrice:      moneyPtrFromBytes(m.PurchasePrice),
		CurrentValue:       moneyPtrFromBytes(m.CurrentValue),
		LastInspectionAt:   ppTimestampPtr(m.LastInspectionAt),
	}
	// AggregateRoot / Entity promoted fields.
	p.ID = ppID(m.ID)
	p.TenantID = ppID(m.TenantID)
	p.CreatedAt = ppTsVal(m.CreatedAt)
	p.UpdatedAt = ppTsVal(m.UpdatedAt)
	p.CreatedBy = ppID(m.CreatedBy)
	p.UpdatedBy = ppID(m.UpdatedBy)

	if v := int(m.PropertyCodeVersion); m.PropertyCode.Valid {
		p.PropertyCodeVersion = &v
	}

	// GPS — nil when both coordinates are NULL.
	if m.Latitude.Valid || m.Longitude.Valid {
		p.GPS = &propertyDomain.GPSCoordinates{Latitude: ppNumF(m.Latitude), Longitude: ppNumF(m.Longitude)}
	}

	// Characteristics (embedded + nested Utilities).
	p.Characteristics = propertyDomain.PropertyCharacteristics{
		TotalArea:     ppNumF(m.TotalArea),
		LivingArea:    ppNumFPtr(m.LivingArea),
		LandArea:      ppNumFPtr(m.LandArea),
		Bedrooms:      ppInt(m.Bedrooms),
		Bathrooms:     ppInt(m.Bathrooms),
		Floors:        ppInt(m.Floors),
		ParkingSpaces: ppInt(m.ParkingSpaces),
		YearBuilt:     ppIntPtr(m.YearBuilt),
		Condition:     propertyDomain.PropertyCondition(ppText(m.Condition)),
		Furnishing:    propertyDomain.FurnishingType(ppText(m.Furnishing)),
		Utilities: propertyDomain.PropertyUtilities{
			Electricity:     ppBool(m.UtilitiesElectricity),
			Water:           ppBool(m.UtilitiesWater),
			Gas:             ppBool(m.UtilitiesGas),
			Internet:        ppBool(m.UtilitiesInternet),
			CableTV:         ppBool(m.UtilitiesCableTv),
			WasteCollection: ppBool(m.UtilitiesWasteCollection),
		},
	}
	if len(m.Features) > 0 {
		if err := json.Unmarshal(m.Features, &p.Characteristics.Features); err != nil {
			return nil, err
		}
	}

	// Address jsonb.
	if len(m.Address) > 0 {
		if err := json.Unmarshal(m.Address, &p.Address); err != nil {
			return nil, err
		}
	}

	// LegalInfo (embedded).
	p.LegalInfo = propertyDomain.PropertyLegalInfo{
		TitleDeedNumber:   ppText(m.TitleDeedNumber),
		TitleDeedDate:     ppDatePtr(m.TitleDeedDate),
		LandCertificate:   ppText(m.LandCertificate),
		TaxID:             ppText(m.TaxID),
		ZoningType:        ppText(m.ZoningType),
		BuildingPermit:    ppText(m.BuildingPermit),
		ComplianceStatus:  ppText(m.ComplianceStatus),
		LegalRestrictions: ppJSON(m.LegalRestrictions),
	}

	return p, nil
}

// ---- association loaders (batch by property IDs, same tx) ----

const propertyImageColumns = `id::text, tenant_id::text, property_id::text, image_type, COALESCE(title,''),
	COALESCE(description,''), file_name, file_size, image_url, COALESCE(thumbnail_url,''), width, height,
	is_primary, sort_order, uploaded_by::text, uploaded_at, file_id::text, is_active,
	created_at, updated_at, created_by::text, updated_by::text`

func scanPropertyImage(rows pgx.Rows) (propertyDomain.PropertyImage, error) {
	var (
		img                               propertyDomain.PropertyImage
		idStr, tenantIDStr, propertyIDStr string
		uploadedByStr, createdByStr       string
		imageType                         string
		fileIDStr, updatedByStr           sql.NullString
	)
	if err := rows.Scan(&idStr, &tenantIDStr, &propertyIDStr, &imageType, &img.Title,
		&img.Description, &img.FileName, &img.FileSize, &img.ImageURL, &img.ThumbnailURL, &img.Width, &img.Height,
		&img.IsPrimary, &img.SortOrder, &uploadedByStr, &img.UploadedAt, &fileIDStr, &img.IsActive,
		&img.CreatedAt, &img.UpdatedAt, &createdByStr, &updatedByStr); err != nil {
		return img, err
	}
	var err error
	if img.ID, err = domain.ParseID(idStr); err != nil {
		return img, err
	}
	if img.TenantID, err = domain.ParseID(tenantIDStr); err != nil {
		return img, err
	}
	if img.PropertyID, err = domain.ParseID(propertyIDStr); err != nil {
		return img, err
	}
	if img.UploadedBy, err = domain.ParseID(uploadedByStr); err != nil {
		return img, err
	}
	if img.CreatedBy, err = domain.ParseID(createdByStr); err != nil {
		return img, err
	}
	if updatedBy, e := nullableID(updatedByStr); e == nil && updatedBy != nil {
		img.UpdatedBy = *updatedBy
	}
	if img.FileID, err = nullableID(fileIDStr); err != nil {
		return img, err
	}
	img.ImageType = propertyDomain.ImageType(imageType)
	return img, nil
}

func loadImages(ctx context.Context, tx pgx.Tx, propertyID domain.ID) ([]propertyDomain.PropertyImage, error) {
	rows, err := tx.Query(ctx, "SELECT "+propertyImageColumns+" FROM property.property_images WHERE property_id = $1 ORDER BY sort_order ASC, created_at ASC", propertyID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []propertyDomain.PropertyImage
	for rows.Next() {
		img, e := scanPropertyImage(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, img)
	}
	return out, rows.Err()
}

const propertyDocumentColumns = `id::text, tenant_id::text, property_id::text, document_type, title,
	file_name, file_size, COALESCE(mime_type,''), file_url, uploaded_by::text, uploaded_at, expires_at,
	is_verified, verified_by::text, verified_at, created_at, updated_at, created_by::text, updated_by::text`

func scanPropertyDocument(rows pgx.Rows) (propertyDomain.PropertyDocument, error) {
	var (
		doc                               propertyDomain.PropertyDocument
		idStr, tenantIDStr, propertyIDStr string
		uploadedByStr, createdByStr       string
		documentType                      string
		verifiedByStr, updatedByStr       sql.NullString
	)
	if err := rows.Scan(&idStr, &tenantIDStr, &propertyIDStr, &documentType, &doc.Title,
		&doc.FileName, &doc.FileSize, &doc.MimeType, &doc.FileURL, &uploadedByStr, &doc.UploadedAt, &doc.ExpiresAt,
		&doc.IsVerified, &verifiedByStr, &doc.VerifiedAt, &doc.CreatedAt, &doc.UpdatedAt, &createdByStr, &updatedByStr); err != nil {
		return doc, err
	}
	var err error
	if doc.ID, err = domain.ParseID(idStr); err != nil {
		return doc, err
	}
	if doc.TenantID, err = domain.ParseID(tenantIDStr); err != nil {
		return doc, err
	}
	if doc.PropertyID, err = domain.ParseID(propertyIDStr); err != nil {
		return doc, err
	}
	if doc.UploadedBy, err = domain.ParseID(uploadedByStr); err != nil {
		return doc, err
	}
	if doc.CreatedBy, err = domain.ParseID(createdByStr); err != nil {
		return doc, err
	}
	if updatedBy, e := nullableID(updatedByStr); e == nil && updatedBy != nil {
		doc.UpdatedBy = *updatedBy
	}
	if doc.VerifiedBy, err = nullableID(verifiedByStr); err != nil {
		return doc, err
	}
	doc.DocumentType = propertyDomain.DocumentType(documentType)
	return doc, nil
}

func loadDocuments(ctx context.Context, tx pgx.Tx, propertyID domain.ID) ([]propertyDomain.PropertyDocument, error) {
	rows, err := tx.Query(ctx, "SELECT "+propertyDocumentColumns+" FROM property.property_documents WHERE property_id = $1 ORDER BY created_at ASC", propertyID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []propertyDomain.PropertyDocument
	for rows.Next() {
		doc, e := scanPropertyDocument(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, doc)
	}
	return out, rows.Err()
}

func loadUnits(ctx context.Context, tx pgx.Tx, propertyID domain.ID) ([]propertyDomain.Unit, error) {
	rows, err := tx.Query(ctx, "SELECT "+unitColumns+" FROM property.units WHERE property_id = $1 ORDER BY floor_number ASC, unit_number ASC", propertyID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []propertyDomain.Unit
	for rows.Next() {
		u, e := scanUnit(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, *u)
	}
	return out, rows.Err()
}
