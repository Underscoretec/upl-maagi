// NOTE: no `//go:build integration` tag — this package mixes untagged test files
// (migrations_test.go, scheduling_integration_test.go, which reference `testbed`)
// with tagged ones, and the shared testbed must compile in both modes.
//
// TestMain provisions ONE PostgreSQL testcontainer for the package via the shared
// sit.Testbed harness (migrate-once template, clone per test). getTestDB hands
// each test a fresh migrated clone — no external dev database required (CI-safe),
// with a clean schema per test.

package migrations

import (
	"context"
	"log"
	"os"
	"testing"

	sit "maagi/internal/shared/integration_tests"
)

var testbed *sit.Testbed

func TestMain(m *testing.M) {
	tb, err := sit.NewTestbed(context.Background())
	if err != nil {
		log.Fatalf("migrations integration: %v", err)
	}
	testbed = tb
	code := m.Run()
	tb.Close()
	os.Exit(code)
}
