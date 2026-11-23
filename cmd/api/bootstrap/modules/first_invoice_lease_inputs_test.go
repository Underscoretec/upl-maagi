package modules

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	financialServices "maagi/internal/modules/financial/application/services"
	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
)

// fakeFeeCatalog is a fixed merged fee catalog.
type fakeFeeCatalog struct{ fees []tenantDomain.CatalogFee }

func (f fakeFeeCatalog) Resolve(context.Context, sharedDomain.ID) ([]tenantDomain.CatalogFee, error) {
	return f.fees, nil
}

func (f fakeFeeCatalog) ResolveWithProvenance(context.Context, sharedDomain.ID) ([]tenantDomain.CatalogFee, map[string]customizations.Layer, error) {
	return f.fees, map[string]customizations.Layer{}, nil
}

func leaseInputsCatalog() fakeFeeCatalog {
	return fakeFeeCatalog{fees: []tenantDomain.CatalogFee{
		{Code: "stamp_duty", DefaultKind: "fixed_per_unit", DefaultAmount: "500", DefaultQuantity: 15, Currency: "XOF", Translations: map[string]string{"fr": "Timbres"}},
		{Code: "key_money", DefaultKind: "operator_input", DefaultAmount: "0", Currency: "XOF", Translations: map[string]string{"fr": "Pas-de-porte"}},
	}}
}

func adapterForLease(t *testing.T, lease *rentalDomain.Lease, renterID, tenantID sharedDomain.ID) *leaseCompositionAdapter {
	t.Helper()
	leases := &rentalServices.MockLeaseRepository{}
	leases.On("GetByIDWithTenant", mock.Anything, lease.ID, tenantID).Return(lease, nil)
	renters := &rentalServices.MockRenterProfileRepository{}
	renters.On("GetByIDWithTenant", mock.Anything, renterID, tenantID).Return(newTestRenter(t, tenantID, true), nil)
	a := newAdapter(leases, renters, nil, nil)
	a.feeCatalog = leaseInputsCatalog()
	return a
}

func TestResolveFirstInvoice_DirectLeaseSkip_NoFirstInvoice(t *testing.T) {
	tenantID, renterID, propertyID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	lease := newTestLease(t, tenantID, renterID, propertyID, rentalDomain.BillingModeInvoice,
		&rentalDomain.LeaseSettings{FirstPayment: &rentalDomain.FirstPaymentInputs{Skip: true}})

	_, ok, err := adapterForLease(t, lease, renterID, tenantID).ResolveFirstInvoice(context.Background(), lease.ID, tenantID, sharedDomain.NewID())
	require.NoError(t, err)
	assert.False(t, ok, "a direct lease marked skip must not get a first invoice")
}

func TestResolveFirstInvoice_AppliesPerLeaseInputs(t *testing.T) {
	tenantID, renterID, propertyID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	lease := newTestLease(t, tenantID, renterID, propertyID, rentalDomain.BillingModeInvoice,
		&rentalDomain.LeaseSettings{FirstPayment: &rentalDomain.FirstPaymentInputs{
			FeeQuantities: map[string]float64{"stamp_duty": 22},
			FeeAmounts:    map[string]int64{"key_money": 600_000},
		}})
	lease.RentalConditions.Fees.OneTimeFees = []rentalDomain.RentalFee{
		{Name: "Peinture", Amount: sharedDomain.NewMoneyFromMinorUnits(15_000, "XOF"), FeeType: rentalDomain.FeeTypeOneTime},
		{Name: "Remise", Amount: sharedDomain.NewMoneyFromMinorUnits(5_000, "XOF"), FeeType: rentalDomain.FeeTypeOneTime, Discount: true},
	}

	in, ok, err := adapterForLease(t, lease, renterID, tenantID).ResolveFirstInvoice(context.Background(), lease.ID, tenantID, sharedDomain.NewID())
	require.NoError(t, err)
	require.True(t, ok)

	byCode := map[string]float64{}
	for _, f := range in.Fees {
		byCode[f.Code] = f.Quantity
	}
	assert.Equal(t, float64(22), byCode["stamp_duty"], "per-lease stamp page count")
	var keyMoney int64
	for _, f := range in.Fees {
		if f.Code == "key_money" {
			keyMoney = f.OperatorAmount
		}
	}
	assert.Equal(t, int64(600_000), keyMoney, "negotiated key money composes from the lease")
	require.Len(t, in.CustomLines, 2)
	assert.Equal(t, "Peinture", in.CustomLines[0].Label)
	assert.True(t, in.CustomLines[1].Discount)
}

