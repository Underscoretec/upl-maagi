package domain_test

import (
	"testing"

	ownerDomain "maagi/internal/modules/owner/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// helpers (re-uses newTestStatement / actorID from statement_review_test.go in the same package)

// bringToIssued transitions a fresh statement to 'issued' status (the minimal
// pre-condition for CanBeSuperseded = true in the legacy status path).
func bringToIssued(s *ownerDomain.OwnerStatement) {
	// Use the legacy UpdateStatus path directly (matches GenerateStatement flow)
	actor := sharedDomain.NewID()
	_ = s.UpdateStatus(ownerDomain.StatementStatusIssued, &actor, "issued for test", "")
}

// bringToSentViaP9 transitions via the Phase 9 lifecycle.
func bringToSentViaP9(s *ownerDomain.OwnerStatement) {
	_ = s.OpenForReview(sharedDomain.NewID())
	_ = s.Finalize(sharedDomain.NewID(), sharedDomain.JSONMap{"test": "snap"})
	_ = s.MarkSent(sharedDomain.NewID())
}

// ========== CanBeSuperseded ==========

func TestCanBeSuperseded_TrueForIssued(t *testing.T) {
	s := newTestStatement()
	bringToIssued(s)
	if !s.CanBeSuperseded() {
		t.Error("CanBeSuperseded should be true for 'issued' status")
	}
}

func TestCanBeSuperseded_TrueForSentViaP9(t *testing.T) {
	s := newTestStatement()
	bringToSentViaP9(s)
	if !s.CanBeSuperseded() {
		t.Error("CanBeSuperseded should be true for 'sent' (Phase 9) status")
	}
}

func TestCanBeSuperseded_FalseForDraft(t *testing.T) {
	s := newTestStatement()
	if s.CanBeSuperseded() {
		t.Error("CanBeSuperseded should be false for 'draft' status")
	}
}

func TestCanBeSuperseded_FalseForSuperseded(t *testing.T) {
	s := newTestStatement()
	bringToIssued(s)
	s.ClearEvents()
	_ = s.Supersede(sharedDomain.NewID(), "payment reversed")
	if s.CanBeSuperseded() {
		t.Error("CanBeSuperseded should be false for already-superseded statement")
	}
}

// ========== Supersede ==========

func TestSupersede_FromIssued_OK(t *testing.T) {
	s := newTestStatement()
	bringToIssued(s)
	s.ClearEvents()

	actor := sharedDomain.NewID()
	reason := "payment reversed: cheque bounced"
	if err := s.Supersede(actor, reason); err != nil {
		t.Fatalf("Supersede failed: %v", err)
	}

	if s.Status != ownerDomain.OwnerStatementStatusSuperseded {
		t.Errorf("expected status=superseded, got %s", s.Status)
	}
	if s.SupersededAt == nil {
		t.Error("SupersededAt should be set")
	}
	if s.SupersedeReason != reason {
		t.Errorf("expected reason=%q, got %q", reason, s.SupersedeReason)
	}

	// Event emitted
	evs := s.GetEvents()
	found := false
	for _, ev := range evs {
		if ev.GetEventType() == ownerDomain.OwnerStatementSupersededEventType {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected OwnerStatementSupersededEvent to be emitted")
	}
}

func TestSupersede_FromSentViaP9_OK(t *testing.T) {
	s := newTestStatement()
	bringToSentViaP9(s)
	s.ClearEvents()

	if err := s.Supersede(sharedDomain.NewID(), "correction required"); err != nil {
		t.Fatalf("Supersede from P9-sent failed: %v", err)
	}
	if s.Status != ownerDomain.OwnerStatementStatusSuperseded {
		t.Errorf("expected superseded, got %s", s.Status)
	}
}

func TestSupersede_FromDraft_Rejected(t *testing.T) {
	s := newTestStatement()
	err := s.Supersede(sharedDomain.NewID(), "some reason")
	if err == nil {
		t.Fatal("expected error when superseding a draft statement")
	}
	de, ok := err.(*sharedDomain.DomainError)
	if !ok {
		t.Fatalf("expected *DomainError, got %T", err)
	}
	if de.Type != "invalid_statement_transition" {
		t.Errorf("expected invalid_statement_transition, got %s", de.Type)
	}
}

func TestSupersede_AlreadySuperseded_Rejected(t *testing.T) {
	s := newTestStatement()
	bringToIssued(s)
	_ = s.Supersede(sharedDomain.NewID(), "first reason")
	s.ClearEvents()

	err := s.Supersede(sharedDomain.NewID(), "second reason")
	if err == nil {
		t.Fatal("expected error when superseding an already-superseded statement")
	}
	de, ok := err.(*sharedDomain.DomainError)
	if !ok {
		t.Fatalf("expected *DomainError, got %T", err)
	}
	if de.Type != "statement_already_superseded" {
		t.Errorf("expected statement_already_superseded, got %s", de.Type)
	}
}

func TestSupersede_EmptyReason_Rejected(t *testing.T) {
	s := newTestStatement()
	bringToIssued(s)
	err := s.Supersede(sharedDomain.NewID(), "")
	if err == nil {
		t.Fatal("expected error for empty reason")
	}
	de, ok := err.(*sharedDomain.DomainError)
	if !ok {
		t.Fatalf("expected *DomainError, got %T", err)
	}
	if de.Type != "invalid_statement_supersede" {
		t.Errorf("expected invalid_statement_supersede, got %s", de.Type)
	}
}

func TestSupersede_IncreasesVersion(t *testing.T) {
	s := newTestStatement()
	bringToIssued(s)
	vBefore := s.Version
	_ = s.Supersede(sharedDomain.NewID(), "reason")
	if s.Version <= vBefore {
		t.Error("Supersede should increment the aggregate version")
	}
}
