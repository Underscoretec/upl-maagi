package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/searchsql"
)

// RentalListingRepository is the pgx implementation over the RLS-fenced pilot
// pool. property.rental_listings is FORCE RLS; every method runs inside
// database.InTenantTx (enlist-or-open). Explicit column projections keep it
// working against both the AutoMigrate test schema and the real Goose schema.
// The Property preload reuses attachProperty; Applications load through
// loadRentalApplications. Legacy contact_*_country_code/_validated columns are
// not modelled by the domain and keep their DB defaults.
type RentalListingRepository struct {
	pool *pgxpool.Pool
}

func NewRentalListingRepository(pool *pgxpool.Pool) *RentalListingRepository {
	return &RentalListingRepository{pool: pool}
}

const rentalListingCols = `id::text, tenant_id::text, property_id::text, COALESCE(listing_type,''),
	COALESCE(status,'draft'), monthly_rent, COALESCE(description,''), COALESCE(min_lease_term,0),
	COALESCE(max_lease_term,0), security_deposit, utilities_included, COALESCE(pets_allowed,false),
	COALESCE(smoking_allowed,false), listed_by::text, listed_at, expires_at, COALESCE(contact_name,''),
	COALESCE(contact_phone,''), COALESCE(contact_email,''), COALESCE(contact_whatsapp,''),
	COALESCE(preferred_contact,''), COALESCE(viewing_days,''), COALESCE(viewing_start_time,''),
	COALESCE(viewing_end_time,''), COALESCE(notice_required,0), COALESCE(max_group_size,0),
	COALESCE(requires_approval,false), COALESCE(special_notes,''), marketing_channels, featured_until,
	COALESCE(view_count,0), COALESCE(inquiry_count,0), COALESCE(viewing_count,0),
	created_at, updated_at, created_by::text, updated_by::text`

const rentalListingColsRL = `rl.id::text, rl.tenant_id::text, rl.property_id::text, COALESCE(rl.listing_type,''),
	COALESCE(rl.status,'draft'), rl.monthly_rent, COALESCE(rl.description,''), COALESCE(rl.min_lease_term,0),
	COALESCE(rl.max_lease_term,0), rl.security_deposit, rl.utilities_included, COALESCE(rl.pets_allowed,false),
	COALESCE(rl.smoking_allowed,false), rl.listed_by::text, rl.listed_at, rl.expires_at, COALESCE(rl.contact_name,''),
	COALESCE(rl.contact_phone,''), COALESCE(rl.contact_email,''), COALESCE(rl.contact_whatsapp,''),
	COALESCE(rl.preferred_contact,''), COALESCE(rl.viewing_days,''), COALESCE(rl.viewing_start_time,''),
	COALESCE(rl.viewing_end_time,''), COALESCE(rl.notice_required,0), COALESCE(rl.max_group_size,0),
	COALESCE(rl.requires_approval,false), COALESCE(rl.special_notes,''), rl.marketing_channels, rl.featured_until,
	COALESCE(rl.view_count,0), COALESCE(rl.inquiry_count,0), COALESCE(rl.viewing_count,0),
	rl.created_at, rl.updated_at, rl.created_by::text, rl.updated_by::text`

const rentalListingInsertCols = `id, tenant_id, property_id, listing_type, status, monthly_rent, description,
	min_lease_term, max_lease_term, security_deposit, utilities_included, pets_allowed, smoking_allowed,
	listed_by, listed_at, expires_at, contact_name, contact_phone, contact_email, contact_whatsapp,
	preferred_contact, viewing_days, viewing_start_time, viewing_end_time, notice_required, max_group_size,
	requires_approval, special_notes, marketing_channels, featured_until, view_count, inquiry_count,
	viewing_count, created_at, updated_at, created_by, updated_by`

