//go:build integration

// RLS coverage guard: every table that carries tenant_id must have row-level
// security enabled, FORCEd (so the table owner cannot bypass it) and at least one
// policy. Tables that are deliberately outside RLS are listed in rlsExempt with the
// reason; anything else failing the check is a new gap. Also checks the
// behaviour 20261123180112_close_rls_gaps.sql fixed: the payment batch policies
// now match the app's agency setting, and the report result cleanup can still find
// expired results across agencies through its SECURITY DEFINER function.
package migrations

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
)

// rlsExempt lists tables with tenant_id that are deliberately not under RLS.
// Monthly audit partitions (audit.audit_events_YYYY_MM) are matched by prefix:
// they inherit the parent's policy when read through audit.audit_events.
var rlsExempt = map[string]string{
	"messaging.event_inbox":  "cross-agency event bus (outbox pattern), read by the relay",
	"messaging.event_outbox": "cross-agency event bus (outbox pattern), read by the relay",
}

func TestEveryAgencyTableIsUnderForcedRLS(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	ctx := context.Background()
	container, superDSN := startMigratedPostgres(ctx, t)
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(container) })

	superDB, err := sql.Open("postgres", superDSN)
	require.NoError(t, err)
	t.Cleanup(func() { _ = superDB.Close() })

	rows, err := superDB.QueryContext(ctx, `
		SELECT n.nspname || '.' || c.relname,
		       c.relrowsecurity, c.relforcerowsecurity,
		       (SELECT count(*) FROM pg_policies p WHERE p.schemaname = n.nspname AND p.tablename = c.relname)
		FROM pg_class c
		JOIN pg_namespace n ON n.oid = c.relnamespace
		JOIN pg_attribute a ON a.attrelid = c.oid AND a.attname = 'tenant_id' AND NOT a.attisdropped
		WHERE c.relkind IN ('r', 'p')
		  AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'public', 'river')
		ORDER BY 1`)
	require.NoError(t, err)
	defer rows.Close()

	var gaps []string
	checked := 0
	for rows.Next() {
		var table string
		var enabled, forced bool
		var policies int
		require.NoError(t, rows.Scan(&table, &enabled, &forced, &policies))
		checked++
		if _, ok := rlsExempt[table]; ok || strings.HasPrefix(table, "audit.audit_events_") {
			continue
		}
		if !enabled || !forced || policies == 0 {
			gaps = append(gaps, table)
		}
	}
	require.NoError(t, rows.Err())
	require.Greater(t, checked, 100, "the scan found too few agency tables; the query is likely wrong")
	assert.Empty(t, gaps,
		"tables with tenant_id must have RLS enabled, FORCEd and a tenant_isolation policy "+
			"(or be listed in rlsExempt with the reason)")
}

func TestPaymentBatchesAndReportCleanupUnderRLS(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	ctx := context.Background()
	container, superDSN := startMigratedPostgres(ctx, t)
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(container) })

	superDB, err := sql.Open("postgres", superDSN)
	require.NoError(t, err)
	t.Cleanup(func() { _ = superDB.Close() })

	tenantA, tenantB := uuid.New(), uuid.New()
	batchA := uuid.New()
	_, err = superDB.ExecContext(ctx,
		`INSERT INTO financial.payment_batches (id, tenant_id) VALUES ($1, $2), ($3, $4)`,
		batchA, tenantA, uuid.New(), tenantB)
	require.NoError(t, err)

	past := time.Now().Add(-time.Hour)
	expiredA, expiredB, liveA := uuid.New(), uuid.New(), uuid.New()
	user := uuid.New()
	for _, r := range []struct {
		id, tenant uuid.UUID
		expires    time.Time
	}{{expiredA, tenantA, past}, {expiredB, tenantB, past}, {liveA, tenantA, time.Now().Add(time.Hour)}} {
		_, err = superDB.ExecContext(ctx, `
			INSERT INTO reporting.report_executions
			    (id, tenant_id, created_by, updated_by, executed_by, result_expires_at, output_path)
			VALUES ($1, $2, $3, $3, $3, $4, $5)`,
			r.id, r.tenant, user, r.expires, "reports/"+r.id.String()+".csv")
		require.NoError(t, err)
	}

	appDB, err := sql.Open("postgres", dsnAs(container, ctx, t, "maagi_app", maagiAppPass, pgDBName))
	require.NoError(t, err)
	t.Cleanup(func() { _ = appDB.Close() })

	t.Run("an agency sees its own payment batches, not another's", func(t *testing.T) {
		conn := openTenantConn(t, appDB, tenantA)
		defer conn.Close()
		var ids []uuid.UUID
		rows, err := conn.QueryContext(ctx, `SELECT id FROM financial.payment_batches`)
		require.NoError(t, err)
		for rows.Next() {
			var id uuid.UUID
			require.NoError(t, rows.Scan(&id))
			ids = append(ids, id)
		}
		require.NoError(t, rows.Close())
		assert.Equal(t, []uuid.UUID{batchA}, ids)

		_, err = conn.ExecContext(ctx,
			`INSERT INTO financial.payment_batches (tenant_id) VALUES ($1)`, tenantB)
		assert.Error(t, err, "writing a batch for another agency must be refused")
	})

	t.Run("an agency sees only its own report executions", func(t *testing.T) {
		conn := openTenantConn(t, appDB, tenantA)
		defer conn.Close()
		var n int
		require.NoError(t, conn.QueryRowContext(ctx, `SELECT count(*) FROM reporting.report_executions`).Scan(&n))
		assert.Equal(t, 2, n)
	})

	t.Run("the cleanup finds expired results across agencies with no agency set", func(t *testing.T) {
		conn, err := appDB.Conn(ctx)
		require.NoError(t, err)
		defer conn.Close()
		_, err = conn.ExecContext(ctx, "SET ROLE app_user")
		require.NoError(t, err)
		// The pool may hand back a connection an earlier subtest pinned to an agency.
		_, err = conn.ExecContext(ctx, `SELECT set_config('app.current_tenant_id', '', false)`)
		require.NoError(t, err)

		var direct int
		require.NoError(t, conn.QueryRowContext(ctx, `SELECT count(*) FROM reporting.report_executions`).Scan(&direct))
		assert.Zero(t, direct, "with no agency set, RLS hides every execution")

		rows, err := conn.QueryContext(ctx,
			`SELECT id, tenant_id FROM reporting.find_expired_report_results(now(), 10)`)
		require.NoError(t, err)
		found := map[uuid.UUID]uuid.UUID{}
		for rows.Next() {
			var id, tenant uuid.UUID
			require.NoError(t, rows.Scan(&id, &tenant))
			found[id] = tenant
		}
		require.NoError(t, rows.Close())
		assert.Equal(t, map[uuid.UUID]uuid.UUID{expiredA: tenantA, expiredB: tenantB}, found)
	})
}
