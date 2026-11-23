package domain

import (
	"encoding/json"
	"time"

	"maagi/internal/shared/domain"
)

// SalesListing represents a property listing for sale
type SalesListing struct {
	domain.AggregateRoot
	PropertyID  domain.ID     `json:"property_id"`
	ListingType ListingType   `json:"listing_type"`
	Status      ListingStatus `json:"status"`
	Price       domain.Money  `json:"price"`
	Description string        `json:"description"`
	IsExclusive bool          `json:"is_exclusive"`

	// Listing Management
	ListedBy  domain.ID  `json:"listed_by"`
	ListedAt  time.Time  `json:"listed_at"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`

	// Sales Information
	CommissionRate float64       `json:"commission_rate"` // percentage
	MinimumOffer   *domain.Money `json:"minimum_offer,omitempty"`

	// Viewing and Contact
	ContactInfo  ContactInfo  `json:"contact_info"`
	ViewingRules ViewingRules `json:"viewing_rules"`

	// Marketing
	MarketingChannels json.RawMessage `json:"marketing_channels"`
	FeaturedUntil     *time.Time      `json:"featured_until,omitempty"`

	// Statistics
	ViewCount    int `json:"view_count"`
	InquiryCount int `json:"inquiry_count"`
	ViewingCount int `json:"viewing_count"`

	// Relationships
	Property Property     `json:"property"`
	Offers   []SalesOffer `json:"offers,omitempty"`
	// Note: Viewings relationship removed to avoid foreign key conflicts since PropertyViewing can reference both SalesListing and RentalListing
}

// RentalListing represents a property listing for rent
type RentalListing struct {
	domain.AggregateRoot
	PropertyID  domain.ID     `json:"property_id"`
	ListingType ListingType   `json:"listing_type"`
	Status      ListingStatus `json:"status"`
	MonthlyRent domain.Money  `json:"monthly_rent"`
	Description string        `json:"description"`

	// Rental Terms
	MinLeaseTerm      int             `json:"min_lease_term"` // months
	MaxLeaseTerm      int             `json:"max_lease_term"` // months
	SecurityDeposit   domain.Money    `json:"security_deposit"`
	UtilitiesIncluded json.RawMessage `json:"utilities_included"`
	PetsAllowed       bool            `json:"pets_allowed"`
	SmokingAllowed    bool            `json:"smoking_allowed"`

	// Listing Management
	ListedBy  domain.ID  `json:"listed_by"`
	ListedAt  time.Time  `json:"listed_at"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`

	// Contact and Viewing
	ContactInfo  ContactInfo  `json:"contact_info"`
	ViewingRules ViewingRules `json:"viewing_rules"`

	// Marketing
	MarketingChannels json.RawMessage `json:"marketing_channels"`
	FeaturedUntil     *time.Time      `json:"featured_until,omitempty"`

	// Statistics
	ViewCount    int `json:"view_count"`
	InquiryCount int `json:"inquiry_count"`
	ViewingCount int `json:"viewing_count"`

	// Relationships
	Property     Property            `json:"property"`
	Applications []RentalApplication `json:"applications,omitempty"`
	// Note: Viewings relationship removed to avoid foreign key conflicts since PropertyViewing can reference both SalesListing and RentalListing
}

// ListingType represents the type of listing
type ListingType string

const (
	ListingTypeSale   ListingType = "sale"
	ListingTypeRental ListingType = "rental"
)

// ListingStatus represents the status of a listing
type ListingStatus string

const (
	ListingStatusDraft     ListingStatus = "draft"
	ListingStatusActive    ListingStatus = "active"
	ListingStatusPaused    ListingStatus = "paused"
	ListingStatusSold      ListingStatus = "sold"
	ListingStatusRented    ListingStatus = "rented"
	ListingStatusExpired   ListingStatus = "expired"
	ListingStatusWithdrawn ListingStatus = "withdrawn"
)

// ContactInfo represents contact information for a listing
type ContactInfo struct {
	ContactName      string       `json:"contact_name"`
	Phone            domain.Phone `json:"phone"`
	Email            domain.Email `json:"email"`
	WhatsApp         string       `json:"whatsapp,omitempty"`
	PreferredContact string       `json:"preferred_contact"` // phone, email, whatsapp
}