func scanRentalListing(row pgx.Row) (*propertyDomain.RentalListing, error) {
	var (
		idStr, tenantIDStr, propertyIDStr, listedByStr, createdByStr string
		updatedByStr                                                 *string
		listingType, status, description                             string
		contactName, contactPhone, contactEmail, whatsapp, preferred string
		viewingDays, startTime, endTime, specialNotes                string
		petsAllowed, smokingAllowed, requiresApproval                bool
		minLeaseTerm, maxLeaseTerm, noticeRequired, maxGroupSize     int
		viewCount, inquiryCount, viewingCount                        int
		monthlyRent, securityDeposit, utilities, marketingChannels   []byte
		listedAt, createdAt, updatedAt                               time.Time
		expiresAt, featuredUntil                                     *time.Time
	)
	if err := row.Scan(&idStr, &tenantIDStr, &propertyIDStr, &listingType, &status, &monthlyRent,
		&description, &minLeaseTerm, &maxLeaseTerm, &securityDeposit, &utilities, &petsAllowed,
		&smokingAllowed, &listedByStr, &listedAt, &expiresAt, &contactName, &contactPhone,
		&contactEmail, &whatsapp, &preferred, &viewingDays, &startTime, &endTime, &noticeRequired,
		&maxGroupSize, &requiresApproval, &specialNotes, &marketingChannels, &featuredUntil,
		&viewCount, &inquiryCount, &viewingCount, &createdAt, &updatedAt, &createdByStr, &updatedByStr); err != nil {
		return nil, err
	}
	l := &propertyDomain.RentalListing{
		ListingType:       propertyDomain.ListingType(listingType),
		Status:            propertyDomain.ListingStatus(status),
		MonthlyRent:       moneyVal(monthlyRent),
		Description:       description,
		MinLeaseTerm:      minLeaseTerm,
		MaxLeaseTerm:      maxLeaseTerm,
		SecurityDeposit:   moneyVal(securityDeposit),
		UtilitiesIncluded: ppJSON(utilities),
		PetsAllowed:       petsAllowed,
		SmokingAllowed:    smokingAllowed,
		ListedAt:          listedAt,
		ExpiresAt:         expiresAt,
		ContactInfo:       contactInfoFrom(contactName, contactPhone, contactEmail, whatsapp, preferred),
		ViewingRules:      viewingRulesFrom(viewingDays, startTime, endTime, noticeRequired, maxGroupSize, requiresApproval, specialNotes),
		MarketingChannels: ppJSON(marketingChannels),
		FeaturedUntil:     featuredUntil,
		ViewCount:         viewCount,
		InquiryCount:      inquiryCount,
		ViewingCount:      viewingCount,
	}
	var err error
	if l.ID, err = domain.ParseID(idStr); err != nil {
		return nil, err
	}
	if l.TenantID, err = domain.ParseID(tenantIDStr); err != nil {
		return nil, err
	}
	if l.PropertyID, err = domain.ParseID(propertyIDStr); err != nil {
		return nil, err
	}
	if l.ListedBy, err = domain.ParseID(listedByStr); err != nil {
		return nil, err
	}
	if l.CreatedBy, err = domain.ParseID(createdByStr); err != nil {
		return nil, err
	}
	if updatedByStr != nil && *updatedByStr != "" {
		if l.UpdatedBy, err = domain.ParseID(*updatedByStr); err != nil {
			return nil, err
		}
	}
	l.CreatedAt = createdAt
	l.UpdatedAt = updatedAt
	return l, nil
}

