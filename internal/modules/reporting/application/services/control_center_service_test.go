package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// Fakes for GetControlCenter's two new ports.
// ---------------------------------------------------------------------------

type fakeCollectionsKPIReader struct {
	totals CollectionsKPISummary
	err    error

	exceptionItems []ControlCenterExceptionItem
	exceptionTotal int
	exceptionErr   error

	// lastPeriodFrom/lastPeriodTo capture the args GetCollectionsKPIs was
	// last called with — used to assert resolveControlCenterMonth resolved
	// the requested ?month= into the right window (see
	// TestGetControlCenter_MonthNavigation).
	lastPeriodFrom time.Time
	lastPeriodTo   time.Time

	// lastExceptionsPeriodFrom/To capture the args GetCollectionsExceptions
	// was last called with (Fix 1 — exceptions are now month-scoped).
	lastExceptionsPeriodFrom time.Time
	lastExceptionsPeriodTo   time.Time
}

func (f *fakeCollectionsKPIReader) GetCollectionsKPIs(_ context.Context, _ domain.ID, periodFrom, periodTo time.Time) (CollectionsKPISummary, error) {
	f.lastPeriodFrom, f.lastPeriodTo = periodFrom, periodTo
	return f.totals, f.err
}

func (f *fakeCollectionsKPIReader) GetCollectionsExceptions(_ context.Context, _ domain.ID, periodFrom, periodTo time.Time, _ int) ([]ControlCenterExceptionItem, int, error) {
	f.lastExceptionsPeriodFrom, f.lastExceptionsPeriodTo = periodFrom, periodTo
	return f.exceptionItems, f.exceptionTotal, f.exceptionErr
}

type fakeDisbursementKPIReader struct {
	summary DisbursementKPISummary
	err     error

	blockedItems []ControlCenterExceptionItem
	blockedTotal int
	blockedErr   error

	// lastKPIPeriodFrom/To and lastBlockedPeriodFrom/To capture the args
	// GetDisbursementKPIs/GetBlockedDisbursements were last called with
	// (Fix 1 — both are now month-scoped).
	lastKPIPeriodFrom     time.Time
	lastKPIPeriodTo       time.Time
	lastBlockedPeriodFrom time.Time
	lastBlockedPeriodTo   time.Time
}

func (f *fakeDisbursementKPIReader) GetDisbursementKPIs(_ context.Context, _ domain.ID, periodFrom, periodTo time.Time) (DisbursementKPISummary, error) {
	f.lastKPIPeriodFrom, f.lastKPIPeriodTo = periodFrom, periodTo
	return f.summary, f.err
}

func (f *fakeDisbursementKPIReader) GetBlockedDisbursements(_ context.Context, _ domain.ID, periodFrom, periodTo time.Time, _ int) ([]ControlCenterExceptionItem, int, error) {
	f.lastBlockedPeriodFrom, f.lastBlockedPeriodTo = periodFrom, periodTo
	return f.blockedItems, f.blockedTotal, f.blockedErr
}

// ---------------------------------------------------------------------------
// GetControlCenter
// ---------------------------------------------------------------------------

func TestGetControlCenter_AccessDenied(t *testing.T) {
	reader := &fakeKPIReader{overview: &OverviewCounts{}}
	tenantID, userID := domain.NewID(), domain.NewID()

	t.Run("no checker wired — fail closed", func(t *testing.T) {
		svc := NewKPITrackerService(reader, &MockEventBus{}, NewMockCacheRepository(), nil)
		resp, err := svc.GetControlCenter(context.Background(), tenantID, userID, time.Time{})
		assert.Nil(t, resp)
		assert.ErrorIs(t, err, ErrControlCenterAccessDenied)
	})

	t.Run("checker denies", func(t *testing.T) {
		svc := NewKPITrackerService(reader, &MockEventBus{}, NewMockCacheRepository(), nil)
		svc.SetFinancialViewChecker(&fakeFinancialViewChecker{allowed: false})
		resp, err := svc.GetControlCenter(context.Background(), tenantID, userID, time.Time{})
		assert.Nil(t, resp)
		assert.ErrorIs(t, err, ErrControlCenterAccessDenied)
	})
}

