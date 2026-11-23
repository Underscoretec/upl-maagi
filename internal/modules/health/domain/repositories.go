package domain

import (
	"context"
	"time"

	"maagi/internal/shared/domain"
)

// HealthMetricRepository defines the interface for health metric persistence
type HealthMetricRepository interface {
	// Basic CRUD operations
	Save(ctx context.Context, metric *HealthMetric) error
	FindByID(ctx context.Context, id domain.ID) (*HealthMetric, error)
	Delete(ctx context.Context, id domain.ID) error

	// Query operations
	FindByService(ctx context.Context, serviceName string, tenantID domain.ID) ([]*HealthMetric, error)
	FindByServiceAndMetric(ctx context.Context, serviceName, metricName string, tenantID domain.ID) ([]*HealthMetric, error)
	FindByTimeRange(ctx context.Context, serviceName string, startTime, endTime time.Time, tenantID domain.ID) ([]*HealthMetric, error)
	FindByStatus(ctx context.Context, status HealthStatus, tenantID domain.ID) ([]*HealthMetric, error)
	FindByThresholdBreach(ctx context.Context, tenantID domain.ID) ([]*HealthMetric, error)

	// Aggregation operations
	GetLatestMetrics(ctx context.Context, serviceName string, tenantID domain.ID) ([]*HealthMetric, error)
	GetMetricAggregates(ctx context.Context, serviceName, metricName string, aggregationType string, window time.Duration, tenantID domain.ID) (*MetricAggregate, error)
	GetServiceMetricsSummary(ctx context.Context, serviceName string, tenantID domain.ID) (*ServiceMetricsSummary, error)

	// Cleanup operations
	DeleteOldMetrics(ctx context.Context, retentionPeriod time.Duration, tenantID domain.ID) (int64, error)
	ArchiveMetrics(ctx context.Context, beforeDate time.Time, tenantID domain.ID) (int64, error)

	// Bulk operations
	SaveBatch(ctx context.Context, metrics []*HealthMetric) error
	FindBatch(ctx context.Context, filter MetricFilter) ([]*HealthMetric, error)

	// Analytics operations
	GetMetricTrends(ctx context.Context, serviceName, metricName string, period time.Duration, tenantID domain.ID) ([]*MetricTrend, error)
	GetTopUnhealthyServices(ctx context.Context, limit int, tenantID domain.ID) ([]*ServiceHealthSummary, error)
}

// ServiceHealthSnapshotRepository defines the interface for service health snapshot persistence
type ServiceHealthSnapshotRepository interface {
	// Basic CRUD operations
	Save(ctx context.Context, snapshot *ServiceHealthSnapshot) error
	FindByID(ctx context.Context, id domain.ID) (*ServiceHealthSnapshot, error)
	Delete(ctx context.Context, id domain.ID) error

	// Query operations
	FindByService(ctx context.Context, serviceName string, tenantID domain.ID) ([]*ServiceHealthSnapshot, error)
	FindLatestByService(ctx context.Context, serviceName string, tenantID domain.ID) (*ServiceHealthSnapshot, error)
	FindByTimeRange(ctx context.Context, startTime, endTime time.Time, tenantID domain.ID) ([]*ServiceHealthSnapshot, error)
	FindByStatus(ctx context.Context, status HealthStatus, tenantID domain.ID) ([]*ServiceHealthSnapshot, error)

	// System overview operations
	GetSystemHealthOverview(ctx context.Context, tenantID domain.ID) (*SystemHealthOverview, error)
	GetServicesWithActiveAlerts(ctx context.Context, tenantID domain.ID) ([]*ServiceHealthSnapshot, error)
	GetServiceHealthHistory(ctx context.Context, serviceName string, hours int, tenantID domain.ID) ([]*ServiceHealthSnapshot, error)

	// Cleanup operations
	DeleteOldSnapshots(ctx context.Context, retentionPeriod time.Duration, tenantID domain.ID) (int64, error)
}

