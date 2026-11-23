//go:build integration

package repositories

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

type VettingWorkflowRepositoryIntegrationTestSuite struct {
	suite.Suite
	IntegrationTestSuite
	repo rentalDomain.VettingWorkflowRepository
}

func (s *VettingWorkflowRepositoryIntegrationTestSuite) SetupSuite() {
	s.IntegrationTestSuite.SetupSuite(s.T())
	s.repo = NewVettingWorkflowRepository(s.Pool, outbox.NewOutboxStorePgx(s.Pool))
	s.IntegrationTestSuite.Ctx = database.ContextWithTenant(context.Background(), s.TenantID.String())
}

func (s *VettingWorkflowRepositoryIntegrationTestSuite) TearDownSuite() {
	s.IntegrationTestSuite.TearDownSuite(s.T())
}
func (s *VettingWorkflowRepositoryIntegrationTestSuite) SetupTest() {
	s.IntegrationTestSuite.SetupTest(s.T())
}

func TestVettingWorkflowRepositoryIntegrationTestSuite(t *testing.T) {
	suite.Run(t, new(VettingWorkflowRepositoryIntegrationTestSuite))
}

func (s *VettingWorkflowRepositoryIntegrationTestSuite) newVetting(prospectID domain.ID) *rentalDomain.VettingWorkflow {
	v, err := rentalDomain.NewVettingWorkflow(prospectID, rentalDomain.WorkflowTypeStandard, rentalDomain.VettingRules{}, s.TenantID, s.UserID)
	require.NoError(s.T(), err)
	return v
}

func (s *VettingWorkflowRepositoryIntegrationTestSuite) TestSave_And_Get() {
	t := s.T()
	prospectID := domain.NewID()
	v := s.newVetting(prospectID)
	require.NoError(t, s.repo.Save(s.Ctx, v))

	got, err := s.repo.GetByIDWithTenant(s.Ctx, v.ID, s.TenantID)
	require.NoError(t, err)
	require.Equal(t, v.ID.String(), got.ID.String())
	require.Equal(t, prospectID.String(), got.ProspectID.String())
	require.Equal(t, rentalDomain.WorkflowTypeStandard, got.WorkflowType)

	byProspect, err := s.repo.GetByProspectID(s.Ctx, prospectID, s.TenantID)
	require.NoError(t, err)
	require.Equal(t, v.ID.String(), byProspect.ID.String())
}

func (s *VettingWorkflowRepositoryIntegrationTestSuite) TestFindByStatus_And_Count() {
	t := s.T()
	v1 := s.newVetting(domain.NewID())
	require.NoError(t, s.repo.Create(s.Ctx, v1))
	v2 := s.newVetting(domain.NewID())
	require.NoError(t, s.repo.Create(s.Ctx, v2))

	pending, err := s.repo.FindPendingVetting(s.Ctx, s.TenantID)
	require.NoError(t, err)
	require.Len(t, pending, 2)

	cnt, err := s.repo.Count(s.Ctx, s.TenantID)
	require.NoError(t, err)
	require.Equal(t, int64(2), cnt)

	byStatus, err := s.repo.FindByStatus(s.Ctx, string(rentalDomain.VettingStatusPending), s.TenantID)
	require.NoError(t, err)
	require.Len(t, byStatus, 2)
}

func (s *VettingWorkflowRepositoryIntegrationTestSuite) TestUpdate_RoundTrip() {
	t := s.T()
	v := s.newVetting(domain.NewID())
	require.NoError(t, s.repo.Create(s.Ctx, v))

	v.OverallScore = 85.5
	v.TotalSteps = 4
	v.CompletedSteps = 2
	require.NoError(t, s.repo.Update(s.Ctx, v))

	got, err := s.repo.GetByIDWithTenant(s.Ctx, v.ID, s.TenantID)
	require.NoError(t, err)
	require.Equal(t, 85.5, got.OverallScore)
	require.Equal(t, 4, got.TotalSteps)
	require.Equal(t, 2, got.CompletedSteps)
}
