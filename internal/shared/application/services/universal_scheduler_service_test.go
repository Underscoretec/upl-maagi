package services

import (
	"context"
	"testing"
	"time"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/domain/scheduling"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// ============================================================================
// Mocks
// ============================================================================

type MockScheduleDefinitionRepo struct {
	mock.Mock
}

func (m *MockScheduleDefinitionRepo) Create(ctx context.Context, definition *scheduling.ScheduleDefinition) error {
	args := m.Called(ctx, definition)
	return args.Error(0)
}

func (m *MockScheduleDefinitionRepo) FindByID(ctx context.Context, id domain.ID) (*scheduling.ScheduleDefinition, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*scheduling.ScheduleDefinition), args.Error(1)
}

func (m *MockScheduleDefinitionRepo) FindByScheduleType(ctx context.Context, scheduleType string) (*scheduling.ScheduleDefinition, error) {
	args := m.Called(ctx, scheduleType)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*scheduling.ScheduleDefinition), args.Error(1)
}

func (m *MockScheduleDefinitionRepo) FindAll(ctx context.Context, filter *scheduling.ScheduleDefinitionFilter) ([]*scheduling.ScheduleDefinition, error) {
	args := m.Called(ctx, filter)
	return args.Get(0).([]*scheduling.ScheduleDefinition), args.Error(1)
}

func (m *MockScheduleDefinitionRepo) Update(ctx context.Context, definition *scheduling.ScheduleDefinition) error {
	args := m.Called(ctx, definition)
	return args.Error(0)
}

func (m *MockScheduleDefinitionRepo) Delete(ctx context.Context, id domain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockScheduleDefinitionRepo) Count(ctx context.Context, filter *scheduling.ScheduleDefinitionFilter) (int64, error) {
	args := m.Called(ctx, filter)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockScheduleDefinitionRepo) ExistsByScheduleType(ctx context.Context, scheduleType string) (bool, error) {
	args := m.Called(ctx, scheduleType)
	return args.Get(0).(bool), args.Error(1)
}

type MockTenantScheduleRepo struct {
	mock.Mock
}

