package processors

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	importDomain "maagi/internal/modules/import/domain"
	propertyServices "maagi/internal/modules/property/application/services"
	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
)

func (p *PropertyImportProcessor) normalizeRecord(record map[string]string) map[string]string {
	normalized := make(map[string]string, len(record)+8)
	for k, v := range record {
		normalized[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}

	setIfEmpty := func(dst, src string) {
		if strings.TrimSpace(normalized[dst]) != "" {
			return
		}
		if v := strings.TrimSpace(normalized[src]); v != "" {
			normalized[dst] = v
		}
	}

	// Denormalized migration CSV: map property_* fields into standard keys.
	setIfEmpty("legacy_property_id", "legacy_property_id")
	setIfEmpty("title", "property_title")
	setIfEmpty("property_type", "property_type")
	setIfEmpty("status", "property_status")
	setIfEmpty("address_street", "property_address_street")
	setIfEmpty("city", "property_city")
	setIfEmpty("country", "property_country")
	setIfEmpty("is_multi_unit", "property_is_multi_unit")
	setIfEmpty("description", "property_description")
	setIfEmpty("address_postal_code", "property_postal_code")
	setIfEmpty("total_area", "property_total_area")
	setIfEmpty("bedrooms", "property_bedrooms")
	setIfEmpty("bathrooms", "property_bathrooms")
	setIfEmpty("region", "property_region")
	setIfEmpty("neighborhood", "property_neighborhood")
	setIfEmpty("municipality", "property_municipality")
	setIfEmpty("department", "property_department")
	setIfEmpty("lot_number", "property_lot_number")
	setIfEmpty("section", "property_section")
	setIfEmpty("parcel", "property_parcel")
	setIfEmpty("block", "property_block")
	setIfEmpty("cadastral_reference", "property_cadastral_reference")
	setIfEmpty("land_registry_ref", "property_land_registry_ref")
	setIfEmpty("latitude", "property_latitude")
	setIfEmpty("longitude", "property_longitude")
	setIfEmpty("plus_code", "property_plus_code")
	setIfEmpty("what3words", "property_what3words")
	setIfEmpty("address_description", "property_address_description")

	// District is used both for location validation ("district") and address enrichment ("address_district").
	if strings.TrimSpace(normalized["property_district"]) != "" {
		setIfEmpty("district", "property_district")
		setIfEmpty("address_district", "property_district")
	}

	return normalized
}

// ValidateRecord validates a property import record
func (p *PropertyImportProcessor) ValidateRecord(ctx context.Context, record map[string]string) []importDomain.ValidationError {
	var errors []importDomain.ValidationError

	// Validate required fields
	if title := strings.TrimSpace(record["title"]); title == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "title",
			Message: "title is required",
		})
	}

	if propertyType := strings.TrimSpace(record["property_type"]); propertyType == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "property_type",
			Message: "property_type is required",
		})
	} else {
		// Validate property type enum
		validPropertyTypes := map[string]bool{
			"residential": true,
			"apartment":   true,
			"house":       true,
			"villa":       true,
			"studio":      true,
			"building":    true,
			"concession":  true,
			"commercial":  true,
			"land":        true,
			"office":      true,
			"warehouse":   true,
			"retail":      true,
			"venue":       true,
			"unknown":     true,
		}
		if !validPropertyTypes[propertyType] {
			errors = append(errors, importDomain.ValidationError{
				Column:  "property_type",
				Value:   propertyType,
				Message: fmt.Sprintf("invalid property_type: %s (must be: residential, apartment, house, villa, studio, building, concession, commercial, land, office, warehouse, retail, venue, or unknown)", propertyType),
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

	// Validate owner_id format if provided
	if ownerID != "" {
		if _, err := domain.ParseID(ownerID); err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "owner_id",
				Value:   ownerID,
				Message: "invalid UUID format for owner_id",
			})
		}
	}

	// Validate owner_code format if provided (should start with P-)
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

	// Validate country (mandatory)
	country := strings.TrimSpace(record["country"])
	// Also check legacy field name for backward compatibility
	if country == "" {
		country = strings.TrimSpace(record["address_country"])
	}
	if country == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "country",
			Message: "country is required",
		})
	}

	// Validate city or municipality (at least one required)
	city := strings.TrimSpace(record["city"])
	municipality := strings.TrimSpace(record["municipality"])
	if city == "" && municipality == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "city",
			Message: "city or municipality is required",
		})
	}

	// Validate flexible address - at least one location identifier required
	addressStreet := strings.TrimSpace(record["address_street"])
	cadastralReference := strings.TrimSpace(record["cadastral_reference"])
	lotNumber := strings.TrimSpace(record["lot_number"])
	parcel := strings.TrimSpace(record["parcel"])
	addressDescription := strings.TrimSpace(record["address_description"])
	latitudeStr := strings.TrimSpace(record["latitude"])
	longitudeStr := strings.TrimSpace(record["longitude"])
	district := strings.TrimSpace(record["district"])

	hasValidLocation := false

	// Condition 1: Street address provided
	if addressStreet != "" {
		hasValidLocation = true
	}

	// Condition 2: Cadastral reference provided
	if cadastralReference != "" {
		hasValidLocation = true
	}

	// Condition 3: Lot/Parcel with Municipality or District
	if (lotNumber != "" || parcel != "") && (municipality != "" || district != "") {
		hasValidLocation = true
	}

	// Condition 4: GPS coordinates provided
	if latitudeStr != "" && longitudeStr != "" {
		hasValidLocation = true
	}

	// Condition 5: Description with City or Municipality
	if addressDescription != "" && (city != "" || municipality != "") {
		hasValidLocation = true
	}

	if !hasValidLocation {
		errors = append(errors, importDomain.ValidationError{
			Column:  "address_street",
			Message: "at least one location identifier is required: address_street, cadastral_reference, lot_number/parcel with municipality/district, latitude/longitude, or address_description with city/municipality",
		})
	}

	// Validate GPS coordinates if provided
	if latitudeStr != "" {
		if lat, err := strconv.ParseFloat(latitudeStr, 64); err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "latitude",
				Value:   latitudeStr,
				Message: "latitude must be a valid number",
			})
		} else if lat < -90 || lat > 90 {
			errors = append(errors, importDomain.ValidationError{
				Column:  "latitude",
				Value:   latitudeStr,
				Message: "latitude must be between -90 and 90",
			})
		}
	}

	if longitudeStr != "" {
		if lng, err := strconv.ParseFloat(longitudeStr, 64); err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "longitude",
				Value:   longitudeStr,
				Message: "longitude must be a valid number",
			})
		} else if lng < -180 || lng > 180 {
			errors = append(errors, importDomain.ValidationError{
				Column:  "longitude",
				Value:   longitudeStr,
				Message: "longitude must be between -180 and 180",
			})
		}
	}

	// Validate metadata JSON if provided
	if metadataStr := strings.TrimSpace(record["metadata"]); metadataStr != "" {
		var metadata map[string]interface{}
		if err := json.Unmarshal([]byte(metadataStr), &metadata); err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "metadata",
				Value:   metadataStr,
				Message: "metadata must be valid JSON",
			})
		}
	}

	// total_area is optional - defaults to 0 if not provided
	if totalAreaStr := strings.TrimSpace(record["total_area"]); totalAreaStr != "" {
		// Validate numeric format if provided
		if totalArea, err := strconv.ParseFloat(totalAreaStr, 64); err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "total_area",
				Value:   totalAreaStr,
				Message: "total_area must be a valid number",
			})
		} else if totalArea < 0 {
			errors = append(errors, importDomain.ValidationError{
				Column:  "total_area",
				Value:   totalAreaStr,
				Message: "total_area cannot be negative",
			})
		}
	}

	// Validate optional numeric fields
	if bedroomsStr := strings.TrimSpace(record["bedrooms"]); bedroomsStr != "" {
		if bedrooms, err := strconv.Atoi(bedroomsStr); err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "bedrooms",
				Value:   bedroomsStr,
				Message: "bedrooms must be a valid integer",
			})
		} else if bedrooms < 0 {
			errors = append(errors, importDomain.ValidationError{
				Column:  "bedrooms",
				Value:   bedroomsStr,
				Message: "bedrooms cannot be negative",
			})
		}
	}

	if bathroomsStr := strings.TrimSpace(record["bathrooms"]); bathroomsStr != "" {
		if bathrooms, err := strconv.Atoi(bathroomsStr); err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "bathrooms",
				Value:   bathroomsStr,
				Message: "bathrooms must be a valid integer",
			})
		} else if bathrooms < 0 {
			errors = append(errors, importDomain.ValidationError{
				Column:  "bathrooms",
				Value:   bathroomsStr,
				Message: "bathrooms cannot be negative",
			})
		}
	}

	if floorsStr := strings.TrimSpace(record["floors"]); floorsStr != "" {
		if floors, err := strconv.Atoi(floorsStr); err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "floors",
				Value:   floorsStr,
				Message: "floors must be a valid integer",
			})
		} else if floors < 0 {
			errors = append(errors, importDomain.ValidationError{
				Column:  "floors",
				Value:   floorsStr,
				Message: "floors cannot be negative",
			})
		}
	}

	if parkingStr := strings.TrimSpace(record["parking_spaces"]); parkingStr != "" {
		if parking, err := strconv.Atoi(parkingStr); err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "parking_spaces",
				Value:   parkingStr,
				Message: "parking_spaces must be a valid integer",
			})
		} else if parking < 0 {
			errors = append(errors, importDomain.ValidationError{
				Column:  "parking_spaces",
				Value:   parkingStr,
				Message: "parking_spaces cannot be negative",
			})
		}
	}

	if yearStr := strings.TrimSpace(record["year_built"]); yearStr != "" {
		if year, err := strconv.Atoi(yearStr); err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "year_built",
				Value:   yearStr,
				Message: "year_built must be a valid integer",
			})
		} else if year < 1800 || year > 2100 {
			errors = append(errors, importDomain.ValidationError{
				Column:  "year_built",
				Value:   yearStr,
				Message: "year_built must be between 1800 and 2100",
			})
		}
	}

	// Validate condition enum if provided
	if condition := strings.TrimSpace(record["condition"]); condition != "" {
		validConditions := map[string]bool{
			"excellent":         true,
			"good":              true,
			"fair":              true,
			"poor":              true,
			"renovation_needed": true,
		}
		if !validConditions[condition] {
			errors = append(errors, importDomain.ValidationError{
				Column:  "condition",
				Value:   condition,
				Message: fmt.Sprintf("invalid condition: %s", condition),
			})
		}
	}

	// Validate furnishing enum if provided
	if furnishing := strings.TrimSpace(record["furnishing"]); furnishing != "" {
		validFurnishing := map[string]bool{
			"unfurnished":     true,
			"semi_furnished":  true,
			"fully_furnished": true,
		}
		if !validFurnishing[furnishing] {
			errors = append(errors, importDomain.ValidationError{
				Column:  "furnishing",
				Value:   furnishing,
				Message: fmt.Sprintf("invalid furnishing: %s", furnishing),
			})
		}
	}

	return errors
}

