package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
)

// MockUnitRepository is a mock implementation of UnitRepository
type MockUnitRepository struct {
	mock.Mock
}

func (m *MockUnitRepository) Save(ctx context.Context, unit *propertyDomain.Unit) error {
	args := m.Called(ctx, unit)
	return args.Error(0)
}

func (m *MockUnitRepository) FindByID(ctx context.Context, id domain.ID) (*propertyDomain.Unit, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*propertyDomain.Unit), args.Error(1)
}

func (m *MockUnitRepository) FindByPropertyID(ctx context.Context, propertyID domain.ID) ([]propertyDomain.Unit, error) {
	args := m.Called(ctx, propertyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]propertyDomain.Unit), args.Error(1)
}

func (m *MockUnitRepository) FindByPropertyAndNumber(ctx context.Context, propertyID domain.ID, unitNumber string) (*propertyDomain.Unit, error) {
	args := m.Called(ctx, propertyID, unitNumber)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*propertyDomain.Unit), args.Error(1)
}

func (m *MockUnitRepository) FindAvailableByPropertyID(ctx context.Context, propertyID domain.ID) ([]propertyDomain.Unit, error) {
	args := m.Called(ctx, propertyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]propertyDomain.Unit), args.Error(1)
}

func (m *MockUnitRepository) FindByStatus(ctx context.Context, propertyID domain.ID, status propertyDomain.UnitStatus) ([]propertyDomain.Unit, error) {
	args := m.Called(ctx, propertyID, status)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]propertyDomain.Unit), args.Error(1)
}

func (m *MockUnitRepository) FindByOwnerID(ctx context.Context, ownerID domain.ID) ([]propertyDomain.Unit, error) {
	args := m.Called(ctx, ownerID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]propertyDomain.Unit), args.Error(1)
}

func (m *MockUnitRepository) UpdateStatus(ctx context.Context, unitID domain.ID, status propertyDomain.UnitStatus, updatedBy domain.ID) error {
	args := m.Called(ctx, unitID, status, updatedBy)
	return args.Error(0)
}

func (m *MockUnitRepository) Delete(ctx context.Context, id domain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUnitRepository) CountByPropertyID(ctx context.Context, propertyID domain.ID) (int64, error) {
	args := m.Called(ctx, propertyID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockUnitRepository) CountAvailableByPropertyID(ctx context.Context, propertyID domain.ID) (int64, error) {
	args := m.Called(ctx, propertyID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockUnitRepository) ExistsByPropertyAndNumber(ctx context.Context, propertyID domain.ID, unitNumber string) (bool, error) {
	args := m.Called(ctx, propertyID, unitNumber)
	return args.Bool(0), args.Error(1)
}

func (m *MockUnitRepository) CountByPropertyIDAndStatus(ctx context.Context, propertyID domain.ID, status propertyDomain.UnitStatus) (int64, error) {
	args := m.Called(ctx, propertyID, status)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockUnitRepository) CountByTenantID(ctx context.Context, tenantID domain.ID) (int64, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockUnitRepository) CountByTenantIDAndStatus(ctx context.Context, tenantID domain.ID, status propertyDomain.UnitStatus) (int64, error) {
	args := m.Called(ctx, tenantID, status)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockUnitRepository) CountManagedByTenantID(ctx context.Context, tenantID domain.ID) (int64, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockUnitRepository) CountManagedByTenantIDAndStatus(ctx context.Context, tenantID domain.ID, status propertyDomain.UnitStatus) (int64, error) {
	args := m.Called(ctx, tenantID, status)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockUnitRepository) ListManagedByTenantIDAndStatusPaged(ctx context.Context, tenantID domain.ID, status propertyDomain.UnitStatus, limit, offset int) ([]propertyDomain.UnitWithProperty, int64, error) {
	args := m.Called(ctx, tenantID, status, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]propertyDomain.UnitWithProperty), args.Get(1).(int64), args.Error(2)
}

// MinimalPropertyRepo is a mock for the property repository interface used by UnitService
type MinimalPropertyRepo struct {
	mock.Mock
}

func (m *MinimalPropertyRepo) FindByID(ctx context.Context, id domain.ID) (*propertyDomain.Property, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*propertyDomain.Property), args.Error(1)
}

func (m *MinimalPropertyRepo) Update(ctx context.Context, property *propertyDomain.Property) error {
	args := m.Called(ctx, property)
	return args.Error(0)
}

