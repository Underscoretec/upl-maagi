package tests

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/health/application/services"
	healthDomain "maagi/internal/modules/health/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// MockHealthMetricRepository is a mock implementation of the health metric repository
type MockHealthMetricRepository struct {
	mock.Mock
}

func (m *MockHealthMetricRepository) Save(ctx context.Context, metric *healthDomain.HealthMetric) error {
	args := m.Called(ctx, metric)
	return args.Error(0)
}

func (m *MockHealthMetricRepository) FindByID(ctx context.Context, id sharedDomain.ID) (*healthDomain.HealthMetric, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*healthDomain.HealthMetric), args.Error(1)
}

func (m *MockHealthMetricRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockHealthMetricRepository) FindByService(ctx context.Context, serviceName string, tenantID sharedDomain.ID) ([]*healthDomain.HealthMetric, error) {
	args := m.Called(ctx, serviceName, tenantID)
	return args.Get(0).([]*healthDomain.HealthMetric), args.Error(1)
}

func (m *MockHealthMetricRepository) FindByServiceAndMetric(ctx context.Context, serviceName, metricName string, tenantID sharedDomain.ID) ([]*healthDomain.HealthMetric, error) {
	args := m.Called(ctx, serviceName, metricName, tenantID)
	return args.Get(0).([]*healthDomain.HealthMetric), args.Error(1)
}

func (m *MockHealthMetricRepository) FindByTimeRange(ctx context.Context, serviceName string, startTime, endTime time.Time, tenantID sharedDomain.ID) ([]*healthDomain.HealthMetric, error) {
	args := m.Called(ctx, serviceName, startTime, endTime, tenantID)
	return args.Get(0).([]*healthDomain.HealthMetric), args.Error(1)
}

func (m *MockHealthMetricRepository) FindByStatus(ctx context.Context, status healthDomain.HealthStatus, tenantID sharedDomain.ID) ([]*healthDomain.HealthMetric, error) {
	args := m.Called(ctx, status, tenantID)
	return args.Get(0).([]*healthDomain.HealthMetric), args.Error(1)
}

func (m *MockHealthMetricRepository) FindByThresholdBreach(ctx context.Context, tenantID sharedDomain.ID) ([]*healthDomain.HealthMetric, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).([]*healthDomain.HealthMetric), args.Error(1)
}

func (m *MockHealthMetricRepository) GetLatestMetrics(ctx context.Context, serviceName string, tenantID sharedDomain.ID) ([]*healthDomain.HealthMetric, error) {
	args := m.Called(ctx, serviceName, tenantID)
	return args.Get(0).([]*healthDomain.HealthMetric), args.Error(1)
}

func (m *MockHealthMetricRepository) GetMetricAggregates(ctx context.Context, serviceName, metricName string, aggregationType string, window time.Duration, tenantID sharedDomain.ID) (*healthDomain.MetricAggregate, error) {
	args := m.Called(ctx, serviceName, metricName, aggregationType, window, tenantID)
	return args.Get(0).(*healthDomain.MetricAggregate), args.Error(1)
}

func (m *MockHealthMetricRepository) GetServiceMetricsSummary(ctx context.Context, serviceName string, tenantID sharedDomain.ID) (*healthDomain.ServiceMetricsSummary, error) {
	args := m.Called(ctx, serviceName, tenantID)
	return args.Get(0).(*healthDomain.ServiceMetricsSummary), args.Error(1)
}

