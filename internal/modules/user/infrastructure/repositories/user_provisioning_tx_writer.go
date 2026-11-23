package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
	"maagi/internal/shared/repositories"
)

// activationCodeSaver is the minimal activation-code persistence the provisioning
// writer needs (satisfied by the activation code repository).
type activationCodeSaver interface {
	Save(ctx context.Context, activationCode *userDomain.ActivationCode) error
}

// UserProvisioningTxWriter owns the transactional units of work for user
// provisioning: creating/activating a user together with an activation code and
// flushing domain events to the outbox atomically, plus creating tenant
// memberships. Keeping the transaction boundary here in infrastructure lets
// UserProvisioningService stay free of a persistence driver.
//
// It runs on the RLS-fenced pilot pool via runInTenantTx (GORM-exit Phase 3).
// The user/activation/membership repos are pgx and enlist in the tx opened here
// (InTenantTx sees the tx stashed in ctx); the outbox writes via SaveEventCtx,
// which uses the same ctx tx — so every write in a unit of work is atomic on one
// connection. When a caller already opened a tenant tx (e.g. the TenantCreated
// background handler), runInTenantTx enlists in it rather than nesting.
type UserProvisioningTxWriter struct {
	pool           *pgxpool.Pool
	userRepo       repositories.UserRepository
	activationRepo activationCodeSaver
	membershipRepo userDomain.TenantMembershipRepository
	outboxStore outbox.Writer
}

// NewUserProvisioningTxWriter builds the writer over the pilot pool, repositories,
// and outbox store the service uses.
func NewUserProvisioningTxWriter(
	pool *pgxpool.Pool,
	userRepo repositories.UserRepository,
	activationRepo activationCodeSaver,
	membershipRepo userDomain.TenantMembershipRepository,
	outboxStore outbox.Writer,
) *UserProvisioningTxWriter {
	return &UserProvisioningTxWriter{
		pool:           pool,
		userRepo:       userRepo,
		activationRepo: activationRepo,
		membershipRepo: membershipRepo,
		outboxStore:    outboxStore,
	}
}

// CreateUserWithActivation saves a new user and, when an activation code is
// provided (admin-created tenants), the activation code, then flushes the given
// events to the outbox — all in one transaction.
func (w *UserProvisioningTxWriter) CreateUserWithActivation(ctx context.Context, user *userDomain.User, activationCode *userDomain.ActivationCode, events []domain.DomainEvent) error {
	return runInTenantTx(ctx, w.pool, user.TenantID.String(), func(txCtx context.Context, _ pgx.Tx) error {
		if err := w.userRepo.Create(txCtx, user); err != nil {
			return fmt.Errorf("failed to save user: %w", err)
		}
		if activationCode != nil {
			if err := w.activationRepo.Save(txCtx, activationCode); err != nil {
				return fmt.Errorf("failed to save activation code: %w", err)
			}
		}
		return w.saveEvents(txCtx, events)
	})
}

// ActivateUser updates an activating user and its used activation code, flushing
// the given events to the outbox, inside a tenant-scoped transaction for tenantID
// (the activation endpoint is public, so the tenant is set explicitly).
func (w *UserProvisioningTxWriter) ActivateUser(ctx context.Context, tenantID string, user *userDomain.User, activationCode *userDomain.ActivationCode, events []domain.DomainEvent) error {
	return runInTenantTx(ctx, w.pool, tenantID, func(txCtx context.Context, _ pgx.Tx) error {
		if err := w.userRepo.Update(txCtx, user); err != nil {
			return fmt.Errorf("error saving activated user: %w", err)
		}
		if err := w.activationRepo.Save(txCtx, activationCode); err != nil {
			return fmt.Errorf("error saving used activation code: %w", err)
		}
		return w.saveEvents(txCtx, events)
	})
}

// CreateMembership persists a tenant membership (auto-link path) in a transaction.
func (w *UserProvisioningTxWriter) CreateMembership(ctx context.Context, membership *userDomain.TenantMembership) error {
	return runInTenantTx(ctx, w.pool, membership.TenantID.String(), func(txCtx context.Context, _ pgx.Tx) error {
		if err := w.membershipRepo.Create(txCtx, membership); err != nil {
			return fmt.Errorf("failed to create membership: %w", err)
		}
		return nil
	})
}

// SaveActivationWithEvents saves an activation code and flushes the given events
// to the outbox in one transaction (e.g. resend activation code).
func (w *UserProvisioningTxWriter) SaveActivationWithEvents(ctx context.Context, activationCode *userDomain.ActivationCode, events []domain.DomainEvent) error {
	return runInTenantTx(ctx, w.pool, activationCode.TenantID.String(), func(txCtx context.Context, _ pgx.Tx) error {
		if err := w.activationRepo.Save(txCtx, activationCode); err != nil {
			return fmt.Errorf("failed to save activation code: %w", err)
		}
		return w.saveEvents(txCtx, events)
	})
}

// saveEvents flushes domain events to the outbox within the current tx
// (SaveEventCtx uses the pgx tx stashed in ctx by runInTenantTx).
func (w *UserProvisioningTxWriter) saveEvents(ctx context.Context, events []domain.DomainEvent) error {
	for _, event := range events {
		if err := w.outboxStore.SaveEventCtx(ctx, event); err != nil {
			return fmt.Errorf("failed to save event to outbox: %w", err)
		}
	}
	return nil
}
