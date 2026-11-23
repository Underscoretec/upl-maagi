package services

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// CreatePayment creates a new rent payment record.
//
// rental.rent_payments is deprecated for invoice-first: all financial data for
// invoice-mode leases lives under financial.* (invoices, settlements, the
// ledger), written via InvoicePaymentService.RecordInvoicePayment. This is the
// one manual-entry door into rent_payments that isn't already billing-mode
// gated upstream, so it rejects invoice-mode leases before any write — see
// ErrRentPaymentsDeprecatedForInvoiceMode. Schedule-mode (legacy) leases are
// unaffected.
func (s *PaymentService) CreatePayment(ctx context.Context, req CreatePaymentRequest, tenantID, createdBy domain.ID) (*PaymentResponse, error) {
	// Verify lease exists
	lease, err := s.leaseRepo.GetByIDWithTenant(ctx, req.LeaseID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("lease not found: %w", err)
	}

	// Invoice-mode leases are billed exclusively through financial.* (see
	// InvoicePaymentService.RecordInvoicePayment / POST
	// /api/v1/payments/invoice-settlement). Reject before any rent_payments
	// write — the lease was successfully resolved above, so there's no
	// ambiguity to fail open on here.
	if lease.BillingMode == rentalDomain.BillingModeInvoice {
		return nil, ErrRentPaymentsDeprecatedForInvoiceMode
	}

	// Create payment
	payment, err := rentalDomain.NewRentPayment(
		req.LeaseID,
		req.AmountDue,
		req.DueDate,
		tenantID,
		createdBy,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create payment: %w", err)
	}

	// Save payment
	if err := s.paymentRepo.Create(ctx, payment); err != nil {
		return nil, fmt.Errorf("failed to save payment: %w", err)
	}

	return &PaymentResponse{Payment: s.enrichSingle(ctx, payment)}, nil
}

