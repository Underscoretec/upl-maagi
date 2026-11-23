package processors

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	importDomain "maagi/internal/modules/import/domain"
	ownerServices "maagi/internal/modules/owner/application/services"
	propertyDomain "maagi/internal/modules/property/domain"
	propertyServices "maagi/internal/modules/property/application/services"
	"maagi/internal/shared/domain"
)

// PropertyWithUnitsOwnerServiceProvider provides access to owner service for lookups
type PropertyWithUnitsOwnerServiceProvider func() *ownerServices.OwnerService

// PropertyWithUnitsImportProcessor implements ImportProcessor for importing
// multi-unit properties with their units in a single CSV file.
// Each row represents a unit, and properties are automatically grouped.
type PropertyWithUnitsImportProcessor struct {
	propertyService      *propertyServices.PropertyService
	unitService          *propertyServices.UnitService
	ownerServiceProvider PropertyWithUnitsOwnerServiceProvider
}

// NewPropertyWithUnitsImportProcessor creates a new processor
func NewPropertyWithUnitsImportProcessor(
	propertyService *propertyServices.PropertyService,
	unitService *propertyServices.UnitService,
) *PropertyWithUnitsImportProcessor {
	return &PropertyWithUnitsImportProcessor{
		propertyService: propertyService,
		unitService:     unitService,
	}
}

// NewPropertyWithUnitsImportProcessorWithOwnerLookup creates a processor with owner lookup support
func NewPropertyWithUnitsImportProcessorWithOwnerLookup(
	propertyService *propertyServices.PropertyService,
	unitService *propertyServices.UnitService,
	ownerServiceProvider PropertyWithUnitsOwnerServiceProvider,
) *PropertyWithUnitsImportProcessor {
	return &PropertyWithUnitsImportProcessor{
		propertyService:      propertyService,
		unitService:          unitService,
		ownerServiceProvider: ownerServiceProvider,
	}
}

// getOwnerService returns the owner service for lookups
func (p *PropertyWithUnitsImportProcessor) getOwnerService() *ownerServices.OwnerService {
	if p.ownerServiceProvider != nil {
		return p.ownerServiceProvider()
	}
	return nil
}

// GetEntityType returns the entity type this processor handles
func (p *PropertyWithUnitsImportProcessor) GetEntityType() importDomain.EntityType {
	return importDomain.EntityTypePropertyWithUnits
}

