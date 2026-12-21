package domain

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"maagi/internal/shared/domain"
)

// Property represents a real estate property
type Property struct {
	domain.AggregateRoot

	// Basic Information
	Title          string         `json:"title"`
	Description    string         `json:"description"`
	PropertyType   PropertyType   `json:"property_type"`
	PropertyStatus PropertyStatus `json:"property_status"`

	// Location - Core fields
	Address      domain.Address  `json:"address"`
	Neighborhood string          `json:"neighborhood"`
	City         string          `json:"city"`
	Region       string          `json:"region"`
	Country      string          `json:"country"`
	GPS          *GPSCoordinates `json:"gps,omitempty"`

	// Location - Administrative hierarchy (flexible address support)
	Municipality string `json:"municipality,omitempty"`
	Department   string `json:"department,omitempty"`
	District     string `json:"district,omitempty"`
	Estate       string `json:"estate,omitempty"`

	// Location - Cadastral data
	LotNumber       string `json:"lot_number,omitempty"`
	Section         string `json:"section,omitempty"`
	Parcel          string `json:"parcel,omitempty"`
	Block           string `json:"block,omitempty"`
	LandRegistryRef string `json:"land_registry_ref,omitempty"`

	// Location - Alternative identifiers
	AddressDescription string `json:"address_description,omitempty"`
	PlusCode           string `json:"plus_code,omitempty"`
	What3Words         string `json:"what3words,omitempty"`
	Landmark           string `json:"landmark,omitempty"`

	// VirtualTourURL links to a virtual tour of the property.
	VirtualTourURL string `json:"virtual_tour_url,omitempty"`

	// Location - Extensible data
	LocationData   json.RawMessage `json:"location_data,omitempty"`
	ImportMetadata json.RawMessage `json:"import_metadata,omitempty"`

	// Physical Characteristics
	Characteristics PropertyCharacteristics `json:"characteristics"`

	// Property Code System
	PropertyCode        *string `json:"property_code,omitempty"`
	PropertyCodeVersion *int    `json:"property_code_version,omitempty"`

	// Ownership & Management
	OwnerID   domain.ID  `json:"owner_id"`
	ManagerID *domain.ID `json:"manager_id,omitempty"`

	// Multi-Unit Property Support
	IsMultiUnit    bool           `json:"is_multi_unit"`
	TotalUnits     *int           `json:"total_units,omitempty"`
	OwnershipModel OwnershipModel `json:"ownership_model"`

	// Financial
	PurchasePrice *domain.Money `json:"purchase_price,omitempty"`
	CurrentValue  *domain.Money `json:"current_value,omitempty"`

	// Documents and Media
	Documents []PropertyDocument `json:"documents"`
	Images    []PropertyImage    `json:"images"`

	// Legal Information
	LegalInfo PropertyLegalInfo `json:"legal_info"`

	// Status Management
	CreatedBy        domain.ID  `json:"created_by"`
	LastInspectionAt *time.Time `json:"last_inspection_at,omitempty"`

	// Relationships
	SalesListings       []SalesListing       `json:"sales_listings,omitempty"`
	RentalListings      []RentalListing      `json:"rental_listings,omitempty"`
	MaintenanceRequests []MaintenanceRequest `json:"maintenance_requests,omitempty"`

	// Units (for multi-unit properties)
	Units []Unit `json:"units,omitempty"`
}

// PropertyType represents the type of property
type PropertyType string

const (
	PropertyTypeResidential PropertyType = "residential"
	PropertyTypeApartment   PropertyType = "apartment"
	PropertyTypeHouse       PropertyType = "house"
	PropertyTypeVilla       PropertyType = "villa"
	PropertyTypeStudio      PropertyType = "studio"
	PropertyTypeBuilding    PropertyType = "building"
	PropertyTypeConcession  PropertyType = "concession"
	PropertyTypeCommercial  PropertyType = "commercial"
	PropertyTypeLand        PropertyType = "land"
	PropertyTypeOffice      PropertyType = "office"
	PropertyTypeWarehouse   PropertyType = "warehouse"
	PropertyTypeRetail      PropertyType = "retail"
	PropertyTypeVenue       PropertyType = "venue"
	PropertyTypeUnknown     PropertyType = "unknown"
)

