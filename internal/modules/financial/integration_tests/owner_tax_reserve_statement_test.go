//go:build integration

package integration_tests

// The owner statement's Property tax section (property tax redesign P0.4d): the owner's tax reserve over a period,
// read from the legs of the tax_reserve bucket. Opening + set aside - paid - released = closing, a period before the
// reserve existed is empty, a payment out of the reserve is listed with the allocation that sourced it, the set-aside
// reconciles with the statement's own expense lines (a payment is not an expense line), and another agency's legs
// never count.

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/application/services"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	"maagi/internal/modules/owner/application/services/aggregator"
	sharedDomain "maagi/internal/shared/domain"
)

func TestOwnerTaxReserveStatement_SummaryOpeningMovementsClosing(t *testing.T) {
	r := newReserveIT(t)
	reader := financialRepos.NewOwnerTaxReserveStatementReader(sharedPilotPool)
	day := func(m time.Month, d int) time.Time { return time.Date(2026, m, d, 10, 0, 0, 0, time.UTC) }
	r.rentIncome(t, 2_000_000, "2026-01-02")

	// January: 100 000 set aside (the opening of March together with February's 50 000 less the 30 000 released).
	_, err := r.svc.SetAside(r.ctx, r.movement(100_000, sharedDomain.NewID(), day(time.January, 20)))
	require.NoError(t, err)
	_, err = r.svc.SetAside(r.ctx, r.movement(50_000, sharedDomain.NewID(), day(time.February, 10)))
	require.NoError(t, err)
	_, err = r.svc.Release(r.ctx, r.movement(30_000, sharedDomain.NewID(), day(time.February, 25)))
	require.NoError(t, err)

	// March: 40 000 set aside, 60 000 paid to the authority (one allocation), 10 000 released.
	_, err = r.svc.SetAside(r.ctx, r.movement(40_000, sharedDomain.NewID(), day(time.March, 5)))
	require.NoError(t, err)
	allocation := sharedDomain.NewID()
	_, err = r.svc.PayFromReserve(r.ctx, services.TaxReservePayment{
		TenantID: r.tenantID, OwnerID: r.ownerID, PostedBy: r.actorID, Amount: sharedDomain.NewMoneyFromMinorUnits(60_000, "XOF"),
		SourceID: allocation, OccurredAt: day(time.March, 12),
	})
	require.NoError(t, err)
	_, err = r.svc.Release(r.ctx, r.movement(10_000, sharedDomain.NewID(), day(time.March, 28)))
	require.NoError(t, err)

	// April: 20 000 more set aside.
	_, err = r.svc.SetAside(r.ctx, r.movement(20_000, sharedDomain.NewID(), day(time.April, 3)))
	require.NoError(t, err)

	marchStart, marchEnd := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 3, 31, 23, 59, 59, 0, time.UTC)
	march, err := reader.Summary(r.ctx, r.tenantID, r.ownerID, marchStart, marchEnd)
	require.NoError(t, err)
	assert.Equal(t, int64(120_000), march.Opening, "100 000 + 50 000 - 30 000")
	assert.Equal(t, int64(40_000), march.SetAside)
	assert.Equal(t, int64(60_000), march.Paid)
	assert.Equal(t, int64(10_000), march.Released)
	assert.Equal(t, int64(90_000), march.Closing)
	assert.Equal(t, march.Closing, march.Opening+march.SetAside-march.Paid-march.Released)
	assert.Equal(t, "XOF", march.Currency)

	// The next period opens where this one closed.
	april, err := reader.Summary(r.ctx, r.tenantID, r.ownerID, time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 4, 30, 23, 59, 59, 0, time.UTC))
	require.NoError(t, err)
	assert.Equal(t, march.Closing, april.Opening)
	assert.Equal(t, int64(20_000), april.SetAside)
	assert.Equal(t, int64(110_000), april.Closing)

	// Before the reserve existed: nothing.
	before, err := reader.Summary(r.ctx, r.tenantID, r.ownerID, time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC), time.Date(2025, 6, 30, 23, 59, 59, 0, time.UTC))
	require.NoError(t, err)
	assert.Equal(t, int64(0), before.Closing)
	assert.Equal(t, int64(0), before.Movements)

	// The payments of the period, with the allocation each paid; the other months have none.
	payments, err := reader.Payments(r.ctx, r.tenantID, r.ownerID, marchStart, marchEnd)
	require.NoError(t, err)
	require.Len(t, payments, 1)
	assert.Equal(t, allocation, payments[0].AllocationID)
	assert.Equal(t, int64(60_000), payments[0].Amount)
	assert.Equal(t, day(time.March, 12), payments[0].OccurredAt.UTC())
	none, err := reader.Payments(r.ctx, r.tenantID, r.ownerID, time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 4, 30, 23, 59, 59, 0, time.UTC))
	require.NoError(t, err)
	assert.Empty(t, none)

	// Reconciliation with the statement's expense lines: the period's set-aside less its releases is the sum of its
	// "reserve held" lines; the payment is not among them.
	rows, err := financialRepos.NewOwnerExpenseReader(sharedPilotPool).ListByOwnerInPeriod(r.ctx, r.tenantID, r.ownerID,
		aggregator.Period{Start: marchStart, End: marchEnd})
	require.NoError(t, err)
	var reserveLines int64
	for _, row := range rows {
		if row.Purpose == "reserve_held" {
			reserveLines += row.TotalAmount
		}
		assert.NotContains(t, row.Description, "paid from the tax reserve", "a tax payment is not an expense line")
	}
	assert.Equal(t, march.SetAside-march.Released, reserveLines)
}

// Another agency's legs never reach the summary.
func TestOwnerTaxReserveStatement_TenantIsolation(t *testing.T) {
	r := newReserveIT(t)
	reader := financialRepos.NewOwnerTaxReserveStatementReader(sharedPilotPool)
	now := time.Now().UTC()
	r.rentIncome(t, 1_000_000, now.AddDate(0, 0, -1).Format("2006-01-02"))
	_, err := r.svc.SetAside(r.ctx, r.movement(100_000, sharedDomain.NewID(), now))
	require.NoError(t, err)

	other, err := reader.Summary(r.ctx, sharedDomain.NewID(), r.ownerID, now.Add(-time.Hour), now.Add(time.Hour))
	require.NoError(t, err)
	assert.Equal(t, int64(0), other.Closing, "another tenant, the same owner id: nothing")
	mine, err := reader.Summary(r.ctx, r.tenantID, r.ownerID, now.Add(-time.Hour), now.Add(time.Hour))
	require.NoError(t, err)
	assert.Equal(t, int64(100_000), mine.Closing)
}
