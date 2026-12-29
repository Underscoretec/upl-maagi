package domain

import (
	"math"
	"math/big"
	"sort"
	"strings"
	"sync"
	"time"

	"maagi/internal/shared/domain"
)

// rule_set.go — versioned country tax rules (property tax redesign §3.1). A rule set is one fiscal
// year's rules for a country: tax categories, rates, the declaration calendar, the agency declaration
// fee scale and the supplementary declaration triggers. Rule sets live in the L1 country pack
// (config.country_profiles, `tax.rule_sets`) and carry a verification status: an unverified rule set can
// feed on-screen estimates labelled "Unverified rates" but can never drive automation (deductions
// computed from rates, fee invoicing, statutory withholding).

// VerificationStatus tells whether a tax specialist has confirmed a rule set.
type VerificationStatus string

const (
	VerificationUnverified VerificationStatus = "unverified"
	VerificationVerified   VerificationStatus = "verified"
)

// IsValid reports whether the status is a known value.
func (v VerificationStatus) IsValid() bool {
	return v == VerificationUnverified || v == VerificationVerified
}

// FeeMethod is how the declaration fee brackets combine.
type FeeMethod string

const (
	// FeeMethodPerSlice applies each bracket's rate only to the part of the value inside that bracket.
	FeeMethodPerSlice FeeMethod = "per_slice"
	// FeeMethodWholeBracket applies the rate of the bracket the value falls in to the whole value.
	FeeMethodWholeBracket FeeMethod = "whole_bracket"
)

// IsValid reports whether the method is a known value.
func (m FeeMethod) IsValid() bool { return m == FeeMethodPerSlice || m == FeeMethodWholeBracket }

// RuleCategory is a tax category of a rule set (IRF, IPF, TVHA, penalties).
type RuleCategory struct {
	Code string `json:"code"`
	// Label is the tax's short name (its code in capitals); Labels its full name per language, from the
	// pack's rules context.
	Label  string            `json:"label"`
	Labels map[string]string `json:"labels,omitempty"`
	Base   *string           `json:"base,omitempty"`
	Source *string           `json:"source,omitempty"`
}

// FeeBracket is one bracket of the declaration fee scale. UpTo is the inclusive upper bound of the
// annual rental value in minor units; nil marks the open-ended last bracket. Rate is a fraction
// (0.005 = 0.5%).
type FeeBracket struct {
	UpTo *domain.Money `json:"up_to"`
	Rate float64       `json:"rate"`
}

// FeeScale is the agency declaration fee scale of a rule set (decree 2024-1115 article 9 for Côte
// d'Ivoire).
type FeeScale struct {
	Method     FeeMethod    `json:"method"`
	VATApplies bool         `json:"vat_applies"`
	VATRate    float64      `json:"vat_rate,omitempty"`
	Brackets   []FeeBracket `json:"brackets"`
	Source     string       `json:"source,omitempty"`
	// AgencyPolicies lists the declaration fee policies an agency (or an owner override) may choose in
	// this country. The scale is a cap: every policy can only lower the fee. Empty means all of them.
	AgencyPolicies []FeePolicyKind `json:"agency_policies,omitempty"`
}

// SupplementaryTrigger is a change that requires a supplementary declaration (CGI article 177).
type SupplementaryTrigger struct {
	Code string `json:"code"`
	// Labels names the trigger per language. Label is the single label of entries recorded before
	// labels were per language; it is kept so those entries still read.
	Labels map[string]string `json:"labels,omitempty"`
	Label  string            `json:"label,omitempty"`
	Source string            `json:"source"`
}

// LegalReference is a source the rule set rests on.
type LegalReference struct {
	Ref      string `json:"ref"`
	Citation string `json:"citation"`
}

// OfficialExtension is an exceptional extension of a declaration campaign announced by the tax
// authority (empty until one is recorded).
type OfficialExtension struct {
	TaxpayerCategory string `json:"taxpayer_category"`
	NewEnd           string `json:"new_end"`
	Source           string `json:"source"`
}

