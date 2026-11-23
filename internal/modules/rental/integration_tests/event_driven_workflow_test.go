package integration_tests

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/modules/rental/application/handlers"
	"maagi/internal/modules/rental/infrastructure/eventstore"
	"maagi/internal/shared/domain"
)

// Mock services for testing event handlers
type MockUserService struct {
	mock.Mock
}

func (m *MockUserService) CreateRenterAccount(ctx context.Context, prospect *rentalDomain.Prospect) (*domain.ID, error) {
	args := m.Called(ctx, prospect)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.ID), args.Error(1)
}

func (m *MockUserService) ActivateRenterAccount(ctx context.Context, userID domain.ID, renterProfileID domain.ID) error {
	args := m.Called(ctx, userID, renterProfileID)
	return args.Error(0)
}

type MockNotificationService struct {
	mock.Mock
}

func (m *MockNotificationService) SendWelcomeEmail(ctx context.Context, email, firstName, lastName string) error {
	args := m.Called(ctx, email, firstName, lastName)
	return args.Error(0)
}

func (m *MockNotificationService) SendApplicationConfirmation(ctx context.Context, email, firstName, lastName string, applicationID domain.ID) error {
	args := m.Called(ctx, email, firstName, lastName, applicationID)
	return args.Error(0)
}

func (m *MockNotificationService) SendApprovalNotification(ctx context.Context, email, firstName, lastName string, reason string) error {
	args := m.Called(ctx, email, firstName, lastName, reason)
	return args.Error(0)
}

func (m *MockNotificationService) SendRejectionNotification(ctx context.Context, email, firstName, lastName string, reason string) error {
	args := m.Called(ctx, email, firstName, lastName, reason)
	return args.Error(0)
}

func (m *MockNotificationService) SendActivationEmail(ctx context.Context, email, firstName, lastName string, userAccountID domain.ID, autoLoginEnabled bool) error {
	args := m.Called(ctx, email, firstName, lastName, userAccountID, autoLoginEnabled)
	return args.Error(0)
}

type MockPropertyService struct {
	mock.Mock
}

func (m *MockPropertyService) UpdatePropertyAvailability(ctx context.Context, propertyID domain.ID, available bool) error {
	args := m.Called(ctx, propertyID, available)
	return args.Error(0)
}

func (m *MockPropertyService) ReservePropertyForRenter(ctx context.Context, propertyID domain.ID, renterID domain.ID) error {
	args := m.Called(ctx, propertyID, renterID)
	return args.Error(0)
}

type MockPaymentService struct {
	mock.Mock
}

func (m *MockPaymentService) SetupRenterPaymentProfile(ctx context.Context, renterProfileID domain.ID, email, firstName, lastName string) error {
	args := m.Called(ctx, renterProfileID, email, firstName, lastName)
	return args.Error(0)
}

func (m *MockPaymentService) CreateInitialPaymentSchedule(ctx context.Context, renterProfileID domain.ID, leaseID domain.ID) error {
	args := m.Called(ctx, renterProfileID, leaseID)
	return args.Error(0)
}

type MockVettingService struct {
	mock.Mock
}

func (m *MockVettingService) StartAutomatedVetting(ctx context.Context, prospectID domain.ID) error {
	args := m.Called(ctx, prospectID)
	return args.Error(0)
}

func (m *MockVettingService) ProcessVettingResult(ctx context.Context, vettingID domain.ID, result string) error {
	args := m.Called(ctx, vettingID, result)
	return args.Error(0)
}

type MockVettingWorkflowRepository struct {
	mock.Mock
}

func (m *MockVettingWorkflowRepository) Create(ctx context.Context, vetting *rentalDomain.VettingWorkflow) error {
	args := m.Called(ctx, vetting)
	return args.Error(0)
}

func (m *MockVettingWorkflowRepository) GetByID(ctx context.Context, id domain.ID) (*rentalDomain.VettingWorkflow, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.VettingWorkflow), args.Error(1)
}

func (m *MockVettingWorkflowRepository) GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*rentalDomain.VettingWorkflow, error) {
	args := m.Called(ctx, id, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.VettingWorkflow), args.Error(1)
}

func (m *MockVettingWorkflowRepository) Update(ctx context.Context, vetting *rentalDomain.VettingWorkflow) error {
	args := m.Called(ctx, vetting)
	return args.Error(0)
}

