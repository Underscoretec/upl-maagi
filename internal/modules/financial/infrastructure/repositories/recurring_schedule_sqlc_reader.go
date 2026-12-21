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

// recurring_schedule_sqlc_reader.go holds the sqlc/pgx READ implementation
// for RecurringScheduleRepository (Phase B — GORM-exit; kept in its own file
// from the writes in recurring_schedule_sqlc_writer.go purely for
// readability — there is no GORM fallback anywhere in this repository
// anymore). Reads run through the generated querier bound to a
// database.RunInTenantTx (SET LOCAL ROLE + app.current_tenant_id), so RLS
// enforces tenant isolation the same way TenantContextMiddleware's GORM tx
// used to.
//
// GetByID takes no tenantID parameter on the domain interface, so tenantID
// for RunInTenantTx comes from database.TenantFromContext(ctx) rather than a
// function parameter, the same pattern as transaction_sqlc_reader.go /
// commission_sqlc_reader.go (and deleteSQLC / bulkUpdateStatusSQLC in the
// writer file, which have the same no-tenantID-parameter shape).
//
// GetByID is a fixed-shape point read. GetScheduleStats (below) is the
// aggregates wave: one COUNT(*) FILTER (...) query with fixed status
// literals and two Go-computed "due within N days" cutoffs.
//
// GetByTenant, GetByClient, GetByStatus (paginated), GetByProperty,
// GetActiveSchedules, GetSchedulesDueForGeneration, GetSchedulesByFrequency,
// and GetUpcomingGenerations are all migrated below. Every one of them takes
// tenantID as a function parameter (see domain.RecurringInvoiceScheduleRepository),
// so all eight are tenant-scoped — none is the cross-tenant scheduler sweep
// (that's the OTHER repository, RecurringExpenseScheduleRepository.GetDueForGeneration,
// on a different table with no tenantID parameter at all — see
// recurring_expense_schedule_sqlc_reader.go).

// getByIDSQLC mirrors getByIDGORM over the pilot pool. Tenant scoping comes
// from database.TenantFromContext(ctx) since GetByID carries no tenantID
// parameter.
func (r *RecurringScheduleRepository) getByIDSQLC(ctx context.Context, id sharedDomain.ID) (*domain.RecurringInvoiceSchedule, error) {
	tenantID := database.TenantFromContext(ctx)
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.RecurringInvoiceSchedule
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID, userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetRecurringInvoiceScheduleByID(ctx, idToPgUUID(id))
			if err != nil {
				return err
			}
			result = recurringScheduleRowToDomain(row)
			return fillScheduleClientSalutations(ctx, financialsqlc.NewQuerier(tx), result.TenantID, result)
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewDomainError("recurring_schedule_not_found", "Recurring schedule not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get recurring schedule: %w", err)
	}
	return result, nil
}

