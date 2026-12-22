package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"maagi/internal/shared/domain"
)

type PropertyTestSuite struct {
	suite.Suite
	tenantID  domain.ID
	ownerID   domain.ID
	createdBy domain.ID
	address   domain.Address
}

func (suite *PropertyTestSuite) SetupTest() {
	suite.tenantID = domain.NewID()
	suite.ownerID = domain.NewID()
	suite.createdBy = domain.NewID()
	suite.address = domain.Address{
		Street:     "123 Main St",
		City:       "New York",
		District:   "Manhattan",
		PostalCode: "10001",
		Country:    "USA",
	}
}

func (suite *PropertyTestSuite) TestNewProperty() {
	// Test valid property creation
	property, err := NewProperty(
		"Beautiful House",
		"A beautiful house in downtown",
		PropertyTypeHouse,
		suite.address,
		suite.ownerID,
		suite.createdBy,
		suite.tenantID,
	)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), property)
	assert.Equal(suite.T(), "Beautiful House", property.Title)
	assert.Equal(suite.T(), "A beautiful house in downtown", property.Description)
	assert.Equal(suite.T(), PropertyTypeHouse, property.PropertyType)
	assert.Equal(suite.T(), PropertyStatusAvailable, property.PropertyStatus)
	assert.Equal(suite.T(), suite.address, property.Address)
	assert.Equal(suite.T(), suite.ownerID, property.OwnerID)
	assert.Equal(suite.T(), suite.tenantID, property.TenantID)
	assert.Equal(suite.T(), PropertyConditionGood, property.Characteristics.Condition)
	assert.Equal(suite.T(), FurnishingUnfurnished, property.Characteristics.Furnishing)
	assert.Empty(suite.T(), property.Documents)
	assert.Empty(suite.T(), property.Images)
}

func (suite *PropertyTestSuite) TestNewPropertyValidation() {
	// Test empty title
	_, err := NewProperty(
		"",
		"Description",
		PropertyTypeHouse,
		suite.address,
		suite.ownerID,
		suite.createdBy,
		suite.tenantID,
	)
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "title")

	// Test empty owner ID
	_, err = NewProperty(
		"Title",
		"Description",
		PropertyTypeHouse,
		suite.address,
		domain.ID{},
		suite.createdBy,
		suite.tenantID,
	)
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "owner")

	// Test empty created by
	_, err = NewProperty(
		"Title",
		"Description",
		PropertyTypeHouse,
		suite.address,
		suite.ownerID,
		domain.ID{},
		suite.tenantID,
	)
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "created by")
}

func (suite *PropertyTestSuite) TestUpdateDetails() {
	property, _ := NewProperty(
		"Original Title",
		"Original Description",
		PropertyTypeHouse,
		suite.address,
		suite.ownerID,
		suite.createdBy,
		suite.tenantID,
	)

	// Test successful update
	err := property.UpdateDetails("New Title", "New Description")
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "New Title", property.Title)
	assert.Equal(suite.T(), "New Description", property.Description)

	// Test empty title
	err = property.UpdateDetails("", "New Description")
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "title")
}

func (suite *PropertyTestSuite) TestChangeStatus() {
	property, _ := NewProperty(
		"Test Property",
		"Description",
		PropertyTypeHouse,
		suite.address,
		suite.ownerID,
		suite.createdBy,
		suite.tenantID,
	)

	// Test valid status change (using legacy "rented" which normalizes to "fully_rented")
	err := property.ChangeStatus(PropertyStatusRented, "Property has been rented")
	assert.NoError(suite.T(), err)
	// Legacy "rented" status is normalized to "fully_rented"
	assert.Equal(suite.T(), PropertyStatusFullyRented, property.PropertyStatus)

	// Test same status change (should fail) - using legacy "rented" should still detect same status
	err = property.ChangeStatus(PropertyStatusRented, "Already rented")
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "already")

	// Test same status change with new status value
	err = property.ChangeStatus(PropertyStatusFullyRented, "Already fully rented")
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "already")
}

