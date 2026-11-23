package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ─── Mocks ───────────────────────────────────────────────────────────────────

type mockRentPaymentRepo struct {
	rentalDomain.RentPaymentRepository // embed for the methods we don't override

	applicationsByReceipt map[string][]rentalDomain.ApplicationLocation
	rowsByIndex           map[int]*rentalDomain.RentPayment // (period_index → row); status filter ignored
	paidRowsByIndex       map[int]*rentalDomain.RentPayment // separate map for status=paid lookup
	oldestUnpaid          *rentalDomain.RentPayment

	// observability
	findByIndexCalls   int
	findByReceiptCalls int
	findOldestCalls    int
}

func (m *mockRentPaymentRepo) FindApplicationByReceiptID(
	_ context.Context, _ sharedDomain.ID, receiptID string, _ sharedDomain.ID,
) ([]rentalDomain.ApplicationLocation, error) {
	m.findByReceiptCalls++
	return m.applicationsByReceipt[receiptID], nil
}

func (m *mockRentPaymentRepo) FindRecurringByIndex(
	_ context.Context, _ sharedDomain.ID, idx int, _ string,
	statuses []rentalDomain.PaymentStatus, _ sharedDomain.ID,
) (*rentalDomain.RentPayment, error) {
	m.findByIndexCalls++
	// Split paid vs unpaid based on the status filter.
	if len(statuses) == 1 && statuses[0] == rentalDomain.PaymentStatusPaid {
		return m.paidRowsByIndex[idx], nil
	}
	return m.rowsByIndex[idx], nil
}

func (m *mockRentPaymentRepo) FindOldestUnpaidRecurring(
	_ context.Context, _ sharedDomain.ID, _ string, _ sharedDomain.ID,
) (*rentalDomain.RentPayment, error) {
	m.findOldestCalls++
	return m.oldestUnpaid, nil
}

// ─────────────

type mockLeaseRepo struct {
	rentalDomain.LeaseRepository
	lease *rentalDomain.Lease
}

func (m *mockLeaseRepo) GetByIDWithTenant(
	_ context.Context, _ sharedDomain.ID, _ sharedDomain.ID,
) (*rentalDomain.Lease, error) {
	return m.lease, nil
}

// ─────────────

type mockResolver struct{}

func (mockResolver) Resolve(
	platformDefault rentalDomain.PaymentProfile,
	_ *rentalDomain.PaymentProfile,
	_ *rentalDomain.PaymentProfile,
	leaseOverride *rentalDomain.PaymentProfile,
) rentalDomain.PaymentProfile {
	if leaseOverride != nil {
		merged := platformDefault
		if leaseOverride.Frequency != "" {
			merged.Frequency = leaseOverride.Frequency
		}
		if leaseOverride.Basis != "" {
			merged.Basis = leaseOverride.Basis
		}
		return merged
	}
	return platformDefault
}

// ─────────────

type mockBootstrapper struct {
	willBootstrap map[int]*rentalDomain.RentPayment // (idx → row) — nil row means OOB
	calls         int
}

func (m *mockBootstrapper) EnsurePeriodGenerated(
	_ context.Context, _ *rentalDomain.Lease, idx int,
) (*rentalDomain.RentPayment, error) {
	m.calls++
	return m.willBootstrap[idx], nil
}

// ─── Test fixtures ───────────────────────────────────────────────────────────

func buildLease(startDate, endDate time.Time) *rentalDomain.Lease {
	return &rentalDomain.Lease{
		AggregateRoot: sharedDomain.AggregateRoot{
			Entity: sharedDomain.Entity{
				ID:       sharedDomain.MustParseID("33333333-3333-3333-3333-333333333333"),
				TenantID: sharedDomain.MustParseID(tenantA),
			},
		},
		StartDate:   startDate,
		EndDate:     endDate,
		MonthlyRent: sharedDomain.Money{Amount: 150000, Currency: "XOF"},
	}
}

