package financialsqlc

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestNoDirectFinancialDBNew is a STATIC ANALYSIS test that fails the build if
// any Go source outside this package's NewQuerier helper calls the generated
// financialdb.New(...) constructor directly.
//
// Background (mirrors repositories/rls_bypass_lint_test.go): the generated
// financial querier speaks pgx and carries NO tenant isolation of its own —
// isolation comes entirely from the transaction it is bound to. NewQuerier
// (querier.go) is the ONLY sanctioned entrypoint: it takes a pgx.Tx that MUST be
// produced by database.RunInTenantTx / RunInSystemTx, which apply SET LOCAL ROLE
// + app.current_tenant_id so the generated queries run under the same RLS the
// GORM path enforces. Calling financialdb.New (or financialdb.Queries{}) on a
// bare pool/connection would obtain a querier that escapes RLS — a query issued
// on such a querier has no role assumed and no tenant context, which is exactly
// the fail-open hole the pilot's fenced-pool design exists to prevent.
//
// Allowed occurrences:
//   - querier.go (this package) — the sanctioned NewQuerier wrapper.
//   - the generated gen/ package — it DEFINES New and its own WithTx.
//
// If a new call site legitimately needs the constructor, it almost certainly
// belongs behind NewQuerier instead. Do not add exceptions lightly.
func TestNoDirectFinancialDBNew(t *testing.T) {
	root := repoRoot(t)

	// financialdb.New(  or  financialdb .New(  — the generated constructor,
	// referenced through the gen package's import alias (financialdb).
	pattern := regexp.MustCompile(`financialdb\s*\.\s*New\s*\(`)

	// Absolute paths that MAY reference the constructor.
	genDir := filepath.Join(root, "internal", "modules", "financial", "infrastructure", "sqlc", "gen")
	sanctioned := filepath.Join(root, "internal", "modules", "financial", "infrastructure", "sqlc", "querier.go")

	type violation struct {
		file string
		line int
		text string
	}
	var violations []violation

	walkErr := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			// Skip vendored / generated / non-source trees for speed and to avoid
			// false positives from the generator's own output.
			base := d.Name()
			if base == "node_modules" || base == ".git" || base == "vendor" || base == "_examples" {
				return filepath.SkipDir
			}
			if path == genDir {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		// This lint file contains the pattern as a regexp literal — skip itself.
		if strings.HasSuffix(path, "rls_bypass_lint_test.go") {
			return nil
		}
		if path == sanctioned {
			return nil
		}

		contentBytes, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		for i, line := range strings.Split(string(contentBytes), "\n") {
			if pattern.MatchString(line) {
				violations = append(violations, violation{
					file: strings.TrimPrefix(path, root+string(os.PathSeparator)),
					line: i + 1,
					text: strings.TrimSpace(line),
				})
			}
		}
		return nil
	})
	if walkErr != nil {
		t.Fatalf("walk repository: %v", walkErr)
	}

	if len(violations) > 0 {
		var msg strings.Builder
		msg.WriteString(fmt.Sprintf("\n\nFound %d direct financialdb.New(...) call(s) outside the sanctioned NewQuerier.\n\n", len(violations)))
		msg.WriteString("The generated financial querier carries no tenant isolation on its own — it\n")
		msg.WriteString("relies entirely on the tx it is bound to. Obtain it ONLY via\n")
		msg.WriteString("financialsqlc.NewQuerier(tx), passing a tx from database.RunInTenantTx or\n")
		msg.WriteString("database.RunInSystemTx (which apply SET LOCAL ROLE + app.current_tenant_id).\n")
		msg.WriteString("A querier bound to a bare pool/conn escapes RLS.\n\n")
		msg.WriteString("Violations:\n")
		for _, v := range violations {
			msg.WriteString(fmt.Sprintf("  %s:%d  %s\n", v.file, v.line, v.text))
		}
		t.Fatal(msg.String())
	}
}

// repoRoot walks up from the test's working directory to the module root
// (the directory containing go.mod).
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for {
		if _, statErr := os.Stat(filepath.Join(dir, "go.mod")); statErr == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("could not locate go.mod above %s", dir)
		}
		dir = parent
	}
}