// recurringScheduleRowToDomain maps a generated sqlc row onto the domain
// entity, producing the same shape the GORM path returns. Version is
// intentionally not mapped — the domain carries it via AggregateRoot with
// gorm:"-" (in-memory only), so the GORM read never populates it either.
// deleted_at is selected by the query (SELECT *) but has no matching domain
// field — the GORM path never reads it either (no gorm.DeletedAt field on
// the struct), so it is deliberately left unmapped here too, matching the
// commission_sqlc_reader.go precedent for pre-existing schema/domain gaps.
func recurringScheduleRowToDomain(row financialdb.FinancialRecurringInvoiceSchedule) *domain.RecurringInvoiceSchedule {
	s := &domain.RecurringInvoiceSchedule{
		Name:               row.Name,
		Description:        row.Description.String, // NULL ⇒ "", matching the GORM read
		ClientID:           pgUUIDToID(row.ClientID),
		ClientName:         row.ClientName,
		ClientEmail:        row.ClientEmail.String,
		ClientPhone:        row.ClientPhone.String,
		InvoiceTitle:       row.InvoiceTitle,
		InvoiceDescription: row.InvoiceDescription.String,
		Currency:           row.Currency,
		Frequency:          domain.RecurringScheduleFrequency(row.Frequency),
		Interval:           int(row.IntervalValue),
		DaysInAdvance:      pgInt4ToInt(row.DaysInAdvance),
		DueDaysOffset:      pgInt4ToInt(row.DueDaysOffset),
		AutoSend:           pgBoolToBool(row.AutoSend),
		Status:             domain.RecurringScheduleStatus(row.Status),
		MaxOccurrences:     pgInt4ToIntPtr(row.MaxOccurrences),
		CurrentOccurrence:  pgInt4ToInt(row.CurrentOccurrence),
		PropertyID:         pgUUIDToIDPtr(row.PropertyID),
		ContractID:         pgUUIDToIDPtr(row.ContractID),
		ProjectID:          pgUUIDToIDPtr(row.ProjectID),
		ItemsTemplate:      sharedDomain.JSONRaw(row.ItemsTemplate),
		TaxRate:            numericToFloat(row.TaxRate),
		PaymentTerms:       row.PaymentTerms.String,
		PaymentMethods:     stringSliceFromBytes(row.PaymentMethods),
		Template:           row.Template.String,
		Language:           row.Language.String,
		Notes:              row.Notes.String,
		Terms:              row.Terms.String,
		LastGeneratedAt:    pgTimestamptzPtr(row.LastGeneratedAt),
		LastInvoiceID:      pgUUIDToIDPtr(row.LastInvoiceID),
		TotalGenerated:     pgInt4ToInt(row.TotalGenerated),
		LastError:          row.LastError.String,
		FailureCount:       pgInt4ToInt(row.FailureCount),
		Tags:               stringSliceFromBytes(row.Tags),
		Metadata:           sharedDomain.JSONRaw(row.Metadata),
	}
	if row.StartDate.Valid {
		s.StartDate = row.StartDate.Time
	}
	s.EndDate = pgDateToTimePtr(row.EndDate)
	if row.NextGenerationDate.Valid {
		s.NextGeneration = row.NextGenerationDate.Time
	}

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

// pgBoolToBool converts a nullable pgtype.Bool to bool (SQL NULL ⇒ false),
// matching how GORM scans a nullable boolean column into the domain's
// non-pointer bool field (RecurringInvoiceSchedule.AutoSend).
func pgBoolToBool(b pgtype.Bool) bool {
	return b.Valid && b.Bool
}

// --- Final deferred-reads phase: list/paginated methods --------------------
//
// All eight remaining RecurringScheduleRepository methods take tenantID as a
// function parameter (domain.RecurringInvoiceScheduleRepository), so — unlike
// RecurringExpenseScheduleRepository.GetDueForGeneration — none of these are
// the cross-tenant scheduler sweep. Every one runs under a plain
// database.RunInTenantTx and reuses recurringScheduleRowToDomain for mapping,
// exactly like getByIDSQLC above.

// getByTenantSQLC mirrors the GORM GetByTenant page+count over the pilot pool.
func (r *RecurringScheduleRepository) getByTenantSQLC(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.RecurringInvoiceSchedule, int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	var (
		schedules []*domain.RecurringInvoiceSchedule
		total     int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountRecurringInvoiceSchedulesByTenant(ctx)
			if err != nil {
				return fmt.Errorf("count: %w", err)
			}
			rows, err := q.ListRecurringInvoiceSchedulesByTenant(ctx, financialdb.ListRecurringInvoiceSchedulesByTenantParams{
				Lim: int32(limit), Off: int32(offset),
			})
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}
			schedules = make([]*domain.RecurringInvoiceSchedule, 0, len(rows))
			for _, row := range rows {
				schedules = append(schedules, recurringScheduleRowToDomain(row))
			}
			if len(schedules) == 0 {
				return nil
			}
			return fillScheduleClientSalutations(ctx, financialsqlc.NewQuerier(tx), schedules[0].TenantID, schedules...)
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find schedules by tenant: %w", err)
	}
	return schedules, total, nil
}

// getByClientSQLC mirrors the GORM GetByClient page+count over the pilot pool.
func (r *RecurringScheduleRepository) getByClientSQLC(ctx context.Context, clientID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.RecurringInvoiceSchedule, int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	var (
		schedules []*domain.RecurringInvoiceSchedule
		total     int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountRecurringInvoiceSchedulesByClient(ctx, idToPgUUID(clientID))
			if err != nil {
				return fmt.Errorf("count: %w", err)
			}
			rows, err := q.ListRecurringInvoiceSchedulesByClient(ctx, financialdb.ListRecurringInvoiceSchedulesByClientParams{
				ClientID: idToPgUUID(clientID), Lim: int32(limit), Off: int32(offset),
			})
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}
			schedules = make([]*domain.RecurringInvoiceSchedule, 0, len(rows))
			for _, row := range rows {
				schedules = append(schedules, recurringScheduleRowToDomain(row))
			}
			if len(schedules) == 0 {
				return nil
			}
			return fillScheduleClientSalutations(ctx, financialsqlc.NewQuerier(tx), schedules[0].TenantID, schedules...)
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find schedules by client: %w", err)
	}
	return schedules, total, nil
}

