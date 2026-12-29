// Package repositories is the tasks module's sqlc/pgx persistence
// implementation. No GORM — this module is net-new (Home Phase 4) and adopts
// the documents-module template (infrastructure/sqlc/querier.go +
// database.InTenantTx) directly, skipping the GORM-exit migration entirely.
package repositories

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/tasks/domain"
	taskssqlc "maagi/internal/modules/tasks/infrastructure/sqlc"
	tasksdb "maagi/internal/modules/tasks/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

type taskRepository struct {
	pool   *pgxpool.Pool
	logger sharedDomain.Logger
}

// NewTaskRepository creates a new task repository over the pgx pool.
func NewTaskRepository(pool *pgxpool.Pool, logger sharedDomain.Logger) domain.TaskRepository {
	return &taskRepository{pool: pool, logger: logger}
}

// Create persists a new task.
func (r *taskRepository) Create(ctx context.Context, task *domain.Task) error {
	role := database.UserRoleFromContext(ctx)
	err := database.InTenantTx(ctx, r.pool, task.TenantID.String(), role,
		func(ctx context.Context, tx pgx.Tx) error {
			return taskssqlc.NewQuerier(tx).CreateTask(ctx, taskToCreateParams(task))
		})
	if err != nil {
		return fmt.Errorf("failed to create task: %w", err)
	}
	return nil
}

// Update persists changes to an existing task.
func (r *taskRepository) Update(ctx context.Context, task *domain.Task) error {
	role := database.UserRoleFromContext(ctx)
	var rows int64
	err := database.InTenantTx(ctx, r.pool, task.TenantID.String(), role,
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := taskssqlc.NewQuerier(tx).UpdateTask(ctx, taskToUpdateParams(task))
			rows = n
			return err
		})
	if err != nil {
		return fmt.Errorf("failed to update task: %w", err)
	}
	if rows == 0 {
		return domain.ErrTaskNotFound
	}
	return nil
}

// FindByID retrieves a task by ID, tenant-scoped.
func (r *taskRepository) FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Task, error) {
	role := database.UserRoleFromContext(ctx)
	var task *domain.Task
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := taskssqlc.NewQuerier(tx).GetTaskByID(ctx, tasksdb.GetTaskByIDParams{
				ID:       idToPgUUID(id),
				TenantID: idToPgUUID(tenantID),
			})
			if err != nil {
				return err
			}
			task = taskRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrTaskNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find task: %w", err)
	}
	return task, nil
}

// MarkReminderSent records that a due-soon reminder has been sent for id.
func (r *taskRepository) MarkReminderSent(ctx context.Context, id, tenantID sharedDomain.ID, at time.Time) error {
	role := database.UserRoleFromContext(ctx)
	var rows int64
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role,
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := taskssqlc.NewQuerier(tx).MarkTaskReminderSent(ctx, tasksdb.MarkTaskReminderSentParams{
				ID:             idToPgUUID(id),
				TenantID:       idToPgUUID(tenantID),
				ReminderSentAt: pgTimestamptz(at),
			})
			rows = n
			return err
		})
	if err != nil {
		return fmt.Errorf("failed to mark task reminder sent: %w", err)
	}
	if rows == 0 {
		return domain.ErrTaskNotFound
	}
	return nil
}

// MarkOverdueNotified records that an overdue notification has been sent for id.
func (r *taskRepository) MarkOverdueNotified(ctx context.Context, id, tenantID sharedDomain.ID, at time.Time) error {
	role := database.UserRoleFromContext(ctx)
	var rows int64
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role,
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := taskssqlc.NewQuerier(tx).MarkTaskOverdueNotified(ctx, tasksdb.MarkTaskOverdueNotifiedParams{
				ID:                idToPgUUID(id),
				TenantID:          idToPgUUID(tenantID),
				OverdueNotifiedAt: pgTimestamptz(at),
			})
			rows = n
			return err
		})
	if err != nil {
		return fmt.Errorf("failed to mark task overdue notified: %w", err)
	}
	if rows == 0 {
		return domain.ErrTaskNotFound
	}
	return nil
}

// ListOpenBySource returns the tasks a source module holds open (not done or cancelled).
func (r *taskRepository) ListOpenBySource(ctx context.Context, tenantID sharedDomain.ID, source string) ([]*domain.Task, error) {
	role := database.UserRoleFromContext(ctx)
	var out []*domain.Task
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := taskssqlc.NewQuerier(tx).ListOpenSourcedTasks(ctx, tasksdb.ListOpenSourcedTasksParams{
				TenantID: idToPgUUID(tenantID),
				Source:   pgText(source),
			})
			if err != nil {
				return err
			}
			out = make([]*domain.Task, 0, len(rows))
			for _, row := range rows {
				out = append(out, taskRowToDomain(row))
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to list sourced tasks: %w", err)
	}
	return out, nil
}

