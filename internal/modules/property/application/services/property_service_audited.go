package services

import (
	"context"
	"fmt"

	"maagi/internal/modules/property/application/interfaces"
	propertyDomain "maagi/internal/modules/property/domain"
	reportingServices "maagi/internal/modules/reporting/application/services"
	userServices "maagi/internal/modules/user/application/services"
	"maagi/internal/shared/domain"
)

// AuditedPropertyService wraps PropertyService to add audit logging
type AuditedPropertyService struct {
	base            *PropertyService
	activityService *userServices.UserActivityService
}

// NewAuditedPropertyService creates a new audited property service
func NewAuditedPropertyService(propertyRepo interfaces.PropertyRepository, activityService *userServices.UserActivityService, kpiTracker *reportingServices.KPITrackerService, currencyResolver CurrencyResolver) *AuditedPropertyService {
	base := NewPropertyService(propertyRepo, kpiTracker, currencyResolver)
	return &AuditedPropertyService{
		base:            base,
		activityService: activityService,
	}
}

// NewAuditedPropertyServiceWithBase creates a new audited property service with a pre-configured base service
func NewAuditedPropertyServiceWithBase(baseService *PropertyService, activityService *userServices.UserActivityService) *AuditedPropertyService {
	return &AuditedPropertyService{
		base:            baseService,
		activityService: activityService,
	}
}

// CreateProperty creates a new property with audit logging
func (s *AuditedPropertyService) CreateProperty(ctx context.Context, req CreatePropertyRequest, createdBy, tenantID domain.ID) (*PropertyResponse, error) {
	// Track the activity
	activityCtx := userServices.ActivityContext{
		Tags: []string{"property", "create"},
		Metadata: domain.JSONMap{
			"property_type": string(req.PropertyType),
			"owner_id":      req.OwnerID.String(),
			"city":          req.City,
			"title":         req.Title,
		},
	}

	activity, err := s.activityService.TrackActivityWithDetails(
		ctx,
		createdBy,
		tenantID,
		"create_property",
		"property",
		userServices.ActivityCategoryProperty,
		userServices.ActivitySeverityInfo,
		fmt.Sprintf("Creating property '%s' in %s", req.Title, req.City),
		nil,
		nil,
		activityCtx,
	)
	if err != nil {
		// Log error but continue
		fmt.Printf("Failed to track property creation activity: %v\n", err)
	}

	// Execute the base operation
	response, err := s.base.CreateProperty(ctx, req, createdBy, tenantID)
	if err != nil {
		// Mark activity as failed
		if activity != nil {
			_ = s.activityService.FailActivity(ctx, activity.ID, tenantID, err.Error(), "PROPERTY_CREATE_FAILED")
		}
		return nil, err
	}

	// Mark activity as completed and log the changes
	if activity != nil {
		_ = s.activityService.CompleteActivity(ctx, activity.ID, tenantID)
		// Update activity with resource ID
		if response.Property != nil {
			activity.SetResourceID(response.Property.ID)
			activity.SetRelatedProperty(response.Property.ID)
		}
	}

	return response, nil
}

// UpdateProperty updates a property with audit logging
func (s *AuditedPropertyService) UpdateProperty(ctx context.Context, propertyID domain.ID, req UpdatePropertyRequest, userID, tenantID domain.ID) (*PropertyResponse, error) {
	// Get the current property to track changes
	currentProperty, err := s.base.GetProperty(ctx, propertyID, userID, tenantID)
	if err != nil {
		return nil, err
	}

	// Prepare field changes tracking
	var fieldChanges []userServices.FieldChange

	// Track specific field changes
	if req.Title != nil && *req.Title != currentProperty.Property.Title {
		fieldChanges = append(fieldChanges, userServices.FieldChange{
			Field:    "title",
			OldValue: userServices.NewFieldValue(currentProperty.Property.Title),
			NewValue: userServices.NewFieldValue(*req.Title),
			Action:   "updated",
		})
	}

	if req.Description != nil && *req.Description != currentProperty.Property.Description {
		fieldChanges = append(fieldChanges, userServices.FieldChange{
			Field:    "description",
			OldValue: userServices.NewFieldValue(currentProperty.Property.Description),
			NewValue: userServices.NewFieldValue(*req.Description),
			Action:   "updated",
		})
	}

	if req.City != nil && *req.City != currentProperty.Property.City {
		fieldChanges = append(fieldChanges, userServices.FieldChange{
			Field:    "city",
			OldValue: userServices.NewFieldValue(currentProperty.Property.City),
			NewValue: userServices.NewFieldValue(*req.City),
			Action:   "updated",
		})
	}

	// Track the activity
	activityCtx := userServices.ActivityContext{
		Tags: []string{"property", "update"},
		Metadata: domain.JSONMap{
			"property_id":   propertyID.String(),
			"change_count":  len(fieldChanges),
			"property_type": string(currentProperty.Property.PropertyType),
		},
	}

	activity, err := s.activityService.TrackActivityWithDetails(
		ctx,
		userID,
		tenantID,
		"update_property",
		"property",
		userServices.ActivityCategoryProperty,
		userServices.ActivitySeverityInfo,
		fmt.Sprintf("Updating property '%s'", currentProperty.Property.Title),
		&propertyID,
		fieldChanges,
		activityCtx,
	)
	if err != nil {
		fmt.Printf("Failed to track property update activity: %v\n", err)
	}

	// Execute the base operation
	response, err := s.base.UpdateProperty(ctx, propertyID, req, userID, tenantID)
	if err != nil {
		if activity != nil {
			_ = s.activityService.FailActivity(ctx, activity.ID, tenantID, err.Error(), "PROPERTY_UPDATE_FAILED")
		}
		return nil, err
	}

	// Mark activity as completed
	if activity != nil {
		_ = s.activityService.CompleteActivity(ctx, activity.ID, tenantID)
		activity.SetRelatedProperty(propertyID)
	}

	return response, nil
}

