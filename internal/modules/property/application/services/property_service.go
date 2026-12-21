package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"maagi/internal/modules/property/application/interfaces"
	propertyDomain "maagi/internal/modules/property/domain"
	reportingServices "maagi/internal/modules/reporting/application/services"
	"maagi/internal/shared/domain"
)

var (
	ErrPropertyNotFound        = errors.New("property not found")
	ErrPropertyAlreadyExists   = errors.New("property already exists")
	ErrInvalidPropertyData     = errors.New("invalid property data")
	ErrUnauthorizedAccess      = errors.New("unauthorized access to property")
	ErrPropertyCannotBeDeleted = errors.New("property cannot be deleted")
)

type PropertyService struct {
	propertyRepo        interfaces.PropertyRepository
	unitRepo            propertyDomain.UnitRepository
	propertyCodeService *PropertyCodeService
	kpiTracker          *reportingServices.KPITrackerService
	currencyResolver    CurrencyResolver
	ownerRevenueReader  OwnerRevenueReader
	quotaChecker        QuotaChecker
}

// QuotaChecker enforces the tenant's subscription-plan count quota at property
// create. It is a driver-free port satisfied by an adapter over the shared
// EntitlementService (wired in bootstrap). Optional / nil-safe — when unset,
// property creation is not plan-gated (fail-open; RBAC still governs the route).
type QuotaChecker interface {
	// WithinQuota reports whether currentCount is below the tenant's cap for
	// quotaKey (unlimited caps always pass); err is for infrastructural failures.
	WithinQuota(ctx context.Context, tenantID domain.ID, quotaKey string, currentCount int64) (ok bool, err error)
}

// SetQuotaChecker wires the subscription-plan quota enforcer. Optional; nil-safe.
func (s *PropertyService) SetQuotaChecker(q QuotaChecker) {
	s.quotaChecker = q
}

// OwnerRevenueReader resolves an owner's expected monthly rental revenue from
// the rental module (the sum of active-lease monthly rent across a set of
// properties). It is a cross-module read port: the property module owns the
// interface (primitive types only, no rental import), and bootstrap wires a
// rental-backed adapter. Optional / nil-safe — when unset, monthly revenue
// reports 0 (the pre-fix behaviour) rather than failing.
type OwnerRevenueReader interface {
	// MonthlyRentForProperties returns the summed monthly rent (minor units, in
	// the tenant's currency) of the ongoing leases on the given properties.
	MonthlyRentForProperties(ctx context.Context, tenantID domain.ID, propertyIDs []domain.ID) (int64, error)
}

// SetOwnerRevenueReader wires the cross-module owner-revenue reader used by
// GetPropertyOwnerStats. Optional; nil-safe (monthly revenue stays 0 when unset).
func (s *PropertyService) SetOwnerRevenueReader(r OwnerRevenueReader) {
	s.ownerRevenueReader = r
}

// Request/Response DTOs
type CreatePropertyRequest struct {
	Title           string                                 `json:"title" binding:"required"`
	Description     string                                 `json:"description"`
	PropertyType    propertyDomain.PropertyType            `json:"property_type" binding:"required"`
	Address         domain.Address                         `json:"address" binding:"required"`
	City            string                                 `json:"city"` // required unless status is draft
	Neighborhood    string                                 `json:"neighborhood"`
	Region          string                                 `json:"region"`
	Country         string                                 `json:"country" binding:"required"`
	GPS             *propertyDomain.GPSCoordinates         `json:"gps,omitempty"`
	Characteristics propertyDomain.PropertyCharacteristics `json:"characteristics"`
	OwnerID         domain.ID                              `json:"owner_id"` // Optional for unit_ownership model and for a draft
	// ManagerID is the property manager (a user of the agency).
	ManagerID *domain.ID `json:"manager_id,omitempty"`
	PurchasePrice   *domain.Money                          `json:"purchase_price,omitempty"`
	CurrentValue    *domain.Money                          `json:"current_value,omitempty"`
	LegalInfo       propertyDomain.PropertyLegalInfo       `json:"legal_info"`

	// Flexible address fields
	Municipality       string                 `json:"municipality,omitempty"`
	Department         string                 `json:"department,omitempty"`
	District           string                 `json:"district,omitempty"`
	Estate             string                 `json:"estate,omitempty"`
	LotNumber          string                 `json:"lot_number,omitempty"`
	Section            string                 `json:"section,omitempty"`
	Parcel             string                 `json:"parcel,omitempty"`
	Block              string                 `json:"block,omitempty"`
	LandRegistryRef    string                 `json:"land_registry_ref,omitempty"`
	AddressDescription string                 `json:"address_description,omitempty"`
	PlusCode           string                 `json:"plus_code,omitempty"`
	What3Words         string                 `json:"what3words,omitempty"`
	Landmark           string                 `json:"landmark,omitempty"`
	VirtualTourURL     string                 `json:"virtual_tour_url,omitempty"`
	ImportMetadata     map[string]interface{} `json:"import_metadata,omitempty"`

	// Multi-unit property fields
	IsMultiUnit    bool   `json:"is_multi_unit,omitempty"`
	OwnershipModel string `json:"ownership_model,omitempty"` // single_owner, co_ownership, unit_ownership

	// Optional status (defaults to "available" if empty). "draft" saves the
	// property without an owner or a city.
	Status propertyDomain.PropertyStatus `json:"status,omitempty"`
}

// AddressPatch carries the fields of an address update. Only the fields sent
// change: the others keep their stored value (a PUT with just "street" no
// longer wipes district, postal_code, latitude or longitude).
type AddressPatch struct {
	Street     *string  `json:"street,omitempty"`
	City       *string  `json:"city,omitempty"`
	District   *string  `json:"district,omitempty"`
	PostalCode *string  `json:"postal_code,omitempty"`
	Country    *string  `json:"country,omitempty"`
	Latitude   *float64 `json:"latitude,omitempty"`
	Longitude  *float64 `json:"longitude,omitempty"`
}

