package domain

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"maagi/internal/shared/domain"
)

// HealthMetric represents a single health measurement point in the system
type HealthMetric struct {
	domain.AggregateRoot
	ServiceName     string           `json:"service_name"`
	MetricType      MetricType       `json:"metric_type"`
	MetricName      string           `json:"metric_name"`
	Value           float64          `json:"value"`
	Unit            string           `json:"unit"`
	Labels          MetricLabels     `json:"labels"`
	Timestamp       time.Time        `json:"timestamp"`
	Severity        Severity         `json:"severity"`
	Threshold       *ThresholdConfig `json:"threshold,omitempty"`
	Status          HealthStatus     `json:"status"`
	Message         string           `json:"message"`
	Details         MetricDetails    `json:"details"`
	RetentionPeriod time.Duration    `json:"retention_period"` // 90 days default
}

// TableName overrides the table name used by HealthMetric to include schema
func (HealthMetric) TableName() string {
	return domain.GetTableName("health.health_metrics", "health_metrics")
}

// MetricType represents different types of health metrics
type MetricType string

const (
	MetricTypeCounter    MetricType = "counter"
	MetricTypeGauge      MetricType = "gauge"
	MetricTypeHistogram  MetricType = "histogram"
	MetricTypeSummary    MetricType = "summary"
	MetricTypeUptime     MetricType = "uptime"
	MetricTypeLatency    MetricType = "latency"
	MetricTypeError      MetricType = "error_rate"
	MetricTypeThroughput MetricType = "throughput"
)

// Severity represents the severity level of a metric
type Severity string

const (
	SeverityInfo     Severity = "info"
	SeverityWarning  Severity = "warning"
	SeverityCritical Severity = "critical"
	SeverityError    Severity = "error"
)

// HealthStatus represents the health status based on metric evaluation
type HealthStatus string

const (
	HealthStatusHealthy  HealthStatus = "healthy"
	HealthStatusWarning  HealthStatus = "warning"
	HealthStatusCritical HealthStatus = "critical"
	HealthStatusUnknown  HealthStatus = "unknown"
	HealthStatusDegraded HealthStatus = "degraded"
)

// ThresholdConfig defines alerting thresholds for a metric
type ThresholdConfig struct {
	WarningThreshold   float64 `json:"warning_threshold"`
	CriticalThreshold  float64 `json:"critical_threshold"`
	ComparisonOperator string  `json:"comparison_operator"` // >, <, >=, <=, ==, !=
	EvaluationWindow   string  `json:"evaluation_window"`   // duration string like "5m", "1h"
	AlertOnBreach      bool    `json:"alert_on_breach"`
}

// MetricLabels represents key-value labels for metrics (similar to Prometheus labels)
type MetricLabels map[string]string

