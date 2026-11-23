package prometheus

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/prometheus/client_golang/api"
	v1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"

	healthDomain "maagi/internal/modules/health/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// MetricsCollector integrates with Prometheus to collect system metrics
type MetricsCollector struct {
	client   v1.API
	logger   *slog.Logger
	config   PrometheusConfig
}

// PrometheusConfig contains Prometheus connection configuration
type PrometheusConfig struct {
	Address         string        `json:"address"`
	Timeout         time.Duration `json:"timeout"`
	QueryTimeout    time.Duration `json:"query_timeout"`
	ScrapeInterval  time.Duration `json:"scrape_interval"`
	EnabledMetrics  []string      `json:"enabled_metrics"`
	ServiceMapping  map[string]string `json:"service_mapping"`
}

// MetricQuery defines a Prometheus query and its mapping to health metrics
type MetricQuery struct {
	Name        string            `json:"name"`
	Query       string            `json:"query"`
	MetricType  healthDomain.MetricType `json:"metric_type"`
	Unit        string            `json:"unit"`
	ServiceName string            `json:"service_name"`
	Labels      map[string]string `json:"labels"`
	Threshold   *healthDomain.ThresholdConfig `json:"threshold"`
}

// NewMetricsCollector creates a new Prometheus metrics collector
func NewMetricsCollector(config PrometheusConfig, logger *slog.Logger) (*MetricsCollector, error) {
	client, err := api.NewClient(api.Config{
		Address: config.Address,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Prometheus client: %w", err)
	}

	return &MetricsCollector{
		client: v1.NewAPI(client),
		logger: logger,
		config: config,
	}, nil
}

// CollectMetrics collects metrics from Prometheus and converts them to health metrics
func (mc *MetricsCollector) CollectMetrics(ctx context.Context, tenantID, userID sharedDomain.ID) ([]*healthDomain.HealthMetric, error) {
	mc.logger.Info("Collecting metrics from Prometheus", "tenant_id", tenantID)

	queries := mc.getDefaultQueries()
	var healthMetrics []*healthDomain.HealthMetric

	for _, query := range queries {
		metrics, err := mc.executeQuery(ctx, query, tenantID, userID)
		if err != nil {
			mc.logger.Error("Failed to execute Prometheus query",
				"query", query.Query,
				"error", err)
			continue
		}
		healthMetrics = append(healthMetrics, metrics...)
	}

	mc.logger.Info("Collected metrics from Prometheus",
		"count", len(healthMetrics),
		"tenant_id", tenantID)

	return healthMetrics, nil
}

// CollectServiceMetrics collects metrics for a specific service
func (mc *MetricsCollector) CollectServiceMetrics(ctx context.Context, serviceName string, tenantID, userID sharedDomain.ID) ([]*healthDomain.HealthMetric, error) {
	mc.logger.Info("Collecting service metrics from Prometheus",
		"service", serviceName,
		"tenant_id", tenantID)

	queries := mc.getServiceQueries(serviceName)
	var healthMetrics []*healthDomain.HealthMetric

	for _, query := range queries {
		metrics, err := mc.executeQuery(ctx, query, tenantID, userID)
		if err != nil {
			mc.logger.Error("Failed to execute service query",
				"service", serviceName,
				"query", query.Query,
				"error", err)
			continue
		}
		healthMetrics = append(healthMetrics, metrics...)
	}

	return healthMetrics, nil
}

// QueryRange executes a range query and returns time series data
func (mc *MetricsCollector) QueryRange(ctx context.Context, query string, start, end time.Time, step time.Duration) (model.Matrix, error) {
	queryCtx, cancel := context.WithTimeout(ctx, mc.config.QueryTimeout)
	defer cancel()

	r := v1.Range{
		Start: start,
		End:   end,
		Step:  step,
	}

	result, warnings, err := mc.client.QueryRange(queryCtx, query, r)
	if err != nil {
		return nil, fmt.Errorf("Prometheus range query failed: %w", err)
	}

	if len(warnings) > 0 {
		mc.logger.Warn("Prometheus query warnings", "warnings", warnings)
	}

	matrix, ok := result.(model.Matrix)
	if !ok {
		return nil, fmt.Errorf("unexpected result type: %T", result)
	}

	return matrix, nil
}

// QueryInstant executes an instant query
func (mc *MetricsCollector) QueryInstant(ctx context.Context, query string) (model.Vector, error) {
	queryCtx, cancel := context.WithTimeout(ctx, mc.config.QueryTimeout)
	defer cancel()

	result, warnings, err := mc.client.Query(queryCtx, query, time.Now())
	if err != nil {
		return nil, fmt.Errorf("Prometheus instant query failed: %w", err)
	}

	if len(warnings) > 0 {
		mc.logger.Warn("Prometheus query warnings", "warnings", warnings)
	}

	vector, ok := result.(model.Vector)
	if !ok {
		return nil, fmt.Errorf("unexpected result type: %T", result)
	}

	return vector, nil
}

// executeQuery executes a metric query and converts results to health metrics
func (mc *MetricsCollector) executeQuery(ctx context.Context, query MetricQuery, tenantID, userID sharedDomain.ID) ([]*healthDomain.HealthMetric, error) {
	vector, err := mc.QueryInstant(ctx, query.Query)
	if err != nil {
		return nil, err
	}

	var healthMetrics []*healthDomain.HealthMetric

	for _, sample := range vector {
		// Extract service name from labels or use default
		serviceName := query.ServiceName
		if serviceName == "" {
			if service, ok := sample.Metric["service"]; ok {
				serviceName = string(service)
			} else if job, ok := sample.Metric["job"]; ok {
				serviceName = string(job)
			} else {
				serviceName = "unknown"
			}
		}

		// Map service name if configured
		if mappedName, exists := mc.config.ServiceMapping[serviceName]; exists {
			serviceName = mappedName
		}

		// Create health metric
		metric, err := healthDomain.NewHealthMetric(
			serviceName,
			query.Name,
			query.MetricType,
			float64(sample.Value),
			query.Unit,
			tenantID,
			userID,
		)
		if err != nil {
			mc.logger.Error("Failed to create health metric",
				"query", query.Name,
				"error", err)
			continue
		}

		// Add Prometheus labels
		labels := make(healthDomain.MetricLabels)
		for k, v := range sample.Metric {
			labels[string(k)] = string(v)
		}

		// Add configured labels
		for k, v := range query.Labels {
			labels[k] = v
		}

		metric.Labels = labels

		// Set details
		metric.Details = healthDomain.MetricDetails{
			Source:      "prometheus",
			Module:      "health",
			Component:   "metrics_collector",
			Environment: labels["environment"],
			Metadata: map[string]interface{}{
				"prometheus_query": query.Query,
				"scrape_time":      sample.Timestamp.Time(),
			},
			Tags: []string{"prometheus", "collected"},
		}

		// Set threshold if configured
		if query.Threshold != nil {
			if err := metric.SetThreshold(*query.Threshold); err != nil {
				mc.logger.Error("Failed to set threshold", "error", err)
			}
		}

		// Evaluate threshold
		if err := metric.EvaluateThreshold(); err != nil {
			mc.logger.Error("Failed to evaluate threshold", "error", err)
		}

		healthMetrics = append(healthMetrics, metric)
	}

	return healthMetrics, nil
}

// getDefaultQueries returns the default set of Prometheus queries
func (mc *MetricsCollector) getDefaultQueries() []MetricQuery {
	return []MetricQuery{
		{
			Name:       "cpu_usage_percent",
			Query:      `100 - (avg by (instance) (irate(node_cpu_seconds_total{mode="idle"}[5m])) * 100)`,
			MetricType: healthDomain.MetricTypeGauge,
			Unit:       "percent",
			Labels:     map[string]string{"component": "system"},
			Threshold: &healthDomain.ThresholdConfig{
				WarningThreshold:  80.0,
				CriticalThreshold: 95.0,
				ComparisonOperator: ">",
				EvaluationWindow:  "5m",
				AlertOnBreach:     true,
			},
		},
		{
			Name:       "memory_usage_percent",
			Query:      `(1 - (node_memory_MemAvailable_bytes / node_memory_MemTotal_bytes)) * 100`,
			MetricType: healthDomain.MetricTypeGauge,
			Unit:       "percent",
			Labels:     map[string]string{"component": "system"},
			Threshold: &healthDomain.ThresholdConfig{
				WarningThreshold:  85.0,
				CriticalThreshold: 95.0,
				ComparisonOperator: ">",
				EvaluationWindow:  "5m",
				AlertOnBreach:     true,
			},
		},
		{
			Name:       "disk_usage_percent",
			Query:      `(1 - (node_filesystem_avail_bytes{fstype!="tmpfs"} / node_filesystem_size_bytes{fstype!="tmpfs"})) * 100`,
			MetricType: healthDomain.MetricTypeGauge,
			Unit:       "percent",
			Labels:     map[string]string{"component": "storage"},
			Threshold: &healthDomain.ThresholdConfig{
				WarningThreshold:  80.0,
				CriticalThreshold: 90.0,
				ComparisonOperator: ">",
				EvaluationWindow:  "5m",
				AlertOnBreach:     true,
			},
		},
		{
			Name:       "http_request_duration_seconds",
			Query:      `histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))`,
			MetricType: healthDomain.MetricTypeHistogram,
			Unit:       "seconds",
			Labels:     map[string]string{"component": "api"},
			Threshold: &healthDomain.ThresholdConfig{
				WarningThreshold:  1.0,
				CriticalThreshold: 5.0,
				ComparisonOperator: ">",
				EvaluationWindow:  "5m",
				AlertOnBreach:     true,
			},
		},
		{
			Name:       "http_requests_per_second",
			Query:      `rate(http_requests_total[5m])`,
			MetricType: healthDomain.MetricTypeCounter,
			Unit:       "requests/sec",
			Labels:     map[string]string{"component": "api"},
		},
		{
			Name:       "http_error_rate",
			Query:      `rate(http_requests_total{status=~"5.."}[5m]) / rate(http_requests_total[5m]) * 100`,
			MetricType: healthDomain.MetricTypeGauge,
			Unit:       "percent",
			Labels:     map[string]string{"component": "api"},
			Threshold: &healthDomain.ThresholdConfig{
				WarningThreshold:  5.0,
				CriticalThreshold: 10.0,
				ComparisonOperator: ">",
				EvaluationWindow:  "5m",
				AlertOnBreach:     true,
			},
		},
		{
			Name:       "database_connections_active",
			Query:      `pg_stat_activity_count`,
			MetricType: healthDomain.MetricTypeGauge,
			Unit:       "connections",
			Labels:     map[string]string{"component": "database"},
			Threshold: &healthDomain.ThresholdConfig{
				WarningThreshold:  80.0,
				CriticalThreshold: 95.0,
				ComparisonOperator: ">",
				EvaluationWindow:  "5m",
				AlertOnBreach:     true,
			},
		},
		{
			Name:       "database_query_duration_seconds",
			Query:      `pg_stat_activity_max_tx_duration`,
			MetricType: healthDomain.MetricTypeGauge,
			Unit:       "seconds",
			Labels:     map[string]string{"component": "database"},
			Threshold: &healthDomain.ThresholdConfig{
				WarningThreshold:  30.0,
				CriticalThreshold: 300.0,
				ComparisonOperator: ">",
				EvaluationWindow:  "5m",
				AlertOnBreach:     true,
			},
		},
		{
			Name:       "go_goroutines",
			Query:      `go_goroutines`,
			MetricType: healthDomain.MetricTypeGauge,
			Unit:       "goroutines",
			Labels:     map[string]string{"component": "runtime"},
			Threshold: &healthDomain.ThresholdConfig{
				WarningThreshold:  1000.0,
				CriticalThreshold: 5000.0,
				ComparisonOperator: ">",
				EvaluationWindow:  "5m",
				AlertOnBreach:     true,
			},
		},
		{
			Name:       "go_gc_duration_seconds",
			Query:      `rate(go_gc_duration_seconds_sum[5m]) / rate(go_gc_duration_seconds_count[5m])`,
			MetricType: healthDomain.MetricTypeGauge,
			Unit:       "seconds",
			Labels:     map[string]string{"component": "runtime"},
			Threshold: &healthDomain.ThresholdConfig{
				WarningThreshold:  0.1,
				CriticalThreshold: 0.5,
				ComparisonOperator: ">",
				EvaluationWindow:  "5m",
				AlertOnBreach:     true,
			},
		},
	}
}

// getServiceQueries returns service-specific queries
func (mc *MetricsCollector) getServiceQueries(serviceName string) []MetricQuery {
	baseQueries := []MetricQuery{
		{
			Name:        "service_up",
			Query:       fmt.Sprintf(`up{job="%s"}`, serviceName),
			MetricType:  healthDomain.MetricTypeUptime,
			Unit:        "boolean",
			ServiceName: serviceName,
			Labels:      map[string]string{"component": "availability"},
			Threshold: &healthDomain.ThresholdConfig{
				WarningThreshold:  0.9,
				CriticalThreshold: 0.5,
				ComparisonOperator: "<",
				EvaluationWindow:  "5m",
				AlertOnBreach:     true,
			},
		},
		{
			Name:        "service_response_time",
			Query:       fmt.Sprintf(`histogram_quantile(0.95, rate(http_request_duration_seconds_bucket{job="%s"}[5m]))`, serviceName),
			MetricType:  healthDomain.MetricTypeLatency,
			Unit:        "seconds",
			ServiceName: serviceName,
			Labels:      map[string]string{"component": "performance"},
		},
		{
			Name:        "service_error_rate",
			Query:       fmt.Sprintf(`rate(http_requests_total{job="%s",status=~"5.."}[5m]) / rate(http_requests_total{job="%s"}[5m]) * 100`, serviceName, serviceName),
			MetricType:  healthDomain.MetricTypeError,
			Unit:        "percent",
			ServiceName: serviceName,
			Labels:      map[string]string{"component": "reliability"},
		},
		{
			Name:        "service_throughput",
			Query:       fmt.Sprintf(`rate(http_requests_total{job="%s"}[5m])`, serviceName),
			MetricType:  healthDomain.MetricTypeThroughput,
			Unit:        "requests/sec",
			ServiceName: serviceName,
			Labels:      map[string]string{"component": "performance"},
		},
	}

	return baseQueries
}

// GetMetricHistory retrieves historical metric data from Prometheus
func (mc *MetricsCollector) GetMetricHistory(ctx context.Context, serviceName, metricName string, start, end time.Time, step time.Duration) ([]*MetricDataPoint, error) {
	// Find the appropriate query for the metric
	var query string
	queries := mc.getDefaultQueries()
	if serviceName != "" {
		queries = append(queries, mc.getServiceQueries(serviceName)...)
	}

	for _, q := range queries {
		if q.Name == metricName && (serviceName == "" || q.ServiceName == serviceName) {
			query = q.Query
			break
		}
	}

	if query == "" {
		return nil, fmt.Errorf("metric query not found: %s", metricName)
	}

	// Execute range query
	matrix, err := mc.QueryRange(ctx, query, start, end, step)
	if err != nil {
		return nil, err
	}

	// Convert to metric data points
	var dataPoints []*MetricDataPoint
	for _, series := range matrix {
		for _, value := range series.Values {
			// Determine status based on value (simplified)
			status := healthDomain.HealthStatusHealthy
			if float64(value.Value) > 80 { // Example threshold
				status = healthDomain.HealthStatusWarning
			}
			if float64(value.Value) > 95 {
				status = healthDomain.HealthStatusCritical
			}

			dataPoint := &MetricDataPoint{
				Timestamp:      value.Timestamp.Time(),
				Value:          float64(value.Value),
				Status:         status,
				TrendDirection: "stable", // Would need additional logic to calculate trend
			}
			dataPoints = append(dataPoints, dataPoint)
		}
	}

	return dataPoints, nil
}

// CheckPrometheusHealth verifies Prometheus connectivity and health
func (mc *MetricsCollector) CheckPrometheusHealth(ctx context.Context) error {
	// Query Prometheus targets
	targets, err := mc.client.Targets(ctx)
	if err != nil {
		return fmt.Errorf("failed to query Prometheus targets: %w", err)
	}

	if len(targets.Active) == 0 {
		return fmt.Errorf("no active Prometheus targets found")
	}

	// Test a simple query
	_, err = mc.QueryInstant(ctx, "up")
	if err != nil {
		return fmt.Errorf("Prometheus query test failed: %w", err)
	}

	mc.logger.Info("Prometheus health check passed",
		"active_targets", len(targets.Active),
		"dropped_targets", len(targets.Dropped))

	return nil
}

// GetAvailableMetrics returns a list of available metrics from Prometheus
func (mc *MetricsCollector) GetAvailableMetrics(ctx context.Context) ([]string, error) {
	labelValues, _, err := mc.client.LabelValues(ctx, "__name__", nil, time.Now().Add(-time.Hour), time.Now())
	if err != nil {
		return nil, fmt.Errorf("failed to get metric names: %w", err)
	}

	var metrics []string
	for _, value := range labelValues {
		metrics = append(metrics, string(value))
	}

	return metrics, nil
}

// MetricDataPoint represents a single data point in metric history
type MetricDataPoint struct {
	Timestamp      time.Time               `json:"timestamp"`
	Value          float64                 `json:"value"`
	Status         healthDomain.HealthStatus     `json:"status"`
	TrendDirection string                  `json:"trend_direction"`
}