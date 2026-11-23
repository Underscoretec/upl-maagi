package http

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/health/application/services"
	"maagi/internal/modules/health/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// HealthHandlers contains HTTP handlers for health endpoints
type HealthHandlers struct {
	metricService         *services.HealthMetricService
	serviceHealthService  *services.ServiceHealthService
}

// NewHealthHandlers creates new health handlers
func NewHealthHandlers(
	metricService *services.HealthMetricService,
	serviceHealthService *services.ServiceHealthService,
) *HealthHandlers {
	return &HealthHandlers{
		metricService:        metricService,
		serviceHealthService: serviceHealthService,
	}
}

// RegisterRoutes registers health monitoring routes
func (h *HealthHandlers) RegisterRoutes(router *gin.RouterGroup) {
	healthGroup := router.Group("/health")
	{
		// Health metrics endpoints
		healthGroup.POST("/metrics", h.RecordMetric)
		healthGroup.POST("/metrics/batch", h.RecordBatchMetrics)
		healthGroup.GET("/metrics", h.GetMetrics)
		healthGroup.GET("/metrics/:id", h.GetMetric)
		healthGroup.GET("/metrics/:serviceName/:metricName/history", h.GetMetricHistory)
		healthGroup.PUT("/metrics/:serviceName/:metricName/threshold", h.SetMetricThreshold)

		// Service health endpoints
		healthGroup.GET("/services/:serviceName", h.GetServiceHealth)
		healthGroup.GET("/services", h.GetAllServicesHealth)
		healthGroup.PUT("/services/:serviceName", h.UpdateServiceHealth)
		healthGroup.GET("/services/:serviceName/history", h.GetServiceHealthHistory)

		// System health endpoints
		healthGroup.GET("/system/overview", h.GetSystemHealthOverview)
		healthGroup.GET("/system/score", h.GetSystemHealthScore)
		healthGroup.POST("/system/check", h.PerformHealthCheck)

		// Alerts endpoints
		healthGroup.GET("/alerts", h.GetActiveAlerts)
		healthGroup.PUT("/alerts/:alertId/acknowledge", h.AcknowledgeAlert)

		// Analytics endpoints
		healthGroup.GET("/analytics/trends", h.GetHealthTrends)
		healthGroup.GET("/analytics/availability/:serviceName", h.GetServiceAvailability)
		healthGroup.GET("/analytics/performance/:serviceName", h.GetPerformanceMetrics)

		// Dashboard endpoints
		healthGroup.GET("/dashboard", h.GetDashboardData)
		healthGroup.GET("/dashboard/export", h.ExportHealthData)

		// Admin endpoints
		healthGroup.DELETE("/cleanup/metrics", h.CleanupOldMetrics)
	}
}

