package events

import (
	"context"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/inbox"
	authEvents "maagi/internal/modules/auth/infrastructure/events"
	ownerInterfaces "maagi/internal/modules/owner/application/interfaces"
	propertyEvents "maagi/internal/modules/property/infrastructure/events"
)

// EventSystem manages the complete event-driven system
type EventSystem struct {
	eventBus        domain.EventBus
	publisherService *EventPublisherService
	logger          domain.Logger
	config          EventBusConfig
}

// NewEventSystem creates a new event system
func NewEventSystem(config EventBusConfig, logger domain.Logger) (*EventSystem, error) {
	factory := NewEventBusFactory(logger)
	
	eventBus, err := factory.CreateEventBus(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create event bus: %w", err)
	}

	publisherService := NewEventPublisherService(eventBus, logger)

	system := &EventSystem{
		eventBus:         eventBus,
		publisherService: publisherService,
		logger:          logger,
		config:          config,
	}

	return system, nil
}

// Initialize sets up the event system with all handlers
func (sys *EventSystem) Initialize(propertyOwnerRepo ownerInterfaces.PropertyOwnerRepository, inboxStore inbox.Store) error {
	// Register property event handlers
	if err := propertyEvents.RegisterPropertyEventHandlers(sys.eventBus, sys.logger, propertyOwnerRepo, inboxStore); err != nil {
		return fmt.Errorf("failed to register property event handlers: %w", err)
	}

	// Register authentication event handlers
	if err := authEvents.RegisterAuthEventHandlers(sys.eventBus, sys.logger); err != nil {
		return fmt.Errorf("failed to register auth event handlers: %w", err)
	}

	if sys.logger != nil {
		sys.logger.Info("Event system initialized successfully",
			domain.Field{Key: "event_bus_type", Value: string(sys.config.Type)})
	}

	return nil
}

// GetEventBus returns the event bus instance
func (sys *EventSystem) GetEventBus() domain.EventBus {
	return sys.eventBus
}

// GetNATSConnection returns the NATS connection if using NATS event bus
func (sys *EventSystem) GetNATSConnection() (*nats.Conn, error) {
	if natsEventBus, ok := sys.eventBus.(*NATSEventBus); ok {
		return natsEventBus.GetConnection(), nil
	}
	return nil, fmt.Errorf("event bus is not using NATS")
}

// GetPublisherService returns the event publisher service
func (sys *EventSystem) GetPublisherService() *EventPublisherService {
	return sys.publisherService
}

// PublishEvent publishes a single event
func (sys *EventSystem) PublishEvent(ctx context.Context, event domain.DomainEvent) error {
	return sys.publisherService.PublishEvent(ctx, event)
}

// PublishDomainEvents publishes all events from an aggregate root
func (sys *EventSystem) PublishDomainEvents(ctx context.Context, aggregate domain.AggregateRoot) error {
	return sys.publisherService.PublishDomainEvents(ctx, aggregate)
}

// Close closes the event system and all its resources
func (sys *EventSystem) Close() error {
	if sys.publisherService != nil {
		if err := sys.publisherService.Close(); err != nil {
			if sys.logger != nil {
				sys.logger.Error("Failed to close publisher service",
					domain.Field{Key: "error", Value: err.Error()})
			}
			return err
		}
	}

	if sys.logger != nil {
		sys.logger.Info("Event system closed successfully")
	}

	return nil
}

// HealthCheck performs a health check on the event system
func (sys *EventSystem) HealthCheck(ctx context.Context) error {
	// For NATS, we could check connection status
	// For in-memory, always healthy
	if sys.config.Type == EventBusTypeNATS {
		// Check if we can publish a test event
		testEvent := &DomainEventImpl{
			EventID:       domain.NewID(),
			EventType:     "system.health_check",
			AggregateID:   domain.NewID(),
			AggregateType: "System",
			UserID:        domain.ID{},
			TenantID:      domain.ID{},
			Payload:       map[string]interface{}{"status": "healthy"},
		}
		testEvent.OccurredAt = time.Now()
		
		if err := sys.eventBus.Publish(ctx, testEvent); err != nil {
			return fmt.Errorf("event bus health check failed: %w", err)
		}
	}

	return nil
}

// GetConfig returns the current configuration
func (sys *EventSystem) GetConfig() EventBusConfig {
	return sys.config
}

// EventSystemBuilder helps build event system with configuration
type EventSystemBuilder struct {
	config EventBusConfig
	logger domain.Logger
}

// NewEventSystemBuilder creates a new event system builder
func NewEventSystemBuilder() *EventSystemBuilder {
	return &EventSystemBuilder{
		config: DefaultEventBusConfig(),
	}
}

// WithLogger sets the logger for the event system
func (b *EventSystemBuilder) WithLogger(logger domain.Logger) *EventSystemBuilder {
	b.logger = logger
	return b
}

// WithEventBusType sets the event bus type
func (b *EventSystemBuilder) WithEventBusType(busType EventBusType) *EventSystemBuilder {
	b.config.Type = busType
	return b
}

// WithNATSConfig sets NATS-specific configuration
func (b *EventSystemBuilder) WithNATSConfig(natsConfig NATSConfig) *EventSystemBuilder {
	b.config.NATS = natsConfig
	return b
}

// WithNATSURL sets the NATS URL
func (b *EventSystemBuilder) WithNATSURL(url string) *EventSystemBuilder {
	b.config.NATS.URL = url
	return b
}

// Build creates the event system
func (b *EventSystemBuilder) Build() (*EventSystem, error) {
	return NewEventSystem(b.config, b.logger)
}

// MustBuild creates the event system or panics
func (b *EventSystemBuilder) MustBuild() *EventSystem {
	system, err := b.Build()
	if err != nil {
		panic(fmt.Sprintf("failed to build event system: %v", err))
	}
	return system
}