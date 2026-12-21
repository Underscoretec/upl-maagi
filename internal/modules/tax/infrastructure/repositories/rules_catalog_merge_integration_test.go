//go:build integration

package repositories

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/infrastructure/countrypack"
)

// The pack-merge statements of the migrations are the pattern every later rule change copies: the catalog
// only ever APPENDS entries, rule sets are upserted per fiscal year, and the context merges key by key.
// This test runs those very statements (read from the migration files) a second time with an extra
// catalog entry and checks the contract, including idempotency.

const migrationsDir = "../../../../infrastructure/database/migrations"

var mergeKeys = []string{"rules_catalog", "rules_context", "rule_sets"}

// mergeStatementIn returns a migration's Up merge statement for a pack key, if it has one.
func mergeStatementIn(text, key string) (string, bool) { return countrypack.Statement(text, key) }

// rulesMigrationTexts reads, oldest first, every migration that merges Côte d'Ivoire's rules (the first
// delivery and the ones cmd/tax-country-rules generates since).
func rulesMigrationTexts(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(migrationsDir, "*.sql"))
	require.NoError(t, err)
	sort.Strings(files)
	var out []string
	for _, f := range files {
		raw, err := os.ReadFile(f)
		require.NoError(t, err)
		st, ok := countrypack.Statement(string(raw), "rules_catalog")
		if ok && strings.Contains(st, "country_code = 'CI'") {
			out = append(out, string(raw))
		}
	}
	require.GreaterOrEqual(t, len(out), 2)
	return out
}

// currentMergeStatements returns, for each pack key, the merge statement of the newest migration that has
// one: what the stored pack must equal.
func currentMergeStatements(t *testing.T) map[string]string {
	t.Helper()
	stmts := map[string]string{}
	for _, text := range rulesMigrationTexts(t) {
		for _, k := range mergeKeys {
			if st, ok := mergeStatementIn(text, k); ok {
				stmts[k] = st
			}
		}
	}
	for _, k := range mergeKeys {
		require.NotEmpty(t, stmts[k], "a migration merges tax."+k)
	}
	return stmts
}

// withLiteral swaps the dollar-quoted JSON literal of a merge statement.
func withLiteral(t *testing.T, stmt, key string, v any) string {
	t.Helper()
	re := regexp.MustCompile(`(?s)\$` + key + `\$.*\$` + key + `\$`)
	require.True(t, re.MatchString(stmt), key)
	b, err := json.Marshal(v)
	require.NoError(t, err)
	return re.ReplaceAllLiteralString(stmt, "$"+key+"$"+string(b)+"$"+key+"$")
}

func ciTax(t *testing.T, pool *pgxpool.Pool) map[string]json.RawMessage {
	t.Helper()
	var raw []byte
	require.NoError(t, pool.QueryRow(context.Background(),
		`SELECT config->'tax' FROM config.country_profiles WHERE scope_level='country' AND country_code='CI'`).Scan(&raw))
	var out map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(raw, &out))
	return out
}

func idsOf(t *testing.T, raw json.RawMessage, field string) []string {
	t.Helper()
	var items []map[string]any
	require.NoError(t, json.Unmarshal(raw, &items))
	out := make([]string, len(items))
	for i, it := range items {
		out[i], _ = it[field].(string)
	}
	return out
}

