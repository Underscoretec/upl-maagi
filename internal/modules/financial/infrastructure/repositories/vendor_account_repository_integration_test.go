package repositories

import (
	"testing"

	"maagi/internal/modules/financial/domain"
)

// TestVendorAccountRepository_ImplementsInterface is a compile-time-shaped
// guard: VendorAccountRepository is GORM-free (Phase B) — the only
// constructor argument is the sqlc pilot pgx pool, and a nil pool is enough
// to prove interface conformance without a live database. Real behavioural
// coverage (RLS, tenant scoping, round-trip Create/Update/List/AgingReport)
// lives in internal/shared/integration_tests/sqlc_pilot/vendor_account_read_test.go.
func TestVendorAccountRepository_ImplementsInterface(t *testing.T) {
	var _ domain.VendorAccountRepository = NewVendorAccountRepository(nil)
}
