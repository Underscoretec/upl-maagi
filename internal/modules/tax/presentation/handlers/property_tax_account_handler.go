package handlers

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	"maagi/internal/modules/tax/application/services"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// PropertyTaxAccountHandler provides HTTP handlers for property tax account management
// These are owner-level tax registration accounts (NCC/Tax ID per jurisdiction)
type PropertyTaxAccountHandler struct {
	service   *services.PropertyTaxAccountService
	validator *validator.Validate
}

// NewPropertyTaxAccountHandler creates a new property tax account handler
func NewPropertyTaxAccountHandler(service *services.PropertyTaxAccountService) *PropertyTaxAccountHandler {
	return &PropertyTaxAccountHandler{
		service:   service,
		validator: validator.New(),
	}
}

// @Summary List Property Tax Accounts
// @Description List all property tax accounts for the tenant with pagination
// @Tags Property Tax Accounts
// @Accept json
// @Produce json
// @Param limit query int false "Limit" default(20)
// @Param offset query int false "Offset" default(0)
// @Success 200 {object} services.PropertyTaxAccountListResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/tax/accounts [get]
func (h *PropertyTaxAccountHandler) ListAccounts(c *gin.Context) {
	_, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	var pp presentation.PaginationParams
	if err := c.ShouldBindQuery(&pp); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid pagination parameters", err)
		return
	}
	pp.Defaults()

	// search: the owner's name or code, accent- and case-insensitive.
	result, err := h.service.ListByTenant(c.Request.Context(), tenantID, c.Query("search"), pp.Offset(), pp.PageSize)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list property tax accounts", err)
		return
	}

	presentation.SendPaginatedResponse(c, "Property tax accounts retrieved successfully",
		result.Accounts, result.Total, pp.Page, pp.PageSize)
}

// @Summary Get Property Tax Account
// @Description Get a property tax account by ID (masked response)
// @Tags Property Tax Accounts
// @Accept json
// @Produce json
// @Param id path string true "Property Tax Account ID"
// @Success 200 {object} services.PropertyTaxAccountResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/tax/accounts/{id} [get]
func (h *PropertyTaxAccountHandler) GetAccount(c *gin.Context) {
	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property tax account ID", err)
		return
	}

	_, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	account, err := h.service.GetAccount(c.Request.Context(), id, tenantID)
	if err != nil {
		if isNotFoundError(err) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Property tax account not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get property tax account", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Property tax account retrieved successfully", account)
}

// @Summary Get Property Tax Account (Full/Unmasked)
// @Description Get a property tax account with full unmasked data. Access is audited.
// @Tags Property Tax Accounts
// @Accept json
// @Produce json
// @Param id path string true "Property Tax Account ID"
// @Success 200 {object} services.PropertyTaxAccountFullResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/tax/accounts/{id}/full [get]
func (h *PropertyTaxAccountHandler) GetAccountFull(c *gin.Context) {
	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property tax account ID", err)
		return
	}

	userID, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	// TODO: Add permission check for sensitive data access
	// For now, any authenticated user in the tenant can access

	accessReason := c.Query("reason")
	if accessReason == "" {
		accessReason = "API request"
	}

	account, err := h.service.GetAccountFull(c.Request.Context(), id, tenantID, userID, accessReason)
	if err != nil {
		if isNotFoundError(err) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Property tax account not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get property tax account", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Property tax account retrieved successfully (full access)", account)
}

