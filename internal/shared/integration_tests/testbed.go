package integration_tests

// Testbed is the shared, migrate-once integration-database harness. It starts ONE
// postgres testcontainer, runs the full embedded Goose stack exactly once into a
// template database, and hands each test a fast, isolated clone of that template
// via CREATE DATABASE ... TEMPLATE (a millisecond file copy). Consuming packages
// create a single Testbed in their TestMain and call CloneMigrated / CloneBare
// per test.
//
// This replaces the per-test `SetupTestDatabase + NewGooseMigrator().Up()` dance
// (one container + one full ~426-file migration replay per test) with one
// container + one migration for the whole package. See docs and the numbering /
// sqlc_pilot packages for usage.
//
// Not a _test.go file on purpose: it is a reusable helper (like
// base_integration_suite.go) so any integration package can import it, and it
// must compile in both `-tags integration` and untagged builds.

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	appdb "maagi/internal/infrastructure/database"
	"maagi/internal/infrastructure/seed"
)

const testbedTemplateDB = "maagi_it_template"

// testbedBootstrapSQL creates the app roles + extensions the schema depends on, as the
// superuser, before Goose runs. Idempotent (safe pre-baseline where migrations also
// create them; required post-baseline where the baseline assumes they pre-exist).
// Attributes MUST match the (archived) role-creating migrations exactly — the
// idempotent create no-ops if the role pre-exists, so wrong attributes would stick.
const testbedBootstrapSQL = `
DO $$ BEGIN CREATE ROLE migration_role LOGIN NOINHERIT BYPASSRLS PASSWORD 'migration'; EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN CREATE ROLE app_user     NOLOGIN NOBYPASSRLS; EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN CREATE ROLE app_readonly NOLOGIN NOBYPASSRLS; EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN CREATE ROLE maagi_app    LOGIN PASSWORD 'maagi_password' NOSUPERUSER NOCREATEDB NOCREATEROLE; EXCEPTION WHEN duplicate_object THEN NULL; END $$;
GRANT CREATE, CONNECT ON DATABASE ` + testbedTemplateDB + ` TO migration_role;
GRANT CREATE, USAGE ON SCHEMA public TO migration_role;
-- Role memberships (cluster-level; NOT captured by pg_dump, so absent from the
-- baseline). maagi_app must be able to SET ROLE app_user/app_readonly (the app's
-- DB_EXECUTION_ROLE path + the RLS/role-parity integration tests). INHERIT FALSE
-- so maagi_app gains those privileges only via an explicit SET ROLE.
GRANT app_user     TO maagi_app      WITH INHERIT FALSE, SET TRUE;
GRANT app_readonly TO maagi_app      WITH INHERIT FALSE, SET TRUE;
GRANT app_user     TO migration_role WITH INHERIT FALSE, SET TRUE;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp" WITH SCHEMA public;
CREATE EXTENSION IF NOT EXISTS btree_gin   WITH SCHEMA public;
CREATE EXTENSION IF NOT EXISTS pg_trgm     WITH SCHEMA public;
`

// Shared-template env (CI-speed "Move 1"). When MAAGI_IT_SHARED_HOST is set, the
// make target has already started ONE postgres container and built the migrated
// template once (via cmd/ittemplate) for the whole suite run; NewTestbed then just
// connects to it and clones — no per-package container start, no per-package
// ~450-migration replay. When the env is absent (e.g. a direct `go test ./pkg`),
// NewTestbed falls back to the original per-package owned container, so local
// single-package runs are unchanged.
const (
	envSharedHost = "MAAGI_IT_SHARED_HOST"
	envSharedPort = "MAAGI_IT_SHARED_PORT"
)

// IsolatedDB is a per-test database cloned from the testbed. It carries a
// database/sql handle and the DSN the test needs; the underlying database is
// dropped and the pool closed automatically on test cleanup. Tests that need pgx
// open their own pool from DSN (e.g. database.NewPilotPgxPool(ctx, iso.DSN)).
type IsolatedDB struct {
	SQL *sql.DB
	DSN string
}

// Testbed owns the shared container + migrated template for one test package.
type Testbed struct {
	container testcontainers.Container
	host      string
	port      string
	adminDB   *sql.DB // superuser conn to the default DB, for CREATE/DROP DATABASE
}

// cloneCounter is process-global so every clone name is unique regardless of how
// many Testbeds a package creates (see clone()).
var cloneCounter int64

