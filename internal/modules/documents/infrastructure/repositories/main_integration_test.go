//go:build integration

package repositories_test

import (
	"os"
	"testing"

	sit "maagi/internal/shared/integration_tests"
)

// TestMain removes the package's test database container after the run.
func TestMain(m *testing.M) {
	code := m.Run()
	sit.CloseSharedTestbed()
	os.Exit(code)
}
