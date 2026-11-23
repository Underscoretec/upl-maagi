package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// CreateRenterAccount creates a new renter account
// @Summary Create a renter account
// @Description Create a new renter account linked to a lease
// @Tags Accounts
// @Accept json
// @Produce json
// @Param account body CreateRenterAccountDTO true "Account data"
// @Success 201 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /accounts/renters [post]
func (h *AccountHandler) CreateRenterAccount(c *gin.Context) {
	var req CreateRenterAccountDTO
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

	renterID, err := sharedDomain.ParseID(req.RenterID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid renter ID", err)
		return
	}
	leaseID, err := sharedDomain.ParseID(req.LeaseID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid lease ID", err)
		return
	}
	propertyID, err := sharedDomain.ParseID(req.PropertyID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
		return
	}
	ownerID, err := sharedDomain.ParseID(req.OwnerID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", err)
		return
	}

	currency := req.Currency
	if currency == "" {
		currency = "XOF"
	}

	var unitID *sharedDomain.ID
	if req.UnitID != "" {
		parsed, err := sharedDomain.ParseID(req.UnitID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid unit ID", err)
			return
		}
		unitID = &parsed
	}

	serviceReq := services.CreateRenterAccountRequest{
		RenterID:        renterID,
		LeaseID:         leaseID,
		PropertyID:      propertyID,
		OwnerID:         ownerID,
		UnitID:          unitID,
		SecurityDeposit: sharedDomain.NewMoneyFromMinorUnits(req.SecurityDeposit, currency),
		Currency:        currency,
		RenterName:      req.RenterName,
		RenterEmail:     req.RenterEmail,
		RenterPhone:     req.RenterPhone,
	}

	resp, err := h.renterAccountService.CreateRenterAccount(c.Request.Context(), serviceReq, tenantID, userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to create renter account", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Renter account created successfully", resp.Account)
}

// GetRenterAccount retrieves a renter account by ID
// @Summary Get a renter account
// @Description Get a renter account by its ID
// @Tags Accounts
// @Produce json
// @Param id path string true "Account ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /accounts/renters/{id} [get]
func (h *AccountHandler) GetRenterAccount(c *gin.Context) {
	_, tenantID, err := h.extractContext(c)
	if err != nil {
		return
	}

	accountID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid account ID", err)
		return
	}

	resp, err := h.renterAccountService.GetRenterAccount(c.Request.Context(), accountID, tenantID)
	if err != nil {
		if sharedDomain.IsNotFoundError(err) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Renter account not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get renter account", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Renter account retrieved successfully", resp.Account)
}

// ListRenterAccounts lists renter accounts with filtering and pagination (P10b extended).
// @Summary List renter accounts
// @Description List renter accounts with optional multi-dimensional filters and pagination.
// Supported filters: status, property_id, property_code, renter_code, q, date_from, date_to,
// amount_min, amount_max. Filters category, entry_type, and source_type are silently ignored
// (they are entry-level concepts that do not apply to account lists).
// @Tags Accounts
// @Produce json
// @Param status query string false "Filter by account status (current|in_arrears|settling|awaiting_payment|awaiting_refund|in_collections|settled|written_off)"
// @Param property_id query string false "Filter by property UUID (exact match)"
// @Param property_code query string false "Filter by property code (case-insensitive partial match)"
// @Param renter_code query string false "Filter by renter code (case-insensitive partial match)"
// @Param q query string false "Free-text search on renter name and email (max 200 chars)"
// @Param date_from query string false "Filter accounts updated on or after this date (YYYY-MM-DD or RFC3339). Uses updated_at as last-activity proxy."
// @Param date_to query string false "Filter accounts updated on or before this date (end of day expanded for YYYY-MM-DD)"
// @Param amount_min query int false "Filter by min abs(balance) in minor units (inclusive)"
// @Param amount_max query int false "Filter by max abs(balance) in minor units (inclusive)"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Success 200 {object} presentation.SuccessResponse{data=object{accounts=[]domain.RenterAccount,total_count=int,page=int,page_size=int,total_pages=int}}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /accounts/renters [get]
func (h *AccountHandler) ListRenterAccounts(c *gin.Context) {
	_, tenantID, err := h.extractContext(c)
	if err != nil {
		return
	}

	page, pageSize := h.parsePagination(c)
	offset := (page - 1) * pageSize

	// --- Parse P10b filter dimensions ---
	// category, entry_type, source_type are silently ignored (entry-level concepts).
	filters, ok := parseRenterAccountListFilters(c)
	if !ok {
		return // response already written by parseRenterAccountListFilters
	}

	resp, err := h.renterAccountService.ListRenterAccountsFiltered(
		c.Request.Context(), tenantID, filters, pageSize, offset,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list renter accounts", err)
		return
	}

	totalPages := int((resp.Total + int64(pageSize) - 1) / int64(pageSize))
	presentation.SendSuccessResponse(c, http.StatusOK, "Renter accounts retrieved successfully", gin.H{
		"accounts":    resp.Accounts,
		"total_count": resp.Total,
		"page":        page,
		"page_size":   pageSize,
		"total_pages": totalPages,
	})
}

