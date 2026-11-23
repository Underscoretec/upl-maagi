package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// GetAgencyAccount retrieves the agency account for the current tenant.
func (h *AccountHandler) GetAgencyAccount(c *gin.Context) {
	userID, tenantID, err := h.extractContext(c)
	if err != nil {
		return
	}

	resp, err := h.agencyAccountService.GetOrCreateAccount(c.Request.Context(), tenantID, userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get agency account", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Agency account retrieved", resp)
}

// GetAgencyLedgerEntries retrieves paginated ledger entries for the agency account.
func (h *AccountHandler) GetAgencyLedgerEntries(c *gin.Context) {
	_, tenantID, err := h.extractContext(c)
	if err != nil {
		return
	}

	page, pageSize := h.parsePagination(c)
	offset := (page - 1) * pageSize

	entries, total, err := h.agencyAccountService.GetLedgerEntries(c.Request.Context(), tenantID, pageSize, offset)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get agency ledger entries", err)
		return
	}

	// total_pages = ceil(total / pageSize); frontend reads this to render the
	// pagination control. Without it pagination stays hidden even when there
	// are thousands of entries.
	totalPages := 0
	if pageSize > 0 {
		totalPages = int((total + int64(pageSize) - 1) / int64(pageSize))
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Agency ledger entries retrieved", gin.H{
		"entries":     entries,
		"total":       total,
		"page":        page,
		"limit":       pageSize,
		"total_pages": totalPages,
	})
}

// GetAgencyStats retrieves summary statistics for the agency account.
func (h *AccountHandler) GetAgencyStats(c *gin.Context) {
	_, tenantID, err := h.extractContext(c)
	if err != nil {
		return
	}

	stats, err := h.agencyAccountService.GetStats(c.Request.Context(), tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get agency stats", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Agency stats retrieved", stats)
}

// PostAgencyIncome posts an income entry to the agency account.
//
// DEPRECATED (Phase 2b): Direct ledger writes bypass the LedgerAdjustment approval pipeline.
// For manual corrective income entries use POST /api/v1/ledger-adjustments instead.
// This endpoint is retained for backward compatibility; it will be removed in a future release.
func (h *AccountHandler) PostAgencyIncome(c *gin.Context) {
	userID, tenantID, err := h.extractContext(c)
	if err != nil {
		return
	}

	var dto PostAgencyIncomeDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if err := h.validator.Struct(dto); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
		return
	}

	currency := dto.Currency
	if currency == "" {
		currency = "XOF"
	}

	occurredAt := time.Now().UTC()
	if dto.OccurredAt != "" {
		parsed, parseErr := time.Parse("2006-01-02", dto.OccurredAt)
		if parseErr == nil {
			occurredAt = parsed
		}
	}

	req := services.PostIncomeRequest{
		Amount:      sharedDomain.NewMoneyFromMinorUnits(dto.Amount, currency),
		Category:    dto.Category,
		Description: dto.Description,
		OccurredAt:  occurredAt,
		Notes:       dto.Notes,
	}

	if dto.PropertyID != "" {
		propID, parseErr := sharedDomain.ParseID(dto.PropertyID)
		if parseErr != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", parseErr)
			return
		}
		req.PropertyID = &propID
	}

	entry, err := h.agencyAccountService.PostIncome(c.Request.Context(), req, tenantID, userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to post agency income", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Agency income posted", entry)
}

// PostAgencyExpense posts an expense entry to the agency account.
//
// DEPRECATED (Phase 2b): Direct ledger writes bypass the LedgerAdjustment approval pipeline.
// For manual corrective expense entries use POST /api/v1/ledger-adjustments instead.
// This endpoint is retained for backward compatibility; it will be removed in a future release.
func (h *AccountHandler) PostAgencyExpense(c *gin.Context) {
	userID, tenantID, err := h.extractContext(c)
	if err != nil {
		return
	}

	var dto PostAgencyExpenseDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if err := h.validator.Struct(dto); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
		return
	}

	currency := dto.Currency
	if currency == "" {
		currency = "XOF"
	}

	occurredAt := time.Now().UTC()
	if dto.OccurredAt != "" {
		parsed, parseErr := time.Parse("2006-01-02", dto.OccurredAt)
		if parseErr == nil {
			occurredAt = parsed
		}
	}

	req := services.PostExpenseRequest{
		Amount:      sharedDomain.NewMoneyFromMinorUnits(dto.Amount, currency),
		Category:    dto.Category,
		Description: dto.Description,
		OccurredAt:  occurredAt,
		Notes:       dto.Notes,
	}

	if dto.PropertyID != "" {
		propID, parseErr := sharedDomain.ParseID(dto.PropertyID)
		if parseErr != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", parseErr)
			return
		}
		req.PropertyID = &propID
	}

	entry, err := h.agencyAccountService.PostExpense(c.Request.Context(), req, tenantID, userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to post agency expense", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Agency expense posted", entry)
}

