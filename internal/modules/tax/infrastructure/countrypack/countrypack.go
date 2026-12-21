// Package countrypack delivers a country's tax rules (property tax redesign §3.2, part 5). The reference
// country pack (configs/reference/country_profiles.json) is the source: a country's rules catalog, rules
// context and tax authority are edited there. From it this package resolves the yearly rule sets, writes
// them back into the pack, and builds the merge migration that brings an existing database to the same
// rules, reusing the idempotent statements of the migrations that first delivered Côte d'Ivoire's rules.
// Seeding is seed-once, so an existing database only gets new rules through such a migration.
package countrypack

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"

	taxdomain "maagi/internal/modules/tax/domain"
)

// TaxPack is the tax part of one country in the reference pack.
type TaxPack struct {
	CountryCode string
	Catalog     []taxdomain.CatalogEntry
	Context     taxdomain.RulesContext
	RuleSets    []taxdomain.RuleSet
	// Authority is the raw tax.authority object (nil when the country has none).
	Authority json.RawMessage
}

type profile struct {
	CountryCode string `json:"country_code"`
	ScopeLevel  string `json:"scope_level"`
	Config      struct {
		Tax struct {
			Catalog   []taxdomain.CatalogEntry `json:"rules_catalog"`
			Context   taxdomain.RulesContext   `json:"rules_context"`
			RuleSets  []taxdomain.RuleSet      `json:"rule_sets"`
			Authority json.RawMessage          `json:"authority"`
		} `json:"tax"`
	} `json:"config"`
}

// Countries lists the countries of the pack that have a rules catalog.
func Countries(pack []byte) ([]string, error) {
	var profiles []profile
	if err := json.Unmarshal(pack, &profiles); err != nil {
		return nil, fmt.Errorf("country pack: %w", err)
	}
	var out []string
	for _, p := range profiles {
		if p.CountryCode != "" && len(p.Config.Tax.Catalog) > 0 {
			out = append(out, strings.ToUpper(p.CountryCode))
		}
	}
	sort.Strings(out)
	return out, nil
}

// Load returns a country's tax pack.
func Load(pack []byte, countryCode string) (*TaxPack, error) {
	var profiles []profile
	if err := json.Unmarshal(pack, &profiles); err != nil {
		return nil, fmt.Errorf("country pack: %w", err)
	}
	cc := strings.ToUpper(strings.TrimSpace(countryCode))
	for _, p := range profiles {
		if strings.ToUpper(p.CountryCode) != cc {
			continue
		}
		t := p.Config.Tax
		var auth json.RawMessage
		if len(t.Authority) > 0 && string(t.Authority) != "null" {
			auth = t.Authority
		}
		return &TaxPack{CountryCode: cc, Catalog: t.Catalog, Context: t.Context, RuleSets: t.RuleSets, Authority: auth}, nil
	}
	return nil, fmt.Errorf("country pack: no country %s", cc)
}

// Years returns the fiscal years of the stored rule sets, in order.
func (tp *TaxPack) Years() []int {
	var out []int
	for _, rs := range tp.RuleSets {
		out = append(out, rs.FiscalYear)
	}
	sort.Ints(out)
	return out
}

// Resolve resolves the catalog into the rule set of each year, and checks the authority.
func (tp *TaxPack) Resolve(years []int) ([]*taxdomain.RuleSet, error) {
	if len(tp.Catalog) == 0 {
		return nil, fmt.Errorf("%s: the pack has no rules catalog", tp.CountryCode)
	}
	if len(tp.Authority) > 0 {
		var a taxdomain.TaxAuthority
		if err := json.Unmarshal(tp.Authority, &a); err != nil {
			return nil, fmt.Errorf("%s: unreadable tax authority: %w", tp.CountryCode, err)
		}
		if err := a.Validate(); err != nil {
			return nil, fmt.Errorf("%s: %w", tp.CountryCode, err)
		}
	}
	out := make([]*taxdomain.RuleSet, 0, len(years))
	for _, y := range years {
		rs, err := taxdomain.ResolveRuleSet(tp.Catalog, tp.Context, tp.CountryCode, y)
		if err != nil {
			return nil, fmt.Errorf("%s %d: %w", tp.CountryCode, y, err)
		}
		out = append(out, rs)
	}
	return out, nil
}