// ProcessRecord processes a single property import record
func (p *PropertyImportProcessor) ProcessRecord(
	ctx context.Context,
	record map[string]string,
	tenantID, userID domain.ID,
	options importDomain.ProcessOptions,
) (*importDomain.ProcessResult, error) {
	record = p.normalizeRecord(record)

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

	// In-job de-dup: a denormalized migration CSV can repeat the same property for many rows.
	if options.SkipDuplicates {
		if legacyPropertyID := strings.TrimSpace(record["legacy_property_id"]); legacyPropertyID != "" && p.seenLegacyPropertyIDs != nil {
			if existingID, ok := p.seenLegacyPropertyIDs[legacyPropertyID]; ok {
				result.Success = true
				result.Action = importDomain.ImportActionSkipped
				result.EntityID = &existingID
				result.ProcessingErrors = []importDomain.ProcessingError{{
					Code:    importDomain.ProcessingErrorDuplicate,
					Message: fmt.Sprintf("Property with legacy_property_id %s already processed in this import", legacyPropertyID),
				}}
				return result, nil
			}
		}
	}

	// Resolve owner ID from various identifiers
	ownerID, err := p.resolveOwnerID(ctx, record, tenantID)
	if err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			{
				Code:    importDomain.ProcessingErrorValidation,
				Message: err.Error(),
			},
		}
		return result, nil
	}

	// Convert to create request with resolved owner ID
	createReq, err := p.convertToCreateRequest(record, ownerID)
	if err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			{
				Code:    importDomain.ProcessingErrorValidation,
				Message: err.Error(),
			},
		}
		return result, nil
	}

	// Create the property using the service
	response, err := p.propertyService.CreateProperty(ctx, createReq, userID, tenantID)
	if err != nil {
		// Check if it's a duplicate error
		if options.SkipDuplicates && (strings.Contains(err.Error(), "already exists") || strings.Contains(err.Error(), "duplicate")) {
			result.Action = importDomain.ImportActionSkipped
			result.ProcessingErrors = []importDomain.ProcessingError{
				{
					Code:    importDomain.ProcessingErrorDuplicate,
					Message: fmt.Sprintf("Property with title '%s' already exists", record["title"]),
				},
			}
			return result, nil
		}

		result.ProcessingErrors = []importDomain.ProcessingError{
			{
				Code:    importDomain.ProcessingErrorDatabase,
				Message: err.Error(),
			},
		}
		return result, nil
	}

	result.Success = true
	result.Action = importDomain.ImportActionCreated
	result.EntityID = &response.Property.ID

	if legacyPropertyID := strings.TrimSpace(record["legacy_property_id"]); legacyPropertyID != "" && p.seenLegacyPropertyIDs != nil {
		p.seenLegacyPropertyIDs[legacyPropertyID] = response.Property.ID
	}

	return result, nil
}

