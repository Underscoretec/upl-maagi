package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"maagi/internal/shared/domain"
)

type UnitTestSuite struct {
	suite.Suite
	tenantID   domain.ID
	propertyID domain.ID
	ownerID    domain.ID
	createdBy  domain.ID
}

func (suite *UnitTestSuite) SetupTest() {
	suite.tenantID = domain.NewID()
	suite.propertyID = domain.NewID()
	suite.ownerID = domain.NewID()
	suite.createdBy = domain.NewID()
}

func (suite *UnitTestSuite) TestNewUnit() {
	unit := NewUnit(
		suite.tenantID,
		suite.propertyID,
		"A101",
		UnitTypeApartment,
		suite.createdBy,
	)

	assert.NotNil(suite.T(), unit)
	assert.False(suite.T(), unit.ID.IsEmpty())
	assert.Equal(suite.T(), suite.tenantID, unit.TenantID)
	assert.Equal(suite.T(), suite.propertyID, unit.PropertyID)
	assert.Equal(suite.T(), "A101", unit.UnitNumber)
	assert.Equal(suite.T(), UnitTypeApartment, unit.UnitType)
	assert.Equal(suite.T(), UnitStatusAvailable, unit.Status)
	assert.Equal(suite.T(), FurnishingUnfurnished, unit.Furnishing)
	assert.Equal(suite.T(), suite.createdBy, unit.CreatedBy)
	assert.Equal(suite.T(), 0, unit.Version)
	assert.Nil(suite.T(), unit.OwnerID)
	assert.Nil(suite.T(), unit.UpdatedBy)
}

func (suite *UnitTestSuite) TestUnitValidate_Success() {
	unit := NewUnit(
		suite.tenantID,
		suite.propertyID,
		"B202",
		UnitTypeStudio,
		suite.createdBy,
	)

	err := unit.Validate()
	assert.NoError(suite.T(), err)
}

func (suite *UnitTestSuite) TestUnitValidate_EmptyTenantID() {
	unit := NewUnit(
		domain.ID{},
		suite.propertyID,
		"C303",
		UnitTypeApartment,
		suite.createdBy,
	)

	err := unit.Validate()
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "tenant_id")
}

func (suite *UnitTestSuite) TestUnitValidate_EmptyPropertyID() {
	unit := NewUnit(
		suite.tenantID,
		domain.ID{},
		"D404",
		UnitTypeApartment,
		suite.createdBy,
	)

	err := unit.Validate()
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "property_id")
}

func (suite *UnitTestSuite) TestUnitValidate_EmptyUnitNumber() {
	unit := NewUnit(
		suite.tenantID,
		suite.propertyID,
		"",
		UnitTypeApartment,
		suite.createdBy,
	)

	err := unit.Validate()
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "unit_number")
}

func (suite *UnitTestSuite) TestUnitValidate_InvalidUnitType() {
	unit := NewUnit(
		suite.tenantID,
		suite.propertyID,
		"E505",
		UnitType("invalid_type"),
		suite.createdBy,
	)

	err := unit.Validate()
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "unit_type")
}

func (suite *UnitTestSuite) TestUnitValidate_InvalidStatus() {
	unit := NewUnit(
		suite.tenantID,
		suite.propertyID,
		"F606",
		UnitTypeApartment,
		suite.createdBy,
	)
	unit.Status = UnitStatus("invalid_status")

	err := unit.Validate()
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "status")
}

func (suite *UnitTestSuite) TestUnitValidate_NegativeBedrooms() {
	unit := NewUnit(
		suite.tenantID,
		suite.propertyID,
		"G707",
		UnitTypeApartment,
		suite.createdBy,
	)
	unit.Bedrooms = -1

	err := unit.Validate()
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "bedrooms")
}

func (suite *UnitTestSuite) TestUnitValidate_NegativeBathrooms() {
	unit := NewUnit(
		suite.tenantID,
		suite.propertyID,
		"H808",
		UnitTypeApartment,
		suite.createdBy,
	)
	unit.Bathrooms = -1

	err := unit.Validate()
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "bathrooms")
}

func (suite *UnitTestSuite) TestUnitValidate_NegativeTotalArea() {
	unit := NewUnit(
		suite.tenantID,
		suite.propertyID,
		"I909",
		UnitTypeApartment,
		suite.createdBy,
	)
	negativeArea := -100.0
	unit.TotalArea = &negativeArea

	err := unit.Validate()
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "total_area")
}