// RuleSet is one fiscal year's tax rules for a country.
type RuleSet struct {
	ID                 string             `json:"id"`
	CountryCode        string             `json:"country_code,omitempty"`
	RuleVersion        int                `json:"rule_version,omitempty"`
	FiscalYear         int                `json:"fiscal_year"`
	EffectiveFrom      string             `json:"effective_from"`
	EffectiveTo        string             `json:"effective_to,omitempty"`
	Source             string             `json:"source"`
	VerificationStatus VerificationStatus `json:"verification_status"`
	VerifiedBy         *string            `json:"verified_by,omitempty"`
	VerifiedAt         *time.Time         `json:"verified_at,omitempty"`
	Categories         []RuleCategory     `json:"categories"`
	Rates              []RuleRate         `json:"rates"`
	// Calendar is the statutory calendar; InternalCalendar the agency's working targets (never a legal
	// deadline).
	Calendar         RuleCalendar     `json:"calendar"`
	InternalCalendar InternalCalendar `json:"internal_calendar"`
	LegalReferences  []LegalReference `json:"legal_references"`
	// OfficialExtensions lists exceptional campaign extensions announced by the tax authority.
	OfficialExtensions []OfficialExtension `json:"official_extensions"`
	// Basis lists the catalog entries this rule set was resolved from (id and version).
	Basis                 []CatalogRef           `json:"basis"`
	FeeScale              *FeeScale              `json:"fee_scale,omitempty"`
	SupplementaryTriggers []SupplementaryTrigger `json:"supplementary_triggers"`
	// TaxpayerCategories are the country's taxpayer categories that year (catalog entry taxpayer.categories).
	TaxpayerCategories TaxpayerCategories `json:"taxpayer_categories,omitempty"`
	// RentWithholding is renter withholding at source that year (catalog entry withholding.rent_at_source);
	// nil when the country has none.
	RentWithholding *RentWithholdingRule `json:"rent_withholding,omitempty"`
	// NatureCodes are the authority's notice line nature codes that year and the component each maps to
	// (catalog entry notice.dgi_codes); empty when the country has none.
	NatureCodes NatureCodes `json:"dgi_codes,omitempty"`
}

// CanDriveAutomation is the activation guard: only a verified rule set, with who verified it and when,
// may drive automatic deductions computed from rates, fee invoicing or statutory withholding. An
// unverified rule set can only produce labelled estimates.
func (rs *RuleSet) CanDriveAutomation() bool {
	if rs == nil || rs.VerificationStatus != VerificationVerified {
		return false
	}
	return rs.VerifiedBy != nil && strings.TrimSpace(*rs.VerifiedBy) != "" && rs.VerifiedAt != nil
}

// ShowsUnverifiedLabel reports whether amounts computed from this rule set must be labelled
// "Unverified rates" on screen.
func (rs *RuleSet) ShowsUnverifiedLabel() bool {
	return rs == nil || rs.VerificationStatus != VerificationVerified
}

// AppliesOn reports whether the rule set is in force on the date (from and to inclusive; an empty end
// means open-ended). A rule set with unreadable dates never applies.
func (rs *RuleSet) AppliesOn(d time.Time) bool {
	from, err := time.Parse("2006-01-02", rs.EffectiveFrom)
	if err != nil {
		return false
	}
	day := dateOnly(d)
	if day.Before(from) {
		return false
	}
	if rs.EffectiveTo == "" {
		return true
	}
	to, err := time.Parse("2006-01-02", rs.EffectiveTo)
	if err != nil {
		return false
	}
	return !day.After(to)
}

