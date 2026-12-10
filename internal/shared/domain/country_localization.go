package domain

import "strings"

// CountryLocalization is a country's default language, currency (ISO 4217) and
// time zone (IANA). An agency starts from its country's values; it can change
// them afterwards.
type CountryLocalization struct {
	Language string
	Currency string
	Timezone string
}

// countryLocalizations covers the countries that have a country pack. A country
// with several time zones has no default one.
var countryLocalizations = map[string]CountryLocalization{
	// UEMOA (West African CFA franc, XOF)
	"BF": {Language: "fr", Currency: "XOF", Timezone: "Africa/Ouagadougou"},
	"BJ": {Language: "fr", Currency: "XOF", Timezone: "Africa/Porto-Novo"},
	"CI": {Language: "fr", Currency: "XOF", Timezone: "Africa/Abidjan"},
	"ML": {Language: "fr", Currency: "XOF", Timezone: "Africa/Bamako"},
	"NE": {Language: "fr", Currency: "XOF", Timezone: "Africa/Niamey"},
	"SN": {Language: "fr", Currency: "XOF", Timezone: "Africa/Dakar"},
	"TG": {Language: "fr", Currency: "XOF", Timezone: "Africa/Lome"},
	// CEMAC (Central African CFA franc, XAF)
	"CF": {Language: "fr", Currency: "XAF", Timezone: "Africa/Bangui"},
	"CG": {Language: "fr", Currency: "XAF", Timezone: "Africa/Brazzaville"},
	"CM": {Language: "fr", Currency: "XAF", Timezone: "Africa/Douala"},
	"GA": {Language: "fr", Currency: "XAF", Timezone: "Africa/Libreville"},
	"TD": {Language: "fr", Currency: "XAF", Timezone: "Africa/Ndjamena"},
	// Own currencies
	"GN": {Language: "fr", Currency: "GNF", Timezone: "Africa/Conakry"},
	"GH": {Language: "en", Currency: "GHS", Timezone: "Africa/Accra"},
	"LR": {Language: "en", Currency: "LRD", Timezone: "Africa/Monrovia"},
	"NG": {Language: "en", Currency: "NGN", Timezone: "Africa/Lagos"},
	"SL": {Language: "en", Currency: "SLE", Timezone: "Africa/Freetown"},
	"FR": {Language: "fr", Currency: "EUR", Timezone: "Europe/Paris"},
	// Several time zones
	"CA": {Language: "en", Currency: "CAD"},
	"US": {Language: "en", Currency: "USD"},
}

// LocalizationForCountry returns the country's default localization; ok is
// false for a country without one.
func LocalizationForCountry(country string) (CountryLocalization, bool) {
	l, ok := countryLocalizations[strings.ToUpper(strings.TrimSpace(country))]
	return l, ok
}

// CountryLocalizations returns every country's default localization, keyed by
// ISO 3166-1 alpha-2 code.
func CountryLocalizations() map[string]CountryLocalization {
	out := make(map[string]CountryLocalization, len(countryLocalizations))
	for k, v := range countryLocalizations {
		out[k] = v
	}
	return out
}