// GetTemplate returns the import template for properties with units
func (p *PropertyWithUnitsImportProcessor) GetTemplate() *importDomain.ProcessorTemplate {
	return &importDomain.ProcessorTemplate{
		EntityType:  importDomain.EntityTypePropertyWithUnits,
		DisplayName: "Multi-Unit Properties",
		Description: "Import multi-unit properties (apartment buildings, condos) with their units. Each row represents a unit, and properties are grouped by title and address.",
		Fields: []importDomain.TemplateField{
			// Property identification fields
			{
				Name:        "property_title",
				DisplayName: "Property Title",
				Required:    true,
				DataType:    "string",
				Description: "Building or property name (used to group units)",
				Example:     "Sunset Apartments",
			},
			{
				Name:        "property_type",
				DisplayName: "Property Type",
				Required:    true,
				DataType:    "string",
				Description: "Type of property",
				Example:     "apartment",
				Validation: &importDomain.FieldValidation{
					AllowedValues: []string{"apartment", "condo", "townhouse", "mixed_use", "commercial"},
				},
			},
			{
				Name:        "owner_id",
				DisplayName: "Property Owner ID",
				Required:    false,
				DataType:    "uuid",
				Description: "UUID of the building/property owner (provide owner_id, owner_code, or owner_email)",
				Example:     "550e8400-e29b-41d4-a716-446655440000",
			},
			{
				Name:        "owner_code",
				DisplayName: "Owner Code",
				Required:    false,
				DataType:    "string",
				Description: "Human-readable owner code for lookup (alternative to owner_id, format: P-XXXXX)",
				Example:     "P-A3B5C",
			},
			{
				Name:        "owner_email",
				DisplayName: "Owner Email",
				Required:    false,
				DataType:    "email",
				Description: "Owner email for lookup (alternative to owner_id/owner_code)",
				Example:     "owner@example.com",
			},
			// Property address fields
			{
				Name:        "property_street",
				DisplayName: "Street Address",
				Required:    true,
				DataType:    "string",
				Description: "Street address of the property",
				Example:     "123 Main Street",
			},
			{
				Name:        "property_city",
				DisplayName: "City",
				Required:    true,
				DataType:    "string",
				Description: "City where property is located",
				Example:     "Dakar",
			},
			{
				Name:        "property_country",
				DisplayName: "Country",
				Required:    true,
				DataType:    "string",
				Description: "Country where property is located",
				Example:     "Senegal",
			},
			{
				Name:        "property_postal_code",
				DisplayName: "Postal Code",
				Required:    false,
				DataType:    "string",
				Description: "Postal/ZIP code",
				Example:     "10200",
			},
			{
				Name:        "property_district",
				DisplayName: "District",
				Required:    false,
				DataType:    "string",
				Description: "District or neighborhood area",
				Example:     "Plateau",
			},
			// Unit fields
			{
				Name:        "unit_number",
				DisplayName: "Unit Number",
				Required:    true,
				DataType:    "string",
				Description: "Unique unit identifier within the property (e.g., A1, 101, G-A)",
				Example:     "A101",
			},
			{
				Name:        "unit_type",
				DisplayName: "Unit Type",
				Required:    true,
				DataType:    "string",
				Description: "Type of unit",
				Example:     "apartment",
				Validation: &importDomain.FieldValidation{
					AllowedValues: []string{"apartment", "studio", "penthouse", "loft", "duplex", "retail", "office", "warehouse", "parking", "storage", "commercial"},
				},
			},
			{
				Name:        "floor_number",
				DisplayName: "Floor Number",
				Required:    false,
				DataType:    "number",
				Description: "Floor number where unit is located",
				Example:     "3",
			},
			{
				Name:        "bedrooms",
				DisplayName: "Bedrooms",
				Required:    false,
				DataType:    "number",
				Description: "Number of bedrooms",
				Example:     "2",
			},
			{
				Name:        "bathrooms",
				DisplayName: "Bathrooms",
				Required:    false,
				DataType:    "number",
				Description: "Number of bathrooms",
				Example:     "1",
			},
			{
				Name:        "total_area",
				DisplayName: "Total Area (m²)",
				Required:    false,
				DataType:    "number",
				Description: "Total area in square meters",
				Example:     "75.5",
			},
			{
				Name:        "furnishing",
				DisplayName: "Furnishing",
				Required:    false,
				DataType:    "string",
				Description: "Furnishing status",
				Example:     "furnished",
				Validation: &importDomain.FieldValidation{
					AllowedValues: []string{"unfurnished", "partially_furnished", "furnished"},
				},
			},
			{
				Name:        "unit_status",
				DisplayName: "Unit Status",
				Required:    false,
				DataType:    "string",
				Description: "Current status of the unit (defaults to available)",
				Example:     "available",
				Validation: &importDomain.FieldValidation{
					AllowedValues: []string{"available", "rented", "owner_occupied", "maintenance", "renovation", "reserved", "inactive"},
				},
			},
			{
				Name:        "market_rent_amount",
				DisplayName: "Market Rent Amount",
				Required:    false,
				DataType:    "number",
				Description: "Expected market rent amount",
				Example:     "150000",
			},
			{
				Name:        "market_rent_currency",
				DisplayName: "Market Rent Currency",
				Required:    false,
				DataType:    "string",
				Description: "Currency for market rent (defaults to XOF)",
				Example:     "XOF",
			},
			{
				Name:        "unit_owner_id",
				DisplayName: "Unit Owner ID",
				Required:    false,
				DataType:    "uuid",
				Description: "UUID of unit owner for condo model (provide unit_owner_id, unit_owner_code, or unit_owner_email)",
				Example:     "550e8400-e29b-41d4-a716-446655440001",
			},
			{
				Name:        "unit_owner_code",
				DisplayName: "Unit Owner Code",
				Required:    false,
				DataType:    "string",
				Description: "Human-readable owner code for unit owner lookup (format: P-XXXXX)",
				Example:     "P-XY789",
			},
			{
				Name:        "unit_owner_email",
				DisplayName: "Unit Owner Email",
				Required:    false,
				DataType:    "email",
				Description: "Unit owner email for lookup",
				Example:     "unit.owner@example.com",
			},
			{
				Name:        "description",
				DisplayName: "Unit Description",
				Required:    false,
				DataType:    "string",
				Description: "Description of the unit",
				Example:     "Corner unit with balcony and sea view",
			},
		},
		SampleData: []map[string]string{
			{
				"property_title":       "Sunset Apartments",
				"property_type":        "apartment",
				"owner_id":             "550e8400-e29b-41d4-a716-446655440000",
				"property_street":      "123 Ocean Drive",
				"property_city":        "Dakar",
				"property_country":     "Senegal",
				"property_postal_code": "10200",
				"property_district":    "Plateau",
				"unit_number":          "A101",
				"unit_type":            "apartment",
				"floor_number":         "1",
				"bedrooms":             "2",
				"bathrooms":            "1",
				"total_area":           "75.5",
				"furnishing":           "unfurnished",
				"unit_status":          "available",
				"market_rent_amount":   "150000",
				"market_rent_currency": "XOF",
				"description":          "Corner unit with balcony",
			},
			{
				"property_title":       "Sunset Apartments",
				"property_type":        "apartment",
				"owner_id":             "550e8400-e29b-41d4-a716-446655440000",
				"property_street":      "123 Ocean Drive",
				"property_city":        "Dakar",
				"property_country":     "Senegal",
				"property_postal_code": "10200",
				"property_district":    "Plateau",
				"unit_number":          "A102",
				"unit_type":            "studio",
				"floor_number":         "1",
				"bedrooms":             "0",
				"bathrooms":            "1",
				"total_area":           "35.0",
				"furnishing":           "furnished",
				"unit_status":          "rented",
				"market_rent_amount":   "80000",
				"market_rent_currency": "XOF",
				"description":          "Compact studio near entrance",
			},
			{
				"property_title":       "Downtown Business Center",
				"property_type":        "mixed_use",
				"owner_id":             "550e8400-e29b-41d4-a716-446655440002",
				"property_street":      "456 Commerce Ave",
				"property_city":        "Dakar",
				"property_country":     "Senegal",
				"property_postal_code": "10100",
				"property_district":    "CBD",
				"unit_number":          "G-A",
				"unit_type":            "retail",
				"floor_number":         "0",
				"bedrooms":             "0",
				"bathrooms":            "1",
				"total_area":           "120.0",
				"furnishing":           "unfurnished",
				"unit_status":          "available",
				"market_rent_amount":   "500000",
				"market_rent_currency": "XOF",
				"description":          "Ground floor retail space with street access",
			},
		},
		SupportedFormats: []string{"csv"},
	}
}

