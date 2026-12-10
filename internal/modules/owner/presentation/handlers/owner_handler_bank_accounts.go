package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/owner/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// An owner's bank accounts are reachable only through an owner of the
// caller's agency: every route checks the owner first, and the account routes
// also check the account belongs to that owner. Anything else is 404, so
// nothing is revealed about other agencies' records.

// callerIDs reads the caller's agency and user from the request context.
func callerIDs(c *gin.Context) (tenantID, userID domain.ID, ok bool) {
	rawTenant, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return domain.ID{}, domain.ID{}, false
	}
	tenantID, err := presentation.ParseIDFromContext(rawTenant)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return domain.ID{}, domain.ID{}, false
	}
	rawUser, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return domain.ID{}, domain.ID{}, false
	}
	userID, err = presentation.ParseIDFromContext(rawUser)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return domain.ID{}, domain.ID{}, false
	}
	return tenantID, userID, true
}

// sendBankAccountError answers 404 for an unknown owner or account, 500
// otherwise.
func sendBankAccountError(c *gin.Context, err error, message string) {
	if errors.Is(err, services.ErrBankAccountNotFound) {
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "not_found", "Bank account not found", nil)
		return
	}
	presentation.SendErrorResponse(c, http.StatusInternalServerError, message, err)
}

// CreateBankAccount creates a new bank account for an owner
func (h *OwnerHandler) CreateBankAccount(c *gin.Context) {
	if h.bankAccountService == nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Bank account service not initialized", nil)
		return
	}

	ownerID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", err)
		return
	}

	var req services.CreateBankAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	tenantID, userID, ok := callerIDs(c)
	if !ok {
		return
	}

	response, err := h.bankAccountService.CreateBankAccount(c.Request.Context(), req, ownerID, tenantID, userID)
	if err != nil {
		sendBankAccountError(c, err, "Failed to create bank account")
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Bank account created successfully", response)
}

// GetBankAccounts retrieves all bank accounts for an owner with masked sensitive data
// @Summary Get owner bank accounts (masked)
// @Description Returns bank accounts with sensitive data masked (account numbers show last 4 digits only)
// @Tags Owner Bank Accounts
// @Produce json
// @Param id path string true "Owner ID"
// @Success 200 {object} presentation.APIResponse{data=[]services.OwnerFinancialAccountResponse}
// @Failure 400 {object} presentation.APIResponse
// @Failure 401 {object} presentation.APIResponse
// @Failure 404 {object} presentation.APIResponse
// @Failure 500 {object} presentation.APIResponse
// @Router /owners/{id}/bank-accounts [get]
func (h *OwnerHandler) GetBankAccounts(c *gin.Context) {
	if h.bankAccountService == nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Bank account service not initialized", nil)
		return
	}

	ownerID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", err)
		return
	}

	tenantID, _, ok := callerIDs(c)
	if !ok {
		return
	}
	if err := h.bankAccountService.RequireOwner(c.Request.Context(), tenantID, ownerID); err != nil {
		sendBankAccountError(c, err, "Failed to retrieve bank accounts")
		return
	}

	// Use sensitive data service if available (returns masked data)
	if h.sensitiveDataService != nil {
		accessCtx, err := h.buildSensitiveDataAccessContext(c)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
			return
		}

		response, err := h.sensitiveDataService.GetFinancialAccountsMasked(
			c.Request.Context(),
			accessCtx,
			ownerID,
		)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve bank accounts", err)
			return
		}

		presentation.SendSuccessResponse(c, http.StatusOK, "Bank accounts retrieved successfully", response)
		return
	}

	response, err := h.bankAccountService.GetBankAccountsByOwner(c.Request.Context(), tenantID, ownerID)
	if err != nil {
		sendBankAccountError(c, err, "Failed to retrieve bank accounts")
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Bank accounts retrieved successfully", response)
}

