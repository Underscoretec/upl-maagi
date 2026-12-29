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

// The legal form migration: Up adds legal_form to owners and renters, sets sci for companies named "SCI
// ..." in agencies whose country offers sci, adds sci to the Côte d'Ivoire legal forms, and refuses a malformed code; Down removes them; Up
// again restores them once.
func TestPartyLegalFormMigration_DownThenUp(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	const generated, previous = int64(20261220124700), int64(20261220120229)
	const beforeForms = int64(20261130125001)
	ctx := context.Background()
	container, dsn := startMigratedPostgres(ctx, t)
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(container) })

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	migrator := appdb.NewGooseMigrator(db, nil)
	version, err := migrator.Version()
	require.NoError(t, err)
	require.GreaterOrEqual(t, version, generated)

	// The forms migrations ran before any pack row existed: add Côte d'Ivoire's pack and replay them.
	require.NoError(t, migrator.DownTo(beforeForms))
	_, err = db.ExecContext(ctx, `
		INSERT INTO config.country_profiles (scope_level, region, country_code, currency, legal_system, language, config)
		VALUES ('country', 'west_africa', 'CI', 'XOF', 'civil_law', 'fr', '{"tax": {"tax_rates": {"default": null}}}')`)
	require.NoError(t, err)
	require.NoError(t, migrator.Up())
	require.NoError(t, migrator.DownTo(previous))

	agency := func(country string) string {
		id := uuid.NewString()
		// The testbed has no plans: skip foreign keys for this fixture row only.
		conn, err := db.Conn(ctx)
		require.NoError(t, err)
		defer conn.Close()
		_, err = conn.ExecContext(ctx, `SET session_replication_role = replica`)
		require.NoError(t, err)
		_, err = conn.ExecContext(ctx, `INSERT INTO tenant.organizations (id, tenant_id, name, slug, country)
			VALUES ($1::uuid, $1::uuid, 'Agency ' || $2, 'agency-' || $1::text, $2)`, id, country)
		require.NoError(t, err)
		_, err = conn.ExecContext(ctx, `SET session_replication_role = DEFAULT`)
		require.NoError(t, err)
		return id
	}
	tenant := agency("CI")
	ownerIn := func(tenant, ownerType, first, last, company string) string {
		id := uuid.NewString()
		_, err := db.ExecContext(ctx, `INSERT INTO owner.owners (id, tenant_id, owner_type, first_name, last_name, company_name, email, created_by)
			VALUES ($1::uuid, $2::uuid, $3, NULLIF($4, ''), NULLIF($5, ''), NULLIF($6, ''), $1::text || '@x.test', $2::uuid)`, id, tenant, ownerType, first, last, company)
		require.NoError(t, err)
		return id
	}
	owner := func(ownerType, first, last, company string) string {
		id := uuid.NewString()
		_, err := db.ExecContext(ctx, `INSERT INTO owner.owners (id, tenant_id, owner_type, first_name, last_name, company_name, email, created_by)
			VALUES ($1::uuid, $2::uuid, $3, NULLIF($4, ''), NULLIF($5, ''), NULLIF($6, ''), $1::text || '@x.test', $2::uuid)`, id, tenant, ownerType, first, last, company)
		require.NoError(t, err)
		return id
	}
	sci := owner("company", "", "", "S.C.I Les Palmiers")
	sarl := owner("company", "", "", "Immobilière Kouassi SARL")
	person := owner("individual", "Awa", "Koné", "")
	ghanaSCI := ownerIn(agency("GH"), "company", "", "", "SCI Accra Homes")

	ciHasSCI := func() bool {
		var ok bool
		require.NoError(t, db.QueryRowContext(ctx, `
			SELECT EXISTS (SELECT 1 FROM config.country_profiles cp,
			               jsonb_array_elements(cp.config->'ui_schemas'->'business_registration'->'fields') f,
			               jsonb_array_elements(f->'options') o
			               WHERE cp.scope_level = 'country' AND cp.country_code = 'CI' AND f->>'key' = 'legal_form' AND o->>'value' = 'sci')`).Scan(&ok))
		return ok
	}
	legalForm := func(id string) sql.NullString {
		var v sql.NullString
		require.NoError(t, db.QueryRowContext(ctx, `SELECT legal_form FROM owner.owners WHERE id = $1::uuid`, id).Scan(&v))
		return v
	}
	assert.False(t, ciHasSCI())

	require.NoError(t, migrator.Up())
	assert.Equal(t, "sci", legalForm(sci).String, "a company named SCI gets the legal form sci")
	assert.False(t, legalForm(sarl).Valid, "other companies wait for the agency")
	assert.False(t, legalForm(person).Valid)
	assert.False(t, legalForm(ghanaSCI).Valid, "the SCI name rule only applies where the country offers sci")
	assert.True(t, ciHasSCI(), "the CI legal forms offer sci")
	_, err = db.ExecContext(ctx, `UPDATE owner.owners SET legal_form = 'Not A Code' WHERE id = $1::uuid`, sarl)
	assert.Error(t, err, "a malformed legal form is refused")

	require.NoError(t, migrator.DownTo(previous), "down")
	assert.False(t, ciHasSCI())
	var hasColumn bool
	require.NoError(t, db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM information_schema.columns
		WHERE table_schema = 'owner' AND table_name = 'owners' AND column_name = 'legal_form')`).Scan(&hasColumn))
	assert.False(t, hasColumn)

	require.NoError(t, migrator.Up(), "up again")
	assert.True(t, ciHasSCI())
	var sciOptions int
	require.NoError(t, db.QueryRowContext(ctx, `
		SELECT count(*) FROM config.country_profiles cp,
		       jsonb_array_elements(cp.config->'ui_schemas'->'business_registration'->'fields') f,
		       jsonb_array_elements(f->'options') o
		WHERE cp.scope_level = 'country' AND cp.country_code = 'CI' AND f->>'key' = 'legal_form' AND o->>'value' = 'sci'`).Scan(&sciOptions))
	assert.Equal(t, 1, sciOptions, "running Up again adds sci once")
}
