package testutils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/modules/user/presentation/handlers"
	"maagi/internal/shared/domain"
)

// APITestClient provides utility methods for testing User Module APIs
type APITestClient struct {
	router   *gin.Engine
	tenantID domain.ID
	userID   domain.ID
	t        *testing.T
}

// NewAPITestClient creates a new API test client
func NewAPITestClient(router *gin.Engine, tenantID, userID domain.ID, t *testing.T) *APITestClient {
	return &APITestClient{
		router:   router,
		tenantID: tenantID,
		userID:   userID,
		t:        t,
	}
}

// APIResponse represents a standardized API response for testing
type APIResponse struct {
	StatusCode int
	Body       []byte
	Headers    http.Header
}

// GetJSONResponse unmarshals response body into provided struct
func (r *APIResponse) GetJSONResponse(v interface{}) error {
	return json.Unmarshal(r.Body, v)
}

// AssertSuccess asserts that the response indicates success (2xx status)
func (r *APIResponse) AssertSuccess(t *testing.T) {
	assert.True(t, r.StatusCode >= 200 && r.StatusCode < 300, 
		"Expected success status code, got %d. Body: %s", r.StatusCode, string(r.Body))
}

// AssertError asserts that the response indicates an error with expected status
func (r *APIResponse) AssertError(t *testing.T, expectedStatus int) {
	assert.Equal(t, expectedStatus, r.StatusCode,
		"Expected status %d, got %d. Body: %s", expectedStatus, r.StatusCode, string(r.Body))
}

// DoRequest performs an HTTP request and returns the response
func (c *APITestClient) DoRequest(method, path string, body interface{}, headers map[string]string) *APIResponse {
	var reqBody io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		require.NoError(c.t, err)
		reqBody = bytes.NewBuffer(jsonBody)
	}
	
	req, err := http.NewRequest(method, path, reqBody)
	require.NoError(c.t, err)
	
	// Set default headers
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Authorization", "Bearer test-token")
	
	// Set custom headers
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	
	resp := httptest.NewRecorder()
	c.router.ServeHTTP(resp, req)
	
	return &APIResponse{
		StatusCode: resp.Code,
		Body:       resp.Body.Bytes(),
		Headers:    resp.Header(),
	}
}

// User Preferences API methods

// GetUserPreferences retrieves user preferences
func (c *APITestClient) GetUserPreferences(userID domain.ID) *APIResponse {
	return c.DoRequest("GET", fmt.Sprintf("/api/v1/users/%s/preferences", userID.String()), nil, nil)
}

// UpdateUIPreferences updates UI preferences
func (c *APITestClient) UpdateUIPreferences(userID domain.ID, req handlers.UpdateUIPreferencesRequest) *APIResponse {
	return c.DoRequest("PUT", fmt.Sprintf("/api/v1/users/%s/preferences/ui", userID.String()), req, nil)
}

// UpdateNotificationPreferences updates notification preferences
func (c *APITestClient) UpdateNotificationPreferences(userID domain.ID, req handlers.UpdateNotificationPreferencesRequest) *APIResponse {
	return c.DoRequest("PUT", fmt.Sprintf("/api/v1/users/%s/preferences/notifications", userID.String()), req, nil)
}

// UpdateWorkingHours updates working hours
func (c *APITestClient) UpdateWorkingHours(userID domain.ID, req handlers.UpdateWorkingHoursRequest) *APIResponse {
	return c.DoRequest("PUT", fmt.Sprintf("/api/v1/users/%s/preferences/working-hours", userID.String()), req, nil)
}

// AddSavedSearch adds a saved search
func (c *APITestClient) AddSavedSearch(userID domain.ID, req handlers.AddSavedSearchRequest) *APIResponse {
	return c.DoRequest("POST", fmt.Sprintf("/api/v1/users/%s/preferences/saved-searches", userID.String()), req, nil)
}

// RemoveSavedSearch removes a saved search
func (c *APITestClient) RemoveSavedSearch(userID domain.ID, searchID string) *APIResponse {
	return c.DoRequest("DELETE", fmt.Sprintf("/api/v1/users/%s/preferences/saved-searches/%s", userID.String(), searchID), nil, nil)
}

