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

// naive_timestamp_migration_test.go — a RATCHET guardrail against UTC drift.
//
// MAAGI stores every instant in UTC and presents it in the user's timezone
// (docs/api/API_GUIDELINES.md §Dates & Timezones). The measured drift is a set of
// columns declared as naive `TIMESTAMP` (`timestamp without time zone`) by
// hand-written migrations instead of `TIMESTAMPTZ` — see the audit at
// docs/proposals/architecture/utc-date-handling-audit.md.
//
// This guard fails the build if a NEW migration introduces a bare `TIMESTAMP`
// column. The existing offenders are grandfathered in
// naive_timestamp_migration_baseline.txt; because migrations are append-only and
// immutable, that list is stable. Per-module conversion PRs add
// `ALTER ... TYPE timestamptz` migrations, which use TIMESTAMPTZ and so never
// enter this list. It uses the same ratchet shape as the file-size/coupling
// baselines and runs in the unit lane (no database required).

// bareTimestamp matches a `TIMESTAMP` token that is NOT `TIMESTAMPTZ` and NOT the
// spelled-out `TIMESTAMP WITH TIME ZONE` form. Both timezone-aware spellings are
// stripped from the line before this is applied, so any remaining match is a
// genuine naive-timestamp declaration.
var bareTimestamp = regexp.MustCompile(`(?i)\bTIMESTAMP\b`)

func TestMigrationsUseTimestamptz(t *testing.T) {
	root := repoRoot(t)
	migDir := filepath.Join(root, "internal", "infrastructure", "database", "migrations")
	baselinePath := filepath.Join(root, "internal", "architecture", "naive_timestamp_migration_baseline.txt")
	baseline := readNameSet(t, baselinePath)

	entries, err := os.ReadDir(migDir)
	if err != nil {
		t.Fatalf("read migrations dir: %v", err)
	}

	seen := map[string]bool{}
	var violations []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		// The generated baseline snapshot (post-cutover) is a pg_dump of the whole
		// accepted schema — it faithfully renders the grandfathered naive columns as
		// `timestamp without time zone`, which is history, not a NEW hand-written
		// migration. The ratchet guards new migrations, so skip the baseline (and the
		// archived pre-baseline migrations are under archive/, already excluded by the
		// non-recursive read above).
		if strings.HasSuffix(e.Name(), "_baseline_schema.sql") {
			continue
		}
		if !fileHasBareTimestamp(t, filepath.Join(migDir, e.Name())) {
			continue
		}
		if baseline[e.Name()] {
			seen[e.Name()] = true
			continue
		}
		violations = append(violations, fmt.Sprintf(
			"%s declares a column as bare TIMESTAMP — use TIMESTAMPTZ (dates are stored in UTC; see docs/api/API_GUIDELINES.md §Dates & Timezones)", e.Name()))
	}

	// Grandfathered entries that no longer contain a bare TIMESTAMP (e.g. a file
	// was removed/renamed) should be dropped so the ratchet tightens — mirrors the
	// file-size/GORM baseline stale-entry rule.
	var stale []string
	for name := range baseline {
		if !seen[name] {
			stale = append(stale, fmt.Sprintf("%s (no longer has a bare TIMESTAMP — remove it from the baseline)", name))
		}
	}

	sort.Strings(violations)
	sort.Strings(stale)
	if len(violations) > 0 {
		t.Errorf("new naive-timestamp migration(s):\n  %s", strings.Join(violations, "\n  "))
	}
	if len(stale) > 0 {
		t.Errorf("naive_timestamp_migration_baseline.txt has entries to tighten:\n  %s", strings.Join(stale, "\n  "))
	}
}

// fileHasBareTimestamp reports whether any non-comment line declares a naive
// TIMESTAMP. Timezone-aware spellings (TIMESTAMPTZ and TIMESTAMP WITH TIME ZONE)
// are removed first so they never count.
func fileHasBareTimestamp(t *testing.T, path string) bool {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open migration %s: %v", path, err)
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	stripTZ := strings.NewReplacer(
		"timestamptz", "",
		"timestamp with time zone", "",
	)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "--") {
			continue
		}
		if bareTimestamp.MatchString(stripTZ.Replace(strings.ToLower(line))) {
			return true
		}
	}
	return false
}

func readNameSet(t *testing.T, path string) map[string]bool {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("read baseline: %v", err)
	}
	defer f.Close()
	out := map[string]bool{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out[line] = true
	}
	return out
}
