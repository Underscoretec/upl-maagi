package domain

import (
	"math/big"

	"maagi/internal/shared/domain"
)

// tax_estimate.go — tax rates of a rule set and the projection computed from them. Rates are stored as
// basis points (1 bp = 0.01%), so no estimate uses floating point.

// Taxable base kinds a rate applies to.
const (
	BaseAnnualRentalValue = "annual_rental_value"
	BaseMarketValue       = "market_value"
)

// AppliesWhenWhereApplicable marks a rate that is not added to every estimate: the caller says whether
// it applies to the property.
const AppliesWhenWhereApplicable = "where_applicable"

// RuleRate is the rate of one tax category for one taxpayer type.
type RuleRate struct {
	Category     string `json:"category"`
	TaxpayerType string `json:"taxpayer_type"`
	// RateBps is the rate in basis points (300 = 3%).
	RateBps int `json:"rate_bps"`
	// Base is the taxable base: annual_rental_value or market_value.
	Base string `json:"base"`
	// AppliesWhen is empty for a rate that applies to every estimate, or where_applicable.
	AppliesWhen string `json:"applies_when,omitempty"`
	// Condition records the circumstance the rate assumes (for example income-producing property under
	// the ordinary regime).
	Condition string `json:"condition,omitempty"`
	Source    string `json:"source,omitempty"`
	// CatalogEntryID and CatalogVersion name the catalog entry the rate was resolved from.
	CatalogEntryID string `json:"catalog_entry_id,omitempty"`
	CatalogVersion int    `json:"catalog_version,omitempty"`
}

// Validate checks a rate loaded from the country pack.
func (r RuleRate) Validate() error {
	if r.Category == "" || r.TaxpayerType == "" {
		return NewFiscalError(ErrCodeInvalidRate, "rate needs a category and a taxpayer type")
	}
	if r.RateBps < 0 || r.RateBps > 10000 {
		return NewFiscalError(ErrCodeInvalidRate, "rate_bps must be between 0 and 10000")
	}
	if r.Base != BaseAnnualRentalValue && r.Base != BaseMarketValue {
		return NewFiscalError(ErrCodeInvalidRate, "base must be annual_rental_value or market_value")
	}
	return nil
}

// RateFor returns the rate of a tax category for a rate category (the taxpayer categories of the pack say
// which rate category each taxpayer pays).
func (rs *RuleSet) RateFor(category, rateCategory string) (RuleRate, bool) {
	if rs == nil {
		return RuleRate{}, false
	}
	for _, r := range rs.Rates {
		if r.Category == category && r.TaxpayerType == rateCategory {
			return r, true
		}
	}
	return RuleRate{}, false
}

// CombinedRentalValueBps adds the rates on the annual rental value that apply to every estimate (derived,
// never stored): the rate on the annual rental value of an income-producing property.
func (rs *RuleSet) CombinedRentalValueBps(rateCategory string) (int, bool) {
	if rs == nil {
		return 0, false
	}
	total, found := 0, false
	for _, c := range rs.Categories {
		r, ok := rs.RateFor(c.Code, rateCategory)
		if !ok || r.Base != BaseAnnualRentalValue || r.AppliesWhen == AppliesWhenWhereApplicable {
			continue
		}
		total += r.RateBps
		found = true
	}
	return total, found
}

// mulBpsRound returns round-half-up(amount * bps / 10000).
func mulBpsRound(amount int64, bps int) int64 {
	n := new(big.Int).Mul(big.NewInt(amount), big.NewInt(int64(bps)))
	n.Add(n, big.NewInt(5000))
	n.Quo(n, big.NewInt(10000))
	return n.Int64()
}

// TaxEstimateLine is the projected tax of one category.
type TaxEstimateLine struct {
	Category       string       `json:"category"`
	Base           string       `json:"base"`
	BaseAmount     domain.Money `json:"base_amount"`
	RateBps        int          `json:"rate_bps"`
	Amount         domain.Money `json:"amount"`
	AppliesWhen    string       `json:"applies_when,omitempty"`
	Condition      string       `json:"condition,omitempty"`
	CatalogEntryID string       `json:"catalog_entry_id,omitempty"`
	CatalogVersion int          `json:"catalog_version,omitempty"`
}

// TaxEstimate is a projection of the property taxes of one property. The tax authority's notice is the
// final amount; an estimate from an unverified rule set must be shown as "Unverified rates".
type TaxEstimate struct {
	RuleSetID    string       `json:"rule_set_id"`
	FiscalYear   int          `json:"fiscal_year"`
	TaxpayerType TaxpayerType `json:"taxpayer_type"`
	// AssetHolding is the property's fiscal classification used (empty for a company).
	AssetHolding AssetHolding `json:"asset_holding,omitempty"`
	// RateCategory is the rate category the pair (classification, holding) resolved to.
	RateCategory string `json:"rate_category"`
	Projection   bool         `json:"projection"`
	// UnverifiedRates is true while the rule set is unverified.
	UnverifiedRates bool              `json:"unverified_rates"`
	Lines           []TaxEstimateLine `json:"lines"`
	Total           domain.Money      `json:"total"`
	// Basis lists the catalog entries the estimate rests on. Note is a code saying the DGI assessment is
	// the authoritative amount; an estimate is never one.
	Basis []CatalogRef `json:"basis"`
	Note  string       `json:"note"`
}

