package tests

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	healthDomain "maagi/internal/modules/health/domain"
	sharedDomain "maagi/internal/shared/domain"
)

func TestNewHealthMetric(t *testing.T) {
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	tests := []struct {
		name        string
		serviceName string
		metricName  string
		metricType  healthDomain.MetricType
		value       float64
		unit        string
		wantErr     bool
		errField    string
	}{
		{
			name:        "valid metric",
			serviceName: "api-server",
			metricName:  "cpu_usage",
			metricType:  healthDomain.MetricTypeGauge,
			value:       75.5,
			unit:        "percent",
			wantErr:     false,
		},
		{
			name:        "empty service name",
			serviceName: "",
			metricName:  "cpu_usage",
			metricType:  healthDomain.MetricTypeGauge,
			value:       75.5,
			unit:        "percent",
			wantErr:     true,
			errField:    "service_name",
		},
		{
			name:        "empty metric name",
			serviceName: "api-server",
			metricName:  "",
			metricType:  healthDomain.MetricTypeGauge,
			value:       75.5,
			unit:        "percent",
			wantErr:     true,
			errField:    "metric_name",
		},
		{
			name:        "zero value is valid",
			serviceName: "api-server",
			metricName:  "error_count",
			metricType:  healthDomain.MetricTypeCounter,
			value:       0,
			unit:        "count",
			wantErr:     false,
		},
		{
			name:        "negative value is valid",
			serviceName: "api-server",
			metricName:  "temperature_change",
			metricType:  healthDomain.MetricTypeGauge,
			value:       -5.5,
			unit:        "celsius",
			wantErr:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metric, err := healthDomain.NewHealthMetric(
				tt.serviceName,
				tt.metricName,
				tt.metricType,
				tt.value,
				tt.unit,
				tenantID,
				createdBy,
			)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, metric)
				if tt.errField != "" {
					validationErr, ok := err.(*sharedDomain.ValidationError)
					require.True(t, ok, "expected ValidationError")
					assert.Equal(t, tt.errField, validationErr.Field)
				}
			} else {
				require.NoError(t, err)
				require.NotNil(t, metric)

				assert.Equal(t, tt.serviceName, metric.ServiceName)
				assert.Equal(t, tt.metricName, metric.MetricName)
				assert.Equal(t, tt.metricType, metric.MetricType)
				assert.Equal(t, tt.value, metric.Value)
				assert.Equal(t, tt.unit, metric.Unit)
				assert.Equal(t, tenantID, metric.TenantID)
				assert.Equal(t, createdBy, metric.CreatedBy)
				assert.Equal(t, healthDomain.SeverityInfo, metric.Severity)
				assert.Equal(t, healthDomain.HealthStatusHealthy, metric.Status)
				assert.NotEmpty(t, metric.ID)
				assert.NotZero(t, metric.Timestamp)
				assert.NotNil(t, metric.Labels)
				assert.Equal(t, 90*24*time.Hour, metric.RetentionPeriod)

				// Check that domain event was added
				events := metric.GetEvents()
				assert.Len(t, events, 1)
				assert.Equal(t, "health_metric.recorded", events[0].GetEventType())
			}
		})
	}
}

