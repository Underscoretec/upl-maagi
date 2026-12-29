// Package domain holds the tasks module's aggregate: Task.
//
// tasks is a net-new, editable-from-day-one module (Phase 4 of
// docs/proposals/agency/home-and-leasing/home-and-leasing-consolidation-proposal.md
// §2/§6). It owns the "homeless" work-item types Home's "My Work" needs —
// owner_decision, collection, move_in_out, dispute, rental, general — as real
// work items with an assignee, a due date, and a status lifecycle. Maintenance
// keeps owning its own assignment (Task does NOT duplicate maintenance
// requests); My Work composes both via read-ports (see
// reporting/application/services/my_work_service.go's TasksReader).
package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// TaskCategory classifies a task by the kind of work it represents.
type TaskCategory string

const (
	TaskCategoryMaintenance   TaskCategory = "maintenance"
	TaskCategoryOwnerDecision TaskCategory = "owner_decision"
	TaskCategoryCollection    TaskCategory = "collection"
	TaskCategoryMoveInOut     TaskCategory = "move_in_out"
	TaskCategoryDispute       TaskCategory = "dispute"
	TaskCategoryRental        TaskCategory = "rental"
	TaskCategoryGeneral       TaskCategory = "general"
	// TaskCategoryTax is property tax work: tasks the tax module opens and closes (statement files, differences,
	// receipts, taxpayer accounts) and tasks agents add on a tax file or taxpayer.
	TaskCategoryTax TaskCategory = "tax"
)

// IsValid reports whether c is one of the known task categories.
func (c TaskCategory) IsValid() bool {
	switch c {
	case TaskCategoryMaintenance, TaskCategoryOwnerDecision, TaskCategoryCollection,
		TaskCategoryMoveInOut, TaskCategoryDispute, TaskCategoryRental, TaskCategoryGeneral, TaskCategoryTax:
		return true
	}
	return false
}

// TaskStatus is the task's lifecycle state.
type TaskStatus string

const (
	TaskStatusOpen       TaskStatus = "open"
	TaskStatusInProgress TaskStatus = "in_progress"
	TaskStatusDone       TaskStatus = "done"
	TaskStatusCancelled  TaskStatus = "cancelled"
	TaskStatusSnoozed    TaskStatus = "snoozed"
)

// IsValid reports whether s is one of the known task statuses.
func (s TaskStatus) IsValid() bool {
	switch s {
	case TaskStatusOpen, TaskStatusInProgress, TaskStatusDone, TaskStatusCancelled, TaskStatusSnoozed:
		return true
	}
	return false
}

// IsTerminal reports whether s is a terminal status — no further lifecycle
// transitions are permitted once a task reaches done or cancelled.
func (s TaskStatus) IsTerminal() bool {
	return s == TaskStatusDone || s == TaskStatusCancelled
}

// TaskPriority is the task's urgency band, low → critical (ascending).
type TaskPriority string

const (
	TaskPriorityLow      TaskPriority = "low"
	TaskPriorityMedium   TaskPriority = "medium"
	TaskPriorityHigh     TaskPriority = "high"
	TaskPriorityCritical TaskPriority = "critical"
)

// IsValid reports whether p is one of the known task priorities.
func (p TaskPriority) IsValid() bool {
	switch p {
	case TaskPriorityLow, TaskPriorityMedium, TaskPriorityHigh, TaskPriorityCritical:
		return true
	default:
		return false
	}
}

// IsElevated reports whether the priority is High or above — the band the
// "my day" attention group highlights.
func (p TaskPriority) IsElevated() bool {
	return p == TaskPriorityHigh || p == TaskPriorityCritical
}

