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

// LeasePartyEventRepositoryIntegrationTestSuite exercises the sqlc/pgx party-event
// repository (GORM-exit rental Phase 0) — a create + read-back reconciliation over
// a real (AutoMigrated) rental.lease_party_events table on the pilot pool, gating
// the sqlc queries + row↔domain mappers (every field round-trips).
type LeasePartyEventRepositoryIntegrationTestSuite struct {
	suite.Suite
	IntegrationTestSuite
	pool *pgxpool.Pool
	repo rentalDomain.LeasePartyHistoryEventRepository
}

func (s *LeasePartyEventRepositoryIntegrationTestSuite) SetupSuite() {
	s.IntegrationTestSuite.SetupSuite(s.T())
	pool, err := database.NewPilotPgxPool(context.Background(), s.TestDB.DSN)
	require.NoError(s.T(), err)
	s.pool = pool
	s.repo = NewLeasePartyEventRepository(pool)
}

func (s *LeasePartyEventRepositoryIntegrationTestSuite) TearDownSuite() {
	if s.pool != nil {
		s.pool.Close()
	}
	s.IntegrationTestSuite.TearDownSuite(s.T())
}

func (s *LeasePartyEventRepositoryIntegrationTestSuite) SetupTest() {
	s.IntegrationTestSuite.SetupTest(s.T())
}

func TestLeasePartyEventRepositoryIntegration(t *testing.T) {
	suite.Run(t, new(LeasePartyEventRepositoryIntegrationTestSuite))
}

func (s *LeasePartyEventRepositoryIntegrationTestSuite) TestCreateAndFind_EveryFieldRoundTrips() {
	t := s.T()
	ctx := database.ContextWithTenant(context.Background(), s.TenantID.String())

	leaseID := domain.NewID()
	sit.SeedLease(t, s.TestDB.SQL, leaseID, s.TenantID)
	renterID := domain.NewID()
	partyID := domain.NewID()
	prevRole := "co_tenant"
	newRole := "primary"
	prevShare := 40
	newShare := 60

	want := &rentalDomain.LeasePartyHistoryEvent{
		ID:            domain.NewID(),
		TenantID:      s.TenantID,
		LeaseID:       leaseID,
		LeasePartyID:  &partyID,
		RenterID:      renterID,
		EventType:     rentalDomain.PartyEventRoleChanged,
		PreviousRole:  &prevRole,
		NewRole:       &newRole,
		PreviousShare: &prevShare,
		NewShare:      &newShare,
		Reason:        "role promotion",
		PerformedBy:   s.UserID,
		PerformedAt:   time.Now().UTC().Truncate(time.Microsecond),
		Metadata:      domain.JSONMap{"source": "integration_test"},
	}

	require.NoError(t, s.repo.Create(ctx, want))

	// FindByLeaseID
	byLease, err := s.repo.FindByLeaseID(ctx, leaseID, s.TenantID)
	require.NoError(t, err)
	require.Len(t, byLease, 1)
	got := byLease[0]

	require.Equal(t, want.ID.String(), got.ID.String())
	require.Equal(t, want.TenantID.String(), got.TenantID.String())
	require.Equal(t, want.LeaseID.String(), got.LeaseID.String())
	require.NotNil(t, got.LeasePartyID)
	require.Equal(t, partyID.String(), got.LeasePartyID.String())
	require.Equal(t, want.RenterID.String(), got.RenterID.String())
	require.Equal(t, want.EventType, got.EventType)
	require.Equal(t, prevRole, *got.PreviousRole)
	require.Equal(t, newRole, *got.NewRole)
	require.Equal(t, prevShare, *got.PreviousShare)
	require.Equal(t, newShare, *got.NewShare)
	require.Equal(t, want.Reason, got.Reason)
	require.Equal(t, want.PerformedBy.String(), got.PerformedBy.String())
	require.WithinDuration(t, want.PerformedAt, got.PerformedAt, time.Millisecond)
	require.Equal(t, "integration_test", got.Metadata["source"])

	// FindByRenterID returns the same row
	byRenter, err := s.repo.FindByRenterID(ctx, renterID, s.TenantID)
	require.NoError(t, err)
	require.Len(t, byRenter, 1)
	require.Equal(t, want.ID.String(), byRenter[0].ID.String())

	// Tenant isolation: a different tenant sees nothing
	otherCtx := database.ContextWithTenant(context.Background(), domain.NewID().String())
	none, err := s.repo.FindByLeaseID(otherCtx, leaseID, domain.NewID())
	require.NoError(t, err)
	require.Empty(t, none)
}
