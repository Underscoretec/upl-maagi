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
type AuthorizationServiceTestSuite struct {
	suite.Suite
	service          *AuthorizationService
	mockUserRepo     *MockUserRepository
	mockRoleRepo     *MockRoleRepository
	mockPolicyRepo   *MockPolicyRepository
	testUser         *userDomain.User
	testRole         *userDomain.Role
	testPermission   *userDomain.Permission
	testPolicy       *userDomain.Policy
	testTenantID     domain.ID
	ctx              context.Context
}

func (suite *AuthorizationServiceTestSuite) SetupTest() {
	suite.mockUserRepo = new(MockUserRepository)
	suite.mockRoleRepo = new(MockRoleRepository)
	suite.mockPolicyRepo = new(MockPolicyRepository)
	suite.ctx = context.Background()
	suite.testTenantID = domain.NewID()

	suite.service = NewAuthorizationService(
		suite.mockUserRepo,
		suite.mockRoleRepo,
		suite.mockPolicyRepo,
	)

	// Setup test data
	var err error
	testEmail, err := domain.NewEmail("testuser@example.com")
	assert.NoError(suite.T(), err)

	suite.testUser, err = userDomain.NewUser(
		testEmail,
		"password123",
		"Test",
		"User",
		suite.testTenantID,
	)
	assert.NoError(suite.T(), err)

	// Create test permission
	suite.testPermission, err = userDomain.NewPermission("properties:read", "Read properties", "properties", "read", "tenant")
	assert.NoError(suite.T(), err)

	// Create test role with permission
	suite.testRole, err = userDomain.NewRole("agent", "Real Estate Agent", suite.testTenantID)
	assert.NoError(suite.T(), err)
	err = suite.testRole.AddPermission(*suite.testPermission)
	assert.NoError(suite.T(), err)

	// Add role to user
	err = suite.testUser.AddRole(*suite.testRole)
	assert.NoError(suite.T(), err)

	// Create test policy
	suite.testPolicy, err = userDomain.NewPolicy("allow_all", "Allow all operations", userDomain.PolicyEffectAllow, suite.testTenantID)
	assert.NoError(suite.T(), err)
}

func (suite *AuthorizationServiceTestSuite) TearDownTest() {
	suite.mockUserRepo.AssertExpectations(suite.T())
	suite.mockRoleRepo.AssertExpectations(suite.T())
	suite.mockPolicyRepo.AssertExpectations(suite.T())
}

func (suite *AuthorizationServiceTestSuite) TestCheckPermission_Success() {
	check := PermissionCheck{
		UserID:   suite.testUser.GetID(),
		Resource: "properties",
		Action:   "read",
	}

	// Mock expectations
	suite.mockUserRepo.On("FindByID", suite.ctx, suite.testUser.GetID()).Return(suite.testUser, nil)
	suite.mockPolicyRepo.On("FindByResource", suite.ctx, "properties").Return([]*userDomain.Policy{suite.testPolicy}, nil)

	// Execute
	allowed, err := suite.service.CheckPermission(suite.ctx, check)

	// Verify
	assert.NoError(suite.T(), err)
	assert.True(suite.T(), allowed)
}

func (suite *AuthorizationServiceTestSuite) TestCheckPermission_NoPermission() {
	check := PermissionCheck{
		UserID:   suite.testUser.GetID(),
		Resource: "financials",
		Action:   "read",
	}

	// Mock expectations
	suite.mockUserRepo.On("FindByID", suite.ctx, suite.testUser.GetID()).Return(suite.testUser, nil)

	// Execute
	allowed, err := suite.service.CheckPermission(suite.ctx, check)

	// Verify
	assert.NoError(suite.T(), err)
	assert.False(suite.T(), allowed)
}

func (suite *AuthorizationServiceTestSuite) TestCheckPermission_UserNotFound() {
	check := PermissionCheck{
		UserID:   domain.NewID(),
		Resource: "properties",
		Action:   "read",
	}

	// Mock expectations
	suite.mockUserRepo.On("FindByID", suite.ctx, check.UserID).Return(nil, domain.NewDomainError("not_found", "user not found"))

	// Execute
	allowed, err := suite.service.CheckPermission(suite.ctx, check)

	// Verify
	assert.Error(suite.T(), err)
	assert.False(suite.T(), allowed)
	assert.Contains(suite.T(), err.Error(), "user not found")
}

func (suite *AuthorizationServiceTestSuite) TestCheckPermission_InactiveUser() {
	// Deactivate the user
	err := suite.testUser.Deactivate()
	assert.NoError(suite.T(), err)

	check := PermissionCheck{
		UserID:   suite.testUser.GetID(),
		Resource: "properties",
		Action:   "read",
	}

	// Mock expectations
	suite.mockUserRepo.On("FindByID", suite.ctx, suite.testUser.GetID()).Return(suite.testUser, nil)

	// Execute
	allowed, err := suite.service.CheckPermission(suite.ctx, check)

	// Verify
	assert.Error(suite.T(), err)
	assert.False(suite.T(), allowed)
	assert.Contains(suite.T(), err.Error(), "user is not active")
}