func (r *RentalListingRepository) upsert(ctx context.Context, l *propertyDomain.RentalListing) error {
	monthlyRent, err := marshalMoneyPtr(&l.MonthlyRent)
	if err != nil {
		return err
	}
	securityDeposit, err := marshalMoneyPtr(&l.SecurityDeposit)
	if err != nil {
		return err
	}
	updatedBy := l.UpdatedBy
	if updatedBy.IsEmpty() {
		updatedBy = l.CreatedBy
	}
	args := []interface{}{
		l.ID.String(), l.TenantID.String(), l.PropertyID.String(), string(l.ListingType),
		propertyOrDefault(string(l.Status), "draft"), monthlyRent, l.Description, l.MinLeaseTerm,
		l.MaxLeaseTerm, securityDeposit, jsonbOrNil(l.UtilitiesIncluded), l.PetsAllowed, l.SmokingAllowed,
		l.ListedBy.String(), timeOrNow(l.ListedAt), l.ExpiresAt, l.ContactInfo.ContactName,
		l.ContactInfo.Phone.String(), l.ContactInfo.Email.String(), l.ContactInfo.WhatsApp,
		l.ContactInfo.PreferredContact, l.ViewingRules.ViewingDays, l.ViewingRules.ViewingStartTime,
		l.ViewingRules.ViewingEndTime, l.ViewingRules.NoticeRequired, l.ViewingRules.MaxGroupSize,
		l.ViewingRules.RequiresApproval, l.ViewingRules.SpecialNotes, jsonbOrNil(l.MarketingChannels),
		l.FeaturedUntil, l.ViewCount, l.InquiryCount, l.ViewingCount,
		timeOrNow(l.CreatedAt), timeOrNow(l.UpdatedAt), l.CreatedBy.String(), updatedBy.String(),
	}
	return database.InTenantTx(ctx, r.pool, l.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `INSERT INTO property.rental_listings (`+rentalListingInsertCols+`)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26,$27,$28,$29,$30,$31,$32,$33,$34,$35,$36,$37)
				ON CONFLICT (id) DO UPDATE SET
					property_id=EXCLUDED.property_id, listing_type=EXCLUDED.listing_type, status=EXCLUDED.status,
					monthly_rent=EXCLUDED.monthly_rent, description=EXCLUDED.description,
					min_lease_term=EXCLUDED.min_lease_term, max_lease_term=EXCLUDED.max_lease_term,
					security_deposit=EXCLUDED.security_deposit, utilities_included=EXCLUDED.utilities_included,
					pets_allowed=EXCLUDED.pets_allowed, smoking_allowed=EXCLUDED.smoking_allowed,
					listed_by=EXCLUDED.listed_by, expires_at=EXCLUDED.expires_at, contact_name=EXCLUDED.contact_name,
					contact_phone=EXCLUDED.contact_phone, contact_email=EXCLUDED.contact_email,
					contact_whatsapp=EXCLUDED.contact_whatsapp, preferred_contact=EXCLUDED.preferred_contact,
					viewing_days=EXCLUDED.viewing_days, viewing_start_time=EXCLUDED.viewing_start_time,
					viewing_end_time=EXCLUDED.viewing_end_time, notice_required=EXCLUDED.notice_required,
					max_group_size=EXCLUDED.max_group_size, requires_approval=EXCLUDED.requires_approval,
					special_notes=EXCLUDED.special_notes, marketing_channels=EXCLUDED.marketing_channels,
					featured_until=EXCLUDED.featured_until, view_count=EXCLUDED.view_count,
					inquiry_count=EXCLUDED.inquiry_count, viewing_count=EXCLUDED.viewing_count,
					updated_at=EXCLUDED.updated_at, updated_by=EXCLUDED.updated_by`,
				args...)
			return err
		})
}

func (r *RentalListingRepository) Create(ctx context.Context, listing *propertyDomain.RentalListing) error {
	return r.upsert(ctx, listing)
}
func (r *RentalListingRepository) Update(ctx context.Context, listing *propertyDomain.RentalListing) error {
	return r.upsert(ctx, listing)
}
func (r *RentalListingRepository) Save(ctx context.Context, listing *propertyDomain.RentalListing) error {
	return r.upsert(ctx, listing)
}

func (r *RentalListingRepository) Delete(ctx context.Context, id domain.ID) error {
	return database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, "DELETE FROM property.rental_listings WHERE id = $1", id.String())
			return err
		})
}

func (r *RentalListingRepository) enrich(ctx context.Context, tx pgx.Tx, l *propertyDomain.RentalListing, withImages, withDocs, withApps bool) error {
	p, err := attachProperty(ctx, tx, l.PropertyID, withImages, withDocs)
	if err != nil {
		return err
	}
	l.Property = p
	if withApps {
		apps, err := loadRentalApplications(ctx, tx, l.ID)
		if err != nil {
			return err
		}
		l.Applications = apps
	}
	return nil
}

func (r *RentalListingRepository) one(ctx context.Context, tenant, where string, args []interface{}, withImages, withDocs, withApps bool) (*propertyDomain.RentalListing, error) {
	var out *propertyDomain.RentalListing
	err := database.InTenantTx(ctx, r.pool, tenant, database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			l, e := scanRentalListing(tx.QueryRow(ctx, "SELECT "+rentalListingCols+" FROM property.rental_listings WHERE "+where, args...))
			if e != nil {
				if errors.Is(e, pgx.ErrNoRows) {
					return domain.NewNotFoundError("RentalListing", "")
				}
				return e
			}
			if e := r.enrich(ctx, tx, l, withImages, withDocs, withApps); e != nil {
				return e
			}
			out = l
			return nil
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *RentalListingRepository) many(ctx context.Context, tenant, sqlText string, args []interface{}, withImages, withDocs, withApps bool) ([]*propertyDomain.RentalListing, error) {
	var out []*propertyDomain.RentalListing
	err := database.InTenantTx(ctx, r.pool, tenant, database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, e := tx.Query(ctx, sqlText, args...)
			if e != nil {
				return e
			}
			defer rows.Close()
			var listings []*propertyDomain.RentalListing
			for rows.Next() {
				l, e := scanRentalListing(rows)
				if e != nil {
					return e
				}
				listings = append(listings, l)
			}
			if e := rows.Err(); e != nil {
				return e
			}
			for _, l := range listings {
				if e := r.enrich(ctx, tx, l, withImages, withDocs, withApps); e != nil {
					return e
				}
			}
			out = listings
			return nil
		})
	return out, err
}