// Task is the tasks module's aggregate root — one editable work item.
//
// Timestamps (DueAt, SnoozedUntil, CompletedAt, CreatedAt, UpdatedAt) are
// ALWAYS stored and carried as UTC timestamptz instants. Presentation to the
// viewer's local timezone is the frontend's job; the one place this module
// applies a timezone conversion is the River reminder/overdue sweep, which
// must reason in the tenant's IANA timezone to decide "due today" / reminder
// windows before converting back to a UTC instant (see
// infrastructure/jobs/tenant_timezone.go).
type Task struct {
	domain.AggregateRoot

	AssigneeUserID *domain.ID `json:"assignee_user_id,omitempty"`

	Category    TaskCategory `json:"category"`
	Title       string       `json:"title"`
	Description string       `json:"description,omitempty"`

	// RelatedEntityType/RelatedEntityID optionally point at the business
	// object this task is about (e.g. "lease", "owner_statement",
	// "maintenance_request"). Both are optional — a task can stand alone
	// (category "general").
	RelatedEntityType string     `json:"related_entity_type,omitempty"`
	RelatedEntityID   *domain.ID `json:"related_entity_id,omitempty"`

	Status   TaskStatus   `json:"status"`
	Priority TaskPriority `json:"priority"`

	DueAt        *time.Time `json:"due_at,omitempty"`
	SnoozedUntil *time.Time `json:"snoozed_until,omitempty"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`

	// ReminderSentAt/OverdueNotifiedAt are set by the River reminder/overdue
	// sweep (infrastructure/jobs) to make repeated sweep runs idempotent — each
	// notification fires at most once per due-soon/overdue occurrence. Not
	// mutated by any interactive lifecycle method.
	ReminderSentAt    *time.Time `json:"reminder_sent_at,omitempty"`
	OverdueNotifiedAt *time.Time `json:"overdue_notified_at,omitempty"`

	// Source is the module that opens and closes the task (for example "tax"); empty for a task people manage.
	// SourceKey says what the task is about (kind:record id), one open task per source and key. SourceParams are
	// the values the screens word the task with. See task_source.go.
	Source       string                 `json:"source,omitempty"`
	SourceKey    string                 `json:"source_key,omitempty"`
	SourceParams map[string]interface{} `json:"source_params,omitempty"`

	// TimeSpentMinutes is the time an agent spent on the task (optional).
	TimeSpentMinutes *int `json:"time_spent_minutes,omitempty"`
}

// NewTask constructs a new, validated Task in the "open" status.
func NewTask(
	tenantID, createdBy domain.ID,
	category TaskCategory,
	title, description string,
	priority TaskPriority,
	assigneeUserID *domain.ID,
	relatedEntityType string,
	relatedEntityID *domain.ID,
	dueAt *time.Time,
) (*Task, error) {
	if tenantID.IsEmpty() {
		return nil, ErrTenantIDRequired
	}
	if title == "" {
		return nil, ErrTitleRequired
	}
	if !category.IsValid() {
		return nil, ErrInvalidCategory
	}
	if priority == "" {
		priority = TaskPriorityMedium
	}
	if !priority.IsValid() {
		return nil, ErrInvalidPriority
	}

	t := &Task{
		AggregateRoot:     domain.NewAggregateRoot(domain.ID{}, tenantID, createdBy),
		AssigneeUserID:    assigneeUserID,
		Category:          category,
		Title:             title,
		Description:       description,
		RelatedEntityType: relatedEntityType,
		RelatedEntityID:   relatedEntityID,
		Status:            TaskStatusOpen,
		Priority:          priority,
		DueAt:             dueAt,
	}
	t.AddEvent(NewTaskCreatedEvent(t.ID, tenantID, createdBy, category, priority, assigneeUserID, dueAt))
	return t, nil
}

// touch bumps UpdatedAt and increments the optimistic-lock version.
func (t *Task) touch() {
	t.UpdatedAt = time.Now().UTC()
	t.IncrementVersion()
}