// GetRenterAccountStats retrieves renter account statistics
// @Summary Get renter account stats
// @Description Get counts by status and total outstanding for renter accounts
// @Tags Accounts
// @Produce json
// @Success 200 {object} presentation.SuccessResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /accounts/renters/stats [get]
func (h *AccountHandler) GetRenterAccountStats(c *gin.Context) {
	_, tenantID, err := h.extractContext(c)
	if err != nil {
		return
	}

	counts, err := h.renterAccountService.CountByStatus(c.Request.Context(), tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get account counts", err)
		return
	}

	totalCount, err := h.renterAccountService.CountAll(c.Request.Context(), tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get total count", err)
		return
	}

	outstanding, err := h.renterAccountService.GetTotalOutstanding(c.Request.Context(), tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get total outstanding", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Renter account stats retrieved successfully", gin.H{
		"counts_by_status":  counts,
		"total_count":       totalCount,
		"total_outstanding": outstanding,
	})
}

// InitiateSettlement initiates settlement for a renter account
// @Summary Initiate settlement
// @Description Move a renter account into the settling phase
// @Tags Accounts
// @Accept json
// @Produce json
// @Param id path string true "Account ID"
// @Param settlement body InitiateSettlementDTO true "Settlement data"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /accounts/renters/{id}/initiate-settlement [post]
// PatchRenterAccount is the canonical PATCH /accounts/renters/:id entrypoint
// (API item 6). The body's "action" selects a settlement/collections transition.
// Renter accounts have no partial-update endpoint, so an empty action is
// rejected. Body-reading sub-handlers re-read the cached body via
// ShouldBindBodyWith.
func (h *AccountHandler) PatchRenterAccount(c *gin.Context) {
	var peek struct {
		Action string `json:"action"`
	}
	if err := c.ShouldBindBodyWith(&peek, binding.JSON); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}
	switch peek.Action {
	case "initiate-settlement":
		h.InitiateSettlement(c)
	case "complete-settlement":
		h.CompleteSettlement(c)
	case "write-off":
		h.WriteOffAccount(c)
	case "escalate":
		h.EscalateToCollections(c)
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid action; expected initiate-settlement, complete-settlement, write-off, or escalate", nil)
	}
}

func (h *AccountHandler) InitiateSettlement(c *gin.Context) {
	_, tenantID, err := h.extractContext(c)
	if err != nil {
		return
	}

	accountID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid account ID", err)
		return
	}

	var req InitiateSettlementDTO
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}

	dueDate, err := time.Parse("2006-01-02", req.SettlementDueDate)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid settlement_due_date format. Use YYYY-MM-DD", err)
		return
	}

	resp, err := h.renterAccountService.InitiateSettlement(c.Request.Context(), accountID, tenantID, dueDate)
	if err != nil {
		if sharedDomain.IsNotFoundError(err) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Renter account not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to initiate settlement", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Settlement initiated successfully", resp.Account)
}

