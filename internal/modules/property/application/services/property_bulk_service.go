package services

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"

	"maagi/internal/modules/property/application/interfaces"
	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
)

// PropertyBulkService handles bulk operations on properties
type PropertyBulkService struct {
	propertyRepo interfaces.PropertyRepository
	logger       domain.Logger
}

// NewPropertyBulkService creates a new property bulk service
func NewPropertyBulkService(propertyRepo interfaces.PropertyRepository, logger domain.Logger) *PropertyBulkService {
	return &PropertyBulkService{
		propertyRepo: propertyRepo,
		logger:       logger,
	}
}

// BulkUpdateRequest represents a bulk update request
type BulkUpdateRequest struct {
	PropertyIDs []domain.ID         `json:"property_ids"`
	Updates     BulkPropertyUpdates `json:"updates"`
}

// BulkPropertyUpdates represents the fields that can be updated in bulk
type BulkPropertyUpdates struct {
	Status       *propertyDomain.PropertyStatus    `json:"status,omitempty"`
	ManagerID    *domain.ID                        `json:"manager_id,omitempty"`
	Condition    *propertyDomain.PropertyCondition `json:"condition,omitempty"`
	Furnishing   *propertyDomain.FurnishingType    `json:"furnishing,omitempty"`
	CurrentValue *domain.Money                     `json:"current_value,omitempty"`
	Region       *string                           `json:"region,omitempty"`

	// Utility updates
	Electricity     *bool `json:"electricity,omitempty"`
	Water           *bool `json:"water,omitempty"`
	Gas             *bool `json:"gas,omitempty"`
	Internet        *bool `json:"internet,omitempty"`
	CableTV         *bool `json:"cable_tv,omitempty"`
	WasteCollection *bool `json:"waste_collection,omitempty"`

	// Feature updates
	HasGarden        *bool `json:"has_garden,omitempty"`
	HasPool          *bool `json:"has_pool,omitempty"`
	HasBalcony       *bool `json:"has_balcony,omitempty"`
	HasTerrace       *bool `json:"has_terrace,omitempty"`
	HasElevator      *bool `json:"has_elevator,omitempty"`
	HasSecurity      *bool `json:"has_security,omitempty"`
	HasAirCon        *bool `json:"has_air_conditioning,omitempty"`
	HasCentralHeat   *bool `json:"has_central_heating,omitempty"`
	HasFireplace     *bool `json:"has_fireplace,omitempty"`
	HasStorage       *bool `json:"has_storage,omitempty"`
	PetFriendly      *bool `json:"pet_friendly,omitempty"`
	AccessibleDesign *bool `json:"accessible_design,omitempty"`
}

// BulkUpdateResponse represents the result of a bulk update operation
type BulkUpdateResponse struct {
	TotalRequested int                   `json:"total_requested"`
	Successful     int                   `json:"successful"`
	Failed         int                   `json:"failed"`
	Results        []BulkOperationResult `json:"results"`
	Summary        string                `json:"summary"`
}

// BulkOperationResult represents the result of a single operation in a bulk request
type BulkOperationResult struct {
	PropertyID domain.ID `json:"property_id"`
	Success    bool      `json:"success"`
	Error      string    `json:"error,omitempty"`
	Message    string    `json:"message,omitempty"`
}

// BulkDeleteRequest represents a bulk delete request
type BulkDeleteRequest struct {
	PropertyIDs []domain.ID `json:"property_ids"`
	Reason      string      `json:"reason"`
	Force       bool        `json:"force"` // If true, delete even if rented/sold
}

// BulkImportRequest represents a bulk import request
type BulkImportRequest struct {
	CSVData     io.Reader `json:"-"`
	OwnerID     domain.ID `json:"owner_id"`
	CreatedBy   domain.ID `json:"created_by"`
	TenantID    domain.ID `json:"tenant_id"`
	SkipHeaders bool      `json:"skip_headers"`
	Validate    bool      `json:"validate"` // If true, only validate without creating
}

// BulkImportResponse represents the result of a bulk import operation
type BulkImportResponse struct {
	TotalRows      int                   `json:"total_rows"`
	Successful     int                   `json:"successful"`
	Failed         int                   `json:"failed"`
	Skipped        int                   `json:"skipped"`
	Results        []BulkOperationResult `json:"results"`
	ValidationOnly bool                  `json:"validation_only"`
	Summary        string                `json:"summary"`
}

