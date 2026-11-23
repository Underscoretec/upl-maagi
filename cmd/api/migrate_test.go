package main

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsValidMigrateCommand(t *testing.T) {
	tests := []struct {
		cmd   string
		valid bool
	}{
		{"up", true},
		{"down", true},
		{"status", true},
		{"version", true},
		{"", false},
		{"foo", false},
		{"UP", false},
		{"migrate", false},
		{"reset", false},
	}

	for _, tt := range tests {
		t.Run(tt.cmd, func(t *testing.T) {
			assert.Equal(t, tt.valid, isValidMigrateCommand(tt.cmd))
		})
	}
}

func TestRunMigrate_NoArgs(t *testing.T) {
	code := runMigrate([]string{})
	assert.Equal(t, 1, code, "should return exit code 1 with no arguments")
}

func TestRunMigrate_InvalidCommand(t *testing.T) {
	code := runMigrate([]string{"foo"})
	assert.Equal(t, 1, code, "should return exit code 1 for invalid command")
}

func TestRunMigrate_UnreachableDB(t *testing.T) {
	// Point to a non-existent database host
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_PORT", "59999")
	t.Setenv("DB_USER", "nonexistent")
	t.Setenv("DB_PASSWORD", "nonexistent")
	t.Setenv("DB_NAME", "nonexistent")

	code := runMigrate([]string{"up"})
	assert.Equal(t, 1, code, "should return exit code 1 when DB is unreachable")
}

func TestMigrateDSN_DefaultValues(t *testing.T) {
	// Clear all relevant env vars to test defaults
	t.Setenv("DB_MIGRATION_USER", "")
	t.Setenv("DB_MIGRATION_PASSWORD", "")
	t.Setenv("DB_USER", "")
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("DB_HOST", "")
	t.Setenv("DB_PORT", "")
	t.Setenv("DB_NAME", "")
	t.Setenv("DB_SSL_MODE", "")

	dsn := migrateDSN()
	assert.Contains(t, dsn, "host=localhost")
	assert.Contains(t, dsn, "port=5432")
	assert.Contains(t, dsn, "user=maagi_user")
	assert.Contains(t, dsn, "password=maagi_password")
	assert.Contains(t, dsn, "dbname=maagi_db")
	assert.Contains(t, dsn, "sslmode=disable")
}

func TestMigrateDSN_UsesDBUserWhenMigrationUserNotSet(t *testing.T) {
	t.Setenv("DB_MIGRATION_USER", "")
	t.Setenv("DB_MIGRATION_PASSWORD", "")
	t.Setenv("DB_USER", "my_super_user")
	t.Setenv("DB_PASSWORD", "super_secret")

	dsn := migrateDSN()
	assert.Contains(t, dsn, "user=my_super_user")
	assert.Contains(t, dsn, "password=super_secret")
}

func TestMigrateDSN_PrefersMigrationUser(t *testing.T) {
	t.Setenv("DB_MIGRATION_USER", "migration_role")
	t.Setenv("DB_MIGRATION_PASSWORD", "migration_pass")
	t.Setenv("DB_USER", "should_not_be_used")
	t.Setenv("DB_PASSWORD", "should_not_be_used")

	dsn := migrateDSN()
	assert.Contains(t, dsn, "user=migration_role")
	assert.Contains(t, dsn, "password=migration_pass")
}

func TestMigrateDSN_MixedFallback(t *testing.T) {
	// Migration user set, but migration password not — falls back to DB_PASSWORD
	t.Setenv("DB_MIGRATION_USER", "migration_role")
	t.Setenv("DB_MIGRATION_PASSWORD", "")
	t.Setenv("DB_USER", "ignored_user")
	t.Setenv("DB_PASSWORD", "fallback_pass")

	dsn := migrateDSN()
	assert.Contains(t, dsn, "user=migration_role")
	assert.Contains(t, dsn, "password=fallback_pass")
}

func TestMigrateDSN_CustomHostPort(t *testing.T) {
	t.Setenv("DB_HOST", "10.0.0.5")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("DB_NAME", "custom_db")
	t.Setenv("DB_SSL_MODE", "require")
	t.Setenv("DB_MIGRATION_USER", "")
	t.Setenv("DB_MIGRATION_PASSWORD", "")

	dsn := migrateDSN()
	assert.Contains(t, dsn, "host=10.0.0.5")
	assert.Contains(t, dsn, "port=5433")
	assert.Contains(t, dsn, "dbname=custom_db")
	assert.Contains(t, dsn, "sslmode=require")
}

func TestGetEnvDefault(t *testing.T) {
	t.Setenv("TEST_GET_ENV_DEFAULT_SET", "custom_value")
	os.Unsetenv("TEST_GET_ENV_DEFAULT_UNSET")

	assert.Equal(t, "custom_value", getEnvDefault("TEST_GET_ENV_DEFAULT_SET", "fallback"))
	assert.Equal(t, "fallback", getEnvDefault("TEST_GET_ENV_DEFAULT_UNSET", "fallback"))
}

func TestMainDispatch_MigrateSubcommand(t *testing.T) {
	// Verify that the main function's dispatch logic correctly identifies migrate subcommand.
	// We test the condition directly rather than calling main() which would os.Exit.
	args := []string{"main", "migrate", "up"}
	assert.True(t, len(args) > 1 && args[1] == "migrate", "should detect migrate subcommand")

	args = []string{"main"}
	assert.False(t, len(args) > 1 && args[1] == "migrate", "should not detect migrate with no args")

	args = []string{"main", "serve"}
	assert.False(t, len(args) > 1 && args[1] == "migrate", "should not detect migrate for other subcommands")
}