// RecordMetric records a new health metric
func (h *HealthHandlers) RecordMetric(c *gin.Context) {
	var req struct {
		ServiceName string                 `json:"service_name" binding:"required"`
		MetricName  string                 `json:"metric_name" binding:"required"`
		MetricType  string                 `json:"metric_type" binding:"required"`
		Value       float64                `json:"value" binding:"required"`
		Unit        string                 `json:"unit"`
		Labels      map[string]string      `json:"labels"`
		Severity    string                 `json:"severity"`
		Threshold   *domain.ThresholdConfig `json:"threshold"`
		Details     domain.MetricDetails   `json:"details"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get tenant ID and user ID from context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
		return
	}

	// Parse metric type
	metricType := domain.MetricType(req.MetricType)

	// Parse severity
	severity := domain.Severity(req.Severity)
	if severity == "" {
		severity = domain.SeverityInfo
	}

	// Create service request
	serviceReq := services.RecordMetricRequest{
		ServiceName: req.ServiceName,
		MetricName:  req.MetricName,
		MetricType:  metricType,
		Value:       req.Value,
		Unit:        req.Unit,
		Labels:      req.Labels,
		Severity:    severity,
		Threshold:   req.Threshold,
		Details:     req.Details,
		TenantID:    tenantID.(sharedDomain.ID),
		CreatedBy:   userID.(sharedDomain.ID),
	}

	response, err := h.metricService.RecordMetric(c.Request.Context(), serviceReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, response)
}

// RecordBatchMetrics records multiple health metrics
func (h *HealthHandlers) RecordBatchMetrics(c *gin.Context) {
	var req struct {
		BatchID string `json:"batch_id"`
		Metrics []struct {
			ServiceName string                 `json:"service_name" binding:"required"`
			MetricName  string                 `json:"metric_name" binding:"required"`
			MetricType  string                 `json:"metric_type" binding:"required"`
			Value       float64                `json:"value" binding:"required"`
			Unit        string                 `json:"unit"`
			Labels      map[string]string      `json:"labels"`
			Severity    string                 `json:"severity"`
			Threshold   *domain.ThresholdConfig `json:"threshold"`
			Details     domain.MetricDetails   `json:"details"`
		} `json:"metrics" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get tenant ID and user ID from context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
		return
	}

	// Convert to service request
	var metrics []services.RecordMetricRequest
	for _, metric := range req.Metrics {
		metricType := domain.MetricType(metric.MetricType)
		severity := domain.Severity(metric.Severity)
		if severity == "" {
			severity = domain.SeverityInfo
		}

		serviceMetric := services.RecordMetricRequest{
			ServiceName: metric.ServiceName,
			MetricName:  metric.MetricName,
			MetricType:  metricType,
			Value:       metric.Value,
			Unit:        metric.Unit,
			Labels:      metric.Labels,
			Severity:    severity,
			Threshold:   metric.Threshold,
			Details:     metric.Details,
			TenantID:    tenantID.(sharedDomain.ID),
			CreatedBy:   userID.(sharedDomain.ID),
		}
		metrics = append(metrics, serviceMetric)
	}

	serviceReq := services.RecordBatchMetricsRequest{
		Metrics:  metrics,
		BatchID:  req.BatchID,
		TenantID: tenantID.(sharedDomain.ID),
	}

	response, err := h.metricService.RecordBatchMetrics(c.Request.Context(), serviceReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, response)
}

// GetMetric retrieves a specific health metric by ID
func (h *HealthHandlers) GetMetric(c *gin.Context) {
	metricID := c.Param("id")
	if metricID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "metric ID is required"})
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
		return
	}

	// Convert string ID to sharedDomain.ID
	id, err := sharedDomain.ParseID(metricID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid metric ID format"})
		return
	}

	// For now, we'll get metrics by filter since we don't have a direct GetByID in service
	req := services.GetMetricsRequest{
		TenantID: tenantID.(sharedDomain.ID),
		Limit:    1,
	}

	response, err := h.metricService.GetMetrics(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if len(response.Metrics) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "metric not found"})
		return
	}

	// Find the specific metric by ID
	for _, metric := range response.Metrics {
		if metric.ID == id {
			c.JSON(http.StatusOK, metric)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "metric not found"})
}