// PropertyCSVRecord represents a property record in CSV format
type PropertyCSVRecord struct {
	Title         string  `csv:"title"`
	Description   string  `csv:"description"`
	PropertyType  string  `csv:"property_type"`
	Address       string  `csv:"address"`
	City          string  `csv:"city"`
	Neighborhood  string  `csv:"neighborhood"`
	Region        string  `csv:"region"`
	Country       string  `csv:"country"`
	TotalArea     float64 `csv:"total_area"`
	Bedrooms      int     `csv:"bedrooms"`
	Bathrooms     int     `csv:"bathrooms"`
	Floors        int     `csv:"floors"`
	ParkingSpaces int     `csv:"parking_spaces"`
	YearBuilt     int     `csv:"year_built"`
	Condition     string  `csv:"condition"`
	Furnishing    string  `csv:"furnishing"`
	PurchasePrice int64   `csv:"purchase_price"`
	CurrentValue  int64   `csv:"current_value"`
	Electricity   bool    `csv:"electricity"`
	Water         bool    `csv:"water"`
	Gas           bool    `csv:"gas"`
	Internet      bool    `csv:"internet"`
}

// BulkUpdateProperties updates multiple properties with the same changes
func (s *PropertyBulkService) BulkUpdateProperties(ctx context.Context, req BulkUpdateRequest, userID, tenantID domain.ID) (*BulkUpdateResponse, error) {
	if len(req.PropertyIDs) == 0 {
		return nil, domain.NewValidationError("property_ids", "at least one property ID is required")
	}

	if len(req.PropertyIDs) > 100 {
		return nil, domain.NewValidationError("property_ids", "cannot update more than 100 properties at once")
	}

	response := &BulkUpdateResponse{
		TotalRequested: len(req.PropertyIDs),
		Results:        make([]BulkOperationResult, 0, len(req.PropertyIDs)),
	}

	if s.logger != nil {
		s.logger.Info("Starting bulk property update",
			domain.Field{Key: "property_count", Value: len(req.PropertyIDs)},
			domain.Field{Key: "tenant_id", Value: tenantID.String()})
	}

	for _, propertyID := range req.PropertyIDs {
		result := BulkOperationResult{
			PropertyID: propertyID,
		}

		// Get property
		property, err := s.propertyRepo.FindByID(ctx, propertyID)
		if err != nil {
			result.Success = false
			result.Error = "Property not found"
			response.Failed++
			response.Results = append(response.Results, result)
			continue
		}

		// Check tenant access
		if property.TenantID != tenantID {
			result.Success = false
			result.Error = "Access denied"
			response.Failed++
			response.Results = append(response.Results, result)
			continue
		}

		// Apply updates
		updated := false

		if req.Updates.Status != nil && property.PropertyStatus != *req.Updates.Status {
			if err := property.ChangeStatus(*req.Updates.Status, "Bulk update"); err != nil {
				result.Success = false
				result.Error = fmt.Sprintf("Failed to update status: %v", err)
				response.Failed++
				response.Results = append(response.Results, result)
				continue
			}
			updated = true
		}

		if req.Updates.ManagerID != nil {
			property.ManagerID = req.Updates.ManagerID
			updated = true
		}

		if req.Updates.CurrentValue != nil {
			property.CurrentValue = req.Updates.CurrentValue
			updated = true
		}

		if req.Updates.Region != nil {
			property.Region = *req.Updates.Region
			updated = true
		}

		// Update characteristics
		characteristics := property.Characteristics
		characteristicsUpdated := false

		if req.Updates.Condition != nil {
			characteristics.Condition = *req.Updates.Condition
			characteristicsUpdated = true
		}

		if req.Updates.Furnishing != nil {
			characteristics.Furnishing = *req.Updates.Furnishing
			characteristicsUpdated = true
		}

		// Update utilities
		if req.Updates.Electricity != nil {
			characteristics.Utilities.Electricity = *req.Updates.Electricity
			characteristicsUpdated = true
		}

		if req.Updates.Water != nil {
			characteristics.Utilities.Water = *req.Updates.Water
			characteristicsUpdated = true
		}

		if req.Updates.Gas != nil {
			characteristics.Utilities.Gas = *req.Updates.Gas
			characteristicsUpdated = true
		}

		if req.Updates.Internet != nil {
			characteristics.Utilities.Internet = *req.Updates.Internet
			characteristicsUpdated = true
		}

		if req.Updates.CableTV != nil {
			characteristics.Utilities.CableTV = *req.Updates.CableTV
			characteristicsUpdated = true
		}

		if req.Updates.WasteCollection != nil {
			characteristics.Utilities.WasteCollection = *req.Updates.WasteCollection
			characteristicsUpdated = true
		}

		// Update features
		if req.Updates.HasGarden != nil {
			characteristics.Features.HasGarden = *req.Updates.HasGarden
			characteristicsUpdated = true
		}

		if req.Updates.HasPool != nil {
			characteristics.Features.HasPool = *req.Updates.HasPool
			characteristicsUpdated = true
		}

		if req.Updates.HasBalcony != nil {
			characteristics.Features.HasBalcony = *req.Updates.HasBalcony
			characteristicsUpdated = true
		}

		if req.Updates.HasTerrace != nil {
			characteristics.Features.HasTerrace = *req.Updates.HasTerrace
			characteristicsUpdated = true
		}

		if req.Updates.HasElevator != nil {
			characteristics.Features.HasElevator = *req.Updates.HasElevator
			characteristicsUpdated = true
		}

		if req.Updates.HasSecurity != nil {
			characteristics.Features.HasSecurity = *req.Updates.HasSecurity
			characteristicsUpdated = true
		}

		if req.Updates.HasAirCon != nil {
			characteristics.Features.HasAirCon = *req.Updates.HasAirCon
			characteristicsUpdated = true
		}

		if req.Updates.HasCentralHeat != nil {
			characteristics.Features.HasCentralHeat = *req.Updates.HasCentralHeat
			characteristicsUpdated = true
		}

		if req.Updates.HasFireplace != nil {
			characteristics.Features.HasFireplace = *req.Updates.HasFireplace
			characteristicsUpdated = true
		}

		if req.Updates.HasStorage != nil {
			characteristics.Features.HasStorage = *req.Updates.HasStorage
			characteristicsUpdated = true
		}

		if req.Updates.PetFriendly != nil {
			characteristics.Features.PetFriendly = *req.Updates.PetFriendly
			characteristicsUpdated = true
		}

		if req.Updates.AccessibleDesign != nil {
			characteristics.Features.AccessibleDesign = *req.Updates.AccessibleDesign
			characteristicsUpdated = true
		}

		if characteristicsUpdated {
			if err := property.UpdateCharacteristics(characteristics); err != nil {
				result.Success = false
				result.Error = fmt.Sprintf("Failed to update characteristics: %v", err)
				response.Failed++
				response.Results = append(response.Results, result)
				continue
			}
			updated = true
		}

		// Save property if any updates were made
		if updated {
			if err := s.propertyRepo.Update(ctx, property); err != nil {
				result.Success = false
				result.Error = fmt.Sprintf("Failed to save property: %v", err)
				response.Failed++
				response.Results = append(response.Results, result)
				continue
			}
		}

		result.Success = true
		result.Message = "Property updated successfully"
		response.Successful++
		response.Results = append(response.Results, result)
	}

	response.Summary = fmt.Sprintf("Updated %d out of %d properties successfully",
		response.Successful, response.TotalRequested)

	if s.logger != nil {
		s.logger.Info("Bulk property update completed",
			domain.Field{Key: "successful", Value: response.Successful},
			domain.Field{Key: "failed", Value: response.Failed})
	}

	return response, nil
}

