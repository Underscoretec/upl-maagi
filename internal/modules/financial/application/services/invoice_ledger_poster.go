package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// InvoiceLedgerPoster posts the renter accounts-receivable legs of the
// invoice-first close-out (G4): a CHARGE (Dr renter AR) on invoice issue and a
// PAYMENT (Cr renter AR) on settlement. This is the "charge-leg on invoice
// issue" keystone (docs/BACKLOG.md §A IF-4) that lets renter_accounts.balance
// be fed by the invoice lifecycle instead of the schedule-driven 4-leg
// projection — see docs/proposals/agency/financial/invoice/10-target-accounting-model.md.
//
// Scope: renter AR leg (charge + payment), plus the owner-payable and
// agency-commission legs, posted cash-basis on collection per allocation
// (docs/proposals/agency/financial/invoice/
// 11-owner-agency-ledger-legs-decision.md, Option A). On a mixed invoice the
// owner/agency legs apply to the RENT portion only (IF-4-rem): deposits are a
// held liability and standalone fees are agency revenue booked separately, so
// both are excluded from the split; the renter-AR leg is unaffected.
//
// Flag-gated + idempotent + non-fatal on resolution failure:
//   - `enabled` gates every posting (default OFF via IsInvoiceGenerationEnabled) —
//     dormant by default so this cannot double-post against the live
//     schedule-driven 4-leg path in prod.
//   - IF-9 per-lease exclusivity: even with the flag on, PostCharge and
//     PostPaymentForAllocation only post when the resolved renter account's
//     BillingMode is "invoice" — a "schedule" account (the default) is owned
//     by the legacy 4-leg projection instead. This is the second half of the
//     double-post guard: the flag gates the feature globally, BillingMode
//     gates it per lease.
//   - Idempotent by (source_type, source_id) via LedgerRepository.ExistsBySource
//     — re-delivery of invoice.created, or a second settlement callback for the
//     same allocation, never double-posts. The renter, owner, and agency legs
//     each use a distinct source_type so they are independently idempotent.
//   - If the invoice or its renter account can't be resolved, logs a warning
//     and returns nil (skip, don't crash) — this is a best-effort side channel,
//     not the invoice/payment write path itself. The same applies to the
//     owner/agency legs: if the owner account can't be resolved, or the
//     invoice has no rent portion, those legs are skipped without affecting the
//     renter leg that was already posted.
type InvoiceLedgerPoster struct {
	invoices      domain.InvoiceRepository
	accounts      domain.RenterAccountRepository
	ownerAccounts domain.OwnerAccountRepository
	ledgerRepo    domain.LedgerRepository
	ledger        *LedgerService
	enabled       func() bool
	logger        sharedDomain.Logger

	// engagementReader resolves the per-property rental commission rate (#1171) via
	// a consumer-owned port (no engagement-domain import). Optional/nil-safe: when
	// unwired or no active rental engagement carries a rate, the owner-account rate
	// is the fallback.
	engagementReader ActiveRentalEngagementReader

	// commissionResolver, when wired, lets an authored commission_rules row
	// override the legacy engagement/owner-account rate — enabling per-unit and
	// per-lease overrides and fixed amounts (via CommissionRule.Compute). Optional
	// and strangler-safe: when unset, or when no rule is authored for the lease's
	// scope chain, the poster uses the legacy rate path unchanged. See
	// commission-resolution.md §14 (authored-first shim).
	commissionResolver *CommissionResolver

	// advances recovers open owner advances from the owner's share once it is
	// credited (after commission; capped by the owner's balance so the period's
	// costs come first). Optional: unset, no advance is recovered here.
	advances advanceRecoverer

	// depositCustody says who holds a lease's deposit; an owner-held deposit is
	// credited to the owner instead of the agency's deposit bucket. Optional.
	depositCustody LeaseDepositCustodyReader

	// taxSetAside and taxReserve set money aside for the owner's property tax out of the owner's share, under
	// the owner's approved funding plan (see invoice_ledger_poster_tax_set_aside.go). Optional.
	taxSetAside TaxSetAsideCalculator
	taxReserve  taxReservePoster
}

// advanceRecoverer is the port over OwnerAdvanceService.RecoverFromCollection.
type advanceRecoverer interface {
	RecoverFromCollection(ctx context.Context, ownerID sharedDomain.ID, credited sharedDomain.Money, sourceID sharedDomain.ID, collectedAt time.Time, tenantID, actorID sharedDomain.ID) (sharedDomain.Money, error)
}

// SetAdvanceRecoverer wires advance recovery into rent collection.
func (p *InvoiceLedgerPoster) SetAdvanceRecoverer(r advanceRecoverer) { p.advances = r }

// LeaseDepositCustodyReader reads who holds a lease's security deposit
// (held_by_agency | held_by_owner | previously_satisfied | no_deposit_required).
type LeaseDepositCustodyReader interface {
	LeaseDepositCustody(ctx context.Context, leaseID, tenantID sharedDomain.ID) (string, error)
}

