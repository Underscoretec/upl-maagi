package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	userDomain "maagi/internal/modules/user/domain"
)

// teamInvitationCreator is the minimal invitation persistence the writer needs
// (satisfied by the team invitation repository).
type teamInvitationCreator interface {
	Create(ctx context.Context, invitation *userDomain.TeamInvitation) error
}

// teamInvitationEventPublisher publishes invitation events to the outbox within
// the current ctx transaction (SaveEventCtx). Satisfied by the user event
// publisher (infrastructure/events).
type teamInvitationEventPublisher interface {
	PublishTeamInvitationCreated(ctx context.Context, event *userDomain.TeamInvitationCreatedEvent) error
	PublishTeamInvitationAccepted(ctx context.Context, event *userDomain.TeamInvitationAcceptedEvent) error
}

// TeamInvitationTxWriter owns the transactional outbox units of work for team
// invitations: persisting an invitation together with its created-event, and
// publishing the accepted-event. Keeping the transaction boundary here in
// infrastructure lets TeamInvitationService stay free of a persistence driver.
// The invitation repo (pgx) enlists in the tx opened here (InTenantTx sees the
// ctx tx); the publisher writes via SaveEventCtx on the same ctx tx.
type TeamInvitationTxWriter struct {
	pool           *pgxpool.Pool
	invitationRepo teamInvitationCreator
	publisher      teamInvitationEventPublisher
}

// NewTeamInvitationTxWriter builds the writer over the pilot pool, invitation
// repository, and event publisher.
func NewTeamInvitationTxWriter(pool *pgxpool.Pool, invitationRepo teamInvitationCreator, publisher teamInvitationEventPublisher) *TeamInvitationTxWriter {
	return &TeamInvitationTxWriter{pool: pool, invitationRepo: invitationRepo, publisher: publisher}
}

// CreateInvitationWithEvent saves the invitation and publishes its created-event
// to the outbox in one transaction.
func (w *TeamInvitationTxWriter) CreateInvitationWithEvent(ctx context.Context, invitation *userDomain.TeamInvitation, event *userDomain.TeamInvitationCreatedEvent) error {
	return runInTenantTx(ctx, w.pool, invitation.TenantID.String(), func(ctx context.Context, _ pgx.Tx) error {
		if err := w.invitationRepo.Create(ctx, invitation); err != nil {
			return fmt.Errorf("failed to save invitation: %w", err)
		}
		if err := w.publisher.PublishTeamInvitationCreated(ctx, event); err != nil {
			return fmt.Errorf("failed to publish invitation event: %w", err)
		}
		return nil
	})
}

// PublishAcceptedEvent publishes an invitation accepted-event to the outbox in a
// transaction scoped to the event's tenant.
func (w *TeamInvitationTxWriter) PublishAcceptedEvent(ctx context.Context, event *userDomain.TeamInvitationAcceptedEvent) error {
	return runInTenantTx(ctx, w.pool, event.TenantID.String(), func(ctx context.Context, _ pgx.Tx) error {
		return w.publisher.PublishTeamInvitationAccepted(ctx, event)
	})
}
