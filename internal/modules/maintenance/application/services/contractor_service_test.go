package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	"maagi/internal/shared/domain"
)

// Mock contractor repository for contractor tests
type MockContractorRepository struct {
	mock.Mock
}

func (m *MockContractorRepository) Create(ctx context.Context, contractor *maintenanceDomain.Contractor) error {
	args := m.Called(ctx, contractor)
	return args.Error(0)
}

func (m *MockContractorRepository) GetByID(ctx context.Context, id domain.ID) (*maintenanceDomain.Contractor, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*maintenanceDomain.Contractor), args.Error(1)
}

func (m *MockContractorRepository) Update(ctx context.Context, contractor *maintenanceDomain.Contractor) error {
	args := m.Called(ctx, contractor)
	return args.Error(0)
}

func (m *MockContractorRepository) Delete(ctx context.Context, id domain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockContractorRepository) GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*maintenanceDomain.Contractor, error) {
	args := m.Called(ctx, id, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*maintenanceDomain.Contractor), args.Error(1)
}

func (m *MockContractorRepository) FindByStatus(ctx context.Context, status maintenanceDomain.ContractorStatus, tenantID domain.ID) ([]*maintenanceDomain.Contractor, error) {
	args := m.Called(ctx, status, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.Contractor), args.Error(1)
}

func (m *MockContractorRepository) FindBySpecialty(ctx context.Context, category maintenanceDomain.MaintenanceCategory, tenantID domain.ID) ([]*maintenanceDomain.Contractor, error) {
	args := m.Called(ctx, category, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.Contractor), args.Error(1)
}

func (m *MockContractorRepository) FindByBusinessType(ctx context.Context, businessType maintenanceDomain.BusinessType, tenantID domain.ID) ([]*maintenanceDomain.Contractor, error) {
	args := m.Called(ctx, businessType, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.Contractor), args.Error(1)
}

func (m *MockContractorRepository) FindByServiceArea(ctx context.Context, serviceArea string, tenantID domain.ID) ([]*maintenanceDomain.Contractor, error) {
	args := m.Called(ctx, serviceArea, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.Contractor), args.Error(1)
}

func (m *MockContractorRepository) FindAvailable(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.Contractor, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.Contractor), args.Error(1)
}

func (m *MockContractorRepository) FindAvailableForCategory(ctx context.Context, category maintenanceDomain.MaintenanceCategory, tenantID domain.ID) ([]*maintenanceDomain.Contractor, error) {
	args := m.Called(ctx, category, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.Contractor), args.Error(1)
}

func (m *MockContractorRepository) FindAvailableForEmergency(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.Contractor, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.Contractor), args.Error(1)
}

func (m *MockContractorRepository) FindAvailableOnDate(ctx context.Context, date time.Time, tenantID domain.ID) ([]*maintenanceDomain.Contractor, error) {
	args := m.Called(ctx, date, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.Contractor), args.Error(1)
}

func (m *MockContractorRepository) FindEmergencyAvailable(ctx context.Context, category maintenanceDomain.MaintenanceCategory, tenantID domain.ID) ([]*maintenanceDomain.Contractor, error) {
	args := m.Called(ctx, category, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.Contractor), args.Error(1)
}

func (m *MockContractorRepository) FindWithExpiringInsurance(ctx context.Context, withinDays int, tenantID domain.ID) ([]*maintenanceDomain.Contractor, error) {
	args := m.Called(ctx, withinDays, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.Contractor), args.Error(1)
}

func (m *MockContractorRepository) FindWithExpiringCertifications(ctx context.Context, withinDays int, tenantID domain.ID) ([]*maintenanceDomain.Contractor, error) {
	args := m.Called(ctx, withinDays, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.Contractor), args.Error(1)
}

func (m *MockContractorRepository) FindByRatingRange(ctx context.Context, minRating, maxRating float64, tenantID domain.ID) ([]*maintenanceDomain.Contractor, error) {
	args := m.Called(ctx, minRating, maxRating, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.Contractor), args.Error(1)
}

