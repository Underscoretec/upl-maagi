package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/user/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// TenantContextHandler handles tenant context switching operations
type TenantContextHandler struct {
	contextService *services.TenantContextService
	logger         domain.Logger
}

// NewTenantContextHandler creates a new tenant context handler
func NewTenantContextHandler(
	contextService *services.TenantContextService,
	logger domain.Logger,
) *TenantContextHandler {
	return &TenantContextHandler{
		contextService: contextService,
		logger:         logger,
	}
}

// SwitchTenantRequest represents the HTTP request for switching tenant
type SwitchTenantRequest struct {
	TargetTenantID string `json:"target_tenant_id" binding:"required,uuid"`
}

// SwitchTenant handles POST /api/v1/tenants/switch
func (h *TenantContextHandler) SwitchTenant(c *gin.Context) {
	// Get user ID from context (set by auth middleware)
	userIDVal, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}
	userID := userIDVal.(domain.ID)

	// Parse request
	var req SwitchTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
		return
	}

	// Parse target tenant ID
	targetTenantID, err := domain.ParseID(req.TargetTenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid target tenant ID", err)
		return
	}

	// Switch tenant context
	resp, err := h.contextService.SwitchTenant(c.Request.Context(), services.SwitchTenantRequest{
		UserID:         userID,
		TargetTenantID: targetTenantID,
	})

	if err != nil {
		h.logger.Error("Failed to switch tenant context",
			domain.Field{Key: "user_id", Value: userID.String()},
			domain.Field{Key: "target_tenant_id", Value: req.TargetTenantID},
			domain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusForbidden, err.Error(), err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Tenant switched successfully", resp)
}

// ListAccessibleTenants handles GET /api/v1/tenants/accessible
func (h *TenantContextHandler) ListAccessibleTenants(c *gin.Context) {
	// Get user ID from context
	userIDVal, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}
	userID := userIDVal.(domain.ID)

	// Get accessible tenants
	resp, err := h.contextService.ListAccessibleTenants(c.Request.Context(), userID)
	if err != nil {
		h.logger.Error("Failed to list accessible tenants",
			domain.Field{Key: "user_id", Value: userID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve accessible tenants", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Accessible tenants retrieved successfully", resp)
}

// ReturnToHomeTenant handles POST /api/v1/tenants/return-home
func (h *TenantContextHandler) ReturnToHomeTenant(c *gin.Context) {
	// Get user ID from context
	userIDVal, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}
	userID := userIDVal.(domain.ID)

	// Return to home tenant
	resp, err := h.contextService.ReturnToHomeTenant(c.Request.Context(), userID)
	if err != nil {
		h.logger.Error("Failed to return to home tenant",
			domain.Field{Key: "user_id", Value: userID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to return to home tenant", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Returned to home tenant successfully", resp)
}

// GetCurrentContext handles GET /api/v1/tenants/current-context
func (h *TenantContextHandler) GetCurrentContext(c *gin.Context) {
	// Get context information from middleware
	userIDVal, _ := c.Get("user_id")
	tenantIDVal, _ := c.Get("tenant_id")
	sourceTenantIDVal, _ := c.Get("source_tenant_id")
	isCrossTenantVal, _ := c.Get("is_cross_tenant_request")
	accessTypeVal, _ := c.Get("cross_tenant_access_type")

	userID := userIDVal.(domain.ID)
	tenantID := tenantIDVal.(domain.ID)

	response := gin.H{
		"user_id":              userID.String(),
		"current_tenant_id":    tenantID.String(),
		"is_cross_tenant":      isCrossTenantVal,
	}

	if sourceTenantIDVal != nil {
		sourceTenantID := sourceTenantIDVal.(domain.ID)
		response["source_tenant_id"] = sourceTenantID.String()
	}

	if accessTypeVal != nil {
		response["access_type"] = accessTypeVal
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Current context retrieved successfully", response)
}

// RegisterRoutes registers the tenant context routes
func (h *TenantContextHandler) RegisterRoutes(router *gin.RouterGroup) {
	tenantGroup := router.Group("/tenants")
	{
		tenantGroup.POST("/switch", h.SwitchTenant)
		tenantGroup.GET("/accessible", h.ListAccessibleTenants)
		tenantGroup.POST("/return-home", h.ReturnToHomeTenant)
		tenantGroup.GET("/current-context", h.GetCurrentContext)
	}
}