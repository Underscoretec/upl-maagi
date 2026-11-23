// Package services implements the tasks module's application layer.
package services

import (
	"context"
	"time"

	"maagi/internal/modules/tasks/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// TaskService is the tasks module's application service: create/read/list
// plus the lifecycle actions (assign/reassign/start/complete/snooze/cancel),
// all tenant-scoped.
type TaskService struct {
	repo   domain.TaskRepository
	logger sharedDomain.Logger
}

// NewTaskService constructs a TaskService.
func NewTaskService(repo domain.TaskRepository, logger sharedDomain.Logger) *TaskService {
	return &TaskService{repo: repo, logger: logger}
}

// CreateTaskRequest is the input for CreateTask.
type CreateTaskRequest struct {
	Category          domain.TaskCategory
	Title             string
	Description       string
	Priority          domain.TaskPriority
	AssigneeUserID    *sharedDomain.ID
	RelatedEntityType string
	RelatedEntityID   *sharedDomain.ID
	DueAt             *time.Time
}

// CreateTask creates a new task for tenantID, attributed to createdBy.
func (s *TaskService) CreateTask(ctx context.Context, tenantID, createdBy sharedDomain.ID, req CreateTaskRequest) (*domain.Task, error) {
	task, err := domain.NewTask(
		tenantID, createdBy,
		req.Category, req.Title, req.Description, req.Priority,
		req.AssigneeUserID, req.RelatedEntityType, req.RelatedEntityID, req.DueAt,
	)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Create(ctx, task); err != nil {
		return nil, err
	}
	return task, nil
}

// GetTask retrieves a single task, tenant-scoped.
func (s *TaskService) GetTask(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Task, error) {
	return s.repo.FindByID(ctx, id, tenantID)
}

// ListTasks lists tasks matching filter (TenantID must be set by the caller).
func (s *TaskService) ListTasks(ctx context.Context, filter domain.TaskFilter) ([]*domain.Task, int64, error) {
	return s.repo.List(ctx, filter)
}

// --- lifecycle actions -------------------------------------------------------

// Assign sets the task's assignee.
func (s *TaskService) Assign(ctx context.Context, id, tenantID, assigneeUserID, by sharedDomain.ID) (*domain.Task, error) {
	task, err := s.repo.FindByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	if err := task.Assign(assigneeUserID, by); err != nil {
		return nil, err
	}
	if err := s.repo.Update(ctx, task); err != nil {
		return nil, err
	}
	return task, nil
}

// Reassign moves the task to a new assignee (requires a prior assignee).
func (s *TaskService) Reassign(ctx context.Context, id, tenantID, assigneeUserID, by sharedDomain.ID) (*domain.Task, error) {
	task, err := s.repo.FindByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	if err := task.Reassign(assigneeUserID, by); err != nil {
		return nil, err
	}
	if err := s.repo.Update(ctx, task); err != nil {
		return nil, err
	}
	return task, nil
}

// Start transitions the task to in_progress.
func (s *TaskService) Start(ctx context.Context, id, tenantID, by sharedDomain.ID) (*domain.Task, error) {
	task, err := s.repo.FindByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	if err := task.Start(by); err != nil {
		return nil, err
	}
	if err := s.repo.Update(ctx, task); err != nil {
		return nil, err
	}
	return task, nil
}

// Complete marks the task done.
func (s *TaskService) Complete(ctx context.Context, id, tenantID, by sharedDomain.ID) (*domain.Task, error) {
	task, err := s.repo.FindByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	if err := task.Complete(by); err != nil {
		return nil, err
	}
	if err := s.repo.Update(ctx, task); err != nil {
		return nil, err
	}
	return task, nil
}

// Snooze parks the task until a future UTC instant.
func (s *TaskService) Snooze(ctx context.Context, id, tenantID sharedDomain.ID, until time.Time, by sharedDomain.ID) (*domain.Task, error) {
	task, err := s.repo.FindByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	if err := task.Snooze(until, by); err != nil {
		return nil, err
	}
	if err := s.repo.Update(ctx, task); err != nil {
		return nil, err
	}
	return task, nil
}

// Cancel terminates the task without completing it.
func (s *TaskService) Cancel(ctx context.Context, id, tenantID sharedDomain.ID, reason string, by sharedDomain.ID) (*domain.Task, error) {
	task, err := s.repo.FindByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	if err := task.Cancel(reason, by); err != nil {
		return nil, err
	}
	if err := s.repo.Update(ctx, task); err != nil {
		return nil, err
	}
	return task, nil
}

// --- My Day -------------------------------------------------------------

// MyDayResponse groups a user's actionable tasks into URGENT (elevated priority
// — High or Critical, not done/cancelled) and TODAY (due within the current UTC calendar
// day, not done/cancelled) — a plain UTC-instant grouping. Per-tenant-timezone
// "due today" bucketing is a River-sweep-only concern (reminders/overdue
// sweeps), not this interactive read (see infrastructure/jobs).
type MyDayResponse struct {
	Urgent []*domain.Task `json:"urgent"`
	Today  []*domain.Task `json:"today"`
}

// myDayFetchLimit caps how many open/in-progress tasks MyDay scans per user
// before grouping — generous enough for one person's daily workload.
const myDayFetchLimit = 200

// MyDay returns userID's actionable tasks (assigned, not done/cancelled),
// grouped into Urgent and Today per the proposal's "my day" requirement.
// A task can appear in both groups (urgent AND due today).
func (s *TaskService) MyDay(ctx context.Context, tenantID, userID sharedDomain.ID) (*MyDayResponse, error) {
	now := time.Now().UTC()
	tasks, _, err := s.repo.List(ctx, domain.TaskFilter{
		TenantID:       tenantID,
		AssigneeUserID: &userID,
		Statuses:       []domain.TaskStatus{domain.TaskStatusOpen, domain.TaskStatusInProgress},
		Limit:          myDayFetchLimit,
	})
	if err != nil {
		return nil, err
	}

	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	endOfDay := startOfDay.AddDate(0, 0, 1)

	resp := &MyDayResponse{Urgent: []*domain.Task{}, Today: []*domain.Task{}}
	for _, t := range tasks {
		if t.Priority.IsElevated() {
			resp.Urgent = append(resp.Urgent, t)
		}
		if t.DueAt != nil {
			due := t.DueAt.UTC()
			if !due.Before(startOfDay) && due.Before(endOfDay) {
				resp.Today = append(resp.Today, t)
			}
		}
	}
	return resp, nil
}
