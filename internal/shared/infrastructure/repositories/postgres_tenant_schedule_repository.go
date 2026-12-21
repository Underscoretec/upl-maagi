package repositories

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/domain/scheduling"
	"maagi/internal/shared/infrastructure/database"
	schedulingdb "maagi/internal/shared/infrastructure/sqlc/scheduling/gen"
	"maagi/internal/shared/searchsql"
)

// PostgresTenantScheduleRepository implements scheduling.TenantScheduleRepository
// on sqlc + pgx over the shared pilot pool.
//
// messaging.tenant_schedules is ENABLE + FORCE ROW LEVEL SECURITY
// (tenant_isolation USING tenant_id = app.current_tenant()). Per-tenant CRUD/
// queries run inside database.RunInTenantTx (SET LOCAL ROLE + tenant GUC, RLS
// enforced). The two CROSS-tenant reads the cron scheduler needs (FindAllActive,
// FindActiveSchedulesDueForExecution) go through the SECURITY DEFINER functions
// messaging.list_active_tenant_schedules() / list_due_tenant_schedules(), which
// bypass RLS for that narrow, audited path (issue #914) — invoked under
// RunInSystemTx (the app_user role has EXECUTE on them).
type PostgresTenantScheduleRepository struct {
	pilotPool *pgxpool.Pool
}

// NewPostgresTenantScheduleRepository creates a new pgx-backed tenant schedule repository.
func NewPostgresTenantScheduleRepository(pilotPool *pgxpool.Pool) scheduling.TenantScheduleRepository {
	return &PostgresTenantScheduleRepository{pilotPool: pilotPool}
}

// tenantFromCtx returns the ambient request tenant for id-only operations that
// rely on RLS (matching the retired GORM path, which used the request RLS
// connection). Empty ⇒ RunInTenantTx fails closed, which is correct under FORCE RLS.
func (r *PostgresTenantScheduleRepository) tenantFromCtx(ctx context.Context) string {
	return database.TenantFromContext(ctx)
}

func (r *PostgresTenantScheduleRepository) role(ctx context.Context) string {
	return database.UserRoleFromContext(ctx)
}

// ============================================================================
// CRUD
// ============================================================================

func (r *PostgresTenantScheduleRepository) Create(ctx context.Context, schedule *scheduling.TenantSchedule) error {
	if err := schedule.IsValid(); err != nil {
		return fmt.Errorf("invalid tenant schedule: %w", err)
	}
	return database.RunInTenantTx(ctx, r.pilotPool, schedule.TenantID.String(), r.role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if err := schedulingdb.New(tx).CreateTenantSchedule(ctx, tenantScheduleToCreateParams(schedule)); err != nil {
				return fmt.Errorf("failed to create tenant schedule: %w", err)
			}
			return nil
		})
}

// FindByID loads a schedule by id. In the per-request path (ctx carries a
// tenant) it reads tenant-scoped under RLS — a tenant cannot read another's
// schedule. In a background/cron context (no tenant in ctx) it falls back to the
// cross-tenant SECURITY DEFINER get, so the trusted scheduler — which is
// triggered with only a schedule id — can still load the row. This mirrors the
// retired GORM path, which loaded the schedule under RunInSystemContext.
func (r *PostgresTenantScheduleRepository) FindByID(ctx context.Context, id domain.ID) (*scheduling.TenantSchedule, error) {
	tenant := r.tenantFromCtx(ctx)
	var out *scheduling.TenantSchedule
	scan := func(row schedulingdb.MessagingTenantSchedule) { out = tenantScheduleRowToDomain(row) }

	var err error
	if tenant == "" {
		// Cross-tenant load for the trusted background scheduler.
		err = database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
			row, e := schedulingdb.New(tx).GetTenantScheduleByIDSystem(ctx, idToPgUUID(id))
			if errors.Is(e, pgx.ErrNoRows) {
				return domain.NewDomainError("not_found", fmt.Sprintf("Tenant schedule not found: %s", id))
			}
			if e != nil {
				return e
			}
			scan(row)
			return nil
		})
	} else {
		err = database.RunInTenantTx(ctx, r.pilotPool, tenant, r.role(ctx),
			func(ctx context.Context, tx pgx.Tx) error {
				row, e := schedulingdb.New(tx).GetTenantScheduleByID(ctx, idToPgUUID(id))
				if errors.Is(e, pgx.ErrNoRows) {
					return domain.NewDomainError("not_found", fmt.Sprintf("Tenant schedule not found: %s", id))
				}
				if e != nil {
					return e
				}
				scan(row)
				return nil
			})
	}
	if err != nil {
		var de *domain.DomainError
		if errors.As(err, &de) {
			return nil, err
		}
		return nil, fmt.Errorf("failed to find tenant schedule: %w", err)
	}
	return out, nil
}

