package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// SearchQuery represents a comprehensive search request
type SearchQuery struct {
	// General Search Parameters
	Query       string       `json:"query"`        // Full-text search query
	SearchTypes []SearchType `json:"search_types"` // What to search (properties, listings, etc.)
	Limit       int          `json:"limit"`        // Number of results
	Offset      int          `json:"offset"`       // Pagination offset
	SortBy      string       `json:"sort_by"`      // Field to sort by
	SortOrder   SortOrder    `json:"sort_order"`   // ASC or DESC

	// Location-based Search
	Location *LocationSearch `json:"location,omitempty"`

	// Property-specific Filters
	Property *PropertyFilters `json:"property,omitempty"`

	// Listing-specific Filters
	Listing *ListingFilters `json:"listing,omitempty"`

	// Owner-specific Filters
	Owner *OwnerFilters `json:"owner,omitempty"`

	// Renter/Tenant-specific Filters
	Renter *RenterFilters `json:"renter,omitempty"`

	// Financial Filters
	Financial *FinancialFilters `json:"financial,omitempty"`

	// Date Range Filters
	DateRange *DateRangeFilters `json:"date_range,omitempty"`

	// Advanced Options
	Options *SearchOptions `json:"options,omitempty"`
}

// SearchType defines what type of entities to search
type SearchType string

const (
	SearchTypeProperty           SearchType = "property"
	SearchTypeSalesListing       SearchType = "sales_listing"
	SearchTypeRentalListing      SearchType = "rental_listing"
	SearchTypeMaintenanceRequest SearchType = "maintenance_request"
	SearchTypeUser               SearchType = "user"
	SearchTypeOwner              SearchType = "owner"
	SearchTypeRenter             SearchType = "renter"
	SearchTypeTenant             SearchType = "tenant" // Alias for renter
	SearchTypeAll                SearchType = "all"
)

// SortOrder defines the sorting direction
type SortOrder string

const (
	SortOrderASC  SortOrder = "asc"
	SortOrderDESC SortOrder = "desc"
)

// LocationSearch contains location-based search parameters
type LocationSearch struct {
	// Text-based location search
	City         string `json:"city,omitempty"`
	Region       string `json:"region,omitempty"`
	Country      string `json:"country,omitempty"`
	Neighborhood string `json:"neighborhood,omitempty"`
	PostalCode   string `json:"postal_code,omitempty"`

	// GPS-based search
	GPS *GPSSearch `json:"gps,omitempty"`

	// Geographic area search
	BoundingBox *BoundingBox `json:"bounding_box,omitempty"`
}

// GPSSearch contains GPS coordinate-based search parameters
type GPSSearch struct {
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
	RadiusKM     float64 `json:"radius_km"`     // Search radius in kilometers
	RadiusMeters int     `json:"radius_meters"` // Precise radius in meters
}

// BoundingBox defines a rectangular geographic area
type BoundingBox struct {
	NorthLat float64 `json:"north_lat"`
	SouthLat float64 `json:"south_lat"`
	EastLng  float64 `json:"east_lng"`
	WestLng  float64 `json:"west_lng"`
}

