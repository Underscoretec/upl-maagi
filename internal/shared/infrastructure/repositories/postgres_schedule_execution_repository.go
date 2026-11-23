package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/domain/scheduling"
	"maagi/internal/shared/infrastructure/database"
	schedulingdb "maagi/internal/shared/infrastructure/sqlc/scheduling/gen"
)

// PostgresScheduleExecutionRepository implements scheduling.ScheduleExecutionRepository
// on sqlc/pgx. messaging.schedule_execution_history is a GLOBAL table (no
// tenant_id / no RLS), so every operation runs on database.RunInSystemTx — matching
// the retired GORM path, which used the plain app.DB handle with no tenant predicate.
type PostgresScheduleExecutionRepository struct {
	pilotPool *pgxpool.Pool
}

// NewPostgresScheduleExecutionRepository creates a new pgx-backed schedule execution repository.
func NewPostgresScheduleExecutionRepository(pilotPool *pgxpool.Pool) scheduling.ScheduleExecutionRepository {
	return &PostgresScheduleExecutionRepository{pilotPool: pilotPool}
}

// ============================================================================
// CRUD Operations
// ============================================================================

func (r *PostgresScheduleExecutionRepository) Create(ctx context.Context, execution *scheduling.ScheduleExecution) error {
	if err := execution.IsValid(); err != nil {
		return fmt.Errorf("invalid schedule execution: %w", err)
	}
	return database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		if err := schedulingdb.New(tx).CreateScheduleExecution(ctx, scheduleExecutionToCreateParams(execution)); err != nil {
			return fmt.Errorf("failed to create schedule execution: %w", err)
		}
		return nil
	})
}

func (r *PostgresScheduleExecutionRepository) FindByID(ctx context.Context, id domain.ID) (*scheduling.ScheduleExecution, error) {
	var out *scheduling.ScheduleExecution
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		row, err := schedulingdb.New(tx).GetScheduleExecutionByID(ctx, idToPgUUID(id))
		if err != nil {
			return err
		}
		out = scheduleExecutionRowToDomain(row)
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.NewDomainError("not_found", fmt.Sprintf("Schedule execution not found: %s", id))
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find schedule execution: %w", err)
	}
	return out, nil
}

func (r *PostgresScheduleExecutionRepository) FindByScheduleID(ctx context.Context, scheduleID domain.ID, filter *scheduling.ScheduleExecutionFilter) ([]*scheduling.ScheduleExecution, error) {
	params := execListParamsFromFilter(filter)
	params.TenantScheduleID = idToPgUUID(scheduleID) // fixed schedule scope
	return r.list(ctx, params, "failed to find schedule executions")
}

func (r *PostgresScheduleExecutionRepository) FindAll(ctx context.Context, filter *scheduling.ScheduleExecutionFilter) ([]*scheduling.ScheduleExecution, error) {
	return r.list(ctx, execListParamsFromFilter(filter), "failed to find schedule executions")
}

func (r *PostgresScheduleExecutionRepository) list(ctx context.Context, params schedulingdb.ListScheduleExecutionsParams, failMsg string) ([]*scheduling.ScheduleExecution, error) {
	var out []*scheduling.ScheduleExecution
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := schedulingdb.New(tx).ListScheduleExecutions(ctx, params)
		if err != nil {
			return err
		}
		out = make([]*scheduling.ScheduleExecution, 0, len(rows))
		for _, row := range rows {
			out = append(out, scheduleExecutionRowToDomain(row))
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", failMsg, err)
	}
	return out, nil
}

func (r *PostgresScheduleExecutionRepository) FindLatestByScheduleID(ctx context.Context, scheduleID domain.ID) (*scheduling.ScheduleExecution, error) {
	var out *scheduling.ScheduleExecution
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		row, err := schedulingdb.New(tx).GetLatestScheduleExecution(ctx, idToPgUUID(scheduleID))
		if err != nil {
			return err
		}
		out = scheduleExecutionRowToDomain(row)
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil // no executions found — not an error
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find latest schedule execution: %w", err)
	}
	return out, nil
}

func (r *PostgresScheduleExecutionRepository) Update(ctx context.Context, execution *scheduling.ScheduleExecution) error {
	if err := execution.IsValid(); err != nil {
		return fmt.Errorf("invalid schedule execution: %w", err)
	}
	var affected int64
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		n, err := schedulingdb.New(tx).UpdateScheduleExecution(ctx, scheduleExecutionToUpdateParams(execution))
		if err != nil {
			return err
		}
		affected = n
		return nil
	})
	if err != nil {
		return fmt.Errorf("failed to update schedule execution: %w", err)
	}
	if affected == 0 {
		return domain.NewDomainError("not_found", fmt.Sprintf("Schedule execution not found: %s", execution.ID))
	}
	return nil
}