// getByStatusSQLC mirrors the GORM GetByStatus page+count over the pilot pool.
func (r *RecurringScheduleRepository) getByStatusSQLC(ctx context.Context, status domain.RecurringScheduleStatus, tenantID sharedDomain.ID, limit, offset int) ([]*domain.RecurringInvoiceSchedule, int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	var (
		schedules []*domain.RecurringInvoiceSchedule
		total     int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountRecurringInvoiceSchedulesByStatus(ctx, string(status))
			if err != nil {
				return fmt.Errorf("count: %w", err)
			}
			rows, err := q.ListRecurringInvoiceSchedulesByStatus(ctx, financialdb.ListRecurringInvoiceSchedulesByStatusParams{
				Status: string(status), Lim: int32(limit), Off: int32(offset),
			})
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}
			schedules = make([]*domain.RecurringInvoiceSchedule, 0, len(rows))
			for _, row := range rows {
				schedules = append(schedules, recurringScheduleRowToDomain(row))
			}
			if len(schedules) == 0 {
				return nil
			}
			return fillScheduleClientSalutations(ctx, financialsqlc.NewQuerier(tx), schedules[0].TenantID, schedules...)
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find schedules by status: %w", err)
	}
	return schedules, total, nil
}

// getByPropertySQLC mirrors the GORM GetByProperty (no pagination) over the pilot pool.
func (r *RecurringScheduleRepository) getByPropertySQLC(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*domain.RecurringInvoiceSchedule, error) {
	userRole := database.UserRoleFromContext(ctx)

	var schedules []*domain.RecurringInvoiceSchedule
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListRecurringInvoiceSchedulesByProperty(ctx, idToPgUUID(propertyID))
			if err != nil {
				return err
			}
			schedules = make([]*domain.RecurringInvoiceSchedule, 0, len(rows))
			for _, row := range rows {
				schedules = append(schedules, recurringScheduleRowToDomain(row))
			}
			if len(schedules) == 0 {
				return nil
			}
			return fillScheduleClientSalutations(ctx, financialsqlc.NewQuerier(tx), schedules[0].TenantID, schedules...)
		})
	if err != nil {
		return nil, fmt.Errorf("failed to find schedules by property: %w", err)
	}
	return schedules, nil
}

// getActiveSchedulesSQLC mirrors the GORM GetActiveSchedules over the pilot pool.
func (r *RecurringScheduleRepository) getActiveSchedulesSQLC(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.RecurringInvoiceSchedule, error) {
	userRole := database.UserRoleFromContext(ctx)

	var schedules []*domain.RecurringInvoiceSchedule
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListActiveRecurringInvoiceSchedules(ctx)
			if err != nil {
				return err
			}
			schedules = make([]*domain.RecurringInvoiceSchedule, 0, len(rows))
			for _, row := range rows {
				schedules = append(schedules, recurringScheduleRowToDomain(row))
			}
			if len(schedules) == 0 {
				return nil
			}
			return fillScheduleClientSalutations(ctx, financialsqlc.NewQuerier(tx), schedules[0].TenantID, schedules...)
		})
	if err != nil {
		return nil, fmt.Errorf("failed to find active schedules: %w", err)
	}
	return schedules, nil
}

// getSchedulesDueForGenerationSQLC mirrors the GORM GetSchedulesDueForGeneration
// over the pilot pool. Tenant-scoped (tenantID is a function parameter) — NOT
// the cross-tenant scheduler sweep, so plain RunInTenantTx is correct here
// (contrast RecurringExpenseScheduleRepository.getDueForGenerationSQLC, which
// has no tenantID parameter and runs under RunInSystemTx via a SECURITY
// DEFINER function).
func (r *RecurringScheduleRepository) getSchedulesDueForGenerationSQLC(ctx context.Context, tenantID sharedDomain.ID, beforeTime time.Time) ([]*domain.RecurringInvoiceSchedule, error) {
	return r.listActiveDueBySQLC(ctx, tenantID, beforeTime, "failed to find schedules due for generation")
}

