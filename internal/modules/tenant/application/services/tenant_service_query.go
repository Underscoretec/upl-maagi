package services

import (
	"context"
	"fmt"

	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/domain"
)

// GetTenant retrieves a tenant by ID
func (s *TenantService) GetTenant(ctx context.Context, id domain.ID) (*TenantDTO, error) {
	tenant, err := s.tenantRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to find tenant: %w", err)
	}
	if tenant == nil {
		return nil, domain.NewNotFoundError("tenant", "tenant not found")
	}

	dto := s.tenantToDTO(tenant)
	currency, err := s.tenantRepo.GetTenantCurrency(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve tenant currency: %w", err)
	}
	dto.Currency = currency
	return dto, nil
}

// GetTenantByDomain retrieves a tenant by domain
func (s *TenantService) GetTenantByDomain(ctx context.Context, tenantDomain string) (*TenantDTO, error) {
	tenant, err := s.tenantRepo.FindByDomain(ctx, tenantDomain)
	if err != nil {
		return nil, fmt.Errorf("failed to find tenant by domain: %w", err)
	}
	if tenant == nil {
		return nil, domain.NewNotFoundError("tenant", "tenant not found")
	}

	return s.tenantToDTO(tenant), nil
}

// ListTenants retrieves a paginated list of tenants
func (s *TenantService) ListTenants(ctx context.Context, page, limit int) (*TenantListResponse, error) {
	offset := (page - 1) * limit

	tenants, total, err := s.tenantRepo.FindAll(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list tenants: %w", err)
	}

	tenantDTOs := make([]TenantDTO, len(tenants))
	for i, tenant := range tenants {
		tenantDTOs[i] = *s.tenantToDTO(tenant)
	}

	return &TenantListResponse{
		Tenants: tenantDTOs,
		Total:   total,
		Page:    page,
		Limit:   limit,
	}, nil
}

// SearchTenants searches for tenants
func (s *TenantService) SearchTenants(ctx context.Context, query string, page, limit int) (*TenantListResponse, error) {
	offset := (page - 1) * limit

	tenants, total, err := s.tenantRepo.SearchTenants(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to search tenants: %w", err)
	}

	tenantDTOs := make([]TenantDTO, len(tenants))
	for i, tenant := range tenants {
		tenantDTOs[i] = *s.tenantToDTO(tenant)
	}

	return &TenantListResponse{
		Tenants: tenantDTOs,
		Total:   total,
		Page:    page,
		Limit:   limit,
	}, nil
}

// GetTenantStats retrieves tenant statistics
func (s *TenantService) GetTenantStats(ctx context.Context) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Get count by status
	for _, status := range []tenantDomain.TenantStatus{
		tenantDomain.TenantStatusActive,
		tenantDomain.TenantStatusSuspended,
		tenantDomain.TenantStatusInactive,
		tenantDomain.TenantStatusOnboarding,
	} {
		count, err := s.tenantRepo.CountByStatus(ctx, status)
		if err != nil {
			return nil, fmt.Errorf("failed to get %s tenant count: %w", status, err)
		}
		stats[string(status)] = count
	}

	// Get total count
	total, err := s.tenantRepo.CountTotal(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get total tenant count: %w", err)
	}
	stats["total"] = total

	// Get onboarding metrics
	if s.onboardingRepo != nil {
		metrics, err := s.onboardingRepo.GetOnboardingMetrics(ctx)
		if err != nil {
			s.logger.Error("Failed to get onboarding metrics", domain.Field{Key: "error", Value: err.Error()})
		} else {
			stats["onboarding"] = metrics
		}
	}

	return stats, nil
}