// ProcessPayment processes a payment (records payment received)
func (s *PaymentService) ProcessPayment(ctx context.Context, req ProcessPaymentRequest, tenantID, processedBy domain.ID) (*PaymentResponse, error) {
	// Get payment
	payment, err := s.paymentRepo.GetByIDWithTenant(ctx, req.PaymentID, tenantID)
	if err != nil {
		return nil, ErrPaymentNotFound
	}

	// Auto-generate a transaction reference when the caller omits one.
	// The frontend generates one client-side, but be defensive in case an API
	// caller sends an empty string.
	if req.TransactionID == "" {
		req.TransactionID = fmt.Sprintf("%s-%d", req.PaymentMethod, time.Now().UnixMilli())
	}

	// Wave 2 — async clearance gate (Option B).
	// When the feature flag is ON and the payment method is async (settles_async=true
	// in the catalog), we stash the cheque amount + method into the pending_* columns
	// and set clearance_status=pending. Status and AmountPaid stay untouched until
	// Clear() applies the staged intent and publishes PaymentReceivedEvent.
	// When the flag is OFF or the method is synchronous (cash, card, mobile money),
	// the pre-Wave-2 behaviour is preserved: RecordPayment runs, the event is
	// published, the invoice settles, and the ledger posts immediately.
	if s.asyncClearanceActive() && !s.isMethodSynchronous(req.PaymentMethod) {
		if err := payment.RecordPendingPayment(req.AmountPaid, req.PaymentMethod, req.TransactionID, processedBy); err != nil {
			return nil, fmt.Errorf("failed to stage pending payment: %w", err)
		}
		if req.Notes != nil && *req.Notes != "" {
			payment.PaymentNotes = req.Notes
		}
		if req.ChequeBank != "" || req.ChequeNumber != "" {
			if err := payment.SetChequeDetails(req.ChequeBank, req.ChequeNumber, func() *string {
				if req.ChequeScanID != "" {
					s := req.ChequeScanID
					return &s
				}
				return nil
			}()); err != nil {
				log.Printf("WARNING: failed to set cheque details on pending payment %s: %v", payment.ID, err)
			}
		}
		if err := s.paymentRepo.Update(ctx, payment); err != nil {
			return nil, fmt.Errorf("failed to save pending payment: %w", err)
		}
		log.Printf("INFO: ProcessPayment async path — payment %s staged (method=%s, pending_amount=%d)", payment.ID, req.PaymentMethod, payment.PendingAmount)

		s.recordEvent(ctx, &rentalDomain.RentPaymentEvent{
			TenantID:      tenantID,
			RentPaymentID: payment.ID,
			EventType:     rentalDomain.RentPaymentEventPendingRecorded,
			Amount:        req.AmountPaid.Amount,
			Currency:      req.AmountPaid.Currency,
			PaymentMethod: req.PaymentMethod,
			TransactionID: req.TransactionID,
			ChequeBank:    req.ChequeBank,
			ChequeNumber:  req.ChequeNumber,
			Notes:         derefString(req.Notes),
			ActorID:       processedBy,
		})

		// Generate receipt for pending (async-path) payments unless caller opts out.
		// The payment is staged but the operator may still want a PDF to hand the renter.
		s.maybeGenerateReceiptAsync(req.AutoGenerateReceipt, payment.ID, payment.LeaseID, tenantID)

		return &PaymentResponse{Payment: s.enrichSingle(ctx, payment)}, nil
	}

	// Capture pre-call cumulative AmountPaid so the financial event handler
	// can detect first vs subsequent installments. RecordPayment below
	// mutates payment.AmountPaid in place to the post-call total.
	priorAmountPaid := payment.AmountPaid

	// Process the payment
	if err := payment.RecordPayment(
		req.AmountPaid,
		req.PaymentMethod,
		req.TransactionID,
		processedBy,
	); err != nil {
		return nil, fmt.Errorf("failed to process payment: %w", err)
	}

	// Set notes if provided
	if req.Notes != nil && *req.Notes != "" {
		payment.PaymentNotes = req.Notes
	}

	// Persist cheque details into metadata so the receipt assembler and
	// downstream queries can read them without a cross-module join.
	if req.ChequeBank != "" || req.ChequeNumber != "" {
		if err := payment.SetChequeDetails(req.ChequeBank, req.ChequeNumber, func() *string {
			if req.ChequeScanID != "" {
				s := req.ChequeScanID
				return &s
			}
			return nil
		}()); err != nil {
			log.Printf("WARNING: failed to set cheque details on payment %s: %v", payment.ID, err)
		}
	}

	// Synchronous path (default): publish event which drives invoice settlement and
	// ledger posting via the event handler. The sync portion is cleared
	// immediately. If the row also carries uncleared cheque money (PendingAmount > 0)
	// we KEEP clearance_status=pending so the "À l'encaissement" badge still
	// reflects the unresolved cheque. The sync AmountPaid grows independently;
	// when the operator clears the pending portion later, PendingAmount moves
	// into AmountPaid via Clear() and the row finally settles.
	if payment.PendingAmount == 0 {
		payment.ClearanceStatus = rentalDomain.ClearanceStatusCleared
	}

	// Build event before transaction so we can use it in both paths
	paymentEvent := rentalDomain.PaymentReceivedEvent{
		PaymentID:        payment.ID,
		LeaseID:          payment.LeaseID,
		TenantID:         tenantID,
		ProcessedBy:      processedBy,
		AmountPaid:       req.AmountPaid,
		AmountDue:        payment.GetTotalAmountDue(),
		PriorAmountPaid:  priorAmountPaid,
		PaymentMethod:    req.PaymentMethod,
		TransactionID:    req.TransactionID,
		PaidAt:           time.Now().UTC(),
		IsPartialPayment: payment.GetRemainingBalance().Amount > 0,
		RemainingBalance: payment.GetRemainingBalance(),
		AgentName:        req.AgentName,
		// Pass cheque details through the event pipeline
		ChequeBank:   req.ChequeBank,
		ChequeNumber: req.ChequeNumber,
		ChequeScanID: req.ChequeScanID,
	}

	// Save payment update and event atomically via outbox
	if s.txWriter != nil {
		if err := s.txWriter.UpdatePaymentWithEvent(ctx, payment, paymentEvent); err != nil {
			return nil, err
		}
	} else {
		// Fallback: save without outbox
		if err := s.paymentRepo.Update(ctx, payment); err != nil {
			return nil, fmt.Errorf("failed to update payment: %w", err)
		}
		if s.eventBus != nil {
			if err := s.eventBus.Publish(ctx, paymentEvent); err != nil {
				log.Printf("WARNING: failed to publish payment received event: %v", err)
			}
		}
	}

	s.recordEvent(ctx, &rentalDomain.RentPaymentEvent{
		TenantID:      tenantID,
		RentPaymentID: payment.ID,
		EventType:     rentalDomain.RentPaymentEventPaymentRecorded,
		Amount:        req.AmountPaid.Amount,
		Currency:      req.AmountPaid.Currency,
		PaymentMethod: req.PaymentMethod,
		TransactionID: req.TransactionID,
		ChequeBank:    req.ChequeBank,
		ChequeNumber:  req.ChequeNumber,
		Notes:         derefString(req.Notes),
		ActorID:       processedBy,
	})

	// Generate receipt asynchronously after payment is saved (unless the
	// caller explicitly opted out via auto_generate_receipt=false).
	s.maybeGenerateReceiptAsync(req.AutoGenerateReceipt, payment.ID, payment.LeaseID, tenantID)

	return &PaymentResponse{Payment: s.enrichSingle(ctx, payment)}, nil
}

