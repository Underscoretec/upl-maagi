package handlers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"maagi/internal/modules/sales/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// SalesViewingHandler handles HTTP requests for the sales viewing module.
type SalesViewingHandler struct {
	service *services.SalesViewingService
}

// NewSalesViewingHandler creates a new SalesViewingHandler.
func NewSalesViewingHandler(service *services.SalesViewingService) *SalesViewingHandler {
	return &SalesViewingHandler{service: service}
}

// ScheduleViewing handles POST /api/v1/sales/viewings
func (h *SalesViewingHandler) ScheduleViewing(c *gin.Context) {
	var req services.ScheduleViewingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	tenantID, userID, err := extractViewingContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	resp, err := h.service.ScheduleViewing(c.Request.Context(), tenantID, userID, req.EngagementID, req)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Viewing scheduled successfully", resp)
}

// GetViewing handles GET /api/v1/sales/viewings/:id
func (h *SalesViewingHandler) GetViewing(c *gin.Context) {
	tenantID, _, err := extractViewingContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	viewingID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid viewing ID", err)
		return
	}

	resp, err := h.service.GetViewing(c.Request.Context(), tenantID, viewingID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Viewing not found", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Viewing retrieved successfully", resp)
}

// PatchViewing handles PATCH /api/v1/sales/viewings/:id — canonical entrypoint
// for viewing lifecycle transitions selected by the body's "action". Viewings
// have no partial-update endpoint, so an empty action is rejected.
func (h *SalesViewingHandler) PatchViewing(c *gin.Context) {
	var peek struct {
		Action string `json:"action"`
	}
	if err := c.ShouldBindBodyWith(&peek, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	switch peek.Action {
	case "confirm":
		h.ConfirmViewing(c)
	case "complete":
		h.CompleteViewing(c)
	case "cancel":
		h.CancelViewing(c)
	case "no_show":
		h.MarkNoShow(c)
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid action; expected confirm, complete, cancel, or no_show", nil)
	}
}

// ConfirmViewing handles POST /api/v1/sales/viewings/:id/confirm
func (h *SalesViewingHandler) ConfirmViewing(c *gin.Context) {
	tenantID, userID, err := extractViewingContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	viewingID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid viewing ID", err)
		return
	}

	resp, err := h.service.ConfirmViewing(c.Request.Context(), tenantID, viewingID, userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Viewing confirmed successfully", resp)
}

// CompleteViewing handles POST /api/v1/sales/viewings/:id/complete
func (h *SalesViewingHandler) CompleteViewing(c *gin.Context) {
	tenantID, userID, err := extractViewingContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	viewingID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid viewing ID", err)
		return
	}

	var req services.CompleteViewingRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	resp, err := h.service.CompleteViewing(c.Request.Context(), tenantID, viewingID, userID, req)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Viewing completed successfully", resp)
}

// CancelViewing handles POST /api/v1/sales/viewings/:id/cancel
func (h *SalesViewingHandler) CancelViewing(c *gin.Context) {
	tenantID, userID, err := extractViewingContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	viewingID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid viewing ID", err)
		return
	}

	resp, err := h.service.CancelViewing(c.Request.Context(), tenantID, viewingID, userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Viewing cancelled successfully", resp)
}

// MarkNoShow handles POST /api/v1/sales/viewings/:id/no-show
func (h *SalesViewingHandler) MarkNoShow(c *gin.Context) {
	tenantID, userID, err := extractViewingContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	viewingID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid viewing ID", err)
		return
	}

	resp, err := h.service.MarkNoShow(c.Request.Context(), tenantID, viewingID, userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Viewing marked as no-show", resp)
}

// ListByEngagement handles GET /api/v1/engagements/:id/sales/viewings
func (h *SalesViewingHandler) ListByEngagement(c *gin.Context) {
	tenantID, _, err := extractViewingContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	engagementID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid engagement ID", err)
		return
	}

	resp, err := h.service.ListByEngagement(c.Request.Context(), tenantID, engagementID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list viewings", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Viewings retrieved successfully", resp)
}

// ListByListing handles GET /api/v1/sales/listings/:id/viewings
func (h *SalesViewingHandler) ListByListing(c *gin.Context) {
	tenantID, _, err := extractViewingContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	listingID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid listing ID", err)
		return
	}

	resp, err := h.service.ListByListing(c.Request.Context(), tenantID, listingID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list viewings", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Viewings retrieved successfully", resp)
}

// extractViewingContext extracts tenant ID and user ID from the Gin context.
func extractViewingContext(c *gin.Context) (tenantID, userID domain.ID, err error) {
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
