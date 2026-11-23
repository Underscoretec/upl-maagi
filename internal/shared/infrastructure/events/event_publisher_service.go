package events

import (
	"context"
	"fmt"

	"maagi/internal/shared/domain"
)

// EventPublisherService provides high-level event publishing functionality
type EventPublisherService struct {
	eventBus domain.EventBus
	logger   domain.Logger
}

// NewEventPublisherService creates a new event publisher service
func NewEventPublisherService(eventBus domain.EventBus, logger domain.Logger) *EventPublisherService {
	return &EventPublisherService{
		eventBus: eventBus,
		logger:   logger,
	}
}

// PublishDomainEvents publishes all domain events from an aggregate root
func (s *EventPublisherService) PublishDomainEvents(ctx context.Context, aggregate domain.AggregateRoot) error {
	events := aggregate.GetEvents()
	if len(events) == 0 {
		return nil // No events to publish
	}

	// Publish each event
	for _, event := range events {
		if err := s.eventBus.Publish(ctx, event); err != nil {
			if s.logger != nil {
				s.logger.Error("Failed to publish domain event",
					domain.Field{Key: "event_type", Value: event.GetEventType()},
					domain.Field{Key: "event_id", Value: event.GetEventID().String()},
					domain.Field{Key: "aggregate_id", Value: event.GetAggregateID().String()},
					domain.Field{Key: "error", Value: err.Error()})
			}
			return fmt.Errorf("failed to publish event %s: %w", event.GetEventType(), err)
		}
	}

	// Clear events after successful publishing
	aggregate.ClearEvents()

	if s.logger != nil {
		s.logger.Info("Domain events published successfully",
			domain.Field{Key: "events_count", Value: len(events)},
			domain.Field{Key: "aggregate_id", Value: aggregate.GetID().String()})
	}

	return nil
}

// PublishEvent publishes a single domain event
func (s *EventPublisherService) PublishEvent(ctx context.Context, event domain.DomainEvent) error {
	if err := s.eventBus.Publish(ctx, event); err != nil {
		if s.logger != nil {
			s.logger.Error("Failed to publish single event",
				domain.Field{Key: "event_type", Value: event.GetEventType()},
				domain.Field{Key: "event_id", Value: event.GetEventID().String()},
				domain.Field{Key: "error", Value: err.Error()})
		}
		return fmt.Errorf("failed to publish event: %w", err)
	}

	if s.logger != nil {
		s.logger.Info("Single event published successfully",
			domain.Field{Key: "event_type", Value: event.GetEventType()},
			domain.Field{Key: "event_id", Value: event.GetEventID().String()})
	}

	return nil
}

// PublishMultipleEvents publishes multiple domain events as a batch
func (s *EventPublisherService) PublishMultipleEvents(ctx context.Context, events []domain.DomainEvent) error {
	if len(events) == 0 {
		return nil
	}

	for i, event := range events {
		if err := s.eventBus.Publish(ctx, event); err != nil {
			if s.logger != nil {
				s.logger.Error("Failed to publish event in batch",
					domain.Field{Key: "event_type", Value: event.GetEventType()},
					domain.Field{Key: "event_id", Value: event.GetEventID().String()},
					domain.Field{Key: "batch_index", Value: i},
					domain.Field{Key: "total_events", Value: len(events)},
					domain.Field{Key: "error", Value: err.Error()})
			}
			return fmt.Errorf("failed to publish event %d in batch: %w", i, err)
		}
	}

	if s.logger != nil {
		s.logger.Info("Batch events published successfully",
			domain.Field{Key: "events_count", Value: len(events)})
	}

	return nil
}

// Close closes the underlying event bus
func (s *EventPublisherService) Close() error {
	return s.eventBus.Close()
}