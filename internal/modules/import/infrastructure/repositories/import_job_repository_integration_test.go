//go:build integration

package repositories

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"
	sharedb "maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/outbox"
	sit "maagi/internal/shared/integration_tests"
)

// GORM-exit: validates the sqlc/pgx import job repository against real Postgres with RLS
// — full CRUD + filters + the Save() path that writes the job and its domain events to
// the outbox atomically inside one InTenantTx. import.import_jobs is FORCE RLS,
// so the repo's InTenantTx (SET ROLE app_user + tenant GUC) is exercised end-to-end.
func TestImportJobRepository_Integration(t *testing.T) {
	tb, err := sit.NewTestbed(context.Background())
	require.NoError(t, err, "start testbed")
	defer tb.Close()

	clone := tb.CloneMigrated(t)
	pool, err := pgxpool.New(context.Background(), clone.DSN)
	require.NoError(t, err, "pgx pool from clone DSN")
	defer pool.Close()

	tenantID := domain.NewID()
	userID := domain.NewID()
	seedImportOrg(t, pool, tenantID)
	seedImportUser(t, pool, userID, tenantID)

	repo := NewPostgresImportJobRepository(pool, outbox.NewOutboxStorePgx(pool))
	// The repo reads tenant/role from ctx (as the request middleware sets them).
	ctx := sharedb.ContextWithUserRole(
		sharedb.ContextWithTenant(context.Background(), tenantID.String()), "agency_admin")

	// Create (no events published on this path).
	job, err := importDomain.NewImportJob(importDomain.ImportJobTypeOwners, "owners.csv", 10, tenantID, userID)
	require.NoError(t, err)
	job.ClearEvents()
	require.NoError(t, repo.Create(ctx, job))

	// FindByID round-trips the projection.
	got, err := repo.FindByID(ctx, job.ID, tenantID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "owners.csv", got.FileName)
	assert.Equal(t, importDomain.ImportJobTypeOwners, got.Type)
	assert.Equal(t, 10, got.TotalRecords)
	assert.Equal(t, importDomain.ImportJobStatusPending, got.Status)
	assert.Equal(t, userID, got.CreatedBy)

	// List / GetByStatus / GetByType / Count.
	all, err := repo.List(ctx, tenantID, importDomain.ImportJobFilters{})
	require.NoError(t, err)
	require.Len(t, all, 1)
	assert.Equal(t, job.ID, all[0].ID)

	byStatus, err := repo.GetByStatus(ctx, tenantID, importDomain.ImportJobStatusPending)
	require.NoError(t, err)
	assert.Len(t, byStatus, 1)

	byType, err := repo.GetByType(ctx, tenantID, importDomain.ImportJobTypeOwners)
	require.NoError(t, err)
	assert.Len(t, byType, 1)

	cnt, err := repo.Count(ctx, tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(1), cnt)

	// Filtered list: a non-matching status returns nothing.
	none, err := repo.List(ctx, tenantID, importDomain.ImportJobFilters{
		Status: statusPtr(importDomain.ImportJobStatusCompleted),
	})
	require.NoError(t, err)
	assert.Empty(t, none)

	// Save() update path + atomic outbox: StartProcessing bumps UpdatedAt and emits a
	// status-changed event; Save writes the row update + the outbox row in one tx.
	require.NoError(t, got.StartProcessing())
	require.NoError(t, repo.Save(ctx, got))

	reloaded, err := repo.FindByID(ctx, job.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, importDomain.ImportJobStatusProcessing, reloaded.Status)

	// The domain event landed in the outbox (same tx as the job update).
	var outboxCount int
	require.NoError(t, pool.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM messaging.event_outbox WHERE aggregate_id = $1::uuid`,
		job.ID.String()).Scan(&outboxCount))
	assert.GreaterOrEqual(t, outboxCount, 1, "StartProcessing event must be in the outbox")

	// Delete removes it; a second delete is a not-found.
	require.NoError(t, repo.Delete(ctx, job.ID, tenantID))
	_, err = repo.FindByID(ctx, job.ID, tenantID)
	require.Error(t, err, "deleted job must not be found")
	assert.Error(t, repo.Delete(ctx, job.ID, tenantID), "second delete is not-found")
}

// TestImportJobRepository_OpeningBalanceTypes_Integration persists an import job of EACH opening-balance
// type through the REAL save path, proving the DB check constraint (chk_import_jobs_type) accepts them —
// the gate that failed in staging for owner_opening_balances even after the Go-side validity + orchestrator
// mapping were fixed (#1217/#1218). A pure-Go test can't catch a missing DB constraint entry; this one does.
// Table-driven over both opening-balance types so neither can regress.
func TestImportJobRepository_OpeningBalanceTypes_Integration(t *testing.T) {
	tb, err := sit.NewTestbed(context.Background())
	require.NoError(t, err, "start testbed")
	defer tb.Close()

	clone := tb.CloneMigrated(t)
	pool, err := pgxpool.New(context.Background(), clone.DSN)
	require.NoError(t, err, "pgx pool from clone DSN")
	defer pool.Close()

	tenantID := domain.NewID()
	userID := domain.NewID()
	seedImportOrg(t, pool, tenantID)
	seedImportUser(t, pool, userID, tenantID)

	repo := NewPostgresImportJobRepository(pool, outbox.NewOutboxStorePgx(pool))
	ctx := sharedb.ContextWithUserRole(
		sharedb.ContextWithTenant(context.Background(), tenantID.String()), "agency_admin")

	for _, jt := range []importDomain.ImportJobType{
		importDomain.ImportJobType("renter_opening_balances"),
		importDomain.ImportJobType("owner_opening_balances"),
	} {
		t.Run(string(jt), func(t *testing.T) {
			// Go validity (validTypes) — the gate #1218 fixed.
			job, err := importDomain.NewImportJob(jt, string(jt)+".csv", 5, tenantID, userID)
			require.NoError(t, err, "NewImportJob must accept %q", jt)
			job.ClearEvents()

			// DB check constraint (chk_import_jobs_type) — the gate this migration fixes. Create persists
			// the row; a missing constraint entry fails here with SQLSTATE 23514 (the staging error).
			require.NoError(t, repo.Create(ctx, job),
				"import_jobs chk_import_jobs_type must accept %q", jt)

			got, err := repo.FindByID(ctx, job.ID, tenantID)
			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Equal(t, jt, got.Type)

			byType, err := repo.GetByType(ctx, tenantID, jt)
			require.NoError(t, err)
			assert.Len(t, byType, 1)
		})
	}
}

func statusPtr(s importDomain.ImportJobStatus) *importDomain.ImportJobStatus { return &s }

// seedImportOrg inserts a minimal tenant.organizations row (import_jobs.tenant_id FK)
// via a direct superuser pool.Exec (bypasses RLS).
func seedImportOrg(t *testing.T, pool *pgxpool.Pool, tenantID domain.ID) {
	t.Helper()
	id := tenantID.String()
	_, err := pool.Exec(context.Background(), `
		INSERT INTO tenant.organizations
			(id, tenant_id, name, slug, agency_type, status,
			 subscription, onboarding_state, company_info,
			 billing_info, payment_methods, localization, integrations,
			 created_by, updated_by, created_at, updated_at)
		VALUES ($1, $1, $2, $3, 'independent_agency', 'active',
			 '{}'::jsonb,'{}'::jsonb,'{}'::jsonb,
			 '{}'::jsonb,'[]'::jsonb,'{}'::jsonb,'[]'::jsonb,
			 $1, $1, NOW(), NOW())
		ON CONFLICT (id) DO NOTHING`,
		id, "Import Test Org "+id, "org-"+id)
	require.NoError(t, err, "seed tenant.organizations")
}

// seedImportUser inserts a identity.users row (import_jobs.created_by FK) under
// the tenant, via a direct superuser pool.Exec (bypasses RLS).
func seedImportUser(t *testing.T, pool *pgxpool.Pool, userID, tenantID domain.ID) {
	t.Helper()
	uid := userID.String()
	_, err := pool.Exec(context.Background(), `
		INSERT INTO identity.users (id, tenant_id, email, password_hash, status)
		VALUES ($1, $2, $3, 'x', 'active')
		ON CONFLICT (id) DO NOTHING`,
		uid, tenantID.String(), "import-"+uid+"@test.local")
	require.NoError(t, err, "seed identity.users")
}
