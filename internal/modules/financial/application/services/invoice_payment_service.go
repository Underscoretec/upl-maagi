package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// paymentReceiptIndex is the partial-unique index (migration 20260823050158)
// enforcing one invoice-settlement payment per (tenant, receipt). A Create that
// violates it means a concurrent settlement of the same receipt won the race.
const paymentReceiptIndex = "uq_payments_manual_receipt"

// PaymentCreator is the narrow port used to persist a recorded payment and to
// probe payment-row idempotency by receipt reference (IF-11 Phase A). Satisfied
// by the financial PaymentRepository.
type PaymentCreator interface {
	Create(ctx context.Context, payment *domain.Payment) error
	// FindManualPaymentByReceiptRef returns an existing invoice-settlement
	// payment with this receipt reference, or (nil, nil) when none exists.
	FindManualPaymentByReceiptRef(ctx context.Context, tenantID sharedDomain.ID, receiptRef string) (*domain.Payment, error)
}

// ClearanceGate decides whether a payment method must stage as pending
// clearance before it settles (the async bank-clearance workflow) — the same
// decision PaymentService.ProcessPayment makes for schedule-mode, so cheque /
// bank payments behave identically in both billing modes (universal clearance).
// Satisfied by a bootstrap adapter over FeatureFlags + the financial
// PaymentMethodCatalog. Nil → never stage (pre-clearance behaviour preserved).
type ClearanceGate interface {
	// IsAsyncClearanceEnabled reports whether the async clearance workflow is on.
	IsAsyncClearanceEnabled() bool
	// IsSynchronousMethod reports whether a method settles immediately (cash,
	// mobile money, card) vs asynchronously (cheque, bank transfer/deposit).
	IsSynchronousMethod(code string) bool
}

// PaymentClearer transitions a staged (pending) payment to completed when its
// funds clear. Satisfied by the financial PaymentRepository.
type PaymentClearer interface {
	GetByID(ctx context.Context, id sharedDomain.ID) (*domain.Payment, error)
	Update(ctx context.Context, payment *domain.Payment) error
}

// InvoicePaymentService is the invoice-first payment-recording path: record a
// received payment for a renter and correlate it to their open invoices
// (allocations → settle → overpayment→credit), atomically. This is the trigger
// that G2's correlation machinery was waiting for.
type InvoicePaymentService struct {
	payments    PaymentCreator
	correlation *PaymentCorrelationService
	tx          Transactor
	// clearance (optional) gates async methods into pending-clearance; clearer
	// (optional) is needed to later settle a staged payment. Both nil → the
	// pre-clearance always-settle behaviour.
	clearance ClearanceGate
	clearer   PaymentClearer
}

// NewInvoicePaymentService wires the service.
func NewInvoicePaymentService(payments PaymentCreator, correlation *PaymentCorrelationService, tx Transactor) *InvoicePaymentService {
	return &InvoicePaymentService{payments: payments, correlation: correlation, tx: tx}
}

// WithClearanceGate enables the universal async-clearance workflow on the
// invoice-settlement path: an async method (cheque/bank) stages as pending and
// settles only via ClearInvoiceSettlement. Nil-safe; omitting it keeps the
// always-settle behaviour. clearer loads/updates the staged payment on clear.
func (s *InvoicePaymentService) WithClearanceGate(gate ClearanceGate, clearer PaymentClearer) *InvoicePaymentService {
	s.clearance = gate
	s.clearer = clearer
	return s
}

// shouldStageForClearance reports whether a payment with this method must stage
// as pending clearance instead of settling immediately.
func (s *InvoicePaymentService) shouldStageForClearance(method string) bool {
	return s.clearance != nil && s.clearance.IsAsyncClearanceEnabled() && !s.clearance.IsSynchronousMethod(method)
}

// RecordInvoicePaymentInput describes a received payment to record + correlate.
type RecordInvoicePaymentInput struct {
	TenantID    sharedDomain.ID
	ClientID    sharedDomain.ID // the renter (user) who paid
	By          sharedDomain.ID
	Amount      sharedDomain.Money
	Method      string
	ReceiptRef  string
	Description string
	PaidAt      time.Time
	// InvoiceID, when set, settles that specific invoice by reference (used by the
	// invoice-native importer, which upserts the CSV's invoice first). When nil,
	// the client-FIFO matcher runs (the go-forward endpoint's behaviour).
	InvoiceID *sharedDomain.ID
	// AlreadyCleared bypasses async-clearance staging: the payment settles
	// immediately (completed + correlated) even for cheque/bank methods. Set ONLY
	// by the legacy migration importer, where payment rows are historical,
	// already-settled transactions — staging them into the live clearance queue
	// would be semantically wrong and leave invoices unpaid until manually cleared.
	// Live HTTP callers leave this false → normal clearance staging applies.
	AlreadyCleared bool
}

