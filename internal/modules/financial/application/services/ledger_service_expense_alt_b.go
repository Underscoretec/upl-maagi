package services

// Wave 6 Alt-B implementations for LedgerService expense writers (P4.14 / P4.15 / P4.16).
//
// postExpenseAccrualAltB / postExpensePaymentAltB create a single Transaction via
// TransactionService.CreateTransactionOnTx and immediately project it to
// LedgerEntries via LedgerProjector.ProjectInlineOnTx on the pilot pgx pool
// (sync-projection mode — no read-after-write delay).
//
// The projector's deriveVendorPayment / inferVendorPaymentLegs switches on SourceType
// ("expense_accrual" | "expense_payment") and, for the accrual variant, on the
// BearerType + HasVendor transient hints stamped on the Transaction before
// projection. This produces EXACTLY the same ledger entries as the legacy
// direct-write paths.
//
// postExpenseVoidAltB (P4.16) is now a thin delegate to postExpenseVoidLegacy —
// its projector-based branch was always runtime-dead (see the method comment).

import (
	"context"
	"fmt"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// expenseAccrualMetadata is the bearer-routing shape postExpenseAccrualAltB
// stamps onto the accrual Transaction's transient BearerType/HasVendor fields
// (via CreateTransactionRequest.Metadata) to drive the projector's leg routing.
type expenseAccrualMetadata struct {
	BearerType string `json:"bearer_type"`
	HasVendor  bool   `json:"has_vendor"`
}

// ---------------------------------------------------------------------------
// P4.14 — postExpenseAccrualAltB
// ---------------------------------------------------------------------------

// postExpenseAccrualAltB is the Alt-B path for PostExpenseAccrual.
//
// Idempotency: the legacy ExistsBySource check runs in the dispatcher (PostExpenseAccrual)
// before routing here. The TransactionService idempotency-key guard provides a second
// guard at the DB layer.
//
// Projector shape selected by BearerType + HasVendor hints (see inferExpenseAccrualLegs):
//
//	bearer=owner  + has_vendor : [owner debit, vendor credit]      (2 legs)
//	bearer=owner  + no_vendor  : [owner debit, agency debit]       (2 legs)
//	bearer=agency + has_vendor : [agency debit, vendor credit]     (2 legs)
//	bearer=agency + no_vendor  : [agency debit]                    (1 leg)
//	bearer=renter              : [renter charge, owner credit]     (2 legs)
func (s *LedgerService) postExpenseAccrualAltB(
	ctx context.Context,
	req PostExpenseAccrualRequest,
	tenantID, postedBy sharedDomain.ID,
) (*ExpenseLedgerResult, error) {
	// Passthrough is not supported — same guard as the legacy path.
	if req.BearerType == domain.ExpenseBearerPassthrough {
		return nil, sharedDomain.NewDomainError(
			"passthrough_bearer_not_yet_supported",
			"Pass-through expense routing is deferred to a future phase",
		)
	}

	hasVendor := req.VendorID != nil

	// Persist bearer routing hints in Transaction.Metadata so postExpenseVoidAltB
	// can read them when reversing this accrual later.
	accrualMeta := expenseAccrualMetadata{
		BearerType: string(req.BearerType),
		HasVendor:  hasVendor,
	}

	var result ExpenseLedgerResult

	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		propertyID := tenantID // fallback when req.PropertyID is nil
		if req.PropertyID != nil {
			propertyID = *req.PropertyID
		}

		sourceID := req.ExpenseID
		txReq := CreateTransactionRequest{
			TransactionType: "expense_accrual",
			Category:        domain.CategoryVendorPayment,
			Description:     req.Description,
			Amount:          req.Amount,
			ClientID:        tenantID,
			ClientName:      tenantID.String(),
			AgentID:         postedBy,
			AgentName:       postedBy.String(),
			PropertyID:      propertyID,
			PropertyTitle:   "expense_accrual",
			SourceType:      "expense_accrual",
			SourceID:        &sourceID,
			// Idempotency key: expense-level — one accrual per expense ID.
			IdempotencyKey: fmt.Sprintf("expense_accrual:%s", req.ExpenseID.String()),
			// Bearer routing hints (parity: CreateTransactionOnTx, like CreateTransactionInTx,
			// does NOT persist request.Metadata — only the transient BearerType/HasVendor
			// stamps below drive ProjectInlineOnTx's routing; kept identical to the pre-flip path).
			Metadata: map[string]interface{}{
				"bearer_type": accrualMeta.BearerType,
				"has_vendor":  accrualMeta.HasVendor,
			},
		}

		backdateTransaction(&txReq, req.OccurredAt)
		createdTx, err := s.transactionService.CreateTransactionCtx(txCtx, txReq, tenantID, postedBy)
		if err != nil {
			return fmt.Errorf("failed to create expense accrual transaction: %w", err)
		}

		// Stamp bearer-routing hints on transient fields before projection.
		createdTx.BearerType = string(req.BearerType)
		createdTx.HasVendor = hasVendor
		createdTx.BearerID = req.BearerID
		createdTx.VendorID = req.VendorID

		if err := s.ledgerProjector.ProjectInlineCtx(txCtx, createdTx); err != nil {
			return fmt.Errorf("failed to project expense accrual to ledger: %w", err)
		}

		result.TransactionID = createdTx.ID
		// Synthetic entry for API compatibility (TransactionID is the authoritative ref).
		syntheticEntry, entryErr := domain.NewLedgerEntry(
			tenantID,
			domain.AccountTypeAgency,
			domain.LedgerEntryTypeDebit,
			req.Category,
			req.Description,
			req.Amount,
			req.Amount,
			createdTx.ID,
			tenantID,
			postedBy,
			req.OccurredAt,
		)
		if entryErr != nil {
			return fmt.Errorf("failed to build synthetic ledger entry: %w", entryErr)
		}
		result.Entries = []*domain.LedgerEntry{syntheticEntry}
		return nil
	})
	if err != nil {
		return nil, err
	}

	s.logger.Info("Expense accrual posted via Alt-B",
		sharedDomain.Field{Key: "transaction_id", Value: result.TransactionID},
		sharedDomain.Field{Key: "bearer_type", Value: string(req.BearerType)},
		sharedDomain.Field{Key: "has_vendor", Value: hasVendor},
	)
	return &result, nil
}

