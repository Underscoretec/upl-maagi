package services

// Phase 9 service tests for the statement review/finalize lifecycle.
// Uses the same mock infrastructure as owner_statement_service_test.go.

import (
	"context"
	"testing"
	"time"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// helper: insert a draft statement into the mock repo and return it
func seedDraftStatement(financialRepo *MockFinancialRepository, tenantID, ownerID domain.ID) *ownerDomain.OwnerStatement {
	period := ownerDomain.StatementPeriod{
		StartDate: time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC),
		EndDate:   time.Date(2026, 4, 30, 0, 0, 0, 0, time.UTC),
		Month:     4,
		Year:      2026,
	}
	stmt := ownerDomain.NewOwnerStatement(
		ownerID, tenantID, domain.NewID(),
		"Test Owner", "owner@test.com",
		ownerDomain.StatementTypeMonthly,
		period,
		"XOF",
	)
	_ = financialRepo.CreateStatement(context.Background(), stmt)
	return stmt
}

// ========== OpenForReview service test ==========

func TestService_OpenForReview_TransitionsToPendingReview(t *testing.T) {
	svc, financialRepo, ownerRepo, _, _ := setupStatementService()

	tenantID := domain.NewID()
	ownerID := domain.NewID()
	actorID := domain.NewID()
	createTestOwner(ownerRepo, tenantID, ownerID)
	stmt := seedDraftStatement(financialRepo, tenantID, ownerID)

	result, err := svc.OpenForReview(context.Background(), stmt.ID, tenantID, actorID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != ownerDomain.OwnerStatementStatusPendingReview {
		t.Errorf("expected pending_review, got %s", result.Status)
	}
	if result.OpenedForReviewAt == nil {
		t.Error("OpenedForReviewAt should be set")
	}
}

func TestService_OpenForReview_ReturnsErrorWhenNotFound(t *testing.T) {
	svc, _, _, _, _ := setupStatementService()
	_, err := svc.OpenForReview(context.Background(), domain.NewID(), domain.NewID(), domain.NewID())
	if err == nil {
		t.Fatal("expected error for missing statement")
	}
}

// ========== FinalizeStatement service test ==========

func TestService_FinalizeStatement_BuildsSnapshot(t *testing.T) {
	svc, financialRepo, ownerRepo, _, _ := setupStatementService()

	tenantID := domain.NewID()
	ownerID := domain.NewID()
	actorID := domain.NewID()
	createTestOwner(ownerRepo, tenantID, ownerID)
	stmt := seedDraftStatement(financialRepo, tenantID, ownerID)

	// Move to pending_review first
	_, err := svc.OpenForReview(context.Background(), stmt.ID, tenantID, actorID)
	if err != nil {
		t.Fatalf("OpenForReview failed: %v", err)
	}

	result, err := svc.FinalizeStatement(context.Background(), stmt.ID, tenantID, actorID)
	if err != nil {
		t.Fatalf("FinalizeStatement failed: %v", err)
	}
	if result.Status != ownerDomain.OwnerStatementStatusFinalized {
		t.Errorf("expected finalized, got %s", result.Status)
	}
	if result.SnapshotLineItems == nil {
		t.Error("SnapshotLineItems should be populated after finalization")
	}
}

func TestService_FinalizeStatement_FailsFromDraft(t *testing.T) {
	svc, financialRepo, ownerRepo, _, _ := setupStatementService()

	tenantID := domain.NewID()
	ownerID := domain.NewID()
	createTestOwner(ownerRepo, tenantID, ownerID)
	stmt := seedDraftStatement(financialRepo, tenantID, ownerID)

	_, err := svc.FinalizeStatement(context.Background(), stmt.ID, tenantID, domain.NewID())
	if err == nil {
		t.Fatal("expected error finalizing from draft")
	}
}

// ========== DiscardStatement service test ==========

func TestService_DiscardStatement_FromDraft(t *testing.T) {
	svc, financialRepo, ownerRepo, _, _ := setupStatementService()

	tenantID := domain.NewID()
	ownerID := domain.NewID()
	createTestOwner(ownerRepo, tenantID, ownerID)
	stmt := seedDraftStatement(financialRepo, tenantID, ownerID)

	result, err := svc.DiscardStatement(context.Background(), stmt.ID, DiscardRequest{Reason: "wrong period"}, tenantID, domain.NewID())
	if err != nil {
		t.Fatalf("DiscardStatement failed: %v", err)
	}
	if result.Status != ownerDomain.OwnerStatementStatusDiscarded {
		t.Errorf("expected discarded, got %s", result.Status)
	}
}

// ========== ReopenStatement service test ==========

func TestService_ReopenStatement_FromSent(t *testing.T) {
	svc, financialRepo, ownerRepo, _, _ := setupStatementService()

	tenantID := domain.NewID()
	ownerID := domain.NewID()
	actorID := domain.NewID()
	createTestOwner(ownerRepo, tenantID, ownerID)
	stmt := seedDraftStatement(financialRepo, tenantID, ownerID)

	_, _ = svc.OpenForReview(context.Background(), stmt.ID, tenantID, actorID)
	_, _ = svc.FinalizeStatement(context.Background(), stmt.ID, tenantID, actorID)
	_, _ = svc.MarkStatementSent(context.Background(), stmt.ID, tenantID, actorID)

	result, err := svc.ReopenStatement(context.Background(), stmt.ID, ReopenRequest{Reason: "correction needed"}, tenantID, actorID)
	if err != nil {
		t.Fatalf("ReopenStatement failed: %v", err)
	}
	if result.Status != ownerDomain.OwnerStatementStatusPendingReview {
		t.Errorf("expected pending_review after reopen, got %s", result.Status)
	}
}

func TestService_ReopenStatement_FailsWithEmptyReason(t *testing.T) {
	svc, financialRepo, ownerRepo, _, _ := setupStatementService()

	tenantID := domain.NewID()
	ownerID := domain.NewID()
	actorID := domain.NewID()
	createTestOwner(ownerRepo, tenantID, ownerID)
	stmt := seedDraftStatement(financialRepo, tenantID, ownerID)

	_, _ = svc.OpenForReview(context.Background(), stmt.ID, tenantID, actorID)
	_, _ = svc.FinalizeStatement(context.Background(), stmt.ID, tenantID, actorID)
	_, _ = svc.MarkStatementSent(context.Background(), stmt.ID, tenantID, actorID)

	_, err := svc.ReopenStatement(context.Background(), stmt.ID, ReopenRequest{Reason: ""}, tenantID, actorID)
	if err == nil {
		t.Fatal("expected error for empty reason")
	}
}

// ========== DeferLineItem service test ==========

func TestService_DeferLineItem_InPendingReview(t *testing.T) {
	svc, financialRepo, ownerRepo, _, _ := setupStatementService()

	tenantID := domain.NewID()
	ownerID := domain.NewID()
	actorID := domain.NewID()
	createTestOwner(ownerRepo, tenantID, ownerID)
	stmt := seedDraftStatement(financialRepo, tenantID, ownerID)

	_, _ = svc.OpenForReview(context.Background(), stmt.ID, tenantID, actorID)

	entryID := domain.NewID()
	result, err := svc.DeferLineItem(context.Background(), stmt.ID, DeferLineItemRequest{
		LedgerEntryID: entryID,
		Reason:        "defer to May",
	}, tenantID, actorID)
	if err != nil {
		t.Fatalf("DeferLineItem failed: %v", err)
	}
	if _, exists := result.DeferredLineItemIDs[entryID.String()]; !exists {
		t.Error("entry should appear in DeferredLineItemIDs")
	}
}

// ========== AnnotateLineItem service test ==========

func TestService_AnnotateLineItem_InPendingReview(t *testing.T) {
	svc, financialRepo, ownerRepo, _, _ := setupStatementService()

	tenantID := domain.NewID()
	ownerID := domain.NewID()
	actorID := domain.NewID()
	createTestOwner(ownerRepo, tenantID, ownerID)
	stmt := seedDraftStatement(financialRepo, tenantID, ownerID)

	_, _ = svc.OpenForReview(context.Background(), stmt.ID, tenantID, actorID)

	entryID := domain.NewID()
	result, err := svc.AnnotateLineItem(context.Background(), stmt.ID, AnnotateLineItemRequest{
		LedgerEntryID: entryID,
		Note:          "invoice cross-checked",
	}, tenantID, actorID)
	if err != nil {
		t.Fatalf("AnnotateLineItem failed: %v", err)
	}
	if _, exists := result.LineItemAnnotations[entryID.String()]; !exists {
		t.Error("annotation should appear in LineItemAnnotations")
	}
}

// ========== RefreshFromLedger service test ==========

func TestService_RefreshFromLedger_AllowedInDraft(t *testing.T) {
	svc, financialRepo, ownerRepo, _, _ := setupStatementService()

	tenantID := domain.NewID()
	ownerID := domain.NewID()
	createTestOwner(ownerRepo, tenantID, ownerID)
	stmt := seedDraftStatement(financialRepo, tenantID, ownerID)

	// No ledger integration wired — should still succeed (noop refresh)
	result, err := svc.RefreshFromLedger(context.Background(), stmt.ID, tenantID, domain.NewID())
	if err != nil {
		t.Fatalf("RefreshFromLedger failed: %v", err)
	}
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestService_RefreshFromLedger_BlockedWhenFinalized(t *testing.T) {
	svc, financialRepo, ownerRepo, _, _ := setupStatementService()

	tenantID := domain.NewID()
	ownerID := domain.NewID()
	actorID := domain.NewID()
	createTestOwner(ownerRepo, tenantID, ownerID)
	stmt := seedDraftStatement(financialRepo, tenantID, ownerID)

	_, _ = svc.OpenForReview(context.Background(), stmt.ID, tenantID, actorID)
	_, _ = svc.FinalizeStatement(context.Background(), stmt.ID, tenantID, actorID)

	_, err := svc.RefreshFromLedger(context.Background(), stmt.ID, tenantID, actorID)
	if err == nil {
		t.Fatal("expected error refreshing a finalized statement")
	}
}