func (r *PostgresScheduleExecutionRepository) Delete(ctx context.Context, id domain.ID) error {
	var affected int64
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		n, err := schedulingdb.New(tx).DeleteScheduleExecution(ctx, idToPgUUID(id))
		if err != nil {
			return err
		}
		affected = n
		return nil
	})
	if err != nil {
		return fmt.Errorf("failed to delete schedule execution: %w", err)
	}
	if affected == 0 {
		return domain.NewDomainError("not_found", fmt.Sprintf("Schedule execution not found: %s", id))
	}
	return nil
}

func (r *PostgresScheduleExecutionRepository) DeleteOlderThan(ctx context.Context, beforeDate time.Time) (int64, error) {
	var affected int64
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		n, err := schedulingdb.New(tx).DeleteScheduleExecutionsOlderThan(ctx, pgTimestamptzFromTime(beforeDate))
		if err != nil {
			return err
		}
		affected = n
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("failed to delete old executions: %w", err)
	}
	return affected, nil
}

// ============================================================================
// Query Operations
// ============================================================================

func (r *PostgresScheduleExecutionRepository) Count(ctx context.Context, filter *scheduling.ScheduleExecutionFilter) (int64, error) {
	var count int64
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		n, err := schedulingdb.New(tx).CountScheduleExecutions(ctx, execCountParamsFromFilter(filter))
		if err != nil {
			return err
		}
		count = n
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("failed to count schedule executions: %w", err)
	}
	return count, nil
}

func (r *PostgresScheduleExecutionRepository) GetStatisticsByScheduleID(ctx context.Context, scheduleID domain.ID) (*scheduling.ExecutionStatistics, error) {
	stats := &scheduling.ExecutionStatistics{}
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		q := schedulingdb.New(tx)
		sid := idToPgUUID(scheduleID)

		row, err := q.GetScheduleExecutionStats(ctx, sid)
		if err != nil {
			return fmt.Errorf("get execution statistics: %w", err)
		}
		stats.TotalExecutions = row.TotalExecutions
		stats.SuccessfulExecutions = row.SuccessfulExecutions
		stats.FailedExecutions = row.FailedExecutions
		stats.TotalItemsProcessed = row.TotalItemsProcessed
		stats.TotalItemsSuccessful = row.TotalItemsSuccessful
		stats.TotalItemsFailed = row.TotalItemsFailed
		stats.AverageDurationMs = int64(row.AvgDurationMs)
		stats.MinDurationMs = int64(row.MinDurationMs)
		stats.MaxDurationMs = int64(row.MaxDurationMs)
		stats.TotalDurationMs = int64(row.TotalDurationMs)
		stats.P95DurationMs = int64(row.P95DurationMs)
		stats.MedianDurationMs = int64(row.MedianDurationMs)
		stats.LastExecutionAt = timePtrFromPg(row.LastExecutionAt)
		stats.FirstExecutionAt = timePtrFromPg(row.FirstExecutionAt)

		if stats.TotalExecutions > 0 {
			stats.SuccessRate = float64(stats.SuccessfulExecutions) / float64(stats.TotalExecutions) * 100
			stats.FailureRate = float64(stats.FailedExecutions) / float64(stats.TotalExecutions) * 100
		}

		// Recent success rate (last 10, any status).
		recent, err := q.ListRecentScheduleExecutionStatuses(ctx, schedulingdb.ListRecentScheduleExecutionStatusesParams{TenantScheduleID: sid, Lim: 10})
		if err != nil {
			return fmt.Errorf("recent statuses: %w", err)
		}
		if len(recent) > 0 {
			var ok int
			for _, s := range recent {
				if s == string(scheduling.ExecutionStatusCompleted) {
					ok++
				}
			}
			stats.RecentSuccessRate = float64(ok) / float64(len(recent)) * 100
		}

		// Consecutive successes/failures from the most recent terminal statuses.
		terminal, err := q.ListTerminalScheduleExecutionStatuses(ctx, schedulingdb.ListTerminalScheduleExecutionStatusesParams{TenantScheduleID: sid, Lim: 50})
		if err != nil {
			return fmt.Errorf("terminal statuses: %w", err)
		}
		stats.ConsecutiveSuccesses, stats.ConsecutiveFailures = consecutiveFromStatuses(terminal)
		return nil
	})
	if err != nil {
		return nil, err
	}

	// Trend direction (needs >= 10 executions), mirroring the GORM logic.
	if stats.TotalExecutions >= 10 {
		switch {
		case stats.RecentSuccessRate > stats.SuccessRate+10:
			stats.TrendDirection = "improving"
		case stats.RecentSuccessRate < stats.SuccessRate-10:
			stats.TrendDirection = "degrading"
		default:
			stats.TrendDirection = "stable"
		}
	}
	return stats, nil
}