// EstimateInput is what a tax estimate needs. The rate is NOT derived from the owner's legal identity:
// Classification (the taxpayer classification of the fiscal profile) and AssetHolding (the property's
// fiscal classification) resolve it.
type EstimateInput struct {
	RuleSet              *RuleSet
	Classification       TaxpayerType
	AssetHolding         AssetHolding
	AnnualRentalValue    domain.Money
	// MarketValue is read only by a tax on the market value.
	MarketValue *domain.Money
	// IncludeWhereApplicable adds the taxes the pack marks "where applicable": the caller opts in when they
	// apply to the property.
	IncludeWhereApplicable bool
}

// EstimateTax projects the property taxes of the rule set's tax categories: every category that applies to
// every estimate, and those marked "where applicable" when IncludeWhereApplicable is set. Each is computed
// on the base its rate names. Amounts are in minor units of the annual rental value's currency. A missing
// classification or a missing holding where one is required is an error, never a silent default.
func EstimateTax(in EstimateInput) (*TaxEstimate, error) {
	rs := in.RuleSet
	if rs == nil {
		return nil, NewFiscalError(ErrCodeRuleSetNotFound, "rule set is required")
	}
	category, err := rs.TaxpayerCategories.ResolveRateCategory(in.Classification, in.AssetHolding)
	if err != nil {
		return nil, err
	}
	if in.AnnualRentalValue.Amount < 0 {
		return nil, NewFiscalError(ErrCodeInvalidAnnualRentalValue, "annual rental value cannot be negative")
	}
	cur := in.AnnualRentalValue.Currency
	est := &TaxEstimate{
		RuleSetID: rs.ID, FiscalYear: rs.FiscalYear, TaxpayerType: in.Classification,
		AssetHolding: in.AssetHolding, RateCategory: category,
		Projection: true, UnverifiedRates: rs.ShowsUnverifiedLabel(),
		Lines:                     []TaxEstimateLine{},
		Basis:                     []CatalogRef{},
		Note:                      EstimateNoteAuthorityFinal,
	}
	var total int64
	seenEntry := map[string]bool{}
	// add computes one category on the base its rule specifies (rental value or market value). A rule
	// that needs the market value and has none is an error, never a zero.
	add := func(code string) error {
		rate, ok := rs.RateFor(code, category)
		if !ok {
			return NewFiscalError(ErrCodeRateNotFound, "no rate for "+code)
		}
		base := in.AnnualRentalValue
		if rate.Base == BaseMarketValue {
			mv := in.MarketValue
			if mv == nil {
				return NewFiscalError(ErrCodeMarketValueRequired, "market value is required for "+code)
			}
			if mv.Currency != cur {
				return NewFiscalError(ErrCodeFeeCurrencyMismatch, "market value currency does not match")
			}
			if mv.Amount < 0 {
				return NewFiscalError(ErrCodeInvalidAnnualRentalValue, "market value cannot be negative")
			}
			base = *mv
		}
		amt := mulBpsRound(base.Amount, rate.RateBps)
		total += amt
		est.Lines = append(est.Lines, TaxEstimateLine{
			Category: code, Base: rate.Base, BaseAmount: base, RateBps: rate.RateBps,
			Amount:      domain.Money{Amount: amt, Currency: cur},
			AppliesWhen: rate.AppliesWhen, Condition: rate.Condition,
			CatalogEntryID: rate.CatalogEntryID, CatalogVersion: rate.CatalogVersion,
		})
		if rate.CatalogEntryID != "" && !seenEntry[rate.CatalogEntryID] {
			seenEntry[rate.CatalogEntryID] = true
			est.Basis = append(est.Basis, CatalogRef{RuleKey: ruleKeyRatePrefix + code, EntryID: rate.CatalogEntryID, Version: rate.CatalogVersion, TaxpayerTypes: []string{category}})
		}
		return nil
	}
	for _, c := range rs.Categories {
		if r, ok := rs.RateFor(c.Code, category); ok && r.AppliesWhen == AppliesWhenWhereApplicable && !in.IncludeWhereApplicable {
			continue
		}
		if err := add(c.Code); err != nil {
			return nil, err
		}
	}
	est.Total = domain.Money{Amount: total, Currency: cur}
	return est, nil
}
