package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// MockRecurringScheduleRepository is a mock for RecurringInvoiceScheduleRepository
type MockRecurringScheduleRepository struct {
	mock.Mock
}

func (m *MockRecurringScheduleRepository) Create(ctx context.Context, schedule *domain.RecurringInvoiceSchedule) error {
	args := m.Called(ctx, schedule)
	return args.Error(0)
}

func (m *MockRecurringScheduleRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.RecurringInvoiceSchedule, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.RecurringInvoiceSchedule), args.Error(1)
}

func (m *MockRecurringScheduleRepository) Update(ctx context.Context, schedule *domain.RecurringInvoiceSchedule) error {
	args := m.Called(ctx, schedule)
	return args.Error(0)
}

func (m *MockRecurringScheduleRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockRecurringScheduleRepository) GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.RecurringInvoiceSchedule, int64, error) {
	args := m.Called(ctx, tenantID, limit, offset)
	return args.Get(0).([]*domain.RecurringInvoiceSchedule), args.Get(1).(int64), args.Error(2)
}

func (m *MockRecurringScheduleRepository) GetByClient(ctx context.Context, clientID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.RecurringInvoiceSchedule, int64, error) {
	args := m.Called(ctx, clientID, tenantID, limit, offset)
	return args.Get(0).([]*domain.RecurringInvoiceSchedule), args.Get(1).(int64), args.Error(2)
}

func (m *MockRecurringScheduleRepository) GetByStatus(ctx context.Context, status domain.RecurringScheduleStatus, tenantID sharedDomain.ID, limit, offset int) ([]*domain.RecurringInvoiceSchedule, int64, error) {
	args := m.Called(ctx, status, tenantID, limit, offset)
	return args.Get(0).([]*domain.RecurringInvoiceSchedule), args.Get(1).(int64), args.Error(2)
}

func (m *MockRecurringScheduleRepository) GetByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*domain.RecurringInvoiceSchedule, error) {
	args := m.Called(ctx, propertyID, tenantID)
	return args.Get(0).([]*domain.RecurringInvoiceSchedule), args.Error(1)
}

func (m *MockRecurringScheduleRepository) GetActiveSchedules(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.RecurringInvoiceSchedule, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).([]*domain.RecurringInvoiceSchedule), args.Error(1)
}

func (m *MockRecurringScheduleRepository) GetSchedulesDueForGeneration(ctx context.Context, tenantID sharedDomain.ID, beforeTime time.Time) ([]*domain.RecurringInvoiceSchedule, error) {
	args := m.Called(ctx, tenantID, beforeTime)
	return args.Get(0).([]*domain.RecurringInvoiceSchedule), args.Error(1)
}

func (m *MockRecurringScheduleRepository) GetSchedulesByFrequency(ctx context.Context, frequency domain.RecurringScheduleFrequency, tenantID sharedDomain.ID) ([]*domain.RecurringInvoiceSchedule, error) {
	args := m.Called(ctx, frequency, tenantID)
	return args.Get(0).([]*domain.RecurringInvoiceSchedule), args.Error(1)
}

func (m *MockRecurringScheduleRepository) GetScheduleStats(ctx context.Context, tenantID sharedDomain.ID) (*domain.ScheduleStats, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.ScheduleStats), args.Error(1)
}

func (m *MockRecurringScheduleRepository) GetUpcomingGenerations(ctx context.Context, tenantID sharedDomain.ID, daysAhead int) ([]*domain.RecurringInvoiceSchedule, error) {
	args := m.Called(ctx, tenantID, daysAhead)
	return args.Get(0).([]*domain.RecurringInvoiceSchedule), args.Error(1)
}

func (m *MockRecurringScheduleRepository) BulkUpdateStatus(ctx context.Context, scheduleIDs []sharedDomain.ID, status domain.RecurringScheduleStatus) error {
	args := m.Called(ctx, scheduleIDs, status)
	return args.Error(0)
}