func (m *MockTenantScheduleRepo) Create(ctx context.Context, schedule *scheduling.TenantSchedule) error {
	args := m.Called(ctx, schedule)
	return args.Error(0)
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

func (m *MockTenantScheduleRepo) FindActiveSchedulesDueForExecution(ctx context.Context, beforeTime time.Time) ([]*scheduling.TenantSchedule, error) {
	args := m.Called(ctx, beforeTime)
	return args.Get(0).([]*scheduling.TenantSchedule), args.Error(1)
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

func (m *MockTenantScheduleRepo) FindCalendarEventsByDateRange(ctx context.Context, tenantID domain.ID, startDate, endDate time.Time) ([]*scheduling.TenantSchedule, error) {
	args := m.Called(ctx, tenantID, startDate, endDate)
	return args.Get(0).([]*scheduling.TenantSchedule), args.Error(1)
}

func (m *MockTenantScheduleRepo) FindCalendarEventsByDateRangeForUser(ctx context.Context, tenantID, userID domain.ID, startDate, endDate time.Time) ([]*scheduling.TenantSchedule, error) {
	args := m.Called(ctx, tenantID, userID, startDate, endDate)
	return args.Get(0).([]*scheduling.TenantSchedule), args.Error(1)
}

func (m *MockTenantScheduleRepo) FindOneTimeEventsByDateRange(ctx context.Context, tenantID domain.ID, startDate, endDate time.Time) ([]*scheduling.TenantSchedule, error) {
	args := m.Called(ctx, tenantID, startDate, endDate)
	return args.Get(0).([]*scheduling.TenantSchedule), args.Error(1)
}

func (m *MockTenantScheduleRepo) FindAllActive(ctx context.Context) ([]*scheduling.TenantSchedule, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*scheduling.TenantSchedule), args.Error(1)
}

func (m *MockTenantScheduleRepo) FindRecurringSchedules(ctx context.Context, tenantID domain.ID, isActive *bool) ([]*scheduling.TenantSchedule, error) {
	args := m.Called(ctx, tenantID, isActive)
	return args.Get(0).([]*scheduling.TenantSchedule), args.Error(1)
}

func (m *MockTenantScheduleRepo) FindByOccurrenceType(ctx context.Context, tenantID domain.ID, occurrenceType scheduling.OccurrenceType) ([]*scheduling.TenantSchedule, error) {
	args := m.Called(ctx, tenantID, occurrenceType)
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

func (m *MockCronScheduler) GetJobCount() int {
	args := m.Called()
	return args.Get(0).(int)
}

func (m *MockCronScheduler) ListJobs() []domain.ID {
	args := m.Called()
	return args.Get(0).([]domain.ID)
}

func (m *MockCronScheduler) GetNextRun(scheduleID domain.ID) (*time.Time, error) {
	args := m.Called(scheduleID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*time.Time), args.Error(1)
}

func (m *MockCronScheduler) HealthCheck() error {
	args := m.Called()
	return args.Error(0)
}

type MockEventPublisher struct {
	mock.Mock
}

func (m *MockEventPublisher) Publish(ctx context.Context, event interface{}) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}

// ============================================================================
// UniversalSchedulerService Tests
// ============================================================================

func TestUniversalSchedulerService_CreateSchedule(t *testing.T) {
	ctx := context.Background()

	t.Run("successfully creates schedule", func(t *testing.T) {
		// Setup mocks
		defRepo := new(MockScheduleDefinitionRepo)
		scheduleRepo := new(MockTenantScheduleRepo)
		cronScheduler := new(MockCronScheduler)
		eventPublisher := new(MockEventPublisher)

		service := NewUniversalSchedulerService(defRepo, scheduleRepo, cronScheduler, eventPublisher)

		// Setup test data
		tenantID := domain.NewID()
		definitionID := domain.NewID()
		createdBy := domain.NewID()

		definition := scheduling.NewScheduleDefinition(
			"test_schedule",
			"Test Schedule",
			scheduling.CategoryNotification,
			"schedule.test.triggered",
			"notification-events",
		)

		// Setup mock expectations
		defRepo.On("FindByID", ctx, definitionID).Return(definition, nil)
		scheduleRepo.On("ExistsByTenantAndDefinition", ctx, tenantID, definitionID).Return(false, nil)
		scheduleRepo.On("Create", ctx, mock.AnythingOfType("*scheduling.TenantSchedule")).Return(nil)
		cronScheduler.On("RegisterJob", mock.AnythingOfType("domain.ID"), "0 9 * * *", "America/New_York").Return(nil)
		eventPublisher.On("Publish", ctx, mock.AnythingOfType("ScheduleCreatedEvent")).Return(nil)

		// Execute
		req := CreateScheduleRequest{
			TenantID:       tenantID,
			DefinitionID:   definitionID,
			Name:           "Test Schedule",
			CronExpression: "0 9 * * *",
			Timezone:       "America/New_York",
			Config:         make(map[string]interface{}),
			CreatedBy:      createdBy,
		}

		schedule, err := service.CreateSchedule(ctx, req)

		// Assert
		require.NoError(t, err)
		assert.NotNil(t, schedule)
		assert.Equal(t, "Test Schedule", schedule.Name)
		assert.Equal(t, tenantID, schedule.TenantID)

		defRepo.AssertExpectations(t)
		scheduleRepo.AssertExpectations(t)
		cronScheduler.AssertExpectations(t)
		eventPublisher.AssertExpectations(t)
	})

	t.Run("fails when definition is inactive", func(t *testing.T) {
		defRepo := new(MockScheduleDefinitionRepo)
		scheduleRepo := new(MockTenantScheduleRepo)
		cronScheduler := new(MockCronScheduler)
		eventPublisher := new(MockEventPublisher)

		service := NewUniversalSchedulerService(defRepo, scheduleRepo, cronScheduler, eventPublisher)

		definition := scheduling.NewScheduleDefinition(
			"test_schedule",
			"Test Schedule",
			scheduling.CategoryNotification,
			"test.event",
			"test-stream",
		)
		definition.IsActive = false

		defRepo.On("FindByID", ctx, mock.AnythingOfType("domain.ID")).Return(definition, nil)

		req := CreateScheduleRequest{
			TenantID:       domain.NewID(),
			DefinitionID:   domain.NewID(),
			Name:           "Test",
			CronExpression: "0 9 * * *",
			CreatedBy:      domain.NewID(),
		}

		_, err := service.CreateSchedule(ctx, req)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "inactive_definition")
	})

	t.Run("fails when duplicate schedule exists", func(t *testing.T) {
		defRepo := new(MockScheduleDefinitionRepo)
		scheduleRepo := new(MockTenantScheduleRepo)
		cronScheduler := new(MockCronScheduler)
		eventPublisher := new(MockEventPublisher)

		service := NewUniversalSchedulerService(defRepo, scheduleRepo, cronScheduler, eventPublisher)

		tenantID := domain.NewID()
		definitionID := domain.NewID()

		definition := scheduling.NewScheduleDefinition(
			"test_schedule",
			"Test Schedule",
			scheduling.CategoryNotification,
			"test.event",
			"test-stream",
		)

		defRepo.On("FindByID", ctx, definitionID).Return(definition, nil)
		scheduleRepo.On("ExistsByTenantAndDefinition", ctx, tenantID, definitionID).Return(true, nil)

		req := CreateScheduleRequest{
			TenantID:       tenantID,
			DefinitionID:   definitionID,
			Name:           "Test",
			CronExpression: "0 9 * * *",
			Config:         make(map[string]interface{}),
			CreatedBy:      domain.NewID(),
		}

		_, err := service.CreateSchedule(ctx, req)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "duplicate_schedule")
	})
}

func TestUniversalSchedulerService_PauseSchedule(t *testing.T) {
	ctx := context.Background()

	t.Run("successfully pauses schedule", func(t *testing.T) {
		defRepo := new(MockScheduleDefinitionRepo)
		scheduleRepo := new(MockTenantScheduleRepo)
		cronScheduler := new(MockCronScheduler)
		eventPublisher := new(MockEventPublisher)

		service := NewUniversalSchedulerService(defRepo, scheduleRepo, cronScheduler, eventPublisher)

		scheduleID := domain.NewID()
		tenantID := domain.NewID()
		updatedBy := domain.NewID()

		schedule, _ := scheduling.NewTenantSchedule(
			tenantID,
			domain.NewID(),
			domain.NewID(),
			"Test Schedule",
			"America/New_York",
			"0 9 * * *",
			map[string]interface{}{},
		)

		scheduleRepo.On("FindByIDAndTenant", ctx, scheduleID, tenantID).Return(schedule, nil)
		scheduleRepo.On("UpdateWithOptimisticLock", ctx, mock.AnythingOfType("*scheduling.TenantSchedule")).Return(nil)
		cronScheduler.On("IsRegistered", scheduleID).Return(true)
		cronScheduler.On("UnregisterJob", scheduleID).Return(nil)
		eventPublisher.On("Publish", ctx, mock.AnythingOfType("SchedulePausedEvent")).Return(nil)

		err := service.PauseSchedule(ctx, scheduleID, tenantID, updatedBy)

		require.NoError(t, err)
		scheduleRepo.AssertExpectations(t)
		cronScheduler.AssertExpectations(t)
	})
}

