package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// ExpenseRepository implements domain.ExpenseRepository entirely on sqlc/pgx
// (Phase B — Bundle 3, the largest leaf; GORM removed entirely). Fixed-shape
// reads and the variable-filter List both run through the generated querier
// bound to database.RunInTenantTx (SET LOCAL ROLE + app.current_tenant_id), so
// RLS enforces tenant isolation the same way TenantContextMiddleware's GORM tx
// used to. The read bodies live in expense_sqlc_reader.go; the write bodies
// (Create/Update/Delete) live in expense_sqlc_writer.go. There is no GORM
// anywhere in this repository.
type ExpenseRepository struct {
	pilotPool *pgxpool.Pool
}

// NewExpenseRepository creates a new ExpenseRepository bound to the sqlc
// pilot pgx pool. pool must be non-nil in production (see
// cmd/api/bootstrap/modules/financial.go); tests may pass a real
// testcontainer-backed pool (see internal/shared/integration_tests/sqlc_pilot
// and internal/modules/financial/integration_tests' sharedPilotPool).
func NewExpenseRepository(pool *pgxpool.Pool) domain.ExpenseRepository {
	return &ExpenseRepository{pilotPool: pool}
}

// Create persists a new expense and its domain events atomically. See
// domain.ExpenseRepository.Create and expense_sqlc_writer.go.
func (r *ExpenseRepository) Create(ctx context.Context, expense *domain.Expense, events []sharedDomain.DomainEvent) error {
	return r.createSQLC(ctx, expense, events)
}

// Update saves changes to an existing expense, scoped by id AND tenant_id,
// and its domain events, atomically. If no row is matched, returns
// expense_not_found_or_stale. See domain.ExpenseRepository.Update and
// expense_sqlc_writer.go.
func (r *ExpenseRepository) Update(ctx context.Context, expense *domain.Expense, events []sharedDomain.DomainEvent) error {
	return r.updateSQLC(ctx, expense, events)
}

// Delete removes an expense by ID scoped by tenantID.
func (r *ExpenseRepository) Delete(ctx context.Context, id, tenantID sharedDomain.ID) error {
	return r.deleteSQLC(ctx, id, tenantID)
}

// GetByID retrieves a single expense by primary key within the given tenant.
func (r *ExpenseRepository) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Expense, error) {
	return r.getByIDSQLC(ctx, id, tenantID)
}

// List returns a filtered, paginated set of expenses along with the total count.
func (r *ExpenseRepository) List(ctx context.Context, tenantID sharedDomain.ID, filter domain.ExpenseFilter, page, limit int) ([]*domain.Expense, int64, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	return r.listSQLC(ctx, tenantID, filter, page, limit)
}