func (suite *UnitTestSuite) TestSetStatus_Success() {
	unit := NewUnit(
		suite.tenantID,
		suite.propertyID,
		"J010",
		UnitTypeApartment,
		suite.createdBy,
	)
	updatedBy := domain.NewID()

	err := unit.SetStatus(UnitStatusRented, updatedBy)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), UnitStatusRented, unit.Status)
	assert.Equal(suite.T(), &updatedBy, unit.UpdatedBy)
	assert.Equal(suite.T(), 1, unit.Version)
}

func (suite *UnitTestSuite) TestSetStatus_InvalidStatus() {
	unit := NewUnit(
		suite.tenantID,
		suite.propertyID,
		"K111",
		UnitTypeApartment,
		suite.createdBy,
	)
	updatedBy := domain.NewID()

	err := unit.SetStatus(UnitStatus("invalid"), updatedBy)

	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "invalid status")
	assert.Equal(suite.T(), UnitStatusAvailable, unit.Status) // Status unchanged
	assert.Equal(suite.T(), 0, unit.Version)                  // Version unchanged
}

func (suite *UnitTestSuite) TestMarkAsRented() {
	unit := NewUnit(
		suite.tenantID,
		suite.propertyID,
		"L212",
		UnitTypeApartment,
		suite.createdBy,
	)
	updatedBy := domain.NewID()

	err := unit.MarkAsRented(updatedBy)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), UnitStatusRented, unit.Status)
	assert.True(suite.T(), unit.IsRented())
	assert.False(suite.T(), unit.IsAvailable())
}

func (suite *UnitTestSuite) TestMarkAsAvailable() {
	unit := NewUnit(
		suite.tenantID,
		suite.propertyID,
		"M313",
		UnitTypeApartment,
		suite.createdBy,
	)
	updatedBy := domain.NewID()

	// First mark as rented
	_ = unit.MarkAsRented(updatedBy)

	// Then mark as available
	err := unit.MarkAsAvailable(updatedBy)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), UnitStatusAvailable, unit.Status)
	assert.True(suite.T(), unit.IsAvailable())
	assert.False(suite.T(), unit.IsRented())
}

func (suite *UnitTestSuite) TestMarkAsOwnerOccupied() {
	unit := NewUnit(
		suite.tenantID,
		suite.propertyID,
		"N414",
		UnitTypeApartment,
		suite.createdBy,
	)
	updatedBy := domain.NewID()

	err := unit.MarkAsOwnerOccupied(updatedBy)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), UnitStatusOwnerOccupied, unit.Status)
}

func (suite *UnitTestSuite) TestMarkUnderMaintenance() {
	unit := NewUnit(
		suite.tenantID,
		suite.propertyID,
		"O515",
		UnitTypeApartment,
		suite.createdBy,
	)
	updatedBy := domain.NewID()

	err := unit.MarkUnderMaintenance(updatedBy)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), UnitStatusMaintenance, unit.Status)
}

func (suite *UnitTestSuite) TestSetOwner() {
	unit := NewUnit(
		suite.tenantID,
		suite.propertyID,
		"P616",
		UnitTypeApartment,
		suite.createdBy,
	)
	updatedBy := domain.NewID()

	assert.False(suite.T(), unit.HasUnitOwner())

	unit.SetOwner(suite.ownerID, updatedBy)

	assert.True(suite.T(), unit.HasUnitOwner())
	assert.Equal(suite.T(), &suite.ownerID, unit.OwnerID)
	assert.Equal(suite.T(), &updatedBy, unit.UpdatedBy)
	assert.Equal(suite.T(), 1, unit.Version)
}

func (suite *UnitTestSuite) TestHasUnitOwner_WithOwner() {
	unit := NewUnit(
		suite.tenantID,
		suite.propertyID,
		"Q717",
		UnitTypeApartment,
		suite.createdBy,
	)
	unit.OwnerID = &suite.ownerID

	assert.True(suite.T(), unit.HasUnitOwner())
}

func (suite *UnitTestSuite) TestHasUnitOwner_WithEmptyOwner() {
	unit := NewUnit(
		suite.tenantID,
		suite.propertyID,
		"R818",
		UnitTypeApartment,
		suite.createdBy,
	)
	emptyID := domain.ID{}
	unit.OwnerID = &emptyID

	assert.False(suite.T(), unit.HasUnitOwner())
}

