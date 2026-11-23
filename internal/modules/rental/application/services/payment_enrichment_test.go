package services_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"

	"maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// TestEnrich_LocaleFallback — WithLocale extracts the leading 2-letter tag
// and falls back to "en" for unknown / empty values.
func TestEnrich_LocaleFallback(t *testing.T) {
	cases := []struct {
		name     string
		locale   string
		wantPart string // a small label snippet expected in the rendered output
	}{
		{"empty → en", "", "Jan"},
		{"en → en", "en", "Jan"},
		{"fr → fr", "fr", "janv."},
		{"fr-CI → fr", "fr-CI", "janv."},
		{"en-US → en", "en-US", "Jan"},
		{"unknown → en", "es", "Jan"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := services.WithLocale(context.Background(), tc.locale)
			svc := services.NewPeriodLabelService()
			anchor := time.Date(2025, time.January, 5, 0, 0, 0, 0, time.UTC)

			// The enrichment path calls Render with the locale extracted from
			// ctx. Exercise it via a single-row enrichment.
			payRepo := &services.MockRentPaymentRepository{}
			payRepo.On("FindByLease", mock.Anything, mock.Anything, mock.Anything).Return(
				[]*rentalDomain.RentPayment{
					{
						AggregateRoot: sharedDomain.AggregateRoot{
							Entity: sharedDomain.Entity{
								ID:       sharedDomain.NewID(),
								TenantID: sharedDomain.MustParseID("11111111-1111-1111-1111-111111111111"),
							},
						},
						LeaseID:     sharedDomain.MustParseID("33333333-3333-3333-3333-333333333333"),
						DueDate:     time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
						PaymentKind: rentalDomain.PaymentKindRecurring,
						PeriodIndex: intPtr(1),
					},
				}, nil)

			leaseRepo := &services.MockLeaseRepository{}
			leaseRepo.On("GetByIDWithTenant", mock.Anything, mock.Anything, mock.Anything).Return(
				&rentalDomain.Lease{
					AggregateRoot: sharedDomain.AggregateRoot{
						Entity: sharedDomain.Entity{
							ID:       sharedDomain.MustParseID("33333333-3333-3333-3333-333333333333"),
							TenantID: sharedDomain.MustParseID("11111111-1111-1111-1111-111111111111"),
						},
					},
					StartDate: anchor,
				}, nil)

			ps := services.NewPaymentService(payRepo, leaseRepo).
				WithPeriodLabel(svc).
				WithLeaseSettingsResolver(services.NewLeaseSettingsResolver())

			resp, err := ps.GetPaymentsByLease(ctx,
				sharedDomain.MustParseID("33333333-3333-3333-3333-333333333333"),
				sharedDomain.MustParseID("11111111-1111-1111-1111-111111111111"))
			if err != nil {
				t.Fatalf("GetPaymentsByLease: %v", err)
			}
			if len(resp.Payments) != 1 {
				t.Fatalf("expected 1 payment, got %d", len(resp.Payments))
			}
			row := resp.Payments[0]
			if row.Period == nil {
				t.Fatal("Period should be populated for a recurring row with period_index")
			}
			if !containsSubstring(row.Period.Label, tc.wantPart) {
				t.Errorf("Period.Label = %q, want a label containing %q", row.Period.Label, tc.wantPart)
			}
		})
	}
}