// ChangePropertyStatus changes property status with audit logging
func (s *AuditedPropertyService) ChangePropertyStatus(ctx context.Context, propertyID domain.ID, status propertyDomain.PropertyStatus, reason string, userID, tenantID domain.ID) (*PropertyResponse, error) {
	// Get current property for tracking
	currentProperty, err := s.base.GetProperty(ctx, propertyID, userID, tenantID)
	if err != nil {
		return nil, err
	}

	fieldChanges := []userServices.FieldChange{
		{
			Field:    "status",
			OldValue: userServices.NewFieldValue(string(currentProperty.Property.PropertyStatus)),
			NewValue: userServices.NewFieldValue(string(status)),
			Action:   "updated",
		},
	}

	// Track the activity
	activityCtx := userServices.ActivityContext{
		Tags: []string{"property", "status_change"},
		Metadata: domain.JSONMap{
			"property_id": propertyID.String(),
			"old_status":  string(currentProperty.Property.PropertyStatus),
			"new_status":  string(status),
			"reason":      reason,
		},
	}

	severity := userServices.ActivitySeverityInfo
	if status == propertyDomain.PropertyStatusInactive {
		severity = userServices.ActivitySeverityWarning
	}

	activity, err := s.activityService.TrackActivityWithDetails(
		ctx,
		userID,
		tenantID,
		"change_property_status",
		"property",
		userServices.ActivityCategoryProperty,
		severity,
		fmt.Sprintf("Changed status of property '%s' from %s to %s: %s",
			currentProperty.Property.Title,
			currentProperty.Property.PropertyStatus,
			status,
			reason),
		&propertyID,
		fieldChanges,
		activityCtx,
	)
	if err != nil {
		fmt.Printf("Failed to track property status change activity: %v\n", err)
	}

	// Execute the base operation
	response, err := s.base.ChangePropertyStatus(ctx, propertyID, status, reason, userID, tenantID)
	if err != nil {
		if activity != nil {
			_ = s.activityService.FailActivity(ctx, activity.ID, tenantID, err.Error(), "PROPERTY_STATUS_CHANGE_FAILED")
		}
		return nil, err
	}

	// Mark activity as completed
	if activity != nil {
		_ = s.activityService.CompleteActivity(ctx, activity.ID, tenantID)
		activity.SetRelatedProperty(propertyID)
	}

	return response, nil
}

