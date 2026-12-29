package services

import (
	"context"
	"testing"
	"time"

	"maagi/internal/modules/tasks/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// fakeTaskRepository is an in-memory domain.TaskRepository for TaskService
// unit tests — table-driven, no database.
type fakeTaskRepository struct {
	tasks map[string]*domain.Task
}

func newFakeTaskRepository() *fakeTaskRepository {
	return &fakeTaskRepository{tasks: map[string]*domain.Task{}}
}

func (f *fakeTaskRepository) Create(_ context.Context, task *domain.Task) error {
	f.tasks[task.ID.String()] = task
	return nil
}

func (f *fakeTaskRepository) Update(_ context.Context, task *domain.Task) error {
	if _, ok := f.tasks[task.ID.String()]; !ok {
		return domain.ErrTaskNotFound
	}
	f.tasks[task.ID.String()] = task
	return nil
}

func (f *fakeTaskRepository) FindByID(_ context.Context, id, tenantID sharedDomain.ID) (*domain.Task, error) {
	t, ok := f.tasks[id.String()]
	if !ok || t.TenantID != tenantID {
		return nil, domain.ErrTaskNotFound
	}
	return t, nil
}

func (f *fakeTaskRepository) ListOpenBySource(_ context.Context, tenantID sharedDomain.ID, source string) ([]*domain.Task, error) {
	var out []*domain.Task
	for _, t := range f.tasks {
		if t.TenantID == tenantID && t.Source == source && !t.Status.IsTerminal() {
			out = append(out, t)
		}
	}
	return out, nil
}

func (f *fakeTaskRepository) List(_ context.Context, filter domain.TaskFilter) ([]*domain.Task, int64, error) {
	var out []*domain.Task
	for _, t := range f.tasks {
		if t.TenantID != filter.TenantID {
			continue
		}
		if filter.AssigneeUserID != nil && (t.AssigneeUserID == nil || *t.AssigneeUserID != *filter.AssigneeUserID) {
			continue
		}
		if len(filter.Statuses) > 0 && !containsStatus(filter.Statuses, t.Status) {
			continue
		}
		if len(filter.Categories) > 0 && !containsCategory(filter.Categories, t.Category) {
			continue
		}
		if filter.OverdueAsOf != nil && !t.IsOverdue(*filter.OverdueAsOf) {
			continue
		}
		if filter.ReminderPending && t.ReminderSentAt != nil {
			continue
		}
		if filter.OverdueNotificationPending && t.OverdueNotifiedAt != nil {
			continue
		}
		if filter.DueAfter != nil && (t.DueAt == nil || t.DueAt.Before(*filter.DueAfter)) {
			continue
		}
		if filter.DueBefore != nil && (t.DueAt == nil || !t.DueAt.Before(*filter.DueBefore)) {
			continue
		}
		out = append(out, t)
	}
	return out, int64(len(out)), nil
}

func (f *fakeTaskRepository) MarkReminderSent(_ context.Context, id, _ sharedDomain.ID, at time.Time) error {
	t, ok := f.tasks[id.String()]
	if !ok {
		return domain.ErrTaskNotFound
	}
	t.ReminderSentAt = &at
	return nil
}

func (f *fakeTaskRepository) MarkOverdueNotified(_ context.Context, id, _ sharedDomain.ID, at time.Time) error {
	t, ok := f.tasks[id.String()]
	if !ok {
		return domain.ErrTaskNotFound
	}
	t.OverdueNotifiedAt = &at
	return nil
}

func containsStatus(list []domain.TaskStatus, s domain.TaskStatus) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func containsCategory(list []domain.TaskCategory, c domain.TaskCategory) bool {
	for _, v := range list {
		if v == c {
			return true
		}
	}
	return false
}

func TestTaskService_CreateAndGet(t *testing.T) {
	repo := newFakeTaskRepository()
	svc := NewTaskService(repo, nil)
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	task, err := svc.CreateTask(context.Background(), tenantID, createdBy, CreateTaskRequest{
		Category: domain.TaskCategoryCollection,
		Title:    "Follow up on overdue rent",
		Priority: domain.TaskPriorityCritical,
	})
	if err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}
	if task.Status != domain.TaskStatusOpen {
		t.Errorf("Status = %v, want open", task.Status)
	}

	got, err := svc.GetTask(context.Background(), task.ID, tenantID)
	if err != nil {
		t.Fatalf("GetTask() error = %v", err)
	}
	if got.ID != task.ID {
		t.Errorf("GetTask() returned wrong task")
	}

	// Wrong tenant -> not found.
	if _, err := svc.GetTask(context.Background(), task.ID, sharedDomain.NewID()); err != domain.ErrTaskNotFound {
		t.Errorf("GetTask(wrong tenant) error = %v, want ErrTaskNotFound", err)
	}
}

