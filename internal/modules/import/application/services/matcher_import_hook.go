package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
)

// MatcherImportHook bundles the Phase 4 per-row decision logic into a
// single service the import processors can call once per CSV row, without
// having to know about classifier vs validator vs matcher internals.
//
// The hook owns no batch-level orchestration — that stays in the processor
// (lease resolution, CSV iteration, transaction boundaries, summary
// aggregation). The hook's job is just: "for THIS row, what should happen
// and which row(s) does it affect?"
//
// Design proposal §9.1 (classifier) + §9.1.4 (composition validator) +
// §9.2 (matcher) + §9.7 (summary counter naming).
type MatcherImportHook struct {
	classifier   *PaymentKindClassifier
	validator    *FirstPaymentCompositionValidator
	rentPayments rentalDomain.RentPaymentRepository
	leases       rentalDomain.LeaseRepository
	resolver     rentalServices.PaymentProfileResolver
	bootstrapper rentalServices.ScheduleBootstrapper
	l0Provider   *customizations.PlatformConfigProvider // L0 payment-profile default; nil = Go constructor
	// effResolver resolves the full L0→L1→L2→L3 ladder (C3.5-safe). Preferred over the raw resolver so a
	// default-matching lease (nil Settings post-column-drop) still resolves L1/L2. Optional; nil → the
	// legacy L0+L3 short-circuit (behaviour-identical while lease.Settings is populated).
	effResolver *rentalServices.LeaseEffectiveProfileResolver
}

// SetL0Provider wires the DB-backed L0 provider (CFG.1c) so the import's payment-profile
// platform default reads from config.platform_configs. Optional / nil-safe — unset keeps
// the Go constructor, so import behaviour is unchanged.
func (h *MatcherImportHook) SetL0Provider(p *customizations.PlatformConfigProvider) {
	h.l0Provider = p
}

// SetEffectiveProfileResolver wires the C3.5-safe full-ladder resolver. Optional / nil-safe.
func (h *MatcherImportHook) SetEffectiveProfileResolver(r *rentalServices.LeaseEffectiveProfileResolver) {
	h.effResolver = r
}

// effectiveProfile resolves the lease's effective PaymentProfile: the full L0→L1→L2→L3 ladder when the
// C3.5-safe resolver is wired, else the legacy L0+L3 short-circuit (identical while lease.Settings carries
// the tenant-merged value).
func (h *MatcherImportHook) effectiveProfile(ctx context.Context, lease *rentalDomain.Lease) rentalDomain.PaymentProfile {
	if h.effResolver != nil {
		return h.effResolver.ResolveForLease(ctx, lease)
	}
	platformDefault, _ := customizations.ResolveL0(ctx, h.l0Provider, "billing.payment_schedule", rentalDomain.DefaultPaymentProfile())
	var leaseOverride *rentalDomain.PaymentProfile
	if lease.Settings != nil {
		leaseOverride = lease.Settings.PaymentProfile
	}
	return h.resolver.Resolve(platformDefault, nil, nil, leaseOverride)
}

// NewMatcherImportHook wires the hook with its three pure-logic
// collaborators + the rental repositories. The classifier carries
// per-batch state (which leases have been seen); reuse the same instance
// across all rows in one import job and call ResetBatchState between jobs.
//
// `bootstrapper` materialises missing recurring rows on demand (lease
// activation generated a 1-year forward schedule, but KCRA imports years
// of historical receipts that fall on period_indexes outside that range).
// Pass NewNoopBootstrapper() to disable bootstrap and treat missing rows
// as Bootstrap-required hand-offs.
func NewMatcherImportHook(
	classifier *PaymentKindClassifier,
	validator *FirstPaymentCompositionValidator,
	rentPayments rentalDomain.RentPaymentRepository,
	leases rentalDomain.LeaseRepository,
	resolver rentalServices.PaymentProfileResolver,
	bootstrapper rentalServices.ScheduleBootstrapper,
) *MatcherImportHook {
	if bootstrapper == nil {
		bootstrapper = rentalServices.NewNoopBootstrapper()
	}
	return &MatcherImportHook{
		classifier:   classifier,
		validator:    validator,
		rentPayments: rentPayments,
		leases:       leases,
		resolver:     resolver,
		bootstrapper: bootstrapper,
	}
}