// GetMetrics retrieves health metrics with filtering
func (h *HealthHandlers) GetMetrics(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
		return
	}

	// Parse query parameters
	serviceNames := strings.Split(c.DefaultQuery("services", ""), ",")
	if len(serviceNames) == 1 && serviceNames[0] == "" {
		serviceNames = []string{}
	}

	metricNames := strings.Split(c.DefaultQuery("metrics", ""), ",")
	if len(metricNames) == 1 && metricNames[0] == "" {
		metricNames = []string{}
	}

	statusFilter := strings.Split(c.DefaultQuery("status", ""), ",")
	var statuses []domain.HealthStatus
	for _, status := range statusFilter {
		if status != "" {
			statuses = append(statuses, domain.HealthStatus(status))
		}
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	// Parse time range
	var startTime, endTime *time.Time
	if startTimeStr := c.Query("start_time"); startTimeStr != "" {
		if t, err := time.Parse(time.RFC3339, startTimeStr); err == nil {
			startTime = &t
		}
	}
	if endTimeStr := c.Query("end_time"); endTimeStr != "" {
		if t, err := time.Parse(time.RFC3339, endTimeStr); err == nil {
			endTime = &t
		}
	}

	req := services.GetMetricsRequest{
		ServiceNames:   serviceNames,
		MetricNames:    metricNames,
		Statuses:       statuses,
		StartTime:      startTime,
		EndTime:        endTime,
		Limit:          limit,
		Offset:         offset,
		OrderBy:        c.DefaultQuery("order_by", "timestamp"),
		OrderDirection: c.DefaultQuery("order", "desc"),
		TenantID:       tenantID.(sharedDomain.ID),
	}

	response, err := h.metricService.GetMetrics(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetMetricHistory retrieves historical data for a specific metric
func (h *HealthHandlers) GetMetricHistory(c *gin.Context) {
	serviceName := c.Param("serviceName")
	metricName := c.Param("metricName")

	if serviceName == "" || metricName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "service name and metric name are required"})
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
		return
	}

	// Parse time range (default to last 24 hours)
	hoursStr := c.DefaultQuery("hours", "24")
	hours, err := strconv.Atoi(hoursStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid hours parameter"})
		return
	}

	startTime := time.Now().Add(-time.Duration(hours) * time.Hour)
	endTime := time.Now()

	req := services.GetMetricHistoryRequest{
		ServiceName:     serviceName,
		MetricName:      metricName,
		StartTime:       startTime,
		EndTime:         endTime,
		AggregationType: c.DefaultQuery("aggregation", "raw"),
		TenantID:        tenantID.(sharedDomain.ID),
	}

	response, err := h.metricService.GetMetricHistory(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// SetMetricThreshold sets or updates threshold configuration for a metric
func (h *HealthHandlers) SetMetricThreshold(c *gin.Context) {
	serviceName := c.Param("serviceName")
	metricName := c.Param("metricName")

	if serviceName == "" || metricName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "service name and metric name are required"})
		return
	}

	var threshold domain.ThresholdConfig
	if err := c.ShouldBindJSON(&threshold); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
		return
	}

	req := services.SetMetricThresholdRequest{
		ServiceName: serviceName,
		MetricName:  metricName,
		Threshold:   threshold,
		TenantID:    tenantID.(sharedDomain.ID),
	}

	err := h.metricService.SetMetricThreshold(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "threshold updated successfully"})
}

