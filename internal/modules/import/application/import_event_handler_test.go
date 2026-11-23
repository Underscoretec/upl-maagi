package application

import (
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"
	"time"

	"maagi/internal/modules/import/application/services"
	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"
)

// ============================================================================
// Mock Implementations
// ============================================================================

// MockImportJobRepository provides a minimal repository mock
type MockImportJobRepository struct {
	jobs map[string]*importDomain.ImportJob
}

type MockInboxStore struct {
	processed map[string]bool
}

func NewMockInboxStore() *MockInboxStore {
	return &MockInboxStore{processed: make(map[string]bool)}
}

func (m *MockInboxStore) ProcessIdempotent(
	ctx context.Context,
	tenantID, messageID, handlerName, eventType string,
	payload json.RawMessage,
	handler func(ctx context.Context) error,
) error {
	key := tenantID + "|" + messageID + "|" + handlerName
	if m.processed[key] {
		return nil
	}
	m.processed[key] = true
	return handler(ctx)
}

type MockFileService struct{}

func (m *MockFileService) SaveUploadedFile(ctx context.Context, file io.Reader, fileName, contentType string, tenantID domain.ID) (string, error) {
	return domain.NewID().String(), nil
}

func (m *MockFileService) GetFileReader(ctx context.Context, fileURL string) (io.ReadCloser, error) {
	return io.NopCloser(strings.NewReader("email,first_name,last_name,owner_type\n")), nil
}

func NewMockImportJobRepository() *MockImportJobRepository {
	return &MockImportJobRepository{
		jobs: make(map[string]*importDomain.ImportJob),
	}
}

func (m *MockImportJobRepository) Create(ctx context.Context, job *importDomain.ImportJob) error {
	m.jobs[job.ID.String()] = job
	return nil
}

func (m *MockImportJobRepository) Update(ctx context.Context, job *importDomain.ImportJob) error {
	m.jobs[job.ID.String()] = job
	return nil
}

func (m *MockImportJobRepository) Save(ctx context.Context, job *importDomain.ImportJob) error {
	m.jobs[job.ID.String()] = job
	return nil
}

func (m *MockImportJobRepository) FindByID(ctx context.Context, id, tenantID domain.ID) (*importDomain.ImportJob, error) {
	job, exists := m.jobs[id.String()]
	if !exists {
		return nil, domain.NewNotFoundError("import_job", "job not found")
	}
	return job, nil
}

func (m *MockImportJobRepository) List(ctx context.Context, tenantID domain.ID, filters importDomain.ImportJobFilters) ([]*importDomain.ImportJob, error) {
	return []*importDomain.ImportJob{}, nil
}

func (m *MockImportJobRepository) Delete(ctx context.Context, id, tenantID domain.ID) error {
	delete(m.jobs, id.String())
	return nil
}

func (m *MockImportJobRepository) GetByStatus(ctx context.Context, tenantID domain.ID, status importDomain.ImportJobStatus) ([]*importDomain.ImportJob, error) {
	return []*importDomain.ImportJob{}, nil
}

func (m *MockImportJobRepository) GetByType(ctx context.Context, tenantID domain.ID, importType importDomain.ImportJobType) ([]*importDomain.ImportJob, error) {
	return []*importDomain.ImportJob{}, nil
}

func (m *MockImportJobRepository) Count(ctx context.Context, tenantID domain.ID) (int64, error) {
	return 0, nil
}

// MockEventPublisher tracks published events
type MockEventPublisher struct {
	events []domain.DomainEvent
}

func NewMockEventPublisher() *MockEventPublisher {
	return &MockEventPublisher{
		events: make([]domain.DomainEvent, 0),
	}
}

func (m *MockEventPublisher) Publish(ctx context.Context, event domain.DomainEvent) error {
	m.events = append(m.events, event)
	return nil
}

// MockRealtimeNotifier mocks the RealtimeNotifier for testing
type MockRealtimeNotifier struct {
	tenantMessages map[string][]interface{}
	userMessages   map[string][]interface{}
}

func NewMockRealtimeNotifier() *MockRealtimeNotifier {
	return &MockRealtimeNotifier{
		tenantMessages: make(map[string][]interface{}),
		userMessages:   make(map[string][]interface{}),
	}
}