func (m *MockHealthMetricRepository) DeleteOldMetrics(ctx context.Context, retentionPeriod time.Duration, tenantID sharedDomain.ID) (int64, error) {
	args := m.Called(ctx, retentionPeriod, tenantID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockHealthMetricRepository) ArchiveMetrics(ctx context.Context, beforeDate time.Time, tenantID sharedDomain.ID) (int64, error) {
	args := m.Called(ctx, beforeDate, tenantID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockHealthMetricRepository) SaveBatch(ctx context.Context, metrics []*healthDomain.HealthMetric) error {
	args := m.Called(ctx, metrics)
	return args.Error(0)
}

func (m *MockHealthMetricRepository) FindBatch(ctx context.Context, filter healthDomain.MetricFilter) ([]*healthDomain.HealthMetric, error) {
	args := m.Called(ctx, filter)
	return args.Get(0).([]*healthDomain.HealthMetric), args.Error(1)
}

func (m *MockHealthMetricRepository) GetMetricTrends(ctx context.Context, serviceName, metricName string, period time.Duration, tenantID sharedDomain.ID) ([]*healthDomain.MetricTrend, error) {
	args := m.Called(ctx, serviceName, metricName, period, tenantID)
	return args.Get(0).([]*healthDomain.MetricTrend), args.Error(1)
}

func (m *MockHealthMetricRepository) GetTopUnhealthyServices(ctx context.Context, limit int, tenantID sharedDomain.ID) ([]*healthDomain.ServiceHealthSummary, error) {
	args := m.Called(ctx, limit, tenantID)
	return args.Get(0).([]*healthDomain.ServiceHealthSummary), args.Error(1)
}

// MockServiceHealthSnapshotRepository is a mock implementation
type MockServiceHealthSnapshotRepository struct {
	mock.Mock
}

func (m *MockServiceHealthSnapshotRepository) Save(ctx context.Context, snapshot *healthDomain.ServiceHealthSnapshot) error {
	args := m.Called(ctx, snapshot)
	return args.Error(0)
}

func (m *MockServiceHealthSnapshotRepository) FindByID(ctx context.Context, id sharedDomain.ID) (*healthDomain.ServiceHealthSnapshot, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*healthDomain.ServiceHealthSnapshot), args.Error(1)
}

func (m *MockServiceHealthSnapshotRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockServiceHealthSnapshotRepository) FindByService(ctx context.Context, serviceName string, tenantID sharedDomain.ID) ([]*healthDomain.ServiceHealthSnapshot, error) {
	args := m.Called(ctx, serviceName, tenantID)
	return args.Get(0).([]*healthDomain.ServiceHealthSnapshot), args.Error(1)
}

func (m *MockServiceHealthSnapshotRepository) FindLatestByService(ctx context.Context, serviceName string, tenantID sharedDomain.ID) (*healthDomain.ServiceHealthSnapshot, error) {
	args := m.Called(ctx, serviceName, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*healthDomain.ServiceHealthSnapshot), args.Error(1)
}

func (m *MockServiceHealthSnapshotRepository) FindByTimeRange(ctx context.Context, startTime, endTime time.Time, tenantID sharedDomain.ID) ([]*healthDomain.ServiceHealthSnapshot, error) {
	args := m.Called(ctx, startTime, endTime, tenantID)
	return args.Get(0).([]*healthDomain.ServiceHealthSnapshot), args.Error(1)
}

func (m *MockServiceHealthSnapshotRepository) FindByStatus(ctx context.Context, status healthDomain.HealthStatus, tenantID sharedDomain.ID) ([]*healthDomain.ServiceHealthSnapshot, error) {
	args := m.Called(ctx, status, tenantID)
	return args.Get(0).([]*healthDomain.ServiceHealthSnapshot), args.Error(1)
}

func (m *MockServiceHealthSnapshotRepository) GetSystemHealthOverview(ctx context.Context, tenantID sharedDomain.ID) (*healthDomain.SystemHealthOverview, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).(*healthDomain.SystemHealthOverview), args.Error(1)
}

func (m *MockServiceHealthSnapshotRepository) GetServicesWithActiveAlerts(ctx context.Context, tenantID sharedDomain.ID) ([]*healthDomain.ServiceHealthSnapshot, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).([]*healthDomain.ServiceHealthSnapshot), args.Error(1)
}

