package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// CreateOwnerAccount creates a new owner account
// @Summary Create an owner account
// @Description Create a new owner account for a property owner
// @Tags Accounts
// @Accept json
// @Produce json
// @Param account body CreateOwnerAccountDTO true "Account data"
// @Success 201 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /accounts/owners [post]
func (h *AccountHandler) CreateOwnerAccount(c *gin.Context) {
	var req CreateOwnerAccountDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}
	if err := h.validator.Struct(&req); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}

	userID, tenantID, err := h.extractContext(c)
	if err != nil {
		return
	}

	ownerID, err := sharedDomain.ParseID(req.OwnerID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", err)
		return
	}

	serviceReq := services.CreateOwnerAccountRequest{
		OwnerID:        ownerID,
		Currency:       req.Currency,
		CommissionType: req.CommissionType,
		CommissionRate: req.CommissionRate,
		OwnerName:      req.OwnerName,
		OwnerEmail:     req.OwnerEmail,
		OwnerPhone:     req.OwnerPhone,
	}

	resp, err := h.ownerAccountService.OpenAccount(c.Request.Context(), serviceReq, tenantID, userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to create owner account", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Owner account created successfully", resp.Account)
}

// GetOwnerAccount retrieves an owner account by ID
// @Summary Get an owner account
// @Description Get an owner account by its ID
// @Tags Accounts
// @Produce json
// @Param id path string true "Account ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /accounts/owners/{id} [get]
func (h *AccountHandler) GetOwnerAccount(c *gin.Context) {
	_, tenantID, err := h.extractContext(c)
	if err != nil {
		return
	}

	accountID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid account ID", err)
		return
	}

	resp, err := h.ownerAccountService.GetAccount(c.Request.Context(), accountID, tenantID)
	if err != nil {
		if sharedDomain.IsNotFoundError(err) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Owner account not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get owner account", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Owner account retrieved successfully", resp.Account)
}

// ListOwnerAccounts lists owner accounts with filtering and pagination (P10b extended).
// @Summary List owner accounts
// @Description List owner accounts with optional multi-dimensional filters and pagination.
// Supported filters: status, property_id, property_code, q, date_from, date_to,
// amount_min, amount_max. Filters category, entry_type, source_type, and renter_code are
// silently ignored (entry-level / renter-specific concepts that do not apply to owner lists).
// Each row includes has_no_managed_properties (P7 badge).
// @Tags Accounts
// @Produce json
// @Param status query string false "Filter by account status (active|pending_payout|payout_processing|overpaid|suspended|closed)"
// @Param property_id query string false "Filter owners that have a property with this UUID"
// @Param property_code query string false "Filter owners that have a property matching this code (ILIKE)"
// @Param q query string false "Free-text search on owner name and email (max 200 chars)"
// @Param date_from query string false "Filter accounts updated on or after this date (YYYY-MM-DD or RFC3339)"
// @Param date_to query string false "Filter accounts updated on or before this date"
// @Param amount_min query int false "Filter by min abs(balance) in minor units (inclusive)"
// @Param amount_max query int false "Filter by max abs(balance) in minor units (inclusive)"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Success 200 {object} presentation.SuccessResponse{data=object{accounts=[]OwnerAccountRow,total_count=int,page=int,page_size=int,total_pages=int}}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /accounts/owners [get]
func (h *AccountHandler) ListOwnerAccounts(c *gin.Context) {
	_, tenantID, err := h.extractContext(c)
	if err != nil {
		return
	}

	page, pageSize := h.parsePagination(c)
	offset := (page - 1) * pageSize

	// --- Parse P10b filter dimensions ---
	// category, entry_type, source_type, renter_code are silently ignored.
	filters, ok := parseOwnerAccountListFilters(c)
	if !ok {
		return // response already written by parseOwnerAccountListFilters
	}

	resp, err := h.ownerAccountService.ListOwnerAccountsFiltered(
		c.Request.Context(), tenantID, filters, pageSize, offset,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list owner accounts", err)
		return
	}

	// Enrich each row with the "no managed properties" badge (P7).
	// TODO(perf): N+1 query — one HasNoManagedProperties call per row. Acceptable for
	// current list sizes (typically <200 owners per tenant). A follow-up task should add
	// a bulk variant HasNoManagedPropertiesBulk(ctx, ownerIDs, tenantID) (map[ID]bool, error).
	rows := make([]OwnerAccountRow, 0, len(resp.Accounts))
	for _, acct := range resp.Accounts {
		badge, badgeErr := h.ownerAccountService.HasNoManagedProperties(c.Request.Context(), acct.OwnerID, tenantID)
		if badgeErr != nil {
			badge = false
		}
		// Project the relationship lifecycle from the engagement portfolio
		// (same source as the dashboard KPI). Non-fatal: default to draft.
		lifecycle, lcErr := h.ownerAccountService.GetOwnerLifecycle(c.Request.Context(), acct.OwnerID, tenantID)
		if lcErr != nil {
			lifecycle = domain.OwnerLifecycleDraft
		}
		rows = append(rows, OwnerAccountRow{
			OwnerAccount:           acct,
			HasNoManagedProperties: badge,
			Lifecycle:              lifecycle,
		})
	}

	totalPages := int((resp.Total + int64(pageSize) - 1) / int64(pageSize))
	presentation.SendSuccessResponse(c, http.StatusOK, "Owner accounts retrieved successfully", gin.H{
		"accounts":    rows,
		"total_count": resp.Total,
		"page":        page,
		"page_size":   pageSize,
		"total_pages": totalPages,
	})
}

