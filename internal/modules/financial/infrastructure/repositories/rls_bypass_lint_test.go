package repositories

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestNoBareRDBWithContext is a STATIC ANALYSIS test that fails the build if
// any repository in this directory uses `r.db.WithContext(ctx)` outside the
// two documented intentional-bypass files.
//
// Background: the bare pattern bypasses TenantContextMiddleware's per-request
// transaction (SET ROLE app_user + set_config app.current_tenant_id). The
// resulting queries connect as maagi_app (NOINHERIT in prod) and fail with
// `permission denied for schema financial`. In dev the same query silently
// succeeds because dev's maagi_app role state has drifted to rolinherit=true
// despite migration 20260312000005 which is supposed to set NOINHERIT — so
// dev inherits app_user's grants transitively. See the dev/prod divergence
// note in docs/implementation/security/dynamic-credentials/.
//
// All RLS-protected queries MUST use `database.GetDB(ctx, r.db).WithContext(ctx)`
// instead, which picks up the request's transaction when present and falls
// back to the bare DB when not (e.g., from a background worker that has its
// own context-setting wrapper).
//
// If you legitimately need the bare pattern (e.g., a global catalog table with
// no tenant_id, or a cross-tenant worker), add the file to allowedBypassFiles
// below WITH A COMMENT in the source file explaining why.
func TestNoBareRDBWithContext(t *testing.T) {
	// Files that MAY use the bare pattern. Each must justify itself in source.
	allowedBypassFiles := map[string]string{
		"bank_catalog_repo.go":                   "global catalog, no tenant_id, RLS not applicable",
		"recurring_expense_schedule_repository.go": "GetDueForGeneration runs cross-tenant from a worker",
	}

	// Pattern: any occurrence of `r.db.WithContext(` (the variable name "r" is
	// the standard receiver in this package).
	barePattern := regexp.MustCompile(`r\.db\.WithContext\s*\(`)

	// This test file's own source contains the pattern as a string literal — skip itself.
	thisFile := "rls_bypass_lint_test.go"

	type violation struct {
		file string
		line int
		text string
	}
	var violations []violation

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read repository directory: %v", err)
	}

	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") {
			continue
		}
		if strings.HasSuffix(name, "_test.go") {
			// Test files may legitimately use the pattern for fixture setup.
			continue
		}
		if name == thisFile {
			continue
		}

		path := filepath.Join(".", name)
		contentBytes, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		content := string(contentBytes)

		for lineNum, line := range strings.Split(content, "\n") {
			if barePattern.MatchString(line) {
				_, allowed := allowedBypassFiles[name]
				if !allowed {
					violations = append(violations, violation{
						file: name,
						line: lineNum + 1,
						text: strings.TrimSpace(line),
					})
				}
			}
		}
	}

	if len(violations) > 0 {
		var msg strings.Builder
		msg.WriteString(fmt.Sprintf("\n\nFound %d RLS-bypass regression(s) in financial repositories.\n\n", len(violations)))
		msg.WriteString("These queries use the bare DB connection instead of database.GetDB(ctx, r.db),\n")
		msg.WriteString("which bypasses the request's SET ROLE app_user transaction. The query will\n")
		msg.WriteString("silently work in dev (where maagi_app inherits app_user privileges) but\n")
		msg.WriteString("fail in production with `permission denied for schema financial`.\n\n")
		msg.WriteString("Fix: replace `r.db.WithContext(ctx)` with `database.GetDB(ctx, r.db).WithContext(ctx)`\n")
		msg.WriteString("See an existing repo (e.g. renter_account_repository.go) for the pattern.\n\n")
		msg.WriteString("Violations:\n")
		for _, v := range violations {
			msg.WriteString(fmt.Sprintf("  %s:%d  %s\n", v.file, v.line, v.text))
		}
		msg.WriteString("\nIf a file LEGITIMATELY bypasses RLS (e.g. global catalog), add it to\n")
		msg.WriteString("allowedBypassFiles in this test with a justification comment in the source file.\n")
		t.Fatal(msg.String())
	}
}