func buildRow(periodIndex int, amountDue, amountPaid int64, status rentalDomain.PaymentStatus) *rentalDomain.RentPayment {
	idx := periodIndex
	return &rentalDomain.RentPayment{
		AggregateRoot: sharedDomain.AggregateRoot{
			Entity: sharedDomain.Entity{
				ID:       sharedDomain.NewID(),
				TenantID: sharedDomain.MustParseID(tenantA),
			},
		},
		LeaseID:     sharedDomain.MustParseID("33333333-3333-3333-3333-333333333333"),
		PeriodIndex: &idx,
		AmountDue:   sharedDomain.Money{Amount: amountDue, Currency: "XOF"},
		AmountPaid:  sharedDomain.Money{Amount: amountPaid, Currency: "XOF"},
		Status:      status,
		PaymentKind: rentalDomain.PaymentKindRecurring,
	}
}

// ─── Tests ───────────────────────────────────────────────────────────────────

// TestMatch_RequiresReceiptID — empty receipt_id is a programmer error.
func TestMatch_RequiresReceiptID(t *testing.T) {
	m := services.NewRecurringPaymentMatcher(
		&mockRentPaymentRepo{}, &mockLeaseRepo{}, mockResolver{}, services.NewNoopBootstrapper())
	_, err := m.Match(context.Background(),
		sharedDomain.MustParseID(tenantA), sharedDomain.MustParseID(leaseA),
		"", time.Now(), sharedDomain.Money{Amount: 1, Currency: "XOF"},
		rentalDomain.PolicyApplyToNext)
	if err == nil {
		t.Fatal("expected error for empty receiptID")
	}
}

// TestMatch_Duplicate — the receipt_id is already applied; return MatchDuplicate
// with the original landing location.
func TestMatch_Duplicate(t *testing.T) {
	existingRowID := sharedDomain.MustParseID("99999999-9999-9999-9999-999999999999")
	repo := &mockRentPaymentRepo{
		applicationsByReceipt: map[string][]rentalDomain.ApplicationLocation{
			"receipt-1": {{RentPaymentID: existingRowID, PeriodIndex: 3}},
		},
	}
	m := services.NewRecurringPaymentMatcher(repo, &mockLeaseRepo{
		lease: buildLease(time.Date(2025, time.January, 5, 0, 0, 0, 0, time.UTC), time.Time{}),
	}, mockResolver{}, services.NewNoopBootstrapper())

	got, err := m.Match(context.Background(),
		sharedDomain.MustParseID(tenantA), sharedDomain.MustParseID(leaseA),
		"receipt-1",
		time.Date(2025, time.March, 5, 0, 0, 0, 0, time.UTC),
		sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		rentalDomain.PolicyApplyToNext)
	if err != nil {
		t.Fatalf("Match: %v", err)
	}
	if got.Kind != services.MatchDuplicate {
		t.Errorf("Kind = %v, want MatchDuplicate", got.Kind)
	}
	if got.BoundRowID != existingRowID || got.BoundPeriod != 3 {
		t.Errorf("BoundRowID=%v BoundPeriod=%d, want (%v, 3)", got.BoundRowID, got.BoundPeriod, existingRowID)
	}
	if repo.findByReceiptCalls != 1 {
		t.Errorf("expected 1 idempotency call, got %d", repo.findByReceiptCalls)
	}
}

// TestMatch_OutOfBounds_PreLeaseStart — payment dated before lease.StartDate.
func TestMatch_OutOfBounds_PreLeaseStart(t *testing.T) {
	m := services.NewRecurringPaymentMatcher(
		&mockRentPaymentRepo{},
		&mockLeaseRepo{lease: buildLease(time.Date(2025, time.January, 5, 0, 0, 0, 0, time.UTC), time.Time{})},
		mockResolver{}, services.NewNoopBootstrapper())

	got, _ := m.Match(context.Background(),
		sharedDomain.MustParseID(tenantA), sharedDomain.MustParseID(leaseA),
		"receipt-X",
		time.Date(2024, time.December, 30, 0, 0, 0, 0, time.UTC),
		sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		rentalDomain.PolicyApplyToNext)
	if got.Kind != services.MatchOutOfBounds {
		t.Errorf("Kind = %v, want MatchOutOfBounds", got.Kind)
	}
}

