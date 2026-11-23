package services

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/stretchr/testify/mock"
	
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// setupRoleService creates a role service with mock dependencies for benchmarking
func setupRoleService() (*RoleManagementService, *MockRoleRepository, *MockPermissionRepository, *MockUserRepository) {
	mockRoleRepo := &MockRoleRepository{}
	mockUserRepo := &MockUserRepository{}
	mockPermissionRepo := &MockPermissionRepository{}
	mockEventBus := &MockEventBus{}
	mockLogger := &MockLogger{}

	// Allow any logger calls to prevent mock panics - match any number of arguments
	mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return().Maybe()
	mockLogger.On("Info", mock.Anything, mock.Anything).Return().Maybe()
	mockLogger.On("Warn", mock.Anything, mock.Anything).Return().Maybe()
	mockLogger.On("Error", mock.Anything, mock.Anything).Return().Maybe()
	mockLogger.On("Debug", mock.Anything, mock.Anything).Return().Maybe()

	service := NewRoleManagementService(mockRoleRepo, mockUserRepo, mockPermissionRepo, mockEventBus, mockLogger)
	return service, mockRoleRepo, mockPermissionRepo, mockUserRepo
}

// BenchmarkRoleCreation tests role creation performance
func BenchmarkRoleCreation(b *testing.B) {
	service, mockRepo, _, mockUserRepo := setupRoleService()
	
	tenantID := domain.NewID()
	creatorID := domain.NewID()
	
	// Setup creator user
	creator := createBenchmarkSystemAdminUser()
	mockUserRepo.On("FindByID", mock.Anything, creatorID).Return(creator, nil)
	
	// Mock no collisions for clean benchmarking
	mockRepo.On("FindBySlug", mock.Anything, mock.Anything, mock.AnythingOfType("string")).Return(nil, fmt.Errorf("not found"))
	mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.Role")).Return(nil)
	
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			req := CreateRoleRequest{
				TenantID:          tenantID,
				Name:              fmt.Sprintf("TestRole_%d", b.N),
				Slug:              fmt.Sprintf("test_role_%d", b.N),
				Description:       "Benchmark test role",
				Category:          "agency",
				UIProfile:         "agency_dashboard",
				OrganizationLevel: 2,
				CreatedBy:         creatorID,
			}
			
			_, err := service.CreateRole(context.Background(), req)
			if err != nil {
				b.Error(err)
			}
		}
	})
}

// BenchmarkPermissionCheck tests permission checking performance
func BenchmarkPermissionCheck(b *testing.B) {
	service, mockRepo, _, mockUserRepo := setupRoleService()
	
	tenantID := domain.NewID()
	userID := domain.NewID()
	
	// Setup test user with roles
	testUser := createBenchmarkTestUser(userID, tenantID)
	testRole := createBenchmarkTestRole(domain.NewID(), tenantID)
	testUser.AddRole(*testRole)
	
	mockUserRepo.On("FindByID", mock.Anything, mock.Anything).Return(testUser, nil)
	mockRepo.On("GetEffectivePermissions", mock.Anything, mock.Anything).Return([]string{"test.permission"}, nil)
	
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			permissions, err := service.GetUserEffectivePermissions(context.Background(), userID)
			if err != nil {
				b.Error(err)
			}
			hasPermission := false
			for _, perm := range permissions {
				if perm == "test.permission" {
					hasPermission = true
					break
				}
			}
			if !hasPermission {
				b.Error("Expected permission to be granted")
			}
		}
	})
}

// BenchmarkGetEffectivePermissions tests permission resolution performance
func BenchmarkGetEffectivePermissions(b *testing.B) {
	service, mockRepo, _, mockUserRepo := setupRoleService()
	
	tenantID := domain.NewID()
	userID := domain.NewID()
	
	// Setup test user with multiple roles
	testUser := createBenchmarkTestUser(userID, tenantID)
	testUser.AddRole(*createBenchmarkTestRole(domain.NewID(), tenantID))
	testUser.AddRole(*createBenchmarkTestRole(domain.NewID(), tenantID))
	testUser.AddRole(*createBenchmarkTestRole(domain.NewID(), tenantID))
	
	permissions := []string{
		"users.create", "users.read", "users.update", "users.delete",
		"properties.create", "properties.read", "properties.update", "properties.delete",
		"financials.read", "financials.manage_payments",
	}
	
	mockUserRepo.On("FindByID", mock.Anything, mock.Anything).Return(testUser, nil)
	mockRepo.On("GetEffectivePermissions", mock.Anything, mock.Anything).Return(permissions, nil)
	
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			perms, err := service.GetUserEffectivePermissions(context.Background(), userID)
			if err != nil {
				b.Error(err)
			}
			if len(perms) == 0 {
				b.Error("Expected permissions to be returned")
			}
		}
	})
}