// Drift lists the stored rule sets that differ from the resolver's output (by id); empty when the pack
// is consistent.
func (tp *TaxPack) Drift(resolved []*taxdomain.RuleSet) ([]string, error) {
	stored := map[string]taxdomain.RuleSet{}
	for _, rs := range tp.RuleSets {
		stored[rs.ID] = rs
	}
	var out []string
	for _, rs := range resolved {
		s, ok := stored[rs.ID]
		if !ok {
			out = append(out, rs.ID+" (missing)")
			continue
		}
		a, err := json.Marshal(rs)
		if err != nil {
			return nil, err
		}
		b, err := json.Marshal(s)
		if err != nil {
			return nil, err
		}
		if !jsonEqual(a, b) {
			out = append(out, rs.ID)
		}
	}
	return out, nil
}

func jsonEqual(a, b []byte) bool {
	var x, y any
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return false
	}
	xa, _ := json.Marshal(x)
	ya, _ := json.Marshal(y)
	return bytes.Equal(xa, ya)
}

// marshalIndented writes v as the pack writes JSON: four-space indents, no HTML escaping, every line
// after the first starting with prefix.
func marshalIndented(v any, prefix string) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent(prefix, "    ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// SetRuleSets replaces a country's tax.rule_sets in the pack text, leaving every other byte as it is.
func SetRuleSets(pack []byte, countryCode string, sets []*taxdomain.RuleSet) ([]byte, error) {
	start, end, err := countrySpan(pack, countryCode)
	if err != nil {
		return nil, err
	}
	s, e, err := valueSpan(pack[start:end], "config", "tax", "rule_sets")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", countryCode, err)
	}
	s, e = start+s, start+e
	lineStart := bytes.LastIndexByte(pack[:s], '\n') + 1
	indent := pack[lineStart:s]
	indent = indent[:len(indent)-len(bytes.TrimLeft(indent, " "))]
	body, err := marshalIndented(sets, string(indent))
	if err != nil {
		return nil, err
	}
	out := make([]byte, 0, len(pack)+len(body))
	out = append(out, pack[:s]...)
	out = append(out, body...)
	out = append(out, pack[e:]...)
	if !json.Valid(out) {
		return nil, fmt.Errorf("%s: the rewritten pack is not valid JSON", countryCode)
	}
	return out, nil
}

// countrySpan returns the byte span of the country's element in the top-level array.
func countrySpan(pack []byte, countryCode string) (int, int, error) {
	dec := json.NewDecoder(bytes.NewReader(pack))
	if t, err := dec.Token(); err != nil || t != json.Delim('[') {
		return 0, 0, fmt.Errorf("country pack: expected an array")
	}
	cc := strings.ToUpper(countryCode)
	for dec.More() {
		before := int(dec.InputOffset())
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return 0, 0, fmt.Errorf("country pack: %w", err)
		}
		end := int(dec.InputOffset())
		var p profile
		if err := json.Unmarshal(raw, &p); err != nil {
			return 0, 0, err
		}
		if strings.ToUpper(p.CountryCode) == cc && len(p.Config.Tax.Catalog) > 0 {
			return skipSeparators(pack, before), end, nil
		}
	}
	return 0, 0, fmt.Errorf("country pack: no country %s with a rules catalog", cc)
}

