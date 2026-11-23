package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
)

func TestBillingRole_IsValid(t *testing.T) {
	valid := []BillingRole{
		BillingRoleFirst, BillingRoleRecurring, BillingRoleRenewal,
		BillingRolePenalty, BillingRoleAdjustment, BillingRoleAdHoc,
	}
	for _, r := range valid {
		assert.True(t, r.IsValid(), "%s should be valid", r)
	}
	assert.False(t, BillingRole("").IsValid())
	assert.False(t, BillingRole("bogus").IsValid())
}

// AddComposedItem is the composition-engine output carrier: it appends a line
// that records not just the amount but WHY (code, kind, and calc provenance),
// so first/recurring/business/residential/country all produce consistent,
// auditable line items.
func TestAddComposedItem_CarriesProvenance(t *testing.T) {
	inv := NewInvoice(sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(),
		"Jean Dupont", "Loyer", time.Now().UTC().Add(720*time.Hour), "XOF", InvoiceTypeRental)

	err := inv.AddComposedItem(ComposedLine{
		Code:               "agency_fee",
		Kind:               LineKindFee,
		CalcKind:           CalcKindPercentOfMonthlyRent,
		Base:               "monthly_rent",
		RateBP:             5000, // 50%
		Description:        "Frais d'agence",
		Quantity:           1,
		UnitPrice:          sharedDomain.NewMoneyFromMinorUnits(10_000, "XOF"),
		TaxRate:            0,
		DisplayOrder:       300,
		CommissionEligible: true,
	})
	require.NoError(t, err)
	require.Len(t, inv.Items, 1)

	it := inv.Items[0]
	assert.Equal(t, "agency_fee", it.Code)
	assert.Equal(t, LineKindFee, it.Kind)
	assert.Equal(t, CalcKindPercentOfMonthlyRent, it.CalcKind)
	assert.Equal(t, "monthly_rent", it.Base)
	assert.Equal(t, 5000, it.RateBP)
	assert.Equal(t, 300, it.DisplayOrder)
	assert.True(t, it.CommissionEligible)
	assert.Equal(t, int64(10_000), it.UnitPrice.Amount)
	// Amounts recalculated from the composed line.
	assert.Equal(t, int64(10_000), inv.TotalAmount.Amount)
}

func TestAddComposedItem_MultipleLinesSumToTotal(t *testing.T) {
	inv := NewInvoice(sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(),
		"Jean", "Première facture", time.Now().UTC().Add(720*time.Hour), "XOF", InvoiceTypeRental)

	// A first-invoice composition: deposit + prepaid rent + a fee.
	require.NoError(t, inv.AddComposedItem(ComposedLine{
		Code: "security_deposit", Kind: LineKindDeposit, CalcKind: CalcKindFixed,
		Description: "Caution", Quantity: 1, UnitPrice: sharedDomain.NewMoneyFromMinorUnits(400_000, "XOF"), DisplayOrder: 500,
	}))
	require.NoError(t, inv.AddComposedItem(ComposedLine{
		Code: "prepaid_rent", Kind: LineKindPrepaidRent, CalcKind: CalcKindFixed,
		Description: "Loyer d'avance", Quantity: 2, UnitPrice: sharedDomain.NewMoneyFromMinorUnits(200_000, "XOF"), DisplayOrder: 100,
	}))
	require.NoError(t, inv.AddComposedItem(ComposedLine{
		Code: "agency_fee", Kind: LineKindFee, CalcKind: CalcKindFixed,
		Description: "Frais d'agence", Quantity: 1, UnitPrice: sharedDomain.NewMoneyFromMinorUnits(50_000, "XOF"), DisplayOrder: 300,
	}))

	require.Len(t, inv.Items, 3)
	// 400,000 + (2 × 200,000) + 50,000 = 850,000
	assert.Equal(t, int64(850_000), inv.TotalAmount.Amount)
}

func TestAddComposedItem_RejectsNonDraft(t *testing.T) {
	inv := NewInvoice(sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(),
		"Jean", "Loyer", time.Now().UTC().Add(720*time.Hour), "XOF", InvoiceTypeRental)
	by := sharedDomain.NewID()
	require.NoError(t, inv.AddComposedItem(ComposedLine{
		Code: "rent", Kind: LineKindRent, CalcKind: CalcKindFixed,
		Description: "Loyer", Quantity: 1, UnitPrice: sharedDomain.NewMoneyFromMinorUnits(200_000, "XOF"),
	}))
	require.NoError(t, inv.Send(time.Now().UTC(), "", by))

	err := inv.AddComposedItem(ComposedLine{
		Code: "late", Kind: LineKindPenalty, CalcKind: CalcKindFixed,
		Description: "Pénalité", Quantity: 1, UnitPrice: sharedDomain.NewMoneyFromMinorUnits(1_000, "XOF"),
	})
	assert.Error(t, err, "cannot compose items onto a non-draft invoice")
}
