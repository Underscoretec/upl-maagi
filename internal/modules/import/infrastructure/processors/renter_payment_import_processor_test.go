package processors

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	importServices "maagi/internal/modules/import/application/services"
	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/modules/import/infrastructure/resolvers"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// Mock implementations
// ---------------------------------------------------------------------------

// mockRentPaymentRepo is a simple controllable stub for RentPaymentRepository.
// It tracks created payments and exposes per-method error overrides.
type mockRentPaymentRepo struct {
	created   []*rentalDomain.RentPayment
	createErr error
	// existingByDueDate maps "leaseID:dueDate" → existing payment (for duplicate detection)
	existingByDueDate      map[string]*rentalDomain.RentPayment
	existingOpeningBalance map[string]*rentalDomain.RentPayment
}

func (m *mockRentPaymentRepo) Create(_ context.Context, p *rentalDomain.RentPayment) error {
	if m.createErr != nil {
		return m.createErr
	}
	p.ID = domain.NewID()
	m.created = append(m.created, p)
	return nil
}

func (m *mockRentPaymentRepo) GetByID(_ context.Context, id domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}

func (m *mockRentPaymentRepo) Update(_ context.Context, p *rentalDomain.RentPayment) error {
	return nil
}

func (m *mockRentPaymentRepo) Delete(_ context.Context, id domain.ID) error { return nil }

func (m *mockRentPaymentRepo) GetByIDWithTenant(_ context.Context, id, tenantID domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}

func (m *mockRentPaymentRepo) FindByLease(_ context.Context, leaseID, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}

func (m *mockRentPaymentRepo) FindByLeaseAndStatus(_ context.Context, leaseID domain.ID, status rentalDomain.PaymentStatus, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}

func (m *mockRentPaymentRepo) FindByLeaseAndDueDate(_ context.Context, leaseID domain.ID, dueDate time.Time, tenantID domain.ID) (*rentalDomain.RentPayment, error) {
	if m.existingByDueDate == nil {
		return nil, nil
	}
	key := leaseID.String() + ":" + dueDate.Format("2006-01-02")
	return m.existingByDueDate[key], nil
}

func (m *mockRentPaymentRepo) FindOpeningBalanceByLease(_ context.Context, leaseID domain.ID, tenantID domain.ID) (*rentalDomain.RentPayment, error) {
	if m.existingOpeningBalance == nil {
		return nil, nil
	}
	return m.existingOpeningBalance[leaseID.String()], nil
}

func (m *mockRentPaymentRepo) FindFirstPaymentByLease(_ context.Context, _, _ domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockRentPaymentRepo) FindRecurringByIndex(_ context.Context, _ domain.ID, _ int, _ string, _ []rentalDomain.PaymentStatus, _ domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockRentPaymentRepo) FindOldestUnpaidRecurring(_ context.Context, _ domain.ID, _ string, _ domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockRentPaymentRepo) FindApplicationByReceiptID(_ context.Context, _ domain.ID, _ string, _ domain.ID) ([]rentalDomain.ApplicationLocation, error) {
	return nil, nil
}

func (m *mockRentPaymentRepo) FindOverduePayments(_ context.Context, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}

func (m *mockRentPaymentRepo) FindPendingPayments(_ context.Context, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}

func (m *mockRentPaymentRepo) FindPaymentsDueInRange(_ context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}

func (m *mockRentPaymentRepo) GetTotalCollected(_ context.Context, tenantID domain.ID, startDate, endDate time.Time) (domain.Money, error) {
	return domain.Money{}, nil
}

func (m *mockRentPaymentRepo) GetTotalOutstanding(_ context.Context, tenantID domain.ID, startDate, endDate time.Time) (domain.Money, error) {
	return domain.Money{}, nil
}

func (m *mockRentPaymentRepo) GetCollectionRate(_ context.Context, tenantID domain.ID, startDate, endDate time.Time) (float64, error) {
	return 0, nil
}

func (m *mockRentPaymentRepo) CreateMultiple(_ context.Context, payments []*rentalDomain.RentPayment) error {
	return nil
}

func (m *mockRentPaymentRepo) UpdateMultiple(_ context.Context, payments []*rentalDomain.RentPayment) error {
	return nil
}

func (m *mockRentPaymentRepo) List(_ context.Context, tenantID domain.ID, offset, limit int) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}

func (m *mockRentPaymentRepo) Count(_ context.Context, tenantID domain.ID) (int64, error) {
	return 0, nil
}

func (m *mockRentPaymentRepo) Search(_ context.Context, criteria rentalDomain.PaymentSearchCriteria) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}

func (m *mockRentPaymentRepo) SearchCount(_ context.Context, criteria rentalDomain.PaymentSearchCriteria) (int64, error) {
	return 0, nil
}

func (m *mockRentPaymentRepo) GetLeasePaymentSummary(_ context.Context, leaseID, tenantID domain.ID, from, to time.Time) (*rentalDomain.LeasePaymentSummary, error) {
	return &rentalDomain.LeasePaymentSummary{}, nil
}

func (m *mockRentPaymentRepo) UpdatePendingAmounts(_ context.Context, leaseID, tenantID domain.ID, newAmount domain.Money) error {
	return nil
}

func (m *mockRentPaymentRepo) FindByImportJobID(_ context.Context, importJobID string, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}

func (m *mockRentPaymentRepo) FindByLedgerStatus(_ context.Context, ledgerStatus string, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}

// ---------------------------------------------------------------------------
// mockLeaseRepo is a minimal stub for LeaseRepository that returns a fixed lease.
// ---------------------------------------------------------------------------

type mockLeaseRepo struct {
	lease    *rentalDomain.Lease
	leaseErr error
}

