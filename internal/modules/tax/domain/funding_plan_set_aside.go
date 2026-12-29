package domain

import (
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// funding_plan_set_aside.go — property tax redesign P0.3 part B (section 4.3 and 4.4): how much an approved
// plan version sets aside out of one allocated rent payment, and the gap it leaves when the owner's share does
// not cover it. Pure functions: the service gathers the totals, the financial module posts the money.

// Reasons a decision is zero or reduced. Codes, never text.
const (
	SetAsideReasonNone               = ""
	SetAsideReasonNoBasis            = "no_basis"          // spread method without an assessment or estimate to spread
	SetAsideReasonFrequencyNotRun    = "frequency_not_run" // quarterly, per_installment, annual: not deducted from rent yet
	SetAsideReasonNotCovered         = "property_not_covered"
	SetAsideReasonCurrencyMismatch   = "currency_mismatch"
	SetAsideReasonCapReached         = "cap_reached"
	SetAsideReasonCeilingReached     = "ceiling_reached"
	SetAsideReasonOwnerShareTooSmall = "owner_share_too_small"
)

// Set-aside record kinds (tax.funding_plan_set_asides.kind).
const (
	SetAsideKindSetAside     = "set_aside"
	SetAsideKindMissedPeriod = "missed_period"
	SetAsideKindRelease      = "release"
	// SetAsideKindPayment is money paid from the plan's share of the reserve to the tax authority (P0.4): what a
	// plan holds is its set-asides less its releases less its payments.
	SetAsideKindPayment = "payment"
)

// Basis sources of a spread method.
const (
	SpreadBasisAssessment      = "assessment"
	SpreadBasisPriorAssessment = "prior_year_assessment"
)

// maxMissedPeriods bounds the months recorded when a fixed plan has had no allocation for a long time.
const maxMissedPeriods = 36

// SpreadBasis is the annual amount a spread method distributes over the remaining periods.
type SpreadBasis struct {
	Known  bool
	Amount int64
	Source string
}

// PeriodTotals is what the plan and the version have already set aside, read from the set-aside records.
type PeriodTotals struct {
	PlanPeriodSetAside    int64 // all versions of the plan, this month
	PlanYearSetAside      int64 // all versions of the plan, this fiscal year
	VersionPeriodSetAside int64 // this version, this month
	VersionPeriodTarget   int64 // this version, this month: target increments and carried-in amounts so far
	VersionHasPeriod      bool  // this version already has a record for this month
}

// PreviousPeriod is the latest earlier month of the plan with a record and the gap it left.
type PreviousPeriod struct {
	PeriodStart time.Time
	Shortfall   int64
}

// SetAsideInput is everything a decision rests on. Money is minor units of the plan currency.
type SetAsideInput struct {
	Version *FundingPlanVersion
	Day     time.Time
	// RentCollected is the rent portion of the allocation (for percent_of_rent); OwnerShare is what the owner
	// is credited after the agency commission, the most the allocation can fund.
	RentCollected int64
	OwnerShare    int64
	// Reserved is the owner's tax reserve now (for the ceiling).
	Reserved int64
	Totals   PeriodTotals
	Previous *PreviousPeriod
	Basis    SpreadBasis
}

// MissedPeriod is a month of a fixed plan in which no rent was allocated: the whole period amount is a gap.
type MissedPeriod struct {
	PeriodStart     time.Time
	TargetIncrement int64
	CarriedIn       int64
	Shortfall       int64
}

// SetAsideOutcome is the decision for one allocation.
type SetAsideOutcome struct {
	PeriodStart     time.Time // first day of the month, UTC
	FiscalYear      int
	TargetIncrement int64 // what this allocation adds to the month's target
	CarriedIn       int64 // gap carried in from earlier months (carry_forward only)
	Wanted          int64 // what the plan still wants this month after the caps, before the owner's share limits it
	Amount          int64 // what is set aside
	Shortfall       int64 // wanted that the owner's share could not fund
	Missed          []MissedPeriod
	Reason          string
}

// PeriodStartOf returns the first day of the day's month, UTC.
func PeriodStartOf(day time.Time) time.Time {
	d := dateOf(day)
	return time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, time.UTC)
}