func (r *PostgresTenantScheduleRepository) FindByIDAndTenant(ctx context.Context, id, tenantID domain.ID) (*scheduling.TenantSchedule, error) {
	var out *scheduling.TenantSchedule
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), r.role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, e := schedulingdb.New(tx).GetTenantScheduleByIDAndTenant(ctx, schedulingdb.GetTenantScheduleByIDAndTenantParams{
				ID:       idToPgUUID(id),
				TenantID: idToPgUUID(tenantID),
			})
			if errors.Is(e, pgx.ErrNoRows) {
				return domain.NewDomainError("not_found", fmt.Sprintf("Tenant schedule not found: %s", id))
			}
			if e != nil {
				return e
			}
			out = tenantScheduleRowToDomain(row)
			return nil
		})
	if err != nil {
		var de *domain.DomainError
		if errors.As(err, &de) {
			return nil, err
		}
		return nil, fmt.Errorf("failed to find tenant schedule: %w", err)
	}
	return out, nil
}

// FindActiveSchedulesDueForExecution is a CROSS-tenant cron read via the
// SECURITY DEFINER function (bypasses RLS).
func (r *PostgresTenantScheduleRepository) FindActiveSchedulesDueForExecution(ctx context.Context, beforeTime time.Time) ([]*scheduling.TenantSchedule, error) {
	var out []*scheduling.TenantSchedule
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := schedulingdb.New(tx).ListDueTenantSchedules(ctx, pgTimestamptzFromTime(beforeTime))
		if e != nil {
			return e
		}
		out = tenantScheduleRowsToDomain(rows)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find schedules due for execution: %w", err)
	}
	return out, nil
}

// FindAllActive is a CROSS-tenant startup read via the SECURITY DEFINER function.
func (r *PostgresTenantScheduleRepository) FindAllActive(ctx context.Context) ([]*scheduling.TenantSchedule, error) {
	var out []*scheduling.TenantSchedule
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := schedulingdb.New(tx).ListActiveTenantSchedules(ctx)
		if e != nil {
			return e
		}
		out = tenantScheduleRowsToDomain(rows)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find active schedules: %w", err)
	}
	return out, nil
}

func (r *PostgresTenantScheduleRepository) Update(ctx context.Context, schedule *scheduling.TenantSchedule) error {
	if err := schedule.IsValid(); err != nil {
		return fmt.Errorf("invalid tenant schedule: %w", err)
	}
	schedule.UpdatedAt = domain.NewTimestamp()
	return database.RunInTenantTx(ctx, r.pilotPool, schedule.TenantID.String(), r.role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			n, e := schedulingdb.New(tx).UpdateTenantSchedule(ctx, tenantScheduleToUpdateParams(schedule))
			if e != nil {
				return fmt.Errorf("failed to update tenant schedule: %w", e)
			}
			if n == 0 {
				return domain.NewDomainError("not_found", fmt.Sprintf("Tenant schedule not found: %s", schedule.ID))
			}
			return nil
		})
}

