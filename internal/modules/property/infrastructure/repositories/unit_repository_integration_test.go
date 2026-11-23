//go:build integration

package repositories

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

type UnitRepositoryIntegrationTestSuite struct {
	PropertyIntegrationTestSuite
	repo       *UnitRepository
	propertyID domain.ID
}

func (suite *UnitRepositoryIntegrationTestSuite) SetupSuite() {
	suite.PropertyIntegrationTestSuite.SetupSuite()
	suite.Ctx = database.ContextWithTenant(suite.Ctx, suite.TenantID.String())
	suite.repo = NewUnitRepository(suite.Pool)
}

func (suite *UnitRepositoryIntegrationTestSuite) TearDownSuite() {
	suite.PropertyIntegrationTestSuite.TearDownSuite()
}

func (suite *UnitRepositoryIntegrationTestSuite) SetupTest() {
	suite.PropertyIntegrationTestSuite.SetupTest()
	property, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)
	propertyRepo := NewPropertyRepository(suite.Pool)
	require.NoError(suite.T(), propertyRepo.Create(suite.Ctx, property))
	suite.propertyID = property.ID
}

func TestUnitRepositoryIntegrationTestSuite(t *testing.T) {
	suite.Run(t, new(UnitRepositoryIntegrationTestSuite))
}

func (suite *UnitRepositoryIntegrationTestSuite) newUnit(number string) *propertyDomain.Unit {
	u := propertyDomain.NewUnit(suite.TenantID, suite.propertyID, number, propertyDomain.UnitTypeApartment, suite.UserID)
	rent := domain.Money{Amount: 250000, Currency: "XOF"}
	u.MarketRent = &rent
	return u
}

// TestCountManaged_EnumCastRegression guards the property_status enum-vs-text[]
// bug: without `p.property_status::text`, CountManagedByTenantID(AndStatus) raised
// "operator does not exist: property.property_status <> text" at runtime, which the
// KPI service swallowed to 0 — so the agency Overview showed 0 rented / 0% occupancy
// despite active leases. These must run without error and count the seeded rented unit.
func (suite *UnitRepositoryIntegrationTestSuite) TestCountManaged_EnumCastRegression() {
	t := suite.T()
	u := suite.newUnit("MG-1")
	require.NoError(t, suite.repo.Save(suite.Ctx, u))
	require.NoError(t, suite.repo.UpdateStatus(suite.Ctx, u.ID, propertyDomain.UnitStatusRented, suite.UserID))

	rented, err := suite.repo.CountManagedByTenantIDAndStatus(suite.Ctx, suite.TenantID, propertyDomain.UnitStatusRented)
	require.NoError(t, err) // pre-fix: enum vs text[] operator error
	require.GreaterOrEqual(t, rented, int64(1))

	total, err := suite.repo.CountManagedByTenantID(suite.Ctx, suite.TenantID)
	require.NoError(t, err)
	require.GreaterOrEqual(t, total, int64(1))
}

func (suite *UnitRepositoryIntegrationTestSuite) TestSave_Get_RoundTrip() {
	t := suite.T()
	u := suite.newUnit("A-101")
	require.NoError(t, suite.repo.Save(suite.Ctx, u))

	got, err := suite.repo.FindByID(suite.Ctx, u.ID)
	require.NoError(t, err)
	require.Equal(t, u.ID.String(), got.ID.String())
	require.Equal(t, "A-101", got.UnitNumber)
	require.Equal(t, suite.propertyID.String(), got.PropertyID.String())
	require.Equal(t, propertyDomain.UnitStatusAvailable, got.Status)
	require.NotNil(t, got.MarketRent)
	require.Equal(t, int64(250000), got.MarketRent.Amount)

	byNum, err := suite.repo.FindByPropertyAndNumber(suite.Ctx, suite.propertyID, "A-101")
	require.NoError(t, err)
	require.Equal(t, u.ID.String(), byNum.ID.String())

	exists, err := suite.repo.ExistsByPropertyAndNumber(suite.Ctx, suite.propertyID, "A-101")
	require.NoError(t, err)
	require.True(t, exists)
}

func (suite *UnitRepositoryIntegrationTestSuite) TestSave_Update_And_Status() {
	t := suite.T()
	u := suite.newUnit("A-102")
	require.NoError(t, suite.repo.Save(suite.Ctx, u))

	u.Bedrooms = 3
	require.NoError(t, suite.repo.Save(suite.Ctx, u))
	got, err := suite.repo.FindByID(suite.Ctx, u.ID)
	require.NoError(t, err)
	require.Equal(t, 3, got.Bedrooms)

	require.NoError(t, suite.repo.UpdateStatus(suite.Ctx, u.ID, propertyDomain.UnitStatusRented, suite.UserID))
	got, err = suite.repo.FindByID(suite.Ctx, u.ID)
	require.NoError(t, err)
	require.Equal(t, propertyDomain.UnitStatusRented, got.Status)
}

func (suite *UnitRepositoryIntegrationTestSuite) TestFindByProperty_And_Counts() {
	t := suite.T()
	require.NoError(t, suite.repo.Save(suite.Ctx, suite.newUnit("B-1")))
	require.NoError(t, suite.repo.Save(suite.Ctx, suite.newUnit("B-2")))

	units, err := suite.repo.FindByPropertyID(suite.Ctx, suite.propertyID)
	require.NoError(t, err)
	require.Len(t, units, 2)

	cnt, err := suite.repo.CountByPropertyID(suite.Ctx, suite.propertyID)
	require.NoError(t, err)
	require.Equal(t, int64(2), cnt)

	avail, err := suite.repo.CountAvailableByPropertyID(suite.Ctx, suite.propertyID)
	require.NoError(t, err)
	require.Equal(t, int64(2), avail)

	tenantCnt, err := suite.repo.CountByTenantID(suite.Ctx, suite.TenantID)
	require.NoError(t, err)
	require.GreaterOrEqual(t, tenantCnt, int64(2))
}
