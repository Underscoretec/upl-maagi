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

// PaymentTxWriter owns the persist-payment-with-event unit of work: update a rent
// payment and flush a domain event to the outbox in one transaction. Keeping the
// transaction boundary here in infrastructure lets PaymentService stay free of a
// persistence driver. The pgx payment repository resolves the tx from ctx via
// database.InTenantTx (enlist-or-open), and outbox.SaveEventCtx routes to the pgx
// SaveEventOnTx path off the same ctx tx — so both writes commit atomically.
type PaymentTxWriter struct {
	pool        *pgxpool.Pool
	paymentRepo rentalDomain.RentPaymentRepository
	outboxStore *outbox.OutboxStore
}

// NewPaymentTxWriter builds the writer over the pilot pgx pool, payment
// repository, and outbox store the service uses.
func NewPaymentTxWriter(pool *pgxpool.Pool, paymentRepo rentalDomain.RentPaymentRepository, outboxStore *outbox.OutboxStore) *PaymentTxWriter {
	return &PaymentTxWriter{pool: pool, paymentRepo: paymentRepo, outboxStore: outboxStore}
}

// UpdatePaymentWithEvent persists the payment and flushes the event to the outbox
// in one pgx transaction (RunInTenantTx stashes the tx in ctx; both the repo
// Update and the outbox write enlist in it).
func (w *PaymentTxWriter) UpdatePaymentWithEvent(ctx context.Context, payment *rentalDomain.RentPayment, event domain.DomainEvent) error {
	return database.RunInTenantTx(ctx, w.pool, payment.TenantID.String(), database.UserRoleFromContext(ctx),
		func(txCtx context.Context, _ pgx.Tx) error {
			if err := w.paymentRepo.Update(txCtx, payment); err != nil {
				return fmt.Errorf("failed to update payment: %w", err)
			}
			if err := w.outboxStore.SaveEventCtx(txCtx, event); err != nil {
				return fmt.Errorf("failed to save event to outbox: %w", err)
			}
			return nil
		})
}
