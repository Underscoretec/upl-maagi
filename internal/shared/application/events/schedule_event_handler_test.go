package events

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/domain/scheduling"
	"maagi/internal/shared/infrastructure/scheduler"
)

// ============================================================================
// Mocks
// ============================================================================

type MockTenantScheduleRepo struct {
	mock.Mock
}

func (m *MockTenantScheduleRepo) FindByID(ctx context.Context, id domain.ID) (*scheduling.TenantSchedule, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*scheduling.TenantSchedule), args.Error(1)
}

func (m *MockTenantScheduleRepo) FindByIDAndTenant(ctx context.Context, id, tenantID domain.ID) (*scheduling.TenantSchedule, error) {
	args := m.Called(ctx, id, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*scheduling.TenantSchedule), args.Error(1)
}

func (m *MockTenantScheduleRepo) FindAll(ctx context.Context, filter *scheduling.TenantScheduleFilter) ([]*scheduling.TenantSchedule, error) {
	args := m.Called(ctx, filter)
	return args.Get(0).([]*scheduling.TenantSchedule), args.Error(1)
}

func (m *MockTenantScheduleRepo) Create(ctx context.Context, schedule *scheduling.TenantSchedule) error {
	args := m.Called(ctx, schedule)
	return args.Error(0)
}

func (m *MockTenantScheduleRepo) Update(ctx context.Context, schedule *scheduling.TenantSchedule) error {
	args := m.Called(ctx, schedule)
	return args.Error(0)
}

func (m *MockTenantScheduleRepo) UpdateWithOptimisticLock(ctx context.Context, schedule *scheduling.TenantSchedule) error {
	args := m.Called(ctx, schedule)
	return args.Error(0)
}

func (m *MockTenantScheduleRepo) Delete(ctx context.Context, id domain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockTenantScheduleRepo) SoftDelete(ctx context.Context, id domain.ID, deletedBy domain.ID) error {
	args := m.Called(ctx, id, deletedBy)
	return args.Error(0)
}

func (m *MockTenantScheduleRepo) Count(ctx context.Context, filter *scheduling.TenantScheduleFilter) (int64, error) {
	args := m.Called(ctx, filter)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockTenantScheduleRepo) ExistsByTenantAndDefinition(ctx context.Context, tenantID, definitionID domain.ID) (bool, error) {
	args := m.Called(ctx, tenantID, definitionID)
	return args.Get(0).(bool), args.Error(1)
}

