package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	
	"maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// Using shared mock definitions from test_mocks.go

// DocumentServiceTestSuite tests the document service
type DocumentServiceTestSuite struct {
	suite.Suite
	ctx             context.Context
	service         *DocumentService
	leaseRepo       *MockLeaseRepository
	tenantRepo      *MockRenterProfileRepository
	fileStorage     *MockFileStorageService
	logger          *MockLogger
	testTenantID    sharedDomain.ID
	testUserID      sharedDomain.ID
	testLeaseID     sharedDomain.ID
	testPaymentID   sharedDomain.ID
}

func (suite *DocumentServiceTestSuite) SetupSuite() {
	suite.ctx = context.Background()
	suite.testTenantID = sharedDomain.NewID()
	suite.testUserID = sharedDomain.NewID()
	suite.testLeaseID = sharedDomain.NewID()
	suite.testPaymentID = sharedDomain.NewID()
}

func (suite *DocumentServiceTestSuite) SetupTest() {
	suite.leaseRepo = new(MockLeaseRepository)
	suite.tenantRepo = new(MockRenterProfileRepository)
	suite.fileStorage = new(MockFileStorageService)
	suite.logger = new(MockLogger)
	
	suite.service = NewDocumentService(
		suite.leaseRepo,
		suite.tenantRepo,
		suite.fileStorage,
		nil, // documentService - not needed for these tests
		suite.logger,
	)
	
	// Setup logger expectations
	suite.logger.On("Info", mock.Anything, mock.Anything).Maybe()
	suite.logger.On("Error", mock.Anything, mock.Anything).Maybe()
	suite.logger.On("Warn", mock.Anything, mock.Anything).Maybe()
}

func (suite *DocumentServiceTestSuite) TestGenerateLeaseAgreement() {
	// Create test lease using constructor
	renterID := suite.testUserID
	testLease, err := domain.NewLease(
		context.Background(),
		sharedDomain.NewID(), // propertyID
		&renterID,            // tenantUserID (as pointer)
		suite.testTenantID,   // tenantID
		suite.testUserID,     // createdBy
		sharedDomain.Money{Amount: 500000, Currency: "XOF"},  // monthlyRent
		sharedDomain.Money{Amount: 1000000, Currency: "XOF"}, // securityDeposit
		time.Now().AddDate(0, 0, 7),  // startDate
		time.Now().AddDate(1, 0, 7),  // endDate
		&domain.LeaseTerms{
			PaymentFrequency:      domain.PaymentFrequencyMonthly,
			PaymentDay:           1,
			GracePeriodDays:       5,
			LateFeePercentage:     5.0,
			Renewable:             true,
			MaxOccupants:          4,
			PetsAllowed:           false,
			TerminationNoticeDays: 30,
		},
		nil,
		nil,
	)
	require.NoError(suite.T(), err)
	require.NotNil(suite.T(), testLease)
	testLease.ID = suite.testLeaseID
	
	// Create test renter profile using constructor
	testTenant, _ := domain.NewRenterProfile(
		suite.testUserID,     // tenantUserID
		"John",               // firstName 
		"Doe",                // lastName
		"john.doe@example.com", // email
		"+221771234567",      // phoneNumber
		suite.testTenantID,   // tenantID
		suite.testUserID,     // createdBy
	)
	testTenant.Verify(suite.testUserID, "Verified")
	
	suite.Run("Should generate lease agreement successfully", func() {
		// Setup expectations
		suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, suite.testLeaseID, suite.testTenantID).
			Return(testLease, nil)

		// The implementation calls GetByIDWithTenant using lease.RenterID, not GetByUserID
		suite.tenantRepo.On("GetByIDWithTenant", suite.ctx, *testLease.RenterID, suite.testTenantID).
			Return(testTenant, nil)

		expectedURL := "https://storage.example.com/documents/lease_agreement.pdf"
		suite.fileStorage.On("Upload", suite.ctx, mock.AnythingOfType("string"), mock.AnythingOfType("[]uint8")).
			Return(expectedURL, nil)

		suite.leaseRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Lease")).
			Return(nil)

		// Execute
		response, err := suite.service.GenerateLeaseAgreement(suite.ctx, suite.testLeaseID, suite.testTenantID)

		// Assert
		assert.NoError(suite.T(), err)
		assert.NotNil(suite.T(), response)
		assert.Equal(suite.T(), "lease_agreement", response.DocumentType)
		assert.Equal(suite.T(), expectedURL, response.URL)
		assert.Contains(suite.T(), response.FileName, "lease_")
		assert.Contains(suite.T(), response.FileName, ".pdf")

		suite.leaseRepo.AssertExpectations(suite.T())
		suite.tenantRepo.AssertExpectations(suite.T())
		suite.fileStorage.AssertExpectations(suite.T())
	})
	
	suite.Run("Should handle lease not found error", func() {
		// Create fresh mocks for this subtest
		leaseRepo := new(MockLeaseRepository)
		tenantRepo := new(MockRenterProfileRepository)
		fileStorage := new(MockFileStorageService)
		logger := new(MockLogger)

		service := NewDocumentService(leaseRepo, tenantRepo, fileStorage, nil, logger)

		// Setup expectations
		leaseRepo.On("GetByIDWithTenant", suite.ctx, suite.testLeaseID, suite.testTenantID).
			Return(nil, sharedDomain.ErrNotFound)
		logger.On("Info", mock.Anything, mock.Anything).Maybe()
		logger.On("Error", mock.Anything, mock.Anything).Maybe()
		logger.On("Warn", mock.Anything, mock.Anything).Maybe()

		// Execute
		response, err := service.GenerateLeaseAgreement(suite.ctx, suite.testLeaseID, suite.testTenantID)

		// Assert
		assert.Error(suite.T(), err)
		assert.Nil(suite.T(), response)
		if err != nil {
			assert.Contains(suite.T(), err.Error(), "failed to get lease")
		}
	})
}

