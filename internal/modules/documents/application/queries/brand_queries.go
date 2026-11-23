package queries

import (
	"context"
	"fmt"

	"maagi/internal/modules/documents/application/services"
	"maagi/internal/modules/documents/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// GetBrandSettingsQuery represents a query to get brand settings
type GetBrandSettingsQuery struct {
	TenantID sharedDomain.ID
}

// GetBrandSettingsQueryHandler handles brand settings retrieval queries
type GetBrandSettingsQueryHandler struct {
	brandService *services.BrandManagementService
	logger       sharedDomain.Logger
}

// NewGetBrandSettingsQueryHandler creates a new handler
func NewGetBrandSettingsQueryHandler(
	brandService *services.BrandManagementService,
	logger sharedDomain.Logger,
) *GetBrandSettingsQueryHandler {
	return &GetBrandSettingsQueryHandler{
		brandService: brandService,
		logger:       logger,
	}
}

// Handle executes the get brand settings query
func (h *GetBrandSettingsQueryHandler) Handle(ctx context.Context, query GetBrandSettingsQuery) (*domain.BrandSettings, error) {
	if query.TenantID.IsEmpty() {
		return nil, fmt.Errorf("tenant_id is required")
	}

	settings, err := h.brandService.GetBrandSettings(ctx, query.TenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get brand settings: %w", err)
	}

	return settings, nil
}
