//go:build integration

// TestMain provisions ONE PostgreSQL testcontainer for the whole numbering
// integration package via the shared sit.Testbed harness: it migrates the full
// embedded Goose stack once into a template database, and each test gets a fast,
// isolated clone (see setupNumberingDB / setupNumberingPgxDB). This replaces the
// former per-test container start + full migration replay.

package numbering

import (
	"context"
	"log"
	"os"
	"testing"

	sit "maagi/internal/shared/integration_tests"
)

// testbed is the shared migrate-once harness for this package, created in
// TestMain and consumed by the setup helpers.
var testbed *sit.Testbed

func TestMain(m *testing.M) {
	tb, err := sit.NewTestbed(context.Background())
	if err != nil {
		log.Fatalf("numbering integration: %v", err)
	}
	testbed = tb
	code := m.Run()
	tb.Close()
	os.Exit(code)
}
