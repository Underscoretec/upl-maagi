package domain

import (
	"testing"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

func newTestMoveEvent(t *testing.T, dir MoveDirection) *MoveEvent {
	t.Helper()
	m, err := NewMoveEvent(
		sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(),
		dir, nil, nil, "", time.Now(),
	)
	if err != nil {
		t.Fatalf("NewMoveEvent: %v", err)
	}
	return m
}

func TestNewMoveEvent_Validation(t *testing.T) {
	now := time.Now()
	id := sharedDomain.NewID()
	// Empty lease rejected.
	if _, err := NewMoveEvent(id, id, sharedDomain.ID{}, id, MoveDirectionIn, nil, nil, "", now); err == nil {
		t.Fatal("expected error for empty lease")
	}
	// Invalid direction rejected.
	if _, err := NewMoveEvent(id, id, id, id, MoveDirection("sideways"), nil, nil, "", now); err == nil {
		t.Fatal("expected error for invalid direction")
	}
	// Valid starts scheduled.
	m := newTestMoveEvent(t, MoveDirectionIn)
	if m.Status != MoveStatusScheduled {
		t.Fatalf("want scheduled, got %s", m.Status)
	}
}

func TestMoveEvent_HappyPathLifecycle(t *testing.T) {
	by := sharedDomain.NewID()
	now := time.Now()
	m := newTestMoveEvent(t, MoveDirectionIn)

	if err := m.Start(by, now); err != nil || m.Status != MoveStatusInProgress {
		t.Fatalf("start: %v status=%s", err, m.Status)
	}
	if m.StartedAt == nil {
		t.Fatal("start should stamp started_at")
	}
	if err := m.CompleteInspection(by, now); err != nil || m.Status != MoveStatusInspectionDone {
		t.Fatalf("inspection: %v status=%s", err, m.Status)
	}
	if err := m.Complete(by, now); err != nil || m.Status != MoveStatusCompleted {
		t.Fatalf("complete: %v status=%s", err, m.Status)
	}
	if m.CompletedAt == nil || !m.IsTerminal() {
		t.Fatal("complete should stamp completed_at and be terminal")
	}
}

func TestMoveEvent_CompleteWithoutInspection(t *testing.T) {
	by := sharedDomain.NewID()
	now := time.Now()
	m := newTestMoveEvent(t, MoveDirectionOut)
	if err := m.Start(by, now); err != nil {
		t.Fatalf("start: %v", err)
	}
	// Complete directly from in_progress (no formal inspection step).
	if err := m.Complete(by, now); err != nil || m.Status != MoveStatusCompleted {
		t.Fatalf("complete-from-in-progress: %v status=%s", err, m.Status)
	}
}

func TestMoveEvent_IllegalTransitions(t *testing.T) {
	by := sharedDomain.NewID()
	now := time.Now()

	// Cannot complete a scheduled event.
	m := newTestMoveEvent(t, MoveDirectionIn)
	if err := m.Complete(by, now); err == nil {
		t.Fatal("complete from scheduled should error")
	}
	// Cannot complete-inspection before starting.
	if err := m.CompleteInspection(by, now); err == nil {
		t.Fatal("inspection from scheduled should error")
	}
	// Cancel then no further transitions.
	if err := m.Cancel(by, now); err != nil || m.Status != MoveStatusCancelled {
		t.Fatalf("cancel: %v status=%s", err, m.Status)
	}
	if err := m.Start(by, now); err == nil {
		t.Fatal("start after cancel should error")
	}
	if err := m.Cancel(by, now); err == nil {
		t.Fatal("double cancel should error")
	}
}
