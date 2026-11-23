package handlers

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/property/application/services"
	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// ListingServiceInterface defines the interface that listing services must implement
type ListingServiceInterface interface {
	// Sales Listing Operations
	CreateSalesListing(ctx context.Context, req services.CreateSalesListingRequest, listedBy, tenantID domain.ID) (*services.SalesListingResponse, error)
	GetSalesListing(ctx context.Context, listingID, userID, tenantID domain.ID) (*services.SalesListingResponse, error)
	UpdateSalesListing(ctx context.Context, listingID domain.ID, req services.UpdateSalesListingRequest, userID, tenantID domain.ID) (*services.SalesListingResponse, error)
	ListActiveSalesListings(ctx context.Context, tenantID domain.ID, limit, offset int) (*services.SalesListingsResponse, error)
	SearchSalesListings(ctx context.Context, criteria propertyDomain.ListingSearchCriteria) (*services.SalesListingsResponse, error)
	
	// Rental Listing Operations
	CreateRentalListing(ctx context.Context, req services.CreateRentalListingRequest, listedBy, tenantID domain.ID) (*services.RentalListingResponse, error)
	GetRentalListing(ctx context.Context, listingID, userID, tenantID domain.ID) (*services.RentalListingResponse, error)
	UpdateRentalListing(ctx context.Context, listingID domain.ID, req services.UpdateRentalListingRequest, userID, tenantID domain.ID) (*services.RentalListingResponse, error)
	ListActiveRentalListings(ctx context.Context, tenantID domain.ID, limit, offset int) (*services.RentalListingsResponse, error)
	SearchRentalListings(ctx context.Context, criteria propertyDomain.ListingSearchCriteria) (*services.RentalListingsResponse, error)
	
	// Property Viewing Operations
	ScheduleViewing(ctx context.Context, req services.CreateViewingRequest, scheduledBy, tenantID domain.ID) (*services.ViewingResponse, error)
	GetViewing(ctx context.Context, viewingID, userID, tenantID domain.ID) (*services.ViewingResponse, error)
	ConfirmViewing(ctx context.Context, viewingID, userID, tenantID domain.ID) (*services.ViewingResponse, error)
	CompleteViewing(ctx context.Context, viewingID domain.ID, rating *int, feedback string, userID, tenantID domain.ID) (*services.ViewingResponse, error)
	CancelViewing(ctx context.Context, viewingID domain.ID, reason string, userID, tenantID domain.ID) (*services.ViewingResponse, error)
	ListViewingsByListing(ctx context.Context, listingID, tenantID domain.ID, limit, offset int) (*services.ViewingsResponse, error)
}

type ListingHandler struct {
	listingService ListingServiceInterface
}

func NewListingHandler(listingService ListingServiceInterface) *ListingHandler {
	return &ListingHandler{
		listingService: listingService,
	}
}

// Sales Listing Endpoints

// CreateSalesListing creates a new sales listing
// @Summary Create sales listing
// @Description Create a new sales listing for a property
// @Tags Sales Listings
// @Accept json
// @Produce json
// @Param listing body services.CreateSalesListingRequest true "Sales listing data"
// @Success 201 {object} services.SalesListingResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /listings/sales [post]
func (h *ListingHandler) CreateSalesListing(c *gin.Context) {
	var req services.CreateSalesListingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.listingService.CreateSalesListing(c.Request.Context(), req, userIDParsed, tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to create sales listing", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Listing created successfully", response)
}