// TestEnrich_PeriodOnlyForRecurring — first-payment rows (period_index = 0
// sentinel) do NOT get a Period assigned; only recurring rows do.
func TestEnrich_PeriodOnlyForRecurring(t *testing.T) {
	anchor := time.Date(2025, time.January, 5, 0, 0, 0, 0, time.UTC)
	tenantID := sharedDomain.MustParseID("11111111-1111-1111-1111-111111111111")
	leaseID := sharedDomain.MustParseID("33333333-3333-3333-3333-333333333333")

	payRepo := &services.MockRentPaymentRepository{}
	payRepo.On("FindByLease", mock.Anything, mock.Anything, mock.Anything).Return(
		[]*rentalDomain.RentPayment{
			// First-payment row: kind=first_payment, period_index nil or 0
			{
				AggregateRoot: sharedDomain.AggregateRoot{
					Entity: sharedDomain.Entity{ID: sharedDomain.NewID(), TenantID: tenantID},
				},
				LeaseID:     leaseID,
				DueDate:     anchor,
				PaymentKind: rentalDomain.PaymentKindFirstPayment,
				PeriodIndex: nil,
			},
			// Recurring row: kind=recurring, period_index=3
			{
				AggregateRoot: sharedDomain.AggregateRoot{
					Entity: sharedDomain.Entity{ID: sharedDomain.NewID(), TenantID: tenantID},
				},
				LeaseID:     leaseID,
				DueDate:     time.Date(2025, time.March, 5, 0, 0, 0, 0, time.UTC),
				PaymentKind: rentalDomain.PaymentKindRecurring,
				PeriodIndex: intPtr(3),
			},
		}, nil)

	leaseRepo := &services.MockLeaseRepository{}
	leaseRepo.On("GetByIDWithTenant", mock.Anything, mock.Anything, mock.Anything).Return(
		&rentalDomain.Lease{
			AggregateRoot: sharedDomain.AggregateRoot{
				Entity: sharedDomain.Entity{ID: leaseID, TenantID: tenantID},
			},
			StartDate: anchor,
		}, nil)

	ps := services.NewPaymentService(payRepo, leaseRepo).
		WithPeriodLabel(services.NewPeriodLabelService()).
		WithLeaseSettingsResolver(services.NewLeaseSettingsResolver())

	resp, err := ps.GetPaymentsByLease(context.Background(), leaseID, tenantID)
	if err != nil {
		t.Fatalf("GetPaymentsByLease: %v", err)
	}
	if len(resp.Payments) != 2 {
		t.Fatalf("expected 2 payments, got %d", len(resp.Payments))
	}

	// Find by kind.
	var first, recurring *services.PaymentWithAuthor
	for _, p := range resp.Payments {
		if p.PaymentKind == rentalDomain.PaymentKindFirstPayment {
			first = p
		}
		if p.PaymentKind == rentalDomain.PaymentKindRecurring {
			recurring = p
		}
	}
	if first == nil || recurring == nil {
		t.Fatalf("missing first/recurring rows: first=%v recurring=%v", first, recurring)
	}
	if first.Period != nil {
		t.Errorf("first-payment row should have nil Period, got %+v", first.Period)
	}
	if recurring.Period == nil {
		t.Fatal("recurring row should have Period populated")
	}
	if recurring.Period.Index != 3 {
		t.Errorf("recurring.Period.Index = %d, want 3", recurring.Period.Index)
	}
}

// TestEnrich_BackwardCompatible — when periodLabel + resolver are NOT wired,
// enrichment is a no-op and existing clients see the unchanged shape.
func TestEnrich_BackwardCompatible(t *testing.T) {
	tenantID := sharedDomain.MustParseID("11111111-1111-1111-1111-111111111111")
	leaseID := sharedDomain.MustParseID("33333333-3333-3333-3333-333333333333")

	payRepo := &services.MockRentPaymentRepository{}
	payRepo.On("FindByLease", mock.Anything, mock.Anything, mock.Anything).Return(
		[]*rentalDomain.RentPayment{
			{
				AggregateRoot: sharedDomain.AggregateRoot{
					Entity: sharedDomain.Entity{ID: sharedDomain.NewID(), TenantID: tenantID},
				},
				LeaseID:     leaseID,
				DueDate:     time.Date(2025, time.March, 5, 0, 0, 0, 0, time.UTC),
				PaymentKind: rentalDomain.PaymentKindRecurring,
				PeriodIndex: intPtr(3),
			},
		}, nil)

	leaseRepo := &services.MockLeaseRepository{}
	// NewPaymentService WITHOUT WithPeriodLabel / WithLeaseSettingsResolver
	ps := services.NewPaymentService(payRepo, leaseRepo)

	resp, err := ps.GetPaymentsByLease(context.Background(), leaseID, tenantID)
	if err != nil {
		t.Fatalf("GetPaymentsByLease: %v", err)
	}
	row := resp.Payments[0]
	if row.Period != nil {
		t.Errorf("Period should stay nil when periodLabel not wired, got %+v", row.Period)
	}
	if row.LateAfter != nil {
		t.Errorf("LateAfter should stay nil when resolver not wired, got %+v", row.LateAfter)
	}
}

func intPtr(i int) *int { return &i }

func containsSubstring(haystack, needle string) bool {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return true
		}
	}
	return false
}