func (m *MockVettingWorkflowRepository) Save(ctx context.Context, vetting *rentalDomain.VettingWorkflow) error {
	args := m.Called(ctx, vetting)
	return args.Error(0)
}

func (m *MockVettingWorkflowRepository) GetByProspectID(ctx context.Context, prospectID, tenantID domain.ID) (*rentalDomain.VettingWorkflow, error) {
	args := m.Called(ctx, prospectID, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.VettingWorkflow), args.Error(1)
}

func (m *MockVettingWorkflowRepository) FindByProspectID(ctx context.Context, prospectID, tenantID domain.ID) ([]*rentalDomain.VettingWorkflow, error) {
	args := m.Called(ctx, prospectID, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.VettingWorkflow), args.Error(1)
}

func (m *MockVettingWorkflowRepository) FindByStatus(ctx context.Context, status string, tenantID domain.ID) ([]*rentalDomain.VettingWorkflow, error) {
	args := m.Called(ctx, status, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.VettingWorkflow), args.Error(1)
}

func (m *MockVettingWorkflowRepository) FindPendingVetting(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.VettingWorkflow, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.VettingWorkflow), args.Error(1)
}

func (m *MockVettingWorkflowRepository) FindCompletedVetting(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.VettingWorkflow, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.VettingWorkflow), args.Error(1)
}

func (m *MockVettingWorkflowRepository) UpdateStepStatus(ctx context.Context, id domain.ID, stepName, status string, data map[string]interface{}) error {
	args := m.Called(ctx, id, stepName, status, data)
	return args.Error(0)
}

func (m *MockVettingWorkflowRepository) List(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*rentalDomain.VettingWorkflow, error) {
	args := m.Called(ctx, tenantID, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.VettingWorkflow), args.Error(1)
}

func (m *MockVettingWorkflowRepository) Count(ctx context.Context, tenantID domain.ID) (int64, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).(int64), args.Error(1)
}

type MockTestifyLogger struct {
	mock.Mock
}

func (m *MockTestifyLogger) Info(message string, fields ...domain.Field) {
	args := make([]interface{}, 1+len(fields))
	args[0] = message
	for i, field := range fields {
		args[i+1] = field
	}
	m.Called(args...)
}

func (m *MockTestifyLogger) Error(message string, fields ...domain.Field) {
	args := make([]interface{}, 1+len(fields))
	args[0] = message
	for i, field := range fields {
		args[i+1] = field
	}
	m.Called(args...)
}

func (m *MockTestifyLogger) Warn(message string, fields ...domain.Field) {
	args := make([]interface{}, 1+len(fields))
	args[0] = message
	for i, field := range fields {
		args[i+1] = field
	}
	m.Called(args...)
}

func (m *MockTestifyLogger) Debug(message string, fields ...domain.Field) {
	args := make([]interface{}, 1+len(fields))
	args[0] = message
	for i, field := range fields {
		args[i+1] = field
	}
	m.Called(args...)
}

func (m *MockTestifyLogger) Fatal(message string, fields ...domain.Field) {
	args := make([]interface{}, 1+len(fields))
	args[0] = message
	for i, field := range fields {
		args[i+1] = field
	}
	m.Called(args...)
}

func (m *MockTestifyLogger) With(fields ...domain.Field) domain.Logger {
	args := make([]interface{}, len(fields))
	for i, field := range fields {
		args[i] = field
	}
	m.Called(args...)
	return m
}

type MockDomainEvent struct {
	eventID       domain.ID
	eventType     string
	aggregateID   domain.ID
	aggregateType string
	tenantID      domain.ID
	userID        domain.ID
	occurredAt    time.Time
	payload       interface{}
}

func (e *MockDomainEvent) GetEventID() domain.ID       { return e.eventID }
func (e *MockDomainEvent) GetEventType() string        { return e.eventType }
func (e *MockDomainEvent) GetAggregateID() domain.ID   { return e.aggregateID }
func (e *MockDomainEvent) GetAggregateType() string    { return e.aggregateType }
func (e *MockDomainEvent) GetTenantID() domain.ID      { return e.tenantID }
func (e *MockDomainEvent) GetUserID() domain.ID        { return e.userID }
func (e *MockDomainEvent) GetOccurredAt() time.Time    { return e.occurredAt }
func (e *MockDomainEvent) GetPayload() interface{}     { return e.payload }

