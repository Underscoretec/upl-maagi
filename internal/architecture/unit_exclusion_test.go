package architecture_test

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// unit_exclusion_test.go — keeps internal/architecture/testdata/unit_excluded_packages.txt
// honest.
//
// `make test-unit` runs every package under -short EXCEPT the ones in that file.
// A package is excluded because it either does not COMPILE under -short (pre-
// existing build rot) or has pre-existing -short test FAILURES (often DB-
// dependent tests missing a testing.Short() guard) — in both cases the failure
// predates this list and is tracked for fix-or-delete. This guard ensures the
// exclusion list stays valid so it can only be reduced deliberately, never
// silently rot:
//   - every listed entry is a REAL package (no typos / stale entries that have
//     since been fixed or removed — a stale entry silently drops a package that
//     would now run);
//   - the file is sorted and duplicate-free.
//
// New breakage in a NON-excluded package does not need a guard here: `make
// test-unit` compiles it and fails directly. The intent is that this list only
// SHRINKS — when you fix or delete an excluded package, remove its line.
func TestUnitExclusionListValid(t *testing.T) {
	root := repoRoot(t)
	path := filepath.Join(root, "internal", "architecture", "testdata", "unit_excluded_packages.txt")

	excluded := readLines(t, path)
	if len(excluded) == 0 {
		return // empty is valid (everything compiles — the goal state)
	}

	// Sorted + unique.
	seen := map[string]bool{}
	prev := ""
	for _, e := range excluded {
		if seen[e] {
			t.Errorf("duplicate entry in unit_excluded_packages.txt: %q", e)
		}
		seen[e] = true
		if prev != "" && e < prev {
			t.Errorf("unit_excluded_packages.txt is not sorted: %q comes after %q", e, prev)
		}
		prev = e
		if !strings.HasPrefix(e, "maagi/") {
			t.Errorf("entry %q is not a maagi/... package path", e)
		}
	}

	// Every entry must be a real package (catch typos / stale entries).
	all := goListAll(t, root)
	for _, e := range excluded {
		if !all[e] {
			t.Errorf(`unit_excluded_packages.txt lists %q, which is not a current package.
If it was fixed/renamed/deleted, remove the line (the list must only shrink).`, e)
		}
	}
}

func readLines(t *testing.T, path string) []string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer f.Close()
	var out []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out = append(out, line)
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return out
}

func goListAll(t *testing.T, root string) map[string]bool {
	t.Helper()
	cmd := exec.Command("go", "list", "./...")
	cmd.Dir = root
	out, err := cmd.Output() // stderr (load errors on broken pkgs) intentionally ignored
	if err != nil && len(out) == 0 {
		t.Fatalf("go list ./...: %v", err)
	}
	set := map[string]bool{}
	for _, p := range strings.Split(string(out), "\n") {
		if p = strings.TrimSpace(p); p != "" {
			set[p] = true
		}
	}
	if len(set) == 0 {
		t.Fatal("go list ./... returned no packages")
	}
	return set
}
