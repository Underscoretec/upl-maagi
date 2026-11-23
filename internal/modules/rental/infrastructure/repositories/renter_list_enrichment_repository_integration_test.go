//go:build integration

package repositories

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// RenterListEnrichmentRepositoryIntegrationTestSuite exercises the raw pgx
// queries backing GET /api/v1/renters' active_lease / outstanding_balance /
// summary fields against a real database — seeding a renter with an active
// lease (quarterly cadence) and an OPEN financial.invoices row carrying an
// outstanding balance, then asserting GetRenterBalances and
// GetPortfolioSummary surface exactly what ListRenterProfilesEnriched needs.
//
// Outstanding sources from financial.invoices (this system is invoice-first —
// rental.rent_payments is not populated in production), keyed by
// client_id = renter-profile id (not user id, not lease-derived).
type RenterListEnrichmentRepositoryIntegrationTestSuite struct {
	suite.Suite
	IntegrationTestSuite
	repository *RenterListEnrichmentRepository
	renterRepo rentalDomain.RenterProfileRepository
	leaseRepo  rentalDomain.LeaseRepository
}

func (suite *RenterListEnrichmentRepositoryIntegrationTestSuite) SetupSuite() {
	suite.IntegrationTestSuite.SetupSuite(suite.T())
	suite.repository = NewRenterListEnrichmentRepository(suite.Pool)
	suite.renterRepo = NewRenterProfileRepository(suite.Pool)
	suite.leaseRepo = NewLeaseRepository(suite.Pool)
}

func (suite *RenterListEnrichmentRepositoryIntegrationTestSuite) TearDownSuite() {
	suite.IntegrationTestSuite.TearDownSuite(suite.T())
}

func (suite *RenterListEnrichmentRepositoryIntegrationTestSuite) SetupTest() {
	suite.IntegrationTestSuite.SetupTest(suite.T())
}

// seedProperty inserts a minimal property.properties row (+ optional unit)
// directly via SQL — the same minimal schema the harness sets up in
// IntegrationTestSuite.SetupSuite for the enriched lease reads.
func (suite *RenterListEnrichmentRepositoryIntegrationTestSuite) seedProperty(propertyID domain.ID, title string) {
	_, err := suite.Pool.Exec(suite.Ctx,
		`INSERT INTO property.properties
			(id, tenant_id, owner_id, title, property_type, city, country, created_by)
		 VALUES ($1, $2, $3, $4, 'residential', 'Test City', 'CI', $3)`,
		propertyID.String(), suite.TenantID.String(), domain.NewID().String(), title,
	)
	require.NoError(suite.T(), err)
}

func (suite *RenterListEnrichmentRepositoryIntegrationTestSuite) seedUnit(unitID, propertyID domain.ID, unitNumber string) {
	_, err := suite.Pool.Exec(suite.Ctx,
		`INSERT INTO property.units (id, tenant_id, property_id, unit_number, created_by)
		 VALUES ($1, $2, $3, $4, $2)`,
		unitID.String(), suite.TenantID.String(), propertyID.String(), unitNumber,
	)
	require.NoError(suite.T(), err)
}

// seedInvoice inserts a financial.invoices row for the given renter
// (client_id = renter-profile id) with the given status and outstanding
// amount (minor units, XOF).
func (suite *RenterListEnrichmentRepositoryIntegrationTestSuite) seedInvoice(renterID domain.ID, status string, outstandingAmount int64) {
	id := domain.NewID().String()
	_, err := suite.Pool.Exec(suite.Ctx,
		`INSERT INTO financial.invoices
			(id, tenant_id, client_id, status, outstanding_amount,
			 invoice_number, invoice_type, issue_date, due_date, created_by)
		 VALUES ($1, $2, $3, $4, $5::jsonb, $6, 'rental', CURRENT_DATE, CURRENT_DATE + 30, $2)`,
		id, suite.TenantID.String(), renterID.String(), status,
		`{"amount": `+strconv.FormatInt(outstandingAmount, 10)+`, "currency": "XOF"}`,
		"INV-"+id[:8],
	)
	require.NoError(suite.T(), err)
}

