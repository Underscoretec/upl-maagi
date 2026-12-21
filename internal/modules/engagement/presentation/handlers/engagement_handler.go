package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"maagi/internal/modules/engagement/application/services"
	engagementDomain "maagi/internal/modules/engagement/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/presentation"
)

// EngagementHandler handles HTTP requests for the engagement module.
type EngagementHandler struct {
	service *services.EngagementService
}

// NewEngagementHandler creates a new EngagementHandler.
func NewEngagementHandler(service *services.EngagementService) *EngagementHandler {
	return &EngagementHandler{service: service}
}

// sendError answers a service error with a code the screen translates. Database
// and driver text never leaves the API: unexpected errors are logged and
// answered with ENGAGEMENT_UNEXPECTED_ERROR.
func (h *EngagementHandler) sendError(c *gin.Context, err error) {
	var de *domain.DomainError
	var ve *domain.ValidationError
	var nf *domain.NotFoundError
	switch {
	case errors.As(err, &de):
		status := http.StatusBadRequest
		if de.Type == "ENGAGEMENT_ALREADY_ACTIVE" || de.Type == "ENGAGEMENT_ALREADY_SCHEDULED" {
			status = http.StatusConflict
		}
		presentation.SendErrorResponseWithCode(c, status, de.Type, de.Message, nil)
	case errors.As(err, &ve):
		// Commission rule validation (code in Field) from the rule sync.
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, ve.Field, ve.Message, nil)
	case errors.As(err, &nf):
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "ENGAGEMENT_NOT_FOUND", "Engagement not found", nil)
	case database.IsUniqueViolation(err, "idx_engagements_unique_scheduled"):
		presentation.SendErrorResponseWithCode(c, http.StatusConflict, "ENGAGEMENT_ALREADY_SCHEDULED",
			"another engagement of this service is already scheduled for this property", nil)
	case database.IsUniqueViolation(err, "idx_engagements_unique_active"):
		presentation.SendErrorResponseWithCode(c, http.StatusConflict, "ENGAGEMENT_ALREADY_ACTIVE",
			"an active engagement of this service already exists for this property", nil)
	default:
		slog.ErrorContext(c.Request.Context(), "engagement request failed", "error", err)
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "ENGAGEMENT_UNEXPECTED_ERROR", "An unexpected error occurred", nil)
	}
}

// CreateEngagement handles POST /api/v1/engagements
func (h *EngagementHandler) CreateEngagement(c *gin.Context) {
	var req services.CreateEngagementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_REQUEST_PAYLOAD", "Invalid request payload", nil)
		return
	}

	tenantID, userID, err := extractContext(c)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required", nil)
		return
	}

	resp, err := h.service.CreateEngagement(c.Request.Context(), tenantID, userID, req)
	if err != nil {
		h.sendError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Engagement created successfully", resp)
}

// GetEngagement handles GET /api/v1/engagements/:id
func (h *EngagementHandler) GetEngagement(c *gin.Context) {
	tenantID, _, err := extractContext(c)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required", nil)
		return
	}

	engagementID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_ENGAGEMENT_ID", "Invalid engagement ID", nil)
		return
	}

	resp, err := h.service.GetEngagement(c.Request.Context(), tenantID, engagementID)
	if err != nil {
		h.sendError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Engagement retrieved successfully", resp)
}

// GetStatistics handles GET /api/v1/engagements/statistics
func (h *EngagementHandler) GetStatistics(c *gin.Context) {
	tenantID, _, err := extractContext(c)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required", nil)
		return
	}

	resp, err := h.service.GetStatistics(c.Request.Context(), tenantID)
	if err != nil {
		h.sendError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Engagement statistics retrieved successfully", resp)
}

// ListPropertiesWithEngagements handles GET /api/v1/engagements/properties: one page of
// properties with an engagement matching q (property, owner or reference), type
// and status, each with all its engagements.
func (h *EngagementHandler) ListPropertiesWithEngagements(c *gin.Context) {
	tenantID, _, err := extractContext(c)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required", nil)
		return
	}
	var pp presentation.PaginationParams
	_ = c.ShouldBindQuery(&pp)
	pp.Defaults()

	filters := &engagementDomain.EngagementListFilters{
		Search:              c.Query("q"),
		ExpiringSoon:        c.Query("expiring") == "true",
		WithoutActiveRental: c.Query("without_active_rental") == "true",
	}
	if pid := c.Query("property_id"); pid != "" {
		id, err := domain.ParseID(pid)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_PROPERTY_ID", "Invalid property ID", nil)
			return
		}
		filters.PropertyID = &id
	}
	if t := c.Query("type"); t != "" {
		et, err := engagementDomain.ParseEngagementType(t)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "ENGAGEMENT_TYPE_INVALID", "Invalid engagement type", nil)
			return
		}
		filters.EngagementType = &et
	}
	if s := c.Query("status"); s != "" {
		es, err := engagementDomain.ParseEngagementStatus(s)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "ENGAGEMENT_STATUS_INVALID", "Invalid engagement status", nil)
			return
		}
		filters.Status = &es
	}
	resp, err := h.service.ListPropertiesWithEngagements(c.Request.Context(), tenantID, filters, pp.Page, pp.PageSize)
	if err != nil {
		h.sendError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Engagements by property retrieved successfully", resp)
}