func (r *PostgresTenantScheduleRepository) UpdateWithOptimisticLock(ctx context.Context, schedule *scheduling.TenantSchedule) error {
	if err := schedule.IsValid(); err != nil {
		return fmt.Errorf("invalid tenant schedule: %w", err)
	}
	currentVersion := schedule.Version
	schedule.Version++
	schedule.UpdatedAt = domain.NewTimestamp()

	return database.RunInTenantTx(ctx, r.pilotPool, schedule.TenantID.String(), r.role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := schedulingdb.New(tx)
			n, e := q.UpdateTenantScheduleOptimistic(ctx, tenantScheduleToOptimisticParams(schedule, currentVersion))
			if e != nil {
				return fmt.Errorf("failed to update tenant schedule with optimistic lock: %w", e)
			}
			if n == 0 {
				// Distinguish not-found from version conflict.
				cnt, ce := q.CountTenantScheduleByID(ctx, idToPgUUID(schedule.ID))
				if ce != nil {
					return fmt.Errorf("failed to check schedule existence: %w", ce)
				}
				if cnt == 0 {
					return domain.NewDomainError("not_found", fmt.Sprintf("Tenant schedule not found: %s", schedule.ID))
				}
				return domain.NewDomainError("conflict", "Schedule was modified by another process. Please retry.")
			}
			return nil
		})
}

func (r *PostgresTenantScheduleRepository) Delete(ctx context.Context, id domain.ID) error {
	return database.RunInTenantTx(ctx, r.pilotPool, r.tenantFromCtx(ctx), r.role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			n, e := schedulingdb.New(tx).HardDeleteTenantSchedule(ctx, idToPgUUID(id))
			if e != nil {
				return fmt.Errorf("failed to delete tenant schedule: %w", e)
			}
			if n == 0 {
				return domain.NewDomainError("not_found", fmt.Sprintf("Tenant schedule not found: %s", id))
			}
			return nil
		})
}

func (r *PostgresTenantScheduleRepository) SoftDelete(ctx context.Context, id domain.ID, deletedBy domain.ID) error {
	now := domain.NewTimestamp()
	return database.RunInTenantTx(ctx, r.pilotPool, r.tenantFromCtx(ctx), r.role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			n, e := schedulingdb.New(tx).SoftDeleteTenantSchedule(ctx, schedulingdb.SoftDeleteTenantScheduleParams{
				DeletedAt: pgTimestamptzFromTime(now.Time()),
				UpdatedBy: idToPgUUID(deletedBy),
				UpdatedAt: pgTimestamptzFromTime(now.Time()),
				ID:        idToPgUUID(id),
			})
			if e != nil {
				return fmt.Errorf("failed to soft delete tenant schedule: %w", e)
			}
			if n == 0 {
				return domain.NewDomainError("not_found", fmt.Sprintf("Tenant schedule not found or already deleted: %s", id))
			}
			return nil
		})
}

func (r *PostgresTenantScheduleRepository) UpdateNextRunAt(ctx context.Context, scheduleID domain.ID, nextRunAt *time.Time) error {
	return database.RunInTenantTx(ctx, r.pilotPool, r.tenantFromCtx(ctx), r.role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			n, e := schedulingdb.New(tx).UpdateTenantScheduleNextRunAt(ctx, schedulingdb.UpdateTenantScheduleNextRunAtParams{
				NextRunAt: pgTimestamptzFromTimePtr(nextRunAt),
				UpdatedAt: pgTimestamptzFromTime(domain.NewTimestamp().Time()),
				ID:        idToPgUUID(scheduleID),
			})
			if e != nil {
				return fmt.Errorf("failed to update next run time: %w", e)
			}
			if n == 0 {
				return domain.NewDomainError("not_found", fmt.Sprintf("Tenant schedule not found: %s", scheduleID))
			}
			return nil
		})
}

