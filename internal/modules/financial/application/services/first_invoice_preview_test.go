package services_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	services "maagi/internal/modules/financial/application/services"
	fdomain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// Demonstrates the exported, no-persist first-invoice composer used by the preview: deposit + prepaid
// rent + fees (fixed + percent), composed for a sample CI monthly rent — same math as the live
// generator, with no I/O. Concrete numbers so the composition stops being abstract.
func TestBuildFirstInvoicePreview_ComposesDepositPrepaidAndFees(t *testing.T) {
	rent := sharedDomain.NewMoneyFromMinorUnits(150_000, "XOF") // 150 000 F CFA (XOF is exp-0)

	in := services.GenerateFirstInvoiceInput{
		TenantID:      sharedDomain.NewID(),
		Currency:      "XOF",
		Country:       "CI",
		LeaseType:     "residential",
		MonthlyRent:   rent,
		DepositMonths: 2, // Caution
		PrepaidMonths: 2, // Loyer d'avance
		DueDate:       time.Now(),
		Fees: []fdomain.FeeSpec{
			{Code: "agency_fee", Kind: fdomain.LineKindFee, CalcKind: fdomain.CalcKindFixed,
				Description: "Frais d'agence", FixedAmount: 50_000, Quantity: 1, DisplayOrder: 600},
			{Code: "application_fee", Kind: fdomain.LineKindFee, CalcKind: fdomain.CalcKindPercentOfMonthlyRent,
				Description: "Frais de dossier", RateBP: 1000 /* 10% */, Quantity: 1, DisplayOrder: 610},
		},
	}

	inv, err := services.BuildFirstInvoicePreview(in)
	require.NoError(t, err)
	require.NotNil(t, inv)

	// 4 lines: prepaid (2×150k=300k) + deposit (2×150k=300k) + agency_fee (50k) + application_fee (10% = 15k)
	assert.Len(t, inv.Items, 4)
	assert.Equal(t, int64(665_000), inv.TotalAmount.Amount, "300k prepaid + 300k deposit + 50k + 15k")
	assert.Equal(t, "XOF", inv.TotalAmount.Currency)
	assert.Equal(t, fdomain.BillingRoleFirst, inv.BillingRole)

	byCode := map[string]int64{}
	for _, it := range inv.Items {
		byCode[it.Code] += it.TotalPrice.Amount
	}
	assert.Equal(t, int64(300_000), byCode["prepaid_rent"])
	assert.Equal(t, int64(300_000), byCode["security_deposit"])
	assert.Equal(t, int64(50_000), byCode["agency_fee"])
	assert.Equal(t, int64(15_000), byCode["application_fee"])
}

// A zero-fee, deposit-only profile composes just the deposit (no prepaid, no fees).
func TestBuildFirstInvoicePreview_DepositOnly(t *testing.T) {
	in := services.GenerateFirstInvoiceInput{
		TenantID:      sharedDomain.NewID(),
		Currency:      "XOF",
		MonthlyRent:   sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"),
		DepositMonths: 1,
		PrepaidMonths: 0,
		DueDate:       time.Now(),
	}
	inv, err := services.BuildFirstInvoicePreview(in)
	require.NoError(t, err)
	assert.Len(t, inv.Items, 1)
	assert.Equal(t, int64(100_000), inv.TotalAmount.Amount)
}