func (m *MockRealtimeNotifier) BroadcastToTenant(tenantID domain.ID, message interface{}) {
	key := tenantID.String()
	m.tenantMessages[key] = append(m.tenantMessages[key], message)
}

func (m *MockRealtimeNotifier) BroadcastToUser(tenantID, userID domain.ID, message interface{}) {
	key := tenantID.String() + ":" + userID.String()
	m.userMessages[key] = append(m.userMessages[key], message)
}

func (m *MockRealtimeNotifier) GetTenantMessages(tenantID domain.ID) []interface{} {
	return m.tenantMessages[tenantID.String()]
}

func (m *MockRealtimeNotifier) GetUserMessages(tenantID, userID domain.ID) []interface{} {
	key := tenantID.String() + ":" + userID.String()
	return m.userMessages[key]
}

// MockLogger mocks the Logger for testing
type MockLogger struct {
	infoLogs  []string
	errorLogs []string
	warnLogs  []string
}

func NewMockLogger() *MockLogger {
	return &MockLogger{
		infoLogs:  make([]string, 0),
		errorLogs: make([]string, 0),
		warnLogs:  make([]string, 0),
	}
}

func (m *MockLogger) Info(msg string, fields ...domain.Field) {
	m.infoLogs = append(m.infoLogs, msg)
}

func (m *MockLogger) Error(msg string, fields ...domain.Field) {
	m.errorLogs = append(m.errorLogs, msg)
}

func (m *MockLogger) Warn(msg string, fields ...domain.Field) {
	m.warnLogs = append(m.warnLogs, msg)
}

func (m *MockLogger) Debug(msg string, fields ...domain.Field) {
	// Not needed for tests
}

func (m *MockLogger) Fatal(msg string, fields ...domain.Field) {
	// For tests, just add to error logs
	m.errorLogs = append(m.errorLogs, msg)
}

func (m *MockLogger) With(fields ...domain.Field) domain.Logger {
	return m
}

func (m *MockLogger) WithError(err error) domain.Logger {
	return m
}

func (m *MockLogger) WithContext(ctx context.Context) domain.Logger {
	return m
}

// ============================================================================
// Helper Functions
// ============================================================================

// createTestOrchestrator creates an orchestrator with mocked dependencies
func createTestOrchestrator(repo *MockImportJobRepository, logger *MockLogger) *services.ImportOrchestrator {
	mockPublisher := NewMockEventPublisher()
	registry := services.NewImportProcessorRegistry()
	mockFileService := &MockFileService{}

	return services.NewImportOrchestrator(
		repo,
		registry,
		mockPublisher,
		mockFileService,
		logger,
	)
}

func wrapInEnvelope(t *testing.T, eventType string, tenantID, userID, aggregateID domain.ID, payload interface{}) []byte {
	t.Helper()

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("failed to marshal payload: %v", err)
	}

	var payloadMap map[string]interface{}
	if err := json.Unmarshal(payloadBytes, &payloadMap); err != nil {
		t.Fatalf("failed to unmarshal payload to map: %v", err)
	}

	env := EventEnvelope{
		EventID:       domain.NewID(),
		EventType:     eventType,
		AggregateID:   aggregateID,
		AggregateType: "import_job",
		OccurredAt:    time.Now(),
		UserID:        userID,
		TenantID:      tenantID,
		Payload:       payloadMap,
		Version:       "1",
	}

	data, err := json.Marshal(env)
	if err != nil {
		t.Fatalf("failed to marshal envelope: %v", err)
	}

	return data
}

// ============================================================================
// Test Suite
// ============================================================================