// IsInherentlyMultiUnit returns true for property types that are inherently multi-unit
// These property types should always have IsMultiUnit=true as they contain multiple rentable units
func (pt PropertyType) IsInherentlyMultiUnit() bool {
	switch pt {
	case PropertyTypeBuilding:
		// Buildings contain multiple apartments/units
		return true
	case PropertyTypeConcession:
		// Concessions are large land areas with multiple structures
		return true
	default:
		return false
	}
}

// PropertyStatus represents the current status of a property
// Status is automatically calculated based on unit occupancy for rental properties
type PropertyStatus string

const (
	// Rental statuses (automatically calculated from unit occupancy)
	PropertyStatusAvailable       PropertyStatus = "available"        // All units available for rent
	PropertyStatusPartiallyRented PropertyStatus = "partially_rented" // Some units rented, some available
	PropertyStatusFullyRented     PropertyStatus = "fully_rented"     // All units occupied

	// Legacy status - kept for backward compatibility, maps to fully_rented
	// Deprecated: Use PropertyStatusFullyRented instead
	PropertyStatusRented PropertyStatus = "rented"

	// PropertyStatusDraft is a property saved before it is complete: the owner and
	// the city may still be missing. Both are required to leave draft.
	PropertyStatusDraft PropertyStatus = "draft"

	// Non-rental statuses (manually set)
	PropertyStatusSold              PropertyStatus = "sold"               // Property sold, no longer managed
	PropertyStatusUnderConstruction PropertyStatus = "under_construction" // Being built or major renovation
	PropertyStatusMaintenance       PropertyStatus = "maintenance"        // Temporary maintenance, units unavailable
	PropertyStatusTerminated        PropertyStatus = "terminated"         // Management contract terminated, no longer managed by agency
	PropertyStatusInactive          PropertyStatus = "inactive"           // Soft deleted, hidden from queries
)

// IsValid returns true if the status is one the API accepts.
func (s PropertyStatus) IsValid() bool {
	switch s {
	case PropertyStatusDraft, PropertyStatusAvailable, PropertyStatusPartiallyRented, PropertyStatusFullyRented,
		PropertyStatusRented, PropertyStatusSold, PropertyStatusUnderConstruction, PropertyStatusMaintenance,
		PropertyStatusTerminated, PropertyStatusInactive:
		return true
	}
	return false
}

// IsRentalStatus returns true if the status is a rental-related status
// (available, partially_rented, fully_rented, or legacy rented)
func (s PropertyStatus) IsRentalStatus() bool {
	return s == PropertyStatusAvailable ||
		s == PropertyStatusPartiallyRented ||
		s == PropertyStatusFullyRented ||
		s == PropertyStatusRented
}

// IsOccupancyStatus returns true if the status indicates some level of occupancy
func (s PropertyStatus) IsOccupancyStatus() bool {
	return s == PropertyStatusPartiallyRented ||
		s == PropertyStatusFullyRented ||
		s == PropertyStatusRented
}

// CanHaveActiveLeases returns true if the property can have active leases in this status
func (s PropertyStatus) CanHaveActiveLeases() bool {
	return s == PropertyStatusAvailable ||
		s == PropertyStatusPartiallyRented ||
		s == PropertyStatusFullyRented ||
		s == PropertyStatusRented
}

// PropertyCharacteristics represents the physical characteristics of a property
type PropertyCharacteristics struct {
	TotalArea     float64           `json:"total_area"` // m²
	LivingArea    *float64          `json:"living_area,omitempty"`
	LandArea      *float64          `json:"land_area,omitempty"`
	Bedrooms      int               `json:"bedrooms"`
	Bathrooms     int               `json:"bathrooms"`
	Floors        int               `json:"floors"`
	ParkingSpaces int               `json:"parking_spaces"`
	YearBuilt     *int              `json:"year_built,omitempty"`
	Condition     PropertyCondition `json:"condition"`
	Furnishing    FurnishingType    `json:"furnishing"`
	Features      PropertyFeatures  `json:"features"`
	Utilities     PropertyUtilities `json:"utilities"`
}

// PropertyCondition represents the condition of the property
type PropertyCondition string