// TransferOwnership transfers property ownership with audit logging
func (s *AuditedPropertyService) TransferOwnership(ctx context.Context, propertyID, newOwnerID domain.ID, reason string, transferredBy, tenantID domain.ID) (*PropertyResponse, error) {
	// Get current property for tracking
	currentProperty, err := s.base.GetProperty(ctx, propertyID, transferredBy, tenantID)
	if err != nil {
		return nil, err
	}

	fieldChanges := []userServices.FieldChange{
		{
			Field:    "owner_id",
			OldValue: userServices.NewFieldValue(currentProperty.Property.OwnerID.String()),
			NewValue: userServices.NewFieldValue(newOwnerID.String()),
			Action:   "updated",
		},
	}

	// Track the activity with high severity
	activityCtx := userServices.ActivityContext{
		Tags: []string{"property", "ownership", "transfer"},
		Metadata: domain.JSONMap{
			"property_id":   propertyID.String(),
			"old_owner_id":  currentProperty.Property.OwnerID.String(),
			"new_owner_id":  newOwnerID.String(),
			"reason":        reason,
			"property_type": string(currentProperty.Property.PropertyType),
		},
	}

	activity, err := s.activityService.TrackActivityWithDetails(
		ctx,
		transferredBy,
		tenantID,
		"transfer_property_ownership",
		"property",
		userServices.ActivityCategoryProperty,
		userServices.ActivitySeverityWarning, // High severity for ownership changes
		fmt.Sprintf("Transferred ownership of property '%s' from %s to %s: %s",
			currentProperty.Property.Title,
			currentProperty.Property.OwnerID.String(),
			newOwnerID.String(),
			reason),
		&propertyID,
		fieldChanges,
		activityCtx,
	)
	if err != nil {
		fmt.Printf("Failed to track property ownership transfer activity: %v\n", err)
	}

	// Execute the base operation
	response, err := s.base.TransferOwnership(ctx, propertyID, newOwnerID, reason, transferredBy, tenantID)
	if err != nil {
		if activity != nil {
			_ = s.activityService.FailActivity(ctx, activity.ID, tenantID, err.Error(), "PROPERTY_OWNERSHIP_TRANSFER_FAILED")
		}
		return nil, err
	}

	// Mark activity as completed and add compliance flag
	if activity != nil {
		_ = s.activityService.CompleteActivity(ctx, activity.ID, tenantID)
		activity.SetRelatedProperty(propertyID)
		activity.AddComplianceFlag("ownership_change")
	}

	return response, nil
}

// AddDocument adds a document to a property with audit logging
func (s *AuditedPropertyService) AddDocument(ctx context.Context, propertyID domain.ID, req AddDocumentRequest, uploadedBy, tenantID domain.ID) (*PropertyResponse, error) {
	// Track the activity
	activityCtx := userServices.ActivityContext{
		Tags: []string{"property", "document", "upload"},
		Metadata: domain.JSONMap{
			"property_id":   propertyID.String(),
			"document_type": string(req.DocumentType),
			"file_name":     req.FileName,
			"file_size":     req.FileSize,
			"mime_type":     req.MimeType,
		},
	}

	activity, err := s.activityService.TrackActivityWithDetails(
		ctx,
		uploadedBy,
		tenantID,
		"add_property_document",
		"document",
		userServices.ActivityCategoryProperty,
		userServices.ActivitySeverityInfo,
		fmt.Sprintf("Added document '%s' (%s) to property", req.Title, req.DocumentType),
		&propertyID,
		nil,
		activityCtx,
	)
	if err != nil {
		fmt.Printf("Failed to track document upload activity: %v\n", err)
	}

	// Execute the base operation
	response, err := s.base.AddDocument(ctx, propertyID, req, uploadedBy, tenantID)
	if err != nil {
		if activity != nil {
			_ = s.activityService.FailActivity(ctx, activity.ID, tenantID, err.Error(), "DOCUMENT_UPLOAD_FAILED")
		}
		return nil, err
	}

	// Mark activity as completed
	if activity != nil {
		_ = s.activityService.CompleteActivity(ctx, activity.ID, tenantID)
		activity.SetRelatedProperty(propertyID)
	}

	return response, nil
}

// DeleteProperty deletes a property with audit logging
func (s *AuditedPropertyService) DeleteProperty(ctx context.Context, propertyID domain.ID, reason string, userID, tenantID domain.ID) error {
	// Get current property for tracking
	currentProperty, err := s.base.GetProperty(ctx, propertyID, userID, tenantID)
	if err != nil {
		return err
	}

	// Track the activity with critical severity
	activityCtx := userServices.ActivityContext{
		Tags: []string{"property", "delete"},
		Metadata: domain.JSONMap{
			"property_id":    propertyID.String(),
			"property_title": currentProperty.Property.Title,
			"property_type":  string(currentProperty.Property.PropertyType),
			"owner_id":       currentProperty.Property.OwnerID.String(),
			"reason":         reason,
		},
	}

	activity, err := s.activityService.TrackActivityWithDetails(
		ctx,
		userID,
		tenantID,
		"delete_property",
		"property",
		userServices.ActivityCategoryProperty,
		userServices.ActivitySeverityCritical,
		fmt.Sprintf("Deleted property '%s': %s", currentProperty.Property.Title, reason),
		&propertyID,
		nil,
		activityCtx,
	)
	if err != nil {
		fmt.Printf("Failed to track property deletion activity: %v\n", err)
	}

	// Execute the base operation
	err = s.base.DeleteProperty(ctx, propertyID, reason, userID, tenantID)
	if err != nil {
		if activity != nil {
			_ = s.activityService.FailActivity(ctx, activity.ID, tenantID, err.Error(), "PROPERTY_DELETE_FAILED")
		}
		return err
	}

	// Mark activity as completed and add compliance flags
	if activity != nil {
		_ = s.activityService.CompleteActivity(ctx, activity.ID, tenantID)
		activity.SetRelatedProperty(propertyID)
		activity.AddComplianceFlag("property_deletion")
		activity.AddSecurityFlag("data_deletion", "high", "Property was deleted from system")
	}

	return nil
}

