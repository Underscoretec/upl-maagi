// NOTE: no `//go:build integration` tag here on purpose. This package mixes
// tagged files (the write/parity tests) with UNtagged files (the read tests,
// gated by testing.Short()), and the shared setup helpers below are referenced
// by files in BOTH sets, so they must compile in both tag modes.
//
// TestMain provisions ONE PostgreSQL testcontainer for the whole sqlc_pilot
// package via the shared sit.Testbed harness (migrate-once into a template,
// clone per test). setupPilotDB / setupBarePilotDB are thin drop-in replacements
// for the former per-test sit.SetupTestDatabase + full migration replay.

package sqlc_pilot

import (
	"context"
	"database/sql"
	"log"
	"os"
	"strings"
	"testing"

	sit "maagi/internal/shared/integration_tests"
)

// testbed is the shared migrate-once harness for this package.
var testbed *sit.Testbed

// sqlHandle preserves the `.DB.DB()` call shape the read tests use (dozens of
// `adminDB, err := testDB.DB.DB()` sites) now that the testbed hands out a *sql.DB
// directly instead of a *gorm.DB. It is a thin compat shim — DB() just returns the
// underlying *sql.DB — so the harness (and this package) no longer import GORM.
type sqlHandle struct{ sqlDB *sql.DB }

func (h *sqlHandle) DB() (*sql.DB, error) { return h.sqlDB, nil }

// pilotTestDB mirrors the shape the tests consume (.DB, .DSN, .Container.Terminate)
// so setupPilotDB / setupBarePilotDB stay drop-in for the former
// sit.SetupTestDatabase call.
type pilotTestDB struct {
	DB        *sqlHandle
	DSN       string
	Container noopContainer
}

// noopContainer satisfies the `testDB.Container.Terminate(ctx)` calls the tests
// still make. Per-test clone teardown happens via t.Cleanup inside the shared
// testbed; the shared container is torn down once in TestMain, so terminating
// here would kill it mid-suite — hence a no-op.
type noopContainer struct{}

func (noopContainer) Terminate(_ context.Context) error { return nil }

func TestMain(m *testing.M) {
	tb, err := sit.NewTestbed(context.Background())
	if err != nil {
		log.Fatalf("sqlc_pilot integration: %v", err)
	}
	testbed = tb
	code := m.Run()
	tb.Close()
	os.Exit(code)
}

// setupPilotDB is a drop-in for sit.SetupTestDatabase for the write/parity tests
// that migrate: it returns a MIGRATED clone from the shared testbed (the former
// per-test NewGooseMigrator().Up() calls were removed — the clone is already
// migrated).
func setupPilotDB(t *testing.T, _ context.Context) (*pilotTestDB, error) {
	t.Helper()
	id := testbed.CloneMigrated(t)
	return &pilotTestDB{DB: &sqlHandle{id.SQL}, DSN: id.DSN}, nil
}

// setupBarePilotDB is the drop-in for the read tests, which self-provision only
// the minimal schema they exercise and therefore need an EMPTY database.
func setupBarePilotDB(t *testing.T, _ context.Context) (*pilotTestDB, error) {
	t.Helper()
	id := testbed.CloneBare(t)
	installSearchFunctions(t, id.SQL)
	return &pilotTestDB{DB: &sqlHandle{id.SQL}, DSN: id.DSN}, nil
}

// searchKeyMigration defines app.search_key and app.search_pattern, which the
// sqlc search queries call. The bare databases don't run migrations, so the
// function definitions are read from the migration itself (never copied here).
const searchKeyMigration = "../../../infrastructure/database/migrations/20261128083204_search_key.sql"

func installSearchFunctions(t *testing.T, db *sql.DB) {
	t.Helper()
	raw, err := os.ReadFile(searchKeyMigration)
	if err != nil {
		t.Fatalf("read %s: %v", searchKeyMigration, err)
	}
	up := strings.SplitN(string(raw), "-- +goose Down", 2)[0]
	if _, err := db.Exec(`CREATE SCHEMA IF NOT EXISTS app`); err != nil {
		t.Fatalf("create schema app: %v", err)
	}
	blocks := strings.Split(up, "-- +goose StatementBegin")[1:]
	for _, b := range blocks {
		stmt := strings.SplitN(b, "-- +goose StatementEnd", 2)[0]
		if !strings.Contains(stmt, "CREATE OR REPLACE FUNCTION app.") {
			continue
		}
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("install search function: %v", err)
		}
	}
	// The same grants as the baseline schema.
	if _, err := db.Exec(`GRANT USAGE ON SCHEMA app TO maagi_app, app_user, app_readonly`); err != nil {
		t.Fatalf("grant usage on schema app: %v", err)
	}
}
