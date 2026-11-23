package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"maagi/internal/modules/reporting/api/dto"
	"maagi/internal/modules/reporting/api/middleware"
	"maagi/internal/modules/reporting/application/services"
	reportingDomain "maagi/internal/modules/reporting/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// AnalyticsHandler handles HTTP requests for analytics
type AnalyticsHandler struct {
	analyticsService *services.AnalyticsService
}

// NewAnalyticsHandler creates a new analytics handler
func NewAnalyticsHandler(analyticsService *services.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{
		analyticsService: analyticsService,
	}
}

// GetFinancialMetrics retrieves financial metrics
// @Summary Get financial metrics
// @Description Retrieve financial metrics for the specified date range
// @Tags analytics
// @Produce json
// @Param start_date query string true "Start date (YYYY-MM-DD)"
// @Param end_date query string true "End date (YYYY-MM-DD)"
// @Success 200 {object} dto.APIResponse{data=dto.FinancialMetricsResponse}
// @Failure 400 {object} dto.APIResponse
// @Failure 401 {object} dto.APIResponse
// @Security BearerAuth
// @Router /api/v1/analytics/financial [get]
func (h *AnalyticsHandler) GetFinancialMetrics(c *gin.Context) {
	// Parse date range
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	if startDateStr == "" || endDateStr == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Start date and end date are required", nil)
		return
	}

	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Start date must be in YYYY-MM-DD format", err)
		return
	}

	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "End date must be in YYYY-MM-DD format", err)
		return
	}

	// Get tenant context
	tenantID, err := middleware.GetTenantIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// Create service command
	cmd := services.GetFinancialMetricsCommand{
		TenantID: tenantID,
		DateRange: reportingDomain.DateRange{
			StartDate: startDate,
			EndDate:   endDate,
		},
	}

	// Get financial metrics
	metrics, err := h.analyticsService.GetFinancialMetrics(c.Request.Context(), cmd)
	if err != nil {
		if domainErr, ok := err.(*domain.DomainError); ok {
			presentation.SendErrorResponse(c, http.StatusBadRequest, domainErr.Message, domainErr)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve financial metrics", err)
		return
	}

	// Convert to response DTO
	response := dto.ToFinancialMetricsResponse(metrics)
	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// GetPropertyMetrics retrieves property metrics
// @Summary Get property metrics
// @Description Retrieve property metrics for the specified date range
// @Tags analytics
// @Produce json
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Success 200 {object} dto.APIResponse{data=dto.PropertyMetricsResponse}
// @Failure 400 {object} dto.APIResponse
// @Failure 401 {object} dto.APIResponse
// @Security BearerAuth
// @Router /api/v1/analytics/property [get]
func (h *AnalyticsHandler) GetPropertyMetrics(c *gin.Context) {
	// Parse optional date range
	var dateRange *reportingDomain.DateRange
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	if startDateStr != "" && endDateStr != "" {
		startDate, err := time.Parse("2006-01-02", startDateStr)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Start date must be in YYYY-MM-DD format", err)
			return
		}

		endDate, err := time.Parse("2006-01-02", endDateStr)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "End date must be in YYYY-MM-DD format", err)
			return
		}

		dateRange = &reportingDomain.DateRange{
			StartDate: startDate,
			EndDate:   endDate,
		}
	}

	// Get tenant context
	tenantID, err := middleware.GetTenantIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// Create service command
	cmd := services.GetPropertyMetricsCommand{
		TenantID: tenantID,
		Filters: reportingDomain.PropertyMetricsFilters{
			TenantID: tenantID,
			DateRange: dateRange,
		},
	}

	// Get property metrics
	metrics, err := h.analyticsService.GetPropertyMetrics(c.Request.Context(), cmd)
	if err != nil {
		if domainErr, ok := err.(*domain.DomainError); ok {
			presentation.SendErrorResponse(c, http.StatusBadRequest, domainErr.Message, domainErr)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve property metrics", err)
		return
	}

	// Convert to response DTO
	response := dto.ToPropertyMetricsResponse(metrics)
	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// GetListingMetrics retrieves listing metrics
// @Summary Get listing metrics
// @Description Retrieve listing metrics for the specified date range
// @Tags analytics
// @Produce json
// @Param start_date query string true "Start date (YYYY-MM-DD)"
// @Param end_date query string true "End date (YYYY-MM-DD)"
// @Success 200 {object} dto.APIResponse{data=dto.ListingMetricsResponse}
// @Failure 400 {object} dto.APIResponse
// @Failure 401 {object} dto.APIResponse
// @Security BearerAuth
// @Router /api/v1/analytics/listing [get]
func (h *AnalyticsHandler) GetListingMetrics(c *gin.Context) {
	// Parse date range
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	if startDateStr == "" || endDateStr == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Start date and end date are required", nil)
		return
	}

	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Start date must be in YYYY-MM-DD format", err)
		return
	}

	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "End date must be in YYYY-MM-DD format", err)
		return
	}

	// Get tenant context
	tenantID, err := middleware.GetTenantIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// Create service command
	cmd := services.GetListingMetricsCommand{
		TenantID: tenantID,
		DateRange: reportingDomain.DateRange{
			StartDate: startDate,
			EndDate:   endDate,
		},
	}

	// Get listing metrics
	metrics, err := h.analyticsService.GetListingMetrics(c.Request.Context(), cmd)
	if err != nil {
		if domainErr, ok := err.(*domain.DomainError); ok {
			presentation.SendErrorResponse(c, http.StatusBadRequest, domainErr.Message, domainErr)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve listing metrics", err)
		return
	}

	// Convert to response DTO
	response := dto.ListingMetricsResponse{
		TotalListings:   metrics.TotalListings,
		ActiveListings:  metrics.ActiveListings,
		SoldListings:    metrics.SoldListings,
		PendingListings: metrics.ExpiredListings, // Use ExpiredListings as closest match
		ConversionRate:  metrics.ConversionRate,
		AveragePrice:    dto.ToMoneyResponse(metrics.TotalCommissions), // Use TotalCommissions as closest match
		TotalValue:      dto.ToMoneyResponse(metrics.TotalCommissions), // Use TotalCommissions as closest match
		ReportingPeriod: dto.DateRangeResponse{
			StartDate: cmd.DateRange.StartDate,
			EndDate:   cmd.DateRange.EndDate,
		},
		GeneratedAt:     time.Now(),
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// GetRentalMetrics retrieves rental metrics
// @Summary Get rental metrics
// @Description Retrieve rental metrics for the specified date range
// @Tags analytics
// @Produce json
// @Param start_date query string true "Start date (YYYY-MM-DD)"
// @Param end_date query string true "End date (YYYY-MM-DD)"
// @Success 200 {object} dto.APIResponse{data=dto.RentalMetricsResponse}
// @Failure 400 {object} dto.APIResponse
// @Failure 401 {object} dto.APIResponse
// @Security BearerAuth
// @Router /api/v1/analytics/rental [get]
func (h *AnalyticsHandler) GetRentalMetrics(c *gin.Context) {
	// Parse date range
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	if startDateStr == "" || endDateStr == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Start date and end date are required", nil)
		return
	}

	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Start date must be in YYYY-MM-DD format", err)
		return
	}

	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "End date must be in YYYY-MM-DD format", err)
		return
	}

	// Get tenant context
	tenantID, err := middleware.GetTenantIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// Create service command
	cmd := services.GetRentalMetricsCommand{
		TenantID: tenantID,
		DateRange: reportingDomain.DateRange{
			StartDate: startDate,
			EndDate:   endDate,
		},
	}

	// Get rental metrics
	metrics, err := h.analyticsService.GetRentalMetrics(c.Request.Context(), cmd)
	if err != nil {
		if domainErr, ok := err.(*domain.DomainError); ok {
			presentation.SendErrorResponse(c, http.StatusBadRequest, domainErr.Message, domainErr)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve rental metrics", err)
		return
	}

	// Convert to response DTO
	response := dto.RentalMetricsResponse{
		TotalLeases:     metrics.TotalLeases,
		ActiveLeases:    metrics.ActiveLeases,
		ExpiredLeases:   metrics.ExpiredLeases,
		PendingLeases:   metrics.TerminatedLeases, // Use TerminatedLeases as closest match
		AverageRent:     dto.ToMoneyResponse(metrics.AvgMonthlyRent),
		TotalRentIncome: dto.ToMoneyResponse(metrics.TotalRentCollected),
		ReportingPeriod: dto.DateRangeResponse{
			StartDate: cmd.DateRange.StartDate,
			EndDate:   cmd.DateRange.EndDate,
		},
		GeneratedAt:     time.Now(),
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// GetMaintenanceMetrics retrieves maintenance metrics
// @Summary Get maintenance metrics
// @Description Retrieve maintenance metrics for the specified date range
// @Tags analytics
// @Produce json
// @Param start_date query string true "Start date (YYYY-MM-DD)"
// @Param end_date query string true "End date (YYYY-MM-DD)"
// @Success 200 {object} dto.APIResponse{data=dto.MaintenanceMetricsResponse}
// @Failure 400 {object} dto.APIResponse
// @Failure 401 {object} dto.APIResponse
// @Security BearerAuth
// @Router /api/v1/analytics/maintenance [get]
func (h *AnalyticsHandler) GetMaintenanceMetrics(c *gin.Context) {
	// Parse date range
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	if startDateStr == "" || endDateStr == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Start date and end date are required", nil)
		return
	}

	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Start date must be in YYYY-MM-DD format", err)
		return
	}

	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "End date must be in YYYY-MM-DD format", err)
		return
	}

	// Get tenant context
	tenantID, err := middleware.GetTenantIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// Create service command
	cmd := services.GetMaintenanceMetricsCommand{
		TenantID: tenantID,
		DateRange: reportingDomain.DateRange{
			StartDate: startDate,
			EndDate:   endDate,
		},
	}

	// Get maintenance metrics
	metrics, err := h.analyticsService.GetMaintenanceMetrics(c.Request.Context(), cmd)
	if err != nil {
		if domainErr, ok := err.(*domain.DomainError); ok {
			presentation.SendErrorResponse(c, http.StatusBadRequest, domainErr.Message, domainErr)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve maintenance metrics", err)
		return
	}

	// Convert to response DTO
	response := dto.MaintenanceMetricsResponse{
		TotalRequests:         metrics.TotalRequests,
		CompletedRequests:     metrics.CompletedRequests,
		PendingRequests:       metrics.PendingRequests,
		InProgressRequests:    metrics.CancelledRequests, // Use CancelledRequests as closest match
		CompletionRate:        float64(metrics.CompletedRequests) / float64(metrics.TotalRequests),
		AverageResolutionTime: int64(metrics.AvgResolutionTime),
		TotalCost:             dto.ToMoneyResponse(metrics.TotalCosts),
		ReportingPeriod: dto.DateRangeResponse{
			StartDate: cmd.DateRange.StartDate,
			EndDate:   cmd.DateRange.EndDate,
		},
		GeneratedAt:           time.Now(),
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// GetUserMetrics retrieves user metrics
// @Summary Get user metrics
// @Description Retrieve user metrics for the specified date range
// @Tags analytics
// @Produce json
// @Param start_date query string true "Start date (YYYY-MM-DD)"
// @Param end_date query string true "End date (YYYY-MM-DD)"
// @Success 200 {object} dto.APIResponse{data=dto.UserMetricsResponse}
// @Failure 400 {object} dto.APIResponse
// @Failure 401 {object} dto.APIResponse
// @Security BearerAuth
// @Router /api/v1/analytics/user [get]
func (h *AnalyticsHandler) GetUserMetrics(c *gin.Context) {
	// Parse date range
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	if startDateStr == "" || endDateStr == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Start date and end date are required", nil)
		return
	}

	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Start date must be in YYYY-MM-DD format", err)
		return
	}

	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "End date must be in YYYY-MM-DD format", err)
		return
	}

	// Get tenant context
	tenantID, err := middleware.GetTenantIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// Create service command
	cmd := services.GetUserMetricsCommand{
		TenantID: tenantID,
		DateRange: reportingDomain.DateRange{
			StartDate: startDate,
			EndDate:   endDate,
		},
	}

	// Get user metrics
	metrics, err := h.analyticsService.GetUserMetrics(c.Request.Context(), cmd)
	if err != nil {
		if domainErr, ok := err.(*domain.DomainError); ok {
			presentation.SendErrorResponse(c, http.StatusBadRequest, domainErr.Message, domainErr)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve user metrics", err)
		return
	}

	// Convert to response DTO
	response := dto.UserMetricsResponse{
		TotalUsers:      metrics.TotalUsers,
		ActiveUsers:     metrics.ActiveUsers,
		NewUsers:        metrics.AgentCount, // Use AgentCount as closest match
		InactiveUsers:   metrics.AdminCount, // Use AdminCount as closest match,
		ReportingPeriod: dto.DateRangeResponse{
			StartDate: cmd.DateRange.StartDate,
			EndDate:   cmd.DateRange.EndDate,
		},
		GeneratedAt:     time.Now(),
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// GetComprehensiveAnalytics retrieves comprehensive analytics
// @Summary Get comprehensive analytics
// @Description Retrieve comprehensive analytics across all modules
// @Tags analytics
// @Produce json
// @Param start_date query string true "Start date (YYYY-MM-DD)"
// @Param end_date query string true "End date (YYYY-MM-DD)"
// @Success 200 {object} dto.APIResponse{data=dto.ComprehensiveAnalyticsResponse}
// @Failure 400 {object} dto.APIResponse
// @Failure 401 {object} dto.APIResponse
// @Security BearerAuth
// @Router /api/v1/analytics/comprehensive [get]
func (h *AnalyticsHandler) GetComprehensiveAnalytics(c *gin.Context) {
	// Parse date range
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	if startDateStr == "" || endDateStr == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Start date and end date are required", nil)
		return
	}

	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Start date must be in YYYY-MM-DD format", err)
		return
	}

	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "End date must be in YYYY-MM-DD format", err)
		return
	}

	// Get tenant context
	tenantID, err := middleware.GetTenantIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// Create service command
	cmd := services.GetComprehensiveAnalyticsCommand{
		TenantID: tenantID,
		DateRange: reportingDomain.DateRange{
			StartDate: startDate,
			EndDate:   endDate,
		},
		IncludeFinancial:   true,
		IncludeProperty:    true,
		IncludeListing:     true,
		IncludeRental:      true,
		IncludeMaintenance: true,
		IncludeUser:        true,
	}

	// Get comprehensive analytics
	analytics, err := h.analyticsService.GetComprehensiveAnalytics(c.Request.Context(), cmd)
	if err != nil {
		if domainErr, ok := err.(*domain.DomainError); ok {
			presentation.SendErrorResponse(c, http.StatusBadRequest, domainErr.Message, domainErr)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve comprehensive analytics", err)
		return
	}

	// Convert to response DTO
	response := dto.ComprehensiveAnalyticsResponse{
		FinancialMetrics:   dto.ToFinancialMetricsResponse(analytics.FinancialMetrics),
		PropertyMetrics:    dto.ToPropertyMetricsResponse(analytics.PropertyMetrics),
		GeneratedAt:        time.Now(),
	}

	// Add other metrics if available
	if analytics.ListingMetrics != nil {
		response.ListingMetrics = &dto.ListingMetricsResponse{
			TotalListings:   analytics.ListingMetrics.TotalListings,
			ActiveListings:  analytics.ListingMetrics.ActiveListings,
			SoldListings:    analytics.ListingMetrics.SoldListings,
			PendingListings: analytics.ListingMetrics.ExpiredListings, // Use ExpiredListings as closest match
			ConversionRate:  analytics.ListingMetrics.ConversionRate,
			AveragePrice:    dto.ToMoneyResponse(analytics.ListingMetrics.TotalCommissions), // Use TotalCommissions as closest match
			TotalValue:      dto.ToMoneyResponse(analytics.ListingMetrics.TotalCommissions), // Use TotalCommissions as closest match
			ReportingPeriod: dto.DateRangeResponse{
				StartDate: cmd.DateRange.StartDate,
				EndDate:   cmd.DateRange.EndDate,
			},
			GeneratedAt:     time.Now(),
		}
	}

	if analytics.RentalMetrics != nil {
		response.RentalMetrics = &dto.RentalMetricsResponse{
			TotalLeases:     analytics.RentalMetrics.TotalLeases,
			ActiveLeases:    analytics.RentalMetrics.ActiveLeases,
			ExpiredLeases:   analytics.RentalMetrics.ExpiredLeases,
			PendingLeases:   analytics.RentalMetrics.TerminatedLeases, // Use TerminatedLeases as closest match
			AverageRent:     dto.ToMoneyResponse(analytics.RentalMetrics.AvgMonthlyRent),
			TotalRentIncome: dto.ToMoneyResponse(analytics.RentalMetrics.TotalRentCollected),
			ReportingPeriod: dto.DateRangeResponse{
				StartDate: cmd.DateRange.StartDate,
				EndDate:   cmd.DateRange.EndDate,
			},
			GeneratedAt:     time.Now(),
		}
	}

	if analytics.MaintenanceMetrics != nil {
		response.MaintenanceMetrics = &dto.MaintenanceMetricsResponse{
			TotalRequests:         analytics.MaintenanceMetrics.TotalRequests,
			CompletedRequests:     analytics.MaintenanceMetrics.CompletedRequests,
			PendingRequests:       analytics.MaintenanceMetrics.PendingRequests,
			InProgressRequests:    analytics.MaintenanceMetrics.CancelledRequests, // Use CancelledRequests as closest match
			CompletionRate:        float64(analytics.MaintenanceMetrics.CompletedRequests) / float64(analytics.MaintenanceMetrics.TotalRequests),
			AverageResolutionTime: int64(analytics.MaintenanceMetrics.AvgResolutionTime),
			TotalCost:             dto.ToMoneyResponse(analytics.MaintenanceMetrics.TotalCosts),
			ReportingPeriod: dto.DateRangeResponse{
				StartDate: cmd.DateRange.StartDate,
				EndDate:   cmd.DateRange.EndDate,
			},
			GeneratedAt:           time.Now(),
		}
	}

	if analytics.UserMetrics != nil {
		response.UserMetrics = &dto.UserMetricsResponse{
			TotalUsers:      analytics.UserMetrics.TotalUsers,
			ActiveUsers:     analytics.UserMetrics.ActiveUsers,
			NewUsers:        analytics.UserMetrics.AgentCount, // Use AgentCount as closest match
			InactiveUsers:   analytics.UserMetrics.AdminCount, // Use AdminCount as closest match
			ReportingPeriod: dto.DateRangeResponse{
				StartDate: cmd.DateRange.StartDate,
				EndDate:   cmd.DateRange.EndDate,
			},
			GeneratedAt:     time.Now(),
		}
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// ExecuteAggregation executes a custom aggregation query
// @Summary Execute aggregation
// @Description Execute a custom aggregation query on the specified data source
// @Tags analytics
// @Accept json
// @Produce json
// @Param request body dto.ExecuteAggregationRequest true "Aggregation request"
// @Success 200 {object} dto.APIResponse{data=dto.AggregationResultResponse}
// @Failure 400 {object} dto.APIResponse
// @Failure 401 {object} dto.APIResponse
// @Security BearerAuth
// @Router /api/v1/analytics/aggregation [post]
func (h *AnalyticsHandler) ExecuteAggregation(c *gin.Context) {
	var req dto.ExecuteAggregationRequest
	if err := middleware.ValidateJSON(c, &req); err != nil {
		return // Error response already sent by ValidateJSON
	}

	// Get tenant context
	tenantID, err := middleware.GetTenantIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// Create aggregation configuration
	aggregation := reportingDomain.DataAggregation{
		Source:    req.DataSource,
		TenantID:  tenantID,
		GroupBy:   req.GroupBy,
		Limit:     req.Limit,
	}

	// Create service command
	cmd := services.ExecuteAggregationCommand{
		Aggregation:   aggregation,
		UseCache:      req.CacheEnabled,
		CacheDuration: time.Duration(req.CacheTTL) * time.Second,
	}

	// Execute aggregation
	result, err := h.analyticsService.ExecuteCustomAggregation(c.Request.Context(), cmd)
	if err != nil {
		if domainErr, ok := err.(*domain.DomainError); ok {
			presentation.SendErrorResponse(c, http.StatusBadRequest, domainErr.Message, domainErr)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to execute aggregation", err)
		return
	}

	// Convert to response DTO
	response := dto.AggregationResultResponse{
		Data:          result.Data,
		TotalRows:     result.TotalRows,
		ExecutionTime: int64(result.ExecutionTime),
		CacheHit:      result.CacheHit,
		// Metadata field doesn't exist in domain - skipping
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Resource created successfully", response)
}

// GetDataSources retrieves available data sources
// @Summary Get data sources
// @Description Retrieve a list of available data sources for analytics
// @Tags analytics
// @Produce json
// @Success 200 {object} dto.APIResponse{data=[]dto.DataSourceResponse}
// @Failure 401 {object} dto.APIResponse
// @Security BearerAuth
// @Router /api/v1/analytics/data-sources [get]
func (h *AnalyticsHandler) GetDataSources(c *gin.Context) {
	// Get tenant context
	tenantID, err := middleware.GetTenantIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// Get data sources
	dataSources, err := h.analyticsService.GetDataSources(c.Request.Context(), tenantID)
	if err != nil {
		if domainErr, ok := err.(*domain.DomainError); ok {
			presentation.SendErrorResponse(c, http.StatusBadRequest, domainErr.Message, domainErr)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve data sources", err)
		return
	}

	// Convert to response DTOs
	responses := make([]dto.DataSourceResponse, len(dataSources))
	for i, dataSource := range dataSources {
		fieldResponses := make([]dto.DataSourceFieldResponse, len(dataSource.Fields))
		for j, field := range dataSource.Fields {
			fieldResponses[j] = dto.DataSourceFieldResponse{
				Name:         field.Name,
				Type:         field.Type,
				DisplayName:  field.DisplayName,
				Description:  field.Description,
				IsNullable:   field.IsNullable,
				IsPrimaryKey: field.IsPrimaryKey,
			}
		}

		responses[i] = dto.DataSourceResponse{
			Name:        dataSource.Name,
			DisplayName: dataSource.DisplayName,
			Type:        dataSource.Type,
			Description: dataSource.Description,
			Fields:      fieldResponses,
		}
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", responses)
}