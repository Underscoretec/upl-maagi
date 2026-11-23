package repositories

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// PaymentDestinationRepository implements domain.PaymentDestinationRepository
// entirely on sqlc/pgx — Phase B GORM-exit, following the disbursement pilot
// template. Fixed-shape reads (FindByID, FindActiveByPayee,
// FindPrimaryForPayee) and all writes (Create, Update, SoftDelete) run through
// the generated querier bound to database.RunInTenantTx (SET LOCAL ROLE +
// app.current_tenant_id), so RLS enforces tenant isolation the same way
// TenantContextMiddleware's GORM tx used to. The read bodies live in
// payment_destination_sqlc_reader.go; the write bodies live in
// payment_destination_sqlc_writer.go. There is no GORM anywhere in this
// repository.
type PaymentDestinationRepository struct {
	pilotPool *pgxpool.Pool
}

// NewPaymentDestinationRepository creates a new PaymentDestinationRepository
// bound to the sqlc pilot pgx pool. pool must be non-nil in production (see
// cmd/api/bootstrap/modules/financial.go); tests may pass a real
// testcontainer-backed pool (see internal/shared/integration_tests/sqlc_pilot
// and internal/modules/financial/integration_tests' sharedPilotPool).
func NewPaymentDestinationRepository(pool *pgxpool.Pool) domain.PaymentDestinationRepository {
	return &PaymentDestinationRepository{pilotPool: pool}
}

// Create persists a new PaymentDestination.
// The aggregate's TenantID must be set by the caller (from JWT context) before
// calling Create.
func (r *PaymentDestinationRepository) Create(ctx context.Context, d *domain.PaymentDestination) error {
	return r.createSQLC(ctx, d)
}

// FindByID retrieves a PaymentDestination scoped to the given tenantID.
// Returns ErrPaymentDestinationNotFound when the row does not exist or belongs
// to a different tenant (belt-and-braces on top of RLS).
func (r *PaymentDestinationRepository) FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.PaymentDestination, error) {
	return r.getByIDSQLC(ctx, id, tenantID)
}

// Update persists state changes to an existing PaymentDestination, scoped by
// id AND tenant_id. Returns ErrPaymentDestinationNotFound when no row is
// matched (not found or RLS-filtered).
func (r *PaymentDestinationRepository) Update(ctx context.Context, d *domain.PaymentDestination) error {
	return r.updateSQLC(ctx, d)
}

// FindActiveByPayee returns all active (active = true) destinations for the
// specified payee within the tenant, ordered by created_at ASC.
func (r *PaymentDestinationRepository) FindActiveByPayee(
	ctx context.Context,
	payeeType domain.PayeeType,
	payeeID, tenantID sharedDomain.ID,
) ([]*domain.PaymentDestination, error) {
	return r.findActiveByPayeeSQLC(ctx, payeeType, payeeID, tenantID)
}

// FindPrimaryForPayee returns the single active primary destination for the
// specified payee. Returns ErrPaymentDestinationNoPrimary when none exists.
func (r *PaymentDestinationRepository) FindPrimaryForPayee(
	ctx context.Context,
	payeeType domain.PayeeType,
	payeeID, tenantID sharedDomain.ID,
) (*domain.PaymentDestination, error) {
	return r.findPrimaryForPayeeSQLC(ctx, payeeType, payeeID, tenantID)
}

// SoftDelete deactivates the PaymentDestination identified by id within the
// given tenant. It loads the aggregate, calls SoftDelete on it (which sets
// active=false and records deleted_by/deleted_at audit fields), then persists
// the result. Returns ErrPaymentDestinationNotFound when the row cannot be
// located.
func (r *PaymentDestinationRepository) SoftDelete(
	ctx context.Context,
	id, tenantID sharedDomain.ID,
	by sharedDomain.ID,
) error {
	return r.softDeleteSQLC(ctx, id, tenantID, by)
}
