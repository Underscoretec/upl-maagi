package architecture_test

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// file_size_test.go — a RATCHET guardrail against "god files".
//
// Oversized single files are the measured pain in the re-org analysis
// (lease_service.go ~2.5k lines, ledger_service.go ~2k, …). This guard caps file
// size so no NEW god-file appears and the existing ones can only shrink. It is
// WS C's enabling guard from the implementation plan, and it uses the same
// ratchet shape as the GORM/coupling baselines.
//
// Threshold: a non-test .go file under internal/ or cmd/ may not exceed
// godFileThreshold lines UNLESS it is listed in file_size_baseline.txt, in which
// case it may not exceed its recorded line count (i.e. it may shrink or hold,
// never grow). Splitting a god-file into cohesive same-package files (WS C) drops
// each part below the threshold and its baseline line is removed.
const godFileThreshold = 1200

func TestServiceFileSizeOnlyShrinks(t *testing.T) {
	root := repoRoot(t)
	ceilings := readSizeBaseline(t, filepath.Join(root, "internal", "architecture", "file_size_baseline.txt"))
	seen := map[string]bool{}

	var violations []string
	for _, sub := range []string{"internal", "cmd"} {
		base := filepath.Join(root, sub)
		err := filepath.Walk(base, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			// Generated code is exempt (sqlc, protobuf).
			rel, _ := filepath.Rel(root, path)
			relSlash := filepath.ToSlash(rel)
			if strings.Contains(relSlash, "/gen/") || strings.Contains(relSlash, "/generated/") ||
				strings.HasSuffix(relSlash, ".pb.go") || strings.HasSuffix(relSlash, "_gen.go") ||
				strings.HasSuffix(relSlash, ".sql.go") {
				return nil
			}
			n := countLines(path)
			if ceil, ok := ceilings[relSlash]; ok {
				seen[relSlash] = true
				if n > ceil {
					violations = append(violations, fmt.Sprintf(
						"%s grew to %d lines (baseline ceiling %d) — a baselined god-file may only shrink", relSlash, n, ceil))
				}
				return nil
			}
			if n > godFileThreshold {
				violations = append(violations, fmt.Sprintf(
					"%s is %d lines (> %d) and not baselined — split it into cohesive same-package files (WS C)", relSlash, n, godFileThreshold))
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", base, err)
		}
	}

	// Baseline entries that dropped below the threshold should be removed so the
	// ratchet tightens (mirrors the GORM/coupling stale-entry rule).
	var stale []string
	for f, ceil := range ceilings {
		if !seen[f] {
			stale = append(stale, fmt.Sprintf("%s (no longer present)", f))
			continue
		}
		if n := countLines(filepath.Join(root, f)); n <= godFileThreshold && ceil > godFileThreshold {
			stale = append(stale, fmt.Sprintf("%s is now %d lines (≤ %d) — remove it from the baseline", f, n, godFileThreshold))
		}
	}

	sort.Strings(violations)
	sort.Strings(stale)
	if len(violations) > 0 {
		t.Errorf("god-file size violations:\n  %s", strings.Join(violations, "\n  "))
	}
	if len(stale) > 0 {
		t.Errorf("file_size_baseline.txt has entries to tighten:\n  %s", strings.Join(stale, "\n  "))
	}
}

func readSizeBaseline(t *testing.T, path string) map[string]int {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("read size baseline: %v", err)
	}
	defer f.Close()
	out := map[string]int{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 {
			t.Fatalf("bad baseline line (want '<count> <path>'): %q", line)
		}
		n, err := strconv.Atoi(fields[0])
		if err != nil {
			t.Fatalf("bad count in baseline line %q: %v", line, err)
		}
		out[filepath.ToSlash(fields[1])] = n
	}
	return out
}

func countLines(path string) int {
	f, err := os.Open(path)
	if err != nil {
		return 0
	}
	defer f.Close()
	n := 0
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		n++
	}
	return n
}