// NewTestbed returns a migrate-once integration harness. In SHARED mode
// (MAAGI_IT_SHARED_HOST set — the `make test-integration` path) it connects to the
// suite-wide container whose template cmd/ittemplate already built, doing no
// container start and no migration. Otherwise it OWNS a fresh container and
// migrates the full Goose stack once into a template (the original behaviour, kept
// for direct `go test ./pkg` runs). Call it from a package TestMain and Close() it
// after m.Run().
func NewTestbed(ctx context.Context) (*Testbed, error) {
	if host := os.Getenv(envSharedHost); host != "" {
		return newSharedTestbed(ctx, host, os.Getenv(envSharedPort))
	}
	return newOwnedTestbed(ctx)
}

// newOwnedTestbed starts a per-package container and builds its template.
func newOwnedTestbed(ctx context.Context) (*Testbed, error) {
	// Container-runtime resolution is deliberately NOT done here: no hardcoded
	// socket paths. The Makefile (`make test-integration`) resolves DOCKER_HOST
	// for whichever runtime is present — Docker's /var/run/docker.sock or the
	// durable Podman socket via scripts/podman-docker-socket.sh — and exports it,
	// and CI sets it explicitly. testcontainers reads DOCKER_HOST (and its own
	// standard detection) from the environment, so this works on both Podman and
	// Docker with nothing hardcoded. Run these tests via `make test-integration`
	// (or set DOCKER_HOST yourself).
	pgC, host, port, err := startPostgresContainer(ctx)
	if err != nil {
		return nil, err
	}

	tb := &Testbed{container: pgC, host: host, port: port}
	if err := tb.connectAdmin(ctx); err != nil {
		_ = testcontainers.TerminateContainer(pgC)
		return nil, err
	}
	if err := tb.buildTemplate(ctx); err != nil {
		_ = tb.adminDB.Close()
		_ = testcontainers.TerminateContainer(pgC)
		return nil, err
	}
	return tb, nil
}

// newSharedTestbed connects to the suite-wide container (started + templated by
// cmd/ittemplate). It owns no container and runs no migrations.
func newSharedTestbed(ctx context.Context, host, port string) (*Testbed, error) {
	tb := &Testbed{host: host, port: port} // container stays nil — the make target owns it
	if err := tb.connectAdmin(ctx); err != nil {
		return nil, err
	}
	return tb, nil
}

// startPostgresContainer starts the throwaway postgres testcontainer used by both
// the owned-testbed path and cmd/ittemplate's shared-template builder.
func startPostgresContainer(ctx context.Context) (testcontainers.Container, string, string, error) {
	pgC, err := tcpostgres.Run(ctx,
		"postgres:17-alpine",
		tcpostgres.WithDatabase("maagi_test"),
		tcpostgres.WithUsername("postgres"),
		tcpostgres.WithPassword("postgres"),
		// Throwaway test DB: turn off durability. The ~450-file Goose replay that
		// builds the template is DDL-write-heavy, so skipping fsync / WAL flushing
		// is a free, safe speedup here (data loss on crash is irrelevant for a
		// disposable container). The postgres entrypoint prepends `postgres` to
		// leading `-c …` args, so these become server flags.
		testcontainers.WithCmd(
			"-c", "fsync=off",
			"-c", "synchronous_commit=off",
			"-c", "full_page_writes=off",
		),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).WithStartupTimeout(2*time.Minute),
		),
	)
	if err != nil {
		return nil, "", "", fmt.Errorf("testbed: start postgres testcontainer: %w", err)
	}
	host, err := pgC.Host(ctx)
	if err != nil {
		_ = testcontainers.TerminateContainer(pgC)
		return nil, "", "", fmt.Errorf("testbed: container host: %w", err)
	}
	port, err := pgC.MappedPort(ctx, "5432/tcp")
	if err != nil {
		_ = testcontainers.TerminateContainer(pgC)
		return nil, "", "", fmt.Errorf("testbed: mapped port: %w", err)
	}
	return pgC, host, port.Port(), nil
}

