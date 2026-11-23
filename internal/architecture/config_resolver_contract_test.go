package architecture_test

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// config_resolver_contract_test.go — config reorg axis A2: a RATCHET guard that
// enforces the framework's "one resolution path" rule
// (docs/proposals/customizations/01-framework-proposal.md §"The resolver is the
// contract"): once a configuration knob is migrated onto
// customizations.Resolve[T], its backing TenantSettings field must be read/written
// ONLY inside the resolver's own packages — every other module reads the value
// through the resolver-backed getter, never by poking the settings struct directly.
//
// This is the same ratchet shape as cross_module_coupling / file_size /
// naive_timestamp: it protects what has been migrated and tightens as each new
// knob migrates (config reorg axis A1). To migrate a knob, add a row to
// resolverManagedFields below listing its distinctive Go field name + the
// packages allowed to touch it.
//
// Detection is a regex on `.<FieldName>` (a dot immediately preceding the field),
// which matches struct-field access but NOT the `Get<FieldName>` /
// `Update<FieldName>` accessor methods (there the char before the name is a
// letter, not a dot) — so the resolver-backed getter is never a false positive.
// Field names are deliberately distinctive (e.g. OwnerStatementAttributionMode)
// to keep false positives near zero.

type resolverManagedField struct {
	field           string   // distinctive Go field name on a settings struct
	knob            string   // canonical knob name (for the failure message)
	allowedPrefixes []string // repo-relative path prefixes permitted to touch the field
}

// resolverManagedFields grows by one entry per migrated knob (axis A1).
var resolverManagedFields = []resolverManagedField{
	{
		field: "OwnerStatementAttributionMode",
		knob:  "owner_statement_attribution_mode",
		allowedPrefixes: []string{
			"internal/modules/tenant/domain/",                      // struct field definition
			"internal/modules/tenant/infrastructure/repositories/", // resolver L2 closure + updater
		},
	},
	{
		field: "RenterGenerationSchedule",
		knob:  "renter_generation_schedule",
		allowedPrefixes: []string{
			"internal/modules/tenant/domain/",                      // GenerationSettings field definition
			"internal/modules/tenant/infrastructure/repositories/", // resolver L2 closure + updater
		},
	},
	{
		field: "OwnerGenerationSchedule",
		knob:  "owner_generation_schedule",
		allowedPrefixes: []string{
			"internal/modules/tenant/domain/",                      // GenerationSettings field definition
			"internal/modules/tenant/infrastructure/repositories/", // resolver L2 closure + updater
		},
	},
}

func TestConfigKnobsReadOnlyViaResolver(t *testing.T) {
	root := repoRoot(t)
	base := filepath.Join(root, "internal")

	// Precompile a matcher per watched field.
	type watcher struct {
		resolverManagedField
		re *regexp.Regexp
	}
	watchers := make([]watcher, 0, len(resolverManagedFields))
	for _, f := range resolverManagedFields {
		watchers = append(watchers, watcher{f, regexp.MustCompile(`\.` + regexp.QuoteMeta(f.field) + `\b`)})
	}

	var violations []string
	err := filepath.Walk(base, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		relSlash := filepath.ToSlash(rel)
		var hits []watcher
		for _, w := range watchers {
			if allowed(relSlash, w.allowedPrefixes) {
				continue
			}
			hits = append(hits, w)
		}
		if len(hits) == 0 {
			return nil
		}
		f, oerr := os.Open(path)
		if oerr != nil {
			return oerr
		}
		defer f.Close()
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
		ln := 0
		for sc.Scan() {
			ln++
			line := sc.Text()
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "//") {
				continue
			}
			for _, w := range hits {
				if w.re.MatchString(line) {
					violations = append(violations, fmt.Sprintf(
						"%s:%d reads settings field .%s directly — knob %q is resolver-managed; read it via its Resolve[T]-backed getter, not the settings struct",
						relSlash, ln, w.field, w.knob))
				}
			}
		}
		return sc.Err()
	})
	if err != nil {
		t.Fatalf("walk %s: %v", base, err)
	}

	sort.Strings(violations)
	if len(violations) > 0 {
		t.Errorf("direct reads of resolver-managed config fields (config reorg axis A2):\n  %s",
			strings.Join(violations, "\n  "))
	}
}

