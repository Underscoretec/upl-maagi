package services

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"maagi/internal/modules/health/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// HealthMetricService provides application services for health metrics
type HealthMetricService struct {
	metricRepo       domain.HealthMetricRepository
	snapshotRepo     domain.ServiceHealthSnapshotRepository
	aggregationRepo  domain.HealthAggregationRepository
	eventPublisher   EventPublisher
	logger          *slog.Logger
}

// EventPublisher interface for publishing domain events
type EventPublisher interface {
	PublishEvent(ctx context.Context, event sharedDomain.DomainEvent) error
	PublishEvents(ctx context.Context, events []sharedDomain.DomainEvent) error
}

// NewHealthMetricService creates a new health metric service
func NewHealthMetricService(
	metricRepo domain.HealthMetricRepository,
	snapshotRepo domain.ServiceHealthSnapshotRepository,
	aggregationRepo domain.HealthAggregationRepository,
	eventPublisher EventPublisher,
	logger *slog.Logger,
) *HealthMetricService {
	return &HealthMetricService{
		metricRepo:      metricRepo,
		snapshotRepo:    snapshotRepo,
		aggregationRepo: aggregationRepo,
		eventPublisher:  eventPublisher,
		logger:          logger,
	}
}

// RecordMetricRequest contains the data needed to record a metric
type RecordMetricRequest struct {
	ServiceName string                 `json:"service_name"`
	MetricName  string                 `json:"metric_name"`
	MetricType  domain.MetricType      `json:"metric_type"`
	Value       float64                `json:"value"`
	Unit        string                 `json:"unit"`
	Labels      domain.MetricLabels    `json:"labels"`
	Severity    domain.Severity        `json:"severity"`
	Threshold   *domain.ThresholdConfig `json:"threshold"`
	Details     domain.MetricDetails   `json:"details"`
	TenantID    sharedDomain.ID              `json:"tenant_id"`
	CreatedBy   sharedDomain.ID              `json:"created_by"`
}

// RecordMetricResponse contains the result of recording a metric
type RecordMetricResponse struct {
	MetricID          sharedDomain.ID           `json:"metric_id"`
	Status            domain.HealthStatus `json:"status"`
	ThresholdBreached bool                `json:"threshold_breached"`
	AlertTriggered    bool                `json:"alert_triggered"`
}

// RecordMetric records a new health metric
func (s *HealthMetricService) RecordMetric(ctx context.Context, req RecordMetricRequest) (*RecordMetricResponse, error) {
	s.logger.Info("Recording health metric",
		"service", req.ServiceName,
		"metric", req.MetricName,
		"value", req.Value,
		"tenant_id", req.TenantID)

	// Create the metric
	metric, err := domain.NewHealthMetric(
		req.ServiceName,
		req.MetricName,
		req.MetricType,
		req.Value,
		req.Unit,
		req.TenantID,
		req.CreatedBy,
	)
	if err != nil {
		s.logger.Error("Failed to create health metric", "error", err)
		return nil, fmt.Errorf("failed to create health metric: %w", err)
	}

	// Set labels if provided
	if req.Labels != nil {
		metric.Labels = req.Labels
	}

	// Set severity if provided
	if req.Severity != "" {
		metric.Severity = req.Severity
	}

	// Set details if provided
	if req.Details.Source != "" {
		metric.Details = req.Details
	}

	// Set threshold if provided
	if req.Threshold != nil {
		if err := metric.SetThreshold(*req.Threshold); err != nil {
			s.logger.Error("Failed to set metric threshold", "error", err)
			return nil, fmt.Errorf("failed to set threshold: %w", err)
		}
	}

	// Evaluate threshold to determine status
	if err := metric.EvaluateThreshold(); err != nil {
		s.logger.Error("Failed to evaluate metric threshold", "error", err)
		return nil, fmt.Errorf("failed to evaluate threshold: %w", err)
	}

	// Save the metric
	if err := s.metricRepo.Save(ctx, metric); err != nil {
		s.logger.Error("Failed to save health metric", "error", err)
		return nil, fmt.Errorf("failed to save metric: %w", err)
	}

	// Publish events
	events := metric.GetEvents()
	if len(events) > 0 {
		if err := s.eventPublisher.PublishEvents(ctx, events); err != nil {
			s.logger.Error("Failed to publish metric events", "error", err)
			// Don't fail the request if event publishing fails
		}
		metric.ClearEvents()
	}

	// Check if this affects service health and update accordingly
	go s.updateServiceHealthAsync(req.ServiceName, req.TenantID)

	return &RecordMetricResponse{
		MetricID:          metric.ID,
		Status:            metric.Status,
		ThresholdBreached: metric.Status != domain.HealthStatusHealthy,
		AlertTriggered:    metric.Threshold != nil && metric.Threshold.AlertOnBreach && metric.Status != domain.HealthStatusHealthy,
	}, nil
}

