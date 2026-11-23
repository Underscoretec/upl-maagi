package repositories

import (
	"testing"

	"maagi/internal/modules/financial/domain"
)

// TestAdvanceRecoupmentEntryRepository_ImplementsInterface is a
// compile-time-shaped guard: AdvanceRecoupmentEntryRepository is GORM-free
// (Phase B) — the only constructor argument is the sqlc pilot pgx pool, and a
// nil pool is enough to prove interface conformance without a live database.
// Real behavioural coverage (RLS, tenant scoping, round-trip Create) lives in
// internal/shared/integration_tests/sqlc_pilot/advance_recoupment_read_test.go.
func TestAdvanceRecoupmentEntryRepository_ImplementsInterface(t *testing.T) {
	var _ domain.AdvanceRecoupmentEntryRepository = NewAdvanceRecoupmentEntryRepository(nil)
}
