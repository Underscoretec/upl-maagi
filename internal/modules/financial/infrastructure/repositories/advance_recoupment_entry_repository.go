package repositories

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// AdvanceRecoupmentEntryRepository implements
// domain.AdvanceRecoupmentEntryRepository entirely on sqlc/pgx — Phase B
// GORM-exit, following the disbursement pilot template. The fixed-shape read
// (ListByAdvance) and the only write (Create — AdvanceRecoupmentEntry is
// append-only) both run through the generated querier bound to
// database.RunInTenantTx (SET LOCAL ROLE + app.current_tenant_id), so RLS
// enforces tenant isolation the same way TenantContextMiddleware's GORM tx
// used to. The read body lives in advance_recoupment_entry_sqlc_reader.go; the
// write body lives in advance_recoupment_entry_sqlc_writer.go. There is no
// GORM anywhere in this repository.
type AdvanceRecoupmentEntryRepository struct {
	pilotPool *pgxpool.Pool
}

// NewAdvanceRecoupmentEntryRepository creates a new
// AdvanceRecoupmentEntryRepository bound to the sqlc pilot pgx pool. pool must
// be non-nil in production (see cmd/api/bootstrap/modules/financial.go);
// tests may pass a real testcontainer-backed pool (see
// internal/shared/integration_tests/sqlc_pilot and
// internal/modules/financial/integration_tests' sharedPilotPool).
func NewAdvanceRecoupmentEntryRepository(pool *pgxpool.Pool) domain.AdvanceRecoupmentEntryRepository {
	return &AdvanceRecoupmentEntryRepository{pilotPool: pool}
}

// Create persists a new recoupment entry.
func (r *AdvanceRecoupmentEntryRepository) Create(ctx context.Context, entry *domain.AdvanceRecoupmentEntry) error {
	return r.createSQLC(ctx, entry)
}

// ListByAdvance returns all recoupment entries for a given advance ordered by recouped_at ASC.
func (r *AdvanceRecoupmentEntryRepository) ListByAdvance(ctx context.Context, advanceID, tenantID sharedDomain.ID) ([]*domain.AdvanceRecoupmentEntry, error) {
	return r.listByAdvanceSQLC(ctx, advanceID, tenantID)
}
