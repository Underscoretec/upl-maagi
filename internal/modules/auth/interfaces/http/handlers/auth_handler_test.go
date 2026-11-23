package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"maagi/internal/modules/auth/application/services"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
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

// MockAuthService mocks the AuthService
type MockAuthService struct {
	mock.Mock
}

func (m *MockAuthService) Login(ctx context.Context, req services.LoginRequest) (*services.AuthResponse, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*services.AuthResponse), args.Error(1)
}

func (m *MockAuthService) RegisterUser(ctx context.Context, req services.RegisterUserRequest) (*userDomain.User, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.User), args.Error(1)
}

func (m *MockAuthService) RefreshToken(ctx context.Context, refreshToken string) (*services.AuthResponse, error) {
	args := m.Called(ctx, refreshToken)
	return args.Get(0).(*services.AuthResponse), args.Error(1)
}

func (m *MockAuthService) Logout(ctx context.Context, refreshToken string) error {
	args := m.Called(ctx, refreshToken)
	return args.Error(0)
}

func (m *MockAuthService) ValidateToken(tokenString string) (*services.JWTClaims, error) {
	args := m.Called(tokenString)
	return args.Get(0).(*services.JWTClaims), args.Error(1)
}

func (m *MockAuthService) GetUserProfile(ctx context.Context, userID domain.ID) (*userDomain.User, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.User), args.Error(1)
}

func (m *MockAuthService) UpdateUserProfile(ctx context.Context, userID domain.ID, updates map[string]interface{}) (*userDomain.User, error) {
	args := m.Called(ctx, userID, updates)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.User), args.Error(1)
}

// AuthServiceInterface for the handler
type AuthServiceInterface interface {
	RegisterUser(ctx context.Context, req services.RegisterUserRequest) (*userDomain.User, error)
}

func TestAuthHandler_Register(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name               string
		requestBody        interface{}
		mockSetup         func(*MockAuthService)
		expectedStatus    int
		expectedMessage   string
		shouldContainData bool
	}{
		{
			name: "successful registration",
			requestBody: services.RegisterUserRequest{
				Email:           "test@example.com",
				Password:        "password123",
				FirstName:       "John",
				LastName:        "Doe",
				InitialRoleSlug: "property_owner",
				TenantID:        mustParseID("550e8400-e29b-41d4-a716-446655440001"),
				RoleNames:       []string{"Property Owner"},
			},
			mockSetup: func(mockService *MockAuthService) {
				mockUser := &userDomain.User{
					Email:     mustParseEmail("test@example.com"),
					FirstName: "John",
					LastName:  "Doe",
					Status:    userDomain.UserStatusActive,
				}
				mockUser.ID = mustParseID("550e8400-e29b-41d4-a716-446655440100")
				mockUser.TenantID = mustParseID("550e8400-e29b-41d4-a716-446655440001")
				mockUser.CreatedAt = time.Now()

				mockService.On("RegisterUser", mock.Anything, mock.MatchedBy(func(req services.RegisterUserRequest) bool {
					return req.Email == "test@example.com" &&
						req.FirstName == "John" &&
						req.LastName == "Doe"
				})).Return(mockUser, nil)
			},
			expectedStatus:    http.StatusCreated,
			expectedMessage:   "User registered successfully",
			shouldContainData: true,
		},
		{
			name: "missing email",
			requestBody: services.RegisterUserRequest{
				Password:        "password123",
				FirstName:       "John",
				LastName:        "Doe",
				InitialRoleSlug: "property_owner",
				TenantID:        mustParseID("550e8400-e29b-41d4-a716-446655440001"),
			},
			mockSetup: func(mockService *MockAuthService) {
				// No mock setup needed as validation fails before service call
			},
			expectedStatus:    http.StatusBadRequest,
			expectedMessage:   "Email is required",
			shouldContainData: false,
		},
		{
			name: "user already exists",
			requestBody: services.RegisterUserRequest{
				Email:           "existing@example.com",
				Password:        "password123",
				FirstName:       "John",
				LastName:        "Doe",
				InitialRoleSlug: "property_owner",
				TenantID:        mustParseID("550e8400-e29b-41d4-a716-446655440001"),
			},
			mockSetup: func(mockService *MockAuthService) {
				mockService.On("RegisterUser", mock.Anything, mock.MatchedBy(func(req services.RegisterUserRequest) bool {
					return req.Email == "existing@example.com"
				})).Return(nil, services.ErrUserAlreadyExists)
			},
			expectedStatus:    http.StatusConflict,
			expectedMessage:   "User already exists with this email",
			shouldContainData: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			mockService := new(MockAuthService)
			tt.mockSetup(mockService)

			// Create handler with mock service
			handler := &AuthHandler{
				authService: mockService,
			}

			// Create request
			var body []byte
			var err error
			if str, ok := tt.requestBody.(string); ok {
				body = []byte(str)
			} else {
				body, err = json.Marshal(tt.requestBody)
				assert.NoError(t, err)
			}

			req, err := http.NewRequest("POST", "/auth/register", bytes.NewBuffer(body))
			assert.NoError(t, err)
			req.Header.Set("Content-Type", "application/json")

			// Create response recorder
			w := httptest.NewRecorder()

			// Create gin context
			router := gin.New()
			router.POST("/auth/register", handler.Register)
			router.ServeHTTP(w, req)

			// Assertions
			assert.Equal(t, tt.expectedStatus, w.Code)

			var response map[string]interface{}
			err = json.Unmarshal(w.Body.Bytes(), &response)
			assert.NoError(t, err)

			assert.Contains(t, response["message"], tt.expectedMessage)

			if tt.shouldContainData {
				assert.Contains(t, response, "data")
				data, ok := response["data"].(map[string]interface{})
				assert.True(t, ok)
				assert.Contains(t, data, "user_id")
				assert.Contains(t, data, "email")
				// Ensure password is not included
				assert.NotContains(t, data, "password")
			}
		})
	}
}

