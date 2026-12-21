package services

// Wave 2.5 — OwnerStatementService.Supersede
//
// Called by PaymentService.Reverse (Wave 2) when a reversed payment was
// included in an already-issued owner statement. The original statement is
// locked (status → superseded) and a corrected revision is generated for the
// same (owner_id, period). The corrected revision has revision_number = N+1
// and a back-link supersedes_statement_id pointing at the original.
//
// Wave 2 calls this method; Wave 2.5 only provides the service surface.

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// SupersedeRequest carries the parameters needed to supersede a statement.
type SupersedeRequest struct {
	// Reason is mandatory — it is stored on the original (locked) statement and
	// carried over to the corrected revision's PDF header.
	Reason string `json:"reason"`
}

// SupersedeResult is returned by Supersede and contains both the now-locked
// original and the freshly generated corrected revision.
type SupersedeResult struct {
	// Original is the statement that was superseded (status = superseded).
	Original *ownerDomain.OwnerStatement `json:"original"`
	// Revision is the newly generated corrected statement (revision_number = N+1).
	Revision *ownerDomain.OwnerStatement `json:"revision"`
}

// Supersede locks the existing statement and emits a new revision for the same
// (owner_id, period). The new revision has revision_number = original.revision_number+1
// and the back-link supersedes_statement_id pointing at the original. The
// original gains superseded_by_statement_id pointing at the new revision.
//
// Returns 409 (via domain error "statement_already_superseded") if the
// statement has already been superseded. Returns 404 if the statement is not
// found. Returns a domain error if the statement cannot be superseded (e.g. it
// is still in draft status).
func (s *OwnerStatementService) Supersede(
	ctx context.Context,
	originalStatementID domain.ID,
	actorID, tenantID domain.ID,
	reason string,
) (*SupersedeResult, error) {
	return s.supersede(ctx, originalStatementID, actorID, tenantID, reason, false)
}

// supersede locks the original and creates the corrected revision. forReview
// leaves the revision a draft (an amendment goes through review); otherwise it
// is issued directly (e.g. a reversed payment).
func (s *OwnerStatementService) supersede(
	ctx context.Context,
	originalStatementID domain.ID,
	actorID, tenantID domain.ID,
	reason string,
	forReview bool,
) (*SupersedeResult, error) {
	s.logger.Info("Superseding owner statement",
		domain.Field{Key: "statement_id", Value: originalStatementID},
		domain.Field{Key: "tenant_id", Value: tenantID},
		domain.Field{Key: "actor_id", Value: actorID},
		domain.Field{Key: "reason", Value: reason},
	)

	if reason == "" {
		return nil, domain.NewDomainError("invalid_supersede_reason", "reason is required when superseding a statement")
	}

	// Step 1: Load the original statement.
	original, err := s.financialRepo.GetStatementByID(ctx, tenantID, originalStatementID)
	if err != nil {
		return nil, err
	}

	// Step 2: Verify it can be superseded (domain guard).
	// The domain Supersede method already returns "statement_already_superseded"
	// for the idempotency case; we surface it here at the service layer too so
	// Wave 2 handlers can map it cleanly to HTTP 409.
	if !original.CanBeSuperseded() {
		if original.Status == ownerDomain.OwnerStatementStatusSuperseded {
			return nil, domain.NewDomainError("statement_already_superseded",
				fmt.Sprintf("statement %s has already been superseded", originalStatementID))
		}
		return nil, domain.NewDomainError("invalid_statement_transition",
			fmt.Sprintf("cannot supersede: statement is in status '%s', expected one of 'issued', 'sent', 'viewed', 'finalized'", original.Status))
	}

	// Step 3: Apply the domain transition (sets status=superseded, superseded_at,
	// supersede_reason, emits event).
	if err := original.Supersede(actorID, reason); err != nil {
		return nil, err
	}
	original.UpdatedBy = actorID

	// Step 4: Build the corrected revision for the same (owner_id, period). These
	// are reads + in-memory compute; the persistence happens in one tx below.
	currency := original.AmountDue.Currency
	if currency == "" {
		currency = s.config.DefaultCurrency
	}

	commissionRate := s.config.DefaultCommissionRate
	taxRate := original.TaxRate

	genReq := GenerateStatementRequest{
		OwnerID:        original.OwnerID,
		StatementType:  original.StatementType,
		Period:         original.Period,
		Currency:       currency,
		CommissionRate: &commissionRate,
		TaxRate:        &taxRate,
		TaxManagement:  original.TaxManagement,
		TenantID:       tenantID,
		GeneratedBy:    actorID,
		IncludeEmpty:   true,
	}

	owner, err := s.ownerRepo.GetByID(ctx, tenantID, original.OwnerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get owner for revision generation: %w", err)
	}

	revision := ownerDomain.NewOwnerStatement(
		original.OwnerID,
		tenantID,
		actorID,
		fmt.Sprintf("%s %s", owner.FirstName, owner.LastName),
		owner.Email,
		original.StatementType,
		original.Period,
		currency,
	)

	// Set revision-specific fields
	revision.RevisionNumber = original.RevisionNumber + 1
	revision.SupersedesStatementID = &original.ID
	revision.TaxManagement = original.TaxManagement
	revision.TaxRate = original.TaxRate
	revision.Notes = original.Notes

	// Populate with fresh data
	if err := s.populateStatementData(ctx, revision, genReq); err != nil {
		return nil, fmt.Errorf("failed to populate revision statement data: %w", err)
	}

	// Transition revision to issued in memory (persisted directly by CreateStatement
	// below). Non-fatal: on error the revision is still created in its current state.
	// An amendment's revision stays a draft: AmendStatement opens it for review.
	if !forReview {
		if err := revision.UpdateStatus(ownerDomain.StatementStatusIssued, &actorID, "Revised statement generated", ""); err != nil {
			s.logger.Warn("Failed to update revision status to issued (non-fatal)",
				domain.Field{Key: "revision_id", Value: revision.ID},
				domain.Field{Key: "error", Value: err.Error()},
			)
		}
	}

	// Step 5: Write the forward link on the original (in memory, persisted with the
	// superseded status in the single update below).
	original.SupersededByStatementID = &revision.ID
	original.UpdatedBy = actorID

	// Persist atomically: update the superseded original (+ forward link) and its
	// events, and create the issued revision — all in one transaction. GAP A:
	// the revision's statement number is reserved gap-free on that SAME
	// transaction via persistNewStatement, so a failed persist also releases
	// the reserved sequence value.
	if err := s.persistNewStatement(ctx, revision, func(ctx context.Context) error {
		return s.stmtTxWriter.PersistSupersede(ctx, original, revision)
	}); err != nil {
		return nil, err
	}

	result := SupersedeResult{Original: original, Revision: revision}

	s.logger.Info("Owner statement superseded successfully",
		domain.Field{Key: "original_id", Value: result.Original.ID},
		domain.Field{Key: "revision_id", Value: result.Revision.ID},
		domain.Field{Key: "revision_number", Value: result.Revision.RevisionNumber},
	)

	return &result, nil
}