// BulkDeleteProperties soft-deletes multiple properties
func (s *PropertyBulkService) BulkDeleteProperties(ctx context.Context, req BulkDeleteRequest, userID, tenantID domain.ID) (*BulkUpdateResponse, error) {
	if len(req.PropertyIDs) == 0 {
		return nil, domain.NewValidationError("property_ids", "at least one property ID is required")
	}

	if len(req.PropertyIDs) > 50 {
		return nil, domain.NewValidationError("property_ids", "cannot delete more than 50 properties at once")
	}

	if req.Reason == "" {
		req.Reason = "Bulk delete operation"
	}

	response := &BulkUpdateResponse{
		TotalRequested: len(req.PropertyIDs),
		Results:        make([]BulkOperationResult, 0, len(req.PropertyIDs)),
	}

	if s.logger != nil {
		s.logger.Info("Starting bulk property delete",
			domain.Field{Key: "property_count", Value: len(req.PropertyIDs)},
			domain.Field{Key: "force", Value: req.Force})
	}

	for _, propertyID := range req.PropertyIDs {
		result := BulkOperationResult{
			PropertyID: propertyID,
		}

		// Get property
		property, err := s.propertyRepo.FindByID(ctx, propertyID)
		if err != nil {
			result.Success = false
			result.Error = "Property not found"
			response.Failed++
			response.Results = append(response.Results, result)
			continue
		}

		// Check tenant access
		if property.TenantID != tenantID {
			result.Success = false
			result.Error = "Access denied"
			response.Failed++
			response.Results = append(response.Results, result)
			continue
		}

		// Check if property can be deleted
		if !req.Force {
			if property.PropertyStatus == propertyDomain.PropertyStatusRented ||
				property.PropertyStatus == propertyDomain.PropertyStatusSold {
				result.Success = false
				result.Error = "Cannot delete rented or sold property without force flag"
				response.Failed++
				response.Results = append(response.Results, result)
				continue
			}
		}

		// Delete property (soft delete by changing status)
		if err := property.ChangeStatus(propertyDomain.PropertyStatusInactive, req.Reason); err != nil {
			result.Success = false
			result.Error = fmt.Sprintf("Failed to delete property: %v", err)
			response.Failed++
			response.Results = append(response.Results, result)
			continue
		}

		// Save property
		if err := s.propertyRepo.Update(ctx, property); err != nil {
			result.Success = false
			result.Error = fmt.Sprintf("Failed to save property: %v", err)
			response.Failed++
			response.Results = append(response.Results, result)
			continue
		}

		result.Success = true
		result.Message = "Property deleted successfully"
		response.Successful++
		response.Results = append(response.Results, result)
	}

	response.Summary = fmt.Sprintf("Deleted %d out of %d properties successfully",
		response.Successful, response.TotalRequested)

	if s.logger != nil {
		s.logger.Info("Bulk property delete completed",
			domain.Field{Key: "successful", Value: response.Successful},
			domain.Field{Key: "failed", Value: response.Failed})
	}

	return response, nil
}

