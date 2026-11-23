package adapters

import (
	"context"

	rentalDomain "maagi/internal/modules/rental/domain"
	rentalServices "maagi/internal/modules/rental/application/services"
	rentalEvents "maagi/internal/modules/rental/infrastructure/events"
	"maagi/internal/shared/domain"
)

// RenterInvitationEventAdapter adapts the infrastructure RentalEventPublisher
// to the application-level RenterInvitationEventPublisher interface.
// Events are published fire-and-forget to avoid blocking the invitation flow.
// The publisher writes to the outbox via SaveEventCtx (driver-agnostic): it
// enlists an ambient pgx tx when present, else writes standalone — so the adapter
// no longer opens a transaction of its own.
type RenterInvitationEventAdapter struct {
	publisher *rentalEvents.RentalEventPublisher
	logger    domain.Logger
}

// NewRenterInvitationEventAdapter creates a new event adapter.
func NewRenterInvitationEventAdapter(
	publisher *rentalEvents.RentalEventPublisher,
	logger domain.Logger,
) rentalServices.RenterInvitationEventPublisher {
	return &RenterInvitationEventAdapter{
		publisher: publisher,
		logger:    logger,
	}
}

func (a *RenterInvitationEventAdapter) PublishInvitationSent(ctx context.Context, renter *rentalDomain.RenterProfile, sentBy domain.ID, isResend bool) {
	if err := a.publisher.PublishRenterInvitationSent(ctx, renter, sentBy, isResend); err != nil {
		a.logger.Warn("Failed to publish renter invitation sent event",
			domain.Field{Key: "renter_id", Value: renter.ID.String()},
			domain.Field{Key: "error", Value: err.Error()})
	}
}

func (a *RenterInvitationEventAdapter) PublishInvitationAccepted(ctx context.Context, renter *rentalDomain.RenterProfile, userID domain.ID) {
	if err := a.publisher.PublishRenterInvitationAccepted(ctx, renter, userID); err != nil {
		a.logger.Warn("Failed to publish renter invitation accepted event",
			domain.Field{Key: "renter_id", Value: renter.ID.String()},
			domain.Field{Key: "error", Value: err.Error()})
	}
}

func (a *RenterInvitationEventAdapter) PublishInvitationCancelled(ctx context.Context, renter *rentalDomain.RenterProfile, cancelledBy domain.ID) {
	if err := a.publisher.PublishRenterInvitationCancelled(ctx, renter, cancelledBy); err != nil {
		a.logger.Warn("Failed to publish renter invitation cancelled event",
			domain.Field{Key: "renter_id", Value: renter.ID.String()},
			domain.Field{Key: "error", Value: err.Error()})
	}
}
