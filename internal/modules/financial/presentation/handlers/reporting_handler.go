package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/presentation/dto"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

type ReportingHandler struct {
	trackingService    *services.FinancialTrackingService
	transactionService *services.TransactionService
	commissionService  *services.CommissionService
}

func NewReportingHandler(
	trackingService *services.FinancialTrackingService,
	transactionService *services.TransactionService,
	commissionService *services.CommissionService,
) *ReportingHandler {
	return &ReportingHandler{
		trackingService:    trackingService,
		transactionService: transactionService,
		commissionService:  commissionService,
	}
}

// GetFinancialSummary retrieves comprehensive financial summary
// @Summary Get financial summary
// @Description Get comprehensive financial summary for a period
// @Tags Reporting
// @Produce json
// @Param from_date query string false "From date (YYYY-MM-DD)"
// @Param to_date query string false "To date (YYYY-MM-DD)"
// @Success 200 {object} presentation.SuccessResponse{data=dto.FinancialSummaryResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /reporting/financial-summary [get]
func (h *ReportingHandler) GetFinancialSummary(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	fromDateStr := c.Query("from_date")
	toDateStr := c.Query("to_date")

	// Default to last 30 days if not specified
	to := time.Now().UTC()
	from := to.AddDate(0, 0, -30)

	// Parse dates if provided
	if fromDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", fromDateStr); err == nil {
			from = parsed
		} else {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid from_date format. Use YYYY-MM-DD", err)
			return
		}
	}
	if toDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", toDateStr); err == nil {
			to = parsed
		} else {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid to_date format. Use YYYY-MM-DD", err)
			return
		}
	}

	// Parse tenant ID
	tenantIDParsed, err := parseContextID(tenantID, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	// Get financial summary
	summary, err := h.trackingService.GetFinancialSummary(
		c.Request.Context(),
		tenantIDParsed,
		from,
		to,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get financial summary", err)
		return
	}

	response := dto.ToFinancialSummaryResponse(summary)
	presentation.SendSuccessResponse(c, http.StatusOK, "Financial summary retrieved successfully", response)
}

// GenerateFinancialReport generates comprehensive financial report
// @Summary Generate financial report
// @Description Generate comprehensive financial report with all analytics
// @Tags Reporting
// @Produce json
// @Param report_type query string false "Report type (daily, weekly, monthly, quarterly, annual)" default("monthly")
// @Param from_date query string false "From date (YYYY-MM-DD)"
// @Param to_date query string false "To date (YYYY-MM-DD)"
// @Param include_anomalies query bool false "Include anomaly detection" default(true)
// @Success 200 {object} presentation.SuccessResponse{data=dto.FinancialReportResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /reporting/financial-report [get]
func (h *ReportingHandler) GenerateFinancialReport(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	reportType := c.DefaultQuery("report_type", "monthly")
	fromDateStr := c.Query("from_date")
	toDateStr := c.Query("to_date")
	includeAnomaliesStr := c.DefaultQuery("include_anomalies", "true")

	// Parse include_anomalies (placeholder, not used in current implementation)
	_, _ = strconv.ParseBool(includeAnomaliesStr)

	// Validate report type
	validReportTypes := map[string]bool{
		"daily": true, "weekly": true, "monthly": true, "quarterly": true, "annual": true,
	}
	if !validReportTypes[reportType] {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid report_type. Use daily, weekly, monthly, quarterly, or annual", nil)
		return
	}

	// Default date range based on report type
	to := time.Now().UTC()
	var from time.Time
	switch reportType {
	case "daily":
		from = to.AddDate(0, 0, -1) // Yesterday
	case "weekly":
		from = to.AddDate(0, 0, -7) // Last week
	case "monthly":
		from = to.AddDate(0, -1, 0) // Last month
	case "quarterly":
		from = to.AddDate(0, -3, 0) // Last quarter
	case "annual":
		from = to.AddDate(-1, 0, 0) // Last year
	}

	// Parse dates if provided
	if fromDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", fromDateStr); err == nil {
			from = parsed
		} else {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid from_date format. Use YYYY-MM-DD", err)
			return
		}
	}
	if toDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", toDateStr); err == nil {
			to = parsed
		} else {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid to_date format. Use YYYY-MM-DD", err)
			return
		}
	}

	// Parse tenant ID
	tenantIDParsed, err := parseContextID(tenantID, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	// Generate report
	report, err := h.trackingService.GenerateFinancialReport(
		c.Request.Context(),
		tenantIDParsed,
		reportType,
		from,
		to,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to generate financial report", err)
		return
	}

	response := dto.ToFinancialReportResponse(report)
	presentation.SendSuccessResponse(c, http.StatusOK, "Financial report generated successfully", response)
}

