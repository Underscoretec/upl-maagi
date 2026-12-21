//go:build integration

package repositories

import (
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// TestRentWithholding_RoundTrips: the renter withholding period (rental.leases.withholding_from/_to) is
// written on create and update, read back on every lease read, and cleared.
func (suite *StoreOverrideHydrationIntegrationTestSuite) TestRentWithholding_RoundTrips() {
	lease, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	from := lease.StartDate.AddDate(0, 1, 0)
	require.NoError(suite.T(), lease.SetRentWithholding(rentalDomain.RentWithholdingInput{From: &from}))
	require.NoError(suite.T(), suite.repo.Create(suite.Ctx, lease))

	got, err := suite.repo.GetByIDWithTenant(suite.Ctx, lease.ID, suite.TenantID)
	require.NoError(suite.T(), err)
	require.NotNil(suite.T(), got.RentWithholding)
	y, m, d := from.Date()
	assert.Equal(suite.T(), time.Date(y, m, d, 0, 0, 0, 0, time.UTC), got.RentWithholding.From.UTC())
	assert.Nil(suite.T(), got.RentWithholding.To, "open-ended")

	to := from.AddDate(0, 6, 0)
	require.NoError(suite.T(), got.SetRentWithholding(rentalDomain.RentWithholdingInput{From: &from, To: &to}))
	require.NoError(suite.T(), suite.repo.Update(suite.Ctx, got))
	got, err = suite.repo.GetByIDWithTenant(suite.Ctx, lease.ID, suite.TenantID)
	require.NoError(suite.T(), err)
	require.NotNil(suite.T(), got.RentWithholding.To)
	ty, tm, td := to.Date()
	assert.Equal(suite.T(), time.Date(ty, tm, td, 0, 0, 0, 0, time.UTC), got.RentWithholding.To.UTC())

	require.NoError(suite.T(), got.SetRentWithholding(rentalDomain.RentWithholdingInput{}))
	require.NoError(suite.T(), suite.repo.Update(suite.Ctx, got))
	got, err = suite.repo.GetByIDWithTenant(suite.Ctx, lease.ID, suite.TenantID)
	require.NoError(suite.T(), err)
	assert.Nil(suite.T(), got.RentWithholding, "cleared")
}
