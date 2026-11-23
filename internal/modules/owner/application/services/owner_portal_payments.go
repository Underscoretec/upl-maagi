package services

import (
	"context"
	"fmt"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// GetPaymentStatuses retrieves payment statuses for an owner
func (s *OwnerPortalService) GetPaymentStatuses(
	ctx context.Context,
	request GetPaymentStatusesRequest,
) (*ownerDomain.PaginatedPaymentStatuses, error) {
	s.logger.Info("Getting payment statuses",
		domain.Field{Key: "tenant_id", Value: request.TenantID},
		domain.Field{Key: "owner_id", Value: request.OwnerID},
	)

	if err := s.validateOwnerAccess(request.OwnerID, request.TenantID); err != nil {
		return nil, err
	}

	result, err := s.portalRepo.GetPaymentStatusesByOwner(ctx, request.TenantID, request.OwnerID, request.Filters)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment statuses: %w", err)
	}

	s.logger.Info("Retrieved payment statuses successfully",
		domain.Field{Key: "total", Value: result.Total},
	)

	return result, nil
}

// GetOverduePayments retrieves overdue payments for an owner
func (s *OwnerPortalService) GetOverduePayments(
	ctx context.Context,
	ownerID, tenantID domain.ID,
) ([]ownerDomain.RenterPaymentStatus, error) {
	s.logger.Info("Getting overdue payments",
		domain.Field{Key: "tenant_id", Value: tenantID},
		domain.Field{Key: "owner_id", Value: ownerID},
	)

	if err := s.validateOwnerAccess(ownerID, tenantID); err != nil {
		return nil, err
	}

	payments, err := s.portalRepo.GetOverduePayments(ctx, tenantID, ownerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get overdue payments: %w", err)
	}

	s.logger.Info("Retrieved overdue payments",
		domain.Field{Key: "count", Value: len(payments)},
	)

	return payments, nil
}
