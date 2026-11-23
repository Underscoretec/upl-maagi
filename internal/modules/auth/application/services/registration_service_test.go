package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// Mocks are defined in mocks_test.go

// Test Suite
type RegistrationServiceTestSuite struct {
	suite.Suite
	service        *RegistrationService
	mockUserRepo   *MockUserRepository
	mockRoleRepo   *MockRoleRepository
	mockEventBus   *MockEventBus
	mockLogger     *MockLogger
	testEmail      domain.Email
	testPhone      domain.Phone
	testTenantID   domain.ID
	testRole       *userDomain.Role
	ctx            context.Context
}

func (suite *RegistrationServiceTestSuite) SetupTest() {
	suite.mockUserRepo = new(MockUserRepository)
	suite.mockRoleRepo = new(MockRoleRepository)
	suite.mockEventBus = new(MockEventBus)
	suite.mockLogger = new(MockLogger)
	suite.ctx = context.Background()
	suite.testTenantID = domain.NewID()

	// Note: Using nil for db and outboxStore in tests since RegistrationService uses outbox internally
	suite.service = NewRegistrationService(
		suite.mockUserRepo,
		suite.mockRoleRepo,
		suite.mockEventBus,
		suite.mockLogger,
		nil, // registrationTxWriter nil → test/fallback path (mocked repos + event bus)
	)

	// Setup test data
	var err error
	suite.testEmail, err = domain.NewEmail("newuser@example.com")
	assert.NoError(suite.T(), err)

	suite.testPhone, err = domain.NewPhone("+1234567890")
	assert.NoError(suite.T(), err)

	// Create a test role
	suite.testRole, err = userDomain.NewRole("agent", "Real Estate Agent", suite.testTenantID)
	assert.NoError(suite.T(), err)
}

func (suite *RegistrationServiceTestSuite) TearDownTest() {
	suite.mockUserRepo.AssertExpectations(suite.T())
	suite.mockRoleRepo.AssertExpectations(suite.T())
	suite.mockEventBus.AssertExpectations(suite.T())
	// Note: Logger calls are optional, so we don't assert expectations
}

func (suite *RegistrationServiceTestSuite) TestRegisterUser_Success() {
	req := RegisterUserRequest{
		Email:           suite.testEmail.String(),
		Password:        "password123",
		FirstName:       "John",
		LastName:        "Doe",
		Phone:           "+1234567890",
		InitialRoleSlug: "agent",
		TenantID:        suite.testTenantID,
		RoleNames:       []string{"agent"},
	}

	// Mock expectations
	suite.mockUserRepo.On("FindByEmailGlobal", suite.ctx, suite.testEmail).Return(nil, domain.NewDomainError("not_found", "user not found"))
	suite.mockRoleRepo.On("FindBySlug", suite.ctx, suite.testTenantID, "agent").Return(suite.testRole, nil)
	suite.mockUserRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.User")).Return(nil)
	suite.mockRoleRepo.On("FindByName", suite.ctx, "agent").Return(suite.testRole, nil)
	suite.mockUserRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.User")).Return(nil)
	suite.mockEventBus.On("Publish", suite.ctx, mock.AnythingOfType("*domain.UserRegisteredEvent")).Return(nil).Maybe()
	suite.mockEventBus.On("Publish", suite.ctx, mock.AnythingOfType("*domain.UserRoleAddedEvent")).Return(nil).Maybe()
	suite.mockEventBus.On("Publish", suite.ctx, mock.AnythingOfType("*domain.UserPrimaryRoleChangedEvent")).Return(nil).Maybe()
	suite.mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()

	// Mock logger calls
	suite.mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Error", mock.AnythingOfType("string"), mock.Anything).Maybe()

	// Execute
	user, err := suite.service.RegisterUser(suite.ctx, req)

	// Verify
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), user)
	assert.Equal(suite.T(), suite.testEmail, user.GetEmail())
	assert.Equal(suite.T(), "John", user.GetFirstName())
	assert.Equal(suite.T(), "Doe", user.GetLastName())
	// Note: UserType has been removed from the system - now using roles
	assert.Equal(suite.T(), suite.testTenantID, user.GetTenantID())
	assert.Equal(suite.T(), suite.testPhone, user.Phone)
}

