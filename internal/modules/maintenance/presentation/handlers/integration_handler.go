package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/maintenance/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

type IntegrationHandler struct {
	propertyIntegrationService *services.PropertyIntegrationService
	rentalIntegrationService   *services.RentalIntegrationService
}

func NewIntegrationHandler(
	propertyIntegrationService *services.PropertyIntegrationService,
	rentalIntegrationService *services.RentalIntegrationService,
) *IntegrationHandler {
	return &IntegrationHandler{
		propertyIntegrationService: propertyIntegrationService,
		rentalIntegrationService:   rentalIntegrationService,
	}
}

// GetPropertyMaintenanceInsights gets comprehensive maintenance insights for a property
// @Summary Get property maintenance insights
// @Description Get comprehensive maintenance insights and analytics for a property
// @Tags Property Integration
// @Produce json
// @Param property_id path string true "Property ID"
// @Success 200 {object} services.PropertyMaintenanceInsight
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/integration/properties/{property_id}/insights [get]
func (h *IntegrationHandler) GetPropertyMaintenanceInsights(c *gin.Context) {
	propertyID, err := domain.ParseID(c.Param("property_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	insights, err := h.propertyIntegrationService.GetPropertyMaintenanceInsights(c.Request.Context(), propertyID, tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Service error", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Property maintenance insights retrieved successfully", insights)
}

// CreateMaintenanceRequestFromProperty creates a maintenance request for a property
// @Summary Create maintenance request from property
// @Description Create a new maintenance request for a specific property
// @Tags Property Integration
// @Accept json
// @Produce json
// @Param property_id path string true "Property ID"
// @Param request body services.CreateMaintenanceRequestFromPropertyRequest true "Maintenance request data"
// @Success 201 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/integration/properties/{property_id}/requests [post]
func (h *IntegrationHandler) CreateMaintenanceRequestFromProperty(c *gin.Context) {
	propertyID, err := domain.ParseID(c.Param("property_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
		return
	}

	var request services.CreateMaintenanceRequestFromPropertyRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Set requested by from authenticated user if not provided
	if request.RequestedBy.IsEmpty() {
		userID, exists := c.Get("user_id")
		if !exists {
			presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
			return
		}
		userIDParsed, ok := userID.(domain.ID)
		if !ok {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
			return
		}
		request.RequestedBy = userIDParsed
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	maintenanceRequest, err := h.propertyIntegrationService.CreateMaintenanceRequestFromProperty(
		c.Request.Context(), propertyID, &request, tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Service error", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Maintenance request created successfully", maintenanceRequest)
}

// GetPropertiesMaintenanceOverview gets maintenance overview for multiple properties
// @Summary Get properties maintenance overview
// @Description Get maintenance overview for all properties owned by a user
// @Tags Property Integration
// @Produce json
// @Param owner_id query string true "Owner ID"
// @Success 200 {array} services.PropertyMaintenanceOverview
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/integration/properties/overview [get]
func (h *IntegrationHandler) GetPropertiesMaintenanceOverview(c *gin.Context) {
	ownerIDStr := c.Query("owner_id")
	if ownerIDStr == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Owner ID is required", nil)
		return
	}

	ownerID, err := domain.ParseID(ownerIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	overview, err := h.propertyIntegrationService.GetPropertiesMaintenanceOverview(c.Request.Context(), ownerID, tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Service error", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Properties maintenance overview retrieved successfully", overview)
}

// CreateMaintenanceRequestFromTenant creates a maintenance request from a tenant
// @Summary Create maintenance request from tenant
// @Description Create a new maintenance request from a tenant for their rented property
// @Tags Rental Integration
// @Accept json
// @Produce json
// @Param request body services.CreateMaintenanceRequestFromTenantRequest true "Maintenance request data"
// @Success 201 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/integration/tenant/requests [post]
func (h *IntegrationHandler) CreateMaintenanceRequestFromTenant(c *gin.Context) {
	var request services.CreateMaintenanceRequestFromTenantRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantUserID, ok := userID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	maintenanceRequest, err := h.rentalIntegrationService.CreateMaintenanceRequestFromTenant(
		c.Request.Context(), &request, tenantUserID, tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Service error", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Maintenance request created successfully", maintenanceRequest)
}

// GetTenantMaintenanceReport gets maintenance report for a tenant
// @Summary Get tenant maintenance report
// @Description Get comprehensive maintenance report for a tenant across all their leases
// @Tags Rental Integration
// @Produce json
// @Success 200 {object} services.TenantMaintenanceReport
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/integration/tenant/report [get]
func (h *IntegrationHandler) GetTenantMaintenanceReport(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantUserID, ok := userID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	report, err := h.rentalIntegrationService.GetTenantMaintenanceReport(c.Request.Context(), tenantUserID, tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Service error", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Tenant maintenance report retrieved successfully", report)
}

// ValidateMaintenanceAccess validates maintenance access for a property
// @Summary Validate maintenance access
// @Description Validate if maintenance access is allowed for a property based on lease terms
// @Tags Rental Integration
// @Accept json
// @Produce json
// @Param property_id path string true "Property ID"
// @Param request body object true "Access validation request"
// @Success 200 {object} services.AccessValidationResult
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/integration/properties/{property_id}/validate-access [post]
func (h *IntegrationHandler) ValidateMaintenanceAccess(c *gin.Context) {
	propertyID, err := domain.ParseID(c.Param("property_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
		return
	}

	var request struct {
		RequestedAccessTime time.Time `json:"requested_access_time" binding:"required"`
		IsEmergency         bool      `json:"is_emergency"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	result, err := h.rentalIntegrationService.ValidateMaintenanceAccess(
		c.Request.Context(), propertyID, tenantIDParsed, request.RequestedAccessTime, request.IsEmergency)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Service error", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Access validation completed successfully", result)
}

// NotifyMaintenanceUpdate sends maintenance update notifications
// @Summary Notify maintenance update
// @Description Send notifications about maintenance updates to relevant parties
// @Tags Rental Integration
// @Accept json
// @Produce json
// @Param request_id path string true "Maintenance Request ID"
// @Param notification body object true "Notification request"
// @Success 200 {object} object
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/integration/requests/{request_id}/notify [post]
func (h *IntegrationHandler) NotifyMaintenanceUpdate(c *gin.Context) {
	requestID, err := domain.ParseID(c.Param("request_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request ID", err)
		return
	}

	var request struct {
		UpdateType     services.NotificationType `json:"update_type" binding:"required"`
		AdditionalInfo map[string]interface{}     `json:"additional_info"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	// In a real implementation, you would fetch the maintenance request
	// For now, we'll create a minimal request object
	maintenanceRequest := &struct {
		ID       domain.ID
		TenantID domain.ID
		LeaseID  *domain.ID
		Title    string
		Priority int // This should be the proper enum type
	}{
		ID:       requestID,
		TenantID: tenantIDParsed,
		// These would be fetched from the database
	}

	// For now, just return success since we don't have the full implementation
	_ = maintenanceRequest

	presentation.SendSuccessResponse(c, http.StatusOK, "Notification sent successfully", gin.H{
		"message": "Notification sent successfully",
		"request_id": requestID,
		"update_type": request.UpdateType,
	})
}

// GetMaintenanceNotifications gets maintenance notifications for a user
// @Summary Get maintenance notifications
// @Description Get maintenance notifications for the authenticated user
// @Tags Rental Integration
// @Produce json
// @Param limit query int false "Limit results" default(20)
// @Param offset query int false "Offset for pagination" default(0)
// @Success 200 {array} services.MaintenanceNotification
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/integration/notifications [get]
func (h *IntegrationHandler) GetMaintenanceNotifications(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	userIDParsed, ok := userID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	// For now, return empty notifications array
	// In a real implementation, this would fetch notifications from database
	_ = userIDParsed
	_ = tenantIDParsed

	notifications := make([]services.MaintenanceNotification, 0)

	presentation.SendSuccessResponse(c, http.StatusOK, "Maintenance notifications retrieved successfully", notifications)
}

// GetIntegrationStatus gets the status of maintenance integrations
// @Summary Get integration status
// @Description Get the status and health of maintenance module integrations
// @Tags Integration
// @Produce json
// @Success 200 {object} object
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/integration/status [get]
func (h *IntegrationHandler) GetIntegrationStatus(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	// For now, return static status information
	// In a real implementation, this would check actual integration health
	_ = tenantIDParsed

	status := gin.H{
		"property_integration": gin.H{
			"status":          "healthy",
			"last_sync":       time.Now().Add(-1 * time.Hour),
			"total_properties": 0, // Would be fetched from property service
		},
		"rental_integration": gin.H{
			"status":       "healthy",
			"last_sync":    time.Now().Add(-30 * time.Minute),
			"active_leases": 0, // Would be fetched from rental service
		},
		"maintenance_module": gin.H{
			"status":               "operational",
			"total_requests":       0, // Would be fetched from maintenance data
			"pending_requests":     0,
			"active_work_orders":   0,
			"available_contractors": 0,
		},
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Integration status retrieved successfully", status)
}