// Shared database/sql helpers for the sqlc_pilot read/write tests. These were
// previously defined inside the GORM-vs-pgx parity tests; those parity tests have
// been retired (the production write path is pgx-only, so comparing pgx writes to
// a dead GORM path proves nothing), but these pure *sql.DB helpers are still used
// by the remaining pgx tests.
//
// No build tag on purpose — like main_integration_test.go, these helpers are
// referenced by both the `integration`-tagged write tests and the untagged read
// tests, so they must compile in both modes.

package sqlc_pilot

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// rowAsMap scans a single-column JSON row (e.g. SELECT to_jsonb(t) ...) into a map.
func rowAsMap(t *testing.T, db *sql.DB, query, id string) map[string]any {
	t.Helper()
	var raw []byte
	require.NoError(t, db.QueryRow(query, id).Scan(&raw))
	var m map[string]any
	require.NoError(t, json.Unmarshal(raw, &m))
	return m
}

// agencyCommissionBalanceMinor reads the commission_revenue agency account balance
// (minor units) for a tenant.
func agencyCommissionBalanceMinor(t *testing.T, db *sql.DB, tenantID string) int64 {
	t.Helper()
	var amt int64
	err := db.QueryRow(
		`SELECT (balance->>'amount')::bigint FROM financial.agency_accounts
		 WHERE tenant_id = $1 AND kind = 'commission_revenue'`, tenantID).Scan(&amt)
	require.NoError(t, err, "read commission_revenue balance for tenant %s", tenantID)
	return amt
}

// clearCommissionRevenueRows deletes the commission_revenue agency accounts.
func clearCommissionRevenueRows(t *testing.T, db *sql.DB, ctx context.Context) {
	t.Helper()
	_, err := db.ExecContext(ctx, `DELETE FROM financial.agency_accounts WHERE kind = 'commission_revenue'`)
	require.NoError(t, err)
}

// txnCountForTenant counts financial.transactions rows for a tenant.
func txnCountForTenant(t *testing.T, db *sql.DB, tenantID string) int {
	t.Helper()
	var n int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM financial.transactions WHERE tenant_id = $1`, tenantID).Scan(&n))
	return n
}
