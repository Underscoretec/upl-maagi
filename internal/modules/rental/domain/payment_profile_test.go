package domain_test

import (
	"testing"
	"time"

	"maagi/internal/modules/rental/domain"
)

// ─── BillingBasis ─────────────────────────────────────────────────────────────

func TestBillingBasis_IsValid(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		basis domain.BillingBasis
		want  bool
	}{
		{"advance is valid", domain.BillingBasisAdvance, true},
		{"arrears is valid", domain.BillingBasisArrears, true},
		{"empty string is invalid", "", false},
		{"typo is invalid", "Advance", false},
		{"unknown value is invalid", "before_consumption", false},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := tc.basis.IsValid()
			if got != tc.want {
				t.Errorf("BillingBasis(%q).IsValid() = %v, want %v", tc.basis, got, tc.want)
			}
		})
	}
}

// ─── PaymentFrequency ─────────────────────────────────────────────────────────

func TestPaymentFrequency_MonthsPerPeriod(t *testing.T) {
	t.Parallel()

	cases := []struct {
		freq domain.PaymentFrequency
		want int
	}{
		{domain.PaymentFrequencyMonthly, 1},
		{domain.PaymentFrequencyBimonthly, 2},
		{domain.PaymentFrequencyQuarterly, 3},
		{domain.PaymentFrequencyQuadrimonthly, 4},
		{domain.PaymentFrequencySemiAnnually, 6},
		{domain.PaymentFrequencyAnnually, 12},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(string(tc.freq), func(t *testing.T) {
			t.Parallel()
			got := tc.freq.MonthsPerPeriod()
			if got != tc.want {
				t.Errorf("PaymentFrequency(%q).MonthsPerPeriod() = %d, want %d", tc.freq, got, tc.want)
			}
		})
	}
}

func TestPaymentFrequency_MonthsPerPeriod_Unknown(t *testing.T) {
	t.Parallel()
	// Unknown cadence should degrade to 1 (monthly) so callers never get 0-period loops.
	got := domain.PaymentFrequency("custom").MonthsPerPeriod()
	if got != 1 {
		t.Errorf("unknown PaymentFrequency.MonthsPerPeriod() = %d, want 1 (graceful degradation)", got)
	}
}

func TestPaymentFrequency_IsValid(t *testing.T) {
	t.Parallel()

	validFreqs := []domain.PaymentFrequency{
		domain.PaymentFrequencyMonthly,
		domain.PaymentFrequencyBimonthly,
		domain.PaymentFrequencyQuarterly,
		domain.PaymentFrequencyQuadrimonthly,
		domain.PaymentFrequencySemiAnnually,
		domain.PaymentFrequencyAnnually,
	}

	for _, f := range validFreqs {
		f := f
		t.Run("valid/"+string(f), func(t *testing.T) {
			t.Parallel()
			if !f.IsValid() {
				t.Errorf("PaymentFrequency(%q).IsValid() = false, want true", f)
			}
		})
	}

	invalidFreqs := []domain.PaymentFrequency{"", "weekly", "daily", "custom_interval"}
	for _, f := range invalidFreqs {
		f := f
		t.Run("invalid/"+string(f), func(t *testing.T) {
			t.Parallel()
			if f.IsValid() {
				t.Errorf("PaymentFrequency(%q).IsValid() = true, want false", f)
			}
		})
	}
}

// ─── FirstPaymentConfig ───────────────────────────────────────────────────────

func TestFirstPaymentConfig_EffectivePrepaidRentMonths_NilUsesFrequency(t *testing.T) {
	t.Parallel()

	cases := []struct {
		freq domain.PaymentFrequency
		want int
	}{
		{domain.PaymentFrequencyMonthly, 1},
		{domain.PaymentFrequencyBimonthly, 2},
		{domain.PaymentFrequencyQuarterly, 3},
		{domain.PaymentFrequencyQuadrimonthly, 4},
		{domain.PaymentFrequencySemiAnnually, 6},
		{domain.PaymentFrequencyAnnually, 12},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(string(tc.freq), func(t *testing.T) {
			t.Parallel()
			cfg := domain.FirstPaymentConfig{
				DepositMonths:     2,
				PrepaidRentMonths: nil, // derive from frequency
				FeeCodes:          []string{},
			}
			got := cfg.EffectivePrepaidRentMonths(tc.freq)
			if got != tc.want {
				t.Errorf("EffectivePrepaidRentMonths(%q) nil→ = %d, want %d", tc.freq, got, tc.want)
			}
		})
	}
}

