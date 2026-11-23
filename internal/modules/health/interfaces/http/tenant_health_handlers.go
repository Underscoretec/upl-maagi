package http

import (
	"net/http"

	"maagi/internal/modules/health/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"

	"github.com/gin-gonic/gin"
)

// TenantHealthHandler handles HTTP requests for tenant health monitoring
type TenantHealthHandler struct {
	tenantHealthService *services.TenantHealthService
	trendService        *services.HealthTrendService
	analyticsService    *services.PlatformAnalyticsService
}

// NewTenantHealthHandler creates a new tenant health handler
func NewTenantHealthHandler(
	tenantHealthService *services.TenantHealthService,
	trendService *services.HealthTrendService,
	analyticsService *services.PlatformAnalyticsService,
) *TenantHealthHandler {
	return &TenantHealthHandler{
		tenantHealthService: tenantHealthService,
		trendService:        trendService,
		analyticsService:    analyticsService,
	}
}

// GetTenantHealthScore handles GET /api/v1/health/tenants/:id/score
// @Summary Get tenant health score
// @Description Retrieves the current health score for a specific tenant
// @Tags health
// @Accept json
// @Produce json
// @Param id path string true "Tenant ID"
// @Success 200 {object} services.GetTenantHealthScoreResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/health/tenants/{id}/score [get]
func (h *TenantHealthHandler) GetTenantHealthScore(c *gin.Context) {
	tenantIDStr := c.Param("id")
	tenantID, err := sharedDomain.ParseID(tenantIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	req := services.GetTenantHealthScoreRequest{
		TenantID: tenantID,
	}
	response, err := h.tenantHealthService.GetTenantHealthScore(c.Request.Context(), req)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve tenant health score", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Tenant health score retrieved successfully", response)
}

// CalculateTenantHealthScore handles POST /api/v1/health/tenants/:id/calculate
// @Summary Calculate tenant health score
// @Description Calculates and stores a new health score for the specified tenant
// @Tags health
// @Accept json
// @Produce json
// @Param id path string true "Tenant ID"
// @Success 200 {object} services.GetTenantHealthScoreResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/health/tenants/{id}/calculate [post]
func (h *TenantHealthHandler) CalculateTenantHealthScore(c *gin.Context) {
	tenantIDStr := c.Param("id")
	tenantID, err := sharedDomain.ParseID(tenantIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.tenantHealthService.CalculateTenantHealthScore(c.Request.Context(), tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to calculate tenant health score", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Tenant health score calculated successfully", response)
}

// GetPlatformHealthAggregate handles GET /api/v1/health/platform/overview
// @Summary Get platform health overview
// @Description Retrieves aggregated health metrics across all tenants
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} services.GetPlatformHealthAggregateResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/health/platform/overview [get]
func (h *TenantHealthHandler) GetPlatformHealthAggregate(c *gin.Context) {
	req := services.GetPlatformHealthAggregateRequest{}
	response, err := h.tenantHealthService.GetPlatformHealthAggregate(c.Request.Context(), req)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve platform health overview", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Platform health overview retrieved successfully", response)
}

// CalculatePlatformHealthAggregate handles POST /api/v1/health/platform/calculate
// @Summary Calculate platform health aggregate
// @Description Calculates and stores platform-wide health metrics
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} services.GetPlatformHealthAggregateResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/health/platform/calculate [post]
func (h *TenantHealthHandler) CalculatePlatformHealthAggregate(c *gin.Context) {
	response, err := h.tenantHealthService.CalculatePlatformHealthAggregate(c.Request.Context())
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to calculate platform health aggregate", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Platform health aggregate calculated successfully", response)
}