// Delegate read-only operations without audit logging (to avoid noise)
func (s *AuditedPropertyService) GetProperty(ctx context.Context, propertyID, userID, tenantID domain.ID) (*PropertyResponse, error) {
	return s.base.GetProperty(ctx, propertyID, userID, tenantID)
}

func (s *AuditedPropertyService) ListProperties(ctx context.Context, tenantID domain.ID, limit, offset int, statusFilter *propertyDomain.PropertyStatus, hasActiveEngagementType *string, hasAvailableUnit *bool) (*PropertiesResponse, error) {
	return s.base.ListProperties(ctx, tenantID, limit, offset, statusFilter, hasActiveEngagementType, hasAvailableUnit)
}

// ListAllProperties — pass-through to base (no audit event; read-only export
// flow, no PII access surfaced beyond what ListProperties already exposes).
func (s *AuditedPropertyService) ListAllProperties(ctx context.Context, tenantID domain.ID, limit, offset int) (*PropertiesResponse, error) {
	return s.base.ListAllProperties(ctx, tenantID, limit, offset)
}

func (s *AuditedPropertyService) ListPropertiesWithUnits(ctx context.Context, tenantID domain.ID, limit, offset int, statusFilter *propertyDomain.PropertyStatus, includeUnits bool, hasActiveEngagementType *string, hasAvailableUnit *bool) (*PropertiesResponse, error) {
	return s.base.ListPropertiesWithUnits(ctx, tenantID, limit, offset, statusFilter, includeUnits, hasActiveEngagementType, hasAvailableUnit)
}

func (s *AuditedPropertyService) ListPropertiesByOwner(ctx context.Context, ownerID, tenantID domain.ID, limit, offset int) (*PropertiesResponse, error) {
	return s.base.ListPropertiesByOwner(ctx, ownerID, tenantID, limit, offset)
}

func (s *AuditedPropertyService) ListPropertiesByOwnerWithUnits(ctx context.Context, ownerID, tenantID domain.ID, limit, offset int, includeUnits bool) (*PropertiesResponse, error) {
	return s.base.ListPropertiesByOwnerWithUnits(ctx, ownerID, tenantID, limit, offset, includeUnits)
}

func (s *AuditedPropertyService) SearchProperties(ctx context.Context, criteria propertyDomain.PropertySearchCriteria) (*PropertiesResponse, error) {
	return s.base.SearchProperties(ctx, criteria)
}

func (s *AuditedPropertyService) GetPropertyStatusCounts(ctx context.Context, tenantID domain.ID) (*PropertyStatusCounts, error) {
	return s.base.GetPropertyStatusCounts(ctx, tenantID)
}

func (s *AuditedPropertyService) GetPropertyOwnerStats(ctx context.Context, ownerID, tenantID domain.ID) (map[string]interface{}, error) {
	return s.base.GetPropertyOwnerStats(ctx, ownerID, tenantID)
}

// Delegate other operations with audit logging
func (s *AuditedPropertyService) AddImage(ctx context.Context, propertyID domain.ID, req AddImageRequest, uploadedBy, tenantID domain.ID) (*PropertyResponse, error) {
	// Track the activity
	activityCtx := userServices.ActivityContext{
		Tags: []string{"property", "image", "upload"},
		Metadata: domain.JSONMap{
			"property_id": propertyID.String(),
			"image_type":  string(req.ImageType),
			"file_name":   req.FileName,
			"file_size":   req.FileSize,
			"width":       req.Width,
			"height":      req.Height,
		},
	}

	activity, err := s.activityService.TrackActivityWithDetails(
		ctx,
		uploadedBy,
		tenantID,
		"add_property_image",
		"image",
		userServices.ActivityCategoryProperty,
		userServices.ActivitySeverityInfo,
		fmt.Sprintf("Added image '%s' (%s) to property", req.Title, req.ImageType),
		&propertyID,
		nil,
		activityCtx,
	)
	if err != nil {
		fmt.Printf("Failed to track image upload activity: %v\n", err)
	}

	// Execute the base operation
	response, err := s.base.AddImage(ctx, propertyID, req, uploadedBy, tenantID)
	if err != nil {
		if activity != nil {
			_ = s.activityService.FailActivity(ctx, activity.ID, tenantID, err.Error(), "IMAGE_UPLOAD_FAILED")
		}
		return nil, err
	}

	// Mark activity as completed
	if activity != nil {
		_ = s.activityService.CompleteActivity(ctx, activity.ID, tenantID)
		activity.SetRelatedProperty(propertyID)
	}

	return response, nil
}