// ClaimDueSchedule atomically advances next_run_at to newNextRunAt iff it still equals the observed
// value on `schedule`, returning whether THIS caller won the claim. Tenant-scoped (RunInTenantTx on
// the schedule's own tenant → FORCE RLS satisfied) even though the dispatcher reads due rows
// cross-tenant: each claimed row carries its tenant_id.
func (r *PostgresTenantScheduleRepository) ClaimDueSchedule(ctx context.Context, schedule *scheduling.TenantSchedule, newNextRunAt *time.Time) (bool, error) {
	var claimed bool
	err := database.RunInTenantTx(ctx, r.pilotPool, schedule.TenantID.String(), r.role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			n, e := schedulingdb.New(tx).ClaimTenantScheduleDue(ctx, schedulingdb.ClaimTenantScheduleDueParams{
				NewNextRunAt:      pgTimestamptzFromTimePtr(newNextRunAt),
				UpdatedAt:         pgTimestamptzFromTime(domain.NewTimestamp().Time()),
				ID:                idToPgUUID(schedule.ID),
				ObservedNextRunAt: pgTimestamptzFromTimePtr(schedule.NextRunAt),
			})
			if e != nil {
				return fmt.Errorf("failed to claim due schedule: %w", e)
			}
			claimed = n == 1
			return nil
		})
	return claimed, err
}

// ============================================================================
// Fixed-shape tenant-scoped queries (sqlc)
// ============================================================================

func (r *PostgresTenantScheduleRepository) ExistsByTenantAndDefinition(ctx context.Context, tenantID, definitionID domain.ID) (bool, error) {
	var exists bool
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), r.role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			cnt, e := schedulingdb.New(tx).ExistsTenantScheduleByTenantAndDefinition(ctx, schedulingdb.ExistsTenantScheduleByTenantAndDefinitionParams{
				TenantID:             idToPgUUID(tenantID),
				ScheduleDefinitionID: idToPgUUID(definitionID),
			})
			if e != nil {
				return e
			}
			exists = cnt > 0
			return nil
		})
	if err != nil {
		return false, fmt.Errorf("failed to check tenant schedule existence: %w", err)
	}
	return exists, nil
}

func (r *PostgresTenantScheduleRepository) FindByTenantAndStatus(ctx context.Context, tenantID domain.ID, status scheduling.ScheduleStatus) ([]*scheduling.TenantSchedule, error) {
	return r.tenantScoped(ctx, tenantID, "find tenant schedules by status", func(q *schedulingdb.Queries) ([]schedulingdb.MessagingTenantSchedule, error) {
		return q.ListTenantSchedulesByTenantAndStatus(ctx, schedulingdb.ListTenantSchedulesByTenantAndStatusParams{
			TenantID: idToPgUUID(tenantID),
			Status:   string(status),
		})
	})
}

func (r *PostgresTenantScheduleRepository) FindCalendarEventsByDateRange(ctx context.Context, tenantID domain.ID, startDate, endDate time.Time) ([]*scheduling.TenantSchedule, error) {
	return r.tenantScoped(ctx, tenantID, "find calendar events by date range", func(q *schedulingdb.Queries) ([]schedulingdb.MessagingTenantSchedule, error) {
		return q.ListCalendarEventsByDateRange(ctx, schedulingdb.ListCalendarEventsByDateRangeParams{
			TenantID:     idToPgUUID(tenantID),
			OneTime:      string(scheduling.OccurrenceTypeOneTime),
			StartDate:    pgTimestamptzFromTime(startDate),
			EndDate:      pgTimestamptzFromTime(endDate),
			Recurring:    string(scheduling.OccurrenceTypeRecurring),
			ActiveStatus: string(scheduling.StatusActive),
		})
	})
}

