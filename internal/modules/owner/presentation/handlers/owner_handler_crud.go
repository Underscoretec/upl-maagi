package handlers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"maagi/internal/modules/owner/application/services"
	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// GetOwnerAnalytics returns comprehensive analytics for a specific owner (agency view).
// Combines revenue data from the financial module with property statistics.
// @Summary Get owner analytics
// @Description Get comprehensive analytics for a specific owner including revenue, occupancy, and property breakdown
// @Tags Owners
// @Produce json
// @Param id path string true "Owner ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /owners/{id}/analytics [get]
func (h *OwnerHandler) GetOwnerAnalytics(c *gin.Context) {
	ownerID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", err)
		return
	}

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

	if h.analyticsProvider == nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Analytics service not configured", nil)
		return
	}

	analytics, err := h.analyticsProvider.GetOwnerAnalytics(c.Request.Context(), ownerID, tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve owner analytics", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Owner analytics retrieved successfully", analytics)
}

// GetOwnerStats returns the owner counts behind the list's summary cards
// @Summary Owner statistics
// @Description Counts of owners by status and by owner_type, each with the change since the start of the month
// @Tags Owners
// @Produce json
// @Success 200 {object} presentation.APIResponse{data=services.OwnerStatistics}
// @Failure 401 {object} presentation.APIResponse
// @Failure 501 {object} presentation.APIResponse
// @Security BearerAuth
// @Router /owners/stats [get]
func (h *OwnerHandler) GetOwnerStats(c *gin.Context) {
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
	if h.statsProvider == nil {
		presentation.SendErrorResponse(c, http.StatusNotImplemented, "Owner statistics are not available", nil)
		return
	}
	stats, err := h.statsProvider.GetOwnerStatistics(c.Request.Context(), tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve owner statistics", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Owner statistics retrieved successfully", stats)
}