func (m *MockContractorRepository) GetByEmail(ctx context.Context, email string, tenantID domain.ID) (*maintenanceDomain.Contractor, error) {
	args := m.Called(ctx, email, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*maintenanceDomain.Contractor), args.Error(1)
}

func (m *MockContractorRepository) GetByPhone(ctx context.Context, phone string, tenantID domain.ID) (*maintenanceDomain.Contractor, error) {
	args := m.Called(ctx, phone, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*maintenanceDomain.Contractor), args.Error(1)
}

func (m *MockContractorRepository) List(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*maintenanceDomain.Contractor, error) {
	args := m.Called(ctx, tenantID, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.Contractor), args.Error(1)
}

func (m *MockContractorRepository) Count(ctx context.Context, tenantID domain.ID) (int64, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockContractorRepository) CountBySpecialty(ctx context.Context, category maintenanceDomain.MaintenanceCategory, tenantID domain.ID) (int64, error) {
	args := m.Called(ctx, category, tenantID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockContractorRepository) FindActive(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.Contractor, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.Contractor), args.Error(1)
}

func (m *MockContractorRepository) CountByStatus(ctx context.Context, status maintenanceDomain.ContractorStatus, tenantID domain.ID) (int64, error) {
	args := m.Called(ctx, status, tenantID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockContractorRepository) Search(ctx context.Context, criteria maintenanceDomain.ContractorSearchCriteria) ([]*maintenanceDomain.Contractor, error) {
	args := m.Called(ctx, criteria)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.Contractor), args.Error(1)
}

func (m *MockContractorRepository) FindContractorsNeedingPerformanceReview(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.Contractor, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.Contractor), args.Error(1)
}

func (m *MockContractorRepository) FindInactiveContractors(ctx context.Context, days int, tenantID domain.ID) ([]*maintenanceDomain.Contractor, error) {
	args := m.Called(ctx, days, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.Contractor), args.Error(1)
}

func (m *MockContractorRepository) FindPreferredVendors(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.Contractor, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.Contractor), args.Error(1)
}

func (m *MockContractorRepository) FindTopRated(ctx context.Context, limit int, tenantID domain.ID) ([]*maintenanceDomain.Contractor, error) {
	args := m.Called(ctx, limit, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.Contractor), args.Error(1)
}

func (m *MockContractorRepository) FindWithExpiredCertifications(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.Contractor, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.Contractor), args.Error(1)
}

func (m *MockContractorRepository) FindWithExpiredInsurance(ctx context.Context, tenantID domain.ID) ([]*maintenanceDomain.Contractor, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.Contractor), args.Error(1)
}

func (m *MockContractorRepository) GetByLicenseNumber(ctx context.Context, licenseNumber string, tenantID domain.ID) (*maintenanceDomain.Contractor, error) {
	args := m.Called(ctx, licenseNumber, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*maintenanceDomain.Contractor), args.Error(1)
}

// Test Suite
type ContractorServiceTestSuite struct {
	suite.Suite
	service        *ContractorService
	contractorRepo *MockContractorRepository
	ctx            context.Context
	tenantID       domain.ID
	userID         domain.ID
}

func (suite *ContractorServiceTestSuite) SetupTest() {
	suite.contractorRepo = new(MockContractorRepository)
	// Use nil for work order repo in tests to simplify setup
	// Most contractor tests don't need work order functionality
	suite.service = NewContractorService(suite.contractorRepo, nil, nil, nil)
	suite.ctx = context.Background()
	suite.tenantID = domain.NewID()
	suite.userID = domain.NewID()
}