func (suite *UnitTestSuite) TestHasUnitOwner_NilOwner() {
	unit := NewUnit(
		suite.tenantID,
		suite.propertyID,
		"S919",
		UnitTypeApartment,
		suite.createdBy,
	)

	assert.False(suite.T(), unit.HasUnitOwner())
}

func (suite *UnitTestSuite) TestUpdate_Success() {
	unit := NewUnit(
		suite.tenantID,
		suite.propertyID,
		"T020",
		UnitTypeApartment,
		suite.createdBy,
	)
	updatedBy := domain.NewID()
	floorNumber := 5
	totalArea := 85.5

	err := unit.Update(
		"T021",
		UnitTypeStudio,
		&floorNumber,
		&totalArea,
		1,
		1,
		FurnishingFullyFurnished,
		"Updated description",
		updatedBy,
	)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "T021", unit.UnitNumber)
	assert.Equal(suite.T(), UnitTypeStudio, unit.UnitType)
	assert.Equal(suite.T(), &floorNumber, unit.FloorNumber)
	assert.Equal(suite.T(), &totalArea, unit.TotalArea)
	assert.Equal(suite.T(), 1, unit.Bedrooms)
	assert.Equal(suite.T(), 1, unit.Bathrooms)
	assert.Equal(suite.T(), FurnishingFullyFurnished, unit.Furnishing)
	assert.Equal(suite.T(), "Updated description", unit.Description)
	assert.Equal(suite.T(), &updatedBy, unit.UpdatedBy)
	assert.Equal(suite.T(), 1, unit.Version)
}

func (suite *UnitTestSuite) TestUpdate_EmptyUnitNumber() {
	unit := NewUnit(
		suite.tenantID,
		suite.propertyID,
		"U121",
		UnitTypeApartment,
		suite.createdBy,
	)
	updatedBy := domain.NewID()

	err := unit.Update(
		"",
		UnitTypeStudio,
		nil,
		nil,
		1,
		1,
		FurnishingUnfurnished,
		"Description",
		updatedBy,
	)

	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "unit_number")
	assert.Equal(suite.T(), "U121", unit.UnitNumber) // Unchanged
}

func (suite *UnitTestSuite) TestUpdate_InvalidUnitType() {
	unit := NewUnit(
		suite.tenantID,
		suite.propertyID,
		"V222",
		UnitTypeApartment,
		suite.createdBy,
	)
	updatedBy := domain.NewID()

	err := unit.Update(
		"V223",
		UnitType("invalid_type"),
		nil,
		nil,
		1,
		1,
		FurnishingUnfurnished,
		"Description",
		updatedBy,
	)

	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "unit_type")
	assert.Equal(suite.T(), UnitTypeApartment, unit.UnitType) // Unchanged
}

func (suite *UnitTestSuite) TestIncrementVersion() {
	unit := NewUnit(
		suite.tenantID,
		suite.propertyID,
		"W323",
		UnitTypeApartment,
		suite.createdBy,
	)

	assert.Equal(suite.T(), 0, unit.Version)

	unit.IncrementVersion()
	assert.Equal(suite.T(), 1, unit.Version)

	unit.IncrementVersion()
	assert.Equal(suite.T(), 2, unit.Version)
}

func (suite *UnitTestSuite) TestTableName() {
	unit := Unit{}
	assert.Equal(suite.T(), "property.units", unit.TableName())
}

// Test UnitType enum functions

func (suite *UnitTestSuite) TestUnitTypeFromString_ValidTypes() {
	testCases := []struct {
		input    string
		expected UnitType
	}{
		{"apartment", UnitTypeApartment},
		{"studio", UnitTypeStudio},
		{"penthouse", UnitTypePenthouse},
		{"loft", UnitTypeLoft},
		{"duplex", UnitTypeDuplex},
		{"retail", UnitTypeRetail},
		{"office", UnitTypeOffice},
		{"warehouse", UnitTypeWarehouse},
		{"parking", UnitTypeParking},
		{"storage", UnitTypeStorage},
		{"commercial", UnitTypeCommercial},
	}

	for _, tc := range testCases {
		result := UnitTypeFromString(tc.input)
		assert.Equal(suite.T(), tc.expected, result, "Failed for input: %s", tc.input)
	}
}

func (suite *UnitTestSuite) TestUnitTypeFromString_InvalidType() {
	result := UnitTypeFromString("invalid_type")
	assert.Equal(suite.T(), UnitTypeApartment, result) // Default to apartment
}