// Validate checks that a rule set loaded from the country pack is well formed.
func (rs *RuleSet) Validate() error {
	if strings.TrimSpace(rs.ID) == "" {
		return NewFiscalError(ErrCodeRuleSetNotFound, "rule set id is required")
	}
	if rs.FiscalYear <= 0 {
		return NewFiscalError(ErrCodeRuleSetNotFound, "rule set fiscal_year is required")
	}
	if _, err := time.Parse("2006-01-02", rs.EffectiveFrom); err != nil {
		return NewFiscalError(ErrCodeRuleSetNotFound, "rule set effective_from must be YYYY-MM-DD")
	}
	if rs.EffectiveTo != "" {
		if _, err := time.Parse("2006-01-02", rs.EffectiveTo); err != nil {
			return NewFiscalError(ErrCodeRuleSetNotFound, "rule set effective_to must be YYYY-MM-DD")
		}
	}
	if !rs.VerificationStatus.IsValid() {
		return NewFiscalError(ErrCodeRuleSetNotFound, "rule set verification_status must be unverified or verified")
	}
	if rs.FeeScale != nil {
		if err := rs.FeeScale.Validate(); err != nil {
			return err
		}
	}
	for _, r := range rs.Rates {
		if err := r.Validate(); err != nil {
			return err
		}
	}
	if rs.RentWithholding != nil {
		if err := rs.RentWithholding.Validate(); err != nil {
			return err
		}
		if len(rs.TaxpayerCategories) > 0 {
			known := map[string]bool{}
			for _, c := range rs.TaxpayerCategories {
				for _, rc := range c.RateCategories {
					known[rc] = true
				}
			}
			for rc := range rs.RentWithholding.RateBpsByRateCategory {
				if !known[rc] {
					return NewFiscalError(ErrCodeInvalidCatalog, "rent withholding rate for "+rc+" is not a rate category of the taxpayer categories")
				}
			}
			for sub := range rs.RentWithholding.RateCategoryBySubcategory {
				found := false
				for _, c := range rs.TaxpayerCategories {
					if _, ok := c.Subcategory(sub); ok {
						found = true
					}
				}
				if !found {
					return NewFiscalError(ErrCodeInvalidCatalog, "rent withholding subcategory "+sub+" is not a subcategory of the taxpayer categories")
				}
			}
		}
	}
	if len(rs.NatureCodes) > 0 {
		if err := rs.NatureCodes.validate(); err != nil {
			return err
		}
		known := map[string]bool{}
		for _, c := range NoticeComponents(rs) {
			known[c] = true
		}
		for _, c := range rs.NatureCodes {
			if c.Component != "" && !known[c.Component] {
				return NewFiscalError(ErrCodeInvalidCatalog, "nature code "+c.Code+" maps to "+c.Component+", which is not a component of the year")
			}
		}
	}
	if err := rs.InternalCalendar.Validate(); err != nil {
		return err
	}
	if err := rs.Calendar.Validate(); err != nil {
		return err
	}
	return rs.validateCategoryReferences()
}

// Validate checks the fee scale: a known method, brackets in increasing order in one currency, only the
// last bracket open-ended, and rates between 0 and 1.
func (fs *FeeScale) Validate() error {
	if !fs.Method.IsValid() {
		return NewFiscalError(ErrCodeInvalidFeeScale, "fee scale method must be per_slice or whole_bracket")
	}
	if len(fs.Brackets) == 0 {
		return NewFiscalError(ErrCodeInvalidFeeScale, "fee scale needs at least one bracket")
	}
	if fs.VATRate < 0 || fs.VATRate > 1 {
		return NewFiscalError(ErrCodeInvalidFeeScale, "vat_rate must be between 0 and 1")
	}
	for _, k := range fs.AgencyPolicies {
		if !k.IsValid() {
			return NewFiscalError(ErrCodeInvalidFeeScale, "agency_policies holds an unknown policy")
		}
	}
	var prev int64
	currency := ""
	for i, b := range fs.Brackets {
		if b.Rate < 0 || b.Rate > 1 {
			return NewFiscalError(ErrCodeInvalidFeeScale, "bracket rate must be between 0 and 1")
		}
		last := i == len(fs.Brackets)-1
		if b.UpTo == nil {
			if !last {
				return NewFiscalError(ErrCodeInvalidFeeScale, "only the last bracket can be open-ended")
			}
			continue
		}
		if last {
			return NewFiscalError(ErrCodeInvalidFeeScale, "the last bracket must be open-ended")
		}
		if b.UpTo.Amount <= prev {
			return NewFiscalError(ErrCodeInvalidFeeScale, "brackets must be in increasing order")
		}
		if currency == "" {
			currency = b.UpTo.Currency
		} else if b.UpTo.Currency != currency {
			return NewFiscalError(ErrCodeInvalidFeeScale, "brackets must share one currency")
		}
		prev = b.UpTo.Amount
	}
	return nil
}

