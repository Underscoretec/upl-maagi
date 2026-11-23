package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/domain/scheduling"
	"maagi/internal/shared/interfaces/http/scheduling/dto"
)

// ============================================================================
// Mocks
// ============================================================================

type MockScheduleDefinitionRepo struct {
	mock.Mock
}

func (m *MockScheduleDefinitionRepo) Create(ctx interface{}, definition *scheduling.ScheduleDefinition) error {
	args := m.Called(ctx, definition)
	return args.Error(0)
}

func (m *MockScheduleDefinitionRepo) FindByID(ctx interface{}, id domain.ID) (*scheduling.ScheduleDefinition, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*scheduling.ScheduleDefinition), args.Error(1)
}

func (m *MockScheduleDefinitionRepo) FindByScheduleType(ctx interface{}, scheduleType string) (*scheduling.ScheduleDefinition, error) {
	args := m.Called(ctx, scheduleType)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*scheduling.ScheduleDefinition), args.Error(1)
}

func (m *MockScheduleDefinitionRepo) FindAll(ctx interface{}, filter *scheduling.ScheduleDefinitionFilter) ([]*scheduling.ScheduleDefinition, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*scheduling.ScheduleDefinition), args.Error(1)
}

func (m *MockScheduleDefinitionRepo) Update(ctx interface{}, definition *scheduling.ScheduleDefinition) error {
	args := m.Called(ctx, definition)
	return args.Error(0)
}

func (m *MockScheduleDefinitionRepo) Delete(ctx interface{}, id domain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockScheduleDefinitionRepo) Count(ctx interface{}, filter *scheduling.ScheduleDefinitionFilter) (int64, error) {
	args := m.Called(ctx, filter)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockScheduleDefinitionRepo) ExistsByScheduleType(ctx interface{}, scheduleType string) (bool, error) {
	args := m.Called(ctx, scheduleType)
	return args.Get(0).(bool), args.Error(1)
}

type MockTenantScheduleRepo struct {
	mock.Mock
}

func (m *MockTenantScheduleRepo) Create(ctx interface{}, schedule *scheduling.TenantSchedule) error {
	args := m.Called(ctx, schedule)
	return args.Error(0)
}

func (m *MockTenantScheduleRepo) FindByID(ctx interface{}, id domain.ID) (*scheduling.TenantSchedule, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*scheduling.TenantSchedule), args.Error(1)
}

func (m *MockTenantScheduleRepo) FindByIDAndTenant(ctx interface{}, id, tenantID domain.ID) (*scheduling.TenantSchedule, error) {
	args := m.Called(ctx, id, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*scheduling.TenantSchedule), args.Error(1)
}

func (m *MockTenantScheduleRepo) FindAll(ctx interface{}, filter *scheduling.TenantScheduleFilter) ([]*scheduling.TenantSchedule, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*scheduling.TenantSchedule), args.Error(1)
}

func (m *MockTenantScheduleRepo) FindActiveSchedulesDueForExecution(ctx interface{}, beforeTime time.Time) ([]*scheduling.TenantSchedule, error) {
	args := m.Called(ctx, beforeTime)
	return args.Get(0).([]*scheduling.TenantSchedule), args.Error(1)
}

func (m *MockTenantScheduleRepo) Update(ctx interface{}, schedule *scheduling.TenantSchedule) error {
	args := m.Called(ctx, schedule)
	return args.Error(0)
}

func (m *MockTenantScheduleRepo) UpdateWithOptimisticLock(ctx interface{}, schedule *scheduling.TenantSchedule) error {
	args := m.Called(ctx, schedule)
	return args.Error(0)
}

func (m *MockTenantScheduleRepo) Delete(ctx interface{}, id domain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockTenantScheduleRepo) SoftDelete(ctx interface{}, id domain.ID, deletedBy domain.ID) error {
	args := m.Called(ctx, id, deletedBy)
	return args.Error(0)
}

