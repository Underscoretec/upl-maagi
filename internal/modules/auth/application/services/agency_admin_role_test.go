package services

import (
	"context"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
	"time"
)

// createUserWithRole creates a test user with a role that has the given name and slug.
// This simulates the production scenario where Name and Slug may differ
// (e.g., Name="Agency Administrator", Slug="agency_admin").
func createUserWithRole(t *testing.T, roleName, roleSlug string) *userDomain.User {
	t.Helper()
	tenantID := domain.NewID()
	email, err := domain.NewEmail("testuser@example.com")
	require.NoError(t, err)

	user, err := userDomain.NewUser(email, "password123", "Test", "User", tenantID)
	require.NoError(t, err)

	role, err := userDomain.NewRole(roleName, "Test role", tenantID)
	require.NoError(t, err)
	// Override the slug to simulate the production DB state where slug != GenerateSlug(name)
	role.Slug = roleSlug

	err = user.AddRole(*role)
	require.NoError(t, err)

	return user
}

// --- IsAgencyAdmin tests ---

func TestIsAgencyAdmin_MatchesBySlug(t *testing.T) {
	// Production scenario: Name="Agency Administrator", Slug="agency_admin"
	user := createUserWithRole(t, "Agency Administrator", "agency_admin")

	mockUserRepo := new(MockUserRepository)
	mockRoleRepo := new(MockRoleRepository)
	mockPolicyRepo := new(MockPolicyRepository)
	ctx := context.Background()

	svc := NewAuthorizationService(mockUserRepo, mockRoleRepo, mockPolicyRepo)
	mockUserRepo.On("FindByID", ctx, user.GetID()).Return(user, nil)

	isAdmin, err := svc.IsAgencyAdmin(ctx, user.GetID())

	assert.NoError(t, err)
	assert.True(t, isAdmin, "should match agency_admin by slug")
	mockUserRepo.AssertExpectations(t)
}

func TestIsAgencyAdmin_MatchesByDisplayName(t *testing.T) {
	// Edge case: slug is something else, but name matches
	user := createUserWithRole(t, "Agency Administrator", "some_other_slug")

	mockUserRepo := new(MockUserRepository)
	mockRoleRepo := new(MockRoleRepository)
	mockPolicyRepo := new(MockPolicyRepository)
	ctx := context.Background()

	svc := NewAuthorizationService(mockUserRepo, mockRoleRepo, mockPolicyRepo)
	mockUserRepo.On("FindByID", ctx, user.GetID()).Return(user, nil)

	isAdmin, err := svc.IsAgencyAdmin(ctx, user.GetID())

	assert.NoError(t, err)
	assert.True(t, isAdmin, "should match Agency Administrator by display name")
	mockUserRepo.AssertExpectations(t)
}

func TestIsAgencyAdmin_NoMatchForUnrelatedRole(t *testing.T) {
	user := createUserWithRole(t, "Property Manager", "property_manager")

	mockUserRepo := new(MockUserRepository)
	mockRoleRepo := new(MockRoleRepository)
	mockPolicyRepo := new(MockPolicyRepository)
	ctx := context.Background()

	svc := NewAuthorizationService(mockUserRepo, mockRoleRepo, mockPolicyRepo)
	mockUserRepo.On("FindByID", ctx, user.GetID()).Return(user, nil)

	isAdmin, err := svc.IsAgencyAdmin(ctx, user.GetID())

	assert.NoError(t, err)
	assert.False(t, isAdmin, "property manager should not be agency admin")
	mockUserRepo.AssertExpectations(t)
}

// --- getUserRoles tests ---

func TestGetUserRoles_IncludesBothNameAndSlug(t *testing.T) {
	// Production scenario: Name="Agency Administrator", Slug="agency_admin"
	user := createUserWithRole(t, "Agency Administrator", "agency_admin")

	svc := &AuthenticationService{
		jwtSecret: []byte("test-secret"),
		jwtExpiry: 15 * time.Minute,
	}

	roles := svc.getUserRoles(user)

	assert.Contains(t, roles, "Agency Administrator", "roles should include the display name")
	assert.Contains(t, roles, "agency_admin", "roles should include the slug")
}

func TestGetUserRoles_DeduplicatesWhenNameEqualsSlug(t *testing.T) {
	// When name and slug are the same (e.g., legacy role "renter"/"renter")
	user := createUserWithRole(t, "renter", "renter")

	svc := &AuthenticationService{
		jwtSecret: []byte("test-secret"),
		jwtExpiry: 15 * time.Minute,
	}

	roles := svc.getUserRoles(user)

	// Should only appear once
	count := 0
	for _, r := range roles {
		if r == "renter" {
			count++
		}
	}
	assert.Equal(t, 1, count, "duplicate role entries should be deduplicated")
}

