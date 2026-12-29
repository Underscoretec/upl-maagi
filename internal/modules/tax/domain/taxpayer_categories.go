package domain

import (
	"encoding/json"
	"strings"
	"time"

	"maagi/internal/shared/customizations"

	sharedDomain "maagi/internal/shared/domain"
)

// taxpayer_categories.go — the taxpayer categories of a country are pack data (property tax redesign §3.2,
// part 2). The catalog entry `taxpayer.categories` lists each category with the declaration window, the
// instalment split and the rates it follows, which owners may have it and how a property's asset holding
// changes its rates. The code only reads these fields; it never names a category.

// RuleKeyTaxpayerCategories is the catalog rule key of the taxpayer categories.
const RuleKeyTaxpayerCategories = "taxpayer.categories"

// Legal identities of an owner. They come from the owner model (the owner type), not from a country.
const (
	LegalIdentityNaturalPerson = "natural_person"
	LegalIdentityLegalEntity   = "legal_entity"
)

// LegalIdentityOfOwnerType returns the legal identity of an owner type (its party category): an
// individual or a sole proprietor is a natural person; every organisation category, joint tenancy included
// (indivision, which has a company name and a required representative), is a legal entity. Any other value
// is unknown ("").
//
// A succession (estate) is taxed as a natural person unless its tax profile says otherwise (onboarding
// redesign D5).
func LegalIdentityOfOwnerType(ownerType string) string {
	category := strings.ToLower(strings.TrimSpace(ownerType))
	switch {
	case sharedDomain.IsNaturalPersonCategory(category), category == sharedDomain.PartyCategorySuccession:
		return LegalIdentityNaturalPerson
	case sharedDomain.IsOrganizationCategory(category):
		return LegalIdentityLegalEntity
	}
	return ""
}

// TaxpayerSubcategory refines a category (for Côte d'Ivoire, the sector of a large or medium enterprise)
// and may move it to another declaration window.
type TaxpayerSubcategory struct {
	Code                string            `json:"code"`
	Labels              map[string]string `json:"labels"`
	DeclarationCategory string            `json:"declaration_category"`
	// LegalForms, when not empty, limits the subcategory to owners of these legal forms (Côte d'Ivoire: the
	// SCI kinds need the legal form sci).
	LegalForms []string `json:"legal_forms,omitempty"`
	// Descriptions is a short explanation per language, shown under the label when choosing (an SCI
	// kind: "Rents out properties").
	Descriptions map[string]string `json:"descriptions,omitempty"`
}

// AllowsLegalForm reports whether an owner of that legal form may have the subcategory.
func (s TaxpayerSubcategory) AllowsLegalForm(legalForm string) bool {
	return len(s.LegalForms) == 0 || containsString(s.LegalForms, legalForm)
}

// TaxpayerCategory is one taxpayer category of a country.
type TaxpayerCategory struct {
	Code   string            `json:"code"`
	Labels map[string]string `json:"labels"`
	// LegalIdentities lists the legal identities that may have the category; empty means any.
	LegalIdentities []string `json:"legal_identities,omitempty"`
	// DefaultFor is the legal identity whose new profiles get this category ("" for none).
	DefaultFor string `json:"default_for,omitempty"`
	// DefaultForPartyCategories lists the owner categories (shared domain PartyCategory*) whose new profiles
	// get this category ahead of the legal identity's default (Côte d'Ivoire: a sole proprietor gets
	// Entreprise individuelle, not Particulier).
	DefaultForPartyCategories []string `json:"default_for_party_categories,omitempty"`
	// Subcategories are optional: without one the category's own declaration window applies.
	Subcategories       []TaxpayerSubcategory `json:"subcategories,omitempty"`
	DeclarationCategory string                `json:"declaration_category"`
	InstalmentCategory  string                `json:"instalment_category"`
	// RateCategories maps an asset holding (personal, enterprise) to the rate category it pays. A holding
	// missing from the map cannot be used with this category.
	RateCategories map[AssetHolding]string `json:"rate_categories"`
	// DefaultAssetHolding is the holding a new property fiscal profile gets ("" when it must be chosen).
	DefaultAssetHolding AssetHolding `json:"default_asset_holding,omitempty"`
}

// Label returns the category's label in a language, else English, else its code.
func (c TaxpayerCategory) Label(lang string) string { return pickLabel(c.Labels, lang, c.Code) }

