package services

import (
	"context"

	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ScheduleBootstrapper synthesises missing scheduled rent_payments rows for
// in-bounds period indexes. Used by RecurringPaymentMatcher when an incoming
// receipt targets a period that the schedule generator hasn't materialised
// yet (common for historical CSV imports — operator imports 24 months of
// payments against a lease that only generated period 1 at activation).
//
// The interface lives in application/services so it can be implemented by
// any code path that knows how to extend a lease's schedule. The first
// implementation will be a thin wrapper around the existing schedule
// generator from the cadence work (PR #525); future implementations could
// add caching, batched bootstrap, or virtual-row materialisation strategies.
//
// Contract:
//   - Idempotent: bootstrapping the same period_index twice creates one row.
//     The unique partial index on (lease_id, period_index) WHERE
//     payment_kind='recurring' (migration 20260605162701) is the safety net
//     for race conditions where two CSV rows trigger bootstrap concurrently.
//   - In-bounds only: returns nil, nil when periodIndex falls outside the
//     lease term (before start or after end + tolerance). The matcher then
//     classifies the receipt as MatchUnscheduled.
//   - Returns the newly-bootstrapped row (or the existing row if it was
//     already there) so the caller can immediately attach an Application.
type ScheduleBootstrapper interface {
	// EnsurePeriodGenerated returns the rent_payments row for the given
	// lease + recurring period_index, creating it if missing. Returns nil
	// when the period is out of bounds (caller treats as unscheduled).
	EnsurePeriodGenerated(
		ctx context.Context,
		lease *rentalDomain.Lease,
		periodIndex int,
	) (*rentalDomain.RentPayment, error)
}

// ─── No-op bootstrapper for tests + Phase 2 wiring ──────────────────────────

// noopBootstrapper returns nil, nil for every period — useful when the
// matcher is tested in isolation without a real schedule generator wired up,
// and as a safe default when the bootstrap path is intentionally disabled
// (e.g. the interactive Record Payment flow where the operator only ever
// targets pre-existing scheduled rows).
//
// Not exported — use NewNoopBootstrapper if a test needs it.
type noopBootstrapper struct{}

// EnsurePeriodGenerated for noopBootstrapper always returns (nil, nil) —
// the matcher will classify the receipt as MatchUnscheduled.
func (noopBootstrapper) EnsurePeriodGenerated(
	_ context.Context, _ *rentalDomain.Lease, _ int,
) (*rentalDomain.RentPayment, error) {
	return nil, nil
}

// NewNoopBootstrapper returns a bootstrapper that never bootstraps. Useful
// for tests + for paths where bootstrap should not happen (interactive
// modal). The matcher handles the nil-row return safely.
func NewNoopBootstrapper() ScheduleBootstrapper {
	return noopBootstrapper{}
}

// ─── Helpers for repositories that need to assert bounds ────────────────────

// IsPeriodInBounds returns true when periodIndex is within the lease's
// active term — i.e. the period's start date is between lease.StartDate
// and (lease.EndDate or "no end set"). Useful for bootstrap implementations
// to decide whether to materialise the row or refuse.
//
// Tolerance: a period that ENDS after lease.EndDate is still considered
// in-bounds — operators bill the last partial period.
func IsPeriodInBounds(
	lease *rentalDomain.Lease,
	freq rentalDomain.PaymentFrequency,
	periodIndex int,
) bool {
	if lease == nil || periodIndex < 1 {
		return false
	}
	start, _ := rentalDomain.PeriodRange(lease.StartDate, freq, periodIndex)
	// Period start must be ≤ EndDate (period starting AFTER lease end is OOB).
	if !lease.EndDate.IsZero() && start.After(lease.EndDate) {
		return false
	}
	return true
}

// SilenceUnused ensures the sharedDomain import isn't flagged when this file
// is consumed by parts of the codebase that haven't yet referenced these
// helpers. Remove once a real bootstrapper implementation is wired in
// (Phase 2.1.2 completion).
var _ = sharedDomain.NewID

// ─── Real bootstrapper backed by EffectiveSchedule ─────────────────────────

// scheduleGeneratorBootstrapper materialises a missing rent_payments row by
// computing the due date for the requested period_index via the same
// EffectiveSchedule helpers the lease-creation schedule generator uses. The
// new row is persisted through the existing RentPaymentRepository so the
// trigger + RLS policies fire normally.
//
// Idempotency: a unique partial index on (lease_id, period_index) WHERE
// payment_kind='recurring' prevents duplicate creation. If two callers race,
// the second sees a unique-violation; it retries the FindRecurringByIndex
// path and returns the row the first caller just created.
type scheduleGeneratorBootstrapper struct {
	rentPayments rentalDomain.RentPaymentRepository
	resolver     PaymentProfileResolver
	// effResolver resolves the full L0→L1→L2→L3 ladder (C3.5-safe). Preferred when set; nil → the legacy
	// L0+L3 short-circuit (behaviour-identical while lease.Settings is populated).
	effResolver *LeaseEffectiveProfileResolver
}

// NewScheduleGeneratorBootstrapper wires a production bootstrapper. The
// resolver is used to pull the lease's effective PaymentProfile (cadence +
// basis + due_day + overflow) to compute the period's due date.
func NewScheduleGeneratorBootstrapper(
	rentPayments rentalDomain.RentPaymentRepository,
	resolver PaymentProfileResolver,
) ScheduleBootstrapper {
	return &scheduleGeneratorBootstrapper{
		rentPayments: rentPayments,
		resolver:     resolver,
	}
}

// WireBootstrapperEffResolver wires the C3.5-safe full-ladder resolver onto a ScheduleBootstrapper when it
// is the concrete scheduleGeneratorBootstrapper (no-op for the noop/mocks). Returns b for chaining — lets
// bootstrap inject onto the interface-typed value NewScheduleGeneratorBootstrapper returns.
func WireBootstrapperEffResolver(b ScheduleBootstrapper, r *LeaseEffectiveProfileResolver) ScheduleBootstrapper {
	if sgb, ok := b.(*scheduleGeneratorBootstrapper); ok {
		sgb.effResolver = r
	}
	return b
}

// EnsurePeriodGenerated materialises the row for (lease, periodIndex) if it
// doesn't already exist. Returns nil, nil when the index is out of bounds
// (matcher classifies as MatchUnscheduled). Race-safe via the unique index.
func (b *scheduleGeneratorBootstrapper) EnsurePeriodGenerated(
	ctx context.Context,
	lease *rentalDomain.Lease,
	periodIndex int,
) (*rentalDomain.RentPayment, error) {
	if lease == nil || periodIndex < 1 {
		return nil, nil
	}

	// Resolve the lease's effective profile. Full L0→L1→L2→L3 ladder when the C3.5-safe resolver is wired
	// (so a default-matching lease still resolves L1/L2 once the column is gone); else the legacy short-
	// circuit (identical while lease.Settings carries the tenant-merged value).
	var profile rentalDomain.PaymentProfile
	if b.effResolver != nil {
		profile = b.effResolver.ResolveForLease(ctx, lease)
	} else {
		platformDefault := rentalDomain.DefaultPaymentProfile()
		var leaseOverride *rentalDomain.PaymentProfile
		if lease.Settings != nil {
			leaseOverride = lease.Settings.PaymentProfile
		}
		profile = b.resolver.Resolve(platformDefault, nil, nil, leaseOverride)
	}

	// In-bounds check: the period's start date must be inside the lease term.
	if !IsPeriodInBounds(lease, profile.Frequency, periodIndex) {
		return nil, nil
	}

	// Look up first, in case someone bootstrapped concurrently. Use a status
	// filter of nil → any status, so we catch a row that just got created.
	existing, err := b.rentPayments.FindRecurringByIndex(
		ctx, lease.ID, periodIndex, lease.MonthlyRent.Currency, nil, lease.TenantID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return existing, nil
	}

	// Compute the due date for period periodIndex via the canonical anchor.
	// First-period anchor = lease.StartDate (offset by prepaid_rent_months).
	es := rentalDomain.EffectiveSchedule{Profile: profile}
	prepaidMonths := profile.FirstPayment.EffectivePrepaidRentMonths(profile.Frequency)
	anchorYear, anchorMonth := es.FirstCanonicalMonth(lease.StartDate, prepaidMonths)
	// Advance (periodIndex-1) periods to reach the target anchor.
	for i := 1; i < periodIndex; i++ {
		anchorYear, anchorMonth = es.AdvanceCanonicalMonth(anchorYear, anchorMonth)
	}
	dueDate := es.DueDateForPeriod(anchorYear, anchorMonth)

	// Build the row. Amount due = (monthly_rent + recurring fees + legacy
	// surcharges) × months_per_period. Mirrors LeaseService.generatePaymentSchedule
	// at lease_service.go ~line 1337 — both code paths MUST agree, otherwise
	// bootstrapped rows under-bill (e.g. KCRA case: 690K monthly rent including
	// a 15K recurring fee, but bootstrap was creating 675K-only rows).
	monthlyCharges := lease.CalculateTotalMonthlyCharges()
	periodAmount := sharedDomain.Money{
		Amount:   monthlyCharges.Amount * int64(profile.Frequency.MonthsPerPeriod()),
		Currency: monthlyCharges.Currency,
	}
	rp, err := rentalDomain.NewRentPayment(
		lease.ID, periodAmount, dueDate, lease.TenantID, sharedDomain.NewID())
	if err != nil {
		return nil, err
	}
	rp.PaymentKind = rentalDomain.PaymentKindRecurring
	idx := periodIndex
	rp.PeriodIndex = &idx

	// Persist. If a concurrent bootstrap created the same row, the unique
	// partial index errors; refetch and return that one.
	if err := b.rentPayments.Create(ctx, rp); err != nil {
		// Race fallback: another caller may have just created the row.
		if again, lookupErr := b.rentPayments.FindRecurringByIndex(
			ctx, lease.ID, periodIndex, lease.MonthlyRent.Currency, nil, lease.TenantID); lookupErr == nil && again != nil {
			return again, nil
		}
		return nil, err
	}
	return rp, nil
}

// Use context to satisfy linters where the noop variant doesn't reference it.
var _ context.Context