// GetOwnerAccountStats retrieves owner account statistics
// @Summary Get owner account stats
// @Description Get counts by status and total owed for owner accounts
// @Tags Accounts
// @Produce json
// @Success 200 {object} presentation.SuccessResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /accounts/owners/stats [get]
func (h *AccountHandler) GetOwnerAccountStats(c *gin.Context) {
	_, tenantID, err := h.extractContext(c)
	if err != nil {
		return
	}

	counts, err := h.ownerAccountService.CountByStatus(c.Request.Context(), tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get account counts", err)
		return
	}

	totalCount, err := h.ownerAccountService.CountAll(c.Request.Context(), tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get total count", err)
		return
	}

	totalOwed, err := h.ownerAccountService.GetTotalOwed(c.Request.Context(), tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get total owed", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Owner account stats retrieved successfully", gin.H{
		"counts_by_status": counts,
		"total_count":      totalCount,
		"total_owed":       totalOwed,
	})
}

// GetPendingPayout lists owner accounts pending payout
// @Summary Get owners pending payout
// @Description List owner accounts that have accumulated balance and are pending payout
// @Tags Accounts
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Success 200 {object} presentation.SuccessResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /accounts/owners/pending-payout [get]
func (h *AccountHandler) GetPendingPayout(c *gin.Context) {
	_, tenantID, err := h.extractContext(c)
	if err != nil {
		return
	}

	page, pageSize := h.parsePagination(c)
	offset := (page - 1) * pageSize

	resp, err := h.ownerAccountService.ListPendingPayout(c.Request.Context(), tenantID, pageSize, offset)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list pending payouts", err)
		return
	}

	totalPages := int((resp.Total + int64(pageSize) - 1) / int64(pageSize))
	presentation.SendSuccessResponse(c, http.StatusOK, "Pending payouts retrieved successfully", gin.H{
		"accounts":    resp.Accounts,
		"total_count": resp.Total,
		"page":        page,
		"page_size":   pageSize,
		"total_pages": totalPages,
	})
}

// GetOwnerLedger retrieves ledger entries for an owner account
// @Summary Get owner account ledger
// @Description Get paginated ledger entries for an owner account
// @Tags Accounts
// @Produce json
// @Param id path string true "Account ID"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /accounts/owners/{id}/ledger [get]
func (h *AccountHandler) GetOwnerLedger(c *gin.Context) {
	_, tenantID, err := h.extractContext(c)
	if err != nil {
		return
	}

	accountID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid account ID", err)
		return
	}

	page, pageSize := h.parsePagination(c)
	offset := (page - 1) * pageSize

	entries, total, err := h.ownerAccountService.GetEntries(c.Request.Context(), accountID, tenantID, pageSize, offset)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get ledger entries", err)
		return
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))
	presentation.SendSuccessResponse(c, http.StatusOK, "Ledger entries retrieved successfully", gin.H{
		"entries":     entries,
		"total_count": total,
		"page":        page,
		"page_size":   pageSize,
		"total_pages": totalPages,
	})
}