// ValidateRecord validates a single property+unit record
func (p *PropertyWithUnitsImportProcessor) ValidateRecord(ctx context.Context, record map[string]string) []importDomain.ValidationError {
	var errors []importDomain.ValidationError

	// Validate required property fields (excluding owner_id which has alternatives)
	requiredPropertyFields := []string{"property_title", "property_type", "property_street", "property_city", "property_country"}
	for _, field := range requiredPropertyFields {
		if strings.TrimSpace(record[field]) == "" {
			errors = append(errors, importDomain.ValidationError{
				Column:  field,
				Message: fmt.Sprintf("%s is required", field),
			})
		}
	}

	// Validate required unit fields
	requiredUnitFields := []string{"unit_number", "unit_type"}
	for _, field := range requiredUnitFields {
		if strings.TrimSpace(record[field]) == "" {
			errors = append(errors, importDomain.ValidationError{
				Column:  field,
				Message: fmt.Sprintf("%s is required", field),
			})
		}
	}

	// Validate owner identifier - at least one of: owner_id, owner_code, or owner_email
	ownerID := strings.TrimSpace(record["owner_id"])
	ownerCode := strings.TrimSpace(record["owner_code"])
	ownerEmail := strings.TrimSpace(record["owner_email"])

	hasOwnerIdentifier := ownerID != "" || ownerCode != "" || ownerEmail != ""
	if !hasOwnerIdentifier {
		errors = append(errors, importDomain.ValidationError{
			Column:  "owner_id",
			Message: "at least one owner identifier is required (owner_id, owner_code, or owner_email)",
		})
	}

	// Validate owner_id UUID format if provided
	if ownerID != "" {
		if _, err := domain.ParseID(ownerID); err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "owner_id",
				Value:   ownerID,
				Message: "invalid UUID format for owner_id",
			})
		}
	}

	// Validate owner_code format if provided
	if ownerCode != "" && !strings.HasPrefix(strings.ToUpper(ownerCode), "P-") {
		errors = append(errors, importDomain.ValidationError{
			Column:  "owner_code",
			Value:   ownerCode,
			Message: "owner_code must start with 'P-' (e.g., P-A3B5C)",
		})
	}

	// Validate owner_email format if provided
	if ownerEmail != "" && !isValidEmail(ownerEmail) {
		errors = append(errors, importDomain.ValidationError{
			Column:  "owner_email",
			Value:   ownerEmail,
			Message: "invalid email format for owner_email",
		})
	}

	// Validate property_type
	propertyType := strings.TrimSpace(record["property_type"])
	if propertyType != "" {
		validPropertyTypes := map[string]bool{
			"apartment": true, "condo": true, "townhouse": true, "mixed_use": true, "commercial": true,
		}
		if !validPropertyTypes[propertyType] {
			errors = append(errors, importDomain.ValidationError{
				Column:  "property_type",
				Value:   propertyType,
				Message: fmt.Sprintf("invalid property_type: %s", propertyType),
			})
		}
	}

	// Validate unit_type
	unitType := strings.TrimSpace(record["unit_type"])
	if unitType != "" && !propertyDomain.IsValidUnitType(unitType) {
		errors = append(errors, importDomain.ValidationError{
			Column:  "unit_type",
			Value:   unitType,
			Message: fmt.Sprintf("invalid unit_type: %s", unitType),
		})
	}

	// Validate unit_status if provided
	unitStatus := strings.TrimSpace(record["unit_status"])
	if unitStatus != "" && !propertyDomain.IsValidUnitStatus(unitStatus) {
		errors = append(errors, importDomain.ValidationError{
			Column:  "unit_status",
			Value:   unitStatus,
			Message: fmt.Sprintf("invalid unit_status: %s", unitStatus),
		})
	}

	// Validate numeric fields
	numericFields := []string{"floor_number", "bedrooms", "bathrooms", "total_area", "market_rent_amount"}
	for _, field := range numericFields {
		value := strings.TrimSpace(record[field])
		if value != "" {
			if _, err := strconv.ParseFloat(value, 64); err != nil {
				errors = append(errors, importDomain.ValidationError{
					Column:  field,
					Value:   value,
					Message: fmt.Sprintf("%s must be a valid number", field),
				})
			}
		}
	}

	// Validate unit owner identifiers if any are provided
	unitOwnerID := strings.TrimSpace(record["unit_owner_id"])
	unitOwnerCode := strings.TrimSpace(record["unit_owner_code"])
	unitOwnerEmail := strings.TrimSpace(record["unit_owner_email"])

	// Validate unit_owner_id format if provided
	if unitOwnerID != "" {
		if _, err := domain.ParseID(unitOwnerID); err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "unit_owner_id",
				Value:   unitOwnerID,
				Message: "invalid UUID format for unit_owner_id",
			})
		}
	}

	// Validate unit_owner_code format if provided
	if unitOwnerCode != "" && !strings.HasPrefix(strings.ToUpper(unitOwnerCode), "P-") {
		errors = append(errors, importDomain.ValidationError{
			Column:  "unit_owner_code",
			Value:   unitOwnerCode,
			Message: "unit_owner_code must start with 'P-' (e.g., P-XY789)",
		})
	}

	// Validate unit_owner_email format if provided
	if unitOwnerEmail != "" && !isValidEmail(unitOwnerEmail) {
		errors = append(errors, importDomain.ValidationError{
			Column:  "unit_owner_email",
			Value:   unitOwnerEmail,
			Message: "invalid email format for unit_owner_email",
		})
	}

	return errors
}