const (
	PropertyConditionExcellent        PropertyCondition = "excellent"
	PropertyConditionGood             PropertyCondition = "good"
	PropertyConditionFair             PropertyCondition = "fair"
	PropertyConditionPoor             PropertyCondition = "poor"
	PropertyConditionRenovationNeeded PropertyCondition = "renovation_needed"
)

// FurnishingType represents the furnishing status of the property
type FurnishingType string

const (
	FurnishingUnfurnished    FurnishingType = "unfurnished"
	FurnishingSemiFurnished  FurnishingType = "semi_furnished"
	FurnishingFullyFurnished FurnishingType = "fully_furnished"
)

// OwnershipModel represents how ownership is structured for multi-unit properties
type OwnershipModel string

const (
	// OwnershipModelSingleOwner - One owner owns the entire property and all units
	OwnershipModelSingleOwner OwnershipModel = "single_owner"
	// OwnershipModelCoOwnership - Multiple owners share ownership of the entire property
	OwnershipModelCoOwnership OwnershipModel = "co_ownership"
	// OwnershipModelUnitOwnership - Each unit has its own owner (condo model)
	OwnershipModelUnitOwnership OwnershipModel = "unit_ownership"
)

// OwnershipModelFromString converts a string to OwnershipModel
func OwnershipModelFromString(s string) OwnershipModel {
	switch s {
	case string(OwnershipModelSingleOwner):
		return OwnershipModelSingleOwner
	case string(OwnershipModelCoOwnership):
		return OwnershipModelCoOwnership
	case string(OwnershipModelUnitOwnership):
		return OwnershipModelUnitOwnership
	default:
		return OwnershipModelSingleOwner
	}
}

// IsValidOwnershipModel checks if a string is a valid ownership model
func IsValidOwnershipModel(s string) bool {
	validModels := map[string]bool{
		string(OwnershipModelSingleOwner):   true,
		string(OwnershipModelCoOwnership):   true,
		string(OwnershipModelUnitOwnership): true,
	}
	return validModels[s]
}

// PropertyFeatures represents additional features and amenities
type PropertyFeatures struct {
	HasGarden          bool     `json:"has_garden"`
	HasPool            bool     `json:"has_pool"`
	HasBalcony         bool     `json:"has_balcony"`
	HasTerrace         bool     `json:"has_terrace"`
	HasElevator        bool     `json:"has_elevator"`
	HasSecurity        bool     `json:"has_security"`
	HasAirCon          bool     `json:"has_air_conditioning"`
	HasCentralHeat     bool     `json:"has_central_heating"`
	HasFireplace       bool     `json:"has_fireplace"`
	HasStorage         bool     `json:"has_storage"`
	PetFriendly        bool     `json:"pet_friendly"`
	AccessibleDesign   bool     `json:"accessible_design"`
	AdditionalFeatures []string `json:"additional_features"`
}

// GORM integration for JSONB
func (pf *PropertyFeatures) Scan(value interface{}) error {
	if value == nil {
		*pf = PropertyFeatures{}
		return nil
	}

	if bytes, ok := value.([]byte); ok {
		return json.Unmarshal(bytes, pf)
	}

	return fmt.Errorf("cannot scan %T into PropertyFeatures", value)
}

func (pf PropertyFeatures) Value() (driver.Value, error) {
	return json.Marshal(pf)
}

// PropertyUtilities represents utility availability
type PropertyUtilities struct {
	Electricity     bool `json:"electricity"`
	Water           bool `json:"water"`
	Gas             bool `json:"gas"`
	Internet        bool `json:"internet"`
	CableTV         bool `json:"cable_tv"`
	WasteCollection bool `json:"waste_collection"`
}

// PropertyLegalInfo represents legal information about the property
type PropertyLegalInfo struct {
	TitleDeedNumber   string          `json:"title_deed_number,omitempty"`
	TitleDeedDate     *time.Time      `json:"title_deed_date,omitempty"`
	LandCertificate   string          `json:"land_certificate,omitempty"`
	TaxID             string          `json:"tax_id,omitempty"`
	ZoningType        string          `json:"zoning_type,omitempty"`
	BuildingPermit    string          `json:"building_permit,omitempty"`
	ComplianceStatus  string          `json:"compliance_status,omitempty"`
	LegalRestrictions json.RawMessage `json:"legal_restrictions,omitempty"`
}

