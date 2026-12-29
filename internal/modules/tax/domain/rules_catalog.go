package domain

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// rules_catalog.go — the versioned country fiscal rules catalog (property tax redesign §3.1). Tax rules
// change often (the 2026 fiscal annex moved TVHA from a rate on the rental value to a lower rate on the
// market value), so the country pack keeps a CATALOG of individual rule entries instead of one blob per
// year. Each entry is versioned and effective-dated by fiscal year; a change is a new entry that
// supersedes the old one, never an edit. The yearly rule sets are resolved snapshots of the catalog
// (ResolveRuleSet), and each resolved rule records the entry it came from.
//
// Everything MAAGI computes from these rules is an estimate: the tax authority's (DGI) assessment is
// authoritative.

// Rule keys of the catalog.
const (
	RuleKeyFeeScale      = "fee_scale.declaration"
	RuleKeyCalendarDecl  = "calendar.declaration"
	RuleKeyCalendarInst  = "calendar.instalments"
	RuleKeyWithholding   = "withholding.remittance"
	RuleKeySupplementary = "supplementary.triggers"
	ruleKeyRatePrefix    = "rate."
)

// EstimateNoteAuthorityFinal is the code of the note every estimate carries (the frontend localizes it):
// the tax authority's notice is the authoritative amount.
const EstimateNoteAuthorityFinal = "tax.estimate.authority_notice_final"

// CatalogAppliesTo says which taxpayers and circumstances an entry applies to.
type CatalogAppliesTo struct {
	// TaxpayerTypes lists the taxpayer classifications the entry applies to; empty means all (for rules
	// that do not depend on the classification).
	TaxpayerTypes []string `json:"taxpayer_types,omitempty"`
	// Condition records the circumstance a rate assumes (for example income-producing property under the
	// ordinary regime).
	Condition string `json:"condition,omitempty"`
	// AppliesWhen is empty for a rule that applies to every estimate, or where_applicable.
	AppliesWhen string `json:"applies_when,omitempty"`
}

func (a CatalogAppliesTo) includes(t string) bool {
	if len(a.TaxpayerTypes) == 0 {
		return true
	}
	for _, x := range a.TaxpayerTypes {
		if x == t {
			return true
		}
	}
	return false
}

// CatalogEntry is one rule of the catalog. Entries are never edited: a change is a new entry with a higher
// Version that Supersedes the old one.
type CatalogEntry struct {
	ID        string           `json:"id"`
	RuleKey   string           `json:"rule_key"`
	AppliesTo CatalogAppliesTo `json:"applies_to"`
	// Value depends on the rule key: {rate_bps, base} for rate.*, a FeeScale for fee_scale.declaration,
	// {windows} for calendar.declaration, {splits} for calendar.instalments, {day_of_month} for
	// withholding.remittance, {triggers, statutory_days, statutory_rule, statutory_rule_confirmed} for
	// supplementary.triggers, {categories} for taxpayer.categories, a RentWithholdingRule for
	// withholding.rent_at_source, {codes} for notice.dgi_codes.
	Value                   json.RawMessage    `json:"value"`
	EffectiveFromFiscalYear int                `json:"effective_from_fiscal_year"`
	EffectiveToFiscalYear   *int               `json:"effective_to_fiscal_year"`
	Version                 int                `json:"version"`
	Supersedes              string             `json:"supersedes,omitempty"`
	Source                  string             `json:"source"`
	VerificationStatus      VerificationStatus `json:"verification_status"`
	VerifiedBy              *string            `json:"verified_by"`
	VerifiedAt              *time.Time         `json:"verified_at"`
	RecordedAt              time.Time          `json:"recorded_at"`
}

// InForce reports whether the entry applies to a fiscal year.
func (e CatalogEntry) InForce(fiscalYear int) bool {
	if fiscalYear < e.EffectiveFromFiscalYear {
		return false
	}
	return e.EffectiveToFiscalYear == nil || fiscalYear <= *e.EffectiveToFiscalYear
}

