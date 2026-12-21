package searchsql

import (
	"encoding/json"
	"os"
	"testing"
)

func TestContains(t *testing.T) {
	got := Contains("p.title", "$2")
	want := "app.search_key(p.title) LIKE '%' || app.search_pattern($2) || '%'"
	if got != want {
		t.Errorf("Contains = %q, want %q", got, want)
	}
}

func TestAnyContains(t *testing.T) {
	got := AnyContains([]string{"a", "b"}, "?")
	want := "(app.search_key(a) LIKE '%' || app.search_pattern(?) || '%' OR app.search_key(b) LIKE '%' || app.search_pattern(?) || '%')"
	if got != want {
		t.Errorf("AnyContains = %q, want %q", got, want)
	}
}

func TestStartsWith(t *testing.T) {
	got := StartsWith("city", "$1")
	want := "app.search_key(city) LIKE app.search_pattern($1) || '%'"
	if got != want {
		t.Errorf("StartsWith = %q, want %q", got, want)
	}
}

// The shared cases run against the database functions in the migrations
// integration test and against searchKey() in the frontend; this only checks
// the file parses.
func TestSharedCasesFileIsValid(t *testing.T) {
	raw, err := os.ReadFile("testdata/search_key_cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var c Cases
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	if len(c.Keys) == 0 || len(c.Matches) == 0 {
		t.Fatal("no cases")
	}
}