// ListEngagements handles GET /api/v1/engagements
func (h *EngagementHandler) ListEngagements(c *gin.Context) {
	tenantID, _, err := extractContext(c)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required", nil)
		return
	}

	var pp presentation.PaginationParams
	_ = c.ShouldBindQuery(&pp)
	pp.Defaults()

	filters := &engagementDomain.EngagementListFilters{}

	if t := c.Query("type"); t != "" {
		et, err := engagementDomain.ParseEngagementType(t)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "ENGAGEMENT_TYPE_INVALID", "Invalid engagement type", nil)
			return
		}
		filters.EngagementType = &et
	}
	if s := c.Query("status"); s != "" {
		es, err := engagementDomain.ParseEngagementStatus(s)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "ENGAGEMENT_STATUS_INVALID", "Invalid engagement status", nil)
			return
		}
		filters.Status = &es
	}
	if pid := c.Query("property_id"); pid != "" {
		id, err := domain.ParseID(pid)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_PROPERTY_ID", "Invalid property ID", nil)
			return
		}
		filters.PropertyID = &id
	}
	if oid := c.Query("owner_id"); oid != "" {
		id, err := domain.ParseID(oid)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_OWNER_ID", "Invalid owner ID", nil)
			return
		}
		filters.OwnerID = &id
	}

	filters.Search = c.Query("q")
	filters.ExpiringSoon = c.Query("expiring") == "true"

	resp, err := h.service.ListEngagements(c.Request.Context(), tenantID, filters, pp.Offset(), pp.PageSize)
	if err != nil {
		h.sendError(c, err)
		return
	}

	presentation.SendPaginatedResponse(c, "Engagements retrieved successfully", resp.Engagements, resp.Total, pp.Page, pp.PageSize)
}

// UpdateEngagement handles PATCH /api/v1/engagements/:id
// PatchEngagement is the PATCH /engagements/:id dispatcher (no action verbs in
// URLs — API item 6). It peeks the `action` field and routes to the matching
// lifecycle handler, or to a partial field update when absent. Supersedes the
// POST /engagements/:id/{activate,pause,close} routes.
//
// @Summary Update engagement or perform an action
// @Description PATCH with `{"action":"activate|pause|close"}` to transition; omit `action` for a partial field update.
// @Tags Engagements
// @Accept json
// @Produce json
// @Param id path string true "Engagement ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /engagements/{id} [patch]
func (h *EngagementHandler) PatchEngagement(c *gin.Context) {
	var peek struct {
		Action string `json:"action"`
	}
	// ShouldBindBodyWith caches the body so the delegated handler can re-read it.
	if err := c.ShouldBindBodyWith(&peek, binding.JSON); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_REQUEST_PAYLOAD", "Invalid request payload", nil)
		return
	}
	switch peek.Action {
	case "":
		h.UpdateEngagement(c) // no action → partial field update
	case "activate":
		h.ActivateEngagement(c)
	case "pause":
		h.PauseEngagement(c)
	case "close":
		h.CloseEngagement(c)
	case "unschedule":
		h.UnscheduleEngagement(c)
	default:
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "ENGAGEMENT_ACTION_INVALID",
			"Invalid action; expected activate, unschedule, pause, or close", nil)
	}
}

func (h *EngagementHandler) UpdateEngagement(c *gin.Context) {
	tenantID, userID, err := extractContext(c)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required", nil)
		return
	}

	engagementID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_ENGAGEMENT_ID", "Invalid engagement ID", nil)
		return
	}

	var req services.UpdateEngagementRequest
	// ShouldBindBodyWith (not ShouldBindJSON) so this works when reached via the
	// PatchEngagement dispatcher, which has already consumed+cached the body.
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_REQUEST_PAYLOAD", "Invalid request payload", nil)
		return
	}
	// "end_date": null clears the end date (the engagement becomes open-ended);
	// an absent end_date leaves it unchanged.
	var raw map[string]json.RawMessage
	if err := c.ShouldBindBodyWith(&raw, binding.JSON); err == nil {
		if v, ok := raw["end_date"]; ok && string(v) == "null" {
			req.ClearEndDate = true
		}
	}

	resp, err := h.service.UpdateEngagement(c.Request.Context(), tenantID, engagementID, userID, req)
	if err != nil {
		h.sendError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Engagement updated successfully", resp)
}