// ProcessRecord processes a single property+unit record
// For multi-unit imports, this will create/find the property and then create the unit
func (p *PropertyWithUnitsImportProcessor) ProcessRecord(
	ctx context.Context,
	record map[string]string,
	tenantID, userID domain.ID,
	options importDomain.ProcessOptions,
) (*importDomain.ProcessResult, error) {
	result := &importDomain.ProcessResult{
		Success: false,
		Action:  importDomain.ImportActionFailed,
	}

	// Validate record first
	validationErrors := p.ValidateRecord(ctx, record)
	if len(validationErrors) > 0 {
		result.ValidationErrors = validationErrors
		return result, nil
	}

	// Skip processing if validate-only mode
	if options.ValidateOnly {
		result.Success = true
		result.Action = importDomain.ImportActionSkipped
		return result, nil
	}

	// Resolve owner ID from various identifiers
	ownerID, err := p.resolveOwnerID(ctx, record, tenantID)
	if err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			{Code: importDomain.ProcessingErrorValidation, Message: err.Error()},
		}
		return result, nil
	}

	// Build property key for lookup/creation
	propertyTitle := strings.TrimSpace(record["property_title"])

	// Try to find existing property by title + address
	property, err := p.findOrCreateProperty(ctx, record, ownerID, userID, tenantID)
	if err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			{Code: importDomain.ProcessingErrorDatabase, Message: fmt.Sprintf("failed to find/create property: %v", err)},
		}
		return result, nil
	}

	// Now create the unit for this property
	unitNumber := strings.TrimSpace(record["unit_number"])

	// Check if unit already exists
	existingUnit, _ := p.unitService.GetUnitByPropertyAndNumber(ctx, property.ID, unitNumber, tenantID)
	if existingUnit != nil {
		if options.SkipDuplicates {
			result.Action = importDomain.ImportActionSkipped
			result.ProcessingErrors = []importDomain.ProcessingError{
				{
					Code:    importDomain.ProcessingErrorDuplicate,
					Message: fmt.Sprintf("Unit %s already exists for property %s", unitNumber, propertyTitle),
				},
			}
			result.EntityID = &existingUnit.Unit.ID
			return result, nil
		}
	}

	// Create unit request with resolved unit owner ID
	unitReq, err := p.buildUnitRequest(ctx, record, tenantID)
	if err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			{Code: importDomain.ProcessingErrorValidation, Message: err.Error()},
		}
		return result, nil
	}

	// Create the unit
	unitResponse, err := p.unitService.CreateUnit(ctx, property.ID, unitReq, userID, tenantID)
	if err != nil {
		// Check if it's a duplicate error
		if options.SkipDuplicates && strings.Contains(err.Error(), "already exists") {
			result.Action = importDomain.ImportActionSkipped
			result.ProcessingErrors = []importDomain.ProcessingError{
				{Code: importDomain.ProcessingErrorDuplicate, Message: err.Error()},
			}
			return result, nil
		}

		result.ProcessingErrors = []importDomain.ProcessingError{
			{Code: importDomain.ProcessingErrorDatabase, Message: fmt.Sprintf("failed to create unit: %v", err)},
		}
		return result, nil
	}

	result.Success = true
	result.Action = importDomain.ImportActionCreated
	result.EntityID = &unitResponse.Unit.ID

	// Add info about property context
	result.ProcessingErrors = append(result.ProcessingErrors, importDomain.ProcessingError{
		Code:    "INFO",
		Message: fmt.Sprintf("Unit %s created for property %s (ID: %s)", unitNumber, propertyTitle, property.ID.String()),
	})

	return result, nil
}