func (m *MockServiceHealthSnapshotRepository) GetServiceHealthHistory(ctx context.Context, serviceName string, hours int, tenantID sharedDomain.ID) ([]*healthDomain.ServiceHealthSnapshot, error) {
	args := m.Called(ctx, serviceName, hours, tenantID)
	return args.Get(0).([]*healthDomain.ServiceHealthSnapshot), args.Error(1)
}

func (m *MockServiceHealthSnapshotRepository) DeleteOldSnapshots(ctx context.Context, retentionPeriod time.Duration, tenantID sharedDomain.ID) (int64, error) {
	args := m.Called(ctx, retentionPeriod, tenantID)
	return args.Get(0).(int64), args.Error(1)
}

// MockHealthAggregationRepository is a mock implementation
type MockHealthAggregationRepository struct {
	mock.Mock
}

func (m *MockHealthAggregationRepository) GetServiceHealthTrends(ctx context.Context, serviceName string, period time.Duration, tenantID sharedDomain.ID) ([]*healthDomain.ServiceHealthTrend, error) {
	args := m.Called(ctx, serviceName, period, tenantID)
	return args.Get(0).([]*healthDomain.ServiceHealthTrend), args.Error(1)
}

func (m *MockHealthAggregationRepository) GetServiceAvailability(ctx context.Context, serviceName string, period time.Duration, tenantID sharedDomain.ID) (*healthDomain.ServiceAvailability, error) {
	args := m.Called(ctx, serviceName, period, tenantID)
	return args.Get(0).(*healthDomain.ServiceAvailability), args.Error(1)
}

func (m *MockHealthAggregationRepository) GetSystemHealthScore(ctx context.Context, tenantID sharedDomain.ID) (*healthDomain.SystemHealthScore, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).(*healthDomain.SystemHealthScore), args.Error(1)
}

func (m *MockHealthAggregationRepository) GetSystemMetricsSummary(ctx context.Context, tenantID sharedDomain.ID) (*healthDomain.SystemMetricsSummary, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).(*healthDomain.SystemMetricsSummary), args.Error(1)
}

func (m *MockHealthAggregationRepository) GetCriticalServicesList(ctx context.Context, tenantID sharedDomain.ID) ([]*healthDomain.CriticalServiceInfo, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).([]*healthDomain.CriticalServiceInfo), args.Error(1)
}

func (m *MockHealthAggregationRepository) GetResponseTimeMetrics(ctx context.Context, serviceName string, period time.Duration, tenantID sharedDomain.ID) (*healthDomain.ResponseTimeMetrics, error) {
	args := m.Called(ctx, serviceName, period, tenantID)
	return args.Get(0).(*healthDomain.ResponseTimeMetrics), args.Error(1)
}

func (m *MockHealthAggregationRepository) GetErrorRateMetrics(ctx context.Context, serviceName string, period time.Duration, tenantID sharedDomain.ID) (*healthDomain.ErrorRateMetrics, error) {
	args := m.Called(ctx, serviceName, period, tenantID)
	return args.Get(0).(*healthDomain.ErrorRateMetrics), args.Error(1)
}

func (m *MockHealthAggregationRepository) GetThroughputMetrics(ctx context.Context, serviceName string, period time.Duration, tenantID sharedDomain.ID) (*healthDomain.ThroughputMetrics, error) {
	args := m.Called(ctx, serviceName, period, tenantID)
	return args.Get(0).(*healthDomain.ThroughputMetrics), args.Error(1)
}

// MockEventPublisher is a mock implementation of event publisher
type MockEventPublisher struct {
	mock.Mock
}

func (m *MockEventPublisher) PublishEvent(ctx context.Context, event sharedDomain.DomainEvent) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}

func (m *MockEventPublisher) PublishEvents(ctx context.Context, events []sharedDomain.DomainEvent) error {
	args := m.Called(ctx, events)
	return args.Error(0)
}

