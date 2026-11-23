//go:build integration

// TestMain provisions ONE PostgreSQL testcontainer for the outbox integration
// package via the shared sit.Testbed harness (migrate-once template, clone per
// test). openIntegrationDB hands each test a fresh migrated clone — no external
// dev database required, so the suite is CI-safe (previously it connected to a
// hardcoded localhost:5432/maagi_db and failed in CI).

package outbox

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
		log.Fatalf("outbox integration: %v", err)
	}
	testbed = tb
	code := m.Run()
	tb.Close()
	os.Exit(code)
}
