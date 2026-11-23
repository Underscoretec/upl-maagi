package domain

import (
	"testing"

	sharedDomain "maagi/internal/shared/domain"
)

// CIV worked-scenario fee composition (07-go-forward-generation.md §1.3).
// Asserts the catalog fee lines compose to the agency's expected amounts via
// the grown feecalc kinds. Deposit + prepaid + the grand total are exercised at
// the generator/integration level; these tests pin the fee math.

func xof(n int64) sharedDomain.Money { return sharedDomain.NewMoneyFromMinorUnits(n, "XOF") }

// lineTotal is the effective line total (unit price × quantity), matching
// AddComposedItem's totalPrice computation.
func lineTotal(t *testing.T, spec FeeSpec, monthlyRent sharedDomain.Money) int64 {
	t.Helper()
	line, err := ComposeFeeLine(spec, monthlyRent)
	if err != nil {
		t.Fatalf("ComposeFeeLine(%s): %v", spec.Code, err)
	}
	return int64(float64(line.UnitPrice.Amount) * line.Quantity)
}

func feeSubtotal(t *testing.T, specs []FeeSpec, monthlyRent sharedDomain.Money) int64 {
	t.Helper()
	var sum int64
	for _, s := range specs {
		sum += lineTotal(t, s, monthlyRent)
	}
	return sum
}

// Scenario 1 — Residential <500k (rent 200k), Enregistrement track, advance.
// Fees: agency 200k + application 10k + registration(fixed) 25k + stamp 7.5k.
func TestCIV_Scenario1_ResidentialEnregistrementFees(t *testing.T) {
	rent := xof(200_000)
	specs := []FeeSpec{
		{Code: "agency_fee", Kind: LineKindFee, CalcKind: CalcKindPercentOfBase, Base: BaseMonthlyRent, RateBP: 10_000},
		{Code: "application_fee", Kind: LineKindFee, CalcKind: CalcKindFixed, FixedAmount: 10_000},
		{Code: "registration_fee", Kind: LineKindFee, CalcKind: CalcKindFixed, FixedAmount: 25_000},
		{Code: "stamp_duty", Kind: LineKindFee, CalcKind: CalcKindFixedPerUnit, FixedAmount: 500, Quantity: 15}, // 5 pages × 3 copies
	}
	assertEq(t, "agency_fee", lineTotal(t, specs[0], rent), 200_000)
	assertEq(t, "registration_fee", lineTotal(t, specs[2], rent), 25_000)
	assertEq(t, "stamp_duty", lineTotal(t, specs[3], rent), 7_500)
	assertEq(t, "fee subtotal", feeSubtotal(t, specs, rent), 242_500) // total 1,042,500 − deposit 400k − prepaid 400k
}

// Scenario 3 — Residential ≥500k (rent 800k), quarterly, 12-month term, advance.
// registration = 2.5% × rent × 12 = 240k.
func TestCIV_Scenario3_RegistrationProportional12mo(t *testing.T) {
	rent := xof(800_000)
	reg := FeeSpec{Code: "registration_fee", Kind: LineKindFee, CalcKind: CalcKindPercentOfBase,
		Base: BaseMonthlyRentTimesLeaseMonths, LeaseMonths: 12, RateBP: 250}
	assertEq(t, "registration 2.5%×800k×12", lineTotal(t, reg, rent), 240_000)

	specs := []FeeSpec{
		{Code: "agency_fee", Kind: LineKindFee, CalcKind: CalcKindPercentOfBase, Base: BaseMonthlyRent, RateBP: 10_000},
		{Code: "application_fee", Kind: LineKindFee, CalcKind: CalcKindFixed, FixedAmount: 10_000},
		reg,
		{Code: "stamp_duty", Kind: LineKindFee, CalcKind: CalcKindFixedPerUnit, FixedAmount: 500, Quantity: 15},
	}
	// total 5,057,500 − prepaid(3×800k=2.4M) − deposit(2×800k=1.6M) = 1,057,500
	assertEq(t, "fee subtotal", feeSubtotal(t, specs, rent), 1_057_500)
}

// Scenario 4 — Commercial (rent 400k), 36-month term, key money 1,000,000, advance.
func TestCIV_Scenario4_CommercialWithKeyMoney(t *testing.T) {
	rent := xof(400_000)
	specs := []FeeSpec{
		{Code: "agency_fee", Kind: LineKindFee, CalcKind: CalcKindPercentOfBase, Base: BaseMonthlyRent, RateBP: 10_000},
		{Code: "application_fee", Kind: LineKindFee, CalcKind: CalcKindFixed, FixedAmount: 10_000},
		{Code: "registration_fee", Kind: LineKindFee, CalcKind: CalcKindPercentOfBase, Base: BaseMonthlyRentTimesLeaseMonths, LeaseMonths: 36, RateBP: 250},
		{Code: "stamp_duty", Kind: LineKindFee, CalcKind: CalcKindFixedPerUnit, FixedAmount: 500, Quantity: 15},
		{Code: "key_money", Kind: LineKindFee, CalcKind: CalcKindOperatorInput, OperatorAmount: 1_000_000},
	}
	assertEq(t, "registration 2.5%×400k×36", lineTotal(t, specs[2], rent), 360_000)
	assertEq(t, "key_money operator_input", lineTotal(t, specs[4], rent), 1_000_000)
	// total 3,377,500 − prepaid(2×400k=800k) − deposit(2×400k=800k) = 1,777,500
	assertEq(t, "fee subtotal", feeSubtotal(t, specs, rent), 1_777_500)
}

func assertEq(t *testing.T, what string, got, want int64) {
	t.Helper()
	if got != want {
		t.Errorf("%s: got %d, want %d", what, got, want)
	}
}