// IsRate reports whether the entry is a tax rate (rate.irf, rate.ipf, rate.tvha, ...).
func (e CatalogEntry) IsRate() bool { return strings.HasPrefix(e.RuleKey, ruleKeyRatePrefix) }

// Category returns the tax category of a rate entry (irf, ipf, tvha).
func (e CatalogEntry) Category() string { return strings.TrimPrefix(e.RuleKey, ruleKeyRatePrefix) }

// RateValue is the value of a rate entry.
type RateValue struct {
	RateBps int    `json:"rate_bps"`
	Base    string `json:"base"`
}

type declarationValue struct {
	Windows []TemplateWindow `json:"windows"`
}

type instalmentsValue struct {
	Splits []InstalmentSplit `json:"splits"`
}

type withholdingValue struct {
	DayOfMonth int `json:"day_of_month"`
}

type supplementaryValue struct {
	Triggers               []SupplementaryTrigger `json:"triggers"`
	StatutoryDays          *int                   `json:"statutory_days"`
	StatutoryRule          string                 `json:"statutory_rule"`
	StatutoryRuleConfirmed bool                   `json:"statutory_rule_confirmed"`
}

// Validate checks one entry on its own: identity, versioning, dates and a value that parses for its key.
func (e CatalogEntry) Validate() error {
	bad := func(msg string) error {
		return NewFiscalError(ErrCodeInvalidCatalog, fmt.Sprintf("catalog entry %q: %s", e.ID, msg))
	}
	if strings.TrimSpace(e.ID) == "" || strings.TrimSpace(e.RuleKey) == "" {
		return bad("id and rule_key are required")
	}
	if e.Version < 1 {
		return bad("version must be at least 1")
	}
	if e.EffectiveFromFiscalYear <= 0 {
		return bad("effective_from_fiscal_year is required")
	}
	if e.EffectiveToFiscalYear != nil && *e.EffectiveToFiscalYear < e.EffectiveFromFiscalYear {
		return bad("effective_to_fiscal_year is before effective_from_fiscal_year")
	}
	if !e.VerificationStatus.IsValid() {
		return bad("verification_status must be unverified or verified")
	}
	if strings.TrimSpace(e.Source) == "" {
		return bad("a source or legal reference is required")
	}
	switch {
	case e.IsRate():
		var v RateValue
		if err := json.Unmarshal(e.Value, &v); err != nil {
			return bad("rate value is unreadable")
		}
		if len(e.AppliesTo.TaxpayerTypes) == 0 {
			return bad("a rate must say which taxpayer classifications it applies to")
		}
		if err := (RuleRate{Category: e.Category(), TaxpayerType: e.AppliesTo.TaxpayerTypes[0], RateBps: v.RateBps, Base: v.Base}).Validate(); err != nil {
			return bad("invalid rate: " + err.Error())
		}
	case e.RuleKey == RuleKeyFeeScale:
		var fs FeeScale
		if err := json.Unmarshal(e.Value, &fs); err != nil {
			return bad("fee scale is unreadable")
		}
		if err := fs.Validate(); err != nil {
			return bad("invalid fee scale: " + err.Error())
		}
	case e.RuleKey == RuleKeyCalendarDecl:
		var v declarationValue
		if err := json.Unmarshal(e.Value, &v); err != nil {
			return bad("declaration windows are unreadable")
		}
		if _, err := (CalendarTemplate{DeclarationWindows: v.Windows}).Snapshot(e.EffectiveFromFiscalYear); err != nil {
			return bad("invalid declaration windows: " + err.Error())
		}
	case e.RuleKey == RuleKeyCalendarInst:
		var v instalmentsValue
		if err := json.Unmarshal(e.Value, &v); err != nil {
			return bad("instalments are unreadable")
		}
		if _, err := (CalendarTemplate{InstalmentSplits: v.Splits}).Snapshot(e.EffectiveFromFiscalYear); err != nil {
			return bad("invalid instalments: " + err.Error())
		}
	case e.RuleKey == RuleKeyWithholding:
		var v withholdingValue
		if err := json.Unmarshal(e.Value, &v); err != nil || v.DayOfMonth < 1 || v.DayOfMonth > 28 {
			return bad("withholding day_of_month must be between 1 and 28")
		}
	case e.RuleKey == RuleKeySupplementary:
		var v supplementaryValue
		if err := json.Unmarshal(e.Value, &v); err != nil {
			return bad("supplementary triggers are unreadable")
		}
	case e.RuleKey == RuleKeyRentWithholding:
		r, err := parseRentWithholding(e.Value)
		if err != nil {
			return bad("rent withholding is unreadable")
		}
		if err := r.Validate(); err != nil {
			return bad(err.Error())
		}
	case e.RuleKey == RuleKeyNatureCodes:
		codes, err := parseNatureCodes(e.Value)
		if err != nil {
			return bad("nature codes are unreadable")
		}
		if err := codes.validate(); err != nil {
			return bad(err.Error())
		}
	case e.RuleKey == RuleKeyTaxpayerCategories:
		cs, err := parseTaxpayerCategories(e.Value)
		if err != nil {
			return bad("taxpayer categories are unreadable")
		}
		if err := validateTaxpayerCategories(cs); err != nil {
			return bad("invalid taxpayer categories: " + err.Error())
		}
	default:
		return bad("unknown rule_key")
	}
	return nil
}