// HookInput is what the processor passes per row. It deliberately mirrors
// the post-transform CSV column shape (lease_id, amounts, dates, plus the
// 4 new optional columns from Appendix F.6) so the processor can populate
// it with minimal mapping.
type HookInput struct {
	TenantID sharedDomain.ID
	LeaseID  sharedDomain.ID
	PaidAt   time.Time

	// Money fields (post-transform: ints in minor units).
	AmountPaid sharedDomain.Money
	AmountDue  sharedDomain.Money

	// Tiebreaker for the deterministic receipt_id hash. Prefer
	// transaction_reference (post-transform always populated for KCRA per
	// the calibration in Appendix F); falls back to ChequeNumber if blank.
	TransactionRef string
	ChequeNumber   string

	// The 4 new optional columns. Empty = absent.
	ExplicitPaymentKind string // "first_payment" | "recurring" | ""
	LineItemsRaw        string // JSON array, only meaningful for first_payment
	CoveragePeriods     int    // default 1 when zero
	BundleID            string // optional audit-trail grouping
}

// HookAction discriminates what the processor should DO with this row.
// The processor reads Action + the typed fields and writes to its own
// summary counters / output streams accordingly.
type HookAction int

const (
	// ActionRecurringApply — recurring row, ready to apply. TargetRow is
	// populated. The processor calls its existing record-payment path.
	ActionRecurringApply HookAction = iota

	// ActionRecurringBootstrap — recurring row, the target didn't exist
	// and the bootstrapper synthesised it. Otherwise identical to Apply.
	ActionRecurringBootstrap

	// ActionRecurringDrift — recurring row bound to a different period
	// than the derived index (oldest-unpaid fallback). Should be surfaced
	// in the summary for operator review.
	ActionRecurringDrift

	// ActionRecurringDuplicate — receipt already applied (idempotency
	// hit). No mutation; report as already_imported.
	ActionRecurringDuplicate

	// ActionRecurringRejected — out-of-bounds date, currency mismatch,
	// or no matching scheduled row could be found and bootstrap declined.
	// Processor records as the appropriate rejection counter.
	ActionRecurringRejected

	// ActionFirstPaymentClean — first-payment row, composition matched
	// expected. Processor applies as a first payment via the existing
	// first-payment service.
	ActionFirstPaymentClean

	// ActionFirstPaymentPartial — first-payment composition shortfall
	// (≥ 50% of expected). Apply as an installment.
	ActionFirstPaymentPartial

	// ActionFirstPaymentExcess — first-payment composition over-pay.
	// Processor records the row and surfaces excess for operator review.
	ActionFirstPaymentExcess

	// ActionFirstPaymentMisclassified — composition diff > ±50%. Do NOT
	// auto-apply. Surface for re-classification.
	ActionFirstPaymentMisclassified
)

// String returns the snake_case summary-counter name for this action.
// Used by the processor to bump the right counter in the import summary.
func (a HookAction) String() string {
	switch a {
	case ActionRecurringApply:
		return "clean_match"
	case ActionRecurringBootstrap:
		return "bootstrapped"
	case ActionRecurringDrift:
		return "drift"
	case ActionRecurringDuplicate:
		return "already_imported"
	case ActionRecurringRejected:
		return "rejected" // processor refines based on Reason
	case ActionFirstPaymentClean:
		return "first_payment_clean"
	case ActionFirstPaymentPartial:
		return "first_payment_partial"
	case ActionFirstPaymentExcess:
		return "first_payment_excess"
	case ActionFirstPaymentMisclassified:
		return "first_payment_likely_misclassified"
	}
	return "unknown"
}

