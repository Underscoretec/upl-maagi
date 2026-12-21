//go:build integration

package numbering

import (
	"context"
	"database/sql"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
	sharedb "maagi/internal/shared/infrastructure/database"
)

func seedOwnerPropertyLease(t *testing.T, db *sql.DB, tenant domain.ID, ownerCode, propCode, leaseNumber string) (owner, prop, lease domain.ID) {
	t.Helper()
	owner, prop, lease = domain.NewID(), domain.NewID(), domain.NewID()
	_, err := db.Exec(`INSERT INTO owner.owners (id, tenant_id, owner_type, first_name, last_name, email, created_by, owner_code)
		VALUES ($1,$2,'individual','Test','Owner',$3,$2,$4)`, owner.String(), tenant.String(), owner.String()+"@x.test", ownerCode)
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO property.properties (id, tenant_id, title, property_type, city, country, owner_id, created_by, property_code)
		VALUES ($1,$2,'P','apartment','Abidjan','CI',$3,$2,$4)`, prop.String(), tenant.String(), owner.String(), propCode)
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO rental.leases (id, tenant_id, lease_number, property_id, lease_type, start_date, end_date, created_by, monthly_rent, security_deposit)
		VALUES ($1,$2,$3,$4,'residential','2026-01-01','2026-12-31',$2,'{"amount":1,"currency":"XOF"}','{"amount":0,"currency":"XOF"}')`,
		lease.String(), tenant.String(), leaseNumber, prop.String())
	require.NoError(t, err)
	return
}

func TestContextTokens_ResolverSQL_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	ctx := context.Background()
	db, pool := setupNumberingDB(t)

	tenant := domain.NewID()
	seedOrg(t, db, tenant)
	_, err := db.Exec(`UPDATE tenant.organizations SET company_info = '{"short_code":"Y5CW4"}' WHERE id = $1`, tenant.String())
	require.NoError(t, err)
	owner, prop, lease := seedOwnerPropertyLease(t, db, tenant, "P-36RGB", "Y5CW4-2PR5N-J", "LSE-20260101-AB12CD34")

	resolve := func(tn domain.ID, ref DocumentRef) map[string]string {
		var out map[string]string
		require.NoError(t, sharedb.RunInTenantTx(ctx, pool, tn.String(), "agency_admin", func(c context.Context, tx pgx.Tx) error {
			var e error
			out, e = ContextTokens(c, tx, tn, ref)
			return e
		}))
		return out
	}

	t.Run("lease only: property and owner derived", func(t *testing.T) {
		got := resolve(tenant, DocumentRef{LeaseID: lease})
		assert.Equal(t, "Y5CW4", got["TENANT_CODE"])
		assert.Equal(t, "LSE-20260101-AB12CD34", got["LEASE_CODE"])
		assert.Equal(t, "Y5CW4-2PR5N-J", got["PROP_CODE"])
		assert.Equal(t, "Y5CW4-2PR5N-J", got["PROP"])
		assert.Equal(t, "P-36RGB", got["OWNER_CODE"])
	})
	t.Run("property only: owner derived, no lease", func(t *testing.T) {
		got := resolve(tenant, DocumentRef{PropertyID: prop})
		assert.Equal(t, "", got["LEASE_CODE"])
		assert.Equal(t, "P-36RGB", got["OWNER_CODE"])
	})
	t.Run("owner only", func(t *testing.T) {
		got := resolve(tenant, DocumentRef{OwnerID: owner})
		assert.Equal(t, "P-36RGB", got["OWNER_CODE"])
		assert.Equal(t, "", got["PROP_CODE"])
	})
	t.Run("no ref, no short_code: deterministic default agency code", func(t *testing.T) {
		other := domain.NewID()
		seedOrg(t, db, other)
		got := resolve(other, DocumentRef{})
		assert.Equal(t, DefaultAgencyCode(other), got["TENANT_CODE"])
	})
	t.Run("another tenant's ids resolve to nothing (RLS)", func(t *testing.T) {
		other := domain.NewID()
		seedOrg(t, db, other)
		got := resolve(other, DocumentRef{LeaseID: lease, PropertyID: prop, OwnerID: owner})
		assert.Equal(t, "", got["LEASE_CODE"])
		assert.Equal(t, "", got["PROP_CODE"])
		assert.Equal(t, "", got["OWNER_CODE"])
	})
	t.Run("pool repository exposes the agency code", func(t *testing.T) {
		code, err := NewPgxPoolRepository(pool).AgencyCode(ctx, tenant)
		require.NoError(t, err)
		assert.Equal(t, "Y5CW4", code)
	})
}

// upSQLStatements returns the goose Up statements of a migration file.
func upSQLStatements(t *testing.T, path string) []string {
	t.Helper()
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	up := strings.Split(string(raw), "-- +goose Down")[0]
	re := regexp.MustCompile(`(?s)-- \+goose StatementBegin(.*?)-- \+goose StatementEnd`)
	var out []string
	for _, m := range re.FindAllStringSubmatch(up, -1) {
		out = append(out, m[1])
	}
	require.NotEmpty(t, out)
	return out
}

func TestAgencyShortCodeBackfillMigration_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	db, _ := setupNumberingDB(t)

	mk := func(codes ...string) domain.ID {
		tn := domain.NewID()
		seedOrg(t, db, tn)
		for i, c := range codes {
			seedOwnerPropertyLease(t, db, tn, "P-"+domain.NewID().String()[:5]+string(rune('A'+i)), c, "LSE-"+tn.String()[:8]+string(rune('A'+i)))
		}
		return tn
	}
	uniform := mk("Y5CW4-AAAAA-1", "Y5CW4-BBBBB-2", "Y5CW4-CCCCC-3")
	mostly := mk("MOSTX-AAAAA-1", "MOSTX-BBBBB-2", "MOSTX-CCCCC-3", "MOSTX-DDDDD-4", "OTHER-EEEEE-5")
	mixed := mk("AAAAA-11111-1", "BBBBB-22222-2", "CCCCC-33333-3")
	noProps := mk()
	preset := mk("Y5CW4-PRESET-1")
	_, err := db.Exec(`UPDATE tenant.organizations SET company_info = '{"short_code":"KEEP"}' WHERE id = $1`, preset.String())
	require.NoError(t, err)

	for _, stmt := range upSQLStatements(t, "../../infrastructure/database/migrations/20261127134025_agency_short_code_backfill.sql") {
		_, err := db.Exec(stmt)
		require.NoError(t, err)
	}

	short := func(id domain.ID) string {
		var s sql.NullString
		require.NoError(t, db.QueryRow(`SELECT company_info->>'short_code' FROM tenant.organizations WHERE id = $1`, id.String()).Scan(&s))
		return s.String
	}
	assert.Equal(t, "Y5CW4", short(uniform), "all property codes share a prefix")
	assert.Equal(t, "", short(mixed), "no dominant prefix: left unset, default applies")
	assert.Equal(t, "", short(noProps))
	assert.Equal(t, "KEEP", short(preset), "an existing short_code is never overwritten")
	assert.Equal(t, "MOSTX", short(mostly), "4 of 5 (80%) share the prefix")
}