func TestUniversalSchedulerService_ResumeSchedule(t *testing.T) {
	ctx := context.Background()

	t.Run("successfully resumes schedule", func(t *testing.T) {
		defRepo := new(MockScheduleDefinitionRepo)
		scheduleRepo := new(MockTenantScheduleRepo)
		cronScheduler := new(MockCronScheduler)
		eventPublisher := new(MockEventPublisher)

		service := NewUniversalSchedulerService(defRepo, scheduleRepo, cronScheduler, eventPublisher)

		scheduleID := domain.NewID()
		tenantID := domain.NewID()
		updatedBy := domain.NewID()

		schedule, _ := scheduling.NewTenantSchedule(
			tenantID,
			domain.NewID(),
			domain.NewID(),
			"Test Schedule",
			"America/New_York",
			"0 9 * * *",
			map[string]interface{}{},
		)
		_ = schedule.Pause(updatedBy)

		scheduleRepo.On("FindByIDAndTenant", ctx, scheduleID, tenantID).Return(schedule, nil)
		scheduleRepo.On("UpdateWithOptimisticLock", ctx, mock.AnythingOfType("*scheduling.TenantSchedule")).Return(nil)
		cronScheduler.On("RegisterJob", scheduleID, "0 9 * * *", "America/New_York").Return(nil)
		eventPublisher.On("Publish", ctx, mock.AnythingOfType("ScheduleResumedEvent")).Return(nil)

		err := service.ResumeSchedule(ctx, scheduleID, tenantID, updatedBy)

		require.NoError(t, err)
		scheduleRepo.AssertExpectations(t)
		cronScheduler.AssertExpectations(t)
	})
}

func TestUniversalSchedulerService_DeleteSchedule(t *testing.T) {
	ctx := context.Background()

	t.Run("successfully deletes schedule", func(t *testing.T) {
		defRepo := new(MockScheduleDefinitionRepo)
		scheduleRepo := new(MockTenantScheduleRepo)
		cronScheduler := new(MockCronScheduler)
		eventPublisher := new(MockEventPublisher)

		service := NewUniversalSchedulerService(defRepo, scheduleRepo, cronScheduler, eventPublisher)

		scheduleID := domain.NewID()
		tenantID := domain.NewID()
		deletedBy := domain.NewID()

		schedule, _ := scheduling.NewTenantSchedule(
			tenantID,
			domain.NewID(),
			domain.NewID(),
			"Test Schedule",
			"America/New_York",
			"0 9 * * *",
			map[string]interface{}{},
		)

		scheduleRepo.On("FindByIDAndTenant", ctx, scheduleID, tenantID).Return(schedule, nil)
		scheduleRepo.On("SoftDelete", ctx, scheduleID, deletedBy).Return(nil)
		cronScheduler.On("IsRegistered", scheduleID).Return(true)
		cronScheduler.On("UnregisterJob", scheduleID).Return(nil)
		eventPublisher.On("Publish", ctx, mock.AnythingOfType("ScheduleDeletedEvent")).Return(nil)

		err := service.DeleteSchedule(ctx, scheduleID, tenantID, deletedBy)

		require.NoError(t, err)
		scheduleRepo.AssertExpectations(t)
		cronScheduler.AssertExpectations(t)
	})
}

func TestUniversalSchedulerService_ListSchedules(t *testing.T) {
	ctx := context.Background()

	t.Run("returns schedules with tenant filter", func(t *testing.T) {
		defRepo := new(MockScheduleDefinitionRepo)
		scheduleRepo := new(MockTenantScheduleRepo)
		cronScheduler := new(MockCronScheduler)
		eventPublisher := new(MockEventPublisher)

		service := NewUniversalSchedulerService(defRepo, scheduleRepo, cronScheduler, eventPublisher)

		tenantID := domain.NewID()
		schedule1, _ := scheduling.NewTenantSchedule(tenantID, domain.NewID(), domain.NewID(), "Schedule 1", "America/New_York", "0 9 * * *", map[string]interface{}{})
		schedule2, _ := scheduling.NewTenantSchedule(tenantID, domain.NewID(), domain.NewID(), "Schedule 2", "America/New_York", "0 10 * * *", map[string]interface{}{})
		expectedSchedules := []*scheduling.TenantSchedule{schedule1, schedule2}

		scheduleRepo.On("FindAll", ctx, mock.MatchedBy(func(filter *scheduling.TenantScheduleFilter) bool {
			return filter.TenantID != nil && *filter.TenantID == tenantID
		})).Return(expectedSchedules, nil)

		schedules, err := service.ListSchedules(ctx, tenantID, nil)

		require.NoError(t, err)
		assert.Len(t, schedules, 2)
		scheduleRepo.AssertExpectations(t)
	})
}