// ViewingRules represents viewing rules for a listing
type ViewingRules struct {
	ViewingDays      string `json:"viewing_days"`
	ViewingStartTime string `json:"viewing_start_time"`
	ViewingEndTime   string `json:"viewing_end_time"`
	NoticeRequired   int    `json:"notice_required"` // hours
	MaxGroupSize     int    `json:"max_group_size"`
	RequiresApproval bool   `json:"requires_approval"`
	SpecialNotes     string `json:"special_notes"`
}

// SalesOffer represents an offer made on a sales listing
type SalesOffer struct {
	domain.Entity
	ListingID   domain.ID       `json:"listing_id"`
	BuyerID     domain.ID       `json:"buyer_id"`
	OfferAmount domain.Money    `json:"offer_amount"`
	OfferDate   time.Time       `json:"offer_date"`
	ExpiryDate  time.Time       `json:"expiry_date"`
	Status      OfferStatus     `json:"status"`
	Conditions  json.RawMessage `json:"conditions"`
	Message     string          `json:"message"`

	// Financing
	CashOffer     bool          `json:"cash_offer"`
	FinancingType string        `json:"financing_type,omitempty"`
	DownPayment   *domain.Money `json:"down_payment,omitempty"`

	// Response
	ResponseDate    *time.Time    `json:"response_date,omitempty"`
	ResponseMessage string        `json:"response_message,omitempty"`
	CounterOffer    *domain.Money `json:"counter_offer,omitempty"`
}

// RentalApplication represents an application for a rental listing
type RentalApplication struct {
	domain.Entity
	ListingID       domain.ID         `json:"listing_id"`
	ApplicantID     domain.ID         `json:"applicant_id"`
	ApplicationDate time.Time         `json:"application_date"`
	Status          ApplicationStatus `json:"status"`

	// Personal Information
	PersonalInfo ApplicantPersonalInfo `json:"personal_info"`

	// Financial Information
	MonthlyIncome domain.Money   `json:"monthly_income"`
	Employment    EmploymentInfo `json:"employment"`
	References    []Reference    `json:"references"`

	// Rental History
	PreviousRentals []PreviousRental `json:"previous_rentals"`

	// Application Details
	MoveInDate     time.Time `json:"move_in_date"`
	LeaseTerm      int       `json:"lease_term"` // months
	AdditionalInfo string    `json:"additional_info"`

	// Processing
	ProcessedBy     *domain.ID `json:"processed_by,omitempty"`
	ProcessedAt     *time.Time `json:"processed_at,omitempty"`
	ProcessingNotes string     `json:"processing_notes"`
}

// PropertyViewing represents a scheduled viewing of a property
type PropertyViewing struct {
	domain.Entity
	ListingID   domain.ID     `json:"listing_id"`
	ViewerID    domain.ID     `json:"viewer_id"`
	ScheduledAt time.Time     `json:"scheduled_at"`
	Duration    int           `json:"duration"` // minutes
	Status      ViewingStatus `json:"status"`
	ViewingType ViewingType   `json:"viewing_type"`

	// Contact Information
	ViewerName  string       `json:"viewer_name"`
	ViewerPhone domain.Phone `json:"viewer_phone"`
	ViewerEmail domain.Email `json:"viewer_email"`
	GroupSize   int          `json:"group_size"`

	// Scheduling
	RequestedAt        time.Time  `json:"requested_at"`
	ConfirmedAt        *time.Time `json:"confirmed_at,omitempty"`
	CompletedAt        *time.Time `json:"completed_at,omitempty"`
	CancelledAt        *time.Time `json:"cancelled_at,omitempty"`
	CancellationReason string     `json:"cancellation_reason,omitempty"`

	// Notes
	SpecialRequests string `json:"special_requests"`
	ViewingNotes    string `json:"viewing_notes"`
	Rating          *int   `json:"rating,omitempty"` // 1-5
	Feedback        string `json:"feedback"`
}

// OfferStatus represents the status of an offer
type OfferStatus string

