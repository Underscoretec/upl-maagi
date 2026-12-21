package repositories

import (
	"fmt"
	"strings"

	"maagi/internal/modules/search/domain"
	"maagi/internal/shared/searchsql"
)

func (r *PostgreSQLSearchRepository) applyPropertyFilters(c *sqlCond, query domain.SearchQuery, alias string) {
	if query.Property == nil {
		return
	}
	f := query.Property
	if len(f.PropertyTypes) > 0 {
		c.add(fmt.Sprintf("%s.property_type = ANY(?)", alias), f.PropertyTypes)
	}
	if len(f.PropertyStatus) > 0 {
		c.add(fmt.Sprintf("%s.property_status = ANY(?)", alias), f.PropertyStatus)
	}
	if f.MinBedrooms != nil {
		c.add(fmt.Sprintf("%s.bedrooms >= ?", alias), *f.MinBedrooms)
	}
	if f.MaxBedrooms != nil {
		c.add(fmt.Sprintf("%s.bedrooms <= ?", alias), *f.MaxBedrooms)
	}
	if f.MinBathrooms != nil {
		c.add(fmt.Sprintf("%s.bathrooms >= ?", alias), *f.MinBathrooms)
	}
	if f.MaxBathrooms != nil {
		c.add(fmt.Sprintf("%s.bathrooms <= ?", alias), *f.MaxBathrooms)
	}
	if f.MinArea != nil {
		c.add(fmt.Sprintf("%s.total_area >= ?", alias), *f.MinArea)
	}
	if f.MaxArea != nil {
		c.add(fmt.Sprintf("%s.total_area <= ?", alias), *f.MaxArea)
	}
	if f.Features != nil {
		ft := f.Features
		if ft.HasGarden != nil {
			c.add(fmt.Sprintf("%s.features->>'has_garden' = ?", alias), fmt.Sprintf("%t", *ft.HasGarden))
		}
		if ft.HasPool != nil {
			c.add(fmt.Sprintf("%s.features->>'has_pool' = ?", alias), fmt.Sprintf("%t", *ft.HasPool))
		}
		if ft.HasSecurity != nil {
			c.add(fmt.Sprintf("%s.features->>'has_security' = ?", alias), fmt.Sprintf("%t", *ft.HasSecurity))
		}
		if ft.PetFriendly != nil {
			c.add(fmt.Sprintf("%s.features->>'pet_friendly' = ?", alias), fmt.Sprintf("%t", *ft.PetFriendly))
		}
		for _, feature := range ft.AdditionalFeatures {
			c.add(fmt.Sprintf("%s.features->'additional_features' @> ?", alias), fmt.Sprintf(`["%s"]`, feature))
		}
	}
	if f.Utilities != nil {
		u := f.Utilities
		if u.Electricity != nil {
			c.add(fmt.Sprintf("%s.utilities_electricity = ?", alias), *u.Electricity)
		}
		if u.Water != nil {
			c.add(fmt.Sprintf("%s.utilities_water = ?", alias), *u.Water)
		}
		if u.Internet != nil {
			c.add(fmt.Sprintf("%s.utilities_internet = ?", alias), *u.Internet)
		}
	}
}

func (r *PostgreSQLSearchRepository) applyLocationFilters(c *sqlCond, query domain.SearchQuery, alias string) {
	if query.Location == nil {
		return
	}
	loc := query.Location
	if loc.City != "" {
		c.add(searchsql.Contains(alias+".city", "?"), loc.City)
	}
	if loc.Region != "" {
		c.add(searchsql.Contains(alias+".region", "?"), loc.Region)
	}
	if loc.Neighborhood != "" {
		c.add(searchsql.Contains(alias+".neighborhood", "?"), loc.Neighborhood)
	}
	if loc.GPS != nil && loc.GPS.RadiusKM > 0 {
		gps := loc.GPS
		c.add(fmt.Sprintf(`ST_DWithin(ST_SetSRID(ST_MakePoint(%s.longitude, %s.latitude), 4326), ST_SetSRID(ST_MakePoint(?, ?), 4326), ?)`, alias, alias),
			gps.Longitude, gps.Latitude, gps.RadiusKM*1000)
	}
	if loc.BoundingBox != nil {
		b := loc.BoundingBox
		c.add(fmt.Sprintf("%s.latitude BETWEEN ? AND ?", alias), b.SouthLat, b.NorthLat)
		c.add(fmt.Sprintf("%s.longitude BETWEEN ? AND ?", alias), b.WestLng, b.EastLng)
	}
}

