package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/owner/application/interfaces"
	ownerDomain "maagi/internal/modules/owner/domain"
	ownerdb "maagi/internal/modules/owner/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/database/pgconv"
	"maagi/internal/shared/searchsql"
)

// owner_repository.go — pgx implementation of the owner repository (owner
// GORM-exit Phase 2, owner-core). Owner CRUD + lookups run on the RLS-fenced
// pgx pilot pool via database.RunInTenantTx. Owner Create/Update reuse the
// CreateCtx/UpdateCtx primitives in owner_pgx_writer.go. Property-ownership
// methods delegate to the pgx PropertyOwnerRepository (owner.property_owners).
//
// Three legacy method groups return domain.ErrNotSupported rather than being
// ported: bank accounts (owner-scoped path used financial.bank_accounts, which
// has no owner_id — superseded by the owner_financial_accounts path), and
// insurance/document (owner.insurances / owner.documents were never created).
// All three errored at runtime with swallowed errors before the exit; the typed
// error is the honest equivalent. See the ErrNotSupported doc in the domain.
type ownerRepository struct {
	pilotPool *pgxpool.Pool
}

// NewOwnerRepository creates a new pgx-based owner repository.
func NewOwnerRepository(pilotPool *pgxpool.Pool) ownerDomain.OwnerRepository {
	return &ownerRepository{pilotPool: pilotPool}
}

func (r *ownerRepository) tx(ctx context.Context, tenantID domain.ID, fn func(ctx context.Context, tx pgx.Tx) error) error {
	ctx = database.ContextWithTenant(ctx, tenantID.String())
	return database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx), fn)
}

func (r *ownerRepository) ctxTx(ctx context.Context, fn func(ctx context.Context, tx pgx.Tx) error) error {
	return database.InTenantTx(ctx, r.pilotPool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx), fn)
}

// ownerColumns is the 41-column projection (aliased `o`) mirroring the writer's
// INSERT in owner_pgx_writer.go; nullable text is COALESCEd so pgx scans into string.
const ownerColumns = `
	o.id, o.tenant_id, o.created_by, o.updated_by, COALESCE(o.created_at,now()), COALESCE(o.updated_at,now()), COALESCE(o.version,0),
	COALESCE(o.first_name,''), COALESCE(o.last_name,''), COALESCE(o.company_name,''), COALESCE(o.manager_name,''), COALESCE(o.salutation,''), COALESCE(o.manager_salutation,''), COALESCE(o.legal_form,''), o.postal_address, COALESCE(o.display_name,''),
	o.email, COALESCE(o.phone,''), COALESCE(o.secondary_phone,''), COALESCE(o.original_email,''), COALESCE(o.email_is_synthetic,false),
	o.owner_code, o.owner_code_version,
	COALESCE(o.owner_type,''), COALESCE(o.status,'active'), COALESCE(o.verification_status,'pending'), COALESCE(o.id_verification_status,'pending'),
	o.user_id, COALESCE(o.invitation_status,'none'), COALESCE(o.profession,''), COALESCE(o.nationality,''), o.date_of_birth, COALESCE(o.place_of_birth,''),
	o.passport_number_encrypted, o.national_id_encrypted, o.tax_id_encrypted, o.identity_key_version,
	COALESCE(o.address_street,''), COALESCE(o.address_city,''), COALESCE(o.address_postal_code,''), COALESCE(o.address_country,''),
	COALESCE(o.tax_management_preference,'agency'), COALESCE(o.default_commission_type,'percentage'), COALESCE(o.default_commission_value,0),
	COALESCE(o.metadata,'{}'::jsonb)`

func scanOwner(row pgx.Row) (*ownerDomain.Owner, error) {
	var (
		o                  ownerDomain.Owner
		updatedBy          *string
		ownerCode          *string
		ownerCodeVersion   *int
		userID             *string
		dob                *time.Time
		identityKeyVersion *int
		postalAddress      []byte
	)
	if err := row.Scan(
		&o.ID, &o.TenantID, &o.CreatedBy, &updatedBy, &o.CreatedAt, &o.UpdatedAt, &o.Version,
		&o.FirstName, &o.LastName, &o.CompanyName, &o.ManagerName, &o.Salutation, &o.ManagerSalutation, &o.LegalForm, &postalAddress, &o.DisplayName,
		&o.Email, &o.Phone, &o.SecondaryPhone, &o.OriginalEmail, &o.EmailIsSynthetic,
		&ownerCode, &ownerCodeVersion,
		&o.OwnerType, &o.Status, &o.VerificationStatus, &o.IDVerificationStatus,
		&userID, &o.InvitationStatus, &o.Profession, &o.Nationality, &dob, &o.PlaceOfBirth,
		&o.PassportNumberEncrypted, &o.NationalIDEncrypted, &o.TaxIDEncrypted, &identityKeyVersion,
		&o.AddressStreet, &o.AddressCity, &o.AddressPostalCode, &o.AddressCountry,
		&o.TaxManagementPreference, &o.DefaultCommissionType, &o.DefaultCommissionValue,
		&o.Metadata,
	); err != nil {
		return nil, err
	}
	o.OwnerCode = ownerCode
	o.OwnerCodeVersion = ownerCodeVersion
	o.IdentityKeyVersion = identityKeyVersion
	if updatedBy != nil && *updatedBy != "" {
		if id, err := domain.ParseID(*updatedBy); err == nil {
			o.UpdatedBy = id
		}
	}
	if userID != nil && *userID != "" {
		if id, err := domain.ParseID(*userID); err == nil {
			o.UserID = &id
		}
	}
	o.DateOfBirth = dob
	o.PostalAddress = decodePostalAddress(postalAddress)
	return &o, nil
}

