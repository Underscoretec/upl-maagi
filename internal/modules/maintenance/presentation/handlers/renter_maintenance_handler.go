package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	fileServices "maagi/internal/modules/files/application/services"
	"maagi/internal/modules/maintenance/application/services"
	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// Error codes returned by the renter maintenance endpoints (localized by the frontend).
const (
	CodeMaintenanceNotYourUnit       = "MAINTENANCE_NOT_YOUR_UNIT"
	CodeMaintenanceUnitRequired      = "MAINTENANCE_UNIT_REQUIRED"
	CodeMaintenanceRequestNotFound   = "MAINTENANCE_REQUEST_NOT_FOUND"
	CodeMaintenanceNotCancellable    = "MAINTENANCE_REQUEST_NOT_CANCELLABLE"
	CodeMaintenanceRatingNotAllowed  = "MAINTENANCE_RATING_NOT_ALLOWED"
	CodeMaintenanceInvalidRequest    = "MAINTENANCE_INVALID_REQUEST"
	CodeMaintenanceEngagementClosed  = "MAINTENANCE_ENGAGEMENT_CLOSED"
	CodeMaintenanceUnknownAction     = "MAINTENANCE_UNKNOWN_ACTION"
	CodeMaintenanceRenterNotLinked   = "RENTER_PROFILE_NOT_FOUND"
	codeMaintenanceInternal          = "INTERNAL_ERROR"
	renterMaintenanceActionCancel    = "cancel"
	renterMaintenanceDefaultPageSize = 20
	renterMaintenanceMaxPageSize     = 100
)

// RenterMaintenanceHandler serves /api/v1/renters/me/maintenance — the renter
// portal's own-scoped view of maintenance requests. Renter identity comes only
// from the auth context; see services.RenterMaintenanceService for the scope.
type RenterMaintenanceHandler struct {
	service *services.RenterMaintenanceService
	// files reuses the agency handler's multipart photo upload (processUploadedFiles).
	files *MaintenanceRequestHandler
}

// NewRenterMaintenanceHandler creates the renter-scoped handler. fileService may be nil
// (photo uploads are then skipped, as for the agency handler).
func NewRenterMaintenanceHandler(service *services.RenterMaintenanceService, fileService *fileServices.FileService) *RenterMaintenanceHandler {
	return &RenterMaintenanceHandler{
		service: service,
		files:   &MaintenanceRequestHandler{fileService: fileService},
	}
}

// renterMaintenanceCreateBody is the JSON body of the renter create call.
// requestor_id / requestor_type are intentionally absent: they are forced
// server-side and any client-sent value is ignored.
type renterMaintenanceCreateBody struct {
	PropertyID         domain.ID                              `json:"property_id"`
	UnitID             *domain.ID                             `json:"unit_id,omitempty"`
	Title              string                                 `json:"title" binding:"required"`
	Description        string                                 `json:"description" binding:"required"`
	Category           maintenanceDomain.MaintenanceCategory  `json:"category" binding:"required"`
	Priority           maintenanceDomain.MaintenancePriority  `json:"priority" binding:"required"`
	LocationType       maintenanceDomain.LocationType         `json:"location_type,omitempty"`
	Location           string                                 `json:"location,omitempty"`
	AccessInstructions string                                 `json:"access_instructions,omitempty"`
	ContactInfo        maintenanceDomain.RequestorContactInfo `json:"contact_info"`
	PreferredDate      *time.Time                             `json:"preferred_date,omitempty"`
	PreferredTimeSlot  *maintenanceDomain.TimeSlot            `json:"preferred_time_slot,omitempty"`
	UrgentBy           *time.Time                             `json:"urgent_by,omitempty"`
}

func (b *renterMaintenanceCreateBody) toServiceRequest() services.CreateMaintenanceRequestRequest {
	return services.CreateMaintenanceRequestRequest{
		PropertyID:         b.PropertyID,
		UnitID:             b.UnitID,
		Title:              b.Title,
		Description:        b.Description,
		Category:           b.Category,
		Priority:           b.Priority,
		LocationType:       b.LocationType,
		Location:           b.Location,
		AccessInstructions: b.AccessInstructions,
		ContactInfo:        b.ContactInfo,
		PreferredDate:      b.PreferredDate,
		PreferredTimeSlot:  b.PreferredTimeSlot,
		UrgentBy:           b.UrgentBy,
	}
}

