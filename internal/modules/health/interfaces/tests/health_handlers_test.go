package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/health/application/services"
	healthDomain "maagi/internal/modules/health/domain"
	healthHTTP "maagi/internal/modules/health/interfaces/http"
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
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*healthDomain.HealthMetric), args.Error(1)
}

func (m *MockHealthMetricRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockHealthMetricRepository) FindByService(ctx context.Context, serviceName string, tenantID sharedDomain.ID) ([]*healthDomain.HealthMetric, error) {
	args := m.Called(ctx, serviceName, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*healthDomain.HealthMetric), args.Error(1)
}

func (m *MockHealthMetricRepository) FindByServiceAndMetric(ctx context.Context, serviceName, metricName string, tenantID sharedDomain.ID) ([]*healthDomain.HealthMetric, error) {
	args := m.Called(ctx, serviceName, metricName, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*healthDomain.HealthMetric), args.Error(1)
}

func (m *MockHealthMetricRepository) FindByTimeRange(ctx context.Context, serviceName string, startTime, endTime time.Time, tenantID sharedDomain.ID) ([]*healthDomain.HealthMetric, error) {
	args := m.Called(ctx, serviceName, startTime, endTime, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*healthDomain.HealthMetric), args.Error(1)
}

func (m *MockHealthMetricRepository) FindByStatus(ctx context.Context, status healthDomain.HealthStatus, tenantID sharedDomain.ID) ([]*healthDomain.HealthMetric, error) {
	args := m.Called(ctx, status, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*healthDomain.HealthMetric), args.Error(1)
}

func (m *MockHealthMetricRepository) FindByThresholdBreach(ctx context.Context, tenantID sharedDomain.ID) ([]*healthDomain.HealthMetric, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*healthDomain.HealthMetric), args.Error(1)
}

func (m *MockHealthMetricRepository) GetLatestMetrics(ctx context.Context, serviceName string, tenantID sharedDomain.ID) ([]*healthDomain.HealthMetric, error) {
	args := m.Called(ctx, serviceName, tenantID)
	if len(args) == 0 || args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*healthDomain.HealthMetric), args.Error(1)
}

func (m *MockHealthMetricRepository) GetMetricAggregates(ctx context.Context, serviceName, metricName string, aggregationType string, window time.Duration, tenantID sharedDomain.ID) (*healthDomain.MetricAggregate, error) {
	args := m.Called(ctx, serviceName, metricName, aggregationType, window, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*healthDomain.MetricAggregate), args.Error(1)
}

func (m *MockHealthMetricRepository) GetServiceMetricsSummary(ctx context.Context, serviceName string, tenantID sharedDomain.ID) (*healthDomain.ServiceMetricsSummary, error) {
	args := m.Called(ctx, serviceName, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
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
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*healthDomain.HealthMetric), args.Error(1)
}

func (m *MockHealthMetricRepository) GetMetricTrends(ctx context.Context, serviceName, metricName string, period time.Duration, tenantID sharedDomain.ID) ([]*healthDomain.MetricTrend, error) {
	args := m.Called(ctx, serviceName, metricName, period, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*healthDomain.MetricTrend), args.Error(1)
}

func (m *MockHealthMetricRepository) GetTopUnhealthyServices(ctx context.Context, limit int, tenantID sharedDomain.ID) ([]*healthDomain.ServiceHealthSummary, error) {
	args := m.Called(ctx, limit, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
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
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*healthDomain.ServiceHealthSnapshot), args.Error(1)
}

func (m *MockServiceHealthSnapshotRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockServiceHealthSnapshotRepository) FindByService(ctx context.Context, serviceName string, tenantID sharedDomain.ID) ([]*healthDomain.ServiceHealthSnapshot, error) {
	args := m.Called(ctx, serviceName, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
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
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*healthDomain.ServiceHealthSnapshot), args.Error(1)
}

func (m *MockServiceHealthSnapshotRepository) FindByStatus(ctx context.Context, status healthDomain.HealthStatus, tenantID sharedDomain.ID) ([]*healthDomain.ServiceHealthSnapshot, error) {
	args := m.Called(ctx, status, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*healthDomain.ServiceHealthSnapshot), args.Error(1)
}

func (m *MockServiceHealthSnapshotRepository) GetSystemHealthOverview(ctx context.Context, tenantID sharedDomain.ID) (*healthDomain.SystemHealthOverview, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*healthDomain.SystemHealthOverview), args.Error(1)
}