const (
	OfferStatusPending   OfferStatus = "pending"
	OfferStatusAccepted  OfferStatus = "accepted"
	OfferStatusRejected  OfferStatus = "rejected"
	OfferStatusCountered OfferStatus = "countered"
	OfferStatusExpired   OfferStatus = "expired"
	OfferStatusWithdrawn OfferStatus = "withdrawn"
)

// ApplicationStatus represents the status of a rental application
type ApplicationStatus string

const (
	ApplicationStatusPending    ApplicationStatus = "pending"
	ApplicationStatusReviewing  ApplicationStatus = "reviewing"
	ApplicationStatusApproved   ApplicationStatus = "approved"
	ApplicationStatusRejected   ApplicationStatus = "rejected"
	ApplicationStatusWaitlisted ApplicationStatus = "waitlisted"
	ApplicationStatusExpired    ApplicationStatus = "expired"
)

// ViewingStatus represents the status of a property viewing
type ViewingStatus string

const (
	ViewingStatusScheduled ViewingStatus = "scheduled"
	ViewingStatusConfirmed ViewingStatus = "confirmed"
	ViewingStatusCompleted ViewingStatus = "completed"
	ViewingStatusCancelled ViewingStatus = "cancelled"
	ViewingStatusNoShow    ViewingStatus = "no_show"
)

// ViewingType represents the type of property viewing
type ViewingType string

const (
	ViewingTypeInPerson ViewingType = "in_person"
	ViewingTypeVirtual  ViewingType = "virtual"
	ViewingTypeSelf     ViewingType = "self_guided"
)

// ApplicantPersonalInfo represents personal information of a rental applicant
type ApplicantPersonalInfo struct {
	FullName         string           `json:"full_name"`
	DateOfBirth      time.Time        `json:"date_of_birth"`
	IDNumber         string           `json:"id_number"`
	Phone            domain.Phone     `json:"phone"`
	Email            domain.Email     `json:"email"`
	CurrentAddress   domain.Address   `json:"current_address"`
	EmergencyContact EmergencyContact `json:"emergency_contact"`
}

// EmploymentInfo represents employment information
type EmploymentInfo struct {
	IsEmployed     bool       `json:"is_employed"`
	EmployerName   string     `json:"employer_name"`
	JobTitle       string     `json:"job_title"`
	EmploymentType string     `json:"employment_type"` // full_time, part_time, contract, self_employed
	StartDate      *time.Time `json:"start_date,omitempty"`
	WorkPhone      string     `json:"work_phone,omitempty"`
	WorkAddress    string     `json:"work_address,omitempty"`
}

// EmergencyContact represents emergency contact information
type EmergencyContact struct {
	Name         string       `json:"name"`
	Relationship string       `json:"relationship"`
	Phone        domain.Phone `json:"phone"`
}

// Reference represents a reference for a rental application
type Reference struct {
	Type         string `json:"type"` // personal, professional, previous_landlord
	Name         string `json:"name"`
	Phone        string `json:"phone"`
	Email        string `json:"email"`
	Relationship string `json:"relationship"`
	YearsKnown   int    `json:"years_known"`
}

// PreviousRental represents previous rental history
type PreviousRental struct {
	Address          string    `json:"address"`
	LandlordName     string    `json:"landlord_name"`
	LandlordPhone    string    `json:"landlord_phone"`
	StartDate        time.Time `json:"start_date"`
	EndDate          time.Time `json:"end_date"`
	MonthlyRent      float64   `json:"monthly_rent"`
	ReasonForLeaving string    `json:"reason_for_leaving"`
}

