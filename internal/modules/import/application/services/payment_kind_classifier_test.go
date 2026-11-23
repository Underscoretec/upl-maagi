package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"maagi/internal/modules/import/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ─── Stub repository ─────────────────────────────────────────────────────────

type stubRentPaymentRepo struct {
	rentalDomain.RentPaymentRepository // embed unused interface methods

	// firstPaymentByLease lets a test stub the "does this lease already have a
	// first-payment row?" lookup. nil → no row exists.
	firstPaymentByLease map[sharedDomain.ID]*rentalDomain.RentPayment

	lookupErr error // when non-nil, returned from FindFirstPaymentByLease
}

func (s *stubRentPaymentRepo) FindFirstPaymentByLease(
	_ context.Context, leaseID, _ sharedDomain.ID,
) (*rentalDomain.RentPayment, error) {
	if s.lookupErr != nil {
		return nil, s.lookupErr
	}
	return s.firstPaymentByLease[leaseID], nil
}

// ─── Fixtures ────────────────────────────────────────────────────────────────

const (
	tenantA = "11111111-1111-1111-1111-111111111111"
	leaseA  = "33333333-3333-3333-3333-333333333333"
	leaseB  = "44444444-4444-4444-4444-444444444444"
)

func mustID(s string) sharedDomain.ID {
	return sharedDomain.MustParseID(s)
}

// ─── Tests ───────────────────────────────────────────────────────────────────

// TestClassify_ExplicitColumnWins — when the CSV row carries a non-empty
// payment_kind value, the classifier uses it directly and skips the
// heuristic path entirely (no repository call needed).
func TestClassify_ExplicitColumnWins(t *testing.T) {
	cases := []struct {
		name       string
		explicit   string
		want       services.PaymentKind
		wantReason services.ClassificationReason
	}{
		{"explicit first_payment", "first_payment", services.KindFirstPayment, services.ReasonExplicitColumn},
		{"explicit recurring", "recurring", services.KindRecurring, services.ReasonExplicitColumn},
		// Whitespace tolerated
		{"first_payment with whitespace", "  first_payment  ", services.KindFirstPayment, services.ReasonExplicitColumn},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Repo is unused — if it gets called for an explicit case, the
			// nil dereference will panic and fail the test loud.
			c := services.NewPaymentKindClassifier(&stubRentPaymentRepo{})
			got, err := c.Classify(context.Background(), services.ClassificationInput{
				LeaseID:             mustID(leaseA),
				TenantID:            mustID(tenantA),
				PaidAt:              time.Now(),
				ExplicitPaymentKind: tc.explicit,
			})
			if err != nil {
				t.Fatalf("Classify: %v", err)
			}
			if got.Kind != tc.want {
				t.Errorf("Kind = %q, want %q", got.Kind, tc.want)
			}
			if got.Reason != tc.wantReason {
				t.Errorf("Reason = %q, want %q", got.Reason, tc.wantReason)
			}
		})
	}
}

// TestClassify_UnknownExplicitFallsThroughToHeuristic — an unrecognized
// explicit value (e.g. typo) falls through to the heuristic path so the
// row still gets classified rather than panicking.
func TestClassify_UnknownExplicitFallsThroughToHeuristic(t *testing.T) {
	repo := &stubRentPaymentRepo{firstPaymentByLease: map[sharedDomain.ID]*rentalDomain.RentPayment{}}
	c := services.NewPaymentKindClassifier(repo)

	got, err := c.Classify(context.Background(), services.ClassificationInput{
		LeaseID:             mustID(leaseA),
		TenantID:            mustID(tenantA),
		PaidAt:              time.Now(),
		ExplicitPaymentKind: "foo_bar",
	})
	if err != nil {
		t.Fatalf("Classify: %v", err)
	}
	// No existing first-payment AND it's the first row for the lease →
	// classified as first_payment via the heuristic.
	if got.Kind != services.KindFirstPayment {
		t.Errorf("Kind = %q, want first_payment", got.Kind)
	}
	if got.Reason != services.ReasonLeaseHasNoFirstPaymentYet {
		t.Errorf("Reason = %q, want lease_has_no_first_payment_yet", got.Reason)
	}
}