func TestImportJobEventHandler_HandleJobCreatedEvent(t *testing.T) {
	tests := []struct {
		name            string
		event           importDomain.ImportJobCreatedEvent
		validateOnly    bool
		expectProcess   bool
		orchestratorErr error
	}{
		{
			name: "successfully handles job created event and triggers processing",
			event: importDomain.ImportJobCreatedEvent{
				JobID:           domain.NewID(),
				TenantID:        domain.NewID(),
				CreatedBy:       domain.NewID(),
				EntityType:      importDomain.EntityTypeProspect,
				FileID:          domain.NewID(),
				FileName:        "prospects.csv",
				FileSize:        1024,
				TotalRows:       10,
				Status:          importDomain.ImportStatusPending,
				SkipDuplicates:  true,
				ContinueOnError: true,
				ValidateOnly:    false,
				CreatedAt:       time.Now(),
			},
			validateOnly:  false,
			expectProcess: true,
		},
		{
			name: "skips processing for validate-only jobs",
			event: importDomain.ImportJobCreatedEvent{
				JobID:        domain.NewID(),
				TenantID:     domain.NewID(),
				CreatedBy:    domain.NewID(),
				EntityType:   importDomain.EntityTypeProspect,
				FileName:     "prospects.csv",
				TotalRows:    10,
				ValidateOnly: true,
				CreatedAt:    time.Now(),
			},
			validateOnly:  true,
			expectProcess: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup mocks
			mockRepo := NewMockImportJobRepository()
			mockNotifier := NewMockRealtimeNotifier()
			mockLogger := NewMockLogger()
			mockInbox := NewMockInboxStore()

			// Create test job in repository
			job, _ := importDomain.NewImportJob(
				importDomain.ImportJobType("prospects"),
				tt.event.FileName,
				tt.event.TotalRows,
				tt.event.TenantID,
				tt.event.CreatedBy,
			)
			job.ID = tt.event.JobID
			mockRepo.Create(context.Background(), job)

			orchestrator := createTestOrchestrator(mockRepo, mockLogger)

			// Create handler
			handler := NewImportJobEventHandler(orchestrator, mockNotifier, mockInbox, mockLogger)

			envelopeData := wrapInEnvelope(t, tt.event.EventName(), tt.event.TenantID, tt.event.CreatedBy, tt.event.JobID, tt.event)

			// Handle event
			ctx := context.Background()
			err := handler.HandleJobCreatedEvent(ctx, envelopeData)
			if err != nil {
				t.Errorf("HandleJobCreatedEvent() error = %v", err)
			}

			// Give goroutine time to execute
			if tt.expectProcess {
				time.Sleep(200 * time.Millisecond)
			}

			// Verify logging
			if len(mockLogger.infoLogs) == 0 {
				t.Error("expected info logs, but got none")
			}

			// For validate-only jobs, verify no processing logs
			if tt.validateOnly {
				// Should see logs about skipping processing
				skipFound := false
				for _, log := range mockLogger.infoLogs {
					if strings.Contains(log, "Skipping") || strings.Contains(log, "skipping") {
						skipFound = true
						break
					}
				}
				if !skipFound {
					t.Error("expected log message about skipping validate-only job")
				}
			}
		})
	}
}

