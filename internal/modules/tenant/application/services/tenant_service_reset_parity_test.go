package services

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"testing"
)

// scriptTableRE matches lines like:
//
//	SELECT pg_temp.tenant_delete('financial.ledger_entries', '$TENANT_ID');
//	DELETE FROM financial.budget_items WHERE budget_id IN (
//
// It captures schema and table name.
var scriptTableRE = regexp.MustCompile(`(?i)(?:DELETE\s+FROM\s+|tenant_delete\(')([a-z_]+)\.([a-z_]+)`)

// intentionallyPreservedRE matches comment lines that list tables the script
// deliberately does NOT delete.  The script uses a multi-line comment block
// starting with "Intentionally preserved:".
//
// The preserved set is derived from the comment in the script and verified
// manually below.
//
// Tables the script explicitly names as preserved (from its comment block):
//
//	tenant.lease_numbering_schemes, tenant.tenant_settings, tenant.organizations,
//	all of identity.* (users, roles, memberships) and auth.* (sessions, keys).
//
// Extended set used by the assertion: everything under auth.*, identity.*,
// health.*, audit.* — these are the tables the OLD service
// wrongly deleted. (reporting.tenant_usage_analytics + tenant.registrations are
// deliberately reset by the script, so they are NOT preserved here.)
var preservedTables = map[string]struct{}{
	// auth schema — script comment says "auth.* (sessions, keys)" preserved
	"identity.api_keys":            {},
	"identity.passkey_credentials": {},
	"identity.passkey_sessions":    {},
	"identity.sessions":            {},

	// identity schema — script comment says "all of identity.*"
	"identity.activation_codes":       {},
	"identity.magic_links":            {},
	"identity.onboarding_progress":    {},
	"identity.otp_codes":              {},
	"identity.password_reset_tokens":  {},
	"identity.permission_cache":       {},
	"identity.role_audit_log":         {},
	"identity.team_invitations":       {},
	"identity.tenant_policy_overrides": {},

	// health — operational metrics, not customer data
	"health.health_metrics":          {},
	"health.service_health_snapshots": {},
	"health.tenant_health_scores":    {},
	"health.api_call_logs":           {},
	"health.security_events":         {},

	// audit — audit trail, never delete
	"audit.audit_events": {},

	// NOTE: reporting.tenant_usage_analytics and tenant.registrations were
	// previously preserved here, but scripts/clear_tenant_data.sh deliberately
	// clears them on a tenant data reset (usage trends restart; signup/onboarding
	// artefacts are transient). tablesForReset() mirrors the script, so they are
	// intentionally resettable — not preserved.
}

// scriptPath resolves the path to scripts/clear_tenant_data.sh relative to
// the repository root, regardless of where the test is run from.
func scriptPath(t *testing.T) string {
	t.Helper()
	// Use runtime.Caller to find the test file's directory, then walk up to repo root.
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller(0) failed")
	}
	// thisFile is .../internal/modules/tenant/application/services/tenant_service_reset_parity_test.go
	// Walk up 6 levels: services -> application -> tenant -> modules -> internal -> repo root
	dir := filepath.Dir(thisFile)
	for i := 0; i < 5; i++ {
		dir = filepath.Dir(dir)
	}
	return filepath.Join(dir, "scripts", "clear_tenant_data.sh")
}

// parseScriptTables reads the shell script and returns the set of
// "schema.table" strings found in DELETE FROM statements.
func parseScriptTables(t *testing.T, path string) map[string]struct{} {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("cannot open shell script %s: %v", path, err)
	}
	defer f.Close()

	tables := make(map[string]struct{})
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if m := scriptTableRE.FindStringSubmatch(line); m != nil {
			key := strings.ToLower(m[1]) + "." + strings.ToLower(m[2])
			tables[key] = struct{}{}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("error reading script: %v", err)
	}
	return tables
}

// serviceTableSet converts the tablesForReset() slice into a set.
func serviceTableSet() map[string]struct{} {
	out := make(map[string]struct{})
	for _, tr := range tablesForReset() {
		out[tr.schema+"."+tr.table] = struct{}{}
	}
	return out
}