func TestPreviewFirstInvoice_LeaseMode_UsesLeaseInputsAndTerm(t *testing.T) {
	tenantID, renterID, propertyID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	lease := newTestLease(t, tenantID, renterID, propertyID, rentalDomain.BillingModeInvoice,
		&rentalDomain.LeaseSettings{FirstPayment: &rentalDomain.FirstPaymentInputs{
			FeeQuantities: map[string]float64{"stamp_duty": 10},
		}})
	lease.RentalConditions.Fees.OneTimeFees = []rentalDomain.RentalFee{
		{Name: "Remise", Amount: sharedDomain.NewMoneyFromMinorUnits(50_000, "XOF"), FeeType: rentalDomain.FeeTypeOneTime, Discount: true},
	}
	a := adapterForLease(t, lease, renterID, tenantID)
	a.tenantDefaults = nil

	p, err := a.PreviewFirstInvoice(context.Background(), tenantID, lease.ID, 0, "", "", "")
	require.NoError(t, err)
	assert.Equal(t, "lease", p.Scope)
	// L0 default fee_codes is empty → every catalog fee is selected (same rule as the real first invoice):
	// stamp duty at the lease's 10 pages; key money has no amount so stays out. Prepaid 150k + deposit 300k
	// + stamps 10×500 − discount 50k.
	assert.Equal(t, int64(150_000+300_000+5_000-50_000), p.TotalMinor)
}

// Option A (decided): an empty first-payment fee_codes list means "all applicable catalog fees" in the
// preview / proforma too, so it agrees with the real first invoice.
func TestEmptyFeeCodes_PreviewMatchesFirstInvoice(t *testing.T) {
	tenantID, renterID, propertyID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	lease := newTestLease(t, tenantID, renterID, propertyID, rentalDomain.BillingModeInvoice, nil)
	a := adapterForLease(t, lease, renterID, tenantID)

	p, err := a.PreviewFirstInvoice(context.Background(), tenantID, lease.ID, 0, "", "", "")
	require.NoError(t, err)
	in, ok, err := a.ResolveFirstInvoice(context.Background(), lease.ID, tenantID, sharedDomain.NewID())
	require.NoError(t, err)
	require.True(t, ok)
	inv, err := financialServices.BuildFirstInvoicePreview(in)
	require.NoError(t, err)
	assert.Equal(t, inv.TotalAmount.Amount, p.TotalMinor)
	assert.Equal(t, int64(150_000+300_000+15*500), p.TotalMinor, "stamp duty at its default 15 pages is included")
}

func TestLeaseTermMonths_EndDateInclusive(t *testing.T) {
	d := func(y int, m time.Month, day int) time.Time { return time.Date(y, m, day, 0, 0, 0, 0, time.UTC) }
	assert.Equal(t, 12, leaseTermMonths(d(2026, 12, 1), d(2027, 11, 30)), "last day inclusive")
	assert.Equal(t, 12, leaseTermMonths(d(2026, 9, 1), d(2027, 9, 1)))
	assert.Equal(t, 24, leaseTermMonths(d(2026, 12, 1), d(2028, 11, 30)))
	assert.Equal(t, 6, leaseTermMonths(d(2026, 1, 15), d(2026, 7, 14)))
	assert.Equal(t, 1, leaseTermMonths(d(2026, 1, 1), d(2026, 1, 10)), "minimum 1")
}