// ---------------------------------------------------------------------------
// P4.15 — postExpensePaymentAltB
// ---------------------------------------------------------------------------

// postExpensePaymentAltB is the Alt-B path for PostExpensePayment.
//
// Projector shape (SourceType="expense_payment"):
//
//	When VendorID is set  → [vendor debit, agency credit] (2 legs: clears vendor liability + records cash outflow)
//	When VendorID is nil  → legacy path (single-leg agency payment; projector cannot omit vendor leg)
//
// NOTE: the projector's "expense_payment" shape always produces 2 legs. No-vendor cases
// produce a single-leg in the legacy path, so we delegate those to postExpensePaymentLegacy
// to preserve exact behaviour.
func (s *LedgerService) postExpensePaymentAltB(
	ctx context.Context,
	req PostExpensePaymentRequest,
	tenantID, postedBy sharedDomain.ID,
) (*ExpenseLedgerResult, error) {
	// No-vendor: projector would produce a vendor leg that does not exist in the legacy
	// single-leg path. Delegate to legacy to preserve exact ledger shape.
	if req.VendorID == nil {
		return s.postExpensePaymentLegacy(ctx, req, tenantID, postedBy)
	}

	var result ExpenseLedgerResult

	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		sourceID := req.ExpenseID
		txReq := CreateTransactionRequest{
			TransactionType: "expense_payment",
			Category:        domain.CategoryVendorPayment,
			Description:     req.Description,
			Amount:          req.Amount,
			ClientID:        tenantID,
			ClientName:      tenantID.String(),
			AgentID:         postedBy,
			AgentName:       postedBy.String(),
			PropertyID:      tenantID, // expense payment may not carry a property reference
			PropertyTitle:   "expense_payment",
			SourceType:      "expense_payment",
			SourceID:        &sourceID,
			// Idempotency key: expense-level — one payment recording per expense.
			IdempotencyKey: fmt.Sprintf("expense_payment:%s", req.ExpenseID.String()),
		}

		backdateTransaction(&txReq, req.OccurredAt)
		createdTx, err := s.transactionService.CreateTransactionCtx(txCtx, txReq, tenantID, postedBy)
		if err != nil {
			return fmt.Errorf("failed to create expense payment transaction: %w", err)
		}

		if err := s.ledgerProjector.ProjectInlineCtx(txCtx, createdTx); err != nil {
			return fmt.Errorf("failed to project expense payment to ledger: %w", err)
		}

		result.TransactionID = createdTx.ID
		syntheticEntry, entryErr := domain.NewLedgerEntry(
			tenantID,
			domain.AccountTypeAgency,
			domain.LedgerEntryTypePayment,
			"expense_payment",
			req.Description,
			req.Amount,
			req.Amount,
			createdTx.ID,
			tenantID,
			postedBy,
			req.OccurredAt,
		)
		if entryErr != nil {
			return fmt.Errorf("failed to build synthetic ledger entry: %w", entryErr)
		}
		result.Entries = []*domain.LedgerEntry{syntheticEntry}
		return nil
	})
	if err != nil {
		return nil, err
	}

	s.logger.Info("Expense payment posted via Alt-B",
		sharedDomain.Field{Key: "transaction_id", Value: result.TransactionID},
	)
	return &result, nil
}
