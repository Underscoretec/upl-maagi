package events

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

// TestEventHandler implements domain.EventHandler for testing
type TestEventHandler struct {
	eventType    string
	handledEvents []domain.DomainEvent
	shouldError  bool
}

func NewTestEventHandler(eventType string) *TestEventHandler {
	return &TestEventHandler{
		eventType:     eventType,
		handledEvents: make([]domain.DomainEvent, 0),
		shouldError:   false,
	}
}

func (h *TestEventHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	h.handledEvents = append(h.handledEvents, event)
	if h.shouldError {
		return assert.AnError
	}
	return nil
}

func (h *TestEventHandler) GetEventType() string {
	return h.eventType
}

func (h *TestEventHandler) SetShouldError(shouldError bool) {
	h.shouldError = shouldError
}

func (h *TestEventHandler) GetHandledEvents() []domain.DomainEvent {
	return h.handledEvents
}

func (h *TestEventHandler) Reset() {
	h.handledEvents = make([]domain.DomainEvent, 0)
	h.shouldError = false
}

// TestDomainEvent implements domain.DomainEvent for testing
type TestDomainEvent struct {
	eventID       domain.ID
	eventType     string
	aggregateID   domain.ID
	aggregateType string
	occurredAt    time.Time
	userID        domain.ID
	tenantID      domain.ID
	payload       interface{}
}

func NewTestDomainEvent(eventType string) *TestDomainEvent {
	return &TestDomainEvent{
		eventID:       domain.NewID(),
		eventType:     eventType,
		aggregateID:   domain.NewID(),
		aggregateType: "TestAggregate",
		occurredAt:    time.Now(),
		userID:        domain.NewID(),
		tenantID:      domain.NewID(),
		payload:       map[string]interface{}{"test": "data"},
	}
}

func (e *TestDomainEvent) GetEventID() domain.ID       { return e.eventID }
func (e *TestDomainEvent) GetEventType() string        { return e.eventType }
func (e *TestDomainEvent) GetAggregateID() domain.ID   { return e.aggregateID }
func (e *TestDomainEvent) GetAggregateType() string    { return e.aggregateType }
func (e *TestDomainEvent) GetOccurredAt() time.Time    { return e.occurredAt }
func (e *TestDomainEvent) GetUserID() domain.ID        { return e.userID }
func (e *TestDomainEvent) GetTenantID() domain.ID      { return e.tenantID }
func (e *TestDomainEvent) GetPayload() interface{}     { return e.payload }

func TestInMemoryEventBus_Subscribe(t *testing.T) {
	bus := NewInMemoryEventBus(nil)
	defer bus.Close()

	handler := NewTestEventHandler("test.event")
	
	err := bus.Subscribe("test.event", handler)
	require.NoError(t, err)
	
	assert.Equal(t, 1, bus.GetHandlerCount("test.event"))
}

func TestInMemoryEventBus_SubscribeNilHandler(t *testing.T) {
	bus := NewInMemoryEventBus(nil)
	defer bus.Close()

	err := bus.Subscribe("test.event", nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "handler cannot be nil")
}

func TestInMemoryEventBus_Publish(t *testing.T) {
	bus := NewInMemoryEventBus(nil)
	defer bus.Close()

	handler := NewTestEventHandler("test.event")
	err := bus.Subscribe("test.event", handler)
	require.NoError(t, err)

	event := NewTestDomainEvent("test.event")
	ctx := context.Background()
	
	err = bus.Publish(ctx, event)
	require.NoError(t, err)

	// Give some time for async processing
	time.Sleep(10 * time.Millisecond)

	publishedEvents := bus.GetPublishedEvents()
	assert.Len(t, publishedEvents, 1)
	assert.Equal(t, event.GetEventID(), publishedEvents[0].Event.GetEventID())
}

func TestInMemoryEventBus_PublishNilEvent(t *testing.T) {
	bus := NewInMemoryEventBus(nil)
	defer bus.Close()

	ctx := context.Background()
	err := bus.Publish(ctx, nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "event cannot be nil")
}