// GPSCoordinates represents GPS coordinates
type GPSCoordinates struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// PropertyDocument represents a document related to the property
type PropertyDocument struct {
	domain.Entity
	PropertyID   domain.ID    `json:"property_id"`
	DocumentType DocumentType `json:"document_type"`
	Title        string       `json:"title"`
	FileName     string       `json:"file_name"`
	FileSize     int64        `json:"file_size"`
	MimeType     string       `json:"mime_type"`
	FileURL      string       `json:"file_url"`
	UploadedBy   domain.ID    `json:"uploaded_by"`
	UploadedAt   time.Time    `json:"uploaded_at"`
	ExpiresAt    *time.Time   `json:"expires_at,omitempty"`
	IsVerified   bool         `json:"is_verified"`
	VerifiedBy   *domain.ID   `json:"verified_by,omitempty"`
	VerifiedAt   *time.Time   `json:"verified_at,omitempty"`
}

// DocumentType represents the type of property document
type DocumentType string

const (
	DocumentTypeTitleDeed        DocumentType = "title_deed"
	DocumentTypeLandCertificate  DocumentType = "land_certificate"
	DocumentTypeBuildingPermit   DocumentType = "building_permit"
	DocumentTypeTaxDocument      DocumentType = "tax_document"
	DocumentTypeInspectionReport DocumentType = "inspection_report"
	DocumentTypeInsurance        DocumentType = "insurance"
	DocumentTypeOther            DocumentType = "other"
)

// DocumentTypeFromString converts a string to DocumentType
func DocumentTypeFromString(s string) DocumentType {
	switch s {
	case string(DocumentTypeTitleDeed):
		return DocumentTypeTitleDeed
	case string(DocumentTypeLandCertificate):
		return DocumentTypeLandCertificate
	case string(DocumentTypeBuildingPermit):
		return DocumentTypeBuildingPermit
	case string(DocumentTypeTaxDocument):
		return DocumentTypeTaxDocument
	case string(DocumentTypeInspectionReport):
		return DocumentTypeInspectionReport
	case string(DocumentTypeInsurance):
		return DocumentTypeInsurance
	default:
		return DocumentTypeOther
	}
}

// PropertyImage represents an image of the property
type PropertyImage struct {
	domain.Entity
	PropertyID   domain.ID  `json:"property_id"`
	ImageType    ImageType  `json:"image_type"`
	Title        string     `json:"title"`
	Description  string     `json:"description"`
	FileName     string     `json:"file_name"`
	FileSize     int64      `json:"file_size"`
	ImageURL     string     `json:"image_url"`
	ThumbnailURL string     `json:"thumbnail_url"`
	Width        int        `json:"width"`
	Height       int        `json:"height"`
	IsPrimary    bool       `json:"is_primary"`
	SortOrder    int        `json:"sort_order"`
	UploadedBy   domain.ID  `json:"uploaded_by"`
	UploadedAt   time.Time  `json:"uploaded_at"`
	FileID       *domain.ID `json:"file_id,omitempty"`
	IsActive     bool       `json:"is_active"`
}

// ImageType represents the type of property image
type ImageType string

const (
	ImageTypeExterior   ImageType = "exterior"
	ImageTypeInterior   ImageType = "interior"
	ImageTypeKitchen    ImageType = "kitchen"
	ImageTypeBathroom   ImageType = "bathroom"
	ImageTypeBedroom    ImageType = "bedroom"
	ImageTypeLivingRoom ImageType = "living_room"
	ImageTypeGarden     ImageType = "garden"
	ImageTypePool       ImageType = "pool"
	ImageTypeParking    ImageType = "parking"
	ImageTypeFloorPlan  ImageType = "floor_plan"
	ImageTypeOther      ImageType = "other"
)

// ImageTypeFromString converts a string to ImageType
func ImageTypeFromString(s string) ImageType {
	switch s {
	case string(ImageTypeExterior):
		return ImageTypeExterior
	case string(ImageTypeInterior):
		return ImageTypeInterior
	case string(ImageTypeKitchen):
		return ImageTypeKitchen
	case string(ImageTypeBathroom):
		return ImageTypeBathroom
	case string(ImageTypeBedroom):
		return ImageTypeBedroom
	case string(ImageTypeLivingRoom):
		return ImageTypeLivingRoom
	case string(ImageTypeGarden):
		return ImageTypeGarden
	case string(ImageTypePool):
		return ImageTypePool
	case string(ImageTypeParking):
		return ImageTypeParking
	case string(ImageTypeFloorPlan):
		return ImageTypeFloorPlan
	default:
		return ImageTypeOther
	}
}

