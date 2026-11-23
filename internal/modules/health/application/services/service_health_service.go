package services

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"maagi/internal/modules/health/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ServiceHealthService provides application services for service health monitoring
type ServiceHealthService struct {
	snapshotRepo    domain.ServiceHealthSnapshotRepository
	metricRepo      domain.HealthMetricRepository
	aggregationRepo domain.HealthAggregationRepository
	eventPublisher  EventPublisher
	logger         *slog.Logger
}

// NewServiceHealthService creates a new service health service
func NewServiceHealthService(
	snapshotRepo domain.ServiceHealthSnapshotRepository,
	metricRepo domain.HealthMetricRepository,
	aggregationRepo domain.HealthAggregationRepository,
	eventPublisher EventPublisher,
	logger *slog.Logger,
) *ServiceHealthService {
	return &ServiceHealthService{
		snapshotRepo:    snapshotRepo,
		metricRepo:      metricRepo,
		aggregationRepo: aggregationRepo,
		eventPublisher:  eventPublisher,
		logger:         logger,
	}
}

// GetServiceHealthRequest contains parameters for retrieving service health
type GetServiceHealthRequest struct {
	ServiceName string    `json:"service_name"`
	TenantID    sharedDomain.ID `json:"tenant_id"`
}

// GetServiceHealthResponse contains service health information
type GetServiceHealthResponse struct {
	Snapshot *domain.ServiceHealthSnapshot `json:"snapshot"`
}

// GetServiceHealth retrieves the current health status of a service
func (s *ServiceHealthService) GetServiceHealth(ctx context.Context, req GetServiceHealthRequest) (*GetServiceHealthResponse, error) {
	s.logger.Info("Getting service health",
		"service", req.ServiceName,
		"tenant_id", req.TenantID)

	snapshot, err := s.snapshotRepo.FindLatestByService(ctx, req.ServiceName, req.TenantID)
	if err != nil {
		s.logger.Error("Failed to get service health", "error", err)
		return nil, fmt.Errorf("failed to get service health: %w", err)
	}

	return &GetServiceHealthResponse{
		Snapshot: snapshot,
	}, nil
}

// GetAllServicesHealthRequest contains parameters for retrieving all services health
type GetAllServicesHealthRequest struct {
	StatusFilter []domain.HealthStatus `json:"status_filter"`
	TenantID     sharedDomain.ID             `json:"tenant_id"`
}

// GetAllServicesHealthResponse contains health information for all services
type GetAllServicesHealthResponse struct {
	Snapshots []*domain.ServiceHealthSnapshot `json:"snapshots"`
	Overview  *domain.SystemHealthOverview    `json:"overview"`
}

// GetAllServicesHealth retrieves health status for all services
func (s *ServiceHealthService) GetAllServicesHealth(ctx context.Context, req GetAllServicesHealthRequest) (*GetAllServicesHealthResponse, error) {
	s.logger.Info("Getting all services health",
		"status_filter", req.StatusFilter,
		"tenant_id", req.TenantID)

	var snapshots []*domain.ServiceHealthSnapshot
	var err error

	if len(req.StatusFilter) > 0 {
		// Get services with specific statuses
		for _, status := range req.StatusFilter {
			statusSnapshots, err := s.snapshotRepo.FindByStatus(ctx, status, req.TenantID)
			if err != nil {
				s.logger.Error("Failed to get services by status", "status", status, "error", err)
				return nil, fmt.Errorf("failed to get services by status: %w", err)
			}
			snapshots = append(snapshots, statusSnapshots...)
		}
	} else {
		// Get system health overview which includes all services
		overview, err := s.snapshotRepo.GetSystemHealthOverview(ctx, req.TenantID)
		if err != nil {
			s.logger.Error("Failed to get system health overview", "error", err)
			return nil, fmt.Errorf("failed to get system health overview: %w", err)
		}

		// Convert service summaries to snapshots (simplified for now)
		// In a real implementation, you'd want to get the actual snapshots
		snapshots = []*domain.ServiceHealthSnapshot{}

		return &GetAllServicesHealthResponse{
			Snapshots: snapshots,
			Overview:  overview,
		}, nil
	}

	// Get system overview
	overview, err := s.snapshotRepo.GetSystemHealthOverview(ctx, req.TenantID)
	if err != nil {
		s.logger.Error("Failed to get system health overview", "error", err)
		// Don't fail the entire request if overview fails
		overview = nil
	}

	return &GetAllServicesHealthResponse{
		Snapshots: snapshots,
		Overview:  overview,
	}, nil
}