// TestMatch_CurrencyMismatch — receipt currency != lease currency.
func TestMatch_CurrencyMismatch(t *testing.T) {
	m := services.NewRecurringPaymentMatcher(
		&mockRentPaymentRepo{},
		&mockLeaseRepo{lease: buildLease(time.Date(2025, time.January, 5, 0, 0, 0, 0, time.UTC), time.Time{})},
		mockResolver{}, services.NewNoopBootstrapper())

	got, _ := m.Match(context.Background(),
		sharedDomain.MustParseID(tenantA), sharedDomain.MustParseID(leaseA),
		"receipt-X",
		time.Date(2025, time.March, 5, 0, 0, 0, 0, time.UTC),
		sharedDomain.Money{Amount: 100, Currency: "USD"},
		rentalDomain.PolicyApplyToNext)
	if got.Kind != services.MatchUnscheduled {
		t.Errorf("Kind = %v, want MatchUnscheduled", got.Kind)
	}
	if got.ReviewReason == "" {
		t.Error("expected ReviewReason populated for currency mismatch")
	}
}

// TestMatch_CleanBind_FullAmount — receipt amount matches the row's
// remaining balance exactly. Common monthly happy path.
func TestMatch_CleanBind_FullAmount(t *testing.T) {
	row := buildRow(3, 150000, 0, rentalDomain.PaymentStatusPending)
	repo := &mockRentPaymentRepo{
		rowsByIndex: map[int]*rentalDomain.RentPayment{3: row},
	}
	m := services.NewRecurringPaymentMatcher(repo, &mockLeaseRepo{
		lease: buildLease(time.Date(2025, time.January, 5, 0, 0, 0, 0, time.UTC), time.Time{}),
	}, mockResolver{}, services.NewNoopBootstrapper())

	got, err := m.Match(context.Background(),
		sharedDomain.MustParseID(tenantA), sharedDomain.MustParseID(leaseA),
		"receipt-1",
		time.Date(2025, time.March, 5, 0, 0, 0, 0, time.UTC),
		sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		rentalDomain.PolicyApplyToNext)
	if err != nil {
		t.Fatalf("Match: %v", err)
	}
	if got.Kind != services.MatchCleanBind {
		t.Errorf("Kind = %v, want MatchCleanBind", got.Kind)
	}
	if got.BoundRowID != row.ID || got.BoundPeriod != 3 {
		t.Errorf("BoundRowID/Period mismatch: got (%v, %d)", got.BoundRowID, got.BoundPeriod)
	}
	if got.OverflowRow != (sharedDomain.ID{}) || got.OverflowAmt.Amount != 0 {
		t.Errorf("overflow should be zero on clean bind: %+v", got)
	}
}

// TestMatch_Overpay_ApplyToNext_Splits — receipt exceeds remaining; next
// period exists → split across two rows.
func TestMatch_Overpay_ApplyToNext_Splits(t *testing.T) {
	row3 := buildRow(3, 150000, 0, rentalDomain.PaymentStatusPending)
	row4 := buildRow(4, 150000, 0, rentalDomain.PaymentStatusPending)
	repo := &mockRentPaymentRepo{
		rowsByIndex: map[int]*rentalDomain.RentPayment{3: row3},
	}
	boots := &mockBootstrapper{
		willBootstrap: map[int]*rentalDomain.RentPayment{4: row4},
	}
	m := services.NewRecurringPaymentMatcher(repo, &mockLeaseRepo{
		lease: buildLease(time.Date(2025, time.January, 5, 0, 0, 0, 0, time.UTC), time.Time{}),
	}, mockResolver{}, boots)

	got, _ := m.Match(context.Background(),
		sharedDomain.MustParseID(tenantA), sharedDomain.MustParseID(leaseA),
		"receipt-1",
		time.Date(2025, time.March, 5, 0, 0, 0, 0, time.UTC),
		sharedDomain.Money{Amount: 200000, Currency: "XOF"},
		rentalDomain.PolicyApplyToNext)
	if got.Kind != services.MatchOverpay {
		t.Fatalf("Kind = %v, want MatchOverpay", got.Kind)
	}
	if got.BoundRowID != row3.ID || got.BoundPeriod != 3 {
		t.Errorf("bound row wrong: %+v", got)
	}
	if got.OverflowRow != row4.ID {
		t.Errorf("overflow row should be row4=%v, got %v", row4.ID, got.OverflowRow)
	}
	if got.OverflowAmt.Amount != 50000 {
		t.Errorf("overflow amt = %d, want 50000", got.OverflowAmt.Amount)
	}
}