func TestEventDrivenWorkflow_ProspectCreatedFlow(t *testing.T) {
	// Setup
	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()
	prospectID := domain.NewID()

	// Mock services
	mockUserService := &MockUserService{}
	mockNotificationService := &MockNotificationService{}
	mockPropertyService := &MockPropertyService{}
	mockPaymentService := &MockPaymentService{}
	mockVettingService := &MockVettingService{}
	mockVettingRepo := &MockVettingWorkflowRepository{}
	mockLogger := &MockTestifyLogger{}

	// Create event handler
	handler := handlers.NewProspectEventHandler(
		mockLogger,
		mockUserService,
		mockNotificationService,
		mockPropertyService,
		mockPaymentService,
		mockVettingService,
		mockVettingRepo,
	)

	// Test prospect created event handling
	t.Run("ProspectCreated_SendsWelcomeEmail", func(t *testing.T) {
		// Arrange
		eventPayload := map[string]interface{}{
			"email":      "test@example.com",
			"first_name": "John",
			"last_name":  "Doe",
		}

		event := &MockDomainEvent{
			eventID:       domain.NewID(),
			eventType:     "rental.prospect.created",
			aggregateID:   prospectID,
			aggregateType: "prospect",
			tenantID:      tenantID,
			userID:        userID,
			occurredAt:    time.Now(),
			payload:       eventPayload,
		}

		// Setup expectations
		mockNotificationService.On("SendWelcomeEmail", ctx, "test@example.com", "John", "Doe").Return(nil)
		mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()
		mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()

		// Act
		err := handler.HandleProspectCreated(ctx, event)

		// Assert
		assert.NoError(t, err)
		mockNotificationService.AssertExpectations(t)
		mockLogger.AssertExpectations(t)
	})

	// Test application submitted event handling
	t.Run("ApplicationSubmitted_StartsVettingAndSendsConfirmation", func(t *testing.T) {
		// Arrange
		eventPayload := map[string]interface{}{
			"email":                    "test@example.com",
			"first_name":              "John",
			"last_name":               "Doe",
			"application_submitted_at": time.Now(),
		}

		event := &MockDomainEvent{
			eventID:       domain.NewID(),
			eventType:     "rental.application.submitted",
			aggregateID:   prospectID,
			aggregateType: "prospect",
			tenantID:      tenantID,
			userID:        userID,
			occurredAt:    time.Now(),
			payload:       eventPayload,
		}

		// Setup expectations
		mockNotificationService.On("SendApplicationConfirmation", ctx, "test@example.com", "John", "Doe", prospectID).Return(nil)
		mockVettingService.On("StartAutomatedVetting", ctx, prospectID).Return(nil)
		mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()
		mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()

		// Act
		err := handler.HandleApplicationSubmitted(ctx, event)

		// Assert
		assert.NoError(t, err)
		mockNotificationService.AssertExpectations(t)
		mockVettingService.AssertExpectations(t)
		mockLogger.AssertExpectations(t)
	})

	// Test prospect approved event handling
	t.Run("ProspectApproved_SendsApprovalNotification", func(t *testing.T) {
		// Arrange
		eventPayload := map[string]interface{}{
			"email":           "test@example.com",
			"first_name":      "John",
			"last_name":       "Doe",
			"approval_reason": "Vetting completed successfully",
		}

		event := &MockDomainEvent{
			eventID:       domain.NewID(),
			eventType:     "rental.prospect.approved",
			aggregateID:   prospectID,
			aggregateType: "prospect",
			tenantID:      tenantID,
			userID:        userID,
			occurredAt:    time.Now(),
			payload:       eventPayload,
		}

		// Setup expectations
		mockNotificationService.On("SendApprovalNotification", ctx, "test@example.com", "John", "Doe", "Vetting completed successfully").Return(nil)
		mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()
		mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()

		// Act
		err := handler.HandleProspectApproved(ctx, event)

		// Assert
		assert.NoError(t, err)
		mockNotificationService.AssertExpectations(t)
		mockLogger.AssertExpectations(t)
	})

	// Test renter activated event handling
	t.Run("RenterActivated_SetupPaymentProfileAndSendsActivationEmail", func(t *testing.T) {
		// Arrange
		renterProfileID := domain.NewID()
		userAccountID := domain.NewID()

		eventPayload := map[string]interface{}{
			"email":              "test@example.com",
			"first_name":         "John",
			"last_name":          "Doe",
			"user_account_id":    userAccountID,
			"auto_login_enabled": true,
		}

		event := &MockDomainEvent{
			eventID:       domain.NewID(),
			eventType:     "rental.renter.activated",
			aggregateID:   renterProfileID,
			aggregateType: "renter_profile",
			tenantID:      tenantID,
			userID:        userID,
			occurredAt:    time.Now(),
			payload:       eventPayload,
		}

		// Setup expectations
		mockPaymentService.On("SetupRenterPaymentProfile", ctx, renterProfileID, "test@example.com", "John", "Doe").Return(nil)
		mockNotificationService.On("SendActivationEmail", ctx, "test@example.com", "John", "Doe", userAccountID, true).Return(nil)
		mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()
		mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()

		// Act
		err := handler.HandleRenterActivated(ctx, event)

		// Assert
		assert.NoError(t, err)
		mockPaymentService.AssertExpectations(t)
		mockNotificationService.AssertExpectations(t)
		mockLogger.AssertExpectations(t)
	})
}

