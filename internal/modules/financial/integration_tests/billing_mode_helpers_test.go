//go:build integration

package integration_tests

import (
	"testing"

	"github.com/stretchr/testify/require"

	financialDomain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// setBillingMode sets financial.renter_accounts.billing_mode directly, for
// tests that pin an account to a billing mode after seeding.
func setBillingMode(t *testing.T, tenantID, accountID sharedDomain.ID, mode financialDomain.BillingMode) {
	t.Helper()
	db := openTransactionTestDB(t)
	require.NoError(t, dbExec(db,
		`UPDATE financial.renter_accounts SET billing_mode = ? WHERE id = ? AND tenant_id = ?`,
		string(mode), accountID, tenantID,
	).Error)
}