func TestGetControlCenter_BlockAssembly(t *testing.T) {
	tenantID, userID := domain.NewID(), domain.NewID()

	reader := &fakeKPIReader{
		overview:          &OverviewCounts{TransactionsToReconcile: 9},
		leaseRentAmount:   500000,
		leaseRentCurrency: "XOF",
	}

	svc := NewKPITrackerService(reader, &MockEventBus{}, NewMockCacheRepository(), nil)
	svc.SetFinancialViewChecker(&fakeFinancialViewChecker{allowed: true})
	// CollectionRateReader is wired here to prove Fix 2 no longer consults
	// it for reconciled_receipts.rate_percent (82.5 would fail the
	// assertion below — the real source is now reconciled/expected*100).
	svc.SetCollectionRateReader(&fakeCollectionRateReader{rate: 82.5})
	svc.SetCollectionsKPIReader(&fakeCollectionsKPIReader{
		totals: CollectionsKPISummary{
			InTransitAmount:   15000,
			InTransitCount:    2,
			ToBeMatchedAmount: 30000,
			ToBeMatchedCount:  3,
			ReconciledAmount:  120000,
			ReconciledCount:   5,
			Currency:          "XOF",
		},
		exceptionItems: []ControlCenterExceptionItem{
			{Type: "receipt", Amount: 12000, Currency: "XOF", Responsible: "John Payer", OccurredAt: time.Now().UTC().Add(-2 * 24 * time.Hour)},
			{Type: "fund_transfer", Amount: 5000, Currency: "XOF", Responsible: "Mary Payer", OccurredAt: time.Now().UTC().Add(-1 * time.Hour)},
		},
		exceptionTotal: 3,
	})
	svc.SetDisbursementKPIReader(&fakeDisbursementKPIReader{
		summary: DisbursementKPISummary{
			PendingSignatureCount: 1, PendingSignatureTotal: 10000,
			PendingDepositCount: 2, PendingDepositTotal: 20000,
			PendingConfirmationCount: 1, PendingConfirmationTotal: 5000,
			PendingValidationCount: 0, PendingValidationTotal: 0,
			BlockedCount: 1, BlockedTotal: 7000,
			Currency: "XOF",
			OwnersReadyCount: 3, SuppliersReadyCount: 1, BatchesAwaitingApprovalCount: 2,
		},
		blockedItems: []ControlCenterExceptionItem{
			{Type: "owner_payment", Amount: 7000, Currency: "XOF", Responsible: "Jane Owner", OccurredAt: time.Now().UTC().Add(-3 * 24 * time.Hour)},
		},
		blockedTotal: 1,
	})

	resp, err := svc.GetControlCenter(context.Background(), tenantID, userID, time.Time{})
	require.NoError(t, err)
	require.NotNil(t, resp)

	// Amount to pay = sum of the four pending-stage buckets.
	assert.Equal(t, ControlCenterMoneyKPI{Amount: 35000, Count: 4, Currency: "XOF"}, resp.AmountToPay)
	assert.Equal(t, resp.AmountToPay, resp.Payables.Ready)
	assert.Equal(t, ControlCenterMoneyKPI{Amount: 7000, Count: 1, Currency: "XOF"}, resp.Payables.Blocked)

	assert.Equal(t, ControlCenterMoneyKPI{Amount: 15000, Count: 2, Currency: "XOF"}, resp.FundsInTransit)
	// RatePercent = reconciled.Amount / ExpectedIncome.Amount * 100 (Fix 2) =
	// 120000 / 500000 * 100 = 24.0 — NOT the wired CollectionRateReader's 82.5.
	assert.Equal(t, ControlCenterReconciledReceipts{
		Amount: 120000, Count: 5, Currency: "XOF", RatePercent: 24.0,
	}, resp.ReconciledReceipts)

	assert.Equal(t, ControlCenterMoneyKPI{Amount: 30000, Count: 3, Currency: "XOF"}, resp.Receivables.ToMatch)
	assert.Equal(t, 9, resp.Receivables.ToReconcile)
	assert.Equal(t, 2, resp.Receivables.ToProcess)              // == InTransitCount
	assert.Equal(t, 9, resp.Receivables.AwaitingReconciliation) // == ToReconcile (same source)

	assert.Equal(t, 3, resp.Payables.OwnersReady)
	assert.Equal(t, 1, resp.Payables.SuppliersReady)
	assert.Equal(t, 2, resp.Payables.BatchesAwaitingApproval)

	assert.Equal(t, domain.Money{Amount: 500000, Currency: "XOF"}, resp.ExpectedIncome)

	// Exceptions: 2 collections items + 1 blocked disbursement item, oldest
	// (most overdue) first — the collections "fund_transfer" row (1h old) is
	// newer than the "receipt" row (2 days old), which is newer than the
	// blocked disbursement (3 days old) -> order: owner_payment, receipt, fund_transfer.
	require.Len(t, resp.Exceptions, 3)
	assert.Equal(t, "owner_payment", resp.Exceptions[0].Type)
	assert.Equal(t, "receipt", resp.Exceptions[1].Type)
	assert.Equal(t, "fund_transfer", resp.Exceptions[2].Type)
	assert.Equal(t, domain.Money{Amount: 7000, Currency: "XOF"}, resp.Exceptions[0].Amount)
	assert.Equal(t, "Jane Owner", resp.Exceptions[0].Responsible)
	assert.Equal(t, "resolve", resp.Exceptions[0].Action)
	assert.Equal(t, "payment-center?tab=blocked", resp.Exceptions[0].LinkTarget)
	assert.Equal(t, "3 days overdue", resp.Exceptions[0].SLA)
	assert.Equal(t, "Pending", resp.Exceptions[2].SLA) // 1h old — not yet a full day overdue
	// ExceptionsCount is the TRUE total across both sources (3 collections +
	// 1 blocked), not just the length of the (possibly capped) displayed list.
	assert.Equal(t, 3+1, resp.ExceptionsCount)

	// Cycle stepper has exactly 6 steps and reflects the counts above.
	require.Len(t, resp.CycleStepper, 6)
	stepByKey := map[string]ControlCenterCycleStep{}
	for _, s := range resp.CycleStepper {
		stepByKey[s.Key] = s
	}
	assert.True(t, stepByKey["invoices_issued"].Done)
	assert.False(t, stepByKey["funds_cleared"].Done) // InTransit.Count > 0
	assert.False(t, stepByKey["receipts_matched"].Done)
	assert.False(t, stepByKey["payables_prepared"].Done)
	assert.False(t, stepByKey["payables_paid"].Done) // Blocked.Count > 0
}