func TestTaskService_Actions(t *testing.T) {
	repo := newFakeTaskRepository()
	svc := NewTaskService(repo, nil)
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	assignee := sharedDomain.NewID()

	task, err := svc.CreateTask(context.Background(), tenantID, createdBy, CreateTaskRequest{
		Category: domain.TaskCategoryOwnerDecision,
		Title:    "Approve owner statement",
	})
	if err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}

	if _, err := svc.Assign(context.Background(), task.ID, tenantID, assignee, createdBy); err != nil {
		t.Fatalf("Assign() error = %v", err)
	}
	if _, err := svc.Start(context.Background(), task.ID, tenantID, assignee); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	done, err := svc.Complete(context.Background(), task.ID, tenantID, assignee)
	if err != nil {
		t.Fatalf("Complete() error = %v", err)
	}
	if done.Status != domain.TaskStatusDone {
		t.Errorf("Status = %v, want done", done.Status)
	}

	// Further actions on a terminal task fail.
	if _, err := svc.Start(context.Background(), task.ID, tenantID, assignee); err != domain.ErrInvalidTransition {
		t.Errorf("Start(done) error = %v, want ErrInvalidTransition", err)
	}
}

func TestTaskService_MyDay(t *testing.T) {
	repo := newFakeTaskRepository()
	svc := NewTaskService(repo, nil)
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	now := time.Now().UTC()
	// Pin to noon UTC *today* so the task always lands in MyDay's [startOfDay,
	// endOfDay) window regardless of when the suite runs. Previously `now.Add(2h)`
	// spilled into tomorrow when run in the last 2h of the UTC day, making this a
	// time-of-day-dependent flake.
	dueToday := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, time.UTC)
	dueNextWeek := now.AddDate(0, 0, 7)

	mk := func(priority domain.TaskPriority, due *time.Time) *domain.Task {
		task, err := svc.CreateTask(context.Background(), tenantID, createdBy, CreateTaskRequest{
			Category:       domain.TaskCategoryGeneral,
			Title:          "task",
			Priority:       priority,
			AssigneeUserID: &userID,
			DueAt:          due,
		})
		if err != nil {
			t.Fatalf("CreateTask() error = %v", err)
		}
		return task
	}

	urgentNoDue := mk(domain.TaskPriorityCritical, nil)
	normalDueToday := mk(domain.TaskPriorityMedium, &dueToday)
	normalDueLater := mk(domain.TaskPriorityMedium, &dueNextWeek)
	urgentDueToday := mk(domain.TaskPriorityCritical, &dueToday)

	resp, err := svc.MyDay(context.Background(), tenantID, userID)
	if err != nil {
		t.Fatalf("MyDay() error = %v", err)
	}

	urgentIDs := map[string]bool{}
	for _, task := range resp.Urgent {
		urgentIDs[task.ID.String()] = true
	}
	if !urgentIDs[urgentNoDue.ID.String()] {
		t.Error("expected urgentNoDue in Urgent group")
	}
	if !urgentIDs[urgentDueToday.ID.String()] {
		t.Error("expected urgentDueToday in Urgent group")
	}
	if urgentIDs[normalDueToday.ID.String()] {
		t.Error("normalDueToday should not be in Urgent group")
	}

	todayIDs := map[string]bool{}
	for _, task := range resp.Today {
		todayIDs[task.ID.String()] = true
	}
	if !todayIDs[normalDueToday.ID.String()] {
		t.Error("expected normalDueToday in Today group")
	}
	if !todayIDs[urgentDueToday.ID.String()] {
		t.Error("expected urgentDueToday in Today group (appears in both groups)")
	}
	if todayIDs[normalDueLater.ID.String()] {
		t.Error("normalDueLater should not be in Today group")
	}
}
