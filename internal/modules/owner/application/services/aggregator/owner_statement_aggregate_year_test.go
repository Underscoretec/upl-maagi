package aggregator

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ownerDomain "maagi/internal/modules/owner/domain"
	propertyDomain "maagi/internal/modules/property/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// AggregateYear — single-pass annual aggregation
//
// The behaviour-neutrality guarantee: AggregateYear(year)[m-1] must be
// field-for-field equal to Aggregate(monthPeriod(m)) for every month. These
// tests are the safety net for the fetch-once refactor; the perf win is only
// acceptable if the figures are identical.
// ---------------------------------------------------------------------------

// assertYearMatchesPerMonth builds snaps via AggregateYear and asserts each month
// equals the single-period Aggregate for the same month.
func assertYearMatchesPerMonth(t *testing.T, agg OwnerStatementAggregator, tenantID, ownerID sharedDomain.ID, year int, opts AggregateOptions) {
	t.Helper()
	annual, ok := agg.(AnnualOwnerStatementAggregator)
	require.True(t, ok, "aggregator must implement AnnualOwnerStatementAggregator")

	snaps, err := annual.AggregateYear(context.Background(), tenantID, ownerID, year, opts)
	require.NoError(t, err)
	require.Len(t, snaps, 12)

	for m := time.Month(1); m <= time.Month(12); m++ {
		want, err := agg.Aggregate(context.Background(), tenantID, ownerID, monthPeriod(year, m), opts)
		require.NoError(t, err)
		assert.Equalf(t, want, snaps[int(m)-1],
			"AggregateYear month %02d must equal per-month Aggregate", int(m))
	}
}

// TestAggregateYear_EquivalentToPerMonth_ScheduleMode exercises the schedule-mode
// path (arrears carry-forward, in-period partial/overdue, pending-clearance) and
// asserts year == 12× per-month.
func TestAggregateYear_EquivalentToPerMonth_ScheduleMode(t *testing.T) {
	f := newAggFixture()

	// Pre-period arrears (overdue, due before the year) + in-period activity across
	// several months + a pending-clearance cheque (→ ScheduledRecovery).
	pending := newAggPayment(t, f, time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), 400_000, 0, rentalDomain.PaymentStatusPending)
	pending.ClearanceStatus = rentalDomain.ClearanceStatusPending
	pending.PendingAmount = 400_000
	pending.PendingPaymentMethod = "cheque"

	payments := []*rentalDomain.RentPayment{
		newAggPayment(t, f, time.Date(2025, 11, 1, 0, 0, 0, 0, time.UTC), 400_000, 0, rentalDomain.PaymentStatusOverdue), // prior-year arrears
		newAggPayment(t, f, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), 400_000, 400_000, rentalDomain.PaymentStatusPaid),
		newAggPayment(t, f, time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), 400_000, 200_000, rentalDomain.PaymentStatusPartial),
		pending,
		newAggPayment(t, f, time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC), 400_000, 500_000, rentalDomain.PaymentStatusOverpaid),
	}

	agg := f.buildAggregator(payments)
	assertYearMatchesPerMonth(t, agg, f.tenantID, f.ownerID, 2026, AggregateOptions{})
}

// TestAggregateYear_EquivalentToPerMonth_InvoiceMode_PerPeriodFallback exercises
// the invoice-mode path using a reader WITHOUT the batched capability, so
// AggregateYear falls back to 12 per-month reads.
func TestAggregateYear_EquivalentToPerMonth_InvoiceMode_PerPeriodFallback(t *testing.T) {
	f := newAggFixture()
	agg := buildInvoiceAggregator(f, &fakeInvoiceReaderPerPeriod{})
	assertYearMatchesPerMonth(t, agg, f.tenantID, f.ownerID, 2026, AggregateOptions{})
}

// TestAggregateYear_EquivalentToPerMonth_InvoiceMode_Batched exercises the
// invoice-mode path with a reader that implements BatchedOwnerStatementInvoiceReader.
func TestAggregateYear_EquivalentToPerMonth_InvoiceMode_Batched(t *testing.T) {
	f := newAggFixture()
	agg := buildInvoiceAggregator(f, &fakeInvoiceReaderBatched{})
	assertYearMatchesPerMonth(t, agg, f.tenantID, f.ownerID, 2026, AggregateOptions{})
}

