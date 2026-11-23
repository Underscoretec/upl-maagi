package modules

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	financialServices "maagi/internal/modules/financial/application/services"
	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	tenantDomain "maagi/internal/modules/tenant/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// The proforma and the first invoice of the same lease are composed by the same engine, so their lines
// and totals are identical: overrides, key money, one-time fees and discounts included.
func TestProformaComposer_LeaseMode_MatchesFirstInvoice(t *testing.T) {
	tenantID, renterID, propertyID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	lease := newTestLease(t, tenantID, renterID, propertyID, rentalDomain.BillingModeInvoice, &rentalDomain.LeaseSettings{
		PaymentProfile: &rentalDomain.PaymentProfile{FirstPayment: rentalDomain.FirstPaymentConfig{
			DepositMonths: 3, FeeCodes: []string{"stamp_duty", "key_money"},
		}},
		FirstPayment: &rentalDomain.FirstPaymentInputs{
			FeeQuantities: map[string]float64{"stamp_duty": 22},
			FeeAmounts:    map[string]int64{"key_money": 400_000},
		},
	})
	lease.RentalConditions.Fees.OneTimeFees = []rentalDomain.RentalFee{
		{Name: "Peinture", Amount: sharedDomain.NewMoneyFromMinorUnits(15_000, "XOF"), FeeType: rentalDomain.FeeTypeOneTime},
		{Name: "Remise", Amount: sharedDomain.NewMoneyFromMinorUnits(25_000, "XOF"), FeeType: rentalDomain.FeeTypeOneTime, Discount: true},
	}

	engine := adapterForLease(t, lease, renterID, tenantID)
	leases := &rentalServices.MockLeaseRepository{}
	leases.On("GetByIDWithTenant", mock.Anything, lease.ID, tenantID).Return(lease, nil)
	composer := &proformaComposerAdapter{previewer: engine, leases: leases}

	proforma, err := composer.ComposeForLease(context.Background(), tenantID, lease.ID)
	require.NoError(t, err)

	in, ok, err := engine.ResolveFirstInvoice(context.Background(), lease.ID, tenantID, sharedDomain.NewID())
	require.NoError(t, err)
	require.True(t, ok)
	inv, err := financialServices.BuildFirstInvoicePreview(in)
	require.NoError(t, err)

	assert.Equal(t, inv.TotalAmount.Amount, proforma.TotalMinor, "proforma total == first invoice total")
	require.Len(t, proforma.Lines, len(inv.Items))
	for i, it := range inv.Items {
		assert.Equal(t, it.Code, proforma.Lines[i].Code, "line %d code", i)
		assert.Equal(t, it.TotalPrice.Amount, proforma.Lines[i].TotalMinor, "line %d (%s) amount", i, it.Code)
	}
	// prepaid 150k + deposit 3×150k + stamps 22×500 + key money 400k + painting 15k − discount 25k
	assert.Equal(t, int64(150_000+450_000+11_000+400_000+15_000-25_000), proforma.TotalMinor)
	require.NotNil(t, proforma.StartDate)
	assert.Equal(t, lease.StartDate, *proforma.StartDate)
	assert.Equal(t, 12, proforma.TermMonths)
}

func TestProformaComposer_SampleMode_UsesTenantDefaultsAtRent(t *testing.T) {
	engine := newAdapter(&rentalServices.MockLeaseRepository{}, &rentalServices.MockRenterProfileRepository{}, nil, nil)
	composer := &proformaComposerAdapter{previewer: engine}

	got, err := composer.ComposeForSample(context.Background(), sharedDomain.NewID(), 120_000, "XOF", "residential")
	require.NoError(t, err)
	// platform default: deposit 2 + prepaid 1 (monthly), no fee codes
	assert.Equal(t, int64(3*120_000), got.TotalMinor)
	assert.Equal(t, int64(120_000), got.MonthlyRentMinor)
	assert.Nil(t, got.StartDate)
}