// getUpcomingGenerationsSQLC mirrors the GORM GetUpcomingGenerations over the
// pilot pool. Same query shape as getSchedulesDueForGenerationSQLC (status=
// active AND next_generation_date <= cutoff) — only the Go-computed cutoff
// differs (time.Now().AddDate(0, 0, daysAhead) instead of the caller-supplied
// beforeTime) — so both share ListActiveRecurringInvoiceSchedulesDueBy.
func (r *RecurringScheduleRepository) getUpcomingGenerationsSQLC(ctx context.Context, tenantID sharedDomain.ID, daysAhead int) ([]*domain.RecurringInvoiceSchedule, error) {
	futureDate := time.Now().AddDate(0, 0, daysAhead)
	return r.listActiveDueBySQLC(ctx, tenantID, futureDate, "failed to find upcoming generations")
}

// listActiveDueBySQLC is the shared body for getSchedulesDueForGenerationSQLC
// and getUpcomingGenerationsSQLC.
func (r *RecurringScheduleRepository) listActiveDueBySQLC(ctx context.Context, tenantID sharedDomain.ID, cutoff time.Time, errPrefix string) ([]*domain.RecurringInvoiceSchedule, error) {
	userRole := database.UserRoleFromContext(ctx)

	var schedules []*domain.RecurringInvoiceSchedule
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListActiveRecurringInvoiceSchedulesDueBy(ctx, pgTimestamptzFromTime(cutoff))
			if err != nil {
				return err
			}
			schedules = make([]*domain.RecurringInvoiceSchedule, 0, len(rows))
			for _, row := range rows {
				schedules = append(schedules, recurringScheduleRowToDomain(row))
			}
			if len(schedules) == 0 {
				return nil
			}
			return fillScheduleClientSalutations(ctx, financialsqlc.NewQuerier(tx), schedules[0].TenantID, schedules...)
		})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", errPrefix, err)
	}
	return schedules, nil
}

// getSchedulesByFrequencySQLC mirrors the GORM GetSchedulesByFrequency over the pilot pool.
func (r *RecurringScheduleRepository) getSchedulesByFrequencySQLC(ctx context.Context, frequency domain.RecurringScheduleFrequency, tenantID sharedDomain.ID) ([]*domain.RecurringInvoiceSchedule, error) {
	userRole := database.UserRoleFromContext(ctx)

	var schedules []*domain.RecurringInvoiceSchedule
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListRecurringInvoiceSchedulesByFrequency(ctx, string(frequency))
			if err != nil {
				return err
			}
			schedules = make([]*domain.RecurringInvoiceSchedule, 0, len(rows))
			for _, row := range rows {
				schedules = append(schedules, recurringScheduleRowToDomain(row))
			}
			if len(schedules) == 0 {
				return nil
			}
			return fillScheduleClientSalutations(ctx, financialsqlc.NewQuerier(tx), schedules[0].TenantID, schedules...)
		})
	if err != nil {
		return nil, fmt.Errorf("failed to find schedules by frequency: %w", err)
	}
	return schedules, nil
}

// getScheduleStatsSQLC mirrors getScheduleStatsGORM over the pilot pool: one
// COUNT(*) FILTER (...) query instead of 7 independent GORM Count() calls.
// TotalGenerated/FailedGenerations are left at their zero value, matching the
// GORM path (which never populates them either).
func (r *RecurringScheduleRepository) getScheduleStatsSQLC(ctx context.Context, tenantID sharedDomain.ID) (*domain.ScheduleStats, error) {
	userRole := database.UserRoleFromContext(ctx)

	now := time.Now()
	weekEnd := now.AddDate(0, 0, 7)
	monthEnd := now.AddDate(0, 1, 0)

	var stats *domain.ScheduleStats
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).RecurringScheduleStats(ctx, financialdb.RecurringScheduleStatsParams{
				TenantID: idToPgUUID(tenantID),
				WeekEnd:  pgTimestamptzFromTime(weekEnd),
				MonthEnd: pgTimestamptzFromTime(monthEnd),
			})
			if err != nil {
				return err
			}
			stats = &domain.ScheduleStats{
				TotalSchedules:     row.TotalSchedules,
				ActiveSchedules:    row.ActiveSchedules,
				PausedSchedules:    row.PausedSchedules,
				CompletedSchedules: row.CompletedSchedules,
				CancelledSchedules: row.CancelledSchedules,
				UpcomingThisWeek:   row.UpcomingThisWeek,
				UpcomingThisMonth:  row.UpcomingThisMonth,
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get schedule stats: %w", err)
	}
	return stats, nil
}
