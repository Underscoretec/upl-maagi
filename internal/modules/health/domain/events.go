package domain

import (
	"maagi/internal/shared/domain"
)

// Health metric domain events

// HealthMetricRecordedEvent is emitted when a new health metric is recorded
type HealthMetricRecordedEvent struct {
	domain.BaseDomainEvent
	ServiceName string  `json:"service_name"`
	MetricName  string  `json:"metric_name"`
	Value       float64 `json:"value"`
	Status      string  `json:"status"`
}

// NewHealthMetricRecordedEvent creates a new health metric recorded event
func NewHealthMetricRecordedEvent(
	metricID domain.ID,
	serviceName, metricName string,
	value float64,
	status HealthStatus,
	tenantID, userID domain.ID,
) *HealthMetricRecordedEvent {
	event := &HealthMetricRecordedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"health_metric.recorded",
			metricID,
			"health_metric",
			userID,
			tenantID,
		),
		ServiceName: serviceName,
		MetricName:  metricName,
		Value:       value,
		Status:      string(status),
	}

	event.Payload["service_name"] = serviceName
	event.Payload["metric_name"] = metricName
	event.Payload["value"] = value
	event.Payload["status"] = string(status)

	return event
}

// HealthThresholdBreachedEvent is emitted when a metric breaches its threshold
type HealthThresholdBreachedEvent struct {
	domain.BaseDomainEvent
	ServiceName       string  `json:"service_name"`
	MetricName        string  `json:"metric_name"`
	Value             float64 `json:"value"`
	ThresholdValue    float64 `json:"threshold_value"`
	PreviousStatus    string  `json:"previous_status"`
	NewStatus         string  `json:"new_status"`
}

// NewHealthThresholdBreachedEvent creates a new threshold breached event
func NewHealthThresholdBreachedEvent(
	metricID domain.ID,
	serviceName, metricName string,
	value, thresholdValue float64,
	previousStatus, newStatus string,
	tenantID, userID domain.ID,
) *HealthThresholdBreachedEvent {
	event := &HealthThresholdBreachedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"health_metric.threshold_breached",
			metricID,
			"health_metric",
			userID,
			tenantID,
		),
		ServiceName:    serviceName,
		MetricName:     metricName,
		Value:          value,
		ThresholdValue: thresholdValue,
		PreviousStatus: previousStatus,
		NewStatus:      newStatus,
	}

	event.Payload["service_name"] = serviceName
	event.Payload["metric_name"] = metricName
	event.Payload["value"] = value
	event.Payload["threshold_value"] = thresholdValue
	event.Payload["previous_status"] = previousStatus
	event.Payload["new_status"] = newStatus
	event.Payload["severity"] = "alert"

	return event
}

// HealthMetricRecoveredEvent is emitted when a metric recovers from an unhealthy state
type HealthMetricRecoveredEvent struct {
	domain.BaseDomainEvent
	ServiceName    string  `json:"service_name"`
	MetricName     string  `json:"metric_name"`
	Value          float64 `json:"value"`
	PreviousStatus string  `json:"previous_status"`
}

// NewHealthMetricRecoveredEvent creates a new metric recovered event
func NewHealthMetricRecoveredEvent(
	metricID domain.ID,
	serviceName, metricName string,
	value float64,
	previousStatus string,
	tenantID, userID domain.ID,
) *HealthMetricRecoveredEvent {
	event := &HealthMetricRecoveredEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"health_metric.recovered",
			metricID,
			"health_metric",
			userID,
			tenantID,
		),
		ServiceName:    serviceName,
		MetricName:     metricName,
		Value:          value,
		PreviousStatus: previousStatus,
	}

	event.Payload["service_name"] = serviceName
	event.Payload["metric_name"] = metricName
	event.Payload["value"] = value
	event.Payload["previous_status"] = previousStatus
	event.Payload["new_status"] = "healthy"
	event.Payload["severity"] = "recovery"

	return event
}

// ServiceHealthUpdatedEvent is emitted when overall service health is updated
type ServiceHealthUpdatedEvent struct {
	domain.BaseDomainEvent
	ServiceName   string  `json:"service_name"`
	OverallStatus string  `json:"overall_status"`
	HealthScore   float64 `json:"health_score"`
	ChecksTotal   int     `json:"checks_total"`
	ChecksPassing int     `json:"checks_passing"`
}

