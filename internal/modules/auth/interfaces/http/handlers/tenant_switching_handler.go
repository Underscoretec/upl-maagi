package handlers

import (
	"fmt"
	"net/http"
	"strings"

	"maagi/internal/modules/auth/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"

	"github.com/gin-gonic/gin"
)

// toUserID converts the user_id stored in Gin context to domain.ID.
// The auth middleware stores it as domain.ID, but we handle string as a fallback.
func toUserID(v any) (domain.ID, error) {
	switch id := v.(type) {
	case domain.ID:
		return id, nil
	case string:
		return domain.ParseID(id)
	default:
		return domain.ID{}, fmt.Errorf("unexpected user_id type %T", v)
	}
}

// TenantSwitchingHandler handles tenant switching HTTP requests
type TenantSwitchingHandler struct {
	tenantSwitchingService *services.TenantSwitchingService
	logger                 domain.Logger
}

// NewTenantSwitchingHandler creates a new tenant switching handler
func NewTenantSwitchingHandler(
	tenantSwitchingService *services.TenantSwitchingService,
	logger domain.Logger,
) *TenantSwitchingHandler {
	return &TenantSwitchingHandler{
		tenantSwitchingService: tenantSwitchingService,
		logger:                 logger,
	}
}

// SwitchTenant handles POST /api/v1/auth/switch-tenant
func (h *TenantSwitchingHandler) SwitchTenant(c *gin.Context) {
	ctx := c.Request.Context()

	// Get user ID from authenticated context
	userIDVal, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Authentication required", nil)
		return
	}

	userID, err := toUserID(userIDVal)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	var req services.SwitchTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("Invalid switch tenant request",
			domain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Perform tenant switch
	response, err := h.tenantSwitchingService.SwitchTenant(ctx, userID, req)
	if err != nil {
		h.logger.Error("Tenant switch failed",
			domain.Field{Key: "user_id", Value: userID},
			domain.Field{Key: "target_tenant", Value: req.TargetTenantID},
			domain.Field{Key: "error", Value: err.Error()})

		if sendTenantNotActive(c, err) {
			return
		}
		errMsg := err.Error()
		if strings.Contains(errMsg, "do not have") || strings.Contains(errMsg, "not valid") || strings.Contains(errMsg, "not available") {
			presentation.SendErrorResponse(c, http.StatusForbidden, errMsg, nil)
		} else if strings.Contains(errMsg, "invalid target tenant ID") {
			presentation.SendErrorResponse(c, http.StatusBadRequest, errMsg, nil)
		} else {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to switch tenant", err)
		}
		return
	}

	h.logger.Info("Tenant switched successfully",
		domain.Field{Key: "user_id", Value: userID},
		domain.Field{Key: "target_tenant", Value: req.TargetTenantID},
		domain.Field{Key: "tenant_name", Value: response.TenantName})

	presentation.SendSuccessResponse(c, http.StatusOK, "Tenant switched successfully", response)
}

// GetAvailableTenants handles GET /api/v1/auth/available-tenants
func (h *TenantSwitchingHandler) GetAvailableTenants(c *gin.Context) {
	ctx := c.Request.Context()

	// Get user ID from authenticated context
	userIDVal, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Authentication required", nil)
		return
	}

	userID, err := toUserID(userIDVal)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	// Get available tenants
	response, err := h.tenantSwitchingService.GetAvailableTenants(ctx, userID)
	if err != nil {
		h.logger.Error("Failed to get available tenants",
			domain.Field{Key: "user_id", Value: userID},
			domain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get available tenants", err)
		return
	}

	h.logger.Info("Available tenants retrieved",
		domain.Field{Key: "user_id", Value: userID},
		domain.Field{Key: "tenant_count", Value: len(response.Tenants)})

	presentation.SendSuccessResponse(c, http.StatusOK, "Available tenants retrieved", response)
}
