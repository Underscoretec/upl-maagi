package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"maagi/internal/modules/search/domain"
	shared "maagi/internal/shared/domain"
)

func (r *PostgreSQLSearchRepository) convertToPropertyResult(prop PropertyWithDetails) domain.PropertyResult {
	result := domain.PropertyResult{
		ID:             prop.ID,
		Title:          prop.Title,
		Description:    prop.Description,
		PropertyType:   prop.PropertyType,
		PropertyStatus: prop.PropertyStatus,
		City:           prop.City,
		Region:         prop.Region,
		Bedrooms:       prop.Bedrooms,
		Bathrooms:      prop.Bathrooms,
		TotalArea:      prop.TotalArea,
		RelevanceScore: prop.RelevanceScore,
		CreatedAt:      prop.CreatedAt,
		UpdatedAt:      prop.UpdatedAt,
	}
	if prop.Latitude != 0 && prop.Longitude != 0 {
		result.GPS = &domain.GPSCoordinates{Latitude: prop.Latitude, Longitude: prop.Longitude}
	}
	if prop.SalesPrice != nil && prop.SalesPrice.Amount > 0 {
		result.Price = prop.SalesPrice
	}
	if prop.MonthlyRent != nil && prop.MonthlyRent.Amount > 0 {
		result.MonthlyRent = prop.MonthlyRent
	}
	return result
}

func (r *PostgreSQLSearchRepository) convertToSalesListingResult(listing SalesListingWithProperty) domain.SalesListingResult {
	return domain.SalesListingResult{
		PropertyResult: r.convertToPropertyResult(listing.PropertyWithDetails),
		ListingID:      listing.ListingID,
		Price:          listing.Price,
		CommissionRate: listing.CommissionRate,
		IsExclusive:    listing.IsExclusive,
		ListedAt:       listing.ListedAt,
		ExpiresAt:      listing.ExpiresAt,
		ViewCount:      listing.ViewCount,
		InquiryCount:   listing.InquiryCount,
	}
}

func (r *PostgreSQLSearchRepository) convertToRentalListingResult(listing RentalListingWithProperty) domain.RentalListingResult {
	return domain.RentalListingResult{
		PropertyResult:  r.convertToPropertyResult(listing.PropertyWithDetails),
		ListingID:       listing.ListingID,
		MonthlyRent:     listing.MonthlyRent,
		SecurityDeposit: listing.SecurityDeposit,
		MinLeaseTerm:    listing.MinLeaseTerm,
		MaxLeaseTerm:    listing.MaxLeaseTerm,
		PetsAllowed:     listing.PetsAllowed,
		SmokingAllowed:  listing.SmokingAllowed,
		ListedAt:        listing.ListedAt,
		ExpiresAt:       listing.ExpiresAt,
		ViewCount:       listing.ViewCount,
		InquiryCount:    listing.InquiryCount,
	}
}

func (r *PostgreSQLSearchRepository) convertToOwnerResult(owner OwnerWithProperties, ctx context.Context) domain.OwnerResult {
	result := domain.OwnerResult{
		ID:               owner.ID,
		FirstName:        owner.FirstName,
		LastName:         owner.LastName,
		FullName:         fmt.Sprintf("%s %s", owner.FirstName, owner.LastName),
		Email:            owner.Email,
		Phone:            owner.Phone,
		OwnerType:        owner.OwnerType,
		OwnerStatus:      owner.OwnerStatus,
		CompanyName:      owner.CompanyName,
		TaxID:            owner.TaxID,
		PropertiesCount:  owner.PropertiesCount,
		ActiveListings:   owner.ActiveListings,
		RentedProperties: owner.RentedProperties,
		RegisteredAt:     owner.CreatedAt,
		RelevanceScore:   1.0,
		MatchingReasons:  []string{},
	}
	if owner.TotalPortfolioValue > 0 {
		result.TotalPortfolioValue = &shared.Money{Amount: int64(owner.TotalPortfolioValue), Currency: "XOF"}
	}
	if owner.MonthlyRentalIncome > 0 {
		result.MonthlyRentalIncome = &shared.Money{Amount: int64(owner.MonthlyRentalIncome), Currency: "XOF"}
	}
	result.PropertyCities = r.getOwnerPropertyCities(ctx, owner.ID)
	result.PropertyRegions = r.getOwnerPropertyRegions(ctx, owner.ID)
	result.PropertyTypes = r.getOwnerPropertyTypes(ctx, owner.ID)
	result.RecentProperties = r.getOwnerRecentProperties(ctx, owner.ID, 3)
	return result
}

