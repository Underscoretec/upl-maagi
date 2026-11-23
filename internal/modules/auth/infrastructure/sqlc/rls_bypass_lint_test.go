package authsqlc

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestNoDirectAuthDBNew is a STATIC ANALYSIS test that fails the build if any Go
// source outside this package's NewQuerier helper calls the generated
// authdb.New(...) constructor directly.
//
// Background (mirrors user/financial rls_bypass_lint_test.go): the generated auth
// querier speaks pgx and carries NO isolation of its own — it relies entirely on
// the transaction it is bound to. NewQuerier (querier.go) is the ONLY sanctioned
// entrypoint: it takes a pgx.Tx that MUST be produced by database.RunInSuperTx,
// which runs on the superuser pool and issues neither SET ROLE nor a tenant GUC
// so it bypasses RLS exactly like the retired GORM SuperDB connection. The
// auth-owned lookups are pre-auth/pre-tenant, so this bypass is intentional.
// Calling authdb.New on any other handle would obtain a querier with unclear
// isolation semantics.
//
// Allowed occurrences:
//   - querier.go (this package) — the sanctioned NewQuerier wrapper.
//   - the generated gen/ package — it DEFINES New and its own WithTx.
func TestNoDirectAuthDBNew(t *testing.T) {
	root := repoRoot(t)

	pattern := regexp.MustCompile(`authdb\s*\.\s*New\s*\(`)

	genDir := filepath.Join(root, "internal", "modules", "auth", "infrastructure", "sqlc", "gen")
	sanctioned := filepath.Join(root, "internal", "modules", "auth", "infrastructure", "sqlc", "querier.go")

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
		fmt.Fprintf(&msg, "\n\nFound %d direct authdb.New(...) call(s) outside the sanctioned NewQuerier.\n\n", len(violations))
		msg.WriteString("The generated auth querier carries no isolation on its own — it relies\n")
		msg.WriteString("entirely on the tx it is bound to. Obtain it ONLY via authsqlc.NewQuerier(tx),\n")
		msg.WriteString("passing a tx from database.RunInSuperTx (superuser pool, bypasses RLS —\n")
		msg.WriteString("the auth-owned lookups are pre-auth/pre-tenant).\n\n")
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
