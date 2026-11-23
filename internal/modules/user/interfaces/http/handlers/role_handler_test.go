package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/user/application/services"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// MockRoleManagementService for testing HTTP handlers
type MockRoleManagementService struct {
	mock.Mock
}

func (m *MockRoleManagementService) CreateRole(ctx context.Context, req services.CreateRoleRequest) (*userDomain.Role, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.Role), args.Error(1)
}

func (m *MockRoleManagementService) UpdateRole(ctx context.Context, roleID domain.ID, req services.UpdateRoleRequest) (*userDomain.Role, error) {
	args := m.Called(ctx, roleID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.Role), args.Error(1)
}

func (m *MockRoleManagementService) DeleteRole(ctx context.Context, roleID domain.ID, deletedBy domain.ID) error {
	args := m.Called(ctx, roleID, deletedBy)
	return args.Error(0)
}

func (m *MockRoleManagementService) AssignRole(ctx context.Context, req services.AssignRoleRequest) error {
	args := m.Called(ctx, req)
	return args.Error(0)
}

func (m *MockRoleManagementService) RemoveRole(ctx context.Context, userID, roleID, removedBy domain.ID) error {
	args := m.Called(ctx, userID, roleID, removedBy)
	return args.Error(0)
}

func (m *MockRoleManagementService) GetUserEffectivePermissions(ctx context.Context, userID domain.ID) ([]string, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]string), args.Error(1)
}

func (m *MockRoleManagementService) ListRoles(ctx context.Context, currentUserID domain.ID, tenantID domain.ID, category string) ([]*userDomain.Role, error) {
	args := m.Called(ctx, currentUserID, tenantID, category)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.Role), args.Error(1)
}

func (m *MockRoleManagementService) GetRole(ctx context.Context, tenantID domain.ID, roleID domain.ID) (*userDomain.Role, error) {
	args := m.Called(ctx, tenantID, roleID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.Role), args.Error(1)
}

func (m *MockRoleManagementService) GetRoleUsers(ctx context.Context, tenantID domain.ID, roleID domain.ID) ([]*userDomain.User, error) {
	args := m.Called(ctx, tenantID, roleID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.User), args.Error(1)
}

func (m *MockRoleManagementService) GetRolePermissions(ctx context.Context, tenantID domain.ID, roleID domain.ID) ([]userDomain.Permission, error) {
	args := m.Called(ctx, tenantID, roleID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]userDomain.Permission), args.Error(1)
}

func (m *MockRoleManagementService) GetRoleUserCounts(ctx context.Context, tenantID domain.ID, roleIDs []domain.ID) (map[domain.ID]int, error) {
	args := m.Called(ctx, tenantID, roleIDs)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[domain.ID]int), args.Error(1)
}

func (m *MockRoleManagementService) GetRolePermissionCounts(ctx context.Context, roleIDs []domain.ID) (map[domain.ID]int, error) {
	args := m.Called(ctx, roleIDs)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[domain.ID]int), args.Error(1)
}

// Test helper functions
func setupTestHandler() (*RoleHandler, *MockRoleManagementService) {
	mockService := &MockRoleManagementService{}
	handler := NewRoleHandler(mockService)
	return handler, mockService
}

func setupTestContext(method, path string, body interface{}) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	
	if body != nil {
		jsonBody, _ := json.Marshal(body)
		c.Request = httptest.NewRequest(method, path, bytes.NewBuffer(jsonBody))
		c.Request.Header.Set("Content-Type", "application/json")
	} else {
		c.Request = httptest.NewRequest(method, path, nil)
	}
	
	// Set default context values for authentication
	tenantID := domain.NewID()
	userID := domain.NewID()
	c.Set("tenant_id", tenantID)
	c.Set("user_id", userID)
	
	return c, w
}

func createTestRole() *userDomain.Role {
	tenantID := domain.NewID()
	role, _ := userDomain.NewRole("Test Role", "Test description", tenantID)
	role.Slug = "test_role"
	role.Category = "agency"
	role.UIProfile = "agency_dashboard"
	role.OrganizationLevel = 3
	return role
}