// RecordInvoicePaymentResult reports the recorded payment + how it was applied.
type RecordInvoicePaymentResult struct {
	PaymentID   sharedDomain.ID        `json:"payment_id"`
	Correlation CorrelatePaymentResult `json:"correlation"`
	// PendingClearance is true when the method is async (cheque/bank) and the
	// clearance workflow staged the payment instead of settling it — the invoice
	// stays unpaid until ClearInvoiceSettlement is called. Correlation is empty.
	PendingClearance bool `json:"pending_clearance"`
}

// RecordInvoicePayment records a completed payment and correlates it to the
// payer's open invoices — one transaction (payment + allocations + credit).
func (s *InvoicePaymentService) RecordInvoicePayment(ctx context.Context, in RecordInvoicePaymentInput) (RecordInvoicePaymentResult, error) {
	var result RecordInvoicePaymentResult

	if in.PaidAt.IsZero() {
		in.PaidAt = time.Now().UTC()
	}
	description := in.Description
	if description == "" {
		description = "Invoice settlement payment"
	}

	// Universal clearance (parity with PaymentService.ProcessPayment): an async
	// method (cheque / bank transfer / bank deposit) stages as a pending payment
	// and is NOT correlated — the invoice stays unpaid (and the activation gate
	// stays closed) until the funds clear via ClearInvoiceSettlement. Synchronous
	// methods (cash / mobile money / card) settle immediately as before.
	// AlreadyCleared (migration import) forces immediate settlement — historical
	// payments are already cleared, so they must not stage into the live queue.
	stage := s.shouldStageForClearance(in.Method) && !in.AlreadyCleared

	err := s.tx.RunInTransaction(ctx, func(txCtx context.Context) error {
		// Payment-row idempotency (IF-11 Phase A): when the payment carries a
		// receipt reference, reuse an existing invoice-settlement payment for it
		// instead of creating a duplicate row on a re-run/double-submit. The
		// receipt is the same key CorrelatePayment dedups on (proposal 18), so the
		// correlation below is a no-op for the already-applied receipt.
		var payment *domain.Payment
		if in.ReceiptRef != "" {
			existing, ferr := s.payments.FindManualPaymentByReceiptRef(txCtx, in.TenantID, in.ReceiptRef)
			if ferr != nil {
				return fmt.Errorf("payment idempotency check for receipt %q: %w", in.ReceiptRef, ferr)
			}
			payment = existing
		}

		if payment == nil {
			// Record the received payment (payer = renter, payee = agency/tenant).
			payment = domain.NewPayment(
				in.Amount, description,
				in.ClientID, in.TenantID, in.TenantID,
				domain.PaymentMethod(in.Method), "manual", domain.PaymentTypeRent,
			)
			payment.SetExternalReference(in.ReceiptRef) // the idempotency key on the payment row
			payment.InvoiceID = in.InvoiceID            // link to the obligation (needed to surface + clear a staged cheque)
			// Staged async payments stay in the default `pending` status; only the
			// synchronous path marks them completed here.
			if !stage {
				if err := payment.UpdateStatus(domain.PaymentStatusCompleted, &in.By, "Recorded invoice-settlement payment", ""); err != nil {
					return fmt.Errorf("mark payment completed: %w", err)
				}
				// Backdate completed/processed to the real receipt date so an imported
				// historical payment carries the receipt date, not the import run time.
				// in.PaidAt defaults to now (above), so the operational path is unchanged.
				payment.SetCompletionTime(in.PaidAt)
			}
			if err := s.payments.Create(txCtx, payment); err != nil {
				return fmt.Errorf("persist payment: %w", err)
			}
		}

		// Staged cheque/bank: recorded but NOT correlated — the invoice is settled
		// later by ClearInvoiceSettlement once the funds clear.
		if stage && payment.Status != domain.PaymentStatusCompleted {
			result = RecordInvoicePaymentResult{PaymentID: payment.ID, PendingClearance: true}
			return nil
		}

		corr, err := s.correlation.CorrelatePayment(txCtx, CorrelatePaymentInput{
			PaymentID: payment.ID, TenantID: in.TenantID, ClientID: in.ClientID, By: in.By,
			Amount: in.Amount, At: in.PaidAt, Method: in.Method, ReceiptRef: in.ReceiptRef,
			InvoiceID: in.InvoiceID,
		})
		if err != nil {
			return fmt.Errorf("correlate payment: %w", err)
		}

		result = RecordInvoicePaymentResult{PaymentID: payment.ID, Correlation: corr}
		return nil
	})
	if err != nil {
		// Concurrency backstop (IF-11 Phase A): the app-level reuse above is racy —
		// two concurrent settlements of the same receipt can both miss it, then
		// both Create. The partial-unique index lets one win; the loser's Create
		// violates it and its tx rolls back. The winner already created AND
		// correlated the payment, so re-read it and return the idempotent result
		// (the winner did the settlement work).
		if in.ReceiptRef != "" && database.IsUniqueViolation(err, paymentReceiptIndex) {
			if existing, ferr := s.payments.FindManualPaymentByReceiptRef(ctx, in.TenantID, in.ReceiptRef); ferr == nil && existing != nil {
				return RecordInvoicePaymentResult{PaymentID: existing.ID}, nil
			}
		}
		return RecordInvoicePaymentResult{}, err
	}
	return result, nil
}

