package integration_tests

import (
	"context"
	"database/sql"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/logger"
	integrationTests "maagi/internal/shared/integration_tests"
)

// ReportingIntegrationTestSuite provides the shared DB + pgx pool + tenant/user
// scaffolding for the reporting integration tests. The report-builder/dashboard
// CRUD HTTP suite that previously lived here was removed with its dormant feature
// (backed by tables that never existed); this file now only carries the suite
// lifecycle used by the live agency-rollup tests (agency_rollup_api_test.go),
// which build their own router. It runs against a goose-migrated testbed clone
// (report_executions lives in the real schema — the pgx store the agency-rollup
// tests exercise).
type ReportingIntegrationTestSuite struct {
	suite.Suite
	testDB      *integrationTests.TestDBContainer
	DB          *sql.DB
	Pool        *pgxpool.Pool
	Logger      domain.Logger
	TenantID    domain.ID
	UserID      domain.ID
	AdminUserID domain.ID
}

// SetupSuite initializes the integration test environment on a goose-migrated
// testbed clone (CI-safe; no local dev DB).
func (suite *ReportingIntegrationTestSuite) SetupSuite() {
	suite.Logger = logger.NewTestDomainLogger()

	ctx := context.Background()
	testDB, err := integrationTests.SetupTestDatabase(ctx)
	require.NoError(suite.T(), err, "setup testbed clone")
	suite.testDB = testDB
	suite.DB = testDB.SQL

	pool, err := database.NewPilotPgxPool(ctx, testDB.DSN)
	require.NoError(suite.T(), err, "open pgx pool over clone")
	suite.Pool = pool

	suite.TenantID = domain.NewID()
	suite.UserID = domain.NewID()
	suite.AdminUserID = domain.NewID()
}

// TearDownSuite cleans up the test environment.
func (suite *ReportingIntegrationTestSuite) TearDownSuite() {
	if suite.DB == nil {
		return
	}
	suite.cleanupReportingData()
	if suite.Pool != nil {
		suite.Pool.Close()
	}
	if suite.testDB != nil {
		require.NoError(suite.T(), suite.testDB.TeardownTestDatabase(context.Background()), "teardown testbed clone")
	}
}

// SetupTest cleans reporting data before each test.
func (suite *ReportingIntegrationTestSuite) SetupTest() {
	if suite.DB == nil {
		return
	}
	suite.cleanupReportingData()
}

func (suite *ReportingIntegrationTestSuite) cleanupReportingData() {
	// report_executions is the only reporting table in the real (goose) schema
	// that these tests touch; the former reports/dashboards/data_source tables
	// were AutoMigrate-only and are not present on the migrated clone.
	_, _ = suite.DB.Exec("DELETE FROM reporting.report_executions WHERE tenant_id = $1", suite.TenantID.String())
}
