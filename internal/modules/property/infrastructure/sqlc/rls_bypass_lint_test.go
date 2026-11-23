package propertysqlc

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestNoDirectPropertyDBNew is a STATIC ANALYSIS test that fails the build if any Go
// source outside this package's NewQuerier helper calls the generated
// propertydb.New(...) constructor directly.
//
// Background (mirrors user/auth/financial rls_bypass_lint_test.go): the generated
// property querier speaks pgx and carries NO tenant isolation of its own — isolation
// comes entirely from the transaction it is bound to. NewQuerier (querier.go) is
// the ONLY sanctioned entrypoint: it takes a pgx.Tx that MUST be produced by
// database.InTenantTx / RunInTenantTx (which apply SET LOCAL ROLE +
// app.current_tenant_id so the generated queries run under the same RLS — all
// property tables are FORCE ROW LEVEL SECURITY — the GORM path enforced) or
// database.RunInSystemTx for the SECURITY DEFINER cross-tenant lookups. Calling
// propertydb.New on a bare pool/connection would obtain a querier that escapes RLS.
//
// Allowed occurrences:
//   - querier.go (this package) — the sanctioned NewQuerier wrapper.
//   - the generated gen/ package — it DEFINES New and its own WithTx.
func TestNoDirectPropertyDBNew(t *testing.T) {
	root := repoRoot(t)

	pattern := regexp.MustCompile(`propertydb\s*\.\s*New\s*\(`)

	genDir := filepath.Join(root, "internal", "modules", "property", "infrastructure", "sqlc", "gen")
	sanctioned := filepath.Join(root, "internal", "modules", "property", "infrastructure", "sqlc", "querier.go")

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
		fmt.Fprintf(&msg, "\n\nFound %d direct propertydb.New(...) call(s) outside the sanctioned NewQuerier.\n\n", len(violations))
		msg.WriteString("The generated property querier carries no tenant isolation on its own — it\n")
		msg.WriteString("relies entirely on the tx it is bound to. Obtain it ONLY via\n")
		msg.WriteString("propertysqlc.NewQuerier(tx), passing a tx from database.InTenantTx or\n")
		msg.WriteString("database.RunInTenantTx (which apply SET LOCAL ROLE + app.current_tenant_id),\n")
		msg.WriteString("or database.RunInSystemTx for the SECURITY DEFINER cross-tenant lookups.\n")
		msg.WriteString("A querier bound to a bare pool/conn escapes RLS.\n\n")
		msg.WriteString("Violations:\n")
		for _, v := range violations {
			fmt.Fprintf(&msg, "  %s:%d  %s\n", v.file, v.line, v.text)
		}
		t.Fatal(msg.String())
	}
}

// repoRoot walks up from the test's working directory to the module root (the
// directory containing go.mod).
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