// TestMatch_Overpay_ApplyToNext_NoNextPeriod — receipt exceeds remaining
// and bootstrap returns nil (lease ending) → falls back to hold-as-credit
// behaviour (OverflowRow zero + ReviewReason populated).
func TestMatch_Overpay_ApplyToNext_NoNextPeriod(t *testing.T) {
	row := buildRow(3, 150000, 0, rentalDomain.PaymentStatusPending)
	repo := &mockRentPaymentRepo{
		rowsByIndex: map[int]*rentalDomain.RentPayment{3: row},
	}
	boots := &mockBootstrapper{willBootstrap: map[int]*rentalDomain.RentPayment{}} // returns nil for any idx
	m := services.NewRecurringPaymentMatcher(repo, &mockLeaseRepo{
		lease: buildLease(time.Date(2025, time.January, 5, 0, 0, 0, 0, time.UTC), time.Time{}),
	}, mockResolver{}, boots)

	got, _ := m.Match(context.Background(),
		sharedDomain.MustParseID(tenantA), sharedDomain.MustParseID(leaseA),
		"receipt-1",
		time.Date(2025, time.March, 5, 0, 0, 0, 0, time.UTC),
		sharedDomain.Money{Amount: 200000, Currency: "XOF"},
		rentalDomain.PolicyApplyToNext)
	if got.Kind != services.MatchOverpay {
		t.Fatalf("Kind = %v, want MatchOverpay", got.Kind)
	}
	if got.OverflowRow != (sharedDomain.ID{}) {
		t.Errorf("OverflowRow should be zero when no next period: got %v", got.OverflowRow)
	}
	if got.OverflowAmt.Amount != 50000 {
		t.Errorf("OverflowAmt = %d, want 50000", got.OverflowAmt.Amount)
	}
	if got.ReviewReason == "" {
		t.Error("expected ReviewReason populated when falling back to credit")
	}
}

// TestMatch_Overpay_HoldAsCredit — explicit policy; no bootstrap call.
func TestMatch_Overpay_HoldAsCredit(t *testing.T) {
	row := buildRow(3, 150000, 0, rentalDomain.PaymentStatusPending)
	repo := &mockRentPaymentRepo{
		rowsByIndex: map[int]*rentalDomain.RentPayment{3: row},
	}
	boots := &mockBootstrapper{willBootstrap: map[int]*rentalDomain.RentPayment{}}
	m := services.NewRecurringPaymentMatcher(repo, &mockLeaseRepo{
		lease: buildLease(time.Date(2025, time.January, 5, 0, 0, 0, 0, time.UTC), time.Time{}),
	}, mockResolver{}, boots)

	got, _ := m.Match(context.Background(),
		sharedDomain.MustParseID(tenantA), sharedDomain.MustParseID(leaseA),
		"receipt-1",
		time.Date(2025, time.March, 5, 0, 0, 0, 0, time.UTC),
		sharedDomain.Money{Amount: 200000, Currency: "XOF"},
		rentalDomain.PolicyHoldAsCredit)
	if got.Kind != services.MatchOverpay {
		t.Fatalf("Kind = %v, want MatchOverpay", got.Kind)
	}
	if got.OverflowRow != (sharedDomain.ID{}) {
		t.Errorf("OverflowRow should be zero for hold-as-credit, got %v", got.OverflowRow)
	}
	if boots.calls != 0 {
		t.Errorf("bootstrapper should not be called for hold-as-credit policy; got %d calls", boots.calls)
	}
}

// TestMatch_Bootstrap_NewPeriod — no row at the derived period_index; no
// "paid" row either → bootstrap creates one.
func TestMatch_Bootstrap_NewPeriod(t *testing.T) {
	bootstrapped := buildRow(5, 150000, 0, rentalDomain.PaymentStatusPending)
	repo := &mockRentPaymentRepo{} // empty — no rows at any index
	boots := &mockBootstrapper{
		willBootstrap: map[int]*rentalDomain.RentPayment{5: bootstrapped},
	}
	m := services.NewRecurringPaymentMatcher(repo, &mockLeaseRepo{
		lease: buildLease(time.Date(2025, time.January, 5, 0, 0, 0, 0, time.UTC), time.Time{}),
	}, mockResolver{}, boots)

	got, _ := m.Match(context.Background(),
		sharedDomain.MustParseID(tenantA), sharedDomain.MustParseID(leaseA),
		"receipt-1",
		time.Date(2025, time.May, 5, 0, 0, 0, 0, time.UTC),
		sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		rentalDomain.PolicyApplyToNext)
	if got.Kind != services.MatchBootstrap {
		t.Errorf("Kind = %v, want MatchBootstrap", got.Kind)
	}
	if got.BoundRowID != bootstrapped.ID || got.BoundPeriod != 5 {
		t.Errorf("bound wrong: %+v", got)
	}
}