func TestEventStore_StorageAndRetrieval(t *testing.T) {
	// Setup
	ctx := context.Background()
	mockLogger := &MockTestifyLogger{}
	eventStore := eventstore.NewPostgreSQLEventStore(nil, mockLogger)

	// Test event storage
	t.Run("SaveEvent_StoresEventSuccessfully", func(t *testing.T) {
		// Arrange
		event := &eventstore.StoredEvent{
			EventType:        "rental.prospect.created",
			AggregateID:      domain.NewID(),
			AggregateType:    "prospect",
			AggregateVersion: 1,
			TenantID:         domain.NewID(),
			UserID:          domain.NewID(),
			EventData:       []byte(`{"email": "test@example.com"}`),
			OccurredAt:      time.Now(),
			SchemaVersion:   "1.0",
		}

		// Setup expectations
		mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()

		// Act
		err := eventStore.SaveEvent(ctx, event)

		// Assert
		assert.NoError(t, err)
		assert.False(t, event.EventID.IsZero())
		assert.False(t, event.StoredAt.IsZero())
		mockLogger.AssertExpectations(t)
	})

	// Test event retrieval
	t.Run("GetEventsForAggregate_RetrievesEventsSuccessfully", func(t *testing.T) {
		// Arrange
		aggregateID := domain.NewID()

		// Setup expectations
		mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()

		// Act
		events, err := eventStore.GetEventsForAggregate(ctx, aggregateID, 0)

		// Assert
		assert.NoError(t, err)
		assert.NotNil(t, events)
		mockLogger.AssertExpectations(t)
	})
}

func TestEventProjector_ProspectJourney(t *testing.T) {
	// Setup
	ctx := context.Background()
	mockLogger := &MockTestifyLogger{}
	eventStore := eventstore.NewPostgreSQLEventStore(nil, mockLogger)
	projector := eventstore.NewEventProjector(eventStore, mockLogger)

	t.Run("ProjectProspectJourney_CreatesTimelineSuccessfully", func(t *testing.T) {
		// Arrange
		prospectID := domain.NewID()

		// Setup expectations - the event store will return empty events
		mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()
		mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()

		// Act
		journey, err := projector.ProjectProspectJourney(ctx, prospectID)

		// Assert
		assert.NoError(t, err)
		assert.NotNil(t, journey)
		assert.Equal(t, prospectID, journey.ProspectID)
		assert.NotNil(t, journey.Timeline)
		mockLogger.AssertExpectations(t)
	})

	t.Run("GetAuditTrail_GeneratesAuditSuccessfully", func(t *testing.T) {
		// Arrange
		tenantID := domain.NewID()
		aggregateType := "prospect"
		fromTimestamp := time.Now().Add(-24 * time.Hour)

		// Setup expectations
		mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()
		mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()

		// Act
		auditTrail, err := projector.GetAuditTrail(ctx, tenantID, aggregateType, fromTimestamp)

		// Assert
		assert.NoError(t, err)
		assert.NotNil(t, auditTrail)
		assert.Equal(t, tenantID, auditTrail.TenantID)
		assert.Equal(t, aggregateType, auditTrail.AggregateType)
		assert.Equal(t, fromTimestamp, auditTrail.FromTimestamp)
		assert.NotNil(t, auditTrail.Events)
		mockLogger.AssertExpectations(t)
	})
}