// ============================================================================
// Occurrence Type Validation Tests (Service Layer)
// ============================================================================

func TestUniversalSchedulerService_CreateSchedule_OneTime(t *testing.T) {
	ctx := context.Background()

	t.Run("creates one-time event with event_start_time", func(t *testing.T) {
		// Setup mocks
		defRepo := new(MockScheduleDefinitionRepo)
		scheduleRepo := new(MockTenantScheduleRepo)
		cronScheduler := new(MockCronScheduler)
		eventPublisher := new(MockEventPublisher)

		service := NewUniversalSchedulerService(defRepo, scheduleRepo, cronScheduler, eventPublisher)

		// Setup test data
		tenantID := domain.NewID()
		definitionID := domain.NewID()
		createdBy := domain.NewID()
		eventStartTime := time.Now().Add(24 * time.Hour)

		definition := scheduling.NewScheduleDefinition(
			"calendar_event",
			"Calendar Event",
			scheduling.CategoryNotification,
			"calendar.event.triggered",
			"notification-events",
		)

		// Setup mock expectations
		defRepo.On("FindByID", ctx, definitionID).Return(definition, nil)
		// Skip duplicate check for one-time events
		scheduleRepo.On("Create", ctx, mock.AnythingOfType("*scheduling.TenantSchedule")).Return(nil)
		// One-time events should NOT register with cron
		eventPublisher.On("Publish", ctx, mock.AnythingOfType("ScheduleCreatedEvent")).Return(nil)

		// Execute
		req := CreateScheduleRequest{
			TenantID:       tenantID,
			DefinitionID:   definitionID,
			Name:           "One-Time Event",
			CronExpression: "", // Empty cron for one-time
			Timezone:       "America/New_York",
			OccurrenceType: scheduling.OccurrenceTypeOneTime,
			EventStartTime: &eventStartTime,
			Config:         make(map[string]interface{}),
			CreatedBy:      createdBy,
		}

		schedule, err := service.CreateSchedule(ctx, req)

		// Assert
		require.NoError(t, err)
		assert.NotNil(t, schedule)
		assert.Equal(t, "One-Time Event", schedule.Name)
		assert.Equal(t, scheduling.OccurrenceTypeOneTime, schedule.OccurrenceType)
		assert.NotNil(t, schedule.EventStartTime)
		assert.Equal(t, eventStartTime, *schedule.EventStartTime)
		assert.Equal(t, "", schedule.CronExpression) // Cron should be cleared
		assert.Equal(t, &eventStartTime, schedule.NextRunAt) // NextRunAt should be EventStartTime

		defRepo.AssertExpectations(t)
		scheduleRepo.AssertExpectations(t)
		// Verify RegisterJob was NOT called for one-time events
		cronScheduler.AssertNotCalled(t, "RegisterJob")
		eventPublisher.AssertExpectations(t)
	})

	t.Run("allows multiple one-time events (no duplicate check)", func(t *testing.T) {
		defRepo := new(MockScheduleDefinitionRepo)
		scheduleRepo := new(MockTenantScheduleRepo)
		cronScheduler := new(MockCronScheduler)
		eventPublisher := new(MockEventPublisher)

		service := NewUniversalSchedulerService(defRepo, scheduleRepo, cronScheduler, eventPublisher)

		tenantID := domain.NewID()
		definitionID := domain.NewID()
		eventStartTime := time.Now().Add(24 * time.Hour)

		definition := scheduling.NewScheduleDefinition(
			"calendar_event",
			"Calendar Event",
			scheduling.CategoryNotification,
			"calendar.event.triggered",
			"notification-events",
		)

		// Setup mocks - no duplicate check call
		defRepo.On("FindByID", ctx, definitionID).Return(definition, nil)
		scheduleRepo.On("Create", ctx, mock.AnythingOfType("*scheduling.TenantSchedule")).Return(nil)
		eventPublisher.On("Publish", ctx, mock.AnythingOfType("ScheduleCreatedEvent")).Return(nil)

		req := CreateScheduleRequest{
			TenantID:       tenantID,
			DefinitionID:   definitionID,
			Name:           "Event 1",
			OccurrenceType: scheduling.OccurrenceTypeOneTime,
			EventStartTime: &eventStartTime,
			Config:         make(map[string]interface{}),
			CreatedBy:      domain.NewID(),
		}

		_, err := service.CreateSchedule(ctx, req)

		require.NoError(t, err)
		// Verify ExistsByTenantAndDefinition was NOT called for one-time events
		scheduleRepo.AssertNotCalled(t, "ExistsByTenantAndDefinition")
	})

	t.Run("fails when event_start_time is missing", func(t *testing.T) {
		defRepo := new(MockScheduleDefinitionRepo)
		scheduleRepo := new(MockTenantScheduleRepo)
		cronScheduler := new(MockCronScheduler)
		eventPublisher := new(MockEventPublisher)

		service := NewUniversalSchedulerService(defRepo, scheduleRepo, cronScheduler, eventPublisher)

		tenantID := domain.NewID()
		definitionID := domain.NewID()

		definition := scheduling.NewScheduleDefinition(
			"calendar_event",
			"Calendar Event",
			scheduling.CategoryNotification,
			"calendar.event.triggered",
			"notification-events",
		)

		defRepo.On("FindByID", ctx, definitionID).Return(definition, nil)
		scheduleRepo.On("Create", ctx, mock.AnythingOfType("*scheduling.TenantSchedule")).Return(nil)

		req := CreateScheduleRequest{
			TenantID:       tenantID,
			DefinitionID:   definitionID,
			Name:           "One-Time Event",
			OccurrenceType: scheduling.OccurrenceTypeOneTime,
			EventStartTime: nil, // Missing!
			Config:         make(map[string]interface{}),
			CreatedBy:      domain.NewID(),
		}

		_, err := service.CreateSchedule(ctx, req)

		// Should fail validation
		assert.Error(t, err)
	})
}