// TestGetControlCenter_ExpectedIncome_FromActiveLeases_RatePercentGuarded is
// Fix 2's core assertion: ExpectedIncome comes from
// KPIReader.SumActiveLeaseRentForPeriod (active-lease rent), not issued
// invoices, and reconciled_receipts.rate_percent is derived from it
// (reconciled/expected*100), guarded against a zero ExpectedIncome.
func TestGetControlCenter_ExpectedIncome_FromActiveLeases_RatePercentGuarded(t *testing.T) {
	t.Run("expected income from active leases; rate = reconciled/expected*100", func(t *testing.T) {
		reader := &fakeKPIReader{overview: &OverviewCounts{}, leaseRentAmount: 200000, leaseRentCurrency: "XOF"}
		svc := NewKPITrackerService(reader, &MockEventBus{}, NewMockCacheRepository(), nil)
		svc.SetFinancialViewChecker(&fakeFinancialViewChecker{allowed: true})
		svc.SetCollectionsKPIReader(&fakeCollectionsKPIReader{totals: CollectionsKPISummary{ReconciledAmount: 50000, ReconciledCount: 1, Currency: "XOF"}})

		resp, err := svc.GetControlCenter(context.Background(), domain.NewID(), domain.NewID(), time.Time{})
		require.NoError(t, err)

		assert.Equal(t, domain.Money{Amount: 200000, Currency: "XOF"}, resp.ExpectedIncome)
		assert.InDelta(t, 25.0, resp.ReconciledReceipts.RatePercent, 0.001) // 50000/200000*100
	})

	t.Run("zero expected income — rate_percent guarded to 0, no divide-by-zero", func(t *testing.T) {
		reader := &fakeKPIReader{overview: &OverviewCounts{}} // leaseRentAmount defaults to 0
		svc := NewKPITrackerService(reader, &MockEventBus{}, NewMockCacheRepository(), nil)
		svc.SetFinancialViewChecker(&fakeFinancialViewChecker{allowed: true})
		svc.SetCollectionsKPIReader(&fakeCollectionsKPIReader{totals: CollectionsKPISummary{ReconciledAmount: 50000, ReconciledCount: 1, Currency: "XOF"}})

		resp, err := svc.GetControlCenter(context.Background(), domain.NewID(), domain.NewID(), time.Time{})
		require.NoError(t, err)

		assert.Equal(t, domain.Money{Amount: 0, Currency: "XOF"}, resp.ExpectedIncome)
		assert.Equal(t, 0.0, resp.ReconciledReceipts.RatePercent)
	})
}