// PostOwnerCredit posts a credit entry to an owner account.
//
// DEPRECATED (Phase 2b): Direct ledger writes bypass the LedgerAdjustment approval pipeline.
// For manual corrective entries use POST /api/v1/ledger-adjustments instead.
// This endpoint is retained for backward compatibility; it will be removed in a future release.
//
// @Summary Post credit to owner account
// @Description Post a credit entry to an owner account's ledger (increases what agency owes owner)
// @Tags Accounts
// @Accept json
// @Produce json
// @Param id path string true "Account ID"
// @Param entry body PostEntryDTO true "Entry data"
// @Success 201 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /accounts/owners/{id}/ledger/credits [post]
func (h *AccountHandler) PostOwnerCredit(c *gin.Context) {
	userID, tenantID, err := h.extractContext(c)
	if err != nil {
		return
	}

	accountID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid account ID", err)
		return
	}

	var req PostEntryDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}
	if err := h.validator.Struct(&req); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}

	currency := req.Currency
	if currency == "" {
		currency = "XOF"
	}

	occurredAt := time.Now().UTC()
	if req.OccurredAt != "" {
		parsed, err := parseOccurredAt(req.OccurredAt)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid occurred_at format. Use RFC3339 or YYYY-MM-DD", err)
			return
		}
		occurredAt = parsed
	}

	serviceReq := services.PostCreditRequest{
		AccountID:   accountID,
		Amount:      sharedDomain.NewMoneyFromMinorUnits(req.Amount, currency),
		Category:    req.Category,
		Description: req.Description,
		OccurredAt:  occurredAt,
		Notes:       req.Notes,
	}

	if req.SourceType != "" {
		serviceReq.SourceType = req.SourceType
	}
	if req.SourceID != "" {
		sourceID, err := sharedDomain.ParseID(req.SourceID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid source ID", err)
			return
		}
		serviceReq.SourceID = &sourceID
	}
	if req.PropertyID != "" {
		propertyID, err := sharedDomain.ParseID(req.PropertyID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
			return
		}
		serviceReq.PropertyID = &propertyID
	}

	entry, err := h.ownerAccountService.PostCredit(c.Request.Context(), serviceReq, tenantID, userID)
	if err != nil {
		if sharedDomain.IsNotFoundError(err) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Owner account not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to post credit", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Credit posted successfully", entry)
}

// PostOwnerDebit posts a debit entry to an owner account.
//
// DEPRECATED (Phase 2b): Direct ledger writes bypass the LedgerAdjustment approval pipeline.
// For manual corrective entries use POST /api/v1/ledger-adjustments instead.
// This endpoint is retained for backward compatibility; it will be removed in a future release.
// @Summary Post debit to owner account
// @Description Post a debit entry to an owner account's ledger (reduces what agency owes owner)
// @Tags Accounts
// @Accept json
// @Produce json
// @Param id path string true "Account ID"
// @Param entry body PostEntryDTO true "Entry data"
// @Success 201 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /accounts/owners/{id}/ledger/debits [post]
func (h *AccountHandler) PostOwnerDebit(c *gin.Context) {
	userID, tenantID, err := h.extractContext(c)
	if err != nil {
		return
	}

	accountID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid account ID", err)
		return
	}

	var req PostEntryDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}
	if err := h.validator.Struct(&req); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}

	currency := req.Currency
	if currency == "" {
		currency = "XOF"
	}

	occurredAt := time.Now().UTC()
	if req.OccurredAt != "" {
		parsed, err := parseOccurredAt(req.OccurredAt)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid occurred_at format. Use RFC3339 or YYYY-MM-DD", err)
			return
		}
		occurredAt = parsed
	}

	serviceReq := services.PostDebitRequest{
		AccountID:   accountID,
		Amount:      sharedDomain.NewMoneyFromMinorUnits(req.Amount, currency),
		Category:    req.Category,
		Description: req.Description,
		OccurredAt:  occurredAt,
		Notes:       req.Notes,
	}

	if req.SourceType != "" {
		serviceReq.SourceType = req.SourceType
	}
	if req.SourceID != "" {
		sourceID, err := sharedDomain.ParseID(req.SourceID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid source ID", err)
			return
		}
		serviceReq.SourceID = &sourceID
	}
	if req.PropertyID != "" {
		propertyID, err := sharedDomain.ParseID(req.PropertyID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
			return
		}
		serviceReq.PropertyID = &propertyID
	}

	entry, err := h.ownerAccountService.PostDebit(c.Request.Context(), serviceReq, tenantID, userID)
	if err != nil {
		if sharedDomain.IsNotFoundError(err) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Owner account not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to post debit", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Debit posted successfully", entry)
}

