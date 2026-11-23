package services

import (
	"context"

	"github.com/stretchr/testify/mock"

	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
)

// MockPropertyRepository is a consolidated mock implementation of PropertyRepository
type MockPropertyRepository struct {
	mock.Mock
}

// Core CRUD operations
func (m *MockPropertyRepository) FindByID(ctx context.Context, id domain.ID) (*propertyDomain.Property, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*propertyDomain.Property), args.Error(1)
}

func (m *MockPropertyRepository) Create(ctx context.Context, property *propertyDomain.Property) error {
	args := m.Called(ctx, property)
	return args.Error(0)
}

func (m *MockPropertyRepository) Update(ctx context.Context, property *propertyDomain.Property) error {
	args := m.Called(ctx, property)
	return args.Error(0)
}

func (m *MockPropertyRepository) Save(ctx context.Context, property *propertyDomain.Property) error {
	args := m.Called(ctx, property)
	return args.Error(0)
}

func (m *MockPropertyRepository) Delete(ctx context.Context, id domain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// Search and query operations
func (m *MockPropertyRepository) FindByOwner(ctx context.Context, ownerID domain.ID, tenantID domain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	args := m.Called(ctx, ownerID, tenantID, limit, offset)
	return args.Get(0).([]*propertyDomain.Property), args.Get(1).(int64), args.Error(2)
}

func (m *MockPropertyRepository) FindByOwnerWithOptions(ctx context.Context, ownerID domain.ID, tenantID domain.ID, limit, offset int, includeArchived bool) ([]*propertyDomain.Property, int64, error) {
	args := m.Called(ctx, ownerID, tenantID, limit, offset, includeArchived)
	return args.Get(0).([]*propertyDomain.Property), args.Get(1).(int64), args.Error(2)
}

func (m *MockPropertyRepository) FindByTenant(ctx context.Context, tenantID domain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	args := m.Called(ctx, tenantID, limit, offset)
	return args.Get(0).([]*propertyDomain.Property), args.Get(1).(int64), args.Error(2)
}

func (m *MockPropertyRepository) FindByTenantWithStatusFilter(ctx context.Context, tenantID domain.ID, limit, offset int, statusFilter *propertyDomain.PropertyStatus, hasActiveEngagementType *string, hasAvailableUnit *bool) ([]*propertyDomain.Property, int64, error) {
	args := m.Called(ctx, tenantID, limit, offset, statusFilter, hasActiveEngagementType, hasAvailableUnit)
	return args.Get(0).([]*propertyDomain.Property), args.Get(1).(int64), args.Error(2)
}

func (m *MockPropertyRepository) FindByTenantWithStatusFilterAndOptions(ctx context.Context, tenantID domain.ID, limit, offset int, statusFilter *propertyDomain.PropertyStatus, includeArchived bool, hasActiveEngagementType *string, hasAvailableUnit *bool) ([]*propertyDomain.Property, int64, error) {
	args := m.Called(ctx, tenantID, limit, offset, statusFilter, includeArchived, hasActiveEngagementType, hasAvailableUnit)
	return args.Get(0).([]*propertyDomain.Property), args.Get(1).(int64), args.Error(2)
}

func (m *MockPropertyRepository) FindByStatus(ctx context.Context, status propertyDomain.PropertyStatus, tenantID domain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	args := m.Called(ctx, status, tenantID, limit, offset)
	return args.Get(0).([]*propertyDomain.Property), args.Get(1).(int64), args.Error(2)
}

func (m *MockPropertyRepository) FindByType(ctx context.Context, propertyType propertyDomain.PropertyType, tenantID domain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	args := m.Called(ctx, propertyType, tenantID, limit, offset)
	return args.Get(0).([]*propertyDomain.Property), args.Get(1).(int64), args.Error(2)
}

func (m *MockPropertyRepository) SearchProperties(ctx context.Context, criteria propertyDomain.PropertySearchCriteria) ([]*propertyDomain.Property, int64, error) {
	args := m.Called(ctx, criteria)
	return args.Get(0).([]*propertyDomain.Property), args.Get(1).(int64), args.Error(2)
}

func (m *MockPropertyRepository) FindNearby(ctx context.Context, latitude, longitude float64, radiusKm int, tenantID domain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	args := m.Called(ctx, latitude, longitude, radiusKm, tenantID, limit, offset)
	return args.Get(0).([]*propertyDomain.Property), args.Get(1).(int64), args.Error(2)
}

// Detailed query operations
func (m *MockPropertyRepository) FindByIDWithDetails(ctx context.Context, id domain.ID) (*propertyDomain.Property, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*propertyDomain.Property), args.Error(1)
}