func (m *MockServiceHealthSnapshotRepository) GetServicesWithActiveAlerts(ctx context.Context, tenantID sharedDomain.ID) ([]*healthDomain.ServiceHealthSnapshot, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*healthDomain.ServiceHealthSnapshot), args.Error(1)
}

func (m *MockServiceHealthSnapshotRepository) GetServiceHealthHistory(ctx context.Context, serviceName string, hours int, tenantID sharedDomain.ID) ([]*healthDomain.ServiceHealthSnapshot, error) {
	args := m.Called(ctx, serviceName, hours, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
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
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*healthDomain.ServiceHealthTrend), args.Error(1)
}

func (m *MockHealthAggregationRepository) GetServiceAvailability(ctx context.Context, serviceName string, period time.Duration, tenantID sharedDomain.ID) (*healthDomain.ServiceAvailability, error) {
	args := m.Called(ctx, serviceName, period, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*healthDomain.ServiceAvailability), args.Error(1)
}

func (m *MockHealthAggregationRepository) GetSystemHealthScore(ctx context.Context, tenantID sharedDomain.ID) (*healthDomain.SystemHealthScore, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*healthDomain.SystemHealthScore), args.Error(1)
}

func (m *MockHealthAggregationRepository) GetSystemMetricsSummary(ctx context.Context, tenantID sharedDomain.ID) (*healthDomain.SystemMetricsSummary, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*healthDomain.SystemMetricsSummary), args.Error(1)
}

func (m *MockHealthAggregationRepository) GetCriticalServicesList(ctx context.Context, tenantID sharedDomain.ID) ([]*healthDomain.CriticalServiceInfo, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*healthDomain.CriticalServiceInfo), args.Error(1)
}

func (m *MockHealthAggregationRepository) GetResponseTimeMetrics(ctx context.Context, serviceName string, period time.Duration, tenantID sharedDomain.ID) (*healthDomain.ResponseTimeMetrics, error) {
	args := m.Called(ctx, serviceName, period, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*healthDomain.ResponseTimeMetrics), args.Error(1)
}

func (m *MockHealthAggregationRepository) GetErrorRateMetrics(ctx context.Context, serviceName string, period time.Duration, tenantID sharedDomain.ID) (*healthDomain.ErrorRateMetrics, error) {
	args := m.Called(ctx, serviceName, period, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*healthDomain.ErrorRateMetrics), args.Error(1)
}