func (suite *ContractorServiceTestSuite) TestCreateContractor_Success() {
	// Arrange
	req := CreateContractorRequest{
		CompanyName: "Best Plumbing Services",
		ContactName: "John Doe",
		Email:       "contact@bestplumbing.sn",
		Phone:       "772345678",
		Address: &maintenanceDomain.ContractorAddress{
			Street:  "15 Avenue Cheikh Anta Diop",
			City:    "Dakar",
			Country: "Senegal",
		},
		BusinessType: maintenanceDomain.BusinessTypeIndividual,
		Specialties: []maintenanceDomain.MaintenanceCategory{
			maintenanceDomain.MaintenanceCategoryPlumbing,
			maintenanceDomain.MaintenanceCategoryHVAC,
		},
		Certifications: []maintenanceDomain.Certification{
			{
				Name:                "Master Plumber License",
				IssuingBody:         "Senegal Plumbing Association",
				CertificationNumber: "MPL-2023-001",
				IssueDate:           time.Now().AddDate(-2, 0, 0),
				ExpiryDate:          &[]time.Time{time.Now().AddDate(1, 0, 0)}[0],
				IsVerified:          true,
			},
		},
		InsuranceInfo: &maintenanceDomain.ContractorInsurance{
			HasInsurance:   true,
			Provider:       "CNAAS",
			PolicyNumber:   "INS-2023-789",
			CoverageAmount: &domain.Money{Amount: 50000000, Currency: "XOF"},
			ExpiryDate:     &[]time.Time{time.Now().AddDate(0, 6, 0)}[0],
		},
		AvailabilitySchedule: &maintenanceDomain.ContractorAvailability{
			WorkingHours: maintenanceDomain.WorkingHours{
				Monday:    maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "08:00", EndTime: "17:00"},
				Tuesday:   maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "08:00", EndTime: "17:00"},
				Wednesday: maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "08:00", EndTime: "17:00"},
				Thursday:  maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "08:00", EndTime: "17:00"},
				Friday:    maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "08:00", EndTime: "17:00"},
				Saturday:  maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "09:00", EndTime: "13:00"},
				Sunday:    maintenanceDomain.DaySchedule{IsWorkingDay: false},
			},
			IsActive:           true,
			EmergencyAvailable: true,
			MaxConcurrentJobs:  5,
		},
	}

	// Check for duplicates
	suite.contractorRepo.On("GetByEmail", suite.ctx, req.Email, suite.tenantID).Return(nil, domain.ErrNotFound)
	suite.contractorRepo.On("GetByPhone", suite.ctx, req.Phone, suite.tenantID).Return(nil, domain.ErrNotFound)
	suite.contractorRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.Contractor")).Return(nil)

	// Act
	result, err := suite.service.CreateContractor(suite.ctx, &req, suite.tenantID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.NotNil(suite.T(), result.Contractor)
	assert.Equal(suite.T(), req.CompanyName, result.Contractor.CompanyName)
	assert.Equal(suite.T(), req.Email, result.Contractor.Email)
	assert.Equal(suite.T(), req.Phone, result.Contractor.Phone)
	assert.Equal(suite.T(), req.Address, result.Contractor.Address)
	assert.Equal(suite.T(), req.Specialties, result.Contractor.Specialties)
	assert.Equal(suite.T(), maintenanceDomain.ContractorStatusPending, result.Contractor.Status)
	suite.contractorRepo.AssertExpectations(suite.T())
}

func (suite *ContractorServiceTestSuite) TestCreateContractor_DuplicateEmail() {
	// Arrange
	req := CreateContractorRequest{
		CompanyName: "Test Plumbing",
		ContactName: "John Doe",
		Email:       "contact@testplumbing.sn",
		Phone:       "773456789",
		Address: &maintenanceDomain.ContractorAddress{
			Street:  "Test Address",
			City:    "Dakar",
			Country: "Senegal",
		},
		BusinessType: maintenanceDomain.BusinessTypeLLC,
		Specialties: []maintenanceDomain.MaintenanceCategory{
			maintenanceDomain.MaintenanceCategoryPlumbing,
		},
	}

	existingContractor := createTestContractorDomain(domain.NewID(), suite.tenantID, suite.userID)
	existingContractor.Email = req.Email

	suite.contractorRepo.On("GetByEmail", suite.ctx, req.Email, suite.tenantID).Return(existingContractor, nil)

	// Act
	result, err := suite.service.CreateContractor(suite.ctx, &req, suite.tenantID)

	// Assert
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Equal(suite.T(), ErrDuplicateContractorEmail, err)
	suite.contractorRepo.AssertExpectations(suite.T())
}