// PropertyFilters contains property-specific search filters
type PropertyFilters struct {
	// Basic Property Info
	PropertyTypes  []string `json:"property_types,omitempty"`  // house, apartment, etc.
	PropertyStatus []string `json:"property_status,omitempty"` // available, rented, etc.

	// Physical Characteristics
	MinBedrooms  *int     `json:"min_bedrooms,omitempty"`
	MaxBedrooms  *int     `json:"max_bedrooms,omitempty"`
	MinBathrooms *int     `json:"min_bathrooms,omitempty"`
	MaxBathrooms *int     `json:"max_bathrooms,omitempty"`
	MinArea      *float64 `json:"min_area,omitempty"`      // m²
	MaxArea      *float64 `json:"max_area,omitempty"`      // m²
	MinLandArea  *float64 `json:"min_land_area,omitempty"` // m²
	MaxLandArea  *float64 `json:"max_land_area,omitempty"` // m²
	MinFloors    *int     `json:"min_floors,omitempty"`
	MaxFloors    *int     `json:"max_floors,omitempty"`
	MinParking   *int     `json:"min_parking,omitempty"`
	MaxParking   *int     `json:"max_parking,omitempty"`

	// Property Condition and Features
	Conditions   []string `json:"conditions,omitempty"` // excellent, good, etc.
	Furnishing   []string `json:"furnishing,omitempty"` // furnished, unfurnished, etc.
	YearBuiltMin *int     `json:"year_built_min,omitempty"`
	YearBuiltMax *int     `json:"year_built_max,omitempty"`

	// Feature Filters (from JSONB PropertyFeatures)
	Features *FeatureFilters `json:"features,omitempty"`

	// Utilities
	Utilities *UtilityFilters `json:"utilities,omitempty"`

	// Ownership
	OwnerIDs   []domain.ID `json:"owner_ids,omitempty"`
	ManagerIDs []domain.ID `json:"manager_ids,omitempty"`
}

// FeatureFilters for property features (JSONB field)
type FeatureFilters struct {
	HasGarden          *bool    `json:"has_garden,omitempty"`
	HasPool            *bool    `json:"has_pool,omitempty"`
	HasBalcony         *bool    `json:"has_balcony,omitempty"`
	HasTerrace         *bool    `json:"has_terrace,omitempty"`
	HasElevator        *bool    `json:"has_elevator,omitempty"`
	HasSecurity        *bool    `json:"has_security,omitempty"`
	HasAirCon          *bool    `json:"has_air_conditioning,omitempty"`
	HasCentralHeat     *bool    `json:"has_central_heating,omitempty"`
	HasFireplace       *bool    `json:"has_fireplace,omitempty"`
	HasStorage         *bool    `json:"has_storage,omitempty"`
	PetFriendly        *bool    `json:"pet_friendly,omitempty"`
	AccessibleDesign   *bool    `json:"accessible_design,omitempty"`
	AdditionalFeatures []string `json:"additional_features,omitempty"`
}

// UtilityFilters for property utilities
type UtilityFilters struct {
	Electricity     *bool `json:"electricity,omitempty"`
	Water           *bool `json:"water,omitempty"`
	Gas             *bool `json:"gas,omitempty"`
	Internet        *bool `json:"internet,omitempty"`
	CableTV         *bool `json:"cable_tv,omitempty"`
	WasteCollection *bool `json:"waste_collection,omitempty"`
}

// ListingFilters contains listing-specific search filters
type ListingFilters struct {
	// General Listing Info
	ListingTypes  []string `json:"listing_types,omitempty"`  // sales, rental
	ListingStatus []string `json:"listing_status,omitempty"` // active, expired, etc.

	// Sales Listing Filters
	SalesFilters *SalesListingFilters `json:"sales_filters,omitempty"`

	// Rental Listing Filters
	RentalFilters *RentalListingFilters `json:"rental_filters,omitempty"`

	// Common Listing Filters
	IsExclusive *bool       `json:"is_exclusive,omitempty"`
	IsFeatured  *bool       `json:"is_featured,omitempty"`
	ListedBy    []domain.ID `json:"listed_by,omitempty"`

	// Marketing Channels (JSONB field)
	MarketingChannels []string `json:"marketing_channels,omitempty"`

	// Statistics
	MinViewCount    *int `json:"min_view_count,omitempty"`
	MinInquiryCount *int `json:"min_inquiry_count,omitempty"`
}

// SalesListingFilters for sales-specific filters
type SalesListingFilters struct {
	MinCommissionRate *float64 `json:"min_commission_rate,omitempty"`
	MaxCommissionRate *float64 `json:"max_commission_rate,omitempty"`
}