func (m *MockTenantScheduleRepo) Count(ctx interface{}, filter *scheduling.TenantScheduleFilter) (int64, error) {
	args := m.Called(ctx, filter)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockTenantScheduleRepo) ExistsByTenantAndDefinition(ctx interface{}, tenantID, definitionID domain.ID) (bool, error) {
	args := m.Called(ctx, tenantID, definitionID)
	return args.Get(0).(bool), args.Error(1)
}

type MockScheduleExecutionRepo struct {
	mock.Mock
}

func (m *MockScheduleExecutionRepo) Create(ctx interface{}, execution *scheduling.ScheduleExecution) error {
	args := m.Called(ctx, execution)
	return args.Error(0)
}

func (m *MockScheduleExecutionRepo) FindByID(ctx interface{}, id domain.ID) (*scheduling.ScheduleExecution, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*scheduling.ScheduleExecution), args.Error(1)
}

func (m *MockScheduleExecutionRepo) FindByScheduleID(ctx interface{}, scheduleID domain.ID, filter *scheduling.ScheduleExecutionFilter) ([]*scheduling.ScheduleExecution, error) {
	args := m.Called(ctx, scheduleID, filter)
	return args.Get(0).([]*scheduling.ScheduleExecution), args.Error(1)
}

func (m *MockScheduleExecutionRepo) FindLatestByScheduleID(ctx interface{}, scheduleID domain.ID) (*scheduling.ScheduleExecution, error) {
	args := m.Called(ctx, scheduleID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*scheduling.ScheduleExecution), args.Error(1)
}

func (m *MockScheduleExecutionRepo) Update(ctx interface{}, execution *scheduling.ScheduleExecution) error {
	args := m.Called(ctx, execution)
	return args.Error(0)
}

func (m *MockScheduleExecutionRepo) Delete(ctx interface{}, id domain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockScheduleExecutionRepo) DeleteOlderThan(ctx interface{}, beforeDate time.Time) (int64, error) {
	args := m.Called(ctx, beforeDate)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockScheduleExecutionRepo) Count(ctx interface{}, filter *scheduling.ScheduleExecutionFilter) (int64, error) {
	args := m.Called(ctx, filter)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockScheduleExecutionRepo) GetStatisticsByScheduleID(ctx interface{}, scheduleID domain.ID) (*scheduling.ExecutionStatistics, error) {
	args := m.Called(ctx, scheduleID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*scheduling.ExecutionStatistics), args.Error(1)
}

type MockCronScheduler struct {
	mock.Mock
}

func (m *MockCronScheduler) RegisterJob(scheduleID domain.ID, cronExpression string, timezone string) error {
	args := m.Called(scheduleID, cronExpression, timezone)
	return args.Error(0)
}

func (m *MockCronScheduler) UnregisterJob(scheduleID domain.ID) error {
	args := m.Called(scheduleID)
	return args.Error(0)
}

func (m *MockCronScheduler) UpdateJob(scheduleID domain.ID, cronExpression string, timezone string) error {
	args := m.Called(scheduleID, cronExpression, timezone)
	return args.Error(0)
}

func (m *MockCronScheduler) IsRegistered(scheduleID domain.ID) bool {
	args := m.Called(scheduleID)
	return args.Get(0).(bool)
}

type MockEventPublisher struct {
	mock.Mock
}

func (m *MockEventPublisher) Publish(ctx interface{}, event interface{}) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}

type MockLogger struct{}

func (m *MockLogger) Info(message string, fields ...domain.Field)  {}
func (m *MockLogger) Warn(message string, fields ...domain.Field)  {}
func (m *MockLogger) Error(message string, fields ...domain.Field) {}
func (m *MockLogger) Debug(message string, fields ...domain.Field) {}

// ============================================================================
// ScheduleDefinitionHandler Tests
// ============================================================================