func TestCompleteProspectLifecycleIntegration(t *testing.T) {
	// This test simulates a complete prospect-to-renter workflow
	t.Run("CompleteWorkflow_ProspectToRenter", func(t *testing.T) {
		ctx := context.Background()
		_ = ctx // Suppress unused variable warning
		tenantID := domain.NewID()
		createdBy := domain.NewID()

		// Step 1: Create a prospect
		prospect, err := rentalDomain.NewProspect(
			"john.doe@example.com",
			"John",
			"Doe",
			"+221123456789",
			tenantID,
			createdBy,
		)

		assert.NoError(t, err)
		assert.Equal(t, rentalDomain.ProspectStatusProspect, prospect.Status)
		assert.Len(t, prospect.GetEvents(), 1) // ProspectCreatedEvent should be added

		// Step 2: Submit application
		personalInfo := rentalDomain.PersonalInformation{
			DateOfBirth: &time.Time{},
			Nationality: "Senegalese",
		}
		employmentInfo := rentalDomain.EmploymentInformation{
			EmploymentStatus: "employed",
			EmployerName:     "Tech Corp",
		}
		references := []rentalDomain.Reference{
			{Name: "Jane Smith", Relationship: "employer", Email: "jane@techcorp.com"},
		}

		err = prospect.SubmitApplication(personalInfo, employmentInfo, references, true, createdBy)
		assert.NoError(t, err)
		assert.Equal(t, rentalDomain.ProspectStatusApplicant, prospect.Status)
		assert.Len(t, prospect.GetEvents(), 2) // Should have both events now

		// Step 3: Approve prospect
		err = prospect.Approve(createdBy, "All checks passed")
		assert.NoError(t, err)
		assert.Equal(t, rentalDomain.ProspectStatusApproved, prospect.Status)
		assert.Len(t, prospect.GetEvents(), 3) // Should have approval event

		// Step 4: Convert to renter
		renterProfileID := domain.NewID()
		err = prospect.ConvertToRenter(renterProfileID, createdBy)
		assert.NoError(t, err)
		assert.Equal(t, rentalDomain.ProspectStatusRenter, prospect.Status)
		assert.Len(t, prospect.GetEvents(), 4) // Should have activation event

		// Verify the complete journey
		events := prospect.GetEvents()
		if assert.Len(t, events, 4, "Should have exactly 4 domain events") {
			assert.Equal(t, "rental.prospect.created", events[0].GetEventType())
			assert.Equal(t, "rental.application.submitted", events[1].GetEventType())
			assert.Equal(t, "rental.prospect.approved", events[2].GetEventType())
			assert.Equal(t, "rental.renter.activated", events[3].GetEventType())
		}
	})
}

// Benchmark tests for event processing performance
func BenchmarkEventProcessing(b *testing.B) {
	ctx := context.Background()
	_ = ctx // Suppress unused variable warning
	tenantID := domain.NewID()
	createdBy := domain.NewID()

	b.Run("ProspectCreation", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			prospect, _ := rentalDomain.NewProspect(
				"test@example.com",
				"Test",
				"User",
				"+221123456789",
				tenantID,
				createdBy,
			)
			_ = prospect
		}
	})

	b.Run("ApplicationSubmission", func(b *testing.B) {
		prospect, _ := rentalDomain.NewProspect(
			"test@example.com",
			"Test", 
			"User",
			"+221123456789",
			tenantID,
			createdBy,
		)
		_ = prospect // Suppress unused variable warning

		personalInfo := rentalDomain.PersonalInformation{DateOfBirth: &time.Time{}}
		employmentInfo := rentalDomain.EmploymentInformation{EmploymentStatus: "employed"}
		references := []rentalDomain.Reference{{Name: "Test", Email: "test@example.com"}}

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			// Create new prospect for each iteration to avoid state issues
			p, _ := rentalDomain.NewProspect(
				"test@example.com",
				"Test",
				"User", 
				"+221123456789",
				tenantID,
				createdBy,
			)
			_ = p.SubmitApplication(personalInfo, employmentInfo, references, true, createdBy)
		}
	})
}