// connectAdmin opens + waits on the superuser connection to the default database.
func (tb *Testbed) connectAdmin(ctx context.Context) error {
	adminDB, err := sql.Open("postgres", tb.dsnFor("maagi_test"))
	if err != nil {
		return fmt.Errorf("testbed: open admin db: %w", err)
	}
	for i := 0; i < 60; i++ {
		if adminDB.PingContext(ctx) == nil {
			tb.adminDB = adminDB
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	_ = adminDB.Close()
	return fmt.Errorf("testbed: postgres did not become ready")
}

// buildTemplate creates the template database and runs the full embedded Goose
// stack into it exactly once. Exported-equivalent for cmd/ittemplate via
// BuildSharedTemplate.
func (tb *Testbed) buildTemplate(ctx context.Context) error {
	if _, err := tb.adminDB.ExecContext(ctx, "CREATE DATABASE "+testbedTemplateDB); err != nil {
		return fmt.Errorf("testbed: create template db: %w", err)
	}
	tmplDB, err := sql.Open("postgres", tb.dsnFor(testbedTemplateDB))
	if err != nil {
		return fmt.Errorf("testbed: open template db: %w", err)
	}
	// Bootstrap layer: the app roles + extensions must exist before the embedded
	// Goose stack runs. Today this is a harmless no-op pre-step (the role/extension
	// migrations are idempotent); after the baseline cutover it is REQUIRED, because
	// the baseline assumes roles/extensions pre-exist (they're archived out of goose).
	if _, err := tmplDB.ExecContext(ctx, testbedBootstrapSQL); err != nil {
		_ = tmplDB.Close()
		return fmt.Errorf("testbed: bootstrap roles/extensions: %w", err)
	}
	if err := appdb.NewGooseMigrator(tmplDB, nil).Up(); err != nil {
		_ = tmplDB.Close()
		return fmt.Errorf("testbed: run embedded Goose migrations: %w", err)
	}
	// Seed reference data into the template, exactly as the app does after migrations.
	// Pre-baseline this was a no-op (the migration INSERTs already seeded it); AFTER the
	// baseline cutover it is REQUIRED — the schema-only baseline has no rows, so without
	// this the FK-backed reference tables are empty (e.g. config.plans) and helpers like
	// SeedTenantOrg fail on fk_organizations_plan_code. Default the sysadmin bootstrap
	// password so the seeded system user stays login-capable for any test that uses it
	// (matching the old migration seed).
	if os.Getenv("SYSADMIN_BOOTSTRAP_PASSWORD") == "" {
		_ = os.Setenv("SYSADMIN_BOOTSTRAP_PASSWORD", "password123")
	}
	refDir, err := repoRelPath("configs", "reference")
	if err != nil {
		_ = tmplDB.Close()
		return fmt.Errorf("testbed: locate configs/reference: %w", err)
	}
	if err := seed.NewReferenceSeeder(tmplDB, refDir).SeedAll(ctx); err != nil {
		_ = tmplDB.Close()
		return fmt.Errorf("testbed: seed reference data: %w", err)
	}
	// Close so CREATE DATABASE ... TEMPLATE (needs no active connections to the
	// source) always succeeds.
	_ = tmplDB.Close()
	return nil
}

// repoRelPath resolves a path relative to the module root (the directory holding
// go.mod), walking up from the current working directory. Integration tests run
// from their package dir and cmd/ittemplate runs from the repo root, so both reach
// the module root this way.
func repoRelPath(parts ...string) (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return filepath.Join(append([]string{dir}, parts...)...), nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found above %s", dir)
		}
		dir = parent
	}
}

// Close drops the admin connection and, when this testbed OWNS its container
// (per-package mode), terminates it. In shared mode the container is owned by the
// make target, so Close only releases the admin pool.
func (tb *Testbed) Close() {
	if tb.adminDB != nil {
		_ = tb.adminDB.Close()
	}
	if tb.container != nil {
		_ = testcontainers.TerminateContainer(tb.container)
	}
}

// BuildSharedTemplate starts ONE postgres container and builds the migrated
// template in it, then returns its host/port WITHOUT terminating the container.
// The make target calls this once per suite run (via cmd/ittemplate), exports the
// host/port as MAAGI_IT_SHARED_HOST / MAAGI_IT_SHARED_PORT, runs every integration
// package against it, and removes that one container afterwards by its ID — never
// by the shared testcontainers label, which would also kill the shared container
// of another run in progress (another terminal, worktree or session).
// Requires TESTCONTAINERS_RYUK_DISABLED=true so the container outlives the builder
// process.
func BuildSharedTemplate(ctx context.Context) (host, port, containerID string, err error) {
	pgC, host, port, err := startPostgresContainer(ctx)
	if err != nil {
		return "", "", "", err
	}
	tb := &Testbed{container: pgC, host: host, port: port}
	if err := tb.connectAdmin(ctx); err != nil {
		_ = testcontainers.TerminateContainer(pgC)
		return "", "", "", err
	}
	defer func() { _ = tb.adminDB.Close() }()
	if err := tb.buildTemplate(ctx); err != nil {
		_ = testcontainers.TerminateContainer(pgC)
		return "", "", "", err
	}
	// Intentionally do NOT terminate pgC: it must outlive this process so the test
	// packages can connect. The make target removes it by ID when the run ends.
	return host, port, pgC.GetContainerID(), nil
}

// DSN returns a superuser connection string for the given database on the shared
// container. Keyword form (not URL form) is deliberate: helpers such as
// substituteUserPassword rewrite `user=`/`password=` tokens, and a URL-form DSN
// would slip through unchanged.
func (tb *Testbed) dsnFor(db string) string {
	return fmt.Sprintf("host=%s port=%s user=postgres password=postgres dbname=%s sslmode=disable", tb.host, tb.port, db)
}

