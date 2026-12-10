package repositories

import (
	"context"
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

// SalesListingRepository is the pgx implementation over the RLS-fenced pilot
// pool. property.sales_listings is FORCE RLS; every method runs inside
// database.InTenantTx (enlist-or-open). Explicit column projections keep it
// working against both the AutoMigrate test schema and the real Goose schema.
// The Property preload reuses the property core pass's propertyToDomain +
// loadImages/loadDocuments (via attachProperty); Offers load through
// loadSalesOffers. Legacy contact_*_country_code/_validated columns are not
// modelled by the domain and keep their DB defaults.
type SalesListingRepository struct {
	pool *pgxpool.Pool
}

func NewSalesListingRepository(pool *pgxpool.Pool) *SalesListingRepository {
	return &SalesListingRepository{pool: pool}
}

// salesListingCols is the read projection against property.sales_listings alone.
const salesListingCols = `id::text, tenant_id::text, property_id::text, COALESCE(listing_type,''),
	COALESCE(status,'draft'), price, COALESCE(description,''), COALESCE(is_exclusive,false),
	listed_by::text, listed_at, expires_at, COALESCE(commission_rate,0)::float8, minimum_offer,
	COALESCE(contact_name,''), COALESCE(contact_phone,''), COALESCE(contact_email,''),
	COALESCE(contact_whatsapp,''), COALESCE(preferred_contact,''), COALESCE(viewing_days,''),
	COALESCE(viewing_start_time,''), COALESCE(viewing_end_time,''), COALESCE(notice_required,0),
	COALESCE(max_group_size,0), COALESCE(requires_approval,false), COALESCE(special_notes,''),
	marketing_channels, featured_until, COALESCE(view_count,0), COALESCE(inquiry_count,0),
	COALESCE(viewing_count,0), created_at, updated_at, created_by::text, updated_by::text`

// salesListingColsSL is the same projection qualified with the sl alias, for the
// SearchListings JOIN against property.properties (avoids column ambiguity).
const salesListingColsSL = `sl.id::text, sl.tenant_id::text, sl.property_id::text, COALESCE(sl.listing_type,''),
	COALESCE(sl.status,'draft'), sl.price, COALESCE(sl.description,''), COALESCE(sl.is_exclusive,false),
	sl.listed_by::text, sl.listed_at, sl.expires_at, COALESCE(sl.commission_rate,0)::float8, sl.minimum_offer,
	COALESCE(sl.contact_name,''), COALESCE(sl.contact_phone,''), COALESCE(sl.contact_email,''),
	COALESCE(sl.contact_whatsapp,''), COALESCE(sl.preferred_contact,''), COALESCE(sl.viewing_days,''),
	COALESCE(sl.viewing_start_time,''), COALESCE(sl.viewing_end_time,''), COALESCE(sl.notice_required,0),
	COALESCE(sl.max_group_size,0), COALESCE(sl.requires_approval,false), COALESCE(sl.special_notes,''),
	sl.marketing_channels, sl.featured_until, COALESCE(sl.view_count,0), COALESCE(sl.inquiry_count,0),
	COALESCE(sl.viewing_count,0), sl.created_at, sl.updated_at, sl.created_by::text, sl.updated_by::text`

const salesListingInsertCols = `id, tenant_id, property_id, listing_type, status, price, description,
	is_exclusive, listed_by, listed_at, expires_at, commission_rate, minimum_offer, contact_name,
	contact_phone, contact_email, contact_whatsapp, preferred_contact, viewing_days,
	viewing_start_time, viewing_end_time, notice_required, max_group_size, requires_approval,
	special_notes, marketing_channels, featured_until, view_count, inquiry_count, viewing_count,
	created_at, updated_at, created_by, updated_by`

func scanSalesListing(row pgx.Row) (*propertyDomain.SalesListing, error) {
	var (
		idStr, tenantIDStr, propertyIDStr, listedByStr, createdByStr string
		updatedByStr                                                 *string
		listingType, status, description                             string
		contactName, contactPhone, contactEmail, whatsapp, preferred string
		viewingDays, startTime, endTime, specialNotes                string
		isExclusive, requiresApproval                                bool
		commissionRate                                               float64
		noticeRequired, maxGroupSize                                 int
		viewCount, inquiryCount, viewingCount                        int
		price, minimumOffer, marketingChannels                       []byte
		listedAt, createdAt, updatedAt                               time.Time
		expiresAt, featuredUntil                                     *time.Time
	)
	if err := row.Scan(&idStr, &tenantIDStr, &propertyIDStr, &listingType, &status, &price,
		&description, &isExclusive, &listedByStr, &listedAt, &expiresAt, &commissionRate, &minimumOffer,
		&contactName, &contactPhone, &contactEmail, &whatsapp, &preferred, &viewingDays,
		&startTime, &endTime, &noticeRequired, &maxGroupSize, &requiresApproval, &specialNotes,
		&marketingChannels, &featuredUntil, &viewCount, &inquiryCount, &viewingCount,
		&createdAt, &updatedAt, &createdByStr, &updatedByStr); err != nil {
		return nil, err
	}
	l := &propertyDomain.SalesListing{
		ListingType:       propertyDomain.ListingType(listingType),
		Status:            propertyDomain.ListingStatus(status),
		Price:             moneyVal(price),
		Description:       description,
		IsExclusive:       isExclusive,
		ListedAt:          listedAt,
		ExpiresAt:         expiresAt,
		CommissionRate:    commissionRate,
		MinimumOffer:      moneyPtrFromBytes(minimumOffer),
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

// contactInfoFrom rebuilds the embedded ContactInfo value object from its columns.
func contactInfoFrom(name, phone, email, whatsapp, preferred string) propertyDomain.ContactInfo {
	ci := propertyDomain.ContactInfo{ContactName: name, WhatsApp: whatsapp, PreferredContact: preferred}
	if phone != "" {
		ci.Phone, _ = domain.NewPhone(phone)
	}
	if email != "" {
		ci.Email, _ = domain.NewEmail(email)
	}
	return ci
}

// viewingRulesFrom rebuilds the embedded ViewingRules value object from its columns.
func viewingRulesFrom(days, start, end string, notice, maxGroup int, requiresApproval bool, notes string) propertyDomain.ViewingRules {
	return propertyDomain.ViewingRules{
		ViewingDays:      days,
		ViewingStartTime: start,
		ViewingEndTime:   end,
		NoticeRequired:   notice,
		MaxGroupSize:     maxGroup,
		RequiresApproval: requiresApproval,
		SpecialNotes:     notes,
	}
}

func (r *SalesListingRepository) upsert(ctx context.Context, l *propertyDomain.SalesListing) error {
	price, err := marshalMoneyPtr(&l.Price)
	if err != nil {
		return err
	}
	minOffer, err := marshalMoneyPtr(l.MinimumOffer)
	if err != nil {
		return err
	}
	updatedBy := l.UpdatedBy
	if updatedBy.IsEmpty() {
		updatedBy = l.CreatedBy
	}
	args := []interface{}{
		l.ID.String(), l.TenantID.String(), l.PropertyID.String(), string(l.ListingType),
		propertyOrDefault(string(l.Status), "draft"), price, l.Description, l.IsExclusive,
		l.ListedBy.String(), timeOrNow(l.ListedAt), l.ExpiresAt, l.CommissionRate, minOffer,
		l.ContactInfo.ContactName, l.ContactInfo.Phone.String(), l.ContactInfo.Email.String(),
		l.ContactInfo.WhatsApp, l.ContactInfo.PreferredContact, l.ViewingRules.ViewingDays,
		l.ViewingRules.ViewingStartTime, l.ViewingRules.ViewingEndTime, l.ViewingRules.NoticeRequired,
		l.ViewingRules.MaxGroupSize, l.ViewingRules.RequiresApproval, l.ViewingRules.SpecialNotes,
		jsonbOrNil(l.MarketingChannels), l.FeaturedUntil, l.ViewCount, l.InquiryCount, l.ViewingCount,
		timeOrNow(l.CreatedAt), timeOrNow(l.UpdatedAt), l.CreatedBy.String(), updatedBy.String(),
	}
	return database.InTenantTx(ctx, r.pool, l.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `INSERT INTO property.sales_listings (`+salesListingInsertCols+`)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26,$27,$28,$29,$30,$31,$32,$33,$34)
				ON CONFLICT (id) DO UPDATE SET
					property_id=EXCLUDED.property_id, listing_type=EXCLUDED.listing_type, status=EXCLUDED.status,
					price=EXCLUDED.price, description=EXCLUDED.description, is_exclusive=EXCLUDED.is_exclusive,
					listed_by=EXCLUDED.listed_by, expires_at=EXCLUDED.expires_at, commission_rate=EXCLUDED.commission_rate,
					minimum_offer=EXCLUDED.minimum_offer, contact_name=EXCLUDED.contact_name, contact_phone=EXCLUDED.contact_phone,
					contact_email=EXCLUDED.contact_email, contact_whatsapp=EXCLUDED.contact_whatsapp,
					preferred_contact=EXCLUDED.preferred_contact, viewing_days=EXCLUDED.viewing_days,
					viewing_start_time=EXCLUDED.viewing_start_time, viewing_end_time=EXCLUDED.viewing_end_time,
					notice_required=EXCLUDED.notice_required, max_group_size=EXCLUDED.max_group_size,
					requires_approval=EXCLUDED.requires_approval, special_notes=EXCLUDED.special_notes,
					marketing_channels=EXCLUDED.marketing_channels, featured_until=EXCLUDED.featured_until,
					view_count=EXCLUDED.view_count, inquiry_count=EXCLUDED.inquiry_count, viewing_count=EXCLUDED.viewing_count,
					updated_at=EXCLUDED.updated_at, updated_by=EXCLUDED.updated_by`,
				args...)
			return err
		})
}

func (r *SalesListingRepository) Create(ctx context.Context, listing *propertyDomain.SalesListing) error {
	return r.upsert(ctx, listing)
}
func (r *SalesListingRepository) Update(ctx context.Context, listing *propertyDomain.SalesListing) error {
	return r.upsert(ctx, listing)
}
func (r *SalesListingRepository) Save(ctx context.Context, listing *propertyDomain.SalesListing) error {
	return r.upsert(ctx, listing)
}

func (r *SalesListingRepository) Delete(ctx context.Context, id domain.ID) error {
	return database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, "DELETE FROM property.sales_listings WHERE id = $1", id.String())
			return err
		})
}