func TestHealthMetricService_RecordMetric(t *testing.T) {
	// Setup mocks
	mockMetricRepo := new(MockHealthMetricRepository)
	mockSnapshotRepo := new(MockServiceHealthSnapshotRepository)
	mockAggRepo := new(MockHealthAggregationRepository)
	mockEventPub := new(MockEventPublisher)

	// Create service with a noop logger
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	service := services.NewHealthMetricService(
		mockMetricRepo,
		mockSnapshotRepo,
		mockAggRepo,
		mockEventPub,
		logger,
	)

	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	tests := []struct {
		name    string
		request services.RecordMetricRequest
		wantErr bool
		setup   func()
	}{
		{
			name: "successful metric recording",
			request: services.RecordMetricRequest{
				ServiceName: "api-server",
				MetricName:  "cpu_usage",
				MetricType:  healthDomain.MetricTypeGauge,
				Value:       75.5,
				Unit:        "percent",
				Labels:      map[string]string{"env": "prod"},
				Severity:    healthDomain.SeverityInfo,
				TenantID:    tenantID,
				CreatedBy:   userID,
			},
			wantErr: false,
			setup: func() {
				mockMetricRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.HealthMetric")).Return(nil)
				mockEventPub.On("PublishEvents", mock.Anything, mock.AnythingOfType("[]domain.DomainEvent")).Return(nil)

				// Mock the async service health update
				mockMetricRepo.On("GetLatestMetrics", mock.Anything, "api-server", tenantID).Return([]*healthDomain.HealthMetric{}, nil).Maybe()
			},
		},
		{
			name: "invalid service name",
			request: services.RecordMetricRequest{
				ServiceName: "",
				MetricName:  "cpu_usage",
				MetricType:  healthDomain.MetricTypeGauge,
				Value:       75.5,
				TenantID:    tenantID,
				CreatedBy:   userID,
			},
			wantErr: true,
			setup:   func() {},
		},
		{
			name: "metric with threshold",
			request: services.RecordMetricRequest{
				ServiceName: "api-server",
				MetricName:  "cpu_usage",
				MetricType:  healthDomain.MetricTypeGauge,
				Value:       85.0,
				Unit:        "percent",
				Threshold: &healthDomain.ThresholdConfig{
					WarningThreshold:   80.0,
					CriticalThreshold:  95.0,
					ComparisonOperator: ">",
					AlertOnBreach:      true,
				},
				TenantID:  tenantID,
				CreatedBy: userID,
			},
			wantErr: false,
			setup: func() {
				mockMetricRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.HealthMetric")).Return(nil)
				mockEventPub.On("PublishEvents", mock.Anything, mock.AnythingOfType("[]domain.DomainEvent")).Return(nil)

				// Mock the async service health update
				mockMetricRepo.On("GetLatestMetrics", mock.Anything, "api-server", tenantID).Return([]*healthDomain.HealthMetric{}, nil).Maybe()
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Allow async goroutines from previous test to complete
			time.Sleep(50 * time.Millisecond)

			// Reset mocks
			mockMetricRepo.ExpectedCalls = nil
			mockEventPub.ExpectedCalls = nil

			tt.setup()

			response, err := service.RecordMetric(context.Background(), tt.request)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, response)
			} else {
				require.NoError(t, err)
				require.NotNil(t, response)

				assert.NotEmpty(t, response.MetricID)
				assert.Contains(t, []healthDomain.HealthStatus{
					healthDomain.HealthStatusHealthy,
					healthDomain.HealthStatusWarning,
					healthDomain.HealthStatusCritical,
				}, response.Status)

				// Verify threshold breach detection
				if tt.request.Threshold != nil && tt.request.Value > tt.request.Threshold.WarningThreshold {
					assert.True(t, response.ThresholdBreached)
					if tt.request.Threshold.AlertOnBreach {
						assert.True(t, response.AlertTriggered)
					}
				}
			}

			// Verify mocks were called as expected
			mockMetricRepo.AssertExpectations(t)
			mockEventPub.AssertExpectations(t)
		})
	}
}