// findOrCreateProperty finds an existing property or creates a new one
func (p *PropertyWithUnitsImportProcessor) findOrCreateProperty(
	ctx context.Context,
	record map[string]string,
	ownerID, userID, tenantID domain.ID,
) (*propertyDomain.Property, error) {
	propertyTitle := strings.TrimSpace(record["property_title"])
	propertyStreet := strings.TrimSpace(record["property_street"])
	propertyCity := strings.TrimSpace(record["property_city"])

	// Search for existing property by title (keywords) and city
	searchCriteria := propertyDomain.PropertySearchCriteria{
		TenantID: tenantID,
		Keywords: &propertyTitle,
		City:     &propertyCity,
		Limit:    10,
		Offset:   0,
	}

	searchResult, err := p.propertyService.SearchProperties(ctx, searchCriteria)
	if err == nil && searchResult != nil && len(searchResult.Properties) > 0 {
		// Check if any match the exact title and address
		for _, prop := range searchResult.Properties {
			if prop.Title == propertyTitle && prop.Address.Street == propertyStreet && prop.Address.City == propertyCity {
				return prop, nil
			}
		}
	}

	// Property doesn't exist, create it
	createReq := p.buildPropertyRequest(record, ownerID)
	response, err := p.propertyService.CreateProperty(ctx, createReq, userID, tenantID)
	if err != nil {
		return nil, err
	}

	return response.Property, nil
}

