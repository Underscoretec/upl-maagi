package events

import (
	"context"
	"fmt"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// UserEventPublisher publishes user domain events using the outbox pattern. It
// writes via outboxStore.SaveEventCtx, which enlists in the pgx transaction
// carried in ctx (opened by the tx-writer), so no persistence driver is held here.
type UserEventPublisher struct {
	eventBus    domain.EventBus
	logger      domain.Logger
	outboxStore outbox.Writer
}

// NewUserEventPublisher creates a new user event publisher.
func NewUserEventPublisher(eventBus domain.EventBus, logger domain.Logger, outboxStore outbox.Writer) *UserEventPublisher {
	return &UserEventPublisher{
		eventBus:    eventBus,
		logger:      logger,
		outboxStore: outboxStore,
	}
}

// PublishTeamInvitationCreated publishes a team invitation created event to the
// outbox (in the ctx transaction). This event triggers email notification via NATS.
func (p *UserEventPublisher) PublishTeamInvitationCreated(ctx context.Context, event *userDomain.TeamInvitationCreatedEvent) error {
	if err := p.outboxStore.SaveEventCtx(ctx, event); err != nil {
		p.logger.Error("Failed to save team invitation created event to outbox",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "invitation_id", Value: event.InvitationID.String()})
		return fmt.Errorf("failed to save team invitation created event to outbox: %w", err)
	}
	return nil
}

// PublishTeamInvitationAccepted publishes a team invitation accepted event to the outbox.
func (p *UserEventPublisher) PublishTeamInvitationAccepted(ctx context.Context, event *userDomain.TeamInvitationAcceptedEvent) error {
	if err := p.outboxStore.SaveEventCtx(ctx, event); err != nil {
		p.logger.Error("Failed to save team invitation accepted event to outbox",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "invitation_id", Value: event.InvitationID.String()})
		return fmt.Errorf("failed to save team invitation accepted event to outbox: %w", err)
	}
	return nil
}

// PublishTeamInvitationRevoked publishes a team invitation revoked event to the outbox.
func (p *UserEventPublisher) PublishTeamInvitationRevoked(ctx context.Context, event *userDomain.TeamInvitationRevokedEvent) error {
	if err := p.outboxStore.SaveEventCtx(ctx, event); err != nil {
		p.logger.Error("Failed to save team invitation revoked event to outbox",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "invitation_id", Value: event.InvitationID.String()})
		return fmt.Errorf("failed to save team invitation revoked event to outbox: %w", err)
	}
	return nil
}
