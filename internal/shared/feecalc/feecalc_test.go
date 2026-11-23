package feecalc

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCalculate_Fixed(t *testing.T) {
	got, err := Calculate(Input{Kind: KindFixed, Currency: "XOF", FixedAmount: 50_000})
	require.NoError(t, err)
	assert.Equal(t, int64(50_000), got.Amount)
	assert.Equal(t, "XOF", got.Currency)
}

func TestCalculate_PercentOfMonthlyRent(t *testing.T) {
	// 200,000 × 50% (5000 bp) = 100,000
	got, err := Calculate(Input{Kind: KindPercentOfMonthlyRent, Currency: "XOF", RateBP: 5000, MonthlyRent: 200_000})
	require.NoError(t, err)
	assert.Equal(t, int64(100_000), got.Amount)
	assert.Equal(t, "XOF", got.Currency)
}

func TestCalculate_PercentTruncates(t *testing.T) {
	// 199,999 × 2.5% (250 bp) = 4,999.975 -> 4,999 (integer minor units)
	got, err := Calculate(Input{Kind: KindPercentOfMonthlyRent, Currency: "XOF", RateBP: 250, MonthlyRent: 199_999})
	require.NoError(t, err)
	assert.Equal(t, int64(4_999), got.Amount)
}

func TestCalculate_PercentZeroRentIsZero(t *testing.T) {
	got, err := Calculate(Input{Kind: KindPercentOfMonthlyRent, Currency: "XOF", RateBP: 5000, MonthlyRent: 0})
	require.NoError(t, err)
	assert.Equal(t, int64(0), got.Amount)
}

func TestCalculate_UnknownKind(t *testing.T) {
	_, err := Calculate(Input{Kind: "bogus", Currency: "XOF"})
	assert.Error(t, err)
}

func TestCalculate_RejectsNegativeRate(t *testing.T) {
	_, err := Calculate(Input{Kind: KindPercentOfMonthlyRent, Currency: "XOF", RateBP: -1, MonthlyRent: 100})
	assert.Error(t, err)
}

func TestCalculate_RejectsNegativeFixed(t *testing.T) {
	_, err := Calculate(Input{Kind: KindFixed, Currency: "XOF", FixedAmount: -1})
	assert.Error(t, err)
}

func TestCalculate_RequiresCurrency(t *testing.T) {
	_, err := Calculate(Input{Kind: KindFixed, FixedAmount: 1})
	assert.Error(t, err)
}

// ─── G5: percent_of_base ────────────────────────────────────────────────────

func TestCalculate_PercentOfBase_MonthlyRent(t *testing.T) {
	// base=monthly_rent: 200,000 × 100% (10000 bp) = 200,000 (agency_fee shape).
	got, err := Calculate(Input{Kind: KindPercentOfBase, Currency: "XOF", RateBP: 10_000, Base: BaseMonthlyRent, MonthlyRent: 200_000})
	require.NoError(t, err)
	assert.Equal(t, int64(200_000), got.Amount)
}

func TestCalculate_PercentOfBase_DefaultsToMonthlyRent(t *testing.T) {
	// Empty Base falls back to monthly_rent.
	got, err := Calculate(Input{Kind: KindPercentOfBase, Currency: "XOF", RateBP: 250, MonthlyRent: 200_000})
	require.NoError(t, err)
	assert.Equal(t, int64(5_000), got.Amount) // 2.5% of 200,000
}

func TestCalculate_PercentOfBase_MonthlyRentTimesLeaseMonths(t *testing.T) {
	// CIV registration ≥500k: 2.5% (250 bp) × 800,000 × 12 months = 240,000.
	got, err := Calculate(Input{
		Kind: KindPercentOfBase, Currency: "XOF", RateBP: 250,
		Base: BaseMonthlyRentTimesLeaseMonths, MonthlyRent: 800_000, LeaseMonths: 12,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(240_000), got.Amount)
}

func TestCalculate_PercentOfBase_CommercialRegistration36mo(t *testing.T) {
	// CIV commercial: 2.5% × 400,000 × 36 = 360,000.
	got, err := Calculate(Input{
		Kind: KindPercentOfBase, Currency: "XOF", RateBP: 250,
		Base: BaseMonthlyRentTimesLeaseMonths, MonthlyRent: 400_000, LeaseMonths: 36,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(360_000), got.Amount)
}

func TestCalculate_PercentOfBase_InvoiceTotal(t *testing.T) {
	got, err := Calculate(Input{Kind: KindPercentOfBase, Currency: "XOF", RateBP: 1800, Base: BaseInvoiceTotal, InvoiceTotal: 1_000_000})
	require.NoError(t, err)
	assert.Equal(t, int64(180_000), got.Amount) // 18% VAT-style
}

func TestCalculate_PercentOfBase_UnknownBase(t *testing.T) {
	_, err := Calculate(Input{Kind: KindPercentOfBase, Currency: "XOF", RateBP: 250, Base: "bogus", MonthlyRent: 100})
	assert.Error(t, err)
}

// ─── G5: fixed_per_unit ─────────────────────────────────────────────────────

func TestCalculate_FixedPerUnit_ReturnsUnitPrice(t *testing.T) {
	// Unit price only; the caller multiplies by the line Quantity (units).
	// CIV stamp duty: 500 per unit (× pages × copies applied at the line level).
	got, err := Calculate(Input{Kind: KindFixedPerUnit, Currency: "XOF", FixedAmount: 500})
	require.NoError(t, err)
	assert.Equal(t, int64(500), got.Amount)
}

func TestCalculate_FixedPerUnit_RejectsNegative(t *testing.T) {
	_, err := Calculate(Input{Kind: KindFixedPerUnit, Currency: "XOF", FixedAmount: -1})
	assert.Error(t, err)
}

// ─── G5: operator_input ─────────────────────────────────────────────────────

func TestCalculate_OperatorInput(t *testing.T) {
	// CIV key money / pas-de-porte: negotiated amount supplied by the operator.
	got, err := Calculate(Input{Kind: KindOperatorInput, Currency: "XOF", OperatorAmount: 1_000_000})
	require.NoError(t, err)
	assert.Equal(t, int64(1_000_000), got.Amount)
}

func TestCalculate_OperatorInput_RejectsNegative(t *testing.T) {
	_, err := Calculate(Input{Kind: KindOperatorInput, Currency: "XOF", OperatorAmount: -1})
	assert.Error(t, err)
}

func TestCalculate_AnnualRentBase(t *testing.T) {
	// 2.5% (250 bp) of annual rent = 250,000 × 12 × 2.5% = 75,000 (renewal fee).
	got, err := Calculate(Input{Kind: KindPercentOfBase, Currency: "XOF", RateBP: 250, MonthlyRent: 250_000, Base: BaseAnnualRent})
	require.NoError(t, err)
	assert.Equal(t, int64(75_000), got.Amount)
}

func TestCalculate_FixedPerPrepaidMonth_UnitPrice(t *testing.T) {
	// Like fixed_per_unit, returns the per-month unit price; the caller multiplies by prepaid months.
	got, err := Calculate(Input{Kind: KindFixedPerPrepaidMonth, Currency: "XOF", FixedAmount: 30_000})
	require.NoError(t, err)
	assert.Equal(t, int64(30_000), got.Amount)
}