func TestFirstPaymentConfig_EffectivePrepaidRentMonths_ExplicitOverridesFrequency(t *testing.T) {
	t.Parallel()

	// Explicit value of 5 should override the quarterly cadence default of 3.
	v := 5
	cfg := domain.FirstPaymentConfig{
		PrepaidRentMonths: &v,
	}
	got := cfg.EffectivePrepaidRentMonths(domain.PaymentFrequencyQuarterly)
	if got != 5 {
		t.Errorf("EffectivePrepaidRentMonths with explicit=5, quarterly: got %d, want 5", got)
	}
}

func TestFirstPaymentConfig_EffectivePrepaidRentMonths_ExplicitZero(t *testing.T) {
	t.Parallel()

	// Explicit 0 means "no prepaid rent" — must NOT fall through to cadence default.
	v := 0
	cfg := domain.FirstPaymentConfig{
		PrepaidRentMonths: &v,
	}
	got := cfg.EffectivePrepaidRentMonths(domain.PaymentFrequencyAnnually)
	if got != 0 {
		t.Errorf("EffectivePrepaidRentMonths with explicit=0: got %d, want 0", got)
	}
}

// ─── PaymentProfile.Validate ──────────────────────────────────────────────────

func TestPaymentProfile_Validate_HappyPath(t *testing.T) {
	t.Parallel()

	p := domain.DefaultPaymentProfile()
	if err := p.Validate(); err != nil {
		t.Errorf("DefaultPaymentProfile().Validate() returned unexpected error: %v", err)
	}
}

func TestPaymentProfile_Validate_InvalidBasis(t *testing.T) {
	t.Parallel()

	p := domain.DefaultPaymentProfile()
	p.Basis = "before_consumption"
	if err := p.Validate(); err == nil {
		t.Error("expected validation error for invalid basis, got nil")
	}
}

func TestPaymentProfile_Validate_InvalidFrequency(t *testing.T) {
	t.Parallel()

	p := domain.DefaultPaymentProfile()
	p.Frequency = "weekly"
	if err := p.Validate(); err == nil {
		t.Error("expected validation error for invalid frequency, got nil")
	}
}

func TestPaymentProfile_Validate_DueDayOutOfRange(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		dueDay int
	}{
		{"negative", -1},
		{"over 31", 32},
		{"way over", 99},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			p := domain.DefaultPaymentProfile()
			p.DueDay = tc.dueDay
			if err := p.Validate(); err == nil {
				t.Errorf("expected validation error for due_day=%d, got nil", tc.dueDay)
			}
		})
	}
}

func TestPaymentProfile_Validate_DueDayZero(t *testing.T) {
	t.Parallel()

	// 0 is the "last day of month" sentinel — permitted in v1.
	p := domain.DefaultPaymentProfile()
	p.DueDay = 0
	if err := p.Validate(); err != nil {
		t.Errorf("due_day=0 (last-day sentinel) should be valid, got error: %v", err)
	}
}

func TestPaymentProfile_Validate_InvalidOverflow(t *testing.T) {
	t.Parallel()

	p := domain.DefaultPaymentProfile()
	p.DueDayOverflow = "roll_back" // old name — invalid now
	if err := p.Validate(); err == nil {
		t.Error("expected validation error for invalid due_day_overflow, got nil")
	}
}

func TestPaymentProfile_Validate_NegativeDepositMonths(t *testing.T) {
	t.Parallel()

	p := domain.DefaultPaymentProfile()
	p.FirstPayment.DepositMonths = -1
	if err := p.Validate(); err == nil {
		t.Error("expected validation error for negative deposit_months, got nil")
	}
}

func TestPaymentProfile_Validate_NegativePrepaidRentMonths(t *testing.T) {
	t.Parallel()

	p := domain.DefaultPaymentProfile()
	v := -1
	p.FirstPayment.PrepaidRentMonths = &v
	if err := p.Validate(); err == nil {
		t.Error("expected validation error for negative prepaid_rent_months, got nil")
	}
}

// ─── DefaultPaymentProfile ────────────────────────────────────────────────────

func TestDefaultPaymentProfile_Values(t *testing.T) {
	t.Parallel()

	p := domain.DefaultPaymentProfile()

	if p.Basis != domain.BillingBasisAdvance {
		t.Errorf("default Basis = %q, want %q", p.Basis, domain.BillingBasisAdvance)
	}
	if p.Frequency != domain.PaymentFrequencyMonthly {
		t.Errorf("default Frequency = %q, want %q", p.Frequency, domain.PaymentFrequencyMonthly)
	}
	if p.DueDay != 1 {
		t.Errorf("default DueDay = %d, want 1", p.DueDay)
	}
	if p.DueDayOverflow != domain.DueDayOverflowClamp {
		t.Errorf("default DueDayOverflow = %q, want %q", p.DueDayOverflow, domain.DueDayOverflowClamp)
	}
	if p.FirstPayment.DepositMonths != 2 {
		t.Errorf("default DepositMonths = %d, want 2", p.FirstPayment.DepositMonths)
	}
	if p.FirstPayment.PrepaidRentMonths != nil {
		t.Errorf("default PrepaidRentMonths = %v, want nil (cadence-derived)", p.FirstPayment.PrepaidRentMonths)
	}
	if len(p.FirstPayment.FeeCodes) != 0 {
		t.Errorf("default FeeCodes = %v, want empty slice", p.FirstPayment.FeeCodes)
	}
}