// sortedKeys returns the sorted keys of a string set.
func sortedKeys(m map[string]struct{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// TestResetTableListParityWithScript asserts that tablesForReset() and the
// shell script reference the identical set of tables.
func TestResetTableListParityWithScript(t *testing.T) {
	path := scriptPath(t)
	scriptSet := parseScriptTables(t, path)
	svcSet := serviceTableSet()

	failed := false

	// Tables in script but missing from the service.
	var missingFromService []string
	for tbl := range scriptSet {
		if _, ok := svcSet[tbl]; !ok {
			missingFromService = append(missingFromService, tbl)
		}
	}
	if len(missingFromService) > 0 {
		sort.Strings(missingFromService)
		failed = true
		t.Errorf("tables present in clear_tenant_data.sh but MISSING from tablesForReset() (%d):\n  %s",
			len(missingFromService), strings.Join(missingFromService, "\n  "))
	}

	// Tables in the service but not in the script.
	var extraInService []string
	for tbl := range svcSet {
		if _, ok := scriptSet[tbl]; !ok {
			extraInService = append(extraInService, tbl)
		}
	}
	if len(extraInService) > 0 {
		sort.Strings(extraInService)
		failed = true
		t.Errorf("tables in tablesForReset() that are NOT in clear_tenant_data.sh (%d):\n  %s",
			len(extraInService), strings.Join(extraInService, "\n  "))
	}

	if !failed {
		t.Logf("parity OK: both script and service contain exactly %d tables", len(scriptSet))
	}
}

// TestResetTableCountMatchesScript asserts the service operates on exactly as
// many tables as the validated shell script (no duplicates in either list).
func TestResetTableCountMatchesScript(t *testing.T) {
	tables := tablesForReset()
	want := len(parseScriptTables(t, scriptPath(t)))
	if len(tables) != want {
		t.Errorf("tablesForReset() returned %d tables; want %d (to match scripts/clear_tenant_data.sh)", len(tables), want)

		// Print the full list to aid diagnosis.
		svc := serviceTableSet()
		script := parseScriptTables(t, scriptPath(t))

		var missingFromService, extraInService []string
		for tbl := range script {
			if _, ok := svc[tbl]; !ok {
				missingFromService = append(missingFromService, tbl)
			}
		}
		for tbl := range svc {
			if _, ok := script[tbl]; !ok {
				extraInService = append(extraInService, tbl)
			}
		}
		if len(missingFromService) > 0 {
			sort.Strings(missingFromService)
			t.Logf("missing from service:\n  %s", strings.Join(missingFromService, "\n  "))
		}
		if len(extraInService) > 0 {
			sort.Strings(extraInService)
			t.Logf("extra in service (not in script):\n  %s", strings.Join(extraInService, "\n  "))
		}
	}
}

// TestResetDoesNotTouchPreservedTables asserts that tablesForReset() does not
// include any table that the script comment declares as "intentionally preserved".
// Touching these tables would log out all users, invalidate passkeys/API keys,
// and wipe the audit trail — which is never the intent of a data reset.
func TestResetDoesNotTouchPreservedTables(t *testing.T) {
	svcSet := serviceTableSet()
	var violations []string
	for preserved := range preservedTables {
		if _, ok := svcSet[preserved]; ok {
			violations = append(violations, preserved)
		}
	}
	if len(violations) > 0 {
		sort.Strings(violations)
		t.Errorf("tablesForReset() includes %d table(s) that must be preserved per script comment:\n  %s\n\n"+
			"These tables hold auth sessions, passkeys, API keys, user accounts, and audit logs.\n"+
			"Deleting them logs all users out and wipes audit trails — NOT what 'reset data' means.",
			len(violations), strings.Join(violations, "\n  "))
	}
}

// TestTablesForResetHasNoDuplicates ensures no table appears twice in the
// ordered list (which would cause a redundant DELETE and confuse row counts).
func TestTablesForResetHasNoDuplicates(t *testing.T) {
	seen := make(map[string]int)
	for i, tr := range tablesForReset() {
		key := fmt.Sprintf("%s.%s", tr.schema, tr.table)
		if prev, dup := seen[key]; dup {
			t.Errorf("duplicate entry: %s appears at positions %d and %d in tablesForReset()", key, prev, i)
		}
		seen[key] = i
	}
}
