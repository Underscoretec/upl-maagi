package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	tenantServices "maagi/internal/modules/tenant/application/services"
	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// MockRegistrationValidationService mocks the validation service
type MockRegistrationValidationService struct {
	mock.Mock
}

func (m *MockRegistrationValidationService) ValidateEmail(ctx context.Context, req tenantServices.ValidateEmailRequest) (*tenantServices.ValidationResult, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*tenantServices.ValidationResult), args.Error(1)
}

func (m *MockRegistrationValidationService) ValidateOrganization(ctx context.Context, req tenantServices.ValidateOrganizationRequest) (*tenantServices.ValidationResult, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*tenantServices.ValidationResult), args.Error(1)
}

func (m *MockRegistrationValidationService) ValidateCompleteRegistration(ctx context.Context, req *tenantServices.RegistrationRequest) (*tenantServices.ValidationResult, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*tenantServices.ValidationResult), args.Error(1)
}

// MockRegistrationRepository mocks the registration repository
type MockRegistrationRepository struct {
	mock.Mock
}

func (m *MockRegistrationRepository) Create(ctx context.Context, registration *tenantDomain.Registration) error {
	args := m.Called(ctx, registration)
	return args.Error(0)
}

func (m *MockRegistrationRepository) FindByID(ctx context.Context, id domain.ID) (*tenantDomain.Registration, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*tenantDomain.Registration), args.Error(1)
}

func (m *MockRegistrationRepository) UpdateStatus(ctx context.Context, id domain.ID, status tenantDomain.RegistrationStatus, resultData map[string]interface{}) error {
	args := m.Called(ctx, id, status, resultData)
	return args.Error(0)
}

func (m *MockRegistrationRepository) FindPendingExpired(ctx context.Context) ([]*tenantDomain.Registration, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*tenantDomain.Registration), args.Error(1)
}

func (m *MockRegistrationRepository) CountByIPAddress(ctx context.Context, ipAddress string, since time.Time) (int, error) {
	args := m.Called(ctx, ipAddress, since)
	return args.Get(0).(int), args.Error(1)
}

func (m *MockRegistrationRepository) CountByEmail(ctx context.Context, email string, since time.Time) (int, error) {
	args := m.Called(ctx, email, since)
	return args.Get(0).(int), args.Error(1)
}

// MockEmailService mocks the email service
type MockEmailService struct {
	mock.Mock
}

func (m *MockEmailService) SendLocalizedTemplatedEmail(ctx context.Context, baseTemplateID string, language string, subject string, to string, data map[string]interface{}) (*tenantServices.EmailResponse, error) {
	args := m.Called(ctx, baseTemplateID, language, subject, to, data)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*tenantServices.EmailResponse), args.Error(1)
}

// MockEventBus mocks the event bus
type MockEventBus struct {
	mock.Mock
}

func (m *MockEventBus) Publish(ctx context.Context, event domain.DomainEvent) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}

func (m *MockEventBus) Subscribe(eventType string, handler domain.EventHandler) error {
	args := m.Called(eventType, handler)
	return args.Error(0)
}

func (m *MockEventBus) Close() error {
	args := m.Called()
	return args.Error(0)
}

// MockLogger mocks the logger
type MockLogger struct {
	mock.Mock
}

func (m *MockLogger) Debug(msg string, fields ...domain.Field) { m.Called(msg, fields) }
func (m *MockLogger) Info(msg string, fields ...domain.Field)  { m.Called(msg, fields) }
func (m *MockLogger) Warn(msg string, fields ...domain.Field)  { m.Called(msg, fields) }
func (m *MockLogger) Error(msg string, fields ...domain.Field) { m.Called(msg, fields) }
func (m *MockLogger) Fatal(msg string, fields ...domain.Field) { m.Called(msg, fields) }
func (m *MockLogger) With(fields ...domain.Field) domain.Logger {
	m.Called(fields)
	return m
}

func setupTestRouter() (*gin.Engine, *MockRegistrationValidationService, *MockLogger) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	mockValidationService := new(MockRegistrationValidationService)
	mockLogger := new(MockLogger)

	// Allow logger calls
	mockLogger.On("Error", mock.Anything, mock.Anything).Return()
	mockLogger.On("Warn", mock.Anything, mock.Anything).Return()
	mockLogger.On("Info", mock.Anything, mock.Anything).Return()

	// Use nil for registrationService in these tests as we're only testing validation
	handler := NewRegistrationHandler(mockValidationService, nil, mockLogger)

	// Setup routes
	registration := router.Group("/api/v1/registration")
	{
		registration.POST("/validate-email", handler.ValidateEmail)
		registration.POST("/validate-organization", handler.ValidateOrganization)
		registration.POST("/validate", handler.ValidateCompleteRegistration)
		registration.POST("/register", handler.Register)
		registration.GET("/plans", handler.GetAvailablePlans)
	}

	return router, mockValidationService, mockLogger
}