func (m *MockRecurringScheduleRepository) BulkPause(ctx context.Context, scheduleIDs []sharedDomain.ID) error {
	args := m.Called(ctx, scheduleIDs)
	return args.Error(0)
}

func (m *MockRecurringScheduleRepository) BulkResume(ctx context.Context, scheduleIDs []sharedDomain.ID) error {
	args := m.Called(ctx, scheduleIDs)
	return args.Error(0)
}

// RecurringScheduleMockEventBus is a mock for EventBus
type RecurringScheduleMockEventBus struct {
	mock.Mock
}

func (m *RecurringScheduleMockEventBus) Publish(ctx context.Context, event sharedDomain.DomainEvent) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}

func (m *RecurringScheduleMockEventBus) Subscribe(eventType string, handler sharedDomain.EventHandler) error {
	args := m.Called(eventType, handler)
	return args.Error(0)
}

func (m *RecurringScheduleMockEventBus) Close() error {
	args := m.Called()
	return args.Error(0)
}

// RecurringScheduleMockLogger is a mock for Logger
type RecurringScheduleMockLogger struct {
	mock.Mock
}

func (m *RecurringScheduleMockLogger) Debug(msg string, fields ...sharedDomain.Field) {
	m.Called(msg, fields)
}

func (m *RecurringScheduleMockLogger) Info(msg string, fields ...sharedDomain.Field) {
	m.Called(msg, fields)
}

func (m *RecurringScheduleMockLogger) Warn(msg string, fields ...sharedDomain.Field) {
	m.Called(msg, fields)
}

func (m *RecurringScheduleMockLogger) Error(msg string, fields ...sharedDomain.Field) {
	m.Called(msg, fields)
}

func (m *RecurringScheduleMockLogger) Fatal(msg string, fields ...sharedDomain.Field) {
	m.Called(msg, fields)
}

func (m *RecurringScheduleMockLogger) With(fields ...sharedDomain.Field) sharedDomain.Logger {
	args := m.Called(fields)
	return args.Get(0).(sharedDomain.Logger)
}

// Test setup helper
func setupRecurringScheduleServiceTest(t *testing.T) (*RecurringScheduleService, *MockRecurringScheduleRepository, *RecurringScheduleMockEventBus, *RecurringScheduleMockLogger) {
	mockRepo := &MockRecurringScheduleRepository{}
	mockEventBus := &RecurringScheduleMockEventBus{}
	mockLogger := &RecurringScheduleMockLogger{}

	service := NewRecurringScheduleService(mockRepo, mockEventBus, mockLogger)

	return service, mockRepo, mockEventBus, mockLogger
}

// Helper function to create test schedule
func createTestSchedule() *domain.RecurringInvoiceSchedule {
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	return domain.NewRecurringInvoiceSchedule(
		clientID,
		tenantID,
		createdBy,
		"Test Schedule",
		"Test Client",
		"Monthly Rent Invoice",
		domain.FrequencyMonthly,
		time.Now().UTC(),
		"XOF",
	)
}

// Helper function to create valid CreateScheduleRequest
func createTestCreateRequest() CreateScheduleRequest {
	unitPrice, _ := sharedDomain.NewMoney(100000, "XOF") // 1000 XOF

	return CreateScheduleRequest{
		Name:               "Test Schedule",
		Description:        "Monthly billing schedule",
		ClientID:           sharedDomain.NewID(),
		ClientName:         "Test Client",
		ClientEmail:        "test@example.com",
		InvoiceTitle:       "Monthly Service",
		InvoiceDescription: "Monthly service invoice",
		Currency:           "XOF",
		Frequency:          domain.FrequencyMonthly,
		Interval:           1,
		StartDate:          time.Now().UTC(),
		DaysInAdvance:      3,
		DueDaysOffset:      30,
		AutoSend:           true,
		Items: []domain.InvoiceItemTemplate{
			{
				Description: "Monthly Service",
				Quantity:    1,
				UnitPrice:   unitPrice,
				TaxRate:     0.18,
			},
		},
		TaxRate:        0.18,
		PaymentTerms:   "Net 30",
		PaymentMethods: []string{"bank_transfer", "cash"},
	}
}