// MockUserProvisioningService mocks the UserProvisioningService
type MockUserProvisioningService struct {
	mock.Mock
}

func (m *MockUserProvisioningService) ActivateUser(ctx context.Context, email, activationCode, password string) (*userDomain.User, error) {
	args := m.Called(ctx, email, activationCode, password)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.User), args.Error(1)
}

func (m *MockUserProvisioningService) ResendActivationCodeByEmail(ctx context.Context, email string) error {
	args := m.Called(ctx, email)
	return args.Error(0)
}

func TestAuthHandler_ActivateUser(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name            string
		requestBody     interface{}
		mockSetup       func(*MockAuthService, *MockUserProvisioningService)
		expectedStatus  int
		expectedMessage string
		shouldContainData bool
	}{
		{
			name: "successful activation",
			requestBody: map[string]interface{}{
				"email":           "test@example.com",
				"activation_code": "ABCD1234",
				"password":        "password123",
			},
			mockSetup: func(authService *MockAuthService, provisioningService *MockUserProvisioningService) {
				// Create activated user
				email := mustParseEmail("test@example.com")
				tenantID := domain.NewID()
				user, _ := userDomain.NewUser(email, "password123", "John", "Doe", tenantID)
				user.Status = userDomain.UserStatusActive
				now := time.Now()
				user.EmailVerifiedAt = &now

				provisioningService.On("ActivateUser", mock.Anything, "test@example.com", "ABCD1234", "password123").Return(user, nil)
			},
			expectedStatus:    http.StatusOK,
			expectedMessage:   "Account activated successfully",
			shouldContainData: true,
		},
		{
			name: "successful activation with formatted code",
			requestBody: map[string]interface{}{
				"email":           "test@example.com",
				"activation_code": "ABCD-1234",
				"password":        "password123",
			},
			mockSetup: func(authService *MockAuthService, provisioningService *MockUserProvisioningService) {
				email := mustParseEmail("test@example.com")
				tenantID := domain.NewID()
				user, _ := userDomain.NewUser(email, "password123", "John", "Doe", tenantID)
				user.Status = userDomain.UserStatusActive
				now := time.Now()
				user.EmailVerifiedAt = &now

				// Should receive cleaned code without dash
				provisioningService.On("ActivateUser", mock.Anything, "test@example.com", "ABCD1234", "password123").Return(user, nil)
			},
			expectedStatus:    http.StatusOK,
			expectedMessage:   "Account activated successfully",
			shouldContainData: true,
		},
		{
			name:            "missing email",
			requestBody:     map[string]interface{}{
				"activation_code": "ABCD1234",
				"password":        "password123",
			},
			mockSetup:       func(authService *MockAuthService, provisioningService *MockUserProvisioningService) {},
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: "Invalid request payload",
		},
		{
			name: "empty email",
			requestBody: map[string]interface{}{
				"email":           "",
				"activation_code": "ABCD1234",
				"password":        "password123",
			},
			mockSetup:       func(authService *MockAuthService, provisioningService *MockUserProvisioningService) {},
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: "Invalid request payload", // Gin binding validation catches empty required fields
		},
		{
			name: "empty activation code",
			requestBody: map[string]interface{}{
				"email":           "test@example.com",
				"activation_code": "",
				"password":        "password123",
			},
			mockSetup:       func(authService *MockAuthService, provisioningService *MockUserProvisioningService) {},
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: "Invalid request payload", // Gin binding validation catches empty required fields
		},
		{
			name: "empty password",
			requestBody: map[string]interface{}{
				"email":           "test@example.com",
				"activation_code": "ABCD1234",
				"password":        "",
			},
			mockSetup:       func(authService *MockAuthService, provisioningService *MockUserProvisioningService) {},
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: "Invalid request payload", // Gin binding validation catches empty required fields
		},
		{
			name: "password too short",
			requestBody: map[string]interface{}{
				"email":           "test@example.com",
				"activation_code": "ABCD1234",
				"password":        "123",
			},
			mockSetup:       func(authService *MockAuthService, provisioningService *MockUserProvisioningService) {},
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: "Password must be at least 6 characters long",
		},
		{
			name: "invalid activation code",
			requestBody: map[string]interface{}{
				"email":           "test@example.com",
				"activation_code": "INVALID8",
				"password":        "password123",
			},
			mockSetup: func(authService *MockAuthService, provisioningService *MockUserProvisioningService) {
				validationErr := domain.NewValidationError("activation_code", "invalid activation code")
				provisioningService.On("ActivateUser", mock.Anything, "test@example.com", "INVALID8", "password123").Return(nil, validationErr)
			},
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: "invalid activation code",
		},
		{
			name: "activation code expired",
			requestBody: map[string]interface{}{
				"email":           "test@example.com",
				"activation_code": "EXPIRED8",
				"password":        "password123",
			},
			mockSetup: func(authService *MockAuthService, provisioningService *MockUserProvisioningService) {
				validationErr := domain.NewValidationError("activation_code", "activation code has expired")
				provisioningService.On("ActivateUser", mock.Anything, "test@example.com", "EXPIRED8", "password123").Return(nil, validationErr)
			},
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: "activation code has expired",
		},
		{
			name: "internal server error",
			requestBody: map[string]interface{}{
				"email":           "test@example.com",
				"activation_code": "ABCD1234",
				"password":        "password123",
			},
			mockSetup: func(authService *MockAuthService, provisioningService *MockUserProvisioningService) {
				provisioningService.On("ActivateUser", mock.Anything, "test@example.com", "ABCD1234", "password123").Return(nil, assert.AnError)
			},
			expectedStatus:  http.StatusInternalServerError,
			expectedMessage: "Failed to activate user account",
		},
		{
			name:            "invalid JSON",
			requestBody:     "invalid json",
			mockSetup:       func(authService *MockAuthService, provisioningService *MockUserProvisioningService) {},
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: "Invalid request payload",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			authService := &MockAuthService{}
			provisioningService := &MockUserProvisioningService{}
			handler := NewAuthHandler(authService, provisioningService)

			tt.mockSetup(authService, provisioningService)

			// Prepare request
			var reqBody []byte
			var err error
			if str, ok := tt.requestBody.(string); ok {
				reqBody = []byte(str)
			} else {
				reqBody, err = json.Marshal(tt.requestBody)
				assert.NoError(t, err)
			}

			req, _ := http.NewRequest("POST", "/auth/activate", bytes.NewBuffer(reqBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			// Create gin context
			router := gin.New()
			router.POST("/auth/activate", handler.ActivateUser)
			router.ServeHTTP(w, req)

			// Assertions
			assert.Equal(t, tt.expectedStatus, w.Code)

			var response map[string]interface{}
			err = json.Unmarshal(w.Body.Bytes(), &response)
			assert.NoError(t, err)

			assert.Contains(t, response["message"], tt.expectedMessage)

			if tt.shouldContainData {
				assert.Contains(t, response, "data")
				data, ok := response["data"].(map[string]interface{})
				assert.True(t, ok)
				assert.Contains(t, data, "user_id")
				assert.Contains(t, data, "email")
				assert.Contains(t, data, "first_name")
				assert.Contains(t, data, "last_name")
				assert.Contains(t, data, "tenant_id")
				assert.Contains(t, data, "status")
				assert.Contains(t, data, "activated_at")
				// Ensure password is not included
				assert.NotContains(t, data, "password")
			}

			// Verify mocks
			authService.AssertExpectations(t)
			provisioningService.AssertExpectations(t)
		})
	}
}