func TestValidateEmail_Success(t *testing.T) {
	router, mockService, _ := setupTestRouter()

	mockService.On("ValidateEmail", mock.Anything, tenantServices.ValidateEmailRequest{
		Email: "test@example.com",
	}).Return(&tenantServices.ValidationResult{
		Valid:     true,
		Available: true,
		Errors:    []string{},
		Message:   "Email is available for registration",
	}, nil)

	reqBody := ValidateEmailRequest{
		Email: "test@example.com",
	}
	body, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/v1/registration/validate-email", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response presentation.SuccessResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response.Success)
	assert.Equal(t, "Email is available for registration", response.Message)

	// Check data field
	data := response.Data.(map[string]interface{})
	assert.True(t, data["valid"].(bool))
	assert.True(t, data["available"].(bool))

	mockService.AssertExpectations(t)
}

func TestValidateEmail_AlreadyTaken(t *testing.T) {
	router, mockService, _ := setupTestRouter()

	mockService.On("ValidateEmail", mock.Anything, tenantServices.ValidateEmailRequest{
		Email: "taken@example.com",
	}).Return(&tenantServices.ValidationResult{
		Valid:     true,
		Available: false,
		Errors:    []string{"Email already registered"},
		Message:   "This email is already associated with an account",
	}, nil)

	reqBody := ValidateEmailRequest{
		Email: "taken@example.com",
	}
	body, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/v1/registration/validate-email", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response presentation.SuccessResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response.Success)

	data := response.Data.(map[string]interface{})
	assert.True(t, data["valid"].(bool))
	assert.False(t, data["available"].(bool))

	errors := data["errors"].([]interface{})
	assert.NotEmpty(t, errors)
	assert.Contains(t, errors[0].(string), "Email already registered")

	mockService.AssertExpectations(t)
}

func TestValidateEmail_InvalidFormat(t *testing.T) {
	router, _, _ := setupTestRouter()

	reqBody := map[string]string{
		"email": "not-an-email",
	}
	body, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/v1/registration/validate-email", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Contains(t, response, "error")
}

func TestValidateEmail_DisposableDomain(t *testing.T) {
	router, mockService, _ := setupTestRouter()

	mockService.On("ValidateEmail", mock.Anything, tenantServices.ValidateEmailRequest{
		Email: "test@tempmail.com",
	}).Return(&tenantServices.ValidationResult{
		Valid:     false,
		Available: false,
		Errors:    []string{"Disposable email addresses are not allowed"},
		Message:   "Please use a business or personal email address",
	}, nil)

	reqBody := ValidateEmailRequest{
		Email: "test@tempmail.com",
	}
	body, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/v1/registration/validate-email", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response presentation.SuccessResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response.Success)

	data := response.Data.(map[string]interface{})
	assert.False(t, data["valid"].(bool))
	assert.False(t, data["available"].(bool))

	errors := data["errors"].([]interface{})
	assert.NotEmpty(t, errors)
	assert.Contains(t, errors[0].(string), "Disposable email addresses are not allowed")

	mockService.AssertExpectations(t)
}

func TestValidateOrganization_Success(t *testing.T) {
	router, mockService, _ := setupTestRouter()

	mockService.On("ValidateOrganization", mock.Anything, tenantServices.ValidateOrganizationRequest{
		OrganizationName: "Test Agency",
		OrganizationSlug: "test-agency",
	}).Return(&tenantServices.ValidationResult{
		Valid:     true,
		Available: true,
		Errors:    []string{},
		Message:   "Organization name is available",
	}, nil)

	reqBody := ValidateOrganizationRequest{
		OrganizationName: "Test Agency",
		OrganizationSlug: "test-agency",
	}
	body, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/v1/registration/validate-organization", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response presentation.SuccessResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response.Success)

	data := response.Data.(map[string]interface{})
	assert.True(t, data["valid"].(bool))
	assert.True(t, data["available"].(bool))

	mockService.AssertExpectations(t)
}

func TestValidateOrganization_SlugTaken(t *testing.T) {
	router, mockService, _ := setupTestRouter()

	mockService.On("ValidateOrganization", mock.Anything, tenantServices.ValidateOrganizationRequest{
		OrganizationName: "Existing Agency",
		OrganizationSlug: "existing-agency",
	}).Return(&tenantServices.ValidationResult{
		Valid:       true,
		Available:   false,
		Errors:      []string{"Organization slug is already taken"},
		Suggestions: []string{"existing-agency-1", "existing-agency-2", "existing-agency-agency"},
		Message:     "This organization name is already taken. Here are some alternatives:",
	}, nil)

	reqBody := ValidateOrganizationRequest{
		OrganizationName: "Existing Agency",
		OrganizationSlug: "existing-agency",
	}
	body, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/v1/registration/validate-organization", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response presentation.SuccessResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response.Success)

	data := response.Data.(map[string]interface{})
	assert.True(t, data["valid"].(bool))
	assert.False(t, data["available"].(bool))

	errors := data["errors"].([]interface{})
	assert.NotEmpty(t, errors)
	assert.Contains(t, errors[0].(string), "Organization slug is already taken")

	suggestions := data["suggestions"].([]interface{})
	assert.NotEmpty(t, suggestions)

	mockService.AssertExpectations(t)
}