// Clear transitions a pending payment to cleared, then publishes a
// PaymentClearedEvent that drives invoice settlement and ledger posting. The
// unapplied_amount is computed here when the cleared amount exceeds the invoice
// total.
//
// Errors:
//   - ErrPaymentNotFound (404) — payment does not exist or belongs to a different tenant.
//   - ErrPaymentNotPendingClearance (409) — payment is not in pending_clearance state.
//   - ErrPaymentAlreadyReversed (409) — payment has already been reversed.
func (s *PaymentService) Clear(ctx context.Context, req ClearPaymentRequest, tenantID, clearedBy domain.ID) (*PaymentResponse, error) {
	payment, err := s.paymentRepo.GetByIDWithTenant(ctx, req.PaymentID, tenantID)
	if err != nil {
		return nil, ErrPaymentNotFound
	}

	// Determine which pending events to settle. Two modes:
	//   - EventID set: per-cheque selective clearance — settle only that event.
	//   - EventID nil: bulk — settle every unsettled pending_recorded event on the row.
	var eventsToClear []*rentalDomain.RentPaymentEvent
	if req.EventID != nil {
		if s.eventLog == nil {
			return nil, fmt.Errorf("selective clearance requires the event log to be wired")
		}
		ev, lookupErr := s.eventLog.FindByID(ctx, *req.EventID, tenantID)
		if lookupErr != nil {
			return nil, fmt.Errorf("event not found: %w", lookupErr)
		}
		if ev.RentPaymentID != payment.ID {
			return nil, fmt.Errorf("event %s does not belong to payment %s", ev.ID, payment.ID)
		}
		if ev.EventType != rentalDomain.RentPaymentEventPendingRecorded {
			return nil, fmt.Errorf("event %s is not a pending_recorded event (type=%s)", ev.ID, ev.EventType)
		}
		if ev.ClearedAt != nil {
			return nil, fmt.Errorf("event %s was already cleared at %s", ev.ID, ev.ClearedAt.Format(time.RFC3339))
		}
		eventsToClear = []*rentalDomain.RentPaymentEvent{ev}
	} else if s.eventLog != nil {
		// Bulk: list all unsettled pending events. May be empty for legacy
		// rows that pre-date the event log — fall through to the row-aggregate
		// path in that case.
		all, lookupErr := s.eventLog.FindUnsettledPendingByPaymentID(ctx, payment.ID, tenantID)
		if lookupErr != nil {
			return nil, fmt.Errorf("failed to enumerate pending events: %w", lookupErr)
		}
		eventsToClear = all
	}

	// Compute the cleared amount + the "latest" method/txn to copy onto the row.
	// For bulk-with-no-events-found (legacy row) or eventLog unwired, fall back
	// to the row's aggregate PendingAmount + PendingPaymentMethod.
	var clearedAmount int64
	var clearedMethod string
	var clearedTxn string
	if len(eventsToClear) > 0 {
		for _, ev := range eventsToClear {
			clearedAmount += ev.Amount
		}
		// Use the most-recent event's method/txn (last by occurred_at).
		latest := eventsToClear[len(eventsToClear)-1]
		clearedMethod = latest.PaymentMethod
		clearedTxn = latest.TransactionID
	} else {
		clearedAmount = payment.PendingAmount
		clearedMethod = payment.PendingPaymentMethod
		clearedTxn = payment.PendingTransactionID
	}

	priorAmountPaid := payment.AmountPaid
	now := time.Now().UTC()

	// Domain transition — partial when clearedAmount < PendingAmount, else full.
	if err := payment.ApplyClearance(now, req.ClearanceReference, clearedBy, clearedAmount, clearedMethod, clearedTxn); err != nil {
		if payment.ClearanceStatus == rentalDomain.ClearanceStatusReversed {
			return nil, ErrPaymentAlreadyReversed
		}
		return nil, fmt.Errorf("%w: %s", ErrPaymentNotPendingClearance, err.Error())
	}

	// Set notes on the payment record when provided.
	if req.Notes != "" {
		payment.PaymentNotes = &req.Notes
	}

	// Compute unapplied amount: when the cleared payment exceeds the total due
	// (AmountDue + LateFeeAmount), the excess is stored as unapplied_amount and
	// represents a credit balance on the renter's account.
	totalDue := payment.GetTotalAmountDue()
	if payment.AmountPaid.Amount > totalDue.Amount {
		residual := payment.AmountPaid.Amount - totalDue.Amount
		if err := payment.SetUnappliedAmount(residual); err != nil {
			log.Printf("WARNING: SetUnappliedAmount on payment %s failed (unexpected): %v", payment.ID, err)
		}
	}

	// Publish PaymentReceivedEvent so the existing event handler settles the
	// invoice and posts the ledger — same flow as the synchronous ProcessPayment
	// path. Amount = THIS clearance's contribution (not cumulative).
	clearedMoney := domain.Money{Amount: clearedAmount, Currency: payment.AmountDue.Currency}
	paymentEvent := rentalDomain.PaymentReceivedEvent{
		PaymentID:        payment.ID,
		LeaseID:          payment.LeaseID,
		TenantID:         tenantID,
		ProcessedBy:      clearedBy,
		AmountPaid:       clearedMoney,
		AmountDue:        payment.GetTotalAmountDue(),
		PriorAmountPaid:  priorAmountPaid,
		PaymentMethod:    clearedMethod,
		TransactionID:    clearedTxn,
		PaidAt:           now,
		IsPartialPayment: payment.GetRemainingBalance().Amount > 0,
		RemainingBalance: payment.GetRemainingBalance(),
	}

	// Persist + publish atomically via the outbox when wired, else fall back
	// to a plain repository update + direct event-bus publish.
	if s.txWriter != nil {
		if err := s.txWriter.UpdatePaymentWithEvent(ctx, payment, paymentEvent); err != nil {
			return nil, err
		}
	} else {
		if err := s.paymentRepo.Update(ctx, payment); err != nil {
			return nil, fmt.Errorf("failed to persist cleared payment: %w", err)
		}
		if s.eventBus != nil {
			if err := s.eventBus.Publish(ctx, paymentEvent); err != nil {
				log.Printf("WARNING: failed to publish PaymentReceivedEvent for cleared payment %s: %v", payment.ID, err)
			}
		}
	}

	log.Printf("INFO: Clear completed for payment %s (selective=%v, cleared_amount=%d, remaining_pending=%d, unapplied=%d)",
		payment.ID, req.EventID != nil, clearedAmount, payment.PendingAmount, payment.UnappliedAmount)

	// Write the `cleared` event and link the source pending events to it.
	// Explicit NewID() guarantees the ID is populated before MarkCleared runs
	// (don't rely on GORM's RETURNING behavior with the wrapper ID type).
	clearedEvent := &rentalDomain.RentPaymentEvent{
		ID:                 domain.NewID(),
		TenantID:           tenantID,
		RentPaymentID:      payment.ID,
		EventType:          rentalDomain.RentPaymentEventCleared,
		Amount:             clearedAmount,
		Currency:           payment.AmountDue.Currency,
		PaymentMethod:      clearedMethod,
		TransactionID:      clearedTxn,
		ClearanceReference: req.ClearanceReference,
		Notes:              req.Notes,
		ActorID:            clearedBy,
		OccurredAt:         now,
	}
	s.recordEvent(ctx, clearedEvent)

	// Back-link each settled pending event to the cleared event. Best-effort —
	// logged-only failures don't roll back the business transition.
	if s.eventLog != nil {
		for _, ev := range eventsToClear {
			if err := s.eventLog.MarkCleared(ctx, ev.ID, clearedEvent.ID, tenantID, now); err != nil {
				log.Printf("WARNING: failed to mark pending event %s as cleared by %s: %v", ev.ID, clearedEvent.ID, err)
			}
		}
	}

	return &PaymentResponse{Payment: s.enrichSingle(ctx, payment)}, nil
}

