package services

// schedule_generator_test.go exercises generatePaymentSchedule (write path) and
// PreviewPaymentSchedule (pure twin) across the cadence × basis × overflow matrix.
//
// The tests use an in-memory mockFirstPaymentRepo and a stubbed
// rentalDomain.LeaseRepository so no database is required (-short safe).
//
// Coverage axes:
//   - 6 cadences (monthly, bimonthly, quarterly, quadrimonthly, semi_annually, annually)
//   - 2 billing bases (advance, arrears)
//   - 2 overflow policies (clamp, next_month) — exercised on due_day=31 in Feb
//   - Edge: prepaid months offset, fromDate lower-bound (import path)

import (
	"context"
	"testing"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// ─── minimal stubs ────────────────────────────────────────────────────────────

// stubPaymentRepo captures created payments and provides FindByLeaseAndDueDate.
type stubPaymentRepo struct {
	created []*rentalDomain.RentPayment
}

func (s *stubPaymentRepo) Create(_ context.Context, p *rentalDomain.RentPayment) error {
	s.created = append(s.created, p)
	return nil
}

func (s *stubPaymentRepo) FindByLeaseAndDueDate(_ context.Context, _ domain.ID, _ time.Time, _ domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil // no dedup collisions in generator tests
}

// Satisfy the full rentalDomain.RentPaymentRepository interface.
func (s *stubPaymentRepo) GetByID(_ context.Context, _ domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (s *stubPaymentRepo) GetByIDWithTenant(_ context.Context, _, _ domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (s *stubPaymentRepo) Update(_ context.Context, _ *rentalDomain.RentPayment) error { return nil }
func (s *stubPaymentRepo) Delete(_ context.Context, _ domain.ID) error                 { return nil }
func (s *stubPaymentRepo) FindByLease(_ context.Context, _, _ domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (s *stubPaymentRepo) FindByLeaseAndStatus(_ context.Context, _ domain.ID, _ rentalDomain.PaymentStatus, _ domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (s *stubPaymentRepo) FindOpeningBalanceByLease(_ context.Context, _, _ domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (s *stubPaymentRepo) FindFirstPaymentByLease(_ context.Context, _, _ domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (s *stubPaymentRepo) FindRecurringByIndex(_ context.Context, _ domain.ID, _ int, _ string, _ []rentalDomain.PaymentStatus, _ domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (s *stubPaymentRepo) FindOldestUnpaidRecurring(_ context.Context, _ domain.ID, _ string, _ domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (s *stubPaymentRepo) FindApplicationByReceiptID(_ context.Context, _ domain.ID, _ string, _ domain.ID) ([]rentalDomain.ApplicationLocation, error) {
	return nil, nil
}
func (s *stubPaymentRepo) FindOverduePayments(_ context.Context, _ domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (s *stubPaymentRepo) FindPendingPayments(_ context.Context, _ domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (s *stubPaymentRepo) FindPaymentsDueInRange(_ context.Context, _, _ time.Time, _ domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (s *stubPaymentRepo) GetTotalCollected(_ context.Context, _ domain.ID, _, _ time.Time) (domain.Money, error) {
	return domain.Money{}, nil
}
func (s *stubPaymentRepo) GetTotalOutstanding(_ context.Context, _ domain.ID, _, _ time.Time) (domain.Money, error) {
	return domain.Money{}, nil
}
func (s *stubPaymentRepo) GetCollectionRate(_ context.Context, _ domain.ID, _, _ time.Time) (float64, error) {
	return 0, nil
}
func (s *stubPaymentRepo) CreateMultiple(_ context.Context, _ []*rentalDomain.RentPayment) error {
	return nil
}
func (s *stubPaymentRepo) UpdateMultiple(_ context.Context, _ []*rentalDomain.RentPayment) error {
	return nil
}
func (s *stubPaymentRepo) List(_ context.Context, _ domain.ID, _, _ int) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (s *stubPaymentRepo) Count(_ context.Context, _ domain.ID) (int64, error) { return 0, nil }
func (s *stubPaymentRepo) Search(_ context.Context, _ rentalDomain.PaymentSearchCriteria) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (s *stubPaymentRepo) SearchCount(_ context.Context, _ rentalDomain.PaymentSearchCriteria) (int64, error) {
	return 0, nil
}
func (s *stubPaymentRepo) GetLeasePaymentSummary(_ context.Context, _, _ domain.ID, _, _ time.Time) (*rentalDomain.LeasePaymentSummary, error) {
	return nil, nil
}
func (s *stubPaymentRepo) UpdatePendingAmounts(_ context.Context, _, _ domain.ID, _ domain.Money) error {
	return nil
}
func (s *stubPaymentRepo) FindByImportJobID(_ context.Context, _ string, _ domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (s *stubPaymentRepo) FindByLedgerStatus(_ context.Context, _ string, _ domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}

// buildSchedTestLease constructs a minimal lease for schedule-generator tests.
func buildSchedTestLease(startDate, endDate time.Time, monthlyRent domain.Money, paymentDay int) *rentalDomain.Lease {
	tenantID := domain.NewID()
	createdBy := domain.NewID()
	lease := &rentalDomain.Lease{
		AggregateRoot: domain.NewAggregateRoot(domain.NewID(), tenantID, createdBy),
		MonthlyRent:   monthlyRent,
		StartDate:     startDate,
		EndDate:       endDate,
		LeaseTerms:    rentalDomain.LeaseTerms{PaymentDay: paymentDay},
		Status:        rentalDomain.LeaseStatusDraft,
	}
	return lease
}

// buildTestService builds a LeaseService wired with the provided payment profile
// (via a LeaseSettingsResolver override) and a stub payment repo. Design A:
// no separate first-payment service — the row creation is inline.
func buildTestService(profile rentalDomain.PaymentProfile, payRepo *stubPaymentRepo) *LeaseService {
	resolver := NewLeaseSettingsResolver()

	svc := &LeaseService{
		paymentRepo:           payRepo,
		leaseSettingsResolver: resolver,
	}

	// Override resolvePaymentProfile by patching the lease.Settings so the
	// resolver's leaseOverride path picks up our test profile exactly.
	// We set this on each individual lease in the test, not on the service.
	_ = profile // the profile is applied per-lease via lease.Settings below.
	return svc
}

// applyProfileToLease writes the test profile into lease.Settings so
// resolvePaymentProfile (which has no tenantRepo) picks it up via the
// lease-override tier.
func applyProfileToLease(lease *rentalDomain.Lease, p rentalDomain.PaymentProfile) {
	lease.Settings = &rentalDomain.LeaseSettings{PaymentProfile: &p}
}

// ─── helper to parse date ─────────────────────────────────────────────────────

func parseDate(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t.UTC()
}

// ─── Schedule generator matrix test ──────────────────────────────────────────

func TestGeneratePaymentSchedule_Matrix(t *testing.T) {
	t.Parallel()

	monthlyRent := domain.Money{Amount: 100000, Currency: "XOF"}

	cases := []struct {
		name          string
		profile       rentalDomain.PaymentProfile
		leaseStart    string
		leaseEnd      string
		prepaidMonths int // set explicit PrepaidRentMonths on profile (pointer)
		wantCount     int
		wantFirstDue  string
	}{
		// ── Monthly + advance ──────────────────────────────────────────────────
		{
			name: "monthly advance due_day=1 12-month lease",
			profile: rentalDomain.PaymentProfile{
				Frequency:      rentalDomain.PaymentFrequencyMonthly,
				Basis:          rentalDomain.BillingBasisAdvance,
				DueDay:         1,
				DueDayOverflow: rentalDomain.DueDayOverflowClamp,
			},
			leaseStart:    "2026-04-01",
			leaseEnd:      "2027-03-31",
			prepaidMonths: 0,
			wantCount:     12,
			wantFirstDue:  "2026-04-01",
		},
		// ── Monthly + arrears ──────────────────────────────────────────────────
		{
			name: "monthly arrears due_day=5 12-month lease",
			profile: rentalDomain.PaymentProfile{
				Frequency:      rentalDomain.PaymentFrequencyMonthly,
				Basis:          rentalDomain.BillingBasisArrears,
				DueDay:         5,
				DueDayOverflow: rentalDomain.DueDayOverflowClamp,
			},
			leaseStart:    "2026-04-01",
			leaseEnd:      "2027-03-31",
			prepaidMonths: 0,
			// arrears: first rent for Apr is due May 5; last for Mar 2027 due Apr 5 2027
			// (Apr 5 2027 > Mar 31 2027) — so last row is Mar 5 2027 for Feb rent.
			// Count: May 2026 through Mar 2027 = 11? Let's compute:
			// Apr→May, May→Jun, Jun→Jul, Jul→Aug, Aug→Sep, Sep→Oct, Oct→Nov, Nov→Dec, Dec→Jan, Jan→Feb, Feb→Mar
			// Mar due_date=2027-04-05 which is AFTER leaseEnd 2027-03-31 — excluded.
			// So 11 rows.
			wantCount:    11,
			wantFirstDue: "2026-05-05",
		},
		// ── Bimonthly + advance ────────────────────────────────────────────────
		{
			name: "bimonthly advance due_day=1 12-month lease (6 rows)",
			profile: rentalDomain.PaymentProfile{
				Frequency:      rentalDomain.PaymentFrequencyBimonthly,
				Basis:          rentalDomain.BillingBasisAdvance,
				DueDay:         1,
				DueDayOverflow: rentalDomain.DueDayOverflowClamp,
			},
			leaseStart:    "2026-01-01",
			leaseEnd:      "2026-12-31",
			prepaidMonths: 0,
			wantCount:     6,
			wantFirstDue:  "2026-01-01",
		},
		// ── Quarterly + advance ────────────────────────────────────────────────
		{
			name: "quarterly advance due_day=15 12-month lease (4 rows)",
			profile: rentalDomain.PaymentProfile{
				Frequency:      rentalDomain.PaymentFrequencyQuarterly,
				Basis:          rentalDomain.BillingBasisAdvance,
				DueDay:         15,
				DueDayOverflow: rentalDomain.DueDayOverflowClamp,
			},
			leaseStart:    "2026-04-01",
			leaseEnd:      "2027-03-31",
			prepaidMonths: 0,
			// Apr 15, Jul 15, Oct 15, Jan 15 2027
			wantCount:    4,
			wantFirstDue: "2026-04-15",
		},
		// ── Quarterly + arrears ────────────────────────────────────────────────
		{
			name: "quarterly arrears due_day=15 12-month lease (4 rows)",
			profile: rentalDomain.PaymentProfile{
				Frequency:      rentalDomain.PaymentFrequencyQuarterly,
				Basis:          rentalDomain.BillingBasisArrears,
				DueDay:         15,
				DueDayOverflow: rentalDomain.DueDayOverflowClamp,
			},
			leaseStart:    "2026-04-01",
			leaseEnd:      "2027-03-31",
			prepaidMonths: 0,
			// Apr-Jun paid Jul 15; Jul-Sep paid Oct 15; Oct-Dec paid Jan 15 2027; Jan-Mar paid Apr 15 2027
			// Apr 15 2027 > Mar 31 2027 → excluded. So 3 rows.
			wantCount:    3,
			wantFirstDue: "2026-07-15",
		},
		// ── Quadrimonthly + advance ────────────────────────────────────────────
		{
			name: "quadrimonthly advance due_day=1 12-month lease (3 rows)",
			profile: rentalDomain.PaymentProfile{
				Frequency:      rentalDomain.PaymentFrequencyQuadrimonthly,
				Basis:          rentalDomain.BillingBasisAdvance,
				DueDay:         1,
				DueDayOverflow: rentalDomain.DueDayOverflowClamp,
			},
			leaseStart:    "2026-01-01",
			leaseEnd:      "2026-12-31",
			prepaidMonths: 0,
			// Jan 1, May 1, Sep 1
			wantCount:    3,
			wantFirstDue: "2026-01-01",
		},
		// ── Semi-annually + advance ────────────────────────────────────────────
		{
			name: "semi_annually advance due_day=1 12-month lease (2 rows)",
			profile: rentalDomain.PaymentProfile{
				Frequency:      rentalDomain.PaymentFrequencySemiAnnually,
				Basis:          rentalDomain.BillingBasisAdvance,
				DueDay:         1,
				DueDayOverflow: rentalDomain.DueDayOverflowClamp,
			},
			leaseStart:    "2026-01-01",
			leaseEnd:      "2026-12-31",
			prepaidMonths: 0,
			// Jan 1, Jul 1
			wantCount:    2,
			wantFirstDue: "2026-01-01",
		},
		// ── Semi-annually + arrears ────────────────────────────────────────────
		{
			name: "semi_annually arrears due_day=1 12-month lease (2 rows)",
			profile: rentalDomain.PaymentProfile{
				Frequency:      rentalDomain.PaymentFrequencySemiAnnually,
				Basis:          rentalDomain.BillingBasisArrears,
				DueDay:         1,
				DueDayOverflow: rentalDomain.DueDayOverflowClamp,
			},
			leaseStart:    "2026-01-01",
			leaseEnd:      "2026-12-31",
			prepaidMonths: 0,
			// Jan-Jun paid Jul 1; Jul-Dec paid Jan 1 2027 (after end → excluded)
			wantCount:    1,
			wantFirstDue: "2026-07-01",
		},
		// ── Annually + advance ─────────────────────────────────────────────────
		{
			name: "annually advance due_day=1 24-month lease (2 rows)",
			profile: rentalDomain.PaymentProfile{
				Frequency:      rentalDomain.PaymentFrequencyAnnually,
				Basis:          rentalDomain.BillingBasisAdvance,
				DueDay:         1,
				DueDayOverflow: rentalDomain.DueDayOverflowClamp,
			},
			leaseStart:    "2026-01-01",
			leaseEnd:      "2027-12-31",
			prepaidMonths: 0,
			wantCount:     2,
			wantFirstDue:  "2026-01-01",
		},
		// ── due_day=31 + clamp in February ────────────────────────────────────
		{
			name: "monthly advance due_day=31 clamp: Jan 31 → Feb 28",
			profile: rentalDomain.PaymentProfile{
				Frequency:      rentalDomain.PaymentFrequencyMonthly,
				Basis:          rentalDomain.BillingBasisAdvance,
				DueDay:         31,
				DueDayOverflow: rentalDomain.DueDayOverflowClamp,
			},
			leaseStart:    "2026-01-31",
			leaseEnd:      "2026-04-30",
			prepaidMonths: 0,
			// Jan 31, Feb 28, Mar 31, Apr 30
			wantCount:    4,
			wantFirstDue: "2026-01-31",
		},
		// ── due_day=31 + next_month in February ───────────────────────────────
		{
			name: "monthly advance due_day=31 next_month: Feb → Mar 1",
			profile: rentalDomain.PaymentProfile{
				Frequency:      rentalDomain.PaymentFrequencyMonthly,
				Basis:          rentalDomain.BillingBasisAdvance,
				DueDay:         31,
				DueDayOverflow: rentalDomain.DueDayOverflowNextMonth,
			},
			leaseStart:    "2026-01-31",
			leaseEnd:      "2026-04-30",
			prepaidMonths: 0,
			// Jan 31, Mar 1 (Feb overflows to Mar 1), Mar 31, Apr 30 (Apr overflows to May 1 → excluded)
			// Apr 30 is the lease end; May 1 > Apr 30 → 3 rows.
			wantCount:    3,
			wantFirstDue: "2026-01-31",
		},
		// ── Prepaid months offset ──────────────────────────────────────────────
		{
			name: "monthly advance due_day=5 2 prepaid months (schedule starts month 3)",
			profile: rentalDomain.PaymentProfile{
				Frequency:      rentalDomain.PaymentFrequencyMonthly,
				Basis:          rentalDomain.BillingBasisAdvance,
				DueDay:         5,
				DueDayOverflow: rentalDomain.DueDayOverflowClamp,
				FirstPayment: rentalDomain.FirstPaymentConfig{
					PrepaidRentMonths: intPtr(2),
				},
			},
			leaseStart:    "2026-04-15",
			leaseEnd:      "2027-04-14",
			prepaidMonths: 2,
			// Schedule cursor = Apr 15 + 2mo = Jun 15. FirstDueDate at due_day=5:
			// Jun 5 < Jun 15 (leaseStart for cursor) → advance to Jul 5? No, FirstDueDate
			// uses leaseStart (Apr 15) + 2mo = Jun 15, then computes dueDay in Jun: Jun 5.
			// Jun 5 < lease.StartDate (Apr 15)? No, Jun 5 > Apr 15. But FirstDueDate
			// checks: candidate < leaseStart? Jun 5 >= Apr 15 → no advance. So firstDue = Jun 5.
			// But wait: advance basis; target is Jun: due_day=5 → Jun 5. Jun 5 > Apr 15.
			// Schedule: Jun 5, Jul 5, Aug 5, ..., Apr 5 2027 (within Apr 14 2027)
			// Count = 11 months (Jun 2026 through Apr 2027)
			wantCount:    11,
			wantFirstDue: "2026-06-05",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			payRepo := &stubPaymentRepo{}
			resolver := NewLeaseSettingsResolver()

			svc := &LeaseService{
				paymentRepo:           payRepo,
				leaseSettingsResolver: resolver, // signals prepaid offset is active
			}

			profile := tc.profile
			lease := buildSchedTestLease(
				parseDate(tc.leaseStart),
				parseDate(tc.leaseEnd),
				domain.Money{Amount: 100000, Currency: "XOF"},
				profile.DueDay,
			)
			applyProfileToLease(lease, profile)
			_ = monthlyRent

			tenantID := domain.NewID()
			createdBy := domain.NewID()

			if err := svc.generatePaymentSchedule(context.Background(), lease, tenantID, createdBy, nil, false); err != nil {
				t.Fatalf("generatePaymentSchedule returned error: %v", err)
			}

			got := len(payRepo.created)
			if got != tc.wantCount {
				t.Errorf("row count = %d, want %d", got, tc.wantCount)
			}

			if tc.wantCount > 0 {
				firstDue := payRepo.created[0].DueDate
				want := parseDate(tc.wantFirstDue)
				if !firstDue.Equal(want) {
					t.Errorf("first due date = %s, want %s",
						firstDue.Format("2006-01-02"), want.Format("2006-01-02"))
				}
			}

			// Verify PreviewPaymentSchedule agrees with the write path.
			preview := svc.PreviewPaymentSchedule(lease, nil, false)
			if preview.Count != tc.wantCount {
				t.Errorf("PreviewPaymentSchedule count = %d, want %d (must match write path)", preview.Count, tc.wantCount)
			}
			if tc.wantCount > 0 {
				wantEarliest := parseDate(tc.wantFirstDue)
				if !preview.EarliestDueDate.Equal(wantEarliest) {
					t.Errorf("PreviewPaymentSchedule earliest = %s, want %s",
						preview.EarliestDueDate.Format("2006-01-02"), wantEarliest.Format("2006-01-02"))
				}
			}
		})
	}
}

// IF-10 cutover — an invoice-mode lease generates NO schedule rows (it is billed
// by the invoice lifecycle); the pure Preview twin must agree. Schedule-mode is
// unchanged. billing_mode is the gate, so with the flag OFF this never fires.
func TestGeneratePaymentSchedule_InvoiceMode_SkipsSchedule(t *testing.T) {
	t.Parallel()

	payRepo := &stubPaymentRepo{}
	svc := &LeaseService{
		paymentRepo:           payRepo,
		leaseSettingsResolver: NewLeaseSettingsResolver(),
	}
	profile := rentalDomain.PaymentProfile{
		Frequency:      rentalDomain.PaymentFrequencyMonthly,
		Basis:          rentalDomain.BillingBasisAdvance,
		DueDay:         1,
		DueDayOverflow: rentalDomain.DueDayOverflowClamp,
	}
	lease := buildSchedTestLease(parseDate("2026-04-01"), parseDate("2027-03-31"),
		domain.Money{Amount: 100000, Currency: "XOF"}, profile.DueDay)
	applyProfileToLease(lease, profile)

	// Baseline: schedule-mode generates rows.
	lease.BillingMode = rentalDomain.BillingModeSchedule
	if err := svc.generatePaymentSchedule(context.Background(), lease, domain.NewID(), domain.NewID(), nil, false); err != nil {
		t.Fatalf("schedule-mode generatePaymentSchedule error: %v", err)
	}
	if len(payRepo.created) == 0 {
		t.Fatalf("schedule-mode should generate rows, got 0")
	}

	// IF-10: invoice-mode generates zero schedule rows.
	payRepo.created = nil
	lease.BillingMode = rentalDomain.BillingModeInvoice
	if err := svc.generatePaymentSchedule(context.Background(), lease, domain.NewID(), domain.NewID(), nil, false); err != nil {
		t.Fatalf("invoice-mode generatePaymentSchedule error: %v", err)
	}
	if got := len(payRepo.created); got != 0 {
		t.Errorf("invoice-mode should generate 0 schedule rows, got %d", got)
	}

	// The pure Preview twin must agree.
	if preview := svc.PreviewPaymentSchedule(lease, nil, false); !preview.Suppressed || preview.Count != 0 {
		t.Errorf("invoice-mode preview = {Suppressed:%v, Count:%d}, want {true, 0}", preview.Suppressed, preview.Count)
	}
}

// intPtr is a test helper that returns a *int.
func intPtr(v int) *int { return &v }
