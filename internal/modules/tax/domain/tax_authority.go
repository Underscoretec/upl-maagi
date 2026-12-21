package domain

import (
	"strings"
	"sync"
)

// tax_authority.go — the tax authority of a country is pack data (property tax redesign §3.2, part 3):
// its name, its short name (DGI for Côte d'Ivoire), the label of the taxpayer identifier (NCC) and the
// tax centres and accounting posts an agency picks from. Code and API never name a country's authority.

// TaxAuthorityOffice is a tax centre or an accounting post of the authority.
type TaxAuthorityOffice struct {
	Code string `json:"code"`
	Name string `json:"name"`
	// City is optional; it groups offices on screen.
	City string `json:"city,omitempty"`
}

// TaxAuthority is a country's tax authority (pack key tax.authority). Labels are per language.
type TaxAuthority struct {
	Name      map[string]string `json:"name"`
	ShortName map[string]string `json:"short_name"`
	// IdentifierLabel names the taxpayer identifier the authority gives (for Côte d'Ivoire the NCC).
	IdentifierLabel map[string]string `json:"identifier_label"`
	// IdentifierExample is an optional example of the identifier, for a form's placeholder.
	IdentifierExample string               `json:"identifier_example,omitempty"`
	TaxCentres        []TaxAuthorityOffice `json:"tax_centres"`
	AccountingPosts   []TaxAuthorityOffice `json:"accounting_posts"`
	Source            string               `json:"source,omitempty"`
}

// Validate checks an authority loaded from the pack: a name and a short name in English, and offices
// with unique codes and a name.
func (a TaxAuthority) Validate() error {
	if strings.TrimSpace(a.Name["en"]) == "" || strings.TrimSpace(a.ShortName["en"]) == "" {
		return NewFiscalError(ErrCodeInvalidAuthority, "the tax authority needs a name and a short name in English")
	}
	for _, list := range [][]TaxAuthorityOffice{a.TaxCentres, a.AccountingPosts} {
		seen := map[string]bool{}
		for _, o := range list {
			if !categoryCode.MatchString(o.Code) || seen[o.Code] || strings.TrimSpace(o.Name) == "" {
				return NewFiscalError(ErrCodeInvalidAuthority, "tax authority office "+o.Code+" is invalid or repeated")
			}
			seen[o.Code] = true
		}
	}
	return nil
}

// WithEmptyLists returns the authority with nil lists replaced by empty ones (they serialize as []).
func (a TaxAuthority) WithEmptyLists() TaxAuthority {
	if a.TaxCentres == nil {
		a.TaxCentres = []TaxAuthorityOffice{}
	}
	if a.AccountingPosts == nil {
		a.AccountingPosts = []TaxAuthorityOffice{}
	}
	if a.IdentifierLabel == nil {
		a.IdentifierLabel = map[string]string{}
	}
	return a
}

var (
	authoritiesMu      sync.RWMutex
	countryAuthorities = map[string]TaxAuthority{}
)

// SetCountryTaxAuthorities replaces the in-memory authorities (keyed by ISO country code). An empty map is
// ignored, so a failed or empty read never blanks what is loaded.
func SetCountryTaxAuthorities(m map[string]TaxAuthority) {
	if len(m) == 0 {
		return
	}
	cp := make(map[string]TaxAuthority, len(m))
	for code, a := range m {
		cp[strings.ToUpper(code)] = a
	}
	authoritiesMu.Lock()
	countryAuthorities = cp
	authoritiesMu.Unlock()
}

// GetCountryTaxAuthority returns a country's tax authority from its pack.
func GetCountryTaxAuthority(countryCode string) (TaxAuthority, bool) {
	authoritiesMu.RLock()
	defer authoritiesMu.RUnlock()
	a, ok := countryAuthorities[strings.ToUpper(countryCode)]
	return a, ok
}

// --- country currencies ----------------------------------------------------------------------------

var (
	currenciesMu      sync.RWMutex
	countryCurrencies = map[string]string{}
)

// SetCountryCurrencies replaces the in-memory currency of each country (config.country_profiles.currency,
// keyed by ISO country code). An empty map is ignored.
func SetCountryCurrencies(m map[string]string) {
	if len(m) == 0 {
		return
	}
	cp := make(map[string]string, len(m))
	for code, cur := range m {
		if c := strings.ToUpper(strings.TrimSpace(cur)); len(c) == 3 {
			cp[strings.ToUpper(code)] = c
		}
	}
	currenciesMu.Lock()
	countryCurrencies = cp
	currenciesMu.Unlock()
}

// CountryCurrency returns the currency of a country from its pack. Tax files, notices and imported tax
// records are in it; nothing falls back to another country's currency.
func CountryCurrency(countryCode string) (string, bool) {
	currenciesMu.RLock()
	defer currenciesMu.RUnlock()
	c, ok := countryCurrencies[strings.ToUpper(strings.TrimSpace(countryCode))]
	return c, ok
}
