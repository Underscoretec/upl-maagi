package config

import (
	"strings"
	"testing"
)

// TestGetMigrationDSN_FallbackToDatabaseCreds verifies that when no dedicated
// migration credentials are configured, GetMigrationDSN returns a DSN using the
// regular Database.User / Database.Password — preserving the historical
// behaviour where the runtime and migration role were the same.
func TestGetMigrationDSN_FallbackToDatabaseCreds(t *testing.T) {
	cfg := &Config{
		Database: DatabaseConfig{
			Host:     "localhost",
			Port:     5432,
			User:     "fallback_user",
			Password: "fallback_password",
			Name:     "test_db",
			SSLMode:  "disable",
			// MigrationUser and MigrationPassword intentionally empty
		},
	}

	got := cfg.GetMigrationDSN()
	want := cfg.GetDatabaseDSN()

	if got != want {
		t.Errorf("GetMigrationDSN() should equal GetDatabaseDSN() when migration creds empty\ngot:  %s\nwant: %s", got, want)
	}

	if !strings.Contains(got, "user=fallback_user") {
		t.Errorf("expected fallback user in DSN, got: %s", got)
	}
}

// TestGetMigrationDSN_UsesDedicatedCreds verifies that when MigrationUser is
// set (Phase 3+ behaviour), GetMigrationDSN returns a DSN with the dedicated
// migration credentials, not the runtime ones.
func TestGetMigrationDSN_UsesDedicatedCreds(t *testing.T) {
	cfg := &Config{
		Database: DatabaseConfig{
			Host:              "localhost",
			Port:              5432,
			User:              "runtime_user",
			Password:          "runtime_password",
			MigrationUser:     "migration_role",
			MigrationPassword: "migration_secret",
			Name:              "test_db",
			SSLMode:           "disable",
		},
	}

	got := cfg.GetMigrationDSN()

	if !strings.Contains(got, "user=migration_role") {
		t.Errorf("expected migration_role in DSN, got: %s", got)
	}
	if !strings.Contains(got, "password=migration_secret") {
		t.Errorf("expected migration_secret in DSN, got: %s", got)
	}
	if strings.Contains(got, "user=runtime_user") {
		t.Errorf("DSN should NOT include runtime user when migration creds set, got: %s", got)
	}

	// Sanity: GetDatabaseDSN is unaffected — it still returns runtime creds
	rt := cfg.GetDatabaseDSN()
	if !strings.Contains(rt, "user=runtime_user") {
		t.Errorf("GetDatabaseDSN should still return runtime user, got: %s", rt)
	}
}

// TestGetMigrationDSN_PartialOverride documents the intentional design that
// setting only one of MigrationUser/MigrationPassword (without the other)
// still uses dedicated creds — leaving the password empty rather than
// silently mixing runtime password with migration user. Operators should
// always configure both together; this test pins the behaviour so a future
// refactor doesn't accidentally introduce silent fallback that mixes
// credentials.
func TestGetMigrationDSN_PartialOverride(t *testing.T) {
	cfg := &Config{
		Database: DatabaseConfig{
			Host:          "localhost",
			Port:          5432,
			User:          "runtime_user",
			Password:      "runtime_password",
			MigrationUser: "migration_role",
			// MigrationPassword intentionally empty
			Name:    "test_db",
			SSLMode: "disable",
		},
	}

	got := cfg.GetMigrationDSN()

	if !strings.Contains(got, "user=migration_role") {
		t.Errorf("expected migration_role user, got: %s", got)
	}
	if strings.Contains(got, "password=runtime_password") {
		t.Errorf("DSN should NOT mix migration user with runtime password — got: %s", got)
	}
}