func TestImportJobEventHandler_HandleJobStatusChangedEvent(t *testing.T) {
	tests := []struct {
		name               string
		event              importDomain.ImportJobStatusChangedEvent
		expectNotification bool
	}{
		{
			name: "successfully handles status change and sends notification",
			event: importDomain.ImportJobStatusChangedEvent{
				JobID:           domain.NewID(),
				TenantID:        domain.NewID(),
				EntityType:      importDomain.EntityTypeProspect,
				OldStatus:       importDomain.ImportStatusPending,
				NewStatus:       importDomain.ImportStatusProcessing,
				Message:         "Job started processing",
				UpdatedAt:       time.Now(),
				TotalRows:       100,
				ProcessedRows:   10,
				SuccessCount:    8,
				FailedCount:     2,
				ProgressPercent: 10.0,
			},
			expectNotification: true,
		},
		{
			name: "handles completion status change",
			event: importDomain.ImportJobStatusChangedEvent{
				JobID:           domain.NewID(),
				TenantID:        domain.NewID(),
				EntityType:      importDomain.EntityTypeOwner,
				OldStatus:       importDomain.ImportStatusProcessing,
				NewStatus:       importDomain.ImportStatusCompleted,
				Message:         "Job completed successfully",
				UpdatedAt:       time.Now(),
				TotalRows:       50,
				ProcessedRows:   50,
				SuccessCount:    45,
				FailedCount:     5,
				ProgressPercent: 100.0,
			},
			expectNotification: true,
		},
		{
			name: "handles failed status change",
			event: importDomain.ImportJobStatusChangedEvent{
				JobID:           domain.NewID(),
				TenantID:        domain.NewID(),
				EntityType:      importDomain.EntityTypeProperty,
				OldStatus:       importDomain.ImportStatusProcessing,
				NewStatus:       importDomain.ImportStatusFailed,
				Message:         "Job failed due to validation errors",
				UpdatedAt:       time.Now(),
				TotalRows:       100,
				ProcessedRows:   25,
				SuccessCount:    20,
				FailedCount:     5,
				ProgressPercent: 25.0,
			},
			expectNotification: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup mocks
			mockRepo := NewMockImportJobRepository()
			mockNotifier := NewMockRealtimeNotifier()
			mockLogger := NewMockLogger()
			mockInbox := NewMockInboxStore()

			orchestrator := createTestOrchestrator(mockRepo, mockLogger)

			// Create handler
			handler := NewImportJobEventHandler(orchestrator, mockNotifier, mockInbox, mockLogger)
			eventData := wrapInEnvelope(t, tt.event.EventName(), tt.event.TenantID, domain.NewID(), tt.event.JobID, tt.event)

			// Handle event
			ctx := context.Background()
			err := handler.HandleJobStatusChangedEvent(ctx, eventData)
			if err != nil {
				t.Errorf("HandleJobStatusChangedEvent() error = %v", err)
			}

			// Verify notification was sent
			if tt.expectNotification {
				messages := mockNotifier.GetTenantMessages(tt.event.TenantID)
				if len(messages) == 0 {
					t.Error("expected WebSocket notification, but none was sent")
				} else {
					// Verify message structure
					msg, ok := messages[0].(map[string]interface{})
					if !ok {
						t.Fatal("notification message is not a map")
					}

					// Verify topic
					if topic, ok := msg["topic"].(string); !ok || topic != "import.job.status_changed" {
						t.Errorf("expected topic 'import.job.status_changed', got %v", msg["topic"])
					}

					// Verify data contains entity_type
					data, ok := msg["data"].(map[string]interface{})
					if !ok {
						t.Fatal("notification data is not a map")
					}

					entityType, ok := data["entity_type"].(string)
					if !ok || entityType != string(tt.event.EntityType) {
						t.Errorf("expected entity_type '%s', got %v", tt.event.EntityType, data["entity_type"])
					}

					// Verify data contains progress information
					if _, ok := data["progress_percent"]; !ok {
						t.Error("expected progress_percent in notification data")
					}

					// Verify metadata contains entity_type
					metadata, ok := msg["metadata"].(map[string]interface{})
					if !ok {
						t.Fatal("notification metadata is not a map")
					}

					if metaEntityType, ok := metadata["entity_type"].(string); !ok || metaEntityType != string(tt.event.EntityType) {
						t.Errorf("expected metadata entity_type '%s', got %v", tt.event.EntityType, metadata["entity_type"])
					}
				}
			}

			// Verify logging
			if len(mockLogger.infoLogs) == 0 {
				t.Error("expected info logs, but got none")
			}
		})
	}
}