// CompleteSettlement completes settlement for a renter account
// @Summary Complete settlement
// @Description Finalize settlement based on the current balance
// @Tags Accounts
// @Produce json
// @Param id path string true "Account ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /accounts/renters/{id}/complete-settlement [post]
func (h *AccountHandler) CompleteSettlement(c *gin.Context) {
	_, tenantID, err := h.extractContext(c)
	if err != nil {
		return
	}

	accountID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid account ID", err)
		return
	}

	resp, err := h.renterAccountService.CompleteSettlement(c.Request.Context(), accountID, tenantID)
	if err != nil {
		if sharedDomain.IsNotFoundError(err) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Renter account not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to complete settlement", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Settlement completed successfully", resp.Account)
}

// WriteOffAccount writes off an outstanding balance
// @Summary Write off account
// @Description Forgive the outstanding balance on a renter account
// @Tags Accounts
// @Accept json
// @Produce json
// @Param id path string true "Account ID"
// @Param writeoff body WriteOffDTO true "Write-off data"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /accounts/renters/{id}/write-off [post]
func (h *AccountHandler) WriteOffAccount(c *gin.Context) {
	userID, tenantID, err := h.extractContext(c)
	if err != nil {
		return
	}

	accountID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid account ID", err)
		return
	}

	var req WriteOffDTO
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}
	if err := h.validator.Struct(&req); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}

	resp, err := h.renterAccountService.WriteOffAccount(c.Request.Context(), accountID, tenantID, userID, req.Reason)
	if err != nil {
		if sharedDomain.IsNotFoundError(err) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Renter account not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to write off account", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Account written off successfully", resp.Account)
}

// EscalateToCollections escalates a renter account to collections
// @Summary Escalate to collections
// @Description Escalate a renter account to legal/collections
// @Tags Accounts
// @Accept json
// @Produce json
// @Param id path string true "Account ID"
// @Param escalate body EscalateDTO true "Escalation data"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /accounts/renters/{id}/escalate [post]
func (h *AccountHandler) EscalateToCollections(c *gin.Context) {
	_, tenantID, err := h.extractContext(c)
	if err != nil {
		return
	}

	accountID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid account ID", err)
		return
	}

	var req EscalateDTO
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}
	if err := h.validator.Struct(&req); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}

	resp, err := h.renterAccountService.EscalateToCollections(c.Request.Context(), accountID, tenantID, req.Reason)
	if err != nil {
		if sharedDomain.IsNotFoundError(err) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Renter account not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to escalate account", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Account escalated to collections", resp.Account)
}

