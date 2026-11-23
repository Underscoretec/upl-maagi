package services

import (
	"fmt"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
)

// PeriodLabelService renders locale-aware human labels for a lease-relative
// period_index. Pure function over (lease.start_date, frequency,
// period_index, locale) — no DB calls.
//
// Format spec (Appendix C.1 of proposal):
//
//	Monthly                     → "Jan 2025"               / "janv. 2025"
//	Bi-monthly, same year       → "Jan–Feb 2025"           / "janv.–févr. 2025"
//	Bi-monthly, spans years     → "Dec 2025–Jan 2026"      / "déc. 2025–janv. 2026"
//	Quarterly                   → "Jan–Mar 2025"           / "janv.–mars 2025"
//	Quarterly, spans years      → "Nov 2026–Jan 2027"      / "nov. 2026–janv. 2027"
//	Semi-annual                 → "Jan–Jun 2025"           / "janv.–juin 2025"
//	Annual, same year           → "2025"                   / "2025"
//	Annual, spans years         → "Jun 2025–May 2026"      / "juin 2025–mai 2026"
type PeriodLabelService struct{}

// NewPeriodLabelService constructs the service. No dependencies.
func NewPeriodLabelService() *PeriodLabelService {
	return &PeriodLabelService{}
}

// Render returns the locale-aware label for the given period_index.
// locale should be "en" or "fr" (anything else falls back to "en").
//
// The function uses PeriodRange to compute the [start, endExcl) of the
// period, then formats based on cadence:
//   - Monthly: single month label
//   - Non-monthly: month-range label, with cross-year handling
//   - Annual: year label if same year, month-range otherwise
func (s *PeriodLabelService) Render(
	anchor time.Time,
	freq rentalDomain.PaymentFrequency,
	periodIndex int,
	locale string,
) string {
	if periodIndex < 1 {
		return ""
	}
	mpp := freq.MonthsPerPeriod()

	// Label endpoints use the MONTH-COUNT rule, not day-precision:
	//   start = anchor + (idx-1) × mpp        (whole months)
	//   end   = start  + (mpp - 1)            (last WHOLE month covered)
	// This matches proposal Appendix A.5 ("Feb 15 anchor, quarterly, P1 →
	// Feb–Apr 2026", where Apr is the last whole month even though period 1
	// actually runs through May 14 day-precision).
	start := anchor.AddDate(0, (periodIndex-1)*mpp, 0)
	end := start.AddDate(0, mpp-1, 0)

	if locale != "fr" {
		locale = "en"
	}

	startMonth := monthShort(start.Month(), locale)
	endMonth := monthShort(end.Month(), locale)
	startYear := start.Year()
	endYear := end.Year()

	switch {
	case mpp == 1:
		// Monthly — single month, single year.
		return fmt.Sprintf("%s %d", startMonth, startYear)

	case mpp == 12:
		// Annual — year-only when anchor is Jan 1 (the only case where
		// start month == Jan AND end month == Dec); otherwise month-range
		// with both years.
		if start.Month() == time.January && start.Day() == 1 {
			return fmt.Sprintf("%d", startYear)
		}
		return fmt.Sprintf("%s %d%s%s %d", startMonth, startYear, dash(), endMonth, endYear)

	default:
		// Bi-monthly / quarterly / quadrimonthly / semi-annually.
		if startYear == endYear {
			return fmt.Sprintf("%s%s%s %d", startMonth, dash(), endMonth, startYear)
		}
		return fmt.Sprintf("%s %d%s%s %d", startMonth, startYear, dash(), endMonth, endYear)
	}
}

// dash returns the en-dash separator used between months/years in labels.
// Lives as a function so future i18n nuances (e.g. CJK use cases) can
// override per-locale without touching the format strings.
func dash() string {
	return "–" // en-dash
}

// monthShort returns the locale-specific 3-letter abbreviation for a month.
// French uses Vue-i18n's `month.short` format (`janv.`, `févr.`, `juill.`);
// English uses `Jan`, `Feb`, `Jul`.
func monthShort(m time.Month, locale string) string {
	if locale == "fr" {
		return monthsFR[m-1]
	}
	return monthsEN[m-1]
}

var (
	monthsEN = []string{
		"Jan", "Feb", "Mar", "Apr", "May", "Jun",
		"Jul", "Aug", "Sep", "Oct", "Nov", "Dec",
	}
	monthsFR = []string{
		"janv.", "févr.", "mars", "avr.", "mai", "juin",
		"juill.", "août", "sept.", "oct.", "nov.", "déc.",
	}
)