// UpdateServiceHealthRequest contains parameters for updating service health
type UpdateServiceHealthRequest struct {
	ServiceName string                    `json:"service_name"`
	Metrics     []*domain.HealthMetric    `json:"metrics"`
	TenantID    sharedDomain.ID                 `json:"tenant_id"`
	CreatedBy   sharedDomain.ID                 `json:"created_by"`
}

// UpdateServiceHealthResponse contains the result of health update
type UpdateServiceHealthResponse struct {
	Snapshot        *domain.ServiceHealthSnapshot `json:"snapshot"`
	HealthChanged   bool                          `json:"health_changed"`
	TriggeredAlerts []string                      `json:"triggered_alerts"`
}

// UpdateServiceHealth updates the health status of a service based on metrics
func (s *ServiceHealthService) UpdateServiceHealth(ctx context.Context, req UpdateServiceHealthRequest) (*UpdateServiceHealthResponse, error) {
	s.logger.Info("Updating service health",
		"service", req.ServiceName,
		"metrics_count", len(req.Metrics),
		"tenant_id", req.TenantID)

	// Get existing snapshot or create new one
	snapshot, err := s.snapshotRepo.FindLatestByService(ctx, req.ServiceName, req.TenantID)
	if err != nil {
		// Create new snapshot if none exists
		snapshot, err = domain.NewServiceHealthSnapshot(req.ServiceName, req.TenantID, req.CreatedBy)
		if err != nil {
			s.logger.Error("Failed to create service health snapshot", "error", err)
			return nil, fmt.Errorf("failed to create service health snapshot: %w", err)
		}
	}

	// Store previous status for comparison
	previousStatus := snapshot.OverallStatus
	previousHealthScore := snapshot.HealthScore

	// Convert metrics to value types for domain method
	var metricsValue []domain.HealthMetric
	for _, metric := range req.Metrics {
		metricsValue = append(metricsValue, *metric)
	}

	// Update health based on provided metrics
	if err := snapshot.UpdateServiceHealth(metricsValue); err != nil {
		s.logger.Error("Failed to update service health", "error", err)
		return nil, fmt.Errorf("failed to update service health: %w", err)
	}

	// Check for status changes
	healthChanged := previousStatus != snapshot.OverallStatus ||
		(snapshot.HealthScore-previousHealthScore) > 5.0 ||
		(previousHealthScore-snapshot.HealthScore) > 5.0

	// Process component health updates
	s.updateComponentHealth(snapshot, req.Metrics)

	// Process alerts
	var triggeredAlerts []string
	for _, metric := range req.Metrics {
		if metric.Status != domain.HealthStatusHealthy && metric.Threshold != nil && metric.Threshold.AlertOnBreach {
			alert := domain.ActiveAlert{
				AlertID:     fmt.Sprintf("alert_%s_%s_%d", req.ServiceName, metric.MetricName, time.Now().Unix()),
				MetricName:  metric.MetricName,
				Severity:    metric.Severity,
				Message:     fmt.Sprintf("Metric %s breached threshold: %f", metric.MetricName, metric.Value),
				TriggeredAt: time.Now().UTC(),
				Value:       metric.Value,
				Threshold:   metric.Threshold.CriticalThreshold,
			}

			if metric.Severity == domain.SeverityCritical {
				alert.Threshold = metric.Threshold.CriticalThreshold
			} else {
				alert.Threshold = metric.Threshold.WarningThreshold
			}

			snapshot.AddActiveAlert(alert)
			triggeredAlerts = append(triggeredAlerts, alert.AlertID)
		}
	}

	// Save updated snapshot
	if err := s.snapshotRepo.Save(ctx, snapshot); err != nil {
		s.logger.Error("Failed to save service health snapshot", "error", err)
		return nil, fmt.Errorf("failed to save service health snapshot: %w", err)
	}

	// Publish events
	events := snapshot.GetEvents()
	if len(events) > 0 {
		if err := s.eventPublisher.PublishEvents(ctx, events); err != nil {
			s.logger.Error("Failed to publish service health events", "error", err)
		}
		snapshot.ClearEvents()
	}

	// Publish individual metric events
	for _, metric := range req.Metrics {
		metricEvents := metric.GetEvents()
		if len(metricEvents) > 0 {
			if err := s.eventPublisher.PublishEvents(ctx, metricEvents); err != nil {
				s.logger.Error("Failed to publish metric events", "error", err)
			}
			metric.ClearEvents()
		}
	}

	return &UpdateServiceHealthResponse{
		Snapshot:        snapshot,
		HealthChanged:   healthChanged,
		TriggeredAlerts: triggeredAlerts,
	}, nil
}