func (r *PostgreSQLSearchRepository) applyFinancialFilters(c *sqlCond, query domain.SearchQuery, alias string) {
	if query.Financial == nil {
		return
	}
	f := query.Financial
	if f.MinSalesPrice != nil && strings.Contains(alias, "sl") {
		c.add(fmt.Sprintf("(%s.price->>'amount')::numeric >= ?", alias), f.MinSalesPrice.Amount)
	}
	if f.MaxSalesPrice != nil && strings.Contains(alias, "sl") {
		c.add(fmt.Sprintf("(%s.price->>'amount')::numeric <= ?", alias), f.MaxSalesPrice.Amount)
	}
	if f.MinMonthlyRent != nil && strings.Contains(alias, "rl") {
		c.add(fmt.Sprintf("(%s.monthly_rent->>'amount')::numeric >= ?", alias), f.MinMonthlyRent.Amount)
	}
	if f.MaxMonthlyRent != nil && strings.Contains(alias, "rl") {
		c.add(fmt.Sprintf("(%s.monthly_rent->>'amount')::numeric <= ?", alias), f.MaxMonthlyRent.Amount)
	}
	if f.Currency != "" {
		if strings.Contains(alias, "sl") {
			c.add(fmt.Sprintf("%s.price->>'currency' = ?", alias), f.Currency)
		}
		if strings.Contains(alias, "rl") {
			c.add(fmt.Sprintf("%s.monthly_rent->>'currency' = ?", alias), f.Currency)
		}
	}
}

func (r *PostgreSQLSearchRepository) applyDateFilters(c *sqlCond, query domain.SearchQuery, alias string) {
	if query.DateRange == nil {
		return
	}
	d := query.DateRange
	if d.CreatedAfter != nil {
		c.add(fmt.Sprintf("%s.created_at >= ?", alias), *d.CreatedAfter)
	}
	if d.CreatedBefore != nil {
		c.add(fmt.Sprintf("%s.created_at <= ?", alias), *d.CreatedBefore)
	}
	if d.UpdatedAfter != nil {
		c.add(fmt.Sprintf("%s.updated_at >= ?", alias), *d.UpdatedAfter)
	}
	if d.UpdatedBefore != nil {
		c.add(fmt.Sprintf("%s.updated_at <= ?", alias), *d.UpdatedBefore)
	}
	if strings.Contains(alias, "l") {
		if d.ListedAfter != nil {
			c.add(fmt.Sprintf("%s.listed_at >= ?", alias), *d.ListedAfter)
		}
		if d.ListedBefore != nil {
			c.add(fmt.Sprintf("%s.listed_at <= ?", alias), *d.ListedBefore)
		}
	}
}

func (r *PostgreSQLSearchRepository) applySalesListingFilters(c *sqlCond, query domain.SearchQuery) {
	if query.Listing == nil || query.Listing.SalesFilters == nil {
		return
	}
	f := query.Listing.SalesFilters
	if f.MinCommissionRate != nil {
		c.add("sl.commission_rate >= ?", *f.MinCommissionRate)
	}
	if f.MaxCommissionRate != nil {
		c.add("sl.commission_rate <= ?", *f.MaxCommissionRate)
	}
}

func (r *PostgreSQLSearchRepository) applyRentalListingFilters(c *sqlCond, query domain.SearchQuery) {
	if query.Listing == nil || query.Listing.RentalFilters == nil {
		return
	}
	f := query.Listing.RentalFilters
	if f.MinLeaseTerm != nil {
		c.add("rl.min_lease_term >= ?", *f.MinLeaseTerm)
	}
	if f.MaxLeaseTerm != nil {
		c.add("rl.max_lease_term <= ?", *f.MaxLeaseTerm)
	}
	if f.PetsAllowed != nil {
		c.add("rl.pets_allowed = ?", *f.PetsAllowed)
	}
	if f.SmokingAllowed != nil {
		c.add("rl.smoking_allowed = ?", *f.SmokingAllowed)
	}
}