// @Summary Create Property Tax Account
// @Description Create a new property tax account for an owner
// @Tags Property Tax Accounts
// @Accept json
// @Produce json
// @Param request body services.CreatePropertyTaxAccountRequest true "Create Request"
// @Success 201 {object} services.PropertyTaxAccountResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/tax/accounts [post]
func (h *PropertyTaxAccountHandler) CreateAccount(c *gin.Context) {
	var req services.CreatePropertyTaxAccountRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if err := h.validator.Struct(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
		return
	}

	userID, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	account, err := h.service.CreateAccount(c.Request.Context(), req, userID, tenantID)
	if err != nil {
		// Check for duplicate error
		if isDuplicateError(err) {
			presentation.SendErrorResponse(c, http.StatusConflict, err.Error(), err)
			return
		}
		if sendFiscalError(c, err) {
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to create property tax account", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Property tax account created successfully", account)
}

// @Summary Update Property Tax Account
// @Description Update an existing property tax account
// @Tags Property Tax Accounts
// @Accept json
// @Produce json
// @Param id path string true "Property Tax Account ID"
// @Param request body services.UpdatePropertyTaxAccountRequest true "Update Request"
// @Success 200 {object} services.PropertyTaxAccountResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/tax/accounts/{id} [patch]
// PatchAccount is the PATCH /tax/accounts/:id dispatcher (no action verbs in
// URLs — API item 6). It peeks the `action` field and routes to the matching
// lifecycle handler, or to a partial field update when absent. Supersedes the
// POST /tax/accounts/:id/{suspend,activate} routes.
//
// @Summary Update property tax account or perform an action
// @Description PATCH with `{"action":"suspend|activate|close"}` to transition; omit `action` for a partial field update.
// @Tags Property Tax Accounts
// @Accept json
// @Produce json
// @Param id path string true "Property Tax Account ID"
// @Success 200 {object} services.PropertyTaxAccountResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /tax/accounts/{id} [patch]
func (h *PropertyTaxAccountHandler) PatchAccount(c *gin.Context) {
	var peek struct {
		Action string `json:"action"`
	}
	// ShouldBindBodyWith caches the body so the delegated handler can re-read it.
	if err := c.ShouldBindBodyWith(&peek, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	switch peek.Action {
	case "":
		h.UpdateAccount(c) // no action → partial field update
	case "suspend":
		h.SuspendAccount(c)
	case "activate":
		h.ActivateAccount(c)
	case "close":
		h.CloseAccount(c)
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid action; expected suspend, activate, or close", nil)
	}
}

func (h *PropertyTaxAccountHandler) UpdateAccount(c *gin.Context) {
	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property tax account ID", err)
		return
	}

	var req services.UpdatePropertyTaxAccountRequest
	// ShouldBindBodyWith (not ShouldBindJSON) so this works when reached via the
	// PatchAccount dispatcher, which has already consumed+cached the body.
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if err := h.validator.Struct(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
		return
	}

	userID, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	account, err := h.service.UpdateAccount(c.Request.Context(), id, tenantID, userID, req)
	if err != nil {
		if isNotFoundError(err) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Property tax account not found", err)
			return
		}
		if sendFiscalError(c, err) {
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update property tax account", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Property tax account updated successfully", account)
}

// @Summary Set Account Number
// @Description Set or update the tax account number (encrypted)
// @Tags Property Tax Accounts
// @Accept json
// @Produce json
// @Param id path string true "Property Tax Account ID"
// @Param request body services.SetAccountNumberRequest true "Set Account Number Request"
// @Success 200 {object} services.PropertyTaxAccountResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/tax/accounts/{id}/account-number [put]
func (h *PropertyTaxAccountHandler) SetAccountNumber(c *gin.Context) {
	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property tax account ID", err)
		return
	}

	var req services.SetAccountNumberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if err := h.validator.Struct(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
		return
	}

	userID, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	account, err := h.service.SetAccountNumber(c.Request.Context(), id, tenantID, userID, req)
	if err != nil {
		if isNotFoundError(err) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Property tax account not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to set account number", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Account number set successfully", account)
}

// @Summary List Property Tax Accounts by Owner
// @Description List all property tax accounts for a specific owner
// @Tags Property Tax Accounts
// @Accept json
// @Produce json
// @Param owner_id path string true "Owner ID"
// @Success 200 {array} services.PropertyTaxAccountResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/tax/accounts/owner/{owner_id} [get]
func (h *PropertyTaxAccountHandler) ListByOwner(c *gin.Context) {
	ownerID, err := sharedDomain.ParseID(c.Param("owner_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", err)
		return
	}

	_, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	accounts, err := h.service.ListByOwner(c.Request.Context(), ownerID, tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list property tax accounts", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Property tax accounts retrieved successfully", accounts)
}

// @Summary Lookup or Create Property Tax Account
// @Description Lookup a property tax account by owner code, or create if not found
// @Tags Property Tax Accounts
// @Accept json
// @Produce json
// @Param request body services.LookupOrCreateRequest true "Lookup or Create Request"
// @Success 200 {object} services.PropertyTaxAccountResponse "Existing account found"
// @Success 201 {object} services.PropertyTaxAccountResponse "New account created"
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/tax/accounts/lookup [post]
func (h *PropertyTaxAccountHandler) LookupOrCreate(c *gin.Context) {
	var req services.LookupOrCreateRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if err := h.validator.Struct(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
		return
	}

	userID, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	account, created, err := h.service.GetOrCreateByOwnerCode(c.Request.Context(), req, userID, tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to lookup or create property tax account", err)
		return
	}

	statusCode := http.StatusOK
	message := "Property tax account found"
	if created {
		statusCode = http.StatusCreated
		message = "Property tax account created"
	}

	presentation.SendSuccessResponse(c, statusCode, message, account)
}

