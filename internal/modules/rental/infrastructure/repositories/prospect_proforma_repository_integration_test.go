//go:build integration

package repositories

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

type ProspectProformaRepoIntegrationSuite struct {
	suite.Suite
	IntegrationTestSuite
	repo rentalDomain.ProspectProformaRepository
}

func TestProspectProformaRepoIntegration(t *testing.T) {
	suite.Run(t, new(ProspectProformaRepoIntegrationSuite))
}

func (s *ProspectProformaRepoIntegrationSuite) SetupSuite() {
	s.IntegrationTestSuite.SetupSuite(s.T())
	s.repo = NewProspectProformaRepository(s.Pool)
	s.IntegrationTestSuite.Ctx = database.ContextWithTenant(context.Background(), s.TenantID.String())
}

func (s *ProspectProformaRepoIntegrationSuite) TearDownSuite() {
	s.IntegrationTestSuite.TearDownSuite(s.T())
}
func (s *ProspectProformaRepoIntegrationSuite) SetupTest() { s.IntegrationTestSuite.SetupTest(s.T()) }

func (s *ProspectProformaRepoIntegrationSuite) TestVersionsRoundTrip() {
	t := s.T()
	prospectID, leaseID := domain.NewID(), domain.NewID()
	now := time.Now().UTC().Truncate(time.Microsecond)

	cur, err := s.repo.Current(s.Ctx, s.TenantID, prospectID)
	require.NoError(t, err)
	assert.Nil(t, cur, "no proforma yet")

	v1 := rentalDomain.NewProspectProforma(s.TenantID, prospectID, leaseID, 1, s.UserID, now)
	require.NoError(t, s.repo.Save(s.Ctx, v1))
	require.NoError(t, v1.Issue(15, json.RawMessage(`{"lines":[{"code":"prepaid_rent","total_minor":400000}],"total_minor":832500}`), 832500, "XOF", s.UserID, now))
	require.NoError(t, v1.Accept(true, "prospect pays 3 months up front", nil, s.UserID, now))
	require.NoError(t, s.repo.Save(s.Ctx, v1), "update in place")

	got, err := s.repo.Current(s.Ctx, s.TenantID, prospectID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, rentalDomain.ProformaStatusPendingApproval, got.Status)
	assert.Equal(t, leaseID, got.LeaseID)
	require.NotNil(t, got.TotalMinor)
	assert.Equal(t, int64(832500), *got.TotalMinor)
	assert.Equal(t, "prospect pays 3 months up front", got.Justification)
	require.NotNil(t, got.Approval)
	assert.True(t, got.Approval.Required)
	assert.JSONEq(t, string(v1.Snapshot), string(got.Snapshot))
	require.NotNil(t, got.ValidUntil)
	assert.True(t, got.ValidUntil.Equal(now.AddDate(0, 0, 15)))
	require.NotNil(t, got.CreatedBy)
	assert.Equal(t, s.UserID, *got.CreatedBy)

	require.NoError(t, got.Reject("rent floor 135 000", s.UserID, now))
	require.NoError(t, s.repo.Save(s.Ctx, got))
	v2 := rentalDomain.NewProspectProforma(s.TenantID, prospectID, leaseID, 2, s.UserID, now)
	require.NoError(t, s.repo.Save(s.Ctx, v2))

	hist, err := s.repo.History(s.Ctx, s.TenantID, prospectID)
	require.NoError(t, err)
	require.Len(t, hist, 2)
	assert.Equal(t, 2, hist[0].Version, "newest first")
	assert.Equal(t, rentalDomain.ProformaStatusSuperseded, hist[1].Status)
	assert.Equal(t, "rent floor 135 000", hist[1].Note)
}

func (s *ProspectProformaRepoIntegrationSuite) TestTenantIsolation() {
	t := s.T()
	prospectID := domain.NewID()
	require.NoError(t, s.repo.Save(s.Ctx, rentalDomain.NewProspectProforma(s.TenantID, prospectID, domain.NewID(), 1, s.UserID, time.Now().UTC())))

	other := domain.NewID()
	otherCtx := database.ContextWithTenant(context.Background(), other.String())
	got, err := s.repo.Current(otherCtx, other, prospectID)
	require.NoError(t, err)
	assert.Nil(t, got, "another tenant cannot see the proforma (FORCE RLS)")
}
