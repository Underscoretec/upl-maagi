package architecture_test

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"maagi/internal/shared/infrastructure/events"
)

// Event types the code emits, found the same three ways events are named:
// NewBaseDomainEvent("type" | constant), an EventType/EventName/GetEventType
// method returning a literal, and an EventType: "type" struct field.
var (
	eventCtorLiteral = regexp.MustCompile(`NewBaseDomainEvent\(\s*"([^"]+)"`)
	eventCtorIdent   = regexp.MustCompile(`NewBaseDomainEvent\(\s*([A-Za-z_][\w.]*)`)
	// In a const block or on one line ("const X = ..."), optionally typed.
	eventConst  = regexp.MustCompile(`(?m)^\s*(?:const\s+)?([A-Za-z_]\w*)\s*(?:[A-Za-z_.]+\s*)?=\s*"([a-z_]+\.[a-z0-9_.\-]+)"`)
	eventMethod = regexp.MustCompile(`func \([^)]*\) (?:EventName|GetEventType|EventType)\(\) string \{\s*return "([^"]+)"`)
	// A dotted lowercase type, or a CamelCase one (published as dotted lowercase).
	eventField = regexp.MustCompile(`\bEventType:\s*"([a-z_]+\.[a-z0-9_.\-]+|[A-Z][a-z]+(?:[A-Z][a-z]+)+)"`)
)

// TestEveryEmittedEventTypeHasAStream fails when code emits an event type whose
// subject no stream in configs/events/event_streams.json accepts. JetStream
// refuses to publish such an event ("no response from stream"), so the outbox
// retries it until it is dead-lettered. Bind the type (or its namespace) to a
// stream, or remove the dead event type.
func TestEveryEmittedEventTypeHasAStream(t *testing.T) {
	root := repoRoot(t)

	var cfg struct {
		Streams []struct {
			Subjects []string `json:"subjects"`
		} `json:"streams"`
	}
	raw, err := os.ReadFile(filepath.Join(root, "configs", "events", "event_streams.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatal(err)
	}
	var subjects []string
	for _, s := range cfg.Streams {
		subjects = append(subjects, s.Subjects...)
	}

	emitted := map[string]string{} // type -> one file emitting it
	consts := map[string][]string{}
	idents := map[string][]string{}
	err = filepath.WalkDir(filepath.Join(root, "internal"), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if n := d.Name(); n == "gen" || n == "generated" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		// The catalog registrar describes event types for the events catalog; it emits nothing.
		if d.Name() == "event_type_registrar.go" {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		src := string(b)
		rel, _ := filepath.Rel(root, path)
		for _, m := range eventConst.FindAllStringSubmatch(src, -1) {
			consts[m[1]] = append(consts[m[1]], m[2])
		}
		for _, re := range []*regexp.Regexp{eventCtorLiteral, eventMethod, eventField} {
			for _, m := range re.FindAllStringSubmatch(src, -1) {
				emitted[m[1]] = rel
			}
		}
		for _, m := range eventCtorIdent.FindAllStringSubmatch(src, -1) {
			name := m[1][strings.LastIndex(m[1], ".")+1:]
			idents[name] = append(idents[name], rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for name, files := range idents {
		for _, v := range consts[name] {
			emitted[v] = files[0]
		}
	}
	if len(emitted) < 200 {
		t.Fatalf("found only %d emitted event types; the scan is likely broken", len(emitted))
	}

	var unbound []string
	for typ, file := range emitted {
		// Subscription patterns (handlers listening on a wildcard) are not emitted types.
		if strings.ContainsAny(typ, "*>") {
			continue
		}
		subject := events.EventSubject(typ)
		if !anySubjectMatches(subjects, subject) {
			unbound = append(unbound, subject+"  ("+file+")")
		}
	}
	sort.Strings(unbound)
	if len(unbound) > 0 {
		t.Errorf("%d emitted event type(s) match no stream subject in configs/events/event_streams.json:\n  %s",
			len(unbound), strings.Join(unbound, "\n  "))
	}
}

// anySubjectMatches applies NATS subject matching: "*" matches one token, a
// trailing ">" one or more.
func anySubjectMatches(patterns []string, subject string) bool {
	tokens := strings.Split(subject, ".")
	for _, p := range patterns {
		pt := strings.Split(p, ".")
		ok := true
		for i, x := range pt {
			if x == ">" {
				ok = len(tokens) > i
				break
			}
			if i >= len(tokens) || (x != "*" && x != tokens[i]) {
				ok = false
				break
			}
			if i == len(pt)-1 && len(tokens) != len(pt) {
				ok = false
			}
		}
		if ok {
			return true
		}
	}
	return false
}