// HookOutcome is the typed result the processor consumes. Action says
// "what to do"; the typed fields below carry the data the processor needs
// to execute that action.
type HookOutcome struct {
	Action HookAction

	// ReceiptID is the deterministic content-hash used as the idempotency
	// key. Always populated.
	ReceiptID string

	// Classifier inputs (echoed for the summary report).
	Kind   PaymentKind
	Reason ClassificationReason

	// TargetRow is the rent_payments row the receipt should be applied to.
	// Populated for all Recurring* actions and for FirstPaymentClean. nil
	// for misclassified / rejected.
	TargetRow *rentalDomain.RentPayment

	// PeriodIndex carried as a hint (the matcher's derived index, even
	// when drift binds to a different row). Useful for log lines.
	PeriodIndex int

	// CompositionResult is populated only for FirstPayment* outcomes.
	Composition *CompositionResult

	// RejectionReason explains why the action is Rejected/Misclassified
	// (e.g. "currency mismatch", "outside lease term"). Empty for happy
	// paths.
	RejectionReason string

	// DriftDetail explains how the matcher arrived at the bound row when
	// it differs from the derived period_index. Empty for non-drift paths.
	DriftDetail string

	// SourceMarkerMissing is true when the explicit payment_kind column
	// was absent (or blank) and the heuristic classifier ran. Caller
	// increments the source_marker_missing summary counter — gives the
	// agency visibility on how much of the import relied on inference.
	SourceMarkerMissing bool
}

// EvaluateRow is the single entry point the processor calls per CSV row.
// It runs (in order):
//  1. Classify (explicit column or heuristic)
//  2. Receipt-ID hash (Phase 2 DeriveReceiptID)
//  3. Idempotency lookup — if applied already, return Duplicate
//  4. Branch to first-payment or recurring path
//  5. Recurring: load lease, resolve profile, derive period_index, find
//     target row (or bootstrap), classify the outcome
//  6. First-payment: load lease + resolved fee config, run composition
//     validator, classify the outcome
//
// EvaluateRow does NOT mutate state — it returns a HookOutcome and the
// processor commits the resulting application inside its own transaction.
func (h *MatcherImportHook) EvaluateRow(ctx context.Context, in HookInput) (HookOutcome, error) {
	out := HookOutcome{
		SourceMarkerMissing: strings.TrimSpace(in.ExplicitPaymentKind) == "",
	}

	// 1) Classify.
	cls, err := h.classifier.Classify(ctx, ClassificationInput{
		LeaseID:             in.LeaseID,
		TenantID:            in.TenantID,
		PaidAt:              in.PaidAt,
		ExplicitPaymentKind: in.ExplicitPaymentKind,
	})
	if err != nil {
		return out, fmt.Errorf("classify: %w", err)
	}
	out.Kind = cls.Kind
	out.Reason = cls.Reason

	// 2) Receipt ID hash.
	out.ReceiptID = rentalServices.DeriveReceiptID(
		in.TenantID, in.LeaseID, in.PaidAt, in.AmountPaid,
		in.TransactionRef, in.ChequeNumber,
	)

	// 3) Idempotency check (applies to BOTH kinds).
	existing, err := h.rentPayments.FindApplicationByReceiptID(
		ctx, in.LeaseID, out.ReceiptID, in.TenantID)
	if err != nil {
		return out, fmt.Errorf("idempotency lookup: %w", err)
	}
	if len(existing) > 0 {
		out.Action = ActionRecurringDuplicate
		out.PeriodIndex = existing[0].PeriodIndex
		return out, nil
	}

	switch cls.Kind {
	case KindFirstPayment:
		return h.evaluateFirstPayment(ctx, in, out)
	case KindRecurring:
		return h.evaluateRecurring(ctx, in, out)
	}
	return out, fmt.Errorf("classifier returned unknown kind %q", cls.Kind)
}