// SetAside works out the amount a monthly plan version sets aside out of one allocation.
//
// The month has a target: the plan's period amount (fixed, or a spread of what is left of the year's
// assessment) at the first allocation, a percentage of the rent at every allocation, plus the gap carried in
// when the shortfall rule is carry_forward. The version wants the target less what it already set aside this
// month; the per-period cap, the per-year cap and the reserve ceiling limit that, and the owner's share limits
// the rest. What the share could not fund is the shortfall, recorded on the version.
func SetAside(in SetAsideInput) SetAsideOutcome {
	v := in.Version
	period := PeriodStartOf(in.Day)
	out := SetAsideOutcome{PeriodStart: period, FiscalYear: period.Year()}
	first := !in.Totals.VersionHasPeriod

	// A fixed plan records the months without any allocation as gaps before this one.
	var running int64
	if in.Previous != nil && sameFiscalYear(in.Previous.PeriodStart, period) {
		running = in.Previous.Shortfall
	}
	if first && v.AmountMethod == PlanMethodFixed && v.FixedAmount != nil {
		out.Missed, running = missedPeriods(v, in.Previous, period, running)
	}

	switch v.AmountMethod {
	case PlanMethodFixed:
		if first && v.FixedAmount != nil {
			// A version that takes over mid-month does not double the month: what the plan already set aside counts.
			out.TargetIncrement = maxInt64(0, *v.FixedAmount-(in.Totals.PlanPeriodSetAside-in.Totals.VersionPeriodSetAside))
		}
	case PlanMethodPercentOfRent:
		if v.PercentBps != nil && in.RentCollected > 0 {
			out.TargetIncrement = mulBpsRound(in.RentCollected, *v.PercentBps)
		}
	case PlanMethodSpreadEstimate, PlanMethodSpreadAssessment:
		if first {
			if !in.Basis.Known {
				out.Reason = SetAsideReasonNoBasis
				return out
			}
			remaining := maxInt64(0, in.Basis.Amount-in.Totals.PlanYearSetAside)
			out.TargetIncrement = ceilDiv(remaining, periodsLeft(v, period))
		}
	}
	if first && v.ShortfallRule == PlanShortfallCarryForward {
		out.CarriedIn = running
	}

	wanted := in.Totals.VersionPeriodTarget + out.TargetIncrement + out.CarriedIn - in.Totals.VersionPeriodSetAside
	wanted = maxInt64(0, wanted)
	need := wanted
	capped := false
	limit := func(room int64) {
		if room < need {
			need, capped = maxInt64(0, room), true
		}
	}
	if v.CapPerPeriod != nil {
		limit(*v.CapPerPeriod - in.Totals.PlanPeriodSetAside)
	}
	if v.CapPerFiscalYear != nil {
		limit(*v.CapPerFiscalYear - in.Totals.PlanYearSetAside)
	}
	ceilingHit := false
	if v.ReserveCeiling != nil && *v.ReserveCeiling-in.Reserved < need {
		need, ceilingHit = maxInt64(0, *v.ReserveCeiling-in.Reserved), true
	}
	out.Wanted = need
	out.Amount = minInt64(need, maxInt64(0, in.OwnerShare))
	out.Shortfall = need - out.Amount
	switch {
	case out.Shortfall > 0:
		out.Reason = SetAsideReasonOwnerShareTooSmall
	case out.Amount == 0 && ceilingHit:
		out.Reason = SetAsideReasonCeilingReached
	case out.Amount == 0 && capped:
		out.Reason = SetAsideReasonCapReached
	}
	return out
}

