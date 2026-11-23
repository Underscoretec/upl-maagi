package services

import (
	"context"
	"fmt"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// CreateActivity creates a new activity for an owner
func (s *OwnerPortalService) CreateActivity(
	ctx context.Context,
	request CreateActivityRequest,
) (*ownerDomain.OwnerActivity, error) {
	s.logger.Info("Creating activity",
		domain.Field{Key: "tenant_id", Value: request.TenantID},
		domain.Field{Key: "owner_id", Value: request.OwnerID},
		domain.Field{Key: "activity_type", Value: request.ActivityType},
	)

	// Validate request
	if err := s.validateActivityRequest(request); err != nil {
		return nil, err
	}

	// Create activity
	activity := ownerDomain.NewOwnerActivity(
		request.OwnerID,
		request.TenantID,
		request.CreatedBy,
		request.ActivityType,
		request.Title,
		request.Description,
		request.Severity,
	)

	// Set optional fields
	if request.PropertyID != nil {
		activity.SetRelatedProperty(*request.PropertyID)
	}
	if request.RelatedEntity != nil {
		activity.SetRelatedEntity(request.RelatedEntity.EntityType, request.RelatedEntity.EntityID)
	}

	// Save activity
	if err := s.portalRepo.CreateActivity(ctx, activity); err != nil {
		return nil, fmt.Errorf("failed to create activity: %w", err)
	}

	// Publish event via outbox
	event := ownerDomain.NewOwnerActivityCreatedEvent(
		activity.ID,
		request.OwnerID,
		request.CreatedBy,
		request.TenantID,
		request.ActivityType,
		request.Severity,
	)

	// Save event to outbox within transaction
	err := s.tx.WithinTenantTx(ctx, request.TenantID.String(), func(ctx context.Context) error {
		return s.outboxStore.SaveEventCtx(ctx, event)
	})

	if err != nil {
		s.logger.Warn("Failed to save activity created event to outbox",
			domain.Field{Key: "error", Value: err.Error()},
		)
	}

	s.logger.Info("Activity created successfully",
		domain.Field{Key: "activity_id", Value: activity.ID},
	)

	return activity, nil
}

// GetActivities retrieves activities for an owner
func (s *OwnerPortalService) GetActivities(
	ctx context.Context,
	request GetActivitiesRequest,
) (*ownerDomain.PaginatedActivities, error) {
	s.logger.Info("Getting activities",
		domain.Field{Key: "tenant_id", Value: request.TenantID},
		domain.Field{Key: "owner_id", Value: request.OwnerID},
	)

	if err := s.validateOwnerAccess(request.OwnerID, request.TenantID); err != nil {
		return nil, err
	}

	result, err := s.portalRepo.GetActivitiesByOwner(ctx, request.TenantID, request.OwnerID, request.Filters)
	if err != nil {
		return nil, fmt.Errorf("failed to get activities: %w", err)
	}

	s.logger.Info("Retrieved activities successfully",
		domain.Field{Key: "total", Value: result.Total},
	)

	return result, nil
}

// GetRecentActivities retrieves recent activities for an owner
func (s *OwnerPortalService) GetRecentActivities(
	ctx context.Context,
	ownerID, tenantID domain.ID,
	limit int,
) ([]ownerDomain.OwnerActivity, error) {
	s.logger.Info("Getting recent activities",
		domain.Field{Key: "tenant_id", Value: tenantID},
		domain.Field{Key: "owner_id", Value: ownerID},
		domain.Field{Key: "limit", Value: limit},
	)

	if err := s.validateOwnerAccess(ownerID, tenantID); err != nil {
		return nil, err
	}

	return s.portalRepo.GetRecentActivities(ctx, tenantID, ownerID, limit)
}

// GetUrgentActivities retrieves urgent activities (warnings and errors) for an owner
func (s *OwnerPortalService) GetUrgentActivities(
	ctx context.Context,
	ownerID, tenantID domain.ID,
) ([]ownerDomain.OwnerActivity, error) {
	s.logger.Info("Getting urgent activities",
		domain.Field{Key: "tenant_id", Value: tenantID},
		domain.Field{Key: "owner_id", Value: ownerID},
	)

	if err := s.validateOwnerAccess(ownerID, tenantID); err != nil {
		return nil, err
	}

	return s.portalRepo.GetUrgentActivities(ctx, tenantID, ownerID)
}
