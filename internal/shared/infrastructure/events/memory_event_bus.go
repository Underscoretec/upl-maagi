package events

import (
	"context"
	"fmt"
	"sync"
	"time"

	"maagi/internal/shared/domain"
)

// InMemoryEventBus is an in-memory implementation of EventBus for testing
type InMemoryEventBus struct {
	handlers      map[string][]domain.EventHandler
	publishedEvents []PublishedEvent
	mu            sync.RWMutex
	logger        domain.Logger
}

// PublishedEvent represents an event that was published
type PublishedEvent struct {
	Event       domain.DomainEvent
	PublishedAt time.Time
}

// NewInMemoryEventBus creates a new in-memory event bus
func NewInMemoryEventBus(logger domain.Logger) *InMemoryEventBus {
	return &InMemoryEventBus{
		handlers:        make(map[string][]domain.EventHandler),
		publishedEvents: make([]PublishedEvent, 0),
		logger:          logger,
	}
}

// Publish publishes a domain event to all registered handlers
func (bus *InMemoryEventBus) Publish(ctx context.Context, event domain.DomainEvent) error {
	if event == nil {
		return fmt.Errorf("event cannot be nil")
	}

	bus.mu.Lock()
	// Store the published event for testing purposes
	bus.publishedEvents = append(bus.publishedEvents, PublishedEvent{
		Event:       event,
		PublishedAt: time.Now(),
	})
	
	// Get handlers for this event type
	handlers := make([]domain.EventHandler, len(bus.handlers[event.GetEventType()]))
	copy(handlers, bus.handlers[event.GetEventType()])
	bus.mu.Unlock()

	// Process handlers asynchronously to simulate real event bus behavior
	// Use background context to avoid cancellation when the original request context is cancelled
	for _, handler := range handlers {
		go func(h domain.EventHandler) {
			backgroundCtx := context.Background()
			if err := h.Handle(backgroundCtx, event); err != nil {
				if bus.logger != nil {
					bus.logger.Error("Event handler failed",
						domain.Field{Key: "event_type", Value: event.GetEventType()},
						domain.Field{Key: "event_id", Value: event.GetEventID().String()},
						domain.Field{Key: "handler_type", Value: h.GetEventType()},
						domain.Field{Key: "error", Value: err.Error()})
				}
			}
		}(handler)
	}

	if bus.logger != nil {
		bus.logger.Info("Event published (in-memory)",
			domain.Field{Key: "event_type", Value: event.GetEventType()},
			domain.Field{Key: "event_id", Value: event.GetEventID().String()},
			domain.Field{Key: "handlers_count", Value: len(handlers)})
	}

	return nil
}

// Subscribe subscribes to events of a specific type with a handler
func (bus *InMemoryEventBus) Subscribe(eventType string, handler domain.EventHandler) error {
	if handler == nil {
		return fmt.Errorf("handler cannot be nil")
	}

	bus.mu.Lock()
	defer bus.mu.Unlock()

	bus.handlers[eventType] = append(bus.handlers[eventType], handler)

	if bus.logger != nil {
		bus.logger.Info("Event handler subscribed (in-memory)",
			domain.Field{Key: "event_type", Value: eventType},
			domain.Field{Key: "handler_count", Value: len(bus.handlers[eventType])})
	}

	return nil
}

// Close closes the event bus (no-op for in-memory implementation)
func (bus *InMemoryEventBus) Close() error {
	bus.mu.Lock()
	defer bus.mu.Unlock()
	
	// Clear all handlers and published events
	bus.handlers = make(map[string][]domain.EventHandler)
	bus.publishedEvents = make([]PublishedEvent, 0)
	
	if bus.logger != nil {
		bus.logger.Info("In-memory EventBus closed")
	}
	
	return nil
}

// Testing helper methods

// GetPublishedEvents returns all published events (for testing)
func (bus *InMemoryEventBus) GetPublishedEvents() []PublishedEvent {
	bus.mu.RLock()
	defer bus.mu.RUnlock()
	
	events := make([]PublishedEvent, len(bus.publishedEvents))
	copy(events, bus.publishedEvents)
	return events
}

// GetPublishedEventsOfType returns published events of a specific type (for testing)
func (bus *InMemoryEventBus) GetPublishedEventsOfType(eventType string) []PublishedEvent {
	bus.mu.RLock()
	defer bus.mu.RUnlock()
	
	var events []PublishedEvent
	for _, publishedEvent := range bus.publishedEvents {
		if publishedEvent.Event.GetEventType() == eventType {
			events = append(events, publishedEvent)
		}
	}
	return events
}

// ClearPublishedEvents clears all published events (for testing)
func (bus *InMemoryEventBus) ClearPublishedEvents() {
	bus.mu.Lock()
	defer bus.mu.Unlock()
	bus.publishedEvents = make([]PublishedEvent, 0)
}

// GetHandlerCount returns the number of handlers for an event type (for testing)
func (bus *InMemoryEventBus) GetHandlerCount(eventType string) int {
	bus.mu.RLock()
	defer bus.mu.RUnlock()
	return len(bus.handlers[eventType])
}