func TestProformaComposer_NoPreviewer_Errors(t *testing.T) {
	_, err := (&proformaComposerAdapter{}).ComposeForSample(context.Background(), sharedDomain.NewID(), 1, "XOF", "residential")
	require.Error(t, err)
}

// A proforma composed before a lease exists uses the default regulatory track, so the CI fixed
// registration fee (gated on "enregistrement") applies — as it will on the lease.
func TestProformaComposer_SampleMode_DefaultTrackAppliesFixedRegistration(t *testing.T) {
	engine := newAdapter(&rentalServices.MockLeaseRepository{}, &rentalServices.MockRenterProfileRepository{}, nil, nil)
	engine.feeCatalog = fakeFeeCatalog{fees: []tenantDomain.CatalogFee{{
		Code: "registration_fee_fixed", DefaultKind: "fixed", DefaultAmount: "25000", Currency: "XOF",
		AppliesWhen: json.RawMessage(`{"all_of":[{"lease_type":"residential"},{"monthly_rent_lt":500000},{"first_payment_composition_choice":"enregistrement"}]}`),
	}}}
	got, err := (&proformaComposerAdapter{previewer: engine}).ComposeForSample(context.Background(), sharedDomain.NewID(), 200_000, "XOF", "residential")
	require.NoError(t, err)
	var reg int64
	for _, l := range got.Lines {
		if l.Code == "registration_fee_fixed" {
			reg = l.TotalMinor
		}
	}
	assert.Equal(t, int64(25_000), reg, "fixed registration applies on the default track")
}

// Negotiated key money is billed even when key_money is not in the default fee selection (CI defaults
// leave the discretionary fees out), on the proforma and on the first invoice alike.
func TestProformaComposer_NegotiatedKeyMoney_BilledOutsideFeeSelection(t *testing.T) {
	tenantID, renterID, propertyID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	lease := newTestLease(t, tenantID, renterID, propertyID, rentalDomain.BillingModeInvoice, &rentalDomain.LeaseSettings{
		PaymentProfile: &rentalDomain.PaymentProfile{FirstPayment: rentalDomain.FirstPaymentConfig{FeeCodes: []string{"stamp_duty"}}},
		FirstPayment:   &rentalDomain.FirstPaymentInputs{FeeAmounts: map[string]int64{"key_money": 300_000}},
	})
	lease.RentalConditions.Fees.RecurringFees = []rentalDomain.RentalFee{
		{Name: "Charges", Amount: sharedDomain.NewMoneyFromMinorUnits(10_000, "XOF"), FeeType: rentalDomain.FeeTypeRecurring, Frequency: "monthly"},
	}
	engine := adapterForLease(t, lease, renterID, tenantID)
	leases := &rentalServices.MockLeaseRepository{}
	leases.On("GetByIDWithTenant", mock.Anything, lease.ID, tenantID).Return(lease, nil)

	proforma, err := (&proformaComposerAdapter{previewer: engine, leases: leases}).ComposeForLease(context.Background(), tenantID, lease.ID)
	require.NoError(t, err)
	in, ok, err := engine.ResolveFirstInvoice(context.Background(), lease.ID, tenantID, sharedDomain.NewID())
	require.NoError(t, err)
	require.True(t, ok)
	inv, err := financialServices.BuildFirstInvoicePreview(in)
	require.NoError(t, err)

	hasKeyMoney := func(codes []string) bool {
		for _, c := range codes {
			if c == "key_money" {
				return true
			}
		}
		return false
	}
	var pCodes, iCodes []string
	for _, l := range proforma.Lines {
		pCodes = append(pCodes, l.Code)
	}
	for _, it := range inv.Items {
		iCodes = append(iCodes, it.Code)
	}
	assert.True(t, hasKeyMoney(pCodes), "proforma bills negotiated key money: %v", pCodes)
	assert.True(t, hasKeyMoney(iCodes), "first invoice bills negotiated key money: %v", iCodes)
	assert.Equal(t, inv.TotalAmount.Amount, proforma.TotalMinor)
	assert.Equal(t, int64(10_000), proforma.MonthlyChargesMinor, "monthly charges on top of rent")
}

