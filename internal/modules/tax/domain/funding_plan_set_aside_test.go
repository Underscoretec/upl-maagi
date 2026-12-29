package domain

import (
	"testing"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

func day(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 12, 0, 0, 0, time.UTC) }

func setAsideVersion(method PlanAmountMethod, mut func(*FundingPlanVersion)) *FundingPlanVersion {
	v := &FundingPlanVersion{ID: sharedDomain.NewID(), PlanID: sharedDomain.NewID(), VersionNumber: 2, Status: PlanStatusActive}
	v.PlanTerms = PlanTerms{
		Frequency: PlanFrequencyMonthly, AmountMethod: method, CoversAllProperties: true,
		EffectiveFrom: day(2027, 1, 1), ShortfallRule: PlanShortfallRequestFunds,
	}
	switch method {
	case PlanMethodFixed:
		v.FixedAmount = i64(50_000)
	case PlanMethodPercentOfRent:
		v.PercentBps = iptr(1000) // 10%
	}
	if mut != nil {
		mut(v)
	}
	return v
}

func TestSetAside_Fixed(t *testing.T) {
	v := setAsideVersion(PlanMethodFixed, nil)
	out := SetAside(SetAsideInput{Version: v, Day: day(2027, 3, 10), RentCollected: 400_000, OwnerShare: 360_000})
	if out.Amount != 50_000 || out.Shortfall != 0 || out.TargetIncrement != 50_000 {
		t.Fatalf("got %+v", out)
	}
	// A second allocation of the same month sets nothing more aside.
	out = SetAside(SetAsideInput{Version: v, Day: day(2027, 3, 20), RentCollected: 400_000, OwnerShare: 360_000,
		Totals: PeriodTotals{PlanPeriodSetAside: 50_000, VersionPeriodSetAside: 50_000, VersionPeriodTarget: 50_000, VersionHasPeriod: true}})
	if out.Amount != 0 || out.Shortfall != 0 {
		t.Fatalf("second allocation must not double the month: %+v", out)
	}
}

func TestSetAside_PercentOfRent(t *testing.T) {
	v := setAsideVersion(PlanMethodPercentOfRent, nil)
	out := SetAside(SetAsideInput{Version: v, Day: day(2027, 3, 10), RentCollected: 400_000, OwnerShare: 360_000})
	if out.Amount != 40_000 {
		t.Fatalf("10%% of 400000 = 40000, got %+v", out)
	}
	// Every allocation of the month adds its own percentage.
	out = SetAside(SetAsideInput{Version: v, Day: day(2027, 3, 20), RentCollected: 200_000, OwnerShare: 180_000,
		Totals: PeriodTotals{PlanPeriodSetAside: 40_000, VersionPeriodSetAside: 40_000, VersionPeriodTarget: 40_000, VersionHasPeriod: true}})
	if out.Amount != 20_000 {
		t.Fatalf("got %+v", out)
	}
}

func TestSetAside_SpreadOverRemainingPeriods(t *testing.T) {
	v := setAsideVersion(PlanMethodSpreadAssessment, nil)
	basis := SpreadBasis{Known: true, Amount: 1_200_000, Source: SpreadBasisAssessment}
	// January: 12 periods left, nothing set aside yet.
	out := SetAside(SetAsideInput{Version: v, Day: day(2027, 1, 5), OwnerShare: 900_000, Basis: basis})
	if out.Amount != 100_000 {
		t.Fatalf("1.2M over 12 months = 100000, got %+v", out)
	}
	// July with 300000 set aside so far: 900000 over the 6 months left (July to December) = 150000.
	out = SetAside(SetAsideInput{Version: v, Day: day(2027, 7, 5), OwnerShare: 900_000, Basis: basis,
		Totals: PeriodTotals{PlanYearSetAside: 300_000}})
	if out.Amount != 150_000 {
		t.Fatalf("got %+v", out)
	}
	// The remainder rounds up so the year is covered.
	out = SetAside(SetAsideInput{Version: v, Day: day(2027, 12, 5), OwnerShare: 900_000, Basis: basis,
		Totals: PeriodTotals{PlanYearSetAside: 1_100_001}})
	if out.Amount != 99_999 {
		t.Fatalf("got %+v", out)
	}
	// A plan that ends in June spreads over the months it has.
	v.EffectiveTo = timePtr(day(2027, 6, 30))
	out = SetAside(SetAsideInput{Version: v, Day: day(2027, 1, 5), OwnerShare: 900_000, Basis: basis})
	if out.Amount != 200_000 {
		t.Fatalf("1.2M over 6 months = 200000, got %+v", out)
	}
}