func TestHealthMetricService_RecordBatchMetrics(t *testing.T) {
	// Setup mocks
	mockMetricRepo := new(MockHealthMetricRepository)
	mockSnapshotRepo := new(MockServiceHealthSnapshotRepository)
	mockAggRepo := new(MockHealthAggregationRepository)
	mockEventPub := new(MockEventPublisher)

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	service := services.NewHealthMetricService(
		mockMetricRepo,
		mockSnapshotRepo,
		mockAggRepo,
		mockEventPub,
		logger,
	)

	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	validMetric1 := services.RecordMetricRequest{
		ServiceName: "api-server",
		MetricName:  "cpu_usage",
		MetricType:  healthDomain.MetricTypeGauge,
		Value:       75.5,
		Unit:        "percent",
		TenantID:    tenantID,
		CreatedBy:   userID,
	}

	validMetric2 := services.RecordMetricRequest{
		ServiceName: "database",
		MetricName:  "connection_count",
		MetricType:  healthDomain.MetricTypeGauge,
		Value:       45,
		Unit:        "connections",
		TenantID:    tenantID,
		CreatedBy:   userID,
	}

	invalidMetric := services.RecordMetricRequest{
		ServiceName: "", // Invalid - empty service name
		MetricName:  "memory_usage",
		MetricType:  healthDomain.MetricTypeGauge,
		Value:       80.0,
		TenantID:    tenantID,
		CreatedBy:   userID,
	}

	tests := []struct {
		name               string
		request            services.RecordBatchMetricsRequest
		expectedSuccessful int
		expectedFailed     int
		wantErr            bool
		setup              func()
	}{
		{
			name: "all valid metrics",
			request: services.RecordBatchMetricsRequest{
				Metrics:  []services.RecordMetricRequest{validMetric1, validMetric2},
				BatchID:  "batch-123",
				TenantID: tenantID,
			},
			expectedSuccessful: 2,
			expectedFailed:     0,
			wantErr:            false,
			setup: func() {
				mockMetricRepo.On("SaveBatch", mock.Anything, mock.AnythingOfType("[]*domain.HealthMetric")).Return(nil)
				mockEventPub.On("PublishEvents", mock.Anything, mock.AnythingOfType("[]domain.DomainEvent")).Return(nil)

				// Mock async updates for each service
				mockMetricRepo.On("GetLatestMetrics", mock.Anything, "api-server", tenantID).Return([]*healthDomain.HealthMetric{}, nil).Maybe()
				mockMetricRepo.On("GetLatestMetrics", mock.Anything, "database", tenantID).Return([]*healthDomain.HealthMetric{}, nil).Maybe()
			},
		},
		{
			name: "mixed valid and invalid metrics",
			request: services.RecordBatchMetricsRequest{
				Metrics:  []services.RecordMetricRequest{validMetric1, invalidMetric, validMetric2},
				BatchID:  "batch-456",
				TenantID: tenantID,
			},
			expectedSuccessful: 2,
			expectedFailed:     1,
			wantErr:            false,
			setup: func() {
				mockMetricRepo.On("SaveBatch", mock.Anything, mock.AnythingOfType("[]*domain.HealthMetric")).Return(nil)
				mockEventPub.On("PublishEvents", mock.Anything, mock.AnythingOfType("[]domain.DomainEvent")).Return(nil)

				// Mock async updates for valid services only
				mockMetricRepo.On("GetLatestMetrics", mock.Anything, "api-server", tenantID).Return([]*healthDomain.HealthMetric{}, nil).Maybe()
				mockMetricRepo.On("GetLatestMetrics", mock.Anything, "database", tenantID).Return([]*healthDomain.HealthMetric{}, nil).Maybe()
			},
		},
		{
			name: "empty metrics batch",
			request: services.RecordBatchMetricsRequest{
				Metrics:  []services.RecordMetricRequest{},
				BatchID:  "batch-empty",
				TenantID: tenantID,
			},
			expectedSuccessful: 0,
			expectedFailed:     0,
			wantErr:            false,
			setup:              func() {},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset mocks
			mockMetricRepo.ExpectedCalls = nil
			mockEventPub.ExpectedCalls = nil

			tt.setup()

			response, err := service.RecordBatchMetrics(context.Background(), tt.request)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, response)
			} else {
				require.NoError(t, err)
				require.NotNil(t, response)

				assert.Equal(t, tt.request.BatchID, response.BatchID)
				assert.Equal(t, len(tt.request.Metrics), response.TotalCount)
				assert.Equal(t, tt.expectedSuccessful, response.Successful)
				assert.Equal(t, tt.expectedFailed, response.Failed)
				assert.Len(t, response.MetricIDs, tt.expectedSuccessful)

				if tt.expectedFailed > 0 {
					assert.NotEmpty(t, response.Errors)
				}
			}

			// Allow some time for async operations (in real tests, use proper synchronization)
			time.Sleep(10 * time.Millisecond)

			mockMetricRepo.AssertExpectations(t)
			mockEventPub.AssertExpectations(t)
		})
	}
}