func (m *mockLeaseRepo) Create(_ context.Context, lease *rentalDomain.Lease) error { return nil }
func (m *mockLeaseRepo) GetByID(_ context.Context, id domain.ID) (*rentalDomain.Lease, error) {
	return m.lease, m.leaseErr
}
func (m *mockLeaseRepo) Update(_ context.Context, lease *rentalDomain.Lease) error { return nil }
func (m *mockLeaseRepo) Delete(_ context.Context, id domain.ID) error              { return nil }
func (m *mockLeaseRepo) GetByIDWithTenant(_ context.Context, id, tenantID domain.ID) (*rentalDomain.Lease, error) {
	return m.lease, m.leaseErr
}
func (m *mockLeaseRepo) FindByLeaseNumber(_ context.Context, leaseNumber string, tenantID domain.ID) (*rentalDomain.Lease, error) {
	return m.lease, m.leaseErr
}
func (m *mockLeaseRepo) FindByProperty(_ context.Context, propertyID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepo) FindByUnit(_ context.Context, unitID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepo) FindByTenant(_ context.Context, tenantUserID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepo) FindByLandlord(_ context.Context, landlordID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepo) FindByStatus(_ context.Context, status rentalDomain.LeaseStatus, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepo) FindActiveLeases(_ context.Context, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepo) FindExpiringLeases(_ context.Context, withinDays int, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepo) FindRenewableLeases(_ context.Context, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepo) FindByDateRange(_ context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepo) FindStartingInDateRange(_ context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepo) FindEndingInDateRange(_ context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepo) List(_ context.Context, tenantID domain.ID, offset, limit int) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepo) ListWithFilters(_ context.Context, tenantID domain.ID, filters *rentalDomain.LeaseListFilters, offset, limit int) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepo) Count(_ context.Context, tenantID domain.ID) (int64, error) { return 0, nil }
func (m *mockLeaseRepo) CountWithFilters(_ context.Context, tenantID domain.ID, filters *rentalDomain.LeaseListFilters) (int64, error) {
	return 0, nil
}
func (m *mockLeaseRepo) CountByStatus(_ context.Context, status rentalDomain.LeaseStatus, tenantID domain.ID) (int64, error) {
	return 0, nil
}
func (m *mockLeaseRepo) Search(_ context.Context, criteria rentalDomain.LeaseSearchCriteria) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepo) UpdateLeaseParty(_ context.Context, party *rentalDomain.LeaseParty) error {
	return nil
}
func (m *mockLeaseRepo) FindActiveByRenterID(_ context.Context, renterID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepo) GetLeaseStats(_ context.Context, tenantID domain.ID) (*rentalDomain.LeaseStats, error) {
	return &rentalDomain.LeaseStats{}, nil
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// fixedLeaseID is re-used across tests that only need a single consistent lease.
var fixedLeaseID = domain.NewID()
var fixedTenantID = domain.NewID()
var fixedUserID = domain.NewID()

// buildLease returns a minimal Lease aggregate usable in tests.
func buildLease() *rentalDomain.Lease {
	l := &rentalDomain.Lease{}
	l.ID = fixedLeaseID
	l.TenantID = fixedTenantID
	return l
}

// newTestRenterPaymentProcessor builds a processor backed by the provided mocks.
func newTestRenterPaymentProcessor(paymentRepo rentalDomain.RentPaymentRepository, leaseRepo rentalDomain.LeaseRepository) *RenterPaymentImportProcessor {
	p := NewRenterPaymentImportProcessor(paymentRepo, leaseRepo, nil, nil, nil, nil, nil)
	// Initialise seenLeases so that opening balance logic is active without PreProcess being called.
	p.seenLeases = make(map[string]bool)
	return p
}

// validPaymentRecord returns a minimal valid renter payment CSV record.
func validPaymentRecord() map[string]string {
	return map[string]string{
		"lease_id":    fixedLeaseID.String(),
		"amount_due":  "150000",
		"amount_paid": "150000",
		"currency":    "XOF",
		"due_date":    "2024-01-01",
		"paid_date":   "2024-01-05",
		"status":      "paid",
	}
}

func defaultPaymentOptions() importDomain.ProcessOptions {
	return importDomain.ProcessOptions{
		SkipDuplicates:  true,
		ContinueOnError: true,
	}
}

// ---------------------------------------------------------------------------
// Phase 8 tests — Opening Balance
// ---------------------------------------------------------------------------

// TestOpeningBalance_FirstRowCreatesRecord verifies that a synthetic opening_balance
// payment is inserted before the regular payment when opening_balance > 0 on the first row.
func TestOpeningBalance_FirstRowCreatesRecord(t *testing.T) {
	paymentRepo := &mockRentPaymentRepo{}
	leaseRepo := &mockLeaseRepo{lease: buildLease()}
	p := newTestRenterPaymentProcessor(paymentRepo, leaseRepo)

	ctx := context.Background()
	rec := validPaymentRecord()
	rec["opening_balance"] = "720000"

	result, err := p.ProcessRecord(ctx, rec, fixedTenantID, fixedUserID, defaultPaymentOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success=true, got false; validation=%v processing=%v", result.ValidationErrors, result.ProcessingErrors)
	}

	// Expect 2 payments: opening_balance + regular
	if len(paymentRepo.created) != 2 {
		t.Fatalf("expected 2 payments created (opening_balance + regular), got %d", len(paymentRepo.created))
	}

	// The first created payment should be the opening balance
	obPayment := paymentRepo.created[0]
	if obPayment.PaymentType != rentalDomain.PaymentTypeOpeningBalance {
		t.Errorf("first payment should have payment_type=opening_balance, got %s", obPayment.PaymentType)
	}
	if obPayment.AmountDue.Amount != 720000 {
		t.Errorf("opening balance amount_due should be 720000, got %d", obPayment.AmountDue.Amount)
	}
	if obPayment.AmountPaid.Amount != 0 {
		t.Errorf("opening balance amount_paid should be 0, got %d", obPayment.AmountPaid.Amount)
	}
	if obPayment.Status != rentalDomain.PaymentStatusOverdue {
		t.Errorf("opening balance status should be overdue, got %s", obPayment.Status)
	}
	if obPayment.Source != "import" {
		t.Errorf("opening balance source should be 'import', got %s", obPayment.Source)
	}
	if obPayment.PaymentNotes == nil || *obPayment.PaymentNotes == "" {
		t.Error("opening balance should have payment notes")
	}
	if obPayment.LeaseID != fixedLeaseID {
		t.Error("opening balance should be linked to the correct lease")
	}

	// The second payment is the regular row
	regular := paymentRepo.created[1]
	if regular.PaymentType != rentalDomain.PaymentTypeRent {
		t.Errorf("regular payment should have payment_type=rent, got %s", regular.PaymentType)
	}
}

// TestOpeningBalance_SubsequentRowsIgnored verifies that when a second row for the
// same lease also has an opening_balance value, it is silently ignored.
func TestOpeningBalance_SubsequentRowsIgnored(t *testing.T) {
	paymentRepo := &mockRentPaymentRepo{}
	leaseRepo := &mockLeaseRepo{lease: buildLease()}
	p := newTestRenterPaymentProcessor(paymentRepo, leaseRepo)

	ctx := context.Background()
	opts := defaultPaymentOptions()

	// First row — marks the lease as seen and creates opening_balance
	rec1 := validPaymentRecord()
	rec1["opening_balance"] = "720000"
	rec1["due_date"] = "2024-01-01"
	rec1["paid_date"] = "2024-01-05"
	_, err := p.ProcessRecord(ctx, rec1, fixedTenantID, fixedUserID, opts)
	if err != nil {
		t.Fatalf("row 1: unexpected error: %v", err)
	}

	createdAfterRow1 := len(paymentRepo.created)
	if createdAfterRow1 != 2 {
		t.Fatalf("expected 2 payments after row 1 (opening_balance + regular), got %d", createdAfterRow1)
	}

	// Second row for the same lease — opening_balance must be ignored
	rec2 := validPaymentRecord()
	rec2["opening_balance"] = "500000"
	rec2["due_date"] = "2024-02-01"
	rec2["paid_date"] = "2024-02-05"
	_, err = p.ProcessRecord(ctx, rec2, fixedTenantID, fixedUserID, opts)
	if err != nil {
		t.Fatalf("row 2: unexpected error: %v", err)
	}

	// Only one additional regular payment should have been created (no extra opening_balance)
	if len(paymentRepo.created) != 3 {
		t.Errorf("expected 3 total payments after row 2 (no second opening_balance), got %d", len(paymentRepo.created))
	}
}

// TestOpeningBalance_ZeroSkipped verifies that opening_balance=0 does not create a synthetic record.
func TestOpeningBalance_ZeroSkipped(t *testing.T) {
	paymentRepo := &mockRentPaymentRepo{}
	leaseRepo := &mockLeaseRepo{lease: buildLease()}
	p := newTestRenterPaymentProcessor(paymentRepo, leaseRepo)

	ctx := context.Background()
	rec := validPaymentRecord()
	rec["opening_balance"] = "0"

	result, err := p.ProcessRecord(ctx, rec, fixedTenantID, fixedUserID, defaultPaymentOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success, got errors: %v %v", result.ValidationErrors, result.ProcessingErrors)
	}

	// Only one regular payment — no opening_balance record
	if len(paymentRepo.created) != 1 {
		t.Errorf("expected 1 payment (no opening_balance for zero), got %d", len(paymentRepo.created))
	}
	if paymentRepo.created[0].PaymentType == rentalDomain.PaymentTypeOpeningBalance {
		t.Error("payment_type should not be opening_balance when opening_balance=0")
	}
}

// TestOpeningBalance_NegativeRejected verifies that a negative opening_balance produces a validation error.
func TestOpeningBalance_NegativeRejected(t *testing.T) {
	p := newTestRenterPaymentProcessor(&mockRentPaymentRepo{}, &mockLeaseRepo{lease: buildLease()})

	ctx := context.Background()
	rec := validPaymentRecord()
	rec["opening_balance"] = "-100"

	errs := p.ValidateRecord(ctx, rec)
	found := false
	for _, e := range errs {
		if e.Column == "opening_balance" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected validation error for negative opening_balance, got %v", errs)
	}
}

// ---------------------------------------------------------------------------
// Phase 9 tests — Enhanced Validation
// ---------------------------------------------------------------------------

// TestValidation_PaidWithZeroAmount verifies that status=paid + amount_paid=0 is a hard error.
func TestValidation_PaidWithZeroAmount(t *testing.T) {
	p := newTestRenterPaymentProcessor(&mockRentPaymentRepo{}, &mockLeaseRepo{lease: buildLease()})

	ctx := context.Background()
	rec := validPaymentRecord()
	rec["status"] = "paid"
	rec["amount_paid"] = "0"
	// Remove paid_date so we only get the amount error (avoid unrelated warnings)
	rec["paid_date"] = "2024-01-05"

	errs := p.ValidateRecord(ctx, rec)

	hardErrors := filterHardErrors(errs)
	found := false
	for _, e := range hardErrors {
		if e.Column == "amount_paid" && e.Message == "status is 'paid' but amount_paid is 0" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected hard error 'status is paid but amount_paid is 0', got hard errors: %v", hardErrors)
	}
}

// TestValidation_MissingPaidDate verifies that status=paid with no paid_date is a warning (not a blocking error).
func TestValidation_MissingPaidDate(t *testing.T) {
	p := newTestRenterPaymentProcessor(&mockRentPaymentRepo{}, &mockLeaseRepo{lease: buildLease()})

	ctx := context.Background()
	rec := validPaymentRecord()
	rec["status"] = "paid"
	rec["paid_date"] = ""

	errs := p.ValidateRecord(ctx, rec)

	// There must be no hard error for paid_date
	for _, e := range errs {
		if e.Column == "paid_date" && e.Message == "paid_date is required when status is paid or partial" {
			t.Errorf("expected 'paid_date is required' to be converted to a warning, but got a hard error: %v", e)
		}
	}

	// There must be a warning for paid_date
	foundWarning := false
	for _, e := range errs {
		if e.Column == "paid_date" && isWarning(e.Message) {
			foundWarning = true
			break
		}
	}
	if !foundWarning {
		t.Errorf("expected a paid_date warning in validation errors, got: %v", errs)
	}
}

// TestValidation_MissingPaidDate_ProcessContinues verifies that despite the warning,
// ProcessRecord succeeds and defaults paid_date to due_date.
func TestValidation_MissingPaidDate_ProcessContinues(t *testing.T) {
	paymentRepo := &mockRentPaymentRepo{}
	leaseRepo := &mockLeaseRepo{lease: buildLease()}
	p := newTestRenterPaymentProcessor(paymentRepo, leaseRepo)

	ctx := context.Background()
	rec := validPaymentRecord()
	rec["status"] = "paid"
	rec["paid_date"] = "" // missing — should default to due_date

	result, err := p.ProcessRecord(ctx, rec, fixedTenantID, fixedUserID, defaultPaymentOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success despite missing paid_date, got: validation=%v processing=%v",
			result.ValidationErrors, result.ProcessingErrors)
	}

	if len(paymentRepo.created) == 0 {
		t.Fatal("expected at least one payment created")
	}
	// The payment should have a non-nil PaidDate defaulted to due_date
	payment := paymentRepo.created[len(paymentRepo.created)-1]
	if payment.PaidDate == nil {
		t.Error("expected PaidDate to be set (defaulted to due_date), got nil")
	}
}

// ---------------------------------------------------------------------------
// Phase 9 tests — Duplicate Detection
// ---------------------------------------------------------------------------