// GetHealthTrends handles GET /api/v1/health/tenants/:id/trends
// @Summary Get tenant health trends
// @Description Retrieves historical health trend data for a tenant
// @Tags health
// @Accept json
// @Produce json
// @Param id path string true "Tenant ID"
// @Param period query string false "Time period (24h, 7d, 30d, 90d)" default(7d)
// @Success 200 {object} services.GetHealthTrendsResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/health/tenants/{id}/trends [get]
func (h *TenantHealthHandler) GetHealthTrends(c *gin.Context) {
	tenantIDStr := c.Param("id")
	tenantID, err := sharedDomain.ParseID(tenantIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	period := c.DefaultQuery("period", "7d")
	validPeriods := map[string]bool{"24h": true, "7d": true, "30d": true, "90d": true}
	if !validPeriods[period] {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Period must be one of: 24h, 7d, 30d, 90d", nil)
		return
	}

	req := services.GetHealthTrendsRequest{
		TenantID: tenantID,
		Period:   period,
	}

	response, err := h.trendService.GetHealthTrends(c.Request.Context(), req)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve health trends", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Health trends retrieved successfully", response)
}

// CompareTenantHealth handles POST /api/v1/health/tenants/compare
// @Summary Compare tenant health
// @Description Compares health metrics across multiple tenants
// @Tags health
// @Accept json
// @Produce json
// @Param request body services.CompareTenantHealthHTTPRequest true "Comparison request"
// @Success 200 {object} services.CompareTenantHealthResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/health/tenants/compare [post]
func (h *TenantHealthHandler) CompareTenantHealth(c *gin.Context) {
	var req services.CompareTenantHealthHTTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Convert string IDs to domain IDs
	tenantIDs := make([]sharedDomain.ID, len(req.TenantIDs))
	for i, idStr := range req.TenantIDs {
		id, err := sharedDomain.ParseID(idStr)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
			return
		}
		tenantIDs[i] = id
	}

	serviceReq := services.CompareTenantHealthRequest{
		TenantIDs: tenantIDs,
		Period:    req.Period,
	}

	response, err := h.trendService.CompareTenantHealth(c.Request.Context(), serviceReq)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to compare tenant health", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Tenant health comparison completed successfully", response)
}

// RegisterRoutes registers all tenant health routes with authentication
func (h *TenantHealthHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	health := router.Group("/health")
	health.Use(authMiddleware) // authentication for all health routes
	// Platform-admin only: every endpoint here is either platform-wide (cross-tenant
	// aggregates/analytics) or addresses an explicit tenant by :id — neither is
	// tenant self-service, so all require system-admin. (Previously only commented as
	// "System Admin only" but never enforced — any authenticated user could read
	// cross-tenant data or another tenant's health by id.)
	health.Use(sharedMiddleware.SystemAdminOnlyMiddleware())
	{
		// Platform-wide health endpoints (System Admin only)
		health.GET("/platform/overview", h.GetPlatformHealthAggregate)
		health.POST("/platform/calculate", h.CalculatePlatformHealthAggregate)

		// Enhanced Monitoring - Platform Trend endpoints
		health.GET("/platform/trend-summary", h.GetPlatformTrendSummary)
		health.GET("/platform/dimensional-trends/:tenantId", h.GetDimensionalTrends)

		// Platform Analytics endpoints
		health.GET("/platform/growth-metrics", h.GetGrowthMetrics)
		health.GET("/platform/tenant-distribution", h.GetTenantDistribution)
		health.GET("/platform/usage-statistics", h.GetUsageStatistics)
		health.GET("/platform/analytics-overview", h.GetPlatformAnalyticsOverview)

		// Tenant-specific health endpoints
		health.GET("/tenants/:id/score", h.GetTenantHealthScore)
		health.POST("/tenants/:id/calculate", h.CalculateTenantHealthScore)
		health.GET("/tenants/:id/trends", h.GetHealthTrends)
		health.POST("/tenants/compare", h.CompareTenantHealth)
	}
}

// ========================================
// Enhanced Monitoring & Platform Trend Handlers
// ========================================

// GetPlatformTrendSummary handles GET /api/v1/health/platform/trend-summary
func (h *TenantHealthHandler) GetPlatformTrendSummary(c *gin.Context) {
	period := c.DefaultQuery("period", "30d")

	req := services.GetPlatformTrendSummaryRequest{
		Period: period,
	}

	response, err := h.trendService.GetPlatformTrendSummary(c.Request.Context(), req)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve platform trend summary", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Platform trend summary retrieved successfully", response)
}