// NewServiceHealthUpdatedEvent creates a new service health updated event
func NewServiceHealthUpdatedEvent(
	snapshotID domain.ID,
	serviceName, overallStatus string,
	healthScore float64,
	checksTotal, checksPassing int,
	tenantID, userID domain.ID,
) *ServiceHealthUpdatedEvent {
	event := &ServiceHealthUpdatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"service_health.updated",
			snapshotID,
			"service_health_snapshot",
			userID,
			tenantID,
		),
		ServiceName:   serviceName,
		OverallStatus: overallStatus,
		HealthScore:   healthScore,
		ChecksTotal:   checksTotal,
		ChecksPassing: checksPassing,
	}

	event.Payload["service_name"] = serviceName
	event.Payload["overall_status"] = overallStatus
	event.Payload["health_score"] = healthScore
	event.Payload["checks_total"] = checksTotal
	event.Payload["checks_passing"] = checksPassing
	event.Payload["checks_failing"] = checksTotal - checksPassing

	return event
}

// SystemHealthAlertEvent is emitted when system-wide health alerts are triggered
type SystemHealthAlertEvent struct {
	domain.BaseDomainEvent
	AlertLevel      string   `json:"alert_level"`      // warning, critical
	AffectedServices []string `json:"affected_services"`
	AlertMessage    string   `json:"alert_message"`
	MetricsCount    int      `json:"metrics_count"`
}

// NewSystemHealthAlertEvent creates a new system health alert event
func NewSystemHealthAlertEvent(
	alertLevel string,
	affectedServices []string,
	alertMessage string,
	metricsCount int,
	tenantID, userID domain.ID,
) *SystemHealthAlertEvent {
	event := &SystemHealthAlertEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"system_health.alert",
			domain.NewID(), // Generate new ID for alert
			"system_health",
			userID,
			tenantID,
		),
		AlertLevel:       alertLevel,
		AffectedServices: affectedServices,
		AlertMessage:     alertMessage,
		MetricsCount:     metricsCount,
	}

	event.Payload["alert_level"] = alertLevel
	event.Payload["affected_services"] = affectedServices
	event.Payload["alert_message"] = alertMessage
	event.Payload["metrics_count"] = metricsCount
	event.Payload["requires_notification"] = true

	return event
}

// HealthCheckCompletedEvent is emitted when a health check cycle completes
type HealthCheckCompletedEvent struct {
	domain.BaseDomainEvent
	CheckType        string `json:"check_type"`        // full_system, service_specific, dependency_check
	ServicesChecked  int    `json:"services_checked"`
	HealthyServices  int    `json:"healthy_services"`
	UnhealthyServices int   `json:"unhealthy_services"`
	CheckDuration    int64  `json:"check_duration_ms"`
}

// NewHealthCheckCompletedEvent creates a new health check completed event
func NewHealthCheckCompletedEvent(
	checkType string,
	servicesChecked, healthyServices, unhealthyServices int,
	checkDurationMs int64,
	tenantID, userID domain.ID,
) *HealthCheckCompletedEvent {
	event := &HealthCheckCompletedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"health_check.completed",
			domain.NewID(),
			"health_check",
			userID,
			tenantID,
		),
		CheckType:         checkType,
		ServicesChecked:   servicesChecked,
		HealthyServices:   healthyServices,
		UnhealthyServices: unhealthyServices,
		CheckDuration:     checkDurationMs,
	}

	event.Payload["check_type"] = checkType
	event.Payload["services_checked"] = servicesChecked
	event.Payload["healthy_services"] = healthyServices
	event.Payload["unhealthy_services"] = unhealthyServices
	event.Payload["check_duration_ms"] = checkDurationMs
	event.Payload["success_rate"] = float64(healthyServices) / float64(servicesChecked) * 100

	return event
}

// HealthDashboardAccessedEvent is emitted when the health dashboard is accessed
type HealthDashboardAccessedEvent struct {
	domain.BaseDomainEvent
	AccessType    string `json:"access_type"`    // dashboard_view, api_access, export
	UserRole      string `json:"user_role"`
	IPAddress     string `json:"ip_address"`
	RequestedData string `json:"requested_data"` // services, metrics, alerts, reports
}

// NewHealthDashboardAccessedEvent creates a new dashboard accessed event
func NewHealthDashboardAccessedEvent(
	accessType, userRole, ipAddress, requestedData string,
	tenantID, userID domain.ID,
) *HealthDashboardAccessedEvent {
	event := &HealthDashboardAccessedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"health_dashboard.accessed",
			domain.NewID(),
			"health_dashboard",
			userID,
			tenantID,
		),
		AccessType:    accessType,
		UserRole:      userRole,
		IPAddress:     ipAddress,
		RequestedData: requestedData,
	}

	event.Payload["access_type"] = accessType
	event.Payload["user_role"] = userRole
	event.Payload["ip_address"] = ipAddress
	event.Payload["requested_data"] = requestedData

	return event
}