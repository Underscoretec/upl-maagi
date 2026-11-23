package modules

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	notificationServices "maagi/internal/modules/notifications/application/services"
	tasksServices "maagi/internal/modules/tasks/application/services"
	tasksDomain "maagi/internal/modules/tasks/domain"
	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// tasks_river_adapters.go — Home Phase 4's River reminder/overdue sweep
// bootstrap adapters (tasks_river.go's wiring). Split from tasks_adapters.go
// (the My Work adapter) so the distinct River-scheduling concern lives in its
// own file/commit.

// ---------------------------------------------------------------------------
// TenantTimezoneReader — tenant.TenantRepository
// ---------------------------------------------------------------------------

// tenantTimezoneAdapter wraps tenantDomain.TenantRepository to satisfy
// tasksServices.TenantTimezoneReader — the River sweep's sole timezone source.
type tenantTimezoneAdapter struct {
	repo tenantDomain.TenantRepository
}

func newTenantTimezoneAdapter(repo tenantDomain.TenantRepository) tasksServices.TenantTimezoneReader {
	return &tenantTimezoneAdapter{repo: repo}
}

func (a *tenantTimezoneAdapter) GetTenantTimezone(ctx context.Context, tenantID domain.ID) (string, error) {
	t, err := a.repo.FindByID(ctx, tenantID)
	if err != nil {
		return "UTC", err
	}
	if t == nil || t.Settings.Timezone == "" {
		return "UTC", nil
	}
	return t.Settings.Timezone, nil
}

// ---------------------------------------------------------------------------
// TenantLister — cross-tenant enumeration via the existing SECURITY DEFINER
// function (reused, not duplicated — same function the financial rolling
// invoice generator sweep enumerates tenants with).
// ---------------------------------------------------------------------------

// tasksTenantListerAdapter enumerates operational tenant IDs for the tasks
// reminder/overdue sweep via tenant.list_tenants_for_workflow_reconciler().
type tasksTenantListerAdapter struct {
	pool *pgxpool.Pool
}

func newTasksTenantListerAdapter(pool *pgxpool.Pool) tasksServices.TenantLister {
	return &tasksTenantListerAdapter{pool: pool}
}

func (a *tasksTenantListerAdapter) ListActiveTenantIDs(ctx context.Context) ([]domain.ID, error) {
	var ids []domain.ID
	err := database.RunInSystemTx(ctx, a.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`SELECT id::text FROM tenant.list_tenants_for_workflow_reconciler()
			 WHERE status NOT IN ('suspended', 'deleted', 'cancelled', 'archived')`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var s string
			if err := rows.Scan(&s); err != nil {
				return err
			}
			if id, perr := domain.ParseID(s); perr == nil {
				ids = append(ids, id)
			}
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("list active tenant ids: %w", err)
	}
	return ids, nil
}

// ---------------------------------------------------------------------------
// TaskNotifier — notifications.NotificationService
// ---------------------------------------------------------------------------

// taskNotifierAdapter wraps notificationServices.NotificationService to
// satisfy tasksServices.TaskNotifier for the River reminder/overdue sweep.
type taskNotifierAdapter struct {
	svc *notificationServices.NotificationService
}

func newTaskNotifierAdapter(svc *notificationServices.NotificationService) tasksServices.TaskNotifier {
	return &taskNotifierAdapter{svc: svc}
}

func (a *taskNotifierAdapter) NotifyReminder(ctx context.Context, tenantID, recipientUserID domain.ID, task *tasksDomain.Task) error {
	_, err := a.svc.SendNotification(ctx, notificationServices.SendNotificationRequest{
		Type:        "task_reminder",
		Channel:     "in_app",
		Priority:    "medium",
		Title:       "Task due today",
		Message:     fmt.Sprintf("\"%s\" is due today.", task.Title),
		RecipientID: recipientUserID,
		TenantID:    tenantID,
		SenderID:    recipientUserID,
		ContextType: "task",
		ContextID:   task.ID,
	})
	return err
}

func (a *taskNotifierAdapter) NotifyOverdue(ctx context.Context, tenantID, recipientUserID domain.ID, task *tasksDomain.Task) error {
	_, err := a.svc.SendNotification(ctx, notificationServices.SendNotificationRequest{
		Type:        "task_overdue",
		Channel:     "in_app",
		Priority:    "high",
		Title:       "Task overdue",
		Message:     fmt.Sprintf("\"%s\" is overdue.", task.Title),
		RecipientID: recipientUserID,
		TenantID:    tenantID,
		SenderID:    recipientUserID,
		ContextType: "task",
		ContextID:   task.ID,
	})
	return err
}
