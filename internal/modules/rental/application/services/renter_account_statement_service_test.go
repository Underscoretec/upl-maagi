package services

import (
	"context"
	"errors"
	"testing"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// fakeRenterAccountLedgerReader is a minimal RenterAccountLedgerReader stub —
// this test only cares about the header fields the service itself computes
// (PeriodStartISO/PeriodEndISO/AsOfISO — #5 of the account-statement polish
// task), not the ledger's own contents.
type fakeRenterAccountLedgerReader struct {
	ledger *RenterAccountLedger
}

func (f *fakeRenterAccountLedgerReader) ComputeLedger(ctx context.Context, tenantID, leaseID, clientID sharedDomain.ID, opts LedgerOptions) (*RenterAccountLedger, error) {
	if f.ledger != nil {
		return f.ledger, nil
	}
	return &RenterAccountLedger{Currency: "XOF"}, nil
}

func newStatementTestRenter(id, tenantID sharedDomain.ID) *rentalDomain.Renter {
	firstName, lastName := "Awa", "Diallo"
	return &rentalDomain.Renter{
		AggregateRoot: sharedDomain.NewAggregateRoot(id, tenantID, sharedDomain.ID{}),
		FirstName:     &firstName,
		LastName:      &lastName,
	}
}

func newStatementTestLease(id, tenantID, renterID sharedDomain.ID, start time.Time) *rentalDomain.Lease {
	return &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(id, tenantID, sharedDomain.ID{}),
		PropertyID:    sharedDomain.ID{},
		RenterID:      &renterID,
		MonthlyRent:   sharedDomain.Money{Amount: 450000, Currency: "XOF"},
		StartDate:     start,
		Status:        rentalDomain.LeaseStatusActive,
	}
}

// TestGetStatement_ISODates_NoFrom_UsesLeaseStartAndNow verifies the #5 fix:
// a lease-to-date statement (no explicit `from`) carries PeriodStartISO ==
// the lease start date, and PeriodEndISO/AsOfISO == the resolved statement
// date — structured companions to the French Period/StatementDate strings.
func TestGetStatement_ISODates_NoFrom_UsesLeaseStartAndNow(t *testing.T) {
	tenantID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	leaseStart := time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 10, 17, 12, 0, 0, 0, time.UTC)

	renter := newStatementTestRenter(renterID, tenantID)
	lease := newStatementTestLease(leaseID, tenantID, renterID, leaseStart)

	renterRepo := &MockRenterProfileRepository{}
	renterRepo.On("GetByIDWithTenant", context.Background(), renterID, tenantID).Return(renter, nil)

	leaseRepo := &MockLeaseRepository{}
	leaseRepo.On("FindActiveByRenterID", context.Background(), renterID, tenantID).Return([]*rentalDomain.Lease{lease}, nil)

	ledger := &fakeRenterAccountLedgerReader{}
	svc := NewRenterAccountStatementService(renterRepo, leaseRepo, nil, ledger)

	view, err := svc.GetStatement(context.Background(), tenantID, renterID, nil, nil, &to)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !view.PeriodStartISO.Equal(leaseStart) {
		t.Errorf("PeriodStartISO: expected lease start %v, got %v", leaseStart, view.PeriodStartISO)
	}
	if !view.PeriodEndISO.Equal(to) {
		t.Errorf("PeriodEndISO: expected %v, got %v", to, view.PeriodEndISO)
	}
	if !view.AsOfISO.Equal(to) {
		t.Errorf("AsOfISO: expected %v, got %v", to, view.AsOfISO)
	}
	// The French strings must stay untouched by this change.
	if view.Period == "" || view.StatementDate.IsZero() {
		t.Errorf("expected the French Period/StatementDate fields to remain populated")
	}
}