func (r *RentalListingRepository) FindByID(ctx context.Context, id domain.ID) (*propertyDomain.RentalListing, error) {
	return r.one(ctx, database.TenantFromContext(ctx), "id = $1", []interface{}{id.String()}, true, true, true)
}

func (r *RentalListingRepository) FindByIDWithProperty(ctx context.Context, id domain.ID) (*propertyDomain.RentalListing, error) {
	return r.one(ctx, database.TenantFromContext(ctx), "id = $1", []interface{}{id.String()}, true, true, false)
}

func (r *RentalListingRepository) FindByIDWithApplications(ctx context.Context, id domain.ID) (*propertyDomain.RentalListing, error) {
	var out *propertyDomain.RentalListing
	err := database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			l, e := scanRentalListing(tx.QueryRow(ctx, "SELECT "+rentalListingCols+" FROM property.rental_listings WHERE id = $1", id.String()))
			if e != nil {
				if errors.Is(e, pgx.ErrNoRows) {
					return domain.NewNotFoundError("RentalListing", id.String())
				}
				return e
			}
			apps, e := loadRentalApplications(ctx, tx, l.ID)
			if e != nil {
				return e
			}
			l.Applications = apps
			out = l
			return nil
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *RentalListingRepository) FindByProperty(ctx context.Context, propertyID domain.ID) ([]*propertyDomain.RentalListing, error) {
	return r.many(ctx, database.TenantFromContext(ctx),
		"SELECT "+rentalListingCols+" FROM property.rental_listings WHERE property_id = $1 ORDER BY created_at DESC",
		[]interface{}{propertyID.String()}, false, false, true)
}

func (r *RentalListingRepository) FindActive(ctx context.Context, tenantID domain.ID, limit, offset int) ([]*propertyDomain.RentalListing, int64, error) {
	return r.pagedByFilter(ctx, tenantID, "tenant_id = $1 AND status = $2",
		[]interface{}{tenantID.String(), string(propertyDomain.ListingStatusActive)}, "created_at DESC", limit, offset)
}

func (r *RentalListingRepository) FindByStatus(ctx context.Context, status propertyDomain.ListingStatus, tenantID domain.ID, limit, offset int) ([]*propertyDomain.RentalListing, int64, error) {
	return r.pagedByFilter(ctx, tenantID, "status = $1 AND tenant_id = $2",
		[]interface{}{string(status), tenantID.String()}, "created_at DESC", limit, offset)
}

func (r *RentalListingRepository) FindByRentRange(ctx context.Context, minRent, maxRent domain.Money, tenantID domain.ID, limit, offset int) ([]*propertyDomain.RentalListing, int64, error) {
	return r.pagedByFilter(ctx, tenantID, "tenant_id = $1 AND (monthly_rent->>'amount')::bigint BETWEEN $2 AND $3",
		[]interface{}{tenantID.String(), minRent.Amount, maxRent.Amount}, "(monthly_rent->>'amount')::bigint ASC", limit, offset)
}

func (r *RentalListingRepository) pagedByFilter(ctx context.Context, tenantID domain.ID, where string, args []interface{}, orderBy string, limit, offset int) ([]*propertyDomain.RentalListing, int64, error) {
	var total int64
	if err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, "SELECT COUNT(*) FROM property.rental_listings WHERE "+where, args...).Scan(&total)
		}); err != nil {
		return nil, 0, err
	}
	sqlText := "SELECT " + rentalListingCols + " FROM property.rental_listings WHERE " + where + " ORDER BY " + orderBy
	pageArgs := append([]interface{}{}, args...)
	if limit > 0 {
		pageArgs = append(pageArgs, limit)
		sqlText += fmt.Sprintf(" LIMIT $%d", len(pageArgs))
	}
	if offset > 0 {
		pageArgs = append(pageArgs, offset)
		sqlText += fmt.Sprintf(" OFFSET $%d", len(pageArgs))
	}
	listings, err := r.many(ctx, tenantID.String(), sqlText, pageArgs, true, false, false)
	return listings, total, err
}