func (suite *DocumentServiceTestSuite) TestGenerateRentReceipt() {
	suite.Run("Should generate rent receipt successfully", func() {
		expectedURL := "https://storage.example.com/documents/rent_receipt.pdf"
		suite.fileStorage.On("Upload", suite.ctx, mock.AnythingOfType("string"), mock.AnythingOfType("[]uint8")).
			Return(expectedURL, nil)
		
		// Execute
		response, err := suite.service.GenerateRentReceipt(suite.ctx, suite.testPaymentID, suite.testTenantID)
		
		// Assert
		assert.NoError(suite.T(), err)
		assert.NotNil(suite.T(), response)
		assert.Equal(suite.T(), "rent_receipt", response.DocumentType)
		assert.Equal(suite.T(), expectedURL, response.URL)
		assert.Contains(suite.T(), response.FileName, "receipt_")
		assert.Contains(suite.T(), response.FileName, ".pdf")
		
		suite.fileStorage.AssertExpectations(suite.T())
	})
}

func (suite *DocumentServiceTestSuite) TestGenerateTerminationNotice() {
	// Create test lease using constructor with future dates
	renterID := suite.testUserID
	testLease, err := domain.NewLease(
		context.Background(),
		sharedDomain.NewID(),              // propertyID
		&renterID,                         // tenantUserID (as pointer)
		suite.testTenantID,                // tenantID
		suite.testUserID,                  // createdBy
		sharedDomain.Money{Amount: 500000, Currency: "XOF"}, // monthlyRent
		sharedDomain.Money{Amount: 1000000, Currency: "XOF"}, // securityDeposit
		time.Now().AddDate(0, 0, 1),      // startDate (tomorrow)
		time.Now().AddDate(1, 0, 0),      // endDate (next year)
		&domain.LeaseTerms{
			PaymentFrequency:      domain.PaymentFrequencyMonthly,
			PaymentDay:           1,
			TerminationNoticeDays: 30,
			MaxOccupants:         4,
			GracePeriodDays:      5,
			LateFeePercentage:    500,
		},
		nil,
		nil,
	)
	require.NoError(suite.T(), err, "Failed to create test lease")
	testLease.ID = suite.testLeaseID
	testLease.Status = domain.LeaseStatusActive
	
	suite.Run("Should generate termination notice successfully", func() {
		// Setup expectations
		suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, suite.testLeaseID, suite.testTenantID).
			Return(testLease, nil)
		
		expectedURL := "https://storage.example.com/documents/termination_notice.pdf"
		suite.fileStorage.On("Upload", suite.ctx, mock.AnythingOfType("string"), mock.AnythingOfType("[]uint8")).
			Return(expectedURL, nil)
		
		// Execute
		terminationDate := time.Now().AddDate(0, 1, 0)
		response, err := suite.service.GenerateTerminationNotice(
			suite.ctx,
			suite.testLeaseID,
			suite.testTenantID,
			"Lease expiry",
			terminationDate,
		)
		
		// Assert
		assert.NoError(suite.T(), err)
		assert.NotNil(suite.T(), response)
		assert.Equal(suite.T(), "termination_notice", response.DocumentType)
		assert.Equal(suite.T(), expectedURL, response.URL)
		assert.Contains(suite.T(), response.FileName, "termination_notice_")
		
		suite.leaseRepo.AssertExpectations(suite.T())
		suite.fileStorage.AssertExpectations(suite.T())
	})
}