func TestGetControlCenter_AllClear_NoExceptions(t *testing.T) {
	reader := &fakeKPIReader{overview: &OverviewCounts{}}
	svc := NewKPITrackerService(reader, &MockEventBus{}, NewMockCacheRepository(), nil)
	svc.SetFinancialViewChecker(&fakeFinancialViewChecker{allowed: true})
	svc.SetCollectionsKPIReader(&fakeCollectionsKPIReader{totals: CollectionsKPISummary{Currency: "XOF"}})
	svc.SetDisbursementKPIReader(&fakeDisbursementKPIReader{summary: DisbursementKPISummary{Currency: "XOF"}})

	resp, err := svc.GetControlCenter(context.Background(), domain.NewID(), domain.NewID(), time.Time{})
	require.NoError(t, err)
	assert.Empty(t, resp.Exceptions)
	assert.Equal(t, 0, resp.ExceptionsCount)

	for _, s := range resp.CycleStepper {
		switch s.Key {
		case "invoices_issued", "receipts_received":
			// Both reflect whether anything happened yet this period (issued/
			// received), not whether a non-empty queue was cleared — with
			// every KPI at zero, "nothing has happened" correctly reports not
			// done, distinct from "the queue is empty".
			assert.False(t, s.Done, "step %s", s.Key)
		default:
			assert.True(t, s.Done, "step %s should be done when every queue is empty", s.Key)
		}
	}
}

func TestGetControlCenter_UnwiredPorts_DegradeToZero(t *testing.T) {
	reader := &fakeKPIReader{overview: &OverviewCounts{}}
	svc := NewKPITrackerService(reader, &MockEventBus{}, NewMockCacheRepository(), nil)
	svc.SetFinancialViewChecker(&fakeFinancialViewChecker{allowed: true})

	resp, err := svc.GetControlCenter(context.Background(), domain.NewID(), domain.NewID(), time.Time{})
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, ControlCenterMoneyKPI{Currency: "XOF"}, resp.AmountToPay)
	assert.Equal(t, ControlCenterMoneyKPI{Currency: "XOF"}, resp.FundsInTransit)
	assert.Empty(t, resp.Exceptions)
}

// ---------------------------------------------------------------------------
// Month navigation (?month=YYYY-MM)
// ---------------------------------------------------------------------------