func TestHealthMetricSetThreshold(t *testing.T) {
	_ = createTestMetric(t) // Just to validate creation works

	tests := []struct {
		name      string
		threshold healthDomain.ThresholdConfig
		wantErr   bool
		errField  string
	}{
		{
			name: "valid threshold",
			threshold: healthDomain.ThresholdConfig{
				WarningThreshold:   80.0,
				CriticalThreshold:  95.0,
				ComparisonOperator: ">",
				EvaluationWindow:   "5m",
				AlertOnBreach:      true,
			},
			wantErr: false,
		},
		{
			name: "empty comparison operator",
			threshold: healthDomain.ThresholdConfig{
				WarningThreshold:   80.0,
				CriticalThreshold:  95.0,
				ComparisonOperator: "",
				EvaluationWindow:   "5m",
				AlertOnBreach:      true,
			},
			wantErr:  true,
			errField: "comparison_operator",
		},
		{
			name: "valid less than threshold",
			threshold: healthDomain.ThresholdConfig{
				WarningThreshold:   20.0,
				CriticalThreshold:  10.0,
				ComparisonOperator: "<",
				EvaluationWindow:   "1m",
				AlertOnBreach:      false,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a fresh metric for each test
			metric := createTestMetric(t)

			err := metric.SetThreshold(tt.threshold)

			if tt.wantErr {
				require.Error(t, err)
				if tt.errField != "" {
					validationErr, ok := err.(*sharedDomain.ValidationError)
					require.True(t, ok, "expected ValidationError")
					assert.Equal(t, tt.errField, validationErr.Field)
				}
			} else {
				require.NoError(t, err)
				require.NotNil(t, metric.Threshold)
				assert.Equal(t, tt.threshold.WarningThreshold, metric.Threshold.WarningThreshold)
				assert.Equal(t, tt.threshold.CriticalThreshold, metric.Threshold.CriticalThreshold)
				assert.Equal(t, tt.threshold.ComparisonOperator, metric.Threshold.ComparisonOperator)
				assert.Equal(t, tt.threshold.EvaluationWindow, metric.Threshold.EvaluationWindow)
				assert.Equal(t, tt.threshold.AlertOnBreach, metric.Threshold.AlertOnBreach)
			}
		})
	}
}

func TestHealthMetricEvaluateThreshold(t *testing.T) {
	tests := []struct {
		name               string
		value              float64
		threshold          healthDomain.ThresholdConfig
		expectedStatus     healthDomain.HealthStatus
		expectedSeverity   healthDomain.Severity
		expectEvents       int
	}{
		{
			name:  "healthy value below warning threshold",
			value: 50.0,
			threshold: healthDomain.ThresholdConfig{
				WarningThreshold:   80.0,
				CriticalThreshold:  95.0,
				ComparisonOperator: ">",
				AlertOnBreach:      true,
			},
			expectedStatus:   healthDomain.HealthStatusHealthy,
			expectedSeverity: healthDomain.SeverityInfo,
			expectEvents:     1, // Only the initial recorded event
		},
		{
			name:  "warning threshold breached",
			value: 85.0,
			threshold: healthDomain.ThresholdConfig{
				WarningThreshold:   80.0,
				CriticalThreshold:  95.0,
				ComparisonOperator: ">",
				AlertOnBreach:      true,
			},
			expectedStatus:   healthDomain.HealthStatusWarning,
			expectedSeverity: healthDomain.SeverityWarning,
			expectEvents:     2, // Recorded + threshold breached
		},
		{
			name:  "critical threshold breached",
			value: 98.0,
			threshold: healthDomain.ThresholdConfig{
				WarningThreshold:   80.0,
				CriticalThreshold:  95.0,
				ComparisonOperator: ">",
				AlertOnBreach:      true,
			},
			expectedStatus:   healthDomain.HealthStatusCritical,
			expectedSeverity: healthDomain.SeverityCritical,
			expectEvents:     2, // Recorded + threshold breached
		},
		{
			name:  "less than operator - healthy",
			value: 25.0,
			threshold: healthDomain.ThresholdConfig{
				WarningThreshold:   20.0,
				CriticalThreshold:  10.0,
				ComparisonOperator: "<",
				AlertOnBreach:      true,
			},
			expectedStatus:   healthDomain.HealthStatusHealthy,
			expectedSeverity: healthDomain.SeverityInfo,
			expectEvents:     1,
		},
		{
			name:  "less than operator - warning",
			value: 15.0,
			threshold: healthDomain.ThresholdConfig{
				WarningThreshold:   20.0,
				CriticalThreshold:  10.0,
				ComparisonOperator: "<",
				AlertOnBreach:      true,
			},
			expectedStatus:   healthDomain.HealthStatusWarning,
			expectedSeverity: healthDomain.SeverityWarning,
			expectEvents:     2,
		},
		{
			name:  "less than operator - critical",
			value: 5.0,
			threshold: healthDomain.ThresholdConfig{
				WarningThreshold:   20.0,
				CriticalThreshold:  10.0,
				ComparisonOperator: "<",
				AlertOnBreach:      true,
			},
			expectedStatus:   healthDomain.HealthStatusCritical,
			expectedSeverity: healthDomain.SeverityCritical,
			expectEvents:     2,
		},
		{
			name:  "greater than or equal - boundary",
			value: 80.0,
			threshold: healthDomain.ThresholdConfig{
				WarningThreshold:   80.0,
				CriticalThreshold:  95.0,
				ComparisonOperator: ">=",
				AlertOnBreach:      true,
			},
			expectedStatus:   healthDomain.HealthStatusWarning,
			expectedSeverity: healthDomain.SeverityWarning,
			expectEvents:     2,
		},
		{
			name:  "no alert on breach",
			value: 98.0,
			threshold: healthDomain.ThresholdConfig{
				WarningThreshold:   80.0,
				CriticalThreshold:  95.0,
				ComparisonOperator: ">",
				AlertOnBreach:      false, // No alert
			},
			expectedStatus:   healthDomain.HealthStatusCritical,
			expectedSeverity: healthDomain.SeverityCritical,
			expectEvents:     1, // Only recorded event, no breach event
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metric := createTestMetricWithValue(t, tt.value)

			// Set threshold
			err := metric.SetThreshold(tt.threshold)
			require.NoError(t, err)

			// Clear initial events to test evaluation events
			metric.ClearEvents()

			// Evaluate threshold
			err = metric.EvaluateThreshold()
			require.NoError(t, err)

			// Check status and severity
			assert.Equal(t, tt.expectedStatus, metric.Status)
			assert.Equal(t, tt.expectedSeverity, metric.Severity)

			// Check events
			events := metric.GetEvents()
			expectedEventCount := tt.expectEvents - 1 // Subtract the initial recorded event we cleared
			assert.Len(t, events, expectedEventCount)

			// If we expect a threshold breach event, verify it
			if expectedEventCount > 0 {
				event := events[0]
				if tt.expectedStatus != healthDomain.HealthStatusHealthy {
					assert.Equal(t, "health_metric.threshold_breached", event.GetEventType())
				} else {
					assert.Equal(t, "health_metric.recovered", event.GetEventType())
				}
			}
		})
	}
}

