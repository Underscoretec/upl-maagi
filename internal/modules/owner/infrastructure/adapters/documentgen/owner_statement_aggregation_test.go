package documentgen

// Aggregation matrix tests for OwnerStatementAssembler — pins the per-payment
// rules introduced when fixing the partial-payment / overpayment bug.
//
// Bug (the recurring one users keep hitting):
//   - July rent due 400 000, renter paid 200 000, Status = Partial.
//     PDF showed MONTANT RECOUVRÉ = 0 and Total loyers encaissés = 0.
//   - April rent due 400 000, renter paid 800 000, Status = Overpaid.
//     PDF showed 0 again.
//
// Root cause (assembler.go:415 before fix): the loop counted only
// `payment.Status == PaymentStatusPaid`. Partial and Overpaid were silently
// dropped even though real cash had been received.
//
// These tests pin the corrected matrix:
//   Paid     → AmountPaid recovered, monthsRecovered++
//   Overpaid → AmountPaid recovered, monthsRecovered++
//   Partial  → AmountPaid recovered, monthsRecovered NOT incremented
//   Other    → not recovered

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/documents/application/services"
	ownerDomain "maagi/internal/modules/owner/domain"
	propertyDomain "maagi/internal/modules/property/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// aggregationFixture builds a single-property / single-lease / single-renter
// fixture so each test only varies the payment slice.
type aggregationFixture struct {
	tenantID    sharedDomain.ID
	ownerID     sharedDomain.ID
	propertyID  sharedDomain.ID
	leaseID     sharedDomain.ID
	renterID    sharedDomain.ID
	monthlyRent int64
}

func newAggregationFixture() aggregationFixture {
	return aggregationFixture{
		tenantID:    sharedDomain.NewID(),
		ownerID:     sharedDomain.NewID(),
		propertyID:  sharedDomain.NewID(),
		leaseID:     sharedDomain.NewID(),
		renterID:    sharedDomain.NewID(),
		monthlyRent: 400_000, // matches the user's repro
	}
}

func (f aggregationFixture) buildAssembler(payments []*rentalDomain.RentPayment) *OwnerStatementAssembler {
	ownerCode := "P-AGG"
	owner := &ownerDomain.Owner{
		ID:                     f.ownerID,
		TenantID:               f.tenantID,
		FirstName:              "Test",
		LastName:               "Owner",
		Email:                  "owner@example.com",
		Phone:                  "+225 0102030405",
		OwnerCode:              &ownerCode,
		DefaultCommissionValue: 10.0,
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
		MonthlyRent:   sharedDomain.Money{Amount: f.monthlyRent, Currency: "XOF"},
		Status:        rentalDomain.LeaseStatusActive,
	}
	renterFirst := "Jane"
	renterLast := "Tester"
	renter := &rentalDomain.Renter{
		AggregateRoot: sharedDomain.NewAggregateRoot(f.renterID, f.tenantID, sharedDomain.NewID()),
		FirstName:     &renterFirst,
		LastName:      &renterLast,
	}
	return NewOwnerStatementAssembler(
		&mockOwnerStatementOwnerRepository{owners: map[string]*ownerDomain.Owner{f.ownerID.String(): owner}},
		&mockOwnerStatementFinancialRepository{
			balances: map[string]*ownerDomain.OwnerBalance{
				f.ownerID.String(): {OwnerID: f.ownerID, CurrentBalance: 0, Currency: "XOF"},
			},
			expenses: map[string][]ownerDomain.OwnerExpense{},
		},
		&mockOwnerStatementPropertyRepository{
			properties: map[string][]*propertyDomain.Property{f.ownerID.String(): {property}},
		},
		&mockOwnerStatementLeaseRepository{
			leases: map[string][]*rentalDomain.Lease{f.propertyID.String(): {lease}},
		},
		&mockOwnerStatementRenterProfileRepository{
			renters: map[string]*rentalDomain.Renter{f.renterID.String(): renter},
		},
		&mockOwnerStatementRentPaymentRepository{
			payments: map[string][]*rentalDomain.RentPayment{f.leaseID.String(): payments},
		},
		&mockOwnerStatementLogger{},
	)
}