// buildPropertyRequest builds a property creation request from record
func (p *PropertyWithUnitsImportProcessor) buildPropertyRequest(record map[string]string, ownerID domain.ID) propertyServices.CreatePropertyRequest {
	// Map import property_type to internal property type
	propertyType := mapPropertyType(strings.TrimSpace(record["property_type"]))

	req := propertyServices.CreatePropertyRequest{
		Title:        strings.TrimSpace(record["property_title"]),
		PropertyType: propertyType,
		OwnerID:      ownerID,
		City:         strings.TrimSpace(record["property_city"]),
		Country:      strings.TrimSpace(record["property_country"]),
		Address: domain.Address{
			Street:     strings.TrimSpace(record["property_street"]),
			City:       strings.TrimSpace(record["property_city"]),
			District:   strings.TrimSpace(record["property_district"]),
			PostalCode: strings.TrimSpace(record["property_postal_code"]),
			Country:    strings.TrimSpace(record["property_country"]),
		},
		// Mark as multi-unit property
		IsMultiUnit: true,
	}

	return req
}

// buildUnitRequest builds a unit creation request from record
func (p *PropertyWithUnitsImportProcessor) buildUnitRequest(ctx context.Context, record map[string]string, tenantID domain.ID) (propertyServices.CreateUnitRequest, error) {
	unitType := propertyDomain.UnitType(strings.TrimSpace(record["unit_type"]))

	req := propertyServices.CreateUnitRequest{
		UnitNumber:  strings.TrimSpace(record["unit_number"]),
		UnitType:    unitType,
		Description: strings.TrimSpace(record["description"]),
	}

	// Parse optional numeric fields
	if floorStr := strings.TrimSpace(record["floor_number"]); floorStr != "" {
		if floor, err := strconv.Atoi(floorStr); err == nil {
			req.FloorNumber = &floor
		}
	}

	if bedroomsStr := strings.TrimSpace(record["bedrooms"]); bedroomsStr != "" {
		if bedrooms, err := strconv.Atoi(bedroomsStr); err == nil {
			req.Bedrooms = bedrooms
		}
	}

	if bathroomsStr := strings.TrimSpace(record["bathrooms"]); bathroomsStr != "" {
		if bathrooms, err := strconv.Atoi(bathroomsStr); err == nil {
			req.Bathrooms = bathrooms
		}
	}

	if areaStr := strings.TrimSpace(record["total_area"]); areaStr != "" {
		if area, err := strconv.ParseFloat(areaStr, 64); err == nil {
			req.TotalArea = &area
		}
	}

	// Parse furnishing
	if furnishing := strings.TrimSpace(record["furnishing"]); furnishing != "" {
		req.Furnishing = propertyDomain.FurnishingType(furnishing)
	}

	// Parse market rent (amount is in minor units/cents)
	if amountStr := strings.TrimSpace(record["market_rent_amount"]); amountStr != "" {
		if amount, err := strconv.ParseInt(amountStr, 10, 64); err == nil {
			currency := strings.TrimSpace(record["market_rent_currency"])
			if currency == "" {
				currency = "XOF"
			}
			req.MarketRent = &domain.Money{
				Amount:   amount,
				Currency: currency,
			}
		}
	}

	// Resolve unit owner ID (for condo model) - supports unit_owner_id, unit_owner_code, unit_owner_email
	unitOwnerID, err := p.resolveUnitOwnerID(ctx, record, tenantID)
	if err != nil {
		return propertyServices.CreateUnitRequest{}, err
	}
	if !unitOwnerID.IsEmpty() {
		req.OwnerID = &unitOwnerID
	}

	return req, nil
}