// NewProperty creates a new property
func NewProperty(title, description string, propertyType PropertyType, address domain.Address, ownerID, createdBy domain.ID, tenantID domain.ID) (*Property, error) {
	if title == "" {
		return nil, domain.NewValidationError("title", "property title is required")
	}

	if propertyType == "" {
		return nil, domain.NewValidationError("property_type", "property type is required")
	}

	if ownerID.IsEmpty() {
		return nil, domain.NewValidationError("owner_id", "owner ID is required")
	}

	if createdBy.IsEmpty() {
		return nil, domain.NewValidationError("created_by", "created by is required")
	}

	property := &Property{
		AggregateRoot:  domain.NewAggregateRoot(domain.NewID(), tenantID, createdBy),
		Title:          title,
		Description:    description,
		PropertyType:   propertyType,
		PropertyStatus: PropertyStatusAvailable,
		Address:        address,
		OwnerID:        ownerID,
		CreatedBy:      createdBy,
		// Property Code fields - explicitly set to allow NULL in database
		PropertyCode:        nil,                                 // nil will be stored as NULL in database
		PropertyCodeVersion: func() *int { v := 2; return &v }(), // Default to version 2 (required by database constraint)
		Characteristics: PropertyCharacteristics{
			Condition:  PropertyConditionGood,
			Furnishing: FurnishingUnfurnished,
			Features:   PropertyFeatures{},
			Utilities: PropertyUtilities{
				Electricity:     true,
				Water:           true,
				WasteCollection: true,
			},
		},
		LegalInfo:      PropertyLegalInfo{},
		Documents:      make([]PropertyDocument, 0),
		Images:         make([]PropertyImage, 0),
		SalesListings:  make([]SalesListing, 0),
		RentalListings: make([]RentalListing, 0),
	}

	// Emit domain event
	property.AddEvent(NewPropertyRegisteredEvent(property.ID, property.TenantID, property.Title, property.PropertyType, property.OwnerID))

	return property, nil
}

// NewPropertyWithOwnershipModel creates a new property with ownership model support
// For unit_ownership model, ownerID is optional (each unit has its own owner)
func NewPropertyWithOwnershipModel(title, description string, propertyType PropertyType, address domain.Address, ownerID, createdBy domain.ID, tenantID domain.ID, isMultiUnit bool, ownershipModel OwnershipModel) (*Property, error) {
	return newProperty(title, description, propertyType, address, ownerID, createdBy, tenantID, isMultiUnit, ownershipModel, false)
}

// NewDraftProperty creates a property in draft status: unlike the other
// constructors it accepts a missing owner.
func NewDraftProperty(title, description string, propertyType PropertyType, address domain.Address, ownerID, createdBy domain.ID, tenantID domain.ID, isMultiUnit bool, ownershipModel OwnershipModel) (*Property, error) {
	p, err := newProperty(title, description, propertyType, address, ownerID, createdBy, tenantID, isMultiUnit, ownershipModel, true)
	if err != nil {
		return nil, err
	}
	p.PropertyStatus = PropertyStatusDraft
	return p, nil
}

