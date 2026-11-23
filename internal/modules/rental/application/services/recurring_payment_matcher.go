package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// MatchKind discriminates the matcher's decision. Every Match call returns
// exactly one of these; callers (import processor + interactive handler)
// pattern-match on Kind to decide what to write and what to report.
type MatchKind int

const (
	// MatchCleanBind — bound to the same-period unpaid/partial row that
	// DerivePeriodIndex predicted. The common happy path.
	MatchCleanBind MatchKind = iota

	// MatchDriftBind — the derived period's row didn't exist (or was paid);
	// the matcher fell back to the oldest unpaid same-currency row instead.
	// Surfaced in the import summary so the operator can verify.
	MatchDriftBind

	// MatchBootstrap — the derived period's row didn't exist and the
	// bootstrapper synthesised it. Common during historical CSV imports.
	MatchBootstrap

	// MatchOverpay — receipt amount exceeded the remaining balance on the
	// bound row. OverflowRow + OverflowAmt populated with the split target.
	// When OverflowRow is zero, the policy fell back to hold-as-credit.
	MatchOverpay

	// MatchDuplicate — the receipt_id is already applied to one or more
	// rows. The matcher returns the first BoundRowID/BoundPeriod so the
	// caller can show the operator where it landed before.
	MatchDuplicate

	// MatchOutOfBounds — payment date falls outside the lease term
	// (before start or after end + tolerance). Caller rejects + flags.
	MatchOutOfBounds

	// MatchUnscheduled — no matching scheduled row exists, bootstrap
	// declined (out-of-bounds period_index), and no drift fallback is
	// available. Caller writes an unscheduled row + flags for operator review.
	MatchUnscheduled
)

// String returns the lowercase kebab-case name of the MatchKind. Used by the
// import-summary counter generator and by log lines for debuggability.
func (k MatchKind) String() string {
	switch k {
	case MatchCleanBind:
		return "clean_bind"
	case MatchDriftBind:
		return "drift_bind"
	case MatchBootstrap:
		return "bootstrap"
	case MatchOverpay:
		return "overpay"
	case MatchDuplicate:
		return "duplicate"
	case MatchOutOfBounds:
		return "out_of_bounds"
	case MatchUnscheduled:
		return "unscheduled"
	}
	return "unknown"
}

// MatchResult is the pure data shape the matcher returns. The matcher does
// NOT mutate state — the caller writes the application(s) inside its own
// transaction so the receipt + applications stay atomic.
type MatchResult struct {
	Kind         MatchKind
	BoundRowID   sharedDomain.ID    // the period row to apply to (or the duplicate-receipt's row)
	BoundPeriod  int                // 1-based period_index of BoundRowID
	OverflowRow  sharedDomain.ID    // populated only for MatchOverpay with split target
	OverflowAmt  sharedDomain.Money // populated only for MatchOverpay
	ReviewReason string             // surfaced in import summary; empty on clean paths
}

// PaymentProfileResolver is the minimal port the matcher needs from the
// LeaseSettingsResolver — kept narrow so tests can stub it without dragging
// in the full resolver wiring.
type PaymentProfileResolver interface {
	Resolve(
		platformDefault rentalDomain.PaymentProfile,
		countryOverride *rentalDomain.PaymentProfile,
		tenantOverride *rentalDomain.PaymentProfile,
		leaseOverride *rentalDomain.PaymentProfile,
	) rentalDomain.PaymentProfile
}

// RecurringPaymentMatcher decides where an incoming receipt should be applied
// against a lease's recurring rent_payments rows. Pure decision logic — it
// reads (lease, schedule, applications) and returns a MatchResult; the
// caller writes the applications under its own DB transaction.
//
// See proposal §9.2 + §E.3 for the full algorithm.
type RecurringPaymentMatcher struct {
	rentPayments    rentalDomain.RentPaymentRepository
	leases          rentalDomain.LeaseRepository
	resolver        PaymentProfileResolver
	bootstrapper    ScheduleBootstrapper
	platformDefault rentalDomain.PaymentProfile
	// effResolver resolves the full L0→L1→L2→L3 ladder (C3.5-safe). Preferred over the raw resolver so a
	// default-matching lease (nil Settings post-column-drop) still resolves L1/L2. Optional; nil → the
	// legacy L0+L3 short-circuit (behaviour-identical while lease.Settings is populated).
	effResolver *LeaseEffectiveProfileResolver
	// endDateTolerance is added to lease.EndDate before declaring a payment
	// out-of-bounds — accounts for the arrears edge case where the final
	// period's rent arrives ~1 month after lease termination.
	endDateTolerance time.Duration
}

