package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// fixedInvoiceSummary is an invoice summary reader that returns preset figures
// and records the date boundaries it was called with.
type fixedInvoiceSummary struct {
	calledFrom time.Time
	calledTo   time.Time
	figures    LeaseInvoiceSummaryFigures
	err        error
}

func (r *fixedInvoiceSummary) SummaryForLease(_ context.Context, _, _ domain.ID, from, to, _ time.Time) (LeaseInvoiceSummaryFigures, error) {
	r.calledFrom = from
	r.calledTo = to
	return r.figures, r.err
}

// stubLeaseRepo provides a controllable GetByIDWithTenant for date-default tests.
type stubLeaseRepo struct {
	MockLeaseRepository
	lease *rentalDomain.Lease
}

func (r *stubLeaseRepo) GetByIDWithTenant(_ context.Context, _, _ domain.ID) (*rentalDomain.Lease, error) {
	if r.lease == nil {
		return nil, ErrLeaseNotFound
	}
	return r.lease, nil
}

// buildSummaryService creates a minimal LeaseService wired to the given readers.
func buildSummaryService(leaseRepo rentalDomain.LeaseRepository, summary *fixedInvoiceSummary) *LeaseService {
	return NewLeaseService(leaseRepo, nil, nil, nil, nil).WithInvoiceSummaryReader(summary)
}

// summaryLease is a lease the stub repository returns.
func summaryLease() *stubLeaseRepo {
	l := &rentalDomain.Lease{StartDate: time.Date(2024, 6, 15, 0, 0, 0, 0, time.UTC)}
	l.MonthlyRent = domain.Money{Currency: "XOF"}
	return &stubLeaseRepo{lease: l}
}

// ---- Tests ------------------------------------------------------------------

// TestGetLeasePaymentSummary_ExplicitDates verifies that the supplied from/to
// strings are parsed and forwarded as the correct time.Time boundaries.
func TestGetLeasePaymentSummary_ExplicitDates(t *testing.T) {
	payRepo := &fixedInvoiceSummary{}
	svc := buildSummaryService(summaryLease(), payRepo)

	_, err := svc.GetLeasePaymentSummary(
		context.Background(),
		domain.NewID(), domain.NewID(),
		"2025-01-01", "2025-12-31",
	)
	require.NoError(t, err)

	assert.Equal(t, "2025-01-01", payRepo.calledFrom.Format("2006-01-02"))
	assert.Equal(t, "2025-12-31", payRepo.calledTo.Format("2006-01-02"))
}

// TestGetLeasePaymentSummary_DefaultFrom verifies that an empty "from" falls
// back to the lease start date.
func TestGetLeasePaymentSummary_DefaultFrom(t *testing.T) {
	startDate := time.Date(2024, 6, 15, 0, 0, 0, 0, time.UTC)
	leaseID := domain.NewID()
	tenantID := domain.NewID()

	leaseStub := &rentalDomain.Lease{}
	leaseStub.ID = leaseID
	leaseStub.StartDate = startDate

	payRepo := &fixedInvoiceSummary{}
	leaseRepo := &stubLeaseRepo{lease: leaseStub}
	svc := buildSummaryService(leaseRepo, payRepo)

	_, err := svc.GetLeasePaymentSummary(context.Background(), leaseID, tenantID, "", "2025-12-31")
	require.NoError(t, err)

	assert.Equal(t, "2024-06-15", payRepo.calledFrom.Format("2006-01-02"))
	assert.Equal(t, "2025-12-31", payRepo.calledTo.Format("2006-01-02"))
}

// TestGetLeasePaymentSummary_DefaultTo verifies that an empty "to" defaults to today.
func TestGetLeasePaymentSummary_DefaultTo(t *testing.T) {
	payRepo := &fixedInvoiceSummary{}
	svc := buildSummaryService(summaryLease(), payRepo)

	_, err := svc.GetLeasePaymentSummary(
		context.Background(),
		domain.NewID(), domain.NewID(),
		"2025-01-01", "",
	)
	require.NoError(t, err)

	today := time.Now().UTC().Format("2006-01-02")
	assert.Equal(t, today, payRepo.calledTo.Format("2006-01-02"))
}

// TestGetLeasePaymentSummary_FromAfterTo verifies that a from date after to
// returns an error without calling the payment repository.
func TestGetLeasePaymentSummary_FromAfterTo(t *testing.T) {
	payRepo := &fixedInvoiceSummary{}
	svc := buildSummaryService(summaryLease(), payRepo)

	_, err := svc.GetLeasePaymentSummary(
		context.Background(),
		domain.NewID(), domain.NewID(),
		"2025-12-31", "2025-01-01",
	)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "from")
}