// resolveOwnerID resolves an owner ID from various identifiers in the record
// Priority: owner_id > owner_code > owner_email
func (p *PropertyWithUnitsImportProcessor) resolveOwnerID(ctx context.Context, record map[string]string, tenantID domain.ID) (domain.ID, error) {
	// 1. Try owner_id first (direct ID)
	if ownerIDStr := strings.TrimSpace(record["owner_id"]); ownerIDStr != "" {
		ownerID, err := domain.ParseID(ownerIDStr)
		if err == nil {
			return ownerID, nil
		}
	}

	ownerService := p.getOwnerService()

	// 2. Try owner_code lookup
	if ownerCode := strings.TrimSpace(record["owner_code"]); ownerCode != "" {
		if ownerService == nil {
			return domain.ID{}, fmt.Errorf("owner_code provided but owner service not configured for lookup")
		}
		owner, err := ownerService.GetOwnerByCode(ctx, tenantID, strings.ToUpper(ownerCode))
		if err != nil {
			return domain.ID{}, fmt.Errorf("owner not found with code: %s", ownerCode)
		}
		if owner != nil {
			return owner.ID, nil
		}
		return domain.ID{}, fmt.Errorf("owner not found with code: %s", ownerCode)
	}

	// 3. Try owner_email lookup
	if ownerEmail := strings.TrimSpace(record["owner_email"]); ownerEmail != "" {
		if ownerService == nil {
			return domain.ID{}, fmt.Errorf("owner_email provided but owner service not configured for lookup")
		}
		owner, err := ownerService.GetOwnerByEmail(ctx, tenantID, ownerEmail)
		if err != nil {
			return domain.ID{}, fmt.Errorf("owner not found with email: %s", ownerEmail)
		}
		if owner != nil {
			return owner.ID, nil
		}
		return domain.ID{}, fmt.Errorf("owner not found with email: %s", ownerEmail)
	}

	return domain.ID{}, fmt.Errorf("could not resolve owner: provide owner_id, owner_code, or owner_email")
}

