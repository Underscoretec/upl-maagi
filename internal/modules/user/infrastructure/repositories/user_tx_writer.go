package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
	"maagi/internal/shared/repositories"
)

// UserTxWriter owns the persist-user-with-events unit of work: save a user
// (create or update) and flush its pending domain events to the outbox in a
// single transaction. Keeping the transaction boundary here in infrastructure
// lets UserService stay free of a persistence driver. The user repository is
// pgx-based and enlists in the tx opened here (InTenantTx sees the tx stashed in
// ctx); the outbox writes via SaveEventCtx, which uses the same ctx tx.
type UserTxWriter struct {
	pool        *pgxpool.Pool
	userRepo    repositories.UserRepository
	outboxStore outbox.Writer
}

// NewUserTxWriter builds the writer over the pilot pool, user repository, and
// outbox store the service uses.
func NewUserTxWriter(pool *pgxpool.Pool, userRepo repositories.UserRepository, outboxStore outbox.Writer) *UserTxWriter {
	return &UserTxWriter{pool: pool, userRepo: userRepo, outboxStore: outboxStore}
}

// CreateUserWithEvents saves a new user and flushes its pending domain events to
// the outbox in one transaction.
func (w *UserTxWriter) CreateUserWithEvents(ctx context.Context, user *userDomain.User) error {
	return runInTenantTx(ctx, w.pool, user.TenantID.String(), func(ctx context.Context, _ pgx.Tx) error {
		if err := w.userRepo.Create(ctx, user); err != nil {
			return fmt.Errorf("failed to save user: %w", err)
		}
		return w.saveEvents(ctx, user)
	})
}

// UpdateUserWithEvents saves an updated user and flushes its pending domain
// events to the outbox in one transaction.
func (w *UserTxWriter) UpdateUserWithEvents(ctx context.Context, user *userDomain.User) error {
	return runInTenantTx(ctx, w.pool, user.TenantID.String(), func(ctx context.Context, _ pgx.Tx) error {
		if err := w.userRepo.Update(ctx, user); err != nil {
			return fmt.Errorf("failed to update user: %w", err)
		}
		return w.saveEvents(ctx, user)
	})
}

// saveEvents flushes the user's pending domain events to the outbox within the tx
// (SaveEventCtx uses the pgx tx stashed in ctx by runInTenantTx).
func (w *UserTxWriter) saveEvents(ctx context.Context, user *userDomain.User) error {
	for _, event := range user.GetEvents() {
		if err := w.outboxStore.SaveEventCtx(ctx, event); err != nil {
			return fmt.Errorf("failed to save user event to outbox: %w", err)
		}
	}
	return nil
}