// enrich replicates GORM's Preload chain for a single listing within the tx.
func (r *SalesListingRepository) enrich(ctx context.Context, tx pgx.Tx, l *propertyDomain.SalesListing, withImages, withDocs, withOffers bool) error {
	p, err := attachProperty(ctx, tx, l.PropertyID, withImages, withDocs)
	if err != nil {
		return err
	}
	l.Property = p
	if withOffers {
		offers, err := loadSalesOffers(ctx, tx, l.ID)
		if err != nil {
			return err
		}
		l.Offers = offers
	}
	return nil
}

func (r *SalesListingRepository) one(ctx context.Context, tenant, where string, args []interface{}, withImages, withDocs, withOffers bool) (*propertyDomain.SalesListing, error) {
	var out *propertyDomain.SalesListing
	err := database.InTenantTx(ctx, r.pool, tenant, database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			l, e := scanSalesListing(tx.QueryRow(ctx, "SELECT "+salesListingCols+" FROM property.sales_listings WHERE "+where, args...))
			if e != nil {
				if errors.Is(e, pgx.ErrNoRows) {
					return domain.NewNotFoundError("SalesListing", "")
				}
				return e
			}
			if e := r.enrich(ctx, tx, l, withImages, withDocs, withOffers); e != nil {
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

func (r *SalesListingRepository) many(ctx context.Context, tenant, sqlText string, args []interface{}, withImages, withDocs, withOffers bool) ([]*propertyDomain.SalesListing, error) {
	var out []*propertyDomain.SalesListing
	err := database.InTenantTx(ctx, r.pool, tenant, database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, e := tx.Query(ctx, sqlText, args...)
			if e != nil {
				return e
			}
			defer rows.Close()
			var listings []*propertyDomain.SalesListing
			for rows.Next() {
				l, e := scanSalesListing(rows)
				if e != nil {
					return e
				}
				listings = append(listings, l)
			}
			if e := rows.Err(); e != nil {
				return e
			}
			for _, l := range listings {
				if e := r.enrich(ctx, tx, l, withImages, withDocs, withOffers); e != nil {
					return e
				}
			}
			out = listings
			return nil
		})
	return out, err
}

func (r *SalesListingRepository) FindByID(ctx context.Context, id domain.ID) (*propertyDomain.SalesListing, error) {
	return r.one(ctx, database.TenantFromContext(ctx), "id = $1", []interface{}{id.String()}, true, true, true)
}

func (r *SalesListingRepository) FindByIDWithProperty(ctx context.Context, id domain.ID) (*propertyDomain.SalesListing, error) {
	return r.one(ctx, database.TenantFromContext(ctx), "id = $1", []interface{}{id.String()}, true, true, false)
}

func (r *SalesListingRepository) FindByIDWithOffers(ctx context.Context, id domain.ID) (*propertyDomain.SalesListing, error) {
	var out *propertyDomain.SalesListing
	err := database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			l, e := scanSalesListing(tx.QueryRow(ctx, "SELECT "+salesListingCols+" FROM property.sales_listings WHERE id = $1", id.String()))
			if e != nil {
				if errors.Is(e, pgx.ErrNoRows) {
					return domain.NewNotFoundError("SalesListing", id.String())
				}
				return e
			}
			offers, e := loadSalesOffers(ctx, tx, l.ID)
			if e != nil {
				return e
			}
			l.Offers = offers
			out = l
			return nil
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *SalesListingRepository) FindByProperty(ctx context.Context, propertyID domain.ID) ([]*propertyDomain.SalesListing, error) {
	return r.many(ctx, database.TenantFromContext(ctx),
		"SELECT "+salesListingCols+" FROM property.sales_listings WHERE property_id = $1 ORDER BY created_at DESC",
		[]interface{}{propertyID.String()}, false, false, true)
}

func (r *SalesListingRepository) FindActive(ctx context.Context, tenantID domain.ID, limit, offset int) ([]*propertyDomain.SalesListing, int64, error) {
	return r.pagedByFilter(ctx, tenantID, "tenant_id = $1 AND status = $2",
		[]interface{}{tenantID.String(), string(propertyDomain.ListingStatusActive)}, "created_at DESC", limit, offset)
}

func (r *SalesListingRepository) FindByStatus(ctx context.Context, status propertyDomain.ListingStatus, tenantID domain.ID, limit, offset int) ([]*propertyDomain.SalesListing, int64, error) {
	return r.pagedByFilter(ctx, tenantID, "status = $1 AND tenant_id = $2",
		[]interface{}{string(status), tenantID.String()}, "created_at DESC", limit, offset)
}

func (r *SalesListingRepository) FindByPriceRange(ctx context.Context, minPrice, maxPrice domain.Money, tenantID domain.ID, limit, offset int) ([]*propertyDomain.SalesListing, int64, error) {
	return r.pagedByFilter(ctx, tenantID, "tenant_id = $1 AND (price->>'amount')::bigint BETWEEN $2 AND $3",
		[]interface{}{tenantID.String(), minPrice.Amount, maxPrice.Amount}, "(price->>'amount')::bigint ASC", limit, offset)
}

// pagedByFilter counts then pages a simple WHERE, enriching Property+Images (the
// common GORM preload for these list methods).
func (r *SalesListingRepository) pagedByFilter(ctx context.Context, tenantID domain.ID, where string, args []interface{}, orderBy string, limit, offset int) ([]*propertyDomain.SalesListing, int64, error) {
	var total int64
	if err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, "SELECT COUNT(*) FROM property.sales_listings WHERE "+where, args...).Scan(&total)
		}); err != nil {
		return nil, 0, err
	}
	sqlText := "SELECT " + salesListingCols + " FROM property.sales_listings WHERE " + where + " ORDER BY " + orderBy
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