// Reverse transitions a cleared or pending payment to reversed. When the prior
// state was cleared, the caller (Wave 3 handler) is responsible for unwinding
// the invoice and reversing ledger entries. When the prior state was pending, no
// ledger or invoice work is needed.
//
// Errors:
//   - ErrPaymentNotFound (404) — payment does not exist or belongs to a different tenant.
//   - ErrPaymentAlreadyReversed (409) — payment is already reversed.
func (s *PaymentService) Reverse(ctx context.Context, req ReversePaymentRequest, tenantID, reversedBy domain.ID) (*PaymentResponse, error) {
	payment, err := s.paymentRepo.GetByIDWithTenant(ctx, req.PaymentID, tenantID)
	if err != nil {
		return nil, ErrPaymentNotFound
	}

	now := time.Now().UTC()
	prior, err := payment.Reverse(now, req.Reason, reversedBy)
	if err != nil {
		// The only error path from Reverse is "already reversed".
		return nil, ErrPaymentAlreadyReversed
	}

	// When reversing an overpaid-then-cleared payment, zero out the unapplied
	// amount — the credit balance no longer exists once the payment is reversed.
	if prior == rentalDomain.ClearanceStatusCleared && payment.UnappliedAmount > 0 {
		if err := payment.SetUnappliedAmount(0); err != nil {
			log.Printf("WARNING: SetUnappliedAmount(0) on reversal of payment %s failed: %v", payment.ID, err)
		}
	}

	if req.Notes != "" {
		payment.PaymentNotes = &req.Notes
	}

	if err := s.paymentRepo.Update(ctx, payment); err != nil {
		return nil, fmt.Errorf("failed to persist reversed payment: %w", err)
	}

	// Wave 2 — Statement supersede on reverse (Wave 2.5 integration).
	// When the payment was previously cleared AND an owner statement has been
	// issued that covers this payment's period, we must supersede that statement
	// so the owner's account reflects the reversal. The supersede step is
	// best-effort: failures are logged but do not roll back the reversal itself
	// (the payment reversal is committed above; statement correction can be retried
	// manually via the owner module UI).
	if prior == rentalDomain.ClearanceStatusCleared && s.ownerStatementSuperseder != nil {
		paidDate := now
		if payment.PaidDate != nil {
			paidDate = *payment.PaidDate
		}
		statementID, lookupErr := s.ownerStatementSuperseder.FindIssuedStatementForPayment(ctx, paidDate, payment.LeaseID, tenantID)
		if lookupErr != nil {
			log.Printf("WARNING: Reverse — failed to look up issued statement for payment %s: %v (supersede skipped)", payment.ID, lookupErr)
		} else if statementID != nil {
			if _, supersedeErr := s.ownerStatementSuperseder.Supersede(ctx, *statementID, reversedBy, tenantID, "payment_reversed"); supersedeErr != nil {
				log.Printf("WARNING: Reverse — failed to supersede statement %s for payment %s: %v (manual action required)", *statementID, payment.ID, supersedeErr)
			} else {
				log.Printf("INFO: Reverse — superseded statement %s for payment %s", *statementID, payment.ID)
			}
		}
	}

	// TODO (Wave 3+): When prior == ClearanceStatusCleared, publish a
	// PaymentReversedEvent so the handler can trigger invoice unsettle and
	// ledger reversal via LedgerAdjustmentService.ReverseTransaction.
	log.Printf("INFO: Reverse completed for payment %s (prior_status=%s, reason=%q, unapplied_zeroed=%v)",
		payment.ID, prior, req.Reason, prior == rentalDomain.ClearanceStatusCleared && payment.UnappliedAmount == 0)

	s.recordEvent(ctx, &rentalDomain.RentPaymentEvent{
		TenantID:       tenantID,
		RentPaymentID:  payment.ID,
		EventType:      rentalDomain.RentPaymentEventReversed,
		Currency:       payment.AmountDue.Currency,
		ReversalReason: req.Reason,
		Notes:          req.Notes,
		ActorID:        reversedBy,
	})

	return &PaymentResponse{Payment: s.enrichSingle(ctx, payment)}, nil
}