func (suite *PropertyTestSuite) TestUpdateCharacteristics() {
	property, _ := NewProperty(
		"Test Property",
		"Description",
		PropertyTypeHouse,
		suite.address,
		suite.ownerID,
		suite.createdBy,
		suite.tenantID,
	)

	livingArea := 120.0
	yearBuilt := 2020
	newCharacteristics := PropertyCharacteristics{
		TotalArea:    150.5,
		LivingArea:   &livingArea,
		Bedrooms:     3,
		Bathrooms:    2,
		Floors:       2,
		YearBuilt:    &yearBuilt,
		Condition:    PropertyConditionExcellent,
		Furnishing:   FurnishingFullyFurnished,
		ParkingSpaces: 2,
	}

	// Test successful update
	err := property.UpdateCharacteristics(newCharacteristics)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), newCharacteristics.TotalArea, property.Characteristics.TotalArea)
	assert.Equal(suite.T(), newCharacteristics.Bedrooms, property.Characteristics.Bedrooms)
	assert.Equal(suite.T(), newCharacteristics.Condition, property.Characteristics.Condition)
	assert.Equal(suite.T(), newCharacteristics.LivingArea, property.Characteristics.LivingArea)
	assert.Equal(suite.T(), newCharacteristics.YearBuilt, property.Characteristics.YearBuilt)

	// Test invalid area (negative)
	invalidCharacteristics := newCharacteristics
	invalidCharacteristics.TotalArea = -10.0
	err = property.UpdateCharacteristics(invalidCharacteristics)
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "area")
}

func (suite *PropertyTestSuite) TestAddDocument() {
	property, _ := NewProperty(
		"Test Property",
		"Description",
		PropertyTypeHouse,
		suite.address,
		suite.ownerID,
		suite.createdBy,
		suite.tenantID,
	)

	// Test adding document
	document, err := property.AddDocument(
		DocumentTypeTitleDeed,
		"Property Deed",
		"deed.pdf",
		"https://example.com/deed.pdf",
		suite.createdBy,
	)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), document)
	assert.False(suite.T(), document.ID.IsEmpty())
	assert.Len(suite.T(), property.Documents, 1)

	doc := property.Documents[0]
	assert.Equal(suite.T(), document.ID, doc.ID)
	assert.Equal(suite.T(), DocumentTypeTitleDeed, doc.DocumentType)
	assert.Equal(suite.T(), "Property Deed", doc.Title)
	assert.Equal(suite.T(), "deed.pdf", doc.FileName)
	assert.Equal(suite.T(), "https://example.com/deed.pdf", doc.FileURL)
	assert.Equal(suite.T(), suite.createdBy, doc.UploadedBy)
	// UploadedAt would be set by GORM when saved to database

	// Test adding duplicate document type (should succeed - multiple docs of same type allowed)
	_, err = property.AddDocument(
		DocumentTypeTitleDeed,
		"Updated Property Deed",
		"deed_v2.pdf",
		"https://example.com/deed_v2.pdf",
		suite.createdBy,
	)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), property.Documents, 2)
}

func (suite *PropertyTestSuite) TestAddImage() {
	property, _ := NewProperty(
		"Test Property",
		"Description",
		PropertyTypeHouse,
		suite.address,
		suite.ownerID,
		suite.createdBy,
		suite.tenantID,
	)

	// Test adding image
	image, err := property.AddImage(
		ImageTypeExterior,
		"Front View",
		"front.jpg",
		"https://example.com/front.jpg",
		suite.createdBy,
	)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), image)
	assert.False(suite.T(), image.ID.IsEmpty())
	assert.Len(suite.T(), property.Images, 1)

	img := property.Images[0]
	assert.Equal(suite.T(), image.ID, img.ID)
	assert.Equal(suite.T(), ImageTypeExterior, img.ImageType)
	assert.Equal(suite.T(), "Front View", img.Title)
	assert.Equal(suite.T(), "front.jpg", img.FileName)
	assert.Equal(suite.T(), "https://example.com/front.jpg", img.ImageURL)
	assert.Equal(suite.T(), suite.createdBy, img.UploadedBy)
	assert.True(suite.T(), img.IsPrimary) // First image should be primary by default
}

func (suite *PropertyTestSuite) TestSetPrimaryImage() {
	property, _ := NewProperty(
		"Test Property",
		"Description",
		PropertyTypeHouse,
		suite.address,
		suite.ownerID,
		suite.createdBy,
		suite.tenantID,
	)

	// Add multiple images
	_, _ = property.AddImage(ImageTypeExterior, "Front", "front.jpg", "url1", suite.createdBy)
	image2, _ := property.AddImage(ImageTypeInterior, "Living Room", "living.jpg", "url2", suite.createdBy)

	// Test setting primary image
	err := property.SetPrimaryImage(image2.ID)
	assert.NoError(suite.T(), err)

	// Check that only the selected image is primary
	for _, img := range property.Images {
		if img.ID == image2.ID {
			assert.True(suite.T(), img.IsPrimary)
		} else {
			assert.False(suite.T(), img.IsPrimary)
		}
	}

	// Test setting non-existent image as primary
	nonExistentID := domain.NewID()
	err = property.SetPrimaryImage(nonExistentID)
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "not found")
}