// TestDuplicateDetection_SkipsDuplicate verifies that when a payment with the same
// lease_id + due_date already exists, the record is skipped rather than re-created.
func TestDuplicateDetection_SkipsDuplicate(t *testing.T) {
	dueDate, _ := parseDate("2024-01-01")
	existingKey := fixedLeaseID.String() + ":" + dueDate.Format("2006-01-02")

	existing := &rentalDomain.RentPayment{}
	existing.ID = domain.NewID()
	existing.LeaseID = fixedLeaseID

	paymentRepo := &mockRentPaymentRepo{
		existingByDueDate: map[string]*rentalDomain.RentPayment{
			existingKey: existing,
		},
	}
	leaseRepo := &mockLeaseRepo{lease: buildLease()}
	p := newTestRenterPaymentProcessor(paymentRepo, leaseRepo)

	ctx := context.Background()
	rec := validPaymentRecord()
	rec["due_date"] = "2024-01-01"
	rec["paid_date"] = "2024-01-05"

	result, err := p.ProcessRecord(ctx, rec, fixedTenantID, fixedUserID, defaultPaymentOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Action != importDomain.ImportActionSkipped {
		t.Errorf("expected action=skipped for duplicate, got %s", result.Action)
	}
	if !result.Success {
		t.Error("expected success=true for skipped duplicate")
	}
	// No new payment should have been created
	for _, created := range paymentRepo.created {
		if created.PaymentType != rentalDomain.PaymentTypeOpeningBalance {
			t.Error("expected no regular payment created for duplicate row")
		}
	}
}

// TestOpeningBalance_DuplicatePrevented verifies that a second import for the same lease
// does not create a second opening_balance record when one already exists in the DB.
func TestOpeningBalance_DuplicatePrevented(t *testing.T) {
	existing := &rentalDomain.RentPayment{}
	existing.ID = domain.NewID()
	existing.PaymentType = rentalDomain.PaymentTypeOpeningBalance

	paymentRepo := &mockRentPaymentRepo{
		existingOpeningBalance: map[string]*rentalDomain.RentPayment{
			fixedLeaseID.String(): existing,
		},
	}
	leaseRepo := &mockLeaseRepo{lease: buildLease()}
	p := newTestRenterPaymentProcessor(paymentRepo, leaseRepo)

	ctx := context.Background()
	rec := validPaymentRecord()
	rec["opening_balance"] = "720000"

	result, err := p.ProcessRecord(ctx, rec, fixedTenantID, fixedUserID, defaultPaymentOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success even when opening_balance dedup fires, got: %v %v",
			result.ValidationErrors, result.ProcessingErrors)
	}

	// Only the regular payment should have been created — no second opening_balance
	for _, created := range paymentRepo.created {
		if created.PaymentType == rentalDomain.PaymentTypeOpeningBalance {
			t.Error("expected no second opening_balance payment when one already exists in DB")
		}
	}
	if len(paymentRepo.created) != 1 {
		t.Errorf("expected exactly 1 payment created (the regular row), got %d", len(paymentRepo.created))
	}
}

// ---------------------------------------------------------------------------
// Phase 4 tests — Opening balance without generated payment anchor
// ---------------------------------------------------------------------------
//
// These tests document the behaviour introduced to support SkipPaymentSchedule=true
// (Phase 1+2): when a lease has no auto-generated RentPayment rows (because the
// legacy combo import ran with skip_payment_schedule=true), an opening_balance on
// the renter-payments CSV is still recorded correctly as a standalone
// RentPayment of type opening_balance — no pre-existing generated payment is
// required as a host.
//
// The financial "ledger entry" for rental opening balances in this system is the
// RentPayment row with PaymentTypeOpeningBalance — the same mechanism used in the
// normal path. No call to the financial LedgerService is required.

// TestProcessRecord_OpeningBalance_NoGeneratedPayment_PostsToLedger verifies that
// when a lease has NO auto-generated payments (skip_payment_schedule was true during
// import), an opening_balance row in the renter-payments CSV still creates a
// standalone RentPayment of type opening_balance. This is the "direct ledger entry"
// path described in PLAN §7.2.
func TestProcessRecord_OpeningBalance_NoGeneratedPayment_PostsToLedger(t *testing.T) {
	// paymentRepo starts empty — no generated payments, no existing opening balance.
	paymentRepo := &mockRentPaymentRepo{}
	leaseRepo := &mockLeaseRepo{lease: buildLease()}
	p := newTestRenterPaymentProcessor(paymentRepo, leaseRepo)

	ctx := context.Background()
	rec := validPaymentRecord()
	rec["opening_balance"] = "480000"
	rec["status"] = "paid"
	rec["amount_due"] = "150000"
	rec["amount_paid"] = "150000"
	rec["due_date"] = "2024-01-01"
	rec["paid_date"] = "2024-01-05"

	result, err := p.ProcessRecord(ctx, rec, fixedTenantID, fixedUserID, defaultPaymentOptions())
	if err != nil {
		t.Fatalf("unexpected error processing opening_balance row: %v", err)
	}
	if !result.Success {
		t.Fatalf("expected success=true; validation=%v processing=%v",
			result.ValidationErrors, result.ProcessingErrors)
	}

	// Two payments should have been created: opening_balance + the regular row.
	if len(paymentRepo.created) != 2 {
		t.Fatalf("expected 2 payments (opening_balance + regular); got %d", len(paymentRepo.created))
	}

	// First payment is the opening balance record.
	ob := paymentRepo.created[0]
	if ob.PaymentType != rentalDomain.PaymentTypeOpeningBalance {
		t.Errorf("first payment should have type=opening_balance; got %s", ob.PaymentType)
	}
	if ob.AmountDue.Amount != 480000 {
		t.Errorf("opening balance amount_due should be 480000; got %d", ob.AmountDue.Amount)
	}
	if ob.AmountPaid.Amount != 0 {
		t.Errorf("opening balance amount_paid should be 0 (not yet settled); got %d", ob.AmountPaid.Amount)
	}
	if ob.Status != rentalDomain.PaymentStatusOverdue {
		t.Errorf("opening balance status should be overdue; got %s", ob.Status)
	}
	if ob.LeaseID != fixedLeaseID {
		t.Error("opening balance should be linked to the correct lease")
	}
	if ob.Source != "import" {
		t.Errorf("opening balance source should be 'import'; got %s", ob.Source)
	}

	// The second payment is the regular rent row.
	regular := paymentRepo.created[1]
	if regular.PaymentType != rentalDomain.PaymentTypeRent {
		t.Errorf("second payment should have type=rent; got %s", regular.PaymentType)
	}
}

// TestProcessRecord_OpeningBalance_GeneratedPaymentExists_AttachesToPayment is a
// regression guard for the normal (non-skip) path. When a generated placeholder
// payment already exists for the due date, the processor should upsert it (not create
// a second payment row), and the opening_balance is still recorded as a standalone
// opening_balance payment on the same run.
func TestProcessRecord_OpeningBalance_GeneratedPaymentExists_AttachesToPayment(t *testing.T) {
	dueDate, _ := parseDate("2024-01-01")
	existingKey := fixedLeaseID.String() + ":" + dueDate.Format("2006-01-02")

	// Simulate a generated placeholder (source=manual, status=pending, amount_paid=0).
	placeholder := &rentalDomain.RentPayment{}
	placeholder.ID = domain.NewID()
	placeholder.LeaseID = fixedLeaseID
	placeholder.Source = "manual"
	placeholder.Status = rentalDomain.PaymentStatusPending
	placeholder.AmountPaid = domain.Money{Amount: 0, Currency: "XOF"}
	placeholder.AmountDue = domain.Money{Amount: 150000, Currency: "XOF"}

	paymentRepo := &mockRentPaymentRepo{
		existingByDueDate: map[string]*rentalDomain.RentPayment{
			existingKey: placeholder,
		},
	}
	leaseRepo := &mockLeaseRepo{lease: buildLease()}
	p := newTestRenterPaymentProcessor(paymentRepo, leaseRepo)

	ctx := context.Background()
	rec := validPaymentRecord()
	rec["opening_balance"] = "300000"
	rec["due_date"] = "2024-01-01"
	rec["paid_date"] = "2024-01-05"
	rec["status"] = "paid"
	rec["amount_due"] = "150000"
	rec["amount_paid"] = "150000"

	result, err := p.ProcessRecord(ctx, rec, fixedTenantID, fixedUserID, defaultPaymentOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Fatalf("expected success=true; validation=%v processing=%v",
			result.ValidationErrors, result.ProcessingErrors)
	}

	// The opening_balance payment is created as a standalone record (1 created).
	// The regular rent row is an UPDATE on the existing placeholder (not a new create).
	// So paymentRepo.created should have exactly 1 entry (the opening_balance).
	obCount := 0
	for _, p := range paymentRepo.created {
		if p.PaymentType == rentalDomain.PaymentTypeOpeningBalance {
			obCount++
		}
	}
	if obCount != 1 {
		t.Errorf("expected exactly 1 opening_balance payment created; got %d", obCount)
	}

	// No second opening_balance should have been created.
	if len(paymentRepo.created) > 1 {
		types := make([]string, 0, len(paymentRepo.created))
		for _, p := range paymentRepo.created {
			types = append(types, string(p.PaymentType))
		}
		t.Errorf("expected at most 1 created payment (opening_balance); got %d: %v",
			len(paymentRepo.created), types)
	}
}

// ---------------------------------------------------------------------------
// Backward compatibility
// ---------------------------------------------------------------------------

// TestProcessRecord_BackwardCompatible verifies that a CSV without an opening_balance
// column processes normally and creates exactly one payment of type=rent.
func TestProcessRecord_BackwardCompatible(t *testing.T) {
	paymentRepo := &mockRentPaymentRepo{}
	leaseRepo := &mockLeaseRepo{lease: buildLease()}
	p := newTestRenterPaymentProcessor(paymentRepo, leaseRepo)

	ctx := context.Background()
	// Record has no opening_balance column at all
	rec := map[string]string{
		"lease_id":    fixedLeaseID.String(),
		"amount_due":  "150000",
		"amount_paid": "150000",
		"currency":    "XOF",
		"due_date":    "2024-01-01",
		"paid_date":   "2024-01-05",
		"status":      "paid",
	}

	result, err := p.ProcessRecord(ctx, rec, fixedTenantID, fixedUserID, defaultPaymentOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success for backward-compatible record, got: %v %v",
			result.ValidationErrors, result.ProcessingErrors)
	}
	if len(paymentRepo.created) != 1 {
		t.Errorf("expected exactly 1 payment created, got %d", len(paymentRepo.created))
	}
	if paymentRepo.created[0].PaymentType != rentalDomain.PaymentTypeRent {
		t.Errorf("expected payment_type=rent for backward-compatible record, got %s",
			paymentRepo.created[0].PaymentType)
	}
}