func TestInMemoryEventBus_PublishToMultipleHandlers(t *testing.T) {
	bus := NewInMemoryEventBus(nil)
	defer bus.Close()

	handler1 := NewTestEventHandler("test.event")
	handler2 := NewTestEventHandler("test.event")
	
	err := bus.Subscribe("test.event", handler1)
	require.NoError(t, err)
	err = bus.Subscribe("test.event", handler2)
	require.NoError(t, err)

	event := NewTestDomainEvent("test.event")
	ctx := context.Background()
	
	err = bus.Publish(ctx, event)
	require.NoError(t, err)

	// Give some time for async processing
	time.Sleep(10 * time.Millisecond)

	publishedEvents := bus.GetPublishedEvents()
	assert.Len(t, publishedEvents, 1)
	assert.Equal(t, 2, bus.GetHandlerCount("test.event"))
}

func TestInMemoryEventBus_GetPublishedEventsOfType(t *testing.T) {
	bus := NewInMemoryEventBus(nil)
	defer bus.Close()

	event1 := NewTestDomainEvent("test.event.1")
	event2 := NewTestDomainEvent("test.event.2")
	event3 := NewTestDomainEvent("test.event.1")
	
	ctx := context.Background()
	
	err := bus.Publish(ctx, event1)
	require.NoError(t, err)
	err = bus.Publish(ctx, event2)
	require.NoError(t, err)
	err = bus.Publish(ctx, event3)
	require.NoError(t, err)

	type1Events := bus.GetPublishedEventsOfType("test.event.1")
	assert.Len(t, type1Events, 2)

	type2Events := bus.GetPublishedEventsOfType("test.event.2")
	assert.Len(t, type2Events, 1)

	nonExistentEvents := bus.GetPublishedEventsOfType("non.existent")
	assert.Len(t, nonExistentEvents, 0)
}

func TestInMemoryEventBus_ClearPublishedEvents(t *testing.T) {
	bus := NewInMemoryEventBus(nil)
	defer bus.Close()

	event := NewTestDomainEvent("test.event")
	ctx := context.Background()
	
	err := bus.Publish(ctx, event)
	require.NoError(t, err)

	publishedEvents := bus.GetPublishedEvents()
	assert.Len(t, publishedEvents, 1)

	bus.ClearPublishedEvents()

	publishedEvents = bus.GetPublishedEvents()
	assert.Len(t, publishedEvents, 0)
}

func TestInMemoryEventBus_Close(t *testing.T) {
	bus := NewInMemoryEventBus(nil)
	
	handler := NewTestEventHandler("test.event")
	err := bus.Subscribe("test.event", handler)
	require.NoError(t, err)

	event := NewTestDomainEvent("test.event")
	ctx := context.Background()
	err = bus.Publish(ctx, event)
	require.NoError(t, err)

	assert.Len(t, bus.GetPublishedEvents(), 1)
	assert.Equal(t, 1, bus.GetHandlerCount("test.event"))

	err = bus.Close()
	require.NoError(t, err)

	// After close, everything should be cleared
	assert.Len(t, bus.GetPublishedEvents(), 0)
	assert.Equal(t, 0, bus.GetHandlerCount("test.event"))
}

func TestInMemoryEventBus_ConcurrentPublish(t *testing.T) {
	bus := NewInMemoryEventBus(nil)
	defer bus.Close()

	handler := NewTestEventHandler("test.event")
	err := bus.Subscribe("test.event", handler)
	require.NoError(t, err)

	// Publish multiple events concurrently
	const numEvents = 10
	ctx := context.Background()

	for i := 0; i < numEvents; i++ {
		go func() {
			event := NewTestDomainEvent("test.event")
			err := bus.Publish(ctx, event)
			require.NoError(t, err)
		}()
	}

	// Wait for all events to be processed
	time.Sleep(50 * time.Millisecond)

	publishedEvents := bus.GetPublishedEvents()
	assert.Len(t, publishedEvents, numEvents)
}

func TestInMemoryEventBus_EventHandlerError(t *testing.T) {
	// Note: This test verifies that handler errors are logged but don't stop the event bus
	// The in-memory implementation continues processing even when handlers fail
	
	bus := NewInMemoryEventBus(nil)
	defer bus.Close()

	handler := NewTestEventHandler("test.event")
	handler.SetShouldError(true) // Make handler return error
	
	err := bus.Subscribe("test.event", handler)
	require.NoError(t, err)

	event := NewTestDomainEvent("test.event")
	ctx := context.Background()
	
	// Publishing should still succeed even if handler fails
	err = bus.Publish(ctx, event)
	require.NoError(t, err)

	publishedEvents := bus.GetPublishedEvents()
	assert.Len(t, publishedEvents, 1)
}