func TestValidateOrganization_ReservedSlug(t *testing.T) {
	router, mockService, _ := setupTestRouter()

	mockService.On("ValidateOrganization", mock.Anything, tenantServices.ValidateOrganizationRequest{
		OrganizationName: "Admin",
		OrganizationSlug: "admin",
	}).Return(&tenantServices.ValidationResult{
		Valid:     false,
		Available: false,
		Errors:    []string{"This organization name is reserved"},
		Message:   "Please choose a different organization name",
	}, nil)

	reqBody := ValidateOrganizationRequest{
		OrganizationName: "Admin",
		OrganizationSlug: "admin",
	}
	body, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/v1/registration/validate-organization", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response presentation.SuccessResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response.Success)

	data := response.Data.(map[string]interface{})
	assert.False(t, data["valid"].(bool))
	assert.False(t, data["available"].(bool))

	errors := data["errors"].([]interface{})
	assert.NotEmpty(t, errors)
	assert.Contains(t, errors[0].(string), "This organization name is reserved")

	mockService.AssertExpectations(t)
}

func TestValidateCompleteRegistration_Success(t *testing.T) {
	router, mockService, _ := setupTestRouter()

	mockService.On("ValidateCompleteRegistration", mock.Anything, mock.MatchedBy(func(req *tenantServices.RegistrationRequest) bool {
		return req.OrganizationName == "Complete Agency" &&
			req.OrganizationSlug == "complete-agency" &&
			req.AdminEmail == "admin@complete.com" &&
			req.PlanType == "professional" &&
			req.AgreeToTerms &&
			req.AgreeToPrivacy
	})).Return(&tenantServices.ValidationResult{
		Valid:     true,
		Available: true,
		Errors:    []string{},
		Message:   "Registration data is valid and ready to submit",
	}, nil)

	reqBody := CompleteRegistrationRequest{
		OrganizationName: "Complete Agency",
		OrganizationSlug: "complete-agency",
		AdminEmail:       "admin@complete.com",
		AdminFirstName:   "John",
		AdminLastName:    "Doe",
		AdminPassword:    "SecurePass123!",
		PlanType:         "professional",
		AgreeToTerms:     true,
		AgreeToPrivacy:   true,
	}
	body, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/v1/registration/validate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response presentation.SuccessResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response.Success)
	assert.Equal(t, "Registration data is valid and ready to submit", response.Message)

	data := response.Data.(map[string]interface{})
	assert.True(t, data["valid"].(bool))
	assert.True(t, data["available"].(bool))

	mockService.AssertExpectations(t)
}

func TestValidateCompleteRegistration_MissingTerms(t *testing.T) {
	router, mockService, _ := setupTestRouter()

	// Since AgreeToTerms and AgreeToPrivacy are bool, we need to pass them as true
	// and let the validation service return the error
	mockService.On("ValidateCompleteRegistration", mock.Anything, mock.MatchedBy(func(req *tenantServices.RegistrationRequest) bool {
		return req.OrganizationName == "Test Agency" &&
			req.AdminEmail == "admin@test.com" &&
			!req.AgreeToTerms && // false
			!req.AgreeToPrivacy // false
	})).Return(&tenantServices.ValidationResult{
		Valid:     false,
		Available: true,
		Errors:    []string{"You must agree to the terms of service", "You must agree to the privacy policy"},
		Message:   "Please correct the errors below",
	}, nil)

	// Use JSON raw message to bypass Gin's binding validation for boolean fields
	reqBody := map[string]interface{}{
		"organization_name": "Test Agency",
		"organization_slug": "test-agency",
		"admin_email":       "admin@test.com",
		"admin_first_name":  "John",
		"admin_last_name":   "Doe",
		"admin_password":    "SecurePass123!",
		"plan_type":         "starter",
		"agree_to_terms":    false,
		"agree_to_privacy":  false,
	}
	body, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/v1/registration/validate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response presentation.SuccessResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response.Success)

	data := response.Data.(map[string]interface{})
	assert.False(t, data["valid"].(bool))

	errors := data["errors"].([]interface{})
	assert.NotEmpty(t, errors)
	// Check that errors contain both required messages
	errStrings := make([]string, len(errors))
	for i, e := range errors {
		errStrings[i] = e.(string)
	}
	assert.Contains(t, errStrings, "You must agree to the terms of service")
	assert.Contains(t, errStrings, "You must agree to the privacy policy")

	mockService.AssertExpectations(t)
}