func (suite *RegistrationServiceTestSuite) TestRegisterUser_Success_NoPhone() {
	req := RegisterUserRequest{
		Email:           suite.testEmail.String(),
		Password:        "password123",
		FirstName:       "John",
		LastName:        "Doe",
		InitialRoleSlug: "agent",
		TenantID:        suite.testTenantID,
		RoleNames:       []string{},
	}

	// Mock expectations
	suite.mockUserRepo.On("FindByEmailGlobal", suite.ctx, suite.testEmail).Return(nil, domain.NewDomainError("not_found", "user not found"))
	suite.mockRoleRepo.On("FindBySlug", suite.ctx, suite.testTenantID, "agent").Return(suite.testRole, nil)
	// No FindByName call needed since RoleNames is empty
	suite.mockUserRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.User")).Return(nil)
	suite.mockEventBus.On("Publish", suite.ctx, mock.AnythingOfType("*domain.UserRegisteredEvent")).Return(nil).Maybe()
	suite.mockEventBus.On("Publish", suite.ctx, mock.AnythingOfType("*domain.UserRoleAddedEvent")).Return(nil).Maybe()
	suite.mockEventBus.On("Publish", suite.ctx, mock.AnythingOfType("*domain.UserPrimaryRoleChangedEvent")).Return(nil).Maybe()
	suite.mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()

	// Mock logger calls
	suite.mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Error", mock.AnythingOfType("string"), mock.Anything).Maybe()

	// Execute
	user, err := suite.service.RegisterUser(suite.ctx, req)

	// Verify
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), user)
	assert.Equal(suite.T(), suite.testEmail, user.GetEmail())
	assert.True(suite.T(), user.Phone.IsEmpty())
}

func (suite *RegistrationServiceTestSuite) TestRegisterUser_InvalidEmail() {
	req := RegisterUserRequest{
		Email:           "invalid-email",
		Password:        "password123",
		FirstName:       "John",
		LastName:        "Doe",
		InitialRoleSlug: "agent",
		TenantID:        suite.testTenantID,
	}

	// Mock logger calls
	suite.mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Error", mock.AnythingOfType("string"), mock.Anything).Maybe()

	// Execute
	user, err := suite.service.RegisterUser(suite.ctx, req)

	// Verify
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), user)
	assert.Contains(suite.T(), err.Error(), "invalid email")
}

func (suite *RegistrationServiceTestSuite) TestRegisterUser_UserAlreadyExists() {
	req := RegisterUserRequest{
		Email:           suite.testEmail.String(),
		Password:        "password123",
		FirstName:       "John",
		LastName:        "Doe",
		InitialRoleSlug: "agent",
		TenantID:        suite.testTenantID,
	}

	// Create existing user
	existingUser, err := userDomain.NewUser(suite.testEmail, "existingpassword", "Existing", "User", suite.testTenantID)
	assert.NoError(suite.T(), err)

	// Mock expectations
	suite.mockUserRepo.On("FindByEmailGlobal", suite.ctx, suite.testEmail).Return(existingUser, nil)

	// Mock logger calls
	suite.mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Error", mock.AnythingOfType("string"), mock.Anything).Maybe()

	// Execute
	user, err := suite.service.RegisterUser(suite.ctx, req)

	// Verify
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), user)
	assert.Equal(suite.T(), ErrUserAlreadyExists, err)
}

func (suite *RegistrationServiceTestSuite) TestRegisterUser_InvalidPhone() {
	req := RegisterUserRequest{
		Email:           suite.testEmail.String(),
		Password:        "password123",
		FirstName:       "John",
		LastName:        "Doe",
		Phone:           "invalid-phone",
		InitialRoleSlug: "agent",
		TenantID:        suite.testTenantID,
	}

	// Mock expectations
	suite.mockUserRepo.On("FindByEmailGlobal", suite.ctx, suite.testEmail).Return(nil, domain.NewDomainError("not_found", "user not found"))
	suite.mockRoleRepo.On("FindBySlug", suite.ctx, suite.testTenantID, "agent").Return(suite.testRole, nil)
	// No FindByName call needed since validation fails before role assignment

	// Mock logger calls
	suite.mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Error", mock.AnythingOfType("string"), mock.Anything).Maybe()

	// Execute
	user, err := suite.service.RegisterUser(suite.ctx, req)

	// Verify
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), user)
	assert.Contains(suite.T(), err.Error(), "invalid phone")
}

