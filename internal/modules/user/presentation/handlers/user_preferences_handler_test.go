package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// MockUserPreferencesService is a mock implementation for testing
type MockUserPreferencesService struct {
	mock.Mock
}

func (m *MockUserPreferencesService) CreateDefaultPreferences(ctx context.Context, userID, tenantID domain.ID) (*userDomain.UserPreferences, error) {
	args := m.Called(ctx, userID, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.UserPreferences), args.Error(1)
}

func (m *MockUserPreferencesService) GetPreferences(ctx context.Context, userID, tenantID domain.ID) (*userDomain.UserPreferences, error) {
	args := m.Called(ctx, userID, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.UserPreferences), args.Error(1)
}

func (m *MockUserPreferencesService) UpdateUIPreferences(ctx context.Context, userID, tenantID domain.ID, theme userDomain.Theme, language userDomain.Language, timezone, dateFormat, timeFormat, currency string) error {
	args := m.Called(ctx, userID, tenantID, theme, language, timezone, dateFormat, timeFormat, currency)
	return args.Error(0)
}

func (m *MockUserPreferencesService) UpdateNotificationPreferences(ctx context.Context, userID, tenantID domain.ID, emailEnabled, smsEnabled, pushEnabled, propertyAlerts, maintenanceAlerts, financialAlerts, rentalAlerts, marketingEmails, systemNotifications bool) error {
	args := m.Called(ctx, userID, tenantID, emailEnabled, smsEnabled, pushEnabled, propertyAlerts, maintenanceAlerts, financialAlerts, rentalAlerts, marketingEmails, systemNotifications)
	return args.Error(0)
}

func (m *MockUserPreferencesService) UpdateWorkingHours(ctx context.Context, userID, tenantID domain.ID, workingHours interface{}) error {
	args := m.Called(ctx, userID, tenantID, workingHours)
	return args.Error(0)
}

func (m *MockUserPreferencesService) AddSavedSearch(ctx context.Context, userID, tenantID domain.ID, name, query string, filters map[string]interface{}) error {
	args := m.Called(ctx, userID, tenantID, name, query, filters)
	return args.Error(0)
}

func (m *MockUserPreferencesService) RemoveSavedSearch(ctx context.Context, userID, tenantID domain.ID, searchID string) error {
	args := m.Called(ctx, userID, tenantID, searchID)
	return args.Error(0)
}

func (m *MockUserPreferencesService) UseSavedSearch(ctx context.Context, userID, tenantID domain.ID, searchID string) error {
	args := m.Called(ctx, userID, tenantID, searchID)
	return args.Error(0)
}

func (m *MockUserPreferencesService) AddRecentSearch(ctx context.Context, userID, tenantID domain.ID, searchData interface{}) error {
	args := m.Called(ctx, userID, tenantID, searchData)
	return args.Error(0)
}

func (m *MockUserPreferencesService) UpdateDashboardLayout(ctx context.Context, userID, tenantID domain.ID, layoutData interface{}) error {
	args := m.Called(ctx, userID, tenantID, layoutData)
	return args.Error(0)
}

func (m *MockUserPreferencesService) AddFavoriteReport(ctx context.Context, userID, tenantID domain.ID, reportID string) error {
	args := m.Called(ctx, userID, tenantID, reportID)
	return args.Error(0)
}

func (m *MockUserPreferencesService) RemoveFavoriteReport(ctx context.Context, userID, tenantID domain.ID, reportID string) error {
	args := m.Called(ctx, userID, tenantID, reportID)
	return args.Error(0)
}

func (m *MockUserPreferencesService) BulkUpdateNotificationPreferences(ctx context.Context, userIDs []domain.ID, tenantID domain.ID, preferences map[string]bool) error {
	args := m.Called(ctx, userIDs, tenantID, preferences)
	return args.Error(0)
}

func (m *MockUserPreferencesService) ResetToDefaults(ctx context.Context, userID, tenantID domain.ID) error {
	args := m.Called(ctx, userID, tenantID)
	return args.Error(0)
}

func (m *MockUserPreferencesService) IsUserWorkingNow(ctx context.Context, userID, tenantID domain.ID) (bool, error) {
	args := m.Called(ctx, userID, tenantID)
	return args.Bool(0), args.Error(1)
}

func (m *MockUserPreferencesService) GetUsersByTheme(ctx context.Context, theme userDomain.Theme, tenantID domain.ID) ([]interface{}, error) {
	args := m.Called(ctx, theme, tenantID)
	return args.Get(0).([]interface{}), args.Error(1)
}