// ListOwners lists owners. Default response is paginated JSON.
// Pass `?format=csv` to stream all matching owners as a CSV bundle —
// designed for the legacy-migration transform script, but any operator
// tooling can use it. All filter params (search/status/verification_status/
// id_verification_status) apply to the CSV output too. Pagination params
// are IGNORED in CSV mode — the handler paginates internally to walk every
// matching row.
func (h *OwnerHandler) ListOwners(c *gin.Context) {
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

	search := c.Query("search")
	status := c.Query("status")
	verificationStatus := c.Query("verification_status")
	idVerificationStatus := c.Query("id_verification_status")
	ownerType := strings.TrimSpace(c.Query("owner_type"))
	if ownerType != "" && !ownerDomain.OwnerType(ownerType).IsValid() {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid owner_type '"+ownerType+"'. Valid values are: individual, company, trust, partnership, joint_tenancy", nil)
		return
	}

	// CSV branch — bypass JSON pagination, walk the full filtered set.
	if strings.EqualFold(c.Query("format"), "csv") {
		h.writeOwnersCSV(c, tenantIDParsed, search, status, verificationStatus, idVerificationStatus, ownerType)
		return
	}

	var pp presentation.PaginationParams
	_ = c.ShouldBindQuery(&pp)
	pp.Defaults()

	// The owner directory filters (onboarding redesign §3.8); verification filters and owner_type keep the older path.
	var response *services.OwnersResponse
	if verificationStatus == "" && idVerificationStatus == "" && ownerType == "" {
		var categories []string
		for _, v := range strings.Split(c.Query("categories"), ",") {
			if v = strings.TrimSpace(v); v != "" {
				categories = append(categories, v)
			}
		}
		response, err = h.ownerService.ListOwnerDirectory(c.Request.Context(), tenantIDParsed, services.OwnerDirectoryQuery{
			Search: search, Status: status, Categories: categories,
			Contact: c.Query("contact"), ContactName: c.Query("contact_name"), Properties: c.Query("properties"),
			Engagement: c.Query("engagement"), TaxProfile: c.Query("tax_profile"), PayoutAccount: c.Query("payout_account"),
			Documents: c.Query("documents"), SortBy: c.Query("sort_by"), SortOrder: c.Query("sort_order"),
			Page: pp.Page, PageSize: pp.PageSize,
		})
	} else {
		response, err = h.ownerService.ListOwnersByType(c.Request.Context(), tenantIDParsed, pp.PageSize, pp.Offset(), search, status, verificationStatus, idVerificationStatus, ownerType)
	}
	if err != nil {
		var de *domain.DomainError
		if errors.As(err, &de) && de.Type == services.ErrCodeInvalidOwnerFilter {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, de.Type, de.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list owners", err)
		return
	}

	presentation.SendPaginatedResponse(c, "Owners retrieved successfully", response.Owners, response.Total, pp.Page, pp.PageSize)
}

// GetOwnerSummary answers the portfolio counts of the owner directory: all, active, inactive and per
// category, over the agency's whole portfolio.
func (h *OwnerHandler) GetOwnerSummary(c *gin.Context) {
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
	summary, err := h.ownerService.OwnerSummary(c.Request.Context(), tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to count owners", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Owner summary retrieved", summary)
}

// GetOwner retrieves an owner by ID with masked sensitive data
// @Summary Get owner (masked)
// @Description Returns owner profile with sensitive data masked (tax ID shows last 4 digits only)
// @Tags Owners
// @Produce json
// @Param id path string true "Owner ID"
// @Success 200 {object} presentation.APIResponse{data=services.RedactedOwnerResponse}
// @Failure 400 {object} presentation.APIResponse
// @Failure 401 {object} presentation.APIResponse
// @Failure 404 {object} presentation.APIResponse
// @Router /owners/{id} [get]
func (h *OwnerHandler) GetOwner(c *gin.Context) {
	ownerID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", err)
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

	response, err := h.ownerService.GetOwner(c.Request.Context(), ownerID, userIDParsed, tenantIDParsed)
	if err != nil {
		sendOwnerLookupError(c, err)
		return
	}

	// Use sensitive data service if available (returns masked data)
	if h.sensitiveDataService != nil {
		accessCtx, err := h.buildSensitiveDataAccessContext(c)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
			return
		}

		maskedResponse := h.sensitiveDataService.GetOwnerMasked(c.Request.Context(), accessCtx, response)
		presentation.SendSuccessResponse(c, http.StatusOK, "Owner retrieved successfully", maskedResponse)
		return
	}

	// Fallback to full response (legacy path - deprecated)
	presentation.SendSuccessResponse(c, http.StatusOK, "Owner retrieved successfully", response)
}