func (m *MockHealthAggregationRepository) GetThroughputMetrics(ctx context.Context, serviceName string, period time.Duration, tenantID sharedDomain.ID) (*healthDomain.ThroughputMetrics, error) {
	args := m.Called(ctx, serviceName, period, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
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

func setupTestRouter() (*gin.Engine, *MockHealthMetricRepository, *MockServiceHealthSnapshotRepository, *MockHealthAggregationRepository, *MockEventPublisher) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// Create mock repositories
	mockMetricRepo := new(MockHealthMetricRepository)
	mockSnapshotRepo := new(MockServiceHealthSnapshotRepository)
	mockAggRepo := new(MockHealthAggregationRepository)
	mockEventPub := new(MockEventPublisher)

	// Create logger
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	// Create real service instances with mocked dependencies
	metricService := services.NewHealthMetricService(
		mockMetricRepo,
		mockSnapshotRepo,
		mockAggRepo,
		mockEventPub,
		logger,
	)

	serviceHealthService := services.NewServiceHealthService(
		mockSnapshotRepo,
		mockMetricRepo,
		mockAggRepo,
		mockEventPub,
		logger,
	)

	handlers := healthHTTP.NewHealthHandlers(metricService, serviceHealthService)

	// Add middleware to set tenant_id and user_id
	router.Use(func(c *gin.Context) {
		c.Set("tenant_id", sharedDomain.NewID())
		c.Set("user_id", sharedDomain.NewID())
		c.Next()
	})

	// Set up default mocks for async health updates (can be overridden per test)
	mockMetricRepo.On("GetLatestMetrics", mock.Anything, mock.Anything, mock.Anything).Return([]*healthDomain.HealthMetric{}, nil).Maybe()
	mockEventPub.On("PublishEvent", mock.Anything, mock.Anything).Return(nil).Maybe()
	mockEventPub.On("PublishEvents", mock.Anything, mock.Anything).Return(nil).Maybe()

	// Register routes manually to avoid route conflicts
	healthGroup := router.Group("/api/v1/health")
	{
		// Health metrics endpoints
		healthGroup.POST("/metrics", handlers.RecordMetric)
		healthGroup.POST("/metrics/batch", handlers.RecordBatchMetrics)
		healthGroup.GET("/metrics", handlers.GetMetrics)
		// Changed from /metrics/:id to avoid conflict with /metrics/:serviceName/:metricName/history
		healthGroup.GET("/metrics/history/:serviceName/:metricName", handlers.GetMetricHistory)
		healthGroup.PUT("/metrics/threshold/:serviceName/:metricName", handlers.SetMetricThreshold)

		// Service health endpoints
		healthGroup.GET("/services/:serviceName", handlers.GetServiceHealth)
		healthGroup.GET("/services", handlers.GetAllServicesHealth)
		healthGroup.PUT("/services/:serviceName", handlers.UpdateServiceHealth)
		healthGroup.GET("/services/:serviceName/history", handlers.GetServiceHealthHistory)

		// System health endpoints
		healthGroup.GET("/system/overview", handlers.GetSystemHealthOverview)
		healthGroup.GET("/system/score", handlers.GetSystemHealthScore)
		healthGroup.POST("/system/check", handlers.PerformHealthCheck)

		// Alerts endpoints
		healthGroup.GET("/alerts", handlers.GetActiveAlerts)
		healthGroup.PUT("/alerts/:alertId/acknowledge", handlers.AcknowledgeAlert)

		// Dashboard endpoints
		healthGroup.GET("/dashboard", handlers.GetDashboardData)
		healthGroup.GET("/dashboard/export", handlers.ExportHealthData)

		// Admin endpoints
		healthGroup.DELETE("/cleanup/metrics", handlers.CleanupOldMetrics)
	}

	return router, mockMetricRepo, mockSnapshotRepo, mockAggRepo, mockEventPub
}

func TestRecordMetric(t *testing.T) {
	router, mockMetricRepo, _, _, mockEventPub := setupTestRouter()

	tests := []struct {
		name           string
		payload        map[string]interface{}
		expectedStatus int
		mockSetup      func()
	}{
		{
			name: "successful metric recording",
			payload: map[string]interface{}{
				"service_name": "api-server",
				"metric_name":  "cpu_usage",
				"metric_type":  "gauge",
				"value":        75.5,
				"unit":         "percent",
				"severity":     "info",
			},
			expectedStatus: http.StatusCreated,
			mockSetup: func() {
				mockMetricRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.HealthMetric")).Return(nil)
				mockEventPub.On("PublishEvents", mock.Anything, mock.Anything).Return(nil)
				mockMetricRepo.On("GetLatestMetrics", mock.Anything, "api-server", mock.Anything).Return([]*healthDomain.HealthMetric{}, nil).Maybe()
			},
		},
		{
			name: "invalid payload - missing service_name",
			payload: map[string]interface{}{
				"metric_name": "cpu_usage",
				"metric_type": "gauge",
				"value":       75.5,
			},
			expectedStatus: http.StatusBadRequest,
			mockSetup:      func() {},
		},
		{
			name: "invalid payload - missing metric_name",
			payload: map[string]interface{}{
				"service_name": "api-server",
				"metric_type":  "gauge",
				"value":        75.5,
			},
			expectedStatus: http.StatusBadRequest,
			mockSetup:      func() {},
		},
		{
			name: "metric with threshold",
			payload: map[string]interface{}{
				"service_name": "api-server",
				"metric_name":  "cpu_usage",
				"metric_type":  "gauge",
				"value":        85.0,
				"unit":         "percent",
				"threshold": map[string]interface{}{
					"warning_threshold":   80.0,
					"critical_threshold":  95.0,
					"comparison_operator": ">",
					"alert_on_breach":     true,
				},
			},
			expectedStatus: http.StatusCreated,
			mockSetup: func() {
				mockMetricRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.HealthMetric")).Return(nil)
				mockEventPub.On("PublishEvents", mock.Anything, mock.Anything).Return(nil)
				mockMetricRepo.On("GetLatestMetrics", mock.Anything, "api-server", mock.Anything).Return([]*healthDomain.HealthMetric{}, nil).Maybe()
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockMetricRepo.ExpectedCalls = nil
			mockEventPub.ExpectedCalls = nil
			tt.mockSetup()

			payloadBytes, _ := json.Marshal(tt.payload)
			req, _ := http.NewRequest("POST", "/api/v1/health/metrics", bytes.NewReader(payloadBytes))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusCreated {
				var response services.RecordMetricResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)
				assert.NotEmpty(t, response.MetricID)
			}

			if tt.expectedStatus == http.StatusCreated {
				mockMetricRepo.AssertExpectations(t)
				mockEventPub.AssertExpectations(t)
			}
		})
	}
}