func newProperty(title, description string, propertyType PropertyType, address domain.Address, ownerID, createdBy domain.ID, tenantID domain.ID, isMultiUnit bool, ownershipModel OwnershipModel, allowNoOwner bool) (*Property, error) {
	if title == "" {
		return nil, domain.NewValidationError("title", "property title is required")
	}

	if propertyType == "" {
		return nil, domain.NewValidationError("property_type", "property type is required")
	}

	// Owner is required EXCEPT for unit_ownership model (condo-style where each unit has its own owner)
	if ownerID.IsEmpty() && ownershipModel != OwnershipModelUnitOwnership && !allowNoOwner {
		return nil, domain.NewValidationError("owner_id", "owner ID is required")
	}

	if createdBy.IsEmpty() {
		return nil, domain.NewValidationError("created_by", "created by is required")
	}

	property := &Property{
		AggregateRoot:  domain.NewAggregateRoot(domain.NewID(), tenantID, createdBy),
		Title:          title,
		Description:    description,
		PropertyType:   propertyType,
		PropertyStatus: PropertyStatusAvailable,
		Address:        address,
		OwnerID:        ownerID,
		CreatedBy:      createdBy,
		IsMultiUnit:    isMultiUnit,
		OwnershipModel: ownershipModel,
		// Property Code fields - explicitly set to allow NULL in database
		PropertyCode:        nil,
		PropertyCodeVersion: func() *int { v := 2; return &v }(),
		Characteristics: PropertyCharacteristics{
			Condition:  PropertyConditionGood,
			Furnishing: FurnishingUnfurnished,
			Features:   PropertyFeatures{},
			Utilities: PropertyUtilities{
				Electricity:     true,
				Water:           true,
				WasteCollection: true,
			},
		},
		LegalInfo:      PropertyLegalInfo{},
		Documents:      make([]PropertyDocument, 0),
		Images:         make([]PropertyImage, 0),
		SalesListings:  make([]SalesListing, 0),
		RentalListings: make([]RentalListing, 0),
	}

	// Emit domain event
	property.AddEvent(NewPropertyRegisteredEvent(property.ID, property.TenantID, property.Title, property.PropertyType, property.OwnerID))

	return property, nil
}

// UpdateDetails updates the property basic information
func (p *Property) UpdateDetails(title, description string) error {
	if title == "" {
		return domain.NewValidationError("title", "property title cannot be empty")
	}

	oldTitle := p.Title
	p.Title = title
	p.Description = description
	p.IncrementVersion()

	// Emit domain event
	p.AddEvent(NewPropertyDetailsUpdatedEvent(p.ID, p.TenantID, oldTitle, title, description))

	return nil
}

// ChangeStatus changes the property status with validation
// Note: For rental status changes (available, partially_rented, fully_rented),
// prefer using RecalculateStatusFromUnits() which automatically determines the correct status
func (p *Property) ChangeStatus(status PropertyStatus, reason string) error {
	// Normalize legacy "rented" status to "fully_rented" BEFORE comparison
	if status == PropertyStatusRented {
		status = PropertyStatusFullyRented
	}

	// Check if status is already the same (after normalization)
	if p.PropertyStatus == status {
		return domain.NewDomainError("status_unchanged", "property status is already "+string(status))
	}

	// Business rules for status changes
	if err := p.validateStatusTransition(status); err != nil {
		return err
	}

	oldStatus := p.PropertyStatus
	p.PropertyStatus = status
	p.IncrementVersion()

	// Emit domain event
	p.AddEvent(NewPropertyStatusChangedEvent(p.ID, p.TenantID, oldStatus, status, reason))

	return nil
}

// validateStatusTransition checks if the status transition is valid
func (p *Property) validateStatusTransition(newStatus PropertyStatus) error {
	currentStatus := p.PropertyStatus

	// A draft needs its owner and city before it can be anything else (it can
	// still be made inactive, i.e. discarded).
	if currentStatus == PropertyStatusDraft && newStatus != PropertyStatusInactive {
		if p.OwnerID.IsEmpty() && p.OwnershipModel != OwnershipModelUnitOwnership {
			return domain.NewDomainError("property_draft_incomplete", "a draft property needs an owner before it can leave draft")
		}
		if strings.TrimSpace(p.City) == "" {
			return domain.NewDomainError("property_draft_incomplete", "a draft property needs a city before it can leave draft")
		}
	}

	// Sold properties cannot transition to rental statuses
	if currentStatus == PropertyStatusSold && newStatus.IsRentalStatus() {
		return domain.NewDomainError("invalid_status_change", "sold property cannot be rented")
	}

	// Properties with active leases (occupancy statuses) cannot be sold directly
	// They must first have all leases terminated
	if currentStatus.IsOccupancyStatus() && newStatus == PropertyStatusSold {
		return domain.NewDomainError("invalid_status_change", "property with active leases cannot be sold; terminate all leases first")
	}

	// Inactive (soft deleted) properties cannot transition to rental statuses
	// They must be reactivated first
	if currentStatus == PropertyStatusInactive && newStatus.IsRentalStatus() {
		return domain.NewDomainError("invalid_status_change", "inactive property must be reactivated before changing rental status")
	}

	return nil
}

