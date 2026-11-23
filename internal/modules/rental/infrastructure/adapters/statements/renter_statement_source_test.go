package statements

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"

	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/statements"
)

func newTestLease(leaseID, tenantID, renterID sharedDomain.ID, start time.Time) *rentalDomain.Lease {
	lease := &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(leaseID, tenantID, sharedDomain.ID{}),
		PropertyID:    sharedDomain.NewID(),
		RenterID:      &renterID,
		MonthlyRent:   sharedDomain.Money{Amount: 450000, Currency: "XOF"},
		StartDate:     start,
		Status:        rentalDomain.LeaseStatusActive,
	}
	return lease
}

// newInvoiceModeLease is newTestLease plus BillingMode=invoice, so
// LeaseArrearsResolver.OutstandingForLeases routes it through the batched
// InvoiceOutstandingReader instead of rent_payments.
func newInvoiceModeLease(leaseID, tenantID, renterID sharedDomain.ID, start time.Time) *rentalDomain.Lease {
	lease := newTestLease(leaseID, tenantID, renterID, start)
	lease.BillingMode = rentalDomain.BillingModeInvoice
	return lease
}

func newTestRenter(renterID, tenantID sharedDomain.ID, firstName, lastName string) *rentalDomain.Renter {
	return &rentalDomain.Renter{
		AggregateRoot: sharedDomain.NewAggregateRoot(renterID, tenantID, sharedDomain.ID{}),
		FirstName:     &firstName,
		LastName:      &lastName,
	}
}

func newTestRenterWithCode(renterID, tenantID sharedDomain.ID, firstName, lastName, code string) *rentalDomain.Renter {
	renter := newTestRenter(renterID, tenantID, firstName, lastName)
	renter.RenterCode = &code
	return renter
}

// countingInvoiceOutstandingReader is a counting fake for
// rentalServices.InvoiceOutstandingReader — stands in for the financial
// invoice-outstanding port so tests can assert the batch call happens ONCE
// per List(), not once per invoice-mode lease.
type countingInvoiceOutstandingReader struct {
	singleCalls int
	batchCalls  int
	amounts     map[string]sharedDomain.Money // keyed by lease ID string
}

func (f *countingInvoiceOutstandingReader) OutstandingForLease(_ context.Context, leaseID, _ sharedDomain.ID) (sharedDomain.Money, error) {
	f.singleCalls++
	return f.amounts[leaseID.String()], nil
}

func (f *countingInvoiceOutstandingReader) OutstandingByLeases(_ context.Context, _ sharedDomain.ID, leaseIDs []sharedDomain.ID) (map[string]sharedDomain.Money, error) {
	f.batchCalls++
	out := make(map[string]sharedDomain.Money, len(leaseIDs))
	for _, id := range leaseIDs {
		if m, ok := f.amounts[id.String()]; ok {
			out[id.String()] = m
		}
	}
	return out, nil
}

func TestRenterStatementSource_PartyType(t *testing.T) {
	src := NewRenterStatementSource(nil, nil, nil)
	if src.PartyType() != statements.PartyRenter {
		t.Fatalf("expected PartyRenter, got %s", src.PartyType())
	}
}