// GetServiceHealthHistoryRequest contains parameters for health history retrieval
type GetServiceHealthHistoryRequest struct {
	ServiceName string    `json:"service_name"`
	Hours       int       `json:"hours"`
	TenantID    sharedDomain.ID `json:"tenant_id"`
}

// GetServiceHealthHistoryResponse contains historical health data
type GetServiceHealthHistoryResponse struct {
	Snapshots []*domain.ServiceHealthSnapshot `json:"snapshots"`
	Trends    []*domain.ServiceHealthTrend    `json:"trends"`
}

// GetServiceHealthHistory retrieves historical health data for a service
func (s *ServiceHealthService) GetServiceHealthHistory(ctx context.Context, req GetServiceHealthHistoryRequest) (*GetServiceHealthHistoryResponse, error) {
	s.logger.Info("Getting service health history",
		"service", req.ServiceName,
		"hours", req.Hours,
		"tenant_id", req.TenantID)

	snapshots, err := s.snapshotRepo.GetServiceHealthHistory(ctx, req.ServiceName, req.Hours, req.TenantID)
	if err != nil {
		s.logger.Error("Failed to get service health history", "error", err)
		return nil, fmt.Errorf("failed to get service health history: %w", err)
	}

	// Get health trends
	period := time.Duration(req.Hours) * time.Hour
	trends, err := s.aggregationRepo.GetServiceHealthTrends(ctx, req.ServiceName, period, req.TenantID)
	if err != nil {
		s.logger.Error("Failed to get service health trends", "error", err)
		// Don't fail the request if trends fail
		trends = []*domain.ServiceHealthTrend{}
	}

	return &GetServiceHealthHistoryResponse{
		Snapshots: snapshots,
		Trends:    trends,
	}, nil
}

// PerformHealthCheckRequest contains parameters for health check execution
type PerformHealthCheckRequest struct {
	CheckType    string    `json:"check_type"` // full_system, service_specific, dependency_check
	ServiceNames []string  `json:"service_names"`
	TenantID     sharedDomain.ID `json:"tenant_id"`
	CreatedBy    sharedDomain.ID `json:"created_by"`
}

// HealthCheckResult contains the result of a health check
type HealthCheckResult struct {
	ServiceName  string              `json:"service_name"`
	Status       domain.HealthStatus `json:"status"`
	Message      string              `json:"message"`
	ResponseTime time.Duration       `json:"response_time"`
	Issues       []string            `json:"issues"`
}

// PerformHealthCheckResponse contains health check results
type PerformHealthCheckResponse struct {
	CheckID           string               `json:"check_id"`
	Completed         bool                 `json:"completed"`
	ServicesChecked   int                  `json:"services_checked"`
	HealthyServices   int                  `json:"healthy_services"`
	UnhealthyServices int                  `json:"unhealthy_services"`
	CheckDurationMs   int64                `json:"check_duration_ms"`
	Results           []*HealthCheckResult `json:"results"`
}

