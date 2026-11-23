package aggregator

import (
	"context"
	"testing"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeEngagementCommissionReader struct {
	commType string
	value    float64
	set      bool
}

func (f fakeEngagementCommissionReader) ActiveRentalCommission(_ context.Context, _, _ sharedDomain.ID) (string, float64, bool, error) {
	return f.commType, f.value, f.set, nil
}

// TestAggregate_CommissionByType verifies the payout applies the approved
// per-engagement commission by type (fixed or %), falling back to the owner
// default when the engagement has no usable commission (the legacy case).
// Recovered = 400k + 150k + 600k = 1 150 000; owner DefaultCommissionValue = 10%.
func TestAggregate_CommissionByType(t *testing.T) {
	commission := func(reader EngagementCommissionReader) int64 {
		f := newAggFixture()
		due := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
		payments := []*rentalDomain.RentPayment{
			newAggPayment(t, f, due, 400_000, 400_000, rentalDomain.PaymentStatusPaid),
			newAggPayment(t, f, due.AddDate(0, 0, 14), 400_000, 150_000, rentalDomain.PaymentStatusPartial),
			newAggPayment(t, f, due.AddDate(0, 0, 19), 400_000, 600_000, rentalDomain.PaymentStatusOverpaid),
		}
		agg := f.buildAggregator(payments)
		if reader != nil {
			setter, ok := agg.(EngagementCommissionReaderSetter)
			require.True(t, ok, "aggregator must implement EngagementCommissionReaderSetter")
			setter.WithEngagementCommissionReader(reader)
		}
		period, err := ParsePeriod("2026-04")
		require.NoError(t, err)
		snap, err := agg.Aggregate(context.Background(), f.tenantID, f.ownerID, period, AggregateOptions{})
		require.NoError(t, err)
		return firstTenantSnap(t, snap).AgencyCommission
	}

	// No reader wired → owner default 10% of 1 150 000.
	assert.Equal(t, int64(115_000), commission(nil), "no engagement reader → owner default %")
	// Engagement fixed commission below recovered → the fixed amount.
	assert.Equal(t, int64(50_000), commission(fakeEngagementCommissionReader{"fixed", 50_000, true}))
	// Engagement fixed commission above recovered → capped at recovered.
	assert.Equal(t, int64(1_150_000), commission(fakeEngagementCommissionReader{"fixed", 2_000_000, true}))
	// Engagement percentage commission (12%) → 138 000.
	assert.Equal(t, int64(138_000), commission(fakeEngagementCommissionReader{"percent", 12, true}))
	// Engagement present but no usable commission (legacy) → owner default 10%.
	assert.Equal(t, int64(115_000), commission(fakeEngagementCommissionReader{"", 0, false}))
}