func (r *PostgreSQLSearchRepository) convertToRenterResult(renter RenterWithLeases, ctx context.Context) domain.RenterResult {
	var monthlyIncome *shared.Money
	if renter.MonthlyIncome != nil {
		monthlyIncome = &shared.Money{Amount: int64(*renter.MonthlyIncome * 100), Currency: "XOF"}
	}
	result := domain.RenterResult{
		ID:                    renter.ID,
		FirstName:             renter.FirstName,
		LastName:              renter.LastName,
		FullName:              fmt.Sprintf("%s %s", renter.FirstName, renter.LastName),
		Email:                 renter.Email,
		Phone:                 renter.Phone,
		RenterType:            renter.RenterType,
		RenterStatus:          renter.RenterStatus,
		MonthlyIncome:         monthlyIncome,
		CreditScore:           renter.CreditScore,
		EmploymentStatus:      renter.EmploymentStatus,
		HasActiveLease:        renter.HasActiveLease,
		LeaseStatus:           renter.LeaseStatus,
		LeaseStartDate:        renter.LeaseStartDate,
		LeaseEndDate:          renter.LeaseEndDate,
		CurrentRent:           renter.CurrentRent,
		TotalLeases:           renter.TotalLeases,
		RegisteredAt:          renter.CreatedAt,
		RelevanceScore:        1.0,
		MatchingReasons:       []string{},
		OccupantCount:         nil,
		HasChildren:           nil,
		PetOwner:              nil,
		RentalHistoryYears:    0,
		HasEvictions:          false,
		ApplicationStatus:     renter.CreditCheckStatus,
		VettingStatus:         renter.ProfileStatus,
		BackgroundCheckPassed: nil,
		ApplicationDate:       nil,
		PaymentStatus:         "",
	}
	if renter.HasActiveLease && renter.CurrentLeaseID != nil {
		result.CurrentProperty = r.getRenterCurrentProperty(ctx, *renter.CurrentLeaseID)
	}
	result.PropertyHistory = r.getRenterPropertyHistory(ctx, renter.ID, 3)
	return result
}

func (r *PostgreSQLSearchRepository) getOwnerPropertyCities(ctx context.Context, ownerID shared.ID) []string {
	return r.pluckStrings(ctx, "SELECT DISTINCT city FROM property.properties WHERE owner_id = $1 AND city != ''", ownerID.String())
}

func (r *PostgreSQLSearchRepository) getOwnerPropertyRegions(ctx context.Context, ownerID shared.ID) []string {
	return r.pluckStrings(ctx, "SELECT DISTINCT region FROM property.properties WHERE owner_id = $1 AND region != ''", ownerID.String())
}

func (r *PostgreSQLSearchRepository) getOwnerPropertyTypes(ctx context.Context, ownerID shared.ID) []string {
	return r.pluckStrings(ctx, "SELECT DISTINCT property_type FROM property.properties WHERE owner_id = $1", ownerID.String())
}

func (r *PostgreSQLSearchRepository) pluckStrings(ctx context.Context, sql string, args ...any) []string {
	var out []string
	_ = r.runRead(ctx, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := tx.Query(ctx, sql, args...)
		if e != nil {
			return e
		}
		out, e = pgx.CollectRows(rows, pgx.RowTo[string])
		return e
	})
	return out
}

