package aggregator

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	propertyDomain "maagi/internal/modules/property/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type fakeLeaseCommission struct {
	amount   int64
	resolved bool
	calledOn int64
}

func (f *fakeLeaseCommission) LeaseCommission(_ context.Context, _, _, _ sharedDomain.ID, recovered int64, _ time.Time) (int64, bool) {
	f.calledOn = recovered
	return f.amount, f.resolved
}

func computeOne(t *testing.T, a *ownerStatementAggregatorImpl, figs MonthlyLeaseFigures, renterID *sharedDomain.ID) TenantSnapshot {
	t.Helper()
	lease := &rentalDomain.Lease{Status: rentalDomain.LeaseStatusActive, RenterID: renterID}
	lease.ID = sharedDomain.NewID()
	prop := &propertyDomain.Property{Title: "Villa"}
	period := Period{Start: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), End: time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC)}
	snap, _ := a.computeProperty(context.Background(), sharedDomain.NewID(), prop, []leaseData{{lease: lease, renterName: "R"}},
		period, 0, "", AggregateOptions{},
		func(sharedDomain.ID) (MonthlyLeaseFigures, bool) { return figs, true })
	require.Len(t, snap.Tenants, 1)
	return snap.Tenants[0]
}

// The owner's rent received is the commission-eligible share of what was
// recovered: a first invoice's deposit, agency fee and taxes are not rent.
func TestComputeProperty_RentReceivedExcludesDepositsAndFees(t *testing.T) {
	a := &ownerStatementAggregatorImpl{}
	renter := sharedDomain.NewID()
	got := computeOne(t, a, MonthlyLeaseFigures{
		Recovered: 3_047_500, CommissionableRecovered: 1_210_000,
		HasPostedCommission: true, PostedCommission: 121_000,
	}, &renter)

	assert.Equal(t, int64(1_210_000), got.AmountRecovered)
	assert.Equal(t, int64(121_000), got.AgencyCommission)
	assert.InDelta(t, 10.0, got.CommissionRate, 0.001, "line carries the effective rate")
	require.NotNil(t, got.RenterID)
	assert.Equal(t, renter, *got.RenterID)
}

// With no posted commission leg, the shared commission rules (e.g. tiered) apply.
func TestComputeProperty_NoPostedCommissionUsesSharedRules(t *testing.T) {
	res := &fakeLeaseCommission{amount: 121_000, resolved: true}
	a := &ownerStatementAggregatorImpl{leaseCommission: res}
	got := computeOne(t, a, MonthlyLeaseFigures{CommissionableRecovered: 1_210_000}, nil)

	assert.Equal(t, int64(121_000), got.AgencyCommission)
	assert.Equal(t, int64(1_210_000), res.calledOn, "commission is computed on the commissionable share")
}

// When no rule resolves, the engagement/owner default still applies.
func TestComputeProperty_UnresolvedRuleFallsBackToDefault(t *testing.T) {
	a := &ownerStatementAggregatorImpl{leaseCommission: &fakeLeaseCommission{resolved: false}}
	lease := &rentalDomain.Lease{Status: rentalDomain.LeaseStatusActive}
	lease.ID = sharedDomain.NewID()
	period := Period{Start: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), End: time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)}
	snap, _ := a.computeProperty(context.Background(), sharedDomain.NewID(), &propertyDomain.Property{Title: "V"},
		[]leaseData{{lease: lease}}, period, 8, "percentage", AggregateOptions{},
		func(sharedDomain.ID) (MonthlyLeaseFigures, bool) {
			return MonthlyLeaseFigures{CommissionableRecovered: 1_000_000}, true
		})
	assert.Equal(t, int64(80_000), snap.Tenants[0].AgencyCommission)
}