func TestAuthHandler_ResendActivationCode(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name            string
		requestBody     interface{}
		mockSetup       func(*MockAuthService, *MockUserProvisioningService)
		expectedStatus  int
		expectedMessage string
	}{
		{
			name: "successful resend",
			requestBody: map[string]interface{}{
				"email": "test@example.com",
			},
			mockSetup: func(authService *MockAuthService, provisioningService *MockUserProvisioningService) {
				// Note: The current implementation generates a new tenant ID for each request
				// In production, this should be resolved from context, subdomain, or other means
				provisioningService.On("ResendActivationCodeByEmail", mock.Anything, "test@example.com").Return(nil)
			},
			expectedStatus:  http.StatusOK,
			expectedMessage: "Activation code sent successfully",
		},
		{
			name:            "missing email",
			requestBody:     map[string]interface{}{},
			mockSetup:       func(authService *MockAuthService, provisioningService *MockUserProvisioningService) {},
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: "Invalid request payload",
		},
		{
			name: "empty email",
			requestBody: map[string]interface{}{
				"email": "",
			},
			mockSetup:       func(authService *MockAuthService, provisioningService *MockUserProvisioningService) {},
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: "Invalid request payload", // Gin binding validation catches empty required fields
		},
		{
			name: "invalid email format",
			requestBody: map[string]interface{}{
				"email": "invalid-email",
			},
			mockSetup:       func(authService *MockAuthService, provisioningService *MockUserProvisioningService) {},
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: "Invalid email format",
		},
		{
			name: "user not found",
			requestBody: map[string]interface{}{
				"email": "notfound@example.com",
			},
			mockSetup: func(authService *MockAuthService, provisioningService *MockUserProvisioningService) {
				validationErr := domain.NewValidationError("user", "user not found")
				provisioningService.On("ResendActivationCodeByEmail", mock.Anything, "notfound@example.com").Return(validationErr)
			},
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: "user not found",
		},
		{
			name: "user not in pending status",
			requestBody: map[string]interface{}{
				"email": "active@example.com",
			},
			mockSetup: func(authService *MockAuthService, provisioningService *MockUserProvisioningService) {
				validationErr := domain.NewValidationError("user", "user is not in pending status")
				provisioningService.On("ResendActivationCodeByEmail", mock.Anything, "active@example.com").Return(validationErr)
			},
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: "user is not in pending status",
		},
		{
			name: "internal server error",
			requestBody: map[string]interface{}{
				"email": "error@example.com",
			},
			mockSetup: func(authService *MockAuthService, provisioningService *MockUserProvisioningService) {
				provisioningService.On("ResendActivationCodeByEmail", mock.Anything, "error@example.com").Return(assert.AnError)
			},
			expectedStatus:  http.StatusInternalServerError,
			expectedMessage: "Failed to resend activation code",
		},
		{
			name:            "invalid JSON",
			requestBody:     "invalid json",
			mockSetup:       func(authService *MockAuthService, provisioningService *MockUserProvisioningService) {},
			expectedStatus:  http.StatusBadRequest,
			expectedMessage: "Invalid request payload",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			authService := &MockAuthService{}
			provisioningService := &MockUserProvisioningService{}
			handler := NewAuthHandler(authService, provisioningService)

			tt.mockSetup(authService, provisioningService)

			// Prepare request
			var reqBody []byte
			var err error
			if str, ok := tt.requestBody.(string); ok {
				reqBody = []byte(str)
			} else {
				reqBody, err = json.Marshal(tt.requestBody)
				assert.NoError(t, err)
			}

			req, _ := http.NewRequest("POST", "/auth/resend-activation", bytes.NewBuffer(reqBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			// Create gin context
			router := gin.New()
			router.POST("/auth/resend-activation", handler.ResendActivationCode)
			router.ServeHTTP(w, req)

			// Assertions
			assert.Equal(t, tt.expectedStatus, w.Code)

			var response map[string]interface{}
			err = json.Unmarshal(w.Body.Bytes(), &response)
			assert.NoError(t, err)

			assert.Contains(t, response["message"], tt.expectedMessage)

			// Verify mocks
			authService.AssertExpectations(t)
			provisioningService.AssertExpectations(t)
		})
	}
}

