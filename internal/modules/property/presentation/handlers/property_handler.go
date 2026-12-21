package handlers

import (
	"context"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/modules/property/application/services"
	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
)

// validPropertyStatuses contains all valid property status values
var validPropertyStatuses = map[propertyDomain.PropertyStatus]bool{
	propertyDomain.PropertyStatusDraft:             true,
	propertyDomain.PropertyStatusAvailable:         true,
	propertyDomain.PropertyStatusPartiallyRented:   true,
	propertyDomain.PropertyStatusFullyRented:       true,
	propertyDomain.PropertyStatusRented:            true,
	propertyDomain.PropertyStatusSold:              true,
	propertyDomain.PropertyStatusUnderConstruction: true,
	propertyDomain.PropertyStatusMaintenance:       true,
	propertyDomain.PropertyStatusTerminated:        true,
	propertyDomain.PropertyStatusInactive:          true,
}

// isValidPropertyStatus checks if a status string is a valid PropertyStatus
func isValidPropertyStatus(status string) bool {
	return validPropertyStatuses[propertyDomain.PropertyStatus(status)]
}

// getValidPropertyStatusList returns a comma-separated list of valid statuses
func getValidPropertyStatusList() string {
	return "draft, available, partially_rented, fully_rented, rented, sold, under_construction, maintenance, terminated, inactive"
}

// PropertyServiceInterface defines the interface that property services must implement
type PropertyServiceInterface interface {
	CreateProperty(ctx context.Context, req services.CreatePropertyRequest, userID, tenantID domain.ID) (*services.PropertyResponse, error)
	GetProperty(ctx context.Context, propertyID, userID, tenantID domain.ID) (*services.PropertyResponse, error)
	UpdateProperty(ctx context.Context, propertyID domain.ID, req services.UpdatePropertyRequest, userID, tenantID domain.ID) (*services.PropertyResponse, error)
	ChangePropertyStatus(ctx context.Context, propertyID domain.ID, status propertyDomain.PropertyStatus, reason string, userID, tenantID domain.ID) (*services.PropertyResponse, error)
	ListProperties(ctx context.Context, tenantID domain.ID, limit, offset int, statusFilter *propertyDomain.PropertyStatus, hasActiveEngagementType *string, hasAvailableUnit *bool) (*services.PropertiesResponse, error)
	ListAllProperties(ctx context.Context, tenantID domain.ID, limit, offset int) (*services.PropertiesResponse, error)
	ListPropertiesWithUnits(ctx context.Context, tenantID domain.ID, limit, offset int, statusFilter *propertyDomain.PropertyStatus, includeUnits bool, hasActiveEngagementType *string, hasAvailableUnit *bool) (*services.PropertiesResponse, error)
	ListPropertiesByOwner(ctx context.Context, ownerID, tenantID domain.ID, limit, offset int) (*services.PropertiesResponse, error)
	ListPropertiesByOwnerWithUnits(ctx context.Context, ownerID, tenantID domain.ID, limit, offset int, includeUnits bool) (*services.PropertiesResponse, error)
	SearchProperties(ctx context.Context, criteria propertyDomain.PropertySearchCriteria) (*services.PropertiesResponse, error)
	DeleteProperty(ctx context.Context, propertyID domain.ID, reason string, userID, tenantID domain.ID) error
	AddDocument(ctx context.Context, propertyID domain.ID, req services.AddDocumentRequest, userID, tenantID domain.ID) (*services.PropertyResponse, error)
	AddImage(ctx context.Context, propertyID domain.ID, req services.AddImageRequest, userID, tenantID domain.ID) (*services.PropertyResponse, error)
	RemoveImage(ctx context.Context, propertyID, imageID, userID, tenantID domain.ID) (*domain.ID, error)
	SetPrimaryImage(ctx context.Context, propertyID, imageID, userID, tenantID domain.ID) (*services.PropertyResponse, error)
	TransferOwnership(ctx context.Context, propertyID, newOwnerID domain.ID, reason string, userID, tenantID domain.ID) (*services.PropertyResponse, error)
	GetPropertyOwnerStats(ctx context.Context, ownerID, tenantID domain.ID) (map[string]interface{}, error)

	// Property Code operations
	ValidatePropertyCode(ctx context.Context, propertyCode string) (*services.PropertyCodeValidationResponse, error)
	FindPropertyByCode(ctx context.Context, propertyCode string) (*services.PropertyResponse, error)
	GeneratePropertyCode(ctx context.Context, tenantID, propertyID domain.ID) (*services.PropertyCodeResponse, error)
}

type PropertyHandler struct {
	propertyService PropertyServiceInterface
	ownerRepo       ownerDomain.OwnerRepository
}

func NewPropertyHandler(propertyService PropertyServiceInterface) *PropertyHandler {
	return &PropertyHandler{
		propertyService: propertyService,
	}
}

// NewPropertyHandlerWithOwnerRepo creates a new property handler with owner repository
// This enables proper user_id to owner_id lookup for property listing when user is a property owner
func NewPropertyHandlerWithOwnerRepo(propertyService PropertyServiceInterface, ownerRepo ownerDomain.OwnerRepository) *PropertyHandler {
	return &PropertyHandler{
		propertyService: propertyService,
		ownerRepo:       ownerRepo,
	}
}

// escapeCSVField escapes double quotes in CSV fields
func escapeCSVField(s string) string {
	// Replace double quotes with escaped double quotes
	result := ""
	for _, r := range s {
		if r == '"' {
			result += "\"\""
		} else {
			result += string(r)
		}
	}
	return result
}
