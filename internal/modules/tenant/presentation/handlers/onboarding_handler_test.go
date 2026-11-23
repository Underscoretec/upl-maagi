package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"maagi/internal/modules/tenant/application/services"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/logger"
)

// MockOnboardingService implements OnboardingServiceInterface
type MockOnboardingService struct {
	mock.Mock
}

func (m *MockOnboardingService) SaveSetupPreferences(ctx context.Context, tenantID domain.ID, prefs services.SetupPreferences) error {
	args := m.Called(ctx, tenantID, prefs)
	return args.Error(0)
}

func (m *MockOnboardingService) GetOnboardingState(ctx context.Context, tenantID domain.ID) (*services.OnboardingStatusResponse, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*services.OnboardingStatusResponse), args.Error(1)
}

func (m *MockOnboardingService) UpdateAgencyBasics(ctx context.Context, tenantID domain.ID, basics services.AgencyBasics) error {
	args := m.Called(ctx, tenantID, basics)
	return args.Error(0)
}

func (m *MockOnboardingService) SelectSubscriptionPlan(ctx context.Context, tenantID domain.ID, planID string) error {
	args := m.Called(ctx, tenantID, planID)
	return args.Error(0)
}

func (m *MockOnboardingService) CompleteOnboarding(ctx context.Context, tenantID domain.ID) error {
	args := m.Called(ctx, tenantID)
	return args.Error(0)
}

// MockOnboardingProgressService implements OnboardingProgressServiceInterface
type MockOnboardingProgressService struct {
	mock.Mock
}

func (m *MockOnboardingProgressService) UpdateTeamSize(ctx context.Context, userID, tenantID domain.ID, teamSize userDomain.TeamSize) error {
	args := m.Called(ctx, userID, tenantID, teamSize)
	return args.Error(0)
}

// setupTestRouter creates a test Gin router
func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

// setupAuthenticatedContext adds tenant_id and user_id to context (simulating JWT middleware)
func setupAuthenticatedContext(c *gin.Context, tenantID, userID domain.ID) {
	c.Set("tenant_id", tenantID)
	c.Set("user_id", userID)
}