func (r *PostgreSQLSearchRepository) getOwnerRecentProperties(ctx context.Context, ownerID shared.ID, limit int) []domain.PropertySummary {
	var out []domain.PropertySummary
	_ = r.runRead(ctx, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := tx.Query(ctx, `SELECT id, title, property_type, city, region, bedrooms, bathrooms, total_area, property_status
			FROM property.properties WHERE owner_id = $1 ORDER BY created_at DESC LIMIT $2`, ownerID.String(), limit)
		if e != nil {
			return e
		}
		out, e = pgx.CollectRows(rows, pgx.RowToStructByNameLax[domain.PropertySummary])
		return e
	})
	return out
}

func (r *PostgreSQLSearchRepository) getRenterCurrentProperty(ctx context.Context, leaseID shared.ID) *domain.PropertySummary {
	var out *domain.PropertySummary
	_ = r.runRead(ctx, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := tx.Query(ctx, `SELECT p.id, p.title, p.property_type, p.city, p.region, p.bedrooms, p.bathrooms, p.total_area, p.property_status, l.monthly_rent
			FROM property.properties p JOIN rental.leases l ON p.id = l.property_id WHERE l.id = $1`, leaseID.String())
		if e != nil {
			return e
		}
		ps, e := pgx.CollectRows(rows, pgx.RowToStructByNameLax[domain.PropertySummary])
		if e != nil || len(ps) == 0 {
			return e
		}
		out = &ps[0]
		return nil
	})
	return out
}

func (r *PostgreSQLSearchRepository) getRenterPropertyHistory(ctx context.Context, renterID shared.ID, limit int) []domain.PropertySummary {
	var out []domain.PropertySummary
	_ = r.runRead(ctx, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := tx.Query(ctx, `SELECT p.id, p.title, p.property_type, p.city, p.region, p.bedrooms, p.bathrooms, p.total_area, p.property_status, l.monthly_rent
			FROM property.properties p JOIN rental.leases l ON p.id = l.property_id WHERE l.renter_id = $1 ORDER BY l.start_date DESC LIMIT $2`, renterID.String(), limit)
		if e != nil {
			return e
		}
		out, e = pgx.CollectRows(rows, pgx.RowToStructByNameLax[domain.PropertySummary])
		return e
	})
	return out
}

type PropertyWithDetails struct {
	ID             shared.ID     `db:"id" json:"id"`
	Title          string        `db:"title" json:"title"`
	Description    string        `db:"description" json:"description"`
	PropertyType   string        `db:"property_type" json:"property_type"`
	PropertyStatus string        `db:"property_status" json:"property_status"`
	City           string        `db:"city" json:"city"`
	Region         string        `db:"region" json:"region"`
	Latitude       float64       `db:"latitude" json:"latitude"`
	Longitude      float64       `db:"longitude" json:"longitude"`
	Bedrooms       int           `db:"bedrooms" json:"bedrooms"`
	Bathrooms      int           `db:"bathrooms" json:"bathrooms"`
	TotalArea      float64       `db:"total_area" json:"total_area"`
	SalesPrice     *shared.Money `db:"sales_price" json:"sales_price,omitempty"`
	MonthlyRent    *shared.Money `db:"monthly_rent" json:"monthly_rent,omitempty"`
	RelevanceScore float64       `db:"relevance_score" json:"relevance_score"`
	CreatedAt      time.Time     `db:"created_at" json:"created_at"`
	UpdatedAt      time.Time     `db:"updated_at" json:"updated_at"`
}

type SalesListingWithProperty struct {
	PropertyWithDetails
	ListingID      shared.ID    `db:"listing_id" json:"listing_id"`
	Price          shared.Money `db:"price" json:"price"`
	CommissionRate float64      `db:"commission_rate" json:"commission_rate"`
	IsExclusive    bool         `db:"is_exclusive" json:"is_exclusive"`
	ListedAt       time.Time    `db:"listed_at" json:"listed_at"`
	ExpiresAt      *time.Time   `db:"expires_at" json:"expires_at,omitempty"`
	ViewCount      int          `db:"view_count" json:"view_count"`
	InquiryCount   int          `db:"inquiry_count" json:"inquiry_count"`
}

