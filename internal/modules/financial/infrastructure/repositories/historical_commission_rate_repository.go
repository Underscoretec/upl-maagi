package repositories

import (
	"context"
	"time"

	domain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

// HistoricalCommissionRateRepository implements
// domain.HistoricalCommissionRateRepository entirely on sqlc/pgx — Phase B
// GORM-exit, following the disbursement pilot template. The fixed-shape read
// (FindRateAt) and the only write (Create) both run through the generated
// querier bound to database.RunInTenantTx (SET LOCAL ROLE +
// app.current_tenant_id), so RLS enforces tenant isolation the same way
// TenantContextMiddleware's GORM tx used to. The read body lives in
// historical_commission_rate_sqlc_reader.go; the write body lives in
// historical_commission_rate_sqlc_writer.go. There is no GORM anywhere in this
// repository.
type HistoricalCommissionRateRepository struct {
	pilotPool *pgxpool.Pool
}

// NewHistoricalCommissionRateRepository creates a new repository instance
// bound to the sqlc pilot pgx pool. pool must be non-nil in production (see
// cmd/api/bootstrap/modules/import.go); tests may pass a real
// testcontainer-backed pool (see internal/shared/integration_tests/sqlc_pilot).
// The returned value satisfies domain.HistoricalCommissionRateRepository.
func NewHistoricalCommissionRateRepository(pool *pgxpool.Pool) domain.HistoricalCommissionRateRepository {
	return &HistoricalCommissionRateRepository{pilotPool: pool}
}

// FindRateAt returns the commission rate row whose period covers asOf for the
// given owner and tenant. When multiple rows match (overlapping periods), the
// row with the most recent period_start is returned. Returns (nil, nil) when
// no matching row exists.
//
// The query deliberately does NOT filter by property_id so that owner-level
// rates (property_id IS NULL) are returned when no property-specific row exists.
// If callers need property-level granularity they can compare the PropertyID
// field of the returned row.
func (r *HistoricalCommissionRateRepository) FindRateAt(
	ctx context.Context,
	ownerID sharedDomain.ID,
	asOf time.Time,
	tenantID sharedDomain.ID,
) (*domain.HistoricalCommissionRate, error) {
	return r.findRateAtSQLC(ctx, ownerID, asOf, tenantID)
}

// Create persists a new HistoricalCommissionRate row.
// Used by OwnerDisbursementImportProcessor (P6b) during CSV ingestion.
func (r *HistoricalCommissionRateRepository) Create(
	ctx context.Context,
	row *domain.HistoricalCommissionRate,
) error {
	return r.createSQLC(ctx, row)
}