// UseSavedSearch marks a saved search as used
func (c *APITestClient) UseSavedSearch(userID domain.ID, searchID string) *APIResponse {
	return c.DoRequest("POST", fmt.Sprintf("/api/v1/users/%s/preferences/saved-searches/%s/use", userID.String(), searchID), nil, nil)
}

// AddRecentSearch adds a recent search
func (c *APITestClient) AddRecentSearch(userID domain.ID, req handlers.AddRecentSearchRequest) *APIResponse {
	return c.DoRequest("POST", fmt.Sprintf("/api/v1/users/%s/preferences/recent-searches", userID.String()), req, nil)
}

// UpdateDashboardLayout updates dashboard layout
func (c *APITestClient) UpdateDashboardLayout(userID domain.ID, req handlers.UpdateDashboardLayoutRequest) *APIResponse {
	return c.DoRequest("PUT", fmt.Sprintf("/api/v1/users/%s/preferences/dashboard-layout", userID.String()), req, nil)
}

// AddFavoriteReport adds a favorite report
func (c *APITestClient) AddFavoriteReport(userID domain.ID, req handlers.AddFavoriteReportRequest) *APIResponse {
	return c.DoRequest("POST", fmt.Sprintf("/api/v1/users/%s/preferences/favorite-reports", userID.String()), req, nil)
}

// RemoveFavoriteReport removes a favorite report
func (c *APITestClient) RemoveFavoriteReport(userID domain.ID, reportID string) *APIResponse {
	return c.DoRequest("DELETE", fmt.Sprintf("/api/v1/users/%s/preferences/favorite-reports/%s", userID.String(), reportID), nil, nil)
}

// IsUserWorkingNow checks if user is currently working
func (c *APITestClient) IsUserWorkingNow(userID domain.ID) *APIResponse {
	return c.DoRequest("GET", fmt.Sprintf("/api/v1/users/%s/working-status", userID.String()), nil, nil)
}

// ResetPreferences resets preferences to defaults
func (c *APITestClient) ResetPreferences(userID domain.ID) *APIResponse {
	return c.DoRequest("POST", fmt.Sprintf("/api/v1/users/%s/preferences/reset", userID.String()), nil, nil)
}

// GetUsersByTheme gets users by theme
func (c *APITestClient) GetUsersByTheme(theme userDomain.Theme) *APIResponse {
	return c.DoRequest("GET", fmt.Sprintf("/api/v1/users/preferences/theme/%s", string(theme)), nil, nil)
}

// GetUsersByLanguage gets users by language
func (c *APITestClient) GetUsersByLanguage(language userDomain.Language) *APIResponse {
	return c.DoRequest("GET", fmt.Sprintf("/api/v1/users/preferences/language/%s", string(language)), nil, nil)
}

// BulkUpdateNotifications performs bulk notification update
func (c *APITestClient) BulkUpdateNotifications(req handlers.BulkUpdateNotificationPreferencesRequest) *APIResponse {
	return c.DoRequest("PUT", "/api/v1/users/preferences/notifications/bulk", req, nil)
}

// User Communication API methods

// TrackCommunication tracks a new communication
func (c *APITestClient) TrackCommunication(userID domain.ID, req handlers.TrackCommunicationRequest) *APIResponse {
	return c.DoRequest("POST", fmt.Sprintf("/api/v1/users/%s/communications", userID.String()), req, nil)
}

// GetUserCommunications retrieves user communications with optional filters
func (c *APITestClient) GetUserCommunications(userID domain.ID, filters map[string]string) *APIResponse {
	path := fmt.Sprintf("/api/v1/users/%s/communications", userID.String())
	if len(filters) > 0 {
		path += "?"
		first := true
		for key, value := range filters {
			if !first {
				path += "&"
			}
			path += fmt.Sprintf("%s=%s", key, value)
			first = false
		}
	}
	return c.DoRequest("GET", path, nil, nil)
}