func (suite *ContractorServiceTestSuite) TestCreateContractor_DuplicatePhone() {
	// Arrange
	req := CreateContractorRequest{
		CompanyName: "Test Plumbing",
		ContactName: "Jane Smith",
		Email:       "contact@testplumbing.sn",
		Phone:       "773456789",
		Address: &maintenanceDomain.ContractorAddress{
			Street:  "Test Address",
			City:    "Dakar",
			Country: "Senegal",
		},
		BusinessType: maintenanceDomain.BusinessTypeLLC,
		Specialties: []maintenanceDomain.MaintenanceCategory{
			maintenanceDomain.MaintenanceCategoryPlumbing,
		},
	}

	existingContractor := createTestContractorDomain(domain.NewID(), suite.tenantID, suite.userID)
	existingContractor.Phone = req.Phone

	suite.contractorRepo.On("GetByEmail", suite.ctx, req.Email, suite.tenantID).Return(nil, domain.ErrNotFound)
	suite.contractorRepo.On("GetByPhone", suite.ctx, req.Phone, suite.tenantID).Return(existingContractor, nil)

	// Act
	result, err := suite.service.CreateContractor(suite.ctx, &req, suite.tenantID)

	// Assert
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Equal(suite.T(), ErrDuplicateContractorPhone, err)
	suite.contractorRepo.AssertExpectations(suite.T())
}

func (suite *ContractorServiceTestSuite) TestGetContractor_Success() {
	// Arrange
	contractorID := domain.NewID()
	contractor := createTestContractorDomain(contractorID, suite.tenantID, suite.userID)

	suite.contractorRepo.On("GetByIDWithTenant", suite.ctx, contractorID, suite.tenantID).Return(contractor, nil)

	// Act
	result, err := suite.service.GetContractor(suite.ctx, contractorID, suite.tenantID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), contractorID, result.Contractor.ID)
	suite.contractorRepo.AssertExpectations(suite.T())
}

func (suite *ContractorServiceTestSuite) TestGetContractor_NotFound() {
	// Arrange
	contractorID := domain.NewID()
	suite.contractorRepo.On("GetByIDWithTenant", suite.ctx, contractorID, suite.tenantID).Return(nil, domain.ErrNotFound)

	// Act
	result, err := suite.service.GetContractor(suite.ctx, contractorID, suite.tenantID)

	// Assert
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Equal(suite.T(), ErrContractorNotFound, err)
	suite.contractorRepo.AssertExpectations(suite.T())
}

func (suite *ContractorServiceTestSuite) TestActivateContractor_Success() {
	// Arrange
	contractorID := domain.NewID()
	contractor := createTestContractorDomain(contractorID, suite.tenantID, suite.userID)
	contractor.Status = maintenanceDomain.ContractorStatusInactive

	suite.contractorRepo.On("GetByIDWithTenant", suite.ctx, contractorID, suite.tenantID).Return(contractor, nil)
	suite.contractorRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Contractor")).Return(nil)

	// Act
	result, err := suite.service.ActivateContractor(suite.ctx, contractorID, suite.tenantID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), maintenanceDomain.ContractorStatusActive, result.Contractor.Status)
	suite.contractorRepo.AssertExpectations(suite.T())
}

func (suite *ContractorServiceTestSuite) TestDeactivateContractor_Success() {
	// Arrange
	contractorID := domain.NewID()
	contractor := createTestContractorDomain(contractorID, suite.tenantID, suite.userID)
	contractor.Status = maintenanceDomain.ContractorStatusActive

	reason := "Contract expired"

	suite.contractorRepo.On("GetByIDWithTenant", suite.ctx, contractorID, suite.tenantID).Return(contractor, nil)
	suite.contractorRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Contractor")).Return(nil)

	// Act
	result, err := suite.service.DeactivateContractor(suite.ctx, contractorID, suite.tenantID, reason)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), maintenanceDomain.ContractorStatusInactive, result.Contractor.Status)
	suite.contractorRepo.AssertExpectations(suite.T())
}

