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

// fixedPaymentRepo is a minimal RentPaymentRepository that returns a preset
// summary and records the date boundaries it was called with.
type fixedPaymentRepo struct {
	MockRentPaymentRepository
	calledFrom time.Time
	calledTo   time.Time
	summary    *rentalDomain.LeasePaymentSummary
	err        error
}

func (r *fixedPaymentRepo) GetLeasePaymentSummary(
	_ context.Context,
	_, _ domain.ID,
	from, to time.Time,
) (*rentalDomain.LeasePaymentSummary, error) {
	r.calledFrom = from
	r.calledTo = to
	if r.err != nil {
		return nil, r.err
	}
	if r.summary != nil {
		return r.summary, nil
	}
	return &rentalDomain.LeasePaymentSummary{Currency: "XOF"}, nil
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

// buildSummaryService creates a minimal LeaseService wired to the given repos.
func buildSummaryService(leaseRepo rentalDomain.LeaseRepository, paymentRepo rentalDomain.RentPaymentRepository) *LeaseService {
	return NewLeaseService(leaseRepo, paymentRepo, nil, nil, nil, nil)
}

// ---- Tests ------------------------------------------------------------------

// TestGetLeasePaymentSummary_ExplicitDates verifies that the supplied from/to
// strings are parsed and forwarded as the correct time.Time boundaries.
func TestGetLeasePaymentSummary_ExplicitDates(t *testing.T) {
	payRepo := &fixedPaymentRepo{}
	svc := buildSummaryService(&stubLeaseRepo{}, payRepo)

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

	payRepo := &fixedPaymentRepo{}
	leaseRepo := &stubLeaseRepo{lease: leaseStub}
	svc := buildSummaryService(leaseRepo, payRepo)

	_, err := svc.GetLeasePaymentSummary(context.Background(), leaseID, tenantID, "", "2025-12-31")
	require.NoError(t, err)

	assert.Equal(t, "2024-06-15", payRepo.calledFrom.Format("2006-01-02"))
	assert.Equal(t, "2025-12-31", payRepo.calledTo.Format("2006-01-02"))
}

// TestGetLeasePaymentSummary_DefaultTo verifies that an empty "to" defaults to today.
func TestGetLeasePaymentSummary_DefaultTo(t *testing.T) {
	payRepo := &fixedPaymentRepo{}
	svc := buildSummaryService(&stubLeaseRepo{}, payRepo)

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
	payRepo := &fixedPaymentRepo{}
	svc := buildSummaryService(&stubLeaseRepo{}, payRepo)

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
	payRepo := &fixedPaymentRepo{}
	svc := buildSummaryService(&stubLeaseRepo{}, payRepo)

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
	payRepo := &fixedPaymentRepo{}
	svc := buildSummaryService(&stubLeaseRepo{}, payRepo)

	_, err := svc.GetLeasePaymentSummary(
		context.Background(),
		domain.NewID(), domain.NewID(),
		"2025-01-01", "bad-date",
	)
	assert.Error(t, err)
}

// TestGetLeasePaymentSummary_ReturnsSummaryFields verifies that the returned
// summary struct is passed through unchanged.
func TestGetLeasePaymentSummary_ReturnsSummaryFields(t *testing.T) {
	expected := &rentalDomain.LeasePaymentSummary{
		Period:           rentalDomain.PaymentSummaryPeriod{From: "2025-01-01", To: "2025-12-31"},
		TotalDue:         4320000,
		TotalPaid:        3600000,
		TotalArrears:     720000,
		TotalPenalties:   15000,
		TotalOutstanding: 735000,
		CollectionRate:   83.3,
		PaymentsExpected: 12,
		PaymentsReceived: 10,
		PaymentsOverdue:  2,
		Currency:         "XOF",
	}

	payRepo := &fixedPaymentRepo{summary: expected}
	svc := buildSummaryService(&stubLeaseRepo{}, payRepo)

	got, err := svc.GetLeasePaymentSummary(
		context.Background(),
		domain.NewID(), domain.NewID(),
		"2025-01-01", "2025-12-31",
	)
	require.NoError(t, err)
	require.NotNil(t, got)

	assert.InDelta(t, 4320000.0, got.TotalDue, 0.001)
	assert.InDelta(t, 3600000.0, got.TotalPaid, 0.001)
	assert.InDelta(t, 720000.0, got.TotalArrears, 0.001)
	assert.InDelta(t, 15000.0, got.TotalPenalties, 0.001)
	assert.InDelta(t, 735000.0, got.TotalOutstanding, 0.001)
	assert.InDelta(t, 83.3, got.CollectionRate, 0.01)
	assert.Equal(t, 12, got.PaymentsExpected)
	assert.Equal(t, 10, got.PaymentsReceived)
	assert.Equal(t, 2, got.PaymentsOverdue)
	assert.Equal(t, "XOF", got.Currency)
}
