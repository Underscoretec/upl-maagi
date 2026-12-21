package domain

import (
	"context"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// ExpenseFilter provides query filtering parameters for listing expenses.
// All fields are optional; nil means "no filter on this field".
type ExpenseFilter struct {
	Category     *ExpenseCategory
	BearerType   *ExpenseBearerType
	BearerID     *sharedDomain.ID
	PropertyID   *sharedDomain.ID
	VendorID     *sharedDomain.ID
	Status       *ExpenseStatus
	SourceType   *ExpenseSourceType
	SourceID     *sharedDomain.ID // filters by exact source_id (used for idempotency checks)
	IncurredFrom *time.Time
	IncurredTo   *time.Time
	PaidFrom     *time.Time // paid_date >= (the Payment Center History period)
	PaidTo       *time.Time // paid_date <=
	MinAmount    *float64
	MaxAmount    *float64
	Currency     string // currency for amount filter conversion (default: tenant currency)
	Search       string // free-text search on description/reference/vendor name
}

// ExpenseRepository defines the data-access contract for the Expense aggregate.
// Every method takes an explicit tenantID — do not rely on RLS-from-context alone.
type ExpenseRepository interface {
	// Create persists a new expense and, atomically with the row insert, saves
	// events to the transactional outbox (Phase B: the pgx implementation runs
	// both on ONE database.RunInTenantTx). Pass expense.GetEvents(), or nil if
	// the caller has none to save.
	Create(ctx context.Context, expense *Expense, events []sharedDomain.DomainEvent) error

	// Update saves changes to an existing expense and, atomically with the row
	// update, saves events to the transactional outbox (same one-transaction
	// guarantee as Create). Events are only persisted when the update actually
	// matched a row. Pass expense.GetEvents(), or nil if the caller has none to
	// save.
	Update(ctx context.Context, expense *Expense, events []sharedDomain.DomainEvent) error

	// Delete removes an expense by ID. Should only be called when CanBeDeleted() is true.
	Delete(ctx context.Context, id, tenantID sharedDomain.ID) error

	// GetByID retrieves a single expense by primary key within the given tenant.
	GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*Expense, error)

	// List returns a filtered, paginated page of expenses together with the total
	// count matching the filter (for pagination UI).
	List(ctx context.Context, tenantID sharedDomain.ID, filter ExpenseFilter, page, limit int) ([]*Expense, int64, error)

	// GetByPropertyID returns all expenses associated with a property, paginated.
	GetByPropertyID(ctx context.Context, propertyID, tenantID sharedDomain.ID, page, limit int) ([]*Expense, int64, error)

	// GetByVendorID returns all expenses associated with a vendor, paginated.
	GetByVendorID(ctx context.Context, vendorID, tenantID sharedDomain.ID, page, limit int) ([]*Expense, int64, error)

	// GetByStatementPeriod returns all expenses for a bearer within a date range.
	// Used by the owner-statement service to collect expenses for a period.
	GetByStatementPeriod(
		ctx context.Context,
		bearerID, tenantID sharedDomain.ID,
		bearerType ExpenseBearerType,
		periodStart, periodEnd time.Time,
	) ([]*Expense, error)

	// CountByStatus returns the count of expenses grouped by status for the given tenant.
	CountByStatus(ctx context.Context, tenantID sharedDomain.ID) (map[ExpenseStatus]int64, error)

	// --- Phase 11: aggregation methods for reporting ---

	// TotalByCategory returns the sum of total_amount (minor units) grouped by category
	// for expenses whose incurred_date falls within [from, to].
	TotalByCategory(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (map[ExpenseCategory]int64, error)

	// TotalByStatus returns the sum of total_amount (minor units) grouped by status
	// for expenses whose incurred_date falls within [from, to].
	TotalByStatus(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (map[ExpenseStatus]int64, error)

	// TotalByBearer returns the sum of total_amount (minor units) grouped by bearer_type
	// for expenses whose incurred_date falls within [from, to].
	TotalByBearer(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (map[ExpenseBearerType]int64, error)

	// MonthlyTrend returns total_amount and count per calendar month for the last
	// `months` months (inclusive of the current partial month).
	MonthlyTrend(ctx context.Context, tenantID sharedDomain.ID, months int) ([]ExpenseMonthlyPoint, error)

	// TopVendors returns the top `limit` vendors by total expense amount within [from, to].
	TopVendors(ctx context.Context, tenantID sharedDomain.ID, limit int, from, to time.Time) ([]VendorAmountEntry, error)

	// PendingApprovalTotal returns the count and total minor-unit amount of all
	// expenses currently in pending_approval status for the tenant.
	PendingApprovalTotal(ctx context.Context, tenantID sharedDomain.ID) (count int64, totalMinorUnits int64, err error)

	// TotalByPropertyAndPeriod returns the sum of total_amount (minor units) for
	// expenses attached to a specific property within [from, to].
	TotalByPropertyAndPeriod(ctx context.Context, propertyID, tenantID sharedDomain.ID, from, to time.Time) (int64, string, error)
}

// ExpenseMonthlyPoint carries expense totals for a single calendar month.
type ExpenseMonthlyPoint struct {
	Month       string             `json:"month"` // "YYYY-MM"
	TotalAmount sharedDomain.Money `json:"total_amount"`
	Count       int64              `json:"count"`
}

// VendorAmountEntry carries total expense spend attributed to a single vendor.
type VendorAmountEntry struct {
	VendorID    sharedDomain.ID    `json:"vendor_id"`
	VendorName  string             `json:"vendor_name"`
	TotalAmount sharedDomain.Money `json:"total_amount"`
	Count       int64              `json:"count"`
}