func (suite *ContractorServiceTestSuite) TestSuspendContractor_Success() {
	// Arrange
	contractorID := domain.NewID()
	contractor := createTestContractorDomain(contractorID, suite.tenantID, suite.userID)
	contractor.Status = maintenanceDomain.ContractorStatusActive

	reason := "Quality issues reported"

	suite.contractorRepo.On("GetByIDWithTenant", suite.ctx, contractorID, suite.tenantID).Return(contractor, nil)
	suite.contractorRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Contractor")).Return(nil)

	// Act
	result, err := suite.service.SuspendContractor(suite.ctx, contractorID, suite.tenantID, reason)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), maintenanceDomain.ContractorStatusSuspended, result.Contractor.Status)
	suite.contractorRepo.AssertExpectations(suite.T())
}

func (suite *ContractorServiceTestSuite) TestBlacklistContractor_Success() {
	// Arrange
	contractorID := domain.NewID()
	contractor := createTestContractorDomain(contractorID, suite.tenantID, suite.userID)
	contractor.Status = maintenanceDomain.ContractorStatusSuspended

	reason := "Multiple contract violations"

	suite.contractorRepo.On("GetByIDWithTenant", suite.ctx, contractorID, suite.tenantID).Return(contractor, nil)
	suite.contractorRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Contractor")).Return(nil)

	// Act
	result, err := suite.service.BlacklistContractor(suite.ctx, contractorID, suite.tenantID, reason)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), maintenanceDomain.ContractorStatusBlacklisted, result.Contractor.Status)
	suite.contractorRepo.AssertExpectations(suite.T())
}

func (suite *ContractorServiceTestSuite) TestUpdateContractorRating_Success() {
	// Arrange
	contractorID := domain.NewID()
	contractor := createTestContractorDomain(contractorID, suite.tenantID, suite.userID)
	contractor.Status = maintenanceDomain.ContractorStatusActive

	req := UpdateContractorRatingRequest{
		QualityRating:        5.0,
		TimelinessRating:     5.0,
		CommunicationRating:  5.0,
		ProfessionalismRating: 5.0,
	}

	suite.contractorRepo.On("GetByIDWithTenant", suite.ctx, contractorID, suite.tenantID).Return(contractor, nil)
	suite.contractorRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Contractor")).Return(nil)

	// Act
	result, err := suite.service.UpdateContractorRating(suite.ctx, contractorID, suite.tenantID, &req)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	// Rating is now a float64, not a struct
	assert.True(suite.T(), result.Contractor.Rating > 0)
	suite.contractorRepo.AssertExpectations(suite.T())
}