// GetDimensionalTrends handles GET /api/v1/health/platform/dimensional-trends/:tenantId
func (h *TenantHealthHandler) GetDimensionalTrends(c *gin.Context) {
	tenantIDStr := c.Param("tenantId")
	tenantID, err := sharedDomain.ParseID(tenantIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	period := c.DefaultQuery("period", "30d")

	req := services.GetDimensionalTrendsRequest{
		TenantID: tenantID,
		Period:   period,
	}

	response, err := h.trendService.GetDimensionalTrends(c.Request.Context(), req)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve dimensional trends", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Dimensional trends retrieved successfully", response)
}

// ========================================
// Platform Analytics Handlers
// ========================================

// GetGrowthMetrics handles GET /api/v1/health/platform/growth-metrics
func (h *TenantHealthHandler) GetGrowthMetrics(c *gin.Context) {
	period := c.DefaultQuery("period", "30d")

	req := services.GetGrowthMetricsRequest{
		Period: period,
	}

	response, err := h.analyticsService.GetGrowthMetrics(c.Request.Context(), req)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve growth metrics", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Growth metrics retrieved successfully", response)
}

// GetTenantDistribution handles GET /api/v1/health/platform/tenant-distribution
func (h *TenantHealthHandler) GetTenantDistribution(c *gin.Context) {
	req := services.GetTenantDistributionRequest{}

	response, err := h.analyticsService.GetTenantDistribution(c.Request.Context(), req)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve tenant distribution", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Tenant distribution retrieved successfully", response)
}

// GetUsageStatistics handles GET /api/v1/health/platform/usage-statistics
func (h *TenantHealthHandler) GetUsageStatistics(c *gin.Context) {
	period := c.DefaultQuery("period", "30d")

	req := services.GetUsageStatisticsRequest{
		Period: period,
	}

	response, err := h.analyticsService.GetUsageStatistics(c.Request.Context(), req)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve usage statistics", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Usage statistics retrieved successfully", response)
}

// GetPlatformAnalyticsOverview handles GET /api/v1/health/platform/analytics-overview
func (h *TenantHealthHandler) GetPlatformAnalyticsOverview(c *gin.Context) {
	period := c.DefaultQuery("period", "30d")

	// Fetch all analytics components
	growthReq := services.GetGrowthMetricsRequest{Period: period}
	growthResp, growthErr := h.analyticsService.GetGrowthMetrics(c.Request.Context(), growthReq)

	distReq := services.GetTenantDistributionRequest{}
	distResp, distErr := h.analyticsService.GetTenantDistribution(c.Request.Context(), distReq)

	usageReq := services.GetUsageStatisticsRequest{Period: period}
	usageResp, usageErr := h.analyticsService.GetUsageStatistics(c.Request.Context(), usageReq)

	trendReq := services.GetPlatformTrendSummaryRequest{Period: period}
	trendResp, trendErr := h.trendService.GetPlatformTrendSummary(c.Request.Context(), trendReq)

	// Build comprehensive overview
	overview := map[string]interface{}{
		"period": period,
	}

	if growthErr == nil && growthResp != nil {
		overview["growth_metrics"] = growthResp.Metrics
	}

	if distErr == nil && distResp != nil {
		overview["tenant_distribution"] = distResp.Distribution
	}

	if usageErr == nil && usageResp != nil {
		overview["usage_statistics"] = usageResp.Statistics
	}

	if trendErr == nil && trendResp != nil {
		overview["platform_trends"] = trendResp.Summary
	}

	// Collect any errors
	errors := []string{}
	if growthErr != nil {
		errors = append(errors, "growth_metrics: "+growthErr.Error())
	}
	if distErr != nil {
		errors = append(errors, "tenant_distribution: "+distErr.Error())
	}
	if usageErr != nil {
		errors = append(errors, "usage_statistics: "+usageErr.Error())
	}
	if trendErr != nil {
		errors = append(errors, "platform_trends: "+trendErr.Error())
	}

	if len(errors) > 0 {
		overview["partial_errors"] = errors
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Platform analytics overview retrieved successfully", overview)
}