// ProcessPaymentWithOverpayment routes the receipt through the matcher's
// overpayment orchestration when the request's OverpaymentPolicy is non-
// empty AND the amount exceeds the bound row's remaining balance. When the
// amount fits within the remaining balance, it delegates to the legacy
// ProcessPayment path so existing behaviour is preserved.
//
// Split semantics (apply-to-next):
//  1. Apply the row's remaining balance to the bound row via ProcessPayment.
//  2. Bootstrap or find the next-period row.
//  3. Apply the excess to the next-period row via a second ProcessPayment.
//  4. Return both updated rows in the split response.
//
// When apply-to-next is requested but no next-period row exists (lease
// ending), fall back to hold-as-credit and surface the original policy in
// ReviewReason via the standard PaymentEvent path.
//
// Hold-as-credit semantics:
//  1. Apply the row's remaining balance to the bound row via ProcessPayment.
//  2. Call lease.HoldCredit(excess, receiptID) and persist the lease.
//  3. Return the bound row + the post-HoldCredit credit balance.
//
// Persistence: the two ProcessPayment calls each use their own transaction
// (existing pattern); for hold-as-credit, the lease.Update happens after
// the row update succeeds. If a partial failure happens, the bound row
// will be updated but the credit/overflow won't be — the caller should log
// and surface for operator review. A future enhancement could wrap the
// whole operation in a single RunInTransaction.
func (s *PaymentService) ProcessPaymentWithOverpayment(
	ctx context.Context, req ProcessPaymentRequest, tenantID, processedBy domain.ID,
) (*ProcessPaymentSplitResponse, error) {
	if req.OverpaymentPolicy == "" {
		// Caller didn't opt-in to overpayment handling — delegate to legacy.
		resp, err := s.ProcessPayment(ctx, req, tenantID, processedBy)
		if err != nil {
			return nil, err
		}
		return &ProcessPaymentSplitResponse{BoundPayment: resp.Payment}, nil
	}
	if !req.OverpaymentPolicy.IsValid() {
		return nil, fmt.Errorf("invalid overpayment_policy %q", req.OverpaymentPolicy)
	}

	// Load the payment to see if a split is needed.
	payment, err := s.paymentRepo.GetByIDWithTenant(ctx, req.PaymentID, tenantID)
	if err != nil {
		return nil, ErrPaymentNotFound
	}
	remaining := payment.GetRemainingBalance()
	if req.AmountPaid.Amount <= remaining.Amount {
		// Fits within the row — no split needed; delegate to legacy.
		resp, err := s.ProcessPayment(ctx, req, tenantID, processedBy)
		if err != nil {
			return nil, err
		}
		return &ProcessPaymentSplitResponse{
			BoundPayment: resp.Payment,
			Policy:       req.OverpaymentPolicy,
		}, nil
	}

	// Split: cap the first application at remaining; carry the excess.
	excess := domain.Money{
		Amount:   req.AmountPaid.Amount - remaining.Amount,
		Currency: req.AmountPaid.Currency,
	}
	firstReq := req
	firstReq.AmountPaid = remaining
	firstResp, err := s.ProcessPayment(ctx, firstReq, tenantID, processedBy)
	if err != nil {
		return nil, fmt.Errorf("apply first portion to bound row: %w", err)
	}

	switch req.OverpaymentPolicy {
	case rentalDomain.PolicyApplyToNext:
		return s.applyExcessToNextRow(ctx, payment, firstResp, req, excess, tenantID, processedBy)
	case rentalDomain.PolicyHoldAsCredit:
		return s.applyExcessAsCredit(ctx, payment.LeaseID, firstResp, req, excess, tenantID, processedBy)
	}
	// Unreachable — validated above.
	return nil, fmt.Errorf("unhandled overpayment policy %q", req.OverpaymentPolicy)
}