// ---------------------------------------------------------------------------
// PreProcess
// ---------------------------------------------------------------------------

// TestPreProcess_ResetsSeenLeases verifies that PreProcess initialises the seenLeases
// map, preventing carry-over between import jobs.
func TestPreProcess_ResetsSeenLeases(t *testing.T) {
	paymentRepo := &mockRentPaymentRepo{}
	leaseRepo := &mockLeaseRepo{lease: buildLease()}
	p := newTestRenterPaymentProcessor(paymentRepo, leaseRepo)

	ctx := context.Background()
	job := &importDomain.ImportJob{}

	// Mark a lease as seen manually
	p.seenLeases[fixedLeaseID.String()] = true

	if err := p.PreProcess(ctx, job); err != nil {
		t.Fatalf("PreProcess returned unexpected error: %v", err)
	}

	// seenLeases should be reset (empty map, not nil)
	if p.seenLeases == nil {
		t.Error("expected seenLeases to be initialised (non-nil) after PreProcess")
	}
	if p.seenLeases[fixedLeaseID.String()] {
		t.Error("expected seenLeases to be cleared by PreProcess")
	}
}

// TestPreProcess_StoresImportJobID is a regression guard for the bug observed
// on Butler Homes (2026-05-17): the renter-payments import succeeded with 13800
// rows but the end-of-job auto ledger-posting found 0 payments to post because
// rent_payment rows were created with ImportJobID=nil. The
// LedgerPostingService.getPaymentsByImportJob filter then matched nothing.
//
// PreProcess MUST stash the job ID on the processor so subsequent ProcessRecord
// calls can stamp it onto every created payment.
func TestPreProcess_StoresImportJobID(t *testing.T) {
	paymentRepo := &mockRentPaymentRepo{}
	leaseRepo := &mockLeaseRepo{lease: buildLease()}
	p := newTestRenterPaymentProcessor(paymentRepo, leaseRepo)

	jobID := domain.NewID()
	job := &importDomain.ImportJob{}
	job.ID = jobID

	if err := p.PreProcess(context.Background(), job); err != nil {
		t.Fatalf("PreProcess returned unexpected error: %v", err)
	}

	if p.currentImportJobID != jobID.String() {
		t.Errorf("currentImportJobID: got %q, want %q", p.currentImportJobID, jobID.String())
	}
}

// TestPreProcess_NilJob_LeavesImportJobIDEmpty protects the edge case where a
// caller (e.g. a unit test) invokes PreProcess with a nil job. The processor
// must not panic and must leave currentImportJobID empty so ProcessRecord falls
// back to ImportJobID=nil rather than dereferencing a nil pointer.
func TestPreProcess_NilJob_LeavesImportJobIDEmpty(t *testing.T) {
	paymentRepo := &mockRentPaymentRepo{}
	leaseRepo := &mockLeaseRepo{lease: buildLease()}
	p := newTestRenterPaymentProcessor(paymentRepo, leaseRepo)

	// Seed a non-empty value first to verify PreProcess clears it.
	p.currentImportJobID = "stale-from-previous-job"

	if err := p.PreProcess(context.Background(), nil); err != nil {
		t.Fatalf("PreProcess(nil) returned unexpected error: %v", err)
	}
	if p.currentImportJobID != "" {
		t.Errorf("currentImportJobID with nil job: got %q, want empty", p.currentImportJobID)
	}
}

// ---------------------------------------------------------------------------
// Helper functions for tests
// ---------------------------------------------------------------------------

// filterHardErrors removes warning-prefixed validation errors, returning only blocking ones.
func filterHardErrors(errs []importDomain.ValidationError) []importDomain.ValidationError {
	var hard []importDomain.ValidationError
	for _, e := range errs {
		if !isWarning(e.Message) {
			hard = append(hard, e)
		}
	}
	return hard
}

// isWarning returns true when the validation message is a non-blocking warning.
func isWarning(msg string) bool {
	return len(msg) >= 8 && msg[:8] == "warning:"
}

// ---------------------------------------------------------------------------
// Phase 2 tests — resolveLease via renter_code
// ---------------------------------------------------------------------------

// mockRenterRepo is a minimal stub for RenterProfileRepository.
type mockRenterRepo struct {
	renter    *rentalDomain.Renter
	renterErr error
}

func (m *mockRenterRepo) GetByRenterCode(_ context.Context, code string, tenantID domain.ID) (*rentalDomain.Renter, error) {
	return m.renter, m.renterErr
}

// Satisfy full RenterProfileRepository interface with no-ops.
func (m *mockRenterRepo) Create(_ context.Context, _ *rentalDomain.RenterProfile) error {
	return nil
}
func (m *mockRenterRepo) GetByID(_ context.Context, _ domain.ID) (*rentalDomain.RenterProfile, error) {
	return nil, nil
}
func (m *mockRenterRepo) Update(_ context.Context, _ *rentalDomain.RenterProfile) error { return nil }
func (m *mockRenterRepo) Delete(_ context.Context, _ domain.ID) error                   { return nil }
func (m *mockRenterRepo) GetByIDWithTenant(_ context.Context, _, _ domain.ID) (*rentalDomain.RenterProfile, error) {
	return nil, nil
}
func (m *mockRenterRepo) GetByIDs(_ context.Context, _ domain.ID, _ []domain.ID) (map[string]*rentalDomain.RenterProfile, error) {
	return nil, nil
}
func (m *mockRenterRepo) GetByUserID(_ context.Context, _, _ domain.ID) (*rentalDomain.RenterProfile, error) {
	return nil, nil
}
func (m *mockRenterRepo) FindByVerificationStatus(_ context.Context, _ rentalDomain.VerificationStatus, _ domain.ID) ([]*rentalDomain.RenterProfile, error) {
	return nil, nil
}
func (m *mockRenterRepo) FindPendingVerification(_ context.Context, _ domain.ID) ([]*rentalDomain.RenterProfile, error) {
	return nil, nil
}
func (m *mockRenterRepo) FindVerified(_ context.Context, _ domain.ID) ([]*rentalDomain.RenterProfile, error) {
	return nil, nil
}
func (m *mockRenterRepo) RenterCodeExists(_ context.Context, _ domain.ID, _ string) (bool, error) {
	return false, nil
}
func (m *mockRenterRepo) GetByEmail(_ context.Context, _ string, _ domain.ID) (*rentalDomain.RenterProfile, error) {
	return nil, nil
}
func (m *mockRenterRepo) GetByPhone(_ context.Context, _ string, _ domain.ID) (*rentalDomain.RenterProfile, error) {
	return nil, nil
}
func (m *mockRenterRepo) GetByInvitationToken(_ context.Context, _ string) (*rentalDomain.RenterProfile, error) {
	return nil, nil
}
func (m *mockRenterRepo) LookupInvitationTenant(_ context.Context, _ string) (domain.ID, domain.ID, error) {
	return domain.ID{}, domain.ID{}, nil
}
func (m *mockRenterRepo) FindByInvitationStatus(_ context.Context, _ string, _ domain.ID) ([]*rentalDomain.RenterProfile, error) {
	return nil, nil
}
func (m *mockRenterRepo) Search(_ context.Context, _ rentalDomain.RenterSearchCriteria) ([]*rentalDomain.RenterProfile, error) {
	return nil, nil
}
func (m *mockRenterRepo) List(_ context.Context, _ domain.ID, _, _ int) ([]*rentalDomain.RenterProfile, error) {
	return nil, nil
}
func (m *mockRenterRepo) ListWithFilters(_ context.Context, _ domain.ID, _ *rentalDomain.RenterListFilters, _, _ int) ([]*rentalDomain.RenterProfile, error) {
	return nil, nil
}
func (m *mockRenterRepo) Count(_ context.Context, _ domain.ID) (int64, error) { return 0, nil }
func (m *mockRenterRepo) CountWithFilters(_ context.Context, _ domain.ID, _ *rentalDomain.RenterListFilters) (int64, error) {
	return 0, nil
}

// ---------------------------------------------------------------------------
// mockRenterLeaseRepo extends mockLeaseRepo with renter-code behaviour.
// ---------------------------------------------------------------------------

type renterMockLeaseRepo struct {
	mockLeaseRepo
	activeLeases []*rentalDomain.Lease
	activeErr    error
}

func (m *renterMockLeaseRepo) FindActiveByRenterID(_ context.Context, renterID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return m.activeLeases, m.activeErr
}

// ---------------------------------------------------------------------------
// Helpers for Phase 2 tests
// ---------------------------------------------------------------------------

// buildRenter creates a minimal Renter aggregate with the given ID.
func buildRenter(id domain.ID) *rentalDomain.Renter {
	r := &rentalDomain.Renter{}
	r.ID = id
	return r
}

// buildLeaseForRenter creates a Lease with the given renter and property IDs.
func buildLeaseForRenter(renterID, propertyID domain.ID) *rentalDomain.Lease {
	l := &rentalDomain.Lease{}
	l.ID = domain.NewID()
	l.TenantID = fixedTenantID
	l.RenterID = &renterID
	l.PropertyID = propertyID
	return l
}

// newProcessorWithRenterRepo wires a processor with an optional renterRepo.
func newProcessorWithRenterRepo(
	paymentRepo rentalDomain.RentPaymentRepository,
	leaseRepo rentalDomain.LeaseRepository,
	renterRepo rentalDomain.RenterProfileRepository,
) *RenterPaymentImportProcessor {
	p := NewRenterPaymentImportProcessor(paymentRepo, leaseRepo, nil, nil, nil, nil, nil).
		WithRenterRepo(renterRepo)
	p.seenLeases = make(map[string]bool)
	return p
}