func (m *MockUserPreferencesService) GetUsersByLanguage(ctx context.Context, language userDomain.Language, tenantID domain.ID) ([]interface{}, error) {
	args := m.Called(ctx, language, tenantID)
	return args.Get(0).([]interface{}), args.Error(1)
}

func (m *MockUserPreferencesService) UpdatePreferences(ctx context.Context, userID domain.ID, preferences *userDomain.UserPreferences) error {
	args := m.Called(ctx, userID, preferences)
	return args.Error(0)
}

func (m *MockUserPreferencesService) DeletePreferences(ctx context.Context, userID domain.ID) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

// UserPreferencesHandlerTestSuite is the test suite for UserPreferencesHandler
type UserPreferencesHandlerTestSuite struct {
	suite.Suite
	router  *gin.Engine
	handler *UserPreferencesHandler
	service *MockUserPreferencesService
}

// SetupSuite sets up the test suite
func (suite *UserPreferencesHandlerTestSuite) SetupSuite() {
	gin.SetMode(gin.TestMode)
	suite.service = new(MockUserPreferencesService)
	suite.handler = NewUserPreferencesHandler(suite.service)
	
	suite.router = gin.New()
	
	// Add middleware to set tenant_id and user_id for testing
	suite.router.Use(func(c *gin.Context) {
		tenantID, _ := domain.ParseID("123e4567-e89b-12d3-a456-426614174000")
		userID, _ := domain.ParseID("123e4567-e89b-12d3-a456-426614174001")
		c.Set("tenant_id", tenantID)
		c.Set("user_id", userID)
		c.Next()
	})
	
	// Register routes
	v1 := suite.router.Group("/api/v1")
	users := v1.Group("/users")
	
	users.GET("/:id/preferences", suite.handler.GetPreferences)
	users.PUT("/:id/preferences/ui", suite.handler.UpdateUIPreferences)
	users.PUT("/:id/preferences/notifications", suite.handler.UpdateNotificationPreferences)
	users.PUT("/:id/preferences/working-hours", suite.handler.UpdateWorkingHours)
	users.POST("/:id/preferences/saved-searches", suite.handler.AddSavedSearch)
	users.DELETE("/:id/preferences/saved-searches/:searchId", suite.handler.RemoveSavedSearch)
	users.POST("/:id/preferences/saved-searches/:searchId/use", suite.handler.UseSavedSearch)
	users.POST("/:id/preferences/recent-searches", suite.handler.AddRecentSearch)
	users.PUT("/:id/preferences/dashboard-layout", suite.handler.UpdateDashboardLayout)
	users.POST("/:id/preferences/favorite-reports", suite.handler.AddFavoriteReport)
	users.DELETE("/:id/preferences/favorite-reports/:reportId", suite.handler.RemoveFavoriteReport)
	users.GET("/:id/working-status", suite.handler.IsUserWorkingNow)
	users.POST("/:id/preferences/reset", suite.handler.ResetToDefaults)
	users.GET("/preferences/theme/:theme", suite.handler.GetUsersByTheme)
	users.GET("/preferences/language/:language", suite.handler.GetUsersByLanguage)
	users.PUT("/preferences/notifications/bulk", suite.handler.BulkUpdateNotifications)
}

// SetupTest sets up each test
func (suite *UserPreferencesHandlerTestSuite) SetupTest() {
	suite.service.ExpectedCalls = nil
	suite.service.Calls = nil
}

// TestGetPreferences tests the GetPreferences endpoint
func (suite *UserPreferencesHandlerTestSuite) TestGetPreferences() {
	userID, _ := domain.ParseID("123e4567-e89b-12d3-a456-426614174001")
	tenantID, _ := domain.ParseID("123e4567-e89b-12d3-a456-426614174000")
	
	preferences := userDomain.NewUserPreferences(userID, tenantID)
	
	suite.service.On("GetPreferences", mock.Anything, userID, tenantID).Return(preferences, nil)
	
	req, _ := http.NewRequest("GET", "/api/v1/users/123e4567-e89b-12d3-a456-426614174001/preferences", nil)
	resp := httptest.NewRecorder()
	
	suite.router.ServeHTTP(resp, req)
	
	assert.Equal(suite.T(), http.StatusOK, resp.Code)
	suite.service.AssertExpectations(suite.T())
}