// evaluateRecurring loads the lease, derives the period_index, looks for
// a target row (with bootstrap fallback delegated to the processor since
// it owns the schedule generator's batch context), and returns the right
// HookAction. Bootstrap itself is NOT invoked here — the processor decides
// whether to bootstrap based on its own batch state and the returned
// PeriodIndex.
func (h *MatcherImportHook) evaluateRecurring(
	ctx context.Context, in HookInput, out HookOutcome,
) (HookOutcome, error) {
	lease, err := h.leases.GetByIDWithTenant(ctx, in.LeaseID, in.TenantID)
	if err != nil || lease == nil {
		out.Action = ActionRecurringRejected
		out.RejectionReason = "lease not found"
		return out, nil
	}

	// Bounds check.
	//
	// Tolerances are deliberately generous for the KCRA import case:
	//   - 1-month leading tolerance (receipt arrived before the lease's
	//     official start_date — common when the deposit was paid at signing
	//     but the lease was backdated to month 1).
	//   - 12-month trailing tolerance (receipts continue to land for months
	//     after the listed end_date — KCRA's rolling auto-renewal pattern,
	//     where leases don't get formally extended in the source system).
	if in.PaidAt.Before(lease.StartDate.AddDate(0, -1, 0)) {
		out.Action = ActionRecurringRejected
		out.RejectionReason = "payment date more than 1 month before lease start"
		return out, nil
	}
	if !lease.EndDate.IsZero() && in.PaidAt.After(lease.EndDate.AddDate(1, 0, 0)) {
		out.Action = ActionRecurringRejected
		out.RejectionReason = "payment date more than 12 months after lease end"
		return out, nil
	}

	// Currency check.
	if lease.MonthlyRent.Currency != "" && in.AmountPaid.Currency != lease.MonthlyRent.Currency {
		out.Action = ActionRecurringRejected
		out.RejectionReason = fmt.Sprintf(
			"currency mismatch (lease=%s, receipt=%s)",
			lease.MonthlyRent.Currency, in.AmountPaid.Currency,
		)
		return out, nil
	}

	// Derive period_index from the lease's effective cadence (full L0→L1→L2→L3 ladder when wired).
	profile := h.effectiveProfile(ctx, lease)
	idx := rentalDomain.DerivePeriodIndex(in.PaidAt, lease.StartDate, profile.Frequency, profile.Basis)
	out.PeriodIndex = idx

	// Try same-period unpaid/partial row first.
	bindable := []rentalDomain.PaymentStatus{
		rentalDomain.PaymentStatusPending,
		rentalDomain.PaymentStatusPartial,
		rentalDomain.PaymentStatusOverdue,
	}
	row, err := h.rentPayments.FindRecurringByIndex(
		ctx, in.LeaseID, idx, in.AmountPaid.Currency, bindable, in.TenantID)
	if err != nil {
		return out, fmt.Errorf("FindRecurringByIndex: %w", err)
	}
	if row != nil {
		out.Action = ActionRecurringApply
		out.TargetRow = row
		return out, nil
	}

	// Same-period row already paid? → duplicate-period conflict.
	paid, _ := h.rentPayments.FindRecurringByIndex(
		ctx, in.LeaseID, idx, in.AmountPaid.Currency,
		[]rentalDomain.PaymentStatus{rentalDomain.PaymentStatusPaid},
		in.TenantID)
	if paid != nil {
		// Drift fallback: try oldest unpaid in any period.
		oldest, _ := h.rentPayments.FindOldestUnpaidRecurring(
			ctx, in.LeaseID, in.AmountPaid.Currency, in.TenantID)
		if oldest != nil {
			out.Action = ActionRecurringDrift
			out.TargetRow = oldest
			rowIdx := 0
			if oldest.PeriodIndex != nil {
				rowIdx = *oldest.PeriodIndex
			}
			out.DriftDetail = fmt.Sprintf(
				"derived period %d already paid; bound to oldest unpaid period %d", idx, rowIdx)
			return out, nil
		}
		out.Action = ActionRecurringRejected
		out.RejectionReason = "same-period row is already fully paid"
		return out, nil
	}

	// Row doesn't exist yet → bootstrap it inline via the schedule
	// bootstrapper (Phase 4a). KCRA's 9 years of receipt history means
	// most receipts target period_indexes that the recent schedule
	// generator never created. Bootstrap materialises the missing row
	// and the apply branch attaches the receipt's Application to it.
	//
	// When the bootstrapper is the noop variant (default for tests +
	// the interactive Record Payment flow), returns nil → we fall back
	// to the legacy ActionRecurringBootstrap signal so the processor
	// can choose its own behaviour.
	bootstrapped, bootstrapErr := h.bootstrapper.EnsurePeriodGenerated(ctx, lease, idx)
	if bootstrapErr != nil {
		return out, fmt.Errorf("bootstrap period %d: %w", idx, bootstrapErr)
	}
	if bootstrapped != nil {
		out.Action = ActionRecurringApply
		out.TargetRow = bootstrapped
		return out, nil
	}
	// Bootstrapper said "out of bounds" or wasn't wired — signal to the
	// processor that this row needs operator review.
	out.Action = ActionRecurringBootstrap
	return out, nil
}

