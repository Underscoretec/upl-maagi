package domain

import (
	"encoding/json"
	"strconv"
	"strings"
)

// rent_withholding.go — renter withholding at source is pack data (property tax redesign §6.2). Some
// renters keep an instalment of the owner's tax on rental income out of the rent and pay it to the tax
// authority themselves. Which renters, the rate (it depends on the owner), the base, the label of the rent
// notice line and the proofs the renter gives all come from the catalog entry `withholding.rent_at_source`.
// A country without the entry offers no withholding.

// RuleKeyRentWithholding is the catalog rule key of renter withholding at source.
const RuleKeyRentWithholding = "withholding.rent_at_source"

// RentWithholdingBaseRent is the only base: the rent alone, never charges, fees or penalties.
const RentWithholdingBaseRent = "rent"

// Renter types (rental module values: the party categories, plus the old association and government codes
// that earlier catalog entries list) a pack entry may list.
var rentWithholdingRenterTypes = map[string]bool{
	"individual": true, "individual_enterprise": true, "company": true, "nonprofit": true, "public_body": true,
	"other_organization": true, "association": true, "government": true,
}

// Lease types (rental module values) a pack entry may list as a filter.
var rentWithholdingLeaseTypes = map[string]bool{"residential": true, "commercial": true, "short_term": true, "vacation": true}

// RentWithholdingProof is a document the renter gives as proof that the tax authority was paid.
type RentWithholdingProof struct {
	Code   string            `json:"code"`
	Labels map[string]string `json:"labels"`
}

// RentWithholdingRule is the resolved rule of a fiscal year.
type RentWithholdingRule struct {
	// RateBpsByRateCategory is the rate, in basis points, for each rate category of the owner (the
	// taxpayer categories say which rate category an owner pays). An owner whose rate category is missing
	// cannot be withheld on.
	RateBpsByRateCategory map[string]int `json:"rate_bps_by_rate_category"`
	// RateCategoryBySubcategory gives the rate category of an owner whose tax profile has one of these
	// taxpayer subcategories, ahead of the category's own (Côte d'Ivoire: an SCI letting its own property
	// pays the individual rate although it is a company).
	RateCategoryBySubcategory map[string]string `json:"rate_category_by_subcategory,omitempty"`
	Base                      string            `json:"base"`
	// RenterTypes lists the renter types that may withhold.
	RenterTypes []string `json:"renter_types"`
	// LeaseTypes optionally limits withholding to some lease types; empty means any.
	LeaseTypes []string `json:"lease_types,omitempty"`
	// RequiresRenterTaxNumber: a lease may withhold only when its renter's tax number is recorded (Côte
	// d'Ivoire: the NCC, carried by the tax authority receipt and certificate the renter gives).
	RequiresRenterTaxNumber bool `json:"requires_renter_tax_number,omitempty"`
	// Labels names the rent notice line per language; "{rate}" is replaced by the rate ("12 %").
	Labels map[string]string      `json:"labels"`
	Proofs []RentWithholdingProof `json:"proofs"`
	// DeclarationForm names the form the renter files with the authority (shown on the request letter).
	DeclarationForm string `json:"declaration_form,omitempty"`
	// CreditsComponents lists the tax components (notice lines) a verified withholding reduces.
	CreditsComponents []string `json:"credits_components"`
	Source            string   `json:"source,omitempty"`
	CatalogEntryID    string   `json:"catalog_entry_id,omitempty"`
	CatalogVersion    int      `json:"catalog_version,omitempty"`
}

// Validate checks a rule read from the pack.
func (r RentWithholdingRule) Validate() error {
	bad := func(msg string) error { return NewFiscalError(ErrCodeInvalidCatalog, "rent withholding: "+msg) }
	if len(r.RateBpsByRateCategory) == 0 {
		return bad("at least one rate is required")
	}
	for cat, bps := range r.RateBpsByRateCategory {
		if !componentCode.MatchString(cat) || bps <= 0 || bps > 10000 {
			return bad("rate for " + cat + " must be between 1 and 10000 basis points")
		}
	}
	for sub, rc := range r.RateCategoryBySubcategory {
		if _, ok := r.RateBpsByRateCategory[rc]; !categoryCode.MatchString(sub) || !ok {
			return bad("subcategory " + sub + " must map to a rate category with a rate")
		}
	}
	if r.Base != RentWithholdingBaseRent {
		return bad("base must be rent")
	}
	if len(r.RenterTypes) == 0 {
		return bad("renter_types is required")
	}
	for _, t := range r.RenterTypes {
		if !rentWithholdingRenterTypes[t] {
			return bad("unknown renter type " + t)
		}
	}
	for _, t := range r.LeaseTypes {
		if !rentWithholdingLeaseTypes[t] {
			return bad("unknown lease type " + t)
		}
	}
	if strings.TrimSpace(r.Labels["en"]) == "" {
		return bad("an English label is required")
	}
	seen := map[string]bool{}
	for _, p := range r.Proofs {
		if !componentCode.MatchString(p.Code) || seen[p.Code] || strings.TrimSpace(p.Labels["en"]) == "" {
			return bad("proof " + p.Code + " is invalid or repeated")
		}
		seen[p.Code] = true
	}
	for _, c := range r.CreditsComponents {
		if !componentCode.MatchString(c) {
			return bad("credits component " + c + " is invalid")
		}
	}
	return nil
}