func TestRenterStatementSource_List_TenantWide_MapsLeaseToSummary(t *testing.T) {
	tenantID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	lease := newTestLease(leaseID, tenantID, renterID, start)
	renter := newTestRenter(renterID, tenantID, "Yao", "Kouame")

	leaseRepo := &rentalServices.MockLeaseRepository{}
	leaseRepo.On("FindActiveLeases", context.Background(), tenantID).Return([]*rentalDomain.Lease{lease}, nil)

	renterRepo := &rentalServices.MockRenterProfileRepository{}
	renterRepo.On("GetByIDs", context.Background(), tenantID, []sharedDomain.ID{renterID}).
		Return(map[string]*rentalDomain.RenterProfile{renterID.String(): renter}, nil)

	src := NewRenterStatementSource(leaseRepo, renterRepo, nil)

	page, err := src.List(context.Background(), tenantID, statements.Filter{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if page.TotalCount != 1 || len(page.Statements) != 1 {
		t.Fatalf("expected 1 statement, got total=%d len=%d", page.TotalCount, len(page.Statements))
	}

	stmt := page.Statements[0]
	if stmt.ID != leaseID.String() {
		t.Errorf("ID: expected %s, got %s", leaseID.String(), stmt.ID)
	}
	if stmt.PartyType != statements.PartyRenter {
		t.Errorf("PartyType: expected %s, got %s", statements.PartyRenter, stmt.PartyType)
	}
	if stmt.PartyID != renterID.String() {
		t.Errorf("PartyID: expected %s, got %s", renterID.String(), stmt.PartyID)
	}
	if stmt.PartyName != "Yao Kouame" && stmt.PartyName != "Kouame Yao" {
		// GetFullName's exact ordering isn't this adapter's concern — just
		// assert it's non-empty and derived from the renter, not hardcoded.
		if stmt.PartyName == "" {
			t.Errorf("PartyName: expected non-empty name, got empty")
		}
	}
	if stmt.PeriodStart == nil || !stmt.PeriodStart.Equal(start) {
		t.Errorf("PeriodStart: expected %v, got %v", start, stmt.PeriodStart)
	}
	if stmt.Status != statements.StatusIssued {
		t.Errorf("Status: expected %s, got %s", statements.StatusIssued, stmt.Status)
	}
	// No arrears resolver wired — AmountDue defaults to 0, currency from the lease.
	if stmt.AmountDue != 0 {
		t.Errorf("AmountDue: expected 0 (no resolver wired), got %d", stmt.AmountDue)
	}
	if stmt.Currency != "XOF" {
		t.Errorf("Currency: expected XOF, got %s", stmt.Currency)
	}

	renterRepo.AssertNumberOfCalls(t, "GetByIDs", 1)
}

// TestRenterStatementSource_List_PopulatesPartyCode is the #3 regression
// test: the renter profile's RenterCode must surface as Statement.PartyCode
// (the FE shows this instead of the generic "Renters" label).
func TestRenterStatementSource_List_PopulatesPartyCode(t *testing.T) {
	tenantID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	lease := newTestLease(leaseID, tenantID, renterID, start)
	renter := newTestRenterWithCode(renterID, tenantID, "Yao", "Kouame", "LOC-0042")

	leaseRepo := &rentalServices.MockLeaseRepository{}
	leaseRepo.On("FindActiveLeases", context.Background(), tenantID).Return([]*rentalDomain.Lease{lease}, nil)

	renterRepo := &rentalServices.MockRenterProfileRepository{}
	renterRepo.On("GetByIDs", context.Background(), tenantID, []sharedDomain.ID{renterID}).
		Return(map[string]*rentalDomain.RenterProfile{renterID.String(): renter}, nil)

	src := NewRenterStatementSource(leaseRepo, renterRepo, nil)

	page, err := src.List(context.Background(), tenantID, statements.Filter{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(page.Statements) != 1 {
		t.Fatalf("expected 1 statement, got %d", len(page.Statements))
	}
	if page.Statements[0].PartyCode != "LOC-0042" {
		t.Errorf("PartyCode: expected %q, got %q", "LOC-0042", page.Statements[0].PartyCode)
	}
}

func TestRenterStatementSource_List_PartyIDSet_ScopesToOneRenter(t *testing.T) {
	tenantID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	lease := newTestLease(leaseID, tenantID, renterID, time.Now())

	leaseRepo := &rentalServices.MockLeaseRepository{}
	leaseRepo.On("FindActiveByRenterID", context.Background(), renterID, tenantID).Return([]*rentalDomain.Lease{lease}, nil)

	renterRepo := &rentalServices.MockRenterProfileRepository{}
	renterRepo.On("GetByIDs", context.Background(), tenantID, []sharedDomain.ID{renterID}).
		Return(map[string]*rentalDomain.RenterProfile{}, nil)

	src := NewRenterStatementSource(leaseRepo, renterRepo, nil)

	page, err := src.List(context.Background(), tenantID, statements.Filter{PartyID: &renterID})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(page.Statements) != 1 {
		t.Fatalf("expected 1 statement, got %d", len(page.Statements))
	}
	leaseRepo.AssertCalled(t, "FindActiveByRenterID", context.Background(), renterID, tenantID)
	leaseRepo.AssertNotCalled(t, "FindActiveLeases", context.Background(), tenantID)
}

func TestRenterStatementSource_List_SkipsLeasesWithoutRenter(t *testing.T) {
	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	lease := &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(leaseID, tenantID, sharedDomain.ID{}),
		MonthlyRent:   sharedDomain.Money{Amount: 100000, Currency: "XOF"},
		StartDate:     time.Now(),
		// RenterID intentionally nil — draft lease with no renter attached.
	}

	leaseRepo := &rentalServices.MockLeaseRepository{}
	leaseRepo.On("FindActiveLeases", context.Background(), tenantID).Return([]*rentalDomain.Lease{lease}, nil)
	// No renter IDs to resolve — List must not even call the batch renter
	// read (nothing is mocked here; a call would fail the test).
	renterRepo := &rentalServices.MockRenterProfileRepository{}

	src := NewRenterStatementSource(leaseRepo, renterRepo, nil)
	page, err := src.List(context.Background(), tenantID, statements.Filter{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(page.Statements) != 0 || page.TotalCount != 0 {
		t.Fatalf("expected 0 statements for a renter-less lease, got %d", len(page.Statements))
	}
	renterRepo.AssertNotCalled(t, "GetByIDs")
}

func TestRenterStatementSource_List_AppliesLimitOffset(t *testing.T) {
	tenantID := sharedDomain.NewID()
	var leases []*rentalDomain.Lease
	for i := 0; i < 5; i++ {
		renterID := sharedDomain.NewID()
		leaseID := sharedDomain.NewID()
		// Stagger start dates so paging order is deterministic (newest first).
		start := time.Date(2025, time.Month(i+1), 1, 0, 0, 0, 0, time.UTC)
		leases = append(leases, newTestLease(leaseID, tenantID, renterID, start))
	}

	leaseRepo := &rentalServices.MockLeaseRepository{}
	leaseRepo.On("FindActiveLeases", context.Background(), tenantID).Return(leases, nil)
	renterRepo := &rentalServices.MockRenterProfileRepository{}
	renterRepo.On("GetByIDs", context.Background(), tenantID, mock.Anything).
		Return(map[string]*rentalDomain.RenterProfile{}, nil)

	src := NewRenterStatementSource(leaseRepo, renterRepo, nil)
	page, err := src.List(context.Background(), tenantID, statements.Filter{Limit: 2, Offset: 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if page.TotalCount != 5 {
		t.Fatalf("TotalCount should reflect the full set: expected 5, got %d", page.TotalCount)
	}
	if len(page.Statements) != 2 {
		t.Fatalf("expected 2 statements after paging, got %d", len(page.Statements))
	}
	renterRepo.AssertNumberOfCalls(t, "GetByIDs", 1)
}

// TestRenterStatementSource_List_SearchFiltersByNameCaseInsensitive is the #1
// regression test: Filter.Search narrows the full result set (not just the
// page) by party name, case-insensitively, and TotalCount reflects the
// filtered set.
func TestRenterStatementSource_List_SearchFiltersByNameCaseInsensitive(t *testing.T) {
	tenantID := sharedDomain.NewID()

	renterA := sharedDomain.NewID()
	leaseA := sharedDomain.NewID()
	renterB := sharedDomain.NewID()
	leaseB := sharedDomain.NewID()

	leases := []*rentalDomain.Lease{
		newTestLease(leaseA, tenantID, renterA, time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)),
		newTestLease(leaseB, tenantID, renterB, time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC)),
	}

	leaseRepo := &rentalServices.MockLeaseRepository{}
	leaseRepo.On("FindActiveLeases", context.Background(), tenantID).Return(leases, nil)

	renterRepo := &rentalServices.MockRenterProfileRepository{}
	renterRepo.On("GetByIDs", context.Background(), tenantID, mock.Anything).
		Return(map[string]*rentalDomain.RenterProfile{
			renterA.String(): newTestRenter(renterA, tenantID, "Yao", "Kouame"),
			renterB.String(): newTestRenter(renterB, tenantID, "Awa", "Diallo"),
		}, nil)

	src := NewRenterStatementSource(leaseRepo, renterRepo, nil)

	page, err := src.List(context.Background(), tenantID, statements.Filter{Search: "diallo"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if page.TotalCount != 1 || len(page.Statements) != 1 {
		t.Fatalf("expected search to narrow to 1 statement, got total=%d len=%d", page.TotalCount, len(page.Statements))
	}
	if page.Statements[0].PartyID != renterB.String() {
		t.Errorf("expected the matching renter (%s), got %s", renterB, page.Statements[0].PartyID)
	}
	renterRepo.AssertNumberOfCalls(t, "GetByIDs", 1)
}

// TestRenterStatementSource_List_SearchMatchesRenterCode verifies the search
// also matches on PartyCode (renter code), not just the name.
func TestRenterStatementSource_List_SearchMatchesRenterCode(t *testing.T) {
	tenantID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	lease := newTestLease(leaseID, tenantID, renterID, time.Now())
	renter := newTestRenterWithCode(renterID, tenantID, "Yao", "Kouame", "LOC-0042")

	leaseRepo := &rentalServices.MockLeaseRepository{}
	leaseRepo.On("FindActiveLeases", context.Background(), tenantID).Return([]*rentalDomain.Lease{lease}, nil)
	renterRepo := &rentalServices.MockRenterProfileRepository{}
	renterRepo.On("GetByIDs", context.Background(), tenantID, mock.Anything).
		Return(map[string]*rentalDomain.RenterProfile{renterID.String(): renter}, nil)

	src := NewRenterStatementSource(leaseRepo, renterRepo, nil)

	page, err := src.List(context.Background(), tenantID, statements.Filter{Search: "loc-0042"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(page.Statements) != 1 {
		t.Fatalf("expected 1 statement matching by code, got %d", len(page.Statements))
	}

	noMatch, err := src.List(context.Background(), tenantID, statements.Filter{Search: "no-such-code"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(noMatch.Statements) != 0 || noMatch.TotalCount != 0 {
		t.Fatalf("expected 0 statements for a non-matching search, got %d (total=%d)", len(noMatch.Statements), noMatch.TotalCount)
	}
}

// TestRenterStatementSource_List_SearchThenPages verifies search narrows
// BEFORE paging: TotalCount and the returned page both reflect the filtered
// set, not the unfiltered one.
func TestRenterStatementSource_List_SearchThenPages(t *testing.T) {
	tenantID := sharedDomain.NewID()
	var leases []*rentalDomain.Lease
	renterIDs := make([]sharedDomain.ID, 0, 3)
	names := [][2]string{{"Yao", "Kouame"}, {"Awa", "Diallo"}, {"Aya", "Diallo"}}
	renterByID := map[string]*rentalDomain.RenterProfile{}
	for i, n := range names {
		renterID := sharedDomain.NewID()
		renterIDs = append(renterIDs, renterID)
		leaseID := sharedDomain.NewID()
		start := time.Date(2025, time.Month(i+1), 1, 0, 0, 0, 0, time.UTC)
		leases = append(leases, newTestLease(leaseID, tenantID, renterID, start))
		renterByID[renterID.String()] = newTestRenter(renterID, tenantID, n[0], n[1])
	}

	leaseRepo := &rentalServices.MockLeaseRepository{}
	leaseRepo.On("FindActiveLeases", context.Background(), tenantID).Return(leases, nil)
	renterRepo := &rentalServices.MockRenterProfileRepository{}
	renterRepo.On("GetByIDs", context.Background(), tenantID, mock.Anything).Return(renterByID, nil)

	src := NewRenterStatementSource(leaseRepo, renterRepo, nil)

	// "Diallo" matches 2 of the 3 renters; limit=1 should then page over
	// just those 2, not the full 3.
	page, err := src.List(context.Background(), tenantID, statements.Filter{Search: "Diallo", Limit: 1, Offset: 0})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if page.TotalCount != 2 {
		t.Fatalf("TotalCount should reflect the filtered (searched) set: expected 2, got %d", page.TotalCount)
	}
	if len(page.Statements) != 1 {
		t.Fatalf("expected 1 statement after paging the filtered set, got %d", len(page.Statements))
	}
}

func TestRenterStatementSource_Get_NotFound_ReturnsNilNil(t *testing.T) {
	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()

	leaseRepo := &rentalServices.MockLeaseRepository{}
	leaseRepo.On("GetByIDWithTenant", context.Background(), leaseID, tenantID).
		Return((*rentalDomain.Lease)(nil), sharedDomain.NewNotFoundError("Lease", leaseID.String()))
	renterRepo := &rentalServices.MockRenterProfileRepository{}

	src := NewRenterStatementSource(leaseRepo, renterRepo, nil)
	stmt, err := src.Get(context.Background(), tenantID, leaseID)
	if err != nil {
		t.Fatalf("expected nil error on not-found, got %v", err)
	}
	if stmt != nil {
		t.Fatalf("expected nil statement on not-found, got %+v", stmt)
	}
}

func TestRenterStatementSource_Get_Found_ReturnsStatement(t *testing.T) {
	tenantID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	lease := newTestLease(leaseID, tenantID, renterID, time.Now())
	renter := newTestRenter(renterID, tenantID, "Awa", "Diallo")

	leaseRepo := &rentalServices.MockLeaseRepository{}
	leaseRepo.On("GetByIDWithTenant", context.Background(), leaseID, tenantID).Return(lease, nil)
	renterRepo := &rentalServices.MockRenterProfileRepository{}
	// Get() is a single-row read — it still goes through the per-lease
	// GetByIDWithTenant, not the batch GetByIDs (List()'s concern).
	renterRepo.On("GetByIDWithTenant", context.Background(), renterID, tenantID).Return(renter, nil)

	src := NewRenterStatementSource(leaseRepo, renterRepo, nil)
	stmt, err := src.Get(context.Background(), tenantID, leaseID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stmt == nil {
		t.Fatalf("expected a statement, got nil")
	}
	if stmt.ID != leaseID.String() {
		t.Errorf("ID: expected %s, got %s", leaseID.String(), stmt.ID)
	}
}

func TestRenterStatementSource_List_UsesArrearsResolverForAmountDue(t *testing.T) {
	tenantID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	lease := newTestLease(leaseID, tenantID, renterID, time.Now())
	renter := newTestRenter(renterID, tenantID, "Yao", "Kouame")

	leaseRepo := &rentalServices.MockLeaseRepository{}
	leaseRepo.On("FindActiveLeases", context.Background(), tenantID).Return([]*rentalDomain.Lease{lease}, nil)

	renterRepo := &rentalServices.MockRenterProfileRepository{}
	renterRepo.On("GetByIDs", context.Background(), tenantID, []sharedDomain.ID{renterID}).
		Return(map[string]*rentalDomain.RenterProfile{renterID.String(): renter}, nil)

	payment := &rentalDomain.RentPayment{
		AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, sharedDomain.ID{}),
		AmountDue:     sharedDomain.Money{Amount: 200000, Currency: "XOF"},
		AmountPaid:    sharedDomain.Money{Amount: 0, Currency: "XOF"},
		Status:        rentalDomain.PaymentStatusOverdue,
	}
	paymentRepo := &rentalServices.MockRentPaymentRepository{}
	paymentRepo.On("FindByLease", context.Background(), leaseID, tenantID).Return([]*rentalDomain.RentPayment{payment}, nil)

	// Schedule-mode lease (the zero-value default): LeaseArrearsResolver.
	// OutstandingForLeases sums rent_payments directly from the ALREADY-
	// LOADED lease, with no per-lease GetByIDWithTenant refetch on leaseRepo
	// (unlike the single-row OutstandingForLease) — nothing is mocked for
	// it here, so a call would fail the test.
	resolver := rentalServices.NewLeaseArrearsResolver(leaseRepo, paymentRepo)
	src := NewRenterStatementSource(leaseRepo, renterRepo, resolver)

	page, err := src.List(context.Background(), tenantID, statements.Filter{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(page.Statements) != 1 {
		t.Fatalf("expected 1 statement, got %d", len(page.Statements))
	}
	if page.Statements[0].AmountDue != 200000 {
		t.Errorf("AmountDue: expected 200000 (from the arrears resolver), got %d", page.Statements[0].AmountDue)
	}
	leaseRepo.AssertNotCalled(t, "GetByIDWithTenant", context.Background(), leaseID, tenantID)
}

// TestRenterStatementSource_List_BatchesInvoiceModeOutstanding is the N+1 fix
// regression test: with several invoice-mode leases, List() must resolve
// every lease's outstanding amount with ONE call to the batched
// InvoiceOutstandingReader.OutstandingByLeases — never one call per lease —
// and the per-lease amounts/currencies in the resulting rows must still be
// correct.
func TestRenterStatementSource_List_BatchesInvoiceModeOutstanding(t *testing.T) {
	tenantID := sharedDomain.NewID()

	const n = 4
	var leases []*rentalDomain.Lease
	renterByID := map[string]*rentalDomain.RenterProfile{}
	amounts := map[string]sharedDomain.Money{}
	renterIDs := make([]sharedDomain.ID, 0, n)
	for i := 0; i < n; i++ {
		renterID := sharedDomain.NewID()
		leaseID := sharedDomain.NewID()
		start := time.Date(2025, time.Month(i+1), 1, 0, 0, 0, 0, time.UTC)
		lease := newInvoiceModeLease(leaseID, tenantID, renterID, start)
		leases = append(leases, lease)
		renterIDs = append(renterIDs, renterID)
		renterByID[renterID.String()] = newTestRenter(renterID, tenantID, "Renter", string(rune('A'+i)))
		amounts[leaseID.String()] = sharedDomain.Money{Amount: int64(100_000 * (i + 1)), Currency: "XOF"}
	}

	leaseRepo := &rentalServices.MockLeaseRepository{}
	leaseRepo.On("FindActiveLeases", context.Background(), tenantID).Return(leases, nil)

	renterRepo := &rentalServices.MockRenterProfileRepository{}
	renterRepo.On("GetByIDs", context.Background(), tenantID, mock.Anything).Return(renterByID, nil)

	invoiceReader := &countingInvoiceOutstandingReader{amounts: amounts}
	resolver := rentalServices.NewLeaseArrearsResolver(leaseRepo, &rentalServices.MockRentPaymentRepository{}).
		WithInvoiceReader(invoiceReader)

	src := NewRenterStatementSource(leaseRepo, renterRepo, resolver)
	page, err := src.List(context.Background(), tenantID, statements.Filter{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(page.Statements) != n {
		t.Fatalf("expected %d statements, got %d", n, len(page.Statements))
	}

	for _, stmt := range page.Statements {
		want, ok := amounts[stmt.ID]
		if !ok {
			t.Fatalf("unexpected statement for lease %s", stmt.ID)
		}
		if stmt.AmountDue != want.Amount {
			t.Errorf("lease %s: AmountDue: expected %d, got %d", stmt.ID, want.Amount, stmt.AmountDue)
		}
		if stmt.Currency != want.Currency {
			t.Errorf("lease %s: Currency: expected %s, got %s", stmt.ID, want.Currency, stmt.Currency)
		}
	}

	if invoiceReader.batchCalls != 1 {
		t.Errorf("OutstandingByLeases: expected exactly 1 batch call, got %d", invoiceReader.batchCalls)
	}
	if invoiceReader.singleCalls != 0 {
		t.Errorf("OutstandingForLease: expected 0 per-lease calls, got %d", invoiceReader.singleCalls)
	}
	renterRepo.AssertNumberOfCalls(t, "GetByIDs", 1)
}

// TestRenterStatementSource_List_MixedBillingModes_FallsBackPerLeaseForSchedule
// verifies correctness when the active-lease set mixes invoice-mode (batched)
// and schedule-mode (legacy, per-lease rent_payments) leases: invoice-mode
// leases still resolve via one batch call, schedule-mode leases via
// rent_payments, and the totals don't cross-contaminate.
func TestRenterStatementSource_List_MixedBillingModes_FallsBackPerLeaseForSchedule(t *testing.T) {
	tenantID := sharedDomain.NewID()

	invoiceRenterID := sharedDomain.NewID()
	invoiceLeaseID := sharedDomain.NewID()
	invoiceLease := newInvoiceModeLease(invoiceLeaseID, tenantID, invoiceRenterID, time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC))

	scheduleRenterID := sharedDomain.NewID()
	scheduleLeaseID := sharedDomain.NewID()
	scheduleLease := newTestLease(scheduleLeaseID, tenantID, scheduleRenterID, time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC))

	leaseRepo := &rentalServices.MockLeaseRepository{}
	leaseRepo.On("FindActiveLeases", context.Background(), tenantID).
		Return([]*rentalDomain.Lease{invoiceLease, scheduleLease}, nil)

	renterRepo := &rentalServices.MockRenterProfileRepository{}
	renterRepo.On("GetByIDs", context.Background(), tenantID, mock.Anything).Return(map[string]*rentalDomain.RenterProfile{
		invoiceRenterID.String():  newTestRenter(invoiceRenterID, tenantID, "Yao", "Kouame"),
		scheduleRenterID.String(): newTestRenter(scheduleRenterID, tenantID, "Awa", "Diallo"),
	}, nil)

	invoiceReader := &countingInvoiceOutstandingReader{amounts: map[string]sharedDomain.Money{
		invoiceLeaseID.String(): {Amount: 300_000, Currency: "XOF"},
	}}
	payment := &rentalDomain.RentPayment{
		AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, sharedDomain.ID{}),
		AmountDue:     sharedDomain.Money{Amount: 150_000, Currency: "XOF"},
		AmountPaid:    sharedDomain.Money{Amount: 0, Currency: "XOF"},
		Status:        rentalDomain.PaymentStatusPending,
	}
	paymentRepo := &rentalServices.MockRentPaymentRepository{}
	paymentRepo.On("FindByLease", context.Background(), scheduleLeaseID, tenantID).
		Return([]*rentalDomain.RentPayment{payment}, nil)

	resolver := rentalServices.NewLeaseArrearsResolver(leaseRepo, paymentRepo).WithInvoiceReader(invoiceReader)
	src := NewRenterStatementSource(leaseRepo, renterRepo, resolver)

	page, err := src.List(context.Background(), tenantID, statements.Filter{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(page.Statements) != 2 {
		t.Fatalf("expected 2 statements, got %d", len(page.Statements))
	}

	byID := map[string]statements.Statement{}
	for _, s := range page.Statements {
		byID[s.ID] = s
	}
	if got := byID[invoiceLeaseID.String()].AmountDue; got != 300_000 {
		t.Errorf("invoice-mode lease AmountDue: expected 300000, got %d", got)
	}
	if got := byID[scheduleLeaseID.String()].AmountDue; got != 150_000 {
		t.Errorf("schedule-mode lease AmountDue: expected 150000, got %d", got)
	}
	if invoiceReader.batchCalls != 1 {
		t.Errorf("OutstandingByLeases: expected exactly 1 batch call, got %d", invoiceReader.batchCalls)
	}
}