func TestRegister_ValidationSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	mockValidationService := new(MockRegistrationValidationService)
	mockRegistrationRepo := new(MockRegistrationRepository)
	mockEmailService := new(MockEmailService)
	mockEventBus := new(MockEventBus)
	mockLogger := new(MockLogger)

	// Allow logger calls
	mockLogger.On("Error", mock.Anything, mock.Anything).Return()
	mockLogger.On("Warn", mock.Anything, mock.Anything).Return()
	mockLogger.On("Info", mock.Anything, mock.Anything).Return()

	// Create a minimal SelfRegistrationService with mocked dependencies
	registrationService := tenantServices.NewSelfRegistrationService(
		mockRegistrationRepo,
		nil, // tenantService - not needed for this test
		nil, // validationService - not needed for this test
		mockEmailService,
		mockEventBus,
		mockLogger,
		"http://localhost:3000", // baseURL
	)

	handler := NewRegistrationHandler(mockValidationService, registrationService, mockLogger)

	// Setup routes
	registration := router.Group("/api/v1/registration")
	{
		registration.POST("/register", handler.Register)
	}

	mockValidationService.On("ValidateCompleteRegistration", mock.Anything, mock.Anything).Return(&tenantServices.ValidationResult{
		Valid:     true,
		Available: true,
		Errors:    []string{},
		Message:   "Registration data is valid and ready to submit",
	}, nil)

	// Mock the registration repository to accept the new registration
	mockRegistrationRepo.On("Create", mock.Anything, mock.Anything).Return(nil)

	// Mock additional methods that might be called by async processing
	// (StartRegistration spawns a goroutine that calls ProcessRegistration)
	// We don't need to fully implement async processing for this test, but we need to avoid panics
	// Return an error from FindByID to stop async processing gracefully
	mockRegistrationRepo.On("FindByID", mock.Anything, mock.Anything).Return(nil, domain.NewNotFoundError("registration", "registration not found for test")).Maybe()

	reqBody := CompleteRegistrationRequest{
		OrganizationName: "New Agency",
		OrganizationSlug: "new-agency",
		AdminEmail:       "admin@newagency.com",
		AdminFirstName:   "Jane",
		AdminLastName:    "Smith",
		AdminPassword:    "SecurePass123!",
		PlanType:         "professional",
		AgreeToTerms:     true,
		AgreeToPrivacy:   true,
	}
	body, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/v1/registration/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Should return 202 Accepted (async registration)
	assert.Equal(t, http.StatusAccepted, w.Code)

	var response presentation.SuccessResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response.Success)
	assert.NotEmpty(t, response.Message)

	mockValidationService.AssertExpectations(t)
	mockRegistrationRepo.AssertExpectations(t)
}

func TestRegister_ValidationFailed(t *testing.T) {
	router, mockService, _ := setupTestRouter()

	mockService.On("ValidateCompleteRegistration", mock.Anything, mock.Anything).Return(&tenantServices.ValidationResult{
		Valid:       false,
		Available:   false,
		Errors:      []string{"Email already registered", "Organization slug is already taken"},
		Suggestions: []string{"try-agency-1", "try-agency-2"},
		Message:     "Please correct the errors below",
	}, nil)

	reqBody := CompleteRegistrationRequest{
		OrganizationName: "Taken Agency",
		OrganizationSlug: "taken-agency",
		AdminEmail:       "taken@example.com",
		AdminFirstName:   "John",
		AdminLastName:    "Doe",
		AdminPassword:    "SecurePass123!",
		PlanType:         "starter",
		AgreeToTerms:     true,
		AgreeToPrivacy:   true,
	}
	body, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/v1/registration/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code) // Validation errors return 400

	var response presentation.APIErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Contains(t, response.Error, "Validation")

	mockService.AssertExpectations(t)
}

func TestGetAvailablePlans(t *testing.T) {
	router, _, _ := setupTestRouter()

	req, _ := http.NewRequest("GET", "/api/v1/registration/plans", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response presentation.SuccessResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response.Success)
	assert.Equal(t, "Available subscription plans", response.Message)

	plans, ok := response.Data.([]interface{})
	assert.True(t, ok)
	assert.Len(t, plans, 3) // starter, professional, enterprise

	// Verify plan structure
	plan1 := plans[0].(map[string]interface{})
	assert.Equal(t, "starter", plan1["id"])
	assert.Contains(t, plan1, "name")
	assert.Contains(t, plan1, "description")
	assert.Contains(t, plan1, "price")
	assert.Contains(t, plan1, "features")
	assert.Contains(t, plan1, "roles")
}