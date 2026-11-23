//go:build integration

package sqlc_pilot

// Shared test helper: reads an account row's jsonb balance.amount (minor units).
//
// Previously lived in ledger_projector_inline_ontx_parity_test.go, which was
// removed when the projector's GORM ProjectInline body was deleted (Phase B —
// projector GORM-body deletion). The parity gate it backed is complete, but
// acctBalanceMinor is used by the Alt-B pgx-flip suites (account_services,
// ledger_adjustment, ledger_service, renter_settlement, expense_void), so the
// helper is relocated here.

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
)

// acctBalanceMinor reads the jsonb balance.amount (minor units) off an account row.
func acctBalanceMinor(t *testing.T, db *sql.DB, table, id string) int64 {
	t.Helper()
	row := rowAsMap(t, db, `SELECT to_jsonb(t) FROM financial.`+table+` t WHERE id = $1`, id)
	bal, ok := row["balance"].(map[string]any)
	require.True(t, ok, "balance column must be a jsonb object for %s %s", table, id)
	amt, ok := bal["amount"].(float64)
	require.True(t, ok, "balance.amount must be numeric for %s %s", table, id)
	return int64(amt)
}