// evaluateFirstPayment runs the composition validator against the lease's
// current first-payment config, looks up the existing first-payment row,
// and returns the right HookAction. TargetRow is populated for outcomes
// where the processor can directly apply (Clean / Partial) — the existing
// first-payment row is the target, since it was created at lease creation
// time and just needs the receipt's Application appended.
//
// For Excess / Misclassified outcomes, TargetRow stays nil — the processor
// surfaces these for operator review.
func (h *MatcherImportHook) evaluateFirstPayment(
	ctx context.Context, in HookInput, out HookOutcome,
) (HookOutcome, error) {
	lease, err := h.leases.GetByIDWithTenant(ctx, in.LeaseID, in.TenantID)
	if err != nil || lease == nil {
		out.Action = ActionRecurringRejected
		out.RejectionReason = "lease not found"
		return out, nil
	}

	profile := h.effectiveProfile(ctx, lease)

	// Build composition input. OneOffFees stays zero in the hook — the
	// processor that has the fee catalog can either pre-fill OneOffFees
	// into the input, or post-process the CompositionResult by adding fee
	// totals before deciding final outcome.
	compIn := CompositionInput{
		SecurityDeposit:   lease.SecurityDeposit,
		MonthlyRent:       lease.MonthlyRent,
		PrepaidRentMonths: profile.FirstPayment.EffectivePrepaidRentMonths(profile.Frequency),
		ReceiptAmount:     in.AmountPaid,
	}
	res, err := h.validator.Validate(compIn)
	if err != nil {
		return out, fmt.Errorf("composition validate: %w", err)
	}
	out.Composition = &res

	// Look up the existing first-payment row. The lease creation flow
	// (Phase 1 of the cadence work) creates it inline; legacy leases
	// without one return nil here and the processor surfaces as
	// "bootstrap required" — for first payments this would mean
	// retroactively synthesising the row, which is out of scope for
	// this hook and lands as an operator-review case.
	firstRow, _ := h.rentPayments.FindFirstPaymentByLease(ctx, in.LeaseID, in.TenantID)

	switch res.Outcome {
	case CompositionClean:
		out.Action = ActionFirstPaymentClean
		out.TargetRow = firstRow
	case CompositionPartial:
		out.Action = ActionFirstPaymentPartial
		out.TargetRow = firstRow
	case CompositionExcess:
		out.Action = ActionFirstPaymentExcess
		// TargetRow intentionally nil — operator decides excess handling.
	case CompositionLikelyMisclassified:
		out.Action = ActionFirstPaymentMisclassified
		// TargetRow intentionally nil — do not auto-apply.
	}
	return out, nil
}