// decodePostalAddress reads a stored postal address (nil when none or unreadable).
func decodePostalAddress(raw []byte) *domain.PostalAddress {
	if len(raw) == 0 {
		return nil
	}
	var a domain.PostalAddress
	if err := json.Unmarshal(raw, &a); err != nil || a.IsEmpty() {
		return nil
	}
	return &a
}

// encodePostalAddress stores a postal address (nil when none).
func encodePostalAddress(a *domain.PostalAddress) []byte {
	if a.IsEmpty() {
		return nil
	}
	raw, _ := json.Marshal(a)
	return raw
}

// ownerFromRow maps a sqlc owner row to the domain aggregate. All static read
// queries share this (COALESCEd) projection, so their Row types are converted to
// GetOwnerByIDRow before mapping. PropertiesCount is enriched by the caller.
func ownerFromRow(r ownerdb.GetOwnerByIDRow) *ownerDomain.Owner {
	o := &ownerDomain.Owner{
		Version:                 int(r.Version),
		FirstName:               r.FirstName,
		LastName:                r.LastName,
		CompanyName:             r.CompanyName,
		ManagerName:             r.ManagerName,
		Salutation:              r.Salutation,
		ManagerSalutation:       r.ManagerSalutation,
		LegalForm:               r.LegalForm,
		PostalAddress:           decodePostalAddress(r.PostalAddress),
		DisplayName:             r.DisplayName,
		Email:                   r.Email,
		Phone:                   r.Phone,
		SecondaryPhone:          r.SecondaryPhone,
		OriginalEmail:           r.OriginalEmail,
		EmailIsSynthetic:        r.EmailIsSynthetic,
		OwnerType:               r.OwnerType,
		Status:                  r.Status,
		VerificationStatus:      r.VerificationStatus,
		IDVerificationStatus:    r.IDVerificationStatus,
		InvitationStatus:        r.InvitationStatus,
		Profession:              r.Profession,
		Nationality:             r.Nationality,
		PlaceOfBirth:            r.PlaceOfBirth,
		PassportNumberEncrypted: r.PassportNumberEncrypted,
		NationalIDEncrypted:     r.NationalIDEncrypted,
		TaxIDEncrypted:          r.TaxIDEncrypted,
		AddressStreet:           r.AddressStreet,
		AddressCity:             r.AddressCity,
		AddressPostalCode:       r.AddressPostalCode,
		AddressCountry:          r.AddressCountry,
		TaxManagementPreference: r.TaxManagementPreference,
		DefaultCommissionType:   r.DefaultCommissionType,
		DefaultCommissionValue:  pgconv.NumericToFloat(r.DefaultCommissionValue),
		Metadata:                r.Metadata,
	}
	o.ID = pgconv.PgUUIDToID(r.ID)
	o.TenantID = pgconv.PgUUIDToID(r.TenantID)
	o.CreatedBy = pgconv.PgUUIDToID(r.CreatedBy)
	o.UpdatedBy = pgconv.PgUUIDToID(r.UpdatedBy)
	o.CreatedAt = pgconv.TimeFromTz(r.CreatedAt)
	o.UpdatedAt = pgconv.TimeFromTz(r.UpdatedAt)
	o.OwnerCode = pgconv.PgTextPtr(r.OwnerCode)
	o.OwnerCodeVersion = pgconv.IntPtrFromPg(r.OwnerCodeVersion)
	o.UserID = pgconv.PgUUIDToIDPtr(r.UserID)
	o.DateOfBirth = pgconv.DateToTimePtr(r.DateOfBirth)
	o.IdentityKeyVersion = pgconv.IntPtrFromPg(r.IdentityKeyVersion)
	return o
}

// ---- Owner reads ----------------------------------------------------------

func (r *ownerRepository) GetByID(ctx context.Context, tenantID, ownerID domain.ID) (*ownerDomain.Owner, error) {
	return r.oneOwner(ctx, tenantID, true, func(ctx context.Context, q *ownerdb.Queries) (ownerdb.GetOwnerByIDRow, error) {
		return q.GetOwnerByID(ctx, ownerdb.GetOwnerByIDParams{
			ID: pgconv.IDToPgUUID(ownerID), TenantID: pgconv.IDToPgUUID(tenantID),
		})
	})
}