func TestHealthMetricAddLabel(t *testing.T) {
	metric := createTestMetric(t)

	// Initially should have empty labels
	assert.NotNil(t, metric.Labels)

	// Add a label
	metric.AddLabel("environment", "production")
	assert.Equal(t, "production", metric.Labels["environment"])

	// Add another label
	metric.AddLabel("region", "us-east-1")
	assert.Equal(t, "us-east-1", metric.Labels["region"])
	assert.Equal(t, "production", metric.Labels["environment"]) // Should still exist

	// Overwrite existing label
	metric.AddLabel("environment", "staging")
	assert.Equal(t, "staging", metric.Labels["environment"])
}

func TestNewServiceHealthSnapshot(t *testing.T) {
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	tests := []struct {
		name        string
		serviceName string
		wantErr     bool
		errField    string
	}{
		{
			name:        "valid snapshot",
			serviceName: "api-server",
			wantErr:     false,
		},
		{
			name:        "empty service name",
			serviceName: "",
			wantErr:     true,
			errField:    "service_name",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			snapshot, err := healthDomain.NewServiceHealthSnapshot(
				tt.serviceName,
				tenantID,
				createdBy,
			)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, snapshot)
				if tt.errField != "" {
					validationErr, ok := err.(*sharedDomain.ValidationError)
					require.True(t, ok, "expected ValidationError")
					assert.Equal(t, tt.errField, validationErr.Field)
				}
			} else {
				require.NoError(t, err)
				require.NotNil(t, snapshot)

				assert.Equal(t, tt.serviceName, snapshot.ServiceName)
				assert.Equal(t, healthDomain.HealthStatusUnknown, snapshot.OverallStatus)
				assert.Equal(t, float64(0), snapshot.HealthScore)
				assert.Equal(t, tenantID, snapshot.TenantID)
				assert.Equal(t, createdBy, snapshot.CreatedBy)
				assert.NotEmpty(t, snapshot.ID)
				assert.NotZero(t, snapshot.LastHealthCheck)
				assert.Empty(t, snapshot.ComponentStatuses)
				assert.Empty(t, snapshot.AlertsActive)
				assert.Empty(t, snapshot.Dependencies)
			}
		})
	}
}