func TestRecordBatchMetrics(t *testing.T) {
	router, mockMetricRepo, _, _, mockEventPub := setupTestRouter()

	tests := []struct {
		name           string
		payload        map[string]interface{}
		expectedStatus int
		mockSetup      func()
	}{
		{
			name: "successful batch recording",
			payload: map[string]interface{}{
				"batch_id": "batch-123",
				"metrics": []map[string]interface{}{
					{
						"service_name": "api-server",
						"metric_name":  "cpu_usage",
						"metric_type":  "gauge",
						"value":        75.5,
						"unit":         "percent",
					},
					{
						"service_name": "database",
						"metric_name":  "connection_count",
						"metric_type":  "gauge",
						"value":        45.0,
						"unit":         "connections",
					},
				},
			},
			expectedStatus: http.StatusCreated,
			mockSetup: func() {
				mockMetricRepo.On("SaveBatch", mock.Anything, mock.Anything).Return(nil)
				mockEventPub.On("PublishEvents", mock.Anything, mock.Anything).Return(nil).Maybe()
				mockMetricRepo.On("GetLatestMetrics", mock.Anything, mock.Anything, mock.Anything).Return([]*healthDomain.HealthMetric{}, nil).Maybe().Maybe()
			},
		},
		{
			name: "empty metrics array",
			payload: map[string]interface{}{
				"batch_id": "batch-empty",
				"metrics":  []map[string]interface{}{},
			},
			expectedStatus: http.StatusCreated,
			mockSetup:      func() {},
		},
		{
			name: "missing metrics array",
			payload: map[string]interface{}{
				"batch_id": "batch-invalid",
			},
			expectedStatus: http.StatusBadRequest,
			mockSetup:      func() {},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockMetricRepo.ExpectedCalls = nil
			mockEventPub.ExpectedCalls = nil
			tt.mockSetup()

			payloadBytes, _ := json.Marshal(tt.payload)
			req, _ := http.NewRequest("POST", "/api/v1/health/metrics/batch", bytes.NewReader(payloadBytes))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusCreated {
				var response services.RecordBatchMetricsResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)
				assert.Equal(t, tt.payload["batch_id"], response.BatchID)

				// Allow async health updates to complete
				time.Sleep(50 * time.Millisecond)
			}
		})
	}
}

func TestGetMetrics(t *testing.T) {
	router, mockMetricRepo, _, _, _ := setupTestRouter()

	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	// Create test metrics
	metric1, _ := healthDomain.NewHealthMetric("api-server", "cpu_usage", healthDomain.MetricTypeGauge, 75.5, "percent", tenantID, userID)
	metric2, _ := healthDomain.NewHealthMetric("database", "connection_count", healthDomain.MetricTypeGauge, 45, "connections", tenantID, userID)

	tests := []struct {
		name           string
		queryParams    string
		expectedStatus int
		mockSetup      func()
	}{
		{
			name:           "get all metrics",
			queryParams:    "",
			expectedStatus: http.StatusOK,
			mockSetup: func() {
				mockMetricRepo.On("FindBatch", mock.Anything, mock.Anything).Return([]*healthDomain.HealthMetric{metric1, metric2}, nil)
			},
		},
		{
			name:           "filter by service",
			queryParams:    "?services=api-server",
			expectedStatus: http.StatusOK,
			mockSetup: func() {
				mockMetricRepo.On("FindBatch", mock.Anything, mock.Anything).Return([]*healthDomain.HealthMetric{metric1}, nil)
			},
		},
		{
			name:           "with pagination",
			queryParams:    "?limit=10&offset=0",
			expectedStatus: http.StatusOK,
			mockSetup: func() {
				mockMetricRepo.On("FindBatch", mock.Anything, mock.Anything).Return([]*healthDomain.HealthMetric{metric1, metric2}, nil)
			},
		},
		{
			name:           "filter by status",
			queryParams:    "?status=healthy,warning",
			expectedStatus: http.StatusOK,
			mockSetup: func() {
				mockMetricRepo.On("FindBatch", mock.Anything, mock.Anything).Return([]*healthDomain.HealthMetric{metric1}, nil)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockMetricRepo.ExpectedCalls = nil
			tt.mockSetup()

			req, _ := http.NewRequest("GET", "/api/v1/health/metrics"+tt.queryParams, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK {
				var response services.GetMetricsResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)
				assert.GreaterOrEqual(t, response.TotalCount, 0)
			}

			mockMetricRepo.AssertExpectations(t)
		})
	}
}