// MaintenanceRequest represents a maintenance request for a property
type MaintenanceRequest struct {
	domain.Entity
	PropertyID    domain.ID           `json:"property_id"`
	RequestorID   domain.ID           `json:"requestor_id"`
	RequestorType RequestorType       `json:"requestor_type"`
	Priority      MaintenancePriority `json:"priority"`
	Status        MaintenanceStatus   `json:"status"`

	// Request Details
	Title       string              `json:"title"`
	Description string              `json:"description"`
	Category    MaintenanceCategory `json:"category"`
	Location    string              `json:"location"` // specific location within property

	// Scheduling
	RequestedAt   time.Time  `json:"requested_at"`
	PreferredDate *time.Time `json:"preferred_date,omitempty"`
	ScheduledAt   *time.Time `json:"scheduled_at,omitempty"`
	CompletedAt   *time.Time `json:"completed_at,omitempty"`

	// Assignment
	AssignedTo *domain.ID `json:"assigned_to,omitempty"`
	AssignedAt *time.Time `json:"assigned_at,omitempty"`

	// Cost and Approval
	EstimatedCost    *domain.Money `json:"estimated_cost,omitempty"`
	ActualCost       *domain.Money `json:"actual_cost,omitempty"`
	RequiresApproval bool          `json:"requires_approval"`
	ApprovedBy       *domain.ID    `json:"approved_by,omitempty"`
	ApprovedAt       *time.Time    `json:"approved_at,omitempty"`

	// Notes and Updates
	InternalNotes string `json:"internal_notes"`
	TenantNotes   string `json:"tenant_notes"`

	// Images
	ImageURLs json.RawMessage `json:"image_urls"`
}

// RequestorType represents who requested the maintenance
type RequestorType string

const (
	RequestorTypeTenant  RequestorType = "tenant"
	RequestorTypeOwner   RequestorType = "owner"
	RequestorTypeManager RequestorType = "manager"
	RequestorTypeAgent   RequestorType = "agent"
	RequestorTypeSystem  RequestorType = "system"
)

// MaintenancePriority represents the priority level of a maintenance request
type MaintenancePriority string

const (
	MaintenancePriorityLow       MaintenancePriority = "low"
	MaintenancePriorityMedium    MaintenancePriority = "medium"
	MaintenancePriorityHigh      MaintenancePriority = "high"
	MaintenancePriorityEmergency MaintenancePriority = "emergency"
)

// MaintenanceStatus represents the status of a maintenance request
type MaintenanceStatus string

const (
	MaintenanceStatusPending    MaintenanceStatus = "pending"
	MaintenanceStatusAssigned   MaintenanceStatus = "assigned"
	MaintenanceStatusInProgress MaintenanceStatus = "in_progress"
	MaintenanceStatusCompleted  MaintenanceStatus = "completed"
	MaintenanceStatusCancelled  MaintenanceStatus = "cancelled"
	MaintenanceStatusRejected   MaintenanceStatus = "rejected"
)

// MaintenanceCategory represents the category of maintenance
type MaintenanceCategory string

const (
	MaintenanceCategoryPlumbing    MaintenanceCategory = "plumbing"
	MaintenanceCategoryElectrical  MaintenanceCategory = "electrical"
	MaintenanceCategoryHVAC        MaintenanceCategory = "hvac"
	MaintenanceCategoryAppliances  MaintenanceCategory = "appliances"
	MaintenanceCategoryFlooring    MaintenanceCategory = "flooring"
	MaintenanceCategoryPainting    MaintenanceCategory = "painting"
	MaintenanceCategoryRoofing     MaintenanceCategory = "roofing"
	MaintenanceCategoryWindows     MaintenanceCategory = "windows"
	MaintenanceCategoryDoors       MaintenanceCategory = "doors"
	MaintenanceCategoryCleaning    MaintenanceCategory = "cleaning"
	MaintenanceCategoryLandscaping MaintenanceCategory = "landscaping"
	MaintenanceCategorySecurity    MaintenanceCategory = "security"
	MaintenanceCategoryOther       MaintenanceCategory = "other"
)

// TableName returns the table name for GORM
func (SalesListing) TableName() string {
	return "property.sales_listings"
}

// TableName returns the table name for GORM
func (RentalListing) TableName() string {
	return "property.rental_listings"
}

// TableName returns the table name for GORM
func (SalesOffer) TableName() string {
	return "property.sales_offers"
}

// TableName returns the table name for GORM
func (RentalApplication) TableName() string {
	return "property.rental_applications"
}

// TableName returns the table name for GORM
func (PropertyViewing) TableName() string {
	return "property.property_viewings"
}

// TableName returns the table name for GORM
func (MaintenanceRequest) TableName() string {
	return "maintenance.maintenance_requests"
}