func (r *SalesListingRepository) FindExpiring(ctx context.Context, days int, tenantID domain.ID) ([]*propertyDomain.SalesListing, error) {
	return r.many(ctx, tenantID.String(),
		"SELECT "+salesListingCols+" FROM property.sales_listings WHERE tenant_id = $1 AND expires_at IS NOT NULL AND expires_at <= NOW() + make_interval(days => $2) ORDER BY expires_at ASC",
		[]interface{}{tenantID.String(), days}, false, false, false)
}

var salesSortColumns = map[string]string{
	"price":      "(sl.price->>'amount')::bigint",
	"area":       "p.total_area",
	"created_at": "sl.created_at",
}

func (r *SalesListingRepository) SearchListings(ctx context.Context, criteria propertyDomain.ListingSearchCriteria) ([]*propertyDomain.SalesListing, int64, error) {
	clauses := []string{"sl.tenant_id = $1"}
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
		add("sl.status = $%d", string(*criteria.Status))
	}
	if criteria.MinPrice != nil {
		add("(sl.price->>'amount')::bigint >= $%d", criteria.MinPrice.Amount)
	}
	if criteria.MaxPrice != nil {
		add("(sl.price->>'amount')::bigint <= $%d", criteria.MaxPrice.Amount)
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
		add("sl.listed_by = $%d", criteria.AgentID.String())
	}
	if criteria.Keywords != nil && *criteria.Keywords != "" {
		args = append(args, *criteria.Keywords)
		clauses = append(clauses, searchsql.AnyContains([]string{"sl.description", "p.title", "p.description"}, fmt.Sprintf("$%d", len(args))))
	}
	where := strings.Join(clauses, " AND ")
	from := " FROM property.sales_listings sl JOIN property.properties p ON p.id = sl.property_id WHERE " + where

	var total int64
	if err := database.InTenantTx(ctx, r.pool, criteria.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, "SELECT COUNT(*)"+from, args...).Scan(&total)
		}); err != nil {
		return nil, 0, err
	}

	orderBy := "sl.created_at DESC"
	if criteria.SortBy != "" {
		col, ok := salesSortColumns[criteria.SortBy]
		if !ok {
			col = "sl.created_at"
		}
		dir := "DESC"
		if criteria.SortOrder == "asc" {
			dir = "ASC"
		}
		orderBy = col + " " + dir
	}
	sqlText := "SELECT " + salesListingColsSL + from + " ORDER BY " + orderBy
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