func TestGetServiceHealth(t *testing.T) {
	router, _, mockSnapshotRepo, _, _ := setupTestRouter()

	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	snapshot, _ := healthDomain.NewServiceHealthSnapshot("api-server", tenantID, userID)

	tests := []struct {
		name           string
		serviceName    string
		expectedStatus int
		mockSetup      func()
	}{
		{
			name:           "successful service health retrieval",
			serviceName:    "api-server",
			expectedStatus: http.StatusOK,
			mockSetup: func() {
				mockSnapshotRepo.On("FindLatestByService", mock.Anything, "api-server", mock.Anything).Return(snapshot, nil)
			},
		},
		{
			name:           "empty service name",
			serviceName:    "",
			expectedStatus: http.StatusMovedPermanently, // Gin returns 301 for trailing slash redirect
			mockSetup:      func() {},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSnapshotRepo.ExpectedCalls = nil
			tt.mockSetup()

			url := "/api/v1/health/services/" + tt.serviceName
			req, _ := http.NewRequest("GET", url, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK {
				var response services.GetServiceHealthResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)
				assert.NotNil(t, response.Snapshot)
				assert.Equal(t, tt.serviceName, response.Snapshot.ServiceName)
			}

			if tt.expectedStatus == http.StatusOK {
				mockSnapshotRepo.AssertExpectations(t)
			}
		})
	}
}

func TestGetAllServicesHealth(t *testing.T) {
	router, _, mockSnapshotRepo, _, _ := setupTestRouter()

	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	snapshot1, _ := healthDomain.NewServiceHealthSnapshot("api-server", tenantID, userID)
	snapshot2, _ := healthDomain.NewServiceHealthSnapshot("database", tenantID, userID)

	overview := &healthDomain.SystemHealthOverview{
		TotalServices:      2,
		HealthyServices:    1,
		WarningServices:    1,
		CriticalServices:   0,
		UnknownServices:    0,
		OverallHealthScore: 75.0,
		ActiveAlerts:       0,
		LastUpdated:        time.Now(),
	}

	tests := []struct {
		name           string
		queryParams    string
		expectedStatus int
		mockSetup      func()
	}{
		{
			name:           "get all services health",
			queryParams:    "",
			expectedStatus: http.StatusOK,
			mockSetup: func() {
				mockSnapshotRepo.On("FindByTimeRange", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return([]*healthDomain.ServiceHealthSnapshot{snapshot1, snapshot2}, nil).Maybe()
				mockSnapshotRepo.On("GetSystemHealthOverview", mock.Anything, mock.Anything).Return(overview, nil)
			},
		},
		{
			name:           "filter by status",
			queryParams:    "?status=healthy",
			expectedStatus: http.StatusOK,
			mockSetup: func() {
				mockSnapshotRepo.On("FindByStatus", mock.Anything, mock.Anything, mock.Anything).Return([]*healthDomain.ServiceHealthSnapshot{snapshot1}, nil).Maybe()
				mockSnapshotRepo.On("GetSystemHealthOverview", mock.Anything, mock.Anything).Return(overview, nil)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSnapshotRepo.ExpectedCalls = nil
			tt.mockSetup()

			req, _ := http.NewRequest("GET", "/api/v1/health/services"+tt.queryParams, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK {
				var response services.GetAllServicesHealthResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)
				assert.NotNil(t, response.Overview)
			}

			mockSnapshotRepo.AssertExpectations(t)
		})
	}
}

func TestPerformHealthCheck(t *testing.T) {
	router, mockMetricRepo, mockSnapshotRepo, _, _ := setupTestRouter()

	tests := []struct {
		name           string
		payload        map[string]interface{}
		expectedStatus int
		mockSetup      func()
	}{
		{
			name: "successful health check",
			payload: map[string]interface{}{
				"check_type":    "full_system",
				"service_names": []string{"api-server", "database"},
			},
			expectedStatus: http.StatusOK,
			mockSetup: func() {
				mockSnapshotRepo.On("FindLatestByService", mock.Anything, mock.Anything, mock.Anything).Return(&healthDomain.ServiceHealthSnapshot{}, nil).Maybe()
				mockMetricRepo.On("GetLatestMetrics", mock.Anything, mock.Anything, mock.Anything).Return([]*healthDomain.HealthMetric{}, nil).Maybe()

				// Create a proper system health overview with empty service summaries
				overview := &healthDomain.SystemHealthOverview{
					ServiceSummaries: []*healthDomain.ServiceHealthSummary{},
				}
				mockSnapshotRepo.On("GetSystemHealthOverview", mock.Anything, mock.Anything).Return(overview, nil)
			},
		},
		{
			name: "invalid check type",
			payload: map[string]interface{}{
				"check_type": "",
			},
			expectedStatus: http.StatusBadRequest,
			mockSetup:      func() {},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockMetricRepo.ExpectedCalls = nil
			mockSnapshotRepo.ExpectedCalls = nil
			tt.mockSetup()

			payloadBytes, _ := json.Marshal(tt.payload)
			req, _ := http.NewRequest("POST", "/api/v1/health/system/check", bytes.NewReader(payloadBytes))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK {
				var response services.PerformHealthCheckResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)
				assert.NotEmpty(t, response.CheckID)
				assert.True(t, response.Completed)
			}
		})
	}
}