// FullAddressPatch is a patch that sets every field of addr (a full replace,
// for callers that always send the whole address).
func FullAddressPatch(addr domain.Address) *AddressPatch {
	return &AddressPatch{
		Street: &addr.Street, City: &addr.City, District: &addr.District, PostalCode: &addr.PostalCode,
		Country: &addr.Country, Latitude: &addr.Latitude, Longitude: &addr.Longitude,
	}
}

// ApplyTo merges the patch into addr.
func (a *AddressPatch) ApplyTo(addr *domain.Address) {
	if a.Street != nil {
		addr.Street = *a.Street
	}
	if a.City != nil {
		addr.City = *a.City
	}
	if a.District != nil {
		addr.District = *a.District
	}
	if a.PostalCode != nil {
		addr.PostalCode = *a.PostalCode
	}
	if a.Country != nil {
		addr.Country = *a.Country
	}
	if a.Latitude != nil {
		addr.Latitude = *a.Latitude
	}
	if a.Longitude != nil {
		addr.Longitude = *a.Longitude
	}
}

type UpdatePropertyRequest struct {
	Title           *string                                 `json:"title,omitempty"`
	Description     *string                                 `json:"description,omitempty"`
	Address         *AddressPatch                           `json:"address,omitempty"`
	// ManagerID assigns the property manager (a user of the agency).
	ManagerID *domain.ID `json:"manager_id,omitempty"`
	City            *string                                 `json:"city,omitempty"`
	Neighborhood    *string                                 `json:"neighborhood,omitempty"`
	Region          *string                                 `json:"region,omitempty"`
	Country         *string                                 `json:"country,omitempty"`
	GPS             *propertyDomain.GPSCoordinates          `json:"gps,omitempty"`
	Characteristics *propertyDomain.PropertyCharacteristics `json:"characteristics,omitempty"`
	CurrentValue    *domain.Money                           `json:"current_value,omitempty"`
	LegalInfo       *propertyDomain.PropertyLegalInfo       `json:"legal_info,omitempty"`

	// Flexible address fields
	Municipality       *string `json:"municipality,omitempty"`
	Department         *string `json:"department,omitempty"`
	District           *string `json:"district,omitempty"`
	Estate             *string `json:"estate,omitempty"`
	LotNumber          *string `json:"lot_number,omitempty"`
	Section            *string `json:"section,omitempty"`
	Parcel             *string `json:"parcel,omitempty"`
	Block              *string `json:"block,omitempty"`
	LandRegistryRef    *string `json:"land_registry_ref,omitempty"`
	AddressDescription *string `json:"address_description,omitempty"`
	PlusCode           *string `json:"plus_code,omitempty"`
	What3Words         *string `json:"what3words,omitempty"`
	Landmark           *string `json:"landmark,omitempty"`
	VirtualTourURL     *string `json:"virtual_tour_url,omitempty"`
}

type PropertyResponse struct {
	Property *propertyDomain.Property `json:"property"`
}

type PropertiesResponse struct {
	Properties []*propertyDomain.Property `json:"properties"`
	Total      int64                      `json:"total"`
	Page       int                        `json:"page"`
	PageSize   int                        `json:"page_size"`
}

type AddDocumentRequest struct {
	DocumentType propertyDomain.DocumentType `json:"document_type" binding:"required"`
	Title        string                      `json:"title" binding:"required"`
	FileName     string                      `json:"file_name" binding:"required"`
	FileURL      string                      `json:"file_url" binding:"required"`
	FileSize     int64                       `json:"file_size"`
	MimeType     string                      `json:"mime_type"`
}

type AddImageRequest struct {
	ImageType    propertyDomain.ImageType `json:"image_type" binding:"required"`
	Title        string                   `json:"title"`
	Description  string                   `json:"description"`
	FileName     string                   `json:"file_name" binding:"required"`
	ImageURL     string                   `json:"image_url" binding:"required"`
	ThumbnailURL string                   `json:"thumbnail_url"`
	Width        int                      `json:"width"`
	Height       int                      `json:"height"`
	FileSize     int64                    `json:"file_size"`
	FileID       *domain.ID               `json:"file_id,omitempty"`
}

func NewPropertyService(propertyRepo interfaces.PropertyRepository, kpiTracker *reportingServices.KPITrackerService, currencyResolver CurrencyResolver) *PropertyService {
	if currencyResolver == nil {
		panic("services.NewPropertyService: currencyResolver is required")
	}
	return &PropertyService{
		propertyRepo:     propertyRepo,
		kpiTracker:       kpiTracker,
		currencyResolver: currencyResolver,
	}
}

// NewPropertyServiceWithCodeService creates a property service with property code service
func NewPropertyServiceWithCodeService(propertyRepo interfaces.PropertyRepository, propertyCodeService *PropertyCodeService, kpiTracker *reportingServices.KPITrackerService, currencyResolver CurrencyResolver) *PropertyService {
	if currencyResolver == nil {
		panic("services.NewPropertyServiceWithCodeService: currencyResolver is required")
	}
	return &PropertyService{
		propertyRepo:        propertyRepo,
		kpiTracker:          kpiTracker,
		propertyCodeService: propertyCodeService,
		currencyResolver:    currencyResolver,
	}
}

// NewPropertyServiceFull creates a property service with all dependencies including unit repository
func NewPropertyServiceFull(propertyRepo interfaces.PropertyRepository, unitRepo propertyDomain.UnitRepository, propertyCodeService *PropertyCodeService, kpiTracker *reportingServices.KPITrackerService, currencyResolver CurrencyResolver) *PropertyService {
	if currencyResolver == nil {
		panic("services.NewPropertyServiceFull: currencyResolver is required")
	}
	return &PropertyService{
		propertyRepo:        propertyRepo,
		unitRepo:            unitRepo,
		propertyCodeService: propertyCodeService,
		kpiTracker:          kpiTracker,
		currencyResolver:    currencyResolver,
	}
}

