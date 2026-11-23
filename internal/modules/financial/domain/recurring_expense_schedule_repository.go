package domain

import (
	"context"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// RecurringExpenseScheduleFilter holds optional filter criteria for listing schedules.
type RecurringExpenseScheduleFilter struct {
	Status     *RecurringExpenseScheduleStatus
	Frequency  *ExpenseFrequency
	PropertyID *sharedDomain.ID
	VendorID   *sharedDomain.ID
	Search     string // matches against name
}

// RecurringExpenseScheduleRepository defines the persistence contract for
// RecurringExpenseSchedule aggregates.
type RecurringExpenseScheduleRepository interface {
	// Create persists a new schedule.
	Create(ctx context.Context, schedule *RecurringExpenseSchedule) error

	// Update persists changes to an existing schedule.
	Update(ctx context.Context, schedule *RecurringExpenseSchedule) error

	// Delete removes a schedule (only permitted for cancelled schedules — enforced at
	// the service layer, not here).
	Delete(ctx context.Context, id, tenantID sharedDomain.ID) error

	// GetByID retrieves a single schedule scoped to tenantID.
	GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*RecurringExpenseSchedule, error)

	// List returns a paginated slice of schedules for a tenant with optional filtering.
	// page is 1-based; limit is the max records to return.
	List(
		ctx context.Context,
		tenantID sharedDomain.ID,
		filter RecurringExpenseScheduleFilter,
		page, limit int,
	) ([]*RecurringExpenseSchedule, int64, error)

	// GetDueForGeneration fetches active schedules whose NextGenerationDate <= now across
	// ALL tenants. This is intentionally cross-tenant and MUST be called only from the
	// financial scheduler running in SystemContext (no RLS tenant header set).
	// limit caps the batch size per scheduler tick.
	GetDueForGeneration(ctx context.Context, now time.Time, limit int) ([]*RecurringExpenseSchedule, error)
}