// resolveOwnerID resolves an owner ID from various identifiers in the record
// Priority: owner_id > owner_code > owner_email
func (p *PropertyImportProcessor) resolveOwnerID(ctx context.Context, record map[string]string, tenantID domain.ID) (domain.ID, error) {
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
			return domain.ID{}, fmt.Errorf("owner_code '%s' provided but owner service not configured for lookup (ownerServiceProvider is nil)", ownerCode)
		}
		normalizedCode := strings.ToUpper(ownerCode)
		owner, err := ownerService.GetOwnerByCode(ctx, tenantID, normalizedCode)
		if err != nil {
			return domain.ID{}, fmt.Errorf("failed to lookup owner with code '%s': %v", normalizedCode, err)
		}
		if owner != nil {
			return owner.ID, nil
		}
		return domain.ID{}, fmt.Errorf("owner not found with code '%s' in tenant %s", normalizedCode, tenantID.String())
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

// convertToCreateRequest converts a CSV record to a property create request
func (p *PropertyImportProcessor) convertToCreateRequest(record map[string]string, ownerID domain.ID) (propertyServices.CreatePropertyRequest, error) {
	// Parse total area (defaults to 0 if empty)
	var totalArea float64
	if totalAreaStr := strings.TrimSpace(record["total_area"]); totalAreaStr != "" {
		var err error
		totalArea, err = strconv.ParseFloat(totalAreaStr, 64)
		if err != nil {
			return propertyServices.CreatePropertyRequest{}, fmt.Errorf("invalid total_area: %w", err)
		}
	}

	// Get country (check new field first, then legacy for backward compatibility)
	country := strings.TrimSpace(record["country"])
	if country == "" {
		country = strings.TrimSpace(record["address_country"])
	}
	if country == "" {
		return propertyServices.CreatePropertyRequest{}, fmt.Errorf("country is required")
	}

	// Get city (may be empty if municipality is provided)
	city := strings.TrimSpace(record["city"])

	// Build address - street may be empty for cadastral-only properties
	addressStreet := strings.TrimSpace(record["address_street"])
	address, err := domain.NewAddress(addressStreet, city, country)
	if err != nil {
		// For cadastral-only properties, create a minimal address
		address = domain.Address{
			Street:  addressStreet,
			City:    city,
			Country: country,
		}
	}

	// Add optional address fields
	address.District = strings.TrimSpace(record["address_district"])
	address.PostalCode = strings.TrimSpace(record["address_postal_code"])

	// Build characteristics
	characteristics := propertyDomain.PropertyCharacteristics{
		TotalArea:  totalArea,
		Condition:  propertyDomain.PropertyConditionGood, // Default
		Furnishing: propertyDomain.FurnishingUnfurnished, // Default
		Features:   propertyDomain.PropertyFeatures{},
		Utilities: propertyDomain.PropertyUtilities{
			Electricity:     true,
			Water:           true,
			WasteCollection: true,
		},
	}

	// Parse optional numeric characteristics
	if bedroomsStr := strings.TrimSpace(record["bedrooms"]); bedroomsStr != "" {
		if bedrooms, err := strconv.Atoi(bedroomsStr); err == nil {
			characteristics.Bedrooms = bedrooms
		}
	}

	if bathroomsStr := strings.TrimSpace(record["bathrooms"]); bathroomsStr != "" {
		if bathrooms, err := strconv.Atoi(bathroomsStr); err == nil {
			characteristics.Bathrooms = bathrooms
		}
	}

	if floorsStr := strings.TrimSpace(record["floors"]); floorsStr != "" {
		if floors, err := strconv.Atoi(floorsStr); err == nil {
			characteristics.Floors = floors
		}
	} else {
		characteristics.Floors = 1 // Default
	}

	if parkingStr := strings.TrimSpace(record["parking_spaces"]); parkingStr != "" {
		if parking, err := strconv.Atoi(parkingStr); err == nil {
			characteristics.ParkingSpaces = parking
		}
	}

	if yearStr := strings.TrimSpace(record["year_built"]); yearStr != "" {
		if year, err := strconv.Atoi(yearStr); err == nil {
			characteristics.YearBuilt = &year
		}
	}

	// Set condition if provided
	if condition := strings.TrimSpace(record["condition"]); condition != "" {
		characteristics.Condition = propertyDomain.PropertyCondition(condition)
	}

	// Set furnishing if provided
	if furnishing := strings.TrimSpace(record["furnishing"]); furnishing != "" {
		characteristics.Furnishing = propertyDomain.FurnishingType(furnishing)
	}

	// Parse GPS coordinates if provided
	var gps *propertyDomain.GPSCoordinates
	latitudeStr := strings.TrimSpace(record["latitude"])
	longitudeStr := strings.TrimSpace(record["longitude"])
	if latitudeStr != "" && longitudeStr != "" {
		lat, latErr := strconv.ParseFloat(latitudeStr, 64)
		lng, lngErr := strconv.ParseFloat(longitudeStr, 64)
		if latErr == nil && lngErr == nil {
			gps = &propertyDomain.GPSCoordinates{
				Latitude:  lat,
				Longitude: lng,
			}
		}
	}

	// Parse metadata JSON if provided
	var importMetadata map[string]interface{}
	if metadataStr := strings.TrimSpace(record["metadata"]); metadataStr != "" {
		if err := json.Unmarshal([]byte(metadataStr), &importMetadata); err == nil {
			// Successfully parsed, will be included in request
		}
	}
	// Always persist legacy identifiers into ImportMetadata when present.
	if legacyPropertyID := strings.TrimSpace(record["legacy_property_id"]); legacyPropertyID != "" {
		if importMetadata == nil {
			importMetadata = map[string]interface{}{}
		}
		importMetadata["legacy_property_id"] = legacyPropertyID
	}
	if legacyOwnerID := strings.TrimSpace(record["legacy_owner_id"]); legacyOwnerID != "" {
		if importMetadata == nil {
			importMetadata = map[string]interface{}{}
		}
		importMetadata["legacy_owner_id"] = legacyOwnerID
	}

	// Parse is_multi_unit field
	isMultiUnit := false
	if multiUnitStr := strings.TrimSpace(strings.ToLower(record["is_multi_unit"])); multiUnitStr != "" {
		isMultiUnit = multiUnitStr == "true" || multiUnitStr == "1" || multiUnitStr == "yes"
	}

	// Parse property status (default to available if empty)
	var propertyStatus propertyDomain.PropertyStatus
	if statusStr := strings.TrimSpace(strings.ToLower(record["status"])); statusStr != "" {
		propertyStatus = propertyDomain.PropertyStatus(statusStr)
	}

	// Build the create request with flexible address fields
	req := propertyServices.CreatePropertyRequest{
		Title:           strings.TrimSpace(record["title"]),
		Description:     strings.TrimSpace(record["description"]),
		PropertyType:    propertyDomain.PropertyType(strings.TrimSpace(record["property_type"])),
		Status:          propertyStatus,
		Address:         address,
		City:            city,
		Neighborhood:    strings.TrimSpace(record["neighborhood"]),
		Region:          strings.TrimSpace(record["region"]),
		Country:         country,
		GPS:             gps,
		Characteristics: characteristics,
		OwnerID:         ownerID,
		IsMultiUnit:     isMultiUnit,

		// Flexible address fields - Administrative hierarchy
		Municipality: strings.TrimSpace(record["municipality"]),
		Department:   strings.TrimSpace(record["department"]),
		District:     strings.TrimSpace(record["district"]),
		Estate:       strings.TrimSpace(record["estate"]),

		// Flexible address fields - Cadastral data
		LotNumber:       strings.TrimSpace(record["lot_number"]),
		Section:         strings.TrimSpace(record["section"]),
		Parcel:          strings.TrimSpace(record["parcel"]),
		Block:           strings.TrimSpace(record["block"]),
		LandRegistryRef: strings.TrimSpace(record["land_registry_ref"]),

		// Flexible address fields - Alternative identifiers
		AddressDescription: strings.TrimSpace(record["address_description"]),
		PlusCode:           strings.TrimSpace(record["plus_code"]),
		What3Words:         strings.TrimSpace(record["what3words"]),

		// Import metadata
		ImportMetadata: importMetadata,
	}

	// Also set cadastral reference in LegalInfo if provided
	if cadastralRef := strings.TrimSpace(record["cadastral_reference"]); cadastralRef != "" {
		req.LegalInfo.TitleDeedNumber = cadastralRef
	}

	return req, nil
}
