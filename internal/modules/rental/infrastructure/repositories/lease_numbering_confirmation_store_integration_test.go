//go:build integration

package repositories

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	sit "maagi/internal/shared/integration_tests"
)

// LeaseNumberingConfirmationTestSuite reconciles the sqlc/pgx confirmation store
// against a minimal tenant.organizations table (the real table lives in the
// tenant schema, outside rental's AutoMigrate set, so we stand up just the two
// columns the store touches).
type LeaseNumberingConfirmationTestSuite struct {
	suite.Suite
	IntegrationTestSuite
	pool  *pgxpool.Pool
	store *LeaseNumberingConfirmationStore
}

func (s *LeaseNumberingConfirmationTestSuite) SetupSuite() {
	s.IntegrationTestSuite.SetupSuite(s.T())
	// Minimal tenant.organizations — only the columns the store reads/writes.
	require.NoError(s.T(), dbExec(s.TestDB.SQL, `CREATE SCHEMA IF NOT EXISTS tenant`).Error)
	require.NoError(s.T(), dbExec(s.TestDB.SQL,
		`CREATE TABLE IF NOT EXISTS tenant.organizations (
			id uuid PRIMARY KEY,
			lease_numbering_confirmed boolean NOT NULL DEFAULT false
		)`).Error)
	pool, err := database.NewPilotPgxPool(context.Background(), s.TestDB.DSN)
	require.NoError(s.T(), err)
	s.pool = pool
	sit.SeedTenantOrg(s.T(), s.TestDB.SQL, s.TenantID)
	s.store = NewLeaseNumberingConfirmationStore(pool)
}

func (s *LeaseNumberingConfirmationTestSuite) TearDownSuite() {
	if s.pool != nil {
		s.pool.Close()
	}
	s.IntegrationTestSuite.TearDownSuite(s.T())
}

func TestLeaseNumberingConfirmation(t *testing.T) {
	suite.Run(t, new(LeaseNumberingConfirmationTestSuite))
}

func (s *LeaseNumberingConfirmationTestSuite) TestConfirmationFlag_RoundTrip() {
	t := s.T()
	ctx := context.Background()

	// The tenant org is already seeded in SetupSuite against the full
	// tenant.organizations schema; just reset the flag under test to false.
	require.NoError(t, dbExec(s.TestDB.SQL,
		`UPDATE tenant.organizations SET lease_numbering_confirmed = false WHERE id = $1`,
		s.TenantID.String()).Error)

	// Default false.
	got, err := s.store.IsConfirmed(ctx, s.TenantID)
	require.NoError(t, err)
	require.False(t, got)

	// Set true, read back.
	require.NoError(t, s.store.SetConfirmed(ctx, s.TenantID, true))
	got, err = s.store.IsConfirmed(ctx, s.TenantID)
	require.NoError(t, err)
	require.True(t, got)

	// Unknown tenant → false, no error (matches the GORM no-rows behavior).
	got, err = s.store.IsConfirmed(ctx, domain.NewID())
	require.NoError(t, err)
	require.False(t, got)
}