// determineDefaultUnitType maps property types to their default unit types for auto-unit creation
// This is part of the "Everything is a Unit" model where all properties have at least one unit
func determineDefaultUnitType(propertyType propertyDomain.PropertyType) propertyDomain.UnitType {
	switch propertyType {
	case propertyDomain.PropertyTypeLand:
		return propertyDomain.UnitTypeLand
	case propertyDomain.PropertyTypeApartment:
		return propertyDomain.UnitTypeApartment
	case propertyDomain.PropertyTypeStudio:
		return propertyDomain.UnitTypeStudio
	case propertyDomain.PropertyTypeOffice:
		return propertyDomain.UnitTypeOffice
	case propertyDomain.PropertyTypeWarehouse:
		return propertyDomain.UnitTypeWarehouse
	case propertyDomain.PropertyTypeRetail:
		return propertyDomain.UnitTypeRetail
	case propertyDomain.PropertyTypeCommercial:
		return propertyDomain.UnitTypeCommercial
	default:
		// For houses, villas, residential, building, concession, venue, unknown
		// Use whole_property as the default unit type
		return propertyDomain.UnitTypeWholeProperty
	}
}

// CreateProperty creates a new property
func (s *PropertyService) CreateProperty(ctx context.Context, req CreatePropertyRequest, createdBy, tenantID domain.ID) (*PropertyResponse, error) {
	// Enforce the tenant's subscription-plan property cap before creating. Counts
	// the tenant's existing properties (FindByTenant returns the total) and rejects
	// at/over the cap with a 409-mapped domain error. Nil-safe: unset = not gated.
	if s.quotaChecker != nil {
		_, count, err := s.propertyRepo.FindByTenant(ctx, tenantID, 1, 0)
		if err != nil {
			return nil, fmt.Errorf("failed to count properties for quota check: %w", err)
		}
		ok, err := s.quotaChecker.WithinQuota(ctx, tenantID, "properties", count)
		if err != nil {
			return nil, fmt.Errorf("failed to check property quota: %w", err)
		}
		if !ok {
			return nil, propertyDomain.ErrQuotaExceeded
		}
	}

	// Determine ownership model (default to single_owner if not specified)
	ownershipModel := propertyDomain.OwnershipModelSingleOwner
	if req.OwnershipModel != "" {
		ownershipModel = propertyDomain.OwnershipModelFromString(req.OwnershipModel)
	}

	// Auto-set IsMultiUnit for property types that are inherently multi-unit (building, concession)
	isMultiUnit := req.IsMultiUnit
	if req.PropertyType.IsInherentlyMultiUnit() {
		isMultiUnit = true
	}

	// Create the property domain object using the new factory function that supports ownership model
	if req.Status != "" && !req.Status.IsValid() {
		return nil, domain.NewValidationError("status", "invalid property status: "+string(req.Status))
	}
	isDraft := req.Status == propertyDomain.PropertyStatusDraft
	newProperty := propertyDomain.NewPropertyWithOwnershipModel
	if isDraft {
		newProperty = propertyDomain.NewDraftProperty
	}
	property, err := newProperty(
		req.Title,
		req.Description,
		req.PropertyType,
		req.Address,
		req.OwnerID,
		createdBy,
		tenantID,
		isMultiUnit,
		ownershipModel,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create property: %w", err)
	}

	// Set additional fields
	if req.City != "" {
		property.City = req.City
	}
	if req.Neighborhood != "" {
		property.Neighborhood = req.Neighborhood
	}
	if req.Region != "" {
		property.Region = req.Region
	}
	if req.Country != "" {
		property.Country = req.Country
	}
	if req.GPS != nil {
		property.GPS = req.GPS
	}
	if req.PurchasePrice != nil {
		property.PurchasePrice = req.PurchasePrice
	}
	if req.CurrentValue != nil {
		property.CurrentValue = req.CurrentValue
	}

	// Set flexible address fields
	if req.Municipality != "" {
		property.Municipality = req.Municipality
	}
	if req.Department != "" {
		property.Department = req.Department
	}
	if req.District != "" {
		property.District = req.District
	}
	if req.Estate != "" {
		property.Estate = req.Estate
	}
	if req.LotNumber != "" {
		property.LotNumber = req.LotNumber
	}
	if req.Section != "" {
		property.Section = req.Section
	}
	if req.Parcel != "" {
		property.Parcel = req.Parcel
	}
	if req.Block != "" {
		property.Block = req.Block
	}
	if req.LandRegistryRef != "" {
		property.LandRegistryRef = req.LandRegistryRef
	}
	if req.AddressDescription != "" {
		property.AddressDescription = req.AddressDescription
	}
	if req.PlusCode != "" {
		property.PlusCode = req.PlusCode
	}
	if req.What3Words != "" {
		property.What3Words = req.What3Words
	}
	if req.Landmark != "" {
		property.Landmark = req.Landmark
	}
	if req.VirtualTourURL != "" {
		property.VirtualTourURL = req.VirtualTourURL
	}
	if req.ManagerID != nil {
		property.ManagerID = req.ManagerID
	}

	// Set multi-unit property flag
	if req.IsMultiUnit {
		property.IsMultiUnit = true
	}

	// Set status if provided (otherwise keeps domain default of "available")
	if req.Status != "" {
		property.PropertyStatus = req.Status
	}

	// Update characteristics if provided
	if req.Characteristics.TotalArea > 0 {
		if err := property.UpdateCharacteristics(req.Characteristics); err != nil {
			return nil, fmt.Errorf("failed to update characteristics: %w", err)
		}
	}

	// Set legal info
	property.LegalInfo = req.LegalInfo

	// Persist import metadata (e.g. legacy_property_id) from the request so that
	// legacy combo imports can look up properties by their legacy ID.
	if len(req.ImportMetadata) > 0 {
		metaJSON, err := json.Marshal(req.ImportMetadata)
		if err == nil {
			property.ImportMetadata = json.RawMessage(metaJSON)
		}
	}

	// Generate property code BEFORE saving to avoid database constraint issues
	if s.propertyCodeService != nil {
		fmt.Printf("Debug: Property code service is available, generating code for property BEFORE save\n")
		propertyCodeResponse, err := s.propertyCodeService.GeneratePropertyCodeV2(ctx, tenantID, property.ID)
		if err != nil {
			// Log the error but continue - we'll save without a code
			fmt.Printf("Warning: Failed to generate property code for property %s: %v\n", property.ID, err)
		} else {
			// Set the generated code in the property BEFORE saving
			fmt.Printf("Debug: Generated property code %s for property %s\n", propertyCodeResponse.Code, property.ID)
			propertyCodePtr := &propertyCodeResponse.Code
			versionInt := int(propertyCodeResponse.Version)
			versionPtr := &versionInt
			property.PropertyCode = propertyCodePtr
			property.PropertyCodeVersion = versionPtr
			fmt.Printf("Debug: Set property code and version before save\n")
		}
	} else {
		fmt.Printf("Debug: Property code service is NOT available\n")
	}

	// Save to repository with property code already set
	if err := s.propertyRepo.Create(ctx, property); err != nil {
		return nil, fmt.Errorf("failed to save property: %w", err)
	}

	fmt.Printf("Debug: Successfully saved property %s to database\n", property.ID)

	// Auto-create unit for non-multi-unit properties ("Everything is a Unit" model)
	// This ensures all properties have at least one unit for consistent lease management
	// Note: Use the computed isMultiUnit (not req.IsMultiUnit) to respect inherently multi-unit types
	if !isMultiUnit && s.unitRepo != nil {
		unitType := determineDefaultUnitType(req.PropertyType)
		unitNumber := "MAIN"
		if property.PropertyCode != nil && *property.PropertyCode != "" {
			unitNumber = *property.PropertyCode
		}

		unit := propertyDomain.NewUnit(tenantID, property.ID, unitNumber, unitType, createdBy)

		// Copy relevant characteristics from property to unit
		if req.Characteristics.TotalArea > 0 {
			totalArea := float64(req.Characteristics.TotalArea)
			unit.TotalArea = &totalArea
		}
		unit.Bedrooms = req.Characteristics.Bedrooms
		unit.Bathrooms = req.Characteristics.Bathrooms
		if req.Characteristics.Furnishing != "" {
			unit.Furnishing = req.Characteristics.Furnishing
		}

		// Save the auto-created unit
		if err := s.unitRepo.Save(ctx, unit); err != nil {
			// Log error but don't fail the property creation
			fmt.Printf("Warning: Failed to auto-create unit for property %s: %v\n", property.ID, err)
		} else {
			fmt.Printf("Debug: Auto-created unit %s for property %s (type: %s)\n", unit.ID, property.ID, unitType)
			// Update property's total_units count
			totalUnits := 1
			property.TotalUnits = &totalUnits
			if err := s.propertyRepo.Update(ctx, property); err != nil {
				fmt.Printf("Warning: Failed to update property total_units: %v\n", err)
			}
		}
	}

	// Track KPI change for real-time dashboard updates
	if s.kpiTracker != nil {
		if err := s.kpiTracker.TrackPropertyCount(ctx, tenantID, nil, "property_created"); err != nil {
			// Log error but don't fail the operation
			// TODO: Add proper logging when logger is available
		}
	}

	return &PropertyResponse{Property: property}, nil
}