// MarkCommunicationAsSent marks communication as sent
func (c *APITestClient) MarkCommunicationAsSent(communicationID domain.ID, req handlers.MarkAsSentRequest) *APIResponse {
	return c.DoRequest("PUT", fmt.Sprintf("/api/v1/communications/%s/sent", communicationID.String()), req, nil)
}

// MarkCommunicationAsDelivered marks communication as delivered
func (c *APITestClient) MarkCommunicationAsDelivered(communicationID domain.ID) *APIResponse {
	return c.DoRequest("PUT", fmt.Sprintf("/api/v1/communications/%s/delivered", communicationID.String()), nil, nil)
}

// MarkCommunicationAsRead marks communication as read
func (c *APITestClient) MarkCommunicationAsRead(communicationID domain.ID) *APIResponse {
	return c.DoRequest("PUT", fmt.Sprintf("/api/v1/communications/%s/read", communicationID.String()), nil, nil)
}

// MarkCommunicationAsClicked marks communication as clicked
func (c *APITestClient) MarkCommunicationAsClicked(communicationID domain.ID) *APIResponse {
	return c.DoRequest("PUT", fmt.Sprintf("/api/v1/communications/%s/clicked", communicationID.String()), nil, nil)
}

// MarkCommunicationAsFailed marks communication as failed
func (c *APITestClient) MarkCommunicationAsFailed(communicationID domain.ID, req handlers.MarkAsFailedRequest) *APIResponse {
	return c.DoRequest("PUT", fmt.Sprintf("/api/v1/communications/%s/failed", communicationID.String()), req, nil)
}

// MarkCommunicationAsBounced marks communication as bounced
func (c *APITestClient) MarkCommunicationAsBounced(communicationID domain.ID, req handlers.MarkAsBoucedRequest) *APIResponse {
	return c.DoRequest("PUT", fmt.Sprintf("/api/v1/communications/%s/bounced", communicationID.String()), req, nil)
}

// ScheduleCommunicationRetry schedules communication retry
func (c *APITestClient) ScheduleCommunicationRetry(communicationID domain.ID, req handlers.ScheduleRetryRequest) *APIResponse {
	return c.DoRequest("POST", fmt.Sprintf("/api/v1/communications/%s/retry", communicationID.String()), req, nil)
}

// AddCommunicationAttachment adds attachment to communication
func (c *APITestClient) AddCommunicationAttachment(communicationID domain.ID, req handlers.AddAttachmentRequest) *APIResponse {
	return c.DoRequest("POST", fmt.Sprintf("/api/v1/communications/%s/attachments", communicationID.String()), req, nil)
}

// RemoveCommunicationAttachment removes attachment from communication
func (c *APITestClient) RemoveCommunicationAttachment(communicationID domain.ID, attachmentID string) *APIResponse {
	return c.DoRequest("DELETE", fmt.Sprintf("/api/v1/communications/%s/attachments/%s", communicationID.String(), attachmentID), nil, nil)
}

// AddCommunicationTag adds tag to communication
func (c *APITestClient) AddCommunicationTag(communicationID domain.ID, req handlers.AddTagRequest) *APIResponse {
	return c.DoRequest("POST", fmt.Sprintf("/api/v1/communications/%s/tags", communicationID.String()), req, nil)
}

// RemoveCommunicationTag removes tag from communication
func (c *APITestClient) RemoveCommunicationTag(communicationID domain.ID, tag string) *APIResponse {
	return c.DoRequest("DELETE", fmt.Sprintf("/api/v1/communications/%s/tags/%s", communicationID.String(), tag), nil, nil)
}

// GetCommunicationMetrics gets delivery metrics for communication
func (c *APITestClient) GetCommunicationMetrics(communicationID domain.ID) *APIResponse {
	return c.DoRequest("GET", fmt.Sprintf("/api/v1/communications/%s/metrics", communicationID.String()), nil, nil)
}