func (f aggregationFixture) assemble(t *testing.T, payments []*rentalDomain.RentPayment, period string) map[string]interface{} {
	t.Helper()
	asm := f.buildAssembler(payments)
	ref := services.EntityRef{EntityType: "owner", EntityID: f.ownerID}
	data, err := asm.AssembleData(context.Background(), ref, f.tenantID, map[string]interface{}{"period": period})
	require.NoError(t, err)
	require.NotNil(t, data)
	return data
}

func newPayment(t *testing.T, fixture aggregationFixture, dueDate time.Time, amountDue, amountPaid int64, status rentalDomain.PaymentStatus) *rentalDomain.RentPayment {
	t.Helper()
	paidDate := dueDate.AddDate(0, 0, 1)
	return &rentalDomain.RentPayment{
		AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), fixture.tenantID, sharedDomain.NewID()),
		LeaseID:       fixture.leaseID,
		AmountDue:     sharedDomain.Money{Amount: amountDue, Currency: "XOF"},
		AmountPaid:    sharedDomain.Money{Amount: amountPaid, Currency: "XOF"},
		DueDate:       dueDate,
		PaidDate:      &paidDate,
		Status:        status,
	}
}

// firstTenant returns the (single) tenant row from the assembled data's first site.
func firstTenant(t *testing.T, data map[string]interface{}) map[string]interface{} {
	t.Helper()
	sites := data["sites"].([]map[string]interface{})
	require.Len(t, sites, 1)
	tenants := sites[0]["tenants"].([]map[string]interface{})
	require.Len(t, tenants, 1)
	return tenants[0]
}

// ---------------------------------------------------------------------------
// Single-status regression matrix
// ---------------------------------------------------------------------------

// REGRESSION: this was the exact scenario the user reported — July rent due
// 400 000, renter paid 200 000 by cheque, Status set to Partial. PDF showed
// MONTANT RECOUVRÉ=0 / Total=0. Must now report the cash that came in.
func TestAggregation_PartialPayment_IsRecovered(t *testing.T) {
	f := newAggregationFixture()
	due := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	payments := []*rentalDomain.RentPayment{
		newPayment(t, f, due, 400_000, 200_000, rentalDomain.PaymentStatusPartial),
	}

	data := f.assemble(t, payments, "2026-07")
	tenant := firstTenant(t, data)

	assert.Equal(t, int64(200_000), tenant["amountRecovered"],
		"partial payment must contribute its AmountPaid to MONTANT RECOUVRÉ")
	assert.Equal(t, "Acpte Juil-2026", tenant["monthsRecovered"],
		"partial payment shows the billing month with the 'Acpte' (Acompte) "+
			"prefix per the canonical template — see "+
			"docs/proposals/agency/templates/source/releve_proprietaire.pdf")
	assert.Equal(t, int64(200_000), tenant["unpaidAmount"],
		"unpaid for the row = remaining balance = 200 000")
	assert.Equal(t, int64(200_000), data["totalRentsCollected"],
		"site-level Total loyers encaissés must include the partial cash")
}

// REGRESSION: same root cause as Partial — Overpaid was also silently dropped.
// April 400 000 due, paid 800 000 (cheque covering 2 months upfront).
func TestAggregation_OverpaidPayment_IsRecovered(t *testing.T) {
	f := newAggregationFixture()
	due := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	payments := []*rentalDomain.RentPayment{
		newPayment(t, f, due, 400_000, 800_000, rentalDomain.PaymentStatusOverpaid),
	}

	data := f.assemble(t, payments, "2026-04")
	tenant := firstTenant(t, data)

	assert.Equal(t, int64(800_000), tenant["amountRecovered"],
		"overpaid: full cash received counts toward MONTANT RECOUVRÉ "+
			"(matches the lease-list collected aggregator)")
	assert.Equal(t, "Avr-2026", tenant["monthsRecovered"],
		"overpaid: month fully covered, label has no 'Acpte' prefix "+
			"(the excess flows to renter credit, not recorded here)")
	assert.Equal(t, int64(0), tenant["unpaidAmount"],
		"overpaid: nothing unpaid; excess sits as renter credit")
}