// Subcategory returns one of the category's subcategories.
func (c TaxpayerCategory) Subcategory(code string) (TaxpayerSubcategory, bool) {
	for _, s := range c.Subcategories {
		if s.Code == code {
			return s, true
		}
	}
	return TaxpayerSubcategory{}, false
}

// AllowsLegalIdentity reports whether an owner of that legal identity may have the category. An unknown
// identity never blocks.
func (c TaxpayerCategory) AllowsLegalIdentity(identity string) bool {
	if identity == "" || len(c.LegalIdentities) == 0 {
		return true
	}
	for _, x := range c.LegalIdentities {
		if x == identity {
			return true
		}
	}
	return false
}

// DeclarationCategoryFor returns the declaration window category: the subcategory's when one is set and
// known, else the category's own (a missing subcategory never blocks anything).
func (c TaxpayerCategory) DeclarationCategoryFor(subcategory string) string {
	if s, ok := c.Subcategory(subcategory); ok && s.DeclarationCategory != "" {
		return s.DeclarationCategory
	}
	return c.DeclarationCategory
}

// RateCategoryFor resolves the rate category for a property's asset holding. An empty holding uses the
// category's default; a holding the category does not allow, or none where one must be chosen, is an
// error.
func (c TaxpayerCategory) RateCategoryFor(h AssetHolding) (string, error) {
	if h != "" && !h.IsValid() {
		return "", NewFiscalError(ErrCodeInvalidAssetHolding, "asset holding must be personal or enterprise")
	}
	if h == "" {
		h = c.DefaultAssetHolding
	}
	if h == "" {
		return "", NewFiscalError(ErrCodeAssetHoldingRequired, "the property must say whether it is a personal or an enterprise asset")
	}
	rate, ok := c.RateCategories[h]
	if !ok || rate == "" {
		if h == AssetHoldingEnterprise {
			return "", NewFiscalError(ErrCodeEnterpriseAssetNeedsEnterprise, "an enterprise asset needs an enterprise taxpayer classification")
		}
		return "", NewFiscalError(ErrCodePersonalAssetCompanyTaxpayer, "this taxpayer classification cannot hold personal assets")
	}
	return rate, nil
}

// TaxpayerCategories is the resolved list of a country's taxpayer categories for a fiscal year.
type TaxpayerCategories []TaxpayerCategory

// Find returns a category by code.
func (cs TaxpayerCategories) Find(code TaxpayerType) (TaxpayerCategory, bool) {
	for _, c := range cs {
		if c.Code == string(code) {
			return c, true
		}
	}
	return TaxpayerCategory{}, false
}

// SubcategoryCode returns the code of the subcategory a text names: its code, the end of its code after
// the category prefix ("location" for sci_location) or a label in any language (case, accents and
// punctuation ignored: "SCI de location immobilière" is sci_location); "" when none or several match.
func (cs TaxpayerCategories) SubcategoryCode(raw string) string {
	want := customizations.FoldLabel(raw)
	if want == "" {
		return ""
	}
	suffix := ""
	matches := 0
	for _, c := range cs {
		for _, s := range c.Subcategories {
			code := customizations.FoldLabel(s.Code)
			if code == want {
				return s.Code
			}
			for _, l := range s.Labels {
				if customizations.FoldLabel(l) == want {
					return s.Code
				}
			}
			if strings.HasSuffix(code, " "+want) && suffix != s.Code {
				suffix = s.Code
				matches++
			}
		}
	}
	if matches == 1 {
		return suffix
	}
	return ""
}

// DefaultFor returns the category new profiles of an owner type get (unknown when none applies). It only
// pre-fills: the agency can change it.
func (cs TaxpayerCategories) DefaultFor(ownerType string) TaxpayerType {
	category := strings.ToLower(strings.TrimSpace(ownerType))
	for _, c := range cs {
		if containsString(c.DefaultForPartyCategories, category) {
			return TaxpayerType(c.Code)
		}
	}
	identity := LegalIdentityOfOwnerType(ownerType)
	if identity == "" {
		return TaxpayerTypeUnknown
	}
	for _, c := range cs {
		if c.DefaultFor == identity {
			return TaxpayerType(c.Code)
		}
	}
	return TaxpayerTypeUnknown
}

// DefaultAssetHolding returns the default holding of a category (empty for an unknown category or one
// without a default).
func (cs TaxpayerCategories) DefaultAssetHolding(code TaxpayerType) AssetHolding {
	if c, ok := cs.Find(code); ok {
		return c.DefaultAssetHolding
	}
	return ""
}