func TestUniversalSchedulerService_CreateSchedule_Recurring(t *testing.T) {
	ctx := context.Background()

	t.Run("creates recurring schedule with cron_expression", func(t *testing.T) {
		defRepo := new(MockScheduleDefinitionRepo)
		scheduleRepo := new(MockTenantScheduleRepo)
		cronScheduler := new(MockCronScheduler)
		eventPublisher := new(MockEventPublisher)

		service := NewUniversalSchedulerService(defRepo, scheduleRepo, cronScheduler, eventPublisher)

		tenantID := domain.NewID()
		definitionID := domain.NewID()
		createdBy := domain.NewID()

		definition := scheduling.NewScheduleDefinition(
			"recurring_schedule",
			"Recurring Schedule",
			scheduling.CategoryNotification,
			"schedule.triggered",
			"notification-events",
		)

		// Setup mock expectations
		defRepo.On("FindByID", ctx, definitionID).Return(definition, nil)
		scheduleRepo.On("ExistsByTenantAndDefinition", ctx, tenantID, definitionID).Return(false, nil)
		scheduleRepo.On("Create", ctx, mock.AnythingOfType("*scheduling.TenantSchedule")).Return(nil)
		cronScheduler.On("RegisterJob", mock.AnythingOfType("domain.ID"), "0 9 * * *", "America/New_York").Return(nil)
		eventPublisher.On("Publish", ctx, mock.AnythingOfType("ScheduleCreatedEvent")).Return(nil)

		req := CreateScheduleRequest{
			TenantID:       tenantID,
			DefinitionID:   definitionID,
			Name:           "Recurring Schedule",
			CronExpression: "0 9 * * *",
			Timezone:       "America/New_York",
			OccurrenceType: scheduling.OccurrenceTypeRecurring,
			Config:         make(map[string]interface{}),
			CreatedBy:      createdBy,
		}

		schedule, err := service.CreateSchedule(ctx, req)

		require.NoError(t, err)
		assert.NotNil(t, schedule)
		assert.Equal(t, scheduling.OccurrenceTypeRecurring, schedule.OccurrenceType)
		assert.Equal(t, "0 9 * * *", schedule.CronExpression)
		assert.NotNil(t, schedule.NextRunAt) // Should be calculated from cron

		cronScheduler.AssertExpectations(t)
	})

	t.Run("enforces duplicate check for recurring schedules", func(t *testing.T) {
		defRepo := new(MockScheduleDefinitionRepo)
		scheduleRepo := new(MockTenantScheduleRepo)
		cronScheduler := new(MockCronScheduler)
		eventPublisher := new(MockEventPublisher)

		service := NewUniversalSchedulerService(defRepo, scheduleRepo, cronScheduler, eventPublisher)

		tenantID := domain.NewID()
		definitionID := domain.NewID()

		definition := scheduling.NewScheduleDefinition(
			"recurring_schedule",
			"Recurring Schedule",
			scheduling.CategoryNotification,
			"schedule.triggered",
			"notification-events",
		)

		defRepo.On("FindByID", ctx, definitionID).Return(definition, nil)
		scheduleRepo.On("ExistsByTenantAndDefinition", ctx, tenantID, definitionID).Return(true, nil)

		req := CreateScheduleRequest{
			TenantID:       tenantID,
			DefinitionID:   definitionID,
			Name:           "Recurring Schedule",
			CronExpression: "0 9 * * *",
			OccurrenceType: scheduling.OccurrenceTypeRecurring,
			Config:         make(map[string]interface{}),
			CreatedBy:      domain.NewID(),
		}

		_, err := service.CreateSchedule(ctx, req)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "duplicate_schedule")
	})

	t.Run("requires valid cron_expression for recurring", func(t *testing.T) {
		defRepo := new(MockScheduleDefinitionRepo)
		scheduleRepo := new(MockTenantScheduleRepo)
		cronScheduler := new(MockCronScheduler)
		eventPublisher := new(MockEventPublisher)

		service := NewUniversalSchedulerService(defRepo, scheduleRepo, cronScheduler, eventPublisher)

		tenantID := domain.NewID()
		definitionID := domain.NewID()

		definition := scheduling.NewScheduleDefinition(
			"recurring_schedule",
			"Recurring Schedule",
			scheduling.CategoryNotification,
			"schedule.triggered",
			"notification-events",
		)

		defRepo.On("FindByID", ctx, definitionID).Return(definition, nil)
		scheduleRepo.On("ExistsByTenantAndDefinition", ctx, tenantID, definitionID).Return(false, nil)
		scheduleRepo.On("Create", ctx, mock.AnythingOfType("*scheduling.TenantSchedule")).Return(nil)

		req := CreateScheduleRequest{
			TenantID:       tenantID,
			DefinitionID:   definitionID,
			Name:           "Recurring Schedule",
			CronExpression: "", // Empty cron - should fail!
			OccurrenceType: scheduling.OccurrenceTypeRecurring,
			Config:         make(map[string]interface{}),
			CreatedBy:      domain.NewID(),
		}

		_, err := service.CreateSchedule(ctx, req)

		// Should fail validation
		assert.Error(t, err)
	})
}

