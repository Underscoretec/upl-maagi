package repositories

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/search/domain"
	shared "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/searchsql"
)

// PostgreSQLSearchRepository implements advanced search using PostgreSQL (pgx)
// with JSONB and (in prod) PostGIS support. Every query runs inside
// database.RunInTenantTx over the shared pilot pool, so the tenant GUC + role are
// set and the underlying RLS-fenced tables are scoped consistently; the explicit
// `tenant_id = ?` predicates are preserved from the original GORM implementation.
type PostgreSQLSearchRepository struct {
	pilotPool *pgxpool.Pool
	logger    shared.Logger
}

// NewPostgreSQLSearchRepository creates a new pgx-backed PostgreSQL search repository.
func NewPostgreSQLSearchRepository(pilotPool *pgxpool.Pool, logger shared.Logger) *PostgreSQLSearchRepository {
	return &PostgreSQLSearchRepository{
		pilotPool: pilotPool,
		logger:    logger,
	}
}

// runRead runs fn inside a tenant-scoped read transaction on the pilot pool.
func (r *PostgreSQLSearchRepository) runRead(ctx context.Context, fn func(ctx context.Context, tx pgx.Tx) error) error {
	tenantID := r.getCurrentTenantID(ctx)
	return database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx), fn)
}

// Search performs a comprehensive search across multiple entity types
func (r *PostgreSQLSearchRepository) Search(ctx context.Context, query domain.SearchQuery) (*domain.SearchResult, error) {
	result := &domain.SearchResult{}
	startTime := time.Now()

	for _, searchType := range query.SearchTypes {
		switch searchType {
		case domain.SearchTypeProperty, domain.SearchTypeAll:
			properties, total, err := r.SearchProperties(ctx, query)
			if err != nil {
				r.logger.Error("Property search failed", shared.Field{Key: "error", Value: err.Error()})
				continue
			}
			result.Properties = properties
			if result.TotalResults == 0 {
				result.TotalResults = total
			}

		case domain.SearchTypeSalesListing:
			salesListings, total, err := r.SearchSalesListings(ctx, query)
			if err != nil {
				r.logger.Error("Sales listing search failed", shared.Field{Key: "error", Value: err.Error()})
				continue
			}
			result.SalesListings = salesListings
			if result.TotalResults == 0 {
				result.TotalResults = total
			}

		case domain.SearchTypeRentalListing:
			rentalListings, total, err := r.SearchRentalListings(ctx, query)
			if err != nil {
				r.logger.Error("Rental listing search failed", shared.Field{Key: "error", Value: err.Error()})
				continue
			}
			result.RentalListings = rentalListings
			if result.TotalResults == 0 {
				result.TotalResults = total
			}

		case domain.SearchTypeOwner:
			owners, total, err := r.SearchOwners(ctx, query)
			if err != nil {
				r.logger.Error("Owner search failed", shared.Field{Key: "error", Value: err.Error()})
				continue
			}
			result.Owners = owners
			if result.TotalResults == 0 {
				result.TotalResults = total
			}

		case domain.SearchTypeRenter, domain.SearchTypeTenant:
			renters, total, err := r.SearchRenters(ctx, query)
			if err != nil {
				r.logger.Error("Renter search failed", shared.Field{Key: "error", Value: err.Error()})
				continue
			}
			result.Renters = renters
			if result.TotalResults == 0 {
				result.TotalResults = total
			}
		}
	}

	result.ExecutionTime = time.Since(startTime)
	return result, nil
}

