package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// RenterCreditRepository implements domain.RenterCreditRepository on sqlc/pgx and
// satisfies services.RenterCreditPort (AddCredit) used by the payment-correlation
// service. AddCredit goes through database.InTenantTx, so it enlists in the
// caller's pgx unit-of-work when present (the correlation tx) and is atomic with
// the allocation/invoice writes; otherwise it opens its own tenant-scoped tx.
// BalanceByClient reads via the sqlc body in renter_credit_sqlc_reader.go. The
// former GORM read fallback + GORM write were removed once the pilot pool became
// mandatory (the app fails to start without it).
type RenterCreditRepository struct {
	pilotPool *pgxpool.Pool
}

// NewRenterCreditRepository creates a RenterCreditRepository over the RLS-fenced
// sqlc/pgx pilot pool (always injected; the app does not start without it).
func NewRenterCreditRepository(pilotPool *pgxpool.Pool) domain.RenterCreditRepository {
	return &RenterCreditRepository{pilotPool: pilotPool}
}

// AddCredit records a positive credit movement (e.g. an invoice overpayment),
// enlisting in the caller's pgx tx if one is in context.
func (r *RenterCreditRepository) AddCredit(ctx context.Context, tenantID, clientID sharedDomain.ID, amount sharedDomain.Money, reason string, by sharedDomain.ID) error {
	return database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.AddCreditOnTx(ctx, tx, tenantID, clientID, amount, reason, by)
		})
}

// LockClientCredit takes a transaction-scoped lock on one renter's credit,
// enlisting in the caller's pgx tx (it must run inside the drawdown's
// transaction: the lock is released when that transaction ends). Two drawdowns
// for the same renter (the invoice.created auto-apply and a reconciliation drain)
// then run one after the other, and the second reads the balance the first left;
// without it both read the same balance and spend it twice.
func (r *RenterCreditRepository) LockClientCredit(ctx context.Context, tenantID, clientID sharedDomain.ID) error {
	return database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`,
				"renter_credit:"+tenantID.String()+":"+clientID.String())
			return err
		})
}

// BalanceByClient returns the current credit balance = SUM(entries). Zero
// Money (empty currency) when no entries.
func (r *RenterCreditRepository) BalanceByClient(ctx context.Context, tenantID, clientID sharedDomain.ID) (sharedDomain.Money, error) {
	return r.balanceByClientSQLC(ctx, tenantID, clientID)
}

// ListByClient returns the client's credit movements oldest-first.
func (r *RenterCreditRepository) ListByClient(ctx context.Context, tenantID, clientID sharedDomain.ID) ([]domain.RenterCreditEntry, error) {
	return r.listByClientSQLC(ctx, tenantID, clientID)
}
