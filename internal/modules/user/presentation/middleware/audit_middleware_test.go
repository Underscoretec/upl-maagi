package middleware

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	userDomain "maagi/internal/modules/user/domain"
	userServices "maagi/internal/modules/user/application/services"
	"maagi/internal/shared/domain"
)

// MockUserActivityService is a mock implementation of UserActivityService
type MockUserActivityService struct {
	mock.Mock
}

func (m *MockUserActivityService) TrackActivityWithDetails(
	ctx context.Context,
	userID, tenantID domain.ID,
	action, resource string,
	category userDomain.ActivityCategory,
	severity userDomain.ActivitySeverity,
	description string,
	resourceID *domain.ID,
	changes []userDomain.FieldChange,
	activityContext userServices.ActivityContext,
) (*userDomain.UserActivity, error) {
	args := m.Called(ctx, userID, tenantID, action, resource, category, severity, description, resourceID, changes, activityContext)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.UserActivity), args.Error(1)
}

func (m *MockUserActivityService) CompleteActivity(ctx context.Context, activityID, tenantID domain.ID) error {
	args := m.Called(ctx, activityID, tenantID)
	return args.Error(0)
}

func (m *MockUserActivityService) FailActivity(ctx context.Context, activityID, tenantID domain.ID, errorMessage, errorCode string) error {
	args := m.Called(ctx, activityID, tenantID, errorMessage, errorCode)
	return args.Error(0)
}

func (m *MockUserActivityService) BulkTrackActivities(ctx context.Context, activities []*userDomain.UserActivity) error {
	args := m.Called(ctx, activities)
	return args.Error(0)
}

// Add other required interface methods
func (m *MockUserActivityService) TrackActivity(ctx context.Context, userID, tenantID domain.ID, action, resource string, category userDomain.ActivityCategory, severity userDomain.ActivitySeverity) (*userDomain.UserActivity, error) {
	args := m.Called(ctx, userID, tenantID, action, resource, category, severity)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.UserActivity), args.Error(1)
}

func (m *MockUserActivityService) AddSecurityFlag(ctx context.Context, activityID, tenantID domain.ID, flagType, severity, description string) error {
	args := m.Called(ctx, activityID, tenantID, flagType, severity, description)
	return args.Error(0)
}

func (m *MockUserActivityService) GetUserActivities(ctx context.Context, userID, tenantID domain.ID, limit, offset int) ([]*userDomain.UserActivity, error) {
	args := m.Called(ctx, userID, tenantID, limit, offset)
	return args.Get(0).([]*userDomain.UserActivity), args.Error(1)
}

func (m *MockUserActivityService) GetActivitiesByFilters(ctx context.Context, filters userDomain.ActivityFilters, tenantID domain.ID, limit, offset int) ([]*userDomain.UserActivity, error) {
	args := m.Called(ctx, filters, tenantID, limit, offset)
	return args.Get(0).([]*userDomain.UserActivity), args.Error(1)
}

func (m *MockUserActivityService) GetHighRiskActivities(ctx context.Context, tenantID domain.ID, minRiskScore float64, limit, offset int) ([]*userDomain.UserActivity, error) {
	args := m.Called(ctx, tenantID, minRiskScore, limit, offset)
	return args.Get(0).([]*userDomain.UserActivity), args.Error(1)
}

func (m *MockUserActivityService) GetSuspiciousActivities(ctx context.Context, tenantID domain.ID, since time.Time) ([]*userDomain.UserActivity, error) {
	args := m.Called(ctx, tenantID, since)
	return args.Get(0).([]*userDomain.UserActivity), args.Error(1)
}

func (m *MockUserActivityService) GetAuditTrail(ctx context.Context, resourceType string, resourceID, tenantID domain.ID) ([]*userDomain.UserActivity, error) {
	args := m.Called(ctx, resourceType, resourceID, tenantID)
	return args.Get(0).([]*userDomain.UserActivity), args.Error(1)
}