// ApplyLateFee applies a late fee to a payment
func (s *PaymentService) ApplyLateFee(ctx context.Context, req ApplyLateFeeRequest, tenantID, appliedBy domain.ID) (*PaymentResponse, error) {
	// Get payment
	payment, err := s.paymentRepo.GetByIDWithTenant(ctx, req.PaymentID, tenantID)
	if err != nil {
		return nil, ErrPaymentNotFound
	}

	// Apply late fee
	if err := payment.ApplyLateFee(req.LateFeeAmount, appliedBy); err != nil {
		return nil, fmt.Errorf("failed to apply late fee: %w", err)
	}

	// Save updates
	if err := s.paymentRepo.Update(ctx, payment); err != nil {
		return nil, fmt.Errorf("failed to update payment: %w", err)
	}

	s.recordEvent(ctx, &rentalDomain.RentPaymentEvent{
		TenantID:      tenantID,
		RentPaymentID: payment.ID,
		EventType:     rentalDomain.RentPaymentEventLateFeeApplied,
		Amount:        req.LateFeeAmount.Amount,
		Currency:      req.LateFeeAmount.Currency,
		ActorID:       appliedBy,
	})

	return &PaymentResponse{Payment: s.enrichSingle(ctx, payment)}, nil
}

// RefundPayment processes a refund for a payment
func (s *PaymentService) RefundPayment(ctx context.Context, req RefundPaymentRequest, tenantID, refundedBy domain.ID) (*PaymentResponse, error) {
	// Get payment
	payment, err := s.paymentRepo.GetByIDWithTenant(ctx, req.PaymentID, tenantID)
	if err != nil {
		return nil, ErrPaymentNotFound
	}

	// Process refund
	if err := payment.Refund(req.RefundAmount, req.Reason, refundedBy); err != nil {
		return nil, fmt.Errorf("failed to process refund: %w", err)
	}

	// Save updates
	if err := s.paymentRepo.Update(ctx, payment); err != nil {
		return nil, fmt.Errorf("failed to update payment: %w", err)
	}

	s.recordEvent(ctx, &rentalDomain.RentPaymentEvent{
		TenantID:       tenantID,
		RentPaymentID:  payment.ID,
		EventType:      rentalDomain.RentPaymentEventRefunded,
		Amount:         req.RefundAmount.Amount,
		Currency:       req.RefundAmount.Currency,
		ReversalReason: req.Reason,
		ActorID:        refundedBy,
	})

	return &PaymentResponse{Payment: s.enrichSingle(ctx, payment)}, nil
}