// ImportPropertiesFromCSV imports properties from a CSV file
func (s *PropertyBulkService) ImportPropertiesFromCSV(ctx context.Context, req BulkImportRequest) (*BulkImportResponse, error) {
	reader := csv.NewReader(req.CSVData)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV data: %w", err)
	}

	if len(records) == 0 {
		return nil, domain.NewValidationError("csv_data", "CSV file is empty")
	}

	response := &BulkImportResponse{
		TotalRows:      len(records),
		Results:        make([]BulkOperationResult, 0),
		ValidationOnly: req.Validate,
	}

	// Skip header row if requested
	startRow := 0
	if req.SkipHeaders && len(records) > 0 {
		startRow = 1
		response.TotalRows--
	}

	if s.logger != nil {
		s.logger.Info("Starting property CSV import",
			domain.Field{Key: "total_rows", Value: response.TotalRows},
			domain.Field{Key: "validation_only", Value: req.Validate})
	}

	for i := startRow; i < len(records); i++ {
		record := records[i]
		rowNum := i + 1

		result := BulkOperationResult{
			PropertyID: domain.NewID(), // Generate temporary ID for tracking
		}

		// Parse CSV record
		propertyData, err := s.parseCSVRecord(record, rowNum)
		if err != nil {
			result.Success = false
			result.Error = err.Error()
			response.Failed++
			response.Results = append(response.Results, result)
			continue
		}

		// Create property
		property, err := s.createPropertyFromCSV(propertyData, req.OwnerID, req.CreatedBy, req.TenantID)
		if err != nil {
			result.Success = false
			result.Error = fmt.Sprintf("Failed to create property: %v", err)
			response.Failed++
			response.Results = append(response.Results, result)
			continue
		}

		result.PropertyID = property.ID

		// Save property if not validation-only mode
		if !req.Validate {
			if err := s.propertyRepo.Create(ctx, property); err != nil {
				result.Success = false
				result.Error = fmt.Sprintf("Failed to save property: %v", err)
				response.Failed++
				response.Results = append(response.Results, result)
				continue
			}
		}

		result.Success = true
		result.Message = fmt.Sprintf("Property processed successfully (row %d)", rowNum)
		response.Successful++
		response.Results = append(response.Results, result)
	}

	if req.Validate {
		response.Summary = fmt.Sprintf("Validation completed: %d valid, %d invalid out of %d rows",
			response.Successful, response.Failed, response.TotalRows)
	} else {
		response.Summary = fmt.Sprintf("Import completed: %d created, %d failed out of %d rows",
			response.Successful, response.Failed, response.TotalRows)
	}

	if s.logger != nil {
		s.logger.Info("Property CSV import completed",
			domain.Field{Key: "successful", Value: response.Successful},
			domain.Field{Key: "failed", Value: response.Failed})
	}

	return response, nil
}