func (suite *RegistrationServiceTestSuite) TestRegisterUser_CreateUserFails() {
	req := RegisterUserRequest{
		Email:           suite.testEmail.String(),
		Password:        "password123",
		FirstName:       "John",
		LastName:        "Doe",
		InitialRoleSlug: "agent",
		TenantID:        suite.testTenantID,
	}

	// Mock expectations
	suite.mockUserRepo.On("FindByEmailGlobal", suite.ctx, suite.testEmail).Return(nil, domain.NewDomainError("not_found", "user not found"))
	suite.mockRoleRepo.On("FindBySlug", suite.ctx, suite.testTenantID, "agent").Return(suite.testRole, nil)
	// No FindByName call needed since Create fails before role assignment
	suite.mockUserRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.User")).Return(domain.NewDomainError("create_failed", "failed to create user"))
	suite.mockEventBus.On("Publish", suite.ctx, mock.Anything).Return(nil).Maybe()
	suite.mockLogger.On("Error", mock.AnythingOfType("string"), mock.Anything).Maybe()

	// Mock logger calls
	suite.mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Error", mock.AnythingOfType("string"), mock.Anything).Maybe()

	// Execute
	user, err := suite.service.RegisterUser(suite.ctx, req)

	// Verify
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), user)
	assert.Contains(suite.T(), err.Error(), "failed to save user")
}

func (suite *RegistrationServiceTestSuite) TestRegisterUser_RoleAssignmentFailsButContinues() {
	req := RegisterUserRequest{
		Email:           suite.testEmail.String(),
		Password:        "password123",
		FirstName:       "John",
		LastName:        "Doe",
		InitialRoleSlug: "agent",
		TenantID:        suite.testTenantID,
		RoleNames:       []string{"nonexistent-role"},
	}

	// Mock expectations
	suite.mockUserRepo.On("FindByEmailGlobal", suite.ctx, suite.testEmail).Return(nil, domain.NewDomainError("not_found", "user not found"))
	suite.mockRoleRepo.On("FindBySlug", suite.ctx, suite.testTenantID, "agent").Return(suite.testRole, nil)
	suite.mockUserRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.User")).Return(nil)
	// FindByName calls are for RoleNames assignment after user creation
	suite.mockRoleRepo.On("FindByName", suite.ctx, "nonexistent-role").Return(nil, domain.NewDomainError("not_found", "role not found"))
	suite.mockUserRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.User")).Return(nil).Maybe()
	suite.mockEventBus.On("Publish", suite.ctx, mock.AnythingOfType("*domain.UserRegisteredEvent")).Return(nil).Maybe()
	suite.mockEventBus.On("Publish", suite.ctx, mock.AnythingOfType("*domain.UserRoleAddedEvent")).Return(nil).Maybe()
	suite.mockEventBus.On("Publish", suite.ctx, mock.AnythingOfType("*domain.UserPrimaryRoleChangedEvent")).Return(nil).Maybe()
	suite.mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Error", mock.AnythingOfType("string"), mock.Anything).Maybe()

	// Mock logger calls
	suite.mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Error", mock.AnythingOfType("string"), mock.Anything).Maybe()

	// Execute
	user, err := suite.service.RegisterUser(suite.ctx, req)

	// Verify - should succeed despite role assignment failure
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), user)
	assert.Equal(suite.T(), suite.testEmail, user.GetEmail())
}

func (suite *RegistrationServiceTestSuite) TestRegisterUser_EventPublishingFailsButContinues() {
	req := RegisterUserRequest{
		Email:           suite.testEmail.String(),
		Password:        "password123",
		FirstName:       "John",
		LastName:        "Doe",
		InitialRoleSlug: "agent",
		TenantID:        suite.testTenantID,
	}

	// Mock expectations
	suite.mockUserRepo.On("FindByEmailGlobal", suite.ctx, suite.testEmail).Return(nil, domain.NewDomainError("not_found", "user not found"))
	suite.mockRoleRepo.On("FindBySlug", suite.ctx, suite.testTenantID, "agent").Return(suite.testRole, nil)
	// No FindByName call needed since RoleNames is empty
	suite.mockUserRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.User")).Return(nil)
	suite.mockEventBus.On("Publish", suite.ctx, mock.Anything).Return(domain.NewDomainError("event_failed", "failed to publish event"))
	suite.mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Error", mock.AnythingOfType("string"), mock.Anything).Maybe()

	// Mock logger calls
	suite.mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Error", mock.AnythingOfType("string"), mock.Anything).Maybe()

	// Execute
	user, err := suite.service.RegisterUser(suite.ctx, req)

	// Verify - should succeed despite event publishing failure
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), user)
	assert.Equal(suite.T(), suite.testEmail, user.GetEmail())
}

func TestRegistrationServiceTestSuite(t *testing.T) {
	suite.Run(t, new(RegistrationServiceTestSuite))
}