func TestGetControlCenter_MonthNavigation(t *testing.T) {
	reader := &fakeKPIReader{overview: &OverviewCounts{}}

	t.Run("zero month — defaults to current month, month-to-date", func(t *testing.T) {
		svc := NewKPITrackerService(reader, &MockEventBus{}, NewMockCacheRepository(), nil)
		svc.SetFinancialViewChecker(&fakeFinancialViewChecker{allowed: true})
		collections := &fakeCollectionsKPIReader{totals: CollectionsKPISummary{Currency: "XOF"}}
		svc.SetCollectionsKPIReader(collections)

		resp, err := svc.GetControlCenter(context.Background(), domain.NewID(), domain.NewID(), time.Time{})
		require.NoError(t, err)

		assert.True(t, resp.IsCurrentMonth)
		now := time.Now().UTC()
		wantFrom := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
		assert.Equal(t, wantFrom, collections.lastPeriodFrom)
		// Month-to-date: periodTo is "now", not the end of the month.
		assert.True(t, collections.lastPeriodTo.Before(wantFrom.AddDate(0, 1, 0)))
		assert.True(t, collections.lastPeriodTo.After(wantFrom) || collections.lastPeriodTo.Equal(wantFrom))
		// PeriodMonth on the close checklist reflects the SAME resolved month.
		assert.Equal(t, now.Format("2006-01"), resp.MonthEndClose.PeriodMonth.Format("2006-01"))
	})

	t.Run("explicit past month — full-month window, is_current_month false", func(t *testing.T) {
		svc := NewKPITrackerService(reader, &MockEventBus{}, NewMockCacheRepository(), nil)
		svc.SetFinancialViewChecker(&fakeFinancialViewChecker{allowed: true})
		collections := &fakeCollectionsKPIReader{totals: CollectionsKPISummary{Currency: "XOF"}}
		svc.SetCollectionsKPIReader(collections)

		march := time.Date(2024, time.March, 1, 0, 0, 0, 0, time.UTC)
		resp, err := svc.GetControlCenter(context.Background(), domain.NewID(), domain.NewID(), march)
		require.NoError(t, err)

		assert.False(t, resp.IsCurrentMonth)
		assert.Equal(t, march, collections.lastPeriodFrom)
		// Full calendar month: periodTo is the last instant of March 2024.
		assert.Equal(t, time.Date(2024, time.April, 1, 0, 0, 0, 0, time.UTC).Add(-time.Nanosecond), collections.lastPeriodTo)
		assert.Equal(t, "2024-03", resp.MonthEndClose.PeriodMonth.Format("2006-01"))

		// As of Fix 1, FundsInTransit IS scoped to the requested period — the
		// wired fakeCollectionsKPIReader.totals is simply zero here, so this
		// only proves GetCollectionsKPIs' period args propagate (asserted
		// above via lastPeriodFrom/lastPeriodTo), not that FundsInTransit is
		// immune to month.
		assert.Equal(t, ControlCenterMoneyKPI{Currency: "XOF"}, resp.FundsInTransit)
	})
}

// ---------------------------------------------------------------------------
// Rich exceptions — nil-safety and cap
// ---------------------------------------------------------------------------

