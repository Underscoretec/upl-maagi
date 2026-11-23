package architecture_test

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// migration_role_runnable_test.go — parity guardrail for the dev/prod role
// parity effort (docs/implementation/security/dev-prod-role-parity/PLAN.md).
//
// Phase 1 (migration 20260614231327) created `migration_role` and transferred
// ownership of the 21 application schemas to it. From that point on, staging and
// prod run Goose AS `migration_role` — a NOINHERIT / BYPASSRLS role that:
//   - OWNS the 21 application schemas (can freely DDL inside them),
//   - has only USAGE (NOT CREATE) on `public`,
//   - has CREATE on the database (the parity grant in PHASE5-RUNBOOK.md) so it
//     can create NEW, self-owned schemas,
//   - is NOT a superuser.
//
// Every migration ordered AFTER Phase 1 must therefore be runnable by
// `migration_role`. Two DDL patterns are not, and have bitten us in production:
//
//   - CREATE EXTENSION — superuser only. (The historical extensions all predate
//     Phase 1 and ran during the superuser bootstrap; none may appear after it.)
//   - Creating an object in `public` — `migration_role` has USAGE, not CREATE,
//     on `public`. This includes an UNQUALIFIED `CREATE TABLE` that falls
//     through to the `public` search_path. Concrete incident (2026-09):
//     20260817031729_river_schema.sql created `river_*` unqualified → they
//     landed in `public` → "permission denied for schema public" crash-looped
//     the staging API → Traefik dropped the /api router → login returned 405.
//
// Creating a NEW schema is fine (covered by the database-level CREATE grant) —
// just qualify objects with an owned schema, or `SET search_path` to one.
//
// This is a STATIC ratchet: it runs on every PR with no database, catching the
// "works in the superuser-bootstrapped dev/CI, fails only in staging/prod"
// class of bug BEFORE merge. A full runtime flip (running the whole historical
// chain as migration_role in dev/CI) is impossible because the early
// infrastructure migrations use superuser-only CREATE EXTENSION — so this static
// check is the parity enforcement.
const phaseOneParityVersion = "20260614231327"

// migrationRoleGrandfathered lists pre-guardrail migrations that violate the
// rules but are already applied everywhere. river_schema created its tables
// unqualified in `public`; 20260907022422 later relocated them to the `jobs`
// schema. Do NOT add to this list — new migrations must be migration_role-clean.
var migrationRoleGrandfathered = map[string]bool{
	"20260817031729_river_schema.sql": true,
}

var (
	reGooseUpMarker   = regexp.MustCompile(`(?m)^\s*--\s*\+goose\s+Up\b`)
	reGooseDownMarker = regexp.MustCompile(`(?m)^\s*--\s*\+goose\s+Down\b`)

	reCreateExtension = regexp.MustCompile(`(?i)\bcreate\s+extension\b`)
	// Object created directly in public: CREATE TABLE/SEQUENCE/VIEW/MATERIALIZED
	// VIEW/TYPE [IF NOT EXISTS] public.<name>
	reCreateInPublic = regexp.MustCompile(`(?i)\bcreate\s+(?:unlogged\s+)?(?:table|sequence|materialized\s+view|view|type)\s+(?:if\s+not\s+exists\s+)?public\.`)
	// Index built on a public table: CREATE [UNIQUE] INDEX [CONCURRENTLY]
	// [IF NOT EXISTS] [name] ON public.<table>
	reIndexInPublic = regexp.MustCompile(`(?i)\bcreate\s+(?:unique\s+)?index\s+(?:concurrently\s+)?(?:if\s+not\s+exists\s+)?[a-z0-9_$]*\s+on\s+public\.`)
	// Unqualified CREATE TABLE — the ident before "(" carries no schema prefix,
	// so it resolves via search_path (public unless set otherwise).
	reUnqualifiedCreateTable = regexp.MustCompile(`(?i)\bcreate\s+(?:unlogged\s+)?table\s+(?:if\s+not\s+exists\s+)?[a-z_][a-z0-9_$]*\s*\(`)
	// search_path assignment, capturing the value up to the statement end.
	reSearchPath = regexp.MustCompile(`(?i)\bset\s+(?:local\s+)?search_path\s*(?:=|to)\s*([^;]+)`)
)