// RemoveImage soft-deletes a property image with audit logging.
// Returns the FileID so the caller can schedule async S3 cleanup.
func (s *AuditedPropertyService) RemoveImage(ctx context.Context, propertyID, imageID, userID, tenantID domain.ID) (*domain.ID, error) {
	activityCtx := userServices.ActivityContext{
		Tags: []string{"property", "image", "delete"},
		Metadata: domain.JSONMap{
			"property_id": propertyID.String(),
			"image_id":    imageID.String(),
		},
	}

	activity, err := s.activityService.TrackActivityWithDetails(
		ctx,
		userID,
		tenantID,
		"remove_property_image",
		"image",
		userServices.ActivityCategoryProperty,
		userServices.ActivitySeverityInfo,
		"Removed image from property",
		&propertyID,
		nil,
		activityCtx,
	)
	if err != nil {
		fmt.Printf("Failed to track image removal activity: %v\n", err)
	}

	fileID, err := s.base.RemoveImage(ctx, propertyID, imageID, userID, tenantID)
	if err != nil {
		if activity != nil {
			_ = s.activityService.FailActivity(ctx, activity.ID, tenantID, err.Error(), "IMAGE_REMOVE_FAILED")
		}
		return nil, err
	}

	if activity != nil {
		_ = s.activityService.CompleteActivity(ctx, activity.ID, tenantID)
		activity.SetRelatedProperty(propertyID)
	}

	return fileID, nil
}

func (s *AuditedPropertyService) SetPrimaryImage(ctx context.Context, propertyID, imageID domain.ID, userID, tenantID domain.ID) (*PropertyResponse, error) {
	// Track the activity
	activityCtx := userServices.ActivityContext{
		Tags: []string{"property", "image", "primary"},
		Metadata: domain.JSONMap{
			"property_id": propertyID.String(),
			"image_id":    imageID.String(),
		},
	}

	activity, err := s.activityService.TrackActivityWithDetails(
		ctx,
		userID,
		tenantID,
		"set_primary_property_image",
		"image",
		userServices.ActivityCategoryProperty,
		userServices.ActivitySeverityInfo,
		"Set primary image for property",
		&propertyID,
		nil,
		activityCtx,
	)
	if err != nil {
		fmt.Printf("Failed to track set primary image activity: %v\n", err)
	}

	// Execute the base operation
	response, err := s.base.SetPrimaryImage(ctx, propertyID, imageID, userID, tenantID)
	if err != nil {
		if activity != nil {
			_ = s.activityService.FailActivity(ctx, activity.ID, tenantID, err.Error(), "SET_PRIMARY_IMAGE_FAILED")
		}
		return nil, err
	}

	// Mark activity as completed
	if activity != nil {
		_ = s.activityService.CompleteActivity(ctx, activity.ID, tenantID)
		activity.SetRelatedProperty(propertyID)
	}

	return response, nil
}

// Property Code Methods

// ValidatePropertyCode validates a property code format with audit logging
func (s *AuditedPropertyService) ValidatePropertyCode(ctx context.Context, propertyCode string) (*PropertyCodeValidationResponse, error) {
	// Delegate to base service
	return s.base.ValidatePropertyCode(ctx, propertyCode)
}

// FindPropertyByCode finds a property by its property code with audit logging
func (s *AuditedPropertyService) FindPropertyByCode(ctx context.Context, propertyCode string) (*PropertyResponse, error) {
	// Delegate to base service
	return s.base.FindPropertyByCode(ctx, propertyCode)
}

// GeneratePropertyCode generates a new property code with audit logging
func (s *AuditedPropertyService) GeneratePropertyCode(ctx context.Context, tenantID, propertyID domain.ID) (*PropertyCodeResponse, error) {
	// Delegate to base service
	return s.base.GeneratePropertyCode(ctx, tenantID, propertyID)
}