// SearchProperties searches for properties with advanced filtering
func (r *PostgreSQLSearchRepository) SearchProperties(ctx context.Context, query domain.SearchQuery) ([]domain.PropertyResult, int64, error) {
	tenantID := r.getCurrentTenantID(ctx)

	c := &sqlCond{}
	c.add("p.tenant_id = ?", tenantID.String())
	r.applyPropertyFilters(c, query, "p")
	r.applyLocationFilters(c, query, "p")
	r.applyFinancialFilters(c, query, "p")
	r.applyDateFilters(c, query, "p")
	if query.Query != "" {
		sq := strings.TrimSpace(query.Query)
		c.add(searchsql.AnyContains([]string{"p.title", "p.property_code", "p.description", "p.city", "p.neighborhood"}, "?"), sq, sq, sq, sq, sq)
	}
	if query.Options != nil && !query.Options.IncludeInactive {
		c.add("p.property_status != 'inactive'")
	}

	relevance := "0.0"
	if query.Query != "" {
		relevance = "1.0"
	}

	var (
		results []domain.PropertyResult
		total   int64
	)
	err := r.runRead(ctx, func(ctx context.Context, tx pgx.Tx) error {
		where, args, next := c.buildWhere(1)
		if e := tx.QueryRow(ctx, "SELECT count(*) FROM property.properties p"+where, args...).Scan(&total); e != nil {
			return fmt.Errorf("failed to count properties: %w", e)
		}
		selectSQL := `SELECT
			p.id, COALESCE(p.title, '') as title, COALESCE(p.description, '') as description,
			p.property_type, p.property_status,
			COALESCE(p.city, '') as city, COALESCE(p.region, '') as region,
			p.latitude, p.longitude, p.bedrooms, p.bathrooms,
			p.total_area, p.created_at, p.updated_at,
			COALESCE(sl.price, '{}') as sales_price,
			COALESCE(rl.monthly_rent, '{}') as monthly_rent,
			` + relevance + ` as relevance_score
			FROM property.properties p
			LEFT JOIN property.sales_listings sl ON p.id = sl.property_id AND sl.status = 'active'
			LEFT JOIN property.rental_listings rl ON p.id = rl.property_id AND rl.status = 'active'` +
			where + " ORDER BY p." + r.buildOrderClause(query) + limitOffset(query, &args, &next)
		rows, e := tx.Query(ctx, selectSQL, args...)
		if e != nil {
			return fmt.Errorf("failed to search properties: %w", e)
		}
		props, e := pgx.CollectRows(rows, pgx.RowToStructByNameLax[PropertyWithDetails])
		if e != nil {
			return fmt.Errorf("failed to scan properties: %w", e)
		}
		results = make([]domain.PropertyResult, len(props))
		for i, p := range props {
			results[i] = r.convertToPropertyResult(p)
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return results, total, nil
}

// SearchSalesListings searches for sales listings
func (r *PostgreSQLSearchRepository) SearchSalesListings(ctx context.Context, query domain.SearchQuery) ([]domain.SalesListingResult, int64, error) {
	tenantID := r.getCurrentTenantID(ctx)

	c := &sqlCond{}
	c.add("sl.tenant_id = ?", tenantID.String())
	r.applySalesListingFilters(c, query)
	r.applyPropertyFilters(c, query, "p")
	r.applyLocationFilters(c, query, "p")
	r.applyFinancialFilters(c, query, "sl")
	r.applyDateFilters(c, query, "sl")

	const from = "property.sales_listings sl JOIN property.properties p ON sl.property_id = p.id"

	var (
		results []domain.SalesListingResult
		total   int64
	)
	err := r.runRead(ctx, func(ctx context.Context, tx pgx.Tx) error {
		where, args, next := c.buildWhere(1)
		if e := tx.QueryRow(ctx, "SELECT count(*) FROM "+from+where, args...).Scan(&total); e != nil {
			return fmt.Errorf("failed to count sales listings: %w", e)
		}
		selectSQL := `SELECT
			sl.id as listing_id, sl.price, sl.commission_rate, sl.is_exclusive,
			sl.listed_at, sl.expires_at, sl.view_count, sl.inquiry_count,
			p.id, COALESCE(p.title, '') as title, COALESCE(p.description, '') as description,
			p.property_type, p.property_status,
			COALESCE(p.city, '') as city, COALESCE(p.region, '') as region,
			p.latitude, p.longitude, p.bedrooms, p.bathrooms,
			p.total_area, p.created_at, p.updated_at
			FROM ` + from + where + " ORDER BY " + r.buildOrderClause(query) + limitOffset(query, &args, &next)
		rows, e := tx.Query(ctx, selectSQL, args...)
		if e != nil {
			return fmt.Errorf("failed to search sales listings: %w", e)
		}
		listings, e := pgx.CollectRows(rows, pgx.RowToStructByNameLax[SalesListingWithProperty])
		if e != nil {
			return fmt.Errorf("failed to scan sales listings: %w", e)
		}
		results = make([]domain.SalesListingResult, len(listings))
		for i, l := range listings {
			results[i] = r.convertToSalesListingResult(l)
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return results, total, nil
}

// SearchRentalListings searches for rental listings
func (r *PostgreSQLSearchRepository) SearchRentalListings(ctx context.Context, query domain.SearchQuery) ([]domain.RentalListingResult, int64, error) {
	tenantID := r.getCurrentTenantID(ctx)

	c := &sqlCond{}
	c.add("rl.tenant_id = ?", tenantID.String())
	r.applyRentalListingFilters(c, query)
	r.applyPropertyFilters(c, query, "p")
	r.applyLocationFilters(c, query, "p")
	r.applyFinancialFilters(c, query, "rl")
	r.applyDateFilters(c, query, "rl")

	const from = "property.rental_listings rl JOIN property.properties p ON rl.property_id = p.id"

	var (
		results []domain.RentalListingResult
		total   int64
	)
	err := r.runRead(ctx, func(ctx context.Context, tx pgx.Tx) error {
		where, args, next := c.buildWhere(1)
		if e := tx.QueryRow(ctx, "SELECT count(*) FROM "+from+where, args...).Scan(&total); e != nil {
			return fmt.Errorf("failed to count rental listings: %w", e)
		}
		selectSQL := `SELECT
			rl.id as listing_id, rl.monthly_rent, rl.security_deposit,
			rl.min_lease_term, rl.max_lease_term, rl.pets_allowed, rl.smoking_allowed,
			rl.listed_at, rl.expires_at, rl.view_count, rl.inquiry_count,
			p.id, COALESCE(p.title, '') as title, COALESCE(p.description, '') as description,
			p.property_type, p.property_status,
			COALESCE(p.city, '') as city, COALESCE(p.region, '') as region,
			p.latitude, p.longitude, p.bedrooms, p.bathrooms,
			p.total_area, p.created_at, p.updated_at
			FROM ` + from + where + " ORDER BY " + r.buildOrderClause(query) + limitOffset(query, &args, &next)
		rows, e := tx.Query(ctx, selectSQL, args...)
		if e != nil {
			return fmt.Errorf("failed to search rental listings: %w", e)
		}
		listings, e := pgx.CollectRows(rows, pgx.RowToStructByNameLax[RentalListingWithProperty])
		if e != nil {
			return fmt.Errorf("failed to scan rental listings: %w", e)
		}
		results = make([]domain.RentalListingResult, len(listings))
		for i, l := range listings {
			results[i] = r.convertToRentalListingResult(l)
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return results, total, nil
}

// SearchOwners searches for property owners with advanced filtering
func (r *PostgreSQLSearchRepository) SearchOwners(ctx context.Context, query domain.SearchQuery) ([]domain.OwnerResult, int64, error) {
	tenantID := r.getCurrentTenantID(ctx)

	c := &sqlCond{}
	c.add("o.tenant_id = ?", tenantID.String())
	r.applyOwnerFilters(c, query)
	r.applyDateFilters(c, query, "o")
	if query.Query != "" && query.Options != nil && query.Options.FullTextSearch {
		sq := strings.TrimSpace(query.Query)
		c.add(searchsql.AnyContains([]string{"o.first_name", "o.last_name", "COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, '')", "o.email", "o.company_name"}, "?"), sq, sq, sq, sq, sq)
	}

	var (
		results []domain.OwnerResult
		total   int64
	)
	err := r.runRead(ctx, func(ctx context.Context, tx pgx.Tx) error {
		where, args, next := c.buildWhere(1)
		if e := tx.QueryRow(ctx, "SELECT count(*) FROM owner.owners o"+where, args...).Scan(&total); e != nil {
			return fmt.Errorf("failed to count owners: %w", e)
		}
		selectSQL := `SELECT
			o.id,
			COALESCE(o.first_name, '') as first_name, COALESCE(o.last_name, '') as last_name,
			COALESCE(o.email, '') as email, COALESCE(o.phone, '') as phone,
			COALESCE(o.owner_type, '') as owner_type, COALESCE(o.status, '') as owner_status,
			COALESCE(o.company_name, '') as company_name, COALESCE(o.tax_id, '') as tax_id,
			o.created_at, o.updated_at,
			COUNT(DISTINCT p.id) as properties_count,
			COUNT(DISTINCT CASE WHEN sl.status = 'active' THEN sl.id END) +
			COUNT(DISTINCT CASE WHEN rl.status = 'active' THEN rl.id END) as active_listings,
			COUNT(DISTINCT CASE WHEN l.status = 'active' THEN l.id END) as rented_properties,
			COALESCE(SUM(DISTINCT (p.current_value->>'amount')::numeric), 0) as total_portfolio_value,
			COALESCE(SUM(DISTINCT CASE WHEN l.status = 'active' THEN (l.monthly_rent->>'amount')::numeric END), 0) as monthly_rental_income
			FROM owner.owners o
			LEFT JOIN property.properties p ON o.id = p.owner_id
			LEFT JOIN property.sales_listings sl ON p.id = sl.property_id
			LEFT JOIN property.rental_listings rl ON p.id = rl.property_id
			LEFT JOIN rental.leases l ON p.id = l.property_id` + where +
			` GROUP BY o.id, o.first_name, o.last_name, o.email, o.phone, o.owner_type, o.status, o.company_name, o.tax_id, o.created_at, o.updated_at` +
			" ORDER BY " + r.buildOwnerOrderClause(query) + limitOffset(query, &args, &next)
		rows, e := tx.Query(ctx, selectSQL, args...)
		if e != nil {
			return fmt.Errorf("failed to search owners: %w", e)
		}
		owners, e := pgx.CollectRows(rows, pgx.RowToStructByNameLax[OwnerWithProperties])
		if e != nil {
			return fmt.Errorf("failed to scan owners: %w", e)
		}
		results = make([]domain.OwnerResult, len(owners))
		for i, o := range owners {
			results[i] = r.convertToOwnerResult(o, ctx)
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return results, total, nil
}

// SearchRenters searches for renters/tenants with advanced filtering.
// NOTE: retargeted from the removed rental.renter_profiles to rental.renters
// (renamed in migration 20251217000002).
func (r *PostgreSQLSearchRepository) SearchRenters(ctx context.Context, query domain.SearchQuery) ([]domain.RenterResult, int64, error) {
	tenantID := r.getCurrentTenantID(ctx)

	c := &sqlCond{}
	c.add("u.tenant_id = ?", tenantID.String())
	r.applyRenterFilters(c, query)
	r.applyDateFilters(c, query, "u")
	if query.Query != "" && query.Options != nil && query.Options.FullTextSearch {
		sq := strings.TrimSpace(query.Query)
		c.add(searchsql.AnyContains([]string{"u.first_name", "u.last_name", "COALESCE(u.first_name, '') || ' ' || COALESCE(u.last_name, '')", "u.email"}, "?"), sq, sq, sq, sq)
	}

	const from = "rental.renters rp JOIN identity.users u ON rp.id = u.id"

	var (
		results []domain.RenterResult
		total   int64
	)
	err := r.runRead(ctx, func(ctx context.Context, tx pgx.Tx) error {
		where, args, next := c.buildWhere(1)
		if e := tx.QueryRow(ctx, "SELECT count(*) FROM "+from+where, args...).Scan(&total); e != nil {
			return fmt.Errorf("failed to count renters: %w", e)
		}
		selectSQL := `SELECT
			u.id,
			COALESCE(u.first_name, '') as first_name, COALESCE(u.last_name, '') as last_name,
			COALESCE(u.email, '') as email, COALESCE(u.phone, '') as phone, 'renter' as renter_type,
			COALESCE(u.status, '') as renter_status, u.created_at, u.updated_at,
			rp.monthly_income, rp.credit_score, COALESCE(rp.employment_status, '') as employment_status,
			rp.income_verified, COALESCE(rp.credit_check_status, '') as credit_check_status,
			COALESCE(rp.status, '') as profile_status,
			COALESCE(rp.emergency_contact_name, '') as emergency_contact_name,
			COALESCE(rp.emergency_contact_phone, '') as emergency_contact_phone,
			CASE WHEN l.status = 'active' THEN true ELSE false END as has_active_lease,
			l.id as current_lease_id, COALESCE(l.status::text, '') as lease_status, l.start_date as lease_start_date,
			l.end_date as lease_end_date, l.monthly_rent as current_rent,
			COUNT(DISTINCT lh.id) as total_leases
			FROM ` + from + `
			LEFT JOIN rental.leases l ON u.id = l.renter_id AND l.status = 'active'
			LEFT JOIN rental.leases lh ON u.id = lh.renter_id
			LEFT JOIN property.properties p ON l.property_id = p.id` + where +
			` GROUP BY u.id, u.first_name, u.last_name, u.email, u.phone, u.status, u.created_at, u.updated_at, rp.monthly_income, rp.credit_score, rp.employment_status, rp.income_verified, rp.credit_check_status, rp.status, rp.emergency_contact_name, rp.emergency_contact_phone, l.id, l.status, l.start_date, l.end_date, l.monthly_rent` +
			" ORDER BY " + r.buildRenterOrderClause(query) + limitOffset(query, &args, &next)
		rows, e := tx.Query(ctx, selectSQL, args...)
		if e != nil {
			return fmt.Errorf("failed to search renters: %w", e)
		}
		renters, e := pgx.CollectRows(rows, pgx.RowToStructByNameLax[RenterWithLeases])
		if e != nil {
			return fmt.Errorf("failed to scan renters: %w", e)
		}
		results = make([]domain.RenterResult, len(renters))
		for i, rn := range renters {
			results[i] = r.convertToRenterResult(rn, ctx)
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return results, total, nil
}

// SearchByDistance performs geospatial search by distance
func (r *PostgreSQLSearchRepository) SearchByDistance(ctx context.Context, lat, lng, radiusKM float64, query domain.SearchQuery) (*domain.SearchResult, error) {
	if query.Location == nil {
		query.Location = &domain.LocationSearch{}
	}
	query.Location.GPS = &domain.GPSSearch{Latitude: lat, Longitude: lng, RadiusKM: radiusKM}
	return r.Search(ctx, query)
}

// SearchWithinBounds performs geospatial search within bounding box
func (r *PostgreSQLSearchRepository) SearchWithinBounds(ctx context.Context, bbox domain.BoundingBox, query domain.SearchQuery) (*domain.SearchResult, error) {
	if query.Location == nil {
		query.Location = &domain.LocationSearch{}
	}
	query.Location.BoundingBox = &bbox
	return r.Search(ctx, query)
}

// FullTextSearch performs PostgreSQL full-text search
func (r *PostgreSQLSearchRepository) FullTextSearch(ctx context.Context, searchText string, searchTypes []domain.SearchType, limit, offset int) (*domain.SearchResult, error) {
	query := domain.SearchQuery{
		Query:       searchText,
		SearchTypes: searchTypes,
		Limit:       limit,
		Offset:      offset,
		SortBy:      "relevance_score",
		SortOrder:   domain.SortOrderDESC,
		Options:     &domain.SearchOptions{FullTextSearch: true, FuzzyMatching: true},
	}
	return r.Search(ctx, query)
}

// FilterByJSONB performs advanced JSONB filtering. Returns raw row maps.
func (r *PostgreSQLSearchRepository) FilterByJSONB(ctx context.Context, table string, jsonbField string, filters map[string]interface{}) ([]interface{}, error) {
	c := &sqlCond{}
	for key, value := range filters {
		c.add(fmt.Sprintf("%s->>'%s' = ?", jsonbField, key), value)
	}
	var out []interface{}
	err := r.runRead(ctx, func(ctx context.Context, tx pgx.Tx) error {
		where, args, _ := c.buildWhere(1)
		rows, e := tx.Query(ctx, "SELECT * FROM "+table+where, args...)
		if e != nil {
			return e
		}
		maps, e := pgx.CollectRows(rows, pgx.RowToMap)
		if e != nil {
			return e
		}
		out = make([]interface{}, len(maps))
		for i := range maps {
			out[i] = maps[i]
		}
		return nil
	})
	return out, err
}

// GetSearchAggregations returns search result aggregations
func (r *PostgreSQLSearchRepository) GetSearchAggregations(ctx context.Context, query domain.SearchQuery) (map[string]interface{}, error) {
	tenantID := r.getCurrentTenantID(ctx)
	aggregations := make(map[string]interface{})

	_ = r.runRead(ctx, func(ctx context.Context, tx pgx.Tx) error {
		// Property type distribution
		type ptRow struct {
			PropertyType string `json:"property_type"`
			Count        int64  `json:"count"`
		}
		if rows, e := tx.Query(ctx,
			"SELECT property_type, COUNT(*) as count FROM property.properties WHERE tenant_id = $1 GROUP BY property_type",
			tenantID.String()); e == nil {
			if v, e2 := pgx.CollectRows(rows, pgx.RowToStructByName[ptRow]); e2 == nil {
				aggregations["property_types"] = v
			}
		}

		// Price range distribution
		type prRow struct {
			PriceRange string `json:"price_range"`
			Count      int64  `json:"count"`
		}
		if rows, e := tx.Query(ctx, `
			SELECT
				CASE
					WHEN (price->>'amount')::numeric < 100000 THEN 'Under 100K'
					WHEN (price->>'amount')::numeric < 500000 THEN '100K-500K'
					WHEN (price->>'amount')::numeric < 1000000 THEN '500K-1M'
					ELSE 'Over 1M'
				END as price_range,
				COUNT(*) as count
			FROM property.sales_listings
			WHERE tenant_id = $1 AND status = 'active'
			GROUP BY price_range`, tenantID.String()); e == nil {
			if v, e2 := pgx.CollectRows(rows, pgx.RowToStructByName[prRow]); e2 == nil {
				aggregations["price_ranges"] = v
			}
		}

		// Location distribution
		type locRow struct {
			City  string `json:"city"`
			Count int64  `json:"count"`
		}
		if rows, e := tx.Query(ctx,
			"SELECT city, COUNT(*) as count FROM property.properties WHERE tenant_id = $1 GROUP BY city ORDER BY count DESC LIMIT 10",
			tenantID.String()); e == nil {
			if v, e2 := pgx.CollectRows(rows, pgx.RowToStructByName[locRow]); e2 == nil {
				aggregations["top_cities"] = v
			}
		}
		return nil
	})

	return aggregations, nil
}

// GetLocationStats returns location-based statistics
func (r *PostgreSQLSearchRepository) GetLocationStats(ctx context.Context, location domain.LocationSearch) (*domain.LocationInsights, error) {
	tenantID := r.getCurrentTenantID(ctx)
	insights := &domain.LocationInsights{}

	c := &sqlCond{}
	c.add("p.tenant_id = ?", tenantID.String())
	r.applyLocationFilters(c, domain.SearchQuery{Location: &location}, "p")

	err := r.runRead(ctx, func(ctx context.Context, tx pgx.Tx) error {
		where, args, _ := c.buildWhere(1)

		var count int64
		if e := tx.QueryRow(ctx, "SELECT count(*) FROM property.properties p"+where, args...).Scan(&count); e != nil {
			return e
		}
		insights.PropertyDensity = float64(count)

		if rows, e := tx.Query(ctx, "SELECT DISTINCT city FROM property.properties p"+where, args...); e == nil {
			if cities, e2 := pgx.CollectRows(rows, pgx.RowTo[string]); e2 == nil {
				insights.CoveredAreas = cities
			}
		}

		var amount float64
		var currency string
		e := tx.QueryRow(ctx, `
			SELECT AVG((sl.price->>'amount')::numeric), sl.price->>'currency'
			FROM property.sales_listings sl
			JOIN property.properties p ON sl.property_id = p.id
			WHERE p.tenant_id = $1 AND sl.status = 'active'
			GROUP BY sl.price->>'currency'
			LIMIT 1`, tenantID.String()).Scan(&amount, &currency)
		if e == nil && amount > 0 {
			insights.AveragePrice = &shared.Money{Amount: int64(amount * 100), Currency: currency}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return insights, nil
}

// GetPriceStats returns price-based statistics
func (r *PostgreSQLSearchRepository) GetPriceStats(ctx context.Context, filters domain.FinancialFilters) (*domain.PriceInsights, error) {
	tenantID := r.getCurrentTenantID(ctx)
	insights := &domain.PriceInsights{}

	err := r.runRead(ctx, func(ctx context.Context, tx pgx.Tx) error {
		var avgPrice, medianPrice, minPrice, maxPrice float64
		var currency string
		e := tx.QueryRow(ctx, `
			SELECT
				AVG((price->>'amount')::numeric),
				PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY (price->>'amount')::numeric),
				MIN((price->>'amount')::numeric),
				MAX((price->>'amount')::numeric),
				price->>'currency'
			FROM property.sales_listings
			WHERE tenant_id = $1 AND status = 'active'
			GROUP BY price->>'currency'
			LIMIT 1`, tenantID.String()).Scan(&avgPrice, &medianPrice, &minPrice, &maxPrice, &currency)
		if e == nil {
			if avgPrice > 0 {
				insights.AveragePrice = &shared.Money{Amount: int64(avgPrice * 100), Currency: currency}
			}
			if medianPrice > 0 {
				insights.MedianPrice = &shared.Money{Amount: int64(medianPrice * 100), Currency: currency}
			}
			if minPrice > 0 && maxPrice > 0 {
				insights.PriceRange = &domain.PriceRange{
					MinPrice: &shared.Money{Amount: int64(minPrice * 100), Currency: currency},
					MaxPrice: &shared.Money{Amount: int64(maxPrice * 100), Currency: currency},
					Currency: currency,
				}
			}
		}

		distribution := make(map[string]int)
		if rows, e2 := tx.Query(ctx, `
			SELECT
				CASE
					WHEN (price->>'amount')::numeric < 100000 THEN 'Under 100K'
					WHEN (price->>'amount')::numeric < 500000 THEN '100K-500K'
					WHEN (price->>'amount')::numeric < 1000000 THEN '500K-1M'
					ELSE 'Over 1M'
				END as range,
				COUNT(*)::int as count
			FROM property.sales_listings
			WHERE tenant_id = $1 AND status = 'active'
			GROUP BY range`, tenantID.String()); e2 == nil {
			defer rows.Close()
			for rows.Next() {
				var rng string
				var cnt int
				if e3 := rows.Scan(&rng, &cnt); e3 == nil {
					distribution[rng] = cnt
				}
			}
			insights.PriceDistribution = distribution
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return insights, nil
}

// GetSearchSuggestions returns auto-complete suggestions
func (r *PostgreSQLSearchRepository) GetSearchSuggestions(ctx context.Context, partialQuery string, suggestionTypes []domain.SuggestionType, limit int) ([]domain.SearchSuggestion, error) {
	var suggestions []domain.SearchSuggestion
	if len(suggestionTypes) == 0 {
		return suggestions, nil
	}
	per := limit / len(suggestionTypes)
	for _, suggestionType := range suggestionTypes {
		switch suggestionType {
		case domain.SuggestionTypeLocation:
			suggestions = append(suggestions, r.getLocationSuggestions(ctx, partialQuery, per)...)
		case domain.SuggestionTypePropertyType:
			suggestions = append(suggestions, r.getPropertyTypeSuggestions(ctx, partialQuery, per)...)
		case domain.SuggestionTypeFeature:
			suggestions = append(suggestions, r.getFeatureSuggestions(ctx, partialQuery, per)...)
		}
	}
	return suggestions, nil
}

// GetPopularSearchTerms returns popular search terms for a tenant
func (r *PostgreSQLSearchRepository) GetPopularSearchTerms(ctx context.Context, tenantID shared.ID, limit int) ([]string, error) {
	commonTerms := []string{
		"apartment", "house", "commercial", "rent", "sale",
		"furnished", "pool", "garden", "parking", "security",
		"dakar", "thies", "saint-louis", "kaolack", "ziguinchor",
	}
	if limit > len(commonTerms) {
		limit = len(commonTerms)
	}
	return commonTerms[:limit], nil
}

// RecordSearchQuery records a search query for analytics
func (r *PostgreSQLSearchRepository) RecordSearchQuery(ctx context.Context, tenantID shared.ID, query domain.SearchQuery, resultCount int64) error {
	r.logger.Info("Search query recorded",
		shared.Field{Key: "tenant_id", Value: tenantID},
		shared.Field{Key: "query", Value: query.Query},
		shared.Field{Key: "result_count", Value: resultCount})
	return nil
}

// GetSearchAnalytics returns search analytics for a tenant
func (r *PostgreSQLSearchRepository) GetSearchAnalytics(ctx context.Context, tenantID shared.ID, dateRange domain.DateRangeFilters) (*domain.SearchAnalytics, error) {
	return &domain.SearchAnalytics{
		TotalSearches:  1000,
		UniqueUsers:    250,
		AverageResults: 15.5,
		ConversionRate: 0.12,
	}, nil
}

// ---------------------------------------------------------------------------
// Filter builders (append conditions to the dynamic WHERE)
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// Order + pagination + tenant helpers
// ---------------------------------------------------------------------------

func (r *PostgreSQLSearchRepository) getCurrentTenantID(ctx context.Context) shared.ID {
	if tenantID, ok := ctx.Value("tenant_id").(shared.ID); ok {
		return tenantID
	}
	if tenantIDStr, ok := ctx.Value("tenant_id").(string); ok {
		if parsed, err := shared.ParseID(tenantIDStr); err == nil {
			return parsed
		}
	}
	if tenantID := ctx.Value("tenant_id"); tenantID != nil {
		if stringer, ok := tenantID.(fmt.Stringer); ok {
			if parsed, err := shared.ParseID(stringer.String()); err == nil {
				return parsed
			}
		}
	}
	return shared.ID{}
}

// ---------------------------------------------------------------------------
// Suggestion helpers
// ---------------------------------------------------------------------------

func (r *PostgreSQLSearchRepository) getLocationSuggestions(ctx context.Context, partialQuery string, limit int) []domain.SearchSuggestion {
	var suggestions []domain.SearchSuggestion
	_ = r.runRead(ctx, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := tx.Query(ctx, "SELECT DISTINCT city FROM property.properties WHERE "+searchsql.StartsWith("city", "$1")+" LIMIT $2", partialQuery, limit)
		if e != nil {
			return e
		}
		cities, e := pgx.CollectRows(rows, pgx.RowTo[string])
		if e != nil {
			return e
		}
		for _, city := range cities {
			suggestions = append(suggestions, domain.SearchSuggestion{Text: city, Type: domain.SuggestionTypeLocation, Category: "city", Confidence: 0.8})
		}
		return nil
	})
	return suggestions
}

func (r *PostgreSQLSearchRepository) getPropertyTypeSuggestions(ctx context.Context, partialQuery string, limit int) []domain.SearchSuggestion {
	propertyTypes := []string{"house", "apartment", "condo", "commercial", "land", "warehouse", "office", "retail"}
	var suggestions []domain.SearchSuggestion
	for _, propType := range propertyTypes {
		if strings.Contains(strings.ToLower(propType), strings.ToLower(partialQuery)) {
			suggestions = append(suggestions, domain.SearchSuggestion{Text: propType, Type: domain.SuggestionTypePropertyType, Category: "property_type", Confidence: 0.9})
		}
	}
	return suggestions
}

func (r *PostgreSQLSearchRepository) getFeatureSuggestions(ctx context.Context, partialQuery string, limit int) []domain.SearchSuggestion {
	features := []string{"pool", "garden", "parking", "security", "elevator", "balcony", "terrace", "fireplace"}
	var suggestions []domain.SearchSuggestion
	for _, feature := range features {
		if strings.Contains(strings.ToLower(feature), strings.ToLower(partialQuery)) {
			suggestions = append(suggestions, domain.SearchSuggestion{Text: feature, Type: domain.SuggestionTypeFeature, Category: "feature", Confidence: 0.7})
		}
	}
	return suggestions
}

// ---------------------------------------------------------------------------
// Conversion helpers
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// Related-data helpers
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// Scan structs (db tags match the SELECT aliases for pgx.RowToStructByName)
// ---------------------------------------------------------------------------