func TestGetActiveAlerts(t *testing.T) {
	router, _, mockSnapshotRepo, _, _ := setupTestRouter()

	activeAlert := &healthDomain.ActiveAlert{
		AlertID:     "alert-123",
		MetricName:  "cpu_usage",
		Severity:    healthDomain.SeverityWarning,
		Message:     "High CPU usage detected",
		TriggeredAt: time.Now(),
		Value:       85.5,
		Threshold:   80.0,
	}

	tests := []struct {
		name           string
		queryParams    string
		expectedStatus int
		mockSetup      func()
	}{
		{
			name:           "get all active alerts",
			queryParams:    "",
			expectedStatus: http.StatusOK,
			mockSetup: func() {
				mockSnapshotRepo.On("GetServicesWithActiveAlerts", mock.Anything, mock.Anything).Return([]*healthDomain.ServiceHealthSnapshot{}, nil)
			},
		},
		{
			name:           "filter by service",
			queryParams:    "?services=api-server",
			expectedStatus: http.StatusOK,
			mockSetup: func() {
				mockSnapshotRepo.On("GetServicesWithActiveAlerts", mock.Anything, mock.Anything).Return([]*healthDomain.ServiceHealthSnapshot{}, nil)
			},
		},
		{
			name:           "include acknowledged alerts",
			queryParams:    "?include_acknowledged=true",
			expectedStatus: http.StatusOK,
			mockSetup: func() {
				mockSnapshotRepo.On("GetServicesWithActiveAlerts", mock.Anything, mock.Anything).Return([]*healthDomain.ServiceHealthSnapshot{}, nil)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSnapshotRepo.ExpectedCalls = nil
			tt.mockSetup()

			req, _ := http.NewRequest("GET", "/api/v1/health/alerts"+tt.queryParams, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK {
				var response services.GetActiveAlertsResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)
				assert.GreaterOrEqual(t, response.TotalCount, 0)
			}

			mockSnapshotRepo.AssertExpectations(t)
		})
	}
	_ = activeAlert // suppress unused variable warning
}

func TestCleanupOldMetrics(t *testing.T) {
	router, mockMetricRepo, _, _, _ := setupTestRouter()

	tests := []struct {
		name           string
		expectedStatus int
		mockSetup      func()
	}{
		{
			name:           "successful cleanup",
			expectedStatus: http.StatusOK,
			mockSetup: func() {
				mockMetricRepo.On("DeleteOldMetrics", mock.Anything, mock.Anything, mock.Anything).Return(int64(150), nil)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockMetricRepo.ExpectedCalls = nil
			tt.mockSetup()

			req, _ := http.NewRequest("DELETE", "/api/v1/health/cleanup/metrics", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)
				assert.Contains(t, response, "deleted_count")
				assert.Contains(t, response, "message")
			}

			mockMetricRepo.AssertExpectations(t)
		})
	}
}