// Assign sets the task's assignee. Valid from any non-terminal status; it
// does not itself change Status. by is the acting user (for the event).
func (t *Task) Assign(assigneeUserID, by domain.ID) error {
	if t.Status.IsTerminal() {
		return ErrTaskTerminal
	}
	if assigneeUserID.IsEmpty() {
		return ErrAssigneeRequired
	}
	previous := t.AssigneeUserID
	t.AssigneeUserID = &assigneeUserID
	t.touch()
	t.AddEvent(NewTaskAssignedEvent(t.ID, t.TenantID, by, previous, assigneeUserID))
	return nil
}

// Reassign moves the task to a new assignee. Semantically identical to
// Assign; kept as a distinct method so callers/intent stay explicit per the
// proposal's "Assign/Reassign" action list, and it requires a prior assignee.
func (t *Task) Reassign(assigneeUserID, by domain.ID) error {
	if t.Status.IsTerminal() {
		return ErrTaskTerminal
	}
	if t.AssigneeUserID == nil {
		return ErrTaskNotAssigned
	}
	return t.Assign(assigneeUserID, by)
}

// Start transitions an open (or snoozed, i.e. waking up) task to in_progress.
func (t *Task) Start(by domain.ID) error {
	switch t.Status {
	case TaskStatusOpen, TaskStatusSnoozed:
		// ok
	default:
		return ErrInvalidTransition
	}
	t.Status = TaskStatusInProgress
	t.SnoozedUntil = nil
	t.touch()
	t.AddEvent(NewTaskStartedEvent(t.ID, t.TenantID, by))
	return nil
}

// Complete marks the task done. Valid from open, in_progress, or snoozed.
func (t *Task) Complete(by domain.ID) error {
	if t.IsSourced() {
		return ErrTaskManagedBySource
	}
	return t.complete(by)
}

func (t *Task) complete(by domain.ID) error {
	switch t.Status {
	case TaskStatusOpen, TaskStatusInProgress, TaskStatusSnoozed:
		// ok
	default:
		return ErrInvalidTransition
	}
	now := time.Now().UTC()
	t.Status = TaskStatusDone
	t.CompletedAt = &now
	t.SnoozedUntil = nil
	t.touch()
	t.AddEvent(NewTaskCompletedEvent(t.ID, t.TenantID, by, now))
	return nil
}

// Snooze parks the task until a future instant (UTC). Valid from open or
// in_progress.
func (t *Task) Snooze(until time.Time, by domain.ID) error {
	switch t.Status {
	case TaskStatusOpen, TaskStatusInProgress:
		// ok
	default:
		return ErrInvalidTransition
	}
	if !until.After(time.Now().UTC()) {
		return ErrInvalidSnoozeTime
	}
	untilUTC := until.UTC()
	t.Status = TaskStatusSnoozed
	t.SnoozedUntil = &untilUTC
	t.touch()
	t.AddEvent(NewTaskSnoozedEvent(t.ID, t.TenantID, by, untilUTC))
	return nil
}

// Cancel terminates the task without completing it. Valid from any
// non-terminal status.
func (t *Task) Cancel(reason string, by domain.ID) error {
	if t.IsSourced() {
		return ErrTaskManagedBySource
	}
	if t.Status.IsTerminal() {
		return ErrTaskTerminal
	}
	t.Status = TaskStatusCancelled
	t.SnoozedUntil = nil
	t.touch()
	t.AddEvent(NewTaskCancelledEvent(t.ID, t.TenantID, by, reason))
	return nil
}

// IsOverdue reports whether the task is still actionable (open/in_progress)
// and its DueAt has passed asOf (plain UTC-instant comparison — the tenant-
// timezone-aware "due today"/reminder computation is a River-sweep concern
// only, see infrastructure/jobs).
func (t *Task) IsOverdue(asOf time.Time) bool {
	if t.DueAt == nil {
		return false
	}
	if t.Status != TaskStatusOpen && t.Status != TaskStatusInProgress {
		return false
	}
	return t.DueAt.Before(asOf)
}