func TestUniversalSchedulerService_CreateOneTimeCalendarEvent(t *testing.T) {
	ctx := context.Background()

	t.Run("creates one-time calendar event", func(t *testing.T) {
		defRepo := new(MockScheduleDefinitionRepo)
		scheduleRepo := new(MockTenantScheduleRepo)
		cronScheduler := new(MockCronScheduler)
		eventPublisher := new(MockEventPublisher)

		service := NewUniversalSchedulerService(defRepo, scheduleRepo, cronScheduler, eventPublisher)

		tenantID := domain.NewID()
		definitionID := domain.NewID()
		eventStartTime := time.Now().Add(24 * time.Hour)

		definition := scheduling.NewScheduleDefinition(
			"calendar_event",
			"Calendar Event",
			scheduling.CategoryNotification,
			"calendar.event.triggered",
			"notification-events",
		)

		defRepo.On("FindByID", ctx, definitionID).Return(definition, nil)
		scheduleRepo.On("Create", ctx, mock.AnythingOfType("*scheduling.TenantSchedule")).Return(nil)
		eventPublisher.On("Publish", ctx, mock.AnythingOfType("ScheduleCreatedEvent")).Return(nil)

		req := CreateScheduleRequest{
			TenantID:        tenantID,
			DefinitionID:    definitionID,
			Name:            "Team Meeting",
			EventStartTime:  &eventStartTime,
			IsCalendarEvent: true,
			Config:          make(map[string]interface{}),
			CreatedBy:       domain.NewID(),
		}

		schedule, err := service.CreateOneTimeCalendarEvent(ctx, req)

		require.NoError(t, err)
		assert.NotNil(t, schedule)
		assert.Equal(t, scheduling.OccurrenceTypeOneTime, schedule.OccurrenceType)
		assert.True(t, schedule.IsCalendarEvent)
		assert.NotNil(t, schedule.EventStartTime)
	})

	t.Run("fails when event_start_time is missing", func(t *testing.T) {
		defRepo := new(MockScheduleDefinitionRepo)
		scheduleRepo := new(MockTenantScheduleRepo)
		cronScheduler := new(MockCronScheduler)
		eventPublisher := new(MockEventPublisher)

		service := NewUniversalSchedulerService(defRepo, scheduleRepo, cronScheduler, eventPublisher)

		req := CreateScheduleRequest{
			TenantID:        domain.NewID(),
			DefinitionID:    domain.NewID(),
			Name:            "Team Meeting",
			EventStartTime:  nil, // Missing!
			IsCalendarEvent: true,
			Config:          make(map[string]interface{}),
			CreatedBy:       domain.NewID(),
		}

		_, err := service.CreateOneTimeCalendarEvent(ctx, req)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "event_start_time")
	})
}

func TestUniversalSchedulerService_CreateRecurringSchedule(t *testing.T) {
	ctx := context.Background()

	t.Run("creates recurring schedule", func(t *testing.T) {
		defRepo := new(MockScheduleDefinitionRepo)
		scheduleRepo := new(MockTenantScheduleRepo)
		cronScheduler := new(MockCronScheduler)
		eventPublisher := new(MockEventPublisher)

		service := NewUniversalSchedulerService(defRepo, scheduleRepo, cronScheduler, eventPublisher)

		tenantID := domain.NewID()
		definitionID := domain.NewID()

		definition := scheduling.NewScheduleDefinition(
			"recurring_schedule",
			"Recurring Schedule",
			scheduling.CategoryNotification,
			"schedule.triggered",
			"notification-events",
		)

		defRepo.On("FindByID", ctx, definitionID).Return(definition, nil)
		scheduleRepo.On("ExistsByTenantAndDefinition", ctx, tenantID, definitionID).Return(false, nil)
		scheduleRepo.On("Create", ctx, mock.AnythingOfType("*scheduling.TenantSchedule")).Return(nil)
		cronScheduler.On("RegisterJob", mock.AnythingOfType("domain.ID"), "0 9 * * *", "America/New_York").Return(nil)
		eventPublisher.On("Publish", ctx, mock.AnythingOfType("ScheduleCreatedEvent")).Return(nil)

		req := CreateScheduleRequest{
			TenantID:       tenantID,
			DefinitionID:   definitionID,
			Name:           "Daily Notification",
			CronExpression: "0 9 * * *",
			Config:         make(map[string]interface{}),
			CreatedBy:      domain.NewID(),
		}

		schedule, err := service.CreateRecurringSchedule(ctx, req)

		require.NoError(t, err)
		assert.NotNil(t, schedule)
		assert.Equal(t, scheduling.OccurrenceTypeRecurring, schedule.OccurrenceType)
		assert.Equal(t, "0 9 * * *", schedule.CronExpression)
	})

	t.Run("fails when cron_expression is empty", func(t *testing.T) {
		defRepo := new(MockScheduleDefinitionRepo)
		scheduleRepo := new(MockTenantScheduleRepo)
		cronScheduler := new(MockCronScheduler)
		eventPublisher := new(MockEventPublisher)

		service := NewUniversalSchedulerService(defRepo, scheduleRepo, cronScheduler, eventPublisher)

		req := CreateScheduleRequest{
			TenantID:       domain.NewID(),
			DefinitionID:   domain.NewID(),
			Name:           "Daily Notification",
			CronExpression: "", // Empty!
			Config:         make(map[string]interface{}),
			CreatedBy:      domain.NewID(),
		}

		_, err := service.CreateRecurringSchedule(ctx, req)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "cron_expression")
	})
}