func TestAggregation_FullyPaid_IsRecovered(t *testing.T) {
	f := newAggregationFixture()
	due := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	payments := []*rentalDomain.RentPayment{
		newPayment(t, f, due, 400_000, 400_000, rentalDomain.PaymentStatusPaid),
	}

	data := f.assemble(t, payments, "2026-06")
	tenant := firstTenant(t, data)

	assert.Equal(t, int64(400_000), tenant["amountRecovered"])
	assert.Equal(t, "Juin-2026", tenant["monthsRecovered"])
	assert.Equal(t, int64(0), tenant["unpaidAmount"])
}

func TestAggregation_Overdue_NothingRecovered(t *testing.T) {
	f := newAggregationFixture()
	due := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	payments := []*rentalDomain.RentPayment{
		newPayment(t, f, due, 400_000, 0, rentalDomain.PaymentStatusOverdue),
	}

	data := f.assemble(t, payments, "2026-05")
	tenant := firstTenant(t, data)

	assert.Equal(t, int64(0), tenant["amountRecovered"])
	assert.Equal(t, "", tenant["monthsRecovered"],
		"overdue with no cash → empty label (the PDF template renders this as '-')")
	assert.Equal(t, int64(400_000), tenant["unpaidAmount"])
}

// ---------------------------------------------------------------------------
// Multi-payment scenarios (period-scope + site-level totals)
// ---------------------------------------------------------------------------

// The exact mix from the user's screenshot (subset that falls in July).
// July alone has one Partial payment of 200 000 against a 400 000 due — and
// the rest of the year is outside the rendered statement period. Site-level
// totals must include the partial cash.
func TestAggregation_JulyOnly_PartialPayment_SiteTotalsMatchUser(t *testing.T) {
	f := newAggregationFixture()
	junePaid := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	julyPartial := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	augustPaid := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	payments := []*rentalDomain.RentPayment{
		newPayment(t, f, junePaid, 400_000, 400_000, rentalDomain.PaymentStatusPaid),
		newPayment(t, f, julyPartial, 400_000, 200_000, rentalDomain.PaymentStatusPartial),
		newPayment(t, f, augustPaid, 400_000, 400_000, rentalDomain.PaymentStatusPaid),
	}

	data := f.assemble(t, payments, "2026-07")
	tenant := firstTenant(t, data)

	// Only July is in-period; June and August must be ignored entirely.
	assert.Equal(t, int64(400_000), tenant["rentDue"],
		"rentDue should reflect ONLY in-period payments (July alone)")
	assert.Equal(t, int64(200_000), tenant["amountRecovered"],
		"recovered = July's partial 200 000; June/August are outside the period")
	assert.Equal(t, int64(200_000), tenant["unpaidAmount"])

	// Site-level scalar (consumed by the PDF's "Total loyers encaissés" row).
	assert.Equal(t, int64(200_000), data["totalRentsCollected"],
		"this is the value that the PDF reported as 0 before the fix")
}