// RecordBatchMetricsRequest contains multiple metrics to record
type RecordBatchMetricsRequest struct {
	Metrics  []RecordMetricRequest `json:"metrics"`
	BatchID  string                `json:"batch_id"`
	TenantID sharedDomain.ID             `json:"tenant_id"`
}

// RecordBatchMetricsResponse contains the results of batch metric recording
type RecordBatchMetricsResponse struct {
	BatchID     string                 `json:"batch_id"`
	TotalCount  int                    `json:"total_count"`
	Successful  int                    `json:"successful"`
	Failed      int                    `json:"failed"`
	MetricIDs   []sharedDomain.ID            `json:"metric_ids"`
	Errors      []string               `json:"errors"`
}

// RecordBatchMetrics records multiple health metrics in a batch
func (s *HealthMetricService) RecordBatchMetrics(ctx context.Context, req RecordBatchMetricsRequest) (*RecordBatchMetricsResponse, error) {
	s.logger.Info("Recording batch health metrics",
		"batch_id", req.BatchID,
		"count", len(req.Metrics),
		"tenant_id", req.TenantID)

	var metrics []*domain.HealthMetric
	var metricIDs []sharedDomain.ID
	var errors []string
	successful := 0

	// Process each metric
	for i, metricReq := range req.Metrics {
		metric, err := domain.NewHealthMetric(
			metricReq.ServiceName,
			metricReq.MetricName,
			metricReq.MetricType,
			metricReq.Value,
			metricReq.Unit,
			metricReq.TenantID,
			metricReq.CreatedBy,
		)
		if err != nil {
			errors = append(errors, fmt.Sprintf("metric %d: %v", i, err))
			continue
		}

		// Apply additional properties
		if metricReq.Labels != nil {
			metric.Labels = metricReq.Labels
		}
		if metricReq.Severity != "" {
			metric.Severity = metricReq.Severity
		}
		if metricReq.Details.Source != "" {
			metric.Details = metricReq.Details
		}
		if metricReq.Threshold != nil {
			if err := metric.SetThreshold(*metricReq.Threshold); err != nil {
				errors = append(errors, fmt.Sprintf("metric %d threshold: %v", i, err))
				continue
			}
		}

		// Evaluate threshold
		if err := metric.EvaluateThreshold(); err != nil {
			errors = append(errors, fmt.Sprintf("metric %d evaluation: %v", i, err))
			continue
		}

		metrics = append(metrics, metric)
		metricIDs = append(metricIDs, metric.ID)
		successful++
	}

	// Save all valid metrics
	if len(metrics) > 0 {
		if err := s.metricRepo.SaveBatch(ctx, metrics); err != nil {
			s.logger.Error("Failed to save batch metrics", "error", err)
			return nil, fmt.Errorf("failed to save batch metrics: %w", err)
		}

		// Publish all events
		var allEvents []sharedDomain.DomainEvent
		for _, metric := range metrics {
			events := metric.GetEvents()
			allEvents = append(allEvents, events...)
			metric.ClearEvents()
		}

		if len(allEvents) > 0 {
			if err := s.eventPublisher.PublishEvents(ctx, allEvents); err != nil {
				s.logger.Error("Failed to publish batch events", "error", err)
			}
		}
	}

	// Update service health for affected services
	serviceNames := make(map[string]bool)
	for _, metric := range metrics {
		serviceNames[metric.ServiceName] = true
	}
	for serviceName := range serviceNames {
		go s.updateServiceHealthAsync(serviceName, req.TenantID)
	}

	return &RecordBatchMetricsResponse{
		BatchID:    req.BatchID,
		TotalCount: len(req.Metrics),
		Successful: successful,
		Failed:     len(req.Metrics) - successful,
		MetricIDs:  metricIDs,
		Errors:     errors,
	}, nil
}

// GetMetricsRequest contains filtering criteria for retrieving metrics
type GetMetricsRequest struct {
	ServiceNames   []string                `json:"service_names"`
	MetricNames    []string                `json:"metric_names"`
	MetricTypes    []domain.MetricType     `json:"metric_types"`
	Statuses       []domain.HealthStatus   `json:"statuses"`
	Severities     []domain.Severity       `json:"severities"`
	StartTime      *time.Time              `json:"start_time"`
	EndTime        *time.Time              `json:"end_time"`
	Labels         domain.MetricLabels     `json:"labels"`
	Limit          int                     `json:"limit"`
	Offset         int                     `json:"offset"`
	OrderBy        string                  `json:"order_by"`
	OrderDirection string                  `json:"order_direction"`
	TenantID       sharedDomain.ID               `json:"tenant_id"`
}