// GetBankAccountsFull retrieves all bank accounts with full unmasked data
// Requires elevated permissions (finance_manager, agency_admin, platform_admin)
// @Summary Get owner bank accounts (full data)
// @Description Returns bank accounts with full unmasked sensitive data. Requires elevated permissions.
// @Tags Owner Bank Accounts
// @Produce json
// @Param id path string true "Owner ID"
// @Success 200 {object} presentation.APIResponse{data=[]services.FullBankAccountResponse}
// @Failure 400 {object} presentation.APIResponse
// @Failure 401 {object} presentation.APIResponse
// @Failure 403 {object} presentation.APIResponse "Insufficient permissions"
// @Failure 404 {object} presentation.APIResponse
// @Failure 500 {object} presentation.APIResponse
// @Router /owners/{id}/bank-accounts/full [get]
func (h *OwnerHandler) GetBankAccountsFull(c *gin.Context) {
	if h.sensitiveDataService == nil || h.bankAccountService == nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Sensitive data service not initialized", nil)
		return
	}

	ownerID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", err)
		return
	}

	tenantID, _, ok := callerIDs(c)
	if !ok {
		return
	}
	if err := h.bankAccountService.RequireOwner(c.Request.Context(), tenantID, ownerID); err != nil {
		sendBankAccountError(c, err, "Failed to retrieve bank accounts")
		return
	}

	accessCtx, err := h.buildSensitiveDataAccessContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	// Service handles permission check and audit logging
	response, err := h.sensitiveDataService.GetFinancialAccountsFull(
		c.Request.Context(),
		accessCtx,
		ownerID,
	)
	if err != nil {
		// Check for access denied errors
		if domainErr, ok := err.(*domain.DomainError); ok && domainErr.Type == "ACCESS_DENIED" {
			presentation.SendErrorResponse(c, http.StatusForbidden, domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve bank accounts", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Bank accounts retrieved successfully", response)
}

// UpdateBankAccount updates an existing bank account for an owner (partial update)
// @Summary Update owner bank account
// @Description Update an existing bank account with partial data
// @Tags Owner Bank Accounts
// @Accept json
// @Produce json
// @Param id path string true "Owner ID"
// @Param account_id path string true "Bank Account ID"
// @Param request body services.UpdateBankAccountRequest true "Fields to update"
// @Success 200 {object} presentation.SuccessResponse{data=services.BankAccountResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /owners/{id}/bank-accounts/{account_id} [patch]
func (h *OwnerHandler) UpdateBankAccount(c *gin.Context) {
	if h.bankAccountService == nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Bank account service not initialized", nil)
		return
	}

	ownerID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", err)
		return
	}

	accountID, err := domain.ParseID(c.Param("account_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid bank account ID", err)
		return
	}

	var req services.UpdateBankAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	tenantID, userID, ok := callerIDs(c)
	if !ok {
		return
	}

	response, err := h.bankAccountService.UpdateBankAccount(c.Request.Context(), tenantID, ownerID, accountID, req, userID)
	if err != nil {
		sendBankAccountError(c, err, "Failed to update bank account")
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Bank account updated successfully", response)
}

// DeleteBankAccount removes a bank account for an owner
// @Summary Delete owner bank account
// @Description Soft-delete a bank account (sets is_active = false)
// @Tags Owner Bank Accounts
// @Produce json
// @Param id path string true "Owner ID"
// @Param account_id path string true "Bank Account ID"
// @Success 204 "Bank account deleted"
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /owners/{id}/bank-accounts/{account_id} [delete]
func (h *OwnerHandler) DeleteBankAccount(c *gin.Context) {
	if h.bankAccountService == nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Bank account service not initialized", nil)
		return
	}

	ownerID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", err)
		return
	}

	accountID, err := domain.ParseID(c.Param("account_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid bank account ID", err)
		return
	}

	tenantID, _, ok := callerIDs(c)
	if !ok {
		return
	}

	if err := h.bankAccountService.DeleteBankAccount(c.Request.Context(), tenantID, ownerID, accountID); err != nil {
		sendBankAccountError(c, err, "Failed to delete bank account")
		return
	}

	c.Status(http.StatusNoContent)
}