func allowed(relSlash string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(relSlash, p) {
			return true
		}
	}
	return false
}

// ── Axis A2: blanket direct-config-read ratchet ──────────────────────────────
//
// TestConfigFieldsNotReadDirectly_Ratchet is the broad companion to the strict
// per-field guard above: it forbids NEW files from reading per-tenant config
// fields directly off the TenantSettings struct / sibling columns instead of
// through a Resolve[T]-backed getter. The current offenders are listed in
// config_direct_read_baseline.txt; the set may only SHRINK (axis A1 migrations
// remove entries). A new direct read in a non-baseline file fails the test; a
// baseline file that no longer reads directly must be removed (staleness).
//
// Reads legitimately live in the resolver/owner packages (configReadAllowedPrefixes)
// and are never counted. Patterns target distinctive config-field accesses so lease
// settings (.Settings.PaymentProfile) and unrelated .Country/.Branding fields are
// not false positives.

var configDirectReadPattern = regexp.MustCompile(
	`\.Settings\.(PrimaryLanguage|Currency|RegulatoryProfile|RenterPayment|MaxUsers|Features|AllowSelfRegistration|DefaultUserRole|TemporalEnabled|SupportedLanguages|Timezone|AllowPartialPayments|AllowOverpayment)\b` +
		`|\.Localization\.` +
		`|\.BillingInfo\.TaxRate\b`)

// configReadAllowedPrefixes are the resolver/owner packages (+ files) where
// reading config off the struct is the intended mechanism.
var configReadAllowedPrefixes = []string{
	"internal/modules/tenant/domain/",
	"internal/modules/tenant/infrastructure/repositories/",
	"internal/modules/tenant/application/resolvers/",
	"internal/modules/tenant/application/services/",   // owner-module onboarding WRITES
	"internal/modules/tenant/presentation/handlers/",  // owner-module settings handlers (config owner)
	"internal/shared/customizations/",
	"internal/modules/financial/application/services/",       // resolvers (settlement_policy, payment_method_catalog)
	"internal/modules/financial/infrastructure/repositories/", // settlement_policy_settings_reader
	"internal/modules/rental/application/services/lease_settings_resolver.go",
}

func TestConfigFieldsNotReadDirectly_Ratchet(t *testing.T) {
	root := repoRoot(t)
	baseline := readNameSet(t, filepath.Join(root, "internal", "architecture", "config_direct_read_baseline.txt"))

	offenders := map[string]bool{}
	base := filepath.Join(root, "internal")
	err := filepath.Walk(base, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel := filepath.ToSlash(mustRel(root, path))
		if allowed(rel, configReadAllowedPrefixes) {
			return nil
		}
		data, rerr := os.ReadFile(path)
		if rerr != nil {
			return rerr
		}
		if configDirectReadPattern.Match(data) {
			offenders[rel] = true
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", base, err)
	}

	// New offenders not in the baseline → fail (ratchet).
	var added []string
	for f := range offenders {
		if !baseline[f] {
			added = append(added, f)
		}
	}
	// Baseline entries that are no longer offenders → stale, must be removed.
	var stale []string
	for f := range baseline {
		if !offenders[f] {
			stale = append(stale, f)
		}
	}
	sort.Strings(added)
	sort.Strings(stale)

	if len(added) > 0 {
		t.Errorf("new direct config reads (route through a Resolve[T]-backed getter, or — only if unavoidable — add to config_direct_read_baseline.txt):\n  %s",
			strings.Join(added, "\n  "))
	}
	if len(stale) > 0 {
		t.Errorf("config_direct_read_baseline.txt has stale entries (these files no longer read config directly — remove them to keep the ratchet tight):\n  %s",
			strings.Join(stale, "\n  "))
	}
}

func mustRel(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return rel
}