// MetricDetails contains additional metadata and context for a metric
type MetricDetails struct {
	Source      string                 `json:"source"`      // source of the metric (e.g., "prometheus", "direct")
	Module      string                 `json:"module"`      // MAAGI module name
	Component   string                 `json:"component"`   // specific component within module
	Environment string                 `json:"environment"` // dev, staging, production
	Region      string                 `json:"region,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	Tags        []string               `json:"tags,omitempty"`
}

// ServiceHealthSnapshot represents the overall health of a service at a point in time
type ServiceHealthSnapshot struct {
	domain.AggregateRoot
	ServiceName        string                    `json:"service_name"`
	OverallStatus      HealthStatus              `json:"overall_status"`
	HealthScore        float64                   `json:"health_score"` // 0-100
	ChecksTotal        int                       `json:"checks_total"`
	ChecksPassing      int                       `json:"checks_passing"`
	ChecksWarning      int                       `json:"checks_warning"`
	ChecksCritical     int                       `json:"checks_critical"`
	Uptime             time.Duration             `json:"uptime"`
	LastHealthCheck    time.Time                 `json:"last_health_check"`
	ComponentStatuses  []ComponentHealthStatus   `json:"component_statuses"`
	AlertsActive       []ActiveAlert             `json:"alerts_active"`
	PerformanceMetrics ServicePerformanceMetrics `json:"performance_metrics"`
	Dependencies       []DependencyStatus        `json:"dependencies"`
}

// TableName overrides the table name used by ServiceHealthSnapshot
func (ServiceHealthSnapshot) TableName() string {
	return domain.GetTableName("health.service_health_snapshots", "service_health_snapshots")
}

// ComponentHealthStatus represents the health of a specific component
type ComponentHealthStatus struct {
	ComponentName string          `json:"component_name"`
	Status        HealthStatus    `json:"status"`
	LastChecked   time.Time       `json:"last_checked"`
	Message       string          `json:"message,omitempty"`
	Metrics       []MetricSummary `json:"metrics,omitempty"`
}

// ActiveAlert represents an active alert for a service
type ActiveAlert struct {
	AlertID     string    `json:"alert_id"`
	MetricName  string    `json:"metric_name"`
	Severity    Severity  `json:"severity"`
	Message     string    `json:"message"`
	TriggeredAt time.Time `json:"triggered_at"`
	Value       float64   `json:"value"`
	Threshold   float64   `json:"threshold"`
}

// ServicePerformanceMetrics contains key performance indicators
type ServicePerformanceMetrics struct {
	AverageResponseTime time.Duration `json:"average_response_time"`
	RequestsPerSecond   float64       `json:"requests_per_second"`
	ErrorRate           float64       `json:"error_rate"`
	CPUUsage            float64       `json:"cpu_usage"`
	MemoryUsage         float64       `json:"memory_usage"`
	DiskUsage           float64       `json:"disk_usage"`
}

// DependencyStatus represents the status of an external dependency
type DependencyStatus struct {
	DependencyName string        `json:"dependency_name"`
	Type           string        `json:"type"` // database, api, queue, cache
	Status         HealthStatus  `json:"status"`
	ResponseTime   time.Duration `json:"response_time"`
	LastChecked    time.Time     `json:"last_checked"`
	ErrorMessage   string        `json:"error_message,omitempty"`
}

// MetricSummary provides a condensed view of a metric
type MetricSummary struct {
	MetricName string       `json:"metric_name"`
	Value      float64      `json:"value"`
	Unit       string       `json:"unit"`
	Status     HealthStatus `json:"status"`
	Timestamp  time.Time    `json:"timestamp"`
}

// NewHealthMetric creates a new health metric
func NewHealthMetric(
	serviceName, metricName string,
	metricType MetricType,
	value float64,
	unit string,
	tenantID, createdBy domain.ID,
) (*HealthMetric, error) {
	if serviceName == "" {
		return nil, domain.NewValidationError("service_name", "service name is required")
	}
	if metricName == "" {
		return nil, domain.NewValidationError("metric_name", "metric name is required")
	}

	metric := &HealthMetric{
		AggregateRoot:   domain.NewAggregateRoot(domain.NewID(), tenantID, createdBy),
		ServiceName:     serviceName,
		MetricType:      metricType,
		MetricName:      metricName,
		Value:           value,
		Unit:            unit,
		Labels:          make(MetricLabels),
		Timestamp:       time.Now().UTC(),
		Severity:        SeverityInfo,
		Status:          HealthStatusHealthy,
		Details:         MetricDetails{},
		RetentionPeriod: 90 * 24 * time.Hour, // 90 days
	}

	// Emit domain event
	metric.AddEvent(NewHealthMetricRecordedEvent(
		metric.ID,
		metric.ServiceName,
		metric.MetricName,
		metric.Value,
		metric.Status,
		metric.TenantID,
		createdBy,
	))

	return metric, nil
}

// NewServiceHealthSnapshot creates a new service health snapshot
func NewServiceHealthSnapshot(
	serviceName string,
	tenantID, createdBy domain.ID,
) (*ServiceHealthSnapshot, error) {
	if serviceName == "" {
		return nil, domain.NewValidationError("service_name", "service name is required")
	}

	snapshot := &ServiceHealthSnapshot{
		AggregateRoot:     domain.NewAggregateRoot(domain.NewID(), tenantID, createdBy),
		ServiceName:       serviceName,
		OverallStatus:     HealthStatusUnknown,
		HealthScore:       0,
		LastHealthCheck:   time.Now().UTC(),
		ComponentStatuses: make([]ComponentHealthStatus, 0),
		AlertsActive:      make([]ActiveAlert, 0),
		Dependencies:      make([]DependencyStatus, 0),
	}

	return snapshot, nil
}

// SetThreshold sets alerting thresholds for the metric
func (hm *HealthMetric) SetThreshold(threshold ThresholdConfig) error {
	if threshold.ComparisonOperator == "" {
		return domain.NewValidationError("comparison_operator", "comparison operator is required")
	}

	hm.Threshold = &threshold
	hm.UpdatedAt = time.Now().UTC()

	return nil
}

// AddLabel adds a label to the metric
func (hm *HealthMetric) AddLabel(key, value string) {
	if hm.Labels == nil {
		hm.Labels = make(MetricLabels)
	}
	hm.Labels[key] = value
	hm.UpdatedAt = time.Now().UTC()
}

// EvaluateThreshold evaluates the metric against its threshold and updates status
func (hm *HealthMetric) EvaluateThreshold() error {
	if hm.Threshold == nil {
		return nil
	}

	var breached bool
	var newStatus HealthStatus
	var newSeverity Severity

	switch hm.Threshold.ComparisonOperator {
	case ">":
		if hm.Value > hm.Threshold.CriticalThreshold {
			breached, newStatus, newSeverity = true, HealthStatusCritical, SeverityCritical
		} else if hm.Value > hm.Threshold.WarningThreshold {
			breached, newStatus, newSeverity = true, HealthStatusWarning, SeverityWarning
		}
	case "<":
		if hm.Value < hm.Threshold.CriticalThreshold {
			breached, newStatus, newSeverity = true, HealthStatusCritical, SeverityCritical
		} else if hm.Value < hm.Threshold.WarningThreshold {
			breached, newStatus, newSeverity = true, HealthStatusWarning, SeverityWarning
		}
	case ">=":
		if hm.Value >= hm.Threshold.CriticalThreshold {
			breached, newStatus, newSeverity = true, HealthStatusCritical, SeverityCritical
		} else if hm.Value >= hm.Threshold.WarningThreshold {
			breached, newStatus, newSeverity = true, HealthStatusWarning, SeverityWarning
		}
	case "<=":
		if hm.Value <= hm.Threshold.CriticalThreshold {
			breached, newStatus, newSeverity = true, HealthStatusCritical, SeverityCritical
		} else if hm.Value <= hm.Threshold.WarningThreshold {
			breached, newStatus, newSeverity = true, HealthStatusWarning, SeverityWarning
		}
	}

	if breached {
		oldStatus := hm.Status
		hm.Status = newStatus
		hm.Severity = newSeverity
		hm.UpdatedAt = time.Now().UTC()

		// Emit threshold breach event
		if hm.Threshold.AlertOnBreach {
			hm.AddEvent(NewHealthThresholdBreachedEvent(
				hm.ID,
				hm.ServiceName,
				hm.MetricName,
				hm.Value,
				hm.Threshold.CriticalThreshold,
				string(oldStatus),
				string(newStatus),
				hm.TenantID,
				hm.CreatedBy,
			))
		}
	} else {
		// Reset to healthy if no thresholds are breached
		if hm.Status != HealthStatusHealthy {
			oldStatus := hm.Status
			hm.Status = HealthStatusHealthy
			hm.Severity = SeverityInfo
			hm.UpdatedAt = time.Now().UTC()

			// Emit recovery event
			hm.AddEvent(NewHealthMetricRecoveredEvent(
				hm.ID,
				hm.ServiceName,
				hm.MetricName,
				hm.Value,
				string(oldStatus),
				hm.TenantID,
				hm.CreatedBy,
			))
		}
	}

	return nil
}

// UpdateServiceHealth calculates and updates the overall service health
func (shs *ServiceHealthSnapshot) UpdateServiceHealth(metrics []HealthMetric) error {
	if len(metrics) == 0 {
		shs.OverallStatus = HealthStatusUnknown
		shs.HealthScore = 0
		return nil
	}

	var healthyCount, warningCount, criticalCount int
	var totalScore float64

	// Count status types and calculate health score
	for _, metric := range metrics {
		switch metric.Status {
		case HealthStatusHealthy:
			healthyCount++
			totalScore += 100
		case HealthStatusWarning:
			warningCount++
			totalScore += 50
		case HealthStatusCritical:
			criticalCount++
			totalScore += 0
		case HealthStatusDegraded:
			warningCount++
			totalScore += 25
		default:
			totalScore += 0
		}
	}

	shs.ChecksTotal = len(metrics)
	shs.ChecksPassing = healthyCount
	shs.ChecksWarning = warningCount
	shs.ChecksCritical = criticalCount
	shs.HealthScore = totalScore / float64(len(metrics))

	// Determine overall status
	if criticalCount > 0 {
		shs.OverallStatus = HealthStatusCritical
	} else if warningCount > 0 {
		shs.OverallStatus = HealthStatusWarning
	} else if healthyCount == len(metrics) {
		shs.OverallStatus = HealthStatusHealthy
	} else {
		shs.OverallStatus = HealthStatusDegraded
	}

	shs.LastHealthCheck = time.Now().UTC()
	shs.UpdatedAt = time.Now().UTC()

	// Emit health status update event
	shs.AddEvent(NewServiceHealthUpdatedEvent(
		shs.ID,
		shs.ServiceName,
		string(shs.OverallStatus),
		shs.HealthScore,
		shs.ChecksTotal,
		shs.ChecksPassing,
		shs.TenantID,
		shs.CreatedBy,
	))

	return nil
}

// AddComponentStatus adds or updates a component health status
func (shs *ServiceHealthSnapshot) AddComponentStatus(componentName string, status HealthStatus, message string) {
	// Find existing component or create new one
	for i, component := range shs.ComponentStatuses {
		if component.ComponentName == componentName {
			shs.ComponentStatuses[i].Status = status
			shs.ComponentStatuses[i].Message = message
			shs.ComponentStatuses[i].LastChecked = time.Now().UTC()
			return
		}
	}

	// Add new component status
	shs.ComponentStatuses = append(shs.ComponentStatuses, ComponentHealthStatus{
		ComponentName: componentName,
		Status:        status,
		Message:       message,
		LastChecked:   time.Now().UTC(),
		Metrics:       make([]MetricSummary, 0),
	})

	shs.UpdatedAt = time.Now().UTC()
}

// AddActiveAlert adds an active alert to the service health snapshot
func (shs *ServiceHealthSnapshot) AddActiveAlert(alert ActiveAlert) {
	// Check if alert already exists
	for i, existing := range shs.AlertsActive {
		if existing.AlertID == alert.AlertID {
			shs.AlertsActive[i] = alert
			return
		}
	}

	// Add new alert
	shs.AlertsActive = append(shs.AlertsActive, alert)
	shs.UpdatedAt = time.Now().UTC()
}

// RemoveActiveAlert removes an active alert
func (shs *ServiceHealthSnapshot) RemoveActiveAlert(alertID string) {
	for i, alert := range shs.AlertsActive {
		if alert.AlertID == alertID {
			shs.AlertsActive = append(shs.AlertsActive[:i], shs.AlertsActive[i+1:]...)
			shs.UpdatedAt = time.Now().UTC()
			break
		}
	}
}

// GORM JSON scanning implementations
func (ml *MetricLabels) Scan(value interface{}) error {
	if value == nil {
		*ml = make(MetricLabels)
		return nil
	}

	if bytes, ok := value.([]byte); ok {
		return json.Unmarshal(bytes, ml)
	}

	return fmt.Errorf("cannot scan %T into MetricLabels", value)
}

func (ml MetricLabels) Value() (driver.Value, error) {
	return json.Marshal(ml)
}

func (md *MetricDetails) Scan(value interface{}) error {
	if value == nil {
		*md = MetricDetails{}
		return nil
	}

	if bytes, ok := value.([]byte); ok {
		return json.Unmarshal(bytes, md)
	}

	return fmt.Errorf("cannot scan %T into MetricDetails", value)
}

func (md MetricDetails) Value() (driver.Value, error) {
	return json.Marshal(md)
}

func (tc *ThresholdConfig) Scan(value interface{}) error {
	if value == nil {
		*tc = ThresholdConfig{}
		return nil
	}

	if bytes, ok := value.([]byte); ok {
		return json.Unmarshal(bytes, tc)
	}

	return fmt.Errorf("cannot scan %T into ThresholdConfig", value)
}

func (tc ThresholdConfig) Value() (driver.Value, error) {
	return json.Marshal(tc)
}

// ComponentHealthStatusList is a type alias for scanning/valuing slices from/to database
type ComponentHealthStatusList []ComponentHealthStatus

func (chs *ComponentHealthStatusList) Scan(value interface{}) error {
	if value == nil {
		*chs = make([]ComponentHealthStatus, 0)
		return nil
	}

	if bytes, ok := value.([]byte); ok {
		return json.Unmarshal(bytes, chs)
	}

	return fmt.Errorf("cannot scan %T into []ComponentHealthStatus", value)
}

func (chs ComponentHealthStatusList) Value() (driver.Value, error) {
	return json.Marshal(chs)
}

// ActiveAlertList is a type alias for scanning/valuing slices from/to database
type ActiveAlertList []ActiveAlert

func (aa *ActiveAlertList) Scan(value interface{}) error {
	if value == nil {
		*aa = make([]ActiveAlert, 0)
		return nil
	}

	if bytes, ok := value.([]byte); ok {
		return json.Unmarshal(bytes, aa)
	}

	return fmt.Errorf("cannot scan %T into []ActiveAlert", value)
}

func (aa ActiveAlertList) Value() (driver.Value, error) {
	return json.Marshal(aa)
}

func (spm *ServicePerformanceMetrics) Scan(value interface{}) error {
	if value == nil {
		*spm = ServicePerformanceMetrics{}
		return nil
	}

	if bytes, ok := value.([]byte); ok {
		return json.Unmarshal(bytes, spm)
	}

	return fmt.Errorf("cannot scan %T into ServicePerformanceMetrics", value)
}

func (spm ServicePerformanceMetrics) Value() (driver.Value, error) {
	return json.Marshal(spm)
}

// DependencyStatusList is a type alias for scanning/valuing slices from/to database
type DependencyStatusList []DependencyStatus

func (ds *DependencyStatusList) Scan(value interface{}) error {
	if value == nil {
		*ds = make([]DependencyStatus, 0)
		return nil
	}

	if bytes, ok := value.([]byte); ok {
		return json.Unmarshal(bytes, ds)
	}

	return fmt.Errorf("cannot scan %T into []DependencyStatus", value)
}

func (ds DependencyStatusList) Value() (driver.Value, error) {
	return json.Marshal(ds)
}
