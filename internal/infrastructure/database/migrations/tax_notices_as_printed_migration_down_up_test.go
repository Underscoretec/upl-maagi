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

// The notices-as-printed migration (property tax P0.2d) keeps lines recorded by component (numbered, no
// nature code), allows lines without a component, and its down section drops what the old shape cannot hold.
func TestTaxNoticesAsPrintedMigration_DownThenUp(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	const printed, previous = int64(20261221224221), int64(20261221224215)
	ctx := context.Background()
	container, dsn := startMigratedPostgres(ctx, t)
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(container) })

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	migrator := appdb.NewGooseMigrator(db, nil)
	version, err := migrator.Version()
	require.NoError(t, err)
	require.GreaterOrEqual(t, version, printed)

	require.NoError(t, migrator.DownTo(previous), "down to lines by component")

	tenant, year, asset, dossier, notice := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	for _, stmt := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO tax.fiscal_years (id, tenant_id, country_code, fiscal_year, rule_set_id) VALUES ($1, $2, 'CI', 2027, 'ci-2027')`, []any{year, tenant}},
		{`INSERT INTO tax.taxable_assets (id, tenant_id, kind, label) VALUES ($1, $2, 'parcel', 'Villa')`, []any{asset, tenant}},
		{`INSERT INTO tax.annual_dossiers (id, tenant_id, fiscal_year_id, taxable_asset_id, taxpayer_owner_id, currency) VALUES ($1, $2, $3, $4, $5, 'XOF')`,
			[]any{dossier, tenant, year, asset, uuid.New()}},
		{`INSERT INTO tax.tax_notices (id, tenant_id, tax_account_id, dossier_id, notice_number, status, issue_date, title, created_by, currency)
		  VALUES ($1, $2, $3, $4, 'AV-1', 'recorded', '2027-02-10', 'AV-1', $5, 'XOF')`, []any{notice, tenant, uuid.New(), dossier, uuid.New()}},
		{`INSERT INTO tax.tax_notice_lines (tenant_id, notice_id, component_code, amount) VALUES ($1, $2, 'irf', 300000), ($1, $2, 'penalties', 500)`,
			[]any{tenant, notice}},
	} {
		_, err := db.ExecContext(ctx, stmt.sql, stmt.args...)
		require.NoError(t, err, stmt.sql)
	}

	require.NoError(t, migrator.Up(), "up: existing lines keep their component")
	var linesStatus string
	var total int64
	require.NoError(t, db.QueryRowContext(ctx, `SELECT lines_status, (amount->>'amount')::bigint FROM tax.tax_notices WHERE id = $1`, notice).
		Scan(&linesStatus, &total))
	assert.Equal(t, "complete", linesStatus)
	assert.Equal(t, int64(300500), total, "a notice without a stored total gets the sum of its lines")
	var withNature, numbered int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FILTER (WHERE nature_code IS NOT NULL), count(*) FILTER (WHERE position > 0)
		FROM tax.tax_notice_lines WHERE notice_id = $1`, notice).Scan(&withNature, &numbered))
	assert.Equal(t, 0, withNature)
	assert.Equal(t, 2, numbered)

	// Lines as printed: an unmapped code (no component) and two codes of one component.
	_, err = db.ExecContext(ctx, `INSERT INTO tax.tax_notice_lines (tenant_id, notice_id, position, component_code, nature_code, nature_label, amount)
		VALUES ($1, $2, 3, NULL, '000', 'Terrain nu', 10), ($1, $2, 4, 'irf', '101', 'Bati', 7)`, tenant, notice)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO tax.tax_notice_lines (tenant_id, notice_id, component_code, amount) VALUES ($1, $2, NULL, 1)`, tenant, notice)
	assert.Error(t, err, "a line needs a nature code or a component")

	require.NoError(t, migrator.DownTo(previous), "down: unmapped lines dropped, a shared component merged")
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
	assert.Equal(t, map[string]int64{"irf": 300007, "penalties": 500}, got)

	require.NoError(t, migrator.Up(), "up again")
}