// ActivateEngagement handles POST /api/v1/engagements/:id/activate
func (h *EngagementHandler) ActivateEngagement(c *gin.Context) {
	tenantID, userID, err := extractContext(c)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required", nil)
		return
	}

	engagementID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_ENGAGEMENT_ID", "Invalid engagement ID", nil)
		return
	}

	// replace_active: end the engagement of the service now active on the
	// property and move its current leases over (a handover). A start date still
	// to come schedules the engagement instead; the handover then runs on that date.
	var body struct {
		ReplaceActive bool `json:"replace_active"`
	}
	_ = c.ShouldBindBodyWith(&body, binding.JSON) // optional body

	activate := h.service.ActivateEngagement
	if body.ReplaceActive {
		activate = h.service.ActivateEngagementReplacingActive
	}
	resp, err := activate(c.Request.Context(), tenantID, engagementID, userID)
	if err != nil {
		h.sendError(c, err)
		return
	}

	message := "Engagement activated successfully"
	if resp.Status == "scheduled" {
		message = "Engagement scheduled to start on its start date"
	}
	presentation.SendSuccessResponse(c, http.StatusOK, message, resp)
}

// UnscheduleEngagement handles PATCH /engagements/:id {action: "unschedule"}:
// a scheduled engagement goes back to draft.
func (h *EngagementHandler) UnscheduleEngagement(c *gin.Context) {
	tenantID, userID, err := extractContext(c)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required", nil)
		return
	}
	engagementID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_ENGAGEMENT_ID", "Invalid engagement ID", nil)
		return
	}
	resp, err := h.service.UnscheduleEngagement(c.Request.Context(), tenantID, engagementID, userID)
	if err != nil {
		h.sendError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Engagement schedule cancelled", resp)
}

// PauseEngagement handles POST /api/v1/engagements/:id/pause
func (h *EngagementHandler) PauseEngagement(c *gin.Context) {
	tenantID, userID, err := extractContext(c)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required", nil)
		return
	}

	engagementID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_ENGAGEMENT_ID", "Invalid engagement ID", nil)
		return
	}

	resp, err := h.service.PauseEngagement(c.Request.Context(), tenantID, engagementID, userID)
	if err != nil {
		h.sendError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Engagement paused successfully", resp)
}

// CloseEngagement handles POST /api/v1/engagements/:id/close
func (h *EngagementHandler) CloseEngagement(c *gin.Context) {
	tenantID, userID, err := extractContext(c)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required", nil)
		return
	}

	engagementID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_ENGAGEMENT_ID", "Invalid engagement ID", nil)
		return
	}

	// Optional body: {"end_date": "YYYY-MM-DD"} (default: today).
	var body struct {
		EndDate *string `json:"end_date"`
	}
	_ = c.ShouldBindBodyWith(&body, binding.JSON)
	var endDate *time.Time
	if body.EndDate != nil && *body.EndDate != "" {
		d, perr := time.Parse("2006-01-02", *body.EndDate)
		if perr != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "ENGAGEMENT_END_DATE_INVALID", "Invalid end date", nil)
			return
		}
		endDate = &d
	}

	resp, err := h.service.CloseEngagementOn(c.Request.Context(), tenantID, engagementID, userID, endDate)
	if err != nil {
		h.sendError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Engagement closed successfully", resp)
}

// ListByProperty handles GET /api/v1/properties/:id/engagements
func (h *EngagementHandler) ListByProperty(c *gin.Context) {
	tenantID, _, err := extractContext(c)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required", nil)
		return
	}

	propertyID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_PROPERTY_ID", "Invalid property ID", nil)
		return
	}

	resp, err := h.service.ListByProperty(c.Request.Context(), tenantID, propertyID)
	if err != nil {
		h.sendError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Property engagements retrieved successfully", resp)
}

// extractContext extracts tenant ID and user ID from the Gin context.
func extractContext(c *gin.Context) (tenantID, userID domain.ID, err error) {
	tenantIDVal, exists := c.Get("tenant_id")
	if !exists {
		return domain.ID{}, domain.ID{}, fmt.Errorf("tenant not found in context")
	}

	switch v := tenantIDVal.(type) {
	case domain.ID:
		tenantID = v
	case string:
		tenantID, err = domain.ParseID(v)
		if err != nil {
			return domain.ID{}, domain.ID{}, fmt.Errorf("invalid tenant ID")
		}
	default:
		return domain.ID{}, domain.ID{}, fmt.Errorf("invalid tenant ID format")
	}

	userIDVal, exists := c.Get("user_id")
	if !exists {
		return domain.ID{}, domain.ID{}, fmt.Errorf("user not found in context")
	}

	switch v := userIDVal.(type) {
	case domain.ID:
		userID = v
	case string:
		userID, err = domain.ParseID(v)
		if err != nil {
			return domain.ID{}, domain.ID{}, fmt.Errorf("invalid user ID")
		}
	default:
		return domain.ID{}, domain.ID{}, fmt.Errorf("invalid user ID format")
	}

	return tenantID, userID, nil
}