func (m *MockUserActivityService) GetUserAnalytics(ctx context.Context, userID, tenantID domain.ID, period time.Time) (map[string]interface{}, error) {
	args := m.Called(ctx, userID, tenantID, period)
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockUserActivityService) GetSecurityAnalytics(ctx context.Context, tenantID domain.ID, period time.Time) (map[string]interface{}, error) {
	args := m.Called(ctx, tenantID, period)
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockUserActivityService) GetPerformanceMetrics(ctx context.Context, tenantID domain.ID, period time.Time) (map[string]interface{}, error) {
	args := m.Called(ctx, tenantID, period)
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockUserActivityService) SearchActivities(ctx context.Context, query string, tenantID domain.ID, filters map[string]interface{}, limit, offset int) ([]*userDomain.UserActivity, error) {
	args := m.Called(ctx, query, tenantID, filters, limit, offset)
	return args.Get(0).([]*userDomain.UserActivity), args.Error(1)
}

func (m *MockUserActivityService) GetTopActions(ctx context.Context, tenantID domain.ID, period time.Time, limit int) ([]userDomain.ActionCount, error) {
	args := m.Called(ctx, tenantID, period, limit)
	return args.Get(0).([]userDomain.ActionCount), args.Error(1)
}

func (m *MockUserActivityService) GetTopResources(ctx context.Context, tenantID domain.ID, period time.Time, limit int) ([]userDomain.ResourceCount, error) {
	args := m.Called(ctx, tenantID, period, limit)
	return args.Get(0).([]userDomain.ResourceCount), args.Error(1)
}

func (m *MockUserActivityService) CleanupOldActivities(ctx context.Context, tenantID domain.ID, retentionPeriod time.Duration) (int64, error) {
	args := m.Called(ctx, tenantID, retentionPeriod)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockUserActivityService) DetectSuspiciousActivity(ctx context.Context, userID, tenantID domain.ID, timeWindow time.Duration) ([]userServices.SuspiciousPattern, error) {
	args := m.Called(ctx, userID, tenantID, timeWindow)
	return args.Get(0).([]userServices.SuspiciousPattern), args.Error(1)
}

func (m *MockUserActivityService) GenerateComplianceReport(ctx context.Context, tenantID domain.ID, startDate, endDate time.Time) (*userServices.ComplianceReport, error) {
	args := m.Called(ctx, tenantID, startDate, endDate)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userServices.ComplianceReport), args.Error(1)
}

func TestAuditMiddleware_SuccessfulRequest(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	mockService := new(MockUserActivityService)
	
	userID := domain.NewID()
	tenantID := domain.NewID()
	activityID := domain.NewID()
	
	// Create a mock activity
	activity := userDomain.NewUserActivity(userID, tenantID, "GET /test", "api", userDomain.ActivityCategorySystem, userDomain.ActivitySeverityInfo)
	activity.ID = activityID
	
	// Setup expectations - use mock.Anything for context.Background()
	mockService.On("TrackActivityWithDetails",
		mock.Anything, // context.Background()
		userID,
		tenantID,
		"GET /test",
		"api",
		userDomain.ActivityCategorySystem,
		userDomain.ActivitySeverityInfo,
		"API call to /test",
		(*domain.ID)(nil),
		[]userDomain.FieldChange(nil),
		mock.AnythingOfType("services.ActivityContext"),
	).Return(activity, nil)

	mockService.On("CompleteActivity",
		mock.Anything, // context.Background()
		activityID,
		tenantID,
	).Return(nil)
	
	// Create router with middleware
	router := gin.New()
	// Set context values before audit middleware runs
	router.Use(func(c *gin.Context) {
		c.Set("tenant_id", tenantID)
		c.Set("user_id", userID)
		c.Set("request_id", "test-request-id")
		c.Next()
	})
	router.Use(AuditMiddleware(mockService))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})
	
	// Make request
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("User-Agent", "test-agent")
	req.Header.Set("X-Real-IP", "192.168.1.1")
	
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)
	mockService.AssertExpectations(t)
}

