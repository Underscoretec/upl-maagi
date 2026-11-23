package services

// Unit tests for PaymentCenterService.GetPaymentCenterKPI (P0a).
//
// The SQL aggregation moved to *repositories.PaymentCenterKPIReader (pgx); the
// service is a thin mapper. These tests script a fake reader and assert the
// mapping (net revenue, collection rate, has-data, transaction count, all-time
// period echo, tenant/window forwarding). The reader's SQL is covered at the
// infra layer.

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/logger"
)

type fakePaymentCenterKPIReader struct {
	rentAmount, rentCommission, rentCount, vendorAmount, totalCount int64
	currency                                                        string
	err                                                             error

	gotTenantID sharedDomain.ID
	gotAllTime  bool
}

func (f *fakePaymentCenterKPIReader) PaymentCenterKPITotals(_ context.Context, tenantID sharedDomain.ID, allTime bool, _, _ time.Time) (int64, int64, int64, int64, int64, string, error) {
	f.gotTenantID, f.gotAllTime = tenantID, allTime
	return f.rentAmount, f.rentCommission, f.rentCount, f.vendorAmount, f.totalCount, f.currency, f.err
}

func newKPIService(reader paymentCenterKPIReader) *PaymentCenterService {
	return &PaymentCenterService{kpiReader: reader, logger: logger.NewTestDomainLogger()}
}

// TestGetPaymentCenterKPI_ReturnsAggregatedKPIs validates KPI passthrough +
// net revenue + collection rate + tenant forwarding.
func TestGetPaymentCenterKPI_ReturnsAggregatedKPIs(t *testing.T) {
	reader := &fakePaymentCenterKPIReader{rentAmount: 5000000, rentCommission: 500000, rentCount: 10, vendorAmount: 200000, totalCount: 12, currency: "XOF"}
	svc := newKPIService(reader)

	tenantID := sharedDomain.NewID()
	from := time.Date(2025, 4, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, 4, 30, 23, 59, 59, 0, time.UTC)

	resp, err := svc.GetPaymentCenterKPI(context.Background(), tenantID, PaymentCenterKPIRequest{DateFrom: from, DateTo: to})

	require.NoError(t, err)
	assert.True(t, resp.HasData)
	assert.Equal(t, int64(5000000), resp.TotalRentCollected.Amount)
	assert.Equal(t, int64(500000), resp.TotalCommissions.Amount)
	assert.Equal(t, int64(200000), resp.TotalExpenses.Amount)
	assert.Equal(t, int64(300000), resp.NetRevenue.Amount, "NetRevenue = commissions - expenses")
	assert.Equal(t, "XOF", resp.TotalRentCollected.Currency)
	assert.Equal(t, int64(12), resp.TransactionCount)
	assert.Equal(t, float64(100), resp.CollectionRate, "rentCount>0 → placeholder 100%")
	assert.Equal(t, tenantID, reader.gotTenantID)
	assert.False(t, reader.gotAllTime)
}

// TestGetPaymentCenterKPI_EmptyPeriod validates HasData=false + zeros + no collection rate.
func TestGetPaymentCenterKPI_EmptyPeriod(t *testing.T) {
	reader := &fakePaymentCenterKPIReader{currency: "XOF"}
	svc := newKPIService(reader)

	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 1, 31, 23, 59, 59, 0, time.UTC)

	resp, err := svc.GetPaymentCenterKPI(context.Background(), sharedDomain.NewID(), PaymentCenterKPIRequest{DateFrom: from, DateTo: to})

	require.NoError(t, err)
	assert.False(t, resp.HasData)
	assert.Equal(t, int64(0), resp.TotalRentCollected.Amount)
	assert.Equal(t, int64(0), resp.NetRevenue.Amount)
	assert.Equal(t, int64(0), resp.TransactionCount)
	assert.Equal(t, float64(0), resp.CollectionRate)
}

// TestGetPaymentCenterKPI_AllTime validates the unbounded path (allTime forwarded, empty echo).
func TestGetPaymentCenterKPI_AllTime(t *testing.T) {
	reader := &fakePaymentCenterKPIReader{rentAmount: 100000000, rentCommission: 10000000, rentCount: 7207, totalCount: 7207, currency: "XOF"}
	svc := newKPIService(reader)

	resp, err := svc.GetPaymentCenterKPI(context.Background(), sharedDomain.NewID(), PaymentCenterKPIRequest{AllTime: true})

	require.NoError(t, err)
	assert.True(t, resp.AllTime)
	assert.True(t, resp.HasData)
	assert.Empty(t, resp.PeriodFrom)
	assert.Empty(t, resp.PeriodTo)
	assert.Equal(t, int64(7207), resp.TransactionCount)
	assert.True(t, reader.gotAllTime, "service must forward allTime=true")
}
