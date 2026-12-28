package services

// Phase 9 — owner statement review/finalize lifecycle service methods.
// These extend OwnerStatementService without touching Phase 11 reporting methods.

import (
	"context"
	"encoding/json"
	"fmt"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// ========== Phase 9 request types ==========

// DeferLineItemRequest carries the ledger entry to defer and a mandatory reason.
type DeferLineItemRequest struct {
	LedgerEntryID domain.ID `json:"ledger_entry_id"`
	Reason        string    `json:"reason"`
}

// AnnotateLineItemRequest carries the ledger entry to annotate and the note text.
type AnnotateLineItemRequest struct {
	LedgerEntryID domain.ID `json:"ledger_entry_id"`
	Note          string    `json:"note"`
}

// DiscardRequest carries the reason for discarding a statement.
type DiscardRequest struct {
	Reason string `json:"reason"`
}

// ReopenRequest carries the reason for reopening a sent statement.
type ReopenRequest struct {
	Reason string `json:"reason"`
}

// ========== Phase 9 service methods ==========

// OpenForReview transitions a draft statement to pending_review, refreshing
// the ledger-sourced expense totals before the transition.
func (s *OwnerStatementService) OpenForReview(
	ctx context.Context,
	id, tenantID, actorID domain.ID,
) (*ownerDomain.OwnerStatement, error) {
	s.logger.Info("Opening statement for review",
		domain.Field{Key: "statement_id", Value: id},
		domain.Field{Key: "tenant_id", Value: tenantID},
	)

	statement, err := s.financialRepo.GetStatementByID(ctx, tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get statement: %w", err)
	}

	// Refresh ledger-sourced totals before transitioning.
	if refreshErr := s.refreshLedgerTotals(ctx, statement, tenantID); refreshErr != nil {
		s.logger.Warn("Failed to refresh ledger totals before opening for review (non-fatal)",
			domain.Field{Key: "statement_id", Value: id},
			domain.Field{Key: "error", Value: refreshErr.Error()},
		)
	}

	if err := statement.OpenForReview(actorID); err != nil {
		return nil, err
	}

	statement.UpdatedBy = actorID
	if err := s.stmtTxWriter.UpdateStatementWithEvents(ctx, statement); err != nil {
		return nil, err
	}

	return statement, nil
}

// DeferLineItem marks a ledger entry as deferred to the next period.
func (s *OwnerStatementService) DeferLineItem(
	ctx context.Context,
	id domain.ID,
	req DeferLineItemRequest,
	tenantID, actorID domain.ID,
) (*ownerDomain.OwnerStatement, error) {
	s.logger.Info("Deferring line item from statement",
		domain.Field{Key: "statement_id", Value: id},
		domain.Field{Key: "ledger_entry_id", Value: req.LedgerEntryID},
	)

	statement, err := s.financialRepo.GetStatementByID(ctx, tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get statement: %w", err)
	}

	if err := statement.DeferLineItem(req.LedgerEntryID, req.Reason); err != nil {
		return nil, err
	}

	statement.UpdatedBy = actorID
	if err := s.stmtTxWriter.UpdateStatementWithEvents(ctx, statement); err != nil {
		return nil, err
	}

	return statement, nil
}

// AnnotateLineItem attaches an admin note to a ledger entry on the statement.
func (s *OwnerStatementService) AnnotateLineItem(
	ctx context.Context,
	id domain.ID,
	req AnnotateLineItemRequest,
	tenantID, actorID domain.ID,
) (*ownerDomain.OwnerStatement, error) {
	s.logger.Info("Annotating line item on statement",
		domain.Field{Key: "statement_id", Value: id},
		domain.Field{Key: "ledger_entry_id", Value: req.LedgerEntryID},
	)

	statement, err := s.financialRepo.GetStatementByID(ctx, tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get statement: %w", err)
	}

	if err := statement.AnnotateLineItem(req.LedgerEntryID, req.Note); err != nil {
		return nil, err
	}

	statement.UpdatedBy = actorID
	if err := s.stmtTxWriter.UpdateStatementWithEvents(ctx, statement); err != nil {
		return nil, err
	}

	return statement, nil
}

// FinalizeStatement transitions a statement from pending_review to finalized, building
// a snapshot of the current line-item data so that future ledger edits do not
// retroactively change the issued statement.
func (s *OwnerStatementService) FinalizeStatement(
	ctx context.Context,
	id, tenantID, actorID domain.ID,
) (*ownerDomain.OwnerStatement, error) {
	s.logger.Info("Finalizing statement",
		domain.Field{Key: "statement_id", Value: id},
		domain.Field{Key: "tenant_id", Value: tenantID},
	)

	statement, err := s.financialRepo.GetStatementByID(ctx, tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get statement: %w", err)
	}

	// The line items are not persisted, so rebuild them before they are frozen
	// into the snapshot; otherwise the snapshot would hold no rent lines.
	s.hydrateLineItems(ctx, statement)
	snapshot := buildLineItemSnapshot(statement)

	if err := statement.Finalize(actorID, snapshot); err != nil {
		return nil, err
	}

	statement.UpdatedBy = actorID
	if err := s.stmtTxWriter.UpdateStatementWithEvents(ctx, statement); err != nil {
		return nil, err
	}

	return statement, nil
}

// MarkStatementSent transitions a finalized statement to sent.
func (s *OwnerStatementService) MarkStatementSent(
	ctx context.Context,
	id, tenantID, actorID domain.ID,
) (*ownerDomain.OwnerStatement, error) {
	s.logger.Info("Marking statement as sent",
		domain.Field{Key: "statement_id", Value: id},
	)

	statement, err := s.financialRepo.GetStatementByID(ctx, tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get statement: %w", err)
	}

	if err := statement.MarkSent(actorID); err != nil {
		return nil, err
	}

	statement.UpdatedBy = actorID
	if err := s.stmtTxWriter.UpdateStatementWithEvents(ctx, statement); err != nil {
		return nil, err
	}

	return statement, nil
}

// DiscardStatement transitions a draft or pending_review statement to discarded.
func (s *OwnerStatementService) DiscardStatement(
	ctx context.Context,
	id domain.ID,
	req DiscardRequest,
	tenantID, actorID domain.ID,
) (*ownerDomain.OwnerStatement, error) {
	s.logger.Info("Discarding statement",
		domain.Field{Key: "statement_id", Value: id},
	)

	statement, err := s.financialRepo.GetStatementByID(ctx, tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get statement: %w", err)
	}

	if err := statement.Discard(actorID, req.Reason); err != nil {
		return nil, err
	}

	statement.UpdatedBy = actorID
	if err := s.stmtTxWriter.UpdateStatementWithEvents(ctx, statement); err != nil {
		return nil, err
	}

	return statement, nil
}

// ReopenStatement transitions a sent statement back to pending_review.
func (s *OwnerStatementService) ReopenStatement(
	ctx context.Context,
	id domain.ID,
	req ReopenRequest,
	tenantID, actorID domain.ID,
) (*ownerDomain.OwnerStatement, error) {
	s.logger.Info("Reopening statement",
		domain.Field{Key: "statement_id", Value: id},
		domain.Field{Key: "reason", Value: req.Reason},
	)

	statement, err := s.financialRepo.GetStatementByID(ctx, tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get statement: %w", err)
	}

	if err := statement.Reopen(actorID, req.Reason); err != nil {
		return nil, err
	}

	statement.UpdatedBy = actorID
	if err := s.stmtTxWriter.UpdateStatementWithEvents(ctx, statement); err != nil {
		return nil, err
	}

	return statement, nil
}

// RefreshFromLedger re-queries the ledger for up-to-date expense totals and
// persists the updated scalars. Only allowed in draft or pending_review.
// It does NOT change line-item rows — only the TotalExpenses / NetAmount / AmountDue scalars.
func (s *OwnerStatementService) RefreshFromLedger(
	ctx context.Context,
	id, tenantID, actorID domain.ID,
) (*ownerDomain.OwnerStatement, error) {
	s.logger.Info("Refreshing statement from ledger",
		domain.Field{Key: "statement_id", Value: id},
	)

	statement, err := s.financialRepo.GetStatementByID(ctx, tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get statement: %w", err)
	}

	if !statement.IsEditable() {
		return nil, domain.NewDomainError("invalid_statement_transition",
			fmt.Sprintf("cannot refresh: statement is in status '%s', expected 'draft' or 'pending_review'", statement.Status))
	}

	if refreshErr := s.refreshLedgerTotals(ctx, statement, tenantID); refreshErr != nil {
		return nil, fmt.Errorf("failed to refresh ledger totals: %w", refreshErr)
	}

	statement.UpdatedBy = actorID
	// No domain events are emitted by a ledger refresh; UpdateStatementWithEvents
	// simply persists (flushing zero events).
	if err := s.stmtTxWriter.UpdateStatementWithEvents(ctx, statement); err != nil {
		return nil, err
	}

	return statement, nil
}

// ========== internal helpers ==========

// refreshLedgerTotals re-queries SumOwnerExpensesByPeriod and updates the
// statement's TotalExpenses + recalculates derived totals. Non-fatal if the
// ledger integration is not yet wired (falls back silently).
func (s *OwnerStatementService) refreshLedgerTotals(
	ctx context.Context,
	statement *ownerDomain.OwnerStatement,
	tenantID domain.ID,
) error {
	// Line items are not persisted (F10): a statement reloaded from the database
	// has none, so recalculating from it would zero the rent and expenses that
	// generation saved. Rebuild them from the aggregator first.
	if s.hydrateLineItems(ctx, statement) {
		return nil
	}

	if s.ledgerRepo == nil || s.ownerAccountRepo == nil {
		return nil
	}

	ownerAccount, err := s.ownerAccountRepo.GetActiveByOwner(ctx, statement.OwnerID, tenantID)
	if err != nil {
		s.logger.Debug("Owner has no active financial account; skipping ledger refresh",
			domain.Field{Key: "owner_id", Value: statement.OwnerID},
		)
		return nil
	}

	ledgerTotal, err := s.ledgerRepo.SumOwnerExpensesByPeriod(
		ctx,
		ownerAccount.ID,
		tenantID,
		statement.Period.StartDate,
		statement.Period.EndDate,
	)
	if err != nil {
		return fmt.Errorf("SumOwnerExpensesByPeriod failed: %w", err)
	}

	statement.TotalExpenses = ledgerTotal
	statement.RecalculateAmounts()
	return nil
}

// hydrateLineItems rebuilds the statement's rental-income and expense lines from
// the aggregator, the same source generation and GetStatement use, then
// recalculates the totals. It reports whether it did so; with no aggregator, or
// when it fails, the statement is left untouched.
func (s *OwnerStatementService) hydrateLineItems(ctx context.Context, statement *ownerDomain.OwnerStatement) bool {
	if s.stmtAggregator == nil {
		return false
	}
	snap, err := s.runAggregatorForStatement(ctx, statement)
	if err != nil {
		s.logger.Warn("could not rebuild statement line items from the aggregator",
			domain.Field{Key: "statement_id", Value: statement.ID},
			domain.Field{Key: "error", Value: err.Error()},
		)
		return false
	}
	statement.RentalIncomes = projectIncomesFromSnapshot(snap, statement)
	statement.Expenses = projectExpensesFromSnapshot(snap, statement)
	statement.RecalculateAmounts()
	return true
}

// buildLineItemSnapshot serialises the statement's current financial summary into
// an immutable JSONMap that will be stored as snapshot_line_items on finalisation.
func buildLineItemSnapshot(s *ownerDomain.OwnerStatement) domain.JSONMap {
	// Collect rental income rows.
	incomes := make([]map[string]interface{}, 0, len(s.RentalIncomes))
	for _, ri := range s.RentalIncomes {
		incomes = append(incomes, map[string]interface{}{
			"id":               ri.ID.String(),
			"property_id":      ri.PropertyID.String(),
			"property_address": ri.PropertyAddress,
			"rent_period":      ri.RentPeriod,
			"rent_received":    ri.RentReceived,
			"commission":       ri.CommissionAmount,
		})
	}

	// Collect expense rows (only non-deferred at snapshot time).
	expenses := make([]map[string]interface{}, 0, len(s.Expenses))
	for _, ex := range s.Expenses {
		expenses = append(expenses, map[string]interface{}{
			"id":          ex.ID.String(),
			"category":    ex.Category,
			"description": ex.Description,
			"amount":      ex.Amount,
			"approved":    ex.IsApproved,
		})
	}

	// Collect adjustment rows.
	adjustments := make([]map[string]interface{}, 0, len(s.Adjustments))
	for _, adj := range s.Adjustments {
		adjustments = append(adjustments, map[string]interface{}{
			"id":          adj.ID.String(),
			"description": adj.Description,
			"amount":      adj.Amount,
			"is_credit":   adj.IsCredit,
		})
	}

	snapshot := domain.JSONMap{
		"gross_rental_income": moneyToMap(s.GrossRentalIncome),
		"total_expenses":      moneyToMap(s.TotalExpenses),
		"agency_commission":   moneyToMap(s.AgencyCommission),
		"net_amount":          moneyToMap(s.NetAmount),
		"tax_amount":          moneyToMap(s.TaxAmount),
		"amount_due":          moneyToMap(s.AmountDue),
		"rental_incomes":      incomes,
		"expenses":            expenses,
		"adjustments":         adjustments,
	}
	return snapshot
}

// moneyToMap converts a domain.Money to a plain map for JSON serialisation inside snapshot.
func moneyToMap(m domain.Money) map[string]interface{} {
	// Round-trip through JSON to get the canonical representation without
	// pulling in the Money type (which has a custom marshaller already).
	b, _ := json.Marshal(m)
	var out map[string]interface{}
	_ = json.Unmarshal(b, &out)
	return out
}