// MarkPaymentAsOverdue marks a payment as overdue and applies late fee
func (s *PaymentService) MarkPaymentAsOverdue(ctx context.Context, paymentID domain.ID, lateFee domain.Money, tenantID, markedBy domain.ID) (*PaymentResponse, error) {
	// Get payment
	payment, err := s.paymentRepo.GetByIDWithTenant(ctx, paymentID, tenantID)
	if err != nil {
		return nil, ErrPaymentNotFound
	}

	// Mark as overdue
	if err := payment.MarkAsOverdue(lateFee, markedBy); err != nil {
		return nil, fmt.Errorf("failed to mark payment as overdue: %w", err)
	}

	// Save updates
	if err := s.paymentRepo.Update(ctx, payment); err != nil {
		return nil, fmt.Errorf("failed to update payment: %w", err)
	}

	// TODO: Publish payment overdue event

	return &PaymentResponse{Payment: s.enrichSingle(ctx, payment)}, nil
}

// CancelPayment cancels a payment (e.g., if lease is terminated)
func (s *PaymentService) CancelPayment(ctx context.Context, paymentID domain.ID, reason string, tenantID, cancelledBy domain.ID) (*PaymentResponse, error) {
	// Get payment
	payment, err := s.paymentRepo.GetByIDWithTenant(ctx, paymentID, tenantID)
	if err != nil {
		return nil, ErrPaymentNotFound
	}

	// Cancel payment
	if err := payment.Cancel(reason, cancelledBy); err != nil {
		return nil, fmt.Errorf("failed to cancel payment: %w", err)
	}

	// Save updates
	if err := s.paymentRepo.Update(ctx, payment); err != nil {
		return nil, fmt.Errorf("failed to update payment: %w", err)
	}

	return &PaymentResponse{Payment: s.enrichSingle(ctx, payment)}, nil
}

