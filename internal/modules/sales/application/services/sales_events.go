package services

import (
	"context"
	"fmt"

	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// eventSource is a sales aggregate (listing, offer, viewing) carrying its domain events.
type eventSource interface {
	GetTenantID() sharedDomain.ID
	GetEvents() []sharedDomain.DomainEvent
	ClearEvents()
}

// salesEvents writes an aggregate's domain events (sales.listing.*, sales.offer.*,
// sales.viewing.*) to the outbox in the same transaction as its save. Without an
// outbox (tests, or not wired) the save runs alone and no event is published.
type salesEvents struct {
	tx     persistence.TxManager
	outbox outbox.Writer
}

func (p salesEvents) save(ctx context.Context, agg eventSource, write func(context.Context) error) error {
	run := func(ctx context.Context) error {
		if err := write(ctx); err != nil {
			return err
		}
		if p.outbox == nil {
			return nil
		}
		for _, ev := range agg.GetEvents() {
			if err := p.outbox.SaveEventCtx(ctx, ev); err != nil {
				return fmt.Errorf("failed to save sales event %s: %w", ev.GetEventType(), err)
			}
		}
		agg.ClearEvents()
		return nil
	}
	if p.tx != nil {
		return p.tx.WithinTenantTx(ctx, agg.GetTenantID().String(), run) // joins an open transaction
	}
	return run(ctx)
}