// BenchmarkRoleAssignment tests role assignment performance
func BenchmarkRoleAssignment(b *testing.B) {
	service, mockRepo, _, mockUserRepo := setupRoleService()
	
	tenantID := domain.NewID()
	userID := domain.NewID()
	roleID := domain.NewID()
	assignedBy := domain.NewID()
	
	// Setup mocks
	testUser := createBenchmarkTestUser(userID, tenantID)
	testRole := createBenchmarkTestRole(roleID, tenantID)
	assigner := createBenchmarkSystemAdminUser()
	
	mockUserRepo.On("FindByID", mock.Anything, userID).Return(testUser, nil)
	mockUserRepo.On("FindByID", mock.Anything, assignedBy).Return(assigner, nil)
	mockRepo.On("FindByID", mock.Anything, roleID).Return(testRole, nil)
	mockUserRepo.On("Update", mock.Anything, mock.AnythingOfType("*domain.User")).Return(nil)
	
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			// Create a fresh user for each assignment to avoid "already assigned" errors
			freshUserID := domain.NewID()
			freshUser := createBenchmarkTestUser(freshUserID, tenantID)
			mockUserRepo.On("FindByID", mock.Anything, freshUserID).Return(freshUser, nil).Once()
			mockUserRepo.On("Update", mock.Anything, mock.AnythingOfType("*domain.User")).Return(nil).Once()
			
			req := AssignRoleRequest{
				UserID:       freshUserID,
				RoleID:       roleID,
				SetAsPrimary: false,
				AssignedBy:   assignedBy,
			}
			
			err := service.AssignRole(context.Background(), req)
			if err != nil {
				b.Error(err)
			}
		}
	})
}

// BenchmarkBulkRoleAssignment tests bulk role assignment performance
func BenchmarkBulkRoleAssignment(b *testing.B) {
	service, mockRepo, _, mockUserRepo := setupRoleService()
	
	tenantID := domain.NewID()
	roleID := domain.NewID()
	testRole := createBenchmarkTestRole(roleID, tenantID)
	
	mockRepo.On("FindByID", mock.Anything, mock.Anything).Return(testRole, nil)
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Create batch of users
		userCount := 100
		var wg sync.WaitGroup
		
		for j := 0; j < userCount; j++ {
			wg.Add(1)
			go func(index int) {
				defer wg.Done()
				
				userID := domain.NewID()
				testUser := createBenchmarkTestUser(userID, tenantID)
				
				mockUserRepo.On("FindByID", mock.Anything, userID).Return(testUser, nil).Once()
				mockUserRepo.On("Update", mock.Anything, mock.AnythingOfType("*domain.User")).Return(nil).Once()
				
				assignedBy := domain.NewID()
				assigner := createBenchmarkSystemAdminUser()
				mockUserRepo.On("FindByID", mock.Anything, assignedBy).Return(assigner, nil).Once()
				
				req := AssignRoleRequest{
					UserID:       userID,
					RoleID:       roleID,
					SetAsPrimary: false,
					AssignedBy:   assignedBy,
				}
				
				err := service.AssignRole(context.Background(), req)
				if err != nil {
					b.Error(err)
				}
			}(j)
		}
		
		wg.Wait()
	}
}

// BenchmarkTenantIsolation tests tenant isolation performance
func BenchmarkTenantIsolation(b *testing.B) {
	service, mockRepo, _, _ := setupRoleService()
	
	// Setup multiple tenants
	tenant1 := domain.NewID()
	tenant2 := domain.NewID()
	
	// Test tenant isolation by listing roles and verifying only tenant-specific roles are returned
	roles1 := []*userDomain.Role{createBenchmarkTestRole(domain.NewID(), tenant1)}
	roles2 := []*userDomain.Role{createBenchmarkTestRole(domain.NewID(), tenant2)}
	
	// Set up mock expectations outside the benchmark loop
	mockRepo.On("FindByTenantID", mock.Anything, tenant1).Return(roles1, nil)
	mockRepo.On("FindByTenantID", mock.Anything, tenant2).Return(roles2, nil)
	
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			// Test tenant 1 access - should only get tenant 1 roles
			rolesResult, err := service.ListRoles(context.Background(), domain.NewID(), tenant1, "")
			if err != nil {
				b.Error(err)
			}
			if len(rolesResult) != 1 || rolesResult[0].TenantID != tenant1 {
				b.Error("Expected tenant isolation - wrong roles returned")
			}

			// Test tenant 2 access - should only get tenant 2 roles
			rolesResult, err = service.ListRoles(context.Background(), domain.NewID(), tenant2, "")
			if err != nil {
				b.Error(err)
			}
			if len(rolesResult) != 1 || rolesResult[0].TenantID != tenant2 {
				b.Error("Expected tenant isolation - wrong roles returned")
			}
		}
	})
}

