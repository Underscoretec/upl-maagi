package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// receiptIdempotencyIndex is the partial-unique index (migration
// 20260822162115) that enforces "one receipt settles a given invoice at most
// once". A CreateBatch that violates it means a racing correlation won.
const receiptIdempotencyIndex = "uq_payment_allocations_receipt_invoice"

// OpenInvoiceRepository is the narrow port the correlation service needs to
// resolve a payer's open (issued, not-fully-paid) invoices in allocation order
// and to persist the ones a payment touches.
type OpenInvoiceRepository interface {
	// FindOpenByClient returns issued, not-fully-paid invoices for a client,
	// in allocation order (the caller/impl decides the policy — default
	// oldest-due-first / FIFO).
	FindOpenByClient(ctx context.Context, tenantID, clientID sharedDomain.ID) ([]*domain.Invoice, error)
	// FindOpenByClientAndLease is FindOpenByClient scoped to ONE lease — the
	// renter pay-toward-account flow is per-lease so settlement never spans the
	// renter's other leases (the ledger double-entry + avis are per-lease).
	FindOpenByClientAndLease(ctx context.Context, tenantID, clientID, leaseID sharedDomain.ID) ([]*domain.Invoice, error)
	// FindByID returns a single tenant-scoped invoice by id (for direct,
	// by-reference allocation), or (nil, nil) when not found.
	FindByID(ctx context.Context, tenantID, invoiceID sharedDomain.ID) (*domain.Invoice, error)
	// Save persists an invoice whose settlement state changed.
	Save(ctx context.Context, invoice *domain.Invoice) error
}

// RenterCreditPort records an overpayment as renter credit. Implemented outside
// this module (credit balance currently lives on the lease) — kept abstract so
// the correlation logic has no cross-module dependency.
type RenterCreditPort interface {
	AddCredit(ctx context.Context, tenantID, clientID sharedDomain.ID, amount sharedDomain.Money, reason string, by sharedDomain.ID) error
}

// CreditDrawdownPort draws a renter's standing credit down against the invoices
// in a payment's scope BEFORE the new cash is allocated (renter-credit-lifecycle
// .md, secondary trigger — "a renter never pays cash while holding a credit").
// Implemented by RenterCreditApplicationService; nil-safe + flag-gated, and
// re-entrant (balance-based) so a receipt re-run cannot double-apply.
type CreditDrawdownPort interface {
	ApplyAvailableCreditScoped(ctx context.Context, tenantID, clientID, by sharedDomain.ID, at time.Time, invoiceID, leaseID *sharedDomain.ID) ([]domain.CreditApplication, error)
}