func (r *SalesListingRepository) CountByAgent(ctx context.Context, agentID domain.ID, tenantID domain.ID) (int64, error) {
	var count int64
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, "SELECT COUNT(*) FROM property.sales_listings WHERE listed_by = $1 AND tenant_id = $2", agentID.String(), tenantID.String()).Scan(&count)
		})
	return count, err
}

func (r *SalesListingRepository) GetListingStats(ctx context.Context, tenantID domain.ID) (propertyDomain.SalesListingStats, error) {
	stats := propertyDomain.SalesListingStats{
		ByStatus:       make(map[propertyDomain.ListingStatus]int64),
		ByPropertyType: make(map[propertyDomain.PropertyType]int64),
	}
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var avg *float64
			if e := tx.QueryRow(ctx, `
				SELECT COUNT(*), COUNT(*) FILTER (WHERE status = 'active'),
					AVG((price->>'amount')::bigint), COALESCE(SUM(view_count),0),
					COALESCE(SUM(inquiry_count),0), COALESCE(SUM(viewing_count),0)
				FROM property.sales_listings WHERE tenant_id = $1`, tenantID.String()).Scan(
				&stats.TotalListings, &stats.ActiveListings, &avg, &stats.TotalViews, &stats.TotalInquiries, &stats.TotalOffers); e != nil {
				return e
			}
			if avg != nil {
				stats.AveragePrice = domain.Money{Amount: int64(*avg), Currency: "USD"}
			}
			if e := scanCountMap(ctx, tx, "SELECT status, COUNT(*) FROM property.sales_listings WHERE tenant_id = $1 GROUP BY status", tenantID.String(),
				func(k string, c int64) { stats.ByStatus[propertyDomain.ListingStatus(k)] = c }); e != nil {
				return e
			}
			return scanCountMap(ctx, tx, "SELECT p.property_type, COUNT(*) FROM property.sales_listings sl JOIN property.properties p ON p.id = sl.property_id WHERE sl.tenant_id = $1 GROUP BY p.property_type", tenantID.String(),
				func(k string, c int64) { stats.ByPropertyType[propertyDomain.PropertyType(k)] = c })
		})
	return stats, err
}