func (r *RentalListingRepository) FindExpiring(ctx context.Context, days int, tenantID domain.ID) ([]*propertyDomain.RentalListing, error) {
	return r.many(ctx, tenantID.String(),
		"SELECT "+rentalListingCols+" FROM property.rental_listings WHERE tenant_id = $1 AND expires_at IS NOT NULL AND expires_at <= NOW() + make_interval(days => $2) ORDER BY expires_at ASC",
		[]interface{}{tenantID.String(), days}, false, false, false)
}

var rentalSortColumns = map[string]string{
	"rent":       "(rl.monthly_rent->>'amount')::bigint",
	"price":      "(rl.monthly_rent->>'amount')::bigint",
	"area":       "p.total_area",
	"created_at": "rl.created_at",
}

func (r *RentalListingRepository) SearchListings(ctx context.Context, criteria propertyDomain.ListingSearchCriteria) ([]*propertyDomain.RentalListing, int64, error) {
	clauses := []string{"rl.tenant_id = $1"}
	args := []interface{}{criteria.TenantID.String()}
	add := func(cond string, val interface{}) {
		args = append(args, val)
		clauses = append(clauses, fmt.Sprintf(cond, len(args)))
	}
	addContains := func(col, val string) {
		args = append(args, val)
		clauses = append(clauses, searchsql.Contains(col, fmt.Sprintf("$%d", len(args))))
	}
	if criteria.PropertyType != nil {
		add("p.property_type = $%d", string(*criteria.PropertyType))
	}
	if criteria.Status != nil {
		add("rl.status = $%d", string(*criteria.Status))
	}
	if criteria.MinPrice != nil {
		add("(rl.monthly_rent->>'amount')::bigint >= $%d", criteria.MinPrice.Amount)
	}
	if criteria.MaxPrice != nil {
		add("(rl.monthly_rent->>'amount')::bigint <= $%d", criteria.MaxPrice.Amount)
	}
	if criteria.MinBedrooms != nil {
		add("p.bedrooms >= $%d", *criteria.MinBedrooms)
	}
	if criteria.MaxBedrooms != nil {
		add("p.bedrooms <= $%d", *criteria.MaxBedrooms)
	}
	if criteria.MinBathrooms != nil {
		add("p.bathrooms >= $%d", *criteria.MinBathrooms)
	}
	if criteria.MaxBathrooms != nil {
		add("p.bathrooms <= $%d", *criteria.MaxBathrooms)
	}
	if criteria.MinArea != nil {
		add("p.total_area >= $%d", *criteria.MinArea)
	}
	if criteria.MaxArea != nil {
		add("p.total_area <= $%d", *criteria.MaxArea)
	}
	if criteria.City != nil {
		addContains("p.city", *criteria.City)
	}
	if criteria.Neighborhood != nil {
		addContains("p.neighborhood", *criteria.Neighborhood)
	}
	if criteria.AgentID != nil {
		add("rl.listed_by = $%d", criteria.AgentID.String())
	}
	if criteria.Keywords != nil && *criteria.Keywords != "" {
		args = append(args, *criteria.Keywords)
		clauses = append(clauses, searchsql.AnyContains([]string{"rl.description", "p.title", "p.description"}, fmt.Sprintf("$%d", len(args))))
	}
	where := strings.Join(clauses, " AND ")
	from := " FROM property.rental_listings rl JOIN property.properties p ON p.id = rl.property_id WHERE " + where

	var total int64
	if err := database.InTenantTx(ctx, r.pool, criteria.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, "SELECT COUNT(*)"+from, args...).Scan(&total)
		}); err != nil {
		return nil, 0, err
	}

	orderBy := "rl.created_at DESC"
	if criteria.SortBy != "" {
		col, ok := rentalSortColumns[criteria.SortBy]
		if !ok {
			col = "rl.created_at"
		}
		dir := "DESC"
		if criteria.SortOrder == "asc" {
			dir = "ASC"
		}
		orderBy = col + " " + dir
	}
	sqlText := "SELECT " + rentalListingColsRL + from + " ORDER BY " + orderBy
	pageArgs := append([]interface{}{}, args...)
	if criteria.Limit > 0 {
		pageArgs = append(pageArgs, criteria.Limit)
		sqlText += fmt.Sprintf(" LIMIT $%d", len(pageArgs))
	}
	if criteria.Offset > 0 {
		pageArgs = append(pageArgs, criteria.Offset)
		sqlText += fmt.Sprintf(" OFFSET $%d", len(pageArgs))
	}
	listings, err := r.many(ctx, criteria.TenantID.String(), sqlText, pageArgs, true, false, false)
	return listings, total, err
}