// RecalculateStatusFromUnits calculates and updates the property status based on unit statuses
// This should be called when unit statuses change (lease activated, terminated, etc.)
// Returns true if the status was changed, false if it remained the same
func (p *Property) RecalculateStatusFromUnits(units []Unit) (changed bool, err error) {
	// Don't recalculate for non-rental statuses
	if !p.PropertyStatus.IsRentalStatus() && p.PropertyStatus != PropertyStatusInactive {
		return false, nil
	}

	// If property was inactive, don't auto-reactivate
	if p.PropertyStatus == PropertyStatusInactive {
		return false, nil
	}

	newStatus := CalculatePropertyStatusFromUnits(units)

	if p.PropertyStatus == newStatus {
		return false, nil
	}

	oldStatus := p.PropertyStatus
	p.PropertyStatus = newStatus
	p.IncrementVersion()

	// Emit domain event with automatic reason
	reason := fmt.Sprintf("Automatically recalculated from unit statuses: %s → %s", oldStatus, newStatus)
	p.AddEvent(NewPropertyStatusChangedEvent(p.ID, p.TenantID, oldStatus, newStatus, reason))

	return true, nil
}

// CalculatePropertyStatusFromUnits determines the appropriate property status based on unit statuses
// This is a pure function that can be used for validation without modifying the property
func CalculatePropertyStatusFromUnits(units []Unit) PropertyStatus {
	if len(units) == 0 {
		return PropertyStatusAvailable
	}

	var totalRentable, occupied int

	for _, unit := range units {
		// Skip inactive units from calculation
		if unit.Status == UnitStatusInactive {
			continue
		}

		totalRentable++

		// Count occupied units (rented, reserved, owner_occupied)
		if unit.Status == UnitStatusRented ||
			unit.Status == UnitStatusReserved ||
			unit.Status == UnitStatusOwnerOccupied {
			occupied++
		}
	}

	// If no rentable units, property is available
	if totalRentable == 0 {
		return PropertyStatusAvailable
	}

	// Determine status based on occupancy
	if occupied == 0 {
		return PropertyStatusAvailable
	} else if occupied == totalRentable {
		return PropertyStatusFullyRented
	} else {
		return PropertyStatusPartiallyRented
	}
}

// ValidatePropertyUnitStatusConsistency checks if property status is consistent with unit statuses
// Returns an error describing the inconsistency if found
func ValidatePropertyUnitStatusConsistency(property *Property, units []Unit) error {
	// Non-rental statuses don't need unit consistency
	if !property.PropertyStatus.IsRentalStatus() {
		// However, sold/inactive properties shouldn't have rented units
		if property.PropertyStatus == PropertyStatusSold || property.PropertyStatus == PropertyStatusInactive {
			for _, unit := range units {
				if unit.Status == UnitStatusRented {
					return domain.NewDomainError("invalid_state",
						fmt.Sprintf("property status is %s but unit %s is rented", property.PropertyStatus, unit.UnitNumber))
				}
			}
		}
		return nil
	}

	expectedStatus := CalculatePropertyStatusFromUnits(units)

	// Allow legacy "rented" to match "fully_rented"
	currentStatus := property.PropertyStatus
	if currentStatus == PropertyStatusRented {
		currentStatus = PropertyStatusFullyRented
	}

	if currentStatus != expectedStatus {
		return domain.NewDomainError("inconsistent_status",
			fmt.Sprintf("property status %s is inconsistent with unit statuses; expected %s", property.PropertyStatus, expectedStatus))
	}

	return nil
}

// UpdateCharacteristics updates the property characteristics
func (p *Property) UpdateCharacteristics(characteristics PropertyCharacteristics) error {
	if characteristics.TotalArea <= 0 {
		return domain.NewValidationError("total_area", "total area must be greater than 0")
	}

	p.Characteristics = characteristics
	p.IncrementVersion()

	// Emit domain event
	p.AddEvent(NewPropertyCharacteristicsUpdatedEvent(p.ID, p.TenantID, characteristics))

	return nil
}

