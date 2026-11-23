package architecture_test

import (
	"bufio"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// integration_coverage_test.go — guard against silently-excluded integration
// suites.
//
// Every package that contains a build-tagged integration test file
// (`//go:build integration` or the legacy `// +build integration`) MUST be
// listed in the Makefile's INTEGRATION_TEST_PACKAGES — otherwise `make
// test-integration` never runs it and the suite rots unnoticed (which is exactly
// how ~11 suites, including financial/integration_tests, ended up orphaned).
//
// A package may be omitted from the run list ONLY if it is named in
// knownExcludedIntegrationDirs below, WITH a reason. Those are pre-existing
// domain-drift rot that does not compile under `-tags integration`; fixing or
// deleting them is tracked as follow-up. Nothing else may be excluded silently.
//
// When you add a new integration suite: add its package to
// INTEGRATION_TEST_PACKAGES. When you fix an excluded one: remove it from both
// this list and (re)add it to the Makefile.

// knownExcludedIntegrationDirs are repo-relative dirs with build-tagged
// integration tests deliberately NOT in the Makefile run list, each because it
// currently fails to COMPILE under -tags integration due to pre-existing domain
// drift (unrelated to test standardization). Value = reason.
var knownExcludedIntegrationDirs = map[string]string{
	"internal/modules/financial/application/services": "domain drift: invoice_service_documents_test.go references removed financialDomain.Customer / InvoiceStatusIssued; does not compile under -tags integration",
	"internal/modules/auth/integration_tests":         "compiles under -tags integration again now that the property handlers package is fixed, but the Discovery/Registration suites fail against current behavior (pre-existing, never-run drift). Re-add to INTEGRATION_TEST_PACKAGES once those suites are green.",
}

func TestIntegrationPackagesComplete(t *testing.T) {
	root := repoRoot(t)

	tagged := taggedIntegrationDirs(t, root)
	listed := makefileIntegrationPackages(t, root)

	var missing []string
	for dir := range tagged {
		pkg := "./" + dir
		if listed[pkg] {
			continue
		}
		if _, ok := knownExcludedIntegrationDirs[dir]; ok {
			continue
		}
		missing = append(missing, dir)
	}
	sort.Strings(missing)

	if len(missing) > 0 {
		t.Errorf(`%d package(s) contain build-tagged integration tests but are NOT in the
Makefile's INTEGRATION_TEST_PACKAGES (so `+"`make test-integration`"+` would never run
them — they would rot silently). Add them to INTEGRATION_TEST_PACKAGES, or, if a
package cannot compile under -tags integration due to pre-existing rot, add it to
knownExcludedIntegrationDirs with a reason:
  %s`, len(missing), strings.Join(missing, "\n  "))
	}

	// Keep the exclusion list honest: an entry that is actually listed (i.e. was
	// fixed) should be removed from knownExcludedIntegrationDirs.
	for dir := range knownExcludedIntegrationDirs {
		if listed["./"+dir] {
			t.Errorf("dir %q is both in INTEGRATION_TEST_PACKAGES and knownExcludedIntegrationDirs — remove it from the exclusion list", dir)
		}
	}
}

// taggedIntegrationDirs returns the set of repo-relative directories that contain
// at least one build-tagged integration test file.
func taggedIntegrationDirs(t *testing.T, root string) map[string]bool {
	t.Helper()
	dirs := map[string]bool{}
	base := filepath.Join(root, "internal")
	err := filepath.Walk(base, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || !strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, oerr := os.Open(path)
		if oerr != nil {
			return oerr
		}
		defer f.Close()
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "package" || strings.HasPrefix(line, "package ") {
				break // build constraints must precede the package clause
			}
			if line == "//go:build integration" || line == "// +build integration" {
				rel, _ := filepath.Rel(root, filepath.Dir(path))
				dirs[filepath.ToSlash(rel)] = true
				break
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk internal/: %v", err)
	}
	return dirs
}

// makefileIntegrationPackages parses the INTEGRATION_TEST_PACKAGES variable
// (a `\`-continued list) from the Makefile.
func makefileIntegrationPackages(t *testing.T, root string) map[string]bool {
	t.Helper()
	f, err := os.Open(filepath.Join(root, "Makefile"))
	if err != nil {
		t.Fatalf("open Makefile: %v", err)
	}
	defer f.Close()

	pkgs := map[string]bool{}
	sc := bufio.NewScanner(f)
	inList := false
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "INTEGRATION_TEST_PACKAGES") {
			inList = true
			continue
		}
		if !inList {
			continue
		}
		field := strings.TrimSuffix(strings.TrimSpace(line), "\\")
		field = strings.TrimSpace(field)
		if strings.HasPrefix(field, "./") {
			pkgs[field] = true
		}
		// The list ends at the first line that does not continue with a backslash.
		if !strings.HasSuffix(strings.TrimSpace(sc.Text()), "\\") {
			break
		}
	}
	if len(pkgs) == 0 {
		t.Fatal("could not parse INTEGRATION_TEST_PACKAGES from Makefile")
	}
	return pkgs
}