// GetProperty retrieves a property by ID
func (s *PropertyService) GetProperty(ctx context.Context, propertyID, userID, tenantID domain.ID) (*PropertyResponse, error) {
	property, err := s.propertyRepo.FindByID(ctx, propertyID)
	if err != nil {
		return nil, ErrPropertyNotFound
	}

	// Check if user has access to this property (tenant isolation)
	if property.TenantID != tenantID {
		return nil, ErrUnauthorizedAccess
	}

	return &PropertyResponse{Property: property}, nil
}

// UpdateProperty updates an existing property
func (s *PropertyService) UpdateProperty(ctx context.Context, propertyID domain.ID, req UpdatePropertyRequest, userID, tenantID domain.ID) (*PropertyResponse, error) {
	property, err := s.propertyRepo.FindByID(ctx, propertyID)
	if err != nil {
		return nil, ErrPropertyNotFound
	}

	// Check tenant isolation
	if property.TenantID != tenantID {
		return nil, ErrUnauthorizedAccess
	}

	// Update basic details if provided
	if req.Title != nil || req.Description != nil {
		title := property.Title
		description := property.Description

		if req.Title != nil {
			title = *req.Title
		}
		if req.Description != nil {
			description = *req.Description
		}

		if err := property.UpdateDetails(title, description); err != nil {
			return nil, fmt.Errorf("failed to update details: %w", err)
		}
	}

	// Update other fields
	if req.City != nil {
		property.City = *req.City
	}
	if req.Neighborhood != nil {
		property.Neighborhood = *req.Neighborhood
	}
	if req.Region != nil {
		property.Region = *req.Region
	}
	if req.Country != nil {
		property.Country = *req.Country
	}
	if req.Address != nil {
		req.Address.ApplyTo(&property.Address)
	}
	if req.ManagerID != nil {
		property.ManagerID = req.ManagerID
	}
	if req.GPS != nil {
		property.GPS = req.GPS
	}
	if req.CurrentValue != nil {
		property.CurrentValue = req.CurrentValue
	}
	if req.LegalInfo != nil {
		property.LegalInfo = *req.LegalInfo
	}

	// Update flexible address fields
	if req.Municipality != nil {
		property.Municipality = *req.Municipality
	}
	if req.Department != nil {
		property.Department = *req.Department
	}
	if req.District != nil {
		property.District = *req.District
	}
	if req.Estate != nil {
		property.Estate = *req.Estate
	}
	if req.LotNumber != nil {
		property.LotNumber = *req.LotNumber
	}
	if req.Section != nil {
		property.Section = *req.Section
	}
	if req.Parcel != nil {
		property.Parcel = *req.Parcel
	}
	if req.Block != nil {
		property.Block = *req.Block
	}
	if req.LandRegistryRef != nil {
		property.LandRegistryRef = *req.LandRegistryRef
	}
	if req.AddressDescription != nil {
		property.AddressDescription = *req.AddressDescription
	}
	if req.PlusCode != nil {
		property.PlusCode = *req.PlusCode
	}
	if req.What3Words != nil {
		property.What3Words = *req.What3Words
	}
	if req.Landmark != nil {
		property.Landmark = *req.Landmark
	}
	if req.VirtualTourURL != nil {
		property.VirtualTourURL = *req.VirtualTourURL
	}

	// Update characteristics if provided
	if req.Characteristics != nil {
		if err := property.UpdateCharacteristics(*req.Characteristics); err != nil {
			return nil, fmt.Errorf("failed to update characteristics: %w", err)
		}
	}

	// Save changes
	if err := s.propertyRepo.Update(ctx, property); err != nil {
		return nil, fmt.Errorf("failed to update property: %w", err)
	}

	return &PropertyResponse{Property: property}, nil
}