// resolveUnitOwnerID resolves a unit owner ID from various identifiers
// Priority: unit_owner_id > unit_owner_code > unit_owner_email
// Returns empty ID if no unit owner is specified (which is valid for non-condo models)
func (p *PropertyWithUnitsImportProcessor) resolveUnitOwnerID(ctx context.Context, record map[string]string, tenantID domain.ID) (domain.ID, error) {
	unitOwnerID := strings.TrimSpace(record["unit_owner_id"])
	unitOwnerCode := strings.TrimSpace(record["unit_owner_code"])
	unitOwnerEmail := strings.TrimSpace(record["unit_owner_email"])

	// No unit owner specified - this is valid for non-condo models
	if unitOwnerID == "" && unitOwnerCode == "" && unitOwnerEmail == "" {
		return domain.ID{}, nil
	}

	// 1. Try unit_owner_id first (direct ID)
	if unitOwnerID != "" {
		id, err := domain.ParseID(unitOwnerID)
		if err == nil {
			return id, nil
		}
	}

	ownerService := p.getOwnerService()

	// 2. Try unit_owner_code lookup
	if unitOwnerCode != "" {
		if ownerService == nil {
			return domain.ID{}, fmt.Errorf("unit_owner_code provided but owner service not configured for lookup")
		}
		owner, err := ownerService.GetOwnerByCode(ctx, tenantID, strings.ToUpper(unitOwnerCode))
		if err != nil {
			return domain.ID{}, fmt.Errorf("unit owner not found with code: %s", unitOwnerCode)
		}
		if owner != nil {
			return owner.ID, nil
		}
		return domain.ID{}, fmt.Errorf("unit owner not found with code: %s", unitOwnerCode)
	}

	// 3. Try unit_owner_email lookup
	if unitOwnerEmail != "" {
		if ownerService == nil {
			return domain.ID{}, fmt.Errorf("unit_owner_email provided but owner service not configured for lookup")
		}
		owner, err := ownerService.GetOwnerByEmail(ctx, tenantID, unitOwnerEmail)
		if err != nil {
			return domain.ID{}, fmt.Errorf("unit owner not found with email: %s", unitOwnerEmail)
		}
		if owner != nil {
			return owner.ID, nil
		}
		return domain.ID{}, fmt.Errorf("unit owner not found with email: %s", unitOwnerEmail)
	}

	return domain.ID{}, nil
}

// PreProcess is called before processing starts
func (p *PropertyWithUnitsImportProcessor) PreProcess(ctx context.Context, job *importDomain.ImportJob) error {
	// No pre-processing needed
	return nil
}

// PostProcess is called after processing completes
func (p *PropertyWithUnitsImportProcessor) PostProcess(ctx context.Context, job *importDomain.ImportJob, results *importDomain.BatchResults) error {
	// No post-processing needed
	return nil
}

// SupportsOperation checks if an operation is supported
func (p *PropertyWithUnitsImportProcessor) SupportsOperation(operation importDomain.Operation) bool {
	switch operation {
	case importDomain.OperationCreate, importDomain.OperationValidate:
		return true
	default:
		return false
	}
}

// mapPropertyType maps import property types to internal property types
func mapPropertyType(importType string) propertyDomain.PropertyType {
	switch importType {
	case "apartment":
		return propertyDomain.PropertyTypeApartment
	case "condo":
		return propertyDomain.PropertyTypeApartment // Condos use apartment type
	case "townhouse":
		return propertyDomain.PropertyTypeHouse
	case "mixed_use":
		return propertyDomain.PropertyTypeCommercial
	case "commercial":
		return propertyDomain.PropertyTypeCommercial
	default:
		return propertyDomain.PropertyTypeApartment
	}
}