// UnitServiceTestSuite is the test suite for UnitService
type UnitServiceTestSuite struct {
	suite.Suite
	service      *UnitService
	unitRepo     *MockUnitRepository
	propertyRepo *MinimalPropertyRepo
	ctx          context.Context
	tenantID     domain.ID
	userID       domain.ID
	propertyID   domain.ID
	ownerID      domain.ID
}

func (suite *UnitServiceTestSuite) SetupTest() {
	suite.unitRepo = new(MockUnitRepository)
	suite.propertyRepo = new(MinimalPropertyRepo)
	suite.service = NewUnitService(suite.unitRepo, suite.propertyRepo)
	suite.ctx = context.Background()
	suite.tenantID = domain.NewID()
	suite.userID = domain.NewID()
	suite.propertyID = domain.NewID()
	suite.ownerID = domain.NewID()
}

func (suite *UnitServiceTestSuite) createTestProperty() *propertyDomain.Property {
	address := domain.Address{
		Street:     "123 Main St",
		City:       "New York",
		District:   "Manhattan",
		PostalCode: "10001",
		Country:    "USA",
	}
	property, _ := propertyDomain.NewProperty(
		"Test Property",
		"A test property",
		propertyDomain.PropertyTypeApartment,
		address,
		suite.ownerID,
		suite.userID,
		suite.tenantID,
	)
	property.ID = suite.propertyID
	return property
}

func (suite *UnitServiceTestSuite) createTestUnit() *propertyDomain.Unit {
	return propertyDomain.NewUnit(
		suite.tenantID,
		suite.propertyID,
		"A101",
		propertyDomain.UnitTypeApartment,
		suite.userID,
	)
}

// Test CreateUnit

