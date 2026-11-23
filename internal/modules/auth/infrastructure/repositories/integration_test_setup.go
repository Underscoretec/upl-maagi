package repositories

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/suite"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/integration_tests"
)

// AuthIntegrationTestSuite provides integration testing for auth module
type AuthIntegrationTestSuite struct {
	suite.Suite
	integration_tests.BaseIntegrationTestSuite

	// SuperPool is the pgx pool the sqlc-migrated auth repos run on (GORM-exit
	// Phase 1). It connects to the same clone as TestDB.SQL; the
	// AutoMigrate-created tables carry no RLS, so RunInSuperTx sees every row.
	SuperPool *pgxpool.Pool
}

// SetupSuite sets up the integration test suite
func (suite *AuthIntegrationTestSuite) SetupSuite(t *testing.T) {
	// Initialize base suite with identity schema (since auth operations work
	// with users). The clone is already goose-migrated (identity + auth
	// schemas and their tables exist) — no AutoMigrate needed.
	suite.BaseIntegrationTestSuite.SetupSuite(t, "identity")

	pool, err := database.NewPilotPgxPool(context.Background(), suite.TestDB.DSN, nil)
	if err != nil {
		t.Fatalf("Failed to open auth test pgx pool: %v", err)
	}
	suite.SuperPool = pool

	// Seed the tenant org once (SetupTest does not truncate tenant.organizations).
	suite.SeedTenantOrg(t, suite.TenantID)
}

// SetupTest sets up each individual test
func (suite *AuthIntegrationTestSuite) SetupTest(t *testing.T) {
	// Clean up database before each test
	tablesToClean := []string{
		"identity.users",
		"identity.roles",
		"identity.permissions",
		"identity.policies",
		"identity.sessions",
	}
	suite.BaseIntegrationTestSuite.SetupTest(t, tablesToClean)

	// SetupTest truncates identity.users, so re-seed the FK parent the auth
	// repos reference (sessions_user_id_fkey, etc.) after each cleanup.
	suite.SeedUser(t, suite.UserID, suite.TenantID)
}

// TearDownSuite tears down the integration test suite
func (suite *AuthIntegrationTestSuite) TearDownSuite(t *testing.T) {
	if suite.SuperPool != nil {
		suite.SuperPool.Close()
	}
	suite.BaseIntegrationTestSuite.TearDownSuite(t)
}