func (r *RentalListingRepository) CountByAgent(ctx context.Context, agentID domain.ID, tenantID domain.ID) (int64, error) {
	var count int64
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, "SELECT COUNT(*) FROM property.rental_listings WHERE listed_by = $1 AND tenant_id = $2", agentID.String(), tenantID.String()).Scan(&count)
		})
	return count, err
}

func (r *RentalListingRepository) GetListingStats(ctx context.Context, tenantID domain.ID) (propertyDomain.RentalListingStats, error) {
	stats := propertyDomain.RentalListingStats{
		ByStatus:       make(map[propertyDomain.ListingStatus]int64),
		ByPropertyType: make(map[propertyDomain.PropertyType]int64),
	}
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var avg *float64
			if e := tx.QueryRow(ctx, `
				SELECT COUNT(*), COUNT(*) FILTER (WHERE status = 'active'),
					AVG((monthly_rent->>'amount')::bigint), COALESCE(SUM(view_count),0),
					COALESCE(SUM(inquiry_count),0), COALESCE(SUM(viewing_count),0)
				FROM property.rental_listings WHERE tenant_id = $1`, tenantID.String()).Scan(
				&stats.TotalListings, &stats.ActiveListings, &avg, &stats.TotalViews, &stats.TotalInquiries, &stats.TotalApplications); e != nil {
				return e
			}
			if avg != nil {
				stats.AverageRent = domain.Money{Amount: int64(*avg), Currency: "USD"}
			}
			if e := scanCountMap(ctx, tx, "SELECT status, COUNT(*) FROM property.rental_listings WHERE tenant_id = $1 GROUP BY status", tenantID.String(),
				func(k string, c int64) { stats.ByStatus[propertyDomain.ListingStatus(k)] = c }); e != nil {
				return e
			}
			return scanCountMap(ctx, tx, "SELECT p.property_type, COUNT(*) FROM property.rental_listings rl JOIN property.properties p ON p.id = rl.property_id WHERE rl.tenant_id = $1 GROUP BY p.property_type", tenantID.String(),
				func(k string, c int64) { stats.ByPropertyType[propertyDomain.PropertyType(k)] = c })
		})
	return stats, err
}

// ---- RentalApplication preload ----

const rentalApplicationCols = `id::text, tenant_id::text, listing_id::text, applicant_id::text,
	application_date, COALESCE(status,'pending'), COALESCE(applicant_full_name,''), applicant_dob,
	COALESCE(applicant_id_number,''), COALESCE(applicant_phone,''), COALESCE(applicant_email,''),
	current_address, COALESCE(emergency_contact_name,''), COALESCE(emergency_contact_relationship,''),
	COALESCE(emergency_phone,''), monthly_income, COALESCE(is_employed,false), COALESCE(employer_name,''),
	COALESCE(job_title,''), COALESCE(employment_type,''), employment_start_date, COALESCE(work_phone,''),
	COALESCE(work_address,''), personal_references, previous_rentals, move_in_date,
	COALESCE(lease_term,0), COALESCE(additional_info,''), processed_by::text, processed_at,
	COALESCE(processing_notes,''), created_at, updated_at, created_by::text, updated_by::text`