func (suite *AuthorizationServiceTestSuite) TestGetUserPermissions_Success() {
	// Mock expectations
	suite.mockUserRepo.On("FindByID", suite.ctx, suite.testUser.GetID()).Return(suite.testUser, nil)

	// Execute
	permissions, err := suite.service.GetUserPermissions(suite.ctx, suite.testUser.GetID())

	// Verify
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), permissions)
	assert.Len(suite.T(), permissions, 1)
	assert.Equal(suite.T(), "properties", permissions[0].Resource)
	assert.Contains(suite.T(), permissions[0].Actions, "read")
}

func (suite *AuthorizationServiceTestSuite) TestGetUserPermissions_NoRoles() {
	// Create user without roles
	testEmail, err := domain.NewEmail("noroleuser@example.com")
	assert.NoError(suite.T(), err)

	userWithoutRoles, err := userDomain.NewUser(
		testEmail,
		"password123",
		"No",
		"Roles",
		suite.testTenantID,
	)
	assert.NoError(suite.T(), err)

	// Mock expectations
	suite.mockUserRepo.On("FindByID", suite.ctx, userWithoutRoles.GetID()).Return(userWithoutRoles, nil)

	// Execute
	permissions, err := suite.service.GetUserPermissions(suite.ctx, userWithoutRoles.GetID())

	// Verify
	assert.NoError(suite.T(), err)
	assert.Empty(suite.T(), permissions)
}

func (suite *AuthorizationServiceTestSuite) TestCanAccessResource_Success() {
	// Mock expectations
	suite.mockUserRepo.On("FindByID", suite.ctx, suite.testUser.GetID()).Return(suite.testUser, nil)
	suite.mockPolicyRepo.On("FindByResource", suite.ctx, "properties").Return([]*userDomain.Policy{suite.testPolicy}, nil)

	// Execute
	canAccess, err := suite.service.CanAccessResource(suite.ctx, suite.testUser.GetID(), "properties", "read")

	// Verify
	assert.NoError(suite.T(), err)
	assert.True(suite.T(), canAccess)
}

func (suite *AuthorizationServiceTestSuite) TestCanAccessTenant_Success() {
	// Mock expectations
	suite.mockUserRepo.On("FindByID", suite.ctx, suite.testUser.GetID()).Return(suite.testUser, nil)

	// Execute
	canAccess, err := suite.service.CanAccessTenant(suite.ctx, suite.testUser.GetID(), suite.testTenantID)

	// Verify
	assert.NoError(suite.T(), err)
	assert.True(suite.T(), canAccess)
}

func (suite *AuthorizationServiceTestSuite) TestCanAccessTenant_WrongTenant() {
	otherTenantID := domain.NewID()

	// Mock expectations
	suite.mockUserRepo.On("FindByID", suite.ctx, suite.testUser.GetID()).Return(suite.testUser, nil)

	// Execute
	canAccess, err := suite.service.CanAccessTenant(suite.ctx, suite.testUser.GetID(), otherTenantID)

	// Verify
	assert.NoError(suite.T(), err)
	assert.False(suite.T(), canAccess)
}

func (suite *AuthorizationServiceTestSuite) TestIsAgencyAdmin_True() {
	// Create admin role and add to user
	adminRole, err := userDomain.NewRole("agency_admin", "Agency Admin", suite.testTenantID)
	assert.NoError(suite.T(), err)
	err = suite.testUser.AddRole(*adminRole)
	assert.NoError(suite.T(), err)

	// Mock expectations
	suite.mockUserRepo.On("FindByID", suite.ctx, suite.testUser.GetID()).Return(suite.testUser, nil)

	// Execute
	isAdmin, err := suite.service.IsAgencyAdmin(suite.ctx, suite.testUser.GetID())

	// Verify
	assert.NoError(suite.T(), err)
	assert.True(suite.T(), isAdmin)
}

func (suite *AuthorizationServiceTestSuite) TestIsAgencyAdmin_ByRole() {
	// Create user and assign agency_admin role
	testEmail, err := domain.NewEmail("admin@example.com")
	assert.NoError(suite.T(), err)

	adminUser, err := userDomain.NewUser(
		testEmail,
		"password123",
		"Admin",
		"User",
		suite.testTenantID,
	)
	assert.NoError(suite.T(), err)

	// Create and add agency_admin role
	adminRole, err := userDomain.NewRole("agency_admin", "Agency Admin", suite.testTenantID)
	assert.NoError(suite.T(), err)
	err = adminUser.AddRole(*adminRole)
	assert.NoError(suite.T(), err)

	// Mock expectations
	suite.mockUserRepo.On("FindByID", suite.ctx, adminUser.GetID()).Return(adminUser, nil)

	// Execute
	isAdmin, err := suite.service.IsAgencyAdmin(suite.ctx, adminUser.GetID())

	// Verify
	assert.NoError(suite.T(), err)
	assert.True(suite.T(), isAdmin)
}