// NewMigratedCloneDB creates a fresh, already-migrated clone database (from the
// template — a fast file copy) and returns a database/sql handle, its DSN, and a
// drop function that closes the handle and drops the database. Unlike
// CloneMigrated it takes no *testing.T: the caller owns teardown via the returned
// drop func. Used by the BaseIntegrationTestSuite adapter, whose SetupTestDatabase
// has no *testing.T and whose consumers tear down explicitly.
func (tb *Testbed) NewMigratedCloneDB() (sqlDB *sql.DB, dsn string, drop func(), err error) {
	return tb.newCloneDB(testbedTemplateDB)
}

// NewBareCloneDB is like NewMigratedCloneDB but returns a fresh EMPTY database (no
// migrations) for tests that provision only the minimal schema they exercise (e.g.
// the RLS-policy tests that CREATE their own tables).
func (tb *Testbed) NewBareCloneDB() (sqlDB *sql.DB, dsn string, drop func(), err error) {
	return tb.newCloneDB("")
}

func (tb *Testbed) newCloneDB(template string) (sqlDB *sql.DB, dsn string, drop func(), err error) {
	name := fmt.Sprintf("clone_p%d_%d", os.Getpid(), atomic.AddInt64(&cloneCounter, 1))
	stmt := "CREATE DATABASE " + name
	if template != "" {
		stmt += " TEMPLATE " + template
	}
	if _, err = tb.adminDB.ExecContext(context.Background(), stmt); err != nil {
		return nil, "", nil, fmt.Errorf("testbed: create clone db: %w", err)
	}
	dsn = tb.dsnFor(name)
	sqlDB, err = sql.Open("postgres", dsn)
	if err != nil {
		_, _ = tb.adminDB.ExecContext(context.Background(),
			fmt.Sprintf("DROP DATABASE IF EXISTS %s WITH (FORCE)", name))
		return nil, "", nil, fmt.Errorf("testbed: open sql on clone: %w", err)
	}
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(5)
	var once sync.Once
	drop = func() {
		once.Do(func() {
			_ = sqlDB.Close()
			// WITH (FORCE) terminates lingering backends (PG13+) so the drop never
			// blocks on a not-quite-closed pool.
			_, _ = tb.adminDB.ExecContext(context.Background(),
				fmt.Sprintf("DROP DATABASE IF EXISTS %s WITH (FORCE)", name))
		})
	}
	return sqlDB, dsn, drop, nil
}

// CloneMigrated returns a fresh, already-migrated database (cloned from the
// template — a fast file copy, no migration replay).
func (tb *Testbed) CloneMigrated(t *testing.T) *IsolatedDB {
	t.Helper()
	return tb.clone(t, testbedTemplateDB)
}

// CloneBare returns a fresh, EMPTY database (no migrations) for tests that
// self-provision only the minimal schema they exercise.
func (tb *Testbed) CloneBare(t *testing.T) *IsolatedDB {
	t.Helper()
	return tb.clone(t, "")
}

func (tb *Testbed) clone(t *testing.T, template string) *IsolatedDB {
	t.Helper()
	// Unique clone name: pid distinguishes packages (separate processes sharing ONE
	// container in shared mode); a PROCESS-GLOBAL counter distinguishes every clone
	// within a process even when a package creates several Testbeds (per-Testbed
	// counters would all restart at 0 and collide on the shared container).
	name := fmt.Sprintf("clone_p%d_%d", os.Getpid(), atomic.AddInt64(&cloneCounter, 1))
	stmt := "CREATE DATABASE " + name
	if template != "" {
		stmt += " TEMPLATE " + template
	}
	if _, err := tb.adminDB.ExecContext(context.Background(), stmt); err != nil {
		t.Fatalf("testbed: create test database: %v", err)
	}

	sqlDB, err := sql.Open("postgres", tb.dsnFor(name))
	if err != nil {
		_, _ = tb.adminDB.ExecContext(context.Background(),
			fmt.Sprintf("DROP DATABASE IF EXISTS %s WITH (FORCE)", name))
		t.Fatalf("testbed: open sql on clone: %v", err)
	}
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(5)

	t.Cleanup(func() {
		_ = sqlDB.Close()
		// WITH (FORCE) terminates lingering backends (PG13+) so the drop never
		// blocks on a not-quite-closed pool.
		_, _ = tb.adminDB.ExecContext(context.Background(),
			fmt.Sprintf("DROP DATABASE IF EXISTS %s WITH (FORCE)", name))
	})

	return &IsolatedDB{SQL: sqlDB, DSN: tb.dsnFor(name)}
}