// ClearInvoiceSettlement settles a previously-staged (pending) invoice-mode
// payment once its funds clear: mark the payment completed, then correlate it so
// the invoice is allocated/settled and the ledger posts — all atomically. This is
// the invoice-mode counterpart of PaymentService.Clear (schedule-mode), giving
// cheque/bank payments the same universal clearance workflow in both modes.
// Idempotent: clearing an already-completed payment is a no-op.
func (s *InvoicePaymentService) ClearInvoiceSettlement(ctx context.Context, paymentID, tenantID, clearedBy sharedDomain.ID) (RecordInvoicePaymentResult, error) {
	if s.clearer == nil {
		return RecordInvoicePaymentResult{}, fmt.Errorf("invoice-settlement clearance is not enabled")
	}

	var result RecordInvoicePaymentResult
	err := s.tx.RunInTransaction(ctx, func(txCtx context.Context) error {
		payment, err := s.clearer.GetByID(txCtx, paymentID)
		if err != nil {
			return fmt.Errorf("load payment %s: %w", paymentID, err)
		}
		if payment == nil || payment.TenantID != tenantID {
			return sharedDomain.NewDomainError("payment_not_found", "payment not found")
		}
		if payment.Status == domain.PaymentStatusCompleted {
			// Already cleared — idempotent no-op (the correlation ran on the first clear).
			result = RecordInvoicePaymentResult{PaymentID: payment.ID}
			return nil
		}
		if payment.Status != domain.PaymentStatusPending {
			return sharedDomain.NewDomainError("payment_not_pending_clearance",
				"payment is not pending clearance")
		}

		if err := payment.UpdateStatus(domain.PaymentStatusCompleted, &clearedBy, "Cheque/bank payment cleared", ""); err != nil {
			return fmt.Errorf("mark payment cleared: %w", err)
		}
		if err := s.clearer.Update(txCtx, payment); err != nil {
			return fmt.Errorf("persist cleared payment: %w", err)
		}

		corr, err := s.correlation.CorrelatePayment(txCtx, CorrelatePaymentInput{
			PaymentID: payment.ID, TenantID: tenantID, ClientID: payment.PayerID, By: clearedBy,
			Amount: payment.Amount, At: time.Now().UTC(), Method: string(payment.PaymentMethod),
			ReceiptRef: payment.ExternalReference, InvoiceID: payment.InvoiceID,
		})
		if err != nil {
			return fmt.Errorf("correlate cleared payment: %w", err)
		}
		result = RecordInvoicePaymentResult{PaymentID: payment.ID, Correlation: corr}
		return nil
	})
	if err != nil {
		return RecordInvoicePaymentResult{}, err
	}
	return result, nil
}