// PostCharge posts a charge to a renter account.
//
// DEPRECATED (Phase 2b): This endpoint bypasses the LedgerAdjustment approval pipeline.
// Callers that need to make manual corrective entries to the ledger should use
// POST /api/v1/ledger-adjustments instead, which routes all corrections through
// the approvable LedgerAdjustment aggregate.
// This endpoint is retained for backward compatibility; it will be removed in a future release.
//
// @Summary Post charge
// @Description Post a charge entry to a renter account's ledger
// @Tags Accounts
// @Accept json
// @Produce json
// @Param id path string true "Account ID"
// @Param entry body PostEntryDTO true "Entry data"
// @Success 201 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /accounts/renters/{id}/ledger/charges [post]
func (h *AccountHandler) PostCharge(c *gin.Context) {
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

	serviceReq := services.PostChargeToRenterRequest{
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

	entry, err := h.ledgerService.PostChargeToRenter(c.Request.Context(), serviceReq, tenantID, userID)
	if err != nil {
		if sharedDomain.IsNotFoundError(err) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Renter account not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to post charge", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Charge posted successfully", entry)
}

// PostPayment posts a payment to a renter account.
//
// DEPRECATED (Phase 2b): This endpoint bypasses the LedgerAdjustment approval pipeline.
// For manual corrective payments use POST /api/v1/ledger-adjustments instead.
// This endpoint is retained for backward compatibility; it will be removed in a future release.
//
// @Summary Post payment
// @Description Post a payment entry to a renter account's ledger
// @Tags Accounts
// @Accept json
// @Produce json
// @Param id path string true "Account ID"
// @Param entry body PostEntryDTO true "Entry data"
// @Success 201 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /accounts/renters/{id}/ledger/payments [post]
func (h *AccountHandler) PostPayment(c *gin.Context) {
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

	serviceReq := services.PostPaymentToRenterRequest{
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

	entry, err := h.ledgerService.PostPaymentToRenter(c.Request.Context(), serviceReq, tenantID, userID)
	if err != nil {
		if sharedDomain.IsNotFoundError(err) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Renter account not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to post payment", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Payment posted successfully", entry)
}

// GetAccountLedger retrieves ledger entries for an account
// @Summary Get account ledger
// @Description Get paginated ledger entries for a renter account
// @Tags Accounts
// @Produce json
// @Param id path string true "Account ID"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Param from_date query string false "From date (YYYY-MM-DD)"
// @Param to_date query string false "To date (YYYY-MM-DD)"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /accounts/renters/{id}/ledger [get]
func (h *AccountHandler) GetAccountLedger(c *gin.Context) {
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

	fromDateStr := c.Query("from_date")
	toDateStr := c.Query("to_date")

	var entries []*domain.LedgerEntry
	var total int64

	if fromDateStr != "" || toDateStr != "" {
		from := time.Time{}
		to := time.Now().UTC()

		if fromDateStr != "" {
			parsed, parseErr := time.Parse("2006-01-02", fromDateStr)
			if parseErr != nil {
				presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid from_date format. Use YYYY-MM-DD", parseErr)
				return
			}
			from = parsed
		}
		if toDateStr != "" {
			parsed, parseErr := time.Parse("2006-01-02", toDateStr)
			if parseErr != nil {
				presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid to_date format. Use YYYY-MM-DD", parseErr)
				return
			}
			to = parsed.Add(24*time.Hour - time.Nanosecond) // End of day
		}

		entries, total, err = h.ledgerService.GetAccountLedgerByDateRange(
			c.Request.Context(), accountID, tenantID, from, to, pageSize, offset,
		)
	} else {
		entries, total, err = h.ledgerService.GetAccountLedger(
			c.Request.Context(), accountID, tenantID, pageSize, offset,
		)
	}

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

// GetAccountLedgerFiltered retrieves ledger entries for an account with optional multi-dimensional filters
// @Summary Get filtered account ledger (P7)
// @Description Get paginated ledger entries for a renter or owner account with optional filters.
// All filter parameters are optional; missing parameters produce an unfiltered query.
// @Tags Accounts
// @Produce json
// @Param id path string true "Account ID (UUID)"
// @Param page query int false "Page number (1-based)" default(1)
// @Param page_size query int false "Items per page (max 100)" default(20)
// @Param date_from query string false "Filter occurred_at >= this date. RFC3339 or YYYY-MM-DD."
// @Param date_to query string false "Filter occurred_at <= this date. RFC3339 or YYYY-MM-DD. Must be >= date_from when both are provided."
// @Param property_id query string false "Filter by property UUID"
// @Param entry_type query string false "Filter by entry category. Allowed: rent_payment | commission | payout | opening_balance | adjustment"
// @Param source query string false "Filter by source. Allowed: import | manual | system"
// @Param counterparty query string false "Filter by counterparty account type (e.g. owner, renter, agency)"
// @Success 200 {object} presentation.SuccessResponse{data=object{entries=[]domain.LedgerEntry,total_count=int,page=int,page_size=int,total_pages=int}}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /accounts/{id}/ledger/filtered [get]
func (h *AccountHandler) GetAccountLedgerFiltered(c *gin.Context) {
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

	// Build filter struct from query params — each field is optional.
	var filters domain.LedgerEntryFilters

	// date_from: accepts RFC3339 or YYYY-MM-DD
	if dateFromStr := c.Query("date_from"); dateFromStr != "" {
		parsed, parseErr := parseOccurredAt(dateFromStr)
		if parseErr != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest,
				"Invalid date_from format. Use RFC3339 or YYYY-MM-DD", parseErr)
			return
		}
		filters.DateFrom = &parsed
	}

	// date_to: accepts RFC3339 or YYYY-MM-DD; end-of-day adjustment for date-only strings
	if dateToStr := c.Query("date_to"); dateToStr != "" {
		parsed, parseErr := parseOccurredAt(dateToStr)
		if parseErr != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest,
				"Invalid date_to format. Use RFC3339 or YYYY-MM-DD", parseErr)
			return
		}
		// When the caller passes a plain date (no time component), treat it as end-of-day
		// so that entries on that day are included.
		if len(dateToStr) == len("2006-01-02") {
			parsed = parsed.Add(24*time.Hour - time.Nanosecond)
		}
		filters.DateTo = &parsed
	}

	// Validate date ordering when both are provided
	if filters.DateFrom != nil && filters.DateTo != nil && filters.DateFrom.After(*filters.DateTo) {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"date_from must be on or before date_to", nil)
		return
	}

	// property_id: must be a valid UUID
	if propertyIDStr := c.Query("property_id"); propertyIDStr != "" {
		pid, parseErr := sharedDomain.ParseID(propertyIDStr)
		if parseErr != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest,
				"Invalid property_id — must be a valid UUID", parseErr)
			return
		}
		filters.PropertyID = &pid
	}

	// entry_type (legacy handler): validated against the old category allow-list
	if entryType := c.Query("entry_type"); entryType != "" {
		if _, ok := legacyCategoryValues[entryType]; !ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"INVALID_ENTRY_TYPE",
				"Invalid entry_type. Allowed values: rent_payment, commission, payout, opening_balance, adjustment",
				nil)
			return
		}
		// Map to Category field (entry_type held category-meaning in P7)
		filters.Category = entryType
	}

	// source: validated against allow-list
	if source := c.Query("source"); source != "" {
		if _, ok := validSources[source]; !ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"INVALID_SOURCE",
				"Invalid source. Allowed values: import, manual, system",
				nil)
			return
		}
		filters.Source = source
	}

	// counterparty: free-form account type string (owner, renter, agency, vendor)
	if counterparty := c.Query("counterparty"); counterparty != "" {
		filters.Counterparty = counterparty
	}

	entries, total, err := h.ledgerService.ListEntries(c.Request.Context(), accountID, tenantID, filters, pageSize, offset)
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