// scanCountMap runs a (key, count) grouped query and feeds each row to set.
func scanCountMap(ctx context.Context, tx pgx.Tx, sqlText string, arg interface{}, set func(string, int64)) error {
	rows, err := tx.Query(ctx, sqlText, arg)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var k string
		var c int64
		if err := rows.Scan(&k, &c); err != nil {
			return err
		}
		set(k, c)
	}
	return rows.Err()
}

// ---- SalesOffer preload ----

const salesOfferCols = `id::text, tenant_id::text, listing_id::text, buyer_id::text, offer_amount,
	offer_date, expiry_date, COALESCE(status,'pending'), conditions, COALESCE(message,''),
	COALESCE(cash_offer,false), COALESCE(financing_type,''), down_payment, response_date,
	COALESCE(response_message,''), counter_offer, created_at, updated_at, created_by::text, updated_by::text`

func loadSalesOffers(ctx context.Context, tx pgx.Tx, listingID domain.ID) ([]propertyDomain.SalesOffer, error) {
	rows, err := tx.Query(ctx, "SELECT "+salesOfferCols+" FROM property.sales_offers WHERE listing_id = $1 ORDER BY offer_date DESC", listingID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var offers []propertyDomain.SalesOffer
	for rows.Next() {
		var (
			idStr, tenantIDStr, listingIDStr, buyerIDStr, createdByStr string
			updatedByStr                                               *string
			status, message, financingType, responseMessage            string
			cashOffer                                                  bool
			offerAmount, conditions, downPayment, counterOffer         []byte
			offerDate, expiryDate, createdAt, updatedAt                time.Time
			responseDate                                               *time.Time
		)
		if err := rows.Scan(&idStr, &tenantIDStr, &listingIDStr, &buyerIDStr, &offerAmount,
			&offerDate, &expiryDate, &status, &conditions, &message, &cashOffer, &financingType,
			&downPayment, &responseDate, &responseMessage, &counterOffer, &createdAt, &updatedAt,
			&createdByStr, &updatedByStr); err != nil {
			return nil, err
		}
		o := propertyDomain.SalesOffer{
			OfferAmount:     moneyVal(offerAmount),
			OfferDate:       offerDate,
			ExpiryDate:      expiryDate,
			Status:          propertyDomain.OfferStatus(status),
			Conditions:      ppJSON(conditions),
			Message:         message,
			CashOffer:       cashOffer,
			FinancingType:   financingType,
			DownPayment:     moneyPtrFromBytes(downPayment),
			ResponseDate:    responseDate,
			ResponseMessage: responseMessage,
			CounterOffer:    moneyPtrFromBytes(counterOffer),
		}
		var err error
		if o.ID, err = domain.ParseID(idStr); err != nil {
			return nil, err
		}
		if o.TenantID, err = domain.ParseID(tenantIDStr); err != nil {
			return nil, err
		}
		if o.ListingID, err = domain.ParseID(listingIDStr); err != nil {
			return nil, err
		}
		if o.BuyerID, err = domain.ParseID(buyerIDStr); err != nil {
			return nil, err
		}
		if o.CreatedBy, err = domain.ParseID(createdByStr); err != nil {
			return nil, err
		}
		if updatedByStr != nil && *updatedByStr != "" {
			if o.UpdatedBy, err = domain.ParseID(*updatedByStr); err != nil {
				return nil, err
			}
		}
		o.CreatedAt = createdAt
		o.UpdatedAt = updatedAt
		offers = append(offers, o)
	}
	return offers, rows.Err()
}