func TestRecurringScheduleService_CreateSchedule(t *testing.T) {
	service, mockRepo, mockEventBus, mockLogger := setupRecurringScheduleServiceTest(t)

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	t.Run("should create schedule successfully", func(t *testing.T) {
		request := createTestCreateRequest()

		mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return()
		mockRepo.On("Create", ctx, mock.AnythingOfType("*domain.RecurringInvoiceSchedule")).Return(nil)
		// mockEventBus.On("Publish", ctx, mock.AnythingOfType("sharedDomain.Event")).Return(nil)

		schedule, err := service.CreateSchedule(ctx, request, tenantID, createdBy)

		require.NoError(t, err)
		require.NotNil(t, schedule)
		assert.Equal(t, request.Name, schedule.Name)
		assert.Equal(t, request.ClientID, schedule.ClientID)
		assert.Equal(t, request.Frequency, schedule.Frequency)
		assert.Equal(t, tenantID, schedule.TenantID)
		assert.Equal(t, domain.ScheduleStatusActive, schedule.Status)

		mockRepo.AssertExpectations(t)
		mockEventBus.AssertExpectations(t)
	})

	t.Run("should fail when repository create fails", func(t *testing.T) {
		// Create a fresh mock for this test to avoid interference
		freshMockRepo := &MockRecurringScheduleRepository{}
		freshMockEventBus := &RecurringScheduleMockEventBus{}
		freshMockLogger := &RecurringScheduleMockLogger{}
		freshService := NewRecurringScheduleService(freshMockRepo, freshMockEventBus, freshMockLogger)

		request := createTestCreateRequest()

		// Add logging to see what's happening
		t.Logf("Setting up mock to return error")

		// Set up the logger mock expectations
		freshMockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return()

		// Set up the mock to return an error with more specific matching
		createError := errors.New("create_failed")
		freshMockRepo.On("Create", ctx, mock.AnythingOfType("*domain.RecurringInvoiceSchedule")).Return(createError)

		t.Logf("About to call CreateSchedule")
		schedule, err := freshService.CreateSchedule(ctx, request, tenantID, createdBy)
		t.Logf("CreateSchedule returned: schedule=%v, err=%v", schedule, err)

		// Let's see what methods were called on the mock
		for _, call := range freshMockRepo.Calls {
			t.Logf("Mock call: %s with args: %v, returned: %v", call.Method, call.Arguments, call.ReturnArguments)
		}

		// Check if our mock was actually called
		wasCalled := false
		for _, call := range freshMockRepo.Calls {
			if call.Method == "Create" {
				wasCalled = true
				break
			}
		}

		if !wasCalled {
			t.Fatal("Create method was never called on the repository - check if there's an early return in validation")
		}

		require.Error(t, err, "Expected an error but got nil")
		assert.Nil(t, schedule)
		if err != nil {
			assert.Contains(t, err.Error(), "failed to create schedule")
		}
	})

	t.Run("should fail validation with invalid request", func(t *testing.T) {
		// Create fresh mocks for this test
		freshMockRepo := &MockRecurringScheduleRepository{}
		freshMockEventBus := &RecurringScheduleMockEventBus{}
		freshMockLogger := &RecurringScheduleMockLogger{}
		freshService := NewRecurringScheduleService(freshMockRepo, freshMockEventBus, freshMockLogger)

		// Set up logger expectation
		freshMockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return()

		request := createTestCreateRequest()
		request.Name = "" // Invalid empty name

		schedule, err := freshService.CreateSchedule(ctx, request, tenantID, createdBy)

		require.Error(t, err)
		assert.Nil(t, schedule)
		assert.Contains(t, err.Error(), "Name is required")
	})

	t.Run("should fail validation with invalid frequency", func(t *testing.T) {
		// Create fresh mocks for this test
		freshMockRepo := &MockRecurringScheduleRepository{}
		freshMockEventBus := &RecurringScheduleMockEventBus{}
		freshMockLogger := &RecurringScheduleMockLogger{}
		freshService := NewRecurringScheduleService(freshMockRepo, freshMockEventBus, freshMockLogger)

		// Set up logger expectation
		freshMockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return()

		request := createTestCreateRequest()
		request.Frequency = "" // Empty frequency (invalid)

		schedule, err := freshService.CreateSchedule(ctx, request, tenantID, createdBy)

		require.Error(t, err)
		assert.Nil(t, schedule)
		assert.Contains(t, err.Error(), "Frequency is required")
	})

	t.Run("should fail validation with negative interval", func(t *testing.T) {
		// Create fresh mocks for this test
		freshMockRepo := &MockRecurringScheduleRepository{}
		freshMockEventBus := &RecurringScheduleMockEventBus{}
		freshMockLogger := &RecurringScheduleMockLogger{}
		freshService := NewRecurringScheduleService(freshMockRepo, freshMockEventBus, freshMockLogger)

		// Set up logger expectation
		freshMockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return()

		request := createTestCreateRequest()
		request.Interval = -1 // Invalid negative interval

		schedule, err := freshService.CreateSchedule(ctx, request, tenantID, createdBy)

		require.Error(t, err)
		assert.Nil(t, schedule)
		assert.Contains(t, err.Error(), "Interval must be greater than 0")
	})
}