// BenchmarkPermissionInheritance tests role hierarchy permission resolution
func BenchmarkPermissionInheritance(b *testing.B) {
	service, mockRepo, _, mockUserRepo := setupRoleService()
	
	tenantID := domain.NewID()
	userID := domain.NewID()
	
	// Create role hierarchy: parent -> child -> grandchild
	parentRole := createBenchmarkTestRole(domain.NewID(), tenantID)
	childRole := createBenchmarkTestRole(domain.NewID(), tenantID)
	grandchildRole := createBenchmarkTestRole(domain.NewID(), tenantID)
	
	childRole.ParentRoleID = &parentRole.ID
	grandchildRole.ParentRoleID = &childRole.ID
	
	testUser := createBenchmarkTestUser(userID, tenantID)
	testUser.AddRole(*grandchildRole) // User only has lowest level role
	
	// Mock inherited permissions from all levels
	inheritedPermissions := []string{
		"parent.permission1", "parent.permission2",
		"child.permission1", "child.permission2",
		"grandchild.permission1", "grandchild.permission2",
	}
	
	mockUserRepo.On("FindByID", mock.Anything, mock.Anything).Return(testUser, nil)
	mockRepo.On("GetEffectivePermissions", mock.Anything, mock.Anything).Return(inheritedPermissions, nil)
	
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			perms, err := service.GetUserEffectivePermissions(context.Background(), userID)
			if err != nil {
				b.Error(err)
			}
			if len(perms) < 6 { // Should have all inherited permissions
				b.Error("Expected inherited permissions from role hierarchy")
			}
		}
	})
}

// BenchmarkRoleValidation tests role validation performance
func BenchmarkRoleValidation(b *testing.B) {
	service, mockRepo, _, mockUserRepo := setupRoleService()
	
	tenantID := domain.NewID()
	creatorID := domain.NewID()
	
	// Setup creator user
	creator := createBenchmarkSystemAdminUser()
	mockUserRepo.On("FindByID", mock.Anything, creatorID).Return(creator, nil)
	
	// Setup mocks for all possible slug queries
	mockRepo.On("FindBySlug", mock.Anything, tenantID, mock.AnythingOfType("string")).Return(nil, fmt.Errorf("not found"))
	mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.Role")).Return(nil)
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Test various validation scenarios
		validationTests := []CreateRoleRequest{
			{
				TenantID:          tenantID,
				Name:              "Valid Role",
				Slug:              "valid_role",
				Category:          "agency",
				UIProfile:         "agency_dashboard",
				OrganizationLevel: 2,
				CreatedBy:         creatorID,
			},
			{
				TenantID:          tenantID,
				Name:              "", // Invalid: empty name
				Slug:              "empty_name_role",
				Category:          "agency",
				UIProfile:         "agency_dashboard",
				OrganizationLevel: 2,
				CreatedBy:         creatorID,
			},
			{
				TenantID:          tenantID,
				Name:              "System Role Test",
				Slug:              "system_role_test",
				Category:          "system", // Should require special permission
				UIProfile:         "admin_dashboard",
				OrganizationLevel: 0,
				CreatedBy:         creatorID,
			},
		}
		
		for _, req := range validationTests {
			_, _ = service.CreateRole(context.Background(), req)
		}
	}
}

// Helper functions for benchmarks
func createBenchmarkSystemAdminUser() *userDomain.User {
	tenantID := domain.NewID()
	email, _ := domain.NewEmail("admin@example.com")
	user, _ := userDomain.NewUser(email, "hashedpassword", "Admin", "User", tenantID)
	role := createBenchmarkTestRole(domain.NewID(), tenantID)
	role.Category = "system"
	user.AddRole(*role)
	return user
}

func createBenchmarkTestUser(userID, tenantID domain.ID) *userDomain.User {
	email, _ := domain.NewEmail(fmt.Sprintf("test%s@example.com", userID.String()[:8]))
	user, _ := userDomain.NewUser(email, "hashedpassword", "Test", "User", tenantID)
	user.ID = userID // Override the generated ID
	user.Status = userDomain.UserStatusActive
	return user
}

func createBenchmarkTestRole(roleID, tenantID domain.ID) *userDomain.Role {
	role, _ := userDomain.NewRole(fmt.Sprintf("TestRole_%s", roleID.String()[:8]), "Test role for benchmarks", tenantID)
	role.ID = roleID // Override the generated ID
	role.Slug = fmt.Sprintf("test_role_%s", roleID.String()[:8])
	role.Category = "agency"
	role.UIProfile = "agency_dashboard"
	role.OrganizationLevel = 2
	role.IsSystem = false
	return role
}