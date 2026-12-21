//go:build integration

package migrations

import (
	"context"
	"database/sql"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"

	appdb "maagi/internal/infrastructure/database"
)

// The notice lines migration (property tax P0.2b) moves each notice's fixed tax amounts into lines, and its
// down section moves them back: amounts survive both directions.
func TestTaxNoticeLinesMigration_MovesAmountsBothWays(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	const lines, previous = int64(20261219105831), int64(20261219085130)
	ctx := context.Background()
	container, dsn := startMigratedPostgres(ctx, t)
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(container) })

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	migrator := appdb.NewGooseMigrator(db, nil)
	version, err := migrator.Version()
	require.NoError(t, err)
	require.GreaterOrEqual(t, version, lines)

	require.NoError(t, migrator.DownTo(previous), "down to the fixed columns")

	tenant, year, asset, dossier, notice := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	for _, stmt := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO tax.fiscal_years (id, tenant_id, country_code, fiscal_year, rule_set_id) VALUES ($1, $2, 'CI', 2027, 'ci-2027')`, []any{year, tenant}},
		{`INSERT INTO tax.taxable_assets (id, tenant_id, kind, label) VALUES ($1, $2, 'parcel', 'Villa')`, []any{asset, tenant}},
		{`INSERT INTO tax.annual_dossiers (id, tenant_id, fiscal_year_id, taxable_asset_id, taxpayer_owner_id, currency) VALUES ($1, $2, $3, $4, $5, 'XOF')`,
			[]any{dossier, tenant, year, asset, uuid.New()}},
		{`INSERT INTO tax.tax_notices (id, tenant_id, tax_account_id, dossier_id, notice_number, status, issue_date, title, created_by,
		     irf_amount, ipf_amount, tvha_amount, penalties_amount, currency)
		  VALUES ($1, $2, $3, $4, 'AV-1', 'recorded', '2027-02-10', 'DGI notice AV-1', $5, 300000, 0, 20001, 500, 'XOF')`,
			[]any{notice, tenant, uuid.New(), dossier, uuid.New()}},
	} {
		_, err := db.ExecContext(ctx, stmt.sql, stmt.args...)
		require.NoError(t, err, stmt.sql)
	}

	require.NoError(t, migrator.Up(), "up: amounts move into lines")
	got := map[string]int64{}
	rows, err := db.QueryContext(ctx, `SELECT component_code, amount FROM tax.tax_notice_lines WHERE notice_id = $1`, notice)
	require.NoError(t, err)
	for rows.Next() {
		var code string
		var amount int64
		require.NoError(t, rows.Scan(&code, &amount))
		got[code] = amount
	}
	require.NoError(t, rows.Close())
	assert.Equal(t, map[string]int64{"irf": 300000, "tvha": 20001, "penalties": 500}, got, "zero amounts make no line")
	var columns int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM information_schema.columns WHERE table_schema = 'tax'
		AND table_name = 'tax_notices' AND column_name IN ('irf_amount', 'ipf_amount', 'tvha_amount', 'penalties_amount')`).Scan(&columns))
	assert.Equal(t, 0, columns, "the fixed columns are gone")

	require.NoError(t, migrator.DownTo(previous), "down: lines move back")
	var irf, ipf, tvha, penalties int64
	require.NoError(t, db.QueryRowContext(ctx, `SELECT irf_amount, ipf_amount, tvha_amount, penalties_amount FROM tax.tax_notices WHERE id = $1`,
		notice).Scan(&irf, &ipf, &tvha, &penalties))
	assert.Equal(t, []int64{300000, 0, 20001, 500}, []int64{irf, ipf, tvha, penalties})

	require.NoError(t, migrator.Up(), "up again")
}