func (m *MockPropertyRepository) FindByIDWithImages(ctx context.Context, id domain.ID) (*propertyDomain.Property, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*propertyDomain.Property), args.Error(1)
}

func (m *MockPropertyRepository) FindByIDWithDocuments(ctx context.Context, id domain.ID) (*propertyDomain.Property, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*propertyDomain.Property), args.Error(1)
}

func (m *MockPropertyRepository) FindByIDWithUnits(ctx context.Context, id domain.ID) (*propertyDomain.Property, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*propertyDomain.Property), args.Error(1)
}

// Property code operations
func (m *MockPropertyRepository) FindByPropertyCode(ctx context.Context, propertyCode string) (*propertyDomain.Property, error) {
	args := m.Called(ctx, propertyCode)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*propertyDomain.Property), args.Error(1)
}

func (m *MockPropertyRepository) PropertyCodeExists(ctx context.Context, propertyCode string) (bool, error) {
	args := m.Called(ctx, propertyCode)
	return args.Bool(0), args.Error(1)
}

func (m *MockPropertyRepository) FindByTenantPrefix(ctx context.Context, tenantPrefix string, tenantID domain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	args := m.Called(ctx, tenantPrefix, tenantID, limit, offset)
	return args.Get(0).([]*propertyDomain.Property), args.Get(1).(int64), args.Error(2)
}

func (m *MockPropertyRepository) GenerateUniquePropertyCode(ctx context.Context, tenantID, propertyID domain.ID) (string, error) {
	args := m.Called(ctx, tenantID, propertyID)
	return args.String(0), args.Error(1)
}

func (m *MockPropertyRepository) ReservePropertyCode(ctx context.Context, propertyCode string, propertyID domain.ID) error {
	args := m.Called(ctx, propertyCode, propertyID)
	return args.Error(0)
}

// Statistics operations
func (m *MockPropertyRepository) CountByOwner(ctx context.Context, ownerID domain.ID, tenantID domain.ID) (int64, error) {
	args := m.Called(ctx, ownerID, tenantID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockPropertyRepository) CountByStatus(ctx context.Context, status propertyDomain.PropertyStatus, tenantID domain.ID) (int64, error) {
	args := m.Called(ctx, status, tenantID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockPropertyRepository) GetPropertyValueStats(ctx context.Context, tenantID domain.ID) (propertyDomain.PropertyValueStats, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).(propertyDomain.PropertyValueStats), args.Error(1)
}

func (m *MockPropertyRepository) GetPropertyCodeStats(ctx context.Context, tenantID domain.ID) (propertyDomain.PropertyCodeStats, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).(propertyDomain.PropertyCodeStats), args.Error(1)
}

// MockSalesListingRepository is a mock implementation for sales listings
type MockSalesListingRepository struct {
	mock.Mock
}

func (m *MockSalesListingRepository) FindByID(ctx context.Context, id domain.ID) (*propertyDomain.SalesListing, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*propertyDomain.SalesListing), args.Error(1)
}

func (m *MockSalesListingRepository) FindByProperty(ctx context.Context, propertyID domain.ID) ([]*propertyDomain.SalesListing, error) {
	args := m.Called(ctx, propertyID)
	return args.Get(0).([]*propertyDomain.SalesListing), args.Error(1)
}

func (m *MockSalesListingRepository) FindActive(ctx context.Context, tenantID domain.ID, limit, offset int) ([]*propertyDomain.SalesListing, int64, error) {
	args := m.Called(ctx, tenantID, limit, offset)
	return args.Get(0).([]*propertyDomain.SalesListing), args.Get(1).(int64), args.Error(2)
}

func (m *MockSalesListingRepository) Create(ctx context.Context, listing *propertyDomain.SalesListing) error {
	args := m.Called(ctx, listing)
	return args.Error(0)
}

func (m *MockSalesListingRepository) Update(ctx context.Context, listing *propertyDomain.SalesListing) error {
	args := m.Called(ctx, listing)
	return args.Error(0)
}

func (m *MockSalesListingRepository) Delete(ctx context.Context, id domain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockSalesListingRepository) SearchListings(ctx context.Context, criteria propertyDomain.ListingSearchCriteria) ([]*propertyDomain.SalesListing, int64, error) {
	args := m.Called(ctx, criteria)
	return args.Get(0).([]*propertyDomain.SalesListing), args.Get(1).(int64), args.Error(2)
}

// MockRentalListingRepository is a mock implementation for rental listings
type MockRentalListingRepository struct {
	mock.Mock
}

func (m *MockRentalListingRepository) FindByID(ctx context.Context, id domain.ID) (*propertyDomain.RentalListing, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*propertyDomain.RentalListing), args.Error(1)
}