// Transactor runs a unit of work in a single DB transaction. The real adapter
// wraps database.RunInTransaction; tests supply an inline runner.
type Transactor interface {
	RunInTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

// LedgerAllocationPoster posts the renter-AR payment leg (Cr renter AR) for a
// settled payment allocation — the invoice-first G4 payment leg (docs/BACKLOG.md
// §A IF-4). Optional (nil-safe): when not wired via SetLedgerPosting,
// CorrelatePayment behaves exactly as before this leg existed. The
// implementation (financial InvoiceLedgerPoster) is expected to be
// flag-gated and idempotent by allocation id internally, so this call is
// always safe to make unconditionally once wired.
type LedgerAllocationPoster interface {
	PostPaymentForAllocation(ctx context.Context, tenantID, postedBy sharedDomain.ID, invoice *domain.Invoice, alloc domain.PaymentAllocation) error
	// PostOverpaymentCredit posts the on-ledger representation of an overpayment
	// routed to renter credit (renter-credit-lifecycle.md, Option Y): the excess
	// cash physically received and held in trust (agency cash +credit) and the
	// matching standing-credit liability owed back to the renter
	// (agency renter_credit +credit). Posting both keeps the trust ledger
	// self-balancing — Δcash = Δrenter_credit, so the identity is unchanged.
	// Best-effort + idempotent by payment id; nil-safe when unwired (pre-change
	// behaviour — the credit stays in renter_credit_entries only).
	PostOverpaymentCredit(ctx context.Context, tenantID, postedBy, paymentID sharedDomain.ID, credit sharedDomain.Money, occurredAt time.Time) error
}

// SettlementEventOutbox persists an invoice's enqueued domain events (notably
// invoice.paid) to the transactional outbox, in the SAME tx as the settlement,
// so the cross-module invoice.paid event is atomic with the allocation + the
// invoice-paid write. Implemented by *outbox.OutboxStore. Optional (nil-safe):
// only the payment.completed settlement path opts in (via
// CorrelatePaymentInput.EmitSettlementEvents) — the bulk-import bridge and other
// callers deliberately do NOT, so a re-import doesn't flood invoice.paid.
type SettlementEventOutbox interface {
	SaveEventCtx(ctx context.Context, event sharedDomain.DomainEvent) error
}

// PaymentCorrelationService closes the settlement loop: a received payment ->
// allocations against the payer's open invoices (oldest-first) -> persisted
// allocations + updated invoices -> any overpayment routed to renter credit,
// all in one transaction.
type PaymentCorrelationService struct {
	invoices         OpenInvoiceRepository
	allocations      domain.PaymentAllocationRepository
	credit           RenterCreditPort
	tx               Transactor
	ledger           LedgerAllocationPoster
	settlementEvents SettlementEventOutbox
	creditDrawdown   CreditDrawdownPort
}

// SetCreditDrawdown wires the optional settlement-time credit-drawdown step
// (nil-safe). When set, CorrelatePayment draws available credit down against the
// payment's in-scope invoices before allocating the new cash.
func (s *PaymentCorrelationService) SetCreditDrawdown(d CreditDrawdownPort) {
	s.creditDrawdown = d
}

// NewPaymentCorrelationService wires the correlation service.
func NewPaymentCorrelationService(
	invoices OpenInvoiceRepository,
	allocations domain.PaymentAllocationRepository,
	credit RenterCreditPort,
	tx Transactor,
) *PaymentCorrelationService {
	return &PaymentCorrelationService{invoices: invoices, allocations: allocations, credit: credit, tx: tx}
}

// SetLedgerPosting wires the optional G4 payment-leg poster after
// construction (bootstrap builds PaymentCorrelationService before
// LedgerService exists — same "wire after construction" pattern as
// InvoiceService.SetLedgerIntegration). Nil-safe: passing nil restores the
// pre-G4 behaviour (no ledger posting).
func (s *PaymentCorrelationService) SetLedgerPosting(ledger LedgerAllocationPoster) {
	s.ledger = ledger
}

// SetSettlementEventOutbox wires the optional invoice.paid emitter after
// construction (nil-safe). Only used when a CorrelatePayment call opts in via
// EmitSettlementEvents.
func (s *PaymentCorrelationService) SetSettlementEventOutbox(o SettlementEventOutbox) {
	s.settlementEvents = o
}

// CorrelatePaymentInput describes a received payment to correlate.
type CorrelatePaymentInput struct {
	PaymentID  sharedDomain.ID
	TenantID   sharedDomain.ID
	ClientID   sharedDomain.ID
	By         sharedDomain.ID
	Amount     sharedDomain.Money
	At         time.Time
	Method     string
	ReceiptRef string
	// InvoiceID, when set, correlates the payment DIRECTLY to that specific
	// invoice (deterministic by-reference allocation, used by legacy import when
	// a payment row names its invoice). When nil, the client-FIFO matcher runs.
	// A set-but-missing invoice is a hard error (no FIFO fallback) — proposal §6.4.
	InvoiceID *sharedDomain.ID
	// LeaseID, when set (and InvoiceID nil), restricts FIFO allocation to that
	// lease's open invoices — the renter pay-toward-account flow is per-lease.
	// Ignored when InvoiceID is set (by-reference wins).
	LeaseID *sharedDomain.ID
	// EmitSettlementEvents, when true, flushes each fully-settled invoice's
	// enqueued domain events (invoice.paid) to the outbox IN THIS TRANSACTION.
	// Set only by the payment.completed settlement path (PaymentService.
	// ApplyCompletedPaymentToInvoice), which is now the sole invoice settler for
	// a completed payment; the bulk-import bridge leaves it false so re-imports
	// don't re-fire invoice.paid.
	EmitSettlementEvents bool
}

// CorrelatePaymentResult reports what the correlation did.
type CorrelatePaymentResult struct {
	Allocations       []domain.PaymentAllocation `json:"allocations"`
	Credit            sharedDomain.Money         `json:"credit"`
	TouchedInvoiceIDs []sharedDomain.ID          `json:"touched_invoice_ids"`
	SettledInvoiceIDs []sharedDomain.ID          `json:"settled_invoice_ids"`
}

// CorrelatePayment allocates a payment across the payer's open invoices,
// persists the allocations and touched invoices, and routes any overpayment to
// the renter credit balance — atomically.
func (s *PaymentCorrelationService) CorrelatePayment(ctx context.Context, in CorrelatePaymentInput) (CorrelatePaymentResult, error) {
	var result CorrelatePaymentResult

	// Seed the authoritative tenant into ctx so the pgx unit-of-work (and the
	// ctx-aware repos that enlist in it) run under the correct RLS tenant.
	ctx = database.ContextWithTenant(ctx, in.TenantID.String())

	// NOTE: settlement-time credit drawdown was removed here. Applying credit to
	// the SAME invoice BEFORE allocating the incoming cash pre-settled the invoice
	// from credit, so the real cash payment then found nothing to allocate and was
	// routed to overpayment→credit — producing invoices that looked settled but
	// with no cash allocation / renter-AR payment leg (observed on KCRA import:
	// 0 payment_allocations, stuck renter-account balance). Credit is applied at
	// invoice ISSUE instead (InvoiceLedgerPostingHandler.WithCreditApplier), which
	// is correct and does not compete with incoming cash. The scope-aware
	// ApplyAvailableCreditScoped method is retained for a future, properly-ordered
	// use (apply leftover credit only AFTER cash allocation). See
	// renter-credit-lifecycle.md.

	err := s.tx.RunInTransaction(ctx, func(txCtx context.Context) error {
		// Idempotency (proposal 18): a payment is correlated at most once, keyed
		// on its receipt reference. If allocations already exist for this receipt,
		// this is a re-run (re-import or double-submit) — return the prior
		// allocations WITHOUT allocating, settling, or crediting again. Payments
		// with no receipt reference cannot be deduped and fall through (unchanged).
		if in.ReceiptRef != "" {
			existing, err := s.allocations.FindByReceiptRef(txCtx, in.TenantID, in.ReceiptRef)
			if err != nil {
				return fmt.Errorf("idempotency check for receipt %q: %w", in.ReceiptRef, err)
			}
			if len(existing) > 0 {
				result = idempotentResult(existing)
				return nil // already applied — no-op
			}
		}

		// Resolve the target invoice set: a single named invoice (by-reference)
		// or the client's open invoices (FIFO).
		var open []*domain.Invoice
		var err error
		if in.InvoiceID != nil {
			inv, ferr := s.invoices.FindByID(txCtx, in.TenantID, *in.InvoiceID)
			if ferr != nil {
				return fmt.Errorf("resolve invoice %s: %w", in.InvoiceID, ferr)
			}
			if inv == nil {
				return sharedDomain.NewDomainError("invoice_not_found",
					fmt.Sprintf("payment references invoice %s which does not exist", in.InvoiceID))
			}
			open = []*domain.Invoice{inv}
		} else if in.LeaseID != nil {
			open, err = s.invoices.FindOpenByClientAndLease(txCtx, in.TenantID, in.ClientID, *in.LeaseID)
			if err != nil {
				return fmt.Errorf("resolve open invoices for lease: %w", err)
			}
		} else {
			open, err = s.invoices.FindOpenByClient(txCtx, in.TenantID, in.ClientID)
			if err != nil {
				return fmt.Errorf("resolve open invoices: %w", err)
			}
		}

		allocs, credit, err := domain.AllocatePayment(in.PaymentID, in.TenantID, in.By, in.Amount, open, in.At)
		if err != nil {
			return fmt.Errorf("allocate payment: %w", err)
		}
		for i := range allocs {
			allocs[i].Method = in.Method
			allocs[i].ReceiptRef = in.ReceiptRef
		}

		if err := s.allocations.CreateBatch(txCtx, allocs); err != nil {
			return fmt.Errorf("persist allocations: %w", err)
		}

		// Save each invoice touched by an allocation exactly once, in allocation
		// order (deterministic).
		byID := make(map[sharedDomain.ID]*domain.Invoice, len(open))
		for _, inv := range open {
			byID[inv.ID] = inv
		}
		saved := make(map[sharedDomain.ID]bool, len(allocs))
		for _, a := range allocs {
			if saved[a.InvoiceID] {
				continue
			}
			saved[a.InvoiceID] = true
			inv := byID[a.InvoiceID]
			if inv == nil {
				continue
			}
			if err := s.invoices.Save(txCtx, inv); err != nil {
				return fmt.Errorf("save invoice %s: %w", a.InvoiceID, err)
			}
			result.TouchedInvoiceIDs = append(result.TouchedInvoiceIDs, a.InvoiceID)
			if inv.Status == domain.InvoiceStatusPaid {
				result.SettledInvoiceIDs = append(result.SettledInvoiceIDs, a.InvoiceID)
				// Emit the invoice's enqueued domain events (invoice.paid) in THIS
				// tx when the caller opted in — makes the cross-module invoice.paid
				// atomic with the allocation + invoice-paid write, now that this
				// path (not the ledger handler's MarkInvoicePaid) is the settler.
				if in.EmitSettlementEvents && s.settlementEvents != nil {
					for _, ev := range inv.GetEvents() {
						if err := s.settlementEvents.SaveEventCtx(txCtx, ev); err != nil {
							return fmt.Errorf("emit settlement event for invoice %s: %w", a.InvoiceID, err)
						}
					}
				}
			}
		}

		// G4 payment leg (invoice-first close-out): post a Cr renter-AR entry per
		// allocation, in the same transaction as the allocation/invoice writes —
		// if the ledger post fails, the whole correlation rolls back rather than
		// leaving an allocation with no matching ledger entry. Flag-gated + no-op
		// when not wired (pre-G4 behaviour); supports partial settlement since it
		// runs once per allocation, not once per payment.
		if s.ledger != nil {
			for _, a := range allocs {
				inv := byID[a.InvoiceID]
				if inv == nil {
					continue
				}
				if err := s.ledger.PostPaymentForAllocation(txCtx, in.TenantID, in.By, inv, a); err != nil {
					return fmt.Errorf("post ledger payment leg for allocation %s: %w", a.ID, err)
				}
			}
		}

		if credit.Amount > 0 {
			if err := s.credit.AddCredit(txCtx, in.TenantID, in.ClientID, credit, "invoice overpayment", in.By); err != nil {
				return fmt.Errorf("route overpayment to credit: %w", err)
			}
			// Mirror the overpayment onto the trust ledger (renter-credit-lifecycle.md,
			// Option Y): the excess cash is physically held (+agency cash) and owed back
			// to the renter (+agency renter_credit). Without this the excess cash is
			// invisible to the ledger. Best-effort + idempotent (by payment id); the
			// renter_credit_entries write above is the authoritative per-client record.
			if s.ledger != nil {
				if err := s.ledger.PostOverpaymentCredit(txCtx, in.TenantID, in.By, in.PaymentID, credit, in.At); err != nil {
					return fmt.Errorf("post overpayment credit legs: %w", err)
				}
			}
		}

		result.Allocations = allocs
		result.Credit = credit
		return nil
	})
	if err != nil {
		// Concurrency backstop (proposal 18 slice 2): the app pre-check above is
		// racy — two simultaneous correlations of the same receipt can both pass
		// it, then both try to insert. The partial-unique index lets exactly one
		// win; the loser's CreateBatch violates it and the tx rolls back. Convert
		// that into the idempotent no-op by re-reading the winner's allocations.
		if in.ReceiptRef != "" && database.IsUniqueViolation(err, receiptIdempotencyIndex) {
			if existing, ferr := s.allocations.FindByReceiptRef(ctx, in.TenantID, in.ReceiptRef); ferr == nil && len(existing) > 0 {
				return idempotentResult(existing), nil
			}
		}
		return CorrelatePaymentResult{}, err
	}
	return result, nil
}

// idempotentResult builds the no-op result returned when a payment's receipt was
// already correlated (pre-check hit, or the unique-index race backstop): report
// the already-applied allocations and their distinct invoices, create nothing.
func idempotentResult(existing []domain.PaymentAllocation) CorrelatePaymentResult {
	res := CorrelatePaymentResult{Allocations: existing}
	seen := make(map[sharedDomain.ID]bool, len(existing))
	for _, a := range existing {
		if !seen[a.InvoiceID] {
			seen[a.InvoiceID] = true
			res.TouchedInvoiceIDs = append(res.TouchedInvoiceIDs, a.InvoiceID)
		}
	}
	return res
}