// ErrStatementNotSent: only a statement already sent is amended with a
// revision; one not yet sent is returned to review instead.
var ErrStatementNotSent = domain.NewDomainError("STATEMENT_NOT_SENT",
	"only a sent statement is amended; return a statement that is not sent yet to review instead")

// AmendStatement corrects a statement already sent to the owner: the sent
// statement is locked (superseded) as the record of what the owner received,
// and a corrected revision for the same period is created from the current
// ledger, numbered anew and linked to it. The revision always waits for review
// (reason recorded), then is approved and sent like any statement.
func (s *OwnerStatementService) AmendStatement(ctx context.Context, id, tenantID, actorID domain.ID, reason string) (*SupersedeResult, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return nil, domain.NewDomainError("invalid_supersede_reason", "a reason is required to amend a statement")
	}
	original, err := s.financialRepo.GetStatementByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if original.Status != ownerDomain.OwnerStatementStatusSent && original.Status != ownerDomain.StatementStatusSent {
		return nil, ErrStatementNotSent
	}
	res, err := s.supersede(ctx, id, actorID, tenantID, reason, true)
	if err != nil {
		return nil, err
	}
	opened, err := s.OpenForReview(ctx, res.Revision.ID, tenantID, actorID)
	if err != nil {
		return res, fmt.Errorf("revision created but not opened for review: %w", err)
	}
	meta := map[string]interface{}{}
	if len(opened.Metadata) > 0 {
		_ = json.Unmarshal(opened.Metadata, &meta)
	}
	meta["review_reasons"] = []ReviewReason{{Code: ReviewReasonAmendment, Note: reason, Replaces: original.StatementNumber}}
	if raw, mErr := json.Marshal(meta); mErr == nil {
		opened.Metadata = raw
		if uErr := s.financialRepo.UpdateStatement(ctx, opened); uErr != nil {
			s.logger.Warn("amendment reason not recorded on the revision",
				domain.Field{Key: "revision_id", Value: opened.ID}, domain.Field{Key: "error", Value: uErr.Error()})
		}
	}
	res.Revision = opened
	return res, nil
}

// ReturnToReview takes a finalized statement that has not been sent back to
// review, so it can be corrected before it is finalized again.
func (s *OwnerStatementService) ReturnToReview(ctx context.Context, id, tenantID, actorID domain.ID, reason string) (*ownerDomain.OwnerStatement, error) {
	statement, err := s.financialRepo.GetStatementByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if err := statement.ReturnToReview(actorID, strings.TrimSpace(reason)); err != nil {
		return nil, err
	}
	statement.UpdatedBy = actorID
	if err := s.stmtTxWriter.UpdateStatementWithEvents(ctx, statement); err != nil {
		return nil, err
	}
	return statement, nil
}
