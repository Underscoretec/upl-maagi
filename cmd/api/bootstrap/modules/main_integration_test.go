//go:build integration

// TestMain provisions ONE PostgreSQL testcontainer for the whole modules
// integration package via the shared sit.Testbed harness (migrate-once template
// + fast per-test clones). Consumed by the bootstrap-adapter integration tests
// (recurring_invoice_wiring_integration_test.go).

package modules

import (
	"context"
	"log"
	"os"
	"testing"

	sit "maagi/internal/shared/integration_tests"
)

// testbed is the shared migrate-once harness for this package, created in
// TestMain and consumed by the integration setup helpers.
var testbed *sit.Testbed

func TestMain(m *testing.M) {
	tb, err := sit.NewTestbed(context.Background())
	if err != nil {
		log.Fatalf("modules integration: %v", err)
	}
	testbed = tb
	code := m.Run()
	tb.Close()
	os.Exit(code)
}
