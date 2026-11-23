package services

// Wave 5 Alt-B implementations for AgencyAccountService (P4.12 / P4.13).

import (
	"context"
	"fmt"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// postIncomeAltB is the Alt-B path for PostIncome (P4.12). Creates a Transaction with
// category agency_commission_earned and projects it within the same transaction.
// The projector's deriveAgencyCommission produces:
//
//	Leg 0 (debit)  — agency_cash               : commission received into cash
//	Leg 1 (credit) — agency_commission_revenue : commission income earned
//
// Phase B: the unit-of-work now runs on pgx (database.RunInTenantTx over s.pilotPool)
// instead of GORM — CreateTransactionOnTx + ProjectInlineOnTx + the agency-account pgx
// writer port + outbox.SaveEventOnTx. agency_commission_earned is not resolved by
// resolveAccountIDs (only rent_collection / owner_period_payout are), so the projector
// inserts placeholder-id legs and skips balance updates — the caller here is the SOLE
// balance authority. The account is resolved via GetOrCreateOnTx (create-on-first-
// income, mirroring the legacy GetOrCreate) and then re-read under a FOR UPDATE row
// lock (GetByIDForUpdateOnTx) so concurrent income posts serialize on the balance
// write. Balance math, event order, and the synthetic-entry return are preserved.
func (s *AgencyAccountService) postIncomeAltB(ctx context.Context, req PostIncomeRequest, tenantID, postedBy sharedDomain.ID) (*domain.LedgerEntry, error) {
	var entry *domain.LedgerEntry

	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		account, accErr := s.pgxWriter.GetOrCreateCtx(txCtx, tenantID, postedBy, req.Amount.Currency)
		if accErr != nil {
			return fmt.Errorf("failed to get agency account: %w", accErr)
		}
		if account.IsClosed() {
			return sharedDomain.NewDomainError("account_closed", "Cannot post to a closed agency account")
		}

		// Row-locked authoritative re-read for the balance update (the caller is the
		// sole balance authority for agency_commission_earned).
		locked, lockErr := s.pgxWriter.GetByIDForUpdate(txCtx, account.GetID(), tenantID)
		if lockErr != nil {
			return fmt.Errorf("failed to lock agency account for balance update: %w", lockErr)
		}

		sourceID := locked.GetID()
		if req.SourceID != nil {
			sourceID = *req.SourceID
		}
		sourceType := req.SourceType
		if sourceType == "" {
			sourceType = "agency_income"
		}

		propertyID := tenantID // fallback when req.PropertyID is nil
		if req.PropertyID != nil {
			propertyID = *req.PropertyID
		}

		txReq := CreateTransactionRequest{
			TransactionType: "agency_income",
			Category:        domain.CategoryAgencyCommissionEarned,
			Description:     req.Description,
			Amount:          req.Amount,
			ClientID:        tenantID,
			ClientName:      tenantID.String(),
			AgentID:         postedBy,
			AgentName:       postedBy.String(),
			PropertyID:      propertyID,
			PropertyTitle:   "agency_income",
			SourceType:      sourceType,
			SourceID:        &sourceID,
		}

		createdTx, txErr := s.transactionService.CreateTransactionCtx(txCtx, txReq, tenantID, postedBy)
		if txErr != nil {
			return fmt.Errorf("failed to create income transaction: %w", txErr)
		}

		if projErr := s.ledgerProjector.ProjectInlineCtx(txCtx, createdTx); projErr != nil {
			return fmt.Errorf("failed to project income transaction to ledger: %w", projErr)
		}

		// Update account balance.
		newBalance, balErr := locked.Balance.Add(req.Amount)
		if balErr != nil {
			return fmt.Errorf("failed to calculate new balance: %w", balErr)
		}
		locked.UpdateBalance(newBalance)
		if updateErr := s.pgxWriter.UpdateCtx(txCtx, locked); updateErr != nil {
			return fmt.Errorf("failed to update agency account: %w", updateErr)
		}
		for _, ev := range locked.GetEvents() {
			if saveErr := s.outboxStore.SaveEventCtx(txCtx, ev); saveErr != nil {
				return fmt.Errorf("failed to save event to outbox: %w", saveErr)
			}
		}

		// Return a synthetic LedgerEntry for API compatibility.
		var entryErr error
		entry, entryErr = domain.NewLedgerEntry(
			locked.GetID(),
			domain.AccountTypeAgency,
			domain.LedgerEntryTypeCredit,
			req.Category,
			req.Description,
			req.Amount,
			newBalance,
			createdTx.ID,
			tenantID,
			postedBy,
			req.OccurredAt,
		)
		if entryErr != nil {
			return fmt.Errorf("failed to build synthetic ledger entry: %w", entryErr)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return entry, nil
}

// postExpenseAltB is the Alt-B path for PostExpense (P4.13). Creates a Transaction with
// category vendor_payment and source_type "agency_expense", then calls ProjectInline.
// The projector's default accrual shape applies (source_type "agency_expense" doesn't
// match "expense_payment" or "expense_void", so falls through to the default case):
//
//	Leg 0 (debit)  — agency (expense_account)  : we incurred the expense
//	Leg 1 (credit) — vendor (vendor_account)   : we now owe the vendor
func (s *AgencyAccountService) postExpenseAltB(ctx context.Context, req PostExpenseRequest, tenantID, postedBy sharedDomain.ID) (*domain.LedgerEntry, error) {
	var entry *domain.LedgerEntry

	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		account, accErr := s.pgxWriter.GetOrCreateCtx(txCtx, tenantID, postedBy, req.Amount.Currency)
		if accErr != nil {
			return fmt.Errorf("failed to get agency account: %w", accErr)
		}
		if account.IsClosed() {
			return sharedDomain.NewDomainError("account_closed", "Cannot post to a closed agency account")
		}

		// Row-locked authoritative re-read for the balance update (the caller is the
		// sole balance authority for agency vendor-payment; the vendor leg is a
		// projector placeholder with no balance write).
		locked, lockErr := s.pgxWriter.GetByIDForUpdate(txCtx, account.GetID(), tenantID)
		if lockErr != nil {
			return fmt.Errorf("failed to lock agency account for balance update: %w", lockErr)
		}

		sourceID := locked.GetID()
		if req.SourceID != nil {
			sourceID = *req.SourceID
		}
		// source_type "agency_expense" falls through to the accrual default in deriveVendorPayment.
		sourceType := "agency_expense"
		if req.SourceType != "" {
			sourceType = req.SourceType
		}

		propertyID := tenantID
		if req.PropertyID != nil {
			propertyID = *req.PropertyID
		}

		txReq := CreateTransactionRequest{
			TransactionType: "agency_expense",
			Category:        domain.CategoryVendorPayment,
			Description:     req.Description,
			Amount:          req.Amount,
			ClientID:        tenantID,
			ClientName:      tenantID.String(),
			AgentID:         postedBy,
			AgentName:       postedBy.String(),
			PropertyID:      propertyID,
			PropertyTitle:   "agency_expense",
			SourceType:      sourceType,
			SourceID:        &sourceID,
		}

		createdTx, txErr := s.transactionService.CreateTransactionCtx(txCtx, txReq, tenantID, postedBy)
		if txErr != nil {
			return fmt.Errorf("failed to create expense transaction: %w", txErr)
		}

		if projErr := s.ledgerProjector.ProjectInlineCtx(txCtx, createdTx); projErr != nil {
			return fmt.Errorf("failed to project expense transaction to ledger: %w", projErr)
		}

		// Update account balance.
		newBalance, balErr := locked.Balance.Subtract(req.Amount)
		if balErr != nil {
			return fmt.Errorf("failed to calculate new balance: %w", balErr)
		}
		locked.UpdateBalance(newBalance)
		if updateErr := s.pgxWriter.UpdateCtx(txCtx, locked); updateErr != nil {
			return fmt.Errorf("failed to update agency account: %w", updateErr)
		}
		for _, ev := range locked.GetEvents() {
			if saveErr := s.outboxStore.SaveEventCtx(txCtx, ev); saveErr != nil {
				return fmt.Errorf("failed to save event to outbox: %w", saveErr)
			}
		}

		var entryErr error
		entry, entryErr = domain.NewLedgerEntry(
			locked.GetID(),
			domain.AccountTypeAgency,
			domain.LedgerEntryTypeDebit,
			req.Category,
			req.Description,
			req.Amount.Negate(),
			newBalance,
			createdTx.ID,
			tenantID,
			postedBy,
			req.OccurredAt,
		)
		if entryErr != nil {
			return fmt.Errorf("failed to build synthetic ledger entry: %w", entryErr)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return entry, nil
}