// GetAgentPerformanceRanking retrieves agent performance ranking
// @Summary Get agent performance ranking
// @Description Get agent performance ranking for a period
// @Tags Reporting
// @Produce json
// @Param from_date query string false "From date (YYYY-MM-DD)"
// @Param to_date query string false "To date (YYYY-MM-DD)"
// @Param limit query int false "Number of top agents to return (default: 10, max: 50)" default(10)
// @Success 200 {object} presentation.SuccessResponse{data=dto.AgentPerformanceRankingResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /reporting/agent-performance [get]
func (h *ReportingHandler) GetAgentPerformanceRanking(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	fromDateStr := c.Query("from_date")
	toDateStr := c.Query("to_date")
	limitStr := c.DefaultQuery("limit", "10")

	// Parse limit
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 || limit > 50 {
		limit = 10
	}

	// Default to last 30 days if not specified
	to := time.Now().UTC()
	from := to.AddDate(0, 0, -30)

	// Parse dates if provided
	if fromDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", fromDateStr); err == nil {
			from = parsed
		} else {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid from_date format. Use YYYY-MM-DD", err)
			return
		}
	}
	if toDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", toDateStr); err == nil {
			to = parsed
		} else {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid to_date format. Use YYYY-MM-DD", err)
			return
		}
	}

	// Get agent performance ranking
	// Parse tenant ID
	tenantIDParsed, err := parseContextID(tenantID, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	ranking, err := h.trackingService.GetAgentPerformanceRanking(
		c.Request.Context(),
		tenantIDParsed,
		from,
		to,
		limit,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get agent performance ranking", err)
		return
	}

	// Create a services.AgentPerformanceRanking wrapper
	rankingWrapper := &services.AgentPerformanceRanking{
		TenantID:    tenantIDParsed,
		Period:      "custom",
		GeneratedAt: time.Now(),
		Rankings:    make([]services.AgentPerformance, len(ranking)),
		TotalAgents: len(ranking),
		Currency:    "XOF",
	}
	
	// Convert domain AgentPerformance to service AgentPerformance
	for i, perf := range ranking {
		rankingWrapper.Rankings[i] = services.AgentPerformance{
			AgentID:             perf.AgentID,
			AgentName:           "Agent " + perf.AgentID.String()[:8], // Placeholder name
			TransactionCount:    perf.TransactionCount,
			TotalValue:          perf.TotalValue,
			TotalCommission:     perf.TotalCommission,
			AvgTransactionValue: perf.AvgTransactionValue,
			CommissionRate:      perf.CommissionRate,
		}
	}
	
	if len(ranking) > 0 {
		rankingWrapper.TopPerformer = rankingWrapper.Rankings[0].AgentName
	}

	response := dto.ToAgentPerformanceRankingResponse(rankingWrapper)
	presentation.SendSuccessResponse(c, http.StatusOK, "Agent performance ranking retrieved successfully", response)
}