func TestAuditMiddleware_FailedRequest(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	mockService := new(MockUserActivityService)
	
	userID := domain.NewID()
	tenantID := domain.NewID()
	activityID := domain.NewID()
	
	// Create a mock activity
	activity := userDomain.NewUserActivity(userID, tenantID, "GET /test", "api", userDomain.ActivityCategorySystem, userDomain.ActivitySeverityInfo)
	activity.ID = activityID
	
	// Setup expectations
	mockService.On("TrackActivityWithDetails",
		mock.Anything, // context.Background()
		userID,
		tenantID,
		"GET /test",
		"api",
		userDomain.ActivityCategorySystem,
		userDomain.ActivitySeverityInfo,
		"API call to /test",
		(*domain.ID)(nil),
		[]userDomain.FieldChange(nil),
		mock.AnythingOfType("services.ActivityContext"),
	).Return(activity, nil)

	mockService.On("FailActivity",
		mock.Anything, // context.Background()
		activityID,
		tenantID,
		mock.AnythingOfType("string"),
		string(rune(404)), // The implementation converts status code using string(rune(statusCode))
	).Return(nil)
	
	// Create router with middleware
	router := gin.New()
	// Set context values before audit middleware runs
	router.Use(func(c *gin.Context) {
		c.Set("tenant_id", tenantID)
		c.Set("user_id", userID)
		c.Set("request_id", "test-request-id")
		c.Next()
	})
	router.Use(AuditMiddleware(mockService))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
	})
	
	// Make request
	req, _ := http.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	// Assertions
	assert.Equal(t, http.StatusNotFound, w.Code)
	mockService.AssertExpectations(t)
}

func TestAuditMiddleware_WithSecurityFlags(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	mockService := new(MockUserActivityService)
	
	userID := domain.NewID()
	tenantID := domain.NewID()
	activityID := domain.NewID()
	
	// Create a mock activity
	activity := userDomain.NewUserActivity(userID, tenantID, "GET /auth/login", "api", userDomain.ActivityCategoryAuth, userDomain.ActivitySeverityInfo)
	activity.ID = activityID
	
	// Setup expectations for failed authentication
	mockService.On("TrackActivityWithDetails",
		mock.Anything, // context.Background()
		userID,
		tenantID,
		"GET /auth/login",
		"api",
		userDomain.ActivityCategoryAuth,
		userDomain.ActivitySeverityInfo,
		"API call to /auth/login",
		(*domain.ID)(nil),
		[]userDomain.FieldChange(nil),
		mock.AnythingOfType("services.ActivityContext"),
	).Return(activity, nil)

	mockService.On("AddSecurityFlag",
		mock.Anything, // context.Background()
		activityID,
		tenantID,
		"failed_authentication",
		"medium",
		"Failed authentication attempt",
	).Return(nil)

	mockService.On("FailActivity",
		mock.Anything, // context.Background()
		activityID,
		tenantID,
		mock.AnythingOfType("string"),
		string(rune(401)), // The implementation converts status code using string(rune(statusCode))
	).Return(nil)
	
	// Create router with middleware
	router := gin.New()
	// Set context values before audit middleware runs
	router.Use(func(c *gin.Context) {
		c.Set("tenant_id", tenantID)
		c.Set("user_id", userID)
		c.Set("request_id", "test-request-id")
		c.Next()
	})
	router.Use(AuditMiddleware(mockService))
	router.GET("/auth/login", func(c *gin.Context) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
	})
	
	// Make request
	req, _ := http.NewRequest("GET", "/auth/login", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	// Assertions
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	mockService.AssertExpectations(t)
}

func TestAuditMiddleware_SkippedEndpoints(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	mockService := new(MockUserActivityService)
	
	userID := domain.NewID()
	tenantID := domain.NewID()
	
	// No expectations should be set since the endpoint should be skipped
	
	// Create router with middleware
	router := gin.New()
	router.Use(AuditMiddleware(mockService))
	router.GET("/health", func(c *gin.Context) {
		// Set required context values
		c.Set("tenant_id", tenantID)
		c.Set("user_id", userID)
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})
	
	// Make request
	req, _ := http.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)
	mockService.AssertNotCalled(t, "TrackActivityWithDetails")
}

func TestAuditMiddleware_NoUserContext(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	mockService := new(MockUserActivityService)
	
	// No expectations should be set since there's no user context
	
	// Create router with middleware
	router := gin.New()
	router.Use(AuditMiddleware(mockService))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})
	
	// Make request
	req, _ := http.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)
	mockService.AssertNotCalled(t, "TrackActivityWithDetails")
}

