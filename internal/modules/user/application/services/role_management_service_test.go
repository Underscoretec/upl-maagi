package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// Mock repositories are defined in test_mocks.go

// Test fixtures
func createTestRole() *userDomain.Role {
	tenantID := domain.NewID()
	role, _ := userDomain.NewRole("Test Role", "Test role description", tenantID)
	role.Slug = "test_role"
	role.Category = "agency"
	role.UIProfile = "agency_dashboard"
	role.OrganizationLevel = 3
	return role
}

func createTestUser() *userDomain.User {
	tenantID := domain.NewID()
	email, _ := domain.NewEmail("test@example.com")
	user, _ := userDomain.NewUser(email, "hashedpassword", "Test", "User", tenantID)
	return user
}

func createSystemAdminUser() *userDomain.User {
	user := createTestUser()
	role := createTestRole()
	role.Category = "system"
	user.AddRole(*role)
	return user
}

// Tests
// setupLoggerMock sets up common logger mock expectations
func setupLoggerMock(m *MockLogger) {
	m.On("Info", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Maybe().Return()
	m.On("Info", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Maybe().Return()
	m.On("Info", mock.Anything, mock.Anything, mock.Anything).Maybe().Return()
	m.On("Info", mock.Anything, mock.Anything).Maybe().Return()
	m.On("Info", mock.Anything).Maybe().Return()
	m.On("Warn", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Maybe().Return()
	m.On("Warn", mock.Anything, mock.Anything, mock.Anything).Maybe().Return()
	m.On("Warn", mock.Anything, mock.Anything).Maybe().Return()
	m.On("Error", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Maybe().Return()
	m.On("Error", mock.Anything, mock.Anything, mock.Anything).Maybe().Return()
	m.On("Error", mock.Anything, mock.Anything).Maybe().Return()
}

func TestRoleManagementService_CreateRole(t *testing.T) {
	mockRoleRepo := &MockRoleRepository{}
	mockUserRepo := &MockUserRepository{}
	mockPermissionRepo := &MockPermissionRepository{}
	mockEventBus := &MockEventBus{}
	mockLogger := &MockLogger{}
	setupLoggerMock(mockLogger)

	service := NewRoleManagementService(mockRoleRepo, mockUserRepo, mockPermissionRepo, mockEventBus, mockLogger)

	ctx := context.Background()
	tenantID := domain.NewID()
	creatorID := domain.NewID()

	t.Run("successful role creation", func(t *testing.T) {
		// Setup expectations
		creator := createSystemAdminUser()
		mockUserRepo.On("FindByID", ctx, creatorID).Return(creator, nil).Once()
		mockRoleRepo.On("FindBySlug", ctx, tenantID, "test_role").Return(nil, domain.NewDomainError("not_found", "role not found")).Once()
		mockRoleRepo.On("Create", ctx, mock.AnythingOfType("*domain.Role")).Return(nil).Once()
		mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Maybe()

		req := CreateRoleRequest{
			TenantID:          tenantID,
			Name:              "Test Role",
			Slug:              "test_role",
			Description:       "Test role description",
			Category:          "agency",
			UIProfile:         "agency_dashboard",
			OrganizationLevel: 3,
			CreatedBy:         creatorID,
		}

		role, err := service.CreateRole(ctx, req)

		assert.NoError(t, err)
		assert.NotNil(t, role)
		assert.Equal(t, "Test Role", role.Name)
		assert.Equal(t, "test_role", role.Slug)
		assert.Equal(t, "agency", role.Category)

		mockRoleRepo.AssertExpectations(t)
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("role creation with duplicate slug fails", func(t *testing.T) {
		creator := createSystemAdminUser()
		existingRole := createTestRole()
		
		mockUserRepo.On("FindByID", ctx, creatorID).Return(creator, nil).Once()
		mockRoleRepo.On("FindBySlug", ctx, tenantID, "test_role").Return(existingRole, nil).Once()

		req := CreateRoleRequest{
			TenantID:          tenantID,
			Name:              "Test Role",
			Slug:              "test_role",
			Description:       "Test role description",
			Category:          "agency",
			UIProfile:         "agency_dashboard",
			OrganizationLevel: 3,
			CreatedBy:         creatorID,
		}

		role, err := service.CreateRole(ctx, req)

		assert.Error(t, err)
		assert.Nil(t, role)
		assert.Contains(t, err.Error(), "slug already exists")

		mockRoleRepo.AssertExpectations(t)
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("unauthorized user cannot create system role", func(t *testing.T) {
		regularUser := createTestUser() // User without system role

		mockUserRepo.On("FindByID", ctx, creatorID).Return(regularUser, nil).Once()

		req := CreateRoleRequest{
			TenantID:          tenantID,
			Name:              "System Role",
			Slug:              "system_role",
			Description:       "System role description",
			Category:          "system",
			UIProfile:         "admin_dashboard",
			OrganizationLevel: 1,
			CreatedBy:         creatorID,
		}

		role, err := service.CreateRole(ctx, req)

		assert.Error(t, err)
		assert.Nil(t, role)
		assert.Contains(t, err.Error(), "only system administrators can create system roles")

		mockUserRepo.AssertExpectations(t)
	})
}

func TestRoleManagementService_AssignRole(t *testing.T) {
	mockRoleRepo := &MockRoleRepository{}
	mockUserRepo := &MockUserRepository{}
	mockPermissionRepo := &MockPermissionRepository{}
	mockEventBus := &MockEventBus{}
	mockLogger := &MockLogger{}
	setupLoggerMock(mockLogger)

	service := NewRoleManagementService(mockRoleRepo, mockUserRepo, mockPermissionRepo, mockEventBus, mockLogger)

	ctx := context.Background()
	userID := domain.NewID()
	roleID := domain.NewID()
	assignerID := domain.NewID()

	t.Run("successful role assignment", func(t *testing.T) {
		// Setup test data with consistent tenant ID
		tenantID := domain.NewID()
		
		email, _ := domain.NewEmail("test@example.com")
		user, _ := userDomain.NewUser(email, "hashedpassword", "Test", "User", tenantID)
		user.ID = userID
		
		role, _ := userDomain.NewRole("Test Role", "Test role description", tenantID)
		role.ID = roleID
		role.Slug = "test_role"
		role.Category = "agency"
		
		adminEmail, _ := domain.NewEmail("admin@example.com")
		assigner, _ := userDomain.NewUser(adminEmail, "hashedpassword", "Admin", "User", tenantID)
		assigner.ID = assignerID
		adminRole, _ := userDomain.NewSystemRole("System Admin", "System administrator", tenantID)
		// Directly set roles to bypass tenant validation (system roles require system tenant)
		assigner.Roles = append(assigner.Roles, *adminRole)

		// Setup expectations - service calls FindByID multiple times for validation
		mockUserRepo.On("FindByID", ctx, assignerID).Return(assigner, nil).Once() // Called in validation for assigner
		mockRoleRepo.On("FindByID", ctx, roleID).Return(role, nil).Times(2) // Called in validation and main logic
		mockUserRepo.On("FindByID", ctx, userID).Return(user, nil).Once() // Called in main logic for user
		mockUserRepo.On("AddRole", ctx, mock.AnythingOfType("*domain.User"), mock.AnythingOfType("*domain.Role")).
			Run(func(args mock.Arguments) {
				u := args.Get(1).(*userDomain.User)
				r := args.Get(2).(*userDomain.Role)
				u.Roles = append(u.Roles, *r)
			}).Return(nil).Once()
		mockUserRepo.On("Update", ctx, mock.AnythingOfType("*domain.User")).Return(nil).Once()
		mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Maybe()

		req := AssignRoleRequest{
			UserID:       userID,
			RoleID:       roleID,
			SetAsPrimary: true,
			AssignedBy:   assignerID,
		}

		err := service.AssignRole(ctx, req)

		assert.NoError(t, err)
		mockRoleRepo.AssertExpectations(t)
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("cannot assign role to user in different tenant", func(t *testing.T) {
		user := createTestUser()
		role := createTestRole()
		role.ID = roleID
		role.TenantID = domain.NewID() // Different tenant
		assigner := createTestUser()
		assigner.ID = assignerID
		// Give assigner system role category to pass permission check
		sysRole, _ := userDomain.NewSystemRole("System Admin", "System administrator", domain.NewID())
		assigner.Roles = append(assigner.Roles, *sysRole)

		mockUserRepo.On("FindByID", ctx, assignerID).Return(assigner, nil).Once() // Called in validation for assigner
		mockRoleRepo.On("FindByID", ctx, roleID).Return(role, nil).Times(2) // Called in validation and main logic
		mockUserRepo.On("FindByID", ctx, userID).Return(user, nil).Once() // Called in main logic for user

		req := AssignRoleRequest{
			UserID:     userID,
			RoleID:     roleID,
			AssignedBy: assignerID,
		}

		err := service.AssignRole(ctx, req)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "same tenant")

		mockRoleRepo.AssertExpectations(t)
		mockUserRepo.AssertExpectations(t)
	})
}

func TestRoleManagementService_DeleteRole(t *testing.T) {
	mockRoleRepo := &MockRoleRepository{}
	mockUserRepo := &MockUserRepository{}
	mockPermissionRepo := &MockPermissionRepository{}
	mockEventBus := &MockEventBus{}
	mockLogger := &MockLogger{}
	setupLoggerMock(mockLogger)

	service := NewRoleManagementService(mockRoleRepo, mockUserRepo, mockPermissionRepo, mockEventBus, mockLogger)

	ctx := context.Background()
	roleID := domain.NewID()
	deletedBy := domain.NewID()

	t.Run("cannot delete system role", func(t *testing.T) {
		role := createTestRole()
		role.ID = roleID
		role.IsSystem = true
		deleter := createSystemAdminUser()

		mockRoleRepo.On("FindByID", ctx, roleID).Return(role, nil).Once()
		mockUserRepo.On("FindByID", ctx, deletedBy).Return(deleter, nil).Once()
		mockLogger.On("Info", mock.Anything, mock.Anything).Maybe()

		err := service.DeleteRole(ctx, roleID, deletedBy)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "cannot delete system roles")

		mockRoleRepo.AssertExpectations(t)
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("cannot delete role assigned to users", func(t *testing.T) {
		role := createTestRole()
		role.ID = roleID
		role.IsSystem = false
		deleter := createSystemAdminUser()
		users := []*userDomain.User{createTestUser()}

		mockRoleRepo.On("FindByID", ctx, roleID).Return(role, nil).Once()
		mockUserRepo.On("FindByID", ctx, deletedBy).Return(deleter, nil).Once()
		mockUserRepo.On("FindActiveUsersByRole", ctx, role.Slug).Return(users, nil).Once()
		mockLogger.On("Info", mock.Anything, mock.Anything).Maybe()

		err := service.DeleteRole(ctx, roleID, deletedBy)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "assigned to users")

		mockRoleRepo.AssertExpectations(t)
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("successful role deletion", func(t *testing.T) {
		role := createTestRole()
		role.ID = roleID
		role.IsSystem = false
		deleter := createSystemAdminUser()
		users := []*userDomain.User{} // No users assigned

		mockRoleRepo.On("FindByID", ctx, roleID).Return(role, nil).Once()
		mockUserRepo.On("FindByID", ctx, deletedBy).Return(deleter, nil).Once()
		mockUserRepo.On("FindActiveUsersByRole", ctx, role.Slug).Return(users, nil).Once()
		mockRoleRepo.On("Delete", ctx, roleID).Return(nil).Once()
		mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Maybe()

		err := service.DeleteRole(ctx, roleID, deletedBy)

		assert.NoError(t, err)

		mockRoleRepo.AssertExpectations(t)
		mockUserRepo.AssertExpectations(t)
	})
}

func TestRoleManagementService_ListRoles(t *testing.T) {
	mockRoleRepo := &MockRoleRepository{}
	mockUserRepo := &MockUserRepository{}
	mockPermissionRepo := &MockPermissionRepository{}
	mockEventBus := &MockEventBus{}
	mockLogger := &MockLogger{}
	setupLoggerMock(mockLogger)

	service := NewRoleManagementService(mockRoleRepo, mockUserRepo, mockPermissionRepo, mockEventBus, mockLogger)

	ctx := context.Background()
	tenantID := domain.NewID()

	t.Run("list all roles", func(t *testing.T) {
		currentUserID := domain.NewID()
		// ListRoles now calls userRepo.FindByID to get current user for permission filtering
		currentUser := createTestUser()
		currentUser.ID = currentUserID
		// Give the user a system role so all roles are visible
		sysRole, _ := userDomain.NewSystemRole("System Admin", "System administrator", domain.NewID())
		currentUser.Roles = append(currentUser.Roles, *sysRole)

		mockUserRepo.On("FindByID", ctx, currentUserID).Return(currentUser, nil).Once()
		roles := []*userDomain.Role{createTestRole()}
		mockRoleRepo.On("FindByTenantID", ctx, tenantID).Return(roles, nil).Once()

		result, err := service.ListRoles(ctx, currentUserID, tenantID, "")

		assert.NoError(t, err)
		assert.Len(t, result, 1)
		mockRoleRepo.AssertExpectations(t)
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("list roles by category", func(t *testing.T) {
		currentUserID := domain.NewID()
		currentUser := createTestUser()
		currentUser.ID = currentUserID
		sysRole, _ := userDomain.NewSystemRole("System Admin", "System administrator", domain.NewID())
		currentUser.Roles = append(currentUser.Roles, *sysRole)

		mockUserRepo.On("FindByID", ctx, currentUserID).Return(currentUser, nil).Once()
		roles := []*userDomain.Role{createTestRole()}
		mockRoleRepo.On("FindByCategory", ctx, tenantID, "agency").Return(roles, nil).Once()

		result, err := service.ListRoles(ctx, currentUserID, tenantID, "agency")

		assert.NoError(t, err)
		assert.Len(t, result, 1)
		mockRoleRepo.AssertExpectations(t)
		mockUserRepo.AssertExpectations(t)
	})
}

func TestRoleManagementService_GetUserEffectivePermissions(t *testing.T) {
	mockRoleRepo := &MockRoleRepository{}
	mockUserRepo := &MockUserRepository{}
	mockPermissionRepo := &MockPermissionRepository{}
	mockEventBus := &MockEventBus{}
	mockLogger := &MockLogger{}
	setupLoggerMock(mockLogger)

	service := NewRoleManagementService(mockRoleRepo, mockUserRepo, mockPermissionRepo, mockEventBus, mockLogger)

	ctx := context.Background()
	userID := domain.NewID()

	t.Run("get effective permissions for user with roles", func(t *testing.T) {
		user := createTestUser()
		role1 := createTestRole()
		role2 := createTestRole()
		user.AddRole(*role1)
		user.AddRole(*role2)

		permissions1 := []userDomain.Permission{
			{Slug: "property.read"},
			{Slug: "property.write"},
		}
		permissions2 := []userDomain.Permission{
			{Slug: "user.read"},
			{Slug: "property.read"}, // Overlapping permission
		}

		mockUserRepo.On("FindByID", ctx, userID).Return(user, nil).Once()
		mockRoleRepo.On("ListRolePermissionsBypassRLS", ctx, role1.ID).Return(permissions1, nil).Once()
		mockRoleRepo.On("ListRolePermissionsBypassRLS", ctx, role2.ID).Return(permissions2, nil).Once()

		result, err := service.GetUserEffectivePermissions(ctx, userID)

		assert.NoError(t, err)
		assert.Contains(t, result, "property.read")
		assert.Contains(t, result, "property.write")
		assert.Contains(t, result, "user.read")
		// Should deduplicate overlapping permissions
		count := 0
		for _, perm := range result {
			if perm == "property.read" {
				count++
			}
		}
		assert.Equal(t, 1, count, "Permissions should be deduplicated")

		mockUserRepo.AssertExpectations(t)
		mockRoleRepo.AssertExpectations(t)
	})
}