package documentgen

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/documents/application/services"
	aggPkg "maagi/internal/modules/owner/application/services/aggregator"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/i18n"
)

func taxSnapshot(section *aggPkg.PropertyTaxSection) *aggPkg.OwnerStatementSnapshot {
	return &aggPkg.OwnerStatementSnapshot{
		Currency: "XOF",
		Properties: []aggPkg.PropertySnapshot{{
			Name:           "Villa Test - Cocody",
			Tenants:        []aggPkg.TenantSnapshot{{Number: 1, Name: "Jane Tester", MonthlyRent: 400_000, AmountRecovered: 400_000, AgencyCommission: 40_000}},
			TotalRecovered: 400_000, TotalCommission: 40_000,
		}},
		// A set-aside is an expense line of its month; the tax payment is not.
		Expenses:    []aggPkg.ExpenseLine{{Category: "tax_reserve", Purpose: "reserve_held", Amount: 50_000, Description: "Set aside for property tax (plan v1)"}},
		Totals:      aggPkg.SnapshotTotals{TotalRecovered: 400_000, TotalCommission: 40_000, TotalExpenses: 50_000},
		PropertyTax: section,
	}
}

func assembleTax(t *testing.T, section *aggPkg.PropertyTaxSection, lang string) map[string]interface{} {
	t.Helper()
	i18n.Init()
	a := newTestStatementAssembler()
	a.SetAggregator(&fakeStatementAggregator{snap: taxSnapshot(section)})
	data, err := a.AssembleData(context.Background(), services.EntityRef{EntityType: "owner", EntityID: sharedDomain.NewID()},
		sharedDomain.NewID(), map[string]interface{}{"period": "2026-04", "language": lang})
	require.NoError(t, err)
	return data
}

func fullSection() *aggPkg.PropertyTaxSection {
	return &aggPkg.PropertyTaxSection{
		Currency:  "XOF",
		Authority: map[string]string{"en": "DGI", "fr": "DGI"},
		Reserve:   aggPkg.PropertyTaxReserve{Opening: 120_000, SetAside: 50_000, Paid: 90_000, Released: 0, Closing: 80_000},
		Payments: []aggPkg.PropertyTaxPayment{
			{Date: "10/04/2026", PaidBy: aggPkg.PropertyTaxPaidByAgency, FiscalYear: 2026, InstalmentNumber: 2, InstalmentCount: 4,
				PropertyLabel: "Villa Test - Cocody", Amount: 90_000, ReceiptStatus: aggPkg.PropertyTaxReceiptVerified, ReceiptNumber: "Q-778"},
			{Date: "15/04/2026", PaidBy: aggPkg.PropertyTaxPaidByOwner, FiscalYear: 2026, InstalmentNumber: 3, InstalmentCount: 4,
				PropertyLabel: "Villa Test - Cocody", Amount: 30_000, ReceiptStatus: aggPkg.PropertyTaxReceiptMissing},
		},
	}
}

// The balance to remit is the same with and without the Property tax section: the section only reports.
func TestAssembleData_PropertyTaxSectionDoesNotChangeTheBalanceToRemit(t *testing.T) {
	with := assembleTax(t, fullSection(), "en")
	without := assembleTax(t, nil, "en")

	assert.Equal(t, without["balanceToRemit"], with["balanceToRemit"])
	assert.Equal(t, without["totalExpenses"], with["totalExpenses"])
	assert.Equal(t, int64(400_000-40_000-50_000), with["balanceToRemit"])
	// The tax payments are not among the expenses.
	assert.Len(t, with["expenses"], 1)
}

// An owner with no reserve activity and no tax payment gets no section at all.
func TestAssembleData_PropertyTaxSectionOmittedWhenEmpty(t *testing.T) {
	data := assembleTax(t, &aggPkg.PropertyTaxSection{Currency: "XOF"}, "en")
	_, ok := data["propertyTax"]
	assert.False(t, ok)

	data = assembleTax(t, nil, "fr")
	_, ok = data["propertyTax"]
	assert.False(t, ok)
}

func TestAssembleData_PropertyTaxSectionEnglish(t *testing.T) {
	data := assembleTax(t, fullSection(), "en")
	section, ok := data["propertyTax"].(map[string]interface{})
	require.True(t, ok)

	reserve := section["reserve"].(map[string]interface{})
	assert.Equal(t, int64(120_000), reserve["opening"])
	assert.Equal(t, int64(80_000), reserve["closing"])
	// Opening + set aside - paid - released = closing.
	assert.Equal(t, reserve["closing"].(int64), reserve["opening"].(int64)+reserve["setAside"].(int64)-reserve["paid"].(int64)-reserve["released"].(int64))

	payments := section["payments"].([]map[string]interface{})
	require.Len(t, payments, 2)
	assert.Equal(t, "Property tax paid to the DGI: instalment 2/4 2026, Villa Test - Cocody", payments[0]["description"])
	assert.Equal(t, "Receipt Q-778 verified", payments[0]["receipt"])
	assert.Equal(t, false, payments[0]["paidByYou"])
	assert.Equal(t, "Property tax paid by you to the DGI: instalment 3/4 2026, Villa Test - Cocody", payments[1]["description"])
	assert.Equal(t, true, payments[1]["paidByYou"])
	assert.Equal(t, "Receipt missing", payments[1]["receipt"])

	labels := section["labels"].(map[string]interface{})
	assert.Equal(t, "Property tax", labels["title"])
	assert.Equal(t, "Paid to the DGI", labels["paid"])
}

func TestAssembleData_PropertyTaxSectionFrench(t *testing.T) {
	data := assembleTax(t, fullSection(), "fr")
	section := data["propertyTax"].(map[string]interface{})
	payments := section["payments"].([]map[string]interface{})
	require.Len(t, payments, 2)
	assert.Equal(t, "Impôt foncier versé à l'administration fiscale (DGI) : échéance 2/4 2026, Villa Test - Cocody", payments[0]["description"])
	assert.Equal(t, "Quittance Q-778 vérifiée", payments[0]["receipt"])
	assert.Equal(t, "Quittance manquante", payments[1]["receipt"])
	assert.Equal(t, "Impôt foncier", section["labels"].(map[string]interface{})["title"])
}

// A reserve with no payment shows the reserve block only; a payment with no reserve (an owner who paid alone) shows
// the payment only; a payment naming no instalment drops "instalment n/m".
func TestAssembleData_PropertyTaxSectionParts(t *testing.T) {
	reserveOnly := assembleTax(t, &aggPkg.PropertyTaxSection{Reserve: aggPkg.PropertyTaxReserve{Opening: 10_000, Closing: 10_000}}, "en")["propertyTax"].(map[string]interface{})
	assert.Equal(t, true, reserveOnly["hasReserve"])
	assert.Equal(t, false, reserveOnly["hasPayments"])

	paymentOnly := assembleTax(t, &aggPkg.PropertyTaxSection{Payments: []aggPkg.PropertyTaxPayment{
		{Date: "02/04/2026", PaidBy: aggPkg.PropertyTaxPaidByOwner, FiscalYear: 2025, PropertyLabel: "Bureaux Plateau", Amount: 75_000, ReceiptStatus: aggPkg.PropertyTaxReceiptReceived},
	}}, "en")["propertyTax"].(map[string]interface{})
	assert.Equal(t, false, paymentOnly["hasReserve"])
	payments := paymentOnly["payments"].([]map[string]interface{})
	assert.Equal(t, "Property tax paid by you to the tax authority: 2025, Bureaux Plateau", payments[0]["description"])
	assert.Equal(t, "Receipt received", payments[0]["receipt"])
}
