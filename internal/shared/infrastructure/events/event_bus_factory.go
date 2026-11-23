package events

import (
	"fmt"

	"maagi/internal/shared/domain"
)

// EventBusType represents the type of event bus implementation
type EventBusType string

const (
	// EventBusTypeNATS represents NATS JetStream event bus
	EventBusTypeNATS EventBusType = "nats"
	// EventBusTypeInMemory represents in-memory event bus for testing
	EventBusTypeInMemory EventBusType = "memory"
)

// EventBusConfig holds configuration for event bus
type EventBusConfig struct {
	Type EventBusType `json:"type" yaml:"type" mapstructure:"type"`
	NATS NATSConfig   `json:"nats" yaml:"nats" mapstructure:"nats"`
}

// DefaultEventBusConfig returns default configuration
func DefaultEventBusConfig() EventBusConfig {
	return EventBusConfig{
		Type: EventBusTypeNATS,
		NATS: DefaultNATSConfig(),
	}
}

// EventBusFactory creates event bus instances
type EventBusFactory struct {
	logger domain.Logger
}

// NewEventBusFactory creates a new event bus factory
func NewEventBusFactory(logger domain.Logger) *EventBusFactory {
	return &EventBusFactory{
		logger: logger,
	}
}

// CreateEventBus creates an event bus based on configuration
func (f *EventBusFactory) CreateEventBus(config EventBusConfig) (domain.EventBus, error) {
	switch config.Type {
	case EventBusTypeNATS:
		return NewNATSEventBus(config.NATS, f.logger)
	case EventBusTypeInMemory:
		return NewInMemoryEventBus(f.logger), nil
	default:
		return nil, fmt.Errorf("unsupported event bus type: %s", config.Type)
	}
}

// MustCreateEventBus creates an event bus or panics on error
func (f *EventBusFactory) MustCreateEventBus(config EventBusConfig) domain.EventBus {
	eventBus, err := f.CreateEventBus(config)
	if err != nil {
		panic(fmt.Sprintf("failed to create event bus: %v", err))
	}
	return eventBus
}