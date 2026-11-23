package architecture_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
)

// persistence_abstraction_test.go — a RATCHET guardrail enforcing that the
// application layer stays free of persistence-driver imports, so the underlying
// technology (GORM today, pgx/sqlc going forward) can be swapped by supplying a
// different persistence.TxManager + repository implementations rather than
// rewriting service code.
//
// Rule: no file under any `.../application/...` path may import a database driver
// (gorm.io/gorm or github.com/jackc/pgx). Instead, application services depend on
// persistence.TxManager (internal/shared/application/persistence) + ctx-only
// repository interfaces; the driver lives only in infrastructure.
//
// The codebase started with 78 pre-existing violators and was retrofitted off
// the driver one unit at a time via a shrinking checked-in baseline. The baseline
// has now reached ZERO — every application-layer file is driver-free — so the
// ratchet is fully closed: this test now asserts the empty set directly (the
// baseline file has been deleted). Any application-layer file that imports a
// persistence driver fails the build.
var driverImportPrefixes = []string{
	"gorm.io/gorm",
	"github.com/jackc/pgx",
}

func TestApplicationLayerHasNoPersistenceDriverImports(t *testing.T) {
	root := repoRoot(t)
	current := scanApplicationDriverImporters(t, root)

	offenders := make([]string, 0, len(current))
	for f := range current {
		offenders = append(offenders, f)
	}
	sort.Strings(offenders)

	if len(offenders) > 0 {
		t.Errorf(`%d application-layer file(s) import a persistence driver (gorm/pgx).
The application layer must not depend on a DB driver — use persistence.TxManager
(internal/shared/application/persistence) for the unit-of-work and ctx-only
repository interfaces (no *gorm.DB / pgx.Tx in signatures). See
docs/proposals/architecture/gorm-exit/persistence-abstraction-txmanager.md.
Offending files:
  %s`, len(offenders), strings.Join(offenders, "\n  "))
	}
}

// scanApplicationDriverImporters returns the set of repo-relative paths of
// non-test .go files under any `.../application/...` directory that import a
// persistence driver.
func scanApplicationDriverImporters(t *testing.T, root string) map[string]bool {
	t.Helper()
	found := map[string]bool{}
	roots := []string{
		filepath.Join(root, "internal", "modules"),
		filepath.Join(root, "internal", "shared", "application"),
	}
	fset := token.NewFileSet()
	for _, base := range roots {
		if _, err := os.Stat(base); err != nil {
			continue
		}
		err := filepath.Walk(base, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			rel, _ := filepath.Rel(root, path)
			rel = filepath.ToSlash(rel)
			// Only files that live under an application layer.
			if !strings.Contains(rel, "/application/") {
				return nil
			}
			f, perr := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
			if perr != nil {
				t.Fatalf("parse %s: %v", rel, perr)
			}
			for _, imp := range f.Imports {
				p := strings.Trim(imp.Path.Value, `"`)
				for _, pref := range driverImportPrefixes {
					if p == pref || strings.HasPrefix(p, pref+"/") {
						found[rel] = true
					}
				}
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", base, err)
		}
	}
	return found
}

// repoRoot walks up from this test file until it finds go.mod.
func repoRoot(t *testing.T) string {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	dir := filepath.Dir(thisFile)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("could not locate go.mod (repo root)")
		}
		dir = parent
	}
}
