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

	"maagi/internal/modules/financial/domain"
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
	cashFlow         domain.AgencyCashFlow
	cashFlowErr      error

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

func (f *fakeAgencyPeriodReader) AgencyCashFlow(_ context.Context, _ sharedDomain.ID, _, _ time.Time) (domain.AgencyCashFlow, error) {
	return f.cashFlow, f.cashFlowErr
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

// TestGetAgencyPeriodSummary_CashFlow maps the trust cash movement: positive
// totals per side, lines kept in order, opening and closing passed through.
func TestGetAgencyPeriodSummary_CashFlow(t *testing.T) {
	reader := &fakeAgencyPeriodReader{currency: "XOF", cashFlow: domain.AgencyCashFlow{
		OpeningCash: 1_000,
		MoneyIn: []domain.AgencyCashFlowLine{
			{Category: "trust_cash_in", Amount: 5_000},
			{Category: "overpayment_cash_held", Amount: 2_000},
		},
		MoneyOut:    []domain.AgencyCashFlowLine{{Category: "owner_period_payout", Amount: 4_500}},
		ClosingCash: 3_500,
	}}
	svc := &AgencyPeriodSummaryService{reader: reader}

	resp, err := svc.GetAgencyPeriodSummary(context.Background(), sharedDomain.NewID(), AgencyPeriodSummaryRequest{
		DateFrom: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		DateTo:   time.Date(2026, 8, 31, 23, 59, 59, 0, time.UTC),
	})

	require.NoError(t, err)
	cf := resp.CashFlow
	assert.Equal(t, int64(1_000), cf.OpeningCash.Amount)
	assert.Equal(t, int64(7_000), cf.MoneyIn.Amount)
	assert.Equal(t, int64(4_500), cf.MoneyOut.Amount)
	assert.Equal(t, int64(3_500), cf.ClosingCash.Amount)
	require.Len(t, cf.InLines, 2)
	assert.Equal(t, "trust_cash_in", cf.InLines[0].Category)
	assert.Equal(t, "XOF", cf.OutLines[0].Amount.Currency)
}

// TestGetAgencyPeriodSummary_EmptyCashFlowHasEmptyLines keeps the lines as empty
// arrays, never null, so the page can iterate them.
func TestGetAgencyPeriodSummary_EmptyCashFlowHasEmptyLines(t *testing.T) {
	svc := &AgencyPeriodSummaryService{reader: &fakeAgencyPeriodReader{currency: "XOF"}}
	resp, err := svc.GetAgencyPeriodSummary(context.Background(), sharedDomain.NewID(), AgencyPeriodSummaryRequest{
		DateFrom: time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
		DateTo:   time.Date(2026, 6, 30, 23, 59, 59, 0, time.UTC),
	})
	require.NoError(t, err)
	assert.NotNil(t, resp.CashFlow.InLines)
	assert.NotNil(t, resp.CashFlow.OutLines)
}

// TestGetAgencyPeriodSummary_CashFlowErrorFails surfaces a failed cash flow read.
func TestGetAgencyPeriodSummary_CashFlowErrorFails(t *testing.T) {
	svc := &AgencyPeriodSummaryService{reader: &fakeAgencyPeriodReader{currency: "XOF", cashFlowErr: assert.AnError}}
	_, err := svc.GetAgencyPeriodSummary(context.Background(), sharedDomain.NewID(), AgencyPeriodSummaryRequest{})
	require.Error(t, err)
}
