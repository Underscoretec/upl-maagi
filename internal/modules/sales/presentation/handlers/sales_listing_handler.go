package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	salesDomain "maagi/internal/modules/sales/domain"
	"maagi/internal/modules/sales/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// SalesListingHandler handles HTTP requests for the sales listing module.
type SalesListingHandler struct {
	service *services.SalesListingService
}

// NewSalesListingHandler creates a new SalesListingHandler.
func NewSalesListingHandler(service *services.SalesListingService) *SalesListingHandler {
	return &SalesListingHandler{service: service}
}

// CreateListing handles POST /api/v1/sales/listings
func (h *SalesListingHandler) CreateListing(c *gin.Context) {
	var req services.CreateListingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	tenantID, userID, err := extractContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	resp, err := h.service.CreateListing(c.Request.Context(), tenantID, userID, req)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Sales listing created successfully", resp)
}

// GetListing handles GET /api/v1/sales/listings/:id
func (h *SalesListingHandler) GetListing(c *gin.Context) {
	tenantID, _, err := extractContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	listingID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid listing ID", err)
		return
	}

	resp, err := h.service.GetListing(c.Request.Context(), tenantID, listingID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Sales listing not found", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Sales listing retrieved successfully", resp)
}

// ListListings handles GET /api/v1/sales/listings
func (h *SalesListingHandler) ListListings(c *gin.Context) {
	tenantID, _, err := extractContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	filters := &salesDomain.ListingFilters{}

	if s := c.Query("status"); s != "" {
		status, err := salesDomain.ParseListingStatus(s)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid listing status", err)
			return
		}
		filters.Status = &status
	}
	if pid := c.Query("property_id"); pid != "" {
		id, err := domain.ParseID(pid)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
			return
		}
		filters.PropertyID = &id
	}
	if eid := c.Query("engagement_id"); eid != "" {
		id, err := domain.ParseID(eid)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid engagement ID", err)
			return
		}
		filters.EngagementID = &id
	}
	if pub := c.Query("published"); pub != "" {
		published := pub == "true"
		filters.Published = &published
	}

	resp, err := h.service.ListListings(c.Request.Context(), tenantID, filters, offset, limit)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list sales listings", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Sales listings retrieved successfully", resp)
}

// UpdateListing handles PATCH /api/v1/sales/listings/:id
func (h *SalesListingHandler) UpdateListing(c *gin.Context) {
	tenantID, userID, err := extractContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	listingID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid listing ID", err)
		return
	}

	var req services.UpdateListingRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	resp, err := h.service.UpdateListing(c.Request.Context(), tenantID, listingID, userID, req)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Sales listing updated successfully", resp)
}

// PatchListing handles PATCH /api/v1/sales/listings/:id — the canonical
// entrypoint for both partial updates and lifecycle transitions. The body's
// optional "action" selects the transition; absent/empty falls through to a
// partial update. Sub-handlers re-read the cached body via ShouldBindBodyWith.
func (h *SalesListingHandler) PatchListing(c *gin.Context) {
	var peek struct {
		Action string `json:"action"`
	}
	if err := c.ShouldBindBodyWith(&peek, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	switch peek.Action {
	case "":
		h.UpdateListing(c)
	case "publish":
		h.PublishListing(c)
	case "pause":
		h.PauseListing(c)
	case "withdraw":
		h.WithdrawListing(c)
	case "sold":
		h.MarkSold(c)
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid action; expected publish, pause, withdraw, or sold", nil)
	}
}

// PublishListing handles POST /api/v1/sales/listings/:id/publish
func (h *SalesListingHandler) PublishListing(c *gin.Context) {
	tenantID, userID, err := extractContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	listingID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid listing ID", err)
		return
	}

	resp, err := h.service.PublishListing(c.Request.Context(), tenantID, listingID, userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Sales listing published successfully", resp)
}

// PauseListing handles POST /api/v1/sales/listings/:id/pause
func (h *SalesListingHandler) PauseListing(c *gin.Context) {
	tenantID, userID, err := extractContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	listingID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid listing ID", err)
		return
	}

	resp, err := h.service.PauseListing(c.Request.Context(), tenantID, listingID, userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Sales listing paused successfully", resp)
}

// WithdrawListing handles POST /api/v1/sales/listings/:id/withdraw
func (h *SalesListingHandler) WithdrawListing(c *gin.Context) {
	tenantID, userID, err := extractContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	listingID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid listing ID", err)
		return
	}

	resp, err := h.service.WithdrawListing(c.Request.Context(), tenantID, listingID, userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Sales listing withdrawn successfully", resp)
}

// MarkSold handles POST /api/v1/sales/listings/:id/sold
func (h *SalesListingHandler) MarkSold(c *gin.Context) {
	tenantID, userID, err := extractContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	listingID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid listing ID", err)
		return
	}

	var body struct {
		SalePrice json.RawMessage `json:"sale_price" binding:"required"`
	}
	if err := c.ShouldBindBodyWith(&body, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Sale price is required", err)
		return
	}

	resp, err := h.service.MarkListingSold(c.Request.Context(), tenantID, listingID, userID, body.SalePrice)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Sales listing marked as sold successfully", resp)
}

// ListByEngagement handles GET /api/v1/engagements/:id/sales/listings
func (h *SalesListingHandler) ListByEngagement(c *gin.Context) {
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

	resp, err := h.service.ListByEngagement(c.Request.Context(), tenantID, engagementID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list sales listings", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Sales listings retrieved successfully", resp)
}

// ListByProperty handles GET /api/v1/properties/:id/sales/listings
func (h *SalesListingHandler) ListByProperty(c *gin.Context) {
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
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list sales listings", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Sales listings retrieved successfully", resp)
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
