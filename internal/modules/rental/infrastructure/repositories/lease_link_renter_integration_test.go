//go:build integration

package repositories

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	sit "maagi/internal/shared/integration_tests"
)

// Leasing consolidation — persistence coverage for the 5a/5b mechanism against a
// real DB:
//   - DepositCustody round-trips through the pgx writer/reader (new column).
//   - The "signed but not active" state (what LinkRenter leaves behind — conversion
//     ≠ activation) persists and reloads correctly, and its computed sub-state is
//     a pre-activation gate, never "active".
//
// The LinkRenter service orchestration itself is unit-tested in the application
// layer (lease_link_renter_decouple_test.go); this guards the persistence half
// that unit tests can't (the real writer/reader + column).
func (suite *LeaseRepositoryIntegrationTestSuite) TestDepositCustodyAndSignedNotActive_RoundTrip() {
	renterProfile, err := CreateTestRenterProfile(domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	require.NoError(suite.T(), VerifyTestRenterProfile(renterProfile, suite.UserID))

	lease, err := suite.mkLease(domain.NewID(), *renterProfile.UserID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	lease.RenterID = nil
	lease.SignedDate = nil
	lease.SignedContractURL = nil
	lease.Status = rentalDomain.LeaseStatusDraft
	lease.DepositCustody = rentalDomain.DepositHeldByOwner // non-default → proves the column is written, not defaulted
	require.NoError(suite.T(), suite.repository.Create(suite.Ctx, lease))

	// Reload the freshly-created draft — DepositCustody must survive the writer/reader.
	created, err := suite.repository.GetByIDWithTenant(suite.Ctx, lease.ID, suite.TenantID)
	require.NoError(suite.T(), err)
	assert.Equal(suite.T(), rentalDomain.DepositHeldByOwner, created.DepositCustody)
	assert.Equal(suite.T(), rentalDomain.LeaseSubStateReadyForSignature, created.ComputeSubState(false))

	// Mimic what LinkRenter persists: link renter + capture signature, stop before
	// activation (draft → pending, signed, not active).
	// fk_leases_renter → rental.renters(id): the linked renter must exist.
	sit.SeedRenter(suite.T(), suite.TestDB.SQL, renterProfile.ID, suite.TenantID)
	created.RenterID = &renterProfile.ID
	require.NoError(suite.T(), created.Sign(suite.UserID, "https://example.com/contract.pdf"))
	require.NoError(suite.T(), suite.repository.Update(suite.Ctx, created))

	reloaded, err := suite.repository.GetByIDWithTenant(suite.Ctx, lease.ID, suite.TenantID)
	require.NoError(suite.T(), err)
	assert.NotNil(suite.T(), reloaded.RenterID, "renter should be linked")
	assert.NotNil(suite.T(), reloaded.SignedDate, "signature should be captured")
	assert.Equal(suite.T(), rentalDomain.LeaseStatusPending, reloaded.Status, "signed → pending, not active")
	assert.NotEqual(suite.T(), rentalDomain.LeaseStatusActive, reloaded.Status)
	assert.Equal(suite.T(), rentalDomain.DepositHeldByOwner, reloaded.DepositCustody, "custody survives update")
	assert.NotEqual(suite.T(), rentalDomain.LeaseSubStateActive, reloaded.ComputeSubState(false))
}