func (suite *PropertyTestSuite) TestTransferOwnership() {
	property, _ := NewProperty(
		"Test Property",
		"Description",
		PropertyTypeHouse,
		suite.address,
		suite.ownerID,
		suite.createdBy,
		suite.tenantID,
	)

	newOwnerID := domain.NewID()
	transferredBy := domain.NewID()

	// Test successful ownership transfer
	err := property.TransferOwnership(newOwnerID, transferredBy, "Sale completed")
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), newOwnerID, property.OwnerID)

	// Test transfer to same owner (should fail)
	err = property.TransferOwnership(newOwnerID, transferredBy, "Same owner")
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "already owned")

	// Test transfer with empty new owner
	err = property.TransferOwnership(domain.ID{}, transferredBy, "Empty owner")
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "new owner")
}

func (suite *PropertyTestSuite) TestPropertyTypes() {
	// Test all property types are defined
	types := []PropertyType{
		PropertyTypeResidential,
		PropertyTypeHouse,
		PropertyTypeApartment,
		PropertyTypeLand,
		PropertyTypeCommercial,
		PropertyTypeOffice,
		PropertyTypeWarehouse,
		PropertyTypeRetail,
	}

	for _, pType := range types {
		assert.NotEmpty(suite.T(), string(pType))
	}
}

func (suite *PropertyTestSuite) TestPropertyStatuses() {
	// Test all property statuses are defined
	statuses := []PropertyStatus{
		PropertyStatusAvailable,
		PropertyStatusSold,
		PropertyStatusRented,
		PropertyStatusUnderConstruction,
		PropertyStatusMaintenance,
		PropertyStatusInactive,
	}

	for _, status := range statuses {
		assert.NotEmpty(suite.T(), string(status))
	}
}

func (suite *PropertyTestSuite) TestPropertyConditions() {
	// Test all property conditions are defined
	conditions := []PropertyCondition{
		PropertyConditionExcellent,
		PropertyConditionGood,
		PropertyConditionFair,
		PropertyConditionPoor,
		PropertyConditionRenovationNeeded,
	}

	for _, condition := range conditions {
		assert.NotEmpty(suite.T(), string(condition))
	}
}

func (suite *PropertyTestSuite) TestDocumentTypes() {
	// Test all document types are defined
	docTypes := []DocumentType{
		DocumentTypeTitleDeed,
		DocumentTypeLandCertificate,
		DocumentTypeBuildingPermit,
		DocumentTypeTaxDocument,
		DocumentTypeInspectionReport,
		DocumentTypeInsurance,
		DocumentTypeOther,
	}

	for _, docType := range docTypes {
		assert.NotEmpty(suite.T(), string(docType))
	}
}

func (suite *PropertyTestSuite) TestImageTypes() {
	// Test all image types are defined
	imageTypes := []ImageType{
		ImageTypeExterior,
		ImageTypeInterior,
		ImageTypeKitchen,
		ImageTypeBathroom,
		ImageTypeBedroom,
		ImageTypeLivingRoom,
		ImageTypeGarden,
		ImageTypePool,
		ImageTypeParking,
		ImageTypeFloorPlan,
		ImageTypeOther,
	}

	for _, imageType := range imageTypes {
		assert.NotEmpty(suite.T(), string(imageType))
	}
}

func TestPropertyTestSuite(t *testing.T) {
	suite.Run(t, new(PropertyTestSuite))
}
func TestDraftCannotLeaveDraftWithoutOwnerAndCity(t *testing.T) {
	tenantID, userID := domain.NewID(), domain.NewID()
	p, err := NewDraftProperty("Draft", "", PropertyTypeHouse, domain.Address{Street: "s"}, domain.ID{}, userID, tenantID, false, OwnershipModelSingleOwner)
	if err != nil {
		t.Fatal(err)
	}
	if p.PropertyStatus != PropertyStatusDraft {
		t.Fatalf("status = %s, want draft", p.PropertyStatus)
	}
	if err := p.ChangeStatus(PropertyStatusAvailable, ""); err == nil {
		t.Fatal("a draft without owner or city must not become available")
	}
	p.OwnerID = domain.NewID()
	if err := p.ChangeStatus(PropertyStatusAvailable, ""); err == nil {
		t.Fatal("a draft without a city must not become available")
	}
	p.City = "Abidjan"
	if err := p.ChangeStatus(PropertyStatusAvailable, ""); err != nil {
		t.Fatalf("complete draft should become available: %v", err)
	}
}
