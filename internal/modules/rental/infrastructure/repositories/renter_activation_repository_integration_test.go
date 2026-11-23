//go:build integration

package repositories

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/outbox"
	sit "maagi/internal/shared/integration_tests"
)

type RenterActivationRepoTestSuite struct {
	suite.Suite
	IntegrationTestSuite
	repo rentalDomain.RenterActivationRepository
}

func (s *RenterActivationRepoTestSuite) SetupSuite() {
	s.IntegrationTestSuite.SetupSuite(s.T())
	s.repo = NewRenterActivationRepository(s.Pool, outbox.NewOutboxStorePgx(s.Pool))
	s.IntegrationTestSuite.Ctx = database.ContextWithTenant(context.Background(), s.TenantID.String())
}

func (s *RenterActivationRepoTestSuite) TearDownSuite() { s.IntegrationTestSuite.TearDownSuite(s.T()) }
func (s *RenterActivationRepoTestSuite) SetupTest()     { s.IntegrationTestSuite.SetupTest(s.T()) }

func TestRenterActivationRepoTestSuite(t *testing.T) {
	suite.Run(t, new(RenterActivationRepoTestSuite))
}

func (s *RenterActivationRepoTestSuite) newActivation(codeHash string) *rentalDomain.RenterActivation {
	// renter_activations.renter_profile_id FK → rental.renters(id); seed the parent.
	renterID := domain.NewID()
	sit.SeedRenter(s.T(), s.TestDB.SQL, renterID, s.TenantID)
	// NewRenterActivation(renterProfileID, userID, ...) — renterProfileID is the
	// FK into rental.renters, so the seeded id must be the first argument.
	a, err := rentalDomain.NewRenterActivation(renterID, domain.NewID(), s.TenantID, 168, s.UserID)
	require.NoError(s.T(), err)
	a.ActivationCodeHash = codeHash
	return a
}

func (s *RenterActivationRepoTestSuite) TestCreate_Get_FindByCodeHash() {
	t := s.T()
	a := s.newActivation("hash-abc")
	require.NoError(t, s.repo.Create(s.Ctx, a))

	got, err := s.repo.GetByIDWithTenant(s.Ctx, a.ID, s.TenantID)
	require.NoError(t, err)
	require.Equal(t, a.ID.String(), got.ID.String())
	require.Equal(t, a.RenterProfileID.String(), got.RenterProfileID.String())
	require.Equal(t, rentalDomain.ActivationStatusPending, got.Status)
	require.Equal(t, a.MaxAttempts, got.MaxAttempts)

	byHash, err := s.repo.FindByCodeHash(s.Ctx, "hash-abc", s.TenantID)
	require.NoError(t, err)
	require.Equal(t, a.ID.String(), byHash.ID.String())

	byProfile, err := s.repo.FindByRenterProfileID(s.Ctx, a.RenterProfileID, s.TenantID)
	require.NoError(t, err)
	require.Equal(t, a.ID.String(), byProfile.ID.String())
}

func (s *RenterActivationRepoTestSuite) TestMarkAsActivated() {
	t := s.T()
	a := s.newActivation("hash-activate")
	require.NoError(t, s.repo.Create(s.Ctx, a))

	require.NoError(t, s.repo.MarkAsActivated(s.Ctx, a.ID, "203.0.113.7", "Mozilla/5.0"))

	got, err := s.repo.GetByIDWithTenant(s.Ctx, a.ID, s.TenantID)
	require.NoError(t, err)
	require.Equal(t, rentalDomain.ActivationStatusCompleted, got.Status)
	require.NotNil(t, got.ActivatedAt)
	require.NotNil(t, got.ActivationIP)
	// activation_ip is a real inet column (the varchar AutoMigrate harness hid
	// this): pgx decodes it as an IP+mask, so a host address round-trips in the
	// canonical /32 host-prefix form.
	require.Equal(t, "203.0.113.7/32", *got.ActivationIP)
	require.NotNil(t, got.UserAgent)
	require.Equal(t, "Mozilla/5.0", *got.UserAgent)
}

func (s *RenterActivationRepoTestSuite) TestSave_UpsertAndOutbox_And_FindPending() {
	t := s.T()
	a := s.newActivation("hash-save")
	// Save creates (upsert) + flushes any domain events atomically.
	require.NoError(t, s.repo.Save(s.Ctx, a))

	pending, err := s.repo.FindPendingActivations(s.Ctx, s.TenantID)
	require.NoError(t, err)
	require.Len(t, pending, 1)
	require.Equal(t, a.ID.String(), pending[0].ID.String())

	// Save again (update path) with a bumped attempt count.
	a.AttemptCount = 2
	require.NoError(t, s.repo.Save(s.Ctx, a))
	got, err := s.repo.GetByIDWithTenant(s.Ctx, a.ID, s.TenantID)
	require.NoError(t, err)
	require.Equal(t, 2, got.AttemptCount)

	cnt, err := s.repo.Count(s.Ctx, s.TenantID)
	require.NoError(t, err)
	require.Equal(t, int64(1), cnt)
}

func (s *RenterActivationRepoTestSuite) TestMarkAsExpired_And_FindExpired() {
	t := s.T()
	a := s.newActivation("hash-expire")
	// CHECK (expires_at > created_at): backdate both so the row is already
	// expired (expires_at < now) yet still satisfies the constraint.
	a.CreatedAt = time.Now().Add(-48 * time.Hour)
	a.ExpiresAt = time.Now().Add(-24 * time.Hour) // already past
	require.NoError(t, s.repo.Create(s.Ctx, a))

	expired, err := s.repo.FindExpiredActivations(s.Ctx, s.TenantID)
	require.NoError(t, err)
	require.Len(t, expired, 1)

	require.NoError(t, s.repo.MarkAsExpired(s.Ctx, a.ID))
	got, err := s.repo.GetByIDWithTenant(s.Ctx, a.ID, s.TenantID)
	require.NoError(t, err)
	require.Equal(t, rentalDomain.ActivationStatusExpired, got.Status)
}