func (m *MockTenantScheduleRepo) FindActiveSchedulesDueForExecution(ctx context.Context, beforeTime interface{}) ([]*scheduling.TenantSchedule, error) {
	args := m.Called(ctx, beforeTime)
	return args.Get(0).([]*scheduling.TenantSchedule), args.Error(1)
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

type MockLogger struct{}

func (m *MockLogger) Info(message string, fields ...domain.Field)  {}
func (m *MockLogger) Warn(message string, fields ...domain.Field)  {}
func (m *MockLogger) Error(message string, fields ...domain.Field) {}
func (m *MockLogger) Debug(message string, fields ...domain.Field) {}

// ============================================================================
// Tests
// ============================================================================

func TestScheduleEventHandler_HandleScheduleCreated(t *testing.T) {
	t.Run("successfully registers cron job for new schedule", func(t *testing.T) {
		// Setup mocks
		scheduleRepo := new(MockTenantScheduleRepo)
		cronScheduler := new(MockCronScheduler)
		logger := &MockLogger{}

		handler := NewScheduleEventHandler(scheduleRepo, cronScheduler, logger)

		// Create test data
		scheduleID := domain.NewID()
		tenantID := domain.NewID()
		definitionID := domain.NewID()

		schedule := scheduling.NewTenantSchedule(
			tenantID,
			definitionID,
			"Test Schedule",
			"0 9 * * *",
			domain.NewID(),
		)
		schedule.ID = scheduleID

		event := services.ScheduleCreatedEvent{
			ScheduleID:     scheduleID,
			TenantID:       tenantID,
			DefinitionID:   definitionID,
			ScheduleType:   "rent_reminder",
			Name:           "Test Schedule",
			CronExpression: "0 9 * * *",
		}

		// Setup mock expectations
		scheduleRepo.On("FindByID", mock.Anything, scheduleID).Return(schedule, nil)
		cronScheduler.On("IsRegistered", scheduleID).Return(false)
		cronScheduler.On("RegisterJob", scheduleID, "0 9 * * *", "America/New_York").Return(nil)

		// Execute
		err := handler.HandleScheduleCreated(context.Background(), event)

		// Assert
		require.NoError(t, err)
		scheduleRepo.AssertExpectations(t)
		cronScheduler.AssertExpectations(t)
	})

	t.Run("skips registration if job already registered", func(t *testing.T) {
		scheduleRepo := new(MockTenantScheduleRepo)
		cronScheduler := new(MockCronScheduler)
		logger := &MockLogger{}

		handler := NewScheduleEventHandler(scheduleRepo, cronScheduler, logger)

		scheduleID := domain.NewID()
		tenantID := domain.NewID()

		schedule := scheduling.NewTenantSchedule(
			tenantID,
			domain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			domain.NewID(),
		)
		schedule.ID = scheduleID

		event := services.ScheduleCreatedEvent{
			ScheduleID: scheduleID,
			TenantID:   tenantID,
		}

		scheduleRepo.On("FindByID", mock.Anything, scheduleID).Return(schedule, nil)
		cronScheduler.On("IsRegistered", scheduleID).Return(true)

		err := handler.HandleScheduleCreated(context.Background(), event)

		require.NoError(t, err)
		scheduleRepo.AssertExpectations(t)
		cronScheduler.AssertExpectations(t)
		// RegisterJob should NOT be called
		cronScheduler.AssertNotCalled(t, "RegisterJob")
	})

	t.Run("returns error if schedule not found", func(t *testing.T) {
		scheduleRepo := new(MockTenantScheduleRepo)
		cronScheduler := new(MockCronScheduler)
		logger := &MockLogger{}

		handler := NewScheduleEventHandler(scheduleRepo, cronScheduler, logger)

		scheduleID := domain.NewID()

		event := services.ScheduleCreatedEvent{
			ScheduleID: scheduleID,
		}

		scheduleRepo.On("FindByID", mock.Anything, scheduleID).
			Return(nil, domain.NewDomainError("not_found", "Schedule not found"))

		err := handler.HandleScheduleCreated(context.Background(), event)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to find schedule")
		scheduleRepo.AssertExpectations(t)
	})
}

func TestScheduleEventHandler_HandleScheduleUpdated(t *testing.T) {
	t.Run("successfully updates cron job for active schedule", func(t *testing.T) {
		scheduleRepo := new(MockTenantScheduleRepo)
		cronScheduler := new(MockCronScheduler)
		logger := &MockLogger{}

		handler := NewScheduleEventHandler(scheduleRepo, cronScheduler, logger)

		scheduleID := domain.NewID()
		tenantID := domain.NewID()

		schedule := scheduling.NewTenantSchedule(
			tenantID,
			domain.NewID(),
			"Test Schedule",
			"0 10 * * *", // Updated cron expression
			domain.NewID(),
		)
		schedule.ID = scheduleID
		schedule.Status = scheduling.StatusActive

		event := services.ScheduleUpdatedEvent{
			ScheduleID: scheduleID,
			TenantID:   tenantID,
		}

		scheduleRepo.On("FindByID", mock.Anything, scheduleID).Return(schedule, nil)
		cronScheduler.On("UpdateJob", scheduleID, "0 10 * * *", "America/New_York").Return(nil)

		err := handler.HandleScheduleUpdated(context.Background(), event)

		require.NoError(t, err)
		scheduleRepo.AssertExpectations(t)
		cronScheduler.AssertExpectations(t)
	})

	t.Run("skips update if schedule is not active", func(t *testing.T) {
		scheduleRepo := new(MockTenantScheduleRepo)
		cronScheduler := new(MockCronScheduler)
		logger := &MockLogger{}

		handler := NewScheduleEventHandler(scheduleRepo, cronScheduler, logger)

		scheduleID := domain.NewID()
		tenantID := domain.NewID()

		schedule := scheduling.NewTenantSchedule(
			tenantID,
			domain.NewID(),
			"Test Schedule",
			"0 10 * * *",
			domain.NewID(),
		)
		schedule.ID = scheduleID
		schedule.Status = scheduling.StatusPaused

		event := services.ScheduleUpdatedEvent{
			ScheduleID: scheduleID,
			TenantID:   tenantID,
		}

		scheduleRepo.On("FindByID", mock.Anything, scheduleID).Return(schedule, nil)

		err := handler.HandleScheduleUpdated(context.Background(), event)

		require.NoError(t, err)
		scheduleRepo.AssertExpectations(t)
		// UpdateJob should NOT be called for paused schedule
		cronScheduler.AssertNotCalled(t, "UpdateJob")
	})
}

func TestScheduleEventHandler_HandleSchedulePaused(t *testing.T) {
	t.Run("successfully unregisters cron job for paused schedule", func(t *testing.T) {
		scheduleRepo := new(MockTenantScheduleRepo)
		cronScheduler := new(MockCronScheduler)
		logger := &MockLogger{}

		handler := NewScheduleEventHandler(scheduleRepo, cronScheduler, logger)

		scheduleID := domain.NewID()
		tenantID := domain.NewID()

		event := services.SchedulePausedEvent{
			ScheduleID: scheduleID,
			TenantID:   tenantID,
		}

		cronScheduler.On("IsRegistered", scheduleID).Return(true)
		cronScheduler.On("UnregisterJob", scheduleID).Return(nil)

		err := handler.HandleSchedulePaused(context.Background(), event)

		require.NoError(t, err)
		cronScheduler.AssertExpectations(t)
	})

	t.Run("skips unregister if job not registered", func(t *testing.T) {
		scheduleRepo := new(MockTenantScheduleRepo)
		cronScheduler := new(MockCronScheduler)
		logger := &MockLogger{}

		handler := NewScheduleEventHandler(scheduleRepo, cronScheduler, logger)

		scheduleID := domain.NewID()

		event := services.SchedulePausedEvent{
			ScheduleID: scheduleID,
		}

		cronScheduler.On("IsRegistered", scheduleID).Return(false)

		err := handler.HandleSchedulePaused(context.Background(), event)

		require.NoError(t, err)
		cronScheduler.AssertExpectations(t)
		// UnregisterJob should NOT be called
		cronScheduler.AssertNotCalled(t, "UnregisterJob")
	})
}

func TestScheduleEventHandler_HandleScheduleResumed(t *testing.T) {
	t.Run("successfully registers cron job for resumed schedule", func(t *testing.T) {
		scheduleRepo := new(MockTenantScheduleRepo)
		cronScheduler := new(MockCronScheduler)
		logger := &MockLogger{}

		handler := NewScheduleEventHandler(scheduleRepo, cronScheduler, logger)

		scheduleID := domain.NewID()
		tenantID := domain.NewID()

		schedule := scheduling.NewTenantSchedule(
			tenantID,
			domain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			domain.NewID(),
		)
		schedule.ID = scheduleID

		event := services.ScheduleResumedEvent{
			ScheduleID: scheduleID,
			TenantID:   tenantID,
		}

		scheduleRepo.On("FindByID", mock.Anything, scheduleID).Return(schedule, nil)
		cronScheduler.On("IsRegistered", scheduleID).Return(false)
		cronScheduler.On("RegisterJob", scheduleID, "0 9 * * *", "America/New_York").Return(nil)

		err := handler.HandleScheduleResumed(context.Background(), event)

		require.NoError(t, err)
		scheduleRepo.AssertExpectations(t)
		cronScheduler.AssertExpectations(t)
	})
}

func TestScheduleEventHandler_HandleScheduleDeleted(t *testing.T) {
	t.Run("successfully unregisters cron job for deleted schedule", func(t *testing.T) {
		scheduleRepo := new(MockTenantScheduleRepo)
		cronScheduler := new(MockCronScheduler)
		logger := &MockLogger{}

		handler := NewScheduleEventHandler(scheduleRepo, cronScheduler, logger)

		scheduleID := domain.NewID()
		tenantID := domain.NewID()

		event := services.ScheduleDeletedEvent{
			ScheduleID: scheduleID,
			TenantID:   tenantID,
		}

		cronScheduler.On("IsRegistered", scheduleID).Return(true)
		cronScheduler.On("UnregisterJob", scheduleID).Return(nil)

		err := handler.HandleScheduleDeleted(context.Background(), event)

		require.NoError(t, err)
		cronScheduler.AssertExpectations(t)
	})
}

func TestScheduleEventHandler_HandleScheduleTriggered(t *testing.T) {
	t.Run("successfully handles schedule triggered event", func(t *testing.T) {
		scheduleRepo := new(MockTenantScheduleRepo)
		cronScheduler := new(MockCronScheduler)
		logger := &MockLogger{}

		handler := NewScheduleEventHandler(scheduleRepo, cronScheduler, logger)

		scheduleID := domain.NewID()
		tenantID := domain.NewID()

		event := scheduler.ScheduleTriggeredEvent{
			ExecutionID:  domain.NewID(),
			ScheduleID:   scheduleID,
			TenantID:     tenantID,
			ScheduleType: "rent_reminder",
			EventType:    "notification.rent.reminder",
		}

		err := handler.HandleScheduleTriggered(context.Background(), event)

		require.NoError(t, err)
	})
}