// AddDocument adds a document to the property
func (p *Property) AddDocument(documentType DocumentType, title, fileName, fileURL string, uploadedBy domain.ID) (*PropertyDocument, error) {
	if title == "" {
		return nil, domain.NewValidationError("title", "document title is required")
	}

	if fileName == "" {
		return nil, domain.NewValidationError("file_name", "file name is required")
	}

	if fileURL == "" {
		return nil, domain.NewValidationError("file_url", "file URL is required")
	}

	document := &PropertyDocument{
		Entity:       domain.NewEntity(domain.NewID(), p.TenantID, uploadedBy),
		PropertyID:   p.ID,
		DocumentType: documentType,
		Title:        title,
		FileName:     fileName,
		FileURL:      fileURL,
		UploadedBy:   uploadedBy,
		IsVerified:   false,
	}

	p.Documents = append(p.Documents, *document)
	p.IncrementVersion()

	// Emit domain event
	p.AddEvent(NewPropertyDocumentUploadedEvent(p.ID, p.TenantID, document.ID, documentType, title))

	return document, nil
}

// AddImage adds an image to the property
func (p *Property) AddImage(imageType ImageType, title, fileName, imageURL string, uploadedBy domain.ID) (*PropertyImage, error) {
	if fileName == "" {
		return nil, domain.NewValidationError("file_name", "file name is required")
	}

	if imageURL == "" {
		return nil, domain.NewValidationError("image_url", "image URL is required")
	}

	image := &PropertyImage{
		Entity:     domain.NewEntity(domain.NewID(), p.TenantID, uploadedBy),
		PropertyID: p.ID,
		ImageType:  imageType,
		Title:      title,
		FileName:   fileName,
		ImageURL:   imageURL,
		UploadedBy: uploadedBy,
		SortOrder:  len(p.Images),
	}

	// If this is the first image, make it primary
	if len(p.Images) == 0 {
		image.IsPrimary = true
	}

	p.Images = append(p.Images, *image)
	p.IncrementVersion()

	// Emit domain event
	p.AddEvent(NewPropertyImageAddedEvent(p.ID, p.TenantID, image.ID, imageType, title))

	return image, nil
}

// SetPrimaryImage sets an image as the primary image
func (p *Property) SetPrimaryImage(imageID domain.ID) error {
	var found bool

	// Remove primary flag from all images and set it for the specified image
	for i := range p.Images {
		if p.Images[i].ID == imageID {
			p.Images[i].IsPrimary = true
			found = true
		} else {
			p.Images[i].IsPrimary = false
		}
	}

	if !found {
		return domain.NewDomainError("image_not_found", "image not found in property")
	}

	p.IncrementVersion()
	return nil
}

// TransferOwnership transfers the property to a new owner
func (p *Property) TransferOwnership(newOwnerID, transferredBy domain.ID, reason string) error {
	if newOwnerID.IsEmpty() {
		return domain.NewValidationError("new_owner_id", "new owner ID is required")
	}

	if p.OwnerID == newOwnerID {
		return domain.NewDomainError("ownership_unchanged", "property is already owned by this owner")
	}

	oldOwnerID := p.OwnerID
	p.OwnerID = newOwnerID
	p.IncrementVersion()

	// Emit domain event
	p.AddEvent(NewPropertyOwnershipTransferredEvent(p.ID, p.TenantID, oldOwnerID, newOwnerID, transferredBy, reason))

	return nil
}

// CanBeRented returns true if the property can be rented
func (p *Property) CanBeRented() bool {
	return p.PropertyStatus == PropertyStatusAvailable
}

// CanBeSold returns true if the property can be sold
func (p *Property) CanBeSold() bool {
	return p.PropertyStatus == PropertyStatusAvailable || p.PropertyStatus == PropertyStatusRented
}

// IsAvailable returns true if the property is available
func (p *Property) IsAvailable() bool {
	return p.PropertyStatus == PropertyStatusAvailable
}

// GetPrimaryImage returns the primary image of the property
func (p *Property) GetPrimaryImage() *PropertyImage {
	for _, image := range p.Images {
		if image.IsPrimary {
			return &image
		}
	}
	if len(p.Images) > 0 {
		return &p.Images[0]
	}
	return nil
}

// TableName returns the table name for GORM
func (Property) TableName() string {
	return "property.properties"
}

// TableName returns the table name for GORM
func (PropertyDocument) TableName() string {
	return "property.property_documents"
}

// TableName returns the table name for GORM
func (PropertyImage) TableName() string {
	return "property.property_images"
}