// parseCSVRecord parses a CSV record into a PropertyCSVRecord
func (s *PropertyBulkService) parseCSVRecord(record []string, rowNum int) (*PropertyCSVRecord, error) {
	if len(record) < 10 {
		return nil, fmt.Errorf("row %d: insufficient columns (expected at least 10)", rowNum)
	}

	data := &PropertyCSVRecord{}

	// Required fields
	data.Title = strings.TrimSpace(record[0])
	if data.Title == "" {
		return nil, fmt.Errorf("row %d: title is required", rowNum)
	}

	data.PropertyType = strings.TrimSpace(record[2])
	if data.PropertyType == "" {
		return nil, fmt.Errorf("row %d: property type is required", rowNum)
	}

	data.City = strings.TrimSpace(record[4])
	if data.City == "" {
		return nil, fmt.Errorf("row %d: city is required", rowNum)
	}

	// Optional fields
	data.Description = strings.TrimSpace(record[1])
	data.Address = strings.TrimSpace(record[3])
	data.Neighborhood = strings.TrimSpace(record[5])
	data.Region = strings.TrimSpace(record[6])
	data.Country = strings.TrimSpace(record[7])

	// Numeric fields with validation
	if len(record) > 8 && record[8] != "" {
		if area, err := strconv.ParseFloat(record[8], 64); err == nil {
			data.TotalArea = area
		}
	}

	if len(record) > 9 && record[9] != "" {
		if bedrooms, err := strconv.Atoi(record[9]); err == nil {
			data.Bedrooms = bedrooms
		}
	}

	if len(record) > 10 && record[10] != "" {
		if bathrooms, err := strconv.Atoi(record[10]); err == nil {
			data.Bathrooms = bathrooms
		}
	}

	return data, nil
}