// FindCalendarEventsByDateRangeForUser is the per-user variant of
// FindCalendarEventsByDateRange (Home/My Work Phase 3) — restricts to events
// userID created or is listed as an attendee of.
func (r *PostgresTenantScheduleRepository) FindCalendarEventsByDateRangeForUser(ctx context.Context, tenantID, userID domain.ID, startDate, endDate time.Time) ([]*scheduling.TenantSchedule, error) {
	return r.tenantScoped(ctx, tenantID, "find calendar events by date range for user", func(q *schedulingdb.Queries) ([]schedulingdb.MessagingTenantSchedule, error) {
		return q.ListCalendarEventsByDateRangeForUser(ctx, schedulingdb.ListCalendarEventsByDateRangeForUserParams{
			TenantID:     idToPgUUID(tenantID),
			UserID:       idToPgUUID(userID),
			OneTime:      string(scheduling.OccurrenceTypeOneTime),
			StartDate:    pgTimestamptzFromTime(startDate),
			EndDate:      pgTimestamptzFromTime(endDate),
			Recurring:    string(scheduling.OccurrenceTypeRecurring),
			ActiveStatus: string(scheduling.StatusActive),
		})
	})
}

func (r *PostgresTenantScheduleRepository) FindOneTimeEventsByDateRange(ctx context.Context, tenantID domain.ID, startDate, endDate time.Time) ([]*scheduling.TenantSchedule, error) {
	return r.tenantScoped(ctx, tenantID, "find one-time events by date range", func(q *schedulingdb.Queries) ([]schedulingdb.MessagingTenantSchedule, error) {
		return q.ListOneTimeEventsByDateRange(ctx, schedulingdb.ListOneTimeEventsByDateRangeParams{
			TenantID:       idToPgUUID(tenantID),
			OccurrenceType: string(scheduling.OccurrenceTypeOneTime),
			StartDate:      pgTimestamptzFromTime(startDate),
			EndDate:        pgTimestamptzFromTime(endDate),
		})
	})
}

func (r *PostgresTenantScheduleRepository) FindRecurringSchedules(ctx context.Context, tenantID domain.ID, isActive *bool) ([]*scheduling.TenantSchedule, error) {
	active := pgtypeBoolPtr(isActive)
	return r.tenantScoped(ctx, tenantID, "find recurring schedules", func(q *schedulingdb.Queries) ([]schedulingdb.MessagingTenantSchedule, error) {
		return q.ListRecurringSchedules(ctx, schedulingdb.ListRecurringSchedulesParams{
			TenantID:       idToPgUUID(tenantID),
			OccurrenceType: string(scheduling.OccurrenceTypeRecurring),
			IsActive:       active,
		})
	})
}

func (r *PostgresTenantScheduleRepository) FindByOccurrenceType(ctx context.Context, tenantID domain.ID, occurrenceType scheduling.OccurrenceType) ([]*scheduling.TenantSchedule, error) {
	return r.tenantScoped(ctx, tenantID, "find schedules by occurrence type", func(q *schedulingdb.Queries) ([]schedulingdb.MessagingTenantSchedule, error) {
		return q.ListTenantSchedulesByOccurrenceType(ctx, schedulingdb.ListTenantSchedulesByOccurrenceTypeParams{
			TenantID:       idToPgUUID(tenantID),
			OccurrenceType: string(occurrenceType),
		})
	})
}

func (r *PostgresTenantScheduleRepository) FindActiveSchedulesByTenant(ctx context.Context, tenantID domain.ID) ([]*scheduling.TenantSchedule, error) {
	return r.tenantScoped(ctx, tenantID, "find active tenant schedules", func(q *schedulingdb.Queries) ([]schedulingdb.MessagingTenantSchedule, error) {
		return q.ListActiveSchedulesByTenant(ctx, idToPgUUID(tenantID))
	})
}