// GetAgencyLedgerFiltered retrieves filtered, paginated ledger entries for the agency account (P10).
//
// @Summary Get filtered agency ledger
// @Description Get paginated agency ledger entries with optional multi-dimensional filters (P10 unified contract).
// Note: status and renter_code filters are not applicable to the agency ledger.
// @Tags Accounts
// @Produce json
// @Param page query int false "Page number (1-based, default 1)"
// @Param page_size query int false "Items per page (max 100, default 20)"
// @Param date_from query string false "Filter occurred_at >= date. RFC3339 or YYYY-MM-DD."
// @Param date_to query string false "Filter occurred_at <= date. RFC3339 or YYYY-MM-DD."
// @Param property_id query string false "Filter by property UUID"
// @Param property_code query string false "Case-insensitive partial match on property code"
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
// @Router /accounts/agency/ledger [get]
func (h *AccountHandler) GetAgencyLedgerFiltered(c *gin.Context) {
	_, tenantID, err := h.extractContext(c)
	if err != nil {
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

	filters, _, filterErr := parseLedgerFiltersP10(c, "agency")
	if filterErr != nil {
		return
	}

	entries, total, err := h.agencyAccountService.GetLedgerEntriesFiltered(
		c.Request.Context(), tenantID, filters, pageSize, offset,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get agency ledger entries", err)
		return
	}

	totalPages := 0
	if pageSize > 0 {
		totalPages = int((total + int64(pageSize) - 1) / int64(pageSize))
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Agency ledger entries retrieved", gin.H{
		"entries":     entries,
		"total_count": total,
		"page":        page,
		"page_size":   pageSize,
		"total_pages": totalPages,
	})
}

// GetAgencyPeriodSummary returns commission_earned, operating_outflow, and net_position
// for the agency account over a given period (default: month-to-date).
//
// Query parameters (all optional):
//   - date_from (YYYY-MM-DD or RFC3339): start of the period (inclusive)
//   - date_to   (YYYY-MM-DD or RFC3339): end   of the period (inclusive, expanded to end-of-day)
//
// Period defaults: if either param is missing, the period defaults to the first
// day of the current calendar month through today (month-to-date).
//
// @Summary      Get agency period summary
// @Description  Returns commission earned, operating outflow, and net position for the agency account over the given period. Defaults to month-to-date when no dates are supplied.
// @Tags         Accounts
// @Produce      json
// @Param        date_from query string false "Period start (YYYY-MM-DD)"
// @Param        date_to   query string false "Period end   (YYYY-MM-DD)"
// @Success      200 {object} presentation.SuccessResponse{data=services.AgencyPeriodSummaryResponse}
// @Failure      400 {object} presentation.APIErrorResponse
// @Failure      401 {object} presentation.APIErrorResponse
// @Failure      500 {object} presentation.APIErrorResponse
// @Security     BearerAuth
// @Router       /accounts/agency/period-summary [get]
func (h *AccountHandler) GetAgencyPeriodSummary(c *gin.Context) {
	// 1. Extract tenant context.
	tenantIDVal, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "Tenant ID not found in context", nil)
		return
	}
	tenantID, ok := tenantIDVal.(sharedDomain.ID)
	if !ok {
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "internal_error", "Invalid tenant ID type", nil)
		return
	}

	// 2. Guard: service must be wired.
	if h.agencyPeriodSummaryService == nil {
		presentation.SendErrorResponseWithCode(c, http.StatusServiceUnavailable, "service_unavailable", "Agency period summary service not available", nil)
		return
	}

	// 3. Parse date_from / date_to.
	now := time.Now().UTC()
	var dateFrom, dateTo time.Time

	dateFromStr := c.Query("date_from")
	dateToStr := c.Query("date_to")

	if dateFromStr != "" {
		t, err := parseOccurredAt(dateFromStr)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_date_range", "date_from must be YYYY-MM-DD or RFC3339", nil)
			return
		}
		dateFrom = t
	}

	if dateToStr != "" {
		t, err := parseOccurredAt(dateToStr)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_date_range", "date_to must be YYYY-MM-DD or RFC3339", nil)
			return
		}
		// Expand date-only date_to to end-of-day.
		dateTo = time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 0, time.UTC)
	}

	// 4. Apply defaults (month-to-date) when params are missing.
	if dateFrom.IsZero() || dateTo.IsZero() {
		firstOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
		dateFrom = firstOfMonth
		dateTo = time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, time.UTC)
	}

	// 5. Validate ordering.
	if dateFrom.After(dateTo) {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_date_range", "date_from must not be after date_to", nil)
		return
	}

	// 6. Call service.
	req := services.AgencyPeriodSummaryRequest{
		DateFrom: dateFrom,
		DateTo:   dateTo,
	}

	result, err := h.agencyPeriodSummaryService.GetAgencyPeriodSummary(c.Request.Context(), tenantID, req)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "summary_query_failed", "Failed to compute agency period summary", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Agency period summary retrieved", result)
}
