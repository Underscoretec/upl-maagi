package services

import (
	"context"
	"testing"
	"time"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockPermissionCache is a mock implementation of PermissionCache
type MockPermissionCache struct {
	mock.Mock
}

func (m *MockPermissionCache) Get(ctx context.Context, userID string) (*CachedPermissions, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*CachedPermissions), args.Error(1)
}

func (m *MockPermissionCache) Set(ctx context.Context, userID, tenantID string, perms *CachedPermissions) error {
	args := m.Called(ctx, userID, tenantID, perms)
	return args.Error(0)
}

func (m *MockPermissionCache) InvalidateUser(ctx context.Context, userID string) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

func (m *MockPermissionCache) InvalidateAll(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

func (m *MockPermissionCache) InvalidateTenant(ctx context.Context, tenantID string) error {
	args := m.Called(ctx, tenantID)
	return args.Error(0)
}

// Helper function to create a test user
func createTestUser(id, tenantID string, roles []userDomain.Role, status userDomain.UserStatus) *userDomain.User {
	userID, _ := domain.ParseID(id)
	tID, _ := domain.ParseID(tenantID)
	createdBy := domain.NewID()

	user := &userDomain.User{
		AggregateRoot: domain.NewAggregateRoot(userID, tID, createdBy),
		FirstName:     "Test",
		LastName:      "User",
		Status:        status,
		Roles:         roles,
	}
	return user
}

// Helper function to create a test role
func createTestRole(slug, uiProfile string, permissions []userDomain.Permission) userDomain.Role {
	role := userDomain.Role{
		Name:        slug,
		Slug:        slug,
		UIProfile:   uiProfile,
		Permissions: permissions,
	}
	return role
}

// Helper function to create a test permission
func createTestPermission(resource, action, scope string) userDomain.Permission {
	return userDomain.Permission{
		Resource: resource,
		Action:   action,
		Scope:    scope,
	}
}

func TestUnifiedAuthorizationService_Authorize_PlatformAdmin(t *testing.T) {
	// Setup
	mockUserRepo := new(MockUserRepository)
	mockCache := new(MockPermissionCache)

	service := NewUnifiedAuthorizationService(
		mockUserRepo,
		nil, // roleRepo
		mockCache,
		nil, // tenantPolicies
		nil, // auditLog
		nil, // logger
	)

	systemTenantID := SystemTenantID
	userID := domain.NewID()
	parsedSystemTenantID, _ := domain.ParseID(systemTenantID)

	// Create platform admin user
	platformAdminRole := createTestRole("platform_admin", "ADMIN_DASHBOARD", []userDomain.Permission{})
	platformAdmin := createTestUser(userID.String(), systemTenantID, []userDomain.Role{platformAdminRole}, userDomain.UserStatusActive)

	// Mock cache miss
	mockCache.On("Get", mock.Anything, userID.String()).Return(nil, nil)
	mockUserRepo.On("FindByID", mock.Anything, userID).Return(platformAdmin, nil)
	mockCache.On("Set", mock.Anything, userID.String(), systemTenantID, mock.Anything).Return(nil)

	// Test
	req := AuthorizationRequest{
		UserID:   userID,
		TenantID: parsedSystemTenantID,
		Resource: "any_resource",
		Action:   "any_action",
	}

	result, err := service.Authorize(context.Background(), req)

	// Assert
	assert.NoError(t, err)
	assert.True(t, result.Allowed)
	assert.Equal(t, "platform_admin", result.Reason)

	mockUserRepo.AssertExpectations(t)
	mockCache.AssertExpectations(t)
}

func TestUnifiedAuthorizationService_Authorize_SystemAdmin(t *testing.T) {
	// Setup - verify system_admin role also gets cross-tenant access
	mockUserRepo := new(MockUserRepository)
	mockCache := new(MockPermissionCache)

	service := NewUnifiedAuthorizationService(
		mockUserRepo,
		nil, // roleRepo
		mockCache,
		nil, // tenantPolicies
		nil, // auditLog
		nil, // logger
	)

	systemTenantID := SystemTenantID
	differentTenantID := "550e8400-e29b-41d4-a716-446655440099"
	userID := domain.NewID()
	parsedDifferentTenantID, _ := domain.ParseID(differentTenantID)

	// Create system_admin user (synonymous with platform_admin)
	systemAdminRole := createTestRole("system_admin", "ADMIN_DASHBOARD", []userDomain.Permission{})
	systemAdmin := createTestUser(userID.String(), systemTenantID, []userDomain.Role{systemAdminRole}, userDomain.UserStatusActive)

	// Mock cache miss
	mockCache.On("Get", mock.Anything, userID.String()).Return(nil, nil)
	mockUserRepo.On("FindByID", mock.Anything, userID).Return(systemAdmin, nil)
	mockCache.On("Set", mock.Anything, userID.String(), systemTenantID, mock.Anything).Return(nil)

	// Test - system_admin should have cross-tenant access (accessing different tenant's resource)
	req := AuthorizationRequest{
		UserID:   userID,
		TenantID: parsedDifferentTenantID, // Different tenant - should still be allowed for system_admin
		Resource: "users",
		Action:   "manage",
	}

	result, err := service.Authorize(context.Background(), req)

	// Assert - system_admin should be treated same as platform_admin
	assert.NoError(t, err)
	assert.True(t, result.Allowed)
	assert.Equal(t, "platform_admin", result.Reason) // Reason is "platform_admin" for all admin types

	mockUserRepo.AssertExpectations(t)
	mockCache.AssertExpectations(t)
}

func TestUnifiedAuthorizationService_Authorize_RolePermission(t *testing.T) {
	// Setup
	mockUserRepo := new(MockUserRepository)
	mockCache := new(MockPermissionCache)

	service := NewUnifiedAuthorizationService(
		mockUserRepo,
		nil,
		mockCache,
		nil,
		nil,
		nil,
	)

	tenantID := "550e8400-e29b-41d4-a716-446655440001"
	userID := domain.NewID()
	parsedTenantID, _ := domain.ParseID(tenantID)

	// Create user with property read permission
	permission := createTestPermission("properties", "read", "tenant")
	role := createTestRole("property_manager", "PROPERTY_DASHBOARD", []userDomain.Permission{permission})
	user := createTestUser(userID.String(), tenantID, []userDomain.Role{role}, userDomain.UserStatusActive)

	// Mock cache miss
	mockCache.On("Get", mock.Anything, userID.String()).Return(nil, nil)
	mockUserRepo.On("FindByID", mock.Anything, userID).Return(user, nil)
	mockCache.On("Set", mock.Anything, userID.String(), tenantID, mock.Anything).Return(nil)

	// Test - should allow properties:read
	req := AuthorizationRequest{
		UserID:   userID,
		TenantID: parsedTenantID,
		Resource: "properties",
		Action:   "read",
	}

	result, err := service.Authorize(context.Background(), req)

	// Assert
	assert.NoError(t, err)
	assert.True(t, result.Allowed)
	assert.Equal(t, "role_permission", result.Reason)

	mockUserRepo.AssertExpectations(t)
	mockCache.AssertExpectations(t)
}

func TestUnifiedAuthorizationService_Authorize_NoPermission(t *testing.T) {
	// Setup
	mockUserRepo := new(MockUserRepository)
	mockCache := new(MockPermissionCache)

	service := NewUnifiedAuthorizationService(
		mockUserRepo,
		nil,
		mockCache,
		nil,
		nil,
		nil,
	)

	tenantID := "550e8400-e29b-41d4-a716-446655440001"
	userID := domain.NewID()
	parsedTenantID, _ := domain.ParseID(tenantID)

	// Create user with only properties:read permission
	permission := createTestPermission("properties", "read", "tenant")
	role := createTestRole("viewer", "PROPERTY_DASHBOARD", []userDomain.Permission{permission})
	user := createTestUser(userID.String(), tenantID, []userDomain.Role{role}, userDomain.UserStatusActive)

	// Mock cache miss
	mockCache.On("Get", mock.Anything, userID.String()).Return(nil, nil)
	mockUserRepo.On("FindByID", mock.Anything, userID).Return(user, nil)
	mockCache.On("Set", mock.Anything, userID.String(), tenantID, mock.Anything).Return(nil)

	// Test - should deny properties:delete
	req := AuthorizationRequest{
		UserID:   userID,
		TenantID: parsedTenantID,
		Resource: "properties",
		Action:   "delete",
	}

	result, err := service.Authorize(context.Background(), req)

	// Assert
	assert.NoError(t, err)
	assert.False(t, result.Allowed)
	assert.Equal(t, "no_permission", result.Reason)

	mockUserRepo.AssertExpectations(t)
	mockCache.AssertExpectations(t)
}

func TestUnifiedAuthorizationService_Authorize_TenantMismatch(t *testing.T) {
	// Setup
	mockUserRepo := new(MockUserRepository)
	mockCache := new(MockPermissionCache)

	service := NewUnifiedAuthorizationService(
		mockUserRepo,
		nil,
		mockCache,
		nil,
		nil,
		nil,
	)

	userTenantID := "550e8400-e29b-41d4-a716-446655440001"
	requestTenantID := "550e8400-e29b-41d4-a716-446655440002" // Different tenant
	userID := domain.NewID()
	parsedRequestTenantID, _ := domain.ParseID(requestTenantID)

	// Create user with permission
	permission := createTestPermission("properties", "read", "tenant")
	role := createTestRole("property_manager", "PROPERTY_DASHBOARD", []userDomain.Permission{permission})
	user := createTestUser(userID.String(), userTenantID, []userDomain.Role{role}, userDomain.UserStatusActive)

	// Mock cache miss
	mockCache.On("Get", mock.Anything, userID.String()).Return(nil, nil)
	mockUserRepo.On("FindByID", mock.Anything, userID).Return(user, nil)
	mockCache.On("Set", mock.Anything, userID.String(), userTenantID, mock.Anything).Return(nil)

	// Test - should deny due to tenant mismatch
	req := AuthorizationRequest{
		UserID:   userID,
		TenantID: parsedRequestTenantID, // Different tenant
		Resource: "properties",
		Action:   "read",
	}

	result, err := service.Authorize(context.Background(), req)

	// Assert
	assert.NoError(t, err)
	assert.False(t, result.Allowed)
	assert.Equal(t, "tenant_mismatch", result.Reason)

	mockUserRepo.AssertExpectations(t)
	mockCache.AssertExpectations(t)
}

func TestUnifiedAuthorizationService_Authorize_InactiveUser(t *testing.T) {
	// Setup
	mockUserRepo := new(MockUserRepository)
	mockCache := new(MockPermissionCache)

	service := NewUnifiedAuthorizationService(
		mockUserRepo,
		nil,
		mockCache,
		nil,
		nil,
		nil,
	)

	tenantID := "550e8400-e29b-41d4-a716-446655440001"
	userID := domain.NewID()
	parsedTenantID, _ := domain.ParseID(tenantID)

	// Create inactive user
	permission := createTestPermission("properties", "read", "tenant")
	role := createTestRole("property_manager", "PROPERTY_DASHBOARD", []userDomain.Permission{permission})
	user := createTestUser(userID.String(), tenantID, []userDomain.Role{role}, userDomain.UserStatusInactive)

	// Mock cache miss
	mockCache.On("Get", mock.Anything, userID.String()).Return(nil, nil)
	mockUserRepo.On("FindByID", mock.Anything, userID).Return(user, nil)

	// Test
	req := AuthorizationRequest{
		UserID:   userID,
		TenantID: parsedTenantID,
		Resource: "properties",
		Action:   "read",
	}

	result, err := service.Authorize(context.Background(), req)

	// Assert
	assert.NoError(t, err)
	assert.False(t, result.Allowed)
	assert.Equal(t, "user_inactive", result.Reason)

	mockUserRepo.AssertExpectations(t)
	mockCache.AssertExpectations(t)
}

func TestUnifiedAuthorizationService_Authorize_CacheHit(t *testing.T) {
	// Setup
	mockUserRepo := new(MockUserRepository)
	mockCache := new(MockPermissionCache)

	service := NewUnifiedAuthorizationService(
		mockUserRepo,
		nil,
		mockCache,
		nil,
		nil,
		nil,
	)

	tenantID := "550e8400-e29b-41d4-a716-446655440001"
	userID := domain.NewID()
	parsedTenantID, _ := domain.ParseID(tenantID)

	// Create cached permissions
	cachedPerms := &CachedPermissions{
		UserID:   userID,
		TenantID: parsedTenantID,
		Permissions: []FlatPermission{
			{Resource: "properties", Action: "read", Scope: "tenant"},
		},
		UIProfile:       "PROPERTY_DASHBOARD",
		RoleSlugs:       []string{"property_manager"},
		IsPlatformAdmin: false,
		ExpiresAt:       time.Now().Add(10 * time.Minute),
	}

	// Mock cache hit
	mockCache.On("Get", mock.Anything, userID.String()).Return(cachedPerms, nil)

	// Test - should use cached permissions (no database call)
	req := AuthorizationRequest{
		UserID:   userID,
		TenantID: parsedTenantID,
		Resource: "properties",
		Action:   "read",
	}

	result, err := service.Authorize(context.Background(), req)

	// Assert
	assert.NoError(t, err)
	assert.True(t, result.Allowed)
	assert.Equal(t, "role_permission", result.Reason)

	// Verify no database call was made
	mockUserRepo.AssertNotCalled(t, "FindByID", mock.Anything, mock.Anything)
	mockCache.AssertExpectations(t)
}

func TestUnifiedAuthorizationService_BatchCheckPermissions(t *testing.T) {
	// Setup
	mockUserRepo := new(MockUserRepository)
	mockCache := new(MockPermissionCache)

	service := NewUnifiedAuthorizationService(
		mockUserRepo,
		nil,
		mockCache,
		nil,
		nil,
		nil,
	)

	tenantID := "550e8400-e29b-41d4-a716-446655440001"
	userID := domain.NewID()
	parsedTenantID, _ := domain.ParseID(tenantID)

	// Create cached permissions with multiple permissions
	cachedPerms := &CachedPermissions{
		UserID:   userID,
		TenantID: parsedTenantID,
		Permissions: []FlatPermission{
			{Resource: "properties", Action: "read", Scope: "tenant"},
			{Resource: "properties", Action: "write", Scope: "tenant"},
			{Resource: "users", Action: "read", Scope: "tenant"},
		},
		UIProfile:       "PROPERTY_DASHBOARD",
		RoleSlugs:       []string{"property_manager"},
		IsPlatformAdmin: false,
		ExpiresAt:       time.Now().Add(10 * time.Minute),
	}

	// Mock cache hit
	mockCache.On("Get", mock.Anything, userID.String()).Return(cachedPerms, nil)

	// Test batch check
	checks := []struct{ Resource, Action string }{
		{"properties", "read"},
		{"properties", "write"},
		{"properties", "delete"},
		{"users", "read"},
		{"users", "write"},
	}

	results, err := service.BatchCheckPermissions(context.Background(), userID, checks)

	// Assert
	assert.NoError(t, err)
	assert.True(t, results["properties:read"])
	assert.True(t, results["properties:write"])
	assert.False(t, results["properties:delete"])
	assert.True(t, results["users:read"])
	assert.False(t, results["users:write"])

	mockCache.AssertExpectations(t)
}

func TestCachedPermissions_HasPermission(t *testing.T) {
	cached := &CachedPermissions{
		Permissions: []FlatPermission{
			{Resource: "properties", Action: "read", Scope: "tenant"},
			{Resource: "properties", Action: "*", Scope: "tenant"},
			{Resource: "users", Action: "read", Scope: "own"},
		},
	}

	// Test exact match
	assert.True(t, cached.HasPermission("properties", "read"))
	assert.True(t, cached.HasPermission("users", "read"))

	// Test wildcard action
	assert.True(t, cached.HasPermission("properties", "write"))
	assert.True(t, cached.HasPermission("properties", "delete"))

	// Test no match
	assert.False(t, cached.HasPermission("users", "write"))
	assert.False(t, cached.HasPermission("payments", "read"))
}

func TestAuthorizationRequest_CacheKey(t *testing.T) {
	userID := domain.NewID()
	resourceID := domain.NewID()

	// Without resource ID
	req1 := AuthorizationRequest{
		UserID:   userID,
		Resource: "properties",
		Action:   "read",
	}
	assert.Equal(t, userID.String()+":properties:read", req1.CacheKey())

	// With resource ID
	req2 := AuthorizationRequest{
		UserID:     userID,
		Resource:   "properties",
		Action:     "read",
		ResourceID: &resourceID,
	}
	assert.Equal(t, userID.String()+":properties:read:"+resourceID.String(), req2.CacheKey())
}