// TestMatch_DriftFallback — derived period's row is already PAID; matcher
// falls back to the oldest unpaid row (could be earlier period).
func TestMatch_DriftFallback(t *testing.T) {
	paidRow := buildRow(3, 150000, 150000, rentalDomain.PaymentStatusPaid)
	oldestUnpaid := buildRow(2, 150000, 0, rentalDomain.PaymentStatusOverdue) // older period still unpaid
	repo := &mockRentPaymentRepo{
		paidRowsByIndex: map[int]*rentalDomain.RentPayment{3: paidRow},
		oldestUnpaid:    oldestUnpaid,
	}
	m := services.NewRecurringPaymentMatcher(repo, &mockLeaseRepo{
		lease: buildLease(time.Date(2025, time.January, 5, 0, 0, 0, 0, time.UTC), time.Time{}),
	}, mockResolver{}, services.NewNoopBootstrapper())

	got, _ := m.Match(context.Background(),
		sharedDomain.MustParseID(tenantA), sharedDomain.MustParseID(leaseA),
		"receipt-1",
		time.Date(2025, time.March, 5, 0, 0, 0, 0, time.UTC),
		sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		rentalDomain.PolicyApplyToNext)
	if got.Kind != services.MatchDriftBind {
		t.Errorf("Kind = %v, want MatchDriftBind", got.Kind)
	}
	if got.BoundPeriod != 2 {
		t.Errorf("BoundPeriod = %d, want 2 (oldest unpaid)", got.BoundPeriod)
	}
}

// TestMatch_Unscheduled_AllPaid — derived row paid AND no other unpaid rows
// to drift to. The "operator already cleared this lease" edge case.
func TestMatch_Unscheduled_AllPaid(t *testing.T) {
	paidRow := buildRow(3, 150000, 150000, rentalDomain.PaymentStatusPaid)
	repo := &mockRentPaymentRepo{
		paidRowsByIndex: map[int]*rentalDomain.RentPayment{3: paidRow},
		// oldestUnpaid stays nil
	}
	m := services.NewRecurringPaymentMatcher(repo, &mockLeaseRepo{
		lease: buildLease(time.Date(2025, time.January, 5, 0, 0, 0, 0, time.UTC), time.Time{}),
	}, mockResolver{}, services.NewNoopBootstrapper())

	got, _ := m.Match(context.Background(),
		sharedDomain.MustParseID(tenantA), sharedDomain.MustParseID(leaseA),
		"receipt-1",
		time.Date(2025, time.March, 5, 0, 0, 0, 0, time.UTC),
		sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		rentalDomain.PolicyApplyToNext)
	if got.Kind != services.MatchUnscheduled {
		t.Errorf("Kind = %v, want MatchUnscheduled", got.Kind)
	}
}

// TestMatchKind_String — exhaustive string-mapping check, used by import summary.
func TestMatchKind_String(t *testing.T) {
	cases := map[services.MatchKind]string{
		services.MatchCleanBind:   "clean_bind",
		services.MatchDriftBind:   "drift_bind",
		services.MatchBootstrap:   "bootstrap",
		services.MatchOverpay:     "overpay",
		services.MatchDuplicate:   "duplicate",
		services.MatchOutOfBounds: "out_of_bounds",
		services.MatchUnscheduled: "unscheduled",
	}
	for k, want := range cases {
		if got := k.String(); got != want {
			t.Errorf("%d.String() = %q, want %q", k, got, want)
		}
	}
}

// Sanity: errors package is still consumed if any future test adds error
// assertion logic; preserved for readability.
var _ = errors.New
