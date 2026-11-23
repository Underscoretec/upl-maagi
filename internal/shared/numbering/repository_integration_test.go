//go:build integration

// Testcontainer integration test for the numbering repository. Spins up
// postgres:17-alpine, runs the full embedded Goose stack (incl. the
// create_numbering_schemes migration), then exercises the repo against real
// Postgres. Run: go test -tags integration ./internal/shared/numbering/ -run Integration
package numbering

import (
	"context"
	"database/sql"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
	sharedb "maagi/internal/shared/infrastructure/database"
)

// setupNumberingDB returns a database/sql handle (for seeding) plus a pgx pool over
// the SAME fresh, already-migrated database cloned from the shared package testbed
// (see TestMain) — no per-test container start or migration replay. The pgx pool
// backs the PgxPoolRepository under test; the *sql.DB is used only to seed FK rows.
func setupNumberingDB(t *testing.T) (*sql.DB, *pgxpool.Pool) {
	t.Helper()
	clone := testbed.CloneMigrated(t)
	pool, err := sharedb.NewPilotPgxPool(context.Background(), clone.DSN)
	require.NoError(t, err, "open pgx pool over the clone")
	t.Cleanup(pool.Close)
	return clone.SQL, pool
}

// seedOrg inserts a minimal tenant.organizations row (numbering_schemes.tenant_id FK).
func seedOrg(t *testing.T, db *sql.DB, id domain.ID) {
	t.Helper()
	s := id.String()
	_, err := db.Exec(`
		INSERT INTO tenant.organizations
			(id, tenant_id, name, slug, agency_type, status,
			 subscription, onboarding_state, company_info,
			 billing_info, payment_methods, localization, integrations,
			 created_by, updated_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, 'independent_agency', 'active',
			 '{}'::jsonb,'{}'::jsonb,'{}'::jsonb,
			 '{}'::jsonb,'[]'::jsonb,'{}'::jsonb,'[]'::jsonb,
			 $5, $6, NOW(), NOW())`,
		s, s, "Org "+s, "org-"+s, s, s)
	require.NoError(t, err)
}

func TestNumberingRepository_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	db, pool := setupNumberingDB(t)
	repo := NewPgxPoolRepository(pool)

	tenantID := domain.NewID()
	// The repo runs through InTenantTx; ArchiveScheme has no tenantID param and reads
	// it from the context (as the HTTP request does), so scope ctx to the tenant+role.
	ctx := sharedb.ContextWithUserRole(
		sharedb.ContextWithTenant(context.Background(), tenantID.String()), "agency_admin")
	seedOrg(t, db, tenantID)

	t.Run("no scheme yet returns nil", func(t *testing.T) {
		got, err := repo.GetActiveScheme(ctx, tenantID, DocumentTypeInvoice)
		require.NoError(t, err)
		assert.Nil(t, got, "a post-migration org has no seeded scheme; caller falls back to DefaultScheme")
	})

	t.Run("save + get active", func(t *testing.T) {
		s := DefaultScheme(DocumentTypeInvoice)
		s.TenantID = tenantID
		s.CreatedBy = tenantID
		require.NoError(t, repo.SaveScheme(ctx, s))

		got, err := repo.GetActiveScheme(ctx, tenantID, DocumentTypeInvoice)
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Equal(t, "INV-{RENTER_CODE}-{YYYY}-{SEQ}", got.Template)
		assert.False(t, got.Confirmed)
	})

	t.Run("sequence is monotonic per scope and isolated across scopes", func(t *testing.T) {
		v1, err := repo.NextSequenceValue(ctx, tenantID, DocumentTypeInvoice, "2026")
		require.NoError(t, err)
		v2, err := repo.NextSequenceValue(ctx, tenantID, DocumentTypeInvoice, "2026")
		require.NoError(t, err)
		v3, err := repo.NextSequenceValue(ctx, tenantID, DocumentTypeInvoice, "2026")
		require.NoError(t, err)
		assert.Equal(t, []int64{1, 2, 3}, []int64{v1, v2, v3})

		// A different scope (e.g. next year) starts fresh.
		other, err := repo.NextSequenceValue(ctx, tenantID, DocumentTypeInvoice, "2027")
		require.NoError(t, err)
		assert.Equal(t, int64(1), other)
	})

	t.Run("set sequence value then next returns it", func(t *testing.T) {
		require.NoError(t, repo.SetSequenceValue(ctx, tenantID, DocumentTypeInvoice, "2028", 500))
		v, err := repo.NextSequenceValue(ctx, tenantID, DocumentTypeInvoice, "2028")
		require.NoError(t, err)
		assert.Equal(t, int64(500), v)
	})

	t.Run("versioning: archive + save new; history preserved", func(t *testing.T) {
		active, err := repo.GetActiveScheme(ctx, tenantID, DocumentTypeInvoice)
		require.NoError(t, err)
		require.NotNil(t, active)

		require.NoError(t, repo.ArchiveScheme(ctx, active.ID))

		next := &NumberingScheme{
			TenantID: tenantID, DocumentType: DocumentTypeInvoice,
			Template: "FAC-{YYYY}-{SEQ:5}", Prefix: "FAC",
			SeqResetMode: ResetYearly, SeqPadding: 5, CreatedBy: tenantID,
		}
		require.NoError(t, repo.SaveScheme(ctx, next))

		got, err := repo.GetActiveScheme(ctx, tenantID, DocumentTypeInvoice)
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Equal(t, "FAC-{YYYY}-{SEQ:5}", got.Template, "newest active scheme wins")

		hist, err := repo.ListSchemeHistory(ctx, tenantID, DocumentTypeInvoice)
		require.NoError(t, err)
		assert.GreaterOrEqual(t, len(hist), 2, "archived + active both present in history")
	})

	t.Run("set confirmed flips the active scheme flag", func(t *testing.T) {
		require.NoError(t, repo.SetConfirmed(ctx, tenantID, DocumentTypeInvoice, true))
		got, err := repo.GetActiveScheme(ctx, tenantID, DocumentTypeInvoice)
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.True(t, got.Confirmed)
	})
}