// ValidateCatalog checks every entry and the links between them: unique ids, and a superseded entry must
// exist, share the rule key and have a lower version.
func ValidateCatalog(entries []CatalogEntry) error {
	byID := make(map[string]CatalogEntry, len(entries))
	for _, e := range entries {
		if err := e.Validate(); err != nil {
			return err
		}
		if _, dup := byID[e.ID]; dup {
			return NewFiscalError(ErrCodeInvalidCatalog, "duplicate catalog entry id "+e.ID)
		}
		byID[e.ID] = e
	}
	for _, e := range entries {
		if e.Supersedes == "" {
			continue
		}
		old, ok := byID[e.Supersedes]
		if !ok || old.RuleKey != e.RuleKey || old.Version >= e.Version {
			return NewFiscalError(ErrCodeInvalidCatalog, "catalog entry "+e.ID+" supersedes an entry that does not exist, has another rule key or is not older")
		}
	}
	return nil
}

// CatalogRef points at the catalog entry a resolved rule came from.
type CatalogRef struct {
	RuleKey       string   `json:"rule_key"`
	EntryID       string   `json:"entry_id"`
	Version       int      `json:"version"`
	TaxpayerTypes []string `json:"taxpayer_types,omitempty"`
}

// RulesContext is what a yearly rule set needs besides the catalog entries: the legal references, and the
// agency-facing internal calendar template. It is platform-managed with the catalog.
type RulesContext struct {
	LegalReferences  []LegalReference `json:"legal_references"`
	InternalTargets  []TemplateTarget `json:"internal_targets"`
	InternalDefaults InternalDefaults `json:"internal_defaults"`
	Source           string           `json:"source,omitempty"`
	// TaxLabels names each tax of the catalog (the rate categories) per language.
	TaxLabels map[string]map[string]string `json:"tax_labels,omitempty"`
}

// pickInForce returns, among the entries matching, the one in force for the year with the highest version
// (ties broken by id so the result is deterministic).
func pickInForce(entries []CatalogEntry, year int, match func(CatalogEntry) bool) (CatalogEntry, bool) {
	var best CatalogEntry
	found := false
	for _, e := range entries {
		if !e.InForce(year) || !match(e) {
			continue
		}
		if !found || e.Version > best.Version || (e.Version == best.Version && e.ID > best.ID) {
			best, found = e, true
		}
	}
	return best, found
}