// NewRecurringPaymentMatcher constructs a matcher wired with its
// dependencies. Pass NewNoopBootstrapper() for the interactive flow path
// where bootstrap should not happen.
func NewRecurringPaymentMatcher(
	rentPayments rentalDomain.RentPaymentRepository,
	leases rentalDomain.LeaseRepository,
	resolver PaymentProfileResolver,
	bootstrapper ScheduleBootstrapper,
) *RecurringPaymentMatcher {
	return &RecurringPaymentMatcher{
		rentPayments:     rentPayments,
		leases:           leases,
		resolver:         resolver,
		bootstrapper:     bootstrapper,
		platformDefault:  rentalDomain.DefaultPaymentProfile(),
		endDateTolerance: 30 * 24 * time.Hour, // ~1 month for arrears tail
	}
}

// Match decides where an incoming receipt should be applied. The 7-step
// algorithm mirrors proposal §9.2 (the 10-step per-row algorithm collapsed
// to its decision-only operations — the caller handles I/O step 9 + 10).
//
// Inputs:
//   - leaseID, paidAt, amount: from the source CSV row or interactive modal
//   - receiptID: the deterministic content-hash from DeriveReceiptID
//   - policy: which overpayment behaviour to use when amount > remaining
//
// The matcher never writes; the caller commits the chosen application(s).
func (m *RecurringPaymentMatcher) Match(
	ctx context.Context,
	tenantID sharedDomain.ID,
	leaseID sharedDomain.ID,
	receiptID string,
	paidAt time.Time,
	amount sharedDomain.Money,
	policy rentalDomain.OverpaymentPolicy,
) (MatchResult, error) {

	// ─── 1. Idempotency: have we seen this receipt_id before? ───
	if receiptID == "" {
		return MatchResult{}, errors.New("Match: receiptID is required")
	}
	existing, err := m.rentPayments.FindApplicationByReceiptID(ctx, leaseID, receiptID, tenantID)
	if err != nil {
		return MatchResult{}, fmt.Errorf("Match: idempotency lookup: %w", err)
	}
	if len(existing) > 0 {
		return MatchResult{
			Kind:        MatchDuplicate,
			BoundRowID:  existing[0].RentPaymentID,
			BoundPeriod: existing[0].PeriodIndex,
		}, nil
	}

	// ─── 2. Resolve the lease + bounds-check ───
	lease, err := m.leases.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil {
		return MatchResult{}, fmt.Errorf("Match: load lease: %w", err)
	}
	if lease == nil {
		return MatchResult{Kind: MatchOutOfBounds, ReviewReason: "lease not found"}, nil
	}
	if paidAt.Before(lease.StartDate) {
		return MatchResult{Kind: MatchOutOfBounds, ReviewReason: "payment date before lease start"}, nil
	}
	if !lease.EndDate.IsZero() && paidAt.After(lease.EndDate.Add(m.endDateTolerance)) {
		return MatchResult{Kind: MatchOutOfBounds, ReviewReason: "payment date after lease end + tolerance"}, nil
	}

	// ─── 3. Currency sanity ───
	leaseCurrency := lease.MonthlyRent.Currency
	if leaseCurrency != "" && amount.Currency != leaseCurrency {
		return MatchResult{
			Kind:         MatchUnscheduled,
			ReviewReason: fmt.Sprintf("currency mismatch (lease=%s, receipt=%s)", leaseCurrency, amount.Currency),
		}, nil
	}

	// ─── 4. Derive period_index ───
	profile := m.effectiveProfile(ctx, lease)
	idx := rentalDomain.DerivePeriodIndex(paidAt, lease.StartDate, profile.Frequency, profile.Basis)

	// ─── 5. Find or bootstrap the target row ───
	bindable := []rentalDomain.PaymentStatus{
		rentalDomain.PaymentStatusPending,
		rentalDomain.PaymentStatusPartial,
		rentalDomain.PaymentStatusOverdue,
	}
	row, err := m.rentPayments.FindRecurringByIndex(ctx, leaseID, idx, amount.Currency, bindable, tenantID)
	if err != nil {
		return MatchResult{}, fmt.Errorf("Match: FindRecurringByIndex: %w", err)
	}

	driftFallback := false

	if row == nil {
		// 5a) Maybe the row exists but is already paid → duplicate-period conflict.
		paid, err := m.rentPayments.FindRecurringByIndex(ctx, leaseID, idx, amount.Currency,
			[]rentalDomain.PaymentStatus{rentalDomain.PaymentStatusPaid}, tenantID)
		if err != nil {
			return MatchResult{}, fmt.Errorf("Match: paid-period lookup: %w", err)
		}
		if paid != nil {
			// Try drift fallback: bind to the oldest unpaid period of any kind.
			oldest, err := m.rentPayments.FindOldestUnpaidRecurring(ctx, leaseID, amount.Currency, tenantID)
			if err != nil {
				return MatchResult{}, fmt.Errorf("Match: oldest-unpaid lookup: %w", err)
			}
			if oldest != nil {
				row = oldest
				driftFallback = true
			} else {
				return MatchResult{
					Kind:         MatchUnscheduled,
					ReviewReason: "same-period row already fully paid; no other unpaid periods to drift to",
				}, nil
			}
		} else {
			// 5b) Row doesn't exist yet → bootstrap if in-bounds.
			bootstrapped, err := m.bootstrapper.EnsurePeriodGenerated(ctx, lease, idx)
			if err != nil {
				return MatchResult{}, fmt.Errorf("Match: bootstrap: %w", err)
			}
			if bootstrapped == nil {
				// Out-of-bounds OR bootstrap declined.
				// Try drift fallback before giving up.
				oldest, _ := m.rentPayments.FindOldestUnpaidRecurring(ctx, leaseID, amount.Currency, tenantID)
				if oldest != nil {
					row = oldest
					driftFallback = true
				} else {
					return MatchResult{
						Kind:         MatchUnscheduled,
						ReviewReason: "no scheduled row at derived period and bootstrap declined",
					}, nil
				}
			} else {
				row = bootstrapped
				// Bootstrap path is its own MatchKind; only collapse to clean
				// if no overflow split is needed.
				return m.bindOrSplit(ctx, lease, row, amount, policy, MatchBootstrap)
			}
		}
	}

	// ─── 6 + 7. Compute split + return ───
	baseKind := MatchCleanBind
	if driftFallback {
		baseKind = MatchDriftBind
	}
	return m.bindOrSplit(ctx, lease, row, amount, policy, baseKind)
}