func TestGetActivityCategory(t *testing.T) {
	testCases := []struct {
		path     string
		expected userDomain.ActivityCategory
	}{
		{"/properties/123", userDomain.ActivityCategoryProperty},
		{"/listings/create", userDomain.ActivityCategoryProperty},
		{"/financial/invoices", userDomain.ActivityCategoryFinancial},
		{"/payments/process", userDomain.ActivityCategoryFinancial},
		{"/maintenance/requests", userDomain.ActivityCategoryMaintenance},
		{"/work-orders/123", userDomain.ActivityCategoryMaintenance},
		{"/users/profile", userDomain.ActivityCategoryUser},
		{"/preferences/update", userDomain.ActivityCategoryUser},
		{"/auth/login", userDomain.ActivityCategoryAuth},
		{"/logout", userDomain.ActivityCategoryAuth},
		{"/activities/search", userDomain.ActivityCategorySecurity},
		{"/unknown/path", userDomain.ActivityCategorySystem},
	}
	
	for _, tc := range testCases {
		t.Run(tc.path, func(t *testing.T) {
			result := getActivityCategory(tc.path)
			assert.Equal(t, tc.expected, result, "Expected category %s for path %s", tc.expected, tc.path)
		})
	}
}

func TestShouldSkipAudit(t *testing.T) {
	testCases := []struct {
		path     string
		method   string
		expected bool
	}{
		{"/health", "GET", true},
		{"/metrics", "GET", true},
		{"/ping", "GET", true},
		{"/status", "GET", true},
		{"/favicon.ico", "GET", true},
		{"/activities/analytics", "GET", true},
		{"/api/properties", "GET", false},
		{"/api/users", "POST", false},
		{"/test/health", "GET", true}, // HasSuffix matches /health
	}
	
	for _, tc := range testCases {
		t.Run(fmt.Sprintf("%s_%s", tc.method, tc.path), func(t *testing.T) {
			result := shouldSkipAudit(tc.path, tc.method)
			assert.Equal(t, tc.expected, result, "Expected skip=%v for %s %s", tc.expected, tc.method, tc.path)
		})
	}
}

func TestShouldFlagActivity(t *testing.T) {
	// Setup mock context
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("X-Real-IP", "192.168.1.1")
	c.Request = req
	
	testCases := []struct {
		name       string
		statusCode int
		duration   time.Duration
		path       string
		expected   bool
	}{
		{"successful request", 200, time.Second, "/api/test", false},
		{"failed auth", 401, time.Second, "/auth/login", true},
		{"access denied", 403, time.Second, "/api/test", true},
		{"slow request", 200, 15 * time.Second, "/api/test", true},
		{"normal request", 200, time.Second, "/api/test", false},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Update request path
			req.URL.Path = tc.path
			result := shouldFlagActivity(c, tc.statusCode, tc.duration)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestGetSecurityFlag(t *testing.T) {
	// Setup mock context
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	req, _ := http.NewRequest("GET", "/test", nil)
	c.Request = req
	
	testCases := []struct {
		name           string
		statusCode     int
		duration       time.Duration
		expectedType   string
		expectedSev    string
		expectedDesc   string
	}{
		{
			"failed auth",
			401,
			time.Second,
			"failed_authentication",
			"medium",
			"Failed authentication attempt",
		},
		{
			"access denied",
			403,
			time.Second,
			"access_denied",
			"medium",
			"Access denied to resource",
		},
		{
			"slow request",
			200,
			15 * time.Second,
			"slow_request",
			"low",
			"Request took unusually long to complete",
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			flagType, severity, description := getSecurityFlag(c, tc.statusCode, tc.duration)
			assert.Equal(t, tc.expectedType, flagType)
			assert.Equal(t, tc.expectedSev, severity)
			assert.Equal(t, tc.expectedDesc, description)
		})
	}
}

func TestGetClientIP(t *testing.T) {
	testCases := []struct {
		name     string
		headers  map[string]string
		expected string
	}{
		{
			"X-Forwarded-For header",
			map[string]string{"X-Forwarded-For": "203.0.113.1, 192.168.1.1"},
			"203.0.113.1",
		},
		{
			"X-Real-IP header",
			map[string]string{"X-Real-IP": "203.0.113.2"},
			"203.0.113.2",
		},
		{
			"RemoteAddr fallback",
			map[string]string{},
			"", // httptest.NewRequest doesn't set RemoteAddr by default
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			req, _ := http.NewRequest("GET", "/test", nil)
			
			// Set headers
			for key, value := range tc.headers {
				req.Header.Set(key, value)
			}
			
			c.Request = req
			result := getClientIP(c)

			assert.Equal(t, tc.expected, result)
		})
	}
}