//go:build integration

package repositories

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	sit "maagi/internal/shared/integration_tests"
)

// LeaseNumberingRepoTestSuite reconciles the sqlc/pgx lease numbering repository
// against minimal tenant.lease_numbering_schemes / lease_sequence_counters tables
// (they live in the tenant schema, outside rental's AutoMigrate set).
type LeaseNumberingRepoTestSuite struct {
	suite.Suite
	IntegrationTestSuite
	pool *pgxpool.Pool
	repo rentalDomain.LeaseNumberingRepository
}

func (s *LeaseNumberingRepoTestSuite) SetupSuite() {
	s.IntegrationTestSuite.SetupSuite(s.T())
	require.NoError(s.T(), dbExec(s.TestDB.SQL, `CREATE SCHEMA IF NOT EXISTS tenant`).Error)
	require.NoError(s.T(), dbExec(s.TestDB.SQL,
		`CREATE TABLE IF NOT EXISTS tenant.lease_numbering_schemes (
			id uuid PRIMARY KEY, tenant_id uuid NOT NULL, template varchar(200) NOT NULL,
			prefix varchar(20) DEFAULT '', seq_reset_mode varchar(20) NOT NULL DEFAULT 'yearly',
			seq_padding integer NOT NULL DEFAULT 4, effective_from timestamptz NOT NULL DEFAULT now(),
			replaced_at timestamptz, created_by uuid NOT NULL, created_at timestamptz NOT NULL DEFAULT now()
		)`).Error)
	require.NoError(s.T(), dbExec(s.TestDB.SQL,
		`CREATE TABLE IF NOT EXISTS tenant.lease_sequence_counters (
			tenant_id uuid NOT NULL, scope_key text NOT NULL, next_value bigint NOT NULL DEFAULT 1,
			updated_at timestamptz NOT NULL DEFAULT now(), PRIMARY KEY (tenant_id, scope_key)
		)`).Error)
	pool, err := database.NewPilotPgxPool(context.Background(), s.TestDB.DSN)
	require.NoError(s.T(), err)
	s.pool = pool
	s.repo = NewLeaseNumberingRepository(pool)
	sit.SeedTenantOrg(s.T(), s.TestDB.SQL, s.TenantID)
	s.IntegrationTestSuite.Ctx = database.ContextWithTenant(context.Background(), s.TenantID.String())
}

func (s *LeaseNumberingRepoTestSuite) TearDownSuite() {
	if s.pool != nil {
		s.pool.Close()
	}
	s.IntegrationTestSuite.TearDownSuite(s.T())
}

func (s *LeaseNumberingRepoTestSuite) SetupTest() { s.IntegrationTestSuite.SetupTest(s.T()) }

func TestLeaseNumberingRepoTestSuite(t *testing.T) { suite.Run(t, new(LeaseNumberingRepoTestSuite)) }

func (s *LeaseNumberingRepoTestSuite) TestScheme_RoundTrip() {
	t := s.T()
	ctx := s.Ctx

	// No active scheme yet.
	active, err := s.repo.GetActiveScheme(ctx, s.TenantID)
	require.NoError(t, err)
	require.Nil(t, active)

	scheme := &rentalDomain.LeaseNumberingScheme{
		ID:            domain.NewID(),
		TenantID:      s.TenantID,
		Template:      "LSE-{SEQ:4}",
		Prefix:        "LSE",
		SeqResetMode:  rentalDomain.SequenceResetMode("yearly"),
		SeqPadding:    4,
		EffectiveFrom: time.Now().UTC(),
		CreatedBy:     s.UserID,
	}
	require.NoError(t, s.repo.SaveScheme(ctx, scheme))

	active, err = s.repo.GetActiveScheme(ctx, s.TenantID)
	require.NoError(t, err)
	require.NotNil(t, active)
	require.Equal(t, scheme.ID.String(), active.ID.String())
	require.Equal(t, "LSE-{SEQ:4}", active.Template)

	// Archive it → no longer active.
	require.NoError(t, s.repo.ArchiveScheme(ctx, scheme.ID))
	active, err = s.repo.GetActiveScheme(ctx, s.TenantID)
	require.NoError(t, err)
	require.Nil(t, active)

	hist, err := s.repo.ListSchemeHistory(ctx, s.TenantID)
	require.NoError(t, err)
	require.Len(t, hist, 1)
}

func (s *LeaseNumberingRepoTestSuite) TestSequence_MonotonicAndSet() {
	t := s.T()
	ctx := s.Ctx
	scope := "2026"

	v1, err := s.repo.NextSequenceValue(ctx, s.TenantID, scope)
	require.NoError(t, err)
	require.Equal(t, int64(1), v1)
	v2, err := s.repo.NextSequenceValue(ctx, s.TenantID, scope)
	require.NoError(t, err)
	require.Equal(t, int64(2), v2)

	require.NoError(t, s.repo.SetSequenceValue(ctx, s.TenantID, scope, 100))
	v3, err := s.repo.NextSequenceValue(ctx, s.TenantID, scope)
	require.NoError(t, err)
	require.Equal(t, int64(100), v3)
}
