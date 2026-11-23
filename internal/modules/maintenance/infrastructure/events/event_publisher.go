package events

import (
	"context"
	"fmt"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// MaintenanceEventPublisher publishes maintenance domain events using the
// Transactional Outbox Pattern. It writes to the outbox via
// OutboxStore.SaveEventCtx, which enlists in the caller's per-request pgx
// unit-of-work if one is present (making the event atomic with the write) and
// otherwise opens its own tx — strictly at least as safe as the retired GORM
// path, which always opened a separate transaction.
type MaintenanceEventPublisher struct {
	eventBus    domain.EventBus
	logger      domain.Logger
	outboxStore *outbox.OutboxStore
}

// NewMaintenanceEventPublisher creates a new maintenance event publisher.
func NewMaintenanceEventPublisher(
	eventBus domain.EventBus,
	logger domain.Logger,
	outboxStore *outbox.OutboxStore,
) *MaintenanceEventPublisher {
	return &MaintenanceEventPublisher{
		eventBus:    eventBus,
		logger:      logger,
		outboxStore: outboxStore,
	}
}

// PublishEvent saves a single domain event to the outbox (ctx-scoped).
func (p *MaintenanceEventPublisher) PublishEvent(ctx context.Context, event domain.DomainEvent) error {
	if err := p.outboxStore.SaveEventCtx(ctx, event); err != nil {
		p.logger.Error("Failed to save maintenance event to outbox",
			domain.Field{Key: "event_type", Value: event.GetEventType()},
			domain.Field{Key: "event_id", Value: event.GetEventID()},
			domain.Field{Key: "error", Value: err.Error()},
		)
		return fmt.Errorf("failed to save event to outbox: %w", err)
	}
	return nil
}

// PublishDomainEvents saves all pending domain events from an aggregate root to
// the outbox, then clears them. Required by the domain.EventPublisher interface.
func (p *MaintenanceEventPublisher) PublishDomainEvents(ctx context.Context, aggregate domain.AggregateRoot) error {
	events := aggregate.GetEvents()
	if len(events) == 0 {
		return nil
	}

	for _, event := range events {
		if err := p.outboxStore.SaveEventCtx(ctx, event); err != nil {
			return fmt.Errorf("failed to publish event %s: %w", event.GetEventType(), err)
		}
	}

	aggregate.ClearEvents()
	return nil
}