// taskSortColumn is the single sort key List uses — due_at (NULLS LAST),
// newest-created secondary — matching the "My Day" access pattern (soonest
// due first). No user-controlled sort_by input exists yet, unlike documents'
// List, so no column whitelist is needed here.
const taskListOrderBy = "due_at ASC NULLS LAST, created_at DESC"

// List retrieves tasks with filtering and pagination.
func (r *taskRepository) List(ctx context.Context, filter domain.TaskFilter) ([]*domain.Task, int64, error) {
	where, args := buildTaskFilter(filter)

	listSQL := "SELECT * FROM task.tasks " + where + " ORDER BY " + taskListOrderBy
	if filter.Limit > 0 {
		args = append(args, filter.Limit)
		listSQL += fmt.Sprintf(" LIMIT $%d", len(args))
	}
	if filter.Offset > 0 {
		args = append(args, filter.Offset)
		listSQL += fmt.Sprintf(" OFFSET $%d", len(args))
	}
	countSQL := "SELECT COUNT(*) FROM task.tasks " + where

	role := database.UserRoleFromContext(ctx)
	var tasks []*domain.Task
	var total int64
	err := database.InTenantTx(ctx, r.pool, filter.TenantID.String(), role,
		func(ctx context.Context, tx pgx.Tx) error {
			countArgs := args
			if filter.Limit > 0 {
				countArgs = countArgs[:len(countArgs)-1]
			}
			if filter.Offset > 0 {
				countArgs = countArgs[:len(countArgs)-1]
			}
			if err := tx.QueryRow(ctx, countSQL, countArgs...).Scan(&total); err != nil {
				return err
			}
			rows, err := tx.Query(ctx, listSQL, args...)
			if err != nil {
				return err
			}
			models, err := pgx.CollectRows(rows, pgx.RowToStructByPos[tasksdb.TaskTask])
			if err != nil {
				return err
			}
			tasks = make([]*domain.Task, len(models))
			for i := range models {
				tasks[i] = taskRowToDomain(models[i])
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list tasks: %w", err)
	}
	return tasks, total, nil
}

// buildTaskFilter builds the shared WHERE clause + args for List/Count.
func buildTaskFilter(filter domain.TaskFilter) (string, []any) {
	args := []any{idToPgUUID(filter.TenantID)}
	where := "WHERE tenant_id = $1"
	add := func(clause string, val any) {
		args = append(args, val)
		where += fmt.Sprintf(" AND "+clause, len(args))
	}

	if filter.AssigneeUserID != nil {
		add("assignee_user_id = $%d", idToPgUUID(*filter.AssigneeUserID))
	} else if filter.Unassigned {
		where += " AND assignee_user_id IS NULL"
	}
	if len(filter.Statuses) > 0 {
		placeholders := make([]string, len(filter.Statuses))
		for i, s := range filter.Statuses {
			args = append(args, string(s))
			placeholders[i] = fmt.Sprintf("$%d", len(args))
		}
		where += " AND status IN (" + strings.Join(placeholders, ",") + ")"
	}
	if len(filter.Categories) > 0 {
		placeholders := make([]string, len(filter.Categories))
		for i, c := range filter.Categories {
			args = append(args, string(c))
			placeholders[i] = fmt.Sprintf("$%d", len(args))
		}
		where += " AND category IN (" + strings.Join(placeholders, ",") + ")"
	}
	if filter.Priority != nil {
		add("priority = $%d", string(*filter.Priority))
	}
	if filter.DueBefore != nil {
		add("due_at < $%d", filter.DueBefore.UTC())
	}
	if filter.DueAfter != nil {
		add("due_at >= $%d", filter.DueAfter.UTC())
	}
	if filter.OverdueAsOf != nil {
		add("due_at < $%d", filter.OverdueAsOf.UTC())
		where += " AND status IN ('open','in_progress')"
	}
	if filter.ReminderPending {
		where += " AND reminder_sent_at IS NULL"
	}
	if filter.OverdueNotificationPending {
		where += " AND overdue_notified_at IS NULL"
	}
	if filter.RelatedEntityType != "" {
		add("related_entity_type = $%d", filter.RelatedEntityType)
	}
	if filter.RelatedEntityID != nil {
		add("related_entity_id = $%d", idToPgUUID(*filter.RelatedEntityID))
	}
	if filter.Source != "" {
		add("source = $%d", filter.Source)
	}
	if filter.SourceKeyPrefix != "" {
		add("starts_with(source_key, $%d)", filter.SourceKeyPrefix)
	}
	return where, args
}

// --- mapping ----------------------------------------------------------------

func taskToCreateParams(t *domain.Task) tasksdb.CreateTaskParams {
	return tasksdb.CreateTaskParams{
		ID:                idToPgUUID(t.ID),
		TenantID:          idToPgUUID(t.TenantID),
		AssigneeUserID:    idPtrToPgUUID(t.AssigneeUserID),
		Category:          string(t.Category),
		Title:             t.Title,
		Description:       pgText(t.Description),
		RelatedEntityType: pgText(t.RelatedEntityType),
		RelatedEntityID:   idPtrToPgUUID(t.RelatedEntityID),
		Status:            string(t.Status),
		Priority:          string(t.Priority),
		DueAt:             pgTimestamptzFromPtr(t.DueAt),
		SnoozedUntil:      pgTimestamptzFromPtr(t.SnoozedUntil),
		CompletedAt:       pgTimestamptzFromPtr(t.CompletedAt),
		ReminderSentAt:    pgTimestamptzFromPtr(t.ReminderSentAt),
		OverdueNotifiedAt: pgTimestamptzFromPtr(t.OverdueNotifiedAt),
		CreatedAt:         pgTimestamptz(t.CreatedAt),
		UpdatedAt:         pgTimestamptz(t.UpdatedAt),
		CreatedBy:         idToPgUUID(t.CreatedBy),
		UpdatedBy:         idToPgUUID(t.UpdatedBy),
		Source:            pgText(t.Source),
		SourceKey:         pgText(t.SourceKey),
		SourceParams:      sourceParamsJSON(t.SourceParams),
		TimeSpentMinutes:  pgInt4FromPtr(t.TimeSpentMinutes),
	}
}

func taskToUpdateParams(t *domain.Task) tasksdb.UpdateTaskParams {
	return tasksdb.UpdateTaskParams{
		ID:                idToPgUUID(t.ID),
		TenantID:          idToPgUUID(t.TenantID),
		AssigneeUserID:    idPtrToPgUUID(t.AssigneeUserID),
		Category:          string(t.Category),
		Title:             t.Title,
		Description:       pgText(t.Description),
		RelatedEntityType: pgText(t.RelatedEntityType),
		RelatedEntityID:   idPtrToPgUUID(t.RelatedEntityID),
		Status:            string(t.Status),
		Priority:          string(t.Priority),
		DueAt:             pgTimestamptzFromPtr(t.DueAt),
		SnoozedUntil:      pgTimestamptzFromPtr(t.SnoozedUntil),
		CompletedAt:       pgTimestamptzFromPtr(t.CompletedAt),
		ReminderSentAt:    pgTimestamptzFromPtr(t.ReminderSentAt),
		OverdueNotifiedAt: pgTimestamptzFromPtr(t.OverdueNotifiedAt),
		UpdatedAt:         pgTimestamptz(t.UpdatedAt),
		UpdatedBy:         idToPgUUID(t.UpdatedBy),
		SourceParams:      sourceParamsJSON(t.SourceParams),
		TimeSpentMinutes:  pgInt4FromPtr(t.TimeSpentMinutes),
	}
}

func taskRowToDomain(row tasksdb.TaskTask) *domain.Task {
	t := &domain.Task{
		AssigneeUserID:    pgUUIDToIDPtr(row.AssigneeUserID),
		Category:          domain.TaskCategory(row.Category),
		Title:             row.Title,
		Description:       textVal(row.Description),
		RelatedEntityType: textVal(row.RelatedEntityType),
		RelatedEntityID:   pgUUIDToIDPtr(row.RelatedEntityID),
		Status:            domain.TaskStatus(row.Status),
		Priority:          domain.TaskPriority(row.Priority),
		DueAt:             tstzToTimePtr(row.DueAt),
		SnoozedUntil:      tstzToTimePtr(row.SnoozedUntil),
		CompletedAt:       tstzToTimePtr(row.CompletedAt),
		ReminderSentAt:    tstzToTimePtr(row.ReminderSentAt),
		OverdueNotifiedAt: tstzToTimePtr(row.OverdueNotifiedAt),
		Source:            textVal(row.Source),
		SourceKey:         textVal(row.SourceKey),
		SourceParams:      sourceParamsMap(row.SourceParams),
		TimeSpentMinutes:  pgInt4ToPtr(row.TimeSpentMinutes),
	}
	t.ID = pgUUIDToID(row.ID)
	t.TenantID = pgUUIDToID(row.TenantID)
	t.CreatedAt = tstzToTime(row.CreatedAt)
	t.UpdatedAt = tstzToTime(row.UpdatedAt)
	t.CreatedBy = pgUUIDToID(row.CreatedBy)
	t.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	return t
}
