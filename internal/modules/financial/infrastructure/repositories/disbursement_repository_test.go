package repositories

import (
	"testing"

	"maagi/internal/modules/financial/domain"
)

// TestDisbursementRepository_ImplementsInterface is a compile-time-shaped
// guard: DisbursementRepository is GORM-free (Phase B pilot) — the only
// constructor argument is the sqlc pilot pgx pool, and a nil pool is enough to
// prove interface conformance without a live database. Real behavioural
// coverage (RLS, tenant scoping, round-trip Create/Update) lives in
// internal/shared/integration_tests/sqlc_pilot/disbursement_read_test.go and
// internal/modules/financial/integration_tests/disbursement_lifecycle_test.go.
func TestDisbursementRepository_ImplementsInterface(t *testing.T) {
	var _ domain.DisbursementRepository = NewDisbursementRepository(nil)
}
