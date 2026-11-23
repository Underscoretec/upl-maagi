package services_test

import (
	"context"
	"testing"
	"time"

	"maagi/internal/modules/import/application/services"
	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ─── Stubs ───────────────────────────────────────────────────────────────────

type hookStubRepo struct {
	rentalDomain.RentPaymentRepository

	firstPaymentByLease map[sharedDomain.ID]*rentalDomain.RentPayment
	recurringByIndex    map[int]*rentalDomain.RentPayment // (period_index → row)
	paidRowsByIndex     map[int]*rentalDomain.RentPayment // status=paid lookup
	oldestUnpaid        *rentalDomain.RentPayment
	applicationsByID    map[string][]rentalDomain.ApplicationLocation
}

func (r *hookStubRepo) FindFirstPaymentByLease(
	_ context.Context, leaseID, _ sharedDomain.ID,
) (*rentalDomain.RentPayment, error) {
	return r.firstPaymentByLease[leaseID], nil
}

func (r *hookStubRepo) FindRecurringByIndex(
	_ context.Context, _ sharedDomain.ID, idx int, _ string,
	statuses []rentalDomain.PaymentStatus, _ sharedDomain.ID,
) (*rentalDomain.RentPayment, error) {
	if len(statuses) == 1 && statuses[0] == rentalDomain.PaymentStatusPaid {
		return r.paidRowsByIndex[idx], nil
	}
	return r.recurringByIndex[idx], nil
}

func (r *hookStubRepo) FindOldestUnpaidRecurring(
	_ context.Context, _ sharedDomain.ID, _ string, _ sharedDomain.ID,
) (*rentalDomain.RentPayment, error) {
	return r.oldestUnpaid, nil
}

func (r *hookStubRepo) FindApplicationByReceiptID(
	_ context.Context, _ sharedDomain.ID, receiptID string, _ sharedDomain.ID,
) ([]rentalDomain.ApplicationLocation, error) {
	return r.applicationsByID[receiptID], nil
}

type hookStubLeaseRepo struct {
	rentalDomain.LeaseRepository
	lease *rentalDomain.Lease
}

func (r *hookStubLeaseRepo) GetByIDWithTenant(
	_ context.Context, _ sharedDomain.ID, _ sharedDomain.ID,
) (*rentalDomain.Lease, error) {
	return r.lease, nil
}

type passThroughResolver struct{}

func (passThroughResolver) Resolve(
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

// ─── Fixtures ────────────────────────────────────────────────────────────────

func newLeaseForHook() *rentalDomain.Lease {
	tenantID := sharedDomain.MustParseID("11111111-1111-1111-1111-111111111111")
	leaseID := sharedDomain.MustParseID("33333333-3333-3333-3333-333333333333")
	return &rentalDomain.Lease{
		AggregateRoot: sharedDomain.AggregateRoot{
			Entity: sharedDomain.Entity{ID: leaseID, TenantID: tenantID},
		},
		StartDate:       time.Date(2025, time.January, 5, 0, 0, 0, 0, time.UTC),
		MonthlyRent:     sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		SecurityDeposit: sharedDomain.Money{Amount: 300000, Currency: "XOF"},
	}
}

func newRecurringRowForHook(periodIdx int, status rentalDomain.PaymentStatus) *rentalDomain.RentPayment {
	idx := periodIdx
	return &rentalDomain.RentPayment{
		AggregateRoot: sharedDomain.AggregateRoot{
			Entity: sharedDomain.Entity{
				ID:       sharedDomain.NewID(),
				TenantID: sharedDomain.MustParseID("11111111-1111-1111-1111-111111111111"),
			},
		},
		LeaseID:     sharedDomain.MustParseID("33333333-3333-3333-3333-333333333333"),
		PeriodIndex: &idx,
		PaymentKind: rentalDomain.PaymentKindRecurring,
		AmountDue:   sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		AmountPaid:  sharedDomain.Money{Amount: 0, Currency: "XOF"},
		Status:      status,
	}
}

func newHook(t *testing.T, repo *hookStubRepo, lease *rentalDomain.Lease) *services.MatcherImportHook {
	t.Helper()
	classifier := services.NewPaymentKindClassifier(repo)
	validator := services.NewFirstPaymentCompositionValidator()
	leaseRepo := &hookStubLeaseRepo{lease: lease}
	return services.NewMatcherImportHook(classifier, validator, repo, leaseRepo, passThroughResolver{}, rentalServices.NewNoopBootstrapper())
}

// ─── Tests ───────────────────────────────────────────────────────────────────

// TestEvaluateRow_IdempotencyHit — receipt already applied, return
// Duplicate without further work.
func TestEvaluateRow_IdempotencyHit(t *testing.T) {
	lease := newLeaseForHook()
	repo := &hookStubRepo{
		applicationsByID: map[string][]rentalDomain.ApplicationLocation{},
	}

	// Compute the expected receipt_id for the input row.
	in := services.HookInput{
		TenantID:       lease.TenantID,
		LeaseID:        lease.ID,
		PaidAt:         time.Date(2025, time.March, 5, 0, 0, 0, 0, time.UTC),
		AmountPaid:     sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		TransactionRef: "TX-1",
	}
	expectedReceiptID := rentalServices.DeriveReceiptID(
		in.TenantID, in.LeaseID, in.PaidAt, in.AmountPaid, in.TransactionRef, "")
	repo.applicationsByID[expectedReceiptID] = []rentalDomain.ApplicationLocation{
		{RentPaymentID: sharedDomain.NewID(), PeriodIndex: 3, ReceivedAt: in.PaidAt},
	}

	hook := newHook(t, repo, lease)
	got, err := hook.EvaluateRow(context.Background(), in)
	if err != nil {
		t.Fatalf("EvaluateRow: %v", err)
	}
	if got.Action != services.ActionRecurringDuplicate {
		t.Errorf("Action = %v, want ActionRecurringDuplicate", got.Action)
	}
	if got.PeriodIndex != 3 {
		t.Errorf("PeriodIndex = %d, want 3", got.PeriodIndex)
	}
}

// TestEvaluateRow_RecurringCleanMatch — explicit recurring + matching
// unpaid row at the derived period_index.
func TestEvaluateRow_RecurringCleanMatch(t *testing.T) {
	lease := newLeaseForHook()
	row := newRecurringRowForHook(3, rentalDomain.PaymentStatusPending)
	repo := &hookStubRepo{
		recurringByIndex: map[int]*rentalDomain.RentPayment{3: row},
	}
	hook := newHook(t, repo, lease)

	got, _ := hook.EvaluateRow(context.Background(), services.HookInput{
		TenantID:            lease.TenantID,
		LeaseID:             lease.ID,
		PaidAt:              time.Date(2025, time.March, 5, 0, 0, 0, 0, time.UTC),
		AmountPaid:          sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		TransactionRef:      "TX-CLEAN",
		ExplicitPaymentKind: "recurring",
	})
	if got.Action != services.ActionRecurringApply {
		t.Errorf("Action = %v (%s), want ActionRecurringApply", got.Action, got.Action)
	}
	if got.TargetRow == nil || got.TargetRow.ID != row.ID {
		t.Errorf("TargetRow not set correctly")
	}
	if got.PeriodIndex != 3 {
		t.Errorf("PeriodIndex = %d, want 3", got.PeriodIndex)
	}
	if got.SourceMarkerMissing {
		t.Error("SourceMarkerMissing should be false when explicit column is set")
	}
}

// TestEvaluateRow_RecurringBootstrap — explicit recurring + no existing
// row at derived index (and no paid row either) → Bootstrap, processor
// decides whether to create the row.
func TestEvaluateRow_RecurringBootstrap(t *testing.T) {
	lease := newLeaseForHook()
	repo := &hookStubRepo{} // no rows
	hook := newHook(t, repo, lease)

	got, _ := hook.EvaluateRow(context.Background(), services.HookInput{
		TenantID:            lease.TenantID,
		LeaseID:             lease.ID,
		PaidAt:              time.Date(2025, time.June, 5, 0, 0, 0, 0, time.UTC),
		AmountPaid:          sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		TransactionRef:      "TX-BOOT",
		ExplicitPaymentKind: "recurring",
	})
	if got.Action != services.ActionRecurringBootstrap {
		t.Errorf("Action = %v, want ActionRecurringBootstrap", got.Action)
	}
	if got.TargetRow != nil {
		t.Errorf("TargetRow should be nil for Bootstrap action, got %+v", got.TargetRow)
	}
	if got.PeriodIndex != 6 {
		t.Errorf("PeriodIndex = %d, want 6 (June)", got.PeriodIndex)
	}
}

// TestEvaluateRow_RecurringDriftFallback — derived period already paid;
// matcher falls back to oldest unpaid row.
func TestEvaluateRow_RecurringDriftFallback(t *testing.T) {
	lease := newLeaseForHook()
	paid := newRecurringRowForHook(3, rentalDomain.PaymentStatusPaid)
	oldest := newRecurringRowForHook(2, rentalDomain.PaymentStatusOverdue)
	repo := &hookStubRepo{
		paidRowsByIndex: map[int]*rentalDomain.RentPayment{3: paid},
		oldestUnpaid:    oldest,
	}
	hook := newHook(t, repo, lease)

	got, _ := hook.EvaluateRow(context.Background(), services.HookInput{
		TenantID:            lease.TenantID,
		LeaseID:             lease.ID,
		PaidAt:              time.Date(2025, time.March, 5, 0, 0, 0, 0, time.UTC),
		AmountPaid:          sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		TransactionRef:      "TX-DRIFT",
		ExplicitPaymentKind: "recurring",
	})
	if got.Action != services.ActionRecurringDrift {
		t.Errorf("Action = %v, want ActionRecurringDrift", got.Action)
	}
	if got.TargetRow == nil || got.TargetRow.ID != oldest.ID {
		t.Errorf("TargetRow should be the oldest unpaid")
	}
	if got.DriftDetail == "" {
		t.Error("DriftDetail should be populated")
	}
}

// TestEvaluateRow_RecurringRejected_BeforeStart — payment dated before
// lease.start_date is rejected with "outside lease term" reason.
func TestEvaluateRow_RecurringRejected_BeforeStart(t *testing.T) {
	lease := newLeaseForHook()
	repo := &hookStubRepo{}
	hook := newHook(t, repo, lease)

	got, _ := hook.EvaluateRow(context.Background(), services.HookInput{
		TenantID:            lease.TenantID,
		LeaseID:             lease.ID,
		PaidAt:              time.Date(2024, time.December, 1, 0, 0, 0, 0, time.UTC),
		AmountPaid:          sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		TransactionRef:      "TX-OOB",
		ExplicitPaymentKind: "recurring",
	})
	if got.Action != services.ActionRecurringRejected {
		t.Errorf("Action = %v, want ActionRecurringRejected", got.Action)
	}
	if got.RejectionReason == "" {
		t.Error("RejectionReason should be populated for rejection")
	}
}

// TestEvaluateRow_RecurringRejected_CurrencyMismatch — receipt currency
// differs from lease currency → rejected.
func TestEvaluateRow_RecurringRejected_CurrencyMismatch(t *testing.T) {
	lease := newLeaseForHook() // XOF lease
	repo := &hookStubRepo{}
	hook := newHook(t, repo, lease)

	got, _ := hook.EvaluateRow(context.Background(), services.HookInput{
		TenantID:            lease.TenantID,
		LeaseID:             lease.ID,
		PaidAt:              time.Date(2025, time.March, 5, 0, 0, 0, 0, time.UTC),
		AmountPaid:          sharedDomain.Money{Amount: 100, Currency: "USD"},
		TransactionRef:      "TX-USD",
		ExplicitPaymentKind: "recurring",
	})
	if got.Action != services.ActionRecurringRejected {
		t.Errorf("Action = %v, want ActionRecurringRejected", got.Action)
	}
}

// TestEvaluateRow_FirstPaymentClean — first chronological row + no
// existing first-payment + matching composition → FirstPaymentClean.
//
// Composition under DefaultPaymentProfile (monthly cadence, PrepaidRent-
// Months=nil → falls through to MonthsPerPeriod()=1): expected = 300K
// security_deposit + 1×150K prepaid = 450K. Fees are 0 inside the hook
// (the processor adds them externally).
func TestEvaluateRow_FirstPaymentClean(t *testing.T) {
	lease := newLeaseForHook()
	repo := &hookStubRepo{
		firstPaymentByLease: map[sharedDomain.ID]*rentalDomain.RentPayment{},
	}
	hook := newHook(t, repo, lease)

	got, _ := hook.EvaluateRow(context.Background(), services.HookInput{
		TenantID:       lease.TenantID,
		LeaseID:        lease.ID,
		PaidAt:         time.Date(2024, time.December, 28, 0, 0, 0, 0, time.UTC),
		AmountPaid:     sharedDomain.Money{Amount: 450000, Currency: "XOF"},
		TransactionRef: "TX-FIRST",
	})
	if got.Action != services.ActionFirstPaymentClean {
		t.Errorf("Action = %v, want ActionFirstPaymentClean (expected 450K matched)", got.Action)
	}
	if got.Composition == nil {
		t.Fatal("Composition should be populated for first-payment outcomes")
	}
	if got.Composition.ExpectedTotal.Amount != 450000 {
		t.Errorf("ExpectedTotal = %d, want 450000", got.Composition.ExpectedTotal.Amount)
	}
	if !got.SourceMarkerMissing {
		t.Error("SourceMarkerMissing should be true (no explicit column)")
	}
}

// TestEvaluateRow_FirstPaymentPartial — first-payment row, receipt under
// expected → Partial (installment path).
// Expected 450K (DefaultPaymentProfile), receipt 300K (66%).
func TestEvaluateRow_FirstPaymentPartial(t *testing.T) {
	lease := newLeaseForHook()
	repo := &hookStubRepo{}
	hook := newHook(t, repo, lease)

	got, _ := hook.EvaluateRow(context.Background(), services.HookInput{
		TenantID:            lease.TenantID,
		LeaseID:             lease.ID,
		PaidAt:              time.Date(2024, time.December, 28, 0, 0, 0, 0, time.UTC),
		AmountPaid:          sharedDomain.Money{Amount: 300000, Currency: "XOF"},
		TransactionRef:      "TX-PARTIAL",
		ExplicitPaymentKind: "first_payment",
	})
	if got.Action != services.ActionFirstPaymentPartial {
		t.Errorf("Action = %v, want ActionFirstPaymentPartial", got.Action)
	}
}

// TestEvaluateRow_FirstPaymentMisclassified — receipt < 50% of expected
// → Misclassified (don't auto-apply).
// Expected 450K, receipt 100K (22%).
func TestEvaluateRow_FirstPaymentMisclassified(t *testing.T) {
	lease := newLeaseForHook()
	repo := &hookStubRepo{}
	hook := newHook(t, repo, lease)

	got, _ := hook.EvaluateRow(context.Background(), services.HookInput{
		TenantID:            lease.TenantID,
		LeaseID:             lease.ID,
		PaidAt:              time.Date(2024, time.December, 28, 0, 0, 0, 0, time.UTC),
		AmountPaid:          sharedDomain.Money{Amount: 100000, Currency: "XOF"},
		TransactionRef:      "TX-MISC",
		ExplicitPaymentKind: "first_payment",
	})
	if got.Action != services.ActionFirstPaymentMisclassified {
		t.Errorf("Action = %v, want ActionFirstPaymentMisclassified", got.Action)
	}
}

// TestEvaluateRow_LeaseNotFound — rejected with "lease not found".
func TestEvaluateRow_LeaseNotFound(t *testing.T) {
	repo := &hookStubRepo{}
	hook := newHook(t, repo, nil) // hookStubLeaseRepo returns nil lease

	got, _ := hook.EvaluateRow(context.Background(), services.HookInput{
		TenantID:            sharedDomain.MustParseID("11111111-1111-1111-1111-111111111111"),
		LeaseID:             sharedDomain.MustParseID("44444444-4444-4444-4444-444444444444"),
		PaidAt:              time.Now(),
		AmountPaid:          sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		TransactionRef:      "TX-NOL",
		ExplicitPaymentKind: "recurring",
	})
	if got.Action != services.ActionRecurringRejected {
		t.Errorf("Action = %v, want ActionRecurringRejected", got.Action)
	}
	if got.RejectionReason != "lease not found" {
		t.Errorf("RejectionReason = %q, want 'lease not found'", got.RejectionReason)
	}
}

// TestHookAction_String — exhaustive counter-name mapping check.
func TestHookAction_String(t *testing.T) {
	cases := map[services.HookAction]string{
		services.ActionRecurringApply:            "clean_match",
		services.ActionRecurringBootstrap:        "bootstrapped",
		services.ActionRecurringDrift:            "drift",
		services.ActionRecurringDuplicate:        "already_imported",
		services.ActionRecurringRejected:         "rejected",
		services.ActionFirstPaymentClean:         "first_payment_clean",
		services.ActionFirstPaymentPartial:       "first_payment_partial",
		services.ActionFirstPaymentExcess:        "first_payment_excess",
		services.ActionFirstPaymentMisclassified: "first_payment_likely_misclassified",
	}
	for k, want := range cases {
		if got := k.String(); got != want {
			t.Errorf("%d.String() = %q, want %q", k, got, want)
		}
	}
}