func (m *MockRentalListingRepository) FindByProperty(ctx context.Context, propertyID domain.ID) ([]*propertyDomain.RentalListing, error) {
	args := m.Called(ctx, propertyID)
	return args.Get(0).([]*propertyDomain.RentalListing), args.Error(1)
}

func (m *MockRentalListingRepository) FindActive(ctx context.Context, tenantID domain.ID, limit, offset int) ([]*propertyDomain.RentalListing, int64, error) {
	args := m.Called(ctx, tenantID, limit, offset)
	return args.Get(0).([]*propertyDomain.RentalListing), args.Get(1).(int64), args.Error(2)
}

func (m *MockRentalListingRepository) Create(ctx context.Context, listing *propertyDomain.RentalListing) error {
	args := m.Called(ctx, listing)
	return args.Error(0)
}

func (m *MockRentalListingRepository) Update(ctx context.Context, listing *propertyDomain.RentalListing) error {
	args := m.Called(ctx, listing)
	return args.Error(0)
}

func (m *MockRentalListingRepository) Delete(ctx context.Context, id domain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockRentalListingRepository) SearchListings(ctx context.Context, criteria propertyDomain.ListingSearchCriteria) ([]*propertyDomain.RentalListing, int64, error) {
	args := m.Called(ctx, criteria)
	return args.Get(0).([]*propertyDomain.RentalListing), args.Get(1).(int64), args.Error(2)
}

// MockPropertyViewingRepository is a mock implementation for property viewings
type MockPropertyViewingRepository struct {
	mock.Mock
}

func (m *MockPropertyViewingRepository) FindByID(ctx context.Context, id domain.ID) (*propertyDomain.PropertyViewing, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*propertyDomain.PropertyViewing), args.Error(1)
}

func (m *MockPropertyViewingRepository) FindByListing(ctx context.Context, listingID domain.ID) ([]*propertyDomain.PropertyViewing, error) {
	args := m.Called(ctx, listingID)
	return args.Get(0).([]*propertyDomain.PropertyViewing), args.Error(1)
}

func (m *MockPropertyViewingRepository) FindByViewer(ctx context.Context, viewerID domain.ID, tenantID domain.ID) ([]*propertyDomain.PropertyViewing, error) {
	args := m.Called(ctx, viewerID, tenantID)
	return args.Get(0).([]*propertyDomain.PropertyViewing), args.Error(1)
}

func (m *MockPropertyViewingRepository) Create(ctx context.Context, viewing *propertyDomain.PropertyViewing) error {
	args := m.Called(ctx, viewing)
	return args.Error(0)
}

func (m *MockPropertyViewingRepository) Update(ctx context.Context, viewing *propertyDomain.PropertyViewing) error {
	args := m.Called(ctx, viewing)
	return args.Error(0)
}

func (m *MockPropertyViewingRepository) Delete(ctx context.Context, id domain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockPropertyViewingRepository) FindConflicts(ctx context.Context, listingID domain.ID, startTime, endTime string) ([]*propertyDomain.PropertyViewing, error) {
	args := m.Called(ctx, listingID, startTime, endTime)
	return args.Get(0).([]*propertyDomain.PropertyViewing), args.Error(1)
}

// MockLogger is a mock implementation for logging
type MockLogger struct {
	mock.Mock
}

func (m *MockLogger) Debug(msg string, fields ...domain.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Info(msg string, fields ...domain.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Warn(msg string, fields ...domain.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Error(msg string, fields ...domain.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Fatal(msg string, fields ...domain.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) With(fields ...domain.Field) domain.Logger {
	args := m.Called(fields)
	return args.Get(0).(domain.Logger)
}

// MockUserActivityService is a mock implementation for user activity service
type MockUserActivityService struct {
	mock.Mock
}

func (m *MockUserActivityService) TrackActivityWithDetails(
	ctx context.Context,
	userID, tenantID domain.ID,
	action, resource string,
	category interface{},
	severity interface{},
	description string,
	resourceID *domain.ID,
	changes interface{},
	activityContext interface{},
) (interface{}, error) {
	args := m.Called(ctx, userID, tenantID, action, resource, category, severity, description, resourceID, changes, activityContext)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0), args.Error(1)
}

func (m *MockUserActivityService) CompleteActivity(ctx context.Context, activityID, tenantID domain.ID) error {
	args := m.Called(ctx, activityID, tenantID)
	return args.Error(0)
}

func (m *MockUserActivityService) FailActivity(ctx context.Context, activityID, tenantID domain.ID, errorMessage, errorCode string) error {
	args := m.Called(ctx, activityID, tenantID, errorMessage, errorCode)
	return args.Error(0)
}