// ChangePropertyStatus changes the status of a property
func (s *PropertyService) ChangePropertyStatus(ctx context.Context, propertyID domain.ID, status propertyDomain.PropertyStatus, reason string, userID, tenantID domain.ID) (*PropertyResponse, error) {
	property, err := s.propertyRepo.FindByID(ctx, propertyID)
	if err != nil {
		return nil, ErrPropertyNotFound
	}

	// Check tenant isolation
	if property.TenantID != tenantID {
		return nil, ErrUnauthorizedAccess
	}

	// Change status
	if err := property.ChangeStatus(status, reason); err != nil {
		return nil, fmt.Errorf("failed to change status: %w", err)
	}

	// Save changes
	if err := s.propertyRepo.Update(ctx, property); err != nil {
		return nil, fmt.Errorf("failed to update property: %w", err)
	}

	return &PropertyResponse{Property: property}, nil
}

// AddDocument adds a document to a property
func (s *PropertyService) AddDocument(ctx context.Context, propertyID domain.ID, req AddDocumentRequest, uploadedBy, tenantID domain.ID) (*PropertyResponse, error) {
	property, err := s.propertyRepo.FindByID(ctx, propertyID)
	if err != nil {
		return nil, ErrPropertyNotFound
	}

	// Check tenant isolation
	if property.TenantID != tenantID {
		return nil, ErrUnauthorizedAccess
	}

	// Add document
	_, err = property.AddDocument(req.DocumentType, req.Title, req.FileName, req.FileURL, uploadedBy)
	if err != nil {
		return nil, fmt.Errorf("failed to add document: %w", err)
	}

	// Save changes
	if err := s.propertyRepo.Update(ctx, property); err != nil {
		return nil, fmt.Errorf("failed to update property: %w", err)
	}

	return &PropertyResponse{Property: property}, nil
}

// AddImage adds an image to a property
func (s *PropertyService) AddImage(ctx context.Context, propertyID domain.ID, req AddImageRequest, uploadedBy, tenantID domain.ID) (*PropertyResponse, error) {
	property, err := s.propertyRepo.FindByID(ctx, propertyID)
	if err != nil {
		return nil, ErrPropertyNotFound
	}

	// Check tenant isolation
	if property.TenantID != tenantID {
		return nil, ErrUnauthorizedAccess
	}

	// Add image
	image, err := property.AddImage(req.ImageType, req.Title, req.FileName, req.ImageURL, uploadedBy)
	if err != nil {
		return nil, fmt.Errorf("failed to add image: %w", err)
	}

	// Set additional fields from the request that aren't part of the domain method signature
	if req.ThumbnailURL != "" {
		image.ThumbnailURL = req.ThumbnailURL
	}
	if req.FileSize > 0 {
		image.FileSize = req.FileSize
	}
	if req.Width > 0 {
		image.Width = req.Width
	}
	if req.Height > 0 {
		image.Height = req.Height
	}
	if req.Description != "" {
		image.Description = req.Description
	}
	if req.FileID != nil {
		image.FileID = req.FileID
	}
	// IsActive defaults to true for newly added images
	image.IsActive = true
	// Update the image in the property's slice (AddImage appended a copy)
	if len(property.Images) > 0 {
		property.Images[len(property.Images)-1] = *image
	}

	// Save changes
	if err := s.propertyRepo.Update(ctx, property); err != nil {
		return nil, fmt.Errorf("failed to update property: %w", err)
	}

	return &PropertyResponse{Property: property}, nil
}

// SetPrimaryImage sets an image as the primary image
func (s *PropertyService) SetPrimaryImage(ctx context.Context, propertyID, imageID domain.ID, userID, tenantID domain.ID) (*PropertyResponse, error) {
	property, err := s.propertyRepo.FindByID(ctx, propertyID)
	if err != nil {
		return nil, ErrPropertyNotFound
	}

	// Check tenant isolation
	if property.TenantID != tenantID {
		return nil, ErrUnauthorizedAccess
	}

	// Set primary image
	if err := property.SetPrimaryImage(imageID); err != nil {
		return nil, fmt.Errorf("failed to set primary image: %w", err)
	}

	// Save changes
	if err := s.propertyRepo.Update(ctx, property); err != nil {
		return nil, fmt.Errorf("failed to update property: %w", err)
	}

	return &PropertyResponse{Property: property}, nil
}