// SetDepositCustodyReader wires the lease custody read. Unset, every collected
// deposit is held by the agency.
func (p *InvoiceLedgerPoster) SetDepositCustodyReader(r LeaseDepositCustodyReader) { p.depositCustody = r }

// SetEngagementReader wires the optional active-rental-engagement reader used to
// resolve the per-property rental commission rate (#1171). When unset, the poster
// falls back to the owner-account commission rate, preserving prior behaviour.
func (p *InvoiceLedgerPoster) SetEngagementReader(r ActiveRentalEngagementReader) {
	p.engagementReader = r
}

// SetCommissionResolver wires the optional commission resolver. When unset, or
// when it resolves no authored rule for the invoice's scope chain, the poster's
// legacy rate path runs unchanged — so wiring it is behaviour-preserving until a
// rule is authored.
func (p *InvoiceLedgerPoster) SetCommissionResolver(r *CommissionResolver) {
	p.commissionResolver = r
}

// NewInvoiceLedgerPoster wires the poster. ledgerRepo is passed explicitly
// (rather than reached through LedgerService, which doesn't expose it) so the
// idempotency check (ExistsBySource) is a direct, narrow dependency.
// ownerAccounts is likewise a narrow, direct dependency (rather than the full
// OwnerAccountService) — GetByOwnerID is a thin pass-through and this poster
// has no other need for OwnerAccountService's surface.
func NewInvoiceLedgerPoster(
	invoices domain.InvoiceRepository,
	accounts domain.RenterAccountRepository,
	ownerAccounts domain.OwnerAccountRepository,
	ledgerRepo domain.LedgerRepository,
	ledger *LedgerService,
	enabled func() bool,
	logger sharedDomain.Logger,
) *InvoiceLedgerPoster {
	return &InvoiceLedgerPoster{
		invoices:      invoices,
		accounts:      accounts,
		ownerAccounts: ownerAccounts,
		ledgerRepo:    ledgerRepo,
		ledger:        ledger,
		enabled:       enabled,
		logger:        logger,
	}
}

func (p *InvoiceLedgerPoster) warn(msg string, fields ...sharedDomain.Field) {
	if p.logger != nil {
		p.logger.Warn(msg, fields...)
	}
}

func (p *InvoiceLedgerPoster) info(msg string, fields ...sharedDomain.Field) {
	if p.logger != nil {
		p.logger.Info(msg, fields...)
	}
}

// isFlagEnabled reports whether the invoice-first ledger posting is enabled.
// Defaults to disabled (dormant) when no gate function was wired.
func (p *InvoiceLedgerPoster) isFlagEnabled() bool {
	return p.enabled != nil && p.enabled()
}

