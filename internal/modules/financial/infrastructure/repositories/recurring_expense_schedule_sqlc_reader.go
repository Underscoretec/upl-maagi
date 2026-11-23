package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	domain "maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// recurring_expense_schedule_sqlc_reader.go holds the sqlc/pgx READ
// implementations for RecurringExpenseScheduleRepository (Phase B — GORM-exit;
// kept in its own file from the writes in recurring_expense_schedule_sqlc_writer.go
// purely for readability — there is no GORM fallback anywhere in this
// repository anymore).
//
// Reads have DIFFERENT tenancy postures:
//
//   - getByIDSQLC/listSQLC are tenant-scoped: they run under database.RunInTenantTx
//     (SET LOCAL ROLE + app.current_tenant_id), so RLS enforces tenant isolation
//     the same way TenantContextMiddleware's GORM tx used to.
//
//   - getDueForGenerationSQLC is the cross-tenant scheduler sweep: it runs under
//     database.RunInSystemTx (SET LOCAL ROLE, NO tenant GUC). It intentionally
//     spans all tenants.
//
// RLS fix for the sweep: financial.recurring_expense_schedules has FORCE ROW
// LEVEL SECURITY with a strict tenant_isolation policy and no NULL-tenant escape
// clause. Under RunInSystemTx the app.current_tenant_id GUC is unset, so the
// policy sees NULL and would return zero rows for any execution role that does
// not bypass RLS (prod's NOBYPASSRLS app_user) — dev only worked because it
// connects as a superuser. ListDueRecurringExpenseSchedules is therefore routed
// through the financial.list_due_recurring_expense_schedules SECURITY DEFINER
// function (migration 20260907185609) instead of querying the table directly:
// the function bypasses RLS at its own call boundary regardless of the caller's
// role, mirroring tenant.list_tenants_for_workflow_reconciler /
// app.list_role_permissions.

// getByIDSQLC mirrors getByIDGORM over the pilot pool. Tenant-scoped via RunInTenantTx.
func (r *RecurringExpenseScheduleRepository) getByIDSQLC(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.RecurringExpenseSchedule, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.RecurringExpenseSchedule
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetRecurringExpenseScheduleByID(ctx, idToPgUUID(id))
			if err != nil {
				return err
			}
			result = recurringExpenseScheduleRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewDomainError(
			"recurring_expense_schedule_not_found",
			"recurring expense schedule not found",
		)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get recurring expense schedule: %w", err)
	}
	return result, nil
}

// listSQLC mirrors listGORM over the pilot pool: DYNAMIC filters (status,
// frequency, property_id, vendor_id, name-ILIKE search), all optional, built
// with the sqlc.narg("NULL OR =") idiom (renter_statement.sql precedent) —
// ONE static query rather than squirrel, since every predicate is a simple
// equality/ILIKE with no variable-arity IN-list involved. Tenant-scoped via
// RunInTenantTx; the query carries no tenant_id predicate — RLS scopes it.
func (r *RecurringExpenseScheduleRepository) listSQLC(
	ctx context.Context,
	tenantID sharedDomain.ID,
	filter domain.RecurringExpenseScheduleFilter,
	page, limit int,
) ([]*domain.RecurringExpenseSchedule, int64, error) {
	userRole := database.UserRoleFromContext(ctx)
	offset := (page - 1) * limit

	status := optionalPgTextFromStringer(filter.Status)
	frequency := optionalPgTextFromStringer(filter.Frequency)
	propertyID := optionalPgUUID(filter.PropertyID)
	vendorID := optionalPgUUID(filter.VendorID)
	var search pgtype.Text
	if filter.Search != "" {
		search = pgtype.Text{String: "%" + filter.Search + "%", Valid: true}
	}

	var (
		schedules []*domain.RecurringExpenseSchedule
		total     int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountRecurringExpenseSchedulesFiltered(ctx, financialdb.CountRecurringExpenseSchedulesFilteredParams{
				Status: status, Frequency: frequency, PropertyID: propertyID, VendorID: vendorID, Search: search,
			})
			if err != nil {
				return fmt.Errorf("count: %w", err)
			}
			rows, err := q.ListRecurringExpenseSchedulesFiltered(ctx, financialdb.ListRecurringExpenseSchedulesFilteredParams{
				Status: status, Frequency: frequency, PropertyID: propertyID, VendorID: vendorID, Search: search,
				Lim: int32(limit), Off: int32(offset),
			})
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}
			schedules = make([]*domain.RecurringExpenseSchedule, 0, len(rows))
			for i := range rows {
				schedules = append(schedules, recurringExpenseScheduleRowToDomain(rows[i]))
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list recurring expense schedules: %w", err)
	}
	return schedules, total, nil
}