// renterAuth extracts the authenticated tenant + user ids (sends the error response itself).
func renterAuth(c *gin.Context) (tenantID, userID domain.ID, ok bool) {
	rawUser, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return tenantID, userID, false
	}
	rawTenant, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return tenantID, userID, false
	}
	userID, uok := rawUser.(domain.ID)
	tenantID, tok := rawTenant.(domain.ID)
	if !uok || !tok || userID.IsEmpty() || tenantID.IsEmpty() {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Invalid authentication context", nil)
		return tenantID, userID, false
	}
	return tenantID, userID, true
}

// sendRenterMaintenanceError maps service errors to coded responses.
func sendRenterMaintenanceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrRenterNotLinked):
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, CodeMaintenanceRenterNotLinked, "No renter account linked to this user", nil)
	case errors.Is(err, services.ErrNotYourUnit):
		presentation.SendErrorResponseWithCode(c, http.StatusForbidden, CodeMaintenanceNotYourUnit, "The property or unit is not covered by your active lease", nil)
	case errors.Is(err, services.ErrUnitRequired):
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, CodeMaintenanceUnitRequired, "unit_id is required for this property", nil)
	case errors.Is(err, services.ErrMaintenanceRequestNotFound):
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, CodeMaintenanceRequestNotFound, "Maintenance request not found", nil)
	case errors.Is(err, services.ErrInvalidMaintenanceRequestTransition):
		presentation.SendErrorResponseWithCode(c, http.StatusConflict, CodeMaintenanceNotCancellable, "This request can no longer be cancelled", nil)
	case errors.Is(err, services.ErrRatingNotAllowed):
		presentation.SendErrorResponseWithCode(c, http.StatusConflict, CodeMaintenanceRatingNotAllowed, "Only completed requests can be rated", nil)
	case errors.Is(err, services.ErrEngagementClosed):
		presentation.SendErrorResponseWithCode(c, http.StatusConflict, CodeMaintenanceEngagementClosed, "New maintenance requests are not accepted for this property", nil)
	case errors.Is(err, services.ErrInvalidMaintenanceRequestData),
		errors.Is(err, services.ErrUnitNotBelongsToProperty),
		errors.Is(err, services.ErrInvalidRatingData):
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, CodeMaintenanceInvalidRequest, "Invalid maintenance request", err)
	default:
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, codeMaintenanceInternal, "Service error", err)
	}
}

func parseRenterPageParam(c *gin.Context, key string, def, max int) int {
	v, err := strconv.Atoi(c.Query(key))
	if err != nil || v < 1 {
		return def
	}
	if max > 0 && v > max {
		return max
	}
	return v
}

// ListMyMaintenance lists the renter's own maintenance requests (newest first).
// @Summary List my maintenance requests
// @Description Requests filed by the renter or raised on a unit of the renter's active/pending leases. Never property-wide.
// @Tags Renter Portal
// @Produce json
// @Param status query string false "Status filter (comma-separated)"
// @Param page query int false "Page" default(1)
// @Param limit query int false "Page size" default(20)
// @Success 200 {object} presentation.APIResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/me/maintenance [get]
func (h *RenterMaintenanceHandler) ListMyMaintenance(c *gin.Context) {
	tenantID, userID, ok := renterAuth(c)
	if !ok {
		return
	}
	page := parseRenterPageParam(c, "page", 1, 0)
	limit := parseRenterPageParam(c, "limit", renterMaintenanceDefaultPageSize, renterMaintenanceMaxPageSize)

	result, err := h.service.List(c.Request.Context(), tenantID, userID, c.Query("status"), page, limit)
	if err != nil {
		sendRenterMaintenanceError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Maintenance requests retrieved successfully", gin.H{
		"items":        result.Items,
		"total":        result.Total,
		"page":         result.Page,
		"limit":        result.Limit,
		"total_pages":  result.TotalPages,
		"has_next":     result.Page < result.TotalPages,
		"has_previous": result.Page > 1,
	})
}

