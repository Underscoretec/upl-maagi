//go:build integration

package integration_tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	authServices "maagi/internal/modules/auth/application/services"
	authRepos "maagi/internal/modules/auth/infrastructure/repositories"
	"maagi/internal/modules/auth/interfaces/http/handlers"
	userDomain "maagi/internal/modules/user/domain"
	userRepos "maagi/internal/modules/user/infrastructure/repositories"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/logger"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"go.uber.org/zap"
)

// Helper function for tests
func mustParseID(s string) domain.ID {
	id, err := domain.ParseID(s)
	if err != nil {
		panic(err)
	}
	return id
}

func mustParseEmail(s string) domain.Email {
	email, err := domain.NewEmail(s)
	if err != nil {
		panic(err)
	}
	return email
}

// MockEventBus is a mock implementation of EventBus for testing
type MockEventBus struct{}

func (m *MockEventBus) Publish(ctx context.Context, event domain.DomainEvent) error {
	// No-op for tests
	return nil
}

func (m *MockEventBus) Subscribe(eventType string, handler domain.EventHandler) error {
	// No-op for tests
	return nil
}

func (m *MockEventBus) Close() error {
	// No-op for tests
	return nil
}

// RegistrationIntegrationTestSuite tests the complete registration flow
type RegistrationIntegrationTestSuite struct {
	authRepos.AuthIntegrationTestSuite
	server      *gin.Engine
	authService *authServices.AuthService
	zapLogger   *zap.Logger
}

func (suite *RegistrationIntegrationTestSuite) SetupSuite() {
	t := suite.T()
	suite.AuthIntegrationTestSuite.SetupSuite(t)

	// Create a zap logger for tests
	suite.zapLogger, _ = zap.NewDevelopment()

	gin.SetMode(gin.TestMode)
}

func (suite *RegistrationIntegrationTestSuite) SetupTest() {
	t := suite.T()
	suite.AuthIntegrationTestSuite.SetupTest(t)

	// Create real repositories using TestContainer database
	userRepo := userRepos.NewSuperUserRepository(suite.SuperPool)
	roleRepo := userRepos.NewSuperRoleRepository(suite.SuperPool)
	sessionRepo := authRepos.NewSessionRepository(suite.SuperPool)

	// Create logger adapter
	loggerAdapter := logger.NewZapLoggerAdapter(suite.zapLogger)

	// Create auth service with real repositories and mock event bus
	suite.authService = authServices.NewAuthService(
		userRepo,
		roleRepo,
		sessionRepo,
		nil, // tenantRepo - not needed for registration tests
		"test-jwt-secret",
		time.Hour*24,
		&MockEventBus{}, // Mock event bus for integration tests
		loggerAdapter,
		nil, // registrationTxWriter nil → fallback path (direct create + mock event bus)
	)

	// Create handlers with nil userProvisioningService (not needed for this test)
	authHandler := handlers.NewAuthHandler(suite.authService, nil)

	// Setup server
	suite.server = gin.New()

	// Setup auth routes manually
	authGroup := suite.server.Group("/api/v1/auth")
	{
		authGroup.POST("/register", authHandler.Register)
	}
}

func (suite *RegistrationIntegrationTestSuite) TearDownSuite() {
	t := suite.T()
	suite.AuthIntegrationTestSuite.TearDownSuite(t)
}

func (suite *RegistrationIntegrationTestSuite) TestSuccessfulUserRegistration() {
	// Test data
	tenantID := mustParseID("550e8400-e29b-41d4-a716-446655440001")

	registrationRequest := authServices.RegisterUserRequest{
		Email:           "newuser@example.com",
		Password:        "securepassword123",
		FirstName:       "Jane",
		LastName:        "Doe",
		TenantID:        tenantID,
		Phone:           "+1234567890",
		InitialRoleSlug: "property_owner",
		RoleNames:       []string{"Property Owner"},
	}

	// Create a role first so the registration can find it
	role, err := userDomain.NewRole("Property Owner", "Property Owner Description", tenantID)
	assert.NoError(suite.T(), err)
	// Set the slug to match what we're requesting
	role.Slug = "property_owner"

	roleRepo := userRepos.NewSuperRoleRepository(suite.SuperPool)
	err = roleRepo.Create(suite.Ctx, role)
	assert.NoError(suite.T(), err)

	// Make request
	body, err := json.Marshal(registrationRequest)
	assert.NoError(suite.T(), err)

	req, err := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(body))
	assert.NoError(suite.T(), err)
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.server.ServeHTTP(w, req)

	// Assertions
	assert.Equal(suite.T(), http.StatusCreated, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)

	assert.Equal(suite.T(), true, response["success"])
	assert.Contains(suite.T(), response["message"], "User registered successfully")
	assert.Contains(suite.T(), response, "data")

	data, ok := response["data"].(map[string]interface{})
	assert.True(suite.T(), ok)

	assert.Equal(suite.T(), "newuser@example.com", data["email"])
	assert.Equal(suite.T(), "Jane", data["first_name"])
	assert.Equal(suite.T(), "Doe", data["last_name"])
	assert.Equal(suite.T(), tenantID.String(), data["tenant_id"])
	assert.NotContains(suite.T(), data, "password") // Ensure password is not returned
	assert.NotNil(suite.T(), data["user_id"]) // Should have user_id instead of id
}