// GetMetricsResponse contains the retrieved metrics
type GetMetricsResponse struct {
	Metrics    []*domain.HealthMetric `json:"metrics"`
	TotalCount int                    `json:"total_count"`
}

// GetMetrics retrieves health metrics based on filter criteria
func (s *HealthMetricService) GetMetrics(ctx context.Context, req GetMetricsRequest) (*GetMetricsResponse, error) {
	s.logger.Info("Retrieving health metrics",
		"services", req.ServiceNames,
		"metrics", req.MetricNames,
		"tenant_id", req.TenantID)

	filter := domain.MetricFilter{
		ServiceNames:   req.ServiceNames,
		MetricNames:    req.MetricNames,
		MetricTypes:    req.MetricTypes,
		Statuses:       req.Statuses,
		Severities:     req.Severities,
		StartTime:      req.StartTime,
		EndTime:        req.EndTime,
		Labels:         req.Labels,
		Limit:          req.Limit,
		Offset:         req.Offset,
		OrderBy:        req.OrderBy,
		OrderDirection: req.OrderDirection,
	}

	metrics, err := s.metricRepo.FindBatch(ctx, filter)
	if err != nil {
		s.logger.Error("Failed to retrieve metrics", "error", err)
		return nil, fmt.Errorf("failed to retrieve metrics: %w", err)
	}

	// For simplicity, we're not implementing a separate count query
	// In production, you might want to optimize this
	totalCount := len(metrics)

	return &GetMetricsResponse{
		Metrics:    metrics,
		TotalCount: totalCount,
	}, nil
}

// GetMetricHistoryRequest contains parameters for metric history retrieval
type GetMetricHistoryRequest struct {
	ServiceName     string        `json:"service_name"`
	MetricName      string        `json:"metric_name"`
	StartTime       time.Time     `json:"start_time"`
	EndTime         time.Time     `json:"end_time"`
	AggregationType string        `json:"aggregation_type"`
	Window          time.Duration `json:"window"`
	TenantID        sharedDomain.ID     `json:"tenant_id"`
}

// MetricDataPoint represents a point in metric history
type MetricDataPoint struct {
	Timestamp      time.Time               `json:"timestamp"`
	Value          float64                 `json:"value"`
	Status         domain.HealthStatus     `json:"status"`
	TrendDirection string                  `json:"trend_direction"`
}

// GetMetricHistoryResponse contains metric history data
type GetMetricHistoryResponse struct {
	DataPoints []*MetricDataPoint `json:"data_points"`
}

// GetMetricHistory retrieves historical data for a specific metric
func (s *HealthMetricService) GetMetricHistory(ctx context.Context, req GetMetricHistoryRequest) (*GetMetricHistoryResponse, error) {
	s.logger.Info("Retrieving metric history",
		"service", req.ServiceName,
		"metric", req.MetricName,
		"start", req.StartTime,
		"end", req.EndTime,
		"tenant_id", req.TenantID)

	// Get raw metrics for the time range
	metrics, err := s.metricRepo.FindByTimeRange(ctx, req.ServiceName, req.StartTime, req.EndTime, req.TenantID)
	if err != nil {
		s.logger.Error("Failed to retrieve metric history", "error", err)
		return nil, fmt.Errorf("failed to retrieve metric history: %w", err)
	}

	// Filter by metric name if specified
	if req.MetricName != "" {
		var filtered []*domain.HealthMetric
		for _, metric := range metrics {
			if metric.MetricName == req.MetricName {
				filtered = append(filtered, metric)
			}
		}
		metrics = filtered
	}

	// Convert to data points
	var dataPoints []*MetricDataPoint
	for _, metric := range metrics {
		dataPoint := &MetricDataPoint{
			Timestamp:      metric.Timestamp,
			Value:          metric.Value,
			Status:         metric.Status,
			TrendDirection: "stable", // TODO: Calculate actual trend
		}
		dataPoints = append(dataPoints, dataPoint)
	}

	return &GetMetricHistoryResponse{
		DataPoints: dataPoints,
	}, nil
}

// SetMetricThresholdRequest contains threshold configuration
type SetMetricThresholdRequest struct {
	ServiceName string                  `json:"service_name"`
	MetricName  string                  `json:"metric_name"`
	Threshold   domain.ThresholdConfig  `json:"threshold"`
	TenantID    sharedDomain.ID               `json:"tenant_id"`
}