func TestHealthMetricService_GetMetrics(t *testing.T) {
	mockMetricRepo := new(MockHealthMetricRepository)
	mockSnapshotRepo := new(MockServiceHealthSnapshotRepository)
	mockAggRepo := new(MockHealthAggregationRepository)
	mockEventPub := new(MockEventPublisher)

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	service := services.NewHealthMetricService(
		mockMetricRepo,
		mockSnapshotRepo,
		mockAggRepo,
		mockEventPub,
		logger,
	)

	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	// Create test metrics
	metric1, _ := healthDomain.NewHealthMetric("api-server", "cpu_usage", healthDomain.MetricTypeGauge, 75.5, "percent", tenantID, userID)
	metric2, _ := healthDomain.NewHealthMetric("database", "connection_count", healthDomain.MetricTypeGauge, 45, "connections", tenantID, userID)

	testMetrics := []*healthDomain.HealthMetric{metric1, metric2}

	tests := []struct {
		name           string
		request        services.GetMetricsRequest
		expectedCount  int
		mockReturn     []*healthDomain.HealthMetric
		mockError      error
		wantErr        bool
	}{
		{
			name: "successful metrics retrieval",
			request: services.GetMetricsRequest{
				ServiceNames: []string{"api-server", "database"},
				TenantID:     tenantID,
				Limit:        100,
			},
			expectedCount: 2,
			mockReturn:    testMetrics,
			mockError:     nil,
			wantErr:       false,
		},
		{
			name: "filtered by service",
			request: services.GetMetricsRequest{
				ServiceNames: []string{"api-server"},
				TenantID:     tenantID,
				Limit:        100,
			},
			expectedCount: 1,
			mockReturn:    []*healthDomain.HealthMetric{metric1},
			mockError:     nil,
			wantErr:       false,
		},
		{
			name: "empty result",
			request: services.GetMetricsRequest{
				ServiceNames: []string{"non-existent"},
				TenantID:     tenantID,
				Limit:        100,
			},
			expectedCount: 0,
			mockReturn:    []*healthDomain.HealthMetric{},
			mockError:     nil,
			wantErr:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockMetricRepo.ExpectedCalls = nil

			mockMetricRepo.On("FindBatch", mock.Anything, mock.AnythingOfType("domain.MetricFilter")).Return(tt.mockReturn, tt.mockError)

			response, err := service.GetMetrics(context.Background(), tt.request)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, response)
			} else {
				require.NoError(t, err)
				require.NotNil(t, response)

				assert.Len(t, response.Metrics, tt.expectedCount)
				assert.Equal(t, tt.expectedCount, response.TotalCount)
			}

			mockMetricRepo.AssertExpectations(t)
		})
	}
}