// ---------------------------------------------------------------------------
// TestResolveLease_ByLeaseID — lease_id UUID provided → direct lookup.
// ---------------------------------------------------------------------------

func TestResolveLease_ByLeaseID(t *testing.T) {
	paymentRepo := &mockRentPaymentRepo{}
	leaseRepo := &mockLeaseRepo{lease: buildLease()}
	p := newTestRenterPaymentProcessor(paymentRepo, leaseRepo)

	ctx := context.Background()
	rec := validPaymentRecord()
	// lease_id is a valid UUID set in validPaymentRecord()

	result, err := p.ProcessRecord(ctx, rec, fixedTenantID, fixedUserID, defaultPaymentOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success, got errors: %v %v", result.ValidationErrors, result.ProcessingErrors)
	}
}

// ---------------------------------------------------------------------------
// TestResolveLease_ByRenterCodeSingleLease — renter_code resolves to single lease.
// ---------------------------------------------------------------------------

func TestResolveLease_ByRenterCodeSingleLease(t *testing.T) {
	renterID := domain.NewID()
	propertyID := domain.NewID()
	renter := buildRenter(renterID)
	lease := buildLeaseForRenter(renterID, propertyID)

	paymentRepo := &mockRentPaymentRepo{}
	leaseRepo := &renterMockLeaseRepo{
		activeLeases: []*rentalDomain.Lease{lease},
	}
	renterRepo := &mockRenterRepo{renter: renter}
	p := newProcessorWithRenterRepo(paymentRepo, leaseRepo, renterRepo)

	ctx := context.Background()
	rec := map[string]string{
		"renter_code": "R001",
		"amount_due":  "150000",
		"amount_paid": "150000",
		"currency":    "XOF",
		"due_date":    "2024-01-01",
		"paid_date":   "2024-01-05",
		"status":      "paid",
	}

	result, err := p.ProcessRecord(ctx, rec, fixedTenantID, fixedUserID, defaultPaymentOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success, got: %v %v", result.ValidationErrors, result.ProcessingErrors)
	}
}

// ---------------------------------------------------------------------------
// TestResolveLease_ByRenterCodeAndPropertyCode — renter_code + property_id (UUID).
// ---------------------------------------------------------------------------

func TestResolveLease_ByRenterCodeAndPropertyCode(t *testing.T) {
	renterID := domain.NewID()
	propertyID := domain.NewID()
	otherPropertyID := domain.NewID()
	renter := buildRenter(renterID)

	lease1 := buildLeaseForRenter(renterID, propertyID)
	lease2 := buildLeaseForRenter(renterID, otherPropertyID)

	paymentRepo := &mockRentPaymentRepo{}
	leaseRepo := &renterMockLeaseRepo{
		activeLeases: []*rentalDomain.Lease{lease1, lease2},
	}
	renterRepo := &mockRenterRepo{renter: renter}
	p := newProcessorWithRenterRepo(paymentRepo, leaseRepo, renterRepo)

	ctx := context.Background()
	rec := map[string]string{
		"renter_code": "R001",
		"property_id": propertyID.String(), // UUID → no property repo needed
		"amount_due":  "150000",
		"amount_paid": "150000",
		"currency":    "XOF",
		"due_date":    "2024-01-01",
		"paid_date":   "2024-01-05",
		"status":      "paid",
	}

	result, err := p.ProcessRecord(ctx, rec, fixedTenantID, fixedUserID, defaultPaymentOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success, got: %v %v", result.ValidationErrors, result.ProcessingErrors)
	}
	// Should have created one payment for lease1
	if len(paymentRepo.created) != 1 {
		t.Errorf("expected 1 payment created, got %d", len(paymentRepo.created))
	}
}

// ---------------------------------------------------------------------------
// TestResolveLease_ByRenterCodeAndPropertyAndUnit — all three provided.
// ---------------------------------------------------------------------------

func TestResolveLease_ByRenterCodeAndPropertyAndUnit(t *testing.T) {
	renterID := domain.NewID()
	propertyID := domain.NewID()
	unitID1 := domain.NewID()
	unitID2 := domain.NewID()
	renter := buildRenter(renterID)

	lease1 := buildLeaseForRenter(renterID, propertyID)
	lease1.UnitID = &unitID1
	lease2 := buildLeaseForRenter(renterID, propertyID)
	lease2.UnitID = &unitID2

	paymentRepo := &mockRentPaymentRepo{}
	leaseRepo := &renterMockLeaseRepo{
		activeLeases: []*rentalDomain.Lease{lease1, lease2},
	}
	renterRepo := &mockRenterRepo{renter: renter}
	p := newProcessorWithRenterRepo(paymentRepo, leaseRepo, renterRepo)

	ctx := context.Background()
	rec := map[string]string{
		"renter_code": "R001",
		"property_id": propertyID.String(), // UUID
		"unit_id":     unitID1.String(),    // UUID
		"amount_due":  "150000",
		"amount_paid": "150000",
		"currency":    "XOF",
		"due_date":    "2024-01-01",
		"paid_date":   "2024-01-05",
		"status":      "paid",
	}

	result, err := p.ProcessRecord(ctx, rec, fixedTenantID, fixedUserID, defaultPaymentOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success, got: %v %v", result.ValidationErrors, result.ProcessingErrors)
	}
	// Should have created one payment for lease1
	if len(paymentRepo.created) != 1 {
		t.Errorf("expected 1 payment created, got %d", len(paymentRepo.created))
	}
}

// ---------------------------------------------------------------------------
// TestResolveLease_AmbiguousRenterCode — multiple leases, no property → error.
// ---------------------------------------------------------------------------

