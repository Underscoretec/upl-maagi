package modules

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	propertyDomain "maagi/internal/modules/property/domain"
	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	tenantDomain "maagi/internal/modules/tenant/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type fakeUnits struct{ rent int64 }

func (f fakeUnits) FindByID(_ context.Context, id sharedDomain.ID) (*propertyDomain.Unit, error) {
	u := &propertyDomain.Unit{}
	if f.rent > 0 {
		m := sharedDomain.NewMoneyFromMinorUnits(f.rent, "XOF")
		u.MarketRent = &m
	}
	return u, nil
}

type fakeCommission struct{ overridden bool }

func (f fakeCommission) LeaseCommissionOverride(context.Context, sharedDomain.ID, sharedDomain.ID) (string, bool, error) {
	return "8.00%", f.overridden, nil
}

func approvalCatalog() fakeFeeCatalog {
	return fakeFeeCatalog{fees: []tenantDomain.CatalogFee{
		{Code: "agency_fee", DefaultKind: "percent_of_base", Base: "monthly_rent", DefaultAmount: "10000", Currency: "XOF"},
		{Code: "stamp_duty", DefaultKind: "fixed_per_unit", DefaultAmount: "500", DefaultQuantity: 15, Currency: "XOF"},
		{Code: "key_money", DefaultKind: "operator_input", DefaultAmount: "0", Currency: "XOF"},
		{Code: "recurring_fees", DefaultKind: "fixed_per_prepaid_month", DefaultAmount: "0", Currency: "XOF"},
	}}
}

type evalCase struct {
	settings   *rentalDomain.LeaseSettings
	oneTime    []rentalDomain.RentalFee
	unitRent   int64
	commission bool
	mode       string
}

func evaluate(t *testing.T, c evalCase) (rentalServices.ProformaApprovalEvaluation, []approvalDiffLine) {
	t.Helper()
	tenantID, renterID, propertyID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	lease := newTestLease(t, tenantID, renterID, propertyID, rentalDomain.BillingModeInvoice, c.settings) // rent 150 000
	unitID := sharedDomain.NewID()
	lease.UnitID = &unitID
	lease.RentalConditions.Fees.OneTimeFees = c.oneTime
	engine := adapterForLease(t, lease, renterID, tenantID)
	engine.feeCatalog = approvalCatalog()
	leases := &rentalServices.MockLeaseRepository{}
	leases.On("GetByIDWithTenant", mock.Anything, lease.ID, tenantID).Return(lease, nil)
	ev := &proformaApprovalEvaluator{previewer: engine, leases: leases, units: fakeUnits{rent: c.unitRent}, commission: fakeCommission{overridden: c.commission}}
	if c.mode != "" {
		ev.configSnap = fakeConfigSnap{snap: tenantDomain.ConfigLayerSnapshot{Overrides: map[string]any{approvalModeKey: c.mode}}}
	}
	out, err := ev.EvaluateApproval(context.Background(), tenantID, lease.ID)
	require.NoError(t, err)
	var diff []approvalDiffLine
	if len(out.Diff) > 0 {
		require.NoError(t, json.Unmarshal(out.Diff, &diff))
	}
	return out, diff
}

func codes(d []approvalDiffLine) []string {
	out := []string{}
	for _, l := range d {
		out = append(out, l.Code)
	}
	return out
}

func TestApproval_DefaultTerms_NotRequired(t *testing.T) {
	out, diff := evaluate(t, evalCase{})
	assert.False(t, out.Required, "diff: %v", codes(diff))
	assert.Equal(t, "any_change", out.Mode)
}

func TestApproval_NoAgencyDefaultInputs_NotRequired(t *testing.T) {
	out, diff := evaluate(t, evalCase{settings: &rentalDomain.LeaseSettings{FirstPayment: &rentalDomain.FirstPaymentInputs{
		FeeQuantities: map[string]float64{"stamp_duty": 22},
		FeeAmounts:    map[string]int64{"key_money": 500_000, "recurring_fees": 10_000},
	}}})
	assert.False(t, out.Required, "stamp pages, key money and charges have no agency default: %v", codes(diff))
}

func TestApproval_DepositChanged_Required(t *testing.T) {
	out, diff := evaluate(t, evalCase{settings: &rentalDomain.LeaseSettings{PaymentProfile: &rentalDomain.PaymentProfile{
		FirstPayment: rentalDomain.FirstPaymentConfig{DepositMonths: 3},
	}}})
	require.True(t, out.Required)
	assert.Equal(t, []string{"security_deposit"}, codes(diff))
	assert.Equal(t, int64(300_000), *diff[0].Default)
	assert.Equal(t, int64(450_000), *diff[0].Proposed)
}

func TestApproval_CustomFee_Required(t *testing.T) {
	out, diff := evaluate(t, evalCase{oneTime: []rentalDomain.RentalFee{
		{Name: "Peinture", Amount: sharedDomain.NewMoneyFromMinorUnits(15_000, "XOF"), FeeType: rentalDomain.FeeTypeOneTime},
	}})
	require.True(t, out.Required)
	assert.Equal(t, []string{"custom_fee_1"}, codes(diff))
	assert.Nil(t, diff[0].Default)
	assert.Equal(t, "Peinture", diff[0].Label)
}

func TestApproval_RentBelowListing_Required(t *testing.T) {
	out, diff := evaluate(t, evalCase{unitRent: 160_000}) // lease rent 150 000
	require.True(t, out.Required)
	assert.Contains(t, codes(diff), "rent")
	assert.Contains(t, codes(diff), "agency_fee", "rent-dependent lines differ too")
}

func TestApproval_CommissionOverride_Required(t *testing.T) {
	out, diff := evaluate(t, evalCase{commission: true})
	require.True(t, out.Required)
	assert.Equal(t, []string{"agency_commission"}, codes(diff))
	assert.Equal(t, "8.00%", diff[0].Detail)
}

func TestApproval_ModeOff_NeverRequired(t *testing.T) {
	out, _ := evaluate(t, evalCase{commission: true, unitRent: 160_000, mode: "off"})
	assert.False(t, out.Required)
	assert.Equal(t, "off", out.Mode)
}