func TestRulesCatalogMergeSQL_AppendsAndUpserts_Integration(t *testing.T) {
	pool, closeFn := fiscalTestPool(t)
	defer closeFn()
	ctx := context.Background()

	stmts := currentMergeStatements(t)

	before := ciTax(t, pool)
	catalogBefore := idsOf(t, before["rules_catalog"], "id")
	require.NotEmpty(t, catalogBefore)

	// 1. Re-running the newest statement of each key is a no-op (the seeded pack equals them).
	for _, k := range mergeKeys {
		_, err := pool.Exec(ctx, stmts[k])
		require.NoError(t, err, k)
	}
	afterSame := ciTax(t, pool)
	for _, k := range mergeKeys {
		assert.JSONEq(t, string(before[k]), string(afterSame[k]), "re-running %s changes nothing", k)
	}

	// 2. A later rule change: a new entry superseding TVHA v2, a re-resolved 2026 snapshot plus a new 2028
	// one, and a new legal reference with a new context source.
	newEntry := json.RawMessage(`{"id":"ci.rate.tvha.v3","rule_key":"rate.tvha","applies_to":{"taxpayer_types":["individual"],"applies_when":"where_applicable"},
		"value":{"rate_bps":15,"base":"market_value"},"effective_from_fiscal_year":2028,"effective_to_fiscal_year":null,"version":3,
		"supersedes":"ci.rate.tvha.v2","source":"a later annex","verification_status":"unverified","verified_by":null,"verified_at":null,
		"recorded_at":"2027-06-01T00:00:00Z"}`)
	// The statement also carries an entry that already exists but with DIFFERENT content: it must be ignored,
	// never overwritten (entries are immutable).
	var existing []map[string]any
	require.NoError(t, json.Unmarshal(before["rules_catalog"], &existing))
	tampered := existing[0]
	originalFirst, _ := json.Marshal(tampered)
	tampered["source"] = "TAMPERED"
	catalogSupply := []any{tampered, newEntry}

	var sets []map[string]any
	require.NoError(t, json.Unmarshal(before["rule_sets"], &sets))
	var rs2026 map[string]any
	for _, s := range sets {
		if s["id"] == "ci-2026" {
			rs2026 = s
		}
	}
	require.NotNil(t, rs2026)
	rs2026["source"] = "re-resolved after the new entry"
	rs2028 := map[string]any{"id": "ci-2028", "fiscal_year": 2028}
	setsSupply := []any{rs2026, rs2028}

	contextSupply := map[string]any{
		"legal_references": []any{
			map[string]any{"ref": "1", "citation": "TAMPERED, same ref"},
			map[string]any{"ref": "7", "citation": "a new reference"},
		},
		"source": "new context source",
	}

	run := func() {
		_, err := pool.Exec(ctx, withLiteral(t, stmts["rules_catalog"], "rules_catalog", catalogSupply))
		require.NoError(t, err)
		_, err = pool.Exec(ctx, withLiteral(t, stmts["rules_context"], "rules_context", contextSupply))
		require.NoError(t, err)
		_, err = pool.Exec(ctx, withLiteral(t, stmts["rule_sets"], "rule_sets", setsSupply))
		require.NoError(t, err)
	}
	run()
	first := ciTax(t, pool)

	// Catalog: old entries unchanged and in order, the new one appended, the tampered duplicate ignored.
	assert.Equal(t, append(append([]string{}, catalogBefore...), "ci.rate.tvha.v3"), idsOf(t, first["rules_catalog"], "id"))
	var after []map[string]any
	require.NoError(t, json.Unmarshal(first["rules_catalog"], &after))
	gotFirst, _ := json.Marshal(after[0])
	assert.JSONEq(t, string(originalFirst), string(gotFirst), "an existing entry is never modified")
	for i := range existing {
		a, _ := json.Marshal(existing[i])
		if i == 0 {
			a = originalFirst
		}
		b, _ := json.Marshal(after[i])
		assert.JSONEq(t, string(a), string(b), "entry %d unchanged", i)
	}
	assert.Equal(t, "a later annex", after[len(after)-1]["source"])

	// Rule sets: 2026 replaced in place, 2025 and 2027 untouched, 2028 appended, order kept.
	gotSets := idsOf(t, first["rule_sets"], "id")
	assert.Equal(t, []string{"ci-2025", "ci-2026", "ci-2027", "ci-2028"}, gotSets)
	var setsAfter []map[string]any
	require.NoError(t, json.Unmarshal(first["rule_sets"], &setsAfter))
	assert.Equal(t, "re-resolved after the new entry", setsAfter[1]["source"])
	for _, i := range []int{0, 2} {
		a, _ := json.Marshal(sets[i])
		b, _ := json.Marshal(setsAfter[i])
		assert.JSONEq(t, string(a), string(b), "year %v untouched", sets[i]["id"])
	}

	// Context: references appended by ref (the same ref is kept as stored), supplied keys replaced,
	// keys not supplied (internal targets and defaults) kept.
	var ctxAfter map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(first["rules_context"], &ctxAfter))
	var ctxBefore map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(before["rules_context"], &ctxBefore))
	refs := idsOf(t, ctxAfter["legal_references"], "ref")
	assert.Equal(t, []string{"1", "2", "3", "4", "5", "6", "7"}, refs)
	var refItems []map[string]any
	require.NoError(t, json.Unmarshal(ctxAfter["legal_references"], &refItems))
	assert.NotContains(t, refItems[0]["citation"], "TAMPERED")
	assert.JSONEq(t, string(ctxBefore["internal_targets"]), string(ctxAfter["internal_targets"]))
	assert.JSONEq(t, string(ctxBefore["internal_defaults"]), string(ctxAfter["internal_defaults"]))
	assert.JSONEq(t, `"new context source"`, string(ctxAfter["source"]))

	// Everything else in the pack is untouched.
	assert.JSONEq(t, string(before["tax_rates"]), string(first["tax_rates"]))

	// 3. Idempotent: the same merge again changes nothing.
	run()
	second := ciTax(t, pool)
	for _, k := range mergeKeys {
		assert.JSONEq(t, string(first[k]), string(second[k]), "second run of %s is a no-op", k)
	}
}

