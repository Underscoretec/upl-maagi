package events

import (
	"context"
	"testing"
	"time"

	documentDomain "maagi/internal/modules/documents/domain"
	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// mockEventBus is a mock implementation of EventBus for testing
type mockEventBus struct {
	subscriptions map[string]sharedDomain.EventHandler
	publishedEvents []sharedDomain.DomainEvent
}

func newMockEventBus() *mockEventBus {
	return &mockEventBus{
		subscriptions: make(map[string]sharedDomain.EventHandler),
		publishedEvents: make([]sharedDomain.DomainEvent, 0),
	}
}

func (m *mockEventBus) Publish(ctx context.Context, event sharedDomain.DomainEvent) error {
	m.publishedEvents = append(m.publishedEvents, event)
	return nil
}

func (m *mockEventBus) Subscribe(eventType string, handler sharedDomain.EventHandler) error {
	m.subscriptions[eventType] = handler
	return nil
}

func (m *mockEventBus) Close() error {
	return nil
}

// MockLogger is a mock implementation of Logger for testing
type MockLogger struct {
	mock.Mock
}

func (m *MockLogger) Debug(msg string, fields ...sharedDomain.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Info(msg string, fields ...sharedDomain.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Warn(msg string, fields ...sharedDomain.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Error(msg string, fields ...sharedDomain.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Fatal(msg string, fields ...sharedDomain.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) With(fields ...sharedDomain.Field) sharedDomain.Logger {
	return m
}

// TestDocumentGeneratedHandler_GetEventType verifies handler returns correct event type
func TestDocumentGeneratedHandler_GetEventType(t *testing.T) {
	handler := NewDocumentGeneratedHandler(nil, nil)

	assert.Equal(t, documentDomain.EventTypeDocumentGenerated, handler.GetEventType())
	assert.Equal(t, "document.generated", handler.GetEventType())
}

// TestDocumentSentHandler_GetEventType verifies handler returns correct event type
func TestDocumentSentHandler_GetEventType(t *testing.T) {
	handler := NewDocumentSentHandler(nil, nil)

	assert.Equal(t, documentDomain.EventTypeDocumentSent, handler.GetEventType())
	assert.Equal(t, "document.sent", handler.GetEventType())
}

// TestDocumentArchivedHandler_GetEventType verifies handler returns correct event type
func TestDocumentArchivedHandler_GetEventType(t *testing.T) {
	handler := NewDocumentArchivedHandler(nil, nil)

	assert.Equal(t, documentDomain.EventTypeDocumentArchived, handler.GetEventType())
	assert.Equal(t, "document.archived", handler.GetEventType())
}

// TestInvoiceCreatedDocumentHandler_GetEventType verifies handler returns correct event type
func TestInvoiceCreatedDocumentHandler_GetEventType(t *testing.T) {
	handler := NewInvoiceCreatedDocumentHandler(nil, nil)

	assert.Equal(t, "invoice.created", handler.GetEventType())
}

// TestDocumentGeneratedHandler_StructureAndCreation verifies handler structure
func TestDocumentGeneratedHandler_StructureAndCreation(t *testing.T) {
	mockLogger := new(MockLogger)
	mockLogger.On("Info", mock.Anything, mock.Anything).Maybe()

	handler := NewDocumentGeneratedHandler(mockLogger, nil)

	// Verify handler is created correctly
	require.NotNil(t, handler)
	assert.NotNil(t, handler.logger)
	assert.Nil(t, handler.inboxStore)

	// Verify it implements EventHandler interface
	var _ sharedDomain.EventHandler = handler
}

// TestDocumentSentHandler_StructureAndCreation verifies handler structure
func TestDocumentSentHandler_StructureAndCreation(t *testing.T) {
	mockLogger := new(MockLogger)

	handler := NewDocumentSentHandler(mockLogger, nil)

	// Verify handler is created correctly
	require.NotNil(t, handler)
	assert.NotNil(t, handler.logger)
	assert.Nil(t, handler.inboxStore)

	// Verify it implements EventHandler interface
	var _ sharedDomain.EventHandler = handler
}

// TestDocumentArchivedHandler_StructureAndCreation verifies handler structure
func TestDocumentArchivedHandler_StructureAndCreation(t *testing.T) {
	mockLogger := new(MockLogger)

	handler := NewDocumentArchivedHandler(mockLogger, nil)

	// Verify handler is created correctly
	require.NotNil(t, handler)
	assert.NotNil(t, handler.logger)
	assert.Nil(t, handler.inboxStore)

	// Verify it implements EventHandler interface
	var _ sharedDomain.EventHandler = handler
}

// TestInvoiceCreatedDocumentHandler_StructureAndCreation verifies handler structure
func TestInvoiceCreatedDocumentHandler_StructureAndCreation(t *testing.T) {
	mockLogger := new(MockLogger)

	handler := NewInvoiceCreatedDocumentHandler(mockLogger, nil)

	// Verify handler is created correctly
	require.NotNil(t, handler)
	assert.NotNil(t, handler.logger)
	assert.Nil(t, handler.inboxStore)

	// Verify it implements EventHandler interface
	var _ sharedDomain.EventHandler = handler
}

// TestRegisterDocumentEventHandlers verifies all handlers are registered
func TestRegisterDocumentEventHandlers(t *testing.T) {
	mockBus := newMockEventBus()
	mockLogger := new(MockLogger)
	mockLogger.On("Info", mock.Anything, mock.Anything).Return()

	// Register handlers
	err := RegisterDocumentEventHandlers(mockBus, mockLogger, nil, nil)

	// Verify registration succeeded
	require.NoError(t, err)

	// Verify all 4 handlers are registered
	assert.Len(t, mockBus.subscriptions, 4, "Should register exactly 4 handlers")

	// Verify each handler type is registered with correct event type
	expectedHandlers := map[string]struct{}{
		documentDomain.EventTypeDocumentGenerated: {},
		documentDomain.EventTypeDocumentSent:      {},
		documentDomain.EventTypeDocumentArchived:  {},
		"invoice.created":                         {},
	}

	for eventType := range expectedHandlers {
		handler, exists := mockBus.subscriptions[eventType]
		assert.True(t, exists, "Handler for event type '%s' should be registered", eventType)
		if exists {
			assert.Equal(t, eventType, handler.GetEventType(), "Handler should return correct event type")
		}
	}

	// Verify logger was called to log registration
	mockLogger.AssertCalled(t, "Info", "Document event handlers registered", mock.Anything)
}

// TestRegisterDocumentEventHandlers_WithNilLogger verifies registration works without logger
func TestRegisterDocumentEventHandlers_WithNilLogger(t *testing.T) {
	mockBus := newMockEventBus()

	// Register handlers without logger
	err := RegisterDocumentEventHandlers(mockBus, nil, nil, nil)

	// Verify registration succeeded
	require.NoError(t, err)

	// Verify all handlers are still registered
	assert.Len(t, mockBus.subscriptions, 4)
}

// TestDocumentGeneratedHandler_EventTypeMatching verifies handler accepts correct event types
func TestDocumentGeneratedHandler_EventTypeMatching(t *testing.T) {
	mockLogger := new(MockLogger)
	mockLogger.On("Info", mock.Anything, mock.Anything).Maybe()

	handler := NewDocumentGeneratedHandler(mockLogger, nil)

	// Create a DocumentGeneratedEvent
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	event := documentDomain.NewDocumentGeneratedEventFromParams(
		sharedDomain.NewID(),
		tenantID,
		userID,
		"INV-2026-001",
		documentDomain.TypeInvoice,
		"/path/to/invoice.pdf",
	)

	// Verify event type matches handler
	assert.Equal(t, handler.GetEventType(), event.GetEventType())
	assert.Equal(t, documentDomain.EventTypeDocumentGenerated, event.GetEventType())
}

// TestDocumentSentHandler_EventTypeMatching verifies handler accepts correct event types
func TestDocumentSentHandler_EventTypeMatching(t *testing.T) {
	mockLogger := new(MockLogger)

	handler := NewDocumentSentHandler(mockLogger, nil)

	// Create a DocumentSentEvent
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	event := documentDomain.NewDocumentSentEventFromParams(
		sharedDomain.NewID(),
		tenantID,
		userID,
		"owner@example.com",
		"INV-2026-002",
	)

	// Verify event type matches handler
	assert.Equal(t, handler.GetEventType(), event.GetEventType())
	assert.Equal(t, documentDomain.EventTypeDocumentSent, event.GetEventType())
}

// TestDocumentArchivedHandler_EventTypeMatching verifies handler accepts correct event types
func TestDocumentArchivedHandler_EventTypeMatching(t *testing.T) {
	mockLogger := new(MockLogger)

	handler := NewDocumentArchivedHandler(mockLogger, nil)

	// Create a DocumentArchivedEvent
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	event := documentDomain.NewDocumentArchivedEventFromParams(
		sharedDomain.NewID(),
		tenantID,
		userID,
		"INV-2026-003",
	)

	// Verify event type matches handler
	assert.Equal(t, handler.GetEventType(), event.GetEventType())
	assert.Equal(t, documentDomain.EventTypeDocumentArchived, event.GetEventType())
}

// TestHandlers_MultipleRegistration verifies handlers can be registered multiple times safely
func TestHandlers_MultipleRegistration(t *testing.T) {
	mockBus := newMockEventBus()
	mockLogger := new(MockLogger)
	mockLogger.On("Info", mock.Anything, mock.Anything).Return()

	// Register handlers first time
	err := RegisterDocumentEventHandlers(mockBus, mockLogger, nil, nil)
	require.NoError(t, err)
	assert.Len(t, mockBus.subscriptions, 4)

	// Register handlers second time (simulating re-registration)
	err = RegisterDocumentEventHandlers(mockBus, mockLogger, nil, nil)
	require.NoError(t, err)

	// Should still have 4 handlers (overwritten, not duplicated)
	assert.Len(t, mockBus.subscriptions, 4)
}

// TestAllHandlers_ImplementEventHandlerInterface verifies all handlers implement EventHandler
func TestAllHandlers_ImplementEventHandlerInterface(t *testing.T) {
	mockLogger := new(MockLogger)

	handlers := []sharedDomain.EventHandler{
		NewDocumentGeneratedHandler(mockLogger, nil),
		NewDocumentSentHandler(mockLogger, nil),
		NewDocumentArchivedHandler(mockLogger, nil),
		NewInvoiceCreatedDocumentHandler(mockLogger, nil),
	}

	for i, handler := range handlers {
		t.Run(handler.GetEventType(), func(t *testing.T) {
			// Verify handler implements interface
			require.NotNil(t, handler, "Handler %d should not be nil", i)

			// Verify GetEventType returns non-empty string
			eventType := handler.GetEventType()
			assert.NotEmpty(t, eventType, "Handler should return non-empty event type")

			// Verify handler conforms to EventHandler interface (compile-time check above is sufficient)
			// We don't call Handle() here because it requires a real inbox store
			var _ sharedDomain.EventHandler = handler
		})
	}
}

// mockDomainEvent is a minimal mock of DomainEvent for testing
type mockDomainEvent struct {
	eventType string
}

func (m *mockDomainEvent) GetEventID() sharedDomain.ID {
	return sharedDomain.NewID()
}

func (m *mockDomainEvent) GetEventType() string {
	return m.eventType
}

func (m *mockDomainEvent) GetAggregateID() sharedDomain.ID {
	return sharedDomain.NewID()
}

func (m *mockDomainEvent) GetAggregateType() string {
	return "Document"
}

func (m *mockDomainEvent) GetOccurredAt() time.Time {
	return time.Now().UTC()
}

func (m *mockDomainEvent) GetUserID() sharedDomain.ID {
	return sharedDomain.NewID()
}

func (m *mockDomainEvent) GetTenantID() sharedDomain.ID {
	return sharedDomain.NewID()
}

func (m *mockDomainEvent) GetPayload() interface{} {
	return map[string]interface{}{
		"test": "data",
	}
}

// TestHandlerEventTypeUniqueness verifies each handler has unique event type
func TestHandlerEventTypeUniqueness(t *testing.T) {
	mockLogger := new(MockLogger)

	handlers := []sharedDomain.EventHandler{
		NewDocumentGeneratedHandler(mockLogger, nil),
		NewDocumentSentHandler(mockLogger, nil),
		NewDocumentArchivedHandler(mockLogger, nil),
		NewInvoiceCreatedDocumentHandler(mockLogger, nil),
	}

	eventTypes := make(map[string]bool)

	for _, handler := range handlers {
		eventType := handler.GetEventType()

		// Verify event type is unique
		assert.False(t, eventTypes[eventType], "Event type '%s' should be unique", eventType)
		eventTypes[eventType] = true
	}

	// Verify we have exactly 4 unique event types
	assert.Len(t, eventTypes, 4)
}

// TestRegisterDocumentEventHandlers_HandlerCount verifies correct number of handlers
func TestRegisterDocumentEventHandlers_HandlerCount(t *testing.T) {
	mockBus := newMockEventBus()
	mockLogger := new(MockLogger)
	mockLogger.On("Info", "Document event handlers registered", mock.MatchedBy(func(fields []sharedDomain.Field) bool {
		// Verify the logger receives handler count
		for _, field := range fields {
			if field.Key == "handlers_count" {
				count, ok := field.Value.(int)
				return ok && count == 4
			}
		}
		return false
	})).Return()

	err := RegisterDocumentEventHandlers(mockBus, mockLogger, nil, nil)
	require.NoError(t, err)

	// Verify logger was called with correct count
	mockLogger.AssertExpectations(t)
}

// TestHandlers_NilLoggerSafety verifies handlers work safely with nil logger
func TestHandlers_NilLoggerSafety(t *testing.T) {
	// Create handlers with nil logger
	handlers := []sharedDomain.EventHandler{
		NewDocumentGeneratedHandler(nil, nil),
		NewDocumentSentHandler(nil, nil),
		NewDocumentArchivedHandler(nil, nil),
		NewInvoiceCreatedDocumentHandler(nil, nil),
	}

	// Verify all handlers can be created with nil logger
	for _, handler := range handlers {
		require.NotNil(t, handler)
		assert.NotEmpty(t, handler.GetEventType())
	}
}

// TestDocumentEventHandlers_EventTypeConstants verifies handlers use correct constants
func TestDocumentEventHandlers_EventTypeConstants(t *testing.T) {
	tests := []struct {
		name            string
		handler         sharedDomain.EventHandler
		expectedConstant string
	}{
		{
			name:            "DocumentGeneratedHandler",
			handler:         NewDocumentGeneratedHandler(nil, nil),
			expectedConstant: documentDomain.EventTypeDocumentGenerated,
		},
		{
			name:            "DocumentSentHandler",
			handler:         NewDocumentSentHandler(nil, nil),
			expectedConstant: documentDomain.EventTypeDocumentSent,
		},
		{
			name:            "DocumentArchivedHandler",
			handler:         NewDocumentArchivedHandler(nil, nil),
			expectedConstant: documentDomain.EventTypeDocumentArchived,
		},
		{
			name:            "InvoiceCreatedDocumentHandler",
			handler:         NewInvoiceCreatedDocumentHandler(nil, nil),
			expectedConstant: "invoice.created",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expectedConstant, tt.handler.GetEventType())
		})
	}
}

// TestRegisterDocumentEventHandlers_Integration verifies complete registration flow
func TestRegisterDocumentEventHandlers_Integration(t *testing.T) {
	mockBus := newMockEventBus()
	mockLogger := new(MockLogger)
	mockLogger.On("Info", mock.Anything, mock.Anything).Return()

	// Register all handlers
	err := RegisterDocumentEventHandlers(mockBus, mockLogger, nil, nil)
	require.NoError(t, err)

	// Create test events
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	testEvents := []sharedDomain.DomainEvent{
		&documentDomain.DocumentGeneratedEvent{
			BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
				documentDomain.EventTypeDocumentGenerated,
				sharedDomain.NewID(),
				"Document",
				userID,
				tenantID,
			),
		},
		&documentDomain.DocumentSentEvent{
			BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
				documentDomain.EventTypeDocumentSent,
				sharedDomain.NewID(),
				"Document",
				userID,
				tenantID,
			),
		},
		&documentDomain.DocumentArchivedEvent{
			BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
				documentDomain.EventTypeDocumentArchived,
				sharedDomain.NewID(),
				"Document",
				userID,
				tenantID,
			),
		},
	}

	// Verify each event has a corresponding registered handler
	for _, event := range testEvents {
		handler, exists := mockBus.subscriptions[event.GetEventType()]
		assert.True(t, exists, "Handler for event type '%s' should be registered", event.GetEventType())
		assert.Equal(t, event.GetEventType(), handler.GetEventType())
	}

	// Verify invoice.created handler is also registered (cross-module integration)
	invoiceHandler, exists := mockBus.subscriptions["invoice.created"]
	assert.True(t, exists, "Handler for invoice.created should be registered")
	assert.Equal(t, "invoice.created", invoiceHandler.GetEventType())
}