type RentalListingWithProperty struct {
	PropertyWithDetails
	ListingID       shared.ID    `db:"listing_id" json:"listing_id"`
	MonthlyRent     shared.Money `db:"monthly_rent" json:"monthly_rent"`
	SecurityDeposit shared.Money `db:"security_deposit" json:"security_deposit"`
	MinLeaseTerm    int          `db:"min_lease_term" json:"min_lease_term"`
	MaxLeaseTerm    int          `db:"max_lease_term" json:"max_lease_term"`
	PetsAllowed     bool         `db:"pets_allowed" json:"pets_allowed"`
	SmokingAllowed  bool         `db:"smoking_allowed" json:"smoking_allowed"`
	ListedAt        time.Time    `db:"listed_at" json:"listed_at"`
	ExpiresAt       *time.Time   `db:"expires_at" json:"expires_at,omitempty"`
	ViewCount       int          `db:"view_count" json:"view_count"`
	InquiryCount    int          `db:"inquiry_count" json:"inquiry_count"`
}

// OwnerWithProperties represents an owner with property aggregation data
type OwnerWithProperties struct {
	ID                  shared.ID `db:"id" json:"id"`
	FirstName           string    `db:"first_name" json:"first_name"`
	LastName            string    `db:"last_name" json:"last_name"`
	Email               string    `db:"email" json:"email"`
	Phone               string    `db:"phone" json:"phone"`
	OwnerType           string    `db:"owner_type" json:"owner_type"`
	OwnerStatus         string    `db:"owner_status" json:"owner_status"`
	CompanyName         string    `db:"company_name" json:"company_name"`
	TaxID               string    `db:"tax_id" json:"tax_id"`
	PropertiesCount     int       `db:"properties_count" json:"properties_count"`
	ActiveListings      int       `db:"active_listings" json:"active_listings"`
	RentedProperties    int       `db:"rented_properties" json:"rented_properties"`
	TotalPortfolioValue float64   `db:"total_portfolio_value" json:"total_portfolio_value"`
	MonthlyRentalIncome float64   `db:"monthly_rental_income" json:"monthly_rental_income"`
	CreatedAt           time.Time `db:"created_at" json:"created_at"`
	UpdatedAt           time.Time `db:"updated_at" json:"updated_at"`
}

// RenterWithLeases represents a renter with lease aggregation data
type RenterWithLeases struct {
	ID                    shared.ID     `db:"id" json:"id"`
	FirstName             string        `db:"first_name" json:"first_name"`
	LastName              string        `db:"last_name" json:"last_name"`
	Email                 string        `db:"email" json:"email"`
	Phone                 string        `db:"phone" json:"phone"`
	RenterType            string        `db:"renter_type" json:"renter_type"`
	RenterStatus          string        `db:"renter_status" json:"renter_status"`
	MonthlyIncome         *float64      `db:"monthly_income" json:"monthly_income"`
	CreditScore           *int          `db:"credit_score" json:"credit_score"`
	EmploymentStatus      string        `db:"employment_status" json:"employment_status"`
	IncomeVerified        *bool         `db:"income_verified" json:"income_verified"`
	CreditCheckStatus     string        `db:"credit_check_status" json:"credit_check_status"`
	ProfileStatus         string        `db:"profile_status" json:"profile_status"`
	EmergencyContactName  string        `db:"emergency_contact_name" json:"emergency_contact_name"`
	EmergencyContactPhone string        `db:"emergency_contact_phone" json:"emergency_contact_phone"`
	HasActiveLease        bool          `db:"has_active_lease" json:"has_active_lease"`
	CurrentLeaseID        *shared.ID    `db:"current_lease_id" json:"current_lease_id"`
	LeaseStatus           string        `db:"lease_status" json:"lease_status"`
	LeaseStartDate        *time.Time    `db:"lease_start_date" json:"lease_start_date"`
	LeaseEndDate          *time.Time    `db:"lease_end_date" json:"lease_end_date"`
	CurrentRent           *shared.Money `db:"current_rent" json:"current_rent"`
	TotalLeases           int           `db:"total_leases" json:"total_leases"`
	CreatedAt             time.Time     `db:"created_at" json:"created_at"`
	UpdatedAt             time.Time     `db:"updated_at" json:"updated_at"`
}