func (suite *ContractorServiceTestSuite) TestUpdateAvailability_Success() {
	// Arrange
	contractorID := domain.NewID()
	contractor := createTestContractorDomain(contractorID, suite.tenantID, suite.userID)
	contractor.Status = maintenanceDomain.ContractorStatusActive

	newWorkingHours := maintenanceDomain.WorkingHours{
		Monday:    maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "07:00", EndTime: "16:00"},
		Tuesday:   maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "07:00", EndTime: "16:00"},
		Wednesday: maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "07:00", EndTime: "16:00"},
		Thursday:  maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "07:00", EndTime: "16:00"},
		Friday:    maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "07:00", EndTime: "16:00"},
		Saturday:  maintenanceDomain.DaySchedule{IsWorkingDay: false},
		Sunday:    maintenanceDomain.DaySchedule{IsWorkingDay: false},
	}

	req := UpdateAvailabilityRequest{
		IsActive:           true,
		WorkingHours:       newWorkingHours,
		EmergencyAvailable: false,
		MaxConcurrentJobs:  2,
	}

	suite.contractorRepo.On("GetByIDWithTenant", suite.ctx, contractorID, suite.tenantID).Return(contractor, nil)
	suite.contractorRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Contractor")).Return(nil)

	// Act
	result, err := suite.service.UpdateAvailability(suite.ctx, contractorID, suite.tenantID, &req)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.NotNil(suite.T(), result.Contractor.AvailabilitySchedule)
	assert.Equal(suite.T(), req.IsActive, result.Contractor.AvailabilitySchedule.IsActive)
	assert.Equal(suite.T(), req.EmergencyAvailable, contractor.EmergencyAvailable)
	assert.Equal(suite.T(), req.MaxConcurrentJobs, result.Contractor.AvailabilitySchedule.MaxConcurrentJobs)
	assert.Equal(suite.T(), newWorkingHours, result.Contractor.AvailabilitySchedule.WorkingHours)
	suite.contractorRepo.AssertExpectations(suite.T())
}

