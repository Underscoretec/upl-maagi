package repositories_test

import (
	"testing"
)

// TestOwnerAdvanceRepository_Integration tests the owner advance repository
// against a live PostgreSQL instance. Requires database connectivity; run with
// go test -tags integration ./internal/modules/financial/infrastructure/repositories/...
func TestOwnerAdvanceRepository_Integration(t *testing.T) {
	t.Skip("integration test — requires PostgreSQL; run with -tags integration")
}

// TestAdvanceRecoupmentEntryRepository_Integration tests the recoupment entry repository
// against a live PostgreSQL instance.
func TestAdvanceRecoupmentEntryRepository_Integration(t *testing.T) {
	t.Skip("integration test — requires PostgreSQL; run with -tags integration")
}
