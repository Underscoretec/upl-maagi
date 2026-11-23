//go:build integration

package handlers

// TestMain provisions ONE PostgreSQL testcontainer for the whole package, runs
// the full embedded Goose migration stack against it once, and exposes a single
// pgx pool (sharedOutboxPool) used by NewTestSetup to back the pgx OutboxStore.
//
// The financial handler tests use in-memory MOCK repositories, so the only real
// DB dependency is the transactional outbox — which the services require a
// concrete *outbox.OutboxStore for. This replaces the former in-memory sqlite
// GORM database (the last gorm.io/gorm importer in the financial module) with a
// real Postgres, matching production's pgx OutboxStore backend.
//
// The container runs as the `postgres` superuser (RLS-bypassing) — fine here,
// since the outbox is the only table touched and these tests are tenant-scoped
// via the in-memory mocks, not RLS.

import (
	"context"
	"database/sql"
	"log"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/lib/pq"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"maagi/internal/shared/infrastructure/database"
	sit "maagi/internal/shared/integration_tests"
)

// sharedOutboxPool is the pgx pool NewTestSetup uses to construct the pgx
// OutboxStore. Populated by TestMain; nil if setup failed (tests then t.Fatal
// via NewTestSetup).
var sharedOutboxPool *pgxpool.Pool

func TestMain(m *testing.M) {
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
		log.Fatalf("handlers: failed to start postgres testcontainer: %v", err)
	}

	dsn, err := pgC.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		_ = testcontainers.TerminateContainer(pgC)
		log.Fatalf("handlers: connection string: %v", err)
	}

	// Run the full embedded Goose stack against a raw connection.
	rawDB, err := sql.Open("postgres", dsn)
	if err != nil {
		_ = testcontainers.TerminateContainer(pgC)
		log.Fatalf("handlers: open raw db: %v", err)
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
		log.Fatalf("handlers: postgres did not become ready")
	}
	if err := sit.PrepareFreshSchema(ctx, rawDB, "maagi_test"); err != nil {
		_ = rawDB.Close()
		_ = testcontainers.TerminateContainer(pgC)
		log.Fatalf("handlers: prepare fresh schema: %v", err)
	}
	_ = rawDB.Close()

	pool, ppErr := database.NewPilotPgxPool(ctx, dsn)
	if ppErr != nil {
		_ = testcontainers.TerminateContainer(pgC)
		log.Fatalf("handlers: open pgx pool: %v", ppErr)
	}
	sharedOutboxPool = pool

	code := m.Run()

	sharedOutboxPool.Close()
	_ = testcontainers.TerminateContainer(pgC)
	os.Exit(code)
}

// ensureContainerRuntime points testcontainers at a Podman socket when
// DOCKER_HOST is unset and a known Podman socket exists (local macOS dev).
// No-op under Docker/CI.
func ensureContainerRuntime() {
	if os.Getenv("DOCKER_HOST") != "" {
		os.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true")
		return
	}
	for _, socket := range []string{
		os.Getenv("HOME") + "/.local/share/containers/podman/machine/podman.sock",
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