// TestAggregateYear_UsesBatchedReaderOnce proves the batched reader collapses the
// per-lease invoice fan-out to one call per lease (not 12).
func TestAggregateYear_UsesBatchedReaderOnce(t *testing.T) {
	f := newAggFixture()
	reader := &fakeInvoiceReaderBatched{}
	agg := buildInvoiceAggregator(f, reader)

	annual := agg.(AnnualOwnerStatementAggregator)
	_, err := annual.AggregateYear(context.Background(), f.tenantID, f.ownerID, 2026, AggregateOptions{})
	require.NoError(t, err)

	assert.Equal(t, 1, reader.batchCalls, "one batched read per invoice-mode lease")
	assert.Equal(t, 0, reader.perPeriodCalls, "no per-month reads when batching is available")
}

// TestAggregateYear_FetchesOwnerContextOnce proves the period-independent data is
// fetched once, not 12× — the core of the perf fix.
func TestAggregateYear_FetchesOwnerContextOnce(t *testing.T) {
	f := newAggFixture()

	ownerCode := "P-AGG"
	owner := &ownerDomain.Owner{
		ID: f.ownerID, TenantID: f.tenantID, FirstName: "Test", LastName: "Owner",
		Email: "owner@example.com", OwnerCode: &ownerCode, DefaultCommissionValue: 10.0,
	}
	property := &propertyDomain.Property{
		AggregateRoot:  sharedDomain.NewAggregateRoot(f.propertyID, f.tenantID, sharedDomain.NewID()),
		Title:          "Villa Test",
		PropertyStatus: propertyDomain.PropertyStatusAvailable,
	}
	lease := &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(f.leaseID, f.tenantID, sharedDomain.NewID()),
		PropertyID:    f.propertyID,
		RenterID:      &f.renterID,
		MonthlyRent:   sharedDomain.Money{Amount: f.monthlyRent, Currency: "XOF"},
		Status:        rentalDomain.LeaseStatusActive,
	}
	rf, rl := "Jane", "Tester"
	renter := &rentalDomain.Renter{
		AggregateRoot: sharedDomain.NewAggregateRoot(f.renterID, f.tenantID, sharedDomain.NewID()),
		FirstName:     &rf, LastName: &rl,
	}

	ownerRepo := &countingOwnerRepo{mockAggOwnerRepository: &mockAggOwnerRepository{owners: map[string]*ownerDomain.Owner{f.ownerID.String(): owner}}}
	leaseRepo := &countingLeaseRepo{mockAggLeaseRepository: &mockAggLeaseRepository{leases: map[string][]*rentalDomain.Lease{f.propertyID.String(): {lease}}}}

	agg := NewOwnerStatementAggregator(
		ownerRepo,
		&mockAggPropertyRepository{properties: map[string][]*propertyDomain.Property{f.ownerID.String(): {property}}},
		leaseRepo,
		&mockAggRenterProfileRepository{renters: map[string]*rentalDomain.Renter{f.renterID.String(): renter}},
		&mockAggRentPaymentRepository{payments: map[string][]*rentalDomain.RentPayment{f.leaseID.String(): {}}},
		nil,
		&mockAggLogger{},
	)

	annual := agg.(AnnualOwnerStatementAggregator)
	_, err := annual.AggregateYear(context.Background(), f.tenantID, f.ownerID, 2026, AggregateOptions{})
	require.NoError(t, err)

	assert.Equal(t, 1, ownerRepo.getByIDCalls, "owner fetched once for the whole year, not per month")
	assert.Equal(t, 1, leaseRepo.findByPropertyCalls, "leases fetched once per property, not per month")
}

// ---------------------------------------------------------------------------
// Test doubles
// ---------------------------------------------------------------------------

