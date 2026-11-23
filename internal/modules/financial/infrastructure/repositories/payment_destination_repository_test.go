package repositories

import (
	"testing"

	"maagi/internal/modules/financial/domain"
)

// TestPaymentDestinationRepository_ImplementsInterface is a compile-time-shaped
// guard: PaymentDestinationRepository is GORM-free (Phase B) — the only
// constructor argument is the sqlc pilot pgx pool, and a nil pool is enough to
// prove interface conformance without a live database. Real behavioural
// coverage (RLS, tenant scoping, round-trip Create/Update/SoftDelete) lives in
// internal/shared/integration_tests/sqlc_pilot/payment_destination_read_test.go.
func TestPaymentDestinationRepository_ImplementsInterface(t *testing.T) {
	var _ domain.PaymentDestinationRepository = NewPaymentDestinationRepository(nil)
}