func TestRecurringScheduleService_GetScheduleByID(t *testing.T) {
	ctx := context.Background()
	scheduleID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()

	t.Run("should get schedule successfully", func(t *testing.T) {
		// Create fresh mocks for this test
		freshMockRepo := &MockRecurringScheduleRepository{}
		freshMockEventBus := &RecurringScheduleMockEventBus{}
		freshMockLogger := &RecurringScheduleMockLogger{}
		freshService := NewRecurringScheduleService(freshMockRepo, freshMockEventBus, freshMockLogger)

		expectedSchedule := createTestSchedule()
		expectedSchedule.TenantID = tenantID // Set the correct tenant ID

		freshMockRepo.On("GetByID", ctx, scheduleID).Return(expectedSchedule, nil)

		schedule, err := freshService.GetScheduleByID(ctx, scheduleID, tenantID)

		require.NoError(t, err)
		require.NotNil(t, schedule)
		assert.Equal(t, expectedSchedule.ID, schedule.ID)

		freshMockRepo.AssertExpectations(t)
	})

	t.Run("should fail when schedule not found", func(t *testing.T) {
		// Create fresh mocks for this test
		freshMockRepo := &MockRecurringScheduleRepository{}
		freshMockEventBus := &RecurringScheduleMockEventBus{}
		freshMockLogger := &RecurringScheduleMockLogger{}
		freshService := NewRecurringScheduleService(freshMockRepo, freshMockEventBus, freshMockLogger)

		freshMockRepo.On("GetByID", ctx, scheduleID).Return(
			nil, sharedDomain.NewDomainError("not_found", "Schedule not found"))

		schedule, err := freshService.GetScheduleByID(ctx, scheduleID, tenantID)

		require.Error(t, err)
		assert.Nil(t, schedule)
		assert.Contains(t, err.Error(), "Schedule not found")

		freshMockRepo.AssertExpectations(t)
	})
}