// AllowsRenterType reports whether a renter of that type may withhold.
func (r *RentWithholdingRule) AllowsRenterType(renterType string) bool {
	return r != nil && containsString(r.RenterTypes, strings.ToLower(strings.TrimSpace(renterType)))
}

// AllowsLeaseType reports whether a lease of that type may carry withholding (any type when the rule sets
// no filter).
func (r *RentWithholdingRule) AllowsLeaseType(leaseType string) bool {
	if r == nil {
		return false
	}
	return len(r.LeaseTypes) == 0 || containsString(r.LeaseTypes, strings.ToLower(strings.TrimSpace(leaseType)))
}

// RateBpsFor returns the rate for an owner's rate category.
func (r *RentWithholdingRule) RateBpsFor(rateCategory string) (int, bool) {
	if r == nil {
		return 0, false
	}
	bps, ok := r.RateBpsByRateCategory[rateCategory]
	return bps, ok
}

// Label returns the rent notice line label in a language (else English), with the rate filled in.
func (r *RentWithholdingRule) Label(lang string, rateBps int) string {
	if r == nil {
		return ""
	}
	return strings.ReplaceAll(pickLabel(r.Labels, lang, ""), "{rate}", formatBpsPercent(rateBps, lang))
}

// formatBpsPercent writes a rate in basis points as a percentage ("12 %" in French, "12%" in English,
// with decimals only when needed).
func formatBpsPercent(bps int, lang string) string {
	whole, frac := bps/100, bps%100
	s := strconv.Itoa(whole)
	if frac != 0 {
		sep := "."
		if strings.HasPrefix(lang, "fr") {
			sep = ","
		}
		f := strconv.Itoa(frac)
		if frac < 10 {
			f = "0" + f
		}
		s += sep + strings.TrimRight(f, "0")
	}
	if strings.HasPrefix(lang, "fr") {
		return s + " %"
	}
	return s + "%"
}

func containsString(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func parseRentWithholding(raw json.RawMessage) (RentWithholdingRule, error) {
	var r RentWithholdingRule
	err := json.Unmarshal(raw, &r)
	return r, err
}

// ErrCodeRentWithholdingRateUnknown: the owner's rate category has no withholding rate in the pack.
const ErrCodeRentWithholdingRateUnknown = "tax.rent_withholding.rate_unknown"

// RentWithholdingRateBps returns the withholding rate for an owner: the rate category the rule gives the
// subcategory of the owner's tax profile, when it gives one; else the taxpayer category of the profile
// when it has one, else the category the pack gives the owner's legal identity, then the rate category of
// the category's default asset holding (an individual business without one is taken as holding the
// property as an enterprise asset). ok is false when the year has no withholding rule.
func (rs *RuleSet) RentWithholdingRateBps(taxpayerType TaxpayerType, subcategory, ownerType string) (rateBps int, ok bool, err error) {
	if rs == nil || rs.RentWithholding == nil {
		return 0, false, nil
	}
	if rc, mapped := rs.RentWithholding.RateCategoryBySubcategory[subcategory]; mapped && taxpayerType != TaxpayerTypeUnknown && subcategory != "" {
		bps, has := rs.RentWithholding.RateBpsFor(rc)
		if !has {
			return 0, true, NewFiscalError(ErrCodeRentWithholdingRateUnknown, "no withholding rate for the owner's rate category "+rc)
		}
		return bps, true, nil
	}
	cats := rs.TaxpayerCategories
	category := taxpayerType
	if category == TaxpayerTypeUnknown {
		category = cats.DefaultFor(ownerType)
	}
	c, found := cats.Find(category)
	if !found {
		return 0, true, NewFiscalError(ErrCodeTaxpayerTypeRequired, "the owner's taxpayer category is needed for the withholding rate")
	}
	holding := c.DefaultAssetHolding
	if holding == "" {
		holding = AssetHoldingEnterprise
		if _, has := c.RateCategories[holding]; !has {
			holding = AssetHoldingPersonal
		}
	}
	rateCategory, err := c.RateCategoryFor(holding)
	if err != nil {
		return 0, true, err
	}
	bps, has := rs.RentWithholding.RateBpsFor(rateCategory)
	if !has {
		return 0, true, NewFiscalError(ErrCodeRentWithholdingRateUnknown, "no withholding rate for the owner's rate category "+rateCategory)
	}
	return bps, true, nil
}
