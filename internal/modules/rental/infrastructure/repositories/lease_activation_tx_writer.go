package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// LeaseActivationTxWriter owns the lease-activation unit of work: update the
// lease and flush the LeaseActivatedEvent to the outbox in ONE pgx transaction
// (RunInTenantTx stashes the tx in ctx; the pgx lease repo enlists via
// database.InTenantTx and outbox.SaveEventCtx routes to SaveEventOnTx off the
// same ctx tx). Keeping the transaction boundary here in infrastructure lets
// LeaseService stay free of a persistence driver.
//
// withinTx (the "mark unit occupied" side effect) runs inside the same ctx, but
// the property UnitRepository is still GORM (it resolves its own handle, not the
// ctx pgx tx), so that write commits on its own connection — best-effort, matching
// the other standalone unit saves in LeaseService. The lease-state + event pair
// that the workflow consumer depends on remains strictly atomic.
type LeaseActivationTxWriter struct {
	pool        *pgxpool.Pool
	leaseRepo   rentalDomain.LeaseRepository
	outboxStore *outbox.OutboxStore
}

// NewLeaseActivationTxWriter builds the writer over the pilot pgx pool, lease
// repository, and outbox store the service uses.
func NewLeaseActivationTxWriter(pool *pgxpool.Pool, leaseRepo rentalDomain.LeaseRepository, outboxStore *outbox.OutboxStore) *LeaseActivationTxWriter {
	return &LeaseActivationTxWriter{pool: pool, leaseRepo: leaseRepo, outboxStore: outboxStore}
}

// ActivateLeaseWithEvent updates the lease, runs withinTx (given a tx-scoped
// context), and flushes the event to the outbox. The lease Update and the outbox
// event are atomic; withinTx may be nil.
func (w *LeaseActivationTxWriter) ActivateLeaseWithEvent(ctx context.Context, lease *rentalDomain.Lease, event domain.DomainEvent, withinTx func(ctx context.Context) error) error {
	return database.RunInTenantTx(ctx, w.pool, lease.TenantID.String(), database.UserRoleFromContext(ctx),
		func(txCtx context.Context, _ pgx.Tx) error {
			if err := w.leaseRepo.Update(txCtx, lease); err != nil {
				return fmt.Errorf("failed to update lease: %w", err)
			}
			if withinTx != nil {
				if err := withinTx(txCtx); err != nil {
					return err
				}
			}
			if err := w.outboxStore.SaveEventCtx(txCtx, event); err != nil {
				return fmt.Errorf("failed to save lease activated event to outbox: %w", err)
			}
			return nil
		})
}