// buildInvoiceAggregator constructs an invoice-mode single-lease aggregator with
// the given invoice reader wired.
func buildInvoiceAggregator(f aggFixture, reader OwnerStatementInvoiceReader) OwnerStatementAggregator {
	ownerCode := "P-AGG"
	owner := &ownerDomain.Owner{
		ID: f.ownerID, TenantID: f.tenantID, FirstName: "Test", LastName: "Owner",
		Email: "owner@example.com", OwnerCode: &ownerCode, DefaultCommissionValue: 10.0,
	}
	property := &propertyDomain.Property{
		AggregateRoot:  sharedDomain.NewAggregateRoot(f.propertyID, f.tenantID, sharedDomain.NewID()),
		Title:          "Villa Test",
		City:           "Abidjan",
		Neighborhood:   "Cocody",
		PropertyStatus: propertyDomain.PropertyStatusAvailable,
	}
	lease := &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(f.leaseID, f.tenantID, sharedDomain.NewID()),
		PropertyID:    f.propertyID,
		RenterID:      &f.renterID,
		MonthlyRent:   sharedDomain.Money{Amount: 200_000, Currency: "XOF"},
		Status:        rentalDomain.LeaseStatusActive,
		BillingMode:   rentalDomain.BillingModeInvoice,
	}
	rf, rl := "Jane", "Tester"
	renter := &rentalDomain.Renter{
		AggregateRoot: sharedDomain.NewAggregateRoot(f.renterID, f.tenantID, sharedDomain.NewID()),
		FirstName:     &rf, LastName: &rl,
	}
	agg := NewOwnerStatementAggregator(
		&mockAggOwnerRepository{owners: map[string]*ownerDomain.Owner{f.ownerID.String(): owner}},
		&mockAggPropertyRepository{properties: map[string][]*propertyDomain.Property{f.ownerID.String(): {property}}},
		&mockAggLeaseRepository{leases: map[string][]*rentalDomain.Lease{f.propertyID.String(): {lease}}},
		&mockAggRenterProfileRepository{renters: map[string]*rentalDomain.Renter{f.renterID.String(): renter}},
		&mockAggRentPaymentRepository{payments: map[string][]*rentalDomain.RentPayment{f.leaseID.String(): {}}},
		nil,
		&mockAggLogger{},
	)
	agg.(OwnerStatementInvoiceReaderSetter).WithInvoiceReader(reader)
	return agg
}

// invoiceFigForMonth is a deterministic, month-varying figure set so the
// equivalence tests exercise real per-month variation (not a constant).
func invoiceFigForMonth(m int) MonthlyLeaseFigures {
	return MonthlyLeaseFigures{
		Arrears:                 int64(m) * 1_000,
		RentDue:                 200_000,
		Recovered:               int64(m) * 10_000,
		CommissionableRecovered: int64(m) * 10_000,
		Unpaid:                  int64(12-m) * 5_000,
	}
}

// fakeInvoiceReaderPerPeriod implements ONLY OwnerStatementFiguresForLease, so
// AggregateYear falls back to 12 per-month reads.
type fakeInvoiceReaderPerPeriod struct{ perPeriodCalls int }

func (r *fakeInvoiceReaderPerPeriod) OwnerStatementFiguresForLease(_ context.Context, _, _ sharedDomain.ID, periodStart, _ time.Time) (MonthlyLeaseFigures, error) {
	r.perPeriodCalls++
	return invoiceFigForMonth(int(periodStart.Month())), nil
}

// fakeInvoiceReaderBatched implements both the per-period and batched capabilities
// with consistent figures, so AggregateYear uses the batched path.
type fakeInvoiceReaderBatched struct {
	perPeriodCalls int
	batchCalls     int
}

func (r *fakeInvoiceReaderBatched) OwnerStatementFiguresForLease(_ context.Context, _, _ sharedDomain.ID, periodStart, _ time.Time) (MonthlyLeaseFigures, error) {
	r.perPeriodCalls++
	return invoiceFigForMonth(int(periodStart.Month())), nil
}

func (r *fakeInvoiceReaderBatched) OwnerStatementFiguresForLeaseMonths(_ context.Context, _, _ sharedDomain.ID, _ int) ([12]MonthlyLeaseFigures, error) {
	r.batchCalls++
	var out [12]MonthlyLeaseFigures
	for m := 1; m <= 12; m++ {
		out[m-1] = invoiceFigForMonth(m)
	}
	return out, nil
}

// countingOwnerRepo counts GetByID calls (embeds the shared mock for the rest).
type countingOwnerRepo struct {
	*mockAggOwnerRepository
	getByIDCalls int
}

func (c *countingOwnerRepo) GetByID(ctx context.Context, tenantID, ownerID sharedDomain.ID) (*ownerDomain.Owner, error) {
	c.getByIDCalls++
	return c.mockAggOwnerRepository.GetByID(ctx, tenantID, ownerID)
}

// countingLeaseRepo counts FindByProperty calls.
type countingLeaseRepo struct {
	*mockAggLeaseRepository
	findByPropertyCalls int
}

func (c *countingLeaseRepo) FindByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	c.findByPropertyCalls++
	return c.mockAggLeaseRepository.FindByProperty(ctx, propertyID, tenantID)
}