// currency returns the currency of the bracket bounds ("" when no bracket has a bound).
func (fs *FeeScale) currency() string {
	for _, b := range fs.Brackets {
		if b.UpTo != nil {
			return b.UpTo.Currency
		}
	}
	return ""
}

// FeeSlice is the part of the annual rental value charged at one bracket's rate.
type FeeSlice struct {
	From   domain.Money  `json:"from"`
	UpTo   *domain.Money `json:"up_to,omitempty"`
	Base   domain.Money  `json:"base"`
	Rate   float64       `json:"rate"`
	Amount domain.Money  `json:"amount"`
}

// DeclarationFee is the agency's declaration fee on an annual rental value. It is a projection: what the
// agency may charge the owner under the scale, separate from the tax itself.
type DeclarationFee struct {
	Method     FeeMethod    `json:"method"`
	ExclVAT    domain.Money `json:"fee_excl_vat"`
	VATApplies bool         `json:"vat_applies"`
	VATRate    float64      `json:"vat_rate,omitempty"`
	VAT        domain.Money `json:"vat"`
	InclVAT    domain.Money `json:"fee_incl_vat"`
	Slices     []FeeSlice   `json:"slices"`
}

const ratePPM = 1_000_000

// ratioPPM converts a fractional rate (0.005) to parts per million (5000) so the fee is computed in
// integers.
func ratioPPM(rate float64) int64 { return int64(math.Round(rate * ratePPM)) }

// mulPPMRound returns round-half-up(amount * ppm / 1e6) using big integers (no overflow).
func mulPPMRound(amount, ppm int64) int64 {
	n := new(big.Int).Mul(big.NewInt(amount), big.NewInt(ppm))
	n.Add(n, big.NewInt(ratePPM/2))
	n.Quo(n, big.NewInt(ratePPM))
	return n.Int64()
}

