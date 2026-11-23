package domain

import (
	"testing"
	"time"
)

// TestDateLayoutForCountry pins the country → layout mapping. Extending
// the map (adding a country) is a one-line change; changing an existing
// entry means changing every date in that country's PDFs / API responses,
// so break these tests loud when the map moves.
func TestDateLayoutForCountry(t *testing.T) {
	cases := []struct {
		name    string
		country string
		want    string
	}{
		// DD/MM/YYYY block — West/Francophone Africa, Europe.
		{"CI (Côte d'Ivoire) → DD/MM/YYYY", "CI", "02/01/2006"},
		{"FR (France) → DD/MM/YYYY", "FR", "02/01/2006"},
		{"SN (Senegal) → DD/MM/YYYY", "SN", "02/01/2006"},
		{"BE (Belgium) → DD/MM/YYYY", "BE", "02/01/2006"},
		{"GB (United Kingdom) → DD/MM/YYYY", "GB", "02/01/2006"},
		{"ML (Mali) → DD/MM/YYYY", "ML", "02/01/2006"},
		{"BF (Burkina Faso) → DD/MM/YYYY", "BF", "02/01/2006"},
		// MM/DD/YYYY block — US convention.
		{"US (United States) → MM/DD/YYYY", "US", "01/02/2006"},
		// YYYY-MM-DD block — Canada (bilingual, ISO neutral).
		{"CA (Canada) → YYYY-MM-DD (bilingual, ISO neutral)", "CA", "2006-01-02"},
		// Unknown / empty → platform default (ISO 8601, unambiguous).
		{"Unknown country → platform default (ISO 8601)", "ZW", PlatformDefaultDateLayout},
		{"Empty country → platform default", "", PlatformDefaultDateLayout},
		// Case + whitespace tolerance — real callers pass tenant.country
		// which may not be normalized.
		{"Lowercase country still matches", "ci", "02/01/2006"},
		{"Mixed case still matches", "fR", "02/01/2006"},
		{"Whitespace trimmed", "  US  ", "01/02/2006"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := DateLayoutForCountry(tc.country)
			if got != tc.want {
				t.Errorf("DateLayoutForCountry(%q) = %q, want %q", tc.country, got, tc.want)
			}
		})
	}
}

// TestFormatDateForCountry proves the helper composes DateLayoutForCountry
// with time.Format correctly. Uses a fixed reference date so the expected
// output is stable across time zones / test runs.
func TestFormatDateForCountry(t *testing.T) {
	// 2026-07-11 (July 11, 2026). Chosen so the day (11) ≠ month (07) —
	// makes DD/MM vs MM/DD misorderings visible at a glance.
	ref := time.Date(2026, 7, 11, 0, 0, 0, 0, time.UTC)

	cases := []struct {
		name    string
		country string
		want    string
	}{
		{"CI → 11/07/2026 (DD/MM/YYYY)", "CI", "11/07/2026"},
		{"FR → 11/07/2026", "FR", "11/07/2026"},
		{"US → 07/11/2026 (MM/DD/YYYY)", "US", "07/11/2026"},
		{"CA → 2026-07-11 (YYYY-MM-DD)", "CA", "2026-07-11"},
		{"Unknown country → 2026-07-11 (platform default)", "ZW", "2026-07-11"},
		{"Empty country → 2026-07-11", "", "2026-07-11"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := FormatDateForCountry(tc.country, ref)
			if got != tc.want {
				t.Errorf("FormatDateForCountry(%q, %s) = %q, want %q",
					tc.country, ref.Format(time.RFC3339), got, tc.want)
			}
		})
	}
}

// TestPlatformDefaultDateLayout_IsISO pins the L0 floor. The choice of
// ISO 8601 (YYYY-MM-DD) as the default is deliberate: it's unambiguous
// across every locale, so a caller with no country context still
// produces a non-misleading date. Renaming or changing this constant
// changes every "unknown country" date in the system.
func TestPlatformDefaultDateLayout_IsISO(t *testing.T) {
	if PlatformDefaultDateLayout != "2006-01-02" {
		t.Errorf("PlatformDefaultDateLayout = %q, want %q — this constant is load-bearing (ISO 8601 is the unambiguous fallback for tenants with no country)",
			PlatformDefaultDateLayout, "2006-01-02")
	}
}