func TestServiceHealthSnapshotUpdateServiceHealth(t *testing.T) {
	_ = createTestServiceSnapshot(t) // Just to validate creation works

	// Create test metrics with different statuses
	healthyMetric := createTestMetricWithStatus(t, healthDomain.HealthStatusHealthy)
	warningMetric := createTestMetricWithStatus(t, healthDomain.HealthStatusWarning)
	criticalMetric := createTestMetricWithStatus(t, healthDomain.HealthStatusCritical)

	tests := []struct {
		name               string
		metrics            []healthDomain.HealthMetric
		expectedStatus     healthDomain.HealthStatus
		expectedScore      float64
		expectedPassing    int
		expectedWarning    int
		expectedCritical   int
	}{
		{
			name:             "all healthy metrics",
			metrics:          []healthDomain.HealthMetric{*healthyMetric, *healthyMetric},
			expectedStatus:   healthDomain.HealthStatusHealthy,
			expectedScore:    100.0,
			expectedPassing:  2,
			expectedWarning:  0,
			expectedCritical: 0,
		},
		{
			name:             "mixed metrics with warnings",
			metrics:          []healthDomain.HealthMetric{*healthyMetric, *warningMetric},
			expectedStatus:   healthDomain.HealthStatusWarning,
			expectedScore:    75.0, // (100 + 50) / 2
			expectedPassing:  1,
			expectedWarning:  1,
			expectedCritical: 0,
		},
		{
			name:             "mixed metrics with critical",
			metrics:          []healthDomain.HealthMetric{*healthyMetric, *criticalMetric},
			expectedStatus:   healthDomain.HealthStatusCritical,
			expectedScore:    50.0, // (100 + 0) / 2
			expectedPassing:  1,
			expectedWarning:  0,
			expectedCritical: 1,
		},
		{
			name:             "all critical metrics",
			metrics:          []healthDomain.HealthMetric{*criticalMetric, *criticalMetric},
			expectedStatus:   healthDomain.HealthStatusCritical,
			expectedScore:    0.0,
			expectedPassing:  0,
			expectedWarning:  0,
			expectedCritical: 2,
		},
		{
			name:             "no metrics",
			metrics:          []healthDomain.HealthMetric{},
			expectedStatus:   healthDomain.HealthStatusUnknown,
			expectedScore:    0.0,
			expectedPassing:  0,
			expectedWarning:  0,
			expectedCritical: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a fresh snapshot for each test
			snapshot := createTestServiceSnapshot(t)

			err := snapshot.UpdateServiceHealth(tt.metrics)
			require.NoError(t, err)

			assert.Equal(t, tt.expectedStatus, snapshot.OverallStatus)
			assert.Equal(t, tt.expectedScore, snapshot.HealthScore)
			assert.Equal(t, len(tt.metrics), snapshot.ChecksTotal)
			assert.Equal(t, tt.expectedPassing, snapshot.ChecksPassing)
			assert.Equal(t, tt.expectedWarning, snapshot.ChecksWarning)
			assert.Equal(t, tt.expectedCritical, snapshot.ChecksCritical)

			// Check that health update event was added only if there are metrics
			events := snapshot.GetEvents()
			if len(tt.metrics) > 0 {
				assert.Len(t, events, 1)
				assert.Equal(t, "service_health.updated", events[0].GetEventType())
			} else {
				// No events should be emitted when there are no metrics
				assert.Len(t, events, 0)
			}
		})
	}
}

func TestServiceHealthSnapshotAddComponentStatus(t *testing.T) {
	snapshot := createTestServiceSnapshot(t)

	// Add first component
	snapshot.AddComponentStatus("database", healthDomain.HealthStatusHealthy, "All connections healthy")

	assert.Len(t, snapshot.ComponentStatuses, 1)
	assert.Equal(t, "database", snapshot.ComponentStatuses[0].ComponentName)
	assert.Equal(t, healthDomain.HealthStatusHealthy, snapshot.ComponentStatuses[0].Status)
	assert.Equal(t, "All connections healthy", snapshot.ComponentStatuses[0].Message)

	// Add second component
	snapshot.AddComponentStatus("cache", healthDomain.HealthStatusWarning, "High memory usage")

	assert.Len(t, snapshot.ComponentStatuses, 2)

	// Update existing component
	snapshot.AddComponentStatus("database", healthDomain.HealthStatusCritical, "Connection timeout")

	assert.Len(t, snapshot.ComponentStatuses, 2) // Should still be 2
	assert.Equal(t, healthDomain.HealthStatusCritical, snapshot.ComponentStatuses[0].Status)
	assert.Equal(t, "Connection timeout", snapshot.ComponentStatuses[0].Message)
}