func timePtr(t time.Time) *time.Time { return &t }

func TestSetAside_SpreadWithoutBasisIsInert(t *testing.T) {
	for _, m := range []PlanAmountMethod{PlanMethodSpreadAssessment, PlanMethodSpreadEstimate} {
		out := SetAside(SetAsideInput{Version: setAsideVersion(m, nil), Day: day(2027, 3, 10), OwnerShare: 900_000})
		if out.Amount != 0 || out.Reason != SetAsideReasonNoBasis {
			t.Fatalf("%s: got %+v", m, out)
		}
	}
}

func TestSetAside_Caps(t *testing.T) {
	v := setAsideVersion(PlanMethodFixed, func(v *FundingPlanVersion) {
		v.FixedAmount = i64(100_000)
		v.CapPerPeriod = i64(80_000)
		v.CapPerFiscalYear = i64(500_000)
		v.ReserveCeiling = i64(450_000)
	})
	// The per-period cap limits the month; that is not a shortfall.
	out := SetAside(SetAsideInput{Version: v, Day: day(2027, 3, 10), OwnerShare: 900_000})
	if out.Amount != 80_000 || out.Shortfall != 0 {
		t.Fatalf("per-period cap: %+v", out)
	}
	// The per-year cap leaves only what is under it.
	out = SetAside(SetAsideInput{Version: v, Day: day(2027, 6, 10), OwnerShare: 900_000, Totals: PeriodTotals{PlanYearSetAside: 460_000}})
	if out.Amount != 40_000 {
		t.Fatalf("per-year cap: %+v", out)
	}
	// The reserve ceiling limits what the reserve may hold.
	out = SetAside(SetAsideInput{Version: v, Day: day(2027, 6, 10), OwnerShare: 900_000, Reserved: 400_000})
	if out.Amount != 50_000 {
		t.Fatalf("ceiling: %+v", out)
	}
	out = SetAside(SetAsideInput{Version: v, Day: day(2027, 6, 10), OwnerShare: 900_000, Reserved: 450_000})
	if out.Amount != 0 || out.Reason != SetAsideReasonCeilingReached {
		t.Fatalf("ceiling reached: %+v", out)
	}
}

func TestSetAside_ShortfallWhenOwnerShareTooSmall(t *testing.T) {
	v := setAsideVersion(PlanMethodFixed, nil)
	out := SetAside(SetAsideInput{Version: v, Day: day(2027, 3, 10), OwnerShare: 30_000})
	if out.Amount != 30_000 || out.Shortfall != 20_000 || out.Reason != SetAsideReasonOwnerShareTooSmall {
		t.Fatalf("got %+v", out)
	}
	// The next allocation of the month tops the period up.
	out = SetAside(SetAsideInput{Version: v, Day: day(2027, 3, 20), OwnerShare: 100_000,
		Totals: PeriodTotals{PlanPeriodSetAside: 30_000, VersionPeriodSetAside: 30_000, VersionPeriodTarget: 50_000, VersionHasPeriod: true}})
	if out.Amount != 20_000 || out.Shortfall != 0 {
		t.Fatalf("got %+v", out)
	}
}

