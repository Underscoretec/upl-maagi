package services

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"maagi/internal/modules/property/application/interfaces"
	"maagi/internal/modules/property/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// PropertyImportService implements the bulk import interface for properties
type PropertyImportService struct {
	propertyRepo interfaces.PropertyRepository
	logger       sharedDomain.Logger
}

// NewPropertyImportService creates a new property import service
func NewPropertyImportService(
	propertyRepo interfaces.PropertyRepository,
	logger sharedDomain.Logger,
) *PropertyImportService {
	return &PropertyImportService{
		propertyRepo: propertyRepo,
		logger:       logger,
	}
}

// ImportProperty imports a single property record
func (s *PropertyImportService) ImportProperty(
	ctx context.Context,
	record *sharedDomain.PropertyImportRecord,
	tenantID, userID sharedDomain.ID,
) (*sharedDomain.ImportRecordResult, error) {
	result := &sharedDomain.ImportRecordResult{
		RowNumber: record.RowNumber,
		Success:   false,
		Action:    sharedDomain.ImportActionFailed,
	}

	// Convert the import record to property domain model
	property, err := s.convertToPropertyDomain(record, tenantID, userID)
	if err != nil {
		result.ValidationErrors = []sharedDomain.ImportValidationError{
			{
				Field:   "property",
				Message: err.Error(),
				Code:    "CONVERSION_ERROR",
			},
		}
		return result, nil
	}

	// For now, just create new properties (can enhance with duplicate detection later)
	err = s.propertyRepo.Create(ctx, property)
	if err != nil {
		result.ProcessingErrors = []sharedDomain.ProcessingError{
			{
				Code:    "SAVE_ERROR",
				Message: err.Error(),
			},
		}
		return result, nil
	}

	result.Success = true
	result.Action = sharedDomain.ImportActionCreated
	result.EntityID = &property.ID

	return result, nil
}

// convertToPropertyDomain converts an import record to property domain model
func (s *PropertyImportService) convertToPropertyDomain(
	record *sharedDomain.PropertyImportRecord,
	tenantID, userID sharedDomain.ID,
) (*domain.Property, error) {
	// Parse numeric fields
	bedrooms := 0
	if record.Bedrooms != "" {
		b, err := strconv.Atoi(record.Bedrooms)
		if err != nil {
			return nil, fmt.Errorf("invalid bedrooms value: %s", record.Bedrooms)
		}
		bedrooms = b
	}

	bathrooms := 0
	if record.Bathrooms != "" {
		b, err := strconv.Atoi(record.Bathrooms)
		if err != nil {
			return nil, fmt.Errorf("invalid bathrooms value: %s", record.Bathrooms)
		}
		bathrooms = b
	}

	// Parse property type
	propertyType, err := s.parsePropertyType(record.PropertyType)
	if err != nil {
		return nil, fmt.Errorf("invalid property type: %s", record.PropertyType)
	}

	// Parse area values
	totalArea, err := s.parseFloatValue(record.TotalArea, "total_area")
	if err != nil {
		return nil, err
	}

	livingArea, _ := s.parseFloatValue(record.LivingArea, "living_area")

	// Parse year built
	var yearBuilt *int
	if record.YearBuilt != "" {
		y, err := strconv.Atoi(record.YearBuilt)
		if err != nil {
			return nil, fmt.Errorf("invalid year built: %s", record.YearBuilt)
		}
		yearBuilt = &y
	}

	// Create address
	address := sharedDomain.Address{
		Street:     record.AddressStreet,
		City:       record.AddressCity,
		Country:    record.AddressCountry,
		PostalCode: record.PostalCode,
	}

	// Create GPS coordinates if provided
	var gps *domain.GPSCoordinates
	if record.Latitude != "" && record.Longitude != "" {
		lat, err1 := strconv.ParseFloat(record.Latitude, 64)
		lng, err2 := strconv.ParseFloat(record.Longitude, 64)
		if err1 == nil && err2 == nil {
			gps = &domain.GPSCoordinates{
				Latitude:  lat,
				Longitude: lng,
			}
		}
	}

	// Parse living area pointer
	var livingAreaPtr *float64
	if livingArea > 0 {
		livingAreaPtr = &livingArea
	}

	// Create characteristics
	characteristics := domain.PropertyCharacteristics{
		TotalArea:  totalArea,
		LivingArea: livingAreaPtr,
		Bedrooms:   bedrooms,
		Bathrooms:  bathrooms,
		YearBuilt:  yearBuilt,
		Condition:  s.parseCondition(record.Condition),
		Furnishing: s.parseFurnishing(record.Furnishing),
	}

	// Create property domain object using the constructor
	property, err := domain.NewProperty(
		record.Title,
		record.Description,
		propertyType,
		address,
		record.OwnerID, // Use the resolved owner ID from bulk import service
		userID,
		tenantID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create property: %w", err)
	}

	// Set additional fields that aren't part of the constructor
	property.Neighborhood = record.Neighborhood
	property.City = record.AddressCity
	property.Region = record.AddressRegion
	property.Country = record.AddressCountry
	property.GPS = gps

	// Update characteristics
	property.Characteristics = characteristics

	return property, nil
}

// Helper functions for parsing
func (s *PropertyImportService) parsePropertyType(typeStr string) (domain.PropertyType, error) {
	switch strings.ToLower(typeStr) {
	case "residential":
		return domain.PropertyTypeResidential, nil
	case "house":
		return domain.PropertyTypeHouse, nil
	case "apartment":
		return domain.PropertyTypeApartment, nil
	case "condo":
		return domain.PropertyTypeApartment, nil // Map condo to apartment
	case "commercial":
		return domain.PropertyTypeCommercial, nil
	case "land":
		return domain.PropertyTypeLand, nil
	case "warehouse":
		return domain.PropertyTypeWarehouse, nil
	case "office":
		return domain.PropertyTypeOffice, nil
	case "retail":
		return domain.PropertyTypeRetail, nil
	case "mixed_use":
		return domain.PropertyTypeCommercial, nil // Map mixed_use to commercial
	default:
		return "", fmt.Errorf("unknown property type: %s", typeStr)
	}
}

func (s *PropertyImportService) parseFloatValue(value, fieldName string) (float64, error) {
	if value == "" {
		return 0, nil
	}
	f, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid %s value: %s", fieldName, value)
	}
	return f, nil
}

func (s *PropertyImportService) parseCondition(condition string) domain.PropertyCondition {
	switch strings.ToLower(condition) {
	case "excellent":
		return domain.PropertyConditionExcellent
	case "good":
		return domain.PropertyConditionGood
	case "fair":
		return domain.PropertyConditionFair
	case "poor":
		return domain.PropertyConditionPoor
	default:
		return domain.PropertyConditionGood // Default value
	}
}

func (s *PropertyImportService) parseFurnishing(furnishing string) domain.FurnishingType {
	switch strings.ToLower(furnishing) {
	case "furnished", "fully_furnished":
		return domain.FurnishingFullyFurnished
	case "semi_furnished", "semi-furnished":
		return domain.FurnishingSemiFurnished
	case "unfurnished":
		return domain.FurnishingUnfurnished
	default:
		return domain.FurnishingUnfurnished // Default value
	}
}