// GetOwnerFull retrieves an owner by ID with full unmasked data
// Requires elevated permissions (finance_manager, agency_admin, platform_admin)
// @Summary Get owner (full data)
// @Description Returns owner profile with full unmasked sensitive data. Requires elevated permissions.
// @Tags Owners
// @Produce json
// @Param id path string true "Owner ID"
// @Success 200 {object} presentation.APIResponse{data=services.OwnerResponse}
// @Failure 400 {object} presentation.APIResponse
// @Failure 401 {object} presentation.APIResponse
// @Failure 403 {object} presentation.APIResponse "Insufficient permissions"
// @Failure 404 {object} presentation.APIResponse
// @Router /owners/{id}/full [get]
func (h *OwnerHandler) GetOwnerFull(c *gin.Context) {
	if h.sensitiveDataService == nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Sensitive data service not initialized", nil)
		return
	}

	ownerID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", err)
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

	// Get owner first
	response, err := h.ownerService.GetOwner(c.Request.Context(), ownerID, userIDParsed, tenantIDParsed)
	if err != nil {
		sendOwnerLookupError(c, err)
		return
	}

	accessCtx, err := h.buildSensitiveDataAccessContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	// Service handles permission check and audit logging
	fullResponse, err := h.sensitiveDataService.GetOwnerFull(c.Request.Context(), accessCtx, response)
	if err != nil {
		// Check for access denied errors
		if domainErr, ok := err.(*domain.DomainError); ok && domainErr.Type == "ACCESS_DENIED" {
			presentation.SendErrorResponse(c, http.StatusForbidden, domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve owner", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Owner retrieved successfully", fullResponse)
}

// CreateOwner creates a new owner
func (h *OwnerHandler) CreateOwner(c *gin.Context) {
	var req services.CreateOwnerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}
	if !req.SalutationsValid() {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, domain.ErrCodeInvalidSalutation, "Invalid salutation", nil)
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

	response, err := h.ownerService.CreateOwner(c.Request.Context(), req, userIDParsed, tenantIDParsed)
	if err != nil {
		if errors.Is(err, ownerDomain.ErrQuotaExceeded) {
			presentation.SendErrorResponseWithCode(c, http.StatusConflict,
				"entitlement.quota_exceeded", "Your plan's owner limit has been reached.", nil)
			return
		}
		if errors.Is(err, ownerDomain.ErrDuplicateOwner) {
			presentation.SendErrorResponseWithCode(c, http.StatusConflict, "owner_already_exists",
				"An owner with this email and name already exists", nil)
			return
		}
		if sendOwnerInputError(c, err) {
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to create owner", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Owner created successfully", response)
}

// UpdateOwner updates an existing owner
// PatchOwner is the PATCH /owners/:id dispatcher (no action verbs in URLs —
// API item 6). It peeks the `action` field and routes to the matching lifecycle
// handler, or to a partial field update when absent. Supersedes the
// POST /owners/:id/{verify,reject,identity/verify,identity/reject} routes.
//
// @Summary Update owner or perform a verification action
// @Description PATCH with `{"action":"verify|reject|verify_identity|reject_identity"}` to transition; omit `action` for a partial field update.
// @Tags Owners
// @Accept json
// @Produce json
// @Param id path string true "Owner ID"
// @Success 200 {object} presentation.APIResponse
// @Failure 400 {object} presentation.APIResponse
// @Failure 404 {object} presentation.APIResponse
// @Router /owners/{id} [patch]
func (h *OwnerHandler) PatchOwner(c *gin.Context) {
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
		h.UpdateOwner(c) // no action → partial field update
	case "verify":
		h.VerifyOwner(c)
	case "reject":
		h.RejectOwner(c)
	case "verify_identity":
		h.VerifyOwnerIdentity(c)
	case "reject_identity":
		h.RejectOwnerIdentity(c)
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid action; expected verify, reject, verify_identity, or reject_identity", nil)
	}
}

func (h *OwnerHandler) UpdateOwner(c *gin.Context) {
	ownerID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", err)
		return
	}

	var req services.UpdateOwnerRequest
	// ShouldBindBodyWith (not ShouldBindJSON) so this works when reached via the
	// PatchOwner dispatcher, which has already consumed+cached the body.
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}
	if !req.SalutationsValid() {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, domain.ErrCodeInvalidSalutation, "Invalid salutation", nil)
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

	response, err := h.ownerService.UpdateOwner(c.Request.Context(), ownerID, req, userIDParsed, tenantIDParsed)
	if err != nil {
		if errors.Is(err, ownerDomain.ErrOwnerNotFound) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Owner not found", err)
			return
		}
		if errors.Is(err, ownerDomain.ErrDuplicateOwner) {
			presentation.SendErrorResponseWithCode(c, http.StatusConflict, "owner_already_exists",
				"An owner with this email and name already exists", nil)
			return
		}
		if sendOwnerInputError(c, err) {
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update owner", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Owner updated successfully", response)
}

// DeleteOwner deletes an owner (soft delete)
func (h *OwnerHandler) DeleteOwner(c *gin.Context) {
	ownerID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", err)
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

	reason := c.Query("reason")
	if reason == "" {
		reason = "Deleted by admin"
	}

	err = h.ownerService.DeleteOwner(c.Request.Context(), ownerID, reason, userIDParsed, tenantIDParsed)
	if err != nil {
		if errors.Is(err, services.ErrOwnerHasActiveProperties) {
			// Expected business-rule rejection, not a server error.
			presentation.SendErrorResponse(c, http.StatusConflict,
				"Owner has active properties; reassign or remove them before deleting", err)
			return
		}
		if errors.Is(err, ownerDomain.ErrOwnerNotFound) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Owner not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to delete owner", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Owner deleted successfully", nil)
}