// InstalmentCategoryFor returns the instalment split category of a taxpayer category.
func (cs TaxpayerCategories) InstalmentCategoryFor(code TaxpayerType) (string, bool) {
	c, ok := cs.Find(code)
	if !ok || c.InstalmentCategory == "" {
		return "", false
	}
	return c.InstalmentCategory, true
}

// DeclarationCategoryFor returns the declaration window category of a taxpayer category and subcategory.
func (cs TaxpayerCategories) DeclarationCategoryFor(code TaxpayerType, subcategory string) (string, bool) {
	c, ok := cs.Find(code)
	if !ok {
		return "", false
	}
	return c.DeclarationCategoryFor(subcategory), true
}

// ResolveRateCategory maps (taxpayer classification, asset holding) to the rate category of the rule set.
// The owner's legal identity plays no part: the classification is the authority.
func (cs TaxpayerCategories) ResolveRateCategory(code TaxpayerType, h AssetHolding) (string, error) {
	if code == TaxpayerTypeUnknown {
		return "", NewFiscalError(ErrCodeTaxpayerTypeRequired, "a taxpayer classification is required to estimate tax")
	}
	c, ok := cs.Find(code)
	if !ok {
		return "", NewFiscalError(ErrCodeInvalidTaxpayerType, "the taxpayer classification is not one of the country's")
	}
	return c.RateCategoryFor(h)
}

// ValidateProfile checks a taxpayer classification and subcategory against the country's categories and
// the owner's type: the category must exist and allow the owner's legal identity, and a subcategory must
// be one of the category's. An unknown classification ("") is always accepted.
func (cs TaxpayerCategories) ValidateProfile(code TaxpayerType, subcategory, ownerType string) error {
	if code == TaxpayerTypeUnknown {
		if subcategory != "" {
			return NewFiscalError(ErrCodeInvalidTaxpayerSubcategory, "a subcategory needs a taxpayer classification")
		}
		return nil
	}
	c, ok := cs.Find(code)
	if !ok {
		return NewFiscalError(ErrCodeInvalidTaxpayerType, "the taxpayer classification is not one of the country's")
	}
	if !c.AllowsLegalIdentity(LegalIdentityOfOwnerType(ownerType)) {
		return NewFiscalError(ErrCodeClassificationLegalIdentity, "the owner's legal identity cannot have this taxpayer classification")
	}
	if subcategory != "" {
		if _, ok := c.Subcategory(subcategory); !ok {
			return NewFiscalError(ErrCodeInvalidTaxpayerSubcategory, "the subcategory is not one of the classification's")
		}
	}
	return nil
}

type taxpayerCategoriesValue struct {
	Categories TaxpayerCategories `json:"categories"`
}

var categoryCode = componentCode