// Mixed-status month — useful for catching either side of the boundary in one go.
func TestAggregation_MixedStatusMonth(t *testing.T) {
	f := newAggregationFixture()
	dueAprPaid := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	dueAprPartial := time.Date(2026, 4, 15, 0, 0, 0, 0, time.UTC)
	dueAprOverpaid := time.Date(2026, 4, 20, 0, 0, 0, 0, time.UTC)
	dueAprOverdue := time.Date(2026, 4, 25, 0, 0, 0, 0, time.UTC)
	payments := []*rentalDomain.RentPayment{
		newPayment(t, f, dueAprPaid, 400_000, 400_000, rentalDomain.PaymentStatusPaid),
		newPayment(t, f, dueAprPartial, 400_000, 150_000, rentalDomain.PaymentStatusPartial),
		newPayment(t, f, dueAprOverpaid, 400_000, 600_000, rentalDomain.PaymentStatusOverpaid),
		newPayment(t, f, dueAprOverdue, 400_000, 0, rentalDomain.PaymentStatusOverdue),
	}

	data := f.assemble(t, payments, "2026-04")
	tenant := firstTenant(t, data)

	// rentDue: 4 × 400 000
	assert.Equal(t, int64(1_600_000), tenant["rentDue"])
	// recovered: 400 000 (paid) + 150 000 (partial) + 600 000 (overpaid) + 0 (overdue) = 1 150 000
	assert.Equal(t, int64(1_150_000), tenant["amountRecovered"])
	// monthsRecovered: label list, ordered by the order of payments returned by
	// the repo (test fixture order). Paid+overpaid → bare month; partial → Acpte
	// prefix; overdue (AmountPaid=0) → no label.
	assert.Equal(t, "Avr-2026 - Acpte Avr-2026 - Avr-2026", tenant["monthsRecovered"])
	// unpaid: paid=0, partial=250 000, overpaid=0 (clamped, not negative), overdue=400 000 → 650 000
	assert.Equal(t, int64(650_000), tenant["unpaidAmount"],
		"overpaid row must NOT subtract from total unpaid (its remaining balance is negative — clamped to 0)")

	// commission = recovered × 10% (DefaultCommissionValue in fixture)
	assert.Equal(t, int64(115_000), tenant["agencyCommission"])
}

// ---------------------------------------------------------------------------
// French month-label formatter — pins the canonical abbreviations used in
// docs/proposals/agency/templates/source/releve_proprietaire.pdf
// ---------------------------------------------------------------------------

func TestFormatFrenchMonthYear(t *testing.T) {
	cases := []struct {
		month time.Month
		want  string
	}{
		{time.January, "Janv"},
		{time.February, "Fev"},
		{time.March, "Mars"},
		{time.April, "Avr"},
		{time.May, "Mai"},
		{time.June, "Juin"},
		{time.July, "Juil"},      // not "Juill" or "Jul"
		{time.August, "Aout"},    // no accent — matches the source PDF verbatim
		{time.September, "Sept"}, // not "Sep"
		{time.October, "Oct"},
		{time.November, "Nov"},
		{time.December, "Dec"},
	}
	for _, c := range cases {
		got := formatFrenchMonthYear(time.Date(2026, c.month, 1, 0, 0, 0, 0, time.UTC))
		want := c.want + "-2026"
		assert.Equal(t, want, got, "month label for %s", c.month)
	}
}

// ---------------------------------------------------------------------------
// Arrears (out-of-period overdue)
// ---------------------------------------------------------------------------

// Arrears use IsFullyPaid() — both Paid and Overpaid count as "no arrears".
func TestAggregation_Arrears_OverpaidDoesNotCountAsArrears(t *testing.T) {
	f := newAggregationFixture()
	beforePeriodOverpaid := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC) // before period
	beforePeriodOverdue := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)  // before period
	inPeriod := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)             // in period
	payments := []*rentalDomain.RentPayment{
		newPayment(t, f, beforePeriodOverpaid, 400_000, 800_000, rentalDomain.PaymentStatusOverpaid),
		newPayment(t, f, beforePeriodOverdue, 400_000, 0, rentalDomain.PaymentStatusOverdue),
		newPayment(t, f, inPeriod, 400_000, 400_000, rentalDomain.PaymentStatusPaid),
	}

	data := f.assemble(t, payments, "2026-06")
	tenant := firstTenant(t, data)

	// Arrears = remaining balance of pre-period unpaid rows.
	// March (overpaid): remaining = -400 000 — IsFullyPaid → excluded
	// February (overdue): remaining = 400 000 — included
	assert.Equal(t, int64(400_000), tenant["arrears"],
		"only February overdue contributes arrears; overpaid March must be excluded")
}