// GetSalesListing retrieves a sales listing by ID
// @Summary Get sales listing by ID
// @Description Get a specific sales listing by its ID
// @Tags Sales Listings
// @Produce json
// @Param id path string true "Sales Listing ID"
// @Success 200 {object} services.SalesListingResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /listings/sales/{id} [get]
func (h *ListingHandler) GetSalesListing(c *gin.Context) {
	listingID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid listing ID", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.listingService.GetSalesListing(c.Request.Context(), listingID, userIDParsed, tenantIDParsed)
	if err != nil {
		if err == services.ErrListingNotFound {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Sales listing not found", err)
			return
		}
		if err == services.ErrUnauthorizedListing {
			presentation.SendErrorResponse(c, http.StatusForbidden, "Access denied", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve sales listing", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// UpdateSalesListing updates an existing sales listing
// @Summary Update sales listing
// @Description Update an existing sales listing
// @Tags Sales Listings
// @Accept json
// @Produce json
// @Param id path string true "Sales Listing ID"
// @Param listing body services.UpdateSalesListingRequest true "Sales listing update data"
// @Success 200 {object} services.SalesListingResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /listings/sales/{id} [put]
func (h *ListingHandler) UpdateSalesListing(c *gin.Context) {
	listingID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid listing ID", err)
		return
	}

	var req services.UpdateSalesListingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.listingService.UpdateSalesListing(c.Request.Context(), listingID, req, userIDParsed, tenantIDParsed)
	if err != nil {
		if err == services.ErrListingNotFound {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Sales listing not found", err)
			return
		}
		if err == services.ErrUnauthorizedListing {
			presentation.SendErrorResponse(c, http.StatusForbidden, "Access denied", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update sales listing", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// ListActiveSalesListings lists active sales listings
// @Summary List active sales listings
// @Description List active sales listings with pagination
// @Tags Sales Listings
// @Produce json
// @Param limit query int false "Limit" default(10)
// @Param offset query int false "Offset" default(0)
// @Success 200 {object} services.SalesListingsResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /listings/sales [get]
func (h *ListingHandler) ListActiveSalesListings(c *gin.Context) {
	// Parse query parameters
	limit := 10
	offset := 0

	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	if o := c.Query("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	// Get tenant context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.listingService.ListActiveSalesListings(c.Request.Context(), tenantIDParsed, limit, offset)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list active sales listings", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// SearchSalesListings searches sales listings based on criteria
// @Summary Search sales listings
// @Description Search sales listings based on various criteria
// @Tags Sales Listings
// @Accept json
// @Produce json
// @Param criteria body propertyDomain.ListingSearchCriteria true "Search criteria"
// @Success 200 {object} services.SalesListingsResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /listings/sales/search [post]
func (h *ListingHandler) SearchSalesListings(c *gin.Context) {
	var criteria propertyDomain.ListingSearchCriteria
	if err := c.ShouldBindJSON(&criteria); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid search criteria", err)
		return
	}

	// Get tenant context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	// Set tenant ID in criteria
	criteria.TenantID = tenantIDParsed

	// Set default pagination if not provided
	if criteria.Limit == 0 {
		criteria.Limit = 10
	}

	response, err := h.listingService.SearchSalesListings(c.Request.Context(), criteria)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to search sales listings", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// Rental Listing Endpoints

// CreateRentalListing creates a new rental listing
// @Summary Create rental listing
// @Description Create a new rental listing for a property
// @Tags Rental Listings
// @Accept json
// @Produce json
// @Param listing body services.CreateRentalListingRequest true "Rental listing data"
// @Success 201 {object} services.RentalListingResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /listings/rentals [post]
func (h *ListingHandler) CreateRentalListing(c *gin.Context) {
	var req services.CreateRentalListingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.listingService.CreateRentalListing(c.Request.Context(), req, userIDParsed, tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to create rental listing", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Listing created successfully", response)
}

// GetRentalListing retrieves a rental listing by ID
// @Summary Get rental listing by ID
// @Description Get a specific rental listing by its ID
// @Tags Rental Listings
// @Produce json
// @Param id path string true "Rental Listing ID"
// @Success 200 {object} services.RentalListingResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /listings/rentals/{id} [get]
func (h *ListingHandler) GetRentalListing(c *gin.Context) {
	listingID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid listing ID", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.listingService.GetRentalListing(c.Request.Context(), listingID, userIDParsed, tenantIDParsed)
	if err != nil {
		if err == services.ErrListingNotFound {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Rental listing not found", err)
			return
		}
		if err == services.ErrUnauthorizedListing {
			presentation.SendErrorResponse(c, http.StatusForbidden, "Access denied", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve rental listing", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// UpdateRentalListing updates an existing rental listing
// @Summary Update rental listing
// @Description Update an existing rental listing
// @Tags Rental Listings
// @Accept json
// @Produce json
// @Param id path string true "Rental Listing ID"
// @Param listing body services.UpdateRentalListingRequest true "Rental listing update data"
// @Success 200 {object} services.RentalListingResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /listings/rentals/{id} [put]
func (h *ListingHandler) UpdateRentalListing(c *gin.Context) {
	listingID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid listing ID", err)
		return
	}

	var req services.UpdateRentalListingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.listingService.UpdateRentalListing(c.Request.Context(), listingID, req, userIDParsed, tenantIDParsed)
	if err != nil {
		if err == services.ErrListingNotFound {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Rental listing not found", err)
			return
		}
		if err == services.ErrUnauthorizedListing {
			presentation.SendErrorResponse(c, http.StatusForbidden, "Access denied", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update rental listing", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// ListActiveRentalListings lists active rental listings
// @Summary List active rental listings
// @Description List active rental listings with pagination
// @Tags Rental Listings
// @Produce json
// @Param limit query int false "Limit" default(10)
// @Param offset query int false "Offset" default(0)
// @Success 200 {object} services.RentalListingsResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /listings/rentals [get]
func (h *ListingHandler) ListActiveRentalListings(c *gin.Context) {
	// Parse query parameters
	limit := 10
	offset := 0

	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	if o := c.Query("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	// Get tenant context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.listingService.ListActiveRentalListings(c.Request.Context(), tenantIDParsed, limit, offset)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list active rental listings", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// SearchRentalListings searches rental listings based on criteria
// @Summary Search rental listings
// @Description Search rental listings based on various criteria
// @Tags Rental Listings
// @Accept json
// @Produce json
// @Param criteria body propertyDomain.ListingSearchCriteria true "Search criteria"
// @Success 200 {object} services.RentalListingsResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /listings/rentals/search [post]
func (h *ListingHandler) SearchRentalListings(c *gin.Context) {
	var criteria propertyDomain.ListingSearchCriteria
	if err := c.ShouldBindJSON(&criteria); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid search criteria", err)
		return
	}

	// Get tenant context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	// Set tenant ID in criteria
	criteria.TenantID = tenantIDParsed

	// Set default pagination if not provided
	if criteria.Limit == 0 {
		criteria.Limit = 10
	}

	response, err := h.listingService.SearchRentalListings(c.Request.Context(), criteria)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to search rental listings", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// Property Viewing Endpoints

// ScheduleViewing schedules a property viewing
// @Summary Schedule property viewing
// @Description Schedule a viewing for a property listing
// @Tags Property Viewings
// @Accept json
// @Produce json
// @Param viewing body services.CreateViewingRequest true "Viewing request data"
// @Success 201 {object} services.ViewingResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /viewings [post]
func (h *ListingHandler) ScheduleViewing(c *gin.Context) {
	var req services.CreateViewingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.listingService.ScheduleViewing(c.Request.Context(), req, userIDParsed, tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to schedule viewing", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Listing created successfully", response)
}

// GetViewing retrieves a viewing by ID
// @Summary Get viewing by ID
// @Description Get a specific viewing by its ID
// @Tags Property Viewings
// @Produce json
// @Param id path string true "Viewing ID"
// @Success 200 {object} services.ViewingResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /viewings/{id} [get]
func (h *ListingHandler) GetViewing(c *gin.Context) {
	viewingID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid viewing ID", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.listingService.GetViewing(c.Request.Context(), viewingID, userIDParsed, tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve viewing", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// ConfirmViewing confirms a scheduled viewing
// @Summary Confirm viewing
// @Description Confirm a scheduled viewing
// @Tags Property Viewings
// @Produce json
// @Param id path string true "Viewing ID"
// @Success 200 {object} services.ViewingResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /viewings/{id}/confirm [patch]
func (h *ListingHandler) ConfirmViewing(c *gin.Context) {
	viewingID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid viewing ID", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.listingService.ConfirmViewing(c.Request.Context(), viewingID, userIDParsed, tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to confirm viewing", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// CompleteViewing marks a viewing as completed
// @Summary Complete viewing
// @Description Mark a viewing as completed with optional rating and feedback
// @Tags Property Viewings
// @Accept json
// @Produce json
// @Param id path string true "Viewing ID"
// @Param request body object{rating=int,feedback=string} false "Completion details"
// @Success 200 {object} services.ViewingResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /viewings/{id}/complete [patch]
func (h *ListingHandler) CompleteViewing(c *gin.Context) {
	viewingID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid viewing ID", err)
		return
	}

	var req struct {
		Rating   *int   `json:"rating"`
		Feedback string `json:"feedback"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		// Allow empty body
		req = struct {
			Rating   *int   `json:"rating"`
			Feedback string `json:"feedback"`
		}{}
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.listingService.CompleteViewing(c.Request.Context(), viewingID, req.Rating, req.Feedback, userIDParsed, tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to complete viewing", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// CancelViewing cancels a scheduled viewing
// @Summary Cancel viewing
// @Description Cancel a scheduled viewing
// @Tags Property Viewings
// @Accept json
// @Produce json
// @Param id path string true "Viewing ID"
// @Param request body object{reason=string} true "Cancellation reason"
// @Success 200 {object} services.ViewingResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /viewings/{id}/cancel [patch]
func (h *ListingHandler) CancelViewing(c *gin.Context) {
	viewingID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid viewing ID", err)
		return
	}

	var req struct {
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.listingService.CancelViewing(c.Request.Context(), viewingID, req.Reason, userIDParsed, tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to cancel viewing", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// ListViewingsByListing lists viewings for a specific listing
// @Summary List viewings by listing
// @Description List viewings for a specific listing with pagination
// @Tags Property Viewings
// @Produce json
// @Param listing_id path string true "Listing ID"
// @Param limit query int false "Limit" default(10)
// @Param offset query int false "Offset" default(0)
// @Success 200 {object} services.ViewingsResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /listings/{listing_id}/viewings [get]
func (h *ListingHandler) ListViewingsByListing(c *gin.Context) {
	listingID, err := domain.ParseID(c.Param("listing_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid listing ID", err)
		return
	}

	// Parse query parameters
	limit := 10
	offset := 0

	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	if o := c.Query("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	// Get tenant context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.listingService.ListViewingsByListing(c.Request.Context(), listingID, tenantIDParsed, limit, offset)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list viewings", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}