// RentalListingFilters for rental-specific filters
type RentalListingFilters struct {
	MinLeaseTerm      *int     `json:"min_lease_term,omitempty"` // months
	MaxLeaseTerm      *int     `json:"max_lease_term,omitempty"` // months
	PetsAllowed       *bool    `json:"pets_allowed,omitempty"`
	SmokingAllowed    *bool    `json:"smoking_allowed,omitempty"`
	UtilitiesIncluded []string `json:"utilities_included,omitempty"`
}

// OwnerFilters contains property owner-specific search filters
type OwnerFilters struct {
	// Basic Owner Information
	FirstName string `json:"first_name,omitempty"`
	LastName  string `json:"last_name,omitempty"`
	FullName  string `json:"full_name,omitempty"`
	Email     string `json:"email,omitempty"`
	Phone     string `json:"phone,omitempty"`

	// Owner Status and Type
	OwnerStatus []string `json:"owner_status,omitempty"` // active, inactive, suspended
	OwnerType   []string `json:"owner_type,omitempty"`   // individual, company, trust

	// Property Ownership Criteria
	MinPropertiesOwned  *int  `json:"min_properties_owned,omitempty"`
	MaxPropertiesOwned  *int  `json:"max_properties_owned,omitempty"`
	HasActiveListings   *bool `json:"has_active_listings,omitempty"`
	HasRentedProperties *bool `json:"has_rented_properties,omitempty"`

	// Geographic Filters
	PropertyLocations []string `json:"property_locations,omitempty"` // Cities where they own properties
	PropertyRegions   []string `json:"property_regions,omitempty"`   // Regions where they own properties

	// Financial Filters
	MinPortfolioValue *domain.Money `json:"min_portfolio_value,omitempty"`
	MaxPortfolioValue *domain.Money `json:"max_portfolio_value,omitempty"`
	MinMonthlyIncome  *domain.Money `json:"min_monthly_income,omitempty"` // From rentals
	MaxMonthlyIncome  *domain.Money `json:"max_monthly_income,omitempty"` // From rentals

	// Property Type Preferences
	PropertyTypes []string `json:"property_types,omitempty"` // Types of properties they own

	// Registration and Activity
	RegisteredAfter  *time.Time `json:"registered_after,omitempty"`
	RegisteredBefore *time.Time `json:"registered_before,omitempty"`
	LastActiveAfter  *time.Time `json:"last_active_after,omitempty"`
	LastActiveBefore *time.Time `json:"last_active_before,omitempty"`

	// Business Information (for companies)
	CompanyName string `json:"company_name,omitempty"`
	TaxID       string `json:"tax_id,omitempty"`

	// Specific Owner IDs
	OwnerIDs []domain.ID `json:"owner_ids,omitempty"`
}

