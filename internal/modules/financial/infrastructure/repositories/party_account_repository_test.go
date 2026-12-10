package repositories

import (
	"testing"

	"maagi/internal/modules/financial/domain"
)

// TestPartyAccountRepository_ImplementsInterface is a compile-time-shaped
// guard: PartyAccountRepository is GORM-free — a nil pool and no encryptor
// prove interface conformance without a live database. Real behavioural
// coverage (RLS, tenant scoping, encryption, round-trip Create/Update/SoftDelete)
// lives in internal/shared/integration_tests/sqlc_pilot/party_account_read_test.go.
func TestPartyAccountRepository_ImplementsInterface(t *testing.T) {
	var _ domain.PartyAccountRepository = NewPartyAccountRepository(nil, nil)
}
