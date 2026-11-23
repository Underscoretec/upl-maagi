package services

// Unit tests for FinancialDashboardService.GetFinancialDashboardKPI (P0b).
//
// The SQL aggregation now lives in the driver-free reader
// (*repositories.FinancialDashboardReader, pgx); the service is a thin mapper.
// These tests exercise that mapping (net revenue, has-data, transaction count,
// all-time period echo, tenant/window forwarding) via a fake reader — no DB
// required. The reader's SQL is covered at the infra layer.

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
)

// fakeFinancialDashboardReader is a scripted financialDashboardReader that also
// records the args it was called with.
type fakeFinancialDashboardReader struct {
	rentAmount     int64
	rentCommission int64
	vendorAmount   int64
	feeRevenue     int64
	totalCount     int64
	currency       string
	err            error

	gotTenantID sharedDomain.ID
	gotAllTime  bool
	gotFrom     time.Time
	gotTo       time.Time
}

func (f *fakeFinancialDashboardReader) FinancialDashboardKPITotals(_ context.Context, tenantID sharedDomain.ID, allTime bool, from, to time.Time) (int64, int64, int64, int64, int64, string, error) {
	f.gotTenantID, f.gotAllTime, f.gotFrom, f.gotTo = tenantID, allTime, from, to
	return f.rentAmount, f.rentCommission, f.vendorAmount, f.feeRevenue, f.totalCount, f.currency, f.err
}

// TestGetFinancialDashboardKPI_ReturnsAggregatedKPIs validates KPI passthrough,
// net revenue, transaction count, and tenant/window forwarding.
func TestGetFinancialDashboardKPI_ReturnsAggregatedKPIs(t *testing.T) {
	reader := &fakeFinancialDashboardReader{
		rentAmount: 5_000_000, rentCommission: 500_000, vendorAmount: 200_000, totalCount: 12, currency: "XOF",
	}
	svc := &FinancialDashboardService{reader: reader}

	tenantID := sharedDomain.NewID()
	from := time.Date(2025, 4, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, 4, 30, 23, 59, 59, 0, time.UTC)

	resp, err := svc.GetFinancialDashboardKPI(context.Background(), tenantID, FinancialDashboardKPIRequest{DateFrom: from, DateTo: to})

	require.NoError(t, err)
	assert.True(t, resp.HasData)
	assert.Equal(t, int64(5_000_000), resp.TotalRentCollected.Amount)
	assert.Equal(t, int64(500_000), resp.TotalCommissions.Amount)
	assert.Equal(t, int64(200_000), resp.TotalExpenses.Amount)
	assert.Equal(t, int64(300_000), resp.NetRevenue.Amount, "NetRevenue = commissions - expenses")
	assert.Equal(t, "XOF", resp.TotalRentCollected.Currency)
	assert.Equal(t, int64(12), resp.TransactionCount)
	assert.Equal(t, "2025-04-01", resp.PeriodFrom)
	assert.Equal(t, "2025-04-30", resp.PeriodTo)

	// Service forwards tenant + bounded window (allTime=false) to the reader.
	assert.Equal(t, tenantID, reader.gotTenantID)
	assert.False(t, reader.gotAllTime)
	assert.Equal(t, from, reader.gotFrom)
	assert.Equal(t, to, reader.gotTo)
}

// TestGetFinancialDashboardKPI_EmptyPeriod validates HasData=false + zeros.
func TestGetFinancialDashboardKPI_EmptyPeriod(t *testing.T) {
	reader := &fakeFinancialDashboardReader{currency: "XOF"}
	svc := &FinancialDashboardService{reader: reader}

	from := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 5, 31, 23, 59, 59, 0, time.UTC)

	resp, err := svc.GetFinancialDashboardKPI(context.Background(), sharedDomain.NewID(), FinancialDashboardKPIRequest{DateFrom: from, DateTo: to})

	require.NoError(t, err)
	assert.False(t, resp.HasData, "HasData should be false for an empty period")
	assert.Equal(t, int64(0), resp.TotalRentCollected.Amount)
	assert.Equal(t, int64(0), resp.NetRevenue.Amount)
	assert.Equal(t, int64(0), resp.TransactionCount)
}

// TestGetFinancialDashboardKPI_AllTime validates the unbounded path: allTime is
// forwarded and the period echo is empty.
func TestGetFinancialDashboardKPI_AllTime(t *testing.T) {
	reader := &fakeFinancialDashboardReader{
		rentAmount: 100_000_000, rentCommission: 10_000_000, totalCount: 7207, currency: "XOF",
	}
	svc := &FinancialDashboardService{reader: reader}

	resp, err := svc.GetFinancialDashboardKPI(context.Background(), sharedDomain.NewID(), FinancialDashboardKPIRequest{AllTime: true})

	require.NoError(t, err)
	assert.True(t, resp.AllTime)
	assert.True(t, resp.HasData)
	assert.Empty(t, resp.PeriodFrom, "PeriodFrom should be empty for all-time")
	assert.Empty(t, resp.PeriodTo, "PeriodTo should be empty for all-time")
	assert.Equal(t, int64(7207), resp.TransactionCount)
	assert.True(t, reader.gotAllTime, "service must forward allTime=true to the reader")
}

// Fees are a distinct revenue stream (B-collect-2): surfaced as TotalFees and
// folded into NetRevenue (commission + fees − expenses).
func TestGetFinancialDashboardKPI_IncludesFeeRevenue(t *testing.T) {
	reader := &fakeFinancialDashboardReader{
		rentAmount: 5_000_000, rentCommission: 500_000, vendorAmount: 200_000,
		feeRevenue: 150_000, totalCount: 12, currency: "XOF",
	}
	svc := &FinancialDashboardService{reader: reader}
	resp, err := svc.GetFinancialDashboardKPI(context.Background(), sharedDomain.NewID(), FinancialDashboardKPIRequest{AllTime: true})
	require.NoError(t, err)
	assert.Equal(t, int64(500_000), resp.TotalCommissions.Amount, "commissions stay commission-only")
	assert.Equal(t, int64(150_000), resp.TotalFees.Amount, "fees surfaced separately")
	assert.Equal(t, int64(450_000), resp.NetRevenue.Amount, "NetRevenue = 500k commission + 150k fees − 200k expenses")
}