// missedPeriods lists the months of a fixed plan between the latest recorded month and this one, in the plan's
// fiscal year, as gaps. running is the shortfall the last recorded month left; it is returned updated.
func missedPeriods(v *FundingPlanVersion, prev *PreviousPeriod, current time.Time, running int64) ([]MissedPeriod, int64) {
	start := time.Date(current.Year(), time.January, 1, 0, 0, 0, 0, time.UTC)
	if from := PeriodStartOf(v.EffectiveFrom); from.After(start) {
		start = from
	}
	if prev != nil && sameFiscalYear(prev.PeriodStart, current) {
		if next := prev.PeriodStart.AddDate(0, 1, 0); next.After(start) {
			start = next
		}
	}
	if limit := current.AddDate(0, -maxMissedPeriods, 0); limit.After(start) {
		start = limit
	}
	var out []MissedPeriod
	for m := start; m.Before(current); m = m.AddDate(0, 1, 0) {
		inc := *v.FixedAmount
		carried := int64(0)
		if v.ShortfallRule == PlanShortfallCarryForward {
			carried = running
		}
		gap := inc + carried
		if v.CapPerPeriod != nil && gap > *v.CapPerPeriod {
			gap = *v.CapPerPeriod
		}
		out = append(out, MissedPeriod{PeriodStart: m, TargetIncrement: inc, CarriedIn: carried, Shortfall: gap})
		running = gap
	}
	return out, running
}

func sameFiscalYear(a, b time.Time) bool { return a.UTC().Year() == b.UTC().Year() }

// periodsLeft counts the months from the period to the end of the fiscal year, or the end of the version's
// period when it ends sooner. At least 1.
func periodsLeft(v *FundingPlanVersion, period time.Time) int {
	end := time.Date(period.Year(), time.December, 1, 0, 0, 0, 0, time.UTC)
	if v.EffectiveTo != nil {
		if to := PeriodStartOf(*v.EffectiveTo); to.Before(end) {
			end = to
		}
	}
	n := (end.Year()-period.Year())*12 + int(end.Month()) - int(period.Month()) + 1
	if n < 1 {
		return 1
	}
	return n
}

func ceilDiv(a int64, b int) int64 {
	if a <= 0 || b <= 0 {
		return 0
	}
	return (a + int64(b) - 1) / int64(b)
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func minInt64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

// CoversProperty reports whether the version covers a property: all properties under the mandate (its own
// property), or the listed ones.
func (v *FundingPlanVersion) CoversProperty(property *sharedDomain.ID, mandateProperty *sharedDomain.ID) bool {
	if property == nil || property.IsEmpty() {
		return false
	}
	if v.CoversAllProperties {
		return mandateProperty != nil && *mandateProperty == *property
	}
	for _, id := range v.PropertyIDs {
		if id == *property {
			return true
		}
	}
	return false
}

// ReserveReleaseKind says why a plan's reserve is released.
type ReserveReleaseKind string

const (
	ReleaseYearClose   ReserveReleaseKind = "year_close"
	ReleaseTermination ReserveReleaseKind = "termination"
)

// SetAsideRecord is one row of tax.funding_plan_set_asides: a decision of the deduction run, a missed month
// of a fixed plan, or a release of the plan's reserve.
type SetAsideRecord struct {
	ID                  sharedDomain.ID
	TenantID            sharedDomain.ID
	PlanID              sharedDomain.ID
	VersionID           sharedDomain.ID
	OwnerID             sharedDomain.ID
	Kind                string
	AllocationID        *sharedDomain.ID
	PropertyID          *sharedDomain.ID
	PeriodStart         time.Time
	FiscalYear          int
	TargetIncrement     int64
	CarriedIn           int64
	Wanted              int64
	Amount              int64
	Shortfall           int64
	ShortfallRule       PlanShortfallRule
	Currency            string
	LedgerTransactionID *sharedDomain.ID
	Reason              string
	CreatedAt           time.Time
}

// PlanPeriod is one month of one version: what it planned, set aside and left as a gap.
type PlanPeriod struct {
	VersionID   sharedDomain.ID
	PeriodStart time.Time
	Planned     int64
	SetAside    int64
	Shortfall   int64
}
