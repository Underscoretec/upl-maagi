package domain_test

import (
	"testing"

	ownerDomain "maagi/internal/modules/owner/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// helpers

func newTestStatement() *ownerDomain.OwnerStatement {
	ownerID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	actor := sharedDomain.NewID()
	period := ownerDomain.StatementPeriod{
		Month: 4,
		Year:  2026,
	}
	return ownerDomain.NewOwnerStatement(
		ownerID, tenantID, actor,
		"Test Owner", "test@example.com",
		ownerDomain.StatementTypeMonthly,
		period,
		"XOF",
	)
}

func actorID() sharedDomain.ID { return sharedDomain.NewID() }

// ========== OpenForReview ==========

func TestOpenForReview_SuccessFromDraft(t *testing.T) {
	s := newTestStatement()
	actor := actorID()
	if err := s.OpenForReview(actor); err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if s.Status != ownerDomain.OwnerStatementStatusPendingReview {
		t.Errorf("expected pending_review, got %s", s.Status)
	}
	if s.OpenedForReviewAt == nil {
		t.Error("OpenedForReviewAt should be set")
	}
	if s.OpenedForReviewBy == nil || *s.OpenedForReviewBy != actor {
		t.Error("OpenedForReviewBy should match actor")
	}
	evs := s.GetEvents()
	if len(evs) == 0 {
		t.Error("expected OpenedForReview event to be emitted")
	}
}

func TestOpenForReview_FailsWhenNotDraft(t *testing.T) {
	s := newTestStatement()
	_ = s.OpenForReview(actorID())
	// now in pending_review — calling again should fail
	err := s.OpenForReview(actorID())
	if err == nil {
		t.Fatal("expected error for invalid transition")
	}
	if de, ok := err.(*sharedDomain.DomainError); !ok || de.Type != "invalid_statement_transition" {
		t.Errorf("expected domain error invalid_statement_transition, got: %v", err)
	}
}

// ========== Finalize ==========

func TestFinalize_SuccessFromPendingReview(t *testing.T) {
	s := newTestStatement()
	_ = s.OpenForReview(actorID())
	s.ClearEvents()

	actor := actorID()
	snapshot := sharedDomain.JSONMap{"test": "value"}
	if err := s.Finalize(actor, snapshot); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Status != ownerDomain.OwnerStatementStatusFinalized {
		t.Errorf("expected finalized, got %s", s.Status)
	}
	if s.FinalizedAt == nil {
		t.Error("FinalizedAt should be set")
	}
	if s.SnapshotLineItems == nil {
		t.Error("SnapshotLineItems should be set")
	}
	evs := s.GetEvents()
	if len(evs) == 0 {
		t.Error("expected Finalized event")
	}
}

func TestFinalize_FailsWhenNotPendingReview(t *testing.T) {
	s := newTestStatement()
	err := s.Finalize(actorID(), nil)
	if err == nil {
		t.Fatal("expected error")
	}
	if de, ok := err.(*sharedDomain.DomainError); !ok || de.Type != "invalid_statement_transition" {
		t.Errorf("expected invalid_statement_transition, got %v", err)
	}
}

// ========== MarkSent ==========

func TestMarkSent_SuccessFromFinalized(t *testing.T) {
	s := newTestStatement()
	_ = s.OpenForReview(actorID())
	_ = s.Finalize(actorID(), nil)
	s.ClearEvents()

	actor := actorID()
	if err := s.MarkSent(actor); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Status != ownerDomain.OwnerStatementStatusSent {
		t.Errorf("expected sent, got %s", s.Status)
	}
	if s.SentAt == nil {
		t.Error("SentAt should be set")
	}
}

func TestMarkSent_FailsWhenNotFinalized(t *testing.T) {
	s := newTestStatement()
	err := s.MarkSent(actorID())
	if err == nil {
		t.Fatal("expected error")
	}
	if de, ok := err.(*sharedDomain.DomainError); !ok || de.Type != "invalid_statement_transition" {
		t.Errorf("expected invalid_statement_transition, got %v", err)
	}
}

// ========== Discard ==========

func TestDiscard_SuccessFromDraft(t *testing.T) {
	s := newTestStatement()
	if err := s.Discard(actorID(), "test reason"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Status != ownerDomain.OwnerStatementStatusDiscarded {
		t.Errorf("expected discarded, got %s", s.Status)
	}
}

func TestDiscard_SuccessFromPendingReview(t *testing.T) {
	s := newTestStatement()
	_ = s.OpenForReview(actorID())
	if err := s.Discard(actorID(), "wrong data"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Status != ownerDomain.OwnerStatementStatusDiscarded {
		t.Errorf("expected discarded, got %s", s.Status)
	}
}

func TestDiscard_FailsWhenFinalized(t *testing.T) {
	s := newTestStatement()
	_ = s.OpenForReview(actorID())
	_ = s.Finalize(actorID(), nil)
	err := s.Discard(actorID(), "too late")
	if err == nil {
		t.Fatal("expected error")
	}
	if de, ok := err.(*sharedDomain.DomainError); !ok || de.Type != "invalid_statement_transition" {
		t.Errorf("expected invalid_statement_transition, got %v", err)
	}
}

// ========== Reopen ==========

func TestReopen_SuccessFromSent(t *testing.T) {
	s := newTestStatement()
	_ = s.OpenForReview(actorID())
	_ = s.Finalize(actorID(), nil)
	_ = s.MarkSent(actorID())
	s.ClearEvents()

	if err := s.Reopen(actorID(), "correction needed"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Status != ownerDomain.OwnerStatementStatusPendingReview {
		t.Errorf("expected pending_review after reopen, got %s", s.Status)
	}
	if s.ReopenedAt == nil {
		t.Error("ReopenedAt should be set")
	}
	// Snapshot should be cleared
	if s.SnapshotLineItems != nil {
		t.Error("SnapshotLineItems should be cleared on reopen")
	}
	evs := s.GetEvents()
	if len(evs) == 0 {
		t.Error("expected Reopened event")
	}
}

func TestReopen_FailsWithEmptyReason(t *testing.T) {
	s := newTestStatement()
	_ = s.OpenForReview(actorID())
	_ = s.Finalize(actorID(), nil)
	_ = s.MarkSent(actorID())
	err := s.Reopen(actorID(), "")
	if err == nil {
		t.Fatal("expected error for empty reason")
	}
	if de, ok := err.(*sharedDomain.DomainError); !ok || de.Type != "invalid_statement_reopen" {
		t.Errorf("expected invalid_statement_reopen, got %v", err)
	}
}

func TestReopen_FailsWhenNotSent(t *testing.T) {
	s := newTestStatement()
	err := s.Reopen(actorID(), "reason")
	if err == nil {
		t.Fatal("expected error")
	}
	if de, ok := err.(*sharedDomain.DomainError); !ok || de.Type != "invalid_statement_transition" {
		t.Errorf("expected invalid_statement_transition, got %v", err)
	}
}

// ========== DeferLineItem ==========

func TestDeferLineItem_SuccessInPendingReview(t *testing.T) {
	s := newTestStatement()
	_ = s.OpenForReview(actorID())
	s.ClearEvents()

	entryID := sharedDomain.NewID()
	if err := s.DeferLineItem(entryID, "move to next month"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, exists := s.DeferredLineItemIDs[entryID.String()]; !exists {
		t.Error("ledger entry should be in DeferredLineItemIDs")
	}
	evs := s.GetEvents()
	if len(evs) == 0 {
		t.Error("expected LineItemDeferred event")
	}
}

func TestDeferLineItem_FailsWhenNotPendingReview(t *testing.T) {
	s := newTestStatement()
	err := s.DeferLineItem(sharedDomain.NewID(), "reason")
	if err == nil {
		t.Fatal("expected error")
	}
	if de, ok := err.(*sharedDomain.DomainError); !ok || de.Type != "invalid_statement_transition" {
		t.Errorf("expected invalid_statement_transition, got %v", err)
	}
}

// ========== AnnotateLineItem ==========

func TestAnnotateLineItem_SuccessInPendingReview(t *testing.T) {
	s := newTestStatement()
	_ = s.OpenForReview(actorID())
	s.ClearEvents()

	entryID := sharedDomain.NewID()
	if err := s.AnnotateLineItem(entryID, "invoice verified"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	annot, exists := s.LineItemAnnotations[entryID.String()]
	if !exists {
		t.Error("annotation should be in LineItemAnnotations")
	}
	annotMap, ok := annot.(map[string]interface{})
	if !ok || annotMap["note"] != "invoice verified" {
		t.Errorf("annotation note mismatch: %v", annot)
	}
}

func TestAnnotateLineItem_FailsWhenNotPendingReview(t *testing.T) {
	s := newTestStatement()
	err := s.AnnotateLineItem(sharedDomain.NewID(), "note")
	if err == nil {
		t.Fatal("expected error")
	}
	if de, ok := err.(*sharedDomain.DomainError); !ok || de.Type != "invalid_statement_transition" {
		t.Errorf("expected invalid_statement_transition, got %v", err)
	}
}

// ========== IsEditable / IsFinalized / CanBeReopened ==========

func TestIsEditable(t *testing.T) {
	s := newTestStatement()
	if !s.IsEditable() {
		t.Error("draft should be editable")
	}
	_ = s.OpenForReview(actorID())
	if !s.IsEditable() {
		t.Error("pending_review should be editable")
	}
	_ = s.Finalize(actorID(), nil)
	if s.IsEditable() {
		t.Error("finalized should not be editable")
	}
}

func TestIsFinalized(t *testing.T) {
	s := newTestStatement()
	if s.IsFinalized() {
		t.Error("draft should not be finalized")
	}
	_ = s.OpenForReview(actorID())
	_ = s.Finalize(actorID(), nil)
	if !s.IsFinalized() {
		t.Error("finalized status should return true")
	}
}

func TestCanBeReopened(t *testing.T) {
	s := newTestStatement()
	if s.CanBeReopened() {
		t.Error("draft should not be reopenable")
	}
	_ = s.OpenForReview(actorID())
	_ = s.Finalize(actorID(), nil)
	_ = s.MarkSent(actorID())
	if !s.CanBeReopened() {
		t.Error("sent should be reopenable")
	}
}