func TestDefaultPaymentProfile_IsValid(t *testing.T) {
	t.Parallel()

	p := domain.DefaultPaymentProfile()
	if err := p.Validate(); err != nil {
		t.Fatalf("DefaultPaymentProfile should be valid, got: %v", err)
	}
}

func TestDefaultPaymentProfile_CadenceDerivedPrepaidMonths(t *testing.T) {
	t.Parallel()

	p := domain.DefaultPaymentProfile()
	// nil PrepaidRentMonths + monthly frequency → 1
	got := p.FirstPayment.EffectivePrepaidRentMonths(p.Frequency)
	if got != 1 {
		t.Errorf("DefaultPaymentProfile EffectivePrepaidRentMonths = %d, want 1", got)
	}
}

// ─── EffectiveSchedule.NextDueDate ────────────────────────────────────────────

// makeProfile is a convenience helper for test cases.
func makeProfile(freq domain.PaymentFrequency, basis domain.BillingBasis, dueDay int, overflow domain.DueDayOverflow) domain.PaymentProfile {
	return domain.PaymentProfile{
		Frequency:      freq,
		Basis:          basis,
		DueDay:         dueDay,
		DueDayOverflow: overflow,
	}
}

func mustDate(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t.UTC()
}

func TestEffectiveSchedule_NextDueDate(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name        string
		profile     domain.PaymentProfile
		lastDueDate string
		want        string
	}{
		// ── Monthly + advance ──────────────────────────────────────────────────
		{
			name:        "monthly advance due_day=1 basic",
			profile:     makeProfile(domain.PaymentFrequencyMonthly, domain.BillingBasisAdvance, 1, domain.DueDayOverflowClamp),
			lastDueDate: "2026-05-01",
			want:        "2026-06-01",
		},
		{
			name:        "monthly advance due_day=5",
			profile:     makeProfile(domain.PaymentFrequencyMonthly, domain.BillingBasisAdvance, 5, domain.DueDayOverflowClamp),
			lastDueDate: "2026-05-05",
			want:        "2026-06-05",
		},
		// ── Monthly + arrears ──────────────────────────────────────────────────
		{
			name:        "monthly arrears due_day=5 (May covered, paid June)",
			profile:     makeProfile(domain.PaymentFrequencyMonthly, domain.BillingBasisArrears, 5, domain.DueDayOverflowClamp),
			lastDueDate: "2026-06-05",
			want:        "2026-07-05",
		},
		// ── Bimonthly + advance ────────────────────────────────────────────────
		{
			name:        "bimonthly advance due_day=1",
			profile:     makeProfile(domain.PaymentFrequencyBimonthly, domain.BillingBasisAdvance, 1, domain.DueDayOverflowClamp),
			lastDueDate: "2026-04-01",
			want:        "2026-06-01",
		},
		// ── Quarterly + advance ────────────────────────────────────────────────
		{
			name:        "quarterly advance due_day=15 (Apr-Jun paid Apr-15, next Jul-15)",
			profile:     makeProfile(domain.PaymentFrequencyQuarterly, domain.BillingBasisAdvance, 15, domain.DueDayOverflowClamp),
			lastDueDate: "2026-04-15",
			want:        "2026-07-15",
		},
		// ── Quarterly + arrears ────────────────────────────────────────────────
		{
			name:        "quarterly arrears due_day=15 (Apr-Jun paid Jul-15, next Oct-15)",
			profile:     makeProfile(domain.PaymentFrequencyQuarterly, domain.BillingBasisArrears, 15, domain.DueDayOverflowClamp),
			lastDueDate: "2026-07-15",
			want:        "2026-10-15",
		},
		// ── Quadrimonthly + advance ────────────────────────────────────────────
		{
			name:        "quadrimonthly advance due_day=1",
			profile:     makeProfile(domain.PaymentFrequencyQuadrimonthly, domain.BillingBasisAdvance, 1, domain.DueDayOverflowClamp),
			lastDueDate: "2026-01-01",
			want:        "2026-05-01",
		},
		// ── Semi-annually + arrears ────────────────────────────────────────────
		{
			name:        "semi_annually arrears due_day=1",
			profile:     makeProfile(domain.PaymentFrequencySemiAnnually, domain.BillingBasisArrears, 1, domain.DueDayOverflowClamp),
			lastDueDate: "2026-07-01",
			want:        "2027-01-01",
		},
		// ── Annually + advance ─────────────────────────────────────────────────
		{
			name:        "annually advance due_day=1",
			profile:     makeProfile(domain.PaymentFrequencyAnnually, domain.BillingBasisAdvance, 1, domain.DueDayOverflowClamp),
			lastDueDate: "2026-01-01",
			want:        "2027-01-01",
		},
		// ── due_day=31 in February + clamp ─────────────────────────────────────
		{
			name:        "monthly advance due_day=31 February clamp → Feb 28",
			profile:     makeProfile(domain.PaymentFrequencyMonthly, domain.BillingBasisAdvance, 31, domain.DueDayOverflowClamp),
			lastDueDate: "2026-01-31",
			want:        "2026-02-28",
		},
		// ── due_day=31 in February + next_month ────────────────────────────────
		{
			name:        "monthly advance due_day=31 February next_month → Mar 1",
			profile:     makeProfile(domain.PaymentFrequencyMonthly, domain.BillingBasisAdvance, 31, domain.DueDayOverflowNextMonth),
			lastDueDate: "2026-01-31",
			want:        "2026-03-01",
		},
		// ── due_day=31 in a 30-day month + clamp ──────────────────────────────
		{
			name:        "monthly advance due_day=31 April clamp → Apr 30",
			profile:     makeProfile(domain.PaymentFrequencyMonthly, domain.BillingBasisAdvance, 31, domain.DueDayOverflowClamp),
			lastDueDate: "2026-03-31",
			want:        "2026-04-30",
		},
		// ── Cross-year boundary ────────────────────────────────────────────────
		{
			name:        "monthly advance Dec → Jan cross-year",
			profile:     makeProfile(domain.PaymentFrequencyMonthly, domain.BillingBasisAdvance, 5, domain.DueDayOverflowClamp),
			lastDueDate: "2026-12-05",
			want:        "2027-01-05",
		},
		// ── Leap year (Feb 29 for due_day=29, 2028 is a leap year) ────────────
		{
			name:        "monthly advance due_day=29 Feb in leap year 2028",
			profile:     makeProfile(domain.PaymentFrequencyMonthly, domain.BillingBasisAdvance, 29, domain.DueDayOverflowClamp),
			lastDueDate: "2028-01-29",
			want:        "2028-02-29",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			es := domain.EffectiveSchedule{Profile: tc.profile}
			got := es.NextDueDate(mustDate(tc.lastDueDate))
			want := mustDate(tc.want)

			if !got.Equal(want) {
				t.Errorf("NextDueDate(%s) = %s, want %s",
					tc.lastDueDate, got.Format("2006-01-02"), want.Format("2006-01-02"))
			}
		})
	}
}