// RenterFilters contains renter/tenant-specific search filters
type RenterFilters struct {
	// Basic Renter Information
	FirstName string `json:"first_name,omitempty"`
	LastName  string `json:"last_name,omitempty"`
	FullName  string `json:"full_name,omitempty"`
	Email     string `json:"email,omitempty"`
	Phone     string `json:"phone,omitempty"`

	// Renter Status and Type
	RenterStatus []string `json:"renter_status,omitempty"` // active, inactive, prospective, former
	RenterType   []string `json:"renter_type,omitempty"`   // individual, corporate, student

	// Lease Information
	HasActiveLease *bool    `json:"has_active_lease,omitempty"`
	HasPastLeases  *bool    `json:"has_past_leases,omitempty"`
	MinLeaseLength *int     `json:"min_lease_length,omitempty"` // months
	MaxLeaseLength *int     `json:"max_lease_length,omitempty"` // months
	LeaseStatus    []string `json:"lease_status,omitempty"`     // active, terminated, expired

	// Financial Criteria
	MinMonthlyRent *domain.Money `json:"min_monthly_rent,omitempty"`
	MaxMonthlyRent *domain.Money `json:"max_monthly_rent,omitempty"`
	PaymentStatus  []string      `json:"payment_status,omitempty"` // current, late, overdue
	CreditScore    *int          `json:"credit_score,omitempty"`
	MinIncome      *domain.Money `json:"min_income,omitempty"`
	MaxIncome      *domain.Money `json:"max_income,omitempty"`

	// Property Preferences
	PreferredLocations []string `json:"preferred_locations,omitempty"`
	PropertyTypes      []string `json:"property_types,omitempty"`
	MinBedrooms        *int     `json:"min_bedrooms,omitempty"`
	MaxBedrooms        *int     `json:"max_bedrooms,omitempty"`
	PetOwner           *bool    `json:"pet_owner,omitempty"`

	// Occupancy and Demographics
	OccupantCount    *int     `json:"occupant_count,omitempty"`
	HasChildren      *bool    `json:"has_children,omitempty"`
	EmploymentStatus []string `json:"employment_status,omitempty"` // employed, self-employed, unemployed, student

	// Rental History
	RentalHistoryYears *int          `json:"rental_history_years,omitempty"`
	HasEvictions       *bool         `json:"has_evictions,omitempty"`
	PreviousRentAmount *domain.Money `json:"previous_rent_amount,omitempty"`

	// Application and Vetting
	ApplicationStatus     []string `json:"application_status,omitempty"` // pending, approved, rejected
	VettingStatus         []string `json:"vetting_status,omitempty"`     // not_started, in_progress, completed, failed
	BackgroundCheckPassed *bool    `json:"background_check_passed,omitempty"`

	// Dates
	ApplicationDate  *time.Time `json:"application_date,omitempty"`
	LeaseStartAfter  *time.Time `json:"lease_start_after,omitempty"`
	LeaseStartBefore *time.Time `json:"lease_start_before,omitempty"`
	LeaseEndAfter    *time.Time `json:"lease_end_after,omitempty"`
	LeaseEndBefore   *time.Time `json:"lease_end_before,omitempty"`

	// Specific Renter IDs
	RenterIDs   []domain.ID `json:"renter_ids,omitempty"`
	PropertyIDs []domain.ID `json:"property_ids,omitempty"` // Properties they've rented or applied for
}

// FinancialFilters contains price-related search filters
type FinancialFilters struct {
	// Property Value
	MinPropertyValue *domain.Money `json:"min_property_value,omitempty"`
	MaxPropertyValue *domain.Money `json:"max_property_value,omitempty"`

	// Sales Price
	MinSalesPrice *domain.Money `json:"min_sales_price,omitempty"`
	MaxSalesPrice *domain.Money `json:"max_sales_price,omitempty"`

	// Rental Price
	MinMonthlyRent *domain.Money `json:"min_monthly_rent,omitempty"`
	MaxMonthlyRent *domain.Money `json:"max_monthly_rent,omitempty"`

	// Security Deposit
	MinSecurityDeposit *domain.Money `json:"min_security_deposit,omitempty"`
	MaxSecurityDeposit *domain.Money `json:"max_security_deposit,omitempty"`

	// Currency
	Currency string `json:"currency,omitempty"`
}

// DateRangeFilters contains date-based search filters
type DateRangeFilters struct {
	// Property dates
	CreatedAfter  *time.Time `json:"created_after,omitempty"`
	CreatedBefore *time.Time `json:"created_before,omitempty"`
	UpdatedAfter  *time.Time `json:"updated_after,omitempty"`
	UpdatedBefore *time.Time `json:"updated_before,omitempty"`

	// Listing dates
	ListedAfter   *time.Time `json:"listed_after,omitempty"`
	ListedBefore  *time.Time `json:"listed_before,omitempty"`
	ExpiresAfter  *time.Time `json:"expires_after,omitempty"`
	ExpiresBefore *time.Time `json:"expires_before,omitempty"`

	// Property-specific dates
	LastInspectionAfter  *time.Time `json:"last_inspection_after,omitempty"`
	LastInspectionBefore *time.Time `json:"last_inspection_before,omitempty"`
}

