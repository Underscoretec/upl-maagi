package handlers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	engagementDomain "maagi/internal/modules/engagement/domain"
	"maagi/internal/modules/engagement/application/services"
	"maagi/internal/shared/domain"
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

// CreateEngagement handles POST /api/v1/engagements
func (h *EngagementHandler) CreateEngagement(c *gin.Context) {
	var req services.CreateEngagementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	tenantID, userID, err := extractContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	resp, err := h.service.CreateEngagement(c.Request.Context(), tenantID, userID, req)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Engagement created successfully", resp)
}

// GetEngagement handles GET /api/v1/engagements/:id
func (h *EngagementHandler) GetEngagement(c *gin.Context) {
	tenantID, _, err := extractContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	engagementID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid engagement ID", err)
		return
	}

	resp, err := h.service.GetEngagement(c.Request.Context(), tenantID, engagementID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Engagement not found", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Engagement retrieved successfully", resp)
}

// GetStatistics handles GET /api/v1/engagements/statistics
func (h *EngagementHandler) GetStatistics(c *gin.Context) {
	tenantID, _, err := extractContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	resp, err := h.service.GetStatistics(c.Request.Context(), tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get engagement statistics", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Engagement statistics retrieved successfully", resp)
}

// ListEngagements handles GET /api/v1/engagements
func (h *EngagementHandler) ListEngagements(c *gin.Context) {
	tenantID, _, err := extractContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	var pp presentation.PaginationParams
	_ = c.ShouldBindQuery(&pp)
	pp.Defaults()

	filters := &engagementDomain.EngagementListFilters{}

	if t := c.Query("type"); t != "" {
		et, err := engagementDomain.ParseEngagementType(t)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid engagement type", err)
			return
		}
		filters.EngagementType = &et
	}
	if s := c.Query("status"); s != "" {
		es, err := engagementDomain.ParseEngagementStatus(s)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid engagement status", err)
			return
		}
		filters.Status = &es
	}
	if pid := c.Query("property_id"); pid != "" {
		id, err := domain.ParseID(pid)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
			return
		}
		filters.PropertyID = &id
	}
	if oid := c.Query("owner_id"); oid != "" {
		id, err := domain.ParseID(oid)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", err)
			return
		}
		filters.OwnerID = &id
	}

	resp, err := h.service.ListEngagements(c.Request.Context(), tenantID, filters, pp.Offset(), pp.PageSize)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list engagements", err)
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
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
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
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid action; expected activate, pause, or close", nil)
	}
}

func (h *EngagementHandler) UpdateEngagement(c *gin.Context) {
	tenantID, userID, err := extractContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	engagementID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid engagement ID", err)
		return
	}

	var req services.UpdateEngagementRequest
	// ShouldBindBodyWith (not ShouldBindJSON) so this works when reached via the
	// PatchEngagement dispatcher, which has already consumed+cached the body.
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	resp, err := h.service.UpdateEngagement(c.Request.Context(), tenantID, engagementID, userID, req)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Engagement updated successfully", resp)
}

// ActivateEngagement handles POST /api/v1/engagements/:id/activate
func (h *EngagementHandler) ActivateEngagement(c *gin.Context) {
	tenantID, userID, err := extractContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	engagementID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid engagement ID", err)
		return
	}

	resp, err := h.service.ActivateEngagement(c.Request.Context(), tenantID, engagementID, userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Engagement activated successfully", resp)
}

// PauseEngagement handles POST /api/v1/engagements/:id/pause
func (h *EngagementHandler) PauseEngagement(c *gin.Context) {
	tenantID, userID, err := extractContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	engagementID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid engagement ID", err)
		return
	}

	resp, err := h.service.PauseEngagement(c.Request.Context(), tenantID, engagementID, userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Engagement paused successfully", resp)
}

// CloseEngagement handles POST /api/v1/engagements/:id/close
func (h *EngagementHandler) CloseEngagement(c *gin.Context) {
	tenantID, userID, err := extractContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	engagementID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid engagement ID", err)
		return
	}

	resp, err := h.service.CloseEngagement(c.Request.Context(), tenantID, engagementID, userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Engagement closed successfully", resp)
}

// ListByProperty handles GET /api/v1/properties/:id/engagements
func (h *EngagementHandler) ListByProperty(c *gin.Context) {
	tenantID, _, err := extractContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	propertyID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
		return
	}

	resp, err := h.service.ListByProperty(c.Request.Context(), tenantID, propertyID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list engagements", err)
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