// The merge also creates what is missing: a pack with no catalog, context or rule sets yet.
func TestRulesCatalogMergeSQL_CreatesMissingKeys_Integration(t *testing.T) {
	pool, closeFn := fiscalTestPool(t)
	defer closeFn()
	ctx := context.Background()
	_, err := pool.Exec(ctx, `UPDATE config.country_profiles SET config = jsonb_set(config, '{tax}', (config->'tax') - 'rules_catalog' - 'rules_context' - 'rule_sets') WHERE scope_level='country' AND country_code='CI'`)
	require.NoError(t, err)
	stripped := ciTax(t, pool)
	require.NotContains(t, stripped, "rules_catalog")

	// Replaying every rules migration in order rebuilds the pack.
	for _, text := range rulesMigrationTexts(t) {
		for _, k := range mergeKeys {
			if st, ok := mergeStatementIn(text, k); ok {
				_, err := pool.Exec(ctx, st)
				require.NoError(t, err, k)
			}
		}
	}
	created := ciTax(t, pool)
	// The result is the reference pack: same catalog, same rule sets, same authority.
	raw, err := os.ReadFile("../../../../../configs/reference/country_profiles.json")
	require.NoError(t, err)
	ref, err := countrypack.Load(raw, "CI")
	require.NoError(t, err)
	wantIDs := make([]string, 0, len(ref.Catalog))
	for _, e := range ref.Catalog {
		wantIDs = append(wantIDs, e.ID)
	}
	assert.Equal(t, wantIDs, idsOf(t, created["rules_catalog"], "id"))
	wantSets, err := json.Marshal(ref.RuleSets)
	require.NoError(t, err)
	assert.JSONEq(t, string(wantSets), string(created["rule_sets"]), "replaying the migrations gives the pack's rule sets")
	assert.Equal(t, []string{"ci-2025", "ci-2026", "ci-2027"}, idsOf(t, created["rule_sets"], "id"))
	assert.JSONEq(t, string(stripped["tax_rates"]), string(created["tax_rates"]))
	var createdSets []map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(created["rule_sets"], &createdSets))
	for _, rs := range createdSets {
		assert.Contains(t, rs, "taxpayer_categories", "the newest snapshots win")
	}
	var createdCtx map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(created["rules_context"], &createdCtx))
	assert.Len(t, idsOf(t, createdCtx["legal_references"], "ref"), 6)
}
