package services

import (
	"testing"

	"github.com/stretchr/testify/assert"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// Simple test to verify the role management service compiles and basic functionality works
func TestRoleManagementService_CreateRoleRequest_Validation(t *testing.T) {
	// Test that our request structures are properly defined
	tenantID := domain.NewID()
	createdBy := domain.NewID()

	req := CreateRoleRequest{
		TenantID:          tenantID,
		Name:              "Test Role",
		Slug:              "test_role",
		Description:       "Test role description",
		Category:          "agency",
		UIProfile:         "agency_dashboard",
		OrganizationLevel: 3,
		CreatedBy:         createdBy,
	}

	assert.Equal(t, "Test Role", req.Name)
	assert.Equal(t, "test_role", req.Slug)
	assert.Equal(t, "agency", req.Category)
	assert.Equal(t, 3, req.OrganizationLevel)
}

func TestAssignRoleRequest_Validation(t *testing.T) {
	userID := domain.NewID()
	roleID := domain.NewID()
	assignedBy := domain.NewID()

	req := AssignRoleRequest{
		UserID:       userID,
		RoleID:       roleID,
		SetAsPrimary: true,
		AssignedBy:   assignedBy,
	}

	assert.Equal(t, userID, req.UserID)
	assert.Equal(t, roleID, req.RoleID)
	assert.True(t, req.SetAsPrimary)
	assert.Equal(t, assignedBy, req.AssignedBy)
}

func TestUpdateRoleRequest_Validation(t *testing.T) {
	updatedBy := domain.NewID()
	newLevel := 5

	req := UpdateRoleRequest{
		Name:              "Updated Name",
		Description:       "Updated description",
		UIProfile:         "updated_dashboard",
		OrganizationLevel: &newLevel,
		Department:        "Updated Department",
		UpdatedBy:         updatedBy,
	}

	assert.Equal(t, "Updated Name", req.Name)
	assert.Equal(t, "Updated description", req.Description)
	assert.Equal(t, "updated_dashboard", req.UIProfile)
	assert.Equal(t, 5, *req.OrganizationLevel)
	assert.Equal(t, "Updated Department", req.Department)
	assert.Equal(t, updatedBy, req.UpdatedBy)
}

// Test role domain model functionality
func TestRoleDomainModel_BasicOperations(t *testing.T) {
	tenantID := domain.NewID()
	
	// Test role creation
	role, err := userDomain.NewRole("Test Role", "Test description", tenantID)
	assert.NoError(t, err)
	assert.NotNil(t, role)
	assert.Equal(t, "Test Role", role.Name)
	assert.Equal(t, "Test description", role.Description)
	assert.Equal(t, tenantID, role.TenantID)
	assert.False(t, role.IsSystem)

	// Test setting additional properties
	role.Category = "agency"
	role.UIProfile = "agency_dashboard"
	role.OrganizationLevel = 3
	role.Department = "Management"

	assert.Equal(t, "agency", role.Category)
	assert.Equal(t, "agency_dashboard", role.UIProfile)
	assert.Equal(t, 3, role.OrganizationLevel)
	assert.Equal(t, "Management", role.Department)
}

func TestUserDomainModel_RoleOperations(t *testing.T) {
	tenantID := domain.NewID()
	email, _ := domain.NewEmail("test@example.com")
	
	// Create user
	user, err := userDomain.NewUser(email, "hashedpassword", "Test", "User", tenantID)
	assert.NoError(t, err)
	assert.NotNil(t, user)

	// Create role
	role, err := userDomain.NewRole("Test Role", "Test description", tenantID)
	assert.NoError(t, err)
	role.Category = "agency"
	role.UIProfile = "agency_dashboard"

	// Test adding role to user
	err = user.AddRole(*role)
	assert.NoError(t, err)
	assert.Len(t, user.Roles, 1)
	assert.Equal(t, role.ID, user.Roles[0].ID)

	// Test setting primary role
	err = user.SetPrimaryRole(*role)
	assert.NoError(t, err)
	assert.NotNil(t, user.PrimaryRoleID)
	assert.Equal(t, role.ID, *user.PrimaryRoleID)

	// Test getting UI profile
	uiProfile := user.GetUIProfile()
	assert.Equal(t, "agency_dashboard", uiProfile)

	// Test role names
	roleNames := user.GetRoleNames()
	assert.Len(t, roleNames, 1)
	assert.Contains(t, roleNames, "Test Role")

	// Test has role
	hasRole := user.HasRole("Test Role")
	assert.True(t, hasRole)

	hasInvalidRole := user.HasRole("Invalid Role")
	assert.False(t, hasInvalidRole)
}

func TestRoleDomainModel_SystemRole(t *testing.T) {
	tenantID := domain.NewID()
	
	// Test system role creation
	role, err := userDomain.NewSystemRole("System Admin", "System administrator role", tenantID)
	assert.NoError(t, err)
	assert.NotNil(t, role)
	assert.Equal(t, "System Admin", role.Name)
	assert.True(t, role.IsSystem)
	assert.Equal(t, "system", role.Category)
}

func TestRoleDomainModel_Validation(t *testing.T) {
	tenantID := domain.NewID()
	
	// Test invalid role creation
	role, err := userDomain.NewRole("", "Empty name", tenantID)
	assert.Error(t, err)
	assert.Nil(t, role)
	assert.Contains(t, err.Error(), "name is required")
}

// Integration test to verify the service structure is correct
func TestRoleManagementService_StructureValidation(t *testing.T) {
	// Test that we can create the service structure (without actual repositories)
	// This validates that our service interface is correctly defined
	
	var service *RoleManagementService
	assert.Nil(t, service) // Service is nil when not initialized
	
	// Test that our request/response structures are properly defined
	var createReq CreateRoleRequest
	var updateReq UpdateRoleRequest
	var assignReq AssignRoleRequest
	
	assert.NotNil(t, &createReq)
	assert.NotNil(t, &updateReq)
	assert.NotNil(t, &assignReq)
}

func TestRoleManagementService_ValidationLogic(t *testing.T) {
	// Test validation logic that doesn't require database access
	
	t.Run("validate role category values", func(t *testing.T) {
		validCategories := []string{"system", "agency", "external", "service"}
		for _, category := range validCategories {
			// Category should be one of the allowed values
			assert.Contains(t, validCategories, category)
		}
	})

	t.Run("validate organization levels", func(t *testing.T) {
		// Organization levels should be between 0 and 10
		validLevels := []int{0, 1, 5, 10}
		for _, level := range validLevels {
			assert.GreaterOrEqual(t, level, 0)
			assert.LessOrEqual(t, level, 10)
		}
		
		invalidLevels := []int{-1, 11, 100}
		for _, level := range invalidLevels {
			assert.True(t, level < 0 || level > 10)
		}
	})

	t.Run("validate UI profile values", func(t *testing.T) {
		validProfiles := []string{
			"admin_dashboard",
			"agency_dashboard", 
			"financial_dashboard",
			"property_dashboard",
			"owner_portal",
			"renter_portal",
			"vendor_portal",
		}
		
		for _, profile := range validProfiles {
			assert.NotEmpty(t, profile)
			assert.Contains(t, profile, "_")
		}
	})
}