// @Summary Delete Property Tax Account
// @Description Delete a property tax account
// @Tags Property Tax Accounts
// @Accept json
// @Produce json
// @Param id path string true "Property Tax Account ID"
// @Success 204 "No Content"
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/tax/accounts/{id} [delete]
func (h *PropertyTaxAccountHandler) DeleteAccount(c *gin.Context) {
	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property tax account ID", err)
		return
	}

	_, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	if err := h.service.DeleteAccount(c.Request.Context(), id, tenantID); err != nil {
		if isNotFoundError(err) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Property tax account not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to delete property tax account", err)
		return
	}

	c.Status(http.StatusNoContent)
}

// @Summary Suspend Property Tax Account
// @Description Suspend a property tax account
// @Tags Property Tax Accounts
// @Accept json
// @Produce json
// @Param id path string true "Property Tax Account ID"
// @Success 200 {object} services.PropertyTaxAccountResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/tax/accounts/{id}/suspend [post]
func (h *PropertyTaxAccountHandler) SuspendAccount(c *gin.Context) {
	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property tax account ID", err)
		return
	}

	userID, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	account, err := h.service.SuspendAccount(c.Request.Context(), id, tenantID, userID)
	if err != nil {
		if isNotFoundError(err) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Property tax account not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Property tax account suspended successfully", account)
}

// @Summary Activate Property Tax Account
// @Description Activate a suspended property tax account
// @Tags Property Tax Accounts
// @Accept json
// @Produce json
// @Param id path string true "Property Tax Account ID"
// @Success 200 {object} services.PropertyTaxAccountResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/tax/accounts/{id}/activate [post]
func (h *PropertyTaxAccountHandler) ActivateAccount(c *gin.Context) {
	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property tax account ID", err)
		return
	}

	userID, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	account, err := h.service.ActivateAccount(c.Request.Context(), id, tenantID, userID)
	if err != nil {
		if isNotFoundError(err) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Property tax account not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Property tax account activated successfully", account)
}

// CloseAccount closes a property tax account. Reached via PatchAccount
// (PATCH /tax/accounts/:id with {"action":"close"}). The service + domain
// already supported close; this exposes it over HTTP (the prior FE
// closeAccount() called an unwired POST /:id/close and 404'd).
func (h *PropertyTaxAccountHandler) CloseAccount(c *gin.Context) {
	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property tax account ID", err)
		return
	}

	userID, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	account, err := h.service.CloseAccount(c.Request.Context(), id, tenantID, userID)
	if err != nil {
		if isNotFoundError(err) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Property tax account not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Property tax account closed successfully", account)
}

// Helper methods

func (h *PropertyTaxAccountHandler) extractUserAndTenant(c *gin.Context) (sharedDomain.ID, sharedDomain.ID, error) {
	userIDStr, exists := c.Get("user_id")
	if !exists {
		return sharedDomain.ID{}, sharedDomain.ID{}, fmt.Errorf("user ID not found in context")
	}

	userID, err := sharedDomain.ParseID(userIDStr.(string))
	if err != nil {
		return sharedDomain.ID{}, sharedDomain.ID{}, fmt.Errorf("invalid user ID: %w", err)
	}

	tenantIDStr, exists := c.Get("tenant_id")
	if !exists {
		return sharedDomain.ID{}, sharedDomain.ID{}, fmt.Errorf("tenant ID not found in context")
	}

	tenantID, err := sharedDomain.ParseID(tenantIDStr.(string))
	if err != nil {
		return sharedDomain.ID{}, sharedDomain.ID{}, fmt.Errorf("invalid tenant ID: %w", err)
	}

	return userID, tenantID, nil
}

func isDuplicateError(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	return contains(errStr, "already exists") || contains(errStr, "duplicate")
}

func isNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	// Check for NotFoundError type
	var notFoundErr *sharedDomain.NotFoundError
	if errors.As(err, &notFoundErr) {
		return true
	}
	// Check for ErrNotFound sentinel
	if errors.Is(err, sharedDomain.ErrNotFound) {
		return true
	}
	// Check error message as fallback
	errStr := err.Error()
	return contains(errStr, "not found")
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || containsImpl(s, substr))
}

func containsImpl(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// sendFiscalError answers a fiscal business-rule failure (classification, sector, fee policy) with its
// status and code instead of a 500. It reports whether it wrote a response.
func sendFiscalError(c *gin.Context, err error) bool {
	var fe *domain.FiscalError
	if !errors.As(err, &fe) {
		return false
	}
	presentation.SendErrorResponseWithCode(c, fiscalStatus(fe.Code), fe.Code, fe.Code, err)
	return true
}
