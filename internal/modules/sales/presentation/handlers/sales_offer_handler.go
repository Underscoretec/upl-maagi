package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"maagi/internal/modules/sales/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// SalesOfferHandler handles HTTP requests for the sales offer module.
type SalesOfferHandler struct {
	service *services.SalesOfferService
}

// NewSalesOfferHandler creates a new SalesOfferHandler.
func NewSalesOfferHandler(service *services.SalesOfferService) *SalesOfferHandler {
	return &SalesOfferHandler{service: service}
}

// SubmitOffer handles POST /api/v1/sales/offers
func (h *SalesOfferHandler) SubmitOffer(c *gin.Context) {
	var req services.SubmitOfferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	tenantID, userID, err := extractOfferContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	resp, err := h.service.SubmitOffer(c.Request.Context(), tenantID, userID, req.EngagementID, req)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Offer submitted successfully", resp)
}

// GetOffer handles GET /api/v1/sales/offers/:id
func (h *SalesOfferHandler) GetOffer(c *gin.Context) {
	tenantID, _, err := extractOfferContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	offerID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid offer ID", err)
		return
	}

	resp, err := h.service.GetOffer(c.Request.Context(), tenantID, offerID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Offer not found", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Offer retrieved successfully", resp)
}

// PatchOffer handles PATCH /api/v1/sales/offers/:id — canonical entrypoint for
// offer lifecycle transitions selected by the body's "action". Offers have no
// partial-update endpoint, so an empty action is rejected.
func (h *SalesOfferHandler) PatchOffer(c *gin.Context) {
	var peek struct {
		Action string `json:"action"`
	}
	if err := c.ShouldBindBodyWith(&peek, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	switch peek.Action {
	case "accept":
		h.AcceptOffer(c)
	case "reject":
		h.RejectOffer(c)
	case "counter":
		h.CounterOffer(c)
	case "withdraw":
		h.WithdrawOffer(c)
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid action; expected accept, reject, counter, or withdraw", nil)
	}
}

// AcceptOffer handles POST /api/v1/sales/offers/:id/accept
func (h *SalesOfferHandler) AcceptOffer(c *gin.Context) {
	tenantID, userID, err := extractOfferContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	offerID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid offer ID", err)
		return
	}

	resp, err := h.service.AcceptOffer(c.Request.Context(), tenantID, offerID, userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Offer accepted successfully", resp)
}

// RejectOffer handles POST /api/v1/sales/offers/:id/reject
func (h *SalesOfferHandler) RejectOffer(c *gin.Context) {
	tenantID, userID, err := extractOfferContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	offerID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid offer ID", err)
		return
	}

	resp, err := h.service.RejectOffer(c.Request.Context(), tenantID, offerID, userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Offer rejected successfully", resp)
}

// CounterOffer handles POST /api/v1/sales/offers/:id/counter
func (h *SalesOfferHandler) CounterOffer(c *gin.Context) {
	tenantID, userID, err := extractOfferContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	offerID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid offer ID", err)
		return
	}

	var body struct {
		CounterAmount json.RawMessage `json:"counter_amount" binding:"required"`
	}
	if err := c.ShouldBindBodyWith(&body, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Counter amount is required", err)
		return
	}

	req := services.CounterOfferRequest{CounterAmount: body.CounterAmount}
	resp, err := h.service.CounterOffer(c.Request.Context(), tenantID, offerID, userID, req)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Counter offer submitted successfully", resp)
}

// WithdrawOffer handles POST /api/v1/sales/offers/:id/withdraw
func (h *SalesOfferHandler) WithdrawOffer(c *gin.Context) {
	tenantID, userID, err := extractOfferContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	offerID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid offer ID", err)
		return
	}

	resp, err := h.service.WithdrawOffer(c.Request.Context(), tenantID, offerID, userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Offer withdrawn successfully", resp)
}

// ListByEngagement handles GET /api/v1/engagements/:id/sales/offers
func (h *SalesOfferHandler) ListByEngagement(c *gin.Context) {
	tenantID, _, err := extractOfferContext(c)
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
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list offers", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Offers retrieved successfully", resp)
}

// ListByListing handles GET /api/v1/sales/listings/:id/offers
func (h *SalesOfferHandler) ListByListing(c *gin.Context) {
	tenantID, _, err := extractOfferContext(c)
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
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list offers", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Offers retrieved successfully", resp)
}

// extractOfferContext extracts tenant ID and user ID from the Gin context.
func extractOfferContext(c *gin.Context) (tenantID, userID domain.ID, err error) {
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