// TestGetControlCenter_MonthScoping_ThreadedIntoQueueBlocks is Fix 1's core
// assertion: funds_in_transit, amount_to_pay/payables, and exceptions are no
// longer "as of now" — every reader that backs them receives the SAME
// resolveControlCenterMonth-resolved [periodFrom, periodTo] window as
// reconciled_receipts/expected_income.
func TestGetControlCenter_MonthScoping_ThreadedIntoQueueBlocks(t *testing.T) {
	reader := &fakeKPIReader{overview: &OverviewCounts{}}
	svc := NewKPITrackerService(reader, &MockEventBus{}, NewMockCacheRepository(), nil)
	svc.SetFinancialViewChecker(&fakeFinancialViewChecker{allowed: true})

	collections := &fakeCollectionsKPIReader{totals: CollectionsKPISummary{Currency: "XOF"}}
	disbursements := &fakeDisbursementKPIReader{summary: DisbursementKPISummary{Currency: "XOF"}}
	svc.SetCollectionsKPIReader(collections)
	svc.SetDisbursementKPIReader(disbursements)

	march := time.Date(2024, time.March, 1, 0, 0, 0, 0, time.UTC)
	wantFrom, wantTo, isCurrent := resolveControlCenterMonth(march)
	require.False(t, isCurrent)

	_, err := svc.GetControlCenter(context.Background(), domain.NewID(), domain.NewID(), march)
	require.NoError(t, err)

	assert.Equal(t, wantFrom, collections.lastPeriodFrom)
	assert.Equal(t, wantTo, collections.lastPeriodTo)
	assert.Equal(t, wantFrom, collections.lastExceptionsPeriodFrom)
	assert.Equal(t, wantTo, collections.lastExceptionsPeriodTo)
	assert.Equal(t, wantFrom, disbursements.lastKPIPeriodFrom)
	assert.Equal(t, wantTo, disbursements.lastKPIPeriodTo)
	assert.Equal(t, wantFrom, disbursements.lastBlockedPeriodFrom)
	assert.Equal(t, wantTo, disbursements.lastBlockedPeriodTo)
}

func TestGetControlCenter_Exceptions_SourceErrors_DegradeIndependently(t *testing.T) {
	reader := &fakeKPIReader{overview: &OverviewCounts{}}
	svc := NewKPITrackerService(reader, &MockEventBus{}, NewMockCacheRepository(), nil)
	svc.SetFinancialViewChecker(&fakeFinancialViewChecker{allowed: true})

	svc.SetCollectionsKPIReader(&fakeCollectionsKPIReader{exceptionErr: assert.AnError})
	svc.SetDisbursementKPIReader(&fakeDisbursementKPIReader{
		blockedItems: []ControlCenterExceptionItem{
			{Type: "supplier_invoice", Amount: 1000, Currency: "XOF", Responsible: "Acme Supplies", OccurredAt: time.Now().UTC()},
		},
		blockedTotal: 1,
	})

	resp, err := svc.GetControlCenter(context.Background(), domain.NewID(), domain.NewID(), time.Time{})
	require.NoError(t, err)
	// The failing collections source contributes nothing; the working
	// disbursements source still surfaces its row — one bad source never
	// fails the whole aggregation.
	require.Len(t, resp.Exceptions, 1)
	assert.Equal(t, "supplier_invoice", resp.Exceptions[0].Type)
	assert.Equal(t, 1, resp.ExceptionsCount)
}

func TestGetControlCenter_Exceptions_CappedAtTen(t *testing.T) {
	reader := &fakeKPIReader{overview: &OverviewCounts{}}
	svc := NewKPITrackerService(reader, &MockEventBus{}, NewMockCacheRepository(), nil)
	svc.SetFinancialViewChecker(&fakeFinancialViewChecker{allowed: true})

	items := make([]ControlCenterExceptionItem, 0, 15)
	for i := 0; i < 15; i++ {
		items = append(items, ControlCenterExceptionItem{
			Type: "receipt", Amount: 100, Currency: "XOF",
			OccurredAt: time.Now().UTC().Add(-time.Duration(i) * time.Hour),
		})
	}
	svc.SetCollectionsKPIReader(&fakeCollectionsKPIReader{exceptionItems: items, exceptionTotal: 15})

	resp, err := svc.GetControlCenter(context.Background(), domain.NewID(), domain.NewID(), time.Time{})
	require.NoError(t, err)
	// Displayed list is capped...
	assert.Len(t, resp.Exceptions, controlCenterExceptionsCap)
	// ...but the TRUE total is reported uncapped.
	assert.Equal(t, 15, resp.ExceptionsCount)
}