// CalculateDeclarationFee computes the declaration fee on an annual rental value (minor units) with the
// scale's method. The value's currency must match the scale's.
func (fs *FeeScale) CalculateDeclarationFee(annualRentalValue domain.Money) (*DeclarationFee, error) {
	if err := fs.Validate(); err != nil {
		return nil, err
	}
	if annualRentalValue.Amount < 0 {
		return nil, NewFiscalError(ErrCodeInvalidAnnualRentalValue, "annual rental value cannot be negative")
	}
	cur := fs.currency()
	if cur == "" {
		cur = annualRentalValue.Currency
	}
	if annualRentalValue.Currency != cur {
		return nil, NewFiscalError(ErrCodeFeeCurrencyMismatch, "annual rental value currency does not match the fee scale")
	}

	value := annualRentalValue.Amount
	result := &DeclarationFee{Method: fs.Method, VATApplies: fs.VATApplies, Slices: []FeeSlice{}}
	money := func(a int64) domain.Money { return domain.Money{Amount: a, Currency: cur} }

	switch fs.Method {
	case FeeMethodPerSlice:
		// Sum the unrounded slice fees (amount x ppm) and round once, so the total does not depend on
		// how many brackets the value crosses.
		total := new(big.Int)
		var lower int64
		for _, b := range fs.Brackets {
			upper := int64(math.MaxInt64)
			var upTo *domain.Money
			if b.UpTo != nil {
				upper = b.UpTo.Amount
				m := money(upper)
				upTo = &m
			}
			top := value
			if upper < top {
				top = upper
			}
			slice := top - lower
			if slice > 0 {
				ppm := ratioPPM(b.Rate)
				total.Add(total, new(big.Int).Mul(big.NewInt(slice), big.NewInt(ppm)))
				result.Slices = append(result.Slices, FeeSlice{
					From: money(lower), UpTo: upTo, Base: money(slice), Rate: b.Rate,
					Amount: money(mulPPMRound(slice, ppm)),
				})
			}
			if value <= upper {
				break
			}
			lower = upper
		}
		total.Add(total, big.NewInt(ratePPM/2))
		total.Quo(total, big.NewInt(ratePPM))
		result.ExclVAT = money(total.Int64())
	case FeeMethodWholeBracket:
		var lower int64
		for _, b := range fs.Brackets {
			if b.UpTo == nil || value <= b.UpTo.Amount {
				var upTo *domain.Money
				if b.UpTo != nil {
					m := money(b.UpTo.Amount)
					upTo = &m
				}
				fee := mulPPMRound(value, ratioPPM(b.Rate))
				result.ExclVAT = money(fee)
				result.Slices = append(result.Slices, FeeSlice{
					From: money(lower), UpTo: upTo, Base: money(value), Rate: b.Rate, Amount: money(fee),
				})
				break
			}
			lower = b.UpTo.Amount
		}
	}

	if fs.VATApplies {
		result.VATRate = fs.VATRate
		result.VAT = money(mulPPMRound(result.ExclVAT.Amount, ratioPPM(fs.VATRate)))
	} else {
		result.VAT = money(0)
	}
	result.InclVAT = money(result.ExclVAT.Amount + result.VAT.Amount)
	return result, nil
}

// CalculateDeclarationFee computes the declaration fee with this rule set's fee scale.
func (rs *RuleSet) CalculateDeclarationFee(annualRentalValue domain.Money) (*DeclarationFee, error) {
	if rs == nil || rs.FeeScale == nil {
		return nil, NewFiscalError(ErrCodeNoFeeScale, "the rule set has no fee scale")
	}
	return rs.FeeScale.CalculateDeclarationFee(annualRentalValue)
}

// --- country rule set registry ---------------------------------------------------------------------

var (
	ruleSetsMu      sync.RWMutex
	countryRuleSets = map[string][]RuleSet{}
)

// SetCountryRuleSets replaces the in-memory rule sets (keyed by ISO country code) with the ones loaded
// from L1 (config.country_profiles). An empty map is ignored, so a failed or empty read never blanks
// what is loaded.
func SetCountryRuleSets(m map[string][]RuleSet) {
	if len(m) == 0 {
		return
	}
	cp := make(map[string][]RuleSet, len(m))
	for code, sets := range m {
		list := append([]RuleSet(nil), sets...)
		sort.SliceStable(list, func(i, j int) bool { return list[i].FiscalYear > list[j].FiscalYear })
		cp[strings.ToUpper(code)] = list
	}
	ruleSetsMu.Lock()
	countryRuleSets = cp
	ruleSetsMu.Unlock()
}

// GetCountryRuleSets returns the country's rule sets, newest fiscal year first.
func GetCountryRuleSets(countryCode string) []RuleSet {
	ruleSetsMu.RLock()
	defer ruleSetsMu.RUnlock()
	return append([]RuleSet(nil), countryRuleSets[strings.ToUpper(countryCode)]...)
}

// GetCountryRuleSet returns one of the country's rule sets by id.
func GetCountryRuleSet(countryCode, id string) (*RuleSet, bool) {
	for _, rs := range GetCountryRuleSets(countryCode) {
		if rs.ID == id {
			rs := rs
			return &rs, true
		}
	}
	return nil, false
}