// HealthAggregationRepository defines interfaces for pre-computed health aggregations
type HealthAggregationRepository interface {
	// Service-level aggregations
	GetServiceHealthTrends(ctx context.Context, serviceName string, period time.Duration, tenantID domain.ID) ([]*ServiceHealthTrend, error)
	GetServiceAvailability(ctx context.Context, serviceName string, period time.Duration, tenantID domain.ID) (*ServiceAvailability, error)

	// System-level aggregations
	GetSystemHealthScore(ctx context.Context, tenantID domain.ID) (*SystemHealthScore, error)
	GetSystemMetricsSummary(ctx context.Context, tenantID domain.ID) (*SystemMetricsSummary, error)
	GetCriticalServicesList(ctx context.Context, tenantID domain.ID) ([]*CriticalServiceInfo, error)

	// Performance aggregations
	GetResponseTimeMetrics(ctx context.Context, serviceName string, period time.Duration, tenantID domain.ID) (*ResponseTimeMetrics, error)
	GetErrorRateMetrics(ctx context.Context, serviceName string, period time.Duration, tenantID domain.ID) (*ErrorRateMetrics, error)
	GetThroughputMetrics(ctx context.Context, serviceName string, period time.Duration, tenantID domain.ID) (*ThroughputMetrics, error)
}

// Supporting types for repository operations

// MetricFilter defines filtering criteria for health metrics
type MetricFilter struct {
	ServiceNames   []string      `json:"service_names"`
	MetricNames    []string      `json:"metric_names"`
	MetricTypes    []MetricType  `json:"metric_types"`
	Statuses       []HealthStatus `json:"statuses"`
	Severities     []Severity    `json:"severities"`
	StartTime      *time.Time    `json:"start_time"`
	EndTime        *time.Time    `json:"end_time"`
	Labels         MetricLabels  `json:"labels"`
	Limit          int           `json:"limit"`
	Offset         int           `json:"offset"`
	OrderBy        string        `json:"order_by"`
	OrderDirection string        `json:"order_direction"` // ASC, DESC
}

// MetricAggregate represents aggregated metric data
type MetricAggregate struct {
	ServiceName   string    `json:"service_name"`
	MetricName    string    `json:"metric_name"`
	AggregationType string  `json:"aggregation_type"` // avg, sum, min, max, count
	Value         float64   `json:"value"`
	Count         int64     `json:"count"`
	StartTime     time.Time `json:"start_time"`
	EndTime       time.Time `json:"end_time"`
}

// ServiceMetricsSummary provides a summary of all metrics for a service
type ServiceMetricsSummary struct {
	ServiceName     string    `json:"service_name"`
	TotalMetrics    int       `json:"total_metrics"`
	HealthyMetrics  int       `json:"healthy_metrics"`
	WarningMetrics  int       `json:"warning_metrics"`
	CriticalMetrics int       `json:"critical_metrics"`
	LastUpdated     time.Time `json:"last_updated"`
	AvgHealthScore  float64   `json:"avg_health_score"`
}

// MetricTrend represents trend data for a specific metric
type MetricTrend struct {
	Timestamp     time.Time `json:"timestamp"`
	Value         float64   `json:"value"`
	Status        HealthStatus `json:"status"`
	TrendDirection string   `json:"trend_direction"` // up, down, stable
}

// ServiceHealthSummary provides summary information about service health
type ServiceHealthSummary struct {
	ServiceName        string       `json:"service_name"`
	CurrentStatus      HealthStatus `json:"current_status"`
	HealthScore        float64      `json:"health_score"`
	ActiveAlertsCount  int          `json:"active_alerts_count"`
	CriticalIssuesCount int         `json:"critical_issues_count"`
	LastHealthCheck    time.Time    `json:"last_health_check"`
	UptimePercentage   float64      `json:"uptime_percentage"`
}

// SystemHealthOverview provides a system-wide health overview
type SystemHealthOverview struct {
	TotalServices      int                    `json:"total_services"`
	HealthyServices    int                    `json:"healthy_services"`
	WarningServices    int                    `json:"warning_services"`
	CriticalServices   int                    `json:"critical_services"`
	UnknownServices    int                    `json:"unknown_services"`
	OverallHealthScore float64                `json:"overall_health_score"`
	ActiveAlerts       int                    `json:"active_alerts"`
	LastUpdated        time.Time              `json:"last_updated"`
	ServiceSummaries   []*ServiceHealthSummary `json:"service_summaries"`
}

