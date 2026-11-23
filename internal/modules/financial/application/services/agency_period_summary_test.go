package services

// Unit tests for AgencyPeriodSummaryService.GetAgencyPeriodSummary (P2).
//
// The SQL aggregation now lives in the driver-free reader
// (*repositories.AgencyPeriodSummaryReader, pgx); the service is a thin mapper.
// These tests exercise that mapping (net position, response shaping, currency
// passthrough, tenant/date forwarding) via a fake reader — no DB required. The
// reader's SQL is covered by its integration test.

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
)

// fakeAgencyPeriodReader is a scripted agencyPeriodReader for unit tests. It
// records the args it was called with so tests can assert forwarding.
type fakeAgencyPeriodReader struct {
	commissionEarned int64
	feesEarned       int64
	operatingOutflow int64
	currency         string
	err              error

	gotTenantID sharedDomain.ID
	gotFrom     time.Time
	gotTo       time.Time
	calls       int
}

func (f *fakeAgencyPeriodReader) AgencyPeriodTotals(_ context.Context, tenantID sharedDomain.ID, from, to time.Time) (int64, int64, int64, string, error) {
	f.calls++
	f.gotTenantID, f.gotFrom, f.gotTo = tenantID, from, to
	return f.commissionEarned, f.feesEarned, f.operatingOutflow, f.currency, f.err
}

// TestGetAgencyPeriodSummary_HappyPath validates commission/outflow passthrough
// and net_position = commission - outflow.
func TestGetAgencyPeriodSummary_HappyPath(t *testing.T) {
	reader := &fakeAgencyPeriodReader{commissionEarned: 800000, feesEarned: 50000, operatingOutflow: 150000, currency: "XOF"}
	svc := &AgencyPeriodSummaryService{reader: reader}

	tenantID := sharedDomain.NewID()
	from := time.Date(2025, 5, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, 5, 31, 23, 59, 59, 0, time.UTC)

	resp, err := svc.GetAgencyPeriodSummary(context.Background(), tenantID, AgencyPeriodSummaryRequest{DateFrom: from, DateTo: to})

	require.NoError(t, err)
	assert.Equal(t, int64(800000), resp.CommissionEarned.Amount)
	assert.Equal(t, int64(50000), resp.FeesEarned.Amount)
	assert.Equal(t, int64(150000), resp.OperatingOutflow.Amount)
	assert.Equal(t, int64(700000), resp.NetPosition.Amount, "net = commission + fees - outflow")
	assert.Equal(t, "XOF", resp.CommissionEarned.Currency)
	assert.Equal(t, "2025-05-01", resp.PeriodStart)
	assert.Equal(t, "2025-05-31", resp.PeriodEnd)

	// Service forwards tenant + window to the reader unchanged.
	assert.Equal(t, tenantID, reader.gotTenantID)
	assert.Equal(t, from, reader.gotFrom)
	assert.Equal(t, to, reader.gotTo)
}

// TestGetAgencyPeriodSummary_EmptyPeriod validates all-zero mapping + default currency.
func TestGetAgencyPeriodSummary_EmptyPeriod(t *testing.T) {
	reader := &fakeAgencyPeriodReader{commissionEarned: 0, operatingOutflow: 0, currency: "XOF"}
	svc := &AgencyPeriodSummaryService{reader: reader}

	from := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 6, 30, 23, 59, 59, 0, time.UTC)

	resp, err := svc.GetAgencyPeriodSummary(context.Background(), sharedDomain.NewID(), AgencyPeriodSummaryRequest{DateFrom: from, DateTo: to})

	require.NoError(t, err)
	assert.Equal(t, int64(0), resp.CommissionEarned.Amount)
	assert.Equal(t, int64(0), resp.OperatingOutflow.Amount)
	assert.Equal(t, int64(0), resp.NetPosition.Amount)
	assert.Equal(t, "XOF", resp.CommissionEarned.Currency)
}

// TestGetAgencyPeriodSummary_ReversedDates_ServiceReturnsEmpty confirms the
// service does not error on a reversed window (the handler owns the 400); the
// reader would return zeros for an inverted BETWEEN.
func TestGetAgencyPeriodSummary_ReversedDates_ServiceReturnsEmpty(t *testing.T) {
	reader := &fakeAgencyPeriodReader{currency: "XOF"}
	svc := &AgencyPeriodSummaryService{reader: reader}

	from := time.Date(2025, 5, 31, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, 5, 1, 0, 0, 0, 0, time.UTC)

	resp, err := svc.GetAgencyPeriodSummary(context.Background(), sharedDomain.NewID(), AgencyPeriodSummaryRequest{DateFrom: from, DateTo: to})

	require.NoError(t, err, "service must not error on reversed dates — handler owns the 400")
	assert.Equal(t, int64(0), resp.NetPosition.Amount)
}