// validateTaxpayerCategories checks a categories entry on its own. Calendar and rate references are checked
// by RuleSet.Validate, once the year's calendar and rates are known.
func validateTaxpayerCategories(cs TaxpayerCategories) error {
	if len(cs) == 0 {
		return NewFiscalError(ErrCodeInvalidCatalog, "taxpayer categories are empty")
	}
	seen, defaults, partyDefaults := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, c := range cs {
		if !categoryCode.MatchString(c.Code) || seen[c.Code] {
			return NewFiscalError(ErrCodeInvalidCatalog, "taxpayer category code "+c.Code+" is invalid or repeated")
		}
		seen[c.Code] = true
		if c.DeclarationCategory == "" || c.InstalmentCategory == "" || len(c.RateCategories) == 0 {
			return NewFiscalError(ErrCodeInvalidCatalog, "taxpayer category "+c.Code+" needs a declaration, an instalment and a rate category")
		}
		for h, r := range c.RateCategories {
			if !h.IsValid() || r == "" {
				return NewFiscalError(ErrCodeInvalidCatalog, "taxpayer category "+c.Code+" has an invalid rate category")
			}
		}
		if c.DefaultAssetHolding != "" {
			if _, ok := c.RateCategories[c.DefaultAssetHolding]; !ok {
				return NewFiscalError(ErrCodeInvalidCatalog, "taxpayer category "+c.Code+": the default asset holding has no rate category")
			}
		}
		for _, id := range append(append([]string{}, c.LegalIdentities...), c.DefaultFor) {
			if id != "" && id != LegalIdentityNaturalPerson && id != LegalIdentityLegalEntity {
				return NewFiscalError(ErrCodeInvalidCatalog, "taxpayer category "+c.Code+": unknown legal identity "+id)
			}
		}
		for _, pc := range c.DefaultForPartyCategories {
			if !sharedDomain.IsOwnerCategory(pc) || partyDefaults[pc] || !c.AllowsLegalIdentity(LegalIdentityOfOwnerType(pc)) {
				return NewFiscalError(ErrCodeInvalidCatalog, "taxpayer category "+c.Code+": the default for owner category "+pc+" is unknown, repeated or not allowed")
			}
			partyDefaults[pc] = true
		}
		if c.DefaultFor != "" {
			if defaults[c.DefaultFor] || !c.AllowsLegalIdentity(c.DefaultFor) {
				return NewFiscalError(ErrCodeInvalidCatalog, "taxpayer category "+c.Code+": the default for "+c.DefaultFor+" is repeated or not allowed")
			}
			defaults[c.DefaultFor] = true
		}
		subs := map[string]bool{}
		for _, s := range c.Subcategories {
			if !categoryCode.MatchString(s.Code) || subs[s.Code] || s.DeclarationCategory == "" {
				return NewFiscalError(ErrCodeInvalidCatalog, "taxpayer category "+c.Code+": subcategory "+s.Code+" is invalid or repeated")
			}
			for _, lf := range s.LegalForms {
				if lf == "" || !sharedDomain.IsValidLegalFormCode(lf) {
					return NewFiscalError(ErrCodeInvalidCatalog, "taxpayer category "+c.Code+": subcategory "+s.Code+" has an invalid legal form")
				}
			}
			subs[s.Code] = true
		}
	}
	return nil
}

// validateCategoryReferences checks that every declaration and instalment category the taxpayer categories
// name exists in the calendar, and every rate category has rates.
func (rs *RuleSet) validateCategoryReferences() error {
	if len(rs.TaxpayerCategories) == 0 {
		return nil
	}
	if err := validateTaxpayerCategories(rs.TaxpayerCategories); err != nil {
		return err
	}
	rateTypes := map[string]bool{}
	for _, r := range rs.Rates {
		rateTypes[r.TaxpayerType] = true
	}
	for _, c := range rs.TaxpayerCategories {
		decl := []string{c.DeclarationCategory}
		for _, s := range c.Subcategories {
			decl = append(decl, s.DeclarationCategory)
		}
		for _, d := range decl {
			if _, ok := rs.Calendar.DeclarationWindowFor(d); !ok {
				return NewFiscalError(ErrCodeInvalidCalendar, "taxpayer category "+c.Code+": no declaration window "+d)
			}
		}
		if _, ok := rs.Calendar.InstalmentSplitFor(c.InstalmentCategory); !ok {
			return NewFiscalError(ErrCodeInvalidCalendar, "taxpayer category "+c.Code+": no instalment split "+c.InstalmentCategory)
		}
		for _, r := range c.RateCategories {
			if len(rs.Rates) > 0 && !rateTypes[r] {
				return NewFiscalError(ErrCodeInvalidCalendar, "taxpayer category "+c.Code+": no rates for "+r)
			}
		}
	}
	return nil
}

// TaxpayerCategoriesFor returns the taxpayer categories of a loaded country pack in force on a date.
func TaxpayerCategoriesFor(countryCode string, on time.Time) TaxpayerCategories {
	return CategoriesInForce(GetCountryRuleSets(countryCode), on)
}

// CategoriesInForce returns the taxpayer categories in force on a date among rule sets (newest fiscal year
// first): those of that fiscal year, else of the newest earlier one, else of the oldest.
func CategoriesInForce(sets []RuleSet, on time.Time) TaxpayerCategories {
	var fallback TaxpayerCategories
	for _, rs := range sets {
		if len(rs.TaxpayerCategories) == 0 {
			continue
		}
		if rs.FiscalYear <= on.Year() {
			return rs.TaxpayerCategories
		}
		fallback = rs.TaxpayerCategories
	}
	return fallback
}

func pickLabel(labels map[string]string, lang, fallback string) string {
	if l := labels[strings.ToLower(lang)]; l != "" {
		return l
	}
	if l := labels["en"]; l != "" {
		return l
	}
	return fallback
}

func parseTaxpayerCategories(raw json.RawMessage) (TaxpayerCategories, error) {
	var v taxpayerCategoriesValue
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, err
	}
	return v.Categories, nil
}