// CreateMyMaintenance files a maintenance request for the renter (JSON or multipart).
// @Summary Create my maintenance request
// @Description Requestor is forced to the authenticated renter. The property (and unit) must be covered by the renter's active lease, otherwise 403 MAINTENANCE_NOT_YOUR_UNIT. Multipart accepts photos as before_images[i].
// @Tags Renter Portal
// @Accept json,multipart/form-data
// @Produce json
// @Param request body renterMaintenanceCreateBody true "Maintenance request"
// @Success 201 {object} services.MaintenanceRequestResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/me/maintenance [post]
func (h *RenterMaintenanceHandler) CreateMyMaintenance(c *gin.Context) {
	tenantID, userID, ok := renterAuth(c)
	if !ok {
		return
	}

	multipart := strings.HasPrefix(c.GetHeader("Content-Type"), "multipart/form-data")
	var req services.CreateMaintenanceRequestRequest
	if multipart {
		parsed, err := parseMaintenanceForm(c, false)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, CodeMaintenanceInvalidRequest, "Invalid form data", err)
			return
		}
		req = parsed
	} else {
		var body renterMaintenanceCreateBody
		if err := c.ShouldBindJSON(&body); err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, CodeMaintenanceInvalidRequest, "Invalid request payload", err)
			return
		}
		req = body.toServiceRequest()
	}
	if req.PropertyID.IsEmpty() {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, CodeMaintenanceInvalidRequest, "property_id is required", nil)
		return
	}

	response, err := h.service.Create(c.Request.Context(), tenantID, userID, &req)
	if err != nil {
		sendRenterMaintenanceError(c, err)
		return
	}

	if multipart && h.files.fileService != nil {
		h.files.processUploadedFiles(c, response.ID, tenantID, userID)
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Maintenance request created successfully", response)
}

func parseRenterRequestID(c *gin.Context) (domain.ID, bool) {
	id, err := domain.ParseID(c.Param("id"))
	if err != nil {
		// Same answer as "not in scope": never distinguish malformed from foreign ids.
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, CodeMaintenanceRequestNotFound, "Maintenance request not found", nil)
		return id, false
	}
	return id, true
}

// GetMyMaintenanceRequest returns one of the renter's own requests.
// @Summary Get my maintenance request
// @Tags Renter Portal
// @Produce json
// @Param id path string true "Maintenance request ID"
// @Success 200 {object} services.MaintenanceRequestResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/me/maintenance/{id} [get]
func (h *RenterMaintenanceHandler) GetMyMaintenanceRequest(c *gin.Context) {
	tenantID, userID, ok := renterAuth(c)
	if !ok {
		return
	}
	id, ok := parseRenterRequestID(c)
	if !ok {
		return
	}
	resp, err := h.service.Get(c.Request.Context(), tenantID, userID, id)
	if err != nil {
		sendRenterMaintenanceError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Maintenance request retrieved successfully", resp)
}

// PatchMyMaintenanceRequest applies an action to one of the renter's own requests.
// @Summary Act on my maintenance request
// @Description PATCH-with-action. Supported: {"action":"cancel","reason":"..."}.
// @Tags Renter Portal
// @Accept json
// @Produce json
// @Param id path string true "Maintenance request ID"
// @Success 200 {object} services.MaintenanceRequestResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/me/maintenance/{id} [patch]
func (h *RenterMaintenanceHandler) PatchMyMaintenanceRequest(c *gin.Context) {
	tenantID, userID, ok := renterAuth(c)
	if !ok {
		return
	}
	id, ok := parseRenterRequestID(c)
	if !ok {
		return
	}
	var body struct {
		Action string `json:"action"`
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, CodeMaintenanceInvalidRequest, "Invalid request payload", err)
		return
	}
	switch strings.ToLower(strings.TrimSpace(body.Action)) {
	case renterMaintenanceActionCancel:
		resp, err := h.service.Cancel(c.Request.Context(), tenantID, userID, id, body.Reason)
		if err != nil {
			sendRenterMaintenanceError(c, err)
			return
		}
		presentation.SendSuccessResponse(c, http.StatusOK, "Maintenance request cancelled successfully", resp)
	default:
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, CodeMaintenanceUnknownAction, "Unknown action", nil)
	}
}

// RateMyMaintenanceRequest records the renter's satisfaction rating.
// @Summary Rate my maintenance request
// @Tags Renter Portal
// @Accept json
// @Produce json
// @Param id path string true "Maintenance request ID"
// @Param request body services.SetSatisfactionRatingRequest true "Rating"
// @Success 200 {object} services.MaintenanceRequestResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/me/maintenance/{id}/rating [put]
func (h *RenterMaintenanceHandler) RateMyMaintenanceRequest(c *gin.Context) {
	tenantID, userID, ok := renterAuth(c)
	if !ok {
		return
	}
	id, ok := parseRenterRequestID(c)
	if !ok {
		return
	}
	var req services.SetSatisfactionRatingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, CodeMaintenanceInvalidRequest, "Invalid request payload", err)
		return
	}
	resp, err := h.service.Rate(c.Request.Context(), tenantID, userID, id, &req)
	if err != nil {
		sendRenterMaintenanceError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Rating saved successfully", resp)
}