// ServiceHealthTrend represents health trend data for a service over time
type ServiceHealthTrend struct {
	Timestamp      time.Time `json:"timestamp"`
	HealthScore    float64   `json:"health_score"`
	Status         HealthStatus `json:"status"`
	AlertsCount    int       `json:"alerts_count"`
	ResponseTime   float64   `json:"response_time_ms"`
}

// ServiceAvailability contains availability metrics for a service
type ServiceAvailability struct {
	ServiceName         string    `json:"service_name"`
	UptimePercentage    float64   `json:"uptime_percentage"`
	TotalUptime         time.Duration `json:"total_uptime"`
	TotalDowntime       time.Duration `json:"total_downtime"`
	IncidentCount       int       `json:"incident_count"`
	MTTR                time.Duration `json:"mttr"` // Mean Time To Recovery
	MTBF                time.Duration `json:"mtbf"` // Mean Time Between Failures
	Period              time.Duration `json:"period"`
	StartTime           time.Time `json:"start_time"`
	EndTime             time.Time `json:"end_time"`
}

// SystemHealthScore represents the overall system health score
type SystemHealthScore struct {
	Score               float64   `json:"score"`
	Grade               string    `json:"grade"` // A, B, C, D, F
	ComponentScores     map[string]float64 `json:"component_scores"`
	CriticalIssuesCount int       `json:"critical_issues_count"`
	Recommendations     []string  `json:"recommendations"`
	LastCalculated      time.Time `json:"last_calculated"`
}

// SystemMetricsSummary provides aggregate metrics across the entire system
type SystemMetricsSummary struct {
	TotalMetrics        int       `json:"total_metrics"`
	HealthyMetrics      int       `json:"healthy_metrics"`
	WarningMetrics      int       `json:"warning_metrics"`
	CriticalMetrics     int       `json:"critical_metrics"`
	AvgResponseTime     float64   `json:"avg_response_time_ms"`
	OverallErrorRate    float64   `json:"overall_error_rate"`
	TotalRequestsPerSec float64   `json:"total_requests_per_sec"`
	LastUpdated         time.Time `json:"last_updated"`
}

// CriticalServiceInfo contains information about services in critical state
type CriticalServiceInfo struct {
	ServiceName     string    `json:"service_name"`
	CriticalSince   time.Time `json:"critical_since"`
	IssuesCount     int       `json:"issues_count"`
	LastResponse    time.Time `json:"last_response"`
	ErrorMessage    string    `json:"error_message"`
	AffectedUsers   int       `json:"affected_users"`
	BusinessImpact  string    `json:"business_impact"`
}

// Performance metric types
type ResponseTimeMetrics struct {
	ServiceName    string    `json:"service_name"`
	AvgResponseTime float64  `json:"avg_response_time_ms"`
	MinResponseTime float64  `json:"min_response_time_ms"`
	MaxResponseTime float64  `json:"max_response_time_ms"`
	P50ResponseTime float64  `json:"p50_response_time_ms"`
	P95ResponseTime float64  `json:"p95_response_time_ms"`
	P99ResponseTime float64  `json:"p99_response_time_ms"`
	SampleCount     int64    `json:"sample_count"`
	Period          time.Duration `json:"period"`
}

type ErrorRateMetrics struct {
	ServiceName      string    `json:"service_name"`
	ErrorRate        float64   `json:"error_rate"`
	TotalRequests    int64     `json:"total_requests"`
	FailedRequests   int64     `json:"failed_requests"`
	ErrorsByType     map[string]int64 `json:"errors_by_type"`
	Period           time.Duration `json:"period"`
}

type ThroughputMetrics struct {
	ServiceName      string    `json:"service_name"`
	RequestsPerSecond float64  `json:"requests_per_second"`
	TotalRequests    int64     `json:"total_requests"`
	PeakRPS          float64   `json:"peak_rps"`
	MinRPS           float64   `json:"min_rps"`
	Period           time.Duration `json:"period"`
}