func TestAuthHandler_ActivationCodeCleaning(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name             string
		inputCode        string
		expectedCleanCode string
	}{
		{
			name:             "formatted code with dash",
			inputCode:        "ABCD-1234",
			expectedCleanCode: "ABCD1234",
		},
		{
			name:             "already clean code",
			inputCode:        "EFGH5678",
			expectedCleanCode: "EFGH5678",
		},
		{
			name:             "invalid format - no cleaning",
			inputCode:        "ABC-DEF-GHI",
			expectedCleanCode: "ABC-DEF-GHI",
		},
		{
			name:             "shorter code",
			inputCode:        "ABCD",
			expectedCleanCode: "ABCD",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			authService := &MockAuthService{}
			provisioningService := &MockUserProvisioningService{}
			handler := NewAuthHandler(authService, provisioningService)

			// Set up mock to verify the cleaned code is passed
			email := mustParseEmail("test@example.com")
			tenantID := domain.NewID()
			user, _ := userDomain.NewUser(email, "password123", "John", "Doe", tenantID)
			user.Status = userDomain.UserStatusActive
			now := time.Now()
			user.EmailVerifiedAt = &now

			provisioningService.On("ActivateUser", mock.Anything, "test@example.com", tt.expectedCleanCode, "password123").Return(user, nil)

			// Prepare request
			requestBody := map[string]interface{}{
				"email":           "test@example.com",
				"activation_code": tt.inputCode,
				"password":        "password123",
			}

			reqBody, err := json.Marshal(requestBody)
			assert.NoError(t, err)

			req, _ := http.NewRequest("POST", "/auth/activate", bytes.NewBuffer(reqBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			// Create gin context
			router := gin.New()
			router.POST("/auth/activate", handler.ActivateUser)
			router.ServeHTTP(w, req)

			// Verify the service was called with the expected clean code
			provisioningService.AssertExpectations(t)
		})
	}
}