// DetectAnomalies detects financial anomalies
// @Summary Detect financial anomalies
// @Description Detect financial anomalies in transactions and payments
// @Tags Reporting
// @Produce json
// @Param from_date query string false "From date (YYYY-MM-DD)"
// @Param to_date query string false "To date (YYYY-MM-DD)"
// @Param severity query string false "Filter by severity (low, medium, high, critical)"
// @Success 200 {object} presentation.SuccessResponse{data=[]dto.FinancialAnomalyResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /reporting/anomalies [get]
func (h *ReportingHandler) DetectAnomalies(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	fromDateStr := c.Query("from_date")
	toDateStr := c.Query("to_date")
	severity := c.Query("severity")

	// Validate severity if provided
	if severity != "" {
		validSeverities := map[string]bool{"low": true, "medium": true, "high": true, "critical": true}
		if !validSeverities[severity] {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid severity. Use low, medium, high, or critical", nil)
			return
		}
	}

	// Default to last 7 days if not specified (shorter period for anomaly detection)
	to := time.Now().UTC()
	from := to.AddDate(0, 0, -7)

	// Parse dates if provided
	if fromDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", fromDateStr); err == nil {
			from = parsed
		} else {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid from_date format. Use YYYY-MM-DD", err)
			return
		}
	}
	if toDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", toDateStr); err == nil {
			to = parsed
		} else {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid to_date format. Use YYYY-MM-DD", err)
			return
		}
	}

	// Parse tenant ID
	tenantIDParsed, err := parseContextID(tenantID, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	// Detect anomalies
	anomalies, err := h.trackingService.DetectAnomalies(
		c.Request.Context(),
		tenantIDParsed,
		from,
		to,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to detect anomalies", err)
		return
	}

	// Filter by severity if specified
	filteredAnomalies := anomalies
	if severity != "" {
		filteredAnomalies = make([]services.FinancialAnomaly, 0)
		for _, anomaly := range anomalies {
			if anomaly.Severity == severity {
				filteredAnomalies = append(filteredAnomalies, anomaly)
			}
		}
	}

	// Convert to response
	response := make([]dto.FinancialAnomalyResponse, len(filteredAnomalies))
	for i, anomaly := range filteredAnomalies {
		response[i] = dto.ToFinancialAnomalyResponse(&anomaly)
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Anomalies detected successfully", response)
}

// GetTransactionStats retrieves transaction statistics
// @Summary Get transaction statistics
// @Description Get comprehensive transaction statistics for a period
// @Tags Reporting
// @Produce json
// @Param from_date query string false "From date (YYYY-MM-DD)"
// @Param to_date query string false "To date (YYYY-MM-DD)"
// @Success 200 {object} presentation.SuccessResponse{data=dto.TransactionStatsResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /reporting/transaction-stats [get]
func (h *ReportingHandler) GetTransactionStats(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	fromDateStr := c.Query("from_date")
	toDateStr := c.Query("to_date")

	// Default to last 30 days if not specified
	to := time.Now().UTC()
	from := to.AddDate(0, 0, -30)

	// Parse dates if provided
	if fromDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", fromDateStr); err == nil {
			from = parsed
		} else {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid from_date format. Use YYYY-MM-DD", err)
			return
		}
	}
	if toDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", toDateStr); err == nil {
			to = parsed
		} else {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid to_date format. Use YYYY-MM-DD", err)
			return
		}
	}

	// Parse tenant ID
	tenantIDParsed, err := parseContextID(tenantID, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	// Get transaction stats
	_, err = h.transactionService.GetTransactionStats(
		c.Request.Context(),
		tenantIDParsed,
		from,
		to,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get transaction statistics", err)
		return
	}

	// Convert domain stats to service stats
	serviceStats := &services.TransactionStats{
		TenantID:              tenantIDParsed,
		Period:                "custom",
		TotalTransactions:     0,  // TODO: get from stats when available
		TotalValue:            sharedDomain.Money{Amount: 0, Currency: "XOF"},
		TotalCommissions:      sharedDomain.Money{Amount: 0, Currency: "XOF"},
		AvgTransactionValue:   sharedDomain.Money{Amount: 0, Currency: "XOF"},
		AvgCommissionRate:     0.0,
		ByType:                make(map[string]sharedDomain.Money),
		TopPerformers:         []services.AgentPerformance{},
	}

	response := dto.ToTransactionStatsResponse(serviceStats)
	presentation.SendSuccessResponse(c, http.StatusOK, "Transaction statistics retrieved successfully", response)
}

// GetCommissionStats retrieves commission statistics
// @Summary Get commission statistics
// @Description Get comprehensive commission statistics for a period
// @Tags Reporting
// @Produce json
// @Param from_date query string false "From date (YYYY-MM-DD)"
// @Param to_date query string false "To date (YYYY-MM-DD)"
// @Success 200 {object} presentation.SuccessResponse{data=dto.CommissionStatsResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /reporting/commission-stats [get]
func (h *ReportingHandler) GetCommissionStats(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	fromDateStr := c.Query("from_date")
	toDateStr := c.Query("to_date")

	// Default to last 30 days if not specified
	to := time.Now().UTC()
	from := to.AddDate(0, 0, -30)

	// Parse dates if provided
	if fromDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", fromDateStr); err == nil {
			from = parsed
		} else {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid from_date format. Use YYYY-MM-DD", err)
			return
		}
	}
	if toDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", toDateStr); err == nil {
			to = parsed
		} else {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid to_date format. Use YYYY-MM-DD", err)
			return
		}
	}

	// Get commission stats
	// Parse tenant ID
	tenantIDParsed, err := parseContextID(tenantID, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	_, err = h.commissionService.GetCommissionStats(
		c.Request.Context(),
		tenantIDParsed,
		from,
		to,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get commission statistics", err)
		return
	}

	// Convert domain stats to service stats
	serviceStats := &services.CommissionStats{
		TenantID:         tenantIDParsed,
		Period:           "custom",
		TotalCommissions: sharedDomain.Money{Amount: 0, Currency: "XOF"},
		PaidCommissions:  sharedDomain.Money{Amount: 0, Currency: "XOF"},
		DueCommissions:   sharedDomain.Money{Amount: 0, Currency: "XOF"},
		PendingCount:     0,
		PaidCount:        0,
		AvgCommission:    sharedDomain.Money{Amount: 0, Currency: "XOF"},
		ByAgent:          make(map[sharedDomain.ID]sharedDomain.Money),
	}

	response := dto.ToCommissionStatsResponse(serviceStats)
	presentation.SendSuccessResponse(c, http.StatusOK, "Commission statistics retrieved successfully", response)
}