// consecutiveFromStatuses counts consecutive completed/failed from the newest
// terminal status (statuses is newest-first, completed/failed only).
func consecutiveFromStatuses(statuses []string) (int, int) {
	if len(statuses) == 0 {
		return 0, 0
	}
	var successes, failures int
	most := statuses[0]
	for _, s := range statuses {
		if s != most {
			break
		}
		if s == string(scheduling.ExecutionStatusCompleted) {
			successes++
		} else {
			failures++
		}
	}
	return successes, failures
}

// ============================================================================
// Additional Query Methods
// ============================================================================

func (r *PostgresScheduleExecutionRepository) FindRecentExecutions(ctx context.Context, scheduleID domain.ID, limit int) ([]*scheduling.ScheduleExecution, error) {
	var out []*scheduling.ScheduleExecution
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := schedulingdb.New(tx).ListRecentScheduleExecutions(ctx, schedulingdb.ListRecentScheduleExecutionsParams{
			TenantScheduleID: idToPgUUID(scheduleID),
			Lim:              int32(limit),
		})
		if err != nil {
			return err
		}
		out = mapExecutionRows(rows)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find recent executions: %w", err)
	}
	return out, nil
}

func (r *PostgresScheduleExecutionRepository) FindFailedExecutions(ctx context.Context, scheduleID domain.ID, limit int) ([]*scheduling.ScheduleExecution, error) {
	lim := pgtype.Int4{}
	if limit > 0 {
		lim = pgtype.Int4{Int32: int32(limit), Valid: true}
	}
	var out []*scheduling.ScheduleExecution
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := schedulingdb.New(tx).ListFailedScheduleExecutions(ctx, schedulingdb.ListFailedScheduleExecutionsParams{
			TenantScheduleID: idToPgUUID(scheduleID),
			Lim:              lim,
		})
		if err != nil {
			return err
		}
		out = mapExecutionRows(rows)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find failed executions: %w", err)
	}
	return out, nil
}

func (r *PostgresScheduleExecutionRepository) FindLongRunningExecutions(ctx context.Context, scheduleID domain.ID, thresholdMs int) ([]*scheduling.ScheduleExecution, error) {
	var out []*scheduling.ScheduleExecution
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := schedulingdb.New(tx).ListLongRunningScheduleExecutions(ctx, schedulingdb.ListLongRunningScheduleExecutionsParams{
			TenantScheduleID: idToPgUUID(scheduleID),
			ThresholdMs:      int32(thresholdMs),
		})
		if err != nil {
			return err
		}
		out = mapExecutionRows(rows)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find long running executions: %w", err)
	}
	return out, nil
}

func (r *PostgresScheduleExecutionRepository) GetAverageDurationByHour(ctx context.Context, scheduleID domain.ID) (map[int]int64, error) {
	result := make(map[int]int64)
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := schedulingdb.New(tx).GetScheduleExecutionAvgDurationByHour(ctx, idToPgUUID(scheduleID))
		if err != nil {
			return err
		}
		for _, row := range rows {
			result[int(row.Hour)] = int64(row.AverageDuration)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get average duration by hour: %w", err)
	}
	return result, nil
}

// ============================================================================
// Mappers / param builders
// ============================================================================

func mapExecutionRows(rows []schedulingdb.MessagingScheduleExecutionHistory) []*scheduling.ScheduleExecution {
	out := make([]*scheduling.ScheduleExecution, 0, len(rows))
	for _, row := range rows {
		out = append(out, scheduleExecutionRowToDomain(row))
	}
	return out
}

func scheduleExecutionRowToDomain(row schedulingdb.MessagingScheduleExecutionHistory) *scheduling.ScheduleExecution {
	return &scheduling.ScheduleExecution{
		ID:               pgUUIDToID(row.ID),
		TenantScheduleID: pgUUIDToID(row.TenantScheduleID),
		ExecutedAt:       timeFromPg(row.ExecutedAt),
		CompletedAt:      timePtrFromPg(row.CompletedAt),
		DurationMs:       pgInt4ToIntPtr(row.DurationMs),
		Status:           scheduling.ExecutionStatus(row.Status),
		ItemsProcessed:   int(row.ItemsProcessed),
		ItemsSuccessful:  int(row.ItemsSuccessful),
		ItemsFailed:      int(row.ItemsFailed),
		ErrorMessage:     pgTextValue(row.ErrorMessage),
		ExecutionErrors:  json.RawMessage(row.ExecutionErrors),
		EventID:          pgUUIDToIDPtr(row.EventID),
		EventType:        pgTextValue(row.EventType),
		Metadata:         json.RawMessage(row.Metadata),
	}
}

