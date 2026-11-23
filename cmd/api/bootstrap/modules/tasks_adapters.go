package modules

import (
	"context"
	"time"

	reportingServices "maagi/internal/modules/reporting/application/services"
	tasksServices "maagi/internal/modules/tasks/application/services"
	tasksDomain "maagi/internal/modules/tasks/domain"
	"maagi/internal/shared/domain"
)

// tasks_adapters.go — Home Phase 4 My Work bootstrap adapter.
//
// Wraps a real tasks-module service to satisfy reportingServices' narrow,
// consumer-owned TasksReader port. Lives here (not in the tasks or reporting
// module) precisely so neither module ever imports another module's /domain —
// mirroring my_work_adapters.go / kpi_adapters.go (Phase 2/3 precedent). The
// River-sweep-specific adapters (tenant timezone, tenant lister, notifier)
// live in tasks_river_adapters.go.

// tasksReaderAdapter wraps tasksServices.TaskService to satisfy
// reportingServices.TasksReader for My Work's owner-decision/collection/
// move-in-out/dispute "my files" counts and their KPI-strip contribution.
type tasksReaderAdapter struct {
	svc *tasksServices.TaskService
}

func newTasksReaderAdapter(svc *tasksServices.TaskService) reportingServices.TasksReader {
	return &tasksReaderAdapter{svc: svc}
}

// newWorkItemTasksReader exposes the same adapter as the unified-queue
// open-tasks item source (my_work_items_service.go). Same instance type —
// tasksReaderAdapter satisfies both the count port and the item port.
func newWorkItemTasksReader(svc *tasksServices.TaskService) reportingServices.WorkItemTasksReader {
	return &tasksReaderAdapter{svc: svc}
}

// myWorkTaskFetchLimit bounds one My Work read's task scan per user — generous
// for a single person's day/week workload.
const myWorkTaskFetchLimit = 500

func (a *tasksReaderAdapter) GetMyDayTaskCounts(ctx context.Context, tenantID, userID domain.ID) (*reportingServices.TaskCounts, error) {
	tasks, _, err := a.svc.ListTasks(ctx, tasksDomain.TaskFilter{
		TenantID:       tenantID,
		AssigneeUserID: &userID,
		Statuses:       []tasksDomain.TaskStatus{tasksDomain.TaskStatusOpen, tasksDomain.TaskStatusInProgress},
		Limit:          myWorkTaskFetchLimit,
	})
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	endOfDay := startOfDay.AddDate(0, 0, 1)
	endOfWeek := startOfDay.AddDate(0, 0, 7)

	counts := &reportingServices.TaskCounts{}
	for _, task := range tasks {
		if task.IsOverdue(now) {
			counts.Overdue++
		}
		if task.DueAt == nil {
			continue
		}
		due := task.DueAt.UTC()
		if !due.Before(startOfDay) && due.Before(endOfDay) {
			counts.DueToday++
		}
		if !due.Before(startOfDay) && due.Before(endOfWeek) {
			counts.DueThisWeek++
		}
	}
	return counts, nil
}

// ListOpenTasks returns the tenant's open/in-progress/snoozed tasks as
// normalized work items (unified My Work queue). Tenant-wide — the service
// applies the mine/agency/unassigned scope — so no assignee filter here.
func (a *tasksReaderAdapter) ListOpenTasks(ctx context.Context, tenantID domain.ID, limit int) ([]reportingServices.WorkTaskItem, error) {
	tasks, _, err := a.svc.ListTasks(ctx, tasksDomain.TaskFilter{
		TenantID: tenantID,
		Statuses: []tasksDomain.TaskStatus{
			tasksDomain.TaskStatusOpen, tasksDomain.TaskStatusInProgress, tasksDomain.TaskStatusSnoozed,
		},
		Limit: limit,
	})
	if err != nil {
		return nil, err
	}
	items := make([]reportingServices.WorkTaskItem, 0, len(tasks))
	for _, task := range tasks {
		if task == nil {
			continue
		}
		assignee := ""
		if task.AssigneeUserID != nil {
			assignee = task.AssigneeUserID.String()
		}
		items = append(items, reportingServices.WorkTaskItem{
			ID:             task.ID.String(),
			Title:          task.Title,
			Subtitle:       task.Description,
			Category:       string(task.Category),
			Status:         string(task.Status),
			Priority:       string(task.Priority),
			AssigneeUserID: assignee,
			DueAt:          task.DueAt,
		})
	}
	return items, nil
}

func (a *tasksReaderAdapter) GetMyFilesByCategory(ctx context.Context, tenantID, userID domain.ID) (*reportingServices.TaskCategoryCounts, error) {
	tasks, _, err := a.svc.ListTasks(ctx, tasksDomain.TaskFilter{
		TenantID:       tenantID,
		AssigneeUserID: &userID,
		Statuses:       []tasksDomain.TaskStatus{tasksDomain.TaskStatusOpen, tasksDomain.TaskStatusInProgress},
		Limit:          myWorkTaskFetchLimit,
	})
	if err != nil {
		return nil, err
	}

	counts := &reportingServices.TaskCategoryCounts{}
	for _, task := range tasks {
		switch task.Category {
		case tasksDomain.TaskCategoryOwnerDecision:
			counts.OwnerDecisions++
		case tasksDomain.TaskCategoryCollection:
			counts.Collection++
		case tasksDomain.TaskCategoryMoveInOut:
			counts.MoveInOut++
		case tasksDomain.TaskCategoryDispute:
			counts.Disputes++
		}
	}
	return counts, nil
}