// ============================================================================
// Issue #394: Schedule update must sync root-level event dates
// ============================================================================

func TestUniversalSchedulerService_UpdateSchedule_SyncsEventDates(t *testing.T) {
	ctx := context.Background()

	t.Run("config start_date and end_date sync to event_start_time and event_end_time", func(t *testing.T) {
		defRepo := new(MockScheduleDefinitionRepo)
		scheduleRepo := new(MockTenantScheduleRepo)
		cronScheduler := new(MockCronScheduler)
		eventPublisher := new(MockEventPublisher)

		service := NewUniversalSchedulerService(defRepo, scheduleRepo, cronScheduler, eventPublisher)

		tenantID := domain.NewID()
		scheduleID := domain.NewID()
		defID := domain.NewID()
		userID := domain.NewID()

		// Original event dates (April 7)
		originalStart := time.Date(2026, 4, 7, 9, 0, 0, 0, time.UTC)
		originalEnd := time.Date(2026, 4, 7, 10, 0, 0, 0, time.UTC)

		existingSchedule := &scheduling.TenantSchedule{
			ID:                   scheduleID,
			TenantID:             tenantID,
			ScheduleDefinitionID: defID,
			Name:                 "Property Visit",
			CronExpression:       "0 0 1 1 *", // dummy
			Timezone:             "UTC",
			Status:               scheduling.StatusActive,
			IsActive:             true,
			IsCalendarEvent:      true,
			EventStartTime:       &originalStart,
			EventEndTime:         &originalEnd,
			NextRunAt:            &originalStart,
			StartDate:            &originalStart,
			EndDate:              &originalEnd,
			Version:              3,
		}

		definition := &scheduling.ScheduleDefinition{
			ScheduleType: "calendar_event",
		}
		definition.ID = defID

		// New dates (April 16)
		newConfig := map[string]interface{}{
			"start_date": "2026-04-16T10:00:00.000Z",
			"end_date":   "2026-04-16T10:30:00.000Z",
		}

		// Mock expectations
		scheduleRepo.On("FindByIDAndTenant", ctx, scheduleID, tenantID).Return(existingSchedule, nil)
		defRepo.On("FindByID", ctx, defID).Return(definition, nil)
		scheduleRepo.On("UpdateWithOptimisticLock", ctx, mock.AnythingOfType("*scheduling.TenantSchedule")).
			Run(func(args mock.Arguments) {
				// Capture the schedule being saved to verify the fields
				saved := args.Get(1).(*scheduling.TenantSchedule)

				// Root-level event dates must be updated to match config
				require.NotNil(t, saved.EventStartTime, "EventStartTime should be set")
				require.NotNil(t, saved.EventEndTime, "EventEndTime should be set")

				expectedStart := time.Date(2026, 4, 16, 10, 0, 0, 0, time.UTC)
				expectedEnd := time.Date(2026, 4, 16, 10, 30, 0, 0, time.UTC)

				assert.Equal(t, expectedStart, *saved.EventStartTime,
					"EventStartTime should be synced to config.start_date (April 16 10:00)")
				assert.Equal(t, expectedEnd, *saved.EventEndTime,
					"EventEndTime should be synced to config.end_date (April 16 10:30)")

				// NextRunAt should also be updated
				require.NotNil(t, saved.NextRunAt, "NextRunAt should be set")
				assert.Equal(t, expectedStart, *saved.NextRunAt,
					"NextRunAt should match the new start_date")

				// Original dates should NOT be the old April 7 values
				assert.NotEqual(t, originalStart, *saved.EventStartTime,
					"EventStartTime should no longer be the old April 7 date")
			}).
			Return(nil)
		eventPublisher.On("Publish", ctx, mock.Anything).Return(nil)

		// Execute update with new config dates
		result, err := service.UpdateSchedule(ctx, UpdateScheduleRequest{
			ScheduleID: scheduleID,
			TenantID:   tenantID,
			Config:     newConfig,
			UpdatedBy:  userID,
		})

		require.NoError(t, err)
		require.NotNil(t, result)

		scheduleRepo.AssertExpectations(t)
	})

	t.Run("root-level StartDate syncs to EventStartTime for calendar events", func(t *testing.T) {
		defRepo := new(MockScheduleDefinitionRepo)
		scheduleRepo := new(MockTenantScheduleRepo)
		cronScheduler := new(MockCronScheduler)
		eventPublisher := new(MockEventPublisher)

		service := NewUniversalSchedulerService(defRepo, scheduleRepo, cronScheduler, eventPublisher)

		tenantID := domain.NewID()
		scheduleID := domain.NewID()
		defID := domain.NewID()
		userID := domain.NewID()

		existingSchedule := &scheduling.TenantSchedule{
			ID:                   scheduleID,
			TenantID:             tenantID,
			ScheduleDefinitionID: defID,
			Name:                 "Property Visit",
			CronExpression:       "0 0 1 1 *",
			Timezone:             "UTC",
			Status:               scheduling.StatusActive,
			IsActive:             true,
			IsCalendarEvent:      true,
			Version:              1,
		}

		definition := &scheduling.ScheduleDefinition{
			ScheduleType: "calendar_event",
		}
		definition.ID = defID

		newStart := time.Date(2026, 5, 1, 14, 0, 0, 0, time.UTC)
		newEnd := time.Date(2026, 5, 1, 15, 0, 0, 0, time.UTC)

		scheduleRepo.On("FindByIDAndTenant", ctx, scheduleID, tenantID).Return(existingSchedule, nil)
		defRepo.On("FindByID", ctx, defID).Return(definition, nil)
		scheduleRepo.On("UpdateWithOptimisticLock", ctx, mock.AnythingOfType("*scheduling.TenantSchedule")).
			Run(func(args mock.Arguments) {
				saved := args.Get(1).(*scheduling.TenantSchedule)
				require.NotNil(t, saved.EventStartTime, "EventStartTime should be synced from root StartDate")
				require.NotNil(t, saved.EventEndTime, "EventEndTime should be synced from root EndDate")
				assert.Equal(t, newStart, *saved.EventStartTime)
				assert.Equal(t, newEnd, *saved.EventEndTime)
			}).
			Return(nil)
		eventPublisher.On("Publish", ctx, mock.Anything).Return(nil)

		result, err := service.UpdateSchedule(ctx, UpdateScheduleRequest{
			ScheduleID: scheduleID,
			TenantID:   tenantID,
			StartDate:  &newStart,
			EndDate:    &newEnd,
			UpdatedBy:  userID,
		})

		require.NoError(t, err)
		require.NotNil(t, result)
		scheduleRepo.AssertExpectations(t)
	})

	t.Run("non-calendar schedule does not sync event dates from root StartDate", func(t *testing.T) {
		defRepo := new(MockScheduleDefinitionRepo)
		scheduleRepo := new(MockTenantScheduleRepo)
		cronScheduler := new(MockCronScheduler)
		eventPublisher := new(MockEventPublisher)

		service := NewUniversalSchedulerService(defRepo, scheduleRepo, cronScheduler, eventPublisher)

		tenantID := domain.NewID()
		scheduleID := domain.NewID()
		defID := domain.NewID()
		userID := domain.NewID()

		existingSchedule := &scheduling.TenantSchedule{
			ID:                   scheduleID,
			TenantID:             tenantID,
			ScheduleDefinitionID: defID,
			Name:                 "Monthly Invoice",
			CronExpression:       "0 0 1 * *",
			Timezone:             "UTC",
			Status:               scheduling.StatusActive,
			IsActive:             true,
			IsCalendarEvent:      false, // NOT a calendar event
			Version:              1,
		}

		definition := &scheduling.ScheduleDefinition{
			ScheduleType: "recurring_job",
		}
		definition.ID = defID

		newStart := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)

		scheduleRepo.On("FindByIDAndTenant", ctx, scheduleID, tenantID).Return(existingSchedule, nil)
		defRepo.On("FindByID", ctx, defID).Return(definition, nil)
		scheduleRepo.On("UpdateWithOptimisticLock", ctx, mock.AnythingOfType("*scheduling.TenantSchedule")).
			Run(func(args mock.Arguments) {
				saved := args.Get(1).(*scheduling.TenantSchedule)
				// EventStartTime should remain nil for non-calendar schedules
				assert.Nil(t, saved.EventStartTime, "EventStartTime should NOT be set for non-calendar schedules")
			}).
			Return(nil)
		eventPublisher.On("Publish", ctx, mock.Anything).Return(nil)

		result, err := service.UpdateSchedule(ctx, UpdateScheduleRequest{
			ScheduleID: scheduleID,
			TenantID:   tenantID,
			StartDate:  &newStart,
			UpdatedBy:  userID,
		})

		require.NoError(t, err)
		require.NotNil(t, result)
		scheduleRepo.AssertExpectations(t)
	})
}

func TestTryParseTime(t *testing.T) {
	t.Run("parses RFC3339", func(t *testing.T) {
		result, err := tryParseTime("2026-04-16T10:00:00.000Z")
		require.NoError(t, err)
		assert.Equal(t, 2026, result.Year())
		assert.Equal(t, time.April, result.Month())
		assert.Equal(t, 16, result.Day())
		assert.Equal(t, 10, result.Hour())
	})

	t.Run("parses date-only", func(t *testing.T) {
		result, err := tryParseTime("2026-04-16")
		require.NoError(t, err)
		assert.Equal(t, 16, result.Day())
	})

	t.Run("passes through time.Time", func(t *testing.T) {
		now := time.Now()
		result, err := tryParseTime(now)
		require.NoError(t, err)
		assert.Equal(t, now, result)
	})

	t.Run("rejects invalid string", func(t *testing.T) {
		_, err := tryParseTime("not-a-date")
		assert.Error(t, err)
	})

	t.Run("rejects unsupported type", func(t *testing.T) {
		_, err := tryParseTime(12345)
		assert.Error(t, err)
	})
}