// PerformHealthCheck executes a comprehensive health check
func (s *ServiceHealthService) PerformHealthCheck(ctx context.Context, req PerformHealthCheckRequest) (*PerformHealthCheckResponse, error) {
	s.logger.Info("Performing health check",
		"check_type", req.CheckType,
		"services", req.ServiceNames,
		"tenant_id", req.TenantID)

	startTime := time.Now()
	checkID := fmt.Sprintf("healthcheck_%d", startTime.Unix())

	var results []*HealthCheckResult
	healthyCount := 0
	unhealthyCount := 0

	switch req.CheckType {
	case "full_system":
		// Get all services in the system
		overview, err := s.snapshotRepo.GetSystemHealthOverview(ctx, req.TenantID)
		if err != nil {
			s.logger.Error("Failed to get system overview for health check", "error", err)
			return nil, fmt.Errorf("failed to get system overview: %w", err)
		}

		for _, serviceSummary := range overview.ServiceSummaries {
			result := &HealthCheckResult{
				ServiceName:  serviceSummary.ServiceName,
				Status:       serviceSummary.CurrentStatus,
				Message:      fmt.Sprintf("Health score: %.2f%%", serviceSummary.HealthScore),
				ResponseTime: time.Since(serviceSummary.LastHealthCheck),
				Issues:       []string{},
			}

			if serviceSummary.CurrentStatus == domain.HealthStatusHealthy {
				healthyCount++
			} else {
				unhealthyCount++
				if serviceSummary.ActiveAlertsCount > 0 {
					result.Issues = append(result.Issues, fmt.Sprintf("%d active alerts", serviceSummary.ActiveAlertsCount))
				}
				if serviceSummary.CriticalIssuesCount > 0 {
					result.Issues = append(result.Issues, fmt.Sprintf("%d critical issues", serviceSummary.CriticalIssuesCount))
				}
			}

			results = append(results, result)
		}

	case "service_specific":
		// Check specific services
		for _, serviceName := range req.ServiceNames {
			checkStart := time.Now()

			snapshot, err := s.snapshotRepo.FindLatestByService(ctx, serviceName, req.TenantID)
			if err != nil {
				result := &HealthCheckResult{
					ServiceName:  serviceName,
					Status:       domain.HealthStatusUnknown,
					Message:      "Service not found",
					ResponseTime: time.Since(checkStart),
					Issues:       []string{"Service health data not available"},
				}
				results = append(results, result)
				unhealthyCount++
				continue
			}

			result := &HealthCheckResult{
				ServiceName:  serviceName,
				Status:       snapshot.OverallStatus,
				Message:      fmt.Sprintf("Health score: %.2f%%, Uptime: %v", snapshot.HealthScore, snapshot.Uptime),
				ResponseTime: time.Since(checkStart),
				Issues:       []string{},
			}

			if snapshot.OverallStatus == domain.HealthStatusHealthy {
				healthyCount++
			} else {
				unhealthyCount++
				for _, alert := range snapshot.AlertsActive {
					result.Issues = append(result.Issues, fmt.Sprintf("Alert: %s", alert.Message))
				}
			}

			results = append(results, result)
		}

	case "dependency_check":
		// Check dependencies for specified services
		for _, serviceName := range req.ServiceNames {
			snapshot, err := s.snapshotRepo.FindLatestByService(ctx, serviceName, req.TenantID)
			if err != nil {
				continue
			}

			for _, dep := range snapshot.Dependencies {
				result := &HealthCheckResult{
					ServiceName:  fmt.Sprintf("%s_dependency_%s", serviceName, dep.DependencyName),
					Status:       dep.Status,
					Message:      fmt.Sprintf("Dependency: %s (%s)", dep.DependencyName, dep.Type),
					ResponseTime: dep.ResponseTime,
					Issues:       []string{},
				}

				if dep.Status == domain.HealthStatusHealthy {
					healthyCount++
				} else {
					unhealthyCount++
					if dep.ErrorMessage != "" {
						result.Issues = append(result.Issues, dep.ErrorMessage)
					}
				}

				results = append(results, result)
			}
		}

	default:
		return nil, fmt.Errorf("unsupported check type: %s", req.CheckType)
	}

	checkDuration := time.Since(startTime)

	// Publish health check completed event
	if s.eventPublisher != nil {
		event := domain.NewHealthCheckCompletedEvent(
			req.CheckType,
			len(results),
			healthyCount,
			unhealthyCount,
			checkDuration.Milliseconds(),
			req.TenantID,
			req.CreatedBy,
		)

		if err := s.eventPublisher.PublishEvent(ctx, event); err != nil {
			s.logger.Error("Failed to publish health check completed event", "error", err)
		}
	}

	return &PerformHealthCheckResponse{
		CheckID:           checkID,
		Completed:         true,
		ServicesChecked:   len(results),
		HealthyServices:   healthyCount,
		UnhealthyServices: unhealthyCount,
		CheckDurationMs:   checkDuration.Milliseconds(),
		Results:           results,
	}, nil
}

