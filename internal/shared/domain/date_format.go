// Package domain — date_format.go
//
// Country → Go date layout mapping. The tenant's civil date format is
// DERIVED from where the tenant is registered — not a customization,
// not a per-tenant knob, not overridable. A tenant in Côte d'Ivoire
// gets DD/MM/YYYY because that's the CI convention, same reason a US
// tenant gets MM/DD/YYYY. There is no legitimate reason to let a
// French-locale operator ask for US date formatting; if you find
// yourself wanting one, you probably want a locale override, not a
// date-format override.
//
// This mirrors how the frontend's date.ts handles the same problem:
// vue-i18n locale → Intl.DateTimeFormat → automatic per-country
// civil format. This file is the backend equivalent for Go, where
// time.Format has no native locale awareness.
//
// Extending the map (onboarding a new country) is a one-line change.
// Changing an entry means changing every date in that country's PDFs
// and API responses — the test file pins the current mapping to catch
// silent drift.
package domain

import (
	"strings"
	"time"
)

// PlatformDefaultDateLayout is the L0 fallback for unknown or empty
// country. ISO 8601 (YYYY-MM-DD) — unambiguous in every locale, so a
// caller with no country context still produces a non-misleading date.
// A tenant without a country in the DB (rollout window pre-backfill)
// gets this, not a country-specific guess.
const PlatformDefaultDateLayout = "2006-01-02" // YYYY-MM-DD

// dateLayoutByCountry maps ISO 3166-1 alpha-2 country codes to Go's
// time.Time layout string. Not a customization — the layout follows
// from where the tenant is registered.
var dateLayoutByCountry = map[string]string{
	// ─── DD/MM/YYYY — most of the world ────────────────────────────
	// West / Francophone Africa
	"CI": "02/01/2006", // Côte d'Ivoire
	"SN": "02/01/2006", // Senegal
	"BJ": "02/01/2006", // Benin
	"BF": "02/01/2006", // Burkina Faso
	"ML": "02/01/2006", // Mali
	"NE": "02/01/2006", // Niger
	"TG": "02/01/2006", // Togo
	"GN": "02/01/2006", // Guinea
	"SL": "02/01/2006", // Sierra Leone
	// Anglophone Africa
	"GH": "02/01/2006", // Ghana
	"NG": "02/01/2006", // Nigeria
	"KE": "02/01/2006", // Kenya
	"ZA": "02/01/2006", // South Africa
	// North Africa
	"MA": "02/01/2006", // Morocco
	"DZ": "02/01/2006", // Algeria
	"TN": "02/01/2006", // Tunisia
	"EG": "02/01/2006", // Egypt
	// Europe
	"FR": "02/01/2006", // France
	"BE": "02/01/2006", // Belgium
	"CH": "02/01/2006", // Switzerland
	"DE": "02/01/2006", // Germany
	"ES": "02/01/2006", // Spain
	"IT": "02/01/2006", // Italy
	"NL": "02/01/2006", // Netherlands
	"PT": "02/01/2006", // Portugal
	"GB": "02/01/2006", // United Kingdom
	// ─── MM/DD/YYYY — US convention ─────────────────────────────────
	"US": "01/02/2006",
	// ─── YYYY-MM-DD — bilingual / ISO neutral ───────────────────────
	"CA": "2006-01-02", // Canada (English + French — ISO is the neutral pick)
}

// DateLayoutForCountry returns the Go time.Time layout string for the
// country's civil date format. Empty / unknown country returns the
// platform default (ISO 8601). Country lookup is case-insensitive and
// tolerates whitespace, since callers may pass tenant.country as read
// from the DB without normalization.
func DateLayoutForCountry(country string) string {
	if layout, ok := dateLayoutByCountry[strings.ToUpper(strings.TrimSpace(country))]; ok {
		return layout
	}
	return PlatformDefaultDateLayout
}

// FormatDateForCountry formats t according to the country's civil date
// convention. Convenience wrapper — equivalent to
// t.Format(DateLayoutForCountry(country)).
func FormatDateForCountry(country string, t time.Time) string {
	return t.Format(DateLayoutForCountry(country))
}