// createPropertyFromCSV creates a property from CSV data
func (s *PropertyBulkService) createPropertyFromCSV(data *PropertyCSVRecord, ownerID, createdBy, tenantID domain.ID) (*propertyDomain.Property, error) {
	// Map string property type to enum
	propertyType, err := s.mapPropertyType(data.PropertyType)
	if err != nil {
		return nil, err
	}

	// Create address
	address := domain.Address{
		Street:     data.Address,
		City:       data.City,
		PostalCode: "",
		Country:    "Senegal",
	}

	// Create property
	property, err := propertyDomain.NewProperty(
		data.Title,
		data.Description,
		propertyType,
		address,
		ownerID,
		createdBy,
		tenantID,
	)
	if err != nil {
		return nil, err
	}

	// Set additional fields
	property.City = data.City
	property.Neighborhood = data.Neighborhood
	property.Region = data.Region
	if data.Country != "" {
		property.Country = data.Country
	}

	// Set characteristics
	if data.TotalArea > 0 || data.Bedrooms > 0 || data.Bathrooms > 0 {
		characteristics := property.Characteristics

		if data.TotalArea > 0 {
			characteristics.TotalArea = data.TotalArea
		}
		if data.Bedrooms > 0 {
			characteristics.Bedrooms = data.Bedrooms
		}
		if data.Bathrooms > 0 {
			characteristics.Bathrooms = data.Bathrooms
		}
		if data.Floors > 0 {
			characteristics.Floors = data.Floors
		}
		if data.ParkingSpaces >= 0 {
			characteristics.ParkingSpaces = data.ParkingSpaces
		}
		if data.YearBuilt > 0 {
			characteristics.YearBuilt = &data.YearBuilt
		}

		// Map condition
		if data.Condition != "" {
			if condition, err := s.mapPropertyCondition(data.Condition); err == nil {
				characteristics.Condition = condition
			}
		}

		// Map furnishing
		if data.Furnishing != "" {
			if furnishing, err := s.mapFurnishingType(data.Furnishing); err == nil {
				characteristics.Furnishing = furnishing
			}
		}

		// Set utilities
		characteristics.Utilities.Electricity = data.Electricity
		characteristics.Utilities.Water = data.Water
		characteristics.Utilities.Gas = data.Gas
		characteristics.Utilities.Internet = data.Internet

		if err := property.UpdateCharacteristics(characteristics); err != nil {
			return nil, err
		}
	}

	// Set purchase price and current value
	if data.PurchasePrice > 0 {
		property.PurchasePrice = &domain.Money{
			Amount:   data.PurchasePrice,
			Currency: "XOF",
		}
	}
	if data.CurrentValue > 0 {
		property.CurrentValue = &domain.Money{
			Amount:   data.CurrentValue,
			Currency: "XOF",
		}
	}

	return property, nil
}

// Helper methods for mapping string values to enums

func (s *PropertyBulkService) mapPropertyType(typeStr string) (propertyDomain.PropertyType, error) {
	switch strings.ToLower(strings.TrimSpace(typeStr)) {
	case "residential":
		return propertyDomain.PropertyTypeResidential, nil
	case "house":
		return propertyDomain.PropertyTypeHouse, nil
	case "apartment":
		return propertyDomain.PropertyTypeApartment, nil
	case "condo", "condominium":
		return propertyDomain.PropertyTypeApartment, nil // Map condo to apartment
	case "commercial":
		return propertyDomain.PropertyTypeCommercial, nil
	case "land":
		return propertyDomain.PropertyTypeLand, nil
	case "warehouse":
		return propertyDomain.PropertyTypeWarehouse, nil
	case "office":
		return propertyDomain.PropertyTypeOffice, nil
	case "retail":
		return propertyDomain.PropertyTypeRetail, nil
	case "mixed_use", "mixed use":
		return propertyDomain.PropertyTypeCommercial, nil // Map mixed_use to commercial
	default:
		return "", fmt.Errorf("invalid property type: %s", typeStr)
	}
}

func (s *PropertyBulkService) mapPropertyCondition(conditionStr string) (propertyDomain.PropertyCondition, error) {
	switch strings.ToLower(strings.TrimSpace(conditionStr)) {
	case "excellent":
		return propertyDomain.PropertyConditionExcellent, nil
	case "good":
		return propertyDomain.PropertyConditionGood, nil
	case "fair":
		return propertyDomain.PropertyConditionFair, nil
	case "poor":
		return propertyDomain.PropertyConditionPoor, nil
	case "renovation_needed", "renovation needed":
		return propertyDomain.PropertyConditionRenovationNeeded, nil
	default:
		return "", fmt.Errorf("invalid property condition: %s", conditionStr)
	}
}

func (s *PropertyBulkService) mapFurnishingType(furnishingStr string) (propertyDomain.FurnishingType, error) {
	switch strings.ToLower(strings.TrimSpace(furnishingStr)) {
	case "unfurnished":
		return propertyDomain.FurnishingUnfurnished, nil
	case "semi_furnished", "semi furnished", "semi-furnished":
		return propertyDomain.FurnishingSemiFurnished, nil
	case "fully_furnished", "fully furnished", "fully-furnished":
		return propertyDomain.FurnishingFullyFurnished, nil
	default:
		return "", fmt.Errorf("invalid furnishing type: %s", furnishingStr)
	}
}
