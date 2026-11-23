package services

// Wave 2.5 — unit tests for OwnerStatementService.Supersede.
// Uses the same mock infrastructure as owner_statement_service_test.go
// (setupStatementService, createTestOwner, seedDraftStatement).

import (
	"context"
	"testing"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// bringStatementToIssued uses the legacy UpdateStatus path to reach 'issued'
// (mirrors what GenerateStatement does after CreateStatement).
func bringStatementToIssued(stmt *ownerDomain.OwnerStatement, financialRepo *MockFinancialRepository) {
	actor := domain.NewID()
	_ = stmt.UpdateStatus(ownerDomain.StatementStatusIssued, &actor, "issued for test", "")
	_ = financialRepo.UpdateStatement(context.Background(), stmt)
}

// bringStatementToSentP9 transitions via Phase 9 lifecycle to 'sent'.
func bringStatementToSentP9(
	svc *OwnerStatementService,
	stmt *ownerDomain.OwnerStatement,
	tenantID, actorID domain.ID,
) {
	_, _ = svc.OpenForReview(context.Background(), stmt.ID, tenantID, actorID)
	_, _ = svc.FinalizeStatement(context.Background(), stmt.ID, tenantID, actorID)
	_, _ = svc.MarkStatementSent(context.Background(), stmt.ID, tenantID, actorID)
}

// ========== TestSupersede — happy paths ==========

func TestService_Supersede_LocksOriginal_CreatesRevision(t *testing.T) {
	svc, financialRepo, ownerRepo, _, _ := setupStatementService()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	actorID := domain.NewID()
	createTestOwner(ownerRepo, tenantID, ownerID)
	stmt := seedDraftStatement(financialRepo, tenantID, ownerID)
	bringStatementToIssued(stmt, financialRepo)

	result, err := svc.Supersede(context.Background(), stmt.ID, actorID, tenantID, "payment_reversed")
	if err != nil {
		t.Fatalf("Supersede failed: %v", err)
	}

	// Original is locked
	if result.Original.Status != ownerDomain.OwnerStatementStatusSuperseded {
		t.Errorf("original status: expected superseded, got %s", result.Original.Status)
	}
	if result.Original.SupersededAt == nil {
		t.Error("original.SupersededAt should be set")
	}
	if result.Original.SupersedeReason != "payment_reversed" {
		t.Errorf("original.SupersedeReason mismatch: %q", result.Original.SupersedeReason)
	}

	// Revision is linked back to original
	if result.Revision == nil {
		t.Fatal("expected non-nil revision")
	}
	if result.Revision.SupersedesStatementID == nil || *result.Revision.SupersedesStatementID != stmt.ID {
		t.Error("revision.SupersedesStatementID should point at original")
	}

	// Forward link on original
	if result.Original.SupersededByStatementID == nil || *result.Original.SupersededByStatementID != result.Revision.ID {
		t.Error("original.SupersededByStatementID should point at revision")
	}
}

func TestService_Supersede_BumpsRevisionNumber(t *testing.T) {
	svc, financialRepo, ownerRepo, _, _ := setupStatementService()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	actorID := domain.NewID()
	createTestOwner(ownerRepo, tenantID, ownerID)
	stmt := seedDraftStatement(financialRepo, tenantID, ownerID)
	bringStatementToIssued(stmt, financialRepo)

	// Original starts at revision 1 (default)
	if stmt.RevisionNumber != 1 {
		t.Errorf("expected revision_number=1, got %d", stmt.RevisionNumber)
	}

	result, err := svc.Supersede(context.Background(), stmt.ID, actorID, tenantID, "payment_reversed")
	if err != nil {
		t.Fatalf("Supersede failed: %v", err)
	}

	if result.Revision.RevisionNumber != 2 {
		t.Errorf("revision.RevisionNumber: expected 2, got %d", result.Revision.RevisionNumber)
	}
}

func TestService_Supersede_RevisionIsIssued(t *testing.T) {
	svc, financialRepo, ownerRepo, _, _ := setupStatementService()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	actorID := domain.NewID()
	createTestOwner(ownerRepo, tenantID, ownerID)
	stmt := seedDraftStatement(financialRepo, tenantID, ownerID)
	bringStatementToIssued(stmt, financialRepo)

	result, err := svc.Supersede(context.Background(), stmt.ID, actorID, tenantID, "reason")
	if err != nil {
		t.Fatalf("Supersede failed: %v", err)
	}

	if result.Revision.Status != ownerDomain.StatementStatusIssued {
		t.Errorf("revision status: expected issued, got %s", result.Revision.Status)
	}
}

// ========== TestSupersede — error paths ==========

func TestService_Supersede_NonExistentStatement_Error(t *testing.T) {
	svc, _, _, _, _ := setupStatementService()
	_, err := svc.Supersede(context.Background(), domain.NewID(), domain.NewID(), domain.NewID(), "reason")
	if err == nil {
		t.Fatal("expected error for non-existent statement")
	}
}

func TestService_Supersede_FromDraft_Rejected(t *testing.T) {
	svc, financialRepo, ownerRepo, _, _ := setupStatementService()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	createTestOwner(ownerRepo, tenantID, ownerID)
	stmt := seedDraftStatement(financialRepo, tenantID, ownerID) // remains draft

	_, err := svc.Supersede(context.Background(), stmt.ID, domain.NewID(), tenantID, "reason")
	if err == nil {
		t.Fatal("expected error superseding a draft statement")
	}
	de, ok := err.(*domain.DomainError)
	if !ok {
		t.Fatalf("expected *DomainError, got %T: %v", err, err)
	}
	if de.Type != "invalid_statement_transition" {
		t.Errorf("expected invalid_statement_transition, got %s", de.Type)
	}
}

func TestService_Supersede_AlreadySuperseded_Rejected(t *testing.T) {
	svc, financialRepo, ownerRepo, _, _ := setupStatementService()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	actorID := domain.NewID()
	createTestOwner(ownerRepo, tenantID, ownerID)
	stmt := seedDraftStatement(financialRepo, tenantID, ownerID)
	bringStatementToIssued(stmt, financialRepo)

	// First supersede succeeds
	_, err := svc.Supersede(context.Background(), stmt.ID, actorID, tenantID, "payment_reversed")
	if err != nil {
		t.Fatalf("first Supersede failed: %v", err)
	}

	// Second supersede on the same (now-superseded) statement must fail
	_, err = svc.Supersede(context.Background(), stmt.ID, actorID, tenantID, "again")
	if err == nil {
		t.Fatal("expected 409-equivalent error for double-supersede")
	}
	de, ok := err.(*domain.DomainError)
	if !ok {
		t.Fatalf("expected *DomainError, got %T: %v", err, err)
	}
	if de.Type != "statement_already_superseded" {
		t.Errorf("expected statement_already_superseded, got %s", de.Type)
	}
}

func TestService_Supersede_EmptyReason_Rejected(t *testing.T) {
	svc, financialRepo, ownerRepo, _, _ := setupStatementService()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	createTestOwner(ownerRepo, tenantID, ownerID)
	stmt := seedDraftStatement(financialRepo, tenantID, ownerID)
	bringStatementToIssued(stmt, financialRepo)

	_, err := svc.Supersede(context.Background(), stmt.ID, domain.NewID(), tenantID, "")
	if err == nil {
		t.Fatal("expected error for empty reason")
	}
}
