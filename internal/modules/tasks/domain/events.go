package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// Event type constants for event routing (outbox / event-bus payload
// EventType field). Not yet bound to a JetStream stream subject — the tasks
// module collects these on the aggregate (AggregateRoot.GetEvents) for
// testability and future publication, but TaskService does not currently
// publish them onto the shared event bus (see cmd/api/bootstrap/modules/tasks.go
// for the follow-up note). The River reminder/overdue sweep does NOT depend on
// these; it calls the notifications module directly via a port.
const (
	EventTypeTaskCreated   = "tasks.task.created"
	EventTypeTaskAssigned  = "tasks.task.assigned"
	EventTypeTaskStarted   = "tasks.task.started"
	EventTypeTaskCompleted = "tasks.task.completed"
	EventTypeTaskSnoozed   = "tasks.task.snoozed"
	EventTypeTaskCancelled = "tasks.task.cancelled"
)

// TaskCreatedEvent is published when a task is created.
type TaskCreatedEvent struct {
	domain.BaseDomainEvent
	Category   TaskCategory `json:"category"`
	Priority   TaskPriority `json:"priority"`
	AssigneeID *domain.ID   `json:"assignee_id,omitempty"`
	DueAt      *time.Time   `json:"due_at,omitempty"`
}

// NewTaskCreatedEvent constructs a TaskCreatedEvent.
func NewTaskCreatedEvent(taskID, tenantID, createdBy domain.ID, category TaskCategory, priority TaskPriority, assigneeID *domain.ID, dueAt *time.Time) TaskCreatedEvent {
	return TaskCreatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(EventTypeTaskCreated, taskID, "Task", createdBy, tenantID),
		Category:        category,
		Priority:        priority,
		AssigneeID:      assigneeID,
		DueAt:           dueAt,
	}
}

// TaskAssignedEvent is published when a task is assigned or reassigned.
type TaskAssignedEvent struct {
	domain.BaseDomainEvent
	PreviousAssigneeID *domain.ID `json:"previous_assignee_id,omitempty"`
	NewAssigneeID      domain.ID  `json:"new_assignee_id"`
}

// NewTaskAssignedEvent constructs a TaskAssignedEvent.
func NewTaskAssignedEvent(taskID, tenantID, by domain.ID, previous *domain.ID, newAssignee domain.ID) TaskAssignedEvent {
	return TaskAssignedEvent{
		BaseDomainEvent:    domain.NewBaseDomainEvent(EventTypeTaskAssigned, taskID, "Task", by, tenantID),
		PreviousAssigneeID: previous,
		NewAssigneeID:      newAssignee,
	}
}

// TaskStartedEvent is published when a task moves to in_progress.
type TaskStartedEvent struct {
	domain.BaseDomainEvent
}

// NewTaskStartedEvent constructs a TaskStartedEvent.
func NewTaskStartedEvent(taskID, tenantID, by domain.ID) TaskStartedEvent {
	return TaskStartedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(EventTypeTaskStarted, taskID, "Task", by, tenantID),
	}
}

// TaskCompletedEvent is published when a task is completed.
type TaskCompletedEvent struct {
	domain.BaseDomainEvent
	CompletedAt time.Time `json:"completed_at"`
}

// NewTaskCompletedEvent constructs a TaskCompletedEvent.
func NewTaskCompletedEvent(taskID, tenantID, by domain.ID, completedAt time.Time) TaskCompletedEvent {
	return TaskCompletedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(EventTypeTaskCompleted, taskID, "Task", by, tenantID),
		CompletedAt:     completedAt,
	}
}

// TaskSnoozedEvent is published when a task is snoozed.
type TaskSnoozedEvent struct {
	domain.BaseDomainEvent
	SnoozedUntil time.Time `json:"snoozed_until"`
}

// NewTaskSnoozedEvent constructs a TaskSnoozedEvent.
func NewTaskSnoozedEvent(taskID, tenantID, by domain.ID, until time.Time) TaskSnoozedEvent {
	return TaskSnoozedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(EventTypeTaskSnoozed, taskID, "Task", by, tenantID),
		SnoozedUntil:    until,
	}
}

// TaskCancelledEvent is published when a task is cancelled.
type TaskCancelledEvent struct {
	domain.BaseDomainEvent
	Reason string `json:"reason,omitempty"`
}

// NewTaskCancelledEvent constructs a TaskCancelledEvent.
func NewTaskCancelledEvent(taskID, tenantID, by domain.ID, reason string) TaskCancelledEvent {
	return TaskCancelledEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(EventTypeTaskCancelled, taskID, "Task", by, tenantID),
		Reason:          reason,
	}
}
