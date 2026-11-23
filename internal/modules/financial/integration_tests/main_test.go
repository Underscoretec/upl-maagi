//go:build integration

package integration_tests

// TestMain provisions ONE PostgreSQL testcontainer for the whole package, runs
// the full embedded Goose migration stack against it once, and shares a single
// *sql.DB across every test via openTransactionTestDB.
//
// Why: the previous design pointed every test at the shared local dev database
// (host=localhost dbname=maagi_db). That is unavailable in CI, and even locally
// each test opened its own connection pool, exhausting Postgres
// (`FATAL: sorry, too many clients already`). A single migrated, disposable
// container is CI-safe and needs exactly one pool.
//
// The container runs as the `postgres` superuser, which — like the dev DB's
// superuser role — bypasses RLS, matching the isolation model these tests were
// written against.

import (
	"context"
	"database/sql"
	"log"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" sql driver
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	"maagi/internal/shared/infrastructure/database"
	sit "maagi/internal/shared/integration_tests"
)

// sharedTestDB is the single migrated connection handed to every test in this
// package. Populated by TestMain; nil if setup failed (tests then t.Fatal).
var sharedTestDB *sql.DB

// sharedPilotPool is the pgx pool the pgx-only write paths need (Phase 0 —
// §5.5a). Opened over the same testcontainer DSN as sharedTestDB. The package
// sets no execution role, so RunInTenantTx connects as the testcontainer
// superuser (no SET ROLE) — correct for these tests.
var sharedPilotPool *pgxpool.Pool

func TestMain(m *testing.M) {
	// Best-effort container-runtime detection for local Podman on macOS. In CI
	// (Docker available on the default socket) this is a no-op. Mirrors the
	// detection in internal/shared/integration_tests/base_integration_suite.go.
	ensureContainerRuntime()

	ctx := context.Background()

	pgC, err := tcpostgres.Run(ctx,
		"postgres:17-alpine",
		tcpostgres.WithDatabase("maagi_test"),
		tcpostgres.WithUsername("postgres"),
		tcpostgres.WithPassword("postgres"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).WithStartupTimeout(2*time.Minute),
		),
	)
	if err != nil {
		log.Fatalf("integration_tests: failed to start postgres testcontainer: %v", err)
	}

	dsn, err := pgC.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		_ = testcontainers.TerminateContainer(pgC)
		log.Fatalf("integration_tests: connection string: %v", err)
	}

	// Run the full embedded Goose stack against a raw connection.
	rawDB, err := sql.Open("pgx", dsn)
	if err != nil {
		_ = testcontainers.TerminateContainer(pgC)
		log.Fatalf("integration_tests: open raw db: %v", err)
	}
	ready := false
	for i := 0; i < 60; i++ {
		if rawDB.PingContext(ctx) == nil {
			ready = true
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if !ready {
		_ = rawDB.Close()
		_ = testcontainers.TerminateContainer(pgC)
		log.Fatalf("integration_tests: postgres did not become ready")
	}
	if err := sit.PrepareFreshSchema(ctx, rawDB, "maagi_test"); err != nil {
		_ = rawDB.Close()
		_ = testcontainers.TerminateContainer(pgC)
		log.Fatalf("integration_tests: prepare fresh schema: %v", err)
	}
	_ = rawDB.Close()

	sdb, err := sql.Open("pgx", dsn)
	if err != nil {
		_ = testcontainers.TerminateContainer(pgC)
		log.Fatalf("integration_tests: open *sql.DB: %v", err)
	}
	// Sequential tests share one pool; keep it modest so a leak can never
	// reproduce the old "too many clients" exhaustion.
	sdb.SetMaxOpenConns(10)
	sdb.SetMaxIdleConns(5)
	sharedTestDB = sdb

	pilotPool, ppErr := database.NewPilotPgxPool(ctx, dsn)
	if ppErr != nil {
		_ = testcontainers.TerminateContainer(pgC)
		log.Fatalf("integration_tests: open pilot pgx pool: %v", ppErr)
	}
	sharedPilotPool = pilotPool

	code := m.Run()

	sharedPilotPool.Close()
	_ = testcontainers.TerminateContainer(pgC)
	os.Exit(code)
}

// --- gorm-free seed/exec helpers (shared across the package) ---------------
//
// The former *gorm.DB handle supported `db.Exec(q, ?args).Error` and
// `dbQueryRow(db, q, ?args).Scan(&x)` with `?`-style placeholders. dbExec/dbQueryRow
// preserve those call shapes over *sql.DB and rebind `?` to the `$N` form the pgx
// driver requires, so the seed/cleanup SQL stays verbatim.

type execResult struct{ Error error }

func dbExec(db *sql.DB, query string, args ...any) execResult {
	_, err := db.Exec(rebind(query), args...)
	return execResult{Error: err}
}

func dbQueryRow(db *sql.DB, query string, args ...any) *sql.Row {
	return db.QueryRow(rebind(query), args...)
}

func dbQuery(db *sql.DB, query string, args ...any) (*sql.Rows, error) {
	return db.Query(rebind(query), args...)
}

func rebind(q string) string {
	var b strings.Builder
	n := 0
	for i := 0; i < len(q); i++ {
		if q[i] == '?' {
			n++
			b.WriteByte('$')
			b.WriteString(strconv.Itoa(n))
			continue
		}
		b.WriteByte(q[i])
	}
	return b.String()
}

// insertOwnerAccount/insertAgencyAccount/insertRenterAccount seed an account via
// its pgx repository (CreateCtx → InTenantTx keyed on the account's TenantID),
// replacing the former gorm `db.Create(acct)` superuser seed. The testcontainer
// runs as superuser so the tenant-scoped insert succeeds.
func insertOwnerAccount(t *testing.T, a *financialDomain.OwnerAccount) {
	t.Helper()
	require.NoError(t, financialRepos.NewOwnerAccountRepository(sharedPilotPool).Create(context.Background(), a))
}

func insertAgencyAccount(t *testing.T, a *financialDomain.AgencyAccount) {
	t.Helper()
	require.NoError(t, financialRepos.NewAgencyAccountRepository(sharedPilotPool).Create(context.Background(), a))
}

func insertRenterAccount(t *testing.T, a *financialDomain.RenterAccount) {
	t.Helper()
	require.NoError(t, financialRepos.NewRenterAccountRepository(sharedPilotPool).Create(context.Background(), a))
}

// ensureContainerRuntime points testcontainers at a Podman socket when DOCKER_HOST
// is unset and a known Podman socket exists (local macOS dev). No-op under Docker.
func ensureContainerRuntime() {
	if os.Getenv("DOCKER_HOST") != "" {
		os.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true")
		return
	}
	for _, socket := range []string{
		os.Getenv("HOME") + "/.local/share/containers/podman/machine/podman.sock",
		"/var/folders/r9/z0fvp1nx3wz0sjwx1mmtt4gr0000gn/T/podman/podman-machine-default-api.sock",
		"/tmp/podman/podman-machine-default-api.sock",
		"/run/user/1000/podman/podman.sock",
		"/run/podman/podman.sock",
	} {
		if socket == "" {
			continue
		}
		if _, err := os.Stat(socket); err == nil {
			os.Setenv("DOCKER_HOST", "unix://"+socket)
			os.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true")
			return
		}
	}
}
