//go:build integration

package repositories

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

type ProspectRepositoryIntegrationTestSuite struct {
	suite.Suite
	IntegrationTestSuite
	repo rentalDomain.ProspectRepository
}

func (s *ProspectRepositoryIntegrationTestSuite) SetupSuite() {
	s.IntegrationTestSuite.SetupSuite(s.T())
	s.repo = NewProspectRepository(s.Pool, outbox.NewOutboxStorePgx(s.Pool))
	s.IntegrationTestSuite.Ctx = database.ContextWithTenant(context.Background(), s.TenantID.String())
}

func (s *ProspectRepositoryIntegrationTestSuite) TearDownSuite() {
	s.IntegrationTestSuite.TearDownSuite(s.T())
}
func (s *ProspectRepositoryIntegrationTestSuite) SetupTest() { s.IntegrationTestSuite.SetupTest(s.T()) }

func TestProspectRepositoryIntegrationTestSuite(t *testing.T) {
	suite.Run(t, new(ProspectRepositoryIntegrationTestSuite))
}

func (s *ProspectRepositoryIntegrationTestSuite) newProspect(email, phone string) *rentalDomain.Prospect {
	p, err := rentalDomain.NewProspect(email, "Amadou", "Diallo", phone, s.TenantID, s.UserID)
	require.NoError(s.T(), err)
	return p
}

func (s *ProspectRepositoryIntegrationTestSuite) TestCreate_And_Get() {
	t := s.T()
	p := s.newProspect("prospect1@example.com", "770000001")
	require.NoError(t, s.repo.Create(s.Ctx, p))

	got, err := s.repo.GetByIDWithTenant(s.Ctx, p.ID, s.TenantID)
	require.NoError(t, err)
	require.Equal(t, p.ID.String(), got.ID.String())
	require.Equal(t, "prospect1@example.com", got.Email)
	require.Equal(t, "Amadou", got.FirstName)
	require.Equal(t, rentalDomain.ProspectStatusProspect, got.Status)

	byEmail, err := s.repo.GetByEmail(s.Ctx, "prospect1@example.com", s.TenantID)
	require.NoError(t, err)
	require.Equal(t, p.ID.String(), byEmail.ID.String())
}

func (s *ProspectRepositoryIntegrationTestSuite) TestCreate_DuplicateEmail() {
	t := s.T()
	require.NoError(t, s.repo.Create(s.Ctx, s.newProspect("dup@example.com", "770000002")))
	err := s.repo.Create(s.Ctx, s.newProspect("dup@example.com", "770000003"))
	require.Error(t, err)
	require.Contains(t, err.Error(), "duplicate")
}

func (s *ProspectRepositoryIntegrationTestSuite) TestSave_UpsertAndOutbox() {
	t := s.T()
	p := s.newProspect("save@example.com", "770000004")
	// Save creates (upsert) + flushes any domain events to the outbox atomically.
	require.NoError(t, s.repo.Save(s.Ctx, p))

	got, err := s.repo.GetByIDWithTenant(s.Ctx, p.ID, s.TenantID)
	require.NoError(t, err)
	require.Equal(t, "save@example.com", got.Email)

	// Save again (update path of the upsert) with a changed field.
	got.Notes = "followed up"
	require.NoError(t, s.repo.Save(s.Ctx, got))
	again, err := s.repo.GetByIDWithTenant(s.Ctx, p.ID, s.TenantID)
	require.NoError(t, err)
	require.Equal(t, "followed up", again.Notes)
}

func (s *ProspectRepositoryIntegrationTestSuite) TestSearch_And_Count() {
	t := s.T()
	require.NoError(t, s.repo.Create(s.Ctx, s.newProspect("search1@example.com", "770000005")))
	p2 := s.newProspect("search2@example.com", "770000006")
	p2.FirstName = "Fatou"
	require.NoError(t, s.repo.Create(s.Ctx, p2))

	// Search by first name (ILIKE).
	fn := "Fatou"
	res, err := s.repo.Search(s.Ctx, rentalDomain.ProspectSearchCriteria{TenantID: s.TenantID, FirstName: &fn, Limit: 10})
	require.NoError(t, err)
	require.Len(t, res, 1)
	require.Equal(t, "search2@example.com", res[0].Email)

	// FindByStatus + counts.
	byStatus, err := s.repo.FindByStatus(s.Ctx, rentalDomain.ProspectStatusProspect, s.TenantID)
	require.NoError(t, err)
	require.Len(t, byStatus, 2)
	cnt, err := s.repo.Count(s.Ctx, s.TenantID)
	require.NoError(t, err)
	require.Equal(t, int64(2), cnt)
}