func (r *PostgreSQLSearchRepository) applyOwnerFilters(c *sqlCond, searchQuery domain.SearchQuery) {
	if searchQuery.Owner == nil {
		return
	}
	o := searchQuery.Owner
	if o.FirstName != "" {
		c.add(searchsql.Contains("o.first_name", "?"), o.FirstName)
	}
	if o.LastName != "" {
		c.add(searchsql.Contains("o.last_name", "?"), o.LastName)
	}
	if o.FullName != "" {
		c.add(searchsql.Contains("CONCAT(o.first_name, ' ', o.last_name)", "?"), o.FullName)
	}
	if o.Email != "" {
		c.add(searchsql.Contains("o.email", "?"), o.Email)
	}
	if o.Phone != "" {
		c.add(searchsql.Contains("o.phone", "?"), o.Phone)
	}
	if len(o.OwnerStatus) > 0 {
		c.add("o.status = ANY(?)", o.OwnerStatus)
	}
	if len(o.OwnerType) > 0 {
		c.add("o.owner_type = ANY(?)", o.OwnerType)
	}
	if o.CompanyName != "" {
		c.add(searchsql.Contains("o.company_name", "?"), o.CompanyName)
	}
	if o.TaxID != "" {
		c.add("o.tax_id = ?", o.TaxID)
	}
	if o.MinPropertiesOwned != nil || o.MaxPropertiesOwned != nil {
		having := ""
		var hargs []any
		if o.MinPropertiesOwned != nil {
			having += " HAVING COUNT(*) >= ?"
			hargs = append(hargs, *o.MinPropertiesOwned)
		}
		if o.MaxPropertiesOwned != nil {
			if having == "" {
				having = " HAVING COUNT(*) <= ?"
			} else {
				having += " AND COUNT(*) <= ?"
			}
			hargs = append(hargs, *o.MaxPropertiesOwned)
		}
		c.add("o.id IN (SELECT owner_id FROM property.properties GROUP BY owner_id"+having+")", hargs...)
	}
	if o.HasActiveListings != nil {
		existsSQL := `EXISTS (SELECT 1 FROM property.properties p LEFT JOIN property.sales_listings sl ON p.id = sl.property_id AND sl.status = 'active' LEFT JOIN property.rental_listings rl ON p.id = rl.property_id AND rl.status = 'active' WHERE p.owner_id = o.id AND (sl.id IS NOT NULL OR rl.id IS NOT NULL))`
		if *o.HasActiveListings {
			c.add(existsSQL)
		} else {
			c.add("NOT " + existsSQL)
		}
	}
	if o.RegisteredAfter != nil {
		c.add("o.created_at >= ?", *o.RegisteredAfter)
	}
	if o.RegisteredBefore != nil {
		c.add("o.created_at <= ?", *o.RegisteredBefore)
	}
	if o.LastActiveAfter != nil {
		c.add("o.updated_at >= ?", *o.LastActiveAfter)
	}
	if o.LastActiveBefore != nil {
		c.add("o.updated_at <= ?", *o.LastActiveBefore)
	}
	if len(o.OwnerIDs) > 0 {
		ids := make([]string, len(o.OwnerIDs))
		for i, id := range o.OwnerIDs {
			ids[i] = id.String()
		}
		c.add("o.id = ANY(?)", ids)
	}
}

func (r *PostgreSQLSearchRepository) applyRenterFilters(c *sqlCond, searchQuery domain.SearchQuery) {
	if searchQuery.Renter == nil {
		return
	}
	rn := searchQuery.Renter
	if rn.FirstName != "" {
		c.add(searchsql.Contains("u.first_name", "?"), rn.FirstName)
	}
	if rn.LastName != "" {
		c.add(searchsql.Contains("u.last_name", "?"), rn.LastName)
	}
	if rn.FullName != "" {
		c.add(searchsql.Contains("CONCAT(u.first_name, ' ', u.last_name)", "?"), rn.FullName)
	}
	if rn.Email != "" {
		c.add(searchsql.Contains("u.email", "?"), rn.Email)
	}
	if rn.Phone != "" {
		c.add(searchsql.Contains("u.phone", "?"), rn.Phone)
	}
	if len(rn.RenterStatus) > 0 {
		c.add("u.status = ANY(?)", rn.RenterStatus)
	}
	if rn.CreditScore != nil {
		c.add("rp.credit_score >= ?", *rn.CreditScore)
	}
	if rn.MinIncome != nil {
		c.add("rp.monthly_income >= ?", rn.MinIncome.Amount/100)
	}
	if rn.MaxIncome != nil {
		c.add("rp.monthly_income <= ?", rn.MaxIncome.Amount/100)
	}
	if len(rn.EmploymentStatus) > 0 {
		c.add("rp.employment_status = ANY(?)", rn.EmploymentStatus)
	}
	if len(rn.ApplicationStatus) > 0 {
		c.add("rp.credit_check_status = ANY(?)", rn.ApplicationStatus)
	}
	if len(rn.VettingStatus) > 0 {
		c.add("rp.status = ANY(?)", rn.VettingStatus)
	}
	if rn.HasActiveLease != nil {
		existsSQL := "EXISTS (SELECT 1 FROM rental.leases l WHERE l.renter_id = u.id AND l.status = 'active')"
		if *rn.HasActiveLease {
			c.add(existsSQL)
		} else {
			c.add("NOT " + existsSQL)
		}
	}
	if rn.LeaseStartAfter != nil || rn.LeaseStartBefore != nil {
		sub := &sqlCond{}
		if rn.LeaseStartAfter != nil {
			sub.add("start_date >= ?", *rn.LeaseStartAfter)
		}
		if rn.LeaseStartBefore != nil {
			sub.add("start_date <= ?", *rn.LeaseStartBefore)
		}
		subWhere := " WHERE " + strings.Join(sub.frags, " AND ")
		c.add("u.id IN (SELECT renter_id FROM rental.leases"+subWhere+")", sub.args...)
	}
	if len(rn.RenterIDs) > 0 {
		ids := make([]string, len(rn.RenterIDs))
		for i, id := range rn.RenterIDs {
			ids[i] = id.String()
		}
		c.add("u.id = ANY(?)", ids)
	}
	if len(rn.PropertyIDs) > 0 {
		ids := make([]string, len(rn.PropertyIDs))
		for i, id := range rn.PropertyIDs {
			ids[i] = id.String()
		}
		c.add("EXISTS (SELECT 1 FROM rental.leases l WHERE l.renter_id = u.id AND l.property_id = ANY(?))", ids)
	}
}