// RemoveImage soft-deletes a property image record by setting is_active = false.
// It returns the FileID associated with the image (if any) so the caller can
// schedule asynchronous S3 cleanup. The caller is responsible for the async cleanup.
func (s *PropertyService) RemoveImage(ctx context.Context, propertyID, imageID, userID, tenantID domain.ID) (*domain.ID, error) {
	property, err := s.propertyRepo.FindByID(ctx, propertyID)
	if err != nil {
		return nil, ErrPropertyNotFound
	}

	// Tenant isolation check
	if property.TenantID != tenantID {
		return nil, ErrUnauthorizedAccess
	}

	// Find the target image and soft-delete it
	var fileID *domain.ID
	found := false
	for i := range property.Images {
		if property.Images[i].ID == imageID {
			property.Images[i].IsActive = false
			fileID = property.Images[i].FileID
			found = true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("image not found on property")
	}

	if err := s.propertyRepo.Update(ctx, property); err != nil {
		return nil, fmt.Errorf("failed to update property: %w", err)
	}

	return fileID, nil
}

// TransferOwnership transfers property ownership
func (s *PropertyService) TransferOwnership(ctx context.Context, propertyID, newOwnerID domain.ID, reason string, transferredBy, tenantID domain.ID) (*PropertyResponse, error) {
	property, err := s.propertyRepo.FindByID(ctx, propertyID)
	if err != nil {
		return nil, ErrPropertyNotFound
	}

	// Check tenant isolation
	if property.TenantID != tenantID {
		return nil, ErrUnauthorizedAccess
	}

	// Transfer ownership
	if err := property.TransferOwnership(newOwnerID, transferredBy, reason); err != nil {
		return nil, fmt.Errorf("failed to transfer ownership: %w", err)
	}

	// Save changes
	if err := s.propertyRepo.Update(ctx, property); err != nil {
		return nil, fmt.Errorf("failed to update property: %w", err)
	}

	return &PropertyResponse{Property: property}, nil
}

// ListAllProperties returns ALL properties for the tenant, including
// inactive / terminated / sold ones that ListProperties hides by default.
// Required by the legacy-migration owners/properties export flow so that
// `legacy_owner_id`/`legacy_property_id` lookups still resolve for owners
// whose properties are all in a non-managed state. Operator-facing list
// views must continue to use ListProperties to keep terminated rows out
// of day-to-day UI clutter.
func (s *PropertyService) ListAllProperties(ctx context.Context, tenantID domain.ID, limit, offset int) (*PropertiesResponse, error) {
	properties, total, err := s.propertyRepo.FindByTenant(ctx, tenantID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list all properties: %w", err)
	}
	page := (offset / limit) + 1
	if limit == 0 {
		page = 1
	}
	return &PropertiesResponse{
		Properties: properties,
		Total:      total,
		Page:       page,
		PageSize:   limit,
	}, nil
}

// ListProperties lists properties with pagination and filtering
func (s *PropertyService) ListProperties(ctx context.Context, tenantID domain.ID, limit, offset int, statusFilter *propertyDomain.PropertyStatus, hasActiveEngagementType *string, hasAvailableUnit *bool) (*PropertiesResponse, error) {
	properties, total, err := s.propertyRepo.FindByTenantWithStatusFilter(ctx, tenantID, limit, offset, statusFilter, hasActiveEngagementType, hasAvailableUnit)
	if err != nil {
		return nil, fmt.Errorf("failed to list properties: %w", err)
	}

	page := (offset / limit) + 1
	if limit == 0 {
		page = 1
	}

	return &PropertiesResponse{
		Properties: properties,
		Total:      total,
		Page:       page,
		PageSize:   limit,
	}, nil
}

// ListPropertiesWithUnits lists properties with pagination, filtering, and optionally includes units
func (s *PropertyService) ListPropertiesWithUnits(ctx context.Context, tenantID domain.ID, limit, offset int, statusFilter *propertyDomain.PropertyStatus, includeUnits bool, hasActiveEngagementType *string, hasAvailableUnit *bool) (*PropertiesResponse, error) {
	properties, total, err := s.propertyRepo.FindByTenantWithStatusFilterAndOptions(ctx, tenantID, limit, offset, statusFilter, includeUnits, hasActiveEngagementType, hasAvailableUnit)
	if err != nil {
		return nil, fmt.Errorf("failed to list properties: %w", err)
	}

	page := (offset / limit) + 1
	if limit == 0 {
		page = 1
	}

	return &PropertiesResponse{
		Properties: properties,
		Total:      total,
		Page:       page,
		PageSize:   limit,
	}, nil
}

// ListPropertiesByOwner lists properties for a specific owner
func (s *PropertyService) ListPropertiesByOwner(ctx context.Context, ownerID, tenantID domain.ID, limit, offset int) (*PropertiesResponse, error) {
	properties, total, err := s.propertyRepo.FindByOwner(ctx, ownerID, tenantID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list properties by owner: %w", err)
	}

	page := (offset / limit) + 1
	if limit == 0 {
		page = 1
	}

	return &PropertiesResponse{
		Properties: properties,
		Total:      total,
		Page:       page,
		PageSize:   limit,
	}, nil
}

// ListPropertiesByOwnerWithUnits lists properties for a specific owner, optionally including units
func (s *PropertyService) ListPropertiesByOwnerWithUnits(ctx context.Context, ownerID, tenantID domain.ID, limit, offset int, includeUnits bool) (*PropertiesResponse, error) {
	properties, total, err := s.propertyRepo.FindByOwnerWithOptions(ctx, ownerID, tenantID, limit, offset, includeUnits)
	if err != nil {
		return nil, fmt.Errorf("failed to list properties by owner: %w", err)
	}

	page := (offset / limit) + 1
	if limit == 0 {
		page = 1
	}

	return &PropertiesResponse{
		Properties: properties,
		Total:      total,
		Page:       page,
		PageSize:   limit,
	}, nil
}

// SearchProperties searches properties based on criteria
func (s *PropertyService) SearchProperties(ctx context.Context, criteria propertyDomain.PropertySearchCriteria) (*PropertiesResponse, error) {
	properties, total, err := s.propertyRepo.SearchProperties(ctx, criteria)
	if err != nil {
		return nil, fmt.Errorf("failed to search properties: %w", err)
	}

	page := (criteria.Offset / criteria.Limit) + 1
	if criteria.Limit == 0 {
		page = 1
	}

	return &PropertiesResponse{
		Properties: properties,
		Total:      total,
		Page:       page,
		PageSize:   criteria.Limit,
	}, nil
}

// DeleteProperty soft deletes a property (changes status to inactive)
func (s *PropertyService) DeleteProperty(ctx context.Context, propertyID domain.ID, reason string, userID, tenantID domain.ID) error {
	property, err := s.propertyRepo.FindByID(ctx, propertyID)
	if err != nil {
		return ErrPropertyNotFound
	}

	// Check tenant isolation
	if property.TenantID != tenantID {
		return ErrUnauthorizedAccess
	}

	// Check if property can be deleted (not rented or sold)
	if property.PropertyStatus == propertyDomain.PropertyStatusRented || property.PropertyStatus == propertyDomain.PropertyStatusSold {
		return ErrPropertyCannotBeDeleted
	}

	// Change status to inactive instead of hard delete
	if err := property.ChangeStatus(propertyDomain.PropertyStatusInactive, reason); err != nil {
		return fmt.Errorf("failed to deactivate property: %w", err)
	}

	// Save changes
	if err := s.propertyRepo.Update(ctx, property); err != nil {
		return fmt.Errorf("failed to update property: %w", err)
	}

	// Track KPI change for real-time dashboard updates
	if s.kpiTracker != nil {
		if err := s.kpiTracker.TrackPropertyCount(ctx, tenantID, nil, "property_deleted"); err != nil {
			// Log error but don't fail the operation
			// TODO: Add proper logging when logger is available
		}
	}

	return nil
}

// PropertyStatusCounts is the tenant-wide property count breakdown by status.
type PropertyStatusCounts struct {
	Total    int64            `json:"total"`
	ByStatus map[string]int64 `json:"by_status"`
}

// GetPropertyStatusCounts returns tenant-wide property counts grouped by status.
// Total excludes inactive (soft-deleted) properties, matching the list endpoint.
func (s *PropertyService) GetPropertyStatusCounts(ctx context.Context, tenantID domain.ID) (*PropertyStatusCounts, error) {
	statuses := []propertyDomain.PropertyStatus{
		propertyDomain.PropertyStatusDraft,
		propertyDomain.PropertyStatusAvailable,
		propertyDomain.PropertyStatusPartiallyRented,
		propertyDomain.PropertyStatusFullyRented,
		propertyDomain.PropertyStatusRented,
		propertyDomain.PropertyStatusSold,
		propertyDomain.PropertyStatusUnderConstruction,
		propertyDomain.PropertyStatusMaintenance,
		propertyDomain.PropertyStatusTerminated,
	}
	counter, ok := s.propertyRepo.(interface {
		CountByStatus(ctx context.Context, status propertyDomain.PropertyStatus, tenantID domain.ID) (int64, error)
	})
	if !ok {
		return nil, fmt.Errorf("property repository does not support status counts")
	}
	out := &PropertyStatusCounts{ByStatus: make(map[string]int64, len(statuses))}
	for _, st := range statuses {
		n, err := counter.CountByStatus(ctx, st, tenantID)
		if err != nil {
			return nil, fmt.Errorf("failed to count %s properties: %w", st, err)
		}
		out.ByStatus[string(st)] = n
		out.Total += n
	}
	return out, nil
}

// GetPropertyOwnerStats returns comprehensive statistics for a property owner
// This includes property counts, unit occupancy, and financial summaries
func (s *PropertyService) GetPropertyOwnerStats(ctx context.Context, ownerID, tenantID domain.ID) (map[string]interface{}, error) {
	// Get all properties for this owner (use high limit to get all)
	properties, _, err := s.propertyRepo.FindByOwner(ctx, ownerID, tenantID, 1000, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get owner properties: %w", err)
	}

	// Separate managed (non-terminated/inactive) properties for operational stats
	var managedProps []*propertyDomain.Property
	for _, p := range properties {
		if p.PropertyStatus != propertyDomain.PropertyStatusTerminated &&
			p.PropertyStatus != propertyDomain.PropertyStatusInactive {
			managedProps = append(managedProps, p)
		}
	}

	// Total Properties = ALL properties (including terminated/inactive)
	totalProperties := len(properties)
	activeProperties := 0
	landProperties := 0
	var totalValue int64 = 0
	var monthlyRevenue int64 = 0

	// Collect managed property IDs for unit lookup and operational stats
	managedPropertyIDs := make([]domain.ID, 0, len(managedProps))
	for _, p := range managedProps {
		managedPropertyIDs = append(managedPropertyIDs, p.ID)

		// Count active properties (available or any rented status)
		if p.PropertyStatus == propertyDomain.PropertyStatusAvailable ||
			p.PropertyStatus == propertyDomain.PropertyStatusRented ||
			p.PropertyStatus == propertyDomain.PropertyStatusPartiallyRented ||
			p.PropertyStatus == propertyDomain.PropertyStatusFullyRented {
			activeProperties++
		}

		// Count land properties (for sale category)
		if p.PropertyType == propertyDomain.PropertyTypeLand {
			landProperties++
		}

		// Sum property values (all managed properties)
		if p.CurrentValue != nil {
			totalValue += p.CurrentValue.Amount
		}
		// Note: CurrentValue is the property VALUATION, not monthly rent.
		// Monthly revenue needs cross-module lease data — resolved below via the
		// OwnerRevenueReader port over the managed property IDs (#254).
	}

	// Monthly revenue = summed monthly rent of ongoing leases across the owner's
	// managed properties (cross-module read; see bug #254). Nil-safe: when the
	// reader is unwired, monthly revenue stays 0 (the pre-fix behaviour). A read
	// error is non-fatal — the rest of the stats still return, revenue reports 0.
	if s.ownerRevenueReader != nil && len(managedPropertyIDs) > 0 {
		if rev, err := s.ownerRevenueReader.MonthlyRentForProperties(ctx, tenantID, managedPropertyIDs); err == nil {
			monthlyRevenue = rev
		}
	}

	// Get unit statistics across managed properties only
	var totalUnits int64 = 0
	var rentedUnits int64 = 0
	occupiedProperties := 0

	if s.unitRepo != nil && len(managedPropertyIDs) > 0 {
		for _, propID := range managedPropertyIDs {
			propUnits, _ := s.unitRepo.CountByPropertyID(ctx, propID)
			propRented, _ := s.unitRepo.CountByPropertyIDAndStatus(ctx, propID, propertyDomain.UnitStatusRented)
			totalUnits += propUnits
			rentedUnits += propRented

			if propRented > 0 {
				occupiedProperties++
			}
		}
	}

	// Calculate occupancy rate from managed properties only
	var occupancyRate float64 = 0
	if totalUnits > 0 {
		occupancyRate = float64(rentedUnits) / float64(totalUnits) * 100
	}

	// For Rent / For Sale counts use managed properties only
	managedCount := len(managedProps)

	currency, err := s.currencyResolver.Resolve(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve default currency: %w", err)
	}

	return map[string]interface{}{
		"owner_id":            ownerID.String(),
		"total_properties":    totalProperties,
		"active_properties":   activeProperties,
		"occupied_properties": occupiedProperties,
		"total_units":         totalUnits,
		"rented_units":        rentedUnits,
		"available_units":     totalUnits - rentedUnits,
		"occupancy_rate":      occupancyRate,
		"for_sale_count":      landProperties,
		"for_rent_count":      managedCount - landProperties,
		"total_value":         totalValue,
		"monthly_revenue":     monthlyRevenue,
		"currency":            currency,
	}, nil
}

// ValidatePropertyCode validates a property code format
func (s *PropertyService) ValidatePropertyCode(ctx context.Context, propertyCode string) (*PropertyCodeValidationResponse, error) {
	if s.propertyCodeService == nil {
		return &PropertyCodeValidationResponse{
			Code:    propertyCode,
			IsValid: false,
			Errors:  []string{"Property code service not available"},
		}, nil
	}

	codeInfo := s.propertyCodeService.ValidatePropertyCode(propertyCode)

	formatName := "unknown"
	formatPattern := ""
	switch codeInfo.Version {
	case PropertyCodeFormatV1:
		formatName = "property_code_v1"
		formatPattern = "ABC-1X2Z"
	case PropertyCodeFormatV2:
		formatName = "property_code_v2"
		formatPattern = "ABC12-XY345-K"
	}

	details := &PropertyCodeDetails{
		TenantPrefix:     codeInfo.TenantPrefix,
		PropertySuffix:   codeInfo.PropertySuffix,
		Checksum:         codeInfo.Checksum,
		FormatName:       formatName,
		FormatPattern:    formatPattern,
		Length:           len(codeInfo.Code),
		SupportsChecksum: codeInfo.Version == PropertyCodeFormatV2,
	}

	if codeInfo.Version == PropertyCodeFormatV2 && codeInfo.Checksum != "" {
		checksumValid := codeInfo.IsValid
		details.ChecksumValid = &checksumValid
	}

	errors := []string{}
	if !codeInfo.IsValid {
		errors = append(errors, "Invalid property code format")
	}

	return &PropertyCodeValidationResponse{
		Code:           codeInfo.Code,
		IsValid:        codeInfo.IsValid,
		FormatDetected: codeInfo.FormatDetected,
		Version:        int(codeInfo.Version),
		Details:        details,
		Errors:         errors,
	}, nil
}

// FindPropertyByCode finds a property by its property code
func (s *PropertyService) FindPropertyByCode(ctx context.Context, propertyCode string) (*PropertyResponse, error) {
	// Clean up the property code
	cleanCode := strings.TrimSpace(propertyCode)
	if cleanCode == "" {
		return nil, fmt.Errorf("property code cannot be empty")
	}

	// Validate the property code format (but allow lookup even if checksum fails)
	// This is lenient to support codes imported from other systems
	validation, err := s.ValidatePropertyCode(ctx, cleanCode)
	if err != nil {
		// If validation fails, still try database lookup - it might be a custom format
		property, dbErr := s.propertyRepo.FindByPropertyCode(ctx, cleanCode)
		if dbErr != nil {
			return nil, ErrPropertyNotFound
		}
		return &PropertyResponse{Property: property}, nil
	}

	// If format is completely unrecognized, still try direct database lookup
	// This supports legacy codes or codes from external systems
	if !validation.FormatDetected {
		// Try direct database lookup as fallback
		property, dbErr := s.propertyRepo.FindByPropertyCode(ctx, cleanCode)
		if dbErr != nil {
			return nil, fmt.Errorf("property not found and invalid property code format: %v", validation.Errors)
		}
		return &PropertyResponse{Property: property}, nil
	}

	// Find property by code using repository
	property, err := s.propertyRepo.FindByPropertyCode(ctx, cleanCode)
	if err != nil {
		return nil, ErrPropertyNotFound
	}

	return &PropertyResponse{Property: property}, nil
}

// GeneratePropertyCode generates a new property code for a property
func (s *PropertyService) GeneratePropertyCode(ctx context.Context, tenantID, propertyID domain.ID) (*PropertyCodeResponse, error) {
	if s.propertyCodeService == nil {
		return nil, fmt.Errorf("property code service not available")
	}

	// Generate the property code
	codeInfo, err := s.propertyCodeService.GeneratePropertyCode(ctx, tenantID, propertyID)
	if err != nil {
		return nil, fmt.Errorf("failed to generate property code: %w", err)
	}

	// Fetch the property to update it with the generated code
	property, err := s.propertyRepo.FindByID(ctx, propertyID)
	if err != nil {
		return nil, fmt.Errorf("failed to find property: %w", err)
	}

	// Check tenant isolation
	if property.TenantID != tenantID {
		return nil, fmt.Errorf("unauthorized access to property")
	}

	// Update property with generated code and version
	propertyCodePtr := &codeInfo.Code
	versionInt := int(codeInfo.Version)
	versionPtr := &versionInt
	property.PropertyCode = propertyCodePtr
	property.PropertyCodeVersion = versionPtr

	// Save the updated property to database
	if err := s.propertyRepo.Update(ctx, property); err != nil {
		return nil, fmt.Errorf("failed to save property code to database: %w", err)
	}

	details := &PropertyCodeDetails{
		TenantPrefix:     codeInfo.TenantPrefix,
		PropertySuffix:   codeInfo.PropertySuffix,
		Checksum:         codeInfo.Checksum,
		FormatName:       fmt.Sprintf("property_code_v%d", int(codeInfo.Version)),
		FormatPattern:    getFormatPattern(codeInfo.Version),
		Length:           len(codeInfo.Code),
		SupportsChecksum: codeInfo.Version == PropertyCodeFormatV2,
	}

	if codeInfo.Version == PropertyCodeFormatV2 && codeInfo.Checksum != "" {
		checksumValid := true
		details.ChecksumValid = &checksumValid
	}

	return &PropertyCodeResponse{
		PropertyID:       propertyID.String(),
		PropertyCode:     codeInfo.Code,
		Version:          int(codeInfo.Version),
		GeneratedAt:      fmt.Sprintf("%d", time.Now().Unix()),
		Details:          details,
		GenerationMethod: "standard",
	}, nil
}

// Helper function to get format pattern
func getFormatPattern(version PropertyCodeFormat) string {
	switch version {
	case PropertyCodeFormatV1:
		return "ABC-1X2Z"
	case PropertyCodeFormatV2:
		return "ABC12-XY345-K"
	default:
		return "unknown"
	}
}
