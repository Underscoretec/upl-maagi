package domain

import (
	"context"
	"time"

	"maagi/internal/shared/domain"
)

// TaskFilter is the tenant-scoped, variable filter for ListTasks. Zero-value
// fields are omitted from the WHERE clause (no filter on that dimension).
type TaskFilter struct {
	TenantID domain.ID

	AssigneeUserID *domain.ID
	// Unassigned, when true, restricts to tasks with assignee_user_id IS NULL —
	// the agency's unclaimed queue. Ignored when AssigneeUserID is set.
	Unassigned bool
	Statuses   []TaskStatus
	Categories []TaskCategory
	Priority   *TaskPriority

	DueBefore *time.Time
	DueAfter  *time.Time

	// OverdueAsOf, when set, restricts to open/in_progress tasks whose DueAt is
	// before this instant (a plain UTC-instant comparison — see Task.IsOverdue).
	OverdueAsOf *time.Time

	// ReminderPending, when true, restricts to tasks with ReminderSentAt IS NULL
	// (used by the River due-soon sweep so a reminder fires at most once).
	ReminderPending bool
	// OverdueNotificationPending, when true, restricts to tasks with
	// OverdueNotifiedAt IS NULL (used by the River overdue sweep).
	OverdueNotificationPending bool

	RelatedEntityType string
	RelatedEntityID   *domain.ID

	// Source keeps the tasks a module opened ("tax"); SourceKeyPrefix narrows to keys starting with it.
	Source          string
	SourceKeyPrefix string

	Limit  int
	Offset int
}

// TaskRepository is the tasks module's persistence port.
type TaskRepository interface {
	Create(ctx context.Context, task *Task) error
	Update(ctx context.Context, task *Task) error
	FindByID(ctx context.Context, id, tenantID domain.ID) (*Task, error)
	List(ctx context.Context, filter TaskFilter) ([]*Task, int64, error)
	// ListOpenBySource returns the tasks a source module holds open (not done or cancelled).
	ListOpenBySource(ctx context.Context, tenantID domain.ID, source string) ([]*Task, error)

	// MarkReminderSent/MarkOverdueNotified are narrow, idempotency-marker
	// writes used by the River reminder/overdue sweep (infrastructure/jobs) —
	// they do not go through the full Update/lifecycle path since they change
	// no business state.
	MarkReminderSent(ctx context.Context, id, tenantID domain.ID, at time.Time) error
	MarkOverdueNotified(ctx context.Context, id, tenantID domain.ID, at time.Time) error
}