// SearchOptions contains advanced search options
type SearchOptions struct {
	// Full-text search options
	FullTextSearch    bool     `json:"full_text_search"`              // Enable PostgreSQL full-text search
	FuzzyMatching     bool     `json:"fuzzy_matching"`                // Enable fuzzy string matching
	MinRelevanceScore *float64 `json:"min_relevance_score,omitempty"` // Minimum relevance for full-text search

	// Result options
	IncludeInactive    bool `json:"include_inactive"`    // Include inactive/withdrawn properties
	IncludeExpired     bool `json:"include_expired"`     // Include expired listings
	DistinctProperties bool `json:"distinct_properties"` // Remove duplicate properties

	// Performance options
	UseCache bool           `json:"use_cache"`           // Use search result caching
	CacheTTL *time.Duration `json:"cache_ttl,omitempty"` // Cache time-to-live

	// Aggregation options
	IncludeAggregations bool     `json:"include_aggregations"`         // Include search result aggregations
	AggregationFields   []string `json:"aggregation_fields,omitempty"` // Fields to aggregate on
}

// SearchResult represents the response from a search query
type SearchResult struct {
	// Results
	Properties     []PropertyResult      `json:"properties,omitempty"`
	SalesListings  []SalesListingResult  `json:"sales_listings,omitempty"`
	RentalListings []RentalListingResult `json:"rental_listings,omitempty"`
	Owners         []OwnerResult         `json:"owners,omitempty"`
	Renters        []RenterResult        `json:"renters,omitempty"`

	// Metadata
	TotalResults  int64         `json:"total_results"`
	TotalPages    int           `json:"total_pages"`
	CurrentPage   int           `json:"current_page"`
	ExecutionTime time.Duration `json:"execution_time"`

	// Search insights
	SearchInsights *SearchInsights `json:"search_insights,omitempty"`

	// Aggregations
	Aggregations map[string]interface{} `json:"aggregations,omitempty"`
}