func (suite *UnitTestSuite) TestIsValidUnitType() {
	validTypes := []string{
		"apartment", "studio", "penthouse", "loft", "duplex",
		"retail", "office", "warehouse", "parking", "storage", "commercial",
	}

	for _, t := range validTypes {
		assert.True(suite.T(), IsValidUnitType(t), "Expected %s to be valid", t)
	}

	assert.False(suite.T(), IsValidUnitType("invalid"))
	assert.False(suite.T(), IsValidUnitType(""))
	assert.False(suite.T(), IsValidUnitType("APARTMENT")) // Case sensitive
}

// Test UnitStatus enum functions

func (suite *UnitTestSuite) TestUnitStatusFromString_ValidStatuses() {
	testCases := []struct {
		input    string
		expected UnitStatus
	}{
		{"available", UnitStatusAvailable},
		{"rented", UnitStatusRented},
		{"owner_occupied", UnitStatusOwnerOccupied},
		{"maintenance", UnitStatusMaintenance},
		{"renovation", UnitStatusRenovation},
		{"reserved", UnitStatusReserved},
		{"inactive", UnitStatusInactive},
	}

	for _, tc := range testCases {
		result := UnitStatusFromString(tc.input)
		assert.Equal(suite.T(), tc.expected, result, "Failed for input: %s", tc.input)
	}
}

func (suite *UnitTestSuite) TestUnitStatusFromString_InvalidStatus() {
	result := UnitStatusFromString("invalid_status")
	assert.Equal(suite.T(), UnitStatusAvailable, result) // Default to available
}

func (suite *UnitTestSuite) TestIsValidUnitStatus() {
	validStatuses := []string{
		"available", "rented", "owner_occupied",
		"maintenance", "renovation", "reserved", "inactive",
	}

	for _, s := range validStatuses {
		assert.True(suite.T(), IsValidUnitStatus(s), "Expected %s to be valid", s)
	}

	assert.False(suite.T(), IsValidUnitStatus("invalid"))
	assert.False(suite.T(), IsValidUnitStatus(""))
	assert.False(suite.T(), IsValidUnitStatus("AVAILABLE")) // Case sensitive
}

// Test all enum values are defined

func (suite *UnitTestSuite) TestUnitTypes() {
	types := []UnitType{
		UnitTypeApartment,
		UnitTypeStudio,
		UnitTypePenthouse,
		UnitTypeLoft,
		UnitTypeDuplex,
		UnitTypeRetail,
		UnitTypeOffice,
		UnitTypeWarehouse,
		UnitTypeParking,
		UnitTypeStorage,
		UnitTypeCommercial,
	}

	for _, t := range types {
		assert.NotEmpty(suite.T(), string(t))
		assert.True(suite.T(), IsValidUnitType(string(t)))
	}
}

func (suite *UnitTestSuite) TestUnitStatuses() {
	statuses := []UnitStatus{
		UnitStatusAvailable,
		UnitStatusRented,
		UnitStatusOwnerOccupied,
		UnitStatusMaintenance,
		UnitStatusRenovation,
		UnitStatusReserved,
		UnitStatusInactive,
	}

	for _, s := range statuses {
		assert.NotEmpty(suite.T(), string(s))
		assert.True(suite.T(), IsValidUnitStatus(string(s)))
	}
}

func TestUnitTestSuite(t *testing.T) {
	suite.Run(t, new(UnitTestSuite))
}

// ─────────────────────────────────────────────────────────────────────────────
// F8 — MarkOccupied / Vacate / Reserve / CancelReservation lease-binding tests
// ─────────────────────────────────────────────────────────────────────────────

func (suite *UnitTestSuite) newAvailableUnit() *Unit {
	return NewUnit(suite.tenantID, suite.propertyID, "A101", UnitTypeApartment, suite.createdBy)
}

func (suite *UnitTestSuite) TestMarkOccupied_AvailableUnit_SetsCurrentLease() {
	unit := suite.newAvailableUnit()
	leaseID := domain.NewID()
	updatedBy := domain.NewID()

	err := unit.MarkOccupied(leaseID, updatedBy)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), UnitStatusRented, unit.Status)
	assert.NotNil(suite.T(), unit.CurrentLeaseID)
	assert.Equal(suite.T(), leaseID, *unit.CurrentLeaseID)
}