// PostCharge posts the Dr renter-AR charge leg for an issued invoice.
// No-op (nil error) when: the flag is off, the invoice/tenant/account cannot
// be resolved, or a charge was already posted for this invoice (idempotent
// replay-safe via SourceType="invoice", SourceID=invoiceID).
func (p *InvoiceLedgerPoster) PostCharge(ctx context.Context, invoiceID, tenantID, postedBy sharedDomain.ID) error {
	if !p.isFlagEnabled() {
		return nil
	}

	// Ensure ctx carries the tenant this call is scoped to before touching any
	// repository that resolves its tenant from context rather than a direct
	// parameter (InvoiceRepository.GetByID — its domain interface has no
	// tenantID param, see getByIDSQLC's doc comment). Callers driven by the
	// production event handler already do this (InvoiceLedgerPostingHandler
	// composes database.RunInBackgroundRLSContext, which calls
	// database.ContextWithTenant itself), but PostCharge takes tenantID as an
	// explicit, already-authoritative argument — it must not silently depend
	// on every caller having separately threaded the same value into ctx.
	// Without this, a caller passing a bare context.Background() (as a direct
	// unit/integration-test call bypassing the event-handler wrapper does)
	// makes the pgx read below fail closed (RunInTenantTx refuses an empty
	// tenantID) — GetByID's error is swallowed by the warn-and-skip below, so
	// the charge leg silently never posts instead of erroring loudly.
	ctx = database.ContextWithTenant(ctx, tenantID.String())

	invoice, err := p.invoices.GetByID(ctx, invoiceID)
	if err != nil {
		p.warn("invoice ledger posting: could not load invoice for charge posting, skipping",
			sharedDomain.Field{Key: "invoice_id", Value: invoiceID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		return nil
	}
	return p.postChargeForInvoice(ctx, invoice, tenantID, postedBy)
}

// PostChargeForInvoice posts the renter-AR charge leg for an invoice the caller
// ALREADY has in hand, skipping the GetByID re-read in PostCharge.
//
// The synchronous import path (InvoiceImportProcessor) needs this: it posts the
// charge immediately after creating the invoice, and a fresh read-by-id in that
// window returned invoice_not_found for the just-committed row (observed on the
// KCRA re-import — 1697/1808 charges silently skipped, so no renter_charge legs
// and empty statements). Passing the freshly-upserted aggregate removes the read
// entirely — the same shape PostPaymentForAllocation already uses (it takes the
// invoice as a parameter). Same guards and idempotency as PostCharge.
func (p *InvoiceLedgerPoster) PostChargeForInvoice(ctx context.Context, invoice *domain.Invoice, tenantID, postedBy sharedDomain.ID) error {
	if !p.isFlagEnabled() {
		return nil
	}
	if invoice == nil {
		return nil
	}
	ctx = database.ContextWithTenant(ctx, tenantID.String())
	return p.postChargeForInvoice(ctx, invoice, tenantID, postedBy)
}

// postChargeForInvoice is the shared core: tenant-match check, idempotency guard,
// renter-account resolution + billing-mode gate, and the charge-leg post. Callers
// are responsible for the flag gate and for ensuring ctx carries the tenant.
func (p *InvoiceLedgerPoster) postChargeForInvoice(ctx context.Context, invoice *domain.Invoice, tenantID, postedBy sharedDomain.ID) error {
	invoiceID := invoice.ID
	if invoice.TenantID != tenantID {
		p.warn("invoice ledger posting: invoice tenant mismatch, skipping",
			sharedDomain.Field{Key: "invoice_id", Value: invoiceID.String()})
		return nil
	}

	exists, err := p.ledgerRepo.ExistsBySource(ctx, sourceTypeInvoice, invoiceID, tenantID)
	if err != nil {
		p.warn("invoice ledger posting: idempotency check failed, skipping",
			sharedDomain.Field{Key: "invoice_id", Value: invoiceID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		return nil
	}
	if exists {
		return nil // already posted — idempotent no-op
	}

	account, ok := p.resolveRenterAccount(ctx, invoice, tenantID)
	if !ok {
		p.warn("invoice ledger posting: could not resolve renter account for invoice, skipping",
			sharedDomain.Field{Key: "invoice_id", Value: invoiceID.String()},
			sharedDomain.Field{Key: "client_id", Value: invoice.ClientID.String()})
		return nil
	}

	sourceID := invoiceID
	if _, err := p.ledger.PostChargeToRenter(ctx, PostChargeToRenterRequest{
		AccountID:   account.GetID(),
		Amount:      invoice.TotalAmount,
		Category:    string(domain.CategoryRenterCharge),
		Description: fmt.Sprintf("Invoice #%s", invoice.InvoiceNumber),
		OccurredAt:  invoice.IssueDate,
		SourceType:  sourceTypeInvoice,
		SourceID:    &sourceID,
		PropertyID:  invoice.PropertyID,
	}, tenantID, postedBy); err != nil {
		return fmt.Errorf("post invoice charge leg for invoice %s: %w", invoiceID, err)
	}

	return nil
}

// sourceTypeInvoiceCancellation keys the renter-AR leg that releases the unpaid
// part of a cancelled invoice's charge, one per invoice.
const sourceTypeInvoiceCancellation = "invoice_cancellation"

// ReverseUnpaidCharge releases, on the renter account, the part of a cancelled
// invoice's charge that was never paid, so the renter balance and arrears stop
// counting it. What was paid stays (it is refunded separately). No-op when the
// flag is off, no charge was posted, nothing is unpaid, or it was already
// released (idempotent per invoice). Best-effort callers log the error.
func (p *InvoiceLedgerPoster) ReverseUnpaidCharge(ctx context.Context, invoice *domain.Invoice, tenantID, postedBy sharedDomain.ID) error {
	if !p.isFlagEnabled() || invoice == nil {
		return nil
	}
	ctx = database.ContextWithTenant(ctx, tenantID.String())

	unpaid := invoice.TotalAmount.Amount - invoice.PaidAmount.Amount
	if unpaid <= 0 {
		return nil
	}
	charged, err := p.ledgerRepo.ExistsBySource(ctx, sourceTypeInvoice, invoice.ID, tenantID)
	if err != nil || !charged {
		return err // no charge on the ledger, nothing to release
	}
	released, err := p.ledgerRepo.ExistsBySource(ctx, sourceTypeInvoiceCancellation, invoice.ID, tenantID)
	if err != nil || released {
		return err
	}
	account, ok := p.resolveRenterAccount(ctx, invoice, tenantID)
	if !ok {
		p.warn("invoice ledger posting: could not resolve renter account to release a cancelled invoice, skipping",
			sharedDomain.Field{Key: "invoice_id", Value: invoice.ID.String()})
		return nil
	}
	sourceID := invoice.ID
	if _, err := p.ledger.PostPaymentToRenter(ctx, PostPaymentToRenterRequest{
		AccountID:   account.GetID(),
		Amount:      sharedDomain.NewMoneyFromMinorUnits(unpaid, invoice.TotalAmount.Currency),
		Category:    string(domain.CategoryRenterPayment),
		Description: fmt.Sprintf("Invoice #%s cancelled — unpaid balance released", invoice.InvoiceNumber),
		OccurredAt:  time.Now().UTC(),
		SourceType:  sourceTypeInvoiceCancellation,
		SourceID:    &sourceID,
		PropertyID:  invoice.PropertyID,
	}, tenantID, postedBy); err != nil {
		return fmt.Errorf("release cancelled invoice %s: %w", invoice.ID, err)
	}
	return nil
}

// PostPaymentForAllocation posts the Cr renter-AR payment leg for a settled
// payment allocation. Idempotent per allocation id (SourceType=
// "payment_allocation", SourceID=allocation.ID) — supports partial settlement:
// call once per allocation as they are created, including multiple allocations
// against the same invoice over time (partial, then a further payment).
func (p *InvoiceLedgerPoster) PostPaymentForAllocation(
	ctx context.Context,
	tenantID, postedBy sharedDomain.ID,
	invoice *domain.Invoice,
	alloc domain.PaymentAllocation,
) error {
	if !p.isFlagEnabled() {
		return nil
	}
	if invoice == nil {
		return nil
	}

	// See PostCharge's identical guard above — this poster's callers must not
	// be relied on to have separately threaded tenantID into ctx.
	ctx = database.ContextWithTenant(ctx, tenantID.String())

	exists, err := p.ledgerRepo.ExistsBySource(ctx, sourceTypePaymentAllocation, alloc.ID, tenantID)
	if err != nil {
		p.warn("invoice ledger posting: idempotency check failed for allocation, skipping",
			sharedDomain.Field{Key: "allocation_id", Value: alloc.ID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		return nil
	}
	if exists {
		return nil // already posted — idempotent no-op
	}

	account, ok := p.resolveRenterAccount(ctx, invoice, tenantID)
	if !ok {
		p.warn("invoice ledger posting: could not resolve renter account for allocation, skipping",
			sharedDomain.Field{Key: "allocation_id", Value: alloc.ID.String()},
			sharedDomain.Field{Key: "invoice_id", Value: invoice.ID.String()})
		return nil
	}

	sourceID := alloc.ID
	if _, err := p.ledger.PostPaymentToRenter(ctx, PostPaymentToRenterRequest{
		AccountID:   account.GetID(),
		Amount:      alloc.Amount,
		Category:    string(domain.CategoryRenterPayment),
		Description: fmt.Sprintf("Payment for invoice #%s", invoice.InvoiceNumber),
		OccurredAt:  alloc.AppliedAt,
		SourceType:  sourceTypePaymentAllocation,
		SourceID:    &sourceID,
		PropertyID:  invoice.PropertyID,
	}, tenantID, postedBy); err != nil {
		return fmt.Errorf("post payment leg for allocation %s: %w", alloc.ID, err)
	}

	// Model B (Phase 1b): mirror the cash receipt into the agency TRUST-CASH
	// account. The renter-AR leg above recorded the renter's settlement; the same
	// cash physically enters the agency's trust holding — the counterpart to the
	// owner-payout cash-OUT legs (so trust cash = collected − disbursed). Full
	// allocation amount (all cash received, not just the rent portion).
	// Best-effort + idempotent by (source_type, source_id): the renter leg already
	// succeeded and must not be rolled back by a cash-leg issue here.
	if err := p.ledger.PostAgencyCashIn(ctx, PostAgencyCashInRequest{
		Amount:      alloc.Amount,
		Category:    "trust_cash_in",
		Description: fmt.Sprintf("Rent collected into trust — invoice #%s", invoice.InvoiceNumber),
		OccurredAt:  alloc.AppliedAt,
		SourceType:  "trust_cash_in",
		SourceID:    &sourceID,
		PropertyID:  invoice.PropertyID,
	}, tenantID, postedBy); err != nil {
		p.warn("invoice ledger posting: failed to post trust cash-in leg (best-effort)",
			sharedDomain.Field{Key: "allocation_id", Value: alloc.ID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
	}

	// Cash-basis owner + agency legs (decision doc 11, Option A) — proportional
	// to this allocation, rent portion only. Always best-effort: the renter-AR
	// leg above already succeeded and must not be affected by a problem here.
	p.postOwnerAgencyLegsForAllocation(ctx, tenantID, postedBy, invoice, alloc)
	// B-collect-2 (2b): recognise the non-rent portions of the settlement so the
	// trust identity holds — deposit → deposit_liability, fee/penalty/other →
	// agency revenue. Independent of the rent (owner/agency) split above; runs
	// even for a deposit/fee-only invoice.
	p.postItemTypeRecognitionForAllocation(ctx, tenantID, postedBy, invoice, alloc)

	return nil
}

// PostOverpaymentCredit posts the on-ledger representation of an overpayment that
// the correlation service routed to renter credit (renter-credit-lifecycle.md,
// Option Y). The excess cash was physically received but — unlike the allocated
// portion — never reached the ledger; this posts the two legs that make the ledger
// reflect reality and stay self-balancing:
//
//	agency cash +credit            (the excess held in trust — an asset)
//	agency renter_credit +credit   (owed back to the renter — a liability)
//
// Δcash = Δrenter_credit, so the trust identity is unchanged. Both legs are
// idempotent by (source_type, payment id) and posted best-effort (a failure is
// logged, not fatal) — the authoritative per-client record is renter_credit_entries,
// written by the caller in the same correlation tx.
func (p *InvoiceLedgerPoster) PostOverpaymentCredit(
	ctx context.Context,
	tenantID, postedBy, paymentID sharedDomain.ID,
	credit sharedDomain.Money,
	occurredAt time.Time,
) error {
	if !p.isFlagEnabled() || credit.Amount <= 0 {
		return nil
	}
	ctx = database.ContextWithTenant(ctx, tenantID.String())
	src := paymentID

	// Excess cash physically held in trust (+cash).
	if err := p.ledger.PostAgencyCashIn(ctx, PostAgencyCashInRequest{
		Amount:      credit,
		Kind:        domain.AgencyAccountKindCash,
		Category:    "overpayment_cash_held",
		Description: "Overpayment held in trust cash",
		OccurredAt:  occurredAt,
		SourceType:  sourceTypeOverpaymentCash,
		SourceID:    &src,
	}, tenantID, postedBy); err != nil {
		p.warn("invoice ledger posting: failed to post overpayment trust-cash leg (best-effort)",
			sharedDomain.Field{Key: "payment_id", Value: paymentID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
	}

	// Standing credit liability owed back to the renter (+renter_credit).
	if err := p.ledger.PostAgencyCashIn(ctx, PostAgencyCashInRequest{
		Amount:      credit,
		Bucket:      domain.AgencyBucketRenterCredit,
		Category:    "renter_credit_held",
		Description: "Renter credit held (overpayment)",
		OccurredAt:  occurredAt,
		SourceType:  sourceTypeRenterCreditCreated,
		SourceID:    &src,
	}, tenantID, postedBy); err != nil {
		p.warn("invoice ledger posting: failed to post renter_credit liability leg (best-effort)",
			sharedDomain.Field{Key: "payment_id", Value: paymentID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
	}
	return nil
}

// postOwnerAgencyLegsForAllocation posts the cash-basis owner-payable +
// agency-commission legs for a settled payment allocation (docs/proposals/
// agency/financial/invoice/11-owner-agency-ledger-legs-decision.md, Option A):
// proportional to the amount actually collected (alloc.Amount), rent portion
// only. Owner resolution mirrors PaymentReceivedEventHandler
// (renterAccount.OwnerID -> ownerAccounts.GetByOwnerID); the commission rate is
// the per-property rental engagement rate when available (#1171), falling back
// to ownerAccount.CommissionRate otherwise. The schedule-driven path still uses
// the owner-account rate — unifying the two is tracked under #1171.
//
// Always non-fatal: any resolution, gating, or posting failure is logged and
// skipped — the renter-AR leg (already posted by the caller) is never rolled
// back or blocked by a problem here.
func (p *InvoiceLedgerPoster) postOwnerAgencyLegsForAllocation(
	ctx context.Context,
	tenantID, postedBy sharedDomain.ID,
	invoice *domain.Invoice,
	alloc domain.PaymentAllocation,
) {
	if p.ownerAccounts == nil {
		return
	}
	// IF-4-rem — carried-forward arrears (opening balance) are owner-side
	// deferred (P4 / policy): the renter owes them, but they are not rent MAAGI
	// brokered, so no owner/agency legs.
	if invoice.BillingRole == domain.BillingRoleOpeningBalance {
		return
	}
	// IF-4-rem — the owner/agency legs apply to the RENT portion of the
	// allocation only (rent + prepaid_rent; a payment covers the rent lines
	// first, see Invoice.SplitPayment). Deposit is a held liability and standalone fees are agency
	// revenue booked separately (doc 10 G4 scope, doc 11 Option A) — neither is
	// owner-shared or rent-commissionable. A pure deposit/fee invoice has no
	// rent portion and is skipped entirely (the renter-AR leg is unaffected).
	rentPortion, hasRent := invoice.CommissionablePortion(alloc.Amount, appliedBefore(invoice, alloc))
	if !hasRent {
		p.info("invoice ledger posting: allocation has no rent portion, skipping owner/agency legs",
			sharedDomain.Field{Key: "invoice_id", Value: invoice.ID.String()},
			sharedDomain.Field{Key: "allocation_id", Value: alloc.ID.String()})
		return
	}

	exists, err := p.ledgerRepo.ExistsBySource(ctx, sourceTypeOwnerRentCollection, alloc.ID, tenantID)
	if err != nil {
		p.warn("invoice ledger posting: idempotency check failed for owner leg, skipping",
			sharedDomain.Field{Key: "allocation_id", Value: alloc.ID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		return
	}
	if exists {
		return // already posted — idempotent no-op
	}

	renterAccount, ok := p.resolveRenterAccount(ctx, invoice, tenantID)
	if !ok {
		p.warn("invoice ledger posting: could not resolve renter account for owner/agency legs, skipping",
			sharedDomain.Field{Key: "allocation_id", Value: alloc.ID.String()})
		return
	}

	ownerAccount, err := p.ownerAccounts.GetByOwnerID(ctx, renterAccount.OwnerID, tenantID)
	if err != nil {
		p.warn("invoice ledger posting: could not resolve owner account, skipping owner/agency legs",
			sharedDomain.Field{Key: "owner_id", Value: renterAccount.OwnerID.String()},
			sharedDomain.Field{Key: "allocation_id", Value: alloc.ID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		return
	}

	// Commission — resolved via the shared resolveRentCommission (the SAME helper
	// the reconciliation re-derives from, so they never diverge): an authored
	// commission_rules rule (incl. per-unit/per-lease overrides + fixed) wins, else
	// the per-property engagement rate (#1171), else the owner-account rate. See
	// commission-resolution.md §14.
	comm := resolveRentCommission(ctx, tenantID, invoice, rentPortion, ownerAccount.CommissionRate, alloc.AppliedAt, p.engagementReader, p.commissionResolver, p.warn)
	commissionAmount := comm.Amount
	commissionRate := comm.EffectiveRate
	if commissionAmount.Amount == 0 {
		propertyIDStr := ""
		if invoice.PropertyID != nil {
			propertyIDStr = invoice.PropertyID.String()
		}
		p.warn("invoice ledger posting: 0 commission — agency commission leg will be empty",
			sharedDomain.Field{Key: "owner_account_id", Value: ownerAccount.GetID().String()},
			sharedDomain.Field{Key: "property_id", Value: propertyIDStr},
			sharedDomain.Field{Key: "rate_source", Value: comm.Source},
			sharedDomain.Field{Key: "allocation_id", Value: alloc.ID.String()})
	}
	ownerAmount, err := rentPortion.Subtract(commissionAmount)
	if err != nil {
		p.warn("invoice ledger posting: failed to compute owner/commission split, skipping",
			sharedDomain.Field{Key: "allocation_id", Value: alloc.ID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		return
	}

	sourceID := alloc.ID
	if _, err := p.ledger.PostRentCollectionSplit(ctx, PostRentCollectionSplitRequest{
		OwnerAccountID:   ownerAccount.GetID(),
		OwnerAmount:      ownerAmount,
		CommissionAmount: commissionAmount,
		CommissionRate:   commissionRate,
		Description:      fmt.Sprintf("Owner/agency split for invoice #%s", invoice.InvoiceNumber),
		OwnerSourceType:  sourceTypeOwnerRentCollection,
		AgencySourceType: sourceTypeAgencyCommission,
		SourceID:         &sourceID,
		OccurredAt:       alloc.AppliedAt,
		PropertyID:       invoice.PropertyID,
	}, tenantID, postedBy); err != nil {
		p.warn("invoice ledger posting: failed to post owner/agency split, skipping",
			sharedDomain.Field{Key: "allocation_id", Value: alloc.ID.String()},
			sharedDomain.Field{Key: "owner_account_id", Value: ownerAccount.GetID().String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		return
	}

	// The owner's share is credited. Priority: commission (taken above), then the tax set-aside, then advance
	// recovery from what is left.
	setAside := p.setAsideTax(ctx, tenantID, postedBy, renterAccount.OwnerID, ownerAccount, setAsideProperty(invoice, renterAccount), alloc, rentPortion, ownerAmount)
	recoverable := ownerAmount
	if setAside.Amount > 0 {
		if left, err := ownerAmount.Subtract(setAside); err == nil {
			recoverable = left
		}
	}
	if p.advances != nil {
		if _, err := p.advances.RecoverFromCollection(ctx, renterAccount.OwnerID, recoverable, alloc.ID, alloc.AppliedAt, tenantID, postedBy); err != nil {
			p.warn("invoice ledger posting: advance recovery failed; it will be retried with the next collection",
				sharedDomain.Field{Key: "allocation_id", Value: alloc.ID.String()},
				sharedDomain.Field{Key: "owner_id", Value: renterAccount.OwnerID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
	}
}

// resolveRenterAccount resolves the financial.renter_accounts row that an
// invoice's charge/payment legs should post against.
//
// invoice.ClientID is NOT used as the primary key: it is a soft reference that
// can hold either a renter PROFILE id (imported/legacy renters — 0 of 604 KCRA
// renters have a linked user, see migration 20260808051128) or a linked user
// id (portal-created payments), while RenterAccount.RenterID is always the
// profile id. There is no existing reconciliation between the two forms, so
// resolving by ClientID alone can silently miss. Lease/contract id is
// unambiguous (it's how the existing invoice_service.go auto-charge-on-send
// path already resolves the account) and is tried first; ClientID is only a
// last-resort fallback for invoices with no lease link.
func (p *InvoiceLedgerPoster) resolveRenterAccount(ctx context.Context, invoice *domain.Invoice, tenantID sharedDomain.ID) (*domain.RenterAccount, bool) {
	if invoice.LeaseID != nil {
		if account, err := p.accounts.GetByLeaseID(ctx, *invoice.LeaseID, tenantID); err == nil && account != nil {
			return account, true
		}
	}
	if invoice.ContractID != nil {
		if account, err := p.accounts.GetByLeaseID(ctx, *invoice.ContractID, tenantID); err == nil && account != nil {
			return account, true
		}
	}
	if !invoice.ClientID.IsEmpty() {
		if account, err := p.accounts.GetByRenterID(ctx, invoice.ClientID, tenantID); err == nil && account != nil {
			return account, true
		}
	}
	return nil, false
}

const (
	sourceTypeInvoice           = "invoice"
	sourceTypePaymentAllocation = "payment_allocation"
	// sourceTypeOwnerRentCollection and sourceTypeAgencyCommission are the
	// idempotency/audit keys for the owner + agency cash-basis legs (decision
	// doc 11, Option A) — deliberately distinct from each other and from
	// sourceTypePaymentAllocation so each leg is independently queryable and
	// idempotent, even though all three share the same SourceID (the
	// allocation id).
	sourceTypeOwnerRentCollection = "owner_rent_collection"
	sourceTypeAgencyCommission    = "agency_commission"
	// B-collect-2 (2b) recognition legs — each independently idempotent on the
	// allocation id.
	sourceTypeDepositRecognition = "deposit_liability_recognition"
	sourceTypeFeeRecognition     = "agency_fee_recognition"
	// Overpayment → renter-credit on-ledger legs (renter-credit-lifecycle.md).
	// Both key off the payment id (not an allocation — the excess is unallocated);
	// distinct source types so the cash leg and the liability leg are each
	// independently idempotent and queryable.
	sourceTypeOverpaymentCash     = "overpayment_cash_held"
	sourceTypeRenterCreditCreated = "renter_credit_created"
)

// appliedBefore is what the invoice had received before this allocation. The
// caller posts right after settling, so the invoice's paid amount already
// includes the allocation (paid = the sum of its allocations).
func appliedBefore(invoice *domain.Invoice, alloc domain.PaymentAllocation) sharedDomain.Money {
	before := invoice.PaidAmount.Amount - alloc.Amount.Amount
	if before < 0 {
		before = 0
	}
	return sharedDomain.NewMoneyFromMinorUnits(before, alloc.Amount.Currency)
}

// postItemTypeRecognitionForAllocation recognises the NON-rent portions of a
// settlement allocation (B-collect-2 / Model B 2b) so the trust identity holds
// (agency_cash = Σ owner + Σ deposit_liability + agency(commission + fee − opex)):
//   - deposit portion  → credit the deposit_liability trust account
//   - remainder (fee / penalty / other) → credit the agency commission_revenue
//     account as fee revenue (the agency keeps it)
//
// The rent portion's owner/agency split is posted separately
// (postOwnerAgencyLegsForAllocation); this covers everything else, so the three
// recognised portions sum to the full allocation. Best-effort + idempotent per
// (source_type, allocation id). Opening-balance and non-rental invoices are
// skipped (no brokered portions).
func (p *InvoiceLedgerPoster) postItemTypeRecognitionForAllocation(
	ctx context.Context,
	tenantID, postedBy sharedDomain.ID,
	invoice *domain.Invoice,
	alloc domain.PaymentAllocation,
) {
	if invoice == nil || invoice.Type != domain.InvoiceTypeRental ||
		invoice.BillingRole == domain.BillingRoleOpeningBalance {
		return
	}
	sourceID := alloc.ID

	// Deposit portion → deposit_liability (agency-held custody), or the owner's
	// balance when the owner holds the deposit (the agency passes it on).
	var depositAmt int64
	applied := appliedBefore(invoice, alloc)
	if depositPortion, ok := invoice.DepositPortion(alloc.Amount, applied); ok && p.depositHeldByOwner(ctx, invoice, tenantID) {
		depositAmt = depositPortion.Amount
		p.postOwnerHeldDeposit(ctx, tenantID, postedBy, invoice, alloc, depositPortion)
	} else if ok {
		depositAmt = depositPortion.Amount
		if err := p.ledger.PostAgencyCashIn(ctx, PostAgencyCashInRequest{
			Amount:      depositPortion,
			Kind:        domain.AgencyAccountKindDepositLiability,
			Category:    "deposit_held",
			Description: fmt.Sprintf("Security deposit held in trust — invoice #%s", invoice.InvoiceNumber),
			OccurredAt:  alloc.AppliedAt,
			SourceType:  sourceTypeDepositRecognition,
			SourceID:    &sourceID,
			PropertyID:  invoice.PropertyID,
		}, tenantID, postedBy); err != nil {
			p.warn("invoice ledger posting: failed to post deposit_liability recognition leg (best-effort)",
				sharedDomain.Field{Key: "allocation_id", Value: alloc.ID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
	}

	// Remainder (everything not rent and not deposit) → agency fee revenue.
	var rentAmt int64
	if rentPortion, ok := invoice.CommissionablePortion(alloc.Amount, applied); ok {
		rentAmt = rentPortion.Amount
	}
	remainder := alloc.Amount.Amount - rentAmt - depositAmt
	if remainder > 0 {
		feeAmount := sharedDomain.NewMoneyFromMinorUnits(remainder, alloc.Amount.Currency)
		if err := p.ledger.PostAgencyCashIn(ctx, PostAgencyCashInRequest{
			Amount:      feeAmount,
			Kind:        domain.AgencyAccountKindCommissionRevenue,
			Category:    "fee_revenue",
			Description: fmt.Sprintf("Fee/penalty revenue — invoice #%s", invoice.InvoiceNumber),
			OccurredAt:  alloc.AppliedAt,
			SourceType:  sourceTypeFeeRecognition,
			SourceID:    &sourceID,
			PropertyID:  invoice.PropertyID,
		}, tenantID, postedBy); err != nil {
			p.warn("invoice ledger posting: failed to post agency fee revenue leg (best-effort)",
				sharedDomain.Field{Key: "allocation_id", Value: alloc.ID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
	}
}

// The renter accounts-receivable charge/payment legs now use the dedicated
// CategoryRenterCharge / CategoryRenterPayment movement categories (#1168) so
// the projector persists a single renter audit entry per leg. The former
// chargeCategoryForInvoiceType mapping returned invalid ledger categories
// ("rent"/"maintenance"/…) that fell through to manual_adjustment and were
// dropped — see InvoiceService.autoPostChargeForInvoice for the sibling path.

// sourceTypeOwnerDepositCollection keys the owner credit for a deposit the owner
// holds — distinct from the rent leg so each is independently idempotent.
const sourceTypeOwnerDepositCollection = "owner_deposit_collection"

// depositHeldByOwner reports whether the invoice's lease deposit is held by the
// owner. Unknown (no lease, no reader, read error) is agency-held, as before.
func (p *InvoiceLedgerPoster) depositHeldByOwner(ctx context.Context, invoice *domain.Invoice, tenantID sharedDomain.ID) bool {
	if p.depositCustody == nil || invoice.LeaseID == nil {
		return false
	}
	custody, err := p.depositCustody.LeaseDepositCustody(ctx, *invoice.LeaseID, tenantID)
	if err != nil {
		p.warn("invoice ledger posting: could not read deposit custody; treating the deposit as held by the agency",
			sharedDomain.Field{Key: "lease_id", Value: invoice.LeaseID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		return false
	}
	return custody == "held_by_owner"
}

// postOwnerHeldDeposit credits a collected deposit to the owner, with no
// commission (a deposit is not rent), so it is paid out on the next statement.
// Advances are not recovered from it: the deposit may have to be refunded.
func (p *InvoiceLedgerPoster) postOwnerHeldDeposit(
	ctx context.Context,
	tenantID, postedBy sharedDomain.ID,
	invoice *domain.Invoice,
	alloc domain.PaymentAllocation,
	deposit sharedDomain.Money,
) {
	if p.ownerAccounts == nil {
		return
	}
	exists, err := p.ledgerRepo.ExistsBySource(ctx, sourceTypeOwnerDepositCollection, alloc.ID, tenantID)
	if err != nil || exists {
		return
	}
	renterAccount, ok := p.resolveRenterAccount(ctx, invoice, tenantID)
	if !ok {
		p.warn("invoice ledger posting: could not resolve renter account for an owner-held deposit, skipping",
			sharedDomain.Field{Key: "allocation_id", Value: alloc.ID.String()})
		return
	}
	ownerAccount, err := p.ownerAccounts.GetByOwnerID(ctx, renterAccount.OwnerID, tenantID)
	if err != nil {
		p.warn("invoice ledger posting: could not resolve owner account for an owner-held deposit, skipping",
			sharedDomain.Field{Key: "owner_id", Value: renterAccount.OwnerID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		return
	}
	sourceID := alloc.ID
	if _, err := p.ledger.PostRentCollectionSplit(ctx, PostRentCollectionSplitRequest{
		OwnerAccountID:   ownerAccount.GetID(),
		OwnerAmount:      deposit,
		CommissionAmount: sharedDomain.NewMoneyFromMinorUnits(0, deposit.Currency),
		Description:      fmt.Sprintf("Security deposit passed on to the owner — invoice #%s", invoice.InvoiceNumber),
		OwnerSourceType:  sourceTypeOwnerDepositCollection,
		AgencySourceType: sourceTypeOwnerDepositCollection,
		SourceID:         &sourceID,
		OccurredAt:       alloc.AppliedAt,
		PropertyID:       invoice.PropertyID,
	}, tenantID, postedBy); err != nil {
		p.warn("invoice ledger posting: failed to credit an owner-held deposit",
			sharedDomain.Field{Key: "allocation_id", Value: alloc.ID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
	}
}