// ProcessOverduePayments processes all overdue payments (batch operation)
func (s *PaymentService) ProcessOverduePayments(ctx context.Context, tenantID, processedBy domain.ID, lateFeePercentage int) (int, error) {
	// Get all pending payments that are past due
	payments, err := s.paymentRepo.FindPendingPayments(ctx, tenantID)
	if err != nil {
		return 0, fmt.Errorf("failed to find pending payments: %w", err)
	}

	processedCount := 0
	now := time.Now()

	for _, payment := range payments {
		// Skip if not overdue
		if !payment.DueDate.Before(now) {
			continue
		}

		// Calculate late fee
		lateFeeAmount := domain.Money{
			Amount:   payment.AmountDue.Amount * int64(lateFeePercentage) / 10000,
			Currency: payment.AmountDue.Currency,
		}

		// Mark as overdue
		if err := payment.MarkAsOverdue(lateFeeAmount, processedBy); err != nil {
			// Log error but continue processing other payments
			fmt.Printf("Failed to mark payment %s as overdue: %v\n", payment.ID, err)
			continue
		}

		// Update payment
		if err := s.paymentRepo.Update(ctx, payment); err != nil {
			fmt.Printf("Failed to update payment %s: %v\n", payment.ID, err)
			continue
		}

		processedCount++
	}

	return processedCount, nil
}

// CreateMultiplePayments creates multiple payment records (batch operation)
func (s *PaymentService) CreateMultiplePayments(ctx context.Context, payments []*rentalDomain.RentPayment) error {
	if len(payments) == 0 {
		return nil
	}

	// Validate all payments have the same tenant ID
	firstTenantID := payments[0].TenantID
	for _, payment := range payments {
		if payment.TenantID != firstTenantID {
			return errors.New("all payments must belong to the same tenant")
		}
	}

	return s.paymentRepo.CreateMultiple(ctx, payments)
}