func TestRecurringScheduleService_UpdateSchedule(t *testing.T) {
	ctx := context.Background()
	scheduleID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	updatedBy := sharedDomain.NewID()

	t.Run("should update schedule successfully", func(t *testing.T) {
		// Create fresh mocks for this test
		freshMockRepo := &MockRecurringScheduleRepository{}
		freshMockEventBus := &RecurringScheduleMockEventBus{}
		freshMockLogger := &RecurringScheduleMockLogger{}
		freshService := NewRecurringScheduleService(freshMockRepo, freshMockEventBus, freshMockLogger)

		existingSchedule := createTestSchedule()
		existingSchedule.TenantID = tenantID // Set the correct tenant ID
		updateRequest := UpdateScheduleRequest{
			Name:        stringPtr("Updated Schedule"),
			Description: stringPtr("Updated description"),
			Currency:    stringPtr("USD"),
		}

		freshMockRepo.On("GetByID", ctx, scheduleID).Return(existingSchedule, nil)
		freshMockRepo.On("Update", ctx, mock.AnythingOfType("*domain.RecurringInvoiceSchedule")).Return(nil)
		freshMockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return().Times(2)

		schedule, err := freshService.UpdateSchedule(ctx, scheduleID, updateRequest, tenantID, updatedBy)

		require.NoError(t, err)
		require.NotNil(t, schedule)
		assert.Equal(t, "Updated Schedule", schedule.Name)
		assert.Equal(t, "Updated description", schedule.Description)
		assert.Equal(t, "USD", schedule.Currency)

		freshMockRepo.AssertExpectations(t)
	})

	t.Run("should fail when schedule not found", func(t *testing.T) {
		// Create fresh mocks for this test
		freshMockRepo := &MockRecurringScheduleRepository{}
		freshMockEventBus := &RecurringScheduleMockEventBus{}
		freshMockLogger := &RecurringScheduleMockLogger{}
		freshService := NewRecurringScheduleService(freshMockRepo, freshMockEventBus, freshMockLogger)

		updateRequest := UpdateScheduleRequest{
			Name: stringPtr("Updated Schedule"),
		}

		freshMockRepo.On("GetByID", ctx, scheduleID).Return(
			nil, sharedDomain.NewDomainError("not_found", "Schedule not found"))
		freshMockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return()

		schedule, err := freshService.UpdateSchedule(ctx, scheduleID, updateRequest, tenantID, updatedBy)

		require.Error(t, err)
		assert.Nil(t, schedule)
		assert.Contains(t, err.Error(), "Schedule not found")

		freshMockRepo.AssertExpectations(t)
	})
}

func TestRecurringScheduleService_PauseSchedule(t *testing.T) {
	ctx := context.Background()
	scheduleID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	pausedBy := sharedDomain.NewID()

	t.Run("should pause schedule successfully", func(t *testing.T) {
		// Create fresh mocks for this test
		freshMockRepo := &MockRecurringScheduleRepository{}
		freshMockEventBus := &RecurringScheduleMockEventBus{}
		freshMockLogger := &RecurringScheduleMockLogger{}
		freshService := NewRecurringScheduleService(freshMockRepo, freshMockEventBus, freshMockLogger)

		activeSchedule := createTestSchedule()
		activeSchedule.Status = domain.ScheduleStatusActive
		activeSchedule.TenantID = tenantID // Set the correct tenant ID

		freshMockRepo.On("GetByID", ctx, scheduleID).Return(activeSchedule, nil)
		freshMockRepo.On("Update", ctx, mock.AnythingOfType("*domain.RecurringInvoiceSchedule")).Return(nil)
		freshMockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return()

		err := freshService.PauseSchedule(ctx, scheduleID, tenantID, pausedBy)

		require.NoError(t, err)
		assert.Equal(t, domain.ScheduleStatusPaused, activeSchedule.Status)

		freshMockRepo.AssertExpectations(t)
	})

	t.Run("should fail when schedule is not active", func(t *testing.T) {
		// Create fresh mocks for this test
		freshMockRepo := &MockRecurringScheduleRepository{}
		freshMockEventBus := &RecurringScheduleMockEventBus{}
		freshMockLogger := &RecurringScheduleMockLogger{}
		freshService := NewRecurringScheduleService(freshMockRepo, freshMockEventBus, freshMockLogger)

		pausedSchedule := createTestSchedule()
		pausedSchedule.Status = domain.ScheduleStatusPaused
		pausedSchedule.TenantID = tenantID // Set the correct tenant ID

		freshMockRepo.On("GetByID", ctx, scheduleID).Return(pausedSchedule, nil)

		err := freshService.PauseSchedule(ctx, scheduleID, tenantID, pausedBy)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "Can only pause active schedules")

		freshMockRepo.AssertExpectations(t)
	})
}