func (r *PostgresTenantScheduleRepository) FindSchedulesNeedingAttention(ctx context.Context, tenantID domain.ID) ([]*scheduling.TenantSchedule, error) {
	return r.tenantScoped(ctx, tenantID, "find schedules needing attention", func(q *schedulingdb.Queries) ([]schedulingdb.MessagingTenantSchedule, error) {
		return q.ListSchedulesNeedingAttention(ctx, schedulingdb.ListSchedulesNeedingAttentionParams{
			TenantID:     idToPgUUID(tenantID),
			PausedStatus: string(scheduling.StatusPaused),
		})
	})
}

// tenantScoped runs a fixed-shape sqlc list query under RunInTenantTx and maps rows.
func (r *PostgresTenantScheduleRepository) tenantScoped(
	ctx context.Context,
	tenantID domain.ID,
	failMsg string,
	fn func(q *schedulingdb.Queries) ([]schedulingdb.MessagingTenantSchedule, error),
) ([]*scheduling.TenantSchedule, error) {
	var out []*scheduling.TenantSchedule
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), r.role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, e := fn(schedulingdb.New(tx))
			if e != nil {
				return e
			}
			out = tenantScheduleRowsToDomain(rows)
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to %s: %w", failMsg, err)
	}
	return out, nil
}

// ============================================================================
// Dynamic filtered queries (raw pgx — dynamic WHERE + JOIN + sort/pagination)
// ============================================================================

// FindAll retrieves tenant schedules with optional filtering.
func (r *PostgresTenantScheduleRepository) FindAll(ctx context.Context, filter *scheduling.TenantScheduleFilter) ([]*scheduling.TenantSchedule, error) {
	where, args, needsJoin := buildTenantScheduleFilter(filter, 1)

	sortCol := "next_run_at"
	if filter != nil && filter.SortBy != "" {
		sortCol = filter.SortBy // allow-listed at the API layer; column names only
	}
	sortDir := "ASC"
	if filter != nil && strings.EqualFold(filter.SortOrder, "desc") {
		sortDir = "DESC"
	}

	join := ""
	if needsJoin {
		join = " JOIN messaging.schedule_definitions ON messaging.tenant_schedules.schedule_definition_id = messaging.schedule_definitions.id"
	}
	sql := "SELECT messaging.tenant_schedules.* FROM messaging.tenant_schedules" + join
	if where != "" {
		sql += " WHERE " + where
	}
	sql += fmt.Sprintf(" ORDER BY messaging.tenant_schedules.%s %s", sortCol, sortDir)
	if filter != nil && filter.Limit > 0 {
		args = append(args, filter.Limit)
		sql += fmt.Sprintf(" LIMIT $%d", len(args))
	}
	if filter != nil && filter.Offset > 0 {
		args = append(args, filter.Offset)
		sql += fmt.Sprintf(" OFFSET $%d", len(args))
	}

	var out []*scheduling.TenantSchedule
	err := database.RunInTenantTx(ctx, r.pilotPool, r.filterTenant(ctx, filter), r.role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, e := tx.Query(ctx, sql, args...)
			if e != nil {
				return e
			}
			recs, e := pgx.CollectRows(rows, pgx.RowToStructByPos[schedulingdb.MessagingTenantSchedule])
			if e != nil {
				return e
			}
			out = tenantScheduleRowsToDomain(recs)
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to find tenant schedules: %w", err)
	}
	return out, nil
}

// Count returns the total count of tenant schedules matching the filter.
func (r *PostgresTenantScheduleRepository) Count(ctx context.Context, filter *scheduling.TenantScheduleFilter) (int64, error) {
	where, args, needsJoin := buildTenantScheduleFilter(filter, 1)
	join := ""
	if needsJoin {
		join = " JOIN messaging.schedule_definitions ON messaging.tenant_schedules.schedule_definition_id = messaging.schedule_definitions.id"
	}
	sql := "SELECT COUNT(*) FROM messaging.tenant_schedules" + join
	if where != "" {
		sql += " WHERE " + where
	}

	var count int64
	err := database.RunInTenantTx(ctx, r.pilotPool, r.filterTenant(ctx, filter), r.role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, sql, args...).Scan(&count)
		})
	if err != nil {
		return 0, fmt.Errorf("failed to count tenant schedules: %w", err)
	}
	return count, nil
}

