package services_test

import (
	"testing"
	"time"

	"maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
)

func mustParseDate(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

// TestPeriodLabel_Render covers every label format combination in Appendix
// C.1: monthly EN/FR, quarterly (same-year + cross-year, calendar-aligned
// + lease-anchored), annual (same-year + cross-year), in both locales.
func TestPeriodLabel_Render(t *testing.T) {
	svc := services.NewPeriodLabelService()

	cases := []struct {
		name       string
		anchor     string
		freq       rentalDomain.PaymentFrequency
		idx        int
		locale     string
		want       string
	}{
		// Monthly — anchor Jan 5 2025
		{"monthly EN P1", "2025-01-05", rentalDomain.PaymentFrequencyMonthly, 1, "en", "Jan 2025"},
		{"monthly FR P1", "2025-01-05", rentalDomain.PaymentFrequencyMonthly, 1, "fr", "janv. 2025"},
		{"monthly EN P3", "2025-01-05", rentalDomain.PaymentFrequencyMonthly, 3, "en", "Mar 2025"},
		{"monthly FR P3", "2025-01-05", rentalDomain.PaymentFrequencyMonthly, 3, "fr", "mars 2025"},

		// Quarterly calendar-aligned — anchor Jan 5 2025
		{"quarterly EN P1 (calendar-aligned)", "2025-01-05", rentalDomain.PaymentFrequencyQuarterly, 1, "en", "Jan–Mar 2025"},
		{"quarterly FR P1 (calendar-aligned)", "2025-01-05", rentalDomain.PaymentFrequencyQuarterly, 1, "fr", "janv.–mars 2025"},

		// Quarterly NOT calendar-aligned — anchor Feb 15 2026.
		// Per proposal Appendix A.5: label is "Feb–Apr 2026" (3 whole
		// months, month-count rule — actual coverage is Feb 15-May 14).
		{"quarterly EN P1 (Feb anchor)", "2026-02-15", rentalDomain.PaymentFrequencyQuarterly, 1, "en", "Feb–Apr 2026"},
		{"quarterly FR P1 (Feb anchor)", "2026-02-15", rentalDomain.PaymentFrequencyQuarterly, 1, "fr", "févr.–avr. 2026"},

		// Quarterly cross-year — P4 of Feb-15-anchored quarterly. Per A.5
		// the label is "Nov 2026 – Jan 2027" (Nov-Dec-Jan whole months).
		{"quarterly EN P4 (cross-year)", "2026-02-15", rentalDomain.PaymentFrequencyQuarterly, 4, "en", "Nov 2026–Jan 2027"},
		{"quarterly FR P4 (cross-year)", "2026-02-15", rentalDomain.PaymentFrequencyQuarterly, 4, "fr", "nov. 2026–janv. 2027"},

		// Bi-monthly same-year
		{"bimonthly EN P1", "2025-01-01", rentalDomain.PaymentFrequencyBimonthly, 1, "en", "Jan–Feb 2025"},
		{"bimonthly FR P1", "2025-01-01", rentalDomain.PaymentFrequencyBimonthly, 1, "fr", "janv.–févr. 2025"},
		// Bi-monthly cross-year — anchor Jan 1, P6 = Nov 1 2025 - Dec 31 2025 (same year, end Dec)
		// → use a Dec-anchor case to force cross-year
		{"bimonthly EN P1 (Dec anchor crosses year)", "2025-12-01", rentalDomain.PaymentFrequencyBimonthly, 1, "en", "Dec 2025–Jan 2026"},
		{"bimonthly FR P1 (Dec anchor crosses year)", "2025-12-01", rentalDomain.PaymentFrequencyBimonthly, 1, "fr", "déc. 2025–janv. 2026"},

		// Semi-annual same-year
		{"semi-annual EN P1 (Jan anchor)", "2025-01-01", rentalDomain.PaymentFrequencySemiAnnually, 1, "en", "Jan–Jun 2025"},
		// Semi-annual — Jul anchor, P1 spans Jul-Dec (whole months by the
		// month-count rule per Appendix A.5; day-precision end is Jan 14
		// but the label uses month-count for human readability).
		{"semi-annual EN P1 (Jul anchor)", "2025-07-15", rentalDomain.PaymentFrequencySemiAnnually, 1, "en", "Jul–Dec 2025"},
		{"semi-annual FR P1 (Jul anchor)", "2025-07-15", rentalDomain.PaymentFrequencySemiAnnually, 1, "fr", "juill.–déc. 2025"},

		// Semi-annual cross-year — Oct anchor, P1 spans Oct-Mar (cross-year)
		{"semi-annual EN P1 (Oct anchor crosses year)", "2025-10-01", rentalDomain.PaymentFrequencySemiAnnually, 1, "en", "Oct 2025–Mar 2026"},
		{"semi-annual FR P1 (Oct anchor crosses year)", "2025-10-01", rentalDomain.PaymentFrequencySemiAnnually, 1, "fr", "oct. 2025–mars 2026"},

		// Annual — Jan 1 anchor → year-only label
		{"annual EN P1 (Jan 1 anchor)", "2025-01-01", rentalDomain.PaymentFrequencyAnnually, 1, "en", "2025"},
		{"annual FR P1 (Jan 1 anchor)", "2025-01-01", rentalDomain.PaymentFrequencyAnnually, 1, "fr", "2025"},

		// Annual — non-Jan-1 anchor → month-range label
		{"annual EN P1 (Jun 1 anchor)", "2025-06-01", rentalDomain.PaymentFrequencyAnnually, 1, "en", "Jun 2025–May 2026"},
		{"annual FR P1 (Jun 1 anchor)", "2025-06-01", rentalDomain.PaymentFrequencyAnnually, 1, "fr", "juin 2025–mai 2026"},

		// Locale fallback — unknown locale defaults to EN
		{"unknown locale falls back to EN", "2025-01-05", rentalDomain.PaymentFrequencyMonthly, 1, "es", "Jan 2025"},

		// Period 0 returns empty string (sentinel)
		{"period_index 0 → empty", "2025-01-05", rentalDomain.PaymentFrequencyMonthly, 0, "en", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := svc.Render(mustParseDate(tc.anchor), tc.freq, tc.idx, tc.locale)
			if got != tc.want {
				t.Errorf("Render(%q, %q, %d, %q) = %q, want %q",
					tc.anchor, tc.freq, tc.idx, tc.locale, got, tc.want)
			}
		})
	}
}
