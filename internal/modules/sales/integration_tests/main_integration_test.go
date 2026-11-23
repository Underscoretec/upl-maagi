//go:build integration

// TestMain provisions ONE PostgreSQL testcontainer for the sales integration
// package via the shared sit.Testbed harness (migrate-once template, clone per
// test). salesTestDB hands each test a fresh migrated clone — no external dev
// database required, so the suite is CI-safe (previously it fell back to a
// hardcoded localhost:5432/maagi_db and failed in CI).

package integration_tests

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
		log.Fatalf("sales integration: %v", err)
	}
	testbed = tb
	code := m.Run()
	tb.Close()
	os.Exit(code)
}