func (r *ownerRepository) GetByEmail(ctx context.Context, tenantID domain.ID, email string) (*ownerDomain.Owner, error) {
	return r.oneOwner(ctx, tenantID, false, func(ctx context.Context, q *ownerdb.Queries) (ownerdb.GetOwnerByIDRow, error) {
		row, err := q.GetOwnerByEmail(ctx, ownerdb.GetOwnerByEmailParams{Email: email, TenantID: pgconv.IDToPgUUID(tenantID)})
		return ownerdb.GetOwnerByIDRow(row), err
	})
}

func (r *ownerRepository) GetByUserID(ctx context.Context, tenantID, userID domain.ID) (*ownerDomain.Owner, error) {
	return r.oneOwner(ctx, tenantID, false, func(ctx context.Context, q *ownerdb.Queries) (ownerdb.GetOwnerByIDRow, error) {
		row, err := q.GetOwnerByUserID(ctx, ownerdb.GetOwnerByUserIDParams{UserID: pgconv.IDToPgUUID(userID), TenantID: pgconv.IDToPgUUID(tenantID)})
		return ownerdb.GetOwnerByIDRow(row), err
	})
}

func (r *ownerRepository) GetByPhone(ctx context.Context, tenantID domain.ID, phone string) (*ownerDomain.Owner, error) {
	if phone == "" {
		return nil, nil
	}
	return r.oneOwner(ctx, tenantID, false, func(ctx context.Context, q *ownerdb.Queries) (ownerdb.GetOwnerByIDRow, error) {
		row, err := q.GetOwnerByPhone(ctx, ownerdb.GetOwnerByPhoneParams{Phone: pgconv.PgText(phone), TenantID: pgconv.IDToPgUUID(tenantID)})
		return ownerdb.GetOwnerByIDRow(row), err
	})
}

func (r *ownerRepository) GetByEmailOrOriginalEmail(ctx context.Context, tenantID domain.ID, email string) (*ownerDomain.Owner, error) {
	if email == "" {
		return nil, nil
	}
	return r.oneOwner(ctx, tenantID, false, func(ctx context.Context, q *ownerdb.Queries) (ownerdb.GetOwnerByIDRow, error) {
		row, err := q.GetOwnerByEmailOrOriginalEmail(ctx, ownerdb.GetOwnerByEmailOrOriginalEmailParams{Email: email, TenantID: pgconv.IDToPgUUID(tenantID)})
		return ownerdb.GetOwnerByIDRow(row), err
	})
}

func (r *ownerRepository) GetByOwnerCode(ctx context.Context, tenantID domain.ID, ownerCode string) (*ownerDomain.Owner, error) {
	if ownerCode == "" {
		return nil, nil
	}
	return r.oneOwner(ctx, tenantID, false, func(ctx context.Context, q *ownerdb.Queries) (ownerdb.GetOwnerByIDRow, error) {
		row, err := q.GetOwnerByOwnerCode(ctx, ownerdb.GetOwnerByOwnerCodeParams{OwnerCode: pgconv.PgText(ownerCode), TenantID: pgconv.IDToPgUUID(tenantID)})
		return ownerdb.GetOwnerByIDRow(row), err
	})
}

// oneOwner runs a single-owner sqlc query, enriches PropertiesCount, and maps
// no-rows to (nil,nil) — except notFoundIsError=true (GetByID) which errors.
func (r *ownerRepository) oneOwner(ctx context.Context, tenantID domain.ID, notFoundIsError bool, fetch func(ctx context.Context, q *ownerdb.Queries) (ownerdb.GetOwnerByIDRow, error)) (*ownerDomain.Owner, error) {
	var result *ownerDomain.Owner
	err := r.tx(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		row, err := fetch(ctx, ownerdb.New(tx))
		if errors.Is(err, pgx.ErrNoRows) {
			if notFoundIsError {
				return ownerDomain.ErrOwnerNotFound
			}
			return nil
		}
		if err != nil {
			return err
		}
		o := ownerFromRow(row)
		o.PropertiesCount = countPropertiesTx(ctx, tx, o.ID)
		result = o
		return nil
	})
	return result, err
}

func (r *ownerRepository) OwnerCodeExists(ctx context.Context, tenantID domain.ID, ownerCode string) (bool, error) {
	if ownerCode == "" {
		return false, nil
	}
	var count int64
	err := r.tx(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		n, err := ownerdb.New(tx).OwnerCodeExists(ctx, ownerdb.OwnerCodeExistsParams{
			OwnerCode: pgconv.PgText(ownerCode), TenantID: pgconv.IDToPgUUID(tenantID),
		})
		count = n
		return err
	})
	return count > 0, err
}