// ResolveRuleSet resolves the catalog into the rule set of one fiscal year: for every rule key (and, for
// rates, every taxpayer classification) the entry in force that year with the highest version. Each
// resolved rule records its catalog entry, the rule set lists every entry it rests on (Basis) and is
// `verified` only if every one of them is. The same catalog resolves any year, so next year's rule set
// can be generated.
func ResolveRuleSet(catalog []CatalogEntry, rc RulesContext, countryCode string, fiscalYear int) (*RuleSet, error) {
	if fiscalYear <= 0 {
		return nil, NewFiscalError(ErrCodeInvalidCatalog, "fiscal year is required")
	}
	if err := ValidateCatalog(catalog); err != nil {
		return nil, err
	}
	rs := &RuleSet{
		ID:                    fmt.Sprintf("%s-%d", strings.ToLower(countryCode), fiscalYear),
		CountryCode:           strings.ToUpper(countryCode),
		FiscalYear:            fiscalYear,
		EffectiveFrom:         fmt.Sprintf("%d-01-01", fiscalYear),
		EffectiveTo:           fmt.Sprintf("%d-12-31", fiscalYear),
		Categories:            []RuleCategory{},
		Rates:                 []RuleRate{},
		SupplementaryTriggers: []SupplementaryTrigger{},
		LegalReferences:       append([]LegalReference{}, rc.LegalReferences...),
		OfficialExtensions:    []OfficialExtension{},
	}
	used := map[string]CatalogEntry{} // by entry id
	use := func(e CatalogEntry, types ...string) {
		used[e.ID] = e
		_ = types
	}

	// Rates: one entry per (category, classification).
	categories := map[string]CatalogRuleCategory{}
	rateKeys, types := map[string]bool{}, map[string]map[string]bool{}
	for _, e := range catalog {
		if !e.IsRate() {
			continue
		}
		rateKeys[e.RuleKey] = true
		if types[e.RuleKey] == nil {
			types[e.RuleKey] = map[string]bool{}
		}
		for _, t := range e.AppliesTo.TaxpayerTypes {
			types[e.RuleKey][t] = true
		}
	}
	for _, key := range sortedKeys(rateKeys) {
		for _, tt := range sortedKeys(types[key]) {
			e, ok := pickInForce(catalog, fiscalYear, func(c CatalogEntry) bool { return c.RuleKey == key && c.AppliesTo.includes(tt) })
			if !ok {
				continue
			}
			var v RateValue
			if err := json.Unmarshal(e.Value, &v); err != nil {
				return nil, NewFiscalError(ErrCodeInvalidCatalog, "catalog entry "+e.ID+": unreadable rate")
			}
			rs.Rates = append(rs.Rates, RuleRate{
				Category: e.Category(), TaxpayerType: tt, RateBps: v.RateBps, Base: v.Base,
				AppliesWhen: e.AppliesTo.AppliesWhen, Condition: e.AppliesTo.Condition, Source: e.Source,
				CatalogEntryID: e.ID, CatalogVersion: e.Version,
			})
			use(e)
			if _, seen := categories[e.Category()]; !seen {
				categories[e.Category()] = CatalogRuleCategory{Code: e.Category(), Base: v.Base, Source: e.Source}
			}
		}
	}
	for _, code := range sortedKeysCat(categories) {
		c := categories[code]
		base, src := c.Base, c.Source
		rs.Categories = append(rs.Categories, RuleCategory{Code: c.Code, Label: strings.ToUpper(c.Code), Labels: rc.TaxLabels[c.Code], Base: &base, Source: &src})
	}

	// Fee scale.
	if e, ok := pickInForce(catalog, fiscalYear, func(c CatalogEntry) bool { return c.RuleKey == RuleKeyFeeScale }); ok {
		var fs FeeScale
		if err := json.Unmarshal(e.Value, &fs); err != nil {
			return nil, NewFiscalError(ErrCodeInvalidCatalog, "catalog entry "+e.ID+": unreadable fee scale")
		}
		rs.FeeScale = &fs
		use(e)
	}

	// Calendar: statutory pieces from the catalog, internal targets from the context.
	tpl := CalendarTemplate{InternalTargets: rc.InternalTargets, InternalDefaults: rc.InternalDefaults, Source: rc.Source}
	if e, ok := pickInForce(catalog, fiscalYear, func(c CatalogEntry) bool { return c.RuleKey == RuleKeyCalendarDecl }); ok {
		var v declarationValue
		if err := json.Unmarshal(e.Value, &v); err != nil {
			return nil, NewFiscalError(ErrCodeInvalidCatalog, "catalog entry "+e.ID+": unreadable declaration windows")
		}
		tpl.DeclarationWindows = v.Windows
		use(e)
	}
	if e, ok := pickInForce(catalog, fiscalYear, func(c CatalogEntry) bool { return c.RuleKey == RuleKeyCalendarInst }); ok {
		var v instalmentsValue
		if err := json.Unmarshal(e.Value, &v); err != nil {
			return nil, NewFiscalError(ErrCodeInvalidCatalog, "catalog entry "+e.ID+": unreadable instalments")
		}
		tpl.InstalmentSplits = v.Splits
		use(e)
	}
	if e, ok := pickInForce(catalog, fiscalYear, func(c CatalogEntry) bool { return c.RuleKey == RuleKeyWithholding }); ok {
		var v withholdingValue
		if err := json.Unmarshal(e.Value, &v); err != nil {
			return nil, NewFiscalError(ErrCodeInvalidCatalog, "catalog entry "+e.ID+": unreadable withholding rule")
		}
		tpl.WithholdingRemittanceDayOfMonth = v.DayOfMonth
		use(e)
	}
	if e, ok := pickInForce(catalog, fiscalYear, func(c CatalogEntry) bool { return c.RuleKey == RuleKeySupplementary }); ok {
		var v supplementaryValue
		if err := json.Unmarshal(e.Value, &v); err != nil {
			return nil, NewFiscalError(ErrCodeInvalidCatalog, "catalog entry "+e.ID+": unreadable supplementary triggers")
		}
		tpl.Supplementary = SupplementaryRule{StatutoryDays: v.StatutoryDays, StatutoryRule: v.StatutoryRule, StatutoryRuleConfirmed: v.StatutoryRuleConfirmed}
		rs.SupplementaryTriggers = append(rs.SupplementaryTriggers, v.Triggers...)
		use(e)
	}
	if e, ok := pickInForce(catalog, fiscalYear, func(c CatalogEntry) bool { return c.RuleKey == RuleKeyTaxpayerCategories }); ok {
		cs, err := parseTaxpayerCategories(e.Value)
		if err != nil {
			return nil, NewFiscalError(ErrCodeInvalidCatalog, "catalog entry "+e.ID+": unreadable taxpayer categories")
		}
		rs.TaxpayerCategories = cs
		use(e)
	}
	if e, ok := pickInForce(catalog, fiscalYear, func(c CatalogEntry) bool { return c.RuleKey == RuleKeyRentWithholding }); ok {
		r, err := parseRentWithholding(e.Value)
		if err != nil {
			return nil, NewFiscalError(ErrCodeInvalidCatalog, "catalog entry "+e.ID+": unreadable rent withholding")
		}
		r.Source, r.CatalogEntryID, r.CatalogVersion = e.Source, e.ID, e.Version
		rs.RentWithholding = &r
		use(e)
	}
	if e, ok := pickInForce(catalog, fiscalYear, func(c CatalogEntry) bool { return c.RuleKey == RuleKeyNatureCodes }); ok {
		codes, err := parseNatureCodes(e.Value)
		if err != nil {
			return nil, NewFiscalError(ErrCodeInvalidCatalog, "catalog entry "+e.ID+": unreadable nature codes")
		}
		for i := range codes {
			codes[i].Source = e.Source
		}
		rs.NatureCodes = codes
		use(e)
	}
	cal, err := tpl.Snapshot(fiscalYear)
	if err != nil {
		return nil, err
	}
	internal, err := tpl.InternalSnapshot(fiscalYear)
	if err != nil {
		return nil, err
	}
	rs.Calendar, rs.InternalCalendar = cal, internal

	// Basis, version, source, verification.
	ids := make([]string, 0, len(used))
	for id := range used {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	allVerified := len(ids) > 0
	var sources []string
	seenSrc := map[string]bool{}
	var verifiedBy []string
	var latest *time.Time
	for _, id := range ids {
		e := used[id]
		ref := CatalogRef{RuleKey: e.RuleKey, EntryID: e.ID, Version: e.Version, TaxpayerTypes: e.AppliesTo.TaxpayerTypes}
		rs.Basis = append(rs.Basis, ref)
		if e.Version > rs.RuleVersion {
			rs.RuleVersion = e.Version
		}
		if !seenSrc[e.Source] {
			seenSrc[e.Source] = true
			sources = append(sources, e.Source)
		}
		if e.VerificationStatus != VerificationVerified || e.VerifiedBy == nil || e.VerifiedAt == nil {
			allVerified = false
			continue
		}
		verifiedBy = append(verifiedBy, *e.VerifiedBy)
		if latest == nil || e.VerifiedAt.After(*latest) {
			t := *e.VerifiedAt
			latest = &t
		}
	}
	rs.Source = "Resolved from the " + strings.ToUpper(countryCode) + " fiscal rules catalog: " + strings.Join(sources, "; ")
	if allVerified {
		rs.VerificationStatus = VerificationVerified
		by := strings.Join(uniqueStrings(verifiedBy), ", ")
		rs.VerifiedBy, rs.VerifiedAt = &by, latest
	} else {
		rs.VerificationStatus = VerificationUnverified
	}
	if rs.Basis == nil {
		rs.Basis = []CatalogRef{}
	}
	return rs, rs.Validate()
}

// CatalogRuleCategory is a tax category collected while resolving the rate entries.
type CatalogRuleCategory struct {
	Code, Base, Source string
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func sortedKeysCat(m map[string]CatalogRuleCategory) []string { return sortedKeys(m) }

func uniqueStrings(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}

// --- registry of the loaded catalogs ------------------------------------------------------------------

var (
	catalogMu         sync.RWMutex
	countryCatalogs   = map[string][]CatalogEntry{}
	countryRulesCtxts = map[string]RulesContext{}
)

// SetCountryRulesCatalogs replaces the in-memory catalogs and rules contexts (keyed by ISO country code).
// An empty catalog map is ignored, so a failed or empty read never blanks what is loaded.
func SetCountryRulesCatalogs(catalogs map[string][]CatalogEntry, contexts map[string]RulesContext) {
	if len(catalogs) == 0 {
		return
	}
	cs := make(map[string][]CatalogEntry, len(catalogs))
	for code, entries := range catalogs {
		cs[strings.ToUpper(code)] = append([]CatalogEntry(nil), entries...)
	}
	cx := make(map[string]RulesContext, len(contexts))
	for code, c := range contexts {
		cx[strings.ToUpper(code)] = c
	}
	catalogMu.Lock()
	countryCatalogs, countryRulesCtxts = cs, cx
	catalogMu.Unlock()
}

// GetCountryRulesCatalog returns the country's catalog entries, ordered by rule key, then newest version
// first.
func GetCountryRulesCatalog(countryCode string) []CatalogEntry {
	catalogMu.RLock()
	entries := append([]CatalogEntry(nil), countryCatalogs[strings.ToUpper(countryCode)]...)
	catalogMu.RUnlock()
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].RuleKey != entries[j].RuleKey {
			return entries[i].RuleKey < entries[j].RuleKey
		}
		if entries[i].Version != entries[j].Version {
			return entries[i].Version > entries[j].Version
		}
		return entries[i].ID < entries[j].ID
	})
	return entries
}