func (suite *RegistrationIntegrationTestSuite) TestRegistrationWithExistingUser() {
	tenantID := mustParseID("550e8400-e29b-41d4-a716-446655440001")
	email := mustParseEmail("existing@example.com")

	// Create existing user first
	existingUser, err := userDomain.NewUser(
		email,
		"password123",
		"John",
		"Doe",
		tenantID,
	)
	assert.NoError(suite.T(), err)

	userRepo := userRepos.NewSuperUserRepository(suite.SuperPool)
	err = userRepo.Create(suite.Ctx, existingUser)
	assert.NoError(suite.T(), err)

	registrationRequest := authServices.RegisterUserRequest{
		Email:           "existing@example.com",
		Password:        "password123",
		FirstName:       "John",
		LastName:        "Doe",
		TenantID:        tenantID,
		InitialRoleSlug: "property_owner",
	}

	// Make request
	body, err := json.Marshal(registrationRequest)
	assert.NoError(suite.T(), err)

	req, err := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(body))
	assert.NoError(suite.T(), err)
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.server.ServeHTTP(w, req)

	// Assertions
	assert.Equal(suite.T(), http.StatusConflict, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)

	// Error response format: {"error": "...", "message": "...", "details": "..."}
	assert.NotEmpty(suite.T(), response["error"])
	assert.Contains(suite.T(), response["message"], "User already exists with this email")
}

func (suite *RegistrationIntegrationTestSuite) TestRegistrationValidationErrors() {
	testCases := []struct {
		name            string
		request         authServices.RegisterUserRequest
		expectedStatus  int
		expectedMessage string
	}{
		{
			name: "missing email",
			request: authServices.RegisterUserRequest{
				Password:        "password123",
				FirstName:       "John",
				LastName:        "Doe",
				TenantID:        mustParseID("550e8400-e29b-41d4-a716-446655440001"),
				InitialRoleSlug: "property_owner",
			},
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: "Email is required",
		},
		{
			name: "missing password",
			request: authServices.RegisterUserRequest{
				Email:           "test@example.com",
				FirstName:       "John",
				LastName:        "Doe",
				TenantID:        mustParseID("550e8400-e29b-41d4-a716-446655440001"),
				InitialRoleSlug: "property_owner",
			},
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: "Password is required",
		},
		{
			name: "password too short",
			request: authServices.RegisterUserRequest{
				Email:           "test@example.com",
				Password:        "short",
				FirstName:       "John",
				LastName:        "Doe",
				TenantID:        mustParseID("550e8400-e29b-41d4-a716-446655440001"),
				InitialRoleSlug: "property_owner",
			},
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: "Password must be at least 8 characters long",
		},
		{
			name: "missing first name",
			request: authServices.RegisterUserRequest{
				Email:           "test@example.com",
				Password:        "password123",
				LastName:        "Doe",
				TenantID:        mustParseID("550e8400-e29b-41d4-a716-446655440001"),
				InitialRoleSlug: "property_owner",
			},
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: "First name is required",
		},
		{
			name: "missing last name",
			request: authServices.RegisterUserRequest{
				Email:           "test@example.com",
				Password:        "password123",
				FirstName:       "John",
				TenantID:        mustParseID("550e8400-e29b-41d4-a716-446655440001"),
				InitialRoleSlug: "property_owner",
			},
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: "Last name is required",
		},
	}

	for _, tc := range testCases {
		suite.Run(tc.name, func() {
			body, err := json.Marshal(tc.request)
			assert.NoError(suite.T(), err)

			req, err := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(body))
			assert.NoError(suite.T(), err)
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			suite.server.ServeHTTP(w, req)

			assert.Equal(suite.T(), tc.expectedStatus, w.Code)

			var response map[string]interface{}
			err = json.Unmarshal(w.Body.Bytes(), &response)
			assert.NoError(suite.T(), err)

			// Error response format: {"error": "...", "message": "...", "details": "..."}
			assert.NotEmpty(suite.T(), response["error"])
			// Message might be in "message" or "details" field
			message := ""
			if msg, ok := response["message"].(string); ok {
				message = msg
			}
			if details, ok := response["details"].(string); ok {
				message += " " + details
			}
			assert.Contains(suite.T(), message, tc.expectedMessage)
		})
	}
}

func (suite *RegistrationIntegrationTestSuite) TestRegistrationWithInvalidJSON() {
	req, err := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer([]byte("invalid json")))
	assert.NoError(suite.T(), err)
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.server.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusBadRequest, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)

	// Error response format: {"error": "...", "message": "...", "details": "..."}
	assert.NotEmpty(suite.T(), response["error"])
	assert.Contains(suite.T(), response["message"], "Invalid request payload")
}

// Run the test suite
func TestRegistrationIntegrationTestSuite(t *testing.T) {
	suite.Run(t, new(RegistrationIntegrationTestSuite))
}