func TestEffectiveSchedule_FirstDueDate(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name          string
		profile       domain.PaymentProfile
		leaseStart    string
		prepaidMonths int
		want          string
	}{
		{
			name:          "monthly advance prepaid=2 → schedule starts month 3",
			profile:       makeProfile(domain.PaymentFrequencyMonthly, domain.BillingBasisAdvance, 5, domain.DueDayOverflowClamp),
			leaseStart:    "2026-04-15",
			prepaidMonths: 2,
			want:          "2026-06-05",
		},
		{
			name:          "monthly advance prepaid=0 → first due day in same month (or next if before start)",
			profile:       makeProfile(domain.PaymentFrequencyMonthly, domain.BillingBasisAdvance, 1, domain.DueDayOverflowClamp),
			leaseStart:    "2026-04-15",
			prepaidMonths: 0,
			// Apr 1 is before Apr 15 → advance to May 1
			want: "2026-05-01",
		},
		{
			name:          "quarterly advance prepaid=0 due_day=15",
			profile:       makeProfile(domain.PaymentFrequencyQuarterly, domain.BillingBasisAdvance, 15, domain.DueDayOverflowClamp),
			leaseStart:    "2026-04-01",
			prepaidMonths: 0,
			want:          "2026-04-15",
		},
		{
			name:          "quarterly arrears prepaid=0 due_day=15 → Jul 15",
			profile:       makeProfile(domain.PaymentFrequencyQuarterly, domain.BillingBasisArrears, 15, domain.DueDayOverflowClamp),
			leaseStart:    "2026-04-01",
			prepaidMonths: 0,
			want:          "2026-07-15",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			es := domain.EffectiveSchedule{Profile: tc.profile}
			got := es.FirstDueDate(mustDate(tc.leaseStart), tc.prepaidMonths)
			want := mustDate(tc.want)

			if !got.Equal(want) {
				t.Errorf("FirstDueDate(leaseStart=%s, prepaid=%d) = %s, want %s",
					tc.leaseStart, tc.prepaidMonths,
					got.Format("2006-01-02"), want.Format("2006-01-02"))
			}
		})
	}
}