func TestResolveLease_AmbiguousRenterCode(t *testing.T) {
	renterID := domain.NewID()
	renter := buildRenter(renterID)

	lease1 := buildLeaseForRenter(renterID, domain.NewID())
	lease2 := buildLeaseForRenter(renterID, domain.NewID())

	paymentRepo := &mockRentPaymentRepo{}
	leaseRepo := &renterMockLeaseRepo{
		activeLeases: []*rentalDomain.Lease{lease1, lease2},
	}
	renterRepo := &mockRenterRepo{renter: renter}
	p := newProcessorWithRenterRepo(paymentRepo, leaseRepo, renterRepo)

	ctx := context.Background()
	rec := map[string]string{
		"renter_code": "R001",
		// no property_id → ambiguous
		"amount_due":  "150000",
		"amount_paid": "150000",
		"currency":    "XOF",
		"due_date":    "2024-01-01",
		"paid_date":   "2024-01-05",
		"status":      "paid",
	}

	result, err := p.ProcessRecord(ctx, rec, fixedTenantID, fixedUserID, defaultPaymentOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Success {
		t.Error("expected failure due to ambiguous renter code (multiple leases, no property), got success")
	}
	if len(result.ProcessingErrors) == 0 {
		t.Error("expected processing error for ambiguous resolution")
	}
}

// ---------------------------------------------------------------------------
// TestResolveLease_AmbiguousPropertyMultiUnit — property matches 2 leases, no unit → error.
// ---------------------------------------------------------------------------

func TestResolveLease_AmbiguousPropertyMultiUnit(t *testing.T) {
	renterID := domain.NewID()
	propertyID := domain.NewID()
	unitID1 := domain.NewID()
	unitID2 := domain.NewID()
	renter := buildRenter(renterID)

	lease1 := buildLeaseForRenter(renterID, propertyID)
	lease1.UnitID = &unitID1
	lease2 := buildLeaseForRenter(renterID, propertyID)
	lease2.UnitID = &unitID2

	paymentRepo := &mockRentPaymentRepo{}
	leaseRepo := &renterMockLeaseRepo{
		activeLeases: []*rentalDomain.Lease{lease1, lease2},
	}
	renterRepo := &mockRenterRepo{renter: renter}
	p := newProcessorWithRenterRepo(paymentRepo, leaseRepo, renterRepo)

	ctx := context.Background()
	rec := map[string]string{
		"renter_code": "R001",
		"property_id": propertyID.String(), // matches both leases
		// no unit_id → ambiguous
		"amount_due":  "150000",
		"amount_paid": "150000",
		"currency":    "XOF",
		"due_date":    "2024-01-01",
		"paid_date":   "2024-01-05",
		"status":      "paid",
	}

	result, err := p.ProcessRecord(ctx, rec, fixedTenantID, fixedUserID, defaultPaymentOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Success {
		t.Error("expected failure due to ambiguous unit, got success")
	}
	if len(result.ProcessingErrors) == 0 {
		t.Error("expected processing error asking for unit_id")
	}
}

// ---------------------------------------------------------------------------
// TestResolveLease_RenterNotFound — invalid renter_code → processing error.
// ---------------------------------------------------------------------------

func TestResolveLease_RenterNotFound(t *testing.T) {
	paymentRepo := &mockRentPaymentRepo{}
	leaseRepo := &renterMockLeaseRepo{}
	renterRepo := &mockRenterRepo{
		renterErr: fmt.Errorf("renter not found"),
	}
	p := newProcessorWithRenterRepo(paymentRepo, leaseRepo, renterRepo)

	ctx := context.Background()
	rec := map[string]string{
		"renter_code": "INVALID",
		"amount_due":  "150000",
		"amount_paid": "150000",
		"currency":    "XOF",
		"due_date":    "2024-01-01",
		"paid_date":   "2024-01-05",
		"status":      "paid",
	}

	result, err := p.ProcessRecord(ctx, rec, fixedTenantID, fixedUserID, defaultPaymentOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Success {
		t.Error("expected failure for unknown renter_code, got success")
	}
	if len(result.ProcessingErrors) == 0 {
		t.Error("expected processing error when renter is not found")
	}
}

// TestProcessRecord_SkipLedgerFalse_SetsLedgerStatusPending is a regression
// guard for the inverted-logic bug observed on Butler Homes (2026-05-17):
// skip_ledger=FALSE was setting ledger_status="posted" immediately, causing
// the end-of-job PostToLedger auto-trigger to skip every payment as
// "already posted" (job report showed skipped=7541 with posted=0).
//
// Correct semantic: skip_ledger=FALSE means the operator WANTS posting →
// status must be "pending" so PostToLedger picks it up.
func TestProcessRecord_SkipLedgerFalse_SetsLedgerStatusPending(t *testing.T) {
	paymentRepo := &mockRentPaymentRepo{}
	leaseRepo := &mockLeaseRepo{lease: buildLease()}
	p := newTestRenterPaymentProcessor(paymentRepo, leaseRepo)

	job := &importDomain.ImportJob{}
	job.ID = domain.NewID()
	if err := p.PreProcess(context.Background(), job); err != nil {
		t.Fatalf("PreProcess: %v", err)
	}

	rec := validPaymentRecord()
	rec["skip_ledger"] = "false"

	_, err := p.ProcessRecord(context.Background(), rec, fixedTenantID, fixedUserID, defaultPaymentOptions())
	if err != nil {
		t.Fatalf("ProcessRecord: %v", err)
	}
	if len(paymentRepo.created) != 1 {
		t.Fatalf("expected 1 created payment, got %d", len(paymentRepo.created))
	}

	got := paymentRepo.created[0]
	if got.LedgerStatus != "pending" {
		t.Errorf("ledger_status: got %q, want %q (skip_ledger=false means the auto-trigger must pick it up)", got.LedgerStatus, "pending")
	}
}

// TestProcessRecord_SkipLedgerTrue_SetsLedgerStatusSkipped verifies the
// other direction: when operator explicitly opts out of posting, the row
// should be marked "skipped" so the auto-trigger leaves it alone.
func TestProcessRecord_SkipLedgerTrue_SetsLedgerStatusSkipped(t *testing.T) {
	paymentRepo := &mockRentPaymentRepo{}
	leaseRepo := &mockLeaseRepo{lease: buildLease()}
	p := newTestRenterPaymentProcessor(paymentRepo, leaseRepo)

	job := &importDomain.ImportJob{}
	job.ID = domain.NewID()
	if err := p.PreProcess(context.Background(), job); err != nil {
		t.Fatalf("PreProcess: %v", err)
	}

	rec := validPaymentRecord()
	rec["skip_ledger"] = "true"

	_, err := p.ProcessRecord(context.Background(), rec, fixedTenantID, fixedUserID, defaultPaymentOptions())
	if err != nil {
		t.Fatalf("ProcessRecord: %v", err)
	}
	got := paymentRepo.created[0]
	if got.LedgerStatus != "skipped" {
		t.Errorf("ledger_status: got %q, want %q (skip_ledger=true means operator opted out)", got.LedgerStatus, "skipped")
	}
}

// TestProcessRecord_StampsImportJobID verifies that ProcessRecord stamps the
// import job ID stored by PreProcess onto every persisted payment. Without
// this, the end-of-job auto-trigger's getPaymentsByImportJob filter matches
// nothing and total_requested=0 (the original symptom on Butler).
func TestProcessRecord_StampsImportJobID(t *testing.T) {
	paymentRepo := &mockRentPaymentRepo{}
	leaseRepo := &mockLeaseRepo{lease: buildLease()}
	p := newTestRenterPaymentProcessor(paymentRepo, leaseRepo)

	job := &importDomain.ImportJob{}
	job.ID = domain.NewID()
	if err := p.PreProcess(context.Background(), job); err != nil {
		t.Fatalf("PreProcess: %v", err)
	}

	rec := validPaymentRecord()
	_, err := p.ProcessRecord(context.Background(), rec, fixedTenantID, fixedUserID, defaultPaymentOptions())
	if err != nil {
		t.Fatalf("ProcessRecord: %v", err)
	}

	got := paymentRepo.created[0]
	if got.ImportJobID == nil {
		t.Fatal("ImportJobID is nil — auto-trigger filter would skip this payment (Butler bug)")
	}
	if *got.ImportJobID != job.ID.String() {
		t.Errorf("ImportJobID: got %q, want %q", *got.ImportJobID, job.ID.String())
	}
}

// ---------------------------------------------------------------------------
// F2 payment_method regression guard for renter payment processor
// The renter payment processor delegates to a catalog; when catalog is nil it
// accepts any non-empty value (legacy path). These tests verify that the
// nil-catalog path does NOT reject bank_deposit, and that explicit domain
// enum values are accepted when catalog is absent.
// ---------------------------------------------------------------------------

// TestRenterPayment_PaymentMethod_BankDepositAccepted_NilCatalog verifies the
// primary KCRA regression: bank_deposit must not be rejected when no catalog
// is wired (legacy / backward-compatible path).
func TestRenterPayment_PaymentMethod_BankDepositAccepted_NilCatalog(t *testing.T) {
	// No catalog wired → ValidateRecord must accept any non-empty method string.
	p := newTestRenterPaymentProcessor(&mockRentPaymentRepo{}, &mockLeaseRepo{lease: buildLease()})

	rec := validPaymentRecord()
	rec["payment_method"] = "bank_deposit"
	rec["status"] = "paid"
	rec["paid_date"] = "2024-01-15"

	errs := p.ValidateRecord(context.Background(), rec)
	for _, e := range errs {
		if e.Column == "payment_method" {
			t.Errorf("bank_deposit must be accepted with nil catalog; got error: %s", e.Message)
		}
	}
}

// TestRenterPayment_PaymentMethod_AllDomainValuesAccepted_NilCatalog verifies
// that every value in the domain PaymentMethod enum is accepted (nil-catalog path).
func TestRenterPayment_PaymentMethod_AllDomainValuesAccepted_NilCatalog(t *testing.T) {
	p := newTestRenterPaymentProcessor(&mockRentPaymentRepo{}, &mockLeaseRepo{lease: buildLease()})

	methods := []string{
		"card", "bank_transfer", "bank_deposit",
		"orange_money", "wave", "moov_money",
		"crypto", "cash", "check",
	}

	baseRec := validPaymentRecord()
	baseRec["status"] = "paid"
	baseRec["paid_date"] = "2024-01-15"

	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			rec := make(map[string]string, len(baseRec))
			for k, v := range baseRec {
				rec[k] = v
			}
			rec["payment_method"] = method
			errs := p.ValidateRecord(context.Background(), rec)
			for _, e := range errs {
				if e.Column == "payment_method" {
					t.Errorf("method %q must be accepted (nil catalog); error: %s", method, e.Message)
				}
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Bug B Phase 1 — installment summing on existing source='import' rows
// ---------------------------------------------------------------------------

// preSeedImportedPayment builds a rent_payment row that mimics what the
// importer would have written for the first CSV row of a given (lease,
// due_date) — source='import', amount_paid > 0, status='partial'.
func preSeedImportedPayment(t *testing.T, leaseID domain.ID, due time.Time, amountDue, amountPaid int64, currency string) *rentalDomain.RentPayment {
	t.Helper()
	rp, err := rentalDomain.NewRentPayment(
		leaseID,
		domain.Money{Amount: amountDue, Currency: currency},
		due,
		fixedTenantID,
		fixedUserID,
	)
	if err != nil {
		t.Fatalf("pre-seed: NewRentPayment failed: %v", err)
	}
	rp.ID = domain.NewID()
	rp.Source = "import"
	if err := rp.RecordPayment(domain.Money{Amount: amountPaid, Currency: currency}, "cash", "PRESEED", fixedUserID); err != nil {
		t.Fatalf("pre-seed: RecordPayment failed: %v", err)
	}
	return rp
}

// TestProcessRecord_InstallmentSum_SumsAmountPaid covers Ndzie-Claudia-style
// installments: legacy CSV emits two rows for the same (lease, due_date),
// each with a positive amount_paid. The processor must adopt the existing
// rent_payment and ACCUMULATE the new amount via RecordPayment — not skip
// the row (the bug) and not create a sibling.
func TestProcessRecord_InstallmentSum_SumsAmountPaid(t *testing.T) {
	due := time.Date(2025, 9, 1, 0, 0, 0, 0, time.UTC)
	existing := preSeedImportedPayment(t, fixedLeaseID, due, 200000, 80000, "XOF")
	key := fixedLeaseID.String() + ":" + due.Format("2006-01-02")

	paymentRepo := &mockRentPaymentRepo{
		existingByDueDate: map[string]*rentalDomain.RentPayment{key: existing},
	}
	leaseRepo := &mockLeaseRepo{lease: buildLease()}
	p := newTestRenterPaymentProcessor(paymentRepo, leaseRepo)

	rec := validPaymentRecord()
	rec["amount_due"] = "200000"
	rec["amount_paid"] = "70000"
	rec["due_date"] = "2025-09-01"
	rec["paid_date"] = "2025-09-15"
	rec["status"] = "partial"

	result, err := p.ProcessRecord(context.Background(), rec, fixedTenantID, fixedUserID, defaultPaymentOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Fatalf("expected success=true; validation=%v processing=%v", result.ValidationErrors, result.ProcessingErrors)
	}
	if result.Action == importDomain.ImportActionSkipped {
		t.Fatal("dup-skip regression: installment must NOT be marked Skipped — it must sum into the existing row")
	}
	if len(paymentRepo.created) != 0 {
		t.Errorf("expected no new rows (installment summed into existing), got %d created", len(paymentRepo.created))
	}

	if existing.AmountPaid.Amount != 150000 {
		t.Errorf("amount_paid should accumulate to 80,000 + 70,000 = 150,000; got %d", existing.AmountPaid.Amount)
	}
	if existing.Status != rentalDomain.PaymentStatusPartial {
		t.Errorf("status should be partial (150k < 200k due); got %s", existing.Status)
	}
}

// TestProcessRecord_InstallmentSum_FlipsToPaidWhenCumulativeMeetsDue covers
// the proposal Q2 case: two installments whose cumulative total equals the
// due amount → status flips from partial to paid.
func TestProcessRecord_InstallmentSum_FlipsToPaidWhenCumulativeMeetsDue(t *testing.T) {
	due := time.Date(2025, 10, 1, 0, 0, 0, 0, time.UTC)
	existing := preSeedImportedPayment(t, fixedLeaseID, due, 200000, 80000, "XOF") // partial after seed
	key := fixedLeaseID.String() + ":" + due.Format("2006-01-02")

	paymentRepo := &mockRentPaymentRepo{
		existingByDueDate: map[string]*rentalDomain.RentPayment{key: existing},
	}
	leaseRepo := &mockLeaseRepo{lease: buildLease()}
	p := newTestRenterPaymentProcessor(paymentRepo, leaseRepo)

	rec := validPaymentRecord()
	rec["amount_due"] = "200000"
	rec["amount_paid"] = "120000" // 80k + 120k = 200k = full
	rec["due_date"] = "2025-10-01"
	rec["paid_date"] = "2025-10-20"
	rec["status"] = "paid"

	if _, err := p.ProcessRecord(context.Background(), rec, fixedTenantID, fixedUserID, defaultPaymentOptions()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if existing.AmountPaid.Amount != 200000 {
		t.Errorf("amount_paid should sum to 200,000; got %d", existing.AmountPaid.Amount)
	}
	if existing.Status != rentalDomain.PaymentStatusPaid {
		t.Errorf("status should flip to paid when cumulative equals due; got %s", existing.Status)
	}
}

// TestProcessRecord_InstallmentSum_OverpaidWhenCumulativeExceedsDue covers
// the Ndzie Claudia case from the proposal — two CSV rows each carrying the
// full 690k due → cumulative 1,380,000 → status='overpaid'. The 690k excess
// shows up as a renter-account credit at the ledger layer (separately
// asserted by the financial module's tests; out of this test's scope).
func TestProcessRecord_InstallmentSum_OverpaidWhenCumulativeExceedsDue(t *testing.T) {
	due := time.Date(2025, 9, 1, 0, 0, 0, 0, time.UTC)
	existing := preSeedImportedPayment(t, fixedLeaseID, due, 690000, 690000, "XOF") // already paid
	key := fixedLeaseID.String() + ":" + due.Format("2006-01-02")

	paymentRepo := &mockRentPaymentRepo{
		existingByDueDate: map[string]*rentalDomain.RentPayment{key: existing},
	}
	leaseRepo := &mockLeaseRepo{lease: buildLease()}
	p := newTestRenterPaymentProcessor(paymentRepo, leaseRepo)

	// Second CSV row for the same period — full payment AGAIN (Ndzie case).
	rec := validPaymentRecord()
	rec["amount_due"] = "690000"
	rec["amount_paid"] = "690000"
	rec["due_date"] = "2025-09-01"
	rec["paid_date"] = "2025-09-29"
	rec["status"] = "paid"

	result, err := p.ProcessRecord(context.Background(), rec, fixedTenantID, fixedUserID, defaultPaymentOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Fatalf("expected success=true; processing=%v", result.ProcessingErrors)
	}
	if result.Action == importDomain.ImportActionSkipped {
		t.Fatal("overpayment dup must NOT be skipped — it must accumulate")
	}
	if existing.AmountPaid.Amount != 1380000 {
		t.Errorf("amount_paid should accumulate to 690,000 + 690,000 = 1,380,000; got %d", existing.AmountPaid.Amount)
	}
	if existing.Status != rentalDomain.PaymentStatusOverpaid {
		t.Errorf("status should flip to overpaid when cumulative > due; got %s", existing.Status)
	}
}

// TestProcessRecord_InstallmentSum_RejectsCurrencyMismatch covers proposal
// Q3 — mixed currencies per (lease, due_date) must be rejected as a per-row
// validation error, not silently skipped.
func TestProcessRecord_InstallmentSum_RejectsCurrencyMismatch(t *testing.T) {
	due := time.Date(2025, 9, 1, 0, 0, 0, 0, time.UTC)
	existing := preSeedImportedPayment(t, fixedLeaseID, due, 200000, 80000, "XOF")
	key := fixedLeaseID.String() + ":" + due.Format("2006-01-02")

	paymentRepo := &mockRentPaymentRepo{
		existingByDueDate: map[string]*rentalDomain.RentPayment{key: existing},
	}
	leaseRepo := &mockLeaseRepo{lease: buildLease()}
	p := newTestRenterPaymentProcessor(paymentRepo, leaseRepo)

	rec := validPaymentRecord()
	rec["amount_due"] = "200"
	rec["amount_paid"] = "50"
	rec["currency"] = "EUR"
	rec["due_date"] = "2025-09-01"
	rec["paid_date"] = "2025-09-15"

	result, err := p.ProcessRecord(context.Background(), rec, fixedTenantID, fixedUserID, defaultPaymentOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.ProcessingErrors) == 0 {
		t.Fatal("expected a processing error for currency mismatch on installment, got none (silent skip regression)")
	}
	gotMsg := result.ProcessingErrors[0].Message
	if !contains(gotMsg, "currency") {
		t.Errorf("expected error to mention currency, got %q", gotMsg)
	}
	// Existing row must not be mutated.
	if existing.AmountPaid.Amount != 80000 {
		t.Errorf("amount_paid must not change on currency mismatch; got %d (was 80,000)", existing.AmountPaid.Amount)
	}
}

// contains is a tiny helper so the test reads cleanly without dragging in
// strings.Contains across the file.
func contains(s, sub string) bool {
	return strings.Contains(s, sub)
}

// ---------------------------------------------------------------------------
// Bug B Phase 2 — per-installment inline ledger posting
// ---------------------------------------------------------------------------

// recordedPost captures one PostInstallment call for assertion.
type recordedPost struct {
	paymentID          string
	jobID              string
	amount             int64
	transactionRef     string
	isFirstInstallment bool
	paymentMethod      string
}

// stubInstallmentPoster records every PostInstallment call and returns nil
// (success). Tests inspect the captured calls to verify per-installment
// posting semantics.
type stubInstallmentPoster struct {
	calls []recordedPost
}

func (s *stubInstallmentPoster) PostInstallment(
	_ context.Context,
	payment *rentalDomain.RentPayment,
	spec importServices.InstallmentSpec,
	importJobID string,
	_, _ domain.ID,
) error {
	s.calls = append(s.calls, recordedPost{
		paymentID:          payment.ID.String(),
		jobID:              importJobID,
		amount:             spec.Amount.Amount,
		transactionRef:     spec.TransactionReference,
		isFirstInstallment: spec.IsFirstInstallment,
		paymentMethod:      spec.PaymentMethod,
	})
	return nil
}

// TestProcessRecord_Phase2_FirstInstallmentPostsFull verifies that a fresh
// CSV row for a never-seen (lease, due_date) triggers PostInstallment with
// IsFirstInstallment=true (full 4-leg projection).
func TestProcessRecord_Phase2_FirstInstallmentPostsFull(t *testing.T) {
	paymentRepo := &mockRentPaymentRepo{}
	leaseRepo := &mockLeaseRepo{lease: buildLease()}
	poster := &stubInstallmentPoster{}
	p := newTestRenterPaymentProcessor(paymentRepo, leaseRepo).WithInstallmentPoster(poster)

	rec := validPaymentRecord()
	rec["amount_due"] = "200000"
	rec["amount_paid"] = "80000"
	rec["due_date"] = "2025-09-01"
	rec["paid_date"] = "2025-09-05"
	rec["status"] = "partial"
	rec["payment_method"] = "cash"
	rec["transaction_reference"] = "LEG-9001"
	rec["skip_ledger"] = "false" // opt into inline posting (default is true=skipped)

	result, err := p.ProcessRecord(context.Background(), rec, fixedTenantID, fixedUserID, defaultPaymentOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Fatalf("expected success=true; got %+v", result.ProcessingErrors)
	}

	if len(poster.calls) != 1 {
		t.Fatalf("expected exactly 1 PostInstallment call, got %d", len(poster.calls))
	}
	c := poster.calls[0]
	if !c.isFirstInstallment {
		t.Error("first row for (lease, due_date) must set IsFirstInstallment=true")
	}
	if c.amount != 80000 {
		t.Errorf("expected installment amount=80000, got %d", c.amount)
	}
	if c.transactionRef != "LEG-9001" {
		t.Errorf("expected transactionRef from CSV, got %q", c.transactionRef)
	}
	if c.paymentMethod != "cash" {
		t.Errorf("expected paymentMethod=cash, got %q", c.paymentMethod)
	}
}

// TestProcessRecord_Phase2_SecondInstallmentPostsPaymentOnly verifies that a
// second CSV row for the same (lease, due_date) triggers PostInstallment with
// IsFirstInstallment=false (so the projector emits rent_legs=payment_only,
// no charge leg — preventing the renter from being re-charged the full
// period on every installment).
func TestProcessRecord_Phase2_SecondInstallmentPostsPaymentOnly(t *testing.T) {
	due := time.Date(2025, 9, 1, 0, 0, 0, 0, time.UTC)
	existing := preSeedImportedPayment(t, fixedLeaseID, due, 200000, 80000, "XOF")
	key := fixedLeaseID.String() + ":" + due.Format("2006-01-02")

	paymentRepo := &mockRentPaymentRepo{
		existingByDueDate: map[string]*rentalDomain.RentPayment{key: existing},
	}
	leaseRepo := &mockLeaseRepo{lease: buildLease()}
	poster := &stubInstallmentPoster{}
	p := newTestRenterPaymentProcessor(paymentRepo, leaseRepo).WithInstallmentPoster(poster)

	rec := validPaymentRecord()
	rec["amount_due"] = "200000"
	rec["amount_paid"] = "70000"
	rec["due_date"] = "2025-09-01"
	rec["paid_date"] = "2025-09-15"
	rec["status"] = "partial"
	rec["payment_method"] = "wave"
	rec["transaction_reference"] = "LEG-9002"
	rec["skip_ledger"] = "false"

	_, err := p.ProcessRecord(context.Background(), rec, fixedTenantID, fixedUserID, defaultPaymentOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(poster.calls) != 1 {
		t.Fatalf("expected exactly 1 PostInstallment call (the 2nd installment), got %d", len(poster.calls))
	}
	c := poster.calls[0]
	if c.isFirstInstallment {
		t.Error("subsequent installment must set IsFirstInstallment=false")
	}
	if c.amount != 70000 {
		t.Errorf("expected installment amount=70000 (this row only, NOT the cumulative 150k); got %d", c.amount)
	}
	if c.transactionRef != "LEG-9002" {
		t.Errorf("expected transactionRef from the second CSV row, got %q", c.transactionRef)
	}
	if c.paymentMethod != "wave" {
		t.Errorf("expected paymentMethod=wave (latest installment's method); got %q", c.paymentMethod)
	}
}

// TestProcessRecord_Phase2_PosterSkippedWhenNotWired verifies graceful
// fallback when no InstallmentPoster is wired — the processor behaves as
// pre-Phase-2 (end-of-job drain handles posting cumulatively).
func TestProcessRecord_Phase2_PosterSkippedWhenNotWired(t *testing.T) {
	paymentRepo := &mockRentPaymentRepo{}
	leaseRepo := &mockLeaseRepo{lease: buildLease()}
	p := newTestRenterPaymentProcessor(paymentRepo, leaseRepo) // no poster wired

	rec := validPaymentRecord()
	rec["amount_due"] = "100000"
	rec["amount_paid"] = "100000"
	rec["status"] = "paid"
	rec["skip_ledger"] = "false" // ensure ledger_status starts as "pending"

	result, err := p.ProcessRecord(context.Background(), rec, fixedTenantID, fixedUserID, defaultPaymentOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Fatalf("expected success without poster wired; got %+v", result.ProcessingErrors)
	}
	if len(paymentRepo.created) != 1 {
		t.Errorf("expected 1 rent_payment created, got %d", len(paymentRepo.created))
	}
	// ledger_status should remain 'pending' (drain handles it later).
	if paymentRepo.created[0].LedgerStatus != "pending" {
		t.Errorf("without poster, ledger_status must remain 'pending' for the drain; got %q",
			paymentRepo.created[0].LedgerStatus)
	}
}

// ---------------------------------------------------------------------------
// IF-9 — per-lease ledger-feeder exclusivity (docs/BACKLOG.md §A IF-9)
// ---------------------------------------------------------------------------

// TestProcessRecord_Phase2_InvoiceModeLease_SkipsSchedulePost is the RED→GREEN
// proof for gate #2 (legacy path): when the lease is BillingModeInvoice, the
// schedule-driven 4-leg projection (PostInstallment) must NOT fire — the
// invoice ledger poster owns renter_accounts for this lease instead (posted
// via maybeSettleInlineInvoice elsewhere in this same row's processing).
//
// Note: this test does not assert the row's final ledger_status. With
// skip_ledger=false, ProcessRecord's legacy tail unconditionally also calls
// postToLedger (line ~1299), which resets ledger_status to "pending" AFTER
// the installment-posting block regardless of billing mode — a pre-existing
// behaviour this test leaves untouched. The invariant IF-9 cares about is
// exclusively "did the schedule feeder post", i.e. poster.calls.
func TestProcessRecord_Phase2_InvoiceModeLease_SkipsSchedulePost(t *testing.T) {
	paymentRepo := &mockRentPaymentRepo{}
	invoiceModeLease := buildLease()
	invoiceModeLease.BillingMode = rentalDomain.BillingModeInvoice
	leaseRepo := &mockLeaseRepo{lease: invoiceModeLease}
	poster := &stubInstallmentPoster{}
	p := newTestRenterPaymentProcessor(paymentRepo, leaseRepo).WithInstallmentPoster(poster)

	rec := validPaymentRecord()
	rec["amount_due"] = "150000"
	rec["amount_paid"] = "150000"
	rec["status"] = "paid"
	rec["transaction_reference"] = "IF9-LEG-1"
	rec["skip_ledger"] = "false" // opt into inline posting — would post if schedule-mode

	result, err := p.ProcessRecord(context.Background(), rec, fixedTenantID, fixedUserID, defaultPaymentOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Fatalf("expected success=true; got %+v", result.ProcessingErrors)
	}

	if len(poster.calls) != 0 {
		t.Fatalf("expected 0 PostInstallment calls for an invoice-mode lease, got %d: %+v", len(poster.calls), poster.calls)
	}
	if len(paymentRepo.created) != 1 {
		t.Fatalf("expected exactly 1 created payment row, got %d", len(paymentRepo.created))
	}
}

// TestProcessRecord_Phase2_ScheduleModeLease_StillPosts is the control case
// for the test above: an explicit BillingModeSchedule lease (not just the
// zero-value default used elsewhere in this file) must still post via
// PostInstallment exactly like before IF-9 — proves the gate is additive, not
// a regression on the default path.
func TestProcessRecord_Phase2_ScheduleModeLease_StillPosts(t *testing.T) {
	paymentRepo := &mockRentPaymentRepo{}
	scheduleModeLease := buildLease()
	scheduleModeLease.BillingMode = rentalDomain.BillingModeSchedule
	leaseRepo := &mockLeaseRepo{lease: scheduleModeLease}
	poster := &stubInstallmentPoster{}
	p := newTestRenterPaymentProcessor(paymentRepo, leaseRepo).WithInstallmentPoster(poster)

	rec := validPaymentRecord()
	rec["amount_due"] = "150000"
	rec["amount_paid"] = "150000"
	rec["status"] = "paid"
	rec["transaction_reference"] = "IF9-LEG-2"
	rec["skip_ledger"] = "false"

	result, err := p.ProcessRecord(context.Background(), rec, fixedTenantID, fixedUserID, defaultPaymentOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Fatalf("expected success=true; got %+v", result.ProcessingErrors)
	}
	if len(poster.calls) != 1 {
		t.Fatalf("expected exactly 1 PostInstallment call for a schedule-mode lease, got %d", len(poster.calls))
	}
}

// ---------------------------------------------------------------------------
// Server-side legacy-id resolution (internal-legacy-id-resolution.md)
// resolveLease Priority 0 — additive, authoritative only when lease_id is blank.
// ---------------------------------------------------------------------------

// TestResolveLease_ByLegacyTriangulation — no lease_id/renter_code; the (legacy_renter_id,
// legacy_unit_id) pair resolves the lease via the prefetched maps (the KCRA path).
func TestResolveLease_ByLegacyTriangulation(t *testing.T) {
	target := buildLease()
	p := newTestRenterPaymentProcessor(&mockRentPaymentRepo{}, &mockLeaseRepo{lease: target})
	p.legacyMaps = &resolvers.LegacyEntityMaps{
		LeaseByRenterUnit: map[string]domain.ID{"133\x1f30": target.ID},
	}

	lease, err := p.resolveLease(context.Background(), map[string]string{
		"legacy_renter_id": "133", "legacy_unit_id": "30",
	}, fixedTenantID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if lease == nil || lease.ID != target.ID {
		t.Errorf("expected triangulated lease %s, got %v", target.ID, lease)
	}
}

// TestResolveLease_ByLegacyLeaseID — a direct legacy_lease_id resolves (non-KCRA customers).
func TestResolveLease_ByLegacyLeaseID(t *testing.T) {
	target := buildLease()
	p := newTestRenterPaymentProcessor(&mockRentPaymentRepo{}, &mockLeaseRepo{lease: target})
	p.legacyMaps = &resolvers.LegacyEntityMaps{
		LeaseByLegacyID: map[string]domain.ID{"L-900": target.ID},
	}

	lease, err := p.resolveLease(context.Background(), map[string]string{"legacy_lease_id": "L-900"}, fixedTenantID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if lease == nil || lease.ID != target.ID {
		t.Errorf("expected legacy lease %s, got %v", target.ID, lease)
	}
}

// TestResolveLease_LegacyPresentButUnresolvedErrors — legacy ids present but not in the maps is an
// error (reject), never a silent fall-through to the business-key paths.
func TestResolveLease_LegacyPresentButUnresolvedErrors(t *testing.T) {
	p := newTestRenterPaymentProcessor(&mockRentPaymentRepo{}, &mockLeaseRepo{lease: buildLease()})
	p.legacyMaps = &resolvers.LegacyEntityMaps{LeaseByRenterUnit: map[string]domain.ID{}} // empty

	_, err := p.resolveLease(context.Background(), map[string]string{
		"legacy_renter_id": "999", "legacy_unit_id": "888",
	}, fixedTenantID)
	if err == nil {
		t.Fatal("expected error for unresolved legacy ids, got nil")
	}
}

// TestResolveLease_PopulatedLeaseIDSkipsLegacy — a populated lease_id (bundle flow during transition)
// takes the lease_id path; the legacy branch is skipped even though the maps would NOT resolve.
func TestResolveLease_PopulatedLeaseIDSkipsLegacy(t *testing.T) {
	target := buildLease()
	p := newTestRenterPaymentProcessor(&mockRentPaymentRepo{}, &mockLeaseRepo{lease: target})
	p.legacyMaps = &resolvers.LegacyEntityMaps{LeaseByRenterUnit: map[string]domain.ID{}} // empty — would error if entered

	lease, err := p.resolveLease(context.Background(), map[string]string{
		"lease_id":         target.ID.String(),
		"legacy_renter_id": "999", "legacy_unit_id": "888", // present but ignored because lease_id is set
	}, fixedTenantID)
	if err != nil {
		t.Fatalf("unexpected error (legacy branch should have been skipped): %v", err)
	}
	if lease == nil || lease.ID != target.ID {
		t.Errorf("expected lease_id path lease %s, got %v", target.ID, lease)
	}
}
