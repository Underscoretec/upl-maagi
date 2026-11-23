package domain

import (
	"testing"
	"time"

	"maagi/internal/shared/domain"
)

func newValidTask(t *testing.T) *Task {
	t.Helper()
	tenantID := domain.NewID()
	createdBy := domain.NewID()
	task, err := NewTask(tenantID, createdBy, TaskCategoryGeneral, "Follow up with owner", "desc", TaskPriorityMedium, nil, "", nil, nil)
	if err != nil {
		t.Fatalf("NewTask() error = %v", err)
	}
	return task
}

func TestNewTask_Validation(t *testing.T) {
	tenantID := domain.NewID()
	createdBy := domain.NewID()

	tests := []struct {
		name     string
		tenantID domain.ID
		title    string
		category TaskCategory
		priority TaskPriority
		wantErr  error
	}{
		{"missing tenant", domain.ID{}, "title", TaskCategoryGeneral, TaskPriorityMedium, ErrTenantIDRequired},
		{"missing title", tenantID, "", TaskCategoryGeneral, TaskPriorityMedium, ErrTitleRequired},
		{"invalid category", tenantID, "title", TaskCategory("bogus"), TaskPriorityMedium, ErrInvalidCategory},
		{"invalid priority", tenantID, "title", TaskCategoryGeneral, TaskPriority("bogus"), ErrInvalidPriority},
		{"valid, default priority", tenantID, "title", TaskCategoryGeneral, "", nil},
		{"valid, explicit priority", tenantID, "title", TaskCategoryOwnerDecision, TaskPriorityCritical, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task, err := NewTask(tt.tenantID, createdBy, tt.category, tt.title, "", tt.priority, nil, "", nil, nil)
			if tt.wantErr != nil {
				if err != tt.wantErr {
					t.Fatalf("NewTask() error = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("NewTask() unexpected error = %v", err)
			}
			if task.Status != TaskStatusOpen {
				t.Errorf("Status = %v, want open", task.Status)
			}
			if len(task.GetEvents()) != 1 {
				t.Errorf("expected 1 domain event (created), got %d", len(task.GetEvents()))
			}
		})
	}
}

func TestTask_Assign(t *testing.T) {
	task := newValidTask(t)
	by := domain.NewID()
	assignee := domain.NewID()

	if err := task.Assign(assignee, by); err != nil {
		t.Fatalf("Assign() error = %v", err)
	}
	if task.AssigneeUserID == nil || *task.AssigneeUserID != assignee {
		t.Errorf("AssigneeUserID = %v, want %v", task.AssigneeUserID, assignee)
	}

	// Assigning with an empty assignee is rejected.
	task2 := newValidTask(t)
	if err := task2.Assign(domain.ID{}, by); err != ErrAssigneeRequired {
		t.Errorf("Assign(empty) error = %v, want ErrAssigneeRequired", err)
	}

	// Terminal tasks reject assignment.
	task3 := newValidTask(t)
	if err := task3.Cancel("no longer needed", by); err != nil {
		t.Fatalf("Cancel() error = %v", err)
	}
	if err := task3.Assign(assignee, by); err != ErrTaskTerminal {
		t.Errorf("Assign(terminal) error = %v, want ErrTaskTerminal", err)
	}
}

func TestTask_Reassign_RequiresPriorAssignee(t *testing.T) {
	task := newValidTask(t)
	by := domain.NewID()
	if err := task.Reassign(domain.NewID(), by); err != ErrTaskNotAssigned {
		t.Errorf("Reassign() without a prior assignee error = %v, want ErrTaskNotAssigned", err)
	}

	assignee := domain.NewID()
	if err := task.Assign(assignee, by); err != nil {
		t.Fatalf("Assign() error = %v", err)
	}
	newAssignee := domain.NewID()
	if err := task.Reassign(newAssignee, by); err != nil {
		t.Fatalf("Reassign() error = %v", err)
	}
	if *task.AssigneeUserID != newAssignee {
		t.Errorf("AssigneeUserID = %v, want %v", *task.AssigneeUserID, newAssignee)
	}
}

func TestTask_LifecycleTransitions(t *testing.T) {
	by := domain.NewID()

	t.Run("open -> in_progress -> done", func(t *testing.T) {
		task := newValidTask(t)
		if err := task.Start(by); err != nil {
			t.Fatalf("Start() error = %v", err)
		}
		if task.Status != TaskStatusInProgress {
			t.Errorf("Status = %v, want in_progress", task.Status)
		}
		if err := task.Complete(by); err != nil {
			t.Fatalf("Complete() error = %v", err)
		}
		if task.Status != TaskStatusDone {
			t.Errorf("Status = %v, want done", task.Status)
		}
		if task.CompletedAt == nil {
			t.Error("CompletedAt not set")
		}
	})

	t.Run("open -> snoozed -> start wakes it up", func(t *testing.T) {
		task := newValidTask(t)
		until := time.Now().UTC().Add(24 * time.Hour)
		if err := task.Snooze(until, by); err != nil {
			t.Fatalf("Snooze() error = %v", err)
		}
		if task.Status != TaskStatusSnoozed {
			t.Errorf("Status = %v, want snoozed", task.Status)
		}
		if err := task.Start(by); err != nil {
			t.Fatalf("Start() from snoozed error = %v", err)
		}
		if task.Status != TaskStatusInProgress {
			t.Errorf("Status = %v, want in_progress", task.Status)
		}
		if task.SnoozedUntil != nil {
			t.Error("SnoozedUntil should be cleared after Start")
		}
	})

	t.Run("snooze requires a future time", func(t *testing.T) {
		task := newValidTask(t)
		past := time.Now().UTC().Add(-time.Hour)
		if err := task.Snooze(past, by); err != ErrInvalidSnoozeTime {
			t.Errorf("Snooze(past) error = %v, want ErrInvalidSnoozeTime", err)
		}
	})

	t.Run("cancel from any non-terminal status", func(t *testing.T) {
		task := newValidTask(t)
		if err := task.Cancel("dup task", by); err != nil {
			t.Fatalf("Cancel() error = %v", err)
		}
		if task.Status != TaskStatusCancelled {
			t.Errorf("Status = %v, want cancelled", task.Status)
		}
	})

	t.Run("terminal statuses reject all transitions", func(t *testing.T) {
		done := newValidTask(t)
		if err := done.Complete(by); err != nil {
			t.Fatalf("Complete() error = %v", err)
		}
		if err := done.Start(by); err != ErrInvalidTransition {
			t.Errorf("Start(done) error = %v, want ErrInvalidTransition", err)
		}
		if err := done.Complete(by); err != ErrInvalidTransition {
			t.Errorf("Complete(done) error = %v, want ErrInvalidTransition", err)
		}
		if err := done.Cancel("x", by); err != ErrTaskTerminal {
			t.Errorf("Cancel(done) error = %v, want ErrTaskTerminal", err)
		}

		cancelled := newValidTask(t)
		if err := cancelled.Cancel("x", by); err != nil {
			t.Fatalf("Cancel() error = %v", err)
		}
		if err := cancelled.Complete(by); err != ErrInvalidTransition {
			t.Errorf("Complete(cancelled) error = %v, want ErrInvalidTransition", err)
		}
	})

	t.Run("in_progress cannot be snoozed twice into a different guard path but CAN re-snooze", func(t *testing.T) {
		task := newValidTask(t)
		if err := task.Start(by); err != nil {
			t.Fatalf("Start() error = %v", err)
		}
		until := time.Now().UTC().Add(time.Hour)
		if err := task.Snooze(until, by); err != nil {
			t.Fatalf("Snooze() from in_progress error = %v", err)
		}
		if task.Status != TaskStatusSnoozed {
			t.Errorf("Status = %v, want snoozed", task.Status)
		}
	})
}

func TestTask_IsOverdue(t *testing.T) {
	task := newValidTask(t)
	now := time.Now().UTC()

	// No due date -> never overdue.
	if task.IsOverdue(now) {
		t.Error("task with no due date should not be overdue")
	}

	past := now.Add(-time.Hour)
	task.DueAt = &past
	if !task.IsOverdue(now) {
		t.Error("task with a past due date, open status, should be overdue")
	}

	// Done tasks are never overdue regardless of due date.
	if err := task.Complete(domain.NewID()); err != nil {
		t.Fatalf("Complete() error = %v", err)
	}
	if task.IsOverdue(now) {
		t.Error("done task should not be overdue")
	}
}