// filterTenant resolves the tenant for a filtered query: the explicit filter
// tenant if set, else the ambient request tenant. RLS scopes the rows either way.
func (r *PostgresTenantScheduleRepository) filterTenant(ctx context.Context, filter *scheduling.TenantScheduleFilter) string {
	if filter != nil && filter.TenantID != nil {
		return filter.TenantID.String()
	}
	return r.tenantFromCtx(ctx)
}

// buildTenantScheduleFilter builds the dynamic WHERE clause + args (starting at
// $startIdx) and reports whether the schedule_definitions JOIN is needed
// (category filter). Column refs are qualified to messaging.tenant_schedules to
// disambiguate under the optional JOIN. Mirrors the retired GORM applyFilters.
func buildTenantScheduleFilter(filter *scheduling.TenantScheduleFilter, startIdx int) (string, []any, bool) {
	if filter == nil {
		return "", nil, false
	}
	var clauses []string
	var args []any
	i := startIdx
	q := "messaging.tenant_schedules."
	add := func(clause string, val any) {
		clauses = append(clauses, fmt.Sprintf(clause, i))
		args = append(args, val)
		i++
	}

	if filter.TenantID != nil {
		add(q+"tenant_id = $%d", filter.TenantID.String())
	}
	if filter.Status != nil {
		add(q+"status = $%d", string(*filter.Status))
	}
	if filter.IsActive != nil {
		add(q+"is_active = $%d", *filter.IsActive)
	}
	if filter.DefinitionID != nil {
		add(q+"schedule_definition_id = $%d", filter.DefinitionID.String())
	}
	needsJoin := false
	if filter.Category != nil {
		needsJoin = true
		add("messaging.schedule_definitions.category = $%d", string(*filter.Category))
	}
	if filter.OccurrenceType != nil {
		add(q+"occurrence_type = $%d", string(*filter.OccurrenceType))
	}
	if filter.IsCalendarEvent != nil {
		add(q+"is_calendar_event = $%d", *filter.IsCalendarEvent)
	}
	if filter.NextRunBefore != nil {
		add(q+"next_run_at < $%d", *filter.NextRunBefore)
	}
	if filter.NextRunAfter != nil {
		add(q+"next_run_at > $%d", *filter.NextRunAfter)
	}
	if filter.CreatedAfter != nil {
		add(q+"created_at > $%d", *filter.CreatedAfter)
	}
	if filter.CreatedBefore != nil {
		add(q+"created_at < $%d", *filter.CreatedBefore)
	}
	if filter.EventStartAfter != nil {
		add(q+"event_start_time > $%d", *filter.EventStartAfter)
	}
	if filter.EventStartBefore != nil {
		add(q+"event_start_time < $%d", *filter.EventStartBefore)
	}
	if filter.MinSuccessRate != nil {
		add("CASE WHEN "+q+"total_runs > 0 THEN ("+q+"successful_runs::float / "+q+"total_runs::float * 100) ELSE 0 END >= $%d", *filter.MinSuccessRate)
	}
	if filter.MaxFailureRate != nil {
		add("CASE WHEN "+q+"total_runs > 0 THEN ("+q+"failed_runs::float / "+q+"total_runs::float * 100) ELSE 0 END <= $%d", *filter.MaxFailureRate)
	}
	if filter.SearchTerm != "" {
		clauses = append(clauses, searchsql.AnyContains([]string{q + "name", q + "description", q + "event_title"}, fmt.Sprintf("$%d", i)))
		args = append(args, filter.SearchTerm)
		i++
	}
	if !filter.IncludeDeleted {
		clauses = append(clauses, q+"deleted_at IS NULL")
	}

	return strings.Join(clauses, " AND "), args, needsJoin
}
