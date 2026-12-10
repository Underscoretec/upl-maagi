package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	authDomain "maagi/internal/modules/auth/domain"
	tenantDomain "maagi/internal/modules/tenant/domain"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// Test Suite for the Auth Service Facade
type AuthServiceTestSuite struct {
	suite.Suite
	service             *AuthService
	mockUserRepo        *MockUserRepository
	mockRoleRepo        *MockRoleRepository
	mockSessionRepo     *MockSessionRepository
	mockTenantRepo      *MockTenantRepository
	mockEventBus        *MockEventBus
	mockLogger          *MockLogger
	testUser            *userDomain.User
	testEmail           domain.Email
	testPassword        string
	testTenantID        domain.ID
	ctx                 context.Context
}

func (suite *AuthServiceTestSuite) SetupTest() {
	suite.mockUserRepo = new(MockUserRepository)
	suite.mockRoleRepo = new(MockRoleRepository)
	suite.mockSessionRepo = new(MockSessionRepository)
	suite.mockTenantRepo = new(MockTenantRepository)
	suite.mockEventBus = new(MockEventBus)
	suite.mockLogger = new(MockLogger)
	suite.ctx = context.Background()
	suite.testTenantID = domain.NewID()

	// Create the auth service (facade)
	// Note: Using nil for db and outboxStore in tests since auth service doesn't use outbox pattern
	suite.service = NewAuthService(
		suite.mockUserRepo,
		suite.mockRoleRepo,
		suite.mockSessionRepo,
		suite.mockTenantRepo,
		"test-secret",
		15*time.Minute,
		suite.mockEventBus,
		suite.mockLogger,
		nil, // registrationTxWriter nil → test/fallback path (event-bus publish)
	)

	// Setup test user
	var err error
	suite.testEmail, err = domain.NewEmail("test@example.com")
	assert.NoError(suite.T(), err)
	suite.testPassword = "password123"
	
	suite.testUser, err = userDomain.NewUser(
		suite.testEmail,
		suite.testPassword,
		"Test",
		"User",
		suite.testTenantID,
	)
	assert.NoError(suite.T(), err)
}

func (suite *AuthServiceTestSuite) TearDownTest() {
	suite.mockUserRepo.AssertExpectations(suite.T())
	suite.mockRoleRepo.AssertExpectations(suite.T())
	suite.mockSessionRepo.AssertExpectations(suite.T())
	suite.mockTenantRepo.AssertExpectations(suite.T())
	suite.mockEventBus.AssertExpectations(suite.T())
}

func (suite *AuthServiceTestSuite) TestLogin_Success() {
	req := LoginRequest{
		Email:    suite.testEmail.String(),
		Password: suite.testPassword,
	}

	// Mock expectations for login
	suite.mockUserRepo.On("FindAllByEmail", suite.ctx, suite.testEmail).Return([]*userDomain.User{suite.testUser}, nil)
	suite.mockTenantRepo.On("FindByID", suite.ctx, suite.testUser.GetTenantID()).Return(&tenantDomain.Tenant{Name: "Test Org", Status: tenantDomain.TenantStatusActive}, nil).Maybe()
	suite.mockSessionRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.Session")).Return(nil)
	suite.mockUserRepo.On("UpdateLastLoginAt", suite.ctx, suite.testUser.GetID()).Return(nil)
	suite.mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Error", mock.AnythingOfType("string"), mock.Anything).Maybe()

	// Execute
	result, err := suite.service.Login(suite.ctx, req)

	// Verify
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), suite.testUser, result.User)
	assert.NotEmpty(suite.T(), result.AccessToken)
	assert.NotEmpty(suite.T(), result.RefreshToken)
}

func (suite *AuthServiceTestSuite) TestRegisterUser_Success() {
	newEmail, err := domain.NewEmail("newuser@example.com")
	assert.NoError(suite.T(), err)

	req := RegisterUserRequest{
		Email:           newEmail.String(),
		Password:        "password123",
		FirstName:       "New",
		LastName:        "User",
		InitialRoleSlug: "agency_agent",
		TenantID:        suite.testTenantID,
	}

	// Create a test role for agency_agent
	agentRole, err := userDomain.NewRole("agency_agent", "Agency Agent", suite.testTenantID)
	assert.NoError(suite.T(), err)

	// Mock expectations for registration
	suite.mockUserRepo.On("FindByEmailGlobal", suite.ctx, newEmail).Return(nil, domain.NewDomainError("not_found", "user not found"))
	suite.mockRoleRepo.On("FindBySlug", suite.ctx, suite.testTenantID, "agency_agent").Return(agentRole, nil)
	suite.mockUserRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.User")).Return(nil)
	suite.mockEventBus.On("Publish", suite.ctx, mock.AnythingOfType("*domain.UserRegisteredEvent")).Return(nil)
	suite.mockEventBus.On("Publish", suite.ctx, mock.AnythingOfType("*domain.UserRoleAddedEvent")).Return(nil)
	suite.mockEventBus.On("Publish", suite.ctx, mock.AnythingOfType("*domain.UserPrimaryRoleChangedEvent")).Return(nil)
	suite.mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()

	// Execute
	user, err := suite.service.RegisterUser(suite.ctx, req)

	// Verify
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), user)
	assert.Equal(suite.T(), newEmail, user.GetEmail())
	assert.Equal(suite.T(), "New", user.GetFirstName())
	assert.Equal(suite.T(), "User", user.GetLastName())
}

