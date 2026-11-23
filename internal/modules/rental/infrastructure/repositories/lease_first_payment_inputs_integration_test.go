//go:build integration

package repositories

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
)

func (suite *StoreOverrideHydrationIntegrationTestSuite) writeFirstPaymentInputs(leaseID domain.ID, in *rentalDomain.FirstPaymentInputs) {
	ref := customizations.EntityRef{TenantID: suite.TenantID, Type: "lease", ID: leaseID}
	require.NoError(suite.T(), suite.store.ApplyEntityOverrides(suite.Ctx, ref, &suite.UserID, "test seed",
		rentalDomain.FirstPaymentInputsWrites(in)))
}

// TestFirstPaymentInputs_HydratedFromStore: per-lease first-payment inputs written to config.entity_configs
// come back on lease reads, alone or next to a payment-profile delta in the same row.
func (suite *StoreOverrideHydrationIntegrationTestSuite) TestFirstPaymentInputs_HydratedFromStore() {
	lease := suite.seedLease()
	suite.writeFirstPaymentInputs(lease.ID, &rentalDomain.FirstPaymentInputs{
		FeeQuantities: map[string]float64{"stamp_duty": 22},
		FeeAmounts:    map[string]int64{"key_money": 750_000},
		Skip:          true,
	})

	got, err := suite.repo.GetByIDWithTenant(suite.Ctx, lease.ID, suite.TenantID)
	require.NoError(suite.T(), err)
	require.NotNil(suite.T(), got.Settings)
	require.NotNil(suite.T(), got.Settings.FirstPayment)
	assert.Equal(suite.T(), float64(22), got.Settings.FirstPayment.FeeQuantities["stamp_duty"])
	assert.Equal(suite.T(), int64(750_000), got.Settings.FirstPayment.FeeAmounts["key_money"])
	assert.True(suite.T(), got.Settings.FirstPayment.Skip)

	// A payment-profile delta written afterwards shares the row without dropping the inputs.
	pp := rentalDomain.DefaultPaymentProfile()
	pp.Basis = rentalDomain.BillingBasisArrears
	suite.writeStoreDelta(lease.ID, pp)
	got, err = suite.repo.GetByIDWithTenant(suite.Ctx, lease.ID, suite.TenantID)
	require.NoError(suite.T(), err)
	require.NotNil(suite.T(), got.Settings.PaymentProfile)
	assert.Equal(suite.T(), rentalDomain.BillingBasisArrears, got.Settings.PaymentProfile.Basis)
	require.NotNil(suite.T(), got.Settings.FirstPayment, "first-payment inputs survive a payment-profile write")
	assert.True(suite.T(), got.Settings.FirstPayment.Skip)

	// Clearing the inputs removes them; the payment-profile delta stays.
	suite.writeFirstPaymentInputs(lease.ID, &rentalDomain.FirstPaymentInputs{})
	got, err = suite.repo.GetByIDWithTenant(suite.Ctx, lease.ID, suite.TenantID)
	require.NoError(suite.T(), err)
	assert.Nil(suite.T(), got.Settings.FirstPayment, "cleared inputs are gone")
	assert.Equal(suite.T(), rentalDomain.BillingBasisArrears, got.Settings.PaymentProfile.Basis)
}

// TestOneTimeFeeDiscount_RoundTrips: one-time custom fees (incl. the discount flag) persist in the lease's
// rental conditions (metadata column) and come back on read — the source of the first invoice's custom lines.
func (suite *StoreOverrideHydrationIntegrationTestSuite) TestOneTimeFeeDiscount_RoundTrips() {
	lease, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	lease.RentalConditions.Fees.OneTimeFees = []rentalDomain.RentalFee{
		{Name: "Peinture", Amount: domain.NewMoneyFromMinorUnits(15_000, "XOF"), FeeType: rentalDomain.FeeTypeOneTime},
		{Name: "Remise", Amount: domain.NewMoneyFromMinorUnits(5_000, "XOF"), FeeType: rentalDomain.FeeTypeOneTime, Discount: true},
	}
	require.NoError(suite.T(), suite.repo.Create(suite.Ctx, lease))

	got, err := suite.repo.GetByIDWithTenant(suite.Ctx, lease.ID, suite.TenantID)
	require.NoError(suite.T(), err)
	fees := got.RentalConditions.Fees.OneTimeFees
	require.Len(suite.T(), fees, 2)
	assert.False(suite.T(), fees[0].Discount)
	assert.True(suite.T(), fees[1].Discount)
	assert.Equal(suite.T(), int64(5_000), fees[1].Amount.Amount)
}