func scheduleExecutionToCreateParams(e *scheduling.ScheduleExecution) schedulingdb.CreateScheduleExecutionParams {
	return schedulingdb.CreateScheduleExecutionParams{
		ID:               idToPgUUID(e.ID),
		TenantScheduleID: idToPgUUID(e.TenantScheduleID),
		ExecutedAt:       pgTimestamptzFromTime(e.ExecutedAt),
		CompletedAt:      pgTimestamptzFromTimePtr(e.CompletedAt),
		DurationMs:       pgInt4FromIntPtr(e.DurationMs),
		Status:           string(e.Status),
		ItemsProcessed:   int32(e.ItemsProcessed),
		ItemsSuccessful:  int32(e.ItemsSuccessful),
		ItemsFailed:      int32(e.ItemsFailed),
		ErrorMessage:     pgText(e.ErrorMessage),
		ExecutionErrors:  []byte(e.ExecutionErrors),
		EventID:          idPtrToPgUUID(e.EventID),
		EventType:        pgText(e.EventType),
		Metadata:         []byte(e.Metadata),
	}
}

func scheduleExecutionToUpdateParams(e *scheduling.ScheduleExecution) schedulingdb.UpdateScheduleExecutionParams {
	return schedulingdb.UpdateScheduleExecutionParams{
		ID:               idToPgUUID(e.ID),
		TenantScheduleID: idToPgUUID(e.TenantScheduleID),
		ExecutedAt:       pgTimestamptzFromTime(e.ExecutedAt),
		CompletedAt:      pgTimestamptzFromTimePtr(e.CompletedAt),
		DurationMs:       pgInt4FromIntPtr(e.DurationMs),
		Status:           string(e.Status),
		ItemsProcessed:   int32(e.ItemsProcessed),
		ItemsSuccessful:  int32(e.ItemsSuccessful),
		ItemsFailed:      int32(e.ItemsFailed),
		ErrorMessage:     pgText(e.ErrorMessage),
		ExecutionErrors:  []byte(e.ExecutionErrors),
		EventID:          idPtrToPgUUID(e.EventID),
		EventType:        pgText(e.EventType),
		Metadata:         []byte(e.Metadata),
	}
}

func execListParamsFromFilter(filter *scheduling.ScheduleExecutionFilter) schedulingdb.ListScheduleExecutionsParams {
	params := schedulingdb.ListScheduleExecutionsParams{SortBy: "", SortOrder: "asc"}
	if filter == nil {
		return params
	}
	applyExecFilterFields(&params.TenantScheduleID, &params.Status, &params.ExecutedAfter, &params.ExecutedBefore,
		&params.MinDuration, &params.MaxDuration, &params.OnlySuccessful, &params.OnlyFailed, filter)
	if filter.SortBy != "" {
		params.SortBy = filter.SortBy
	}
	if filter.SortOrder == "desc" {
		params.SortOrder = "desc"
	}
	if filter.Limit > 0 {
		params.Lim = pgtype.Int4{Int32: int32(filter.Limit), Valid: true}
	}
	if filter.Offset > 0 {
		params.Off = pgtype.Int4{Int32: int32(filter.Offset), Valid: true}
	}
	return params
}

func execCountParamsFromFilter(filter *scheduling.ScheduleExecutionFilter) schedulingdb.CountScheduleExecutionsParams {
	var params schedulingdb.CountScheduleExecutionsParams
	if filter == nil {
		return params
	}
	applyExecFilterFields(&params.TenantScheduleID, &params.Status, &params.ExecutedAfter, &params.ExecutedBefore,
		&params.MinDuration, &params.MaxDuration, &params.OnlySuccessful, &params.OnlyFailed, filter)
	return params
}

// applyExecFilterFields fills the shared filter columns from a ScheduleExecutionFilter,
// mirroring the GORM applyFilters predicates.
func applyExecFilterFields(
	tenantScheduleID *pgtype.UUID, status *pgtype.Text,
	executedAfter, executedBefore *pgtype.Timestamptz,
	minDuration, maxDuration *pgtype.Int4,
	onlySuccessful, onlyFailed *bool,
	filter *scheduling.ScheduleExecutionFilter,
) {
	if filter.TenantScheduleID != nil {
		*tenantScheduleID = idToPgUUID(*filter.TenantScheduleID)
	}
	if filter.Status != nil {
		*status = pgtype.Text{String: string(*filter.Status), Valid: true}
	}
	*executedAfter = pgTimestamptzFromTimePtr(filter.ExecutedAfter)
	*executedBefore = pgTimestamptzFromTimePtr(filter.ExecutedBefore)
	*minDuration = pgInt4FromIntPtr(filter.MinDuration)
	*maxDuration = pgInt4FromIntPtr(filter.MaxDuration)
	*onlySuccessful = filter.OnlySuccessful
	*onlyFailed = filter.OnlyFailed
}