func (suite *AuthServiceTestSuite) TestGetUserProfile_Success() {
	// Mock expectations
	suite.mockUserRepo.On("FindByID", suite.ctx, suite.testUser.GetID()).Return(suite.testUser, nil)

	// Execute
	user, err := suite.service.GetUserProfile(suite.ctx, suite.testUser.GetID())

	// Verify
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), user)
	assert.Equal(suite.T(), suite.testUser.GetID(), user.GetID())
	assert.Equal(suite.T(), suite.testEmail, user.GetEmail())
}

func (suite *AuthServiceTestSuite) TestGetUserProfile_NotFound() {
	userID := domain.NewID()

	// Mock expectations
	suite.mockUserRepo.On("FindByID", suite.ctx, userID).Return(nil, domain.NewDomainError("not_found", "user not found"))

	// Execute
	user, err := suite.service.GetUserProfile(suite.ctx, userID)

	// Verify
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), user)
}

func (suite *AuthServiceTestSuite) TestUpdateUserProfile_Success() {
	updates := map[string]interface{}{
		"first_name": "Updated",
		"last_name":  "Name",
		"phone":      "+1234567890",
	}

	// Mock expectations
	suite.mockUserRepo.On("FindByID", suite.ctx, suite.testUser.GetID()).Return(suite.testUser, nil)
	suite.mockUserRepo.On("Update", suite.ctx, suite.testUser).Return(nil)

	// Execute
	user, err := suite.service.UpdateUserProfile(suite.ctx, suite.testUser.GetID(), updates)

	// Verify
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), user)
	assert.Equal(suite.T(), "Updated", user.GetFirstName())
	assert.Equal(suite.T(), "Name", user.GetLastName())
}

func (suite *AuthServiceTestSuite) TestUpdateUserProfile_InvalidPhone() {
	updates := map[string]interface{}{
		"first_name": "Updated",
		"last_name":  "Name",
		"phone":      "invalid-phone",
	}

	// Mock expectations
	suite.mockUserRepo.On("FindByID", suite.ctx, suite.testUser.GetID()).Return(suite.testUser, nil)

	// Execute
	user, err := suite.service.UpdateUserProfile(suite.ctx, suite.testUser.GetID(), updates)

	// Verify
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), user)
	assert.Contains(suite.T(), err.Error(), "invalid phone")
}

func (suite *AuthServiceTestSuite) TestUpdateUserProfile_UserNotFound() {
	userID := domain.NewID()
	updates := map[string]interface{}{
		"first_name": "Updated",
		"last_name":  "Name",
	}

	// Mock expectations
	suite.mockUserRepo.On("FindByID", suite.ctx, userID).Return(nil, domain.NewDomainError("not_found", "user not found"))

	// Execute
	user, err := suite.service.UpdateUserProfile(suite.ctx, userID, updates)

	// Verify
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), user)
	assert.Contains(suite.T(), err.Error(), "user not found")
}

func (suite *AuthServiceTestSuite) TestValidateToken_Success() {
	// First login to get a token
	req := LoginRequest{
		Email:    suite.testEmail.String(),
		Password: suite.testPassword,
	}

	// Mock expectations for login
	suite.mockUserRepo.On("FindAllByEmail", suite.ctx, suite.testEmail).Return([]*userDomain.User{suite.testUser}, nil)
	suite.mockTenantRepo.On("FindByID", suite.ctx, suite.testUser.GetTenantID()).Return(&tenantDomain.Tenant{Name: "Test Org", Status: tenantDomain.TenantStatusActive}, nil).Maybe()
	suite.mockSessionRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.Session")).Return(nil)
	suite.mockUserRepo.On("UpdateLastLoginAt", suite.ctx, suite.testUser.GetID()).Return(nil)
	suite.mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Error", mock.AnythingOfType("string"), mock.Anything).Maybe()

	// Login to get token
	result, err := suite.service.Login(suite.ctx, req)
	assert.NoError(suite.T(), err)

	// Execute - validate the token
	claims, err := suite.service.ValidateToken(result.AccessToken)

	// Verify
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), claims)
	assert.Equal(suite.T(), suite.testUser.GetID().String(), claims.UserID)
	assert.Equal(suite.T(), suite.testUser.GetTenantID().String(), claims.TenantID)
	assert.Equal(suite.T(), suite.testUser.GetEmail().String(), claims.Email)
}

func (suite *AuthServiceTestSuite) TestLogout_Success() {
	refreshToken := "test-refresh-token"

	// Create a mock session
	session, err := authDomain.NewSession(
		suite.testUser.GetID(),
		domain.NewID().String(),
		refreshToken,
		time.Now().UTC().Add(24*time.Hour),
	)
	assert.NoError(suite.T(), err)

	// Mock expectations
	suite.mockSessionRepo.On("FindByToken", suite.ctx, refreshToken).Return(session, nil)
	suite.mockSessionRepo.On("Delete", suite.ctx, session.ID).Return(nil)

	// Execute
	err = suite.service.Logout(suite.ctx, refreshToken)

	// Verify
	assert.NoError(suite.T(), err)
}

func TestAuthServiceTestSuite(t *testing.T) {
	suite.Run(t, new(AuthServiceTestSuite))
}