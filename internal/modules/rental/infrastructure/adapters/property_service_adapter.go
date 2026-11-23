package adapters

import (
	"context"
	"fmt"
	"time"

	propertyServices "maagi/internal/modules/property/application/services"
	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/modules/rental/application/interfaces"
	"maagi/internal/shared/domain"
)

// PropertyServiceAdapter adapts the property service to the rental module interface
type PropertyServiceAdapter struct {
	propertyService *propertyServices.PropertyService
	logger          domain.Logger
}

// NewPropertyServiceAdapter creates a new property service adapter
func NewPropertyServiceAdapter(propertyService *propertyServices.PropertyService, logger domain.Logger) *PropertyServiceAdapter {
	return &PropertyServiceAdapter{
		propertyService: propertyService,
		logger:          logger,
	}
}

// GetProperty retrieves property information needed by rental module
func (a *PropertyServiceAdapter) GetProperty(ctx context.Context, propertyID, userID, tenantID domain.ID) (*interfaces.PropertyInfo, error) {
	response, err := a.propertyService.GetProperty(ctx, propertyID, userID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get property: %w", err)
	}

	property := response.Property
	
	// Convert to rental module PropertyInfo
	propertyInfo := &interfaces.PropertyInfo{
		ID:           property.ID,
		Title:        property.Title,
		PropertyType: property.PropertyType,
		Status:       property.PropertyStatus,
		Address:      property.Address,
		OwnerID:      property.OwnerID,
		Characteristics: property.Characteristics,
		Features:     property.Characteristics.Features,
		Images:       convertPropertyImages(property.Images),
	}

	// Estimate monthly rent range based on property characteristics
	if property.CurrentValue != nil {
		estimatedRent := estimateMonthlyRent(*property.CurrentValue, property.PropertyType, property.Characteristics)
		propertyInfo.MonthlyRentRange = &interfaces.MoneyRange{
			Min:      domain.Money{Amount: int64(float64(estimatedRent.Amount) * 0.8), Currency: estimatedRent.Currency},
			Max:      domain.Money{Amount: int64(float64(estimatedRent.Amount) * 1.2), Currency: estimatedRent.Currency},
			Currency: estimatedRent.Currency,
		}
	}

	return propertyInfo, nil
}

// ChangePropertyStatus changes the property status
func (a *PropertyServiceAdapter) ChangePropertyStatus(ctx context.Context, propertyID domain.ID, status interfaces.PropertyStatus, reason string, userID, tenantID domain.ID) error {
	propertyStatus := convertToPropertyDomainStatus(status)
	_, err := a.propertyService.ChangePropertyStatus(ctx, propertyID, propertyStatus, reason, userID, tenantID)
	return err
}

// ValidatePropertyAvailability checks if a property is available for rental
func (a *PropertyServiceAdapter) ValidatePropertyAvailability(ctx context.Context, propertyID domain.ID, tenantID domain.ID) (*interfaces.PropertyAvailability, error) {
	// Get property details
	response, err := a.propertyService.GetProperty(ctx, propertyID, domain.NewID(), tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get property: %w", err)
	}

	property := response.Property
	availability := &interfaces.PropertyAvailability{
		IsAvailable: property.CanBeRented(),
	}

	if !availability.IsAvailable {
		switch property.PropertyStatus {
		case propertyDomain.PropertyStatusRented:
			availability.ReasonUnavailable = "Property is currently rented"
		case propertyDomain.PropertyStatusSold:
			availability.ReasonUnavailable = "Property has been sold"
		case propertyDomain.PropertyStatusMaintenance:
			availability.ReasonUnavailable = "Property is under maintenance"
		case propertyDomain.PropertyStatusInactive:
			availability.ReasonUnavailable = "Property is inactive"
		default:
			availability.ReasonUnavailable = "Property is not available"
		}
	} else {
		// Property is available immediately
		now := time.Now()
		availability.AvailableFrom = &now
	}

	return availability, nil
}

// GetPropertyDetails retrieves detailed property information
func (a *PropertyServiceAdapter) GetPropertyDetails(ctx context.Context, propertyID domain.ID, tenantID domain.ID) (*interfaces.PropertyDetails, error) {
	response, err := a.propertyService.GetProperty(ctx, propertyID, domain.NewID(), tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get property: %w", err)
	}

	property := response.Property
	
	// Convert to PropertyDetails
	details := &interfaces.PropertyDetails{
		PropertyInfo: interfaces.PropertyInfo{
			ID:           property.ID,
			Title:        property.Title,
			PropertyType: property.PropertyType,
			Status:       property.PropertyStatus,
			Address:      property.Address,
			OwnerID:      property.OwnerID,
			Characteristics: property.Characteristics,
			Features:     property.Characteristics.Features,
			Images:       convertPropertyImages(property.Images),
		},
		LegalInfo:       property.LegalInfo,
		MaintenanceInfo: convertMaintenanceInfo(property),
		Documents:       convertPropertyDocuments(property.Documents),
	}

	return details, nil
}