func (suite *AuthorizationServiceTestSuite) TestIsAgencyAdmin_False() {
	// Mock expectations
	suite.mockUserRepo.On("FindByID", suite.ctx, suite.testUser.GetID()).Return(suite.testUser, nil)

	// Execute
	isAdmin, err := suite.service.IsAgencyAdmin(suite.ctx, suite.testUser.GetID())

	// Verify
	assert.NoError(suite.T(), err)
	assert.False(suite.T(), isAdmin)
}

func (suite *AuthorizationServiceTestSuite) TestCanManageUser_SameTenant() {
	// Create target user in same tenant
	targetEmail, err := domain.NewEmail("target@example.com")
	assert.NoError(suite.T(), err)

	targetUser, err := userDomain.NewUser(
		targetEmail,
		"password123",
		"Target",
		"User",
		suite.testTenantID,
	)
	assert.NoError(suite.T(), err)

	// Create admin role for manager
	adminRole, err := userDomain.NewRole("agency_admin", "Agency Admin", suite.testTenantID)
	assert.NoError(suite.T(), err)
	err = suite.testUser.AddRole(*adminRole)
	assert.NoError(suite.T(), err)

	// Mock expectations
	suite.mockUserRepo.On("FindByID", suite.ctx, suite.testUser.GetID()).Return(suite.testUser, nil)
	suite.mockUserRepo.On("FindByID", suite.ctx, targetUser.GetID()).Return(targetUser, nil)

	// Execute
	canManage, err := suite.service.CanManageUser(suite.ctx, suite.testUser.GetID(), targetUser.GetID())

	// Verify
	assert.NoError(suite.T(), err)
	assert.True(suite.T(), canManage)
}

func (suite *AuthorizationServiceTestSuite) TestCanManageUser_DifferentTenant() {
	// Create target user in different tenant
	targetEmail, err := domain.NewEmail("target@example.com")
	assert.NoError(suite.T(), err)

	otherTenantID := domain.NewID()
	targetUser, err := userDomain.NewUser(
		targetEmail,
		"password123",
		"Target",
		"User",
		otherTenantID,
	)
	assert.NoError(suite.T(), err)

	// Mock expectations
	suite.mockUserRepo.On("FindByID", suite.ctx, suite.testUser.GetID()).Return(suite.testUser, nil)
	suite.mockUserRepo.On("FindByID", suite.ctx, targetUser.GetID()).Return(targetUser, nil)

	// Execute
	canManage, err := suite.service.CanManageUser(suite.ctx, suite.testUser.GetID(), targetUser.GetID())

	// Verify
	assert.NoError(suite.T(), err)
	assert.False(suite.T(), canManage)
}

func (suite *AuthorizationServiceTestSuite) TestCreateDefaultRoles_Success() {
	// Mock expectations - roles don't exist, so they should be created
	suite.mockRoleRepo.On("FindByName", suite.ctx, "agency_admin").Return(nil, domain.NewDomainError("not_found", "role not found"))
	suite.mockRoleRepo.On("FindByName", suite.ctx, "agent").Return(nil, domain.NewDomainError("not_found", "role not found"))
	suite.mockRoleRepo.On("FindByName", suite.ctx, "owner").Return(nil, domain.NewDomainError("not_found", "role not found"))
	suite.mockRoleRepo.On("FindByName", suite.ctx, "tenant").Return(nil, domain.NewDomainError("not_found", "role not found"))

	// Expect roles to be created
	suite.mockRoleRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.Role")).Return(nil).Times(4)

	// Execute
	err := suite.service.CreateDefaultRoles(suite.ctx, suite.testTenantID)

	// Verify
	assert.NoError(suite.T(), err)
}

func (suite *AuthorizationServiceTestSuite) TestCreateDefaultRoles_RolesAlreadyExist() {
	// Mock expectations - roles already exist
	suite.mockRoleRepo.On("FindByName", suite.ctx, "agency_admin").Return(suite.testRole, nil)
	suite.mockRoleRepo.On("FindByName", suite.ctx, "agent").Return(suite.testRole, nil)
	suite.mockRoleRepo.On("FindByName", suite.ctx, "owner").Return(suite.testRole, nil)
	suite.mockRoleRepo.On("FindByName", suite.ctx, "tenant").Return(suite.testRole, nil)

	// No create calls should be made

	// Execute
	err := suite.service.CreateDefaultRoles(suite.ctx, suite.testTenantID)

	// Verify
	assert.NoError(suite.T(), err)
}

func TestAuthorizationServiceTestSuite(t *testing.T) {
	suite.Run(t, new(AuthorizationServiceTestSuite))
}