// FindOwnerByCode finds an owner by their owner code
// @Summary Find owner by code
// @Description Retrieves owner details using a human-readable owner code (e.g. P-XXXXX)
// @Tags Owners
// @Accept json
// @Produce json
// @Param code path string true "Owner code"
// @Success 200 {object} presentation.APIResponse{data=services.OwnerResponse}
// @Failure 400 {object} presentation.APIResponse
// @Failure 404 {object} presentation.APIResponse
// @Failure 500 {object} presentation.APIResponse
// @Router /owners/codes/{code} [get]
func (h *OwnerHandler) FindOwnerByCode(c *gin.Context) {
	ownerCode := c.Param("code")
	if ownerCode == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Owner code is required", nil)
		return
	}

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

	response, err := h.ownerService.FindOwnerByCode(c.Request.Context(), ownerCode, tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to find owner by code", err)
		return
	}

	if response == nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Owner not found", nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Owner found", response)
}

// BulkUpdateStatus updates the status of multiple owners
// @Summary Bulk update owner status
// @Description Updates the status (active/inactive) for multiple owners at once
// @Tags Owners
// @Accept json
// @Produce json
// @Param request body services.BulkStatusUpdateRequest true "Bulk status update request"
// @Success 200 {object} presentation.APIResponse{data=services.BulkStatusUpdateResponse}
// @Failure 400 {object} presentation.APIResponse
// @Failure 401 {object} presentation.APIResponse
// @Failure 500 {object} presentation.APIResponse
// @Router /owners/bulk-status [patch]
func (h *OwnerHandler) BulkUpdateStatus(c *gin.Context) {
	var req services.BulkStatusUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Validate request
	if len(req.OwnerIDs) == 0 {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "At least one owner ID is required", nil)
		return
	}

	if len(req.OwnerIDs) > 100 {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Maximum 100 owners per request", nil)
		return
	}

	if req.Status != "active" && req.Status != "inactive" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Status must be 'active' or 'inactive'", nil)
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

	response, err := h.ownerService.BulkUpdateStatus(c.Request.Context(), req, userIDParsed, tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update owner status", err)
		return
	}

	// Aggregate-outcome HTTP status — see F2 in temporal-io-pilot/FOLLOW-UPS.md.
	// Owner DTO names: Processed = success count (only bumped on success in
	// the facade), Failed = failure count.
	presentation.SendBulkResponse(c,
		response.Processed, response.Failed,
		"Owner status updated successfully",
		"Some owners could not be updated",
		"Owner status update — every item failed; see data.results[]",
		"OWNER_BULK_ALL_FAILED",
		response,
	)
}

// sendOwnerLookupError answers 404 only when the owner does not exist; any other
// failure (database down, timeout, ...) is a 500, not a "not found".
func sendOwnerLookupError(c *gin.Context, err error) {
	if errors.Is(err, ownerDomain.ErrOwnerNotFound) {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Owner not found", err)
		return
	}
	presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve owner", err)
}

// sendOwnerInputError answers an owner the rules refuse (missing names, a category or legal form the
// agency's country does not have) with a 400 carrying the rule's own code (NAME_REQUIRED,
// INVALID_OWNER_TYPE, ...). The services wrap what the domain returns, so it is found with
// errors.As, not ==. Reports whether it responded.
func sendOwnerInputError(c *gin.Context, err error) bool {
	var de *domain.DomainError
	if errors.As(err, &de) {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, de.Type, de.Message, nil)
		return true
	}
	if errors.Is(err, ownerDomain.ErrInvalidOwner) {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "owner.validation_failed", "The owner is missing required details", nil)
		return true
	}
	return false
}