func TestGetUserRoles_MultipleRoles(t *testing.T) {
	tenantID := domain.NewID()
	email, err := domain.NewEmail("multi@example.com")
	require.NoError(t, err)

	user, err := userDomain.NewUser(email, "password123", "Multi", "Role", tenantID)
	require.NoError(t, err)

	role1, err := userDomain.NewRole("Agency Administrator", "Admin role", tenantID)
	require.NoError(t, err)
	role1.Slug = "agency_admin"
	err = user.AddRole(*role1)
	require.NoError(t, err)

	role2, err := userDomain.NewRole("Property Manager", "PM role", tenantID)
	require.NoError(t, err)
	role2.Slug = "property_manager"
	err = user.AddRole(*role2)
	require.NoError(t, err)

	svc := &AuthenticationService{
		jwtSecret: []byte("test-secret"),
		jwtExpiry: 15 * time.Minute,
	}

	roles := svc.getUserRoles(user)

	assert.Contains(t, roles, "Agency Administrator")
	assert.Contains(t, roles, "agency_admin")
	assert.Contains(t, roles, "Property Manager")
	assert.Contains(t, roles, "property_manager")
}

func TestGetUserRoles_FallbackToLegacyType(t *testing.T) {
	tenantID := domain.NewID()
	email, err := domain.NewEmail("legacy@example.com")
	require.NoError(t, err)

	user, err := userDomain.NewUser(email, "password123", "Legacy", "User", tenantID)
	require.NoError(t, err)
	// No roles assigned

	svc := &AuthenticationService{
		jwtSecret: []byte("test-secret"),
		jwtExpiry: 15 * time.Minute,
	}

	roles := svc.getUserRoles(user)

	// Should fall back to "renter" default
	assert.NotEmpty(t, roles)
}

// --- JWT token claim tests ---

func TestJWTClaims_ContainBothNameAndSlug(t *testing.T) {
	// Production scenario: generate tokens for Agency Administrator
	user := createUserWithRole(t, "Agency Administrator", "agency_admin")

	svc := &AuthenticationService{
		jwtSecret: []byte("test-secret-key-for-testing-1234"),
		jwtExpiry: 15 * time.Minute,
	}

	accessToken, _, err := svc.generateTokens(user)
	require.NoError(t, err)

	// Parse the token and verify claims
	token, err := jwt.ParseWithClaims(accessToken, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte("test-secret-key-for-testing-1234"), nil
	})
	require.NoError(t, err)

	claims, ok := token.Claims.(*JWTClaims)
	require.True(t, ok)

	assert.Contains(t, claims.Roles, "Agency Administrator", "JWT roles should contain display name")
	assert.Contains(t, claims.Roles, "agency_admin", "JWT roles should contain slug")
	assert.Equal(t, user.GetID().String(), claims.UserID)
	assert.Equal(t, user.GetTenantID().String(), claims.TenantID)
}

func TestJWTClaims_RolesMatchMiddlewareExpectations(t *testing.T) {
	// Verify that the JWT roles would pass the is*() checks in data_access middleware.
	// These are the exact strings the middleware functions check for.
	tests := []struct {
		name         string
		roleName     string
		roleSlug     string
		expectedInJWT []string
	}{
		{
			name:     "Agency Administrator",
			roleName: "Agency Administrator",
			roleSlug: "agency_admin",
			expectedInJWT: []string{"Agency Administrator", "agency_admin"},
		},
		{
			name:     "Platform Administrator",
			roleName: "Platform Administrator",
			roleSlug: "platform_administrator",
			expectedInJWT: []string{"Platform Administrator", "platform_administrator"},
		},
		{
			name:     "Financial Manager",
			roleName: "Agency Financial Manager",
			roleSlug: "financial_manager",
			expectedInJWT: []string{"Agency Financial Manager", "financial_manager"},
		},
		{
			name:     "Property Manager",
			roleName: "Agency Property Manager",
			roleSlug: "property_manager",
			expectedInJWT: []string{"Agency Property Manager", "property_manager"},
		},
		{
			name:     "Property Owner",
			roleName: "Property Owner",
			roleSlug: "owner",
			expectedInJWT: []string{"Property Owner", "owner"},
		},
		{
			name:     "Renter",
			roleName: "Renter",
			roleSlug: "renter",
			expectedInJWT: []string{"Renter", "renter"},
		},
	}

	svc := &AuthenticationService{
		jwtSecret: []byte("test-secret-key-for-testing-1234"),
		jwtExpiry: 15 * time.Minute,
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			user := createUserWithRole(t, tc.roleName, tc.roleSlug)
			roles := svc.getUserRoles(user)

			for _, expected := range tc.expectedInJWT {
				assert.Contains(t, roles, expected,
					"JWT roles for %s should contain %q", tc.name, expected)
			}
		})
	}
}