// fakeConfigSnap serves a tenant L2 override snapshot.
type fakeConfigSnap struct {
	snap tenantDomain.ConfigLayerSnapshot
}

func (f fakeConfigSnap) GetConfigLayerSnapshot(context.Context, sharedDomain.ID) (tenantDomain.ConfigLayerSnapshot, error) {
	return f.snap, nil
}

// The agency's configured line order applies identically to the preview/proforma and the first invoice.
func TestLineOrder_AppliesToPreviewAndFirstInvoice(t *testing.T) {
	tenantID, renterID, propertyID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	lease := newTestLease(t, tenantID, renterID, propertyID, rentalDomain.BillingModeInvoice, nil)
	engine := adapterForLease(t, lease, renterID, tenantID)
	engine.configSnap = fakeConfigSnap{snap: tenantDomain.ConfigLayerSnapshot{Overrides: map[string]any{
		"billing.first_payment.line_order": []any{"security_deposit", "stamp_duty"},
	}}}

	p, err := engine.PreviewFirstInvoice(context.Background(), tenantID, lease.ID, 0, "", "", "")
	require.NoError(t, err)
	in, ok, err := engine.ResolveFirstInvoice(context.Background(), lease.ID, tenantID, sharedDomain.NewID())
	require.NoError(t, err)
	require.True(t, ok)
	inv, err := financialServices.BuildFirstInvoicePreview(in)
	require.NoError(t, err)

	var pCodes, iCodes []string
	for _, l := range p.Lines {
		pCodes = append(pCodes, l.Code)
	}
	for _, it := range inv.Items {
		iCodes = append(iCodes, it.Code)
	}
	assert.Equal(t, []string{"security_deposit", "stamp_duty", "prepaid_rent"}, pCodes)
	assert.Equal(t, pCodes, iCodes, "same order on the first invoice")
}

// The lease's own regulatory track drives the lease-mode preview, as it drives the first invoice: a
// track-gated fee (CI fixed registration) appears on both.
func TestProformaComposer_LeaseTrackGatedFee_MatchesFirstInvoice(t *testing.T) {
	tenantID, renterID, propertyID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	lease := newTestLease(t, tenantID, renterID, propertyID, rentalDomain.BillingModeInvoice, nil)
	lease.FirstPaymentCompositionChoice = "enregistrement"
	engine := adapterForLease(t, lease, renterID, tenantID)
	engine.feeCatalog = fakeFeeCatalog{fees: []tenantDomain.CatalogFee{{
		Code: "registration_fee_fixed", DefaultKind: "fixed", DefaultAmount: "25000", Currency: "XOF",
		AppliesWhen: json.RawMessage(`{"all_of":[{"lease_type":"residential"},{"monthly_rent_lt":500000},{"first_payment_composition_choice":"enregistrement"}]}`),
	}}}
	leases := &rentalServices.MockLeaseRepository{}
	leases.On("GetByIDWithTenant", mock.Anything, lease.ID, tenantID).Return(lease, nil)

	proforma, err := (&proformaComposerAdapter{previewer: engine, leases: leases}).ComposeForLease(context.Background(), tenantID, lease.ID)
	require.NoError(t, err)
	in, ok, err := engine.ResolveFirstInvoice(context.Background(), lease.ID, tenantID, sharedDomain.NewID())
	require.NoError(t, err)
	require.True(t, ok)
	inv, err := financialServices.BuildFirstInvoicePreview(in)
	require.NoError(t, err)

	var reg int64
	for _, l := range proforma.Lines {
		if l.Code == "registration_fee_fixed" {
			reg = l.TotalMinor
		}
	}
	assert.Equal(t, int64(25_000), reg, "track-gated fee on the proforma")
	assert.Equal(t, inv.TotalAmount.Amount, proforma.TotalMinor, "proforma total == first invoice total")
}