// PropertyResult represents a property in search results
type PropertyResult struct {
	ID              domain.ID       `json:"id"`
	Title           string          `json:"title"`
	Description     string          `json:"description"`
	PropertyType    string          `json:"property_type"`
	PropertyStatus  string          `json:"property_status"`
	City            string          `json:"city"`
	Region          string          `json:"region"`
	GPS             *GPSCoordinates `json:"gps,omitempty"`
	PrimaryImage    string          `json:"primary_image,omitempty"`
	Price           *domain.Money   `json:"price,omitempty"`
	MonthlyRent     *domain.Money   `json:"monthly_rent,omitempty"`
	Bedrooms        int             `json:"bedrooms"`
	Bathrooms       int             `json:"bathrooms"`
	TotalArea       float64         `json:"total_area"`
	RelevanceScore  float64         `json:"relevance_score"`
	MatchingReasons []string        `json:"matching_reasons"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

// SalesListingResult represents a sales listing in search results
type SalesListingResult struct {
	PropertyResult
	ListingID      domain.ID    `json:"listing_id"`
	Price          domain.Money `json:"price"`
	CommissionRate float64      `json:"commission_rate"`
	IsExclusive    bool         `json:"is_exclusive"`
	ListedAt       time.Time    `json:"listed_at"`
	ExpiresAt      *time.Time   `json:"expires_at,omitempty"`
	ViewCount      int          `json:"view_count"`
	InquiryCount   int          `json:"inquiry_count"`
}

// RentalListingResult represents a rental listing in search results
type RentalListingResult struct {
	PropertyResult
	ListingID       domain.ID    `json:"listing_id"`
	MonthlyRent     domain.Money `json:"monthly_rent"`
	SecurityDeposit domain.Money `json:"security_deposit"`
	MinLeaseTerm    int          `json:"min_lease_term"`
	MaxLeaseTerm    int          `json:"max_lease_term"`
	PetsAllowed     bool         `json:"pets_allowed"`
	SmokingAllowed  bool         `json:"smoking_allowed"`
	ListedAt        time.Time    `json:"listed_at"`
	ExpiresAt       *time.Time   `json:"expires_at,omitempty"`
	ViewCount       int          `json:"view_count"`
	InquiryCount    int          `json:"inquiry_count"`
}

// OwnerResult represents a property owner in search results
type OwnerResult struct {
	ID          domain.ID `json:"id"`
	FirstName   string    `json:"first_name"`
	LastName    string    `json:"last_name"`
	FullName    string    `json:"full_name"`
	Email       string    `json:"email"`
	Phone       string    `json:"phone,omitempty"`
	OwnerType   string    `json:"owner_type"`   // individual, company, trust
	OwnerStatus string    `json:"owner_status"` // active, inactive, suspended

	// Company Information (if applicable)
	CompanyName string `json:"company_name,omitempty"`
	TaxID       string `json:"tax_id,omitempty"`

	// Property Portfolio Summary
	PropertiesCount     int           `json:"properties_count"`
	ActiveListings      int           `json:"active_listings"`
	RentedProperties    int           `json:"rented_properties"`
	TotalPortfolioValue *domain.Money `json:"total_portfolio_value,omitempty"`
	MonthlyRentalIncome *domain.Money `json:"monthly_rental_income,omitempty"`

	// Property Locations Summary
	PropertyCities  []string `json:"property_cities"`
	PropertyRegions []string `json:"property_regions"`
	PropertyTypes   []string `json:"property_types"`

	// Recent Activity
	LastActiveAt *time.Time `json:"last_active_at,omitempty"`
	RegisteredAt time.Time  `json:"registered_at"`

	// Search Relevance
	RelevanceScore  float64  `json:"relevance_score"`
	MatchingReasons []string `json:"matching_reasons"`

	// Recent Properties (subset for preview)
	RecentProperties []PropertySummary `json:"recent_properties,omitempty"`
}

// RenterResult represents a renter/tenant in search results
type RenterResult struct {
	ID           domain.ID `json:"id"`
	FirstName    string    `json:"first_name"`
	LastName     string    `json:"last_name"`
	FullName     string    `json:"full_name"`
	Email        string    `json:"email"`
	Phone        string    `json:"phone,omitempty"`
	RenterType   string    `json:"renter_type"`   // individual, corporate, student
	RenterStatus string    `json:"renter_status"` // active, inactive, prospective, former

	// Current Lease Information
	HasActiveLease  bool             `json:"has_active_lease"`
	CurrentProperty *PropertySummary `json:"current_property,omitempty"`
	CurrentRent     *domain.Money    `json:"current_rent,omitempty"`
	LeaseStatus     string           `json:"lease_status,omitempty"` // active, terminated, expired
	LeaseStartDate  *time.Time       `json:"lease_start_date,omitempty"`
	LeaseEndDate    *time.Time       `json:"lease_end_date,omitempty"`

	// Financial Information
	MonthlyIncome *domain.Money `json:"monthly_income,omitempty"`
	CreditScore   *int          `json:"credit_score,omitempty"`
	PaymentStatus string        `json:"payment_status,omitempty"` // current, late, overdue

	// Demographics and Preferences
	OccupantCount    *int   `json:"occupant_count,omitempty"`
	HasChildren      *bool  `json:"has_children,omitempty"`
	PetOwner         *bool  `json:"pet_owner,omitempty"`
	EmploymentStatus string `json:"employment_status,omitempty"` // employed, self-employed, unemployed, student

	// Rental History Summary
	TotalLeases        int  `json:"total_leases"`
	RentalHistoryYears int  `json:"rental_history_years"`
	HasEvictions       bool `json:"has_evictions"`

	// Application Status
	ApplicationStatus     string `json:"application_status,omitempty"` // pending, approved, rejected
	VettingStatus         string `json:"vetting_status,omitempty"`     // not_started, in_progress, completed, failed
	BackgroundCheckPassed *bool  `json:"background_check_passed,omitempty"`

	// Dates
	ApplicationDate *time.Time `json:"application_date,omitempty"`
	RegisteredAt    time.Time  `json:"registered_at"`
	LastActiveAt    *time.Time `json:"last_active_at,omitempty"`

	// Search Relevance
	RelevanceScore  float64  `json:"relevance_score"`
	MatchingReasons []string `json:"matching_reasons"`

	// Property History (subset for preview)
	PropertyHistory []PropertySummary `json:"property_history,omitempty"`
}

// PropertySummary represents a condensed property information for results
type PropertySummary struct {
	ID             domain.ID     `json:"id"`
	Title          string        `json:"title"`
	PropertyType   string        `json:"property_type"`
	City           string        `json:"city"`
	Region         string        `json:"region"`
	Bedrooms       int           `json:"bedrooms"`
	Bathrooms      int           `json:"bathrooms"`
	TotalArea      float64       `json:"total_area"`
	MonthlyRent    *domain.Money `json:"monthly_rent,omitempty"`
	PropertyStatus string        `json:"property_status"`
}

// SearchInsights provides insights about the search results
type SearchInsights struct {
	QueryAnalysis    *QueryAnalysis    `json:"query_analysis,omitempty"`
	LocationInsights *LocationInsights `json:"location_insights,omitempty"`
	PriceInsights    *PriceInsights    `json:"price_insights,omitempty"`
	PopularFilters   []FilterInsight   `json:"popular_filters,omitempty"`
	Suggestions      []string          `json:"suggestions,omitempty"`
}

// QueryAnalysis provides analysis of the search query
type QueryAnalysis struct {
	ParsedTerms      []string          `json:"parsed_terms"`
	IntentDetection  string            `json:"intent_detection"` // buying, renting, researching
	ConfidenceScore  float64           `json:"confidence_score"`
	SuggestedFilters []SuggestedFilter `json:"suggested_filters"`
}

// LocationInsights provides insights about location results
type LocationInsights struct {
	CoveredAreas    []string      `json:"covered_areas"`
	AveragePrice    *domain.Money `json:"average_price,omitempty"`
	PriceRange      *PriceRange   `json:"price_range,omitempty"`
	PropertyDensity float64       `json:"property_density"` // properties per km²
}

// PriceInsights provides insights about pricing in results
type PriceInsights struct {
	AveragePrice      *domain.Money  `json:"average_price,omitempty"`
	MedianPrice       *domain.Money  `json:"median_price,omitempty"`
	PriceRange        *PriceRange    `json:"price_range,omitempty"`
	PriceDistribution map[string]int `json:"price_distribution"` // price ranges and counts
}

// FilterInsight represents insights about filter usage
type FilterInsight struct {
	FilterType  string  `json:"filter_type"`
	FilterValue string  `json:"filter_value"`
	ResultCount int     `json:"result_count"`
	Popularity  float64 `json:"popularity"`
}

// SuggestedFilter represents a suggested filter based on query analysis
type SuggestedFilter struct {
	Field      string      `json:"field"`
	Value      interface{} `json:"value"`
	Reason     string      `json:"reason"`
	Confidence float64     `json:"confidence"`
}

// PriceRange represents a price range
type PriceRange struct {
	MinPrice *domain.Money `json:"min_price,omitempty"`
	MaxPrice *domain.Money `json:"max_price,omitempty"`
	Currency string        `json:"currency"`
}

// GPSCoordinates represents GPS coordinates in search results
type GPSCoordinates struct {
	Latitude  float64  `json:"latitude"`
	Longitude float64  `json:"longitude"`
	Distance  *float64 `json:"distance,omitempty"` // Distance from search point in km
}

// SearchSuggestion represents auto-complete suggestions
type SearchSuggestion struct {
	Text       string         `json:"text"`
	Type       SuggestionType `json:"type"`
	Category   string         `json:"category"`
	MatchCount int            `json:"match_count"`
	Confidence float64        `json:"confidence"`
}

// SuggestionType defines the type of search suggestion
type SuggestionType string

const (
	SuggestionTypeLocation     SuggestionType = "location"
	SuggestionTypePropertyType SuggestionType = "property_type"
	SuggestionTypeFeature      SuggestionType = "feature"
	SuggestionTypePrice        SuggestionType = "price"
	SuggestionTypeGeneral      SuggestionType = "general"
)