func loadRentalApplications(ctx context.Context, tx pgx.Tx, listingID domain.ID) ([]propertyDomain.RentalApplication, error) {
	rows, err := tx.Query(ctx, "SELECT "+rentalApplicationCols+" FROM property.rental_applications WHERE listing_id = $1 ORDER BY application_date DESC", listingID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var apps []propertyDomain.RentalApplication
	for rows.Next() {
		a, e := scanRentalApplication(rows)
		if e != nil {
			return nil, e
		}
		apps = append(apps, a)
	}
	return apps, rows.Err()
}

func scanRentalApplication(rows pgx.Rows) (propertyDomain.RentalApplication, error) {
	var (
		a                                                              propertyDomain.RentalApplication
		idStr, tenantIDStr, listingIDStr, applicantIDStr, createdByStr string
		processedByStr, updatedByStr                                   *string
		status, fullName, idNumber, phone, email                       string
		emName, emRelationship, emPhone                                string
		isEmployed                                                     bool
		employerName, jobTitle, employmentType, workPhone, workAddr    string
		additionalInfo, processingNotes                                string
		leaseTerm                                                      int
		currentAddress, monthlyIncome, references, previousRentals     []byte
		applicationDate, createdAt, updatedAt                          time.Time
		applicantDOB, employmentStart, moveInDate, processedAt         *time.Time
	)
	if err := rows.Scan(&idStr, &tenantIDStr, &listingIDStr, &applicantIDStr, &applicationDate,
		&status, &fullName, &applicantDOB, &idNumber, &phone, &email, &currentAddress, &emName,
		&emRelationship, &emPhone, &monthlyIncome, &isEmployed, &employerName, &jobTitle,
		&employmentType, &employmentStart, &workPhone, &workAddr, &references, &previousRentals,
		&moveInDate, &leaseTerm, &additionalInfo, &processedByStr, &processedAt, &processingNotes,
		&createdAt, &updatedAt, &createdByStr, &updatedByStr); err != nil {
		return a, err
	}
	a.ApplicationDate = applicationDate
	a.Status = propertyDomain.ApplicationStatus(status)
	a.MonthlyIncome = moneyVal(monthlyIncome)
	a.LeaseTerm = leaseTerm
	a.AdditionalInfo = additionalInfo
	a.ProcessingNotes = processingNotes
	a.MoveInDate = derefTime(moveInDate)
	a.ProcessedAt = processedAt

	pi := propertyDomain.ApplicantPersonalInfo{
		FullName:    fullName,
		DateOfBirth: derefTime(applicantDOB),
		IDNumber:    idNumber,
		EmergencyContact: propertyDomain.EmergencyContact{
			Name:         emName,
			Relationship: emRelationship,
		},
	}
	if phone != "" {
		pi.Phone, _ = domain.NewPhone(phone)
	}
	if email != "" {
		pi.Email, _ = domain.NewEmail(email)
	}
	if emPhone != "" {
		pi.EmergencyContact.Phone, _ = domain.NewPhone(emPhone)
	}
	if len(currentAddress) > 0 {
		_ = json.Unmarshal(currentAddress, &pi.CurrentAddress)
	}
	a.PersonalInfo = pi

	a.Employment = propertyDomain.EmploymentInfo{
		IsEmployed:     isEmployed,
		EmployerName:   employerName,
		JobTitle:       jobTitle,
		EmploymentType: employmentType,
		StartDate:      employmentStart,
		WorkPhone:      workPhone,
		WorkAddress:    workAddr,
	}
	if len(references) > 0 {
		_ = json.Unmarshal(references, &a.References)
	}
	if len(previousRentals) > 0 {
		_ = json.Unmarshal(previousRentals, &a.PreviousRentals)
	}

	var err error
	if a.ID, err = domain.ParseID(idStr); err != nil {
		return a, err
	}
	if a.TenantID, err = domain.ParseID(tenantIDStr); err != nil {
		return a, err
	}
	if a.ListingID, err = domain.ParseID(listingIDStr); err != nil {
		return a, err
	}
	if a.ApplicantID, err = domain.ParseID(applicantIDStr); err != nil {
		return a, err
	}
	if a.CreatedBy, err = domain.ParseID(createdByStr); err != nil {
		return a, err
	}
	if updatedByStr != nil && *updatedByStr != "" {
		if a.UpdatedBy, err = domain.ParseID(*updatedByStr); err != nil {
			return a, err
		}
	}
	if processedByStr != nil && *processedByStr != "" {
		pid, e := domain.ParseID(*processedByStr)
		if e != nil {
			return a, e
		}
		a.ProcessedBy = &pid
	}
	a.CreatedAt = createdAt
	a.UpdatedAt = updatedAt
	return a, nil
}

// derefTime returns the pointed-to time or the zero time when nil (for value
// time.Time domain fields backed by nullable date columns).
func derefTime(t *time.Time) time.Time {
	if t == nil {
		return time.Time{}
	}
	return *t
}