// SetMetricThreshold sets or updates threshold configuration for a metric
func (s *HealthMetricService) SetMetricThreshold(ctx context.Context, req SetMetricThresholdRequest) error {
	s.logger.Info("Setting metric threshold",
		"service", req.ServiceName,
		"metric", req.MetricName,
		"tenant_id", req.TenantID)

	// Get latest metric for this service/metric combination
	metrics, err := s.metricRepo.FindByServiceAndMetric(ctx, req.ServiceName, req.MetricName, req.TenantID)
	if err != nil {
		s.logger.Error("Failed to find metrics for threshold update", "error", err)
		return fmt.Errorf("failed to find metrics: %w", err)
	}

	if len(metrics) == 0 {
		return fmt.Errorf("no metrics found for service %s metric %s", req.ServiceName, req.MetricName)
	}

	// Update threshold for the latest metric
	latestMetric := metrics[0]
	for _, metric := range metrics {
		if metric.Timestamp.After(latestMetric.Timestamp) {
			latestMetric = metric
		}
	}

	if err := latestMetric.SetThreshold(req.Threshold); err != nil {
		s.logger.Error("Failed to set threshold", "error", err)
		return fmt.Errorf("failed to set threshold: %w", err)
	}

	// Re-evaluate with new threshold
	if err := latestMetric.EvaluateThreshold(); err != nil {
		s.logger.Error("Failed to evaluate threshold", "error", err)
		return fmt.Errorf("failed to evaluate threshold: %w", err)
	}

	// Save updated metric
	if err := s.metricRepo.Save(ctx, latestMetric); err != nil {
		s.logger.Error("Failed to save metric with threshold", "error", err)
		return fmt.Errorf("failed to save metric: %w", err)
	}

	// Publish events if any
	events := latestMetric.GetEvents()
	if len(events) > 0 {
		if err := s.eventPublisher.PublishEvents(ctx, events); err != nil {
			s.logger.Error("Failed to publish threshold events", "error", err)
		}
		latestMetric.ClearEvents()
	}

	return nil
}

// CleanupOldMetrics removes metrics older than the retention period
func (s *HealthMetricService) CleanupOldMetrics(ctx context.Context, tenantID sharedDomain.ID) (int64, error) {
	s.logger.Info("Cleaning up old metrics", "tenant_id", tenantID)

	// Default retention period of 90 days
	retentionPeriod := 90 * 24 * time.Hour

	deletedCount, err := s.metricRepo.DeleteOldMetrics(ctx, retentionPeriod, tenantID)
	if err != nil {
		s.logger.Error("Failed to cleanup old metrics", "error", err)
		return 0, fmt.Errorf("failed to cleanup old metrics: %w", err)
	}

	s.logger.Info("Cleaned up old metrics", "deleted_count", deletedCount, "tenant_id", tenantID)
	return deletedCount, nil
}

// updateServiceHealthAsync updates service health in a separate goroutine
func (s *HealthMetricService) updateServiceHealthAsync(serviceName string, tenantID sharedDomain.ID) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := s.updateServiceHealth(ctx, serviceName, tenantID); err != nil {
		s.logger.Error("Failed to update service health async",
			"service", serviceName,
			"tenant_id", tenantID,
			"error", err)
	}
}

// updateServiceHealth calculates and updates the overall health of a service
func (s *HealthMetricService) updateServiceHealth(ctx context.Context, serviceName string, tenantID sharedDomain.ID) error {
	// Get latest metrics for the service
	metrics, err := s.metricRepo.GetLatestMetrics(ctx, serviceName, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get latest metrics: %w", err)
	}

	if len(metrics) == 0 {
		return nil // No metrics to process
	}

	// Get or create service health snapshot
	snapshot, err := s.snapshotRepo.FindLatestByService(ctx, serviceName, tenantID)
	if err != nil {
		// Create new snapshot if none exists
		snapshot, err = domain.NewServiceHealthSnapshot(serviceName, tenantID, metrics[0].CreatedBy)
		if err != nil {
			return fmt.Errorf("failed to create service health snapshot: %w", err)
		}
	}

	// Convert []*domain.HealthMetric to []domain.HealthMetric
	var metricsValue []domain.HealthMetric
	for _, metric := range metrics {
		metricsValue = append(metricsValue, *metric)
	}

	// Update health based on metrics
	if err := snapshot.UpdateServiceHealth(metricsValue); err != nil {
		return fmt.Errorf("failed to update service health: %w", err)
	}

	// Save updated snapshot
	if err := s.snapshotRepo.Save(ctx, snapshot); err != nil {
		return fmt.Errorf("failed to save service health snapshot: %w", err)
	}

	// Publish events
	events := snapshot.GetEvents()
	if len(events) > 0 {
		if err := s.eventPublisher.PublishEvents(ctx, events); err != nil {
			s.logger.Error("Failed to publish service health events", "error", err)
		}
		snapshot.ClearEvents()
	}

	return nil
}