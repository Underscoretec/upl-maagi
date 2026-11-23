package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
)

func TestComposeFeeLine_Fixed(t *testing.T) {
	rent := sharedDomain.NewMoneyFromMinorUnits(200_000, "XOF")
	line, err := ComposeFeeLine(FeeSpec{
		Code: "registration_fee", Kind: LineKindFee, CalcKind: CalcKindFixed,
		FixedAmount: 25_000, Description: "Frais d'enregistrement", DisplayOrder: 300,
	}, rent)
	require.NoError(t, err)
	assert.Equal(t, "registration_fee", line.Code)
	assert.Equal(t, LineKindFee, line.Kind)
	assert.Equal(t, CalcKindFixed, line.CalcKind)
	assert.Equal(t, int64(25_000), line.UnitPrice.Amount)
	assert.Equal(t, float64(1), line.Quantity) // defaults to 1
}

func TestComposeFeeLine_PercentOfMonthlyRent(t *testing.T) {
	rent := sharedDomain.NewMoneyFromMinorUnits(200_000, "XOF")
	line, err := ComposeFeeLine(FeeSpec{
		Code: "agency_fee", Kind: LineKindFee, CalcKind: CalcKindPercentOfMonthlyRent,
		RateBP: 5000, Description: "Frais d'agence", DisplayOrder: 300, CommissionEligible: true,
	}, rent)
	require.NoError(t, err)
	assert.Equal(t, int64(100_000), line.UnitPrice.Amount) // 50% of 200,000
	assert.Equal(t, CalcKindPercentOfMonthlyRent, line.CalcKind)
	assert.Equal(t, "monthly_rent", line.Base) // provenance base recorded
	assert.Equal(t, 5000, line.RateBP)
	assert.True(t, line.CommissionEligible)
}

func TestComposeFeeLine_RejectsUnknownCalcKind(t *testing.T) {
	rent := sharedDomain.NewMoneyFromMinorUnits(200_000, "XOF")
	_, err := ComposeFeeLine(FeeSpec{Code: "x", Kind: LineKindFee, CalcKind: "bogus"}, rent)
	assert.Error(t, err)
}

// End-to-end: composing fees through feecalc produces REAL amounts on the
// invoice (the 0-value stub is gone) — a first-payment composition of a fixed
// deposit + a percent-of-rent agency fee.
func TestComposeFeeLine_EndToEnd_RealAmounts(t *testing.T) {
	rent := sharedDomain.NewMoneyFromMinorUnits(200_000, "XOF")
	inv := NewInvoice(sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(),
		"Jean", "Première facture", time.Now().UTC().Add(720*time.Hour), "XOF", InvoiceTypeRental)
	inv.BillingRole = BillingRoleFirst

	deposit, err := ComposeFeeLine(FeeSpec{
		Code: "security_deposit", Kind: LineKindDeposit, CalcKind: CalcKindFixed,
		FixedAmount: 400_000, Description: "Caution", DisplayOrder: 500,
	}, rent)
	require.NoError(t, err)
	agency, err := ComposeFeeLine(FeeSpec{
		Code: "agency_fee", Kind: LineKindFee, CalcKind: CalcKindPercentOfMonthlyRent,
		RateBP: 5000, Description: "Frais d'agence", DisplayOrder: 300,
	}, rent)
	require.NoError(t, err)

	require.NoError(t, inv.AddComposedItem(deposit))
	require.NoError(t, inv.AddComposedItem(agency))

	// 400,000 (deposit) + 100,000 (50% agency) = 500,000 — real, not 0.
	assert.Equal(t, int64(500_000), inv.TotalAmount.Amount)
}