// ReverseInvoiceSettlement reverses a staged invoice-mode payment. In the
// clearance workflow the reversal need is at the PENDING stage — a cheque the
// bank won't honour, or one recorded in error, before it has cleared. Because a
// pending payment was never correlated, reversal is a clean Cancel: the invoice
// was never settled, so there is nothing to un-apply.
//
// Reversing an ALREADY-CLEARED invoice-mode payment (a post-clearance bounce) is
// deliberately out of scope here — it requires re-opening a paid/partial invoice
// (an invoice status-machine transition that doesn't exist today) plus an
// append-only reversing allocation and a ledger reversal when the ledger is
// enabled; that is its own slice. Such a request returns a clear domain error
// rather than a partial un-settlement.
func (s *InvoicePaymentService) ReverseInvoiceSettlement(ctx context.Context, paymentID, tenantID, reversedBy sharedDomain.ID, reason string) (RecordInvoicePaymentResult, error) {
	if s.clearer == nil {
		return RecordInvoicePaymentResult{}, fmt.Errorf("invoice-settlement clearance is not enabled")
	}

	var result RecordInvoicePaymentResult
	err := s.tx.RunInTransaction(ctx, func(txCtx context.Context) error {
		payment, err := s.clearer.GetByID(txCtx, paymentID)
		if err != nil {
			return fmt.Errorf("load payment %s: %w", paymentID, err)
		}
		if payment == nil || payment.TenantID != tenantID {
			return sharedDomain.NewDomainError("payment_not_found", "payment not found")
		}

		switch payment.Status {
		case domain.PaymentStatusCancelled:
			result = RecordInvoicePaymentResult{PaymentID: payment.ID} // idempotent no-op
			return nil
		case domain.PaymentStatusPending:
			if err := payment.Cancel(reason, &reversedBy); err != nil {
				return fmt.Errorf("cancel staged payment: %w", err)
			}
			if err := s.clearer.Update(txCtx, payment); err != nil {
				return fmt.Errorf("persist cancelled payment: %w", err)
			}
			result = RecordInvoicePaymentResult{PaymentID: payment.ID}
			return nil
		default:
			return sharedDomain.NewDomainError("post_clearance_reversal_unsupported",
				"Reversing a payment that has already cleared is not supported yet; it would re-open a settled invoice. Reverse the cheque while it is still pending clearance.")
		}
	})
	if err != nil {
		return RecordInvoicePaymentResult{}, err
	}
	return result, nil
}

// RecordUnlinkedPayment records a received payment that could not be tied to an
// invoice (IF-11 record+flag: no invoice reference, or the invoice couldn't be
// resolved) as a real completed financial.payments row flagged
// needs-reconciliation — money is recorded, never dropped, and surfaced on the
// reconciliation worklist. No correlation, no allocation. Idempotent by receipt
// (reuses an existing row) so a re-import doesn't duplicate the flagged payment.
func (s *InvoicePaymentService) RecordUnlinkedPayment(ctx context.Context, in RecordInvoicePaymentInput, reason string) (sharedDomain.ID, error) {
	if in.PaidAt.IsZero() {
		in.PaidAt = time.Now().UTC()
	}
	description := in.Description
	if description == "" {
		description = "Unattributed payment (needs reconciliation)"
	}

	var paymentID sharedDomain.ID
	err := s.tx.RunInTransaction(ctx, func(txCtx context.Context) error {
		if in.ReceiptRef != "" {
			existing, ferr := s.payments.FindManualPaymentByReceiptRef(txCtx, in.TenantID, in.ReceiptRef)
			if ferr != nil {
				return fmt.Errorf("payment idempotency check for receipt %q: %w", in.ReceiptRef, ferr)
			}
			if existing != nil {
				paymentID = existing.ID
				return nil // already recorded — idempotent no-op
			}
		}

		payment := domain.NewPayment(
			in.Amount, description,
			in.ClientID, in.TenantID, in.TenantID,
			domain.PaymentMethod(in.Method), "manual", domain.PaymentTypeRent,
		)
		payment.SetExternalReference(in.ReceiptRef)
		payment.MarkNeedsReconciliation(reason)
		if err := payment.UpdateStatus(domain.PaymentStatusCompleted, &in.By, "Recorded unattributed payment", reason); err != nil {
			return fmt.Errorf("mark payment completed: %w", err)
		}
		// Backdate to the real receipt date for imported historical payments
		// (in.PaidAt defaults to now, so the operational path is unchanged).
		payment.SetCompletionTime(in.PaidAt)
		if err := s.payments.Create(txCtx, payment); err != nil {
			return fmt.Errorf("persist unattributed payment: %w", err)
		}
		paymentID = payment.ID
		return nil
	})
	if err != nil {
		if in.ReceiptRef != "" && database.IsUniqueViolation(err, paymentReceiptIndex) {
			if existing, ferr := s.payments.FindManualPaymentByReceiptRef(ctx, in.TenantID, in.ReceiptRef); ferr == nil && existing != nil {
				return existing.ID, nil
			}
		}
		return sharedDomain.ID{}, err
	}
	return paymentID, nil
}
