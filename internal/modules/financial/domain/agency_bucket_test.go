package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBucketFromKind(t *testing.T) {
	assert.Equal(t, AgencyBucketCash, BucketFromKind(AgencyAccountKindCash))
	assert.Equal(t, AgencyBucketDepositLiability, BucketFromKind(AgencyAccountKindDepositLiability))
	assert.Equal(t, AgencyBucketCommission, BucketFromKind(AgencyAccountKindCommissionRevenue))
	// Unknown/legacy default → commission (never silently dropped).
	assert.Equal(t, AgencyBucketCommission, BucketFromKind(AgencyAccountKind("legacy")))
}

func TestAgencyBalances_ApplyAndGet(t *testing.T) {
	b := NewAgencyBalances("XOF")
	b.Apply(AgencyBucketCash, 500_000)
	b.Apply(AgencyBucketCommission, 90_000)
	b.Apply(AgencyBucketDepositLiability, 50_000)
	b.Apply(AgencyBucketCash, -450_000) // a payout cash-out

	assert.Equal(t, int64(50_000), b.Get(AgencyBucketCash).Amount)
	assert.Equal(t, int64(90_000), b.Get(AgencyBucketCommission).Amount)
	assert.Equal(t, int64(50_000), b.Get(AgencyBucketDepositLiability).Amount)
	assert.Equal(t, int64(0), b.Get(AgencyBucketOther).Amount)
	assert.Equal(t, "XOF", b.Get(AgencyBucketCash).Currency)
}

// The Model B worked example: payment 500k = rent 400k (10% comm) + penalty 50k
// + deposit 50k (agency_held). cash +500k; commission +90k (40k rent comm +
// 50k penalty); deposit_liability +50k; owner payable +360k lives outside.
// Trust identity: cash == ownerPayables + deposit_liability + other + commission.
func TestAgencyBalances_TrustIdentityHolds(t *testing.T) {
	b := NewAgencyBalances("XOF")
	b.Apply(AgencyBucketCash, 500_000)
	b.Apply(AgencyBucketCommission, 90_000)
	b.Apply(AgencyBucketDepositLiability, 50_000)

	ownerPayables := int64(360_000)
	require.Equal(t, int64(0), b.TrustImbalance(ownerPayables),
		"cash 500k == owner 360k + deposit 50k + other 0 + commission 90k")
}

func TestAgencyBucket_Validate(t *testing.T) {
	for _, ok := range []AgencyBucket{AgencyBucketCash, AgencyBucketCommission, AgencyBucketDepositLiability, AgencyBucketOther} {
		assert.NoError(t, ok.Validate())
	}
	assert.Error(t, AgencyBucket("nonsense").Validate())
}