func TestHealthMetricService_SetMetricThreshold(t *testing.T) {
	mockMetricRepo := new(MockHealthMetricRepository)
	mockSnapshotRepo := new(MockServiceHealthSnapshotRepository)
	mockAggRepo := new(MockHealthAggregationRepository)
	mockEventPub := new(MockEventPublisher)

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	service := services.NewHealthMetricService(
		mockMetricRepo,
		mockSnapshotRepo,
		mockAggRepo,
		mockEventPub,
		logger,
	)

	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	existingMetric, _ := healthDomain.NewHealthMetric("api-server", "cpu_usage", healthDomain.MetricTypeGauge, 75.5, "percent", tenantID, userID)
	// Clear the initial event from metric creation
	existingMetric.ClearEvents()

	threshold := healthDomain.ThresholdConfig{
		WarningThreshold:   80.0,
		CriticalThreshold:  95.0,
		ComparisonOperator: ">",
		EvaluationWindow:   "5m",
		AlertOnBreach:      true,
	}

	tests := []struct {
		name           string
		request        services.SetMetricThresholdRequest
		mockMetrics    []*healthDomain.HealthMetric
		mockError      error
		wantErr        bool
		expectSave     bool
		expectEvents   bool
	}{
		{
			name: "successful threshold setting",
			request: services.SetMetricThresholdRequest{
				ServiceName: "api-server",
				MetricName:  "cpu_usage",
				Threshold:   threshold,
				TenantID:    tenantID,
			},
			mockMetrics:  []*healthDomain.HealthMetric{existingMetric},
			mockError:    nil,
			wantErr:      false,
			expectSave:   true,
			expectEvents: false, // No threshold breach in this case
		},
		{
			name: "metric not found",
			request: services.SetMetricThresholdRequest{
				ServiceName: "non-existent",
				MetricName:  "cpu_usage",
				Threshold:   threshold,
				TenantID:    tenantID,
			},
			mockMetrics:  []*healthDomain.HealthMetric{},
			mockError:    nil,
			wantErr:      true,
			expectSave:   false,
			expectEvents: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockMetricRepo.ExpectedCalls = nil
			mockEventPub.ExpectedCalls = nil

			mockMetricRepo.On("FindByServiceAndMetric", mock.Anything, tt.request.ServiceName, tt.request.MetricName, tt.request.TenantID).Return(tt.mockMetrics, tt.mockError)

			if tt.expectSave {
				mockMetricRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.HealthMetric")).Return(nil)
			}

			if tt.expectEvents {
				mockEventPub.On("PublishEvents", mock.Anything, mock.AnythingOfType("[]domain.DomainEvent")).Return(nil)
			}

			err := service.SetMetricThreshold(context.Background(), tt.request)

			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}

			mockMetricRepo.AssertExpectations(t)
			if tt.expectEvents {
				mockEventPub.AssertExpectations(t)
			}
		})
	}
}

func TestHealthMetricService_CleanupOldMetrics(t *testing.T) {
	mockMetricRepo := new(MockHealthMetricRepository)
	mockSnapshotRepo := new(MockServiceHealthSnapshotRepository)
	mockAggRepo := new(MockHealthAggregationRepository)
	mockEventPub := new(MockEventPublisher)

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	service := services.NewHealthMetricService(
		mockMetricRepo,
		mockSnapshotRepo,
		mockAggRepo,
		mockEventPub,
		logger,
	)

	tenantID := sharedDomain.NewID()

	tests := []struct {
		name          string
		mockReturn    int64
		mockError     error
		expectedCount int64
		wantErr       bool
	}{
		{
			name:          "successful cleanup",
			mockReturn:    150,
			mockError:     nil,
			expectedCount: 150,
			wantErr:       false,
		},
		{
			name:          "no metrics to cleanup",
			mockReturn:    0,
			mockError:     nil,
			expectedCount: 0,
			wantErr:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockMetricRepo.ExpectedCalls = nil

			mockMetricRepo.On("DeleteOldMetrics", mock.Anything, 90*24*time.Hour, tenantID).Return(tt.mockReturn, tt.mockError)

			deletedCount, err := service.CleanupOldMetrics(context.Background(), tenantID)

			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.expectedCount, deletedCount)
			}

			mockMetricRepo.AssertExpectations(t)
		})
	}
}