// TestGetLeasePaymentSummary_InvalidFromDate verifies that a malformed from string
// returns a parse error.
func TestGetLeasePaymentSummary_InvalidFromDate(t *testing.T) {
	payRepo := &fixedInvoiceSummary{}
	svc := buildSummaryService(summaryLease(), payRepo)

	_, err := svc.GetLeasePaymentSummary(
		context.Background(),
		domain.NewID(), domain.NewID(),
		"not-a-date", "2025-12-31",
	)
	assert.Error(t, err)
}

// TestGetLeasePaymentSummary_InvalidToDate verifies that a malformed to string
// returns a parse error.
func TestGetLeasePaymentSummary_InvalidToDate(t *testing.T) {
	payRepo := &fixedInvoiceSummary{}
	svc := buildSummaryService(summaryLease(), payRepo)

	_, err := svc.GetLeasePaymentSummary(
		context.Background(),
		domain.NewID(), domain.NewID(),
		"2025-01-01", "bad-date",
	)
	assert.Error(t, err)
}

// TestGetLeasePaymentSummary_ReturnsSummaryFields verifies the invoice figures
// map onto the summary fields.
func TestGetLeasePaymentSummary_ReturnsSummaryFields(t *testing.T) {
	payRepo := &fixedInvoiceSummary{figures: LeaseInvoiceSummaryFigures{
		Billed: 4320000, Collected: 3600000, BilledToDate: 4320000, CollectedToDate: 3600000,
		ArrearsDue: 720000, ScheduledAhead: 15000, Expected: 12, Received: 10, Overdue: 2,
	}}
	svc := buildSummaryService(summaryLease(), payRepo)

	got, err := svc.GetLeasePaymentSummary(context.Background(), domain.NewID(), domain.NewID(), "2025-01-01", "2025-12-31")
	require.NoError(t, err)
	require.NotNil(t, got)

	assert.InDelta(t, 4320000.0, got.TotalDue, 0.001)
	assert.InDelta(t, 3600000.0, got.TotalPaid, 0.001)
	assert.InDelta(t, 720000.0, got.TotalArrears, 0.001)
	assert.InDelta(t, 735000.0, got.TotalOutstanding, 0.001)
	assert.InDelta(t, 83.33, got.CollectionRate, 0.01)
	assert.Equal(t, 12, got.PaymentsExpected)
	assert.Equal(t, 10, got.PaymentsReceived)
	assert.Equal(t, 2, got.PaymentsOverdue)
	assert.Equal(t, "XOF", got.Currency)
	assert.Equal(t, "2025-01-01", got.Period.From)
}

// TestGetLeasePaymentSummary_ReaderError is returned, never answered with zeros.
func TestGetLeasePaymentSummary_ReaderError(t *testing.T) {
	payRepo := &fixedInvoiceSummary{err: assert.AnError}
	svc := buildSummaryService(summaryLease(), payRepo)

	_, err := svc.GetLeasePaymentSummary(context.Background(), domain.NewID(), domain.NewID(), "2025-01-01", "2025-12-31")
	require.ErrorIs(t, err, assert.AnError)
}

// A lease that starts in the future has no figures yet: the summary is returned, not
// refused because "to" (today) is before the start date.
func TestGetLeasePaymentSummary_LeaseNotStarted(t *testing.T) {
	start := time.Now().UTC().AddDate(0, 3, 0)
	l := &rentalDomain.Lease{StartDate: start}
	l.MonthlyRent = domain.Money{Currency: "XOF"}
	payRepo := &fixedInvoiceSummary{}
	svc := buildSummaryService(&stubLeaseRepo{lease: l}, payRepo)

	summary, err := svc.GetLeasePaymentSummary(context.Background(), domain.NewID(), domain.NewID(), "", "")
	require.NoError(t, err)
	require.NotNil(t, summary)
	assert.Equal(t, start.Format("2006-01-02"), payRepo.calledFrom.Format("2006-01-02"))
	assert.Equal(t, start.Format("2006-01-02"), payRepo.calledTo.Format("2006-01-02"))
	assert.Zero(t, summary.TotalDue)
}

// An explicit range the wrong way round is the caller's mistake: a typed error (400).
func TestGetLeasePaymentSummary_ExplicitRangeReversed(t *testing.T) {
	svc := buildSummaryService(summaryLease(), &fixedInvoiceSummary{})
	_, err := svc.GetLeasePaymentSummary(context.Background(), domain.NewID(), domain.NewID(), "2025-12-31", "2025-01-01")
	assert.ErrorIs(t, err, ErrInvalidSummaryRange)
}