// GetCommunicationStatistics gets communication statistics for user
func (c *APITestClient) GetCommunicationStatistics(userID domain.ID, period string) *APIResponse {
	path := fmt.Sprintf("/api/v1/users/%s/communications/stats", userID.String())
	if period != "" {
		path += fmt.Sprintf("?period=%s", period)
	}
	return c.DoRequest("GET", path, nil, nil)
}

// User Activity API methods

// TrackActivity tracks a new activity
func (c *APITestClient) TrackActivity(userID domain.ID, req handlers.TrackActivityRequest) *APIResponse {
	return c.DoRequest("POST", fmt.Sprintf("/api/v1/users/%s/activities", userID.String()), req, nil)
}

// GetUserActivities retrieves activities for user
func (c *APITestClient) GetUserActivities(userID domain.ID, limit, offset int) *APIResponse {
	path := fmt.Sprintf("/api/v1/users/%s/activities?limit=%d&offset=%d", userID.String(), limit, offset)
	return c.DoRequest("GET", path, nil, nil)
}

// GetActivitiesByFilters retrieves activities with filters
func (c *APITestClient) GetActivitiesByFilters(filters map[string]string) *APIResponse {
	path := "/api/v1/activities"
	if len(filters) > 0 {
		path += "?"
		first := true
		for key, value := range filters {
			if !first {
				path += "&"
			}
			path += fmt.Sprintf("%s=%s", key, value)
			first = false
		}
	}
	return c.DoRequest("GET", path, nil, nil)
}

// GetHighRiskActivities retrieves high-risk activities
func (c *APITestClient) GetHighRiskActivities(minRiskScore float64, limit, offset int) *APIResponse {
	path := fmt.Sprintf("/api/v1/activities/high-risk?min_risk_score=%.1f&limit=%d&offset=%d", minRiskScore, limit, offset)
	return c.DoRequest("GET", path, nil, nil)
}

// GetSuspiciousActivities retrieves suspicious activities
func (c *APITestClient) GetSuspiciousActivities(since string) *APIResponse {
	path := "/api/v1/activities/suspicious"
	if since != "" {
		path += fmt.Sprintf("?since=%s", since)
	}
	return c.DoRequest("GET", path, nil, nil)
}

// GetAuditTrail retrieves audit trail for resource
func (c *APITestClient) GetAuditTrail(resourceType, resourceID string) *APIResponse {
	return c.DoRequest("GET", fmt.Sprintf("/api/v1/activities/audit/%s/%s", resourceType, resourceID), nil, nil)
}

// GetUserAnalytics retrieves user activity analytics
func (c *APITestClient) GetUserAnalytics(userID domain.ID, period string) *APIResponse {
	path := fmt.Sprintf("/api/v1/users/%s/activities/analytics", userID.String())
	if period != "" {
		path += fmt.Sprintf("?period=%s", period)
	}
	return c.DoRequest("GET", path, nil, nil)
}

// GetSecurityAnalytics retrieves security analytics
func (c *APITestClient) GetSecurityAnalytics(period string) *APIResponse {
	path := "/api/v1/activities/analytics/security"
	if period != "" {
		path += fmt.Sprintf("?period=%s", period)
	}
	return c.DoRequest("GET", path, nil, nil)
}

// GetPerformanceMetrics retrieves performance metrics
func (c *APITestClient) GetPerformanceMetrics(period string) *APIResponse {
	path := "/api/v1/activities/analytics/performance"
	if period != "" {
		path += fmt.Sprintf("?period=%s", period)
	}
	return c.DoRequest("GET", path, nil, nil)
}

// SearchActivities searches activities
func (c *APITestClient) SearchActivities(query string, filters map[string]string) *APIResponse {
	path := fmt.Sprintf("/api/v1/activities/search?q=%s", query)
	for key, value := range filters {
		path += fmt.Sprintf("&%s=%s", key, value)
	}
	return c.DoRequest("GET", path, nil, nil)
}

// CompleteActivity marks activity as completed
func (c *APITestClient) CompleteActivity(activityID domain.ID) *APIResponse {
	return c.DoRequest("PUT", fmt.Sprintf("/api/v1/activities/%s/complete", activityID.String()), nil, nil)
}