func (suite *DocumentServiceTestSuite) TestGenerateRenewalOffer() {
	// Create test lease using constructor with future dates
	renterID := suite.testUserID
	testLease, err := domain.NewLease(
		context.Background(),
		sharedDomain.NewID(),              // propertyID
		&renterID,                         // tenantUserID (as pointer)
		suite.testTenantID,                // tenantID
		suite.testUserID,                  // createdBy
		sharedDomain.Money{Amount: 500000, Currency: "XOF"}, // monthlyRent
		sharedDomain.Money{Amount: 1000000, Currency: "XOF"}, // securityDeposit
		time.Now().AddDate(0, 0, 1),      // startDate (tomorrow)
		time.Now().AddDate(1, 0, 0),      // endDate (next year)
		&domain.LeaseTerms{
			PaymentFrequency: domain.PaymentFrequencyMonthly,
			PaymentDay:      1,
			Renewable:       true,
			MaxOccupants:    4,
			GracePeriodDays: 5,
			LateFeePercentage: 500,
		},
		nil,
		nil,
	)
	require.NoError(suite.T(), err, "Failed to create test lease")
	testLease.ID = suite.testLeaseID
	testLease.Status = domain.LeaseStatusActive
	
	suite.Run("Should generate renewal offer successfully", func() {
		// Setup expectations
		suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, suite.testLeaseID, suite.testTenantID).
			Return(testLease, nil)
		
		expectedURL := "https://storage.example.com/documents/renewal_offer.pdf"
		suite.fileStorage.On("Upload", suite.ctx, mock.AnythingOfType("string"), mock.AnythingOfType("[]uint8")).
			Return(expectedURL, nil)
		
		// Execute
		newEndDate := time.Now().AddDate(1, 1, 0)
		newTerms := &domain.LeaseTerms{
			PaymentFrequency: domain.PaymentFrequencyMonthly,
			PaymentDay:      1,
			Renewable:       true,
		}
		
		response, err := suite.service.GenerateRenewalOffer(
			suite.ctx,
			suite.testLeaseID,
			suite.testTenantID,
			newTerms,
			newEndDate,
		)
		
		// Assert
		assert.NoError(suite.T(), err)
		assert.NotNil(suite.T(), response)
		assert.Equal(suite.T(), "renewal_offer", response.DocumentType)
		assert.Equal(suite.T(), expectedURL, response.URL)
		assert.Contains(suite.T(), response.FileName, "renewal_offer_")
		
		suite.leaseRepo.AssertExpectations(suite.T())
		suite.fileStorage.AssertExpectations(suite.T())
	})
}

func TestDocumentServiceTestSuite(t *testing.T) {
	suite.Run(t, new(DocumentServiceTestSuite))
}