// GetActiveAlertsRequest contains parameters for retrieving active alerts
type GetActiveAlertsRequest struct {
	ServiceNames        []string          `json:"service_names"`
	Severities          []domain.Severity `json:"severities"`
	IncludeAcknowledged bool              `json:"include_acknowledged"`
	TenantID            sharedDomain.ID         `json:"tenant_id"`
}

// GetActiveAlertsResponse contains active alerts
type GetActiveAlertsResponse struct {
	Alerts     []*domain.ActiveAlert `json:"alerts"`
	TotalCount int                   `json:"total_count"`
}

// GetActiveAlerts retrieves active alerts based on filter criteria
func (s *ServiceHealthService) GetActiveAlerts(ctx context.Context, req GetActiveAlertsRequest) (*GetActiveAlertsResponse, error) {
	s.logger.Info("Getting active alerts",
		"services", req.ServiceNames,
		"severities", req.Severities,
		"tenant_id", req.TenantID)

	snapshots, err := s.snapshotRepo.GetServicesWithActiveAlerts(ctx, req.TenantID)
	if err != nil {
		s.logger.Error("Failed to get services with active alerts", "error", err)
		return nil, fmt.Errorf("failed to get active alerts: %w", err)
	}

	var allAlerts []*domain.ActiveAlert

	for _, snapshot := range snapshots {
		// Filter by service names if specified
		if len(req.ServiceNames) > 0 {
			found := false
			for _, serviceName := range req.ServiceNames {
				if snapshot.ServiceName == serviceName {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}

		for _, alert := range snapshot.AlertsActive {
			// Filter by severity if specified
			if len(req.Severities) > 0 {
				found := false
				for _, severity := range req.Severities {
					if alert.Severity == severity {
						found = true
						break
					}
				}
				if !found {
					continue
				}
			}

			// Create a copy to avoid modifying the original
			alertCopy := alert
			allAlerts = append(allAlerts, &alertCopy)
		}
	}

	return &GetActiveAlertsResponse{
		Alerts:     allAlerts,
		TotalCount: len(allAlerts),
	}, nil
}

// updateComponentHealth updates component health status based on metrics
func (s *ServiceHealthService) updateComponentHealth(snapshot *domain.ServiceHealthSnapshot, metrics []*domain.HealthMetric) {
	componentMetrics := make(map[string][]*domain.HealthMetric)

	// Group metrics by component
	for _, metric := range metrics {
		componentName := metric.Details.Component
		if componentName == "" {
			componentName = "general"
		}
		componentMetrics[componentName] = append(componentMetrics[componentName], metric)
	}

	// Update each component's health
	for componentName, compMetrics := range componentMetrics {
		var status domain.HealthStatus = domain.HealthStatusHealthy
		var message string

		// Determine worst status among component metrics
		for _, metric := range compMetrics {
			if metric.Status == domain.HealthStatusCritical {
				status = domain.HealthStatusCritical
				message = "Critical issues detected"
			} else if metric.Status == domain.HealthStatusWarning && status != domain.HealthStatusCritical {
				status = domain.HealthStatusWarning
				message = "Warning conditions detected"
			} else if metric.Status == domain.HealthStatusDegraded && status == domain.HealthStatusHealthy {
				status = domain.HealthStatusDegraded
				message = "Performance degraded"
			}
		}

		if message == "" {
			message = "All metrics healthy"
		}

		snapshot.AddComponentStatus(componentName, status, message)
	}
}