// FailActivity marks activity as failed
func (c *APITestClient) FailActivity(activityID domain.ID, req handlers.FailActivityRequest) *APIResponse {
	return c.DoRequest("PUT", fmt.Sprintf("/api/v1/activities/%s/fail", activityID.String()), req, nil)
}

// AddActivitySecurityFlag adds security flag to activity
func (c *APITestClient) AddActivitySecurityFlag(activityID domain.ID, req handlers.AddSecurityFlagRequest) *APIResponse {
	return c.DoRequest("POST", fmt.Sprintf("/api/v1/activities/%s/security-flags", activityID.String()), req, nil)
}

// DetectSuspiciousActivity detects suspicious activity patterns
func (c *APITestClient) DetectSuspiciousActivity(userID domain.ID, timeWindow string) *APIResponse {
	path := fmt.Sprintf("/api/v1/users/%s/activities/detect-suspicious", userID.String())
	if timeWindow != "" {
		path += fmt.Sprintf("?time_window=%s", timeWindow)
	}
	return c.DoRequest("POST", path, nil, nil)
}

// GenerateComplianceReport generates compliance report
func (c *APITestClient) GenerateComplianceReport(startDate, endDate string) *APIResponse {
	path := "/api/v1/activities/compliance-report"
	params := []string{}
	if startDate != "" {
		params = append(params, fmt.Sprintf("start_date=%s", startDate))
	}
	if endDate != "" {
		params = append(params, fmt.Sprintf("end_date=%s", endDate))
	}
	if len(params) > 0 {
		path += "?" + fmt.Sprintf("%s", params[0])
		for i := 1; i < len(params); i++ {
			path += "&" + params[i]
		}
	}
	return c.DoRequest("GET", path, nil, nil)
}

// Utility methods

// CreateTestPreferences creates test preferences and returns them
func (c *APITestClient) CreateTestPreferences(userID domain.ID) (*userDomain.UserPreferences, error) {
	resp := c.GetUserPreferences(userID)
	resp.AssertSuccess(c.t)
	
	var preferences userDomain.UserPreferences
	err := resp.GetJSONResponse(&preferences)
	return &preferences, err
}

// CreateTestCommunication creates test communication and returns it
func (c *APITestClient) CreateTestCommunication(userID domain.ID) (*userDomain.UserCommunication, error) {
	req := handlers.TrackCommunicationRequest{
		Type:      userDomain.CommunicationTypeWelcome,
		Channel:   userDomain.ChannelEmail,
		Direction: userDomain.DirectionOutbound,
		ToAddress: "test@example.com",
		Subject:   "Test Communication",
		Content:   "Test content",
	}
	
	resp := c.TrackCommunication(userID, req)
	resp.AssertSuccess(c.t)
	
	var communication userDomain.UserCommunication
	err := resp.GetJSONResponse(&communication)
	return &communication, err
}

// CreateTestActivity creates test activity and returns it
func (c *APITestClient) CreateTestActivity(userID domain.ID) (*userDomain.UserActivity, error) {
	req := handlers.TrackActivityRequest{
		Action:      "test_action",
		Resource:    "test_resource",
		Category:    userDomain.ActivityCategoryUser,
		Severity:    userDomain.ActivitySeverityInfo,
		Description: "Test activity",
	}
	
	resp := c.TrackActivity(userID, req)
	resp.AssertSuccess(c.t)
	
	var activity userDomain.UserActivity
	err := resp.GetJSONResponse(&activity)
	return &activity, err
}

// WaitForAsync waits for asynchronous operations to complete
func (c *APITestClient) WaitForAsync(duration time.Duration) {
	time.Sleep(duration)
}

// AssertEventualConsistency repeatedly checks a condition until it's true or timeout
func (c *APITestClient) AssertEventualConsistency(checkFunc func() bool, timeout time.Duration, message string) {
	start := time.Now()
	for time.Since(start) < timeout {
		if checkFunc() {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	c.t.Fatalf("Eventual consistency check failed: %s", message)
}