// TestGetPreferencesInvalidUserID tests GetPreferences with invalid user ID
func (suite *UserPreferencesHandlerTestSuite) TestGetPreferencesInvalidUserID() {
	req, _ := http.NewRequest("GET", "/api/v1/users/invalid-id/preferences", nil)
	resp := httptest.NewRecorder()
	
	suite.router.ServeHTTP(resp, req)
	
	assert.Equal(suite.T(), http.StatusBadRequest, resp.Code)

	var response map[string]interface{}
	err := json.Unmarshal(resp.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "Bad Request", response["error"])
}

// TestUpdateUIPreferences tests the UpdateUIPreferences endpoint
func (suite *UserPreferencesHandlerTestSuite) TestUpdateUIPreferences() {
	userID, _ := domain.ParseID("123e4567-e89b-12d3-a456-426614174001")
	tenantID, _ := domain.ParseID("123e4567-e89b-12d3-a456-426614174000")
	
	reqBody := UpdateUIPreferencesRequest{
		Theme:      userDomain.ThemeDark,
		Language:   userDomain.LanguageEnglish,
		Timezone:   "America/New_York",
		DateFormat: "MM/DD/YYYY",
		TimeFormat: "12h",
		Currency:   "USD",
	}
	
	suite.service.On("UpdateUIPreferences", mock.Anything, userID, tenantID, 
		userDomain.ThemeDark, userDomain.LanguageEnglish, "America/New_York", "MM/DD/YYYY", "12h", "USD").Return(nil)
	
	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("PUT", "/api/v1/users/123e4567-e89b-12d3-a456-426614174001/preferences/ui", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	
	suite.router.ServeHTTP(resp, req)
	
	assert.Equal(suite.T(), http.StatusOK, resp.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(resp.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "UI preferences updated successfully", response["message"])
	
	suite.service.AssertExpectations(suite.T())
}

// TestUpdateUIPreferencesInvalidBody tests UpdateUIPreferences with invalid request body
func (suite *UserPreferencesHandlerTestSuite) TestUpdateUIPreferencesInvalidBody() {
	req, _ := http.NewRequest("PUT", "/api/v1/users/123e4567-e89b-12d3-a456-426614174001/preferences/ui", bytes.NewBuffer([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	
	suite.router.ServeHTTP(resp, req)
	
	assert.Equal(suite.T(), http.StatusBadRequest, resp.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(resp.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "Bad Request", response["error"])
}

// TestUpdateNotificationPreferences tests the UpdateNotificationPreferences endpoint
func (suite *UserPreferencesHandlerTestSuite) TestUpdateNotificationPreferences() {
	userID, _ := domain.ParseID("123e4567-e89b-12d3-a456-426614174001")
	tenantID, _ := domain.ParseID("123e4567-e89b-12d3-a456-426614174000")
	
	reqBody := UpdateNotificationPreferencesRequest{
		EmailEnabled:         true,
		SMSEnabled:           false,
		PushEnabled:          true,
		PropertyAlerts:       true,
		MaintenanceAlerts:    false,
		FinancialAlerts:      true,
		RentalAlerts:         false,
		MarketingEmails:      false,
		SystemNotifications:  true,
	}
	
	suite.service.On("UpdateNotificationPreferences", mock.Anything, userID, tenantID, 
		true, false, true, true, false, true, false, false, true).Return(nil)
	
	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("PUT", "/api/v1/users/123e4567-e89b-12d3-a456-426614174001/preferences/notifications", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	
	suite.router.ServeHTTP(resp, req)
	
	assert.Equal(suite.T(), http.StatusOK, resp.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(resp.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "Notification preferences updated successfully", response["message"])
	
	suite.service.AssertExpectations(suite.T())
}

// TestAddSavedSearch tests the AddSavedSearch endpoint
func (suite *UserPreferencesHandlerTestSuite) TestAddSavedSearch() {
	userID, _ := domain.ParseID("123e4567-e89b-12d3-a456-426614174001")
	tenantID, _ := domain.ParseID("123e4567-e89b-12d3-a456-426614174000")
	
	reqBody := AddSavedSearchRequest{
		Name:    "Luxury Properties",
		Query:   "luxury property search",
		Filters: map[string]interface{}{"type": "house", "min_price": 500000},
	}

	// Use mock.MatchedBy for filters since JSON unmarshaling converts numbers to float64
	suite.service.On("AddSavedSearch", mock.Anything, userID, tenantID,
		"Luxury Properties", "luxury property search", mock.MatchedBy(func(filters map[string]interface{}) bool {
			return filters["type"] == "house" && (filters["min_price"] == 500000 || filters["min_price"] == float64(500000))
		})).Return(nil)
	
	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", "/api/v1/users/123e4567-e89b-12d3-a456-426614174001/preferences/saved-searches", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	
	suite.router.ServeHTTP(resp, req)
	
	assert.Equal(suite.T(), http.StatusCreated, resp.Code)

	var response map[string]interface{}
	err := json.Unmarshal(resp.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)

	// Check for message in either the top-level or data field
	if msg, ok := response["message"].(string); ok {
		assert.Equal(suite.T(), "Saved search added successfully", msg)
	} else if data, ok := response["data"].(map[string]interface{}); ok {
		assert.Equal(suite.T(), "Saved search added successfully", data["message"])
	} else {
		assert.Contains(suite.T(), response, "message", "Response should contain message field")
	}

	suite.service.AssertExpectations(suite.T())
}

// TestIsUserWorkingNow tests the IsUserWorkingNow endpoint
func (suite *UserPreferencesHandlerTestSuite) TestIsUserWorkingNow() {
	userID, _ := domain.ParseID("123e4567-e89b-12d3-a456-426614174001")
	tenantID, _ := domain.ParseID("123e4567-e89b-12d3-a456-426614174000")
	
	suite.service.On("IsUserWorkingNow", mock.Anything, userID, tenantID).Return(true, nil)
	
	req, _ := http.NewRequest("GET", "/api/v1/users/123e4567-e89b-12d3-a456-426614174001/working-status", nil)
	resp := httptest.NewRecorder()
	
	suite.router.ServeHTTP(resp, req)
	
	assert.Equal(suite.T(), http.StatusOK, resp.Code)

	var response map[string]interface{}
	err := json.Unmarshal(resp.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)

	// Response should be in the data field of the standard wrapper
	data, ok := response["data"].(map[string]interface{})
	if ok {
		assert.Equal(suite.T(), true, data["is_working"])
		assert.Equal(suite.T(), userID.String(), data["user_id"])
	} else {
		// Fallback to checking directly in response
		assert.Contains(suite.T(), response, "is_working")
	}

	suite.service.AssertExpectations(suite.T())
}

// TestGetUsersByTheme tests the GetUsersByTheme endpoint
func (suite *UserPreferencesHandlerTestSuite) TestGetUsersByTheme() {
	tenantID, _ := domain.ParseID("123e4567-e89b-12d3-a456-426614174000")

	preferences := []interface{}{}

	suite.service.On("GetUsersByTheme", mock.Anything, userDomain.ThemeDark, tenantID).Return(preferences, nil)

	req, _ := http.NewRequest("GET", "/api/v1/users/preferences/theme/dark", nil)
	resp := httptest.NewRecorder()

	suite.router.ServeHTTP(resp, req)

	assert.Equal(suite.T(), http.StatusOK, resp.Code)
	suite.service.AssertExpectations(suite.T())
}

// TestBulkUpdateNotifications tests the BulkUpdateNotifications endpoint
func (suite *UserPreferencesHandlerTestSuite) TestBulkUpdateNotifications() {
	tenantID, _ := domain.ParseID("123e4567-e89b-12d3-a456-426614174000")
	userID1, _ := domain.ParseID("123e4567-e89b-12d3-a456-426614174001")
	userID2, _ := domain.ParseID("123e4567-e89b-12d3-a456-426614174002")
	
	reqBody := BulkUpdateNotificationPreferencesRequest{
		UserIDs: []domain.ID{userID1, userID2},
		Preferences: map[string]bool{
			"email_enabled": false,
			"sms_enabled":   true,
		},
	}
	
	suite.service.On("BulkUpdateNotificationPreferences", mock.Anything, reqBody.UserIDs, tenantID, reqBody.Preferences).Return(nil)
	
	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("PUT", "/api/v1/users/preferences/notifications/bulk", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	
	suite.router.ServeHTTP(resp, req)
	
	assert.Equal(suite.T(), http.StatusOK, resp.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(resp.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "Notification preferences updated successfully", response["message"])
	
	suite.service.AssertExpectations(suite.T())
}

// Run the test suite
func TestUserPreferencesHandlerSuite(t *testing.T) {
	suite.Run(t, new(UserPreferencesHandlerTestSuite))
}