func (suite *RenterListEnrichmentRepositoryIntegrationTestSuite) TestGetRenterBalances_ActiveLeaseAndOutstanding() {
	// Seed renter.
	renter, err := CreateTestRenterProfile(domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	require.NoError(suite.T(), suite.renterRepo.Create(suite.Ctx, renter))

	// Seed property + unit.
	propertyID := domain.NewID()
	suite.seedProperty(propertyID, "Villa Almadies")
	unitID := domain.NewID()
	suite.seedUnit(unitID, propertyID, "A1")

	// Seed an active, quarterly-cadence lease for the renter.
	lease, err := suite.mkLease(propertyID, renter.ID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	lease.UnitID = &unitID
	lease.Status = rentalDomain.LeaseStatusActive
	lease.LeaseTerms.PaymentFrequency = rentalDomain.PaymentFrequencyQuarterly
	require.NoError(suite.T(), suite.leaseRepo.Create(suite.Ctx, lease))

	// Seed an open invoice (status=partial) with a 300,000 XOF outstanding
	// balance, plus a paid invoice that must NOT contribute.
	suite.seedInvoice(renter.ID, "partial", 300000)
	suite.seedInvoice(renter.ID, "paid", 0)

	balances, err := suite.repository.GetRenterBalances(suite.Ctx, suite.TenantID, []domain.ID{renter.ID})
	require.NoError(suite.T(), err)

	info, ok := balances[renter.ID]
	require.True(suite.T(), ok, "renter should have an entry in the balances map")
	require.NotNil(suite.T(), info.ActiveLease, "renter should have an active lease")

	assert := suite.Assert()
	assert.Equal(lease.ID, info.ActiveLease.LeaseID)
	assert.Equal("Villa Almadies", info.ActiveLease.PropertyName)
	assert.Equal("A1", info.ActiveLease.UnitLabel)
	assert.Equal(int64(500000), info.ActiveLease.MonthlyRent.Amount)
	assert.Equal("XOF", info.ActiveLease.MonthlyRent.Currency)
	assert.Equal(rentalDomain.PaymentFrequencyQuarterly, info.ActiveLease.PaymentFrequency)
	assert.Equal(int64(500000*3), info.ActiveLease.AmountDueNextCycle.Amount, "quarterly amount due = monthly_rent x 3")
	assert.Equal("XOF", info.ActiveLease.AmountDueNextCycle.Currency)
	assert.Equal(int64(300000), info.Outstanding, "outstanding sums only open (partial/sent/overdue) invoices")
}

func (suite *RenterListEnrichmentRepositoryIntegrationTestSuite) TestGetRenterBalances_NoActiveLease_AbsentFromMap() {
	renter, err := CreateTestRenterProfile(domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	require.NoError(suite.T(), suite.renterRepo.Create(suite.Ctx, renter))

	balances, err := suite.repository.GetRenterBalances(suite.Ctx, suite.TenantID, []domain.ID{renter.ID})
	require.NoError(suite.T(), err)

	_, ok := balances[renter.ID]
	suite.Assert().False(ok, "renter with no active lease and no open invoices should be absent from the balances map")
}

func (suite *RenterListEnrichmentRepositoryIntegrationTestSuite) TestGetRenterBalances_OutstandingWithoutActiveLease() {
	// A renter can owe money (open invoice) without currently having an active
	// lease — e.g. a former renter with an unpaid final invoice. Outstanding is
	// keyed on client_id directly, independent of the lease join.
	renter, err := CreateTestRenterProfile(domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	renter.Status = rentalDomain.RenterStatusFormer
	require.NoError(suite.T(), suite.renterRepo.Create(suite.Ctx, renter))

	suite.seedInvoice(renter.ID, "overdue", 75000)

	balances, err := suite.repository.GetRenterBalances(suite.Ctx, suite.TenantID, []domain.ID{renter.ID})
	require.NoError(suite.T(), err)

	info, ok := balances[renter.ID]
	require.True(suite.T(), ok, "renter with an open invoice should be present even without an active lease")
	suite.Assert().Nil(info.ActiveLease)
	suite.Assert().Equal(int64(75000), info.Outstanding)
}

func (suite *RenterListEnrichmentRepositoryIntegrationTestSuite) TestGetPortfolioSummary_Aggregates() {
	// Renter #1: active, with an active lease + an open invoice.
	renter1, err := CreateTestRenterProfile(domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	require.NoError(suite.T(), suite.renterRepo.Create(suite.Ctx, renter1))

	propertyID := domain.NewID()
	suite.seedProperty(propertyID, "Villa Almadies")

	lease1, err := suite.mkLease(propertyID, renter1.ID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	lease1.Status = rentalDomain.LeaseStatusActive
	require.NoError(suite.T(), suite.leaseRepo.Create(suite.Ctx, lease1))

	suite.seedInvoice(renter1.ID, "partial", 300000) // open — counts
	suite.seedInvoice(renter1.ID, "paid", 0)         // closed — must not count

	// Renter #2: former, no active lease, no outstanding.
	renter2, err := CreateTestRenterProfile(domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	renter2.Status = rentalDomain.RenterStatusFormer
	require.NoError(suite.T(), suite.renterRepo.Create(suite.Ctx, renter2))

	summary, err := suite.repository.GetPortfolioSummary(suite.Ctx, suite.TenantID)
	require.NoError(suite.T(), err)

	assert := suite.Assert()
	assert.Equal(int64(2), summary.TotalRenters)
	assert.Equal(int64(1), summary.ActiveRenters)
	assert.Equal(int64(1), summary.FormerRenters)
	assert.Equal(int64(1), summary.WithOutstanding)
	assert.Equal(int64(300000), summary.TotalOutstanding)
	assert.Equal(int64(500000), summary.TotalMonthlyRentActive)
}

func TestRenterListEnrichmentRepositoryIntegrationTestSuite(t *testing.T) {
	suite.Run(t, new(RenterListEnrichmentRepositoryIntegrationTestSuite))
}