func TestImportJobEventHandler_HandleJobCompletedEvent(t *testing.T) {
	tests := []struct {
		name               string
		event              importDomain.ImportJobCompletedEvent
		expectNotification bool
	}{
		{
			name: "successfully handles completion event and sends notification",
			event: importDomain.ImportJobCompletedEvent{
				JobID:        domain.NewID(),
				TenantID:     domain.NewID(),
				EntityType:   importDomain.EntityTypeProspect,
				Status:       importDomain.ImportStatusCompleted,
				TotalRows:    100,
				SuccessCount: 95,
				FailedCount:  5,
				SkippedCount: 0,
				Duration:     120000, // 2 minutes
				CompletedAt:  time.Now(),
			},
			expectNotification: true,
		},
		{
			name: "handles failed completion event",
			event: importDomain.ImportJobCompletedEvent{
				JobID:        domain.NewID(),
				TenantID:     domain.NewID(),
				EntityType:   importDomain.EntityTypeOwner,
				Status:       importDomain.ImportStatusFailed,
				TotalRows:    50,
				SuccessCount: 10,
				FailedCount:  5,
				SkippedCount: 35,
				Duration:     30000, // 30 seconds
				ErrorMessage: "Too many validation errors",
				CompletedAt:  time.Now(),
			},
			expectNotification: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup mocks
			mockRepo := NewMockImportJobRepository()
			mockNotifier := NewMockRealtimeNotifier()
			mockLogger := NewMockLogger()
			mockInbox := NewMockInboxStore()

			orchestrator := createTestOrchestrator(mockRepo, mockLogger)

			// Create handler
			handler := NewImportJobEventHandler(orchestrator, mockNotifier, mockInbox, mockLogger)

			envelopeData := wrapInEnvelope(t, tt.event.EventName(), tt.event.TenantID, domain.NewID(), tt.event.JobID, tt.event)

			// Handle event
			ctx := context.Background()
			err := handler.HandleJobCompletedEvent(ctx, envelopeData)
			if err != nil {
				t.Errorf("HandleJobCompletedEvent() error = %v", err)
			}

			// Verify notification was sent
			if tt.expectNotification {
				messages := mockNotifier.GetTenantMessages(tt.event.TenantID)
				if len(messages) == 0 {
					t.Error("expected WebSocket notification, but none was sent")
				} else {
					// Verify message structure
					msg, ok := messages[0].(map[string]interface{})
					if !ok {
						t.Fatal("notification message is not a map")
					}

					// Verify topic
					if topic, ok := msg["topic"].(string); !ok || topic != "import.job.completed" {
						t.Errorf("expected topic 'import.job.completed', got %v", msg["topic"])
					}

					// Verify data contains entity_type and completion details
					data, ok := msg["data"].(map[string]interface{})
					if !ok {
						t.Fatal("notification data is not a map")
					}

					entityType, ok := data["entity_type"].(string)
					if !ok || entityType != string(tt.event.EntityType) {
						t.Errorf("expected entity_type '%s', got %v", tt.event.EntityType, data["entity_type"])
					}

					// Verify completion statistics
					if _, ok := data["total_rows"]; !ok {
						t.Error("expected total_rows in notification data")
					}
					if _, ok := data["success_count"]; !ok {
						t.Error("expected success_count in notification data")
					}
					if _, ok := data["failed_count"]; !ok {
						t.Error("expected failed_count in notification data")
					}
					if _, ok := data["duration_ms"]; !ok {
						t.Error("expected duration_ms in notification data")
					}
				}
			}

			// Verify logging
			if len(mockLogger.infoLogs) == 0 {
				t.Error("expected info logs, but got none")
			}
		})
	}
}

func TestImportJobEventHandler_HandleRecordProcessedEvent(t *testing.T) {
	tests := []struct {
		name       string
		event      importDomain.ImportRecordProcessedEvent
		expectWarn bool
	}{
		{
			name: "handles successful record processing silently",
			event: importDomain.ImportRecordProcessedEvent{
				JobID:       domain.NewID(),
				TenantID:    domain.NewID(),
				EntityType:  importDomain.EntityTypeProspect,
				RowNumber:   1,
				Action:      importDomain.ImportActionCreated,
				EntityID:    func() *domain.ID { id := domain.NewID(); return &id }(),
				ErrorCount:  0,
				ProcessedAt: time.Now(),
			},
			expectWarn: false,
		},
		{
			name: "logs warning for failed record processing",
			event: importDomain.ImportRecordProcessedEvent{
				JobID:       domain.NewID(),
				TenantID:    domain.NewID(),
				EntityType:  importDomain.EntityTypeProspect,
				RowNumber:   5,
				Action:      importDomain.ImportActionFailed,
				EntityID:    nil,
				ErrorCount:  3,
				ProcessedAt: time.Now(),
			},
			expectWarn: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup mocks
			mockRepo := NewMockImportJobRepository()
			mockNotifier := NewMockRealtimeNotifier()
			mockLogger := NewMockLogger()
			mockInbox := NewMockInboxStore()

			orchestrator := createTestOrchestrator(mockRepo, mockLogger)

			// Create handler
			handler := NewImportJobEventHandler(orchestrator, mockNotifier, mockInbox, mockLogger)

			eventData := wrapInEnvelope(t, tt.event.EventName(), tt.event.TenantID, domain.NewID(), tt.event.JobID, tt.event)

			// Handle event
			ctx := context.Background()
			err := handler.HandleRecordProcessedEvent(ctx, eventData)
			if err != nil {
				t.Errorf("HandleRecordProcessedEvent() error = %v", err)
			}

			// Verify warning logging for failed records
			if tt.expectWarn && len(mockLogger.warnLogs) == 0 {
				t.Error("expected warning logs for failed record, but got none")
			}

			// Verify no WebSocket notification (too high volume)
			messages := mockNotifier.GetTenantMessages(tt.event.TenantID)
			if len(messages) > 0 {
				t.Error("expected no WebSocket notification for record events, but got one")
			}
		})
	}
}