func (suite *UnitServiceTestSuite) TestCreateUnit_Success() {
	property := suite.createTestProperty()
	suite.propertyRepo.On("FindByID", suite.ctx, suite.propertyID).Return(property, nil)
	suite.unitRepo.On("ExistsByPropertyAndNumber", suite.ctx, suite.propertyID, "A101").Return(false, nil)
	suite.unitRepo.On("Save", suite.ctx, mock.AnythingOfType("*domain.Unit")).Return(nil)
	suite.propertyRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Property")).Return(nil)

	req := CreateUnitRequest{
		UnitNumber: "A101",
		UnitType:   propertyDomain.UnitTypeApartment,
		Bedrooms:   2,
		Bathrooms:  1,
	}

	response, err := suite.service.CreateUnit(suite.ctx, suite.propertyID, req, suite.userID, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	assert.NotNil(suite.T(), response.Unit)
	assert.Equal(suite.T(), "A101", response.Unit.UnitNumber)
	assert.Equal(suite.T(), propertyDomain.UnitTypeApartment, response.Unit.UnitType)
	suite.unitRepo.AssertExpectations(suite.T())
	suite.propertyRepo.AssertExpectations(suite.T())
}

func (suite *UnitServiceTestSuite) TestCreateUnit_PropertyNotFound() {
	suite.propertyRepo.On("FindByID", suite.ctx, suite.propertyID).Return(nil, errors.New("not found"))

	req := CreateUnitRequest{
		UnitNumber: "A101",
		UnitType:   propertyDomain.UnitTypeApartment,
	}

	response, err := suite.service.CreateUnit(suite.ctx, suite.propertyID, req, suite.userID, suite.tenantID)

	assert.Error(suite.T(), err)
	assert.Equal(suite.T(), ErrPropertyNotFound, err)
	assert.Nil(suite.T(), response)
}

func (suite *UnitServiceTestSuite) TestCreateUnit_UnauthorizedAccess() {
	property := suite.createTestProperty()
	property.TenantID = domain.NewID() // Different tenant
	suite.propertyRepo.On("FindByID", suite.ctx, suite.propertyID).Return(property, nil)

	req := CreateUnitRequest{
		UnitNumber: "A101",
		UnitType:   propertyDomain.UnitTypeApartment,
	}

	response, err := suite.service.CreateUnit(suite.ctx, suite.propertyID, req, suite.userID, suite.tenantID)

	assert.Error(suite.T(), err)
	assert.Equal(suite.T(), ErrUnauthorizedUnitAccess, err)
	assert.Nil(suite.T(), response)
}

func (suite *UnitServiceTestSuite) TestCreateUnit_UnitAlreadyExists() {
	property := suite.createTestProperty()
	suite.propertyRepo.On("FindByID", suite.ctx, suite.propertyID).Return(property, nil)
	suite.unitRepo.On("ExistsByPropertyAndNumber", suite.ctx, suite.propertyID, "A101").Return(true, nil)

	req := CreateUnitRequest{
		UnitNumber: "A101",
		UnitType:   propertyDomain.UnitTypeApartment,
	}

	response, err := suite.service.CreateUnit(suite.ctx, suite.propertyID, req, suite.userID, suite.tenantID)

	assert.Error(suite.T(), err)
	assert.Equal(suite.T(), ErrUnitAlreadyExists, err)
	assert.Nil(suite.T(), response)
}

// Test GetUnit

func (suite *UnitServiceTestSuite) TestGetUnit_Success() {
	unit := suite.createTestUnit()
	suite.unitRepo.On("FindByID", suite.ctx, unit.ID).Return(unit, nil)

	response, err := suite.service.GetUnit(suite.ctx, unit.ID, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	assert.Equal(suite.T(), unit.ID, response.Unit.ID)
}

func (suite *UnitServiceTestSuite) TestGetUnit_NotFound() {
	unitID := domain.NewID()
	suite.unitRepo.On("FindByID", suite.ctx, unitID).Return(nil, errors.New("not found"))

	response, err := suite.service.GetUnit(suite.ctx, unitID, suite.tenantID)

	assert.Error(suite.T(), err)
	assert.Equal(suite.T(), ErrUnitNotFound, err)
	assert.Nil(suite.T(), response)
}

func (suite *UnitServiceTestSuite) TestGetUnit_UnauthorizedAccess() {
	unit := suite.createTestUnit()
	unit.TenantID = domain.NewID() // Different tenant
	suite.unitRepo.On("FindByID", suite.ctx, unit.ID).Return(unit, nil)

	response, err := suite.service.GetUnit(suite.ctx, unit.ID, suite.tenantID)

	assert.Error(suite.T(), err)
	assert.Equal(suite.T(), ErrUnauthorizedUnitAccess, err)
	assert.Nil(suite.T(), response)
}

// Test GetUnitsByProperty

func (suite *UnitServiceTestSuite) TestGetUnitsByProperty_Success() {
	property := suite.createTestProperty()
	units := []propertyDomain.Unit{
		*suite.createTestUnit(),
		*propertyDomain.NewUnit(suite.tenantID, suite.propertyID, "A102", propertyDomain.UnitTypeStudio, suite.userID),
	}

	suite.propertyRepo.On("FindByID", suite.ctx, suite.propertyID).Return(property, nil)
	suite.unitRepo.On("FindByPropertyID", suite.ctx, suite.propertyID).Return(units, nil)

	response, err := suite.service.GetUnitsByProperty(suite.ctx, suite.propertyID, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	assert.Len(suite.T(), response.Units, 2)
	assert.Equal(suite.T(), int64(2), response.Total)
}

func (suite *UnitServiceTestSuite) TestGetUnitsByProperty_PropertyNotFound() {
	suite.propertyRepo.On("FindByID", suite.ctx, suite.propertyID).Return(nil, errors.New("not found"))

	response, err := suite.service.GetUnitsByProperty(suite.ctx, suite.propertyID, suite.tenantID)

	assert.Error(suite.T(), err)
	assert.Equal(suite.T(), ErrPropertyNotFound, err)
	assert.Nil(suite.T(), response)
}

// Test GetUnitsByPropertyAndStatus

func (suite *UnitServiceTestSuite) TestGetUnitsByPropertyAndStatus_Success() {
	property := suite.createTestProperty()
	availableUnits := []propertyDomain.Unit{
		*suite.createTestUnit(),
	}

	suite.propertyRepo.On("FindByID", suite.ctx, suite.propertyID).Return(property, nil)
	suite.unitRepo.On("FindByStatus", suite.ctx, suite.propertyID, propertyDomain.UnitStatusAvailable).Return(availableUnits, nil)

	response, err := suite.service.GetUnitsByPropertyAndStatus(suite.ctx, suite.propertyID, suite.tenantID, propertyDomain.UnitStatusAvailable)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	assert.Len(suite.T(), response.Units, 1)
}

// Test GetUnitsByOwner

func (suite *UnitServiceTestSuite) TestGetUnitsByOwner_Success() {
	unit1 := suite.createTestUnit()
	unit1.OwnerID = &suite.ownerID

	unit2 := propertyDomain.NewUnit(suite.tenantID, suite.propertyID, "B202", propertyDomain.UnitTypeStudio, suite.userID)
	unit2.OwnerID = &suite.ownerID

	units := []propertyDomain.Unit{*unit1, *unit2}

	suite.unitRepo.On("FindByOwnerID", suite.ctx, suite.ownerID).Return(units, nil)

	response, err := suite.service.GetUnitsByOwner(suite.ctx, suite.ownerID, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	assert.Len(suite.T(), response.Units, 2)
}

func (suite *UnitServiceTestSuite) TestGetUnitsByOwner_FiltersByTenant() {
	unit1 := suite.createTestUnit()
	unit1.OwnerID = &suite.ownerID

	otherTenantID := domain.NewID()
	unit2 := propertyDomain.NewUnit(otherTenantID, suite.propertyID, "B202", propertyDomain.UnitTypeStudio, suite.userID)
	unit2.OwnerID = &suite.ownerID

	units := []propertyDomain.Unit{*unit1, *unit2}

	suite.unitRepo.On("FindByOwnerID", suite.ctx, suite.ownerID).Return(units, nil)

	response, err := suite.service.GetUnitsByOwner(suite.ctx, suite.ownerID, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	assert.Len(suite.T(), response.Units, 1) // Only one unit belongs to the tenant
}

// Test UpdateUnit

func (suite *UnitServiceTestSuite) TestUpdateUnit_Success() {
	unit := suite.createTestUnit()
	suite.unitRepo.On("FindByID", suite.ctx, unit.ID).Return(unit, nil)
	suite.unitRepo.On("Save", suite.ctx, mock.AnythingOfType("*domain.Unit")).Return(nil)

	newBedrooms := 3
	req := UpdateUnitRequest{
		Bedrooms: &newBedrooms,
	}

	response, err := suite.service.UpdateUnit(suite.ctx, unit.ID, req, suite.userID, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	assert.Equal(suite.T(), 3, response.Unit.Bedrooms)
}

func (suite *UnitServiceTestSuite) TestUpdateUnit_ChangeUnitNumber_Success() {
	unit := suite.createTestUnit()
	suite.unitRepo.On("FindByID", suite.ctx, unit.ID).Return(unit, nil)
	suite.unitRepo.On("ExistsByPropertyAndNumber", suite.ctx, suite.propertyID, "A102").Return(false, nil)
	suite.unitRepo.On("Save", suite.ctx, mock.AnythingOfType("*domain.Unit")).Return(nil)

	newNumber := "A102"
	req := UpdateUnitRequest{
		UnitNumber: &newNumber,
	}

	response, err := suite.service.UpdateUnit(suite.ctx, unit.ID, req, suite.userID, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	assert.Equal(suite.T(), "A102", response.Unit.UnitNumber)
}

func (suite *UnitServiceTestSuite) TestUpdateUnit_ChangeUnitNumber_Duplicate() {
	unit := suite.createTestUnit()
	suite.unitRepo.On("FindByID", suite.ctx, unit.ID).Return(unit, nil)
	suite.unitRepo.On("ExistsByPropertyAndNumber", suite.ctx, suite.propertyID, "A102").Return(true, nil)

	newNumber := "A102"
	req := UpdateUnitRequest{
		UnitNumber: &newNumber,
	}

	response, err := suite.service.UpdateUnit(suite.ctx, unit.ID, req, suite.userID, suite.tenantID)

	assert.Error(suite.T(), err)
	assert.Equal(suite.T(), ErrUnitAlreadyExists, err)
	assert.Nil(suite.T(), response)
}

func (suite *UnitServiceTestSuite) TestUpdateUnit_NotFound() {
	unitID := domain.NewID()
	suite.unitRepo.On("FindByID", suite.ctx, unitID).Return(nil, errors.New("not found"))

	req := UpdateUnitRequest{}

	response, err := suite.service.UpdateUnit(suite.ctx, unitID, req, suite.userID, suite.tenantID)

	assert.Error(suite.T(), err)
	assert.Equal(suite.T(), ErrUnitNotFound, err)
	assert.Nil(suite.T(), response)
}

// Test UpdateUnitStatus

func (suite *UnitServiceTestSuite) TestUpdateUnitStatus_Success() {
	unit := suite.createTestUnit()
	updatedUnit := *unit
	updatedUnit.Status = propertyDomain.UnitStatusRented

	suite.unitRepo.On("FindByID", suite.ctx, unit.ID).Return(unit, nil).Once()
	suite.unitRepo.On("UpdateStatus", suite.ctx, unit.ID, propertyDomain.UnitStatusRented, suite.userID).Return(nil)
	suite.unitRepo.On("FindByID", suite.ctx, unit.ID).Return(&updatedUnit, nil).Once()

	response, err := suite.service.UpdateUnitStatus(suite.ctx, unit.ID, propertyDomain.UnitStatusRented, suite.userID, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	assert.Equal(suite.T(), propertyDomain.UnitStatusRented, response.Unit.Status)
}

func (suite *UnitServiceTestSuite) TestUpdateUnitStatus_NotFound() {
	unitID := domain.NewID()
	suite.unitRepo.On("FindByID", suite.ctx, unitID).Return(nil, errors.New("not found"))

	response, err := suite.service.UpdateUnitStatus(suite.ctx, unitID, propertyDomain.UnitStatusRented, suite.userID, suite.tenantID)

	assert.Error(suite.T(), err)
	assert.Equal(suite.T(), ErrUnitNotFound, err)
	assert.Nil(suite.T(), response)
}

// Test DeleteUnit

func (suite *UnitServiceTestSuite) TestDeleteUnit_Success() {
	unit := suite.createTestUnit()
	property := suite.createTestProperty()

	suite.unitRepo.On("FindByID", suite.ctx, unit.ID).Return(unit, nil)
	suite.unitRepo.On("Delete", suite.ctx, unit.ID).Return(nil)
	suite.unitRepo.On("CountByPropertyID", suite.ctx, suite.propertyID).Return(int64(0), nil)
	suite.propertyRepo.On("FindByID", suite.ctx, suite.propertyID).Return(property, nil)
	suite.propertyRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Property")).Return(nil)

	err := suite.service.DeleteUnit(suite.ctx, unit.ID, suite.userID, suite.tenantID)

	assert.NoError(suite.T(), err)
	suite.unitRepo.AssertExpectations(suite.T())
}

func (suite *UnitServiceTestSuite) TestDeleteUnit_NotFound() {
	unitID := domain.NewID()
	suite.unitRepo.On("FindByID", suite.ctx, unitID).Return(nil, errors.New("not found"))

	err := suite.service.DeleteUnit(suite.ctx, unitID, suite.userID, suite.tenantID)

	assert.Error(suite.T(), err)
	assert.Equal(suite.T(), ErrUnitNotFound, err)
}

func (suite *UnitServiceTestSuite) TestDeleteUnit_CannotDeleteRentedUnit() {
	unit := suite.createTestUnit()
	unit.Status = propertyDomain.UnitStatusRented

	suite.unitRepo.On("FindByID", suite.ctx, unit.ID).Return(unit, nil)

	err := suite.service.DeleteUnit(suite.ctx, unit.ID, suite.userID, suite.tenantID)

	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "cannot delete a rented unit")
}

func (suite *UnitServiceTestSuite) TestDeleteUnit_UnauthorizedAccess() {
	unit := suite.createTestUnit()
	unit.TenantID = domain.NewID() // Different tenant

	suite.unitRepo.On("FindByID", suite.ctx, unit.ID).Return(unit, nil)

	err := suite.service.DeleteUnit(suite.ctx, unit.ID, suite.userID, suite.tenantID)

	assert.Error(suite.T(), err)
	assert.Equal(suite.T(), ErrUnauthorizedUnitAccess, err)
}

// Test GetUnitByPropertyAndNumber

func (suite *UnitServiceTestSuite) TestGetUnitByPropertyAndNumber_Success() {
	property := suite.createTestProperty()
	unit := suite.createTestUnit()

	suite.propertyRepo.On("FindByID", suite.ctx, suite.propertyID).Return(property, nil)
	suite.unitRepo.On("FindByPropertyAndNumber", suite.ctx, suite.propertyID, "A101").Return(unit, nil)

	response, err := suite.service.GetUnitByPropertyAndNumber(suite.ctx, suite.propertyID, "A101", suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	assert.Equal(suite.T(), "A101", response.Unit.UnitNumber)
}

func (suite *UnitServiceTestSuite) TestGetUnitByPropertyAndNumber_NotFound() {
	property := suite.createTestProperty()

	suite.propertyRepo.On("FindByID", suite.ctx, suite.propertyID).Return(property, nil)
	suite.unitRepo.On("FindByPropertyAndNumber", suite.ctx, suite.propertyID, "A999").Return(nil, errors.New("not found"))

	response, err := suite.service.GetUnitByPropertyAndNumber(suite.ctx, suite.propertyID, "A999", suite.tenantID)

	assert.Error(suite.T(), err)
	assert.Equal(suite.T(), ErrUnitNotFound, err)
	assert.Nil(suite.T(), response)
}

// Test GetUnitStatistics

// statusCounts mocks the per-status unit counts (missing statuses count 0).
func (suite *UnitServiceTestSuite) statusCounts(c map[propertyDomain.UnitStatus]int64) {
	for _, st := range []propertyDomain.UnitStatus{
		propertyDomain.UnitStatusAvailable, propertyDomain.UnitStatusRented,
		propertyDomain.UnitStatusOwnerOccupied, propertyDomain.UnitStatusMaintenance,
		propertyDomain.UnitStatusRenovation, propertyDomain.UnitStatusReserved,
		propertyDomain.UnitStatusInactive,
	} {
		suite.unitRepo.On("CountByPropertyIDAndStatus", suite.ctx, suite.propertyID, st).Return(c[st], nil)
	}
}

func (suite *UnitServiceTestSuite) TestGetUnitStatistics_Success() {
	property := suite.createTestProperty()

	suite.propertyRepo.On("FindByID", suite.ctx, suite.propertyID).Return(property, nil)
	suite.unitRepo.On("CountByPropertyID", suite.ctx, suite.propertyID).Return(int64(16), nil)
	suite.statusCounts(map[propertyDomain.UnitStatus]int64{
		propertyDomain.UnitStatusAvailable: 1, propertyDomain.UnitStatusRented: 15,
	})

	stats, err := suite.service.GetUnitStatistics(suite.ctx, suite.propertyID, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(16), stats["total_units"])
	assert.Equal(suite.T(), int64(1), stats["available_units"])
	assert.Equal(suite.T(), int64(15), stats["rented_units"])
	assert.Equal(suite.T(), 93.8, stats["occupancy_rate"], "a number the UI can display, not \"93.8%\"")
}

// Units under maintenance or reserved are not rented; inactive and owner-occupied
// units are not lettable, so they don't count against occupancy.
func (suite *UnitServiceTestSuite) TestGetUnitStatistics_StatusesCountedSeparately() {
	property := suite.createTestProperty()

	suite.propertyRepo.On("FindByID", suite.ctx, suite.propertyID).Return(property, nil)
	suite.unitRepo.On("CountByPropertyID", suite.ctx, suite.propertyID).Return(int64(10), nil)
	suite.statusCounts(map[propertyDomain.UnitStatus]int64{
		propertyDomain.UnitStatusRented: 4, propertyDomain.UnitStatusAvailable: 1,
		propertyDomain.UnitStatusMaintenance: 2, propertyDomain.UnitStatusReserved: 1,
		propertyDomain.UnitStatusInactive: 1, propertyDomain.UnitStatusOwnerOccupied: 1,
	})

	stats, err := suite.service.GetUnitStatistics(suite.ctx, suite.propertyID, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(4), stats["rented_units"])
	assert.Equal(suite.T(), int64(2), stats["maintenance_units"])
	assert.Equal(suite.T(), int64(1), stats["inactive_units"])
	assert.Equal(suite.T(), 50.0, stats["occupancy_rate"], "4 rented of 8 lettable")
}

func (suite *UnitServiceTestSuite) TestGetUnitStatistics_NoUnits() {
	property := suite.createTestProperty()

	suite.propertyRepo.On("FindByID", suite.ctx, suite.propertyID).Return(property, nil)
	suite.unitRepo.On("CountByPropertyID", suite.ctx, suite.propertyID).Return(int64(0), nil)
	suite.statusCounts(nil)

	stats, err := suite.service.GetUnitStatistics(suite.ctx, suite.propertyID, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(0), stats["total_units"])
	assert.Equal(suite.T(), 0.0, stats["occupancy_rate"])
}

func (suite *UnitServiceTestSuite) TestGetUnitStatistics_PropertyNotFound() {
	suite.propertyRepo.On("FindByID", suite.ctx, suite.propertyID).Return(nil, errors.New("not found"))

	stats, err := suite.service.GetUnitStatistics(suite.ctx, suite.propertyID, suite.tenantID)

	assert.Error(suite.T(), err)
	assert.Equal(suite.T(), ErrPropertyNotFound, err)
	assert.Nil(suite.T(), stats)
}

func TestUnitServiceTestSuite(t *testing.T) {
	suite.Run(t, new(UnitServiceTestSuite))
}