// GetByPropertyID returns all expenses associated with a property, paginated.
func (r *ExpenseRepository) GetByPropertyID(ctx context.Context, propertyID, tenantID sharedDomain.ID, page, limit int) ([]*domain.Expense, int64, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	offset := (page - 1) * limit
	userRole := database.UserRoleFromContext(ctx)

	var (
		expenses []*domain.Expense
		total    int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			count, err := q.CountExpensesByProperty(ctx, financialdb.CountExpensesByPropertyParams{
				PropertyID: idToPgUUID(propertyID),
				TenantID:   idToPgUUID(tenantID),
			})
			if err != nil {
				return err
			}
			total = count

			rows, err := q.ListExpensesByProperty(ctx, financialdb.ListExpensesByPropertyParams{
				PropertyID: idToPgUUID(propertyID),
				TenantID:   idToPgUUID(tenantID),
				Limit:      int32(limit),
				Offset:     int32(offset),
			})
			if err != nil {
				return err
			}
			expenses = make([]*domain.Expense, 0, len(rows))
			for i := range rows {
				expenses = append(expenses, expenseRowToDomain(rows[i]))
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list expenses by property: %w", err)
	}
	return expenses, total, nil
}

// GetByVendorID returns all expenses associated with a vendor, paginated.
func (r *ExpenseRepository) GetByVendorID(ctx context.Context, vendorID, tenantID sharedDomain.ID, page, limit int) ([]*domain.Expense, int64, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	offset := (page - 1) * limit
	userRole := database.UserRoleFromContext(ctx)

	var (
		expenses []*domain.Expense
		total    int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			count, err := q.CountExpensesByVendor(ctx, financialdb.CountExpensesByVendorParams{
				VendorID: idToPgUUID(vendorID),
				TenantID: idToPgUUID(tenantID),
			})
			if err != nil {
				return err
			}
			total = count

			rows, err := q.ListExpensesByVendor(ctx, financialdb.ListExpensesByVendorParams{
				VendorID: idToPgUUID(vendorID),
				TenantID: idToPgUUID(tenantID),
				Limit:    int32(limit),
				Offset:   int32(offset),
			})
			if err != nil {
				return err
			}
			expenses = make([]*domain.Expense, 0, len(rows))
			for i := range rows {
				expenses = append(expenses, expenseRowToDomain(rows[i]))
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list expenses by vendor: %w", err)
	}
	return expenses, total, nil
}

// GetByStatementPeriod returns all approved+paid expenses for a bearer within a date range,
// sorted by incurred_date ASC.
func (r *ExpenseRepository) GetByStatementPeriod(
	ctx context.Context,
	bearerID, tenantID sharedDomain.ID,
	bearerType domain.ExpenseBearerType,
	periodStart, periodEnd time.Time,
) ([]*domain.Expense, error) {
	return r.getByStatementPeriodSQLC(ctx, bearerID, tenantID, bearerType, periodStart, periodEnd)
}

// TotalByCategory returns the sum of total_amount minor units grouped by category
// for expenses incurred within [from, to].
func (r *ExpenseRepository) TotalByCategory(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (map[domain.ExpenseCategory]int64, error) {
	return r.totalByCategorySQLC(ctx, tenantID, from, to)
}

// TotalByStatus returns the sum of total_amount minor units grouped by status
// for expenses incurred within [from, to].
func (r *ExpenseRepository) TotalByStatus(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (map[domain.ExpenseStatus]int64, error) {
	return r.totalByStatusSQLC(ctx, tenantID, from, to)
}

// TotalByBearer returns the sum of total_amount minor units grouped by bearer_type
// for expenses incurred within [from, to].
func (r *ExpenseRepository) TotalByBearer(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (map[domain.ExpenseBearerType]int64, error) {
	return r.totalByBearerSQLC(ctx, tenantID, from, to)
}

// MonthlyTrend returns per-month totals for the last `months` calendar months.
func (r *ExpenseRepository) MonthlyTrend(ctx context.Context, tenantID sharedDomain.ID, months int) ([]domain.ExpenseMonthlyPoint, error) {
	if months <= 0 {
		months = 12
	}
	return r.monthlyTrendSQLC(ctx, tenantID, months)
}

// TopVendors returns the top `limit` vendors by total expense spend within [from, to].
func (r *ExpenseRepository) TopVendors(ctx context.Context, tenantID sharedDomain.ID, limit int, from, to time.Time) ([]domain.VendorAmountEntry, error) {
	if limit <= 0 {
		limit = 10
	}
	return r.topVendorsSQLC(ctx, tenantID, limit, from, to)
}

// PendingApprovalTotal returns count and total minor-unit amount of pending_approval expenses.
func (r *ExpenseRepository) PendingApprovalTotal(ctx context.Context, tenantID sharedDomain.ID) (int64, int64, error) {
	return r.pendingApprovalTotalSQLC(ctx, tenantID)
}

// TotalByPropertyAndPeriod returns total minor-unit amount and currency for expenses
// linked to a specific property within [from, to].
func (r *ExpenseRepository) TotalByPropertyAndPeriod(ctx context.Context, propertyID, tenantID sharedDomain.ID, from, to time.Time) (int64, string, error) {
	return r.totalByPropertyAndPeriodSQLC(ctx, propertyID, tenantID, from, to)
}

// CountByStatus returns the count of expenses grouped by status for the given tenant.
func (r *ExpenseRepository) CountByStatus(ctx context.Context, tenantID sharedDomain.ID) (map[domain.ExpenseStatus]int64, error) {
	return r.countByStatusSQLC(ctx, tenantID)
}