func TestRecurringScheduleService_ResumeSchedule(t *testing.T) {
	ctx := context.Background()
	scheduleID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	resumedBy := sharedDomain.NewID()

	t.Run("should resume schedule successfully", func(t *testing.T) {
		// Create fresh mocks for this test
		freshMockRepo := &MockRecurringScheduleRepository{}
		freshMockEventBus := &RecurringScheduleMockEventBus{}
		freshMockLogger := &RecurringScheduleMockLogger{}
		freshService := NewRecurringScheduleService(freshMockRepo, freshMockEventBus, freshMockLogger)

		pausedSchedule := createTestSchedule()
		pausedSchedule.Status = domain.ScheduleStatusPaused
		pausedSchedule.TenantID = tenantID // Set the correct tenant ID

		freshMockRepo.On("GetByID", ctx, scheduleID).Return(pausedSchedule, nil)
		freshMockRepo.On("Update", ctx, mock.AnythingOfType("*domain.RecurringInvoiceSchedule")).Return(nil)
		freshMockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return()

		err := freshService.ResumeSchedule(ctx, scheduleID, tenantID, resumedBy)

		require.NoError(t, err)
		assert.Equal(t, domain.ScheduleStatusActive, pausedSchedule.Status)

		freshMockRepo.AssertExpectations(t)
	})

	t.Run("should fail when schedule is not paused", func(t *testing.T) {
		// Create fresh mocks for this test
		freshMockRepo := &MockRecurringScheduleRepository{}
		freshMockEventBus := &RecurringScheduleMockEventBus{}
		freshMockLogger := &RecurringScheduleMockLogger{}
		freshService := NewRecurringScheduleService(freshMockRepo, freshMockEventBus, freshMockLogger)

		activeSchedule := createTestSchedule()
		activeSchedule.Status = domain.ScheduleStatusActive
		activeSchedule.TenantID = tenantID // Set the correct tenant ID

		freshMockRepo.On("GetByID", ctx, scheduleID).Return(activeSchedule, nil)

		err := freshService.ResumeSchedule(ctx, scheduleID, tenantID, resumedBy)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "Can only resume paused schedules")

		freshMockRepo.AssertExpectations(t)
	})
}

func TestRecurringScheduleService_CancelSchedule(t *testing.T) {
	ctx := context.Background()
	scheduleID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	cancelledBy := sharedDomain.NewID()

	t.Run("should cancel schedule successfully", func(t *testing.T) {
		// Create fresh mocks for this test
		freshMockRepo := &MockRecurringScheduleRepository{}
		freshMockEventBus := &RecurringScheduleMockEventBus{}
		freshMockLogger := &RecurringScheduleMockLogger{}
		freshService := NewRecurringScheduleService(freshMockRepo, freshMockEventBus, freshMockLogger)

		activeSchedule := createTestSchedule()
		activeSchedule.Status = domain.ScheduleStatusActive
		activeSchedule.TenantID = tenantID // Set the correct tenant ID

		freshMockRepo.On("GetByID", ctx, scheduleID).Return(activeSchedule, nil)
		freshMockRepo.On("Update", ctx, mock.AnythingOfType("*domain.RecurringInvoiceSchedule")).Return(nil)
		freshMockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return()

		err := freshService.CancelSchedule(ctx, scheduleID, tenantID, cancelledBy)

		require.NoError(t, err)
		assert.Equal(t, domain.ScheduleStatusCancelled, activeSchedule.Status)

		freshMockRepo.AssertExpectations(t)
	})
}