func (suite *ContractorServiceTestSuite) TestFindAvailableContractors_Success() {
	// Arrange
	contractor1 := createTestContractorDomain(domain.NewID(), suite.tenantID, suite.userID)
	contractor1.Status = maintenanceDomain.ContractorStatusActive
	contractor1.AvailabilitySchedule.IsActive = true

	contractor2 := createTestContractorDomain(domain.NewID(), suite.tenantID, suite.userID)
	contractor2.Status = maintenanceDomain.ContractorStatusActive
	contractor2.AvailabilitySchedule.IsActive = true

	contractors := []*maintenanceDomain.Contractor{contractor1, contractor2}

	suite.contractorRepo.On("FindAvailableForCategory", suite.ctx, maintenanceDomain.MaintenanceCategoryPlumbing, suite.tenantID).Return(contractors, nil)

	// Act
	result, err := suite.service.FindAvailableContractors(suite.ctx, maintenanceDomain.MaintenanceCategoryPlumbing, suite.tenantID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Len(suite.T(), result, 2)
	for _, contractor := range result {
		assert.True(suite.T(), contractor.IsAvailable)
	}
	suite.contractorRepo.AssertExpectations(suite.T())
}

func (suite *ContractorServiceTestSuite) TestFindContractorsForEmergency_Success() {
	// Arrange
	emergencyContractor := createTestContractorDomain(domain.NewID(), suite.tenantID, suite.userID)
	emergencyContractor.Status = maintenanceDomain.ContractorStatusActive
	emergencyContractor.AvailabilitySchedule.IsActive = true
	emergencyContractor.AvailabilitySchedule.EmergencyAvailable = true

	contractors := []*maintenanceDomain.Contractor{emergencyContractor}

	suite.contractorRepo.On("FindAvailableForEmergency", suite.ctx, suite.tenantID).Return(contractors, nil)

	// Act
	result, err := suite.service.FindContractorsForEmergency(suite.ctx, maintenanceDomain.MaintenanceCategoryPlumbing, suite.tenantID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Len(suite.T(), result, 1)
	assert.True(suite.T(), result[0].AvailableForEmergency)
	suite.contractorRepo.AssertExpectations(suite.T())
}

func (suite *ContractorServiceTestSuite) TestListContractors_Success() {
	// Arrange
	contractor1 := createTestContractorDomain(domain.NewID(), suite.tenantID, suite.userID)
	contractor2 := createTestContractorDomain(domain.NewID(), suite.tenantID, suite.userID)
	
	contractors := []*maintenanceDomain.Contractor{contractor1, contractor2}
	offset := 0
	limit := 20

	suite.contractorRepo.On("List", suite.ctx, suite.tenantID, offset, limit).Return(contractors, nil)

	// Act
	result, err := suite.service.ListContractors(suite.ctx, suite.tenantID, offset, limit)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Len(suite.T(), result, 2)
	suite.contractorRepo.AssertExpectations(suite.T())
}

func (suite *ContractorServiceTestSuite) TestGetContractorsWithExpiringInsurance_Success() {
	// Arrange
	contractorWithExpiringInsurance := createTestContractorDomain(domain.NewID(), suite.tenantID, suite.userID)
	
	contractors := []*maintenanceDomain.Contractor{contractorWithExpiringInsurance}
	days := 30

	suite.contractorRepo.On("FindWithExpiringInsurance", suite.ctx, days, suite.tenantID).Return(contractors, nil)

	// Act
	result, err := suite.service.GetContractorsWithExpiringInsurance(suite.ctx, days, suite.tenantID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Len(suite.T(), result, 1)
	suite.contractorRepo.AssertExpectations(suite.T())
}

func (suite *ContractorServiceTestSuite) TestGetContractorsWithExpiringCertifications_Success() {
	// Arrange
	contractorWithExpiringCerts := createTestContractorDomain(domain.NewID(), suite.tenantID, suite.userID)
	
	contractors := []*maintenanceDomain.Contractor{contractorWithExpiringCerts}
	days := 60

	suite.contractorRepo.On("FindWithExpiringCertifications", suite.ctx, days, suite.tenantID).Return(contractors, nil)

	// Act
	result, err := suite.service.GetContractorsWithExpiringCertifications(suite.ctx, days, suite.tenantID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Len(suite.T(), result, 1)
	suite.contractorRepo.AssertExpectations(suite.T())
}

// Helper function to create a test contractor domain entity
func createTestContractorDomain(id, tenantID, createdBy domain.ID) *maintenanceDomain.Contractor {
	specialties := []maintenanceDomain.MaintenanceCategory{
		maintenanceDomain.MaintenanceCategoryPlumbing,
	}

	certifications := []maintenanceDomain.Certification{
		{
			Name:                "Plumbing License",
			IssuingBody:         "Senegal Plumbing Association",
			CertificationNumber: "PL-2023-001",
			IssueDate:           time.Now().AddDate(-2, 0, 0),
			ExpiryDate:          &[]time.Time{time.Now().AddDate(1, 0, 0)}[0],
			IsVerified:          true,
		},
	}

	insuranceInfo := maintenanceDomain.ContractorInsurance{
		HasInsurance:       true,
		Provider:           "Assurance Générale du Sénégal",
		PolicyNumber:       "POL-2023-12345",
		CoverageAmount:     &domain.Money{Amount: 10000000, Currency: "XOF"},
		ExpiryDate:         &[]time.Time{time.Now().AddDate(0, 6, 0)}[0],
		LiabilityInsurance: true,
		WorkersComp:        true,
	}

	workingHours := maintenanceDomain.WorkingHours{
		Monday:    maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "08:00", EndTime: "17:00"},
		Tuesday:   maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "08:00", EndTime: "17:00"},
		Wednesday: maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "08:00", EndTime: "17:00"},
		Thursday:  maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "08:00", EndTime: "17:00"},
		Friday:    maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "08:00", EndTime: "17:00"},
		Saturday:  maintenanceDomain.DaySchedule{IsWorkingDay: true, StartTime: "09:00", EndTime: "13:00"},
		Sunday:    maintenanceDomain.DaySchedule{IsWorkingDay: false},
	}

	availability := maintenanceDomain.ContractorAvailability{
		IsActive:           true,
		WorkingHours:       workingHours,
		EmergencyAvailable: true,
		MaxConcurrentJobs:  3,
	}

	contractor, _ := maintenanceDomain.NewContractor(
		"Test Plumbing Services",
		"testplumbing@example.com",
		"771234567",
		"123 Main Street, Dakar, Senegal",
		specialties,
		certifications,
		insuranceInfo,
		availability,
		tenantID,
		createdBy,
	)
	contractor.ID = id
	return contractor
}

func TestContractorServiceTestSuite(t *testing.T) {
	suite.Run(t, new(ContractorServiceTestSuite))
}