// Tests for CreateRole endpoint
func TestRoleHandler_CreateRole(t *testing.T) {
	handler, mockService := setupTestHandler()

	tests := []struct {
		name           string
		requestBody    interface{}
		setupMocks     func(*MockRoleManagementService)
		expectedStatus int
		expectedFields []string
	}{
		{
			name: "successful_role_creation",
			requestBody: map[string]interface{}{
				"name":               "Test Role",
				"slug":               "test_role",
				"description":        "Test description",
				"category":           "agency",
				"ui_profile":         "agency_dashboard",
				"organization_level": 3,
			},
			setupMocks: func(ms *MockRoleManagementService) {
				expectedRole := createTestRole()
				ms.On("CreateRole", mock.Anything, mock.AnythingOfType("services.CreateRoleRequest")).Return(expectedRole, nil)
			},
			expectedStatus: http.StatusCreated,
			expectedFields: []string{"data", "success", "message"},
		},
		{
			name: "invalid_request_body",
			requestBody: map[string]interface{}{
				"name": "", // Empty name should fail validation
			},
			setupMocks: func(ms *MockRoleManagementService) {
				// Service will be called but should return validation error
				validationErr := domain.NewValidationError("name", "name is required")
				ms.On("CreateRole", mock.Anything, mock.AnythingOfType("services.CreateRoleRequest")).Return(nil, validationErr)
			},
			expectedStatus: http.StatusBadRequest,
			expectedFields: []string{"error", "code", "message"},
		},
		{
			name: "service_validation_error",
			requestBody: map[string]interface{}{
				"name":               "Test Role",
				"slug":               "test_role",
				"description":        "Test description",
				"category":           "invalid_category",
				"ui_profile":         "agency_dashboard",
				"organization_level": 3,
			},
			setupMocks: func(ms *MockRoleManagementService) {
				validationErr := domain.NewValidationError("category", "invalid role category")
				ms.On("CreateRole", mock.Anything, mock.AnythingOfType("services.CreateRoleRequest")).Return(nil, validationErr)
			},
			expectedStatus: http.StatusBadRequest,
			expectedFields: []string{"error", "code", "message"},
		},
		{
			name: "service_internal_error",
			requestBody: map[string]interface{}{
				"name":               "Test Role",
				"slug":               "test_role",
				"description":        "Test description",
				"category":           "agency", 
				"ui_profile":         "agency_dashboard",
				"organization_level": 3,
			},
			setupMocks: func(ms *MockRoleManagementService) {
				ms.On("CreateRole", mock.Anything, mock.AnythingOfType("services.CreateRoleRequest")).Return(nil, fmt.Errorf("database connection failed"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedFields: []string{"error"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			tt.setupMocks(mockService)
			c, w := setupTestContext("POST", "/api/v1/roles", tt.requestBody)

			// Execute
			handler.CreateRole(c)

			// Assert
			assert.Equal(t, tt.expectedStatus, w.Code)
			
			var response map[string]interface{}
			err := json.Unmarshal(w.Body.Bytes(), &response)
			require.NoError(t, err)
			
			for _, field := range tt.expectedFields {
				assert.Contains(t, response, field, "Response should contain field: %s", field)
			}

			// Verify mock expectations
			mockService.AssertExpectations(t)
			
			// Clear expectations for next test
			mockService.ExpectedCalls = nil
		})
	}
}

// Tests for UpdateRole endpoint
func TestRoleHandler_UpdateRole(t *testing.T) {
	handler, mockService := setupTestHandler()

	tests := []struct {
		name           string
		roleID         string
		requestBody    interface{}
		setupMocks     func(*MockRoleManagementService, domain.ID)
		expectedStatus int
		expectedFields []string
	}{
		{
			name:   "successful_role_update",
			roleID: domain.NewID().String(),
			requestBody: map[string]interface{}{
				"name":        "Updated Role",
				"description": "Updated description",
				"ui_profile":  "updated_dashboard",
			},
			setupMocks: func(ms *MockRoleManagementService, roleID domain.ID) {
				updatedRole := createTestRole()
				updatedRole.Name = "Updated Role"
				updatedRole.Description = "Updated description"
				ms.On("UpdateRole", mock.Anything, roleID, mock.AnythingOfType("services.UpdateRoleRequest")).Return(updatedRole, nil)
			},
			expectedStatus: http.StatusOK,
			expectedFields: []string{"data", "success", "message"},
		},
		{
			name:   "invalid_role_id",
			roleID: "invalid-id",
			requestBody: map[string]interface{}{
				"name": "Updated Role",
			},
			setupMocks: func(ms *MockRoleManagementService, roleID domain.ID) {
				// No mock setup needed - should fail before reaching service
			},
			expectedStatus: http.StatusBadRequest,
			expectedFields: []string{"error"},
		},
		{
			name:   "role_not_found",
			roleID: domain.NewID().String(),
			requestBody: map[string]interface{}{
				"name": "Updated Role",
			},
			setupMocks: func(ms *MockRoleManagementService, roleID domain.ID) {
				ms.On("UpdateRole", mock.Anything, roleID, mock.AnythingOfType("services.UpdateRoleRequest")).Return(nil, fmt.Errorf("role not found"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedFields: []string{"error"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			var roleID domain.ID
			if tt.roleID != "invalid-id" {
				roleID, _ = domain.ParseID(tt.roleID)
			}
			tt.setupMocks(mockService, roleID)
			
			c, w := setupTestContext("PUT", "/api/v1/roles/"+tt.roleID, tt.requestBody)
			c.AddParam("id", tt.roleID)

			// Execute
			handler.UpdateRole(c)

			// Assert
			assert.Equal(t, tt.expectedStatus, w.Code)
			
			var response map[string]interface{}
			err := json.Unmarshal(w.Body.Bytes(), &response)
			require.NoError(t, err)
			
			for _, field := range tt.expectedFields {
				assert.Contains(t, response, field, "Response should contain field: %s", field)
			}

			// Verify mock expectations
			mockService.AssertExpectations(t)
			
			// Clear expectations for next test
			mockService.ExpectedCalls = nil
		})
	}
}

// Tests for AssignRole endpoint
func TestRoleHandler_AssignRole(t *testing.T) {
	handler, mockService := setupTestHandler()

	tests := []struct {
		name           string
		requestBody    interface{}
		setupMocks     func(*MockRoleManagementService)
		expectedStatus int
		expectedFields []string
	}{
		{
			name: "successful_role_assignment",
			requestBody: map[string]interface{}{
				"user_id":        domain.NewID().String(),
				"role_id":        domain.NewID().String(),
				"set_as_primary": true,
			},
			setupMocks: func(ms *MockRoleManagementService) {
				ms.On("AssignRole", mock.Anything, mock.AnythingOfType("services.AssignRoleRequest")).Return(nil)
			},
			expectedStatus: http.StatusOK,
			expectedFields: []string{"message"},
		},
		{
			name: "invalid_request_format",
			requestBody: map[string]interface{}{
				"user_id": "invalid-id",
			},
			setupMocks: func(ms *MockRoleManagementService) {
				// No mock setup needed - should fail validation
			},
			expectedStatus: http.StatusBadRequest,
			expectedFields: []string{"error"},
		},
		{
			name: "service_validation_error",
			requestBody: map[string]interface{}{
				"user_id": domain.NewID().String(),
				"role_id": domain.NewID().String(),
			},
			setupMocks: func(ms *MockRoleManagementService) {
				validationErr := domain.NewValidationError("tenant_mismatch", "user and role must be in same tenant")
				ms.On("AssignRole", mock.Anything, mock.AnythingOfType("services.AssignRoleRequest")).Return(validationErr)
			},
			expectedStatus: http.StatusBadRequest,
			expectedFields: []string{"error", "message", "code"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			tt.setupMocks(mockService)
			c, w := setupTestContext("POST", "/api/v1/roles/assign", tt.requestBody)

			// Execute
			handler.AssignRole(c)

			// Assert
			assert.Equal(t, tt.expectedStatus, w.Code)
			
			var response map[string]interface{}
			err := json.Unmarshal(w.Body.Bytes(), &response)
			require.NoError(t, err)
			
			for _, field := range tt.expectedFields {
				assert.Contains(t, response, field, "Response should contain field: %s", field)
			}

			// Verify mock expectations
			mockService.AssertExpectations(t)
			
			// Clear expectations for next test
			mockService.ExpectedCalls = nil
		})
	}
}

// Tests for ListRoles endpoint
func TestRoleHandler_ListRoles(t *testing.T) {
	handler, mockService := setupTestHandler()

	tests := []struct {
		name           string
		queryParams    map[string]string
		setupMocks     func(*MockRoleManagementService)
		expectedStatus int
		expectedFields []string
	}{
		{
			name:        "successful_list_all_roles",
			queryParams: map[string]string{},
			setupMocks: func(ms *MockRoleManagementService) {
				roles := []*userDomain.Role{createTestRole()}
				ms.On("ListRoles", mock.Anything, mock.Anything, mock.Anything, "").Return(roles, nil)
				// Mock GetRoleUserCounts which is called in ListRoles handler
				ms.On("GetRoleUserCounts", mock.Anything, mock.Anything, mock.Anything).Return(map[domain.ID]int{}, nil)
				// Mock GetRolePermissionCounts which is also called in ListRoles handler
				ms.On("GetRolePermissionCounts", mock.Anything, mock.Anything).Return(map[domain.ID]int{}, nil)
			},
			expectedStatus: http.StatusOK,
			expectedFields: []string{"data", "success", "message"},
		},
		{
			name:        "successful_list_roles_by_category",
			queryParams: map[string]string{"category": "agency"},
			setupMocks: func(ms *MockRoleManagementService) {
				roles := []*userDomain.Role{createTestRole()}
				ms.On("ListRoles", mock.Anything, mock.Anything, mock.Anything, "agency").Return(roles, nil)
				// Mock GetRoleUserCounts which is called in ListRoles handler
				ms.On("GetRoleUserCounts", mock.Anything, mock.Anything, mock.Anything).Return(map[domain.ID]int{}, nil)
				// Mock GetRolePermissionCounts which is also called in ListRoles handler
				ms.On("GetRolePermissionCounts", mock.Anything, mock.Anything).Return(map[domain.ID]int{}, nil)
			},
			expectedStatus: http.StatusOK,
			expectedFields: []string{"data", "success", "message"},
		},
		{
			name:        "service_error",
			queryParams: map[string]string{},
			setupMocks: func(ms *MockRoleManagementService) {
				ms.On("ListRoles", mock.Anything, mock.Anything, mock.Anything, "").Return(nil, fmt.Errorf("database connection failed"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedFields: []string{"error"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			tt.setupMocks(mockService)
			c, w := setupTestContext("GET", "/api/v1/roles", nil)
			
			// Add query parameters
			for key, value := range tt.queryParams {
				c.Request.URL.RawQuery += fmt.Sprintf("%s=%s&", key, value)
			}

			// Execute
			handler.ListRoles(c)

			// Assert
			assert.Equal(t, tt.expectedStatus, w.Code)
			
			var response map[string]interface{}
			err := json.Unmarshal(w.Body.Bytes(), &response)
			require.NoError(t, err)
			
			for _, field := range tt.expectedFields {
				assert.Contains(t, response, field, "Response should contain field: %s", field)
			}

			// Verify mock expectations
			mockService.AssertExpectations(t)
			
			// Clear expectations for next test
			mockService.ExpectedCalls = nil
		})
	}
}

// Tests for GetUserEffectivePermissions endpoint
func TestRoleHandler_GetUserEffectivePermissions(t *testing.T) {
	handler, mockService := setupTestHandler()

	tests := []struct {
		name           string
		userID         string
		setupMocks     func(*MockRoleManagementService, domain.ID)
		expectedStatus int
		expectedFields []string
	}{
		{
			name:   "successful_get_permissions",
			userID: domain.NewID().String(),
			setupMocks: func(ms *MockRoleManagementService, userID domain.ID) {
				permissions := []string{"users.read", "properties.create"}
				ms.On("GetUserEffectivePermissions", mock.Anything, userID).Return(permissions, nil)
			},
			expectedStatus: http.StatusOK,
			expectedFields: []string{"data", "success", "message"},
		},
		{
			name:   "invalid_user_id",
			userID: "invalid-id",
			setupMocks: func(ms *MockRoleManagementService, userID domain.ID) {
				// No mock setup needed - should fail before reaching service
			},
			expectedStatus: http.StatusBadRequest,
			expectedFields: []string{"error"},
		},
		{
			name:   "user_not_found",
			userID: domain.NewID().String(),
			setupMocks: func(ms *MockRoleManagementService, userID domain.ID) {
				ms.On("GetUserEffectivePermissions", mock.Anything, userID).Return(nil, fmt.Errorf("user not found"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedFields: []string{"error"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			var userID domain.ID
			if tt.userID != "invalid-id" {
				userID, _ = domain.ParseID(tt.userID)
			}
			tt.setupMocks(mockService, userID)
			
			c, w := setupTestContext("GET", "/api/v1/users/"+tt.userID+"/permissions", nil)
			c.AddParam("user_id", tt.userID)

			// Execute
			handler.GetUserEffectivePermissions(c)

			// Assert
			assert.Equal(t, tt.expectedStatus, w.Code)
			
			var response map[string]interface{}
			err := json.Unmarshal(w.Body.Bytes(), &response)
			require.NoError(t, err)
			
			for _, field := range tt.expectedFields {
				assert.Contains(t, response, field, "Response should contain field: %s", field)
			}

			// Verify mock expectations
			mockService.AssertExpectations(t)
			
			// Clear expectations for next test
			mockService.ExpectedCalls = nil
		})
	}
}

// Tests for authentication/authorization scenarios
func TestRoleHandler_AuthenticationErrors(t *testing.T) {
	handler, _ := setupTestHandler()

	t.Run("missing_tenant_id_on_create_role", func(t *testing.T) {
		// Setup context without tenant_id
		gin.SetMode(gin.TestMode)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		
		jsonBody, _ := json.Marshal(map[string]interface{}{
			"name": "Test Role",
			"slug": "test_role",
			"category": "agency",
			"ui_profile": "agency_dashboard",
			"organization_level": 3,
		})
		c.Request = httptest.NewRequest("POST", "/api/v1/roles", bytes.NewBuffer(jsonBody))
		c.Request.Header.Set("Content-Type", "application/json")
		
		// Only set user_id, not tenant_id
		c.Set("user_id", domain.NewID())

		// Execute
		handler.CreateRole(c)

		// Assert
		assert.Equal(t, http.StatusUnauthorized, w.Code)
		
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		
		assert.Contains(t, response["error"], "Unauthorized")
	})

	t.Run("missing_user_id_on_create_role", func(t *testing.T) {
		// Setup context without user_id
		gin.SetMode(gin.TestMode)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		
		jsonBody, _ := json.Marshal(map[string]interface{}{
			"name": "Test Role",
			"slug": "test_role",
			"category": "agency",
			"ui_profile": "agency_dashboard",
			"organization_level": 3,
		})
		c.Request = httptest.NewRequest("POST", "/api/v1/roles", bytes.NewBuffer(jsonBody))
		c.Request.Header.Set("Content-Type", "application/json")
		
		// Only set tenant_id, not user_id
		c.Set("tenant_id", domain.NewID())

		// Execute
		handler.CreateRole(c)

		// Assert
		assert.Equal(t, http.StatusUnauthorized, w.Code)
		
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		
		assert.Contains(t, response["error"], "Unauthorized")
	})
}

// Tests for GetRoleUsers endpoint
func TestRoleHandler_GetRoleUsers(t *testing.T) {
	handler, mockService := setupTestHandler()

	tests := []struct {
		name           string
		roleID         string
		setupMocks     func(*MockRoleManagementService, domain.ID)
		expectedStatus int
		expectedFields []string
	}{
		{
			name:   "successful_get_role_users",
			roleID: domain.NewID().String(),
			setupMocks: func(ms *MockRoleManagementService, roleID domain.ID) {
				testUser := &userDomain.User{
					FirstName: "John",
					LastName:  "Doe",
					Status:    userDomain.UserStatusActive,
				}
				testUser.AggregateRoot.Entity.ID = domain.NewID()
				email, _ := domain.NewEmail("user@example.com")
				testUser.Email = email
				users := []*userDomain.User{testUser}
				ms.On("GetRoleUsers", mock.Anything, mock.Anything, roleID).Return(users, nil)
			},
			expectedStatus: http.StatusOK,
			expectedFields: []string{"success", "message", "data"},
		},
		{
			name:   "successful_get_role_users_empty",
			roleID: domain.NewID().String(),
			setupMocks: func(ms *MockRoleManagementService, roleID domain.ID) {
				users := []*userDomain.User{}
				ms.On("GetRoleUsers", mock.Anything, mock.Anything, roleID).Return(users, nil)
			},
			expectedStatus: http.StatusOK,
			expectedFields: []string{"success", "message", "data"},
		},
		{
			name:   "invalid_role_id",
			roleID: "invalid-id",
			setupMocks: func(ms *MockRoleManagementService, roleID domain.ID) {
				// No mock setup needed - should fail before reaching service
			},
			expectedStatus: http.StatusBadRequest,
			expectedFields: []string{"error"},
		},
		{
			name:   "role_not_found",
			roleID: domain.NewID().String(),
			setupMocks: func(ms *MockRoleManagementService, roleID domain.ID) {
				notFoundErr := &domain.NotFoundError{Resource: "role", ID: roleID.String()}
				ms.On("GetRoleUsers", mock.Anything, mock.Anything, roleID).Return(nil, notFoundErr)
			},
			expectedStatus: http.StatusNotFound,
			expectedFields: []string{"error"},
		},
		{
			name:   "service_error",
			roleID: domain.NewID().String(),
			setupMocks: func(ms *MockRoleManagementService, roleID domain.ID) {
				ms.On("GetRoleUsers", mock.Anything, mock.Anything, roleID).Return(nil, fmt.Errorf("database error"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedFields: []string{"error"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			var roleID domain.ID
			if tt.roleID != "invalid-id" {
				roleID, _ = domain.ParseID(tt.roleID)
			}
			tt.setupMocks(mockService, roleID)

			c, w := setupTestContext("GET", "/api/v1/roles/"+tt.roleID+"/users", nil)
			c.AddParam("id", tt.roleID)

			// Execute
			handler.GetRoleUsers(c)

			// Assert
			assert.Equal(t, tt.expectedStatus, w.Code)

			var response map[string]interface{}
			err := json.Unmarshal(w.Body.Bytes(), &response)
			require.NoError(t, err)

			for _, field := range tt.expectedFields {
				assert.Contains(t, response, field, "Response should contain field: %s", field)
			}

			// Verify mock expectations
			mockService.AssertExpectations(t)

			// Clear expectations for next test
			mockService.ExpectedCalls = nil
		})
	}
}

// Tests for GetRolePermissions endpoint
func TestRoleHandler_GetRolePermissions(t *testing.T) {
	handler, mockService := setupTestHandler()

	tests := []struct {
		name           string
		roleID         string
		setupMocks     func(*MockRoleManagementService, domain.ID)
		expectedStatus int
		expectedFields []string
	}{
		{
			name:   "successful_get_role_permissions",
			roleID: domain.NewID().String(),
			setupMocks: func(ms *MockRoleManagementService, roleID domain.ID) {
				perm1 := userDomain.Permission{
					Name:        "Create Users",
					Slug:        "users:create",
					Description: "Permission to create new users",
				}
				perm1.Entity.ID = domain.NewID()
				perm2 := userDomain.Permission{
					Name:        "Read Users",
					Slug:        "users:read",
					Description: "Permission to read users",
				}
				perm2.Entity.ID = domain.NewID()
				permissions := []userDomain.Permission{perm1, perm2}
				ms.On("GetRolePermissions", mock.Anything, mock.Anything, roleID).Return(permissions, nil)
			},
			expectedStatus: http.StatusOK,
			expectedFields: []string{"success", "message", "data"},
		},
		{
			name:   "successful_get_role_permissions_empty",
			roleID: domain.NewID().String(),
			setupMocks: func(ms *MockRoleManagementService, roleID domain.ID) {
				permissions := []userDomain.Permission{}
				ms.On("GetRolePermissions", mock.Anything, mock.Anything, roleID).Return(permissions, nil)
			},
			expectedStatus: http.StatusOK,
			expectedFields: []string{"success", "message", "data"},
		},
		{
			name:   "invalid_role_id",
			roleID: "invalid-id",
			setupMocks: func(ms *MockRoleManagementService, roleID domain.ID) {
				// No mock setup needed - should fail before reaching service
			},
			expectedStatus: http.StatusBadRequest,
			expectedFields: []string{"error"},
		},
		{
			name:   "role_not_found",
			roleID: domain.NewID().String(),
			setupMocks: func(ms *MockRoleManagementService, roleID domain.ID) {
				notFoundErr := &domain.NotFoundError{Resource: "role", ID: roleID.String()}
				ms.On("GetRolePermissions", mock.Anything, mock.Anything, roleID).Return(nil, notFoundErr)
			},
			expectedStatus: http.StatusNotFound,
			expectedFields: []string{"error"},
		},
		{
			name:   "service_error",
			roleID: domain.NewID().String(),
			setupMocks: func(ms *MockRoleManagementService, roleID domain.ID) {
				ms.On("GetRolePermissions", mock.Anything, mock.Anything, roleID).Return(nil, fmt.Errorf("database error"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedFields: []string{"error"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			var roleID domain.ID
			if tt.roleID != "invalid-id" {
				roleID, _ = domain.ParseID(tt.roleID)
			}
			tt.setupMocks(mockService, roleID)

			c, w := setupTestContext("GET", "/api/v1/roles/"+tt.roleID+"/permissions", nil)
			c.AddParam("id", tt.roleID)

			// Execute
			handler.GetRolePermissions(c)

			// Assert
			assert.Equal(t, tt.expectedStatus, w.Code)

			var response map[string]interface{}
			err := json.Unmarshal(w.Body.Bytes(), &response)
			require.NoError(t, err)

			for _, field := range tt.expectedFields {
				assert.Contains(t, response, field, "Response should contain field: %s", field)
			}

			// Verify mock expectations
			mockService.AssertExpectations(t)

			// Clear expectations for next test
			mockService.ExpectedCalls = nil
		})
	}
}