// TestGetStatement_ISODates_WithFrom_UsesFrom verifies a custom-range
// statement's PeriodStartISO is the explicit `from`, not the lease start.
func TestGetStatement_ISODates_WithFrom_UsesFrom(t *testing.T) {
	tenantID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	leaseStart := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	from := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 10, 16, 23, 59, 59, 0, time.UTC)

	renter := newStatementTestRenter(renterID, tenantID)
	lease := newStatementTestLease(leaseID, tenantID, renterID, leaseStart)

	renterRepo := &MockRenterProfileRepository{}
	renterRepo.On("GetByIDWithTenant", context.Background(), renterID, tenantID).Return(renter, nil)

	leaseRepo := &MockLeaseRepository{}
	leaseRepo.On("GetByIDWithTenant", context.Background(), leaseID, tenantID).Return(lease, nil)

	ledger := &fakeRenterAccountLedgerReader{}
	svc := NewRenterAccountStatementService(renterRepo, leaseRepo, nil, ledger)

	view, err := svc.GetStatement(context.Background(), tenantID, renterID, &leaseID, &from, &to)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !view.PeriodStartISO.Equal(from) {
		t.Errorf("PeriodStartISO: expected explicit from %v, got %v", from, view.PeriodStartISO)
	}
	if !view.PeriodEndISO.Equal(to) {
		t.Errorf("PeriodEndISO: expected %v, got %v", to, view.PeriodEndISO)
	}
	if !view.AsOfISO.Equal(to) {
		t.Errorf("AsOfISO: expected %v, got %v", to, view.AsOfISO)
	}
}

func TestBuildRenterBlock_DisplayNameWithSalutation(t *testing.T) {
	tenantID := sharedDomain.NewID()
	person := newStatementTestRenter(sharedDomain.NewID(), tenantID)
	mrs := "mrs"
	person.Salutation = &mrs

	fr := buildRenterBlock(person, "fr", true)
	if fr.DisplayName != "Mme Awa Diallo" || fr.Salutation == nil || *fr.Salutation != "mrs" {
		t.Errorf("person fr: got %q / %v", fr.DisplayName, fr.Salutation)
	}
	if en := buildRenterBlock(person, "en", true); en.DisplayName != "Mrs Awa Diallo" {
		t.Errorf("person en: got %q", en.DisplayName)
	}

	person.Salutation = nil
	if bare := buildRenterBlock(person, "fr", true); bare.DisplayName != "Awa Diallo" || bare.Salutation != nil {
		t.Errorf("no salutation: got %q / %v", bare.DisplayName, bare.Salutation)
	}

	company := newStatementTestRenter(sharedDomain.NewID(), tenantID)
	name, contact, mr := "SCI Kncig", "Kouassi", "mr"
	company.RenterType = rentalDomain.RenterTypeCompany
	company.CompanyName, company.ContactPersonName, company.Salutation = &name, &contact, &mr
	if got := buildRenterBlock(company, "fr", true).DisplayName; got != "SCI Kncig, représentée par M. Kouassi" {
		t.Errorf("company fr: got %q", got)
	}
	if got := buildRenterBlock(company, "en", true).DisplayName; got != "SCI Kncig, represented by Mr Kouassi" {
		t.Errorf("company en: got %q", got)
	}
}

func TestStatementLanguage(t *testing.T) {
	if got := statementLanguage(context.Background()); got != "fr" {
		t.Errorf("default: got %q", got)
	}
	if got := statementLanguage(WithLocale(context.Background(), "en-US,en;q=0.9")); got != "en" {
		t.Errorf("en: got %q", got)
	}
}

// A renter whose leases are all drafts or not started has no lease to draw a
// statement from: a typed error the handlers answer with 400, not an opaque failure.
func TestGetStatement_NoActiveLease_TypedError(t *testing.T) {
	tenantID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()

	renterRepo := &MockRenterProfileRepository{}
	renterRepo.On("GetByIDWithTenant", context.Background(), renterID, tenantID).Return(newStatementTestRenter(renterID, tenantID), nil)
	leaseRepo := &MockLeaseRepository{}
	leaseRepo.On("FindActiveByRenterID", context.Background(), renterID, tenantID).Return([]*rentalDomain.Lease{}, nil)

	svc := NewRenterAccountStatementService(renterRepo, leaseRepo, nil, &fakeRenterAccountLedgerReader{})
	_, err := svc.GetStatement(context.Background(), tenantID, renterID, nil, nil, nil)
	if !errors.Is(err, ErrRenterHasNoActiveLease) {
		t.Fatalf("expected ErrRenterHasNoActiveLease, got %v", err)
	}
}