// ListPropertiesByOwner lists properties for a specific owner
func (a *PropertyServiceAdapter) ListPropertiesByOwner(ctx context.Context, ownerID, tenantID domain.ID, limit, offset int) ([]*interfaces.PropertyInfo, int64, error) {
	response, err := a.propertyService.ListPropertiesByOwner(ctx, ownerID, tenantID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list properties by owner: %w", err)
	}

	properties := make([]*interfaces.PropertyInfo, len(response.Properties))
	for i, property := range response.Properties {
		properties[i] = &interfaces.PropertyInfo{
			ID:           property.ID,
			Title:        property.Title,
			PropertyType: property.PropertyType,
			Status:       property.PropertyStatus,
			Address:      property.Address,
			OwnerID:      property.OwnerID,
			Characteristics: property.Characteristics,
			Features:     property.Characteristics.Features,
			Images:       convertPropertyImages(property.Images),
		}
	}

	return properties, response.Total, nil
}

// Helper functions for conversion

func convertPropertyStatus(status propertyDomain.PropertyStatus) interfaces.PropertyStatus {
	switch status {
	case propertyDomain.PropertyStatusAvailable:
		return interfaces.PropertyStatusAvailable
	case propertyDomain.PropertyStatusRented:
		return interfaces.PropertyStatusRented
	default:
		return interfaces.PropertyStatusUnavailable
	}
}

func convertToPropertyDomainStatus(status interfaces.PropertyStatus) propertyDomain.PropertyStatus {
	switch status {
	case interfaces.PropertyStatusAvailable:
		return propertyDomain.PropertyStatusAvailable
	case interfaces.PropertyStatusRented:
		return propertyDomain.PropertyStatusRented
	default:
		return propertyDomain.PropertyStatusInactive
	}
}

func convertPropertyImages(images []propertyDomain.PropertyImage) []interfaces.PropertyImageInfo {
	result := make([]interfaces.PropertyImageInfo, len(images))
	for i, img := range images {
		result[i] = interfaces.PropertyImageInfo{
			ID:           img.ID,
			ImageType:    img.ImageType,
			Title:        img.Title,
			ImageURL:     img.ImageURL,
			ThumbnailURL: img.ThumbnailURL,
			IsPrimary:    img.IsPrimary,
		}
	}
	return result
}

func convertPropertyDocuments(documents []propertyDomain.PropertyDocument) []interfaces.PropertyDocumentInfo {
	result := make([]interfaces.PropertyDocumentInfo, len(documents))
	for i, doc := range documents {
		result[i] = interfaces.PropertyDocumentInfo{
			ID:           doc.ID,
			DocumentType: doc.DocumentType,
			Title:        doc.Title,
			FileURL:      doc.FileURL,
			IsVerified:   doc.IsVerified,
			UploadedAt:   doc.UploadedAt,
		}
	}
	return result
}

func convertMaintenanceInfo(property *propertyDomain.Property) interfaces.PropertyMaintenanceInfo {
	// Placeholder implementation - would integrate with actual maintenance system
	return interfaces.PropertyMaintenanceInfo{
		LastInspectionAt:  property.LastInspectionAt,
		PendingRequests:   len(property.MaintenanceRequests), // This would be a count query in real implementation
		CompletedRequests: 0, // Would be calculated from maintenance records
		MaintenanceCost:   domain.Money{Amount: 0, Currency: "XOF"}, // Would be summed from maintenance records
	}
}

// estimateMonthlyRent provides a rough estimate of monthly rent based on property value
func estimateMonthlyRent(propertyValue domain.Money, propertyType propertyDomain.PropertyType, characteristics propertyDomain.PropertyCharacteristics) domain.Money {
	// Simple estimation logic - in practice this would be more sophisticated
	var rentRatio float64

	switch propertyType {
	case propertyDomain.PropertyTypeApartment:
		rentRatio = 0.008 // 0.8% of property value per month
	case propertyDomain.PropertyTypeHouse:
		rentRatio = 0.007 // 0.7% of property value per month
	case propertyDomain.PropertyTypeResidential:
		rentRatio = 0.009 // 0.9% of property value per month
	case propertyDomain.PropertyTypeCommercial:
		rentRatio = 0.012 // 1.2% of property value per month
	default:
		rentRatio = 0.008 // Default ratio
	}

	// Adjust based on characteristics
	if characteristics.Bedrooms >= 3 {
		rentRatio += 0.001
	}
	if characteristics.Features.HasPool {
		rentRatio += 0.0005
	}
	if characteristics.Features.HasGarden {
		rentRatio += 0.0003
	}

	estimatedRent := int64(float64(propertyValue.Amount) * rentRatio)
	
	// Round to nearest 5000 XOF for practical pricing
	estimatedRent = ((estimatedRent + 2500) / 5000) * 5000

	return domain.Money{
		Amount:   estimatedRent,
		Currency: propertyValue.Currency,
	}
}