// valueSpan returns the byte span of the value at a path of object keys.
func valueSpan(doc []byte, path ...string) (int, int, error) {
	dec := json.NewDecoder(bytes.NewReader(doc))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return 0, 0, fmt.Errorf("expected an object at %s", path[0])
	}
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return 0, 0, err
		}
		key, _ := t.(string)
		valStart := skipSeparators(doc, int(dec.InputOffset()))
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return 0, 0, err
		}
		valEnd := int(dec.InputOffset())
		if key != path[0] {
			continue
		}
		if len(path) == 1 {
			return valStart, valEnd, nil
		}
		s, e, err := valueSpan(doc[valStart:valEnd], path[1:]...)
		if err != nil {
			return 0, 0, err
		}
		return valStart + s, valStart + e, nil
	}
	return 0, 0, fmt.Errorf("no %s in the pack", path[0])
}

func skipSeparators(b []byte, i int) int {
	for i < len(b) && (b[i] == ' ' || b[i] == '\n' || b[i] == '\r' || b[i] == '\t' || b[i] == ':' || b[i] == ',') {
		i++
	}
	return i
}

// --- migration ---------------------------------------------------------------------------------------

// Template keys: the statements a rules migration is made of.
const (
	KeyCatalog   = "rules_catalog"
	KeyContext   = "rules_context"
	KeyRuleSets  = "rule_sets"
	KeyAuthority = "authority"
)

// Statement returns a migration's Up statement that merges tax.<key>, if it has one.
func Statement(migration, key string) (string, bool) {
	if down := strings.Index(migration, "-- +goose Down"); down >= 0 {
		migration = migration[:down]
	}
	at := strings.Index(migration, "'{tax,"+key+"}'")
	if at < 0 {
		return "", false
	}
	start := strings.LastIndex(migration[:at], "UPDATE config.country_profiles")
	end := strings.Index(migration[at:], ";\n-- +goose StatementEnd")
	if start < 0 || end < 0 {
		return "", false
	}
	return migration[start : at+end+1], true
}

var countryFilter = regexp.MustCompile(`country_code = '[A-Z]{2}'`)

// withLiteral swaps a statement's dollar-quoted JSON literal and its country.
func withLiteral(stmt, key, countryCode string, v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	re := regexp.MustCompile(`(?s)\$` + key + `\$.*\$` + key + `\$`)
	if !re.MatchString(stmt) {
		return "", fmt.Errorf("the %s statement has no $%s$ literal", key, key)
	}
	out := re.ReplaceAllLiteralString(stmt, "$"+key+"$"+string(b)+"$"+key+"$")
	return countryFilter.ReplaceAllLiteralString(out, "country_code = '"+countryCode+"'"), nil
}

// Templates are the statements a rules migration reuses, read from the migrations that introduced them.
type Templates map[string]string

// ReadTemplates collects, from migrations given oldest first, the newest statement of each key.
func ReadTemplates(migrations []string) (Templates, error) {
	t := Templates{}
	for _, m := range migrations {
		for _, k := range []string{KeyCatalog, KeyContext, KeyRuleSets, KeyAuthority} {
			if st, ok := Statement(m, k); ok {
				t[k] = st
			}
		}
	}
	for _, k := range []string{KeyCatalog, KeyContext, KeyRuleSets, KeyAuthority} {
		if t[k] == "" {
			return nil, fmt.Errorf("no migration has a %s statement to reuse", k)
		}
	}
	return t, nil
}

// MigrationInput is what a country's rules migration delivers.
type MigrationInput struct {
	Pack *TaxPack
	// RuleSets are the resolved rule sets the migration upserts; Previous the stored ones it replaces
	// (restored by Down).
	RuleSets []*taxdomain.RuleSet
	Previous []taxdomain.RuleSet
	// NewEntryIDs are the catalog entries no earlier migration delivered (removed by Down).
	NewEntryIDs []string
	Purpose     string
	Date        string
}