func TestRecurringScheduleService_GetSchedules(t *testing.T) {
	service, mockRepo, _, mockLogger := setupRecurringScheduleServiceTest(t)

	ctx := context.Background()
	tenantID := sharedDomain.NewID()

	t.Run("should get schedules successfully", func(t *testing.T) {
		expectedSchedules := []*domain.RecurringInvoiceSchedule{
			createTestSchedule(),
			createTestSchedule(),
		}

		mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Return()
		mockRepo.On("GetByTenant", ctx, tenantID, 20, 0).Return(expectedSchedules, int64(2), nil)

		schedules, total, err := service.GetSchedules(ctx, tenantID, 20, 0, nil, nil)

		require.NoError(t, err)
		assert.Len(t, schedules, 2)
		assert.Equal(t, int64(2), total)

		mockRepo.AssertExpectations(t)
	})

	t.Run("should get schedules by status", func(t *testing.T) {
		expectedSchedules := []*domain.RecurringInvoiceSchedule{
			createTestSchedule(),
		}
		status := domain.ScheduleStatusActive

		mockRepo.On("GetByStatus", ctx, status, tenantID, 20, 0).Return(expectedSchedules, int64(1), nil)

		schedules, total, err := service.GetSchedules(ctx, tenantID, 20, 0, &status, nil)

		require.NoError(t, err)
		assert.Len(t, schedules, 1)
		assert.Equal(t, int64(1), total)

		mockRepo.AssertExpectations(t)
	})

	t.Run("should get schedules by client", func(t *testing.T) {
		expectedSchedules := []*domain.RecurringInvoiceSchedule{
			createTestSchedule(),
		}
		clientID := sharedDomain.NewID()

		mockRepo.On("GetByClient", ctx, clientID, tenantID, 20, 0).Return(expectedSchedules, int64(1), nil)

		schedules, total, err := service.GetSchedules(ctx, tenantID, 20, 0, nil, &clientID)

		require.NoError(t, err)
		assert.Len(t, schedules, 1)
		assert.Equal(t, int64(1), total)

		mockRepo.AssertExpectations(t)
	})
}

func TestRecurringScheduleService_GetScheduleStats(t *testing.T) {
	service, mockRepo, _, _ := setupRecurringScheduleServiceTest(t)

	ctx := context.Background()
	tenantID := sharedDomain.NewID()

	t.Run("should get schedule stats successfully", func(t *testing.T) {
		expectedStats := &domain.ScheduleStats{
			TotalSchedules:     10,
			ActiveSchedules:    7,
			PausedSchedules:    2,
			CompletedSchedules: 1,
		}

		mockRepo.On("GetScheduleStats", ctx, tenantID).Return(expectedStats, nil)

		stats, err := service.GetScheduleStats(ctx, tenantID)

		require.NoError(t, err)
		require.NotNil(t, stats)
		assert.Equal(t, expectedStats.TotalSchedules, stats.TotalSchedules)
		assert.Equal(t, expectedStats.ActiveSchedules, stats.ActiveSchedules)

		mockRepo.AssertExpectations(t)
	})
}

func TestRecurringScheduleService_GetUpcomingGenerations(t *testing.T) {
	service, mockRepo, _, _ := setupRecurringScheduleServiceTest(t)

	ctx := context.Background()
	tenantID := sharedDomain.NewID()

	t.Run("should get upcoming generations successfully", func(t *testing.T) {
		expectedSchedules := []*domain.RecurringInvoiceSchedule{
			createTestSchedule(),
		}
		daysAhead := 7

		mockRepo.On("GetUpcomingGenerations", ctx, tenantID, daysAhead).Return(expectedSchedules, nil)

		schedules, err := service.GetUpcomingGenerations(ctx, tenantID, daysAhead)

		require.NoError(t, err)
		assert.Len(t, schedules, 1)

		mockRepo.AssertExpectations(t)
	})
}

// Helper functions
func stringPtr(s string) *string {
	return &s
}

func intPtr(i int) *int {
	return &i
}

func boolPtr(b bool) *bool {
	return &b
}

func floatPtr(f float64) *float64 {
	return &f
}