func TestSetAside_CarryForwardAddsTheGapToTheNextPeriod(t *testing.T) {
	v := setAsideVersion(PlanMethodFixed, func(v *FundingPlanVersion) { v.ShortfallRule = PlanShortfallCarryForward })
	prev := &PreviousPeriod{PeriodStart: time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC), Shortfall: 20_000}
	out := SetAside(SetAsideInput{Version: v, Day: day(2027, 4, 10), OwnerShare: 900_000, Previous: prev})
	if out.CarriedIn != 20_000 || out.Amount != 70_000 {
		t.Fatalf("carry forward: %+v", out)
	}
	// Within the per-period cap.
	v.CapPerPeriod = i64(60_000)
	out = SetAside(SetAsideInput{Version: v, Day: day(2027, 4, 10), OwnerShare: 900_000, Previous: prev})
	if out.Amount != 60_000 || out.Shortfall != 0 {
		t.Fatalf("carry forward within cap: %+v", out)
	}
	// The other rules record the gap but do not carry it.
	v.CapPerPeriod = nil
	for _, rule := range []PlanShortfallRule{PlanShortfallRequestFunds, PlanShortfallAdvance, PlanShortfallOwnerPays} {
		v.ShortfallRule = rule
		out = SetAside(SetAsideInput{Version: v, Day: day(2027, 4, 10), OwnerShare: 900_000, Previous: prev})
		if out.CarriedIn != 0 || out.Amount != 50_000 {
			t.Fatalf("%s must not carry: %+v", rule, out)
		}
	}
}

func TestSetAside_CarryForwardDoesNotCrossTheFiscalYear(t *testing.T) {
	v := setAsideVersion(PlanMethodFixed, func(v *FundingPlanVersion) {
		v.ShortfallRule = PlanShortfallCarryForward
		v.EffectiveFrom = day(2026, 1, 1)
	})
	prev := &PreviousPeriod{PeriodStart: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), Shortfall: 20_000}
	out := SetAside(SetAsideInput{Version: v, Day: day(2027, 1, 10), OwnerShare: 900_000, Previous: prev})
	if out.CarriedIn != 0 || out.Amount != 50_000 {
		t.Fatalf("got %+v", out)
	}
}

func TestSetAside_FixedRecordsMissedMonths(t *testing.T) {
	v := setAsideVersion(PlanMethodFixed, func(v *FundingPlanVersion) { v.ShortfallRule = PlanShortfallCarryForward })
	prev := &PreviousPeriod{PeriodStart: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC), Shortfall: 0}
	// No allocation in February and March: both months are gaps, the second carrying the first.
	out := SetAside(SetAsideInput{Version: v, Day: day(2027, 4, 10), OwnerShare: 900_000, Previous: prev})
	if len(out.Missed) != 2 {
		t.Fatalf("missed months: %+v", out.Missed)
	}
	if out.Missed[0].Shortfall != 50_000 || out.Missed[1].CarriedIn != 50_000 || out.Missed[1].Shortfall != 100_000 {
		t.Fatalf("missed gaps: %+v", out.Missed)
	}
	if out.CarriedIn != 100_000 || out.Amount != 150_000 {
		t.Fatalf("April catches up: %+v", out)
	}
	// Without carry-forward each missed month is only its own period amount.
	v.ShortfallRule = PlanShortfallRequestFunds
	out = SetAside(SetAsideInput{Version: v, Day: day(2027, 4, 10), OwnerShare: 900_000, Previous: prev})
	if len(out.Missed) != 2 || out.Missed[1].Shortfall != 50_000 || out.Amount != 50_000 {
		t.Fatalf("no carry: %+v", out)
	}
}

func TestSetAside_TakeoverMidMonthDoesNotDoubleFixed(t *testing.T) {
	v := setAsideVersion(PlanMethodFixed, nil)
	// An earlier version of the plan already set 50000 aside this month.
	out := SetAside(SetAsideInput{Version: v, Day: day(2027, 3, 10), OwnerShare: 900_000,
		Totals: PeriodTotals{PlanPeriodSetAside: 50_000}})
	if out.Amount != 0 {
		t.Fatalf("got %+v", out)
	}
}

func TestVersionCoversProperty(t *testing.T) {
	p1, p2 := sharedDomain.NewID(), sharedDomain.NewID()
	all := setAsideVersion(PlanMethodFixed, nil)
	if !all.CoversProperty(&p1, &p1) || all.CoversProperty(&p2, &p1) || all.CoversProperty(nil, &p1) {
		t.Fatal("covers_all covers the mandate's own property")
	}
	list := setAsideVersion(PlanMethodFixed, func(v *FundingPlanVersion) {
		v.CoversAllProperties = false
		v.PropertyIDs = []sharedDomain.ID{p2}
	})
	if !list.CoversProperty(&p2, &p1) || list.CoversProperty(&p1, &p1) {
		t.Fatal("a listed version covers the listed properties only")
	}
}