func TestScheduleDefinitionHandler_ListDefinitions(t *testing.T) {
	t.Run("successfully lists all definitions", func(t *testing.T) {
		// Setup mocks
		defRepo := new(MockScheduleDefinitionRepo)
		logger := &MockLogger{}

		handler := NewScheduleDefinitionHandler(defRepo, logger)

		// Create test data
		definitions := []*scheduling.ScheduleDefinition{
			scheduling.NewScheduleDefinition(
				"rent_reminder",
				"Rent Reminder",
				scheduling.CategoryNotification,
				"notification.rent.reminder",
				"notification-events",
			),
			scheduling.NewScheduleDefinition(
				"lease_expiry_notice",
				"Lease Expiry Notice",
				scheduling.CategoryNotification,
				"notification.lease.expiry",
				"notification-events",
			),
		}

		// Setup mock expectations
		defRepo.On("FindAll", mock.Anything, mock.AnythingOfType("*scheduling.ScheduleDefinitionFilter")).
			Return(definitions, nil)

		// Create test request
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/schedules/definitions", nil)
		c.Set("user_id", domain.NewID())

		// Execute
		handler.ListDefinitions(c)

		// Assert
		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		assert.True(t, response["success"].(bool))
		data := response["data"].(map[string]interface{})
		assert.Equal(t, float64(2), data["total"])

		defRepo.AssertExpectations(t)
	})

	t.Run("filters by category", func(t *testing.T) {
		defRepo := new(MockScheduleDefinitionRepo)
		logger := &MockLogger{}

		handler := NewScheduleDefinitionHandler(defRepo, logger)

		definitions := []*scheduling.ScheduleDefinition{
			scheduling.NewScheduleDefinition(
				"rent_reminder",
				"Rent Reminder",
				scheduling.CategoryNotification,
				"notification.rent.reminder",
				"notification-events",
			),
		}

		defRepo.On("FindAll", mock.Anything, mock.MatchedBy(func(filter *scheduling.ScheduleDefinitionFilter) bool {
			return filter.Category != nil && *filter.Category == scheduling.CategoryNotification
		})).Return(definitions, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/schedules/definitions?category=notification", nil)
		c.Set("user_id", domain.NewID())

		handler.ListDefinitions(c)

		assert.Equal(t, http.StatusOK, w.Code)
		defRepo.AssertExpectations(t)
	})

	t.Run("returns unauthorized when user not authenticated", func(t *testing.T) {
		defRepo := new(MockScheduleDefinitionRepo)
		logger := &MockLogger{}

		handler := NewScheduleDefinitionHandler(defRepo, logger)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/schedules/definitions", nil)

		handler.ListDefinitions(c)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestScheduleDefinitionHandler_GetDefinition(t *testing.T) {
	t.Run("successfully gets definition by type", func(t *testing.T) {
		defRepo := new(MockScheduleDefinitionRepo)
		logger := &MockLogger{}

		handler := NewScheduleDefinitionHandler(defRepo, logger)

		definition := scheduling.NewScheduleDefinition(
			"rent_reminder",
			"Rent Reminder",
			scheduling.CategoryNotification,
			"notification.rent.reminder",
			"notification-events",
		)

		defRepo.On("FindByScheduleType", mock.Anything, "rent_reminder").
			Return(definition, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/schedules/definitions/rent_reminder", nil)
		c.Params = gin.Params{{Key: "type", Value: "rent_reminder"}}
		c.Set("user_id", domain.NewID())

		handler.GetDefinition(c)

		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		assert.True(t, response["success"].(bool))
		data := response["data"].(map[string]interface{})
		assert.Equal(t, "rent_reminder", data["schedule_type"])

		defRepo.AssertExpectations(t)
	})

	t.Run("returns not found when definition does not exist", func(t *testing.T) {
		defRepo := new(MockScheduleDefinitionRepo)
		logger := &MockLogger{}

		handler := NewScheduleDefinitionHandler(defRepo, logger)

		defRepo.On("FindByScheduleType", mock.Anything, "nonexistent").
			Return(nil, domain.NewDomainError("not_found", "Definition not found"))

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/schedules/definitions/nonexistent", nil)
		c.Params = gin.Params{{Key: "type", Value: "nonexistent"}}
		c.Set("user_id", domain.NewID())

		handler.GetDefinition(c)

		assert.Equal(t, http.StatusNotFound, w.Code)
		defRepo.AssertExpectations(t)
	})
}

// ============================================================================
// TenantScheduleHandler Tests
// ============================================================================

func TestTenantScheduleHandler_CreateSchedule(t *testing.T) {
	t.Run("successfully creates schedule", func(t *testing.T) {
		// Setup mocks
		defRepo := new(MockScheduleDefinitionRepo)
		scheduleRepo := new(MockTenantScheduleRepo)
		executionRepo := new(MockScheduleExecutionRepo)
		cronScheduler := new(MockCronScheduler)
		eventPublisher := new(MockEventPublisher)
		logger := &MockLogger{}

		schedulerService := services.NewUniversalSchedulerService(defRepo, scheduleRepo, cronScheduler, eventPublisher)
		executionService := services.NewScheduleExecutionService(executionRepo, scheduleRepo, eventPublisher)

		handler := NewTenantScheduleHandler(
			schedulerService,
			executionService,
			defRepo,
			scheduleRepo,
			executionRepo,
			logger,
		)

		// Create test data
		tenantID := domain.NewID()
		userID := domain.NewID()
		definitionID := domain.NewID()

		definition := scheduling.NewScheduleDefinition(
			"rent_reminder",
			"Rent Reminder",
			scheduling.CategoryNotification,
			"notification.rent.reminder",
			"notification-events",
		)
		definition.ID = definitionID

		// Setup mock expectations
		defRepo.On("FindByID", mock.Anything, definitionID).Return(definition, nil)
		scheduleRepo.On("ExistsByTenantAndDefinition", mock.Anything, tenantID, definitionID).Return(false, nil)
		scheduleRepo.On("Create", mock.Anything, mock.AnythingOfType("*scheduling.TenantSchedule")).Return(nil)
		cronScheduler.On("RegisterJob", mock.AnythingOfType("domain.ID"), "0 9 * * *", "America/New_York").Return(nil)
		eventPublisher.On("Publish", mock.Anything, mock.Anything).Return(nil)

		// Create request
		reqBody := dto.CreateScheduleRequest{
			DefinitionID:   definitionID.String(),
			Name:           "My Rent Reminder",
			CronExpression: "0 9 * * *",
			Timezone:       "America/New_York",
		}

		body, _ := json.Marshal(reqBody)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/schedules", bytes.NewBuffer(body))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("user_id", userID)
		c.Set("tenant_id", tenantID)

		// Execute
		handler.CreateSchedule(c)

		// Assert
		assert.Equal(t, http.StatusCreated, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		assert.True(t, response["success"].(bool))

		defRepo.AssertExpectations(t)
		scheduleRepo.AssertExpectations(t)
		cronScheduler.AssertExpectations(t)
	})

	t.Run("returns conflict when duplicate schedule exists", func(t *testing.T) {
		defRepo := new(MockScheduleDefinitionRepo)
		scheduleRepo := new(MockTenantScheduleRepo)
		executionRepo := new(MockScheduleExecutionRepo)
		cronScheduler := new(MockCronScheduler)
		eventPublisher := new(MockEventPublisher)
		logger := &MockLogger{}

		schedulerService := services.NewUniversalSchedulerService(defRepo, scheduleRepo, cronScheduler, eventPublisher)
		executionService := services.NewScheduleExecutionService(executionRepo, scheduleRepo, eventPublisher)

		handler := NewTenantScheduleHandler(
			schedulerService,
			executionService,
			defRepo,
			scheduleRepo,
			executionRepo,
			logger,
		)

		tenantID := domain.NewID()
		userID := domain.NewID()
		definitionID := domain.NewID()

		definition := scheduling.NewScheduleDefinition(
			"rent_reminder",
			"Rent Reminder",
			scheduling.CategoryNotification,
			"notification.rent.reminder",
			"notification-events",
		)
		definition.ID = definitionID

		defRepo.On("FindByID", mock.Anything, definitionID).Return(definition, nil)
		scheduleRepo.On("ExistsByTenantAndDefinition", mock.Anything, tenantID, definitionID).Return(true, nil)

		reqBody := dto.CreateScheduleRequest{
			DefinitionID:   definitionID.String(),
			Name:           "My Rent Reminder",
			CronExpression: "0 9 * * *",
		}

		body, _ := json.Marshal(reqBody)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/schedules", bytes.NewBuffer(body))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("user_id", userID)
		c.Set("tenant_id", tenantID)

		handler.CreateSchedule(c)

		assert.Equal(t, http.StatusConflict, w.Code)

		defRepo.AssertExpectations(t)
		scheduleRepo.AssertExpectations(t)
	})
}

func TestTenantScheduleHandler_GetSchedule(t *testing.T) {
	t.Run("successfully gets schedule", func(t *testing.T) {
		scheduleRepo := new(MockTenantScheduleRepo)
		logger := &MockLogger{}

		handler := NewTenantScheduleHandler(
			nil, nil, nil, scheduleRepo, nil, logger,
		)

		tenantID := domain.NewID()
		scheduleID := domain.NewID()

		schedule := scheduling.NewTenantSchedule(
			tenantID,
			domain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			domain.NewID(),
		)
		schedule.ID = scheduleID

		scheduleRepo.On("FindByIDAndTenant", mock.Anything, scheduleID, tenantID).
			Return(schedule, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/schedules/%s", scheduleID), nil)
		c.Params = gin.Params{{Key: "id", Value: scheduleID.String()}}
		c.Set("tenant_id", tenantID)

		handler.GetSchedule(c)

		assert.Equal(t, http.StatusOK, w.Code)
		scheduleRepo.AssertExpectations(t)
	})

	t.Run("returns not found when schedule does not belong to tenant", func(t *testing.T) {
		scheduleRepo := new(MockTenantScheduleRepo)
		logger := &MockLogger{}

		handler := NewTenantScheduleHandler(
			nil, nil, nil, scheduleRepo, nil, logger,
		)

		tenantID := domain.NewID()
		scheduleID := domain.NewID()

		scheduleRepo.On("FindByIDAndTenant", mock.Anything, scheduleID, tenantID).
			Return(nil, domain.NewDomainError("not_found", "Schedule not found"))

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/schedules/%s", scheduleID), nil)
		c.Params = gin.Params{{Key: "id", Value: scheduleID.String()}}
		c.Set("tenant_id", tenantID)

		handler.GetSchedule(c)

		assert.Equal(t, http.StatusNotFound, w.Code)
		scheduleRepo.AssertExpectations(t)
	})
}

func TestTenantScheduleHandler_ListSchedules(t *testing.T) {
	t.Run("successfully lists schedules with pagination", func(t *testing.T) {
		defRepo := new(MockScheduleDefinitionRepo)
		scheduleRepo := new(MockTenantScheduleRepo)
		executionRepo := new(MockScheduleExecutionRepo)
		cronScheduler := new(MockCronScheduler)
		eventPublisher := new(MockEventPublisher)
		logger := &MockLogger{}

		schedulerService := services.NewUniversalSchedulerService(defRepo, scheduleRepo, cronScheduler, eventPublisher)
		executionService := services.NewScheduleExecutionService(executionRepo, scheduleRepo, eventPublisher)

		handler := NewTenantScheduleHandler(
			schedulerService,
			executionService,
			defRepo,
			scheduleRepo,
			executionRepo,
			logger,
		)

		tenantID := domain.NewID()

		schedules := []*scheduling.TenantSchedule{
			scheduling.NewTenantSchedule(tenantID, domain.NewID(), "Schedule 1", "0 9 * * *", domain.NewID()),
			scheduling.NewTenantSchedule(tenantID, domain.NewID(), "Schedule 2", "0 10 * * *", domain.NewID()),
		}

		scheduleRepo.On("FindAll", mock.Anything, mock.AnythingOfType("*scheduling.TenantScheduleFilter")).
			Return(schedules, nil)
		scheduleRepo.On("Count", mock.Anything, mock.AnythingOfType("*scheduling.TenantScheduleFilter")).
			Return(int64(2), nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/schedules?limit=10&offset=0", nil)
		c.Set("tenant_id", tenantID)

		handler.ListSchedules(c)

		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		assert.True(t, response["success"].(bool))
		data := response["data"].(map[string]interface{})
		assert.Equal(t, float64(2), data["total"])

		scheduleRepo.AssertExpectations(t)
	})
}