// GetRenterLedgerFiltered retrieves filtered, paginated ledger entries for a renter account (P10).
//
// @Summary Get filtered renter account ledger
// @Description Get paginated ledger entries for a renter account with optional multi-dimensional filters (P10 unified contract).
// @Tags Accounts
// @Produce json
// @Param id path string true "Renter Account ID (UUID)"
// @Param page query int false "Page number (1-based, default 1)"
// @Param page_size query int false "Items per page (max 100, default 20)"
// @Param date_from query string false "Filter occurred_at >= date. RFC3339 or YYYY-MM-DD."
// @Param date_to query string false "Filter occurred_at <= date. RFC3339 or YYYY-MM-DD."
// @Param property_id query string false "Filter by property UUID"
// @Param property_code query string false "Case-insensitive partial match on property code (P-XXXXX)"
// @Param renter_code query string false "Case-insensitive partial match on renter code (R-XXXXX)"
// @Param status query string false "Filter by renter account status. Allowed: current|in_arrears|settling|awaiting_payment|awaiting_refund|in_collections|settled|written_off"
// @Param category query string false "Filter by movement category (e.g. rent_collection, vendor_payment)"
// @Param entry_type query string false "Filter by entry type: charge|payment|credit|debit|refund|write_off. Passing a legacy category value triggers deprecation headers."
// @Param source_type query string false "Filter by source type: import_job|expense|rent_payment|manual|system"
// @Param source_id query string false "Filter by source UUID"
// @Param counterparty_account_id query string false "Filter by counterparty account UUID"
// @Param counterparty_owner_id query string false "P4: Filter by owner UUID — resolves to the owner's account_id on the counterparty side. Used by 'View owner side' cross-link."
// @Param q query string false "Free-text search against description, notes, metadata (max 200 chars)"
// @Param amount_min query int false "Minimum amount in minor units (inclusive)"
// @Param amount_max query int false "Maximum amount in minor units (inclusive)"
// @Success 200 {object} presentation.SuccessResponse{data=object{entries=[]domain.LedgerEntry,total_count=int,page=int,page_size=int,total_pages=int}}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /accounts/renter/{id}/ledger [get]
func (h *AccountHandler) GetRenterLedgerFiltered(c *gin.Context) {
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

	filters, _, filterErr := parseLedgerFiltersP10(c, "renter")
	if filterErr != nil {
		return
	}

	entries, total, err := h.ledgerService.ListEntries(c.Request.Context(), accountID, tenantID, filters, pageSize, offset)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get renter ledger entries", err)
		return
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))
	resp := gin.H{
		"entries":     entries,
		"total_count": total,
		"page":        page,
		"page_size":   pageSize,
		"total_pages": totalPages,
	}

	// Surface the renter's standing credit (overpayments + opening-balance seeds)
	// so it isn't invisible in the ledger: the renter-account legs only show the
	// amount APPLIED to invoices, and an overpayment's excess lands in renter_credit
	// (a separate bucket). Best-effort — a credit-read failure must not fail the
	// ledger. Resolve the account's renter id (= credit client id), then attach the
	// balance + movements. Included on every page; the client renders them in a
	// dedicated credit panel, not interleaved with the paginated AR entries.
	if h.creditReader != nil {
		if acct, aerr := h.renterAccountService.GetRenterAccount(c.Request.Context(), accountID, tenantID); aerr == nil && acct != nil && acct.Account != nil {
			clientID := acct.Account.RenterID
			if bal, berr := h.creditReader.BalanceByClient(c.Request.Context(), tenantID, clientID); berr == nil {
				resp["credit_balance"] = bal
			}
			if creditEntries, cerr := h.creditReader.ListByClient(c.Request.Context(), tenantID, clientID); cerr == nil {
				resp["credit_entries"] = mapCreditEntries(creditEntries)
			}
		}
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Ledger entries retrieved", resp)
}

// renterCreditEntryDTO is the snake_case shape returned for a renter credit
// movement on the Account Ledger.
type renterCreditEntryDTO struct {
	ID              string             `json:"id"`
	Amount          sharedDomain.Money `json:"amount"`
	Reason          string             `json:"reason,omitempty"`
	SourcePaymentID string             `json:"source_payment_id,omitempty"`
	CreatedAt       string             `json:"created_at"`
}

func mapCreditEntries(entries []domain.RenterCreditEntry) []renterCreditEntryDTO {
	out := make([]renterCreditEntryDTO, 0, len(entries))
	for _, e := range entries {
		dto := renterCreditEntryDTO{
			ID:        e.GetID().String(),
			Amount:    e.Amount,
			Reason:    e.Reason,
			CreatedAt: e.CreatedAt.UTC().Format(time.RFC3339),
		}
		if e.SourcePaymentID != nil && !e.SourcePaymentID.IsEmpty() {
			dto.SourcePaymentID = e.SourcePaymentID.String()
		}
		out = append(out, dto)
	}
	return out
}
