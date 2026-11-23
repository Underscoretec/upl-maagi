package architecture_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// cross_module_coupling_test.go — a RATCHET guardrail for module boundaries.
//
// A healthy modular monolith interacts across modules through PUBLISHED EVENTS
// and CONSUMER-DEFINED PORTS satisfied by adapters — not by reaching into
// another module's `domain` package. This guardrail tracks every non-test file
// under internal/modules/<A> that imports internal/modules/<B>/domain (A != B)
// and forces that set to only ever SHRINK. It is the "coupling can no longer get
// worse" guarantee from the re-org counter-proposal (§3.A) and implementation
// plan (WS B), and it reuses the exact shape of the GORM ratchet
// (gorm_infra_exit_test.go) the team has already run to completion.
//
// Rule: the set of non-test .go files that import another module's `domain`
// package must EXACTLY equal the checked-in baseline (cross_module_baseline.txt).
//   - An importer NOT in the baseline → NEW violation (fail): express the
//     cross-module read as a consumer-defined port + adapter (or subscribe to
//     the provider's events), don't import its domain.
//   - A baseline entry that no longer imports another module's domain → migrated
//     (fail): remove it from the baseline so the ratchet tightens.
//
// SANCTIONED edges (never counted): a file under `/infrastructure/adapters/`
// (adapters legitimately wrap another module — that's the hexagonal boundary),
// and imports of another module's `/events` package (published event types).
//
// Scope note: only `domain` targets are ratcheted (the hardest, most brittle
// coupling). Cross-module `application`/`infrastructure` imports are a separate,
// later concern (WS F) and are intentionally not gated here yet.
var crossModuleDomainImport = regexp.MustCompile(`^maagi/internal/modules/([a-z_]+)/domain(?:/|$)`)

const modulesRel = "internal/modules"

func TestCrossModuleCouplingOnlyShrinks(t *testing.T) {
	root := repoRoot(t)

	baseline := readCouplingBaseline(t, filepath.Join(root, "internal", "architecture", "cross_module_baseline.txt"))
	current := scanCrossModuleDomainImporters(t, root)

	var added []string
	for f := range current {
		if !baseline[f] {
			added = append(added, f)
		}
	}
	var stale []string
	for f := range baseline {
		if !current[f] {
			stale = append(stale, f)
		}
	}
	sort.Strings(added)
	sort.Strings(stale)

	if len(added) > 0 {
		t.Errorf(`%d file(s) import another module's domain package but are NOT in the coupling baseline.
Do not add new cross-module domain coupling — define a consumer-owned port
(application/interfaces) satisfied by an adapter (infrastructure/adapters), or
subscribe to the provider's events. See docs/proposals/architecture/re-org/
codebase-reorganization-counter-proposal.md §3.A.
New cross-module domain importers:
  %s`, len(added), strings.Join(added, "\n  "))
	}
	if len(stale) > 0 {
		t.Errorf(`%d baseline entr(y/ies) no longer import another module's domain — the ratchet must tighten.
Remove these lines from internal/architecture/cross_module_baseline.txt so the
burn-down stays honest:
  %s`, len(stale), strings.Join(stale, "\n  "))
	}
}

func readCouplingBaseline(t *testing.T, path string) map[string]bool {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read coupling baseline: %v", err)
	}
	set := map[string]bool{}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		set[filepath.ToSlash(line)] = true
	}
	return set
}

// scanCrossModuleDomainImporters returns repo-relative paths of non-test .go
// files under internal/modules/<A> that import internal/modules/<B>/domain for
// B != A. Adapter files and /events imports are exempt (sanctioned edges).
func scanCrossModuleDomainImporters(t *testing.T, root string) map[string]bool {
	t.Helper()
	found := map[string]bool{}
	fset := token.NewFileSet()
	base := filepath.Join(root, modulesRel)
	err := filepath.Walk(base, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		// Sanctioned: adapters are the designated cross-module wrapping seam.
		if strings.Contains(filepath.ToSlash(path), "/infrastructure/adapters/") {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		relSlash := filepath.ToSlash(rel)
		// Owning module of this file: internal/modules/<owner>/...
		parts := strings.Split(relSlash, "/")
		if len(parts) < 3 {
			return nil
		}
		owner := parts[2]

		f, perr := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if perr != nil {
			t.Fatalf("parse %s: %v", path, perr)
		}
		for _, imp := range f.Imports {
			p := strings.Trim(imp.Path.Value, `"`)
			m := crossModuleDomainImport.FindStringSubmatch(p)
			if m == nil {
				continue
			}
			if m[1] == owner {
				continue // same module — fine
			}
			found[relSlash] = true
			break
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", base, err)
	}
	return found
}