func TestServiceHealthSnapshotAddActiveAlert(t *testing.T) {
	snapshot := createTestServiceSnapshot(t)

	alert1 := healthDomain.ActiveAlert{
		AlertID:     "alert-1",
		MetricName:  "cpu_usage",
		Severity:    healthDomain.SeverityWarning,
		Message:     "High CPU usage",
		TriggeredAt: time.Now(),
		Value:       85.5,
		Threshold:   80.0,
	}

	alert2 := healthDomain.ActiveAlert{
		AlertID:     "alert-2",
		MetricName:  "memory_usage",
		Severity:    healthDomain.SeverityCritical,
		Message:     "Critical memory usage",
		TriggeredAt: time.Now(),
		Value:       95.2,
		Threshold:   90.0,
	}

	// Add first alert
	snapshot.AddActiveAlert(alert1)
	assert.Len(t, snapshot.AlertsActive, 1)
	assert.Equal(t, "alert-1", snapshot.AlertsActive[0].AlertID)

	// Add second alert
	snapshot.AddActiveAlert(alert2)
	assert.Len(t, snapshot.AlertsActive, 2)

	// Update existing alert
	updatedAlert1 := alert1
	updatedAlert1.Severity = healthDomain.SeverityCritical
	updatedAlert1.Message = "Very high CPU usage"

	snapshot.AddActiveAlert(updatedAlert1)
	assert.Len(t, snapshot.AlertsActive, 2) // Should still be 2
	assert.Equal(t, healthDomain.SeverityCritical, snapshot.AlertsActive[0].Severity)
	assert.Equal(t, "Very high CPU usage", snapshot.AlertsActive[0].Message)
}

func TestServiceHealthSnapshotRemoveActiveAlert(t *testing.T) {
	snapshot := createTestServiceSnapshot(t)

	alert1 := healthDomain.ActiveAlert{AlertID: "alert-1", MetricName: "cpu_usage"}
	alert2 := healthDomain.ActiveAlert{AlertID: "alert-2", MetricName: "memory_usage"}

	snapshot.AddActiveAlert(alert1)
	snapshot.AddActiveAlert(alert2)
	assert.Len(t, snapshot.AlertsActive, 2)

	// Remove first alert
	snapshot.RemoveActiveAlert("alert-1")
	assert.Len(t, snapshot.AlertsActive, 1)
	assert.Equal(t, "alert-2", snapshot.AlertsActive[0].AlertID)

	// Try to remove non-existent alert
	snapshot.RemoveActiveAlert("non-existent")
	assert.Len(t, snapshot.AlertsActive, 1) // Should remain 1

	// Remove last alert
	snapshot.RemoveActiveAlert("alert-2")
	assert.Len(t, snapshot.AlertsActive, 0)
}

// Helper functions

func createTestMetric(t *testing.T) *healthDomain.HealthMetric {
	return createTestMetricWithValue(t, 75.5)
}

func createTestMetricWithValue(t *testing.T, value float64) *healthDomain.HealthMetric {
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	metric, err := healthDomain.NewHealthMetric(
		"test-service",
		"test-metric",
		healthDomain.MetricTypeGauge,
		value,
		"percent",
		tenantID,
		createdBy,
	)
	require.NoError(t, err)
	return metric
}

func createTestMetricWithStatus(t *testing.T, status healthDomain.HealthStatus) *healthDomain.HealthMetric {
	metric := createTestMetric(t)
	metric.Status = status
	return metric
}

func createTestServiceSnapshot(t *testing.T) *healthDomain.ServiceHealthSnapshot {
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	snapshot, err := healthDomain.NewServiceHealthSnapshot(
		"test-service",
		tenantID,
		createdBy,
	)
	require.NoError(t, err)
	return snapshot
}