// PostOwnerPayout records a payout to an owner account.
//
// DEPRECATED: this endpoint is a compatibility shim that internally creates a
// Disbursement and atomically transitions it through deposited. New callers
// MUST use POST /api/v1/disbursements + PATCH /api/v1/disbursements/{id}.
// Removal target: v1.18.0.
//
// When disbursementService is not wired (nil), the handler falls back to the
// legacy direct-ledger path so that existing deployments that have not yet
// injected the service continue to work without a code-breaking change.
//
// @Summary Record owner payout (deprecated — compat shim)
// @Description Deprecated alias. Internally creates a Disbursement and drives it
// through request_signature → mark_deposited. A sentinel deposit document UUID is
// generated automatically (no real scan attached). The response shape is identical
// to the pre-shim version so existing callers are unaffected.
// @Tags Accounts
// @Accept json
// @Produce json
// @Param id path string true "Owner account ID"
// @Param payout body PostPayoutDTO true "Payout data"
// @Success 201 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /accounts/owners/{id}/ledger/payouts [post]
// @Deprecated true
func (h *AccountHandler) PostOwnerPayout(c *gin.Context) {
	userID, tenantID, err := h.extractContext(c)
	if err != nil {
		return
	}

	accountID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid account ID", err)
		return
	}

	var req PostPayoutDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}
	if err := h.validator.Struct(&req); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}

	currency := req.Currency
	if currency == "" {
		currency = "XOF"
	}

	// ── Compat shim path (disbursementService wired) ──────────────────────────
	// When the disbursement service is injected the payout is recorded as a
	// full Disbursement lifecycle: draft → pending_signature → deposited.
	// The deposited transition is what writes the single financial.transactions
	// row and projects ledger entries synchronously.
	if h.disbursementService != nil {
		h.postOwnerPayoutViaShim(c, accountID, tenantID, userID, req, currency)
		return
	}

	// ── Legacy path (disbursementService not yet wired) ──────────────────────
	serviceReq := services.PostPayoutRequest{
		AccountID:       accountID,
		Amount:          sharedDomain.NewMoneyFromMinorUnits(req.Amount, currency),
		PayoutReference: req.PayoutReference,
		Notes:           req.Notes,
	}

	if req.StatementID != "" {
		statementID, err := sharedDomain.ParseID(req.StatementID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid statement ID", err)
			return
		}
		serviceReq.StatementID = &statementID
	}

	resp, err := h.ownerAccountService.PostPayout(c.Request.Context(), serviceReq, tenantID, userID)
	if err != nil {
		if sharedDomain.IsNotFoundError(err) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Owner account not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to record payout", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Payout recorded successfully", resp.Account)
}