// TestClassify_FirstRowNoFirstPayment_ClassifiesAsFirstPayment — the
// canonical happy path for auto-detect: first row for a lease + no
// existing first-payment row → first_payment.
func TestClassify_FirstRowNoFirstPayment_ClassifiesAsFirstPayment(t *testing.T) {
	repo := &stubRentPaymentRepo{firstPaymentByLease: map[sharedDomain.ID]*rentalDomain.RentPayment{}}
	c := services.NewPaymentKindClassifier(repo)

	got, err := c.Classify(context.Background(), services.ClassificationInput{
		LeaseID:  mustID(leaseA),
		TenantID: mustID(tenantA),
		PaidAt:   time.Date(2024, time.December, 28, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("Classify: %v", err)
	}
	if got.Kind != services.KindFirstPayment {
		t.Errorf("Kind = %q, want first_payment", got.Kind)
	}
	if got.Reason != services.ReasonLeaseHasNoFirstPaymentYet {
		t.Errorf("Reason = %q, want lease_has_no_first_payment_yet", got.Reason)
	}
}

// TestClassify_LeaseAlreadyHasFirstPayment_DefaultsToRecurring — when a
// first-payment row already exists for the lease (from a prior import or
// lease creation), even the first chronological row in this batch is
// classified as recurring.
func TestClassify_LeaseAlreadyHasFirstPayment_DefaultsToRecurring(t *testing.T) {
	leaseID := mustID(leaseA)
	repo := &stubRentPaymentRepo{
		firstPaymentByLease: map[sharedDomain.ID]*rentalDomain.RentPayment{
			leaseID: {LeaseID: leaseID, PaymentKind: rentalDomain.PaymentKindFirstPayment},
		},
	}
	c := services.NewPaymentKindClassifier(repo)

	got, err := c.Classify(context.Background(), services.ClassificationInput{
		LeaseID:  leaseID,
		TenantID: mustID(tenantA),
		PaidAt:   time.Date(2025, time.January, 5, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("Classify: %v", err)
	}
	if got.Kind != services.KindRecurring {
		t.Errorf("Kind = %q, want recurring", got.Kind)
	}
	if got.Reason != services.ReasonDefaultRecurring {
		t.Errorf("Reason = %q, want default_recurring", got.Reason)
	}
}

// TestClassify_SecondRowSameLease_DefaultsToRecurring — once the classifier
// has seen a lease in the batch (regardless of how the first row was
// classified), subsequent rows for the same lease default to recurring
// without a repo lookup.
func TestClassify_SecondRowSameLease_DefaultsToRecurring(t *testing.T) {
	repo := &stubRentPaymentRepo{firstPaymentByLease: map[sharedDomain.ID]*rentalDomain.RentPayment{}}
	c := services.NewPaymentKindClassifier(repo)

	leaseID := mustID(leaseA)
	tenantID := mustID(tenantA)

	// First row classifies as first_payment (per the rule above).
	if _, err := c.Classify(context.Background(), services.ClassificationInput{
		LeaseID: leaseID, TenantID: tenantID,
		PaidAt: time.Date(2024, time.December, 28, 0, 0, 0, 0, time.UTC),
	}); err != nil {
		t.Fatalf("Classify row 1: %v", err)
	}

	// Make the repo deliberately fail to confirm we DON'T hit it on the
	// second row for the same lease.
	repo.lookupErr = errors.New("should not be called")
	got, err := c.Classify(context.Background(), services.ClassificationInput{
		LeaseID: leaseID, TenantID: tenantID,
		PaidAt: time.Date(2025, time.January, 5, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("Classify row 2: %v", err)
	}
	if got.Kind != services.KindRecurring {
		t.Errorf("Kind = %q, want recurring", got.Kind)
	}
	if got.Reason != services.ReasonDefaultRecurring {
		t.Errorf("Reason = %q, want default_recurring", got.Reason)
	}
}

// TestClassify_DifferentLeasesTrackedIndependently — first-seen state is
// per-lease, so the first row of lease B still classifies as first_payment
// even after lease A's batch has been processed.
func TestClassify_DifferentLeasesTrackedIndependently(t *testing.T) {
	repo := &stubRentPaymentRepo{firstPaymentByLease: map[sharedDomain.ID]*rentalDomain.RentPayment{}}
	c := services.NewPaymentKindClassifier(repo)

	tenantID := mustID(tenantA)
	leaseAID := mustID(leaseA)
	leaseBID := mustID(leaseB)

	// First row for lease A.
	if _, err := c.Classify(context.Background(), services.ClassificationInput{
		LeaseID: leaseAID, TenantID: tenantID, PaidAt: time.Now(),
	}); err != nil {
		t.Fatalf("Classify lease A row 1: %v", err)
	}

	// Subsequent row for lease A → recurring.
	gotA, _ := c.Classify(context.Background(), services.ClassificationInput{
		LeaseID: leaseAID, TenantID: tenantID, PaidAt: time.Now(),
	})
	if gotA.Kind != services.KindRecurring {
		t.Errorf("lease A row 2: Kind = %q, want recurring", gotA.Kind)
	}

	// First row for lease B → first_payment (state is per-lease).
	gotB, err := c.Classify(context.Background(), services.ClassificationInput{
		LeaseID: leaseBID, TenantID: tenantID, PaidAt: time.Now(),
	})
	if err != nil {
		t.Fatalf("Classify lease B row 1: %v", err)
	}
	if gotB.Kind != services.KindFirstPayment {
		t.Errorf("lease B row 1: Kind = %q, want first_payment", gotB.Kind)
	}
}

// TestClassify_RepoErrorBubblesUp — when the first-payment lookup fails,
// the classifier surfaces the error rather than guessing.
func TestClassify_RepoErrorBubblesUp(t *testing.T) {
	repo := &stubRentPaymentRepo{lookupErr: errors.New("db down")}
	c := services.NewPaymentKindClassifier(repo)

	_, err := c.Classify(context.Background(), services.ClassificationInput{
		LeaseID:  mustID(leaseA),
		TenantID: mustID(tenantA),
		PaidAt:   time.Now(),
	})
	if err == nil {
		t.Fatal("expected error from repo, got nil")
	}
}

// TestClassify_ResetBatchState — calling ResetBatchState clears per-lease
// tracking so a reused classifier instance starts fresh.
func TestClassify_ResetBatchState(t *testing.T) {
	repo := &stubRentPaymentRepo{firstPaymentByLease: map[sharedDomain.ID]*rentalDomain.RentPayment{}}
	c := services.NewPaymentKindClassifier(repo)

	tenantID := mustID(tenantA)
	leaseID := mustID(leaseA)

	// Two rows for lease A in batch 1.
	_, _ = c.Classify(context.Background(), services.ClassificationInput{
		LeaseID: leaseID, TenantID: tenantID, PaidAt: time.Now(),
	})
	_, _ = c.Classify(context.Background(), services.ClassificationInput{
		LeaseID: leaseID, TenantID: tenantID, PaidAt: time.Now(),
	})

	// Reset and re-classify — should be back to first_payment for the
	// first row of the new batch.
	c.ResetBatchState()
	got, _ := c.Classify(context.Background(), services.ClassificationInput{
		LeaseID: leaseID, TenantID: tenantID, PaidAt: time.Now(),
	})
	if got.Kind != services.KindFirstPayment {
		t.Errorf("after reset: Kind = %q, want first_payment", got.Kind)
	}
}