func (suite *UnitTestSuite) TestMarkOccupied_SameLeaseReClaiming_IsNoOp() {
	unit := suite.newAvailableUnit()
	leaseID := domain.NewID()
	updatedBy := domain.NewID()

	suite.Require().NoError(unit.MarkOccupied(leaseID, updatedBy))
	versionAfterFirst := unit.Version

	err := unit.MarkOccupied(leaseID, updatedBy)

	assert.NoError(suite.T(), err, "re-claiming by the same lease must be idempotent")
	assert.Equal(suite.T(), versionAfterFirst, unit.Version, "no-op should not bump version")
	assert.Equal(suite.T(), leaseID, *unit.CurrentLeaseID)
}

func (suite *UnitTestSuite) TestMarkOccupied_DifferentLease_Rejects() {
	unit := suite.newAvailableUnit()
	firstLease := domain.NewID()
	conflictingLease := domain.NewID()
	updatedBy := domain.NewID()

	suite.Require().NoError(unit.MarkOccupied(firstLease, updatedBy))

	err := unit.MarkOccupied(conflictingLease, updatedBy)

	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "already occupied by lease "+firstLease.String())
	assert.Equal(suite.T(), firstLease, *unit.CurrentLeaseID, "current lease must not be overwritten")
}

func (suite *UnitTestSuite) TestMarkOccupied_StaleRentedNullLeaseID_AdoptsCaller() {
	// Pre-F8 backfill scenario: row was 'rented' but CurrentLeaseID is NULL
	// (because the backfill hasn't run yet, or a unit was occupied before
	// the F8 migration). MarkOccupied should adopt the caller as the
	// occupier rather than erroring — otherwise re-activation is blocked.
	unit := suite.newAvailableUnit()
	unit.Status = UnitStatusRented
	unit.CurrentLeaseID = nil

	leaseID := domain.NewID()
	err := unit.MarkOccupied(leaseID, domain.NewID())

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), unit.CurrentLeaseID)
	assert.Equal(suite.T(), leaseID, *unit.CurrentLeaseID)
}

func (suite *UnitTestSuite) TestMarkOccupied_InvalidStatus_Rejects() {
	unit := suite.newAvailableUnit()
	unit.Status = UnitStatusMaintenance

	err := unit.MarkOccupied(domain.NewID(), domain.NewID())

	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "current status is maintenance")
}

func (suite *UnitTestSuite) TestVacate_ClearsCurrentLeaseID() {
	unit := suite.newAvailableUnit()
	leaseID := domain.NewID()
	updatedBy := domain.NewID()

	suite.Require().NoError(unit.MarkOccupied(leaseID, updatedBy))
	suite.Require().NotNil(unit.CurrentLeaseID)

	err := unit.Vacate(leaseID, updatedBy)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), UnitStatusAvailable, unit.Status)
	assert.Nil(suite.T(), unit.CurrentLeaseID, "Vacate must clear current_lease_id")
}

func (suite *UnitTestSuite) TestReserve_SetsCurrentLeaseID() {
	unit := suite.newAvailableUnit()
	leaseID := domain.NewID()

	err := unit.Reserve(leaseID, domain.NewID())

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), UnitStatusReserved, unit.Status)
	assert.NotNil(suite.T(), unit.CurrentLeaseID)
	assert.Equal(suite.T(), leaseID, *unit.CurrentLeaseID)
}

func (suite *UnitTestSuite) TestCancelReservation_ClearsCurrentLeaseID() {
	unit := suite.newAvailableUnit()
	leaseID := domain.NewID()

	suite.Require().NoError(unit.Reserve(leaseID, domain.NewID()))
	suite.Require().NotNil(unit.CurrentLeaseID)

	err := unit.CancelReservation(leaseID, domain.NewID())

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), UnitStatusAvailable, unit.Status)
	assert.Nil(suite.T(), unit.CurrentLeaseID)
}

func (suite *UnitTestSuite) TestMarkOccupied_FromReserved_PromotesAndKeepsLease() {
	// A unit reserved for a lease should be promotable into 'rented' by the
	// same lease, with CurrentLeaseID staying set.
	unit := suite.newAvailableUnit()
	leaseID := domain.NewID()
	updatedBy := domain.NewID()

	suite.Require().NoError(unit.Reserve(leaseID, updatedBy))

	err := unit.MarkOccupied(leaseID, updatedBy)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), UnitStatusRented, unit.Status)
	assert.Equal(suite.T(), leaseID, *unit.CurrentLeaseID)
}