// PostDoubleEntryPayment posts a double-entry rent payment
// @Summary Post double-entry rent payment
// @Description Post a rent payment with automatic double-entry: debits renter, credits owner (net of commission)
// @Tags Accounts
// @Accept json
// @Produce json
// @Param id path string true "Renter Account ID"
// @Param payment body PostDoubleEntryPaymentDTO true "Payment data"
// @Success 201 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /accounts/renters/{id}/ledger/double-entry-payment [post]
func (h *AccountHandler) PostDoubleEntryPayment(c *gin.Context) {
	userID, tenantID, err := h.extractContext(c)
	if err != nil {
		return
	}

	renterAccountID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid renter account ID", err)
		return
	}

	var req PostDoubleEntryPaymentDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}
	if err := h.validator.Struct(&req); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}

	ownerAccountID, err := sharedDomain.ParseID(req.OwnerAccountID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner account ID", err)
		return
	}

	currency := req.Currency
	if currency == "" {
		currency = "XOF"
	}

	occurredAt := time.Now().UTC()
	if req.OccurredAt != "" {
		parsed, err := parseOccurredAt(req.OccurredAt)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid occurred_at format. Use RFC3339 or YYYY-MM-DD", err)
			return
		}
		occurredAt = parsed
	}

	serviceReq := services.PostRentPaymentDoubleEntryRequest{
		RenterAccountID: renterAccountID,
		OwnerAccountID:  ownerAccountID,
		PaymentAmount:   sharedDomain.NewMoneyFromMinorUnits(req.Amount, currency),
		CommissionRate:  req.CommissionRate,
		Description:     req.Description,
		OccurredAt:      occurredAt,
	}

	if req.PropertyID != "" {
		propertyID, err := sharedDomain.ParseID(req.PropertyID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
			return
		}
		serviceReq.PropertyID = &propertyID
	}
	if req.EngagementID != "" {
		engagementID, err := sharedDomain.ParseID(req.EngagementID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid engagement ID", err)
			return
		}
		serviceReq.EngagementID = &engagementID
	}
	if req.SourceType != "" {
		serviceReq.SourceType = req.SourceType
	}
	if req.SourceID != "" {
		sourceID, err := sharedDomain.ParseID(req.SourceID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid source ID", err)
			return
		}
		serviceReq.SourceID = &sourceID
	}

	result, err := h.ledgerService.PostRentPaymentDoubleEntry(c.Request.Context(), serviceReq, tenantID, userID)
	if err != nil {
		if sharedDomain.IsNotFoundError(err) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Account not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to post double-entry payment", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Double-entry payment posted successfully", result)
}

// GetOwnerLedgerFiltered retrieves filtered, paginated ledger entries for an owner account (P10).
//
// @Summary Get filtered owner account ledger
// @Description Get paginated ledger entries for an owner account with optional multi-dimensional filters (P10 unified contract).
// @Tags Accounts
// @Produce json
// @Param id path string true "Owner Account ID (UUID)"
// @Param page query int false "Page number (1-based, default 1)"
// @Param page_size query int false "Items per page (max 100, default 20)"
// @Param date_from query string false "Filter occurred_at >= date. RFC3339 or YYYY-MM-DD."
// @Param date_to query string false "Filter occurred_at <= date. RFC3339 or YYYY-MM-DD."
// @Param property_id query string false "Filter by property UUID"
// @Param property_code query string false "Case-insensitive partial match on property code"
// @Param renter_code query string false "Case-insensitive partial match on renter code"
// @Param status query string false "Filter by owner account status. Allowed: active|pending_payout|payout_processing|overpaid|suspended|closed"
// @Param category query string false "Filter by movement category"
// @Param entry_type query string false "Filter by entry type. Passing a legacy category value triggers deprecation headers."
// @Param source_type query string false "Filter by source type"
// @Param source_id query string false "Filter by source UUID"
// @Param counterparty_account_id query string false "Filter by counterparty account UUID"
// @Param q query string false "Free-text search"
// @Param amount_min query int false "Minimum amount (minor units)"
// @Param amount_max query int false "Maximum amount (minor units)"
// @Success 200 {object} presentation.SuccessResponse{data=object{entries=[]domain.LedgerEntry,total_count=int,page=int,page_size=int,total_pages=int}}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /accounts/owner/{id}/ledger [get]
func (h *AccountHandler) GetOwnerLedgerFiltered(c *gin.Context) {
	_, tenantID, err := h.extractContext(c)
	if err != nil {
		return
	}

	accountID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid account ID", err)
		return
	}

	page, pageSize := h.parsePagination(c)
	if page < 1 {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"invalid_pagination", "page must be >= 1", nil)
		return
	}
	if pageSize > 100 {
		pageSize = 100
	}
	offset := (page - 1) * pageSize

	filters, _, filterErr := parseLedgerFiltersP10(c, "owner")
	if filterErr != nil {
		return
	}

	entries, total, err := h.ledgerService.ListEntries(c.Request.Context(), accountID, tenantID, filters, pageSize, offset)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get owner ledger entries", err)
		return
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))
	presentation.SendSuccessResponse(c, http.StatusOK, "Ledger entries retrieved", gin.H{
		"entries":     entries,
		"total_count": total,
		"page":        page,
		"page_size":   pageSize,
		"total_pages": totalPages,
	})
}