func TestOnboardingHandler_SaveSetupPreferences(t *testing.T) {
	t.Run("successfully saves setup preferences with guided setup", func(t *testing.T) {
		// Arrange
		mockOnboardingService := new(MockOnboardingService)
		mockProgressService := new(MockOnboardingProgressService)
		logger := logger.NewTestDomainLogger()
		handler := NewOnboardingHandler(mockOnboardingService, mockProgressService, logger)

		tenantID := domain.NewID()
		userID := domain.NewID()

		requestBody := map[string]interface{}{
			"setup_type":         "guided",
			"preferred_language": "en",
			"team_size":          5,
		}
		bodyBytes, _ := json.Marshal(requestBody)

		// Expected state response
		expectedState := &services.OnboardingStatusResponse{
			TenantID:       tenantID.String(),
			Stage:          "basics",
			Progress:       25,
			CompletedSteps: []string{"preferences"},
			PendingSteps:   []string{"basics", "subscription", "complete"},
		}

		// Mock expectations
		mockOnboardingService.On("SaveSetupPreferences", mock.Anything, tenantID, mock.MatchedBy(func(prefs services.SetupPreferences) bool {
			return prefs.SetupType == "guided" && prefs.PreferredLanguage == "en" && prefs.TeamSize == 5
		})).Return(nil)
		mockProgressService.On("UpdateTeamSize", mock.Anything, userID, tenantID, userDomain.TeamSizeSmall).Return(nil)
		mockOnboardingService.On("GetOnboardingState", mock.Anything, tenantID).Return(expectedState, nil)

		// Create test context
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/tenants/current/setup-preferences", bytes.NewReader(bodyBytes))
		c.Request.Header.Set("Content-Type", "application/json")
		setupAuthenticatedContext(c, tenantID, userID)

		// Act
		handler.SaveSetupPreferences(c)

		// Assert
		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.True(t, response["success"].(bool))
		assert.Equal(t, "Setup preferences saved successfully", response["message"])
		assert.NotNil(t, response["data"])
		mockOnboardingService.AssertExpectations(t)
		mockProgressService.AssertExpectations(t)
	})

	t.Run("successfully saves setup preferences with quick setup", func(t *testing.T) {
		// Arrange
		mockOnboardingService := new(MockOnboardingService)
		mockProgressService := new(MockOnboardingProgressService)
		logger := logger.NewTestDomainLogger()
		handler := NewOnboardingHandler(mockOnboardingService, mockProgressService, logger)

		tenantID := domain.NewID()
		userID := domain.NewID()

		requestBody := map[string]interface{}{
			"setup_type":         "quick",
			"preferred_language": "fr",
		}
		bodyBytes, _ := json.Marshal(requestBody)

		expectedState := &services.OnboardingStatusResponse{
			TenantID:       tenantID.String(),
			Stage:          "basics",
			Progress:       50,
			CompletedSteps: []string{"preferences"},
			PendingSteps:   []string{"basics"},
		}

		mockOnboardingService.On("SaveSetupPreferences", mock.Anything, tenantID, mock.MatchedBy(func(prefs services.SetupPreferences) bool {
			return prefs.SetupType == "quick" && prefs.PreferredLanguage == "fr"
		})).Return(nil)
		mockOnboardingService.On("GetOnboardingState", mock.Anything, tenantID).Return(expectedState, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/tenants/current/setup-preferences", bytes.NewReader(bodyBytes))
		c.Request.Header.Set("Content-Type", "application/json")
		setupAuthenticatedContext(c, tenantID, userID)

		// Act
		handler.SaveSetupPreferences(c)

		// Assert
		assert.Equal(t, http.StatusOK, w.Code)
		mockOnboardingService.AssertExpectations(t)
	})

	t.Run("SECURITY: returns 401 when tenant_id not in context", func(t *testing.T) {
		// Arrange
		mockOnboardingService := new(MockOnboardingService)
		mockProgressService := new(MockOnboardingProgressService)
		logger := logger.NewTestDomainLogger()
		handler := NewOnboardingHandler(mockOnboardingService, mockProgressService, logger)

		requestBody := map[string]interface{}{
			"setup_type":         "guided",
			"preferred_language": "en",
		}
		bodyBytes, _ := json.Marshal(requestBody)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/tenants/current/setup-preferences", bytes.NewReader(bodyBytes))
		c.Request.Header.Set("Content-Type", "application/json")
		// Do NOT set tenant_id in context

		// Act
		handler.SaveSetupPreferences(c)

		// Assert
		assert.Equal(t, http.StatusUnauthorized, w.Code)
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Contains(t, response["message"], "Tenant ID not found")
	})

	t.Run("returns 400 for invalid setup type", func(t *testing.T) {
		// Arrange
		mockOnboardingService := new(MockOnboardingService)
		mockProgressService := new(MockOnboardingProgressService)
		logger := logger.NewTestDomainLogger()
		handler := NewOnboardingHandler(mockOnboardingService, mockProgressService, logger)

		tenantID := domain.NewID()
		userID := domain.NewID()

		requestBody := map[string]interface{}{
			"setup_type":         "invalid_type",
			"preferred_language": "en",
		}
		bodyBytes, _ := json.Marshal(requestBody)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/tenants/current/setup-preferences", bytes.NewReader(bodyBytes))
		c.Request.Header.Set("Content-Type", "application/json")
		setupAuthenticatedContext(c, tenantID, userID)

		// Act
		handler.SaveSetupPreferences(c)

		// Assert
		assert.Equal(t, http.StatusBadRequest, w.Code)
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Contains(t, response["message"], "Invalid setup type")
	})

	t.Run("returns 400 for invalid language", func(t *testing.T) {
		// Arrange
		mockOnboardingService := new(MockOnboardingService)
		mockProgressService := new(MockOnboardingProgressService)
		logger := logger.NewTestDomainLogger()
		handler := NewOnboardingHandler(mockOnboardingService, mockProgressService, logger)

		tenantID := domain.NewID()
		userID := domain.NewID()

		requestBody := map[string]interface{}{
			"setup_type":         "guided",
			"preferred_language": "de", // Invalid: only 'en' or 'fr' allowed
		}
		bodyBytes, _ := json.Marshal(requestBody)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/tenants/current/setup-preferences", bytes.NewReader(bodyBytes))
		c.Request.Header.Set("Content-Type", "application/json")
		setupAuthenticatedContext(c, tenantID, userID)

		// Act
		handler.SaveSetupPreferences(c)

		// Assert
		assert.Equal(t, http.StatusBadRequest, w.Code)
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Contains(t, response["message"], "Invalid language")
	})

	t.Run("returns 400 for invalid JSON", func(t *testing.T) {
		// Arrange
		mockOnboardingService := new(MockOnboardingService)
		mockProgressService := new(MockOnboardingProgressService)
		logger := logger.NewTestDomainLogger()
		handler := NewOnboardingHandler(mockOnboardingService, mockProgressService, logger)

		tenantID := domain.NewID()
		userID := domain.NewID()

		invalidJSON := []byte(`{"setup_type": "guided", "invalid"}`)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/tenants/current/setup-preferences", bytes.NewReader(invalidJSON))
		c.Request.Header.Set("Content-Type", "application/json")
		setupAuthenticatedContext(c, tenantID, userID)

		// Act
		handler.SaveSetupPreferences(c)

		// Assert
		assert.Equal(t, http.StatusBadRequest, w.Code)
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Contains(t, response["message"], "Invalid request payload")
	})

	t.Run("handles service error gracefully", func(t *testing.T) {
		// Arrange
		mockOnboardingService := new(MockOnboardingService)
		mockProgressService := new(MockOnboardingProgressService)
		logger := logger.NewTestDomainLogger()
		handler := NewOnboardingHandler(mockOnboardingService, mockProgressService, logger)

		tenantID := domain.NewID()
		userID := domain.NewID()

		requestBody := map[string]interface{}{
			"setup_type":         "guided",
			"preferred_language": "en",
		}
		bodyBytes, _ := json.Marshal(requestBody)

		mockOnboardingService.On("SaveSetupPreferences", mock.Anything, tenantID, mock.Anything).Return(errors.New("database error"))

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/tenants/current/setup-preferences", bytes.NewReader(bodyBytes))
		c.Request.Header.Set("Content-Type", "application/json")
		setupAuthenticatedContext(c, tenantID, userID)

		// Act
		handler.SaveSetupPreferences(c)

		// Assert
		assert.Equal(t, http.StatusInternalServerError, w.Code)
		mockOnboardingService.AssertExpectations(t)
	})
}

func TestOnboardingHandler_UpdateAgencyBasics(t *testing.T) {
	t.Run("successfully updates agency basics", func(t *testing.T) {
		// Arrange
		mockOnboardingService := new(MockOnboardingService)
		mockProgressService := new(MockOnboardingProgressService)
		logger := logger.NewTestDomainLogger()
		handler := NewOnboardingHandler(mockOnboardingService, mockProgressService, logger)

		tenantID := domain.NewID()

		requestBody := map[string]interface{}{
			"agency_name":  "Test Agency",
			"legal_name":   "Test Agency Inc.",
			"email":        "contact@testagency.com",
			"phone":        "+1234567890",
			"address":      map[string]interface{}{"street": "123 Main St", "city": "Test City"},
			"agency_type":  "independent_agency",
		}
		bodyBytes, _ := json.Marshal(requestBody)

		expectedState := &services.OnboardingStatusResponse{
			TenantID:       tenantID.String(),
			Stage:          "subscription",
			Progress:       50,
			CompletedSteps: []string{"preferences", "basics"},
			PendingSteps:   []string{"subscription", "complete"},
		}

		mockOnboardingService.On("UpdateAgencyBasics", mock.Anything, tenantID, mock.MatchedBy(func(basics services.AgencyBasics) bool {
			return basics.AgencyName == "Test Agency" && basics.LegalName == "Test Agency Inc." && basics.Email == "contact@testagency.com"
		})).Return(nil)
		mockOnboardingService.On("GetOnboardingState", mock.Anything, tenantID).Return(expectedState, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/tenants/current/basics", bytes.NewReader(bodyBytes))
		c.Request.Header.Set("Content-Type", "application/json")
		setupAuthenticatedContext(c, tenantID, domain.NewID())

		// Act
		handler.UpdateAgencyBasics(c)

		// Assert
		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.True(t, response["success"].(bool))
		assert.Equal(t, "Agency basics updated successfully", response["message"])
		mockOnboardingService.AssertExpectations(t)
	})

	t.Run("SECURITY: returns 401 when tenant_id not in context", func(t *testing.T) {
		// Arrange
		mockOnboardingService := new(MockOnboardingService)
		mockProgressService := new(MockOnboardingProgressService)
		logger := logger.NewTestDomainLogger()
		handler := NewOnboardingHandler(mockOnboardingService, mockProgressService, logger)

		requestBody := map[string]interface{}{
			"agency_name": "Test Agency",
			"legal_name":  "Test Agency Inc.",
			"email":       "contact@testagency.com",
		}
		bodyBytes, _ := json.Marshal(requestBody)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/tenants/current/basics", bytes.NewReader(bodyBytes))
		c.Request.Header.Set("Content-Type", "application/json")

		// Act
		handler.UpdateAgencyBasics(c)

		// Assert
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("returns 400 when agency_name is missing", func(t *testing.T) {
		// Arrange
		mockOnboardingService := new(MockOnboardingService)
		mockProgressService := new(MockOnboardingProgressService)
		logger := logger.NewTestDomainLogger()
		handler := NewOnboardingHandler(mockOnboardingService, mockProgressService, logger)

		tenantID := domain.NewID()

		requestBody := map[string]interface{}{
			"legal_name": "Test Agency Inc.",
			"email":      "contact@testagency.com",
		}
		bodyBytes, _ := json.Marshal(requestBody)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/tenants/current/basics", bytes.NewReader(bodyBytes))
		c.Request.Header.Set("Content-Type", "application/json")
		setupAuthenticatedContext(c, tenantID, domain.NewID())

		// Act
		handler.UpdateAgencyBasics(c)

		// Assert
		assert.Equal(t, http.StatusBadRequest, w.Code)
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Contains(t, response["message"], "Agency name is required")
	})

	t.Run("returns 400 when legal_name is missing", func(t *testing.T) {
		// Arrange
		mockOnboardingService := new(MockOnboardingService)
		mockProgressService := new(MockOnboardingProgressService)
		logger := logger.NewTestDomainLogger()
		handler := NewOnboardingHandler(mockOnboardingService, mockProgressService, logger)

		tenantID := domain.NewID()

		requestBody := map[string]interface{}{
			"agency_name": "Test Agency",
			"email":       "contact@testagency.com",
		}
		bodyBytes, _ := json.Marshal(requestBody)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/tenants/current/basics", bytes.NewReader(bodyBytes))
		c.Request.Header.Set("Content-Type", "application/json")
		setupAuthenticatedContext(c, tenantID, domain.NewID())

		// Act
		handler.UpdateAgencyBasics(c)

		// Assert
		assert.Equal(t, http.StatusBadRequest, w.Code)
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Contains(t, response["message"], "Legal name is required")
	})

	t.Run("returns 400 when email is missing", func(t *testing.T) {
		// Arrange
		mockOnboardingService := new(MockOnboardingService)
		mockProgressService := new(MockOnboardingProgressService)
		logger := logger.NewTestDomainLogger()
		handler := NewOnboardingHandler(mockOnboardingService, mockProgressService, logger)

		tenantID := domain.NewID()

		requestBody := map[string]interface{}{
			"agency_name": "Test Agency",
			"legal_name":  "Test Agency Inc.",
		}
		bodyBytes, _ := json.Marshal(requestBody)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/tenants/current/basics", bytes.NewReader(bodyBytes))
		c.Request.Header.Set("Content-Type", "application/json")
		setupAuthenticatedContext(c, tenantID, domain.NewID())

		// Act
		handler.UpdateAgencyBasics(c)

		// Assert
		assert.Equal(t, http.StatusBadRequest, w.Code)
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Contains(t, response["message"], "Email is required")
	})
}

func TestOnboardingHandler_SelectSubscriptionPlan(t *testing.T) {
	t.Run("successfully selects starter plan", func(t *testing.T) {
		// Arrange
		mockOnboardingService := new(MockOnboardingService)
		mockProgressService := new(MockOnboardingProgressService)
		logger := logger.NewTestDomainLogger()
		handler := NewOnboardingHandler(mockOnboardingService, mockProgressService, logger)

		tenantID := domain.NewID()

		requestBody := map[string]interface{}{
			"plan_id": "starter",
		}
		bodyBytes, _ := json.Marshal(requestBody)

		expectedState := &services.OnboardingStatusResponse{
			TenantID:       tenantID.String(),
			Stage:          "complete",
			Progress:       75,
			CompletedSteps: []string{"preferences", "basics", "subscription"},
			PendingSteps:   []string{"complete"},
		}

		mockOnboardingService.On("SelectSubscriptionPlan", mock.Anything, tenantID, "starter").Return(nil)
		mockOnboardingService.On("GetOnboardingState", mock.Anything, tenantID).Return(expectedState, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/tenants/current/subscription", bytes.NewReader(bodyBytes))
		c.Request.Header.Set("Content-Type", "application/json")
		setupAuthenticatedContext(c, tenantID, domain.NewID())

		// Act
		handler.SelectSubscriptionPlan(c)

		// Assert
		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.True(t, response["success"].(bool))
		mockOnboardingService.AssertExpectations(t)
	})

	t.Run("successfully selects professional plan", func(t *testing.T) {
		// Arrange
		mockOnboardingService := new(MockOnboardingService)
		mockProgressService := new(MockOnboardingProgressService)
		logger := logger.NewTestDomainLogger()
		handler := NewOnboardingHandler(mockOnboardingService, mockProgressService, logger)

		tenantID := domain.NewID()

		requestBody := map[string]interface{}{
			"plan_id": "professional",
		}
		bodyBytes, _ := json.Marshal(requestBody)

		expectedState := &services.OnboardingStatusResponse{}
		mockOnboardingService.On("SelectSubscriptionPlan", mock.Anything, tenantID, "professional").Return(nil)
		mockOnboardingService.On("GetOnboardingState", mock.Anything, tenantID).Return(expectedState, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/tenants/current/subscription", bytes.NewReader(bodyBytes))
		c.Request.Header.Set("Content-Type", "application/json")
		setupAuthenticatedContext(c, tenantID, domain.NewID())

		// Act
		handler.SelectSubscriptionPlan(c)

		// Assert
		assert.Equal(t, http.StatusOK, w.Code)
		mockOnboardingService.AssertExpectations(t)
	})

	t.Run("successfully selects enterprise plan", func(t *testing.T) {
		// Arrange
		mockOnboardingService := new(MockOnboardingService)
		mockProgressService := new(MockOnboardingProgressService)
		logger := logger.NewTestDomainLogger()
		handler := NewOnboardingHandler(mockOnboardingService, mockProgressService, logger)

		tenantID := domain.NewID()

		requestBody := map[string]interface{}{
			"plan_id": "enterprise",
		}
		bodyBytes, _ := json.Marshal(requestBody)

		expectedState := &services.OnboardingStatusResponse{}
		mockOnboardingService.On("SelectSubscriptionPlan", mock.Anything, tenantID, "enterprise").Return(nil)
		mockOnboardingService.On("GetOnboardingState", mock.Anything, tenantID).Return(expectedState, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/tenants/current/subscription", bytes.NewReader(bodyBytes))
		c.Request.Header.Set("Content-Type", "application/json")
		setupAuthenticatedContext(c, tenantID, domain.NewID())

		// Act
		handler.SelectSubscriptionPlan(c)

		// Assert
		assert.Equal(t, http.StatusOK, w.Code)
		mockOnboardingService.AssertExpectations(t)
	})

	t.Run("returns 400 for invalid plan ID", func(t *testing.T) {
		// Arrange
		mockOnboardingService := new(MockOnboardingService)
		mockProgressService := new(MockOnboardingProgressService)
		logger := logger.NewTestDomainLogger()
		handler := NewOnboardingHandler(mockOnboardingService, mockProgressService, logger)

		tenantID := domain.NewID()

		requestBody := map[string]interface{}{
			"plan_id": "invalid_plan",
		}
		bodyBytes, _ := json.Marshal(requestBody)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/tenants/current/subscription", bytes.NewReader(bodyBytes))
		c.Request.Header.Set("Content-Type", "application/json")
		setupAuthenticatedContext(c, tenantID, domain.NewID())

		// Act
		handler.SelectSubscriptionPlan(c)

		// Assert
		assert.Equal(t, http.StatusBadRequest, w.Code)
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Contains(t, response["message"], "Invalid plan ID")
	})

	t.Run("SECURITY: returns 401 when tenant_id not in context", func(t *testing.T) {
		// Arrange
		mockOnboardingService := new(MockOnboardingService)
		mockProgressService := new(MockOnboardingProgressService)
		logger := logger.NewTestDomainLogger()
		handler := NewOnboardingHandler(mockOnboardingService, mockProgressService, logger)

		requestBody := map[string]interface{}{
			"plan_id": "starter",
		}
		bodyBytes, _ := json.Marshal(requestBody)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/tenants/current/subscription", bytes.NewReader(bodyBytes))
		c.Request.Header.Set("Content-Type", "application/json")

		// Act
		handler.SelectSubscriptionPlan(c)

		// Assert
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestOnboardingHandler_GetOnboardingState(t *testing.T) {
	t.Run("successfully retrieves onboarding state", func(t *testing.T) {
		// Arrange
		mockOnboardingService := new(MockOnboardingService)
		mockProgressService := new(MockOnboardingProgressService)
		logger := logger.NewTestDomainLogger()
		handler := NewOnboardingHandler(mockOnboardingService, mockProgressService, logger)

		tenantID := domain.NewID()

		expectedState := &services.OnboardingStatusResponse{
			TenantID:       tenantID.String(),
			Stage:          "basics",
			Progress:       25,
			CompletedSteps: []string{"preferences"},
			PendingSteps:   []string{"basics", "subscription", "complete"},
		}

		mockOnboardingService.On("GetOnboardingState", mock.Anything, tenantID).Return(expectedState, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/tenants/current/onboarding-state", nil)
		setupAuthenticatedContext(c, tenantID, domain.NewID())

		// Act
		handler.GetOnboardingState(c)

		// Assert
		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.True(t, response["success"].(bool))
		assert.NotNil(t, response["data"])
		mockOnboardingService.AssertExpectations(t)
	})

	t.Run("SECURITY: returns 401 when tenant_id not in context", func(t *testing.T) {
		// Arrange
		mockOnboardingService := new(MockOnboardingService)
		mockProgressService := new(MockOnboardingProgressService)
		logger := logger.NewTestDomainLogger()
		handler := NewOnboardingHandler(mockOnboardingService, mockProgressService, logger)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/tenants/current/onboarding-state", nil)

		// Act
		handler.GetOnboardingState(c)

		// Assert
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("handles not found error", func(t *testing.T) {
		// Arrange
		mockOnboardingService := new(MockOnboardingService)
		mockProgressService := new(MockOnboardingProgressService)
		logger := logger.NewTestDomainLogger()
		handler := NewOnboardingHandler(mockOnboardingService, mockProgressService, logger)

		tenantID := domain.NewID()

		mockOnboardingService.On("GetOnboardingState", mock.Anything, tenantID).Return(nil, domain.NewNotFoundError("tenant", tenantID.String()))

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/tenants/current/onboarding-state", nil)
		setupAuthenticatedContext(c, tenantID, domain.NewID())

		// Act
		handler.GetOnboardingState(c)

		// Assert
		assert.Equal(t, http.StatusNotFound, w.Code)
		mockOnboardingService.AssertExpectations(t)
	})
}

func TestOnboardingHandler_CompleteOnboarding(t *testing.T) {
	t.Run("successfully completes onboarding", func(t *testing.T) {
		// Arrange
		mockOnboardingService := new(MockOnboardingService)
		mockProgressService := new(MockOnboardingProgressService)
		logger := logger.NewTestDomainLogger()
		handler := NewOnboardingHandler(mockOnboardingService, mockProgressService, logger)

		tenantID := domain.NewID()

		expectedState := &services.OnboardingStatusResponse{
			TenantID:       tenantID.String(),
			Stage:          "complete",
			Progress:       100,
			CompletedSteps: []string{"preferences", "basics", "subscription"},
			PendingSteps:   []string{},
		}

		mockOnboardingService.On("CompleteOnboarding", mock.Anything, tenantID).Return(nil)
		mockOnboardingService.On("GetOnboardingState", mock.Anything, tenantID).Return(expectedState, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/tenants/current/complete-onboarding", nil)
		setupAuthenticatedContext(c, tenantID, domain.NewID())

		// Act
		handler.CompleteOnboarding(c)

		// Assert
		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.True(t, response["success"].(bool))
		assert.Equal(t, "Onboarding completed successfully", response["message"])

		// Verify response data structure
		data := response["data"].(map[string]interface{})
		assert.Equal(t, "completed", data["status"])
		assert.NotNil(t, data["onboarding_state"])
		mockOnboardingService.AssertExpectations(t)
	})

	t.Run("SECURITY: returns 401 when tenant_id not in context", func(t *testing.T) {
		// Arrange
		mockOnboardingService := new(MockOnboardingService)
		mockProgressService := new(MockOnboardingProgressService)
		logger := logger.NewTestDomainLogger()
		handler := NewOnboardingHandler(mockOnboardingService, mockProgressService, logger)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/tenants/current/complete-onboarding", nil)

		// Act
		handler.CompleteOnboarding(c)

		// Assert
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("returns 422 when onboarding incomplete", func(t *testing.T) {
		// Arrange
		mockOnboardingService := new(MockOnboardingService)
		mockProgressService := new(MockOnboardingProgressService)
		logger := logger.NewTestDomainLogger()
		handler := NewOnboardingHandler(mockOnboardingService, mockProgressService, logger)

		tenantID := domain.NewID()

		businessLogicError := domain.NewBusinessLogicError("ONBOARDING_INCOMPLETE", "Cannot complete onboarding: required steps not finished")
		mockOnboardingService.On("CompleteOnboarding", mock.Anything, tenantID).Return(businessLogicError)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/tenants/current/complete-onboarding", nil)
		setupAuthenticatedContext(c, tenantID, domain.NewID())

		// Act
		handler.CompleteOnboarding(c)

		// Assert
		assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Contains(t, response["message"], "Cannot complete onboarding")
		mockOnboardingService.AssertExpectations(t)
	})

	t.Run("handles internal error gracefully", func(t *testing.T) {
		// Arrange
		mockOnboardingService := new(MockOnboardingService)
		mockProgressService := new(MockOnboardingProgressService)
		logger := logger.NewTestDomainLogger()
		handler := NewOnboardingHandler(mockOnboardingService, mockProgressService, logger)

		tenantID := domain.NewID()

		mockOnboardingService.On("CompleteOnboarding", mock.Anything, tenantID).Return(errors.New("database connection failed"))

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/tenants/current/complete-onboarding", nil)
		setupAuthenticatedContext(c, tenantID, domain.NewID())

		// Act
		handler.CompleteOnboarding(c)

		// Assert
		assert.Equal(t, http.StatusInternalServerError, w.Code)
		mockOnboardingService.AssertExpectations(t)
	})
}