func TestImportJobEventHandler_InvalidEventData(t *testing.T) {
	tests := []struct {
		name      string
		eventData []byte
		handler   func(*ImportJobEventHandler, context.Context, []byte) error
	}{
		{
			name:      "HandleJobCreatedEvent with invalid JSON",
			eventData: []byte("invalid json"),
			handler: func(h *ImportJobEventHandler, ctx context.Context, data []byte) error {
				return h.HandleJobCreatedEvent(ctx, data)
			},
		},
		{
			name:      "HandleJobStatusChangedEvent with invalid JSON",
			eventData: []byte("invalid json"),
			handler: func(h *ImportJobEventHandler, ctx context.Context, data []byte) error {
				return h.HandleJobStatusChangedEvent(ctx, data)
			},
		},
		{
			name:      "HandleJobCompletedEvent with invalid JSON",
			eventData: []byte("invalid json"),
			handler: func(h *ImportJobEventHandler, ctx context.Context, data []byte) error {
				return h.HandleJobCompletedEvent(ctx, data)
			},
		},
		{
			name:      "HandleRecordProcessedEvent with invalid JSON",
			eventData: []byte("invalid json"),
			handler: func(h *ImportJobEventHandler, ctx context.Context, data []byte) error {
				return h.HandleRecordProcessedEvent(ctx, data)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup mocks
			mockRepo := NewMockImportJobRepository()
			mockNotifier := NewMockRealtimeNotifier()
			mockLogger := NewMockLogger()
			mockInbox := NewMockInboxStore()

			orchestrator := createTestOrchestrator(mockRepo, mockLogger)

			// Create handler
			handler := NewImportJobEventHandler(orchestrator, mockNotifier, mockInbox, mockLogger)

			// Handle invalid event
			ctx := context.Background()
			err := tt.handler(handler, ctx, tt.eventData)
			if err == nil {
				t.Error("expected error for invalid JSON, but got nil")
			}
		})
	}
}

func TestImportJobEventHandler_NilRealtimeNotifier(t *testing.T) {
	// Test that handlers work correctly when RealtimeNotifier is nil
	mockRepo := NewMockImportJobRepository()
	mockLogger := NewMockLogger()

	orchestrator := createTestOrchestrator(mockRepo, mockLogger)
	mockInbox := NewMockInboxStore()

	// Create handler with nil notifier
	handler := NewImportJobEventHandler(orchestrator, nil, mockInbox, mockLogger)

	// Create status changed event
	event := importDomain.ImportJobStatusChangedEvent{
		JobID:           domain.NewID(),
		TenantID:        domain.NewID(),
		EntityType:      importDomain.EntityTypeProspect,
		OldStatus:       importDomain.ImportStatusPending,
		NewStatus:       importDomain.ImportStatusProcessing,
		Message:         "Job started",
		UpdatedAt:       time.Now(),
		TotalRows:       10,
		ProcessedRows:   0,
		SuccessCount:    0,
		FailedCount:     0,
		ProgressPercent: 0,
	}

	envelopeData := wrapInEnvelope(t, event.EventName(), event.TenantID, domain.NewID(), event.JobID, event)

	// Handle event - should not panic
	ctx := context.Background()
	err := handler.HandleJobStatusChangedEvent(ctx, envelopeData)
	if err != nil {
		t.Errorf("HandleJobStatusChangedEvent() error = %v", err)
	}

	// Verify logging still works
	if len(mockLogger.infoLogs) == 0 {
		t.Error("expected info logs, but got none")
	}
}