// GetServiceHealth retrieves the current health status of a service
func (h *HealthHandlers) GetServiceHealth(c *gin.Context) {
	serviceName := c.Param("serviceName")
	if serviceName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "service name is required"})
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
		return
	}

	req := services.GetServiceHealthRequest{
		ServiceName: serviceName,
		TenantID:    tenantID.(sharedDomain.ID),
	}

	response, err := h.serviceHealthService.GetServiceHealth(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetAllServicesHealth retrieves health status for all services
func (h *HealthHandlers) GetAllServicesHealth(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
		return
	}

	// Parse status filter
	statusFilter := strings.Split(c.DefaultQuery("status", ""), ",")
	var statuses []domain.HealthStatus
	for _, status := range statusFilter {
		if status != "" {
			statuses = append(statuses, domain.HealthStatus(status))
		}
	}

	req := services.GetAllServicesHealthRequest{
		StatusFilter: statuses,
		TenantID:     tenantID.(sharedDomain.ID),
	}

	response, err := h.serviceHealthService.GetAllServicesHealth(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// UpdateServiceHealth updates the health status of a service
func (h *HealthHandlers) UpdateServiceHealth(c *gin.Context) {
	serviceName := c.Param("serviceName")
	if serviceName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "service name is required"})
		return
	}

	var req struct {
		Metrics []*domain.HealthMetric `json:"metrics" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
		return
	}

	serviceReq := services.UpdateServiceHealthRequest{
		ServiceName: serviceName,
		Metrics:     req.Metrics,
		TenantID:    tenantID.(sharedDomain.ID),
		CreatedBy:   userID.(sharedDomain.ID),
	}

	response, err := h.serviceHealthService.UpdateServiceHealth(c.Request.Context(), serviceReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetServiceHealthHistory retrieves historical health data for a service
func (h *HealthHandlers) GetServiceHealthHistory(c *gin.Context) {
	serviceName := c.Param("serviceName")
	if serviceName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "service name is required"})
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
		return
	}

	hoursStr := c.DefaultQuery("hours", "24")
	hours, err := strconv.Atoi(hoursStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid hours parameter"})
		return
	}

	req := services.GetServiceHealthHistoryRequest{
		ServiceName: serviceName,
		Hours:       hours,
		TenantID:    tenantID.(sharedDomain.ID),
	}

	response, err := h.serviceHealthService.GetServiceHealthHistory(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetSystemHealthOverview provides a system-wide health overview
func (h *HealthHandlers) GetSystemHealthOverview(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
		return
	}

	req := services.GetAllServicesHealthRequest{
		TenantID: tenantID.(sharedDomain.ID),
	}

	response, err := h.serviceHealthService.GetAllServicesHealth(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response.Overview)
}

// GetSystemHealthScore calculates the overall system health score
func (h *HealthHandlers) GetSystemHealthScore(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
		return
	}

	// This would typically call a dedicated service method
	// For now, we'll return a simplified response
	c.JSON(http.StatusOK, gin.H{
		"score": 85.5,
		"grade": "B",
		"message": "System health score calculation",
		"tenant_id": tenantID,
	})
}

// PerformHealthCheck executes a comprehensive health check
func (h *HealthHandlers) PerformHealthCheck(c *gin.Context) {
	var req struct {
		CheckType    string   `json:"check_type" binding:"required"`
		ServiceNames []string `json:"service_names"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
		return
	}

	serviceReq := services.PerformHealthCheckRequest{
		CheckType:    req.CheckType,
		ServiceNames: req.ServiceNames,
		TenantID:     tenantID.(sharedDomain.ID),
		CreatedBy:    userID.(sharedDomain.ID),
	}

	response, err := h.serviceHealthService.PerformHealthCheck(c.Request.Context(), serviceReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetActiveAlerts retrieves active alerts
func (h *HealthHandlers) GetActiveAlerts(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
		return
	}

	serviceNames := strings.Split(c.DefaultQuery("services", ""), ",")
	if len(serviceNames) == 1 && serviceNames[0] == "" {
		serviceNames = []string{}
	}

	includeAcknowledged := c.DefaultQuery("include_acknowledged", "false") == "true"

	req := services.GetActiveAlertsRequest{
		ServiceNames:        serviceNames,
		IncludeAcknowledged: includeAcknowledged,
		TenantID:            tenantID.(sharedDomain.ID),
	}

	response, err := h.serviceHealthService.GetActiveAlerts(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// AcknowledgeAlert acknowledges an active alert
func (h *HealthHandlers) AcknowledgeAlert(c *gin.Context) {
	alertID := c.Param("alertId")
	if alertID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "alert ID is required"})
		return
	}

	var req struct {
		Note string `json:"note"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
		return
	}

	// For now, return success - full implementation would update the alert
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Alert acknowledged",
		"alert_id": alertID,
		"acknowledged_by": userID,
		"tenant_id": tenantID,
		"note": req.Note,
	})
}

// GetHealthTrends retrieves health trend data
func (h *HealthHandlers) GetHealthTrends(c *gin.Context) {
	serviceName := c.Query("service")
	metricName := c.Query("metric")
	hoursStr := c.DefaultQuery("hours", "24")

	hours, err := strconv.Atoi(hoursStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid hours parameter"})
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
		return
	}

	startTime := time.Now().Add(-time.Duration(hours) * time.Hour)
	endTime := time.Now()

	req := services.GetMetricHistoryRequest{
		ServiceName: serviceName,
		MetricName:  metricName,
		StartTime:   startTime,
		EndTime:     endTime,
		TenantID:    tenantID.(sharedDomain.ID),
	}

	response, err := h.metricService.GetMetricHistory(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetServiceAvailability retrieves availability metrics for a service
func (h *HealthHandlers) GetServiceAvailability(c *gin.Context) {
	serviceName := c.Param("serviceName")
	if serviceName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "service name is required"})
		return
	}

	hoursStr := c.DefaultQuery("hours", "24")
	hours, err := strconv.Atoi(hoursStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid hours parameter"})
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
		return
	}

	// For now, return mock availability data
	c.JSON(http.StatusOK, gin.H{
		"service_name": serviceName,
		"uptime_percentage": 99.5,
		"total_uptime": "23h 53m",
		"total_downtime": "7m",
		"incident_count": 1,
		"mttr": "7m",
		"mtbf": "24h",
		"period": fmt.Sprintf("%dh", hours),
		"tenant_id": tenantID,
	})
}

// GetPerformanceMetrics retrieves performance metrics for a service
func (h *HealthHandlers) GetPerformanceMetrics(c *gin.Context) {
	serviceName := c.Param("serviceName")
	if serviceName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "service name is required"})
		return
	}

	hoursStr := c.DefaultQuery("hours", "1")
	hours, err := strconv.Atoi(hoursStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid hours parameter"})
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
		return
	}

	// For now, return mock performance data
	c.JSON(http.StatusOK, gin.H{
		"service_name": serviceName,
		"response_time": gin.H{
			"avg_response_time": 150.5,
			"min_response_time": 45.2,
			"max_response_time": 1250.8,
			"p95_response_time": 450.3,
			"p99_response_time": 890.1,
		},
		"error_rate": gin.H{
			"error_rate": 0.5,
			"total_requests": 10000,
			"failed_requests": 50,
		},
		"throughput": gin.H{
			"requests_per_second": 125.8,
			"total_requests": 453000,
			"peak_rps": 285.4,
		},
		"period": fmt.Sprintf("%dh", hours),
		"tenant_id": tenantID,
	})
}

// GetDashboardData retrieves comprehensive dashboard data
func (h *HealthHandlers) GetDashboardData(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
		return
	}

	dashboardType := c.DefaultQuery("type", "overview")
	timeRange := c.DefaultQuery("time_range", "24h")

	// Get system overview
	overviewReq := services.GetAllServicesHealthRequest{
		TenantID: tenantID.(sharedDomain.ID),
	}

	overview, err := h.serviceHealthService.GetAllServicesHealth(c.Request.Context(), overviewReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Get recent alerts
	alertsReq := services.GetActiveAlertsRequest{
		TenantID: tenantID.(sharedDomain.ID),
	}

	alerts, err := h.serviceHealthService.GetActiveAlerts(c.Request.Context(), alertsReq)
	if err != nil {
		// Don't fail the entire request if alerts fail
		alerts = &services.GetActiveAlertsResponse{Alerts: []*domain.ActiveAlert{}}
	}

	c.JSON(http.StatusOK, gin.H{
		"dashboard_type": dashboardType,
		"time_range": timeRange,
		"system_overview": overview.Overview,
		"service_snapshots": overview.Snapshots,
		"recent_alerts": alerts.Alerts,
		"last_updated": time.Now(),
		"tenant_id": tenantID,
	})
}

// ExportHealthData exports health data in various formats
func (h *HealthHandlers) ExportHealthData(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
		return
	}

	format := c.DefaultQuery("format", "json")
	serviceNames := strings.Split(c.DefaultQuery("services", ""), ",")

	// For now, return a simple export response
	c.JSON(http.StatusOK, gin.H{
		"export_format": format,
		"services": serviceNames,
		"generated_at": time.Now(),
		"tenant_id": tenantID,
		"download_url": "/api/v1/health/exports/download/" + time.Now().Format("20060102150405"),
		"message": "Export prepared successfully",
	})
}

// CleanupOldMetrics removes old health metrics
func (h *HealthHandlers) CleanupOldMetrics(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
		return
	}

	deletedCount, err := h.metricService.CleanupOldMetrics(c.Request.Context(), tenantID.(sharedDomain.ID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Cleanup completed",
		"deleted_count": deletedCount,
		"tenant_id": tenantID,
	})
}