func (r *ownerRepository) FindByTenant(ctx context.Context, tenantID domain.ID, limit, offset int) ([]*ownerDomain.Owner, int64, error) {
	var owners []*ownerDomain.Owner
	var total int64
	err := r.tx(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		q := ownerdb.New(tx)
		n, err := q.CountOwnersByTenant(ctx, pgconv.IDToPgUUID(tenantID))
		if err != nil {
			return err
		}
		total = n
		rows, err := q.ListOwnersByTenant(ctx, ownerdb.ListOwnersByTenantParams{
			TenantID: pgconv.IDToPgUUID(tenantID), Limit: int32(limit), Offset: int32(offset),
		})
		if err != nil {
			return err
		}
		converted := make([]ownerdb.GetOwnerByIDRow, len(rows))
		for i, row := range rows {
			converted[i] = ownerdb.GetOwnerByIDRow(row)
		}
		owners, err = ownersFromRows(ctx, tx, converted)
		return err
	})
	return owners, total, err
}

func (r *ownerRepository) FindByStatus(ctx context.Context, status string, tenantID domain.ID, limit, offset int) ([]*ownerDomain.Owner, int64, error) {
	var owners []*ownerDomain.Owner
	var total int64
	err := r.tx(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		q := ownerdb.New(tx)
		n, err := q.CountOwnersByStatus(ctx, ownerdb.CountOwnersByStatusParams{Status: pgconv.PgText(status), TenantID: pgconv.IDToPgUUID(tenantID)})
		if err != nil {
			return err
		}
		total = n
		rows, err := q.ListOwnersByStatus(ctx, ownerdb.ListOwnersByStatusParams{
			Status: pgconv.PgText(status), TenantID: pgconv.IDToPgUUID(tenantID), Limit: int32(limit), Offset: int32(offset),
		})
		if err != nil {
			return err
		}
		owners = make([]*ownerDomain.Owner, 0, len(rows))
		converted := make([]ownerdb.GetOwnerByIDRow, len(rows))
		for i, row := range rows {
			converted[i] = ownerdb.GetOwnerByIDRow(row)
		}
		owners, err = ownersFromRows(ctx, tx, converted)
		return err
	})
	return owners, total, err
}

func (r *ownerRepository) FindByVerificationStatus(ctx context.Context, status string, tenantID domain.ID, limit, offset int) ([]*ownerDomain.Owner, int64, error) {
	var owners []*ownerDomain.Owner
	var total int64
	err := r.tx(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		q := ownerdb.New(tx)
		n, err := q.CountOwnersByVerificationStatus(ctx, ownerdb.CountOwnersByVerificationStatusParams{VerificationStatus: pgconv.PgText(status), TenantID: pgconv.IDToPgUUID(tenantID)})
		if err != nil {
			return err
		}
		total = n
		rows, err := q.ListOwnersByVerificationStatus(ctx, ownerdb.ListOwnersByVerificationStatusParams{
			VerificationStatus: pgconv.PgText(status), TenantID: pgconv.IDToPgUUID(tenantID), Limit: int32(limit), Offset: int32(offset),
		})
		if err != nil {
			return err
		}
		converted := make([]ownerdb.GetOwnerByIDRow, len(rows))
		for i, row := range rows {
			converted[i] = ownerdb.GetOwnerByIDRow(row)
		}
		owners, err = ownersFromRows(ctx, tx, converted)
		return err
	})
	return owners, total, err
}

func (r *ownerRepository) FindByProperty(ctx context.Context, propertyID domain.ID) ([]*ownerDomain.Owner, error) {
	var owners []*ownerDomain.Owner
	err := r.ctxTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := ownerdb.New(tx).ListOwnersByPropertyCtx(ctx, pgconv.IDToPgUUID(propertyID))
		if err != nil {
			return err
		}
		converted := make([]ownerdb.GetOwnerByIDRow, len(rows))
		for i, row := range rows {
			converted[i] = ownerdb.GetOwnerByIDRow(row)
		}
		owners, err = ownersFromRows(ctx, tx, converted)
		return err
	})
	return owners, err
}

func (r *ownerRepository) GetOwnersByProperty(ctx context.Context, tenantID, propertyID domain.ID) ([]ownerDomain.Owner, error) {
	var owners []ownerDomain.Owner
	err := r.tx(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := ownerdb.New(tx).ListOwnersByProperty(ctx, ownerdb.ListOwnersByPropertyParams{
			PropertyID: pgconv.IDToPgUUID(propertyID), TenantID: pgconv.IDToPgUUID(tenantID),
		})
		if err != nil {
			return err
		}
		converted := make([]ownerdb.GetOwnerByIDRow, len(rows))
		for i, row := range rows {
			converted[i] = ownerdb.GetOwnerByIDRow(row)
		}
		list, err := ownersFromRows(ctx, tx, converted)
		if err != nil {
			return err
		}
		for _, o := range list {
			owners = append(owners, *o)
		}
		return nil
	})
	return owners, err
}

// ownersFromRows maps sqlc owner rows and enriches PropertiesCount for each (the
// rows are already fully drained by sqlc, so the per-owner count is safe).
func ownersFromRows(ctx context.Context, tx pgx.Tx, rows []ownerdb.GetOwnerByIDRow) ([]*ownerDomain.Owner, error) {
	out := make([]*ownerDomain.Owner, 0, len(rows))
	for _, row := range rows {
		out = append(out, ownerFromRow(row))
	}
	for _, o := range out {
		o.PropertiesCount = countPropertiesTx(ctx, tx, o.ID)
	}
	return out, nil
}

// collectOwners scans a set of owner rows and enriches PropertiesCount for each.
// The rows are drained first (a nested count query cannot share the same rows cursor).
func collectOwners(ctx context.Context, tx pgx.Tx, rows pgx.Rows) ([]*ownerDomain.Owner, error) {
	defer rows.Close()
	var out []*ownerDomain.Owner
	for rows.Next() {
		o, err := scanOwner(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, o := range out {
		o.PropertiesCount = countPropertiesTx(ctx, tx, o.ID)
	}
	return out, nil
}

// OwnerStatsRows counts owners by status and owner type, for the list's summary cards.
func (r *ownerRepository) OwnerStatsRows(ctx context.Context, tenantID domain.ID, cutoff time.Time) ([]ownerDomain.OwnerStatsRow, error) {
	var out []ownerDomain.OwnerStatsRow
	err := r.tx(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT COALESCE(o.status,'active'), COALESCE(o.owner_type,''),
			       COUNT(*), COUNT(*) FILTER (WHERE o.created_at < $2)
			FROM owner.owners o
			WHERE o.tenant_id = $1 AND o.status <> 'deleted'
			GROUP BY 1, 2`, tenantID.String(), cutoff)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var r ownerDomain.OwnerStatsRow
			if err := rows.Scan(&r.Status, &r.OwnerType, &r.Current, &r.Previous); err != nil {
				return err
			}
			out = append(out, r)
		}
		return rows.Err()
	})
	return out, err
}

func (r *ownerRepository) List(ctx context.Context, tenantID domain.ID, filters ownerDomain.OwnerFilters) (*ownerDomain.PaginatedOwners, error) {
	where := "o.tenant_id = $1 AND o.status <> 'deleted'"
	args := []interface{}{tenantID.String()}
	if filters.Search != "" {
		args = append(args, filters.Search)
		p := fmt.Sprintf("$%d", len(args))
		// Legal name, display name, reference, email, and the representatives' names (accent-insensitive).
		clause := searchsql.AnyContains([]string{"o.first_name", "o.last_name", "o.company_name", "o.display_name", "o.email",
			"o.owner_code", "CONCAT(o.first_name,' ',o.last_name)", "CONCAT(o.last_name,' ',o.first_name)"}, p) +
			" OR EXISTS (SELECT 1 FROM owner.party_roles pr WHERE pr.owner_id = o.id AND pr.tenant_id = o.tenant_id AND " +
			searchsql.Contains("pr.full_name", p) + ")"
		// A search with digits also matches the phone numbers, digits only ("07 01 02" finds +2250701020304).
		if digits := onlyDigits(filters.Search); len(digits) >= 4 {
			args = append(args, "%"+digits+"%")
			d := fmt.Sprintf("$%d", len(args))
			clause += fmt.Sprintf(" OR regexp_replace(COALESCE(o.phone,''), '\\D', '', 'g') LIKE %s OR regexp_replace(COALESCE(o.secondary_phone,''), '\\D', '', 'g') LIKE %s", d, d)
		}
		where += " AND (" + clause + ")"
	}
	if len(filters.Categories) > 0 {
		args = append(args, filters.Categories)
		where += fmt.Sprintf(" AND o.owner_type = ANY($%d::text[])", len(args))
	}
	if filters.HasProperties != nil {
		exists := `EXISTS (SELECT 1 FROM owner.property_owners po JOIN property.properties p ON p.id = po.property_id
			WHERE po.owner_id = o.id AND po.is_active = true)`
		if *filters.HasProperties {
			where += " AND " + exists
		} else {
			where += " AND NOT " + exists
		}
	}
	contactExists := `EXISTS (SELECT 1 FROM owner.party_roles pr WHERE pr.owner_id = o.id AND pr.tenant_id = o.tenant_id
		AND pr.is_primary AND pr.effective_to IS NULL AND pr.role IN ('contact', 'legal_representative'))`
	switch filters.ContactState {
	case "assigned":
		where += " AND " + contactExists
	case "missing":
		where += " AND NOT " + contactExists
	}
	if filters.ContactName != "" {
		args = append(args, filters.ContactName)
		where += " AND EXISTS (SELECT 1 FROM owner.party_roles pr WHERE pr.owner_id = o.id AND pr.tenant_id = o.tenant_id AND pr.effective_to IS NULL AND " +
			searchsql.Contains("pr.full_name", fmt.Sprintf("$%d", len(args))) + ")"
	}
	if filters.HasIdentityDocuments != nil {
		docs := "(o.national_id_encrypted IS NOT NULL OR o.passport_number_encrypted IS NOT NULL)"
		if *filters.HasIdentityDocuments {
			where += " AND " + docs
		} else {
			where += " AND NOT " + docs
		}
	}
	for _, ids := range filters.IncludeIDs {
		args = append(args, idStrings(ids))
		where += fmt.Sprintf(" AND o.id = ANY($%d::uuid[])", len(args))
	}
	for _, ids := range filters.ExcludeIDs {
		args = append(args, idStrings(ids))
		where += fmt.Sprintf(" AND NOT (o.id = ANY($%d::uuid[]))", len(args))
	}
	addEq := func(col, val string) {
		if val == "" {
			return
		}
		args = append(args, val)
		where += fmt.Sprintf(" AND %s = $%d", col, len(args))
	}
	addEq("o.owner_type", string(filters.OwnerType))
	addEq("o.status", filters.Status)
	addEq("o.verification_status", filters.VerificationStatus)
	addEq("o.id_verification_status", filters.IDVerificationStatus)
	addEq("o.address_city", filters.City)
	addEq("o.address_country", filters.Country)
	if filters.CreatedAfter != nil {
		args = append(args, *filters.CreatedAfter)
		where += fmt.Sprintf(" AND o.created_at >= $%d", len(args))
	}
	if filters.CreatedBefore != nil {
		args = append(args, *filters.CreatedBefore)
		where += fmt.Sprintf(" AND o.created_at <= $%d", len(args))
	}

	sortCol := ownerSortColumns[filters.SortBy]
	if sortCol == "" {
		sortCol = "o.created_at"
	}
	sortDir := "ASC"
	if filters.SortOrder == "desc" || filters.SortOrder == "DESC" {
		sortDir = "DESC"
	}
	if filters.SortBy == "" {
		sortCol, sortDir = "o.created_at", "DESC"
	}
	limit := filters.Limit
	if limit <= 0 {
		limit = 20
	}
	page := filters.Page
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	out := &ownerDomain.PaginatedOwners{Page: filters.Page, Limit: filters.Limit}
	err := r.tx(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM owner.owners o WHERE `+where, args...).Scan(&out.Total); err != nil {
			return err
		}
		q := fmt.Sprintf(`SELECT %s FROM owner.owners o WHERE %s ORDER BY %s %s, o.id LIMIT $%d OFFSET $%d`,
			ownerColumns, where, sortCol, sortDir, len(args)+1, len(args)+2)
		rows, err := tx.Query(ctx, q, append(args, limit, offset)...)
		if err != nil {
			return err
		}
		list, err := collectOwners(ctx, tx, rows)
		if err != nil {
			return err
		}
		contacts, err := primaryContactsTx(ctx, tx, tenantID, list)
		if err != nil {
			return err
		}
		for _, o := range list {
			o.PrimaryContact = contacts[o.ID.String()]
			out.Owners = append(out.Owners, *o)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if filters.Limit > 0 {
		out.TotalPages = int(math.Ceil(float64(out.Total) / float64(filters.Limit)))
	}
	out.HasNext = filters.Page < out.TotalPages
	out.HasPrevious = filters.Page > 1
	return out, nil
}

// ownerSortColumns maps a sort key to its SQL expression (the list adds o.id as a stable tie-breaker).
// name sorts on what screens show: the display name, else the legal name, accent- and case-insensitive.
var ownerSortColumns = map[string]string{
	"created_at": "o.created_at", "updated_at": "o.updated_at", "first_name": "o.first_name",
	"last_name": "o.last_name", "email": "o.email", "owner_type": "o.owner_type", "status": "o.status",
	"name": "app.search_key(COALESCE(NULLIF(o.display_name, ''), NULLIF(o.company_name, ''), CONCAT(o.first_name, ' ', o.last_name)))",
}

func (r *ownerRepository) Search(ctx context.Context, criteria interfaces.OwnerSearchCriteria) ([]*ownerDomain.Owner, int64, error) {
	where := "o.tenant_id = $1 AND o.status <> 'deleted'"
	args := []interface{}{criteria.TenantID.String()}
	if criteria.Query != "" {
		args = append(args, criteria.Query)
		where += " AND " + searchsql.AnyContains([]string{"o.first_name", "o.last_name", "CONCAT(o.first_name,' ',o.last_name)",
			"o.company_name", "o.email"}, fmt.Sprintf("$%d", len(args)))
	}
	if criteria.OwnerType != nil {
		args = append(args, string(*criteria.OwnerType))
		where += fmt.Sprintf(" AND o.owner_type = $%d", len(args))
	}
	if criteria.Status != nil {
		args = append(args, *criteria.Status)
		where += fmt.Sprintf(" AND o.status = $%d", len(args))
	}
	if criteria.VerificationStatus != nil {
		args = append(args, *criteria.VerificationStatus)
		where += fmt.Sprintf(" AND o.verification_status = $%d", len(args))
	}
	if criteria.IDVerificationStatus != nil {
		args = append(args, *criteria.IDVerificationStatus)
		where += fmt.Sprintf(" AND o.id_verification_status = $%d", len(args))
	}

	var owners []*ownerDomain.Owner
	var total int64
	err := r.tx(ctx, criteria.TenantID, func(ctx context.Context, tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM owner.owners o WHERE `+where, args...).Scan(&total); err != nil {
			return err
		}
		q := fmt.Sprintf(`SELECT %s FROM owner.owners o WHERE %s ORDER BY o.created_at DESC LIMIT $%d OFFSET $%d`,
			ownerColumns, where, len(args)+1, len(args)+2)
		rows, err := tx.Query(ctx, q, append(args, criteria.Limit, criteria.Offset)...)
		if err != nil {
			return err
		}
		owners, err = collectOwners(ctx, tx, rows)
		return err
	})
	return owners, total, err
}

func (r *ownerRepository) CountProperties(ctx context.Context, ownerID domain.ID) (int64, error) {
	var count int64
	err := r.ctxTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		count = countPropertiesTx(ctx, tx, ownerID)
		return nil
	})
	return count, err
}

// countPropertiesTx counts an owner's active ownerships whose property still
// exists (INNER JOIN property.properties). Errors resolve to 0 — matching the
// GORM path, which swallowed count errors into a zero count.
func countPropertiesTx(ctx context.Context, tx pgx.Tx, ownerID domain.ID) int64 {
	count, err := ownerdb.New(tx).CountOwnerActiveProperties(ctx, pgconv.IDToPgUUID(ownerID))
	if err != nil {
		return 0
	}
	return count
}

// ---- Owner writes ---------------------------------------------------------

func (r *ownerRepository) Create(ctx context.Context, owner *ownerDomain.Owner) error {
	return r.CreateCtx(ctx, owner)
}

func (r *ownerRepository) Update(ctx context.Context, owner *ownerDomain.Owner) error {
	return r.UpdateCtx(ctx, owner)
}

func (r *ownerRepository) Delete(ctx context.Context, tenantID, ownerID domain.ID) error {
	return r.tx(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		n, err := ownerdb.New(tx).SoftDeleteOwner(ctx, ownerdb.SoftDeleteOwnerParams{
			ID: pgconv.IDToPgUUID(ownerID), TenantID: pgconv.IDToPgUUID(tenantID),
		})
		if err != nil {
			return err
		}
		if n == 0 {
			return errors.New("owner not found or access denied")
		}
		return nil
	})
}

func (r *ownerRepository) LinkUserByEmail(ctx context.Context, tenantID, userID domain.ID, email string) (int, error) {
	var affected int64
	err := r.tx(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		n, err := ownerdb.New(tx).LinkOwnerUserByEmail(ctx, ownerdb.LinkOwnerUserByEmailParams{
			UserID: pgconv.IDToPgUUID(userID), TenantID: pgconv.IDToPgUUID(tenantID), Lower: email,
		})
		affected = n
		return err
	})
	return int(affected), err
}

// ---- Property ownership (delegates to the pgx PropertyOwnerRepository) -----

func (r *ownerRepository) CreatePropertyOwnership(ctx context.Context, po *ownerDomain.PropertyOwner) error {
	return NewPropertyOwnerRepository(r.pilotPool).Create(ctx, po)
}

func (r *ownerRepository) UpdatePropertyOwnership(ctx context.Context, po *ownerDomain.PropertyOwner) error {
	return NewPropertyOwnerRepository(r.pilotPool).Update(ctx, po)
}

func (r *ownerRepository) DeletePropertyOwnership(ctx context.Context, tenantID, propertyOwnershipID domain.ID) error {
	return NewPropertyOwnerRepository(r.pilotPool).Delete(ctx, propertyOwnershipID)
}

func (r *ownerRepository) GetPropertyOwnerships(ctx context.Context, tenantID, ownerID domain.ID) ([]ownerDomain.PropertyOwner, error) {
	list, err := NewPropertyOwnerRepository(r.pilotPool).FindByOwner(ctx, ownerID)
	if err != nil {
		return nil, err
	}
	out := make([]ownerDomain.PropertyOwner, 0, len(list))
	for _, po := range list {
		if po != nil {
			out = append(out, *po)
		}
	}
	return out, nil
}

// ---- Retired legacy paths (return domain.ErrNotSupported) ------------------

func (r *ownerRepository) CreateBankAccount(ctx context.Context, _ *ownerDomain.BankAccount) error {
	return ownerDomain.ErrNotSupported
}
func (r *ownerRepository) UpdateBankAccount(ctx context.Context, _ *ownerDomain.BankAccount) error {
	return ownerDomain.ErrNotSupported
}
func (r *ownerRepository) DeleteBankAccount(ctx context.Context, _, _ domain.ID) error {
	return ownerDomain.ErrNotSupported
}
func (r *ownerRepository) GetBankAccounts(ctx context.Context, _, _ domain.ID) ([]ownerDomain.BankAccount, error) {
	return nil, ownerDomain.ErrNotSupported
}
func (r *ownerRepository) SetPrimaryBankAccount(ctx context.Context, _, _, _ domain.ID) error {
	return ownerDomain.ErrNotSupported
}

func (r *ownerRepository) CreateInsurance(ctx context.Context, _ *ownerDomain.Insurance) error {
	return ownerDomain.ErrNotSupported
}
func (r *ownerRepository) UpdateInsurance(ctx context.Context, _ *ownerDomain.Insurance) error {
	return ownerDomain.ErrNotSupported
}
func (r *ownerRepository) DeleteInsurance(ctx context.Context, _, _ domain.ID) error {
	return ownerDomain.ErrNotSupported
}
func (r *ownerRepository) GetInsurances(ctx context.Context, _, _ domain.ID) ([]ownerDomain.Insurance, error) {
	return nil, ownerDomain.ErrNotSupported
}
func (r *ownerRepository) GetExpiringInsurances(ctx context.Context, _ domain.ID, _ int) ([]ownerDomain.Insurance, error) {
	return nil, ownerDomain.ErrNotSupported
}

func (r *ownerRepository) CreateDocument(ctx context.Context, _ *ownerDomain.Document) error {
	return ownerDomain.ErrNotSupported
}
func (r *ownerRepository) UpdateDocument(ctx context.Context, _ *ownerDomain.Document) error {
	return ownerDomain.ErrNotSupported
}
func (r *ownerRepository) DeleteDocument(ctx context.Context, _, _ domain.ID) error {
	return ownerDomain.ErrNotSupported
}
func (r *ownerRepository) GetDocuments(ctx context.Context, _, _ domain.ID, _ string) ([]ownerDomain.Document, error) {
	return nil, ownerDomain.ErrNotSupported
}
func (r *ownerRepository) GetExpiringDocuments(ctx context.Context, _ domain.ID, _ int) ([]ownerDomain.Document, error) {
	return nil, ownerDomain.ErrNotSupported
}

// onlyDigits keeps the digits of s.
func onlyDigits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func idStrings(ids []domain.ID) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, id.String())
	}
	return out
}

// primaryContactsTx reads the primary contact of each owner of a page: the active primary contact role,
// else the active primary legal representative.
func primaryContactsTx(ctx context.Context, tx pgx.Tx, tenantID domain.ID, owners []*ownerDomain.Owner) (map[string]*ownerDomain.PrimaryContact, error) {
	out := map[string]*ownerDomain.PrimaryContact{}
	if len(owners) == 0 {
		return out, nil
	}
	ids := make([]domain.ID, 0, len(owners))
	for _, o := range owners {
		ids = append(ids, o.ID)
	}
	rows, err := tx.Query(ctx, `SELECT DISTINCT ON (owner_id) owner_id::text, role, COALESCE(salutation, ''), full_name, COALESCE(phone, '')
		FROM owner.party_roles
		WHERE tenant_id = $1 AND owner_id = ANY($2::uuid[]) AND is_primary AND effective_to IS NULL
		  AND role IN ('contact', 'legal_representative')
		ORDER BY owner_id, (role = 'contact') DESC`, tenantID.String(), idStrings(ids))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var ownerID string
		c := &ownerDomain.PrimaryContact{}
		if err := rows.Scan(&ownerID, &c.Role, &c.Salutation, &c.FullName, &c.Phone); err != nil {
			return nil, err
		}
		out[ownerID] = c
	}
	return out, rows.Err()
}

// Summary counts the agency's whole owner portfolio: all, active, inactive and per category (deleted owners
// left out).
func (r *ownerRepository) Summary(ctx context.Context, tenantID domain.ID) (*ownerDomain.OwnerSummary, error) {
	out := &ownerDomain.OwnerSummary{ByCategory: map[string]int64{}}
	err := r.tx(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT COALESCE(owner_type, ''), COALESCE(status, ''), COUNT(*) FROM owner.owners
			WHERE tenant_id = $1 AND status <> 'deleted' GROUP BY 1, 2`, tenantID.String())
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var category, status string
			var n int64
			if err := rows.Scan(&category, &status, &n); err != nil {
				return err
			}
			out.Total += n
			switch status {
			case "active":
				out.Active += n
			case "inactive":
				out.Inactive += n
			}
			out.ByCategory[category] += n
		}
		return rows.Err()
	})
	return out, err
}
