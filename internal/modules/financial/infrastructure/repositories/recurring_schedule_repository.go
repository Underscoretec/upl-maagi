package repositories

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// RecurringScheduleRepository implements domain.RecurringInvoiceScheduleRepository
// entirely on sqlc/pgx — Phase B (GORM-exit), following the disbursement pilot
// template. All reads (GetByID, GetScheduleStats, the paginated list reads) and
// writes (Create/Update/Delete/BulkUpdateStatus/BulkPause/BulkResume) run
// through the generated querier bound to database.RunInTenantTx (SET LOCAL
// ROLE + app.current_tenant_id), so RLS enforces tenant isolation the same way
// TenantContextMiddleware's GORM tx used to. The read bodies live in
// recurring_schedule_sqlc_reader.go; the write bodies live in
// recurring_schedule_sqlc_writer.go. There is no GORM anywhere in this
// repository.
//
// recurring_schedule_service.go calls Create/Update/Delete with a plain ctx
// (no enclosing GORM transaction, no outbox event) — a simpler shape than
// RecurringExpenseScheduleService's Create, which wraps its own repository
// call in a GORM tx for outbox atomicity.
type RecurringScheduleRepository struct {
	pilotPool *pgxpool.Pool
}

// NewRecurringScheduleRepository creates a new RecurringScheduleRepository
// bound to the sqlc pilot pgx pool. pool must be non-nil in production (see
// cmd/api/bootstrap/modules/financial.go); tests may pass a real
// testcontainer-backed pool.
func NewRecurringScheduleRepository(pool *pgxpool.Pool) domain.RecurringInvoiceScheduleRepository {
	return &RecurringScheduleRepository{pilotPool: pool}
}

// Create creates a new recurring schedule.
func (r *RecurringScheduleRepository) Create(ctx context.Context, schedule *domain.RecurringInvoiceSchedule) error {
	return r.createSQLC(ctx, schedule)
}

// GetByID retrieves a recurring schedule by ID.
func (r *RecurringScheduleRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.RecurringInvoiceSchedule, error) {
	return r.getByIDSQLC(ctx, id)
}

// Update updates an existing recurring schedule.
func (r *RecurringScheduleRepository) Update(ctx context.Context, schedule *domain.RecurringInvoiceSchedule) error {
	return r.updateSQLC(ctx, schedule)
}

// Delete deletes a recurring schedule by ID.
func (r *RecurringScheduleRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	return r.deleteSQLC(ctx, id)
}

// GetByTenant finds all recurring schedules for a tenant with count.
func (r *RecurringScheduleRepository) GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.RecurringInvoiceSchedule, int64, error) {
	return r.getByTenantSQLC(ctx, tenantID, limit, offset)
}

// GetByClient finds all recurring schedules for a client with count.
func (r *RecurringScheduleRepository) GetByClient(ctx context.Context, clientID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.RecurringInvoiceSchedule, int64, error) {
	return r.getByClientSQLC(ctx, clientID, tenantID, limit, offset)
}

// GetByStatus finds all recurring schedules with a specific status with count.
func (r *RecurringScheduleRepository) GetByStatus(ctx context.Context, status domain.RecurringScheduleStatus, tenantID sharedDomain.ID, limit, offset int) ([]*domain.RecurringInvoiceSchedule, int64, error) {
	return r.getByStatusSQLC(ctx, status, tenantID, limit, offset)
}

// GetByProperty finds all recurring schedules for a property.
func (r *RecurringScheduleRepository) GetByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*domain.RecurringInvoiceSchedule, error) {
	return r.getByPropertySQLC(ctx, propertyID, tenantID)
}

// GetActiveSchedules finds all active recurring schedules for a tenant.
func (r *RecurringScheduleRepository) GetActiveSchedules(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.RecurringInvoiceSchedule, error) {
	return r.getActiveSchedulesSQLC(ctx, tenantID)
}

// GetSchedulesDueForGeneration finds schedules that are due for invoice generation.
func (r *RecurringScheduleRepository) GetSchedulesDueForGeneration(ctx context.Context, tenantID sharedDomain.ID, beforeTime time.Time) ([]*domain.RecurringInvoiceSchedule, error) {
	return r.getSchedulesDueForGenerationSQLC(ctx, tenantID, beforeTime)
}

// GetSchedulesByFrequency finds schedules by frequency for a tenant.
func (r *RecurringScheduleRepository) GetSchedulesByFrequency(ctx context.Context, frequency domain.RecurringScheduleFrequency, tenantID sharedDomain.ID) ([]*domain.RecurringInvoiceSchedule, error) {
	return r.getSchedulesByFrequencySQLC(ctx, frequency, tenantID)
}

// GetScheduleStats returns analytics data for recurring schedules.
func (r *RecurringScheduleRepository) GetScheduleStats(ctx context.Context, tenantID sharedDomain.ID) (*domain.ScheduleStats, error) {
	return r.getScheduleStatsSQLC(ctx, tenantID)
}

// GetUpcomingGenerations finds schedules with upcoming generations within specified days.
func (r *RecurringScheduleRepository) GetUpcomingGenerations(ctx context.Context, tenantID sharedDomain.ID, daysAhead int) ([]*domain.RecurringInvoiceSchedule, error) {
	return r.getUpcomingGenerationsSQLC(ctx, tenantID, daysAhead)
}

// BulkUpdateStatus updates status for multiple schedules. No tenant_id
// predicate — matches the GORM path's RLS-only isolation posture; the caller
// must supply a tenant-scoped ctx for RunInTenantTx.
func (r *RecurringScheduleRepository) BulkUpdateStatus(ctx context.Context, scheduleIDs []sharedDomain.ID, status domain.RecurringScheduleStatus) error {
	return r.bulkUpdateStatusSQLC(ctx, scheduleIDs, status)
}

// BulkPause pauses multiple schedules.
func (r *RecurringScheduleRepository) BulkPause(ctx context.Context, scheduleIDs []sharedDomain.ID) error {
	return r.BulkUpdateStatus(ctx, scheduleIDs, domain.ScheduleStatusPaused)
}

// BulkResume resumes multiple schedules.
func (r *RecurringScheduleRepository) BulkResume(ctx context.Context, scheduleIDs []sharedDomain.ID) error {
	return r.BulkUpdateStatus(ctx, scheduleIDs, domain.ScheduleStatusActive)
}
