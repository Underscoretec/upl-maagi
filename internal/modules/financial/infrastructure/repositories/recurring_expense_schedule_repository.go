package repositories

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// RecurringExpenseScheduleRepository implements domain.RecurringExpenseScheduleRepository
// entirely on sqlc/pgx — Phase B (GORM-exit), following the disbursement pilot
// template. All reads (GetByID, List) and writes (Create/Update/Delete) run
// through the generated querier bound to database.RunInTenantTx (SET LOCAL
// ROLE + app.current_tenant_id), so RLS enforces tenant isolation the same way
// TenantContextMiddleware's GORM tx used to. The read bodies live in
// recurring_expense_schedule_sqlc_reader.go; the write bodies live in
// recurring_expense_schedule_sqlc_writer.go. There is no GORM anywhere in this
// repository.
//
// Create is called from RecurringExpenseScheduleService.Create inside a GORM
// database.RunInTransaction (for atomicity with the outbox event write) — that
// GORM tx and this repository's own pgx RunInTenantTx are now two SEPARATE
// transactions on two separate pools for that one call path, matching the
// documented coexistence trade-off in pgx_unit_of_work.go / disbursement_sqlc_writer.go
// until the outbox write path itself moves to pgx (outbox.SaveEventOnTx already
// exists for that; wiring it into RecurringExpenseScheduleService is a follow-up,
// out of this leaf-repository migration's scope).
//
// Tenant scoping: all public-facing methods scope queries to tenantID.
// GetDueForGeneration is intentionally cross-tenant — it MUST be invoked only from the
// FinancialScheduler via database.RunInSystemTx, which omits the app.current_tenant_id
// setting. It is routed through the financial.list_due_recurring_expense_schedules
// SECURITY DEFINER function (migration 20260907185609) rather than querying the
// table directly, so RLS is bypassed at the function-call boundary regardless of
// whether the execution role itself has BYPASSRLS — this is what makes the sweep
// work under prod's NOBYPASSRLS app_user, not just dev's superuser connection.
type RecurringExpenseScheduleRepository struct {
	pilotPool *pgxpool.Pool
}

// NewRecurringExpenseScheduleRepository creates a new repository instance bound
// to the sqlc pilot pgx pool. pool must be non-nil in production (see
// cmd/api/bootstrap/modules/financial.go); tests may pass a real
// testcontainer-backed pool.
func NewRecurringExpenseScheduleRepository(pool *pgxpool.Pool) domain.RecurringExpenseScheduleRepository {
	return &RecurringExpenseScheduleRepository{pilotPool: pool}
}

// Create persists a new RecurringExpenseSchedule.
func (r *RecurringExpenseScheduleRepository) Create(ctx context.Context, schedule *domain.RecurringExpenseSchedule) error {
	return r.createSQLC(ctx, schedule)
}

// Update saves changes to an existing RecurringExpenseSchedule, scoped by id AND tenant_id.
func (r *RecurringExpenseScheduleRepository) Update(ctx context.Context, schedule *domain.RecurringExpenseSchedule) error {
	return r.updateSQLC(ctx, schedule)
}

// Delete removes a schedule by ID scoped to tenantID.
func (r *RecurringExpenseScheduleRepository) Delete(ctx context.Context, id, tenantID sharedDomain.ID) error {
	return r.deleteSQLC(ctx, id, tenantID)
}

// GetByID retrieves a single schedule scoped to tenantID.
func (r *RecurringExpenseScheduleRepository) GetByID(
	ctx context.Context,
	id, tenantID sharedDomain.ID,
) (*domain.RecurringExpenseSchedule, error) {
	return r.getByIDSQLC(ctx, id, tenantID)
}

// List returns a paginated slice of schedules for a tenant with optional filtering.
func (r *RecurringExpenseScheduleRepository) List(
	ctx context.Context,
	tenantID sharedDomain.ID,
	filter domain.RecurringExpenseScheduleFilter,
	page, limit int,
) ([]*domain.RecurringExpenseSchedule, int64, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	return r.listSQLC(ctx, tenantID, filter, page, limit)
}

// GetDueForGeneration fetches active schedules across ALL tenants whose
// NextGenerationDate <= now. This is a cross-tenant query that MUST be
// called from within database.RunInSystemTx so PostgreSQL RLS is bypassed.
// limit caps the batch size to avoid overwhelming a single scheduler tick.
func (r *RecurringExpenseScheduleRepository) GetDueForGeneration(
	ctx context.Context,
	now time.Time,
	limit int,
) ([]*domain.RecurringExpenseSchedule, error) {
	return r.getDueForGenerationSQLC(ctx, now, limit)
}