// optionalPgTextFromStringer maps a nil pointer to a string-kinded type
// (e.g. *domain.RecurringExpenseScheduleStatus, *domain.ExpenseFrequency) to
// an invalid (SQL NULL) pgtype.Text, and a set one to its string value — the
// narg-idiom write-direction twin of optionalPgUUID for text/varchar columns.
func optionalPgTextFromStringer[T ~string](v *T) pgtype.Text {
	if v == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: string(*v), Valid: true}
}

// getDueForGenerationSQLC mirrors getDueForGenerationGORM over the pilot pool.
// Cross-tenant via RunInSystemTx (no tenant GUC) — see the RLS caveat above.
func (r *RecurringExpenseScheduleRepository) getDueForGenerationSQLC(
	ctx context.Context,
	now time.Time,
	limit int,
) ([]*domain.RecurringExpenseSchedule, error) {
	if limit <= 0 {
		limit = 200
	}

	var result []*domain.RecurringExpenseSchedule
	err := database.RunInSystemTx(ctx, r.pilotPool,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListDueRecurringExpenseSchedules(ctx,
				financialdb.ListDueRecurringExpenseSchedulesParams{
					PAsOf:  pgtype.Timestamptz{Time: now, Valid: true},
					PLimit: int32(limit),
				})
			if err != nil {
				return err
			}
			result = make([]*domain.RecurringExpenseSchedule, 0, len(rows))
			for i := range rows {
				result = append(result, recurringExpenseScheduleRowToDomain(rows[i]))
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to query due recurring expense schedules: %w", err)
	}
	return result, nil
}

// recurringExpenseScheduleRowToDomain maps a generated sqlc row onto the domain
// entity, producing the same shape the GORM path returns. Version is intentionally
// not mapped — the domain carries it via AggregateRoot with gorm:"-" (in-memory
// only), so the GORM read never populates it either.
func recurringExpenseScheduleRowToDomain(row financialdb.FinancialRecurringExpenseSchedule) *domain.RecurringExpenseSchedule {
	s := &domain.RecurringExpenseSchedule{
		Name:                   row.Name,
		Description:            row.Description,
		Category:               domain.ExpenseCategory(row.Category),
		BearerType:             domain.ExpenseBearerType(row.BearerType),
		BearerID:               pgUUIDToIDPtr(row.BearerID),
		PropertyID:             pgUUIDToIDPtr(row.PropertyID),
		VendorID:               pgUUIDToIDPtr(row.VendorID),
		Amount:                 row.Amount,
		TaxAmount:              row.TaxAmount, // *domain.Money; NULL ⇒ nil, matching the GORM read
		Frequency:              domain.ExpenseFrequency(row.Frequency),
		LastGeneratedExpenseID: pgUUIDToIDPtr(row.LastGeneratedExpenseID),
		AutoApprove:            row.AutoApprove,
		Status:                 domain.RecurringExpenseScheduleStatus(row.Status),
		FailureCount:           int(row.FailureCount),
		LastFailureReason:      row.LastFailureReason.String, // NULL ⇒ "", matching the GORM read
		PausedReason:           row.PausedReason.String,      // NULL ⇒ "", matching the GORM read
		GeneratedCount:         int(row.GeneratedCount),
		Metadata:               row.Metadata,
	}

	// Date columns (start_date / end_date are DATE; the rest are timestamptz).
	if row.StartDate.Valid {
		s.StartDate = row.StartDate.Time
	}
	s.EndDate = pgDateToTimePtr(row.EndDate)
	if row.NextGenerationDate.Valid {
		s.NextGenerationDate = row.NextGenerationDate.Time
	}
	s.LastGeneratedAt = pgTimestamptzPtr(row.LastGeneratedAt)
	s.LastFailureAt = pgTimestamptzPtr(row.LastFailureAt)
	s.PausedAt = pgTimestamptzPtr(row.PausedAt)

	// Audit / identity (AggregateRoot embeds Entity).
	s.ID = pgUUIDToID(row.ID)
	s.TenantID = pgUUIDToID(row.TenantID)
	s.CreatedBy = pgUUIDToID(row.CreatedBy)
	s.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	if row.CreatedAt.Valid {
		s.CreatedAt = row.CreatedAt.Time
	}
	if row.UpdatedAt.Valid {
		s.UpdatedAt = row.UpdatedAt.Time
	}
	return s
}

// pgDateToTimePtr converts a nullable pgtype.Date to *time.Time (SQL NULL ⇒ nil).
// The read twin of pgDateFromPtr — there is no shared read-side date helper yet.
func pgDateToTimePtr(d pgtype.Date) *time.Time {
	if !d.Valid {
		return nil
	}
	t := d.Time
	return &t
}