func TestMigrationsAfterPhaseOneAreMigrationRoleRunnable(t *testing.T) {
	root := repoRoot(t)
	dir := filepath.Join(root, "internal", "infrastructure", "database", "migrations")

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read migrations dir: %v", err)
	}

	var violations []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".sql") {
			continue
		}
		// The generated baseline snapshot (migration-baseline cutover) is a pg_dump
		// of the whole accepted schema, run ONCE on a fresh env where the bootstrap
		// grants migration_role CREATE on public (per the cutover runbook) — the
		// harness proves it applies as migration_role. It faithfully reproduces
		// historical, already-live warts (e.g. public.requestor_type_enum created by
		// an old pre-Phase-1 migration), which is consolidated history, not a NEW
		// hand-written migration. Existing envs never run it (version-stamped). The
		// ratchet still enforces the rule on every post-baseline migration below.
		// (The 543 archived pre-baseline migrations live under archive/ and are
		// already excluded by the non-recursive read above.)
		if strings.HasSuffix(name, "_baseline_schema.sql") {
			continue
		}
		// Only migrations ordered AFTER Phase 1 run as migration_role; earlier
		// ones ran during the superuser bootstrap window.
		if migrationVersion(name) <= phaseOneParityVersion {
			continue
		}
		if migrationRoleGrandfathered[name] {
			continue
		}

		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		up := stripSQLLineComments(gooseUpSection(string(raw)))

		if reCreateExtension.MatchString(up) {
			violations = append(violations,
				name+": CREATE EXTENSION requires superuser; migration_role cannot run it (extensions must be created during the superuser bootstrap, before Phase 1)")
		}
		if reCreateInPublic.MatchString(up) || reIndexInPublic.MatchString(up) {
			violations = append(violations,
				name+": creates an object in schema public; migration_role has USAGE not CREATE on public — qualify it with an owned schema")
		}
		if reUnqualifiedCreateTable.MatchString(up) && !setsOwnedSearchPath(up) {
			violations = append(violations,
				name+": unqualified CREATE TABLE falls through to the public search_path; qualify it (owned_schema.table) or SET search_path to an owned schema first")
		}
	}
	sort.Strings(violations)

	if len(violations) > 0 {
		t.Errorf(`%d migration(s) ordered after Phase 1 (%s) are not runnable by migration_role.
Staging/prod run Goose as migration_role (owns the app schemas; USAGE-only on
public; no superuser). Fix the migration so it stays inside owned schemas — see
docs/implementation/security/dev-prod-role-parity/PHASE5-RUNBOOK.md
("Migration authoring rules"). Do NOT add to the grandfather list.
Violations:
  %s`, len(violations), phaseOneParityVersion, strings.Join(violations, "\n  "))
	}
}

// migrationVersion returns the leading timestamp of a Goose filename
// (everything before the first underscore), or the whole name if none.
func migrationVersion(name string) string {
	if i := strings.IndexByte(name, '_'); i > 0 {
		return name[:i]
	}
	return name
}

// gooseUpSection returns the text between "-- +goose Up" and "-- +goose Down"
// (or EOF). Falls back to the whole file if no Up marker is present.
func gooseUpSection(s string) string {
	up := reGooseUpMarker.FindStringIndex(s)
	if up == nil {
		return s
	}
	rest := s[up[1]:]
	if down := reGooseDownMarker.FindStringIndex(rest); down != nil {
		return rest[:down[0]]
	}
	return rest
}

// stripSQLLineComments removes "-- ..." line comments so keywords inside
// comments (e.g. a "-- Create extension" note) don't cause false positives.
func stripSQLLineComments(s string) string {
	var b strings.Builder
	for _, line := range strings.Split(s, "\n") {
		if i := strings.Index(line, "--"); i >= 0 {
			line = line[:i]
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}
	return b.String()
}

// setsOwnedSearchPath reports whether the migration sets search_path to at least
// one schema other than public/pg_catalog/pg_temp — in which case an unqualified
// CREATE TABLE resolves into an owned schema, not public.
func setsOwnedSearchPath(up string) bool {
	m := reSearchPath.FindStringSubmatch(up)
	if m == nil {
		return false
	}
	for _, part := range strings.Split(m[1], ",") {
		p := strings.ToLower(strings.Trim(strings.TrimSpace(part), `"'`))
		switch p {
		case "", "public", "pg_catalog", "pg_temp":
			// not an owned schema
		default:
			return true
		}
	}
	return false
}