// bindOrSplit decides whether the receipt amount fits in the target row's
// remaining balance (return baseKind) or overflows (return MatchOverpay with
// the next-period bootstrap + remainder).
func (m *RecurringPaymentMatcher) bindOrSplit(
	ctx context.Context,
	lease *rentalDomain.Lease,
	row *rentalDomain.RentPayment,
	amount sharedDomain.Money,
	policy rentalDomain.OverpaymentPolicy,
	baseKind MatchKind,
) (MatchResult, error) {
	remaining := row.GetRemainingBalance()
	if amount.Amount <= remaining.Amount {
		idx := 0
		if row.PeriodIndex != nil {
			idx = *row.PeriodIndex
		}
		return MatchResult{Kind: baseKind, BoundRowID: row.ID, BoundPeriod: idx}, nil
	}

	excess := sharedDomain.Money{
		Amount:   amount.Amount - remaining.Amount,
		Currency: amount.Currency,
	}
	rowIdx := 0
	if row.PeriodIndex != nil {
		rowIdx = *row.PeriodIndex
	}

	switch policy {
	case rentalDomain.PolicyApplyToNext:
		nextRow, err := m.bootstrapper.EnsurePeriodGenerated(ctx, lease, rowIdx+1)
		if err != nil {
			return MatchResult{}, fmt.Errorf("bindOrSplit: bootstrap next period: %w", err)
		}
		if nextRow == nil {
			// No next period exists (lease ending) → fall back to credit.
			return MatchResult{
				Kind:         MatchOverpay,
				BoundRowID:   row.ID,
				BoundPeriod:  rowIdx,
				OverflowAmt:  excess,
				ReviewReason: "no next period; falling back to hold-as-credit",
			}, nil
		}
		return MatchResult{
			Kind:        MatchOverpay,
			BoundRowID:  row.ID,
			BoundPeriod: rowIdx,
			OverflowRow: nextRow.ID,
			OverflowAmt: excess,
		}, nil

	case rentalDomain.PolicyHoldAsCredit:
		return MatchResult{
			Kind:        MatchOverpay,
			BoundRowID:  row.ID,
			BoundPeriod: rowIdx,
			OverflowAmt: excess,
		}, nil

	default:
		return MatchResult{}, fmt.Errorf("bindOrSplit: unknown overpayment policy %q", policy)
	}
}

// effectiveProfile resolves the lease's payment profile through the resolver.
// Pulls the per-lease override from lease.Settings if present; tenant override
// is left nil here — the production wiring will inject it before calling
// Match (Phase 4 import processors do this once per lease, cached for the
// batch).
func (m *RecurringPaymentMatcher) effectiveProfile(ctx context.Context, lease *rentalDomain.Lease) rentalDomain.PaymentProfile {
	if m.effResolver != nil {
		return m.effResolver.ResolveForLease(ctx, lease)
	}
	var leaseOverride *rentalDomain.PaymentProfile
	if lease.Settings != nil {
		leaseOverride = lease.Settings.PaymentProfile
	}
	return m.resolver.Resolve(m.platformDefault, nil, nil, leaseOverride)
}

// WithEffectiveProfileResolver wires the C3.5-safe full-ladder resolver. Nil-safe; returns the receiver.
func (m *RecurringPaymentMatcher) WithEffectiveProfileResolver(r *LeaseEffectiveProfileResolver) *RecurringPaymentMatcher {
	m.effResolver = r
	return m
}