func TestAuthHandler_Login_MultiTenant(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name                      string
		requestBody               interface{}
		mockSetup                 func(*MockAuthService)
		expectedStatus            int
		expectedCode              string
		expectedPreferredLanguage string
	}{
		{
			name: "multi-tenant user returns preferred_language in response",
			requestBody: services.LoginRequest{
				Email:    "multi@example.com",
				Password: "password123",
			},
			mockSetup: func(mockService *MockAuthService) {
				multiErr := &services.MultiTenantError{
					Tenants: []services.TenantOption{
						{TenantID: "550e8400-e29b-41d4-a716-446655440001", TenantName: "Tenant A", UserRole: "Admin", UserRoleSlug: "admin"},
						{TenantID: "550e8400-e29b-41d4-a716-446655440002", TenantName: "Tenant B", UserRole: "Manager", UserRoleSlug: "manager"},
					},
					PreferredLanguage: "fr",
				}
				mockService.On("Login", mock.Anything, mock.MatchedBy(func(req services.LoginRequest) bool {
					return req.Email == "multi@example.com"
				})).Return((*services.AuthResponse)(nil), multiErr)
			},
			expectedStatus:            http.StatusConflict,
			expectedCode:              "tenant_selection_required",
			expectedPreferredLanguage: "fr",
		},
		{
			name: "multi-tenant user with english preferred_language",
			requestBody: services.LoginRequest{
				Email:    "en-user@example.com",
				Password: "password123",
			},
			mockSetup: func(mockService *MockAuthService) {
				multiErr := &services.MultiTenantError{
					Tenants: []services.TenantOption{
						{TenantID: "550e8400-e29b-41d4-a716-446655440001", TenantName: "Tenant A", UserRole: "Admin", UserRoleSlug: "admin"},
						{TenantID: "550e8400-e29b-41d4-a716-446655440002", TenantName: "Tenant B", UserRole: "Manager", UserRoleSlug: "manager"},
					},
					PreferredLanguage: "en",
				}
				mockService.On("Login", mock.Anything, mock.MatchedBy(func(req services.LoginRequest) bool {
					return req.Email == "en-user@example.com"
				})).Return((*services.AuthResponse)(nil), multiErr)
			},
			expectedStatus:            http.StatusConflict,
			expectedCode:              "tenant_selection_required",
			expectedPreferredLanguage: "en",
		},
		{
			name: "multi-tenant user with empty preferred_language falls back gracefully",
			requestBody: services.LoginRequest{
				Email:    "nolang@example.com",
				Password: "password123",
			},
			mockSetup: func(mockService *MockAuthService) {
				multiErr := &services.MultiTenantError{
					Tenants: []services.TenantOption{
						{TenantID: "550e8400-e29b-41d4-a716-446655440001", TenantName: "Tenant A", UserRole: "Admin", UserRoleSlug: "admin"},
						{TenantID: "550e8400-e29b-41d4-a716-446655440002", TenantName: "Tenant B", UserRole: "Manager", UserRoleSlug: "manager"},
					},
					PreferredLanguage: "",
				}
				mockService.On("Login", mock.Anything, mock.MatchedBy(func(req services.LoginRequest) bool {
					return req.Email == "nolang@example.com"
				})).Return((*services.AuthResponse)(nil), multiErr)
			},
			expectedStatus:            http.StatusConflict,
			expectedCode:              "tenant_selection_required",
			expectedPreferredLanguage: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockAuthService)
			tt.mockSetup(mockService)

			handler := NewAuthHandler(mockService, &MockUserProvisioningService{})

			body, err := json.Marshal(tt.requestBody)
			assert.NoError(t, err)

			req, _ := http.NewRequest("POST", "/auth/login", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router := gin.New()
			router.POST("/auth/login", handler.Login)
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var response map[string]interface{}
			err = json.Unmarshal(w.Body.Bytes(), &response)
			assert.NoError(t, err)

			// Verify error code
			assert.Equal(t, tt.expectedCode, response["code"])

			// Verify details contains both tenants and preferred_language
			details, ok := response["details"].(map[string]interface{})
			assert.True(t, ok, "response should have 'details' map")
			assert.Contains(t, details, "tenants")
			assert.Equal(t, tt.expectedPreferredLanguage, details["preferred_language"])

			mockService.AssertExpectations(t)
		})
	}
}