// BuildMigration writes the Goose migration that brings a database's pack to the reference pack for one
// country: append the catalog entries it lacks, merge the context, upsert the yearly rule sets and set
// the authority. Every statement is idempotent. Down removes the new catalog entries and restores the
// previous rule sets; the context and the authority are left as they are.
func BuildMigration(t Templates, in MigrationInput) (string, error) {
	cc := in.Pack.CountryCode
	catalog, err := withLiteral(t[KeyCatalog], KeyCatalog, cc, in.Pack.Catalog)
	if err != nil {
		return "", err
	}
	context, err := withLiteral(t[KeyContext], KeyContext, cc, in.Pack.Context)
	if err != nil {
		return "", err
	}
	sets, err := withLiteral(t[KeyRuleSets], KeyRuleSets, cc, in.RuleSets)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	w("-- Migration: %s tax rules from the country pack (property tax redesign §3.2, part 5).\n", cc)
	w("-- Purpose: %s\n", strings.ReplaceAll(strings.TrimSpace(in.Purpose), "\n", "\n-- "))
	w("-- Generated by cmd/tax-country-rules from configs/reference/country_profiles.json, which fresh databases\n")
	w("-- are seeded from. Every statement is idempotent: the catalog only gains the entries it lacks, the\n")
	w("-- context merges key by key, the yearly rule sets are upserted by id and the authority is replaced.\n")
	w("-- Date: %s\n", in.Date)
	w("-- migration_role-runnable (no superuser-only operations).\n\n")
	w("-- +goose Up\n")
	stmt := func(s string) { w("-- +goose StatementBegin\n%s\n-- +goose StatementEnd\n\n", s) }
	stmt(catalog)
	stmt(context)
	stmt(sets)
	if len(in.Pack.Authority) > 0 {
		var a any
		if err := json.Unmarshal(in.Pack.Authority, &a); err != nil {
			return "", err
		}
		auth, err := withLiteral(t[KeyAuthority], KeyAuthority, cc, a)
		if err != nil {
			return "", err
		}
		stmt(auth)
	}
	w("-- +goose Down\n")
	if len(in.Previous) > 0 {
		prev, err := withLiteral(t[KeyRuleSets], KeyRuleSets, cc, in.Previous)
		if err != nil {
			return "", err
		}
		stmt("-- The yearly rule sets as they were before this migration.\n" + prev)
	}
	if len(in.NewEntryIDs) > 0 {
		ids := make([]string, len(in.NewEntryIDs))
		for i, id := range in.NewEntryIDs {
			ids[i] = "'" + strings.ReplaceAll(id, "'", "''") + "'"
		}
		stmt(fmt.Sprintf(`-- The catalog entries this migration delivered.
UPDATE config.country_profiles AS cp
SET config = jsonb_set(cp.config, '{tax,rules_catalog}',
    COALESCE((
        SELECT jsonb_agg(e.entry ORDER BY e.ord)
        FROM jsonb_array_elements(cp.config->'tax'->'rules_catalog') WITH ORDINALITY AS e(entry, ord)
        WHERE e.entry->>'id' NOT IN (%s)
    ), '[]'::jsonb), true)
WHERE cp.scope_level = 'country' AND cp.country_code = '%s' AND cp.config->'tax' ? 'rules_catalog';`, strings.Join(ids, ", "), cc))
	}
	if len(in.Previous) == 0 && len(in.NewEntryIDs) == 0 {
		w("SELECT 1;\n")
	}
	return strings.TrimRight(b.String(), "\n") + "\n", nil
}

// DeliveredEntryIDs returns the catalog entry ids the given migrations deliver for a country.
func DeliveredEntryIDs(migrations []string, countryCode string) map[string]bool {
	out := map[string]bool{}
	re := regexp.MustCompile(`(?s)\$rules_catalog\$(.*?)\$rules_catalog\$`)
	for _, m := range migrations {
		up := m
		if down := strings.Index(m, "-- +goose Down"); down >= 0 {
			up = m[:down]
		}
		st, ok := Statement(up, KeyCatalog)
		if !ok || !strings.Contains(st, "country_code = '"+strings.ToUpper(countryCode)+"'") {
			continue
		}
		for _, lit := range re.FindAllStringSubmatch(st, -1) {
			var entries []struct {
				ID string `json:"id"`
			}
			if json.Unmarshal([]byte(lit[1]), &entries) == nil {
				for _, e := range entries {
					out[e.ID] = true
				}
			}
		}
	}
	return out
}
