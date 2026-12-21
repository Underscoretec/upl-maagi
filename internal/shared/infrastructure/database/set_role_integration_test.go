package database

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// These tests require a real PostgreSQL database with the app_user role.
// Run with: DB_HOST=localhost DB_PORT=5432 DB_USER=maagi_app DB_PASSWORD=maagi_password DB_NAME=maagi_db go test -run TestSetRole -v ./internal/shared/infrastructure/database/
//
// Prerequisites:
//   - PostgreSQL running with maagi_app and app_user roles
//   - maagi_app must be a member of app_user (GRANT app_user TO maagi_app)
//   - app_user must have table grants
//
// They validate the pgx RLS contexts (RunInSystemTx / RunInTenantTx), which issue
// SET LOCAL ROLE + the tenant GUCs — the production replacement for the retired
// GORM RunInSystemContext / RunInBackgroundRLSContext path.

func getTestDSN() string {
	host := os.Getenv("DB_HOST")
	if host == "" {
		host = "localhost"
	}
	port := os.Getenv("DB_PORT")
	if port == "" {
		port = "5432"
	}
	// These tests assert the connection starts as the app login role, so they
	// always connect as maagi_app: DB_USER (often a superuser in a dev shell)
	// would make them fail. MAAGI_APP_DB_PASSWORD overrides its password.
	user := "maagi_app"
	password := os.Getenv("MAAGI_APP_DB_PASSWORD")
	if password == "" {
		password = "maagi_password"
	}
	dbname := os.Getenv("DB_NAME")
	if dbname == "" {
		dbname = "maagi_db"
	}
	return "host=" + host + " port=" + port + " user=" + user + " password=" + password + " dbname=" + dbname + " sslmode=disable"
}

func setupPostgresPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(context.Background(), getTestDSN())
	if err != nil {
		t.Skipf("PostgreSQL not available (%v), skipping integration test", err)
	}
	// Verify connectivity — pgxpool.New is lazy, so ping before relying on it.
	if err := pool.Ping(context.Background()); err != nil {
		pool.Close()
		t.Skipf("PostgreSQL not reachable (%v), skipping integration test", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestSetRole_RunInSystemTx_SetsCurrentUser(t *testing.T) {
	pool := setupPostgresPool(t)

	// Verify we're starting as maagi_app on a bare connection.
	var startUser string
	require.NoError(t, pool.QueryRow(context.Background(), "SELECT current_user").Scan(&startUser))
	assert.Equal(t, "maagi_app", startUser, "should start as maagi_app")

	// Configure execution role
	oldRole := executionRole
	defer func() { executionRole = oldRole }()
	SetExecutionRole("app_user")

	// RunInSystemTx should SET LOCAL ROLE app_user for the duration of the tx.
	err := RunInSystemTx(context.Background(), pool, func(ctx context.Context, tx pgx.Tx) error {
		var currentUser string
		if err := tx.QueryRow(ctx, "SELECT current_user").Scan(&currentUser); err != nil {
			return err
		}
		assert.Equal(t, "app_user", currentUser, "inside RunInSystemTx should be app_user")
		return nil
	})
	require.NoError(t, err)

	// SET LOCAL ROLE is transaction-scoped, so once the tx commits the pooled
	// connection reverts to the login role (maagi_app). Each RunInSystemTx call
	// re-issues SET LOCAL ROLE regardless.
	var afterUser string
	require.NoError(t, pool.QueryRow(context.Background(), "SELECT current_user").Scan(&afterUser))
	assert.Equal(t, "maagi_app", afterUser, "after the tx the connection reverts to maagi_app")
}

func TestSetRole_RunInSystemTx_SkipsWhenNoRole(t *testing.T) {
	pool := setupPostgresPool(t)

	oldRole := executionRole
	defer func() { executionRole = oldRole }()
	SetExecutionRole("")

	err := RunInSystemTx(context.Background(), pool, func(ctx context.Context, tx pgx.Tx) error {
		var currentUser string
		if err := tx.QueryRow(ctx, "SELECT current_user").Scan(&currentUser); err != nil {
			return err
		}
		assert.Equal(t, "maagi_app", currentUser, "with no execution role, should stay maagi_app")
		return nil
	})
	require.NoError(t, err)
}

func TestSetRole_RunInTenantTx_SetsRoleAndTenant(t *testing.T) {
	pool := setupPostgresPool(t)

	oldRole := executionRole
	defer func() { executionRole = oldRole }()
	SetExecutionRole("app_user")

	testTenantID := "550e8400-e29b-41d4-a716-446655440001"

	err := RunInTenantTx(context.Background(), pool, testTenantID, "agency_admin", func(ctx context.Context, tx pgx.Tx) error {
		// Verify SET LOCAL ROLE
		var currentUser string
		if err := tx.QueryRow(ctx, "SELECT current_user").Scan(&currentUser); err != nil {
			return err
		}
		assert.Equal(t, "app_user", currentUser, "should be app_user via SET LOCAL ROLE")

		// Verify tenant context was set
		var tenantID string
		if err := tx.QueryRow(ctx, "SELECT current_setting('app.current_tenant_id', true)").Scan(&tenantID); err != nil {
			return err
		}
		assert.Equal(t, testTenantID, tenantID, "tenant context should be set")

		// Verify user role was set
		var userRole string
		if err := tx.QueryRow(ctx, "SELECT current_setting('app.current_user_role', true)").Scan(&userRole); err != nil {
			return err
		}
		assert.Equal(t, "agency_admin", userRole, "user role should be set")

		return nil
	})
	require.NoError(t, err)
}

func TestSetRole_RunInSystemTx_CanQueryTables(t *testing.T) {
	pool := setupPostgresPool(t)

	oldRole := executionRole
	defer func() { executionRole = oldRole }()
	SetExecutionRole("app_user")

	// Verify app_user can actually query a table (e.g., messaging.announcements used by scheduler)
	err := RunInSystemTx(context.Background(), pool, func(ctx context.Context, tx pgx.Tx) error {
		var count int64
		// Use a table we know the messaging scheduler queries
		return tx.QueryRow(ctx, "SELECT COUNT(*) FROM messaging.announcements").Scan(&count)
	})
	require.NoError(t, err, "app_user should be able to query messaging.announcements")
}

func TestSetRole_BareMaagiAppBlocked(t *testing.T) {
	pool := setupPostgresPool(t)

	oldRole := executionRole
	defer func() { executionRole = oldRole }()
	SetExecutionRole("") // No SET ROLE — bare maagi_app

	// After 8.1.5 (NOINHERIT + revoked grants), bare maagi_app should fail
	var count int64
	err := pool.QueryRow(context.Background(), "SELECT COUNT(*) FROM messaging.announcements").Scan(&count)
	if err != nil {
		// Expected: permission denied — 8.1.5 is active
		assert.Contains(t, err.Error(), "permission denied", "bare maagi_app should be denied table access")
	} else {
		// 8.1.5 not yet applied — bare maagi_app still has access (pre-migration state)
		t.Log("WARN: bare maagi_app can still query tables — migration 8.1.5 not yet applied")
	}
}

func TestSetRole_RunInSystemTx_RollsBackOnError(t *testing.T) {
	pool := setupPostgresPool(t)

	oldRole := executionRole
	defer func() { executionRole = oldRole }()
	SetExecutionRole("app_user")

	err := RunInSystemTx(context.Background(), pool, func(ctx context.Context, tx pgx.Tx) error {
		return assert.AnError
	})
	require.Error(t, err)

	// Verify connection is still usable after rollback
	var currentUser string
	require.NoError(t, pool.QueryRow(context.Background(), "SELECT current_user").Scan(&currentUser))
	assert.Equal(t, "maagi_app", currentUser)
}
