package handlers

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
	"github.com/stretchr/testify/suite"

	userDomain "maagi/internal/modules/user/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// MockUserCommunicationService is a mock implementation for testing
type MockUserCommunicationService struct {
	mock.Mock
}

func (m *MockUserCommunicationService) TrackCommunication(
	ctx context.Context,
	userID, tenantID sharedDomain.ID,
	commType userDomain.CommunicationType,
	channel userDomain.Channel,
	direction userDomain.Direction,
	toAddress, fromAddress, subject, content string,
) (*userDomain.UserCommunication, error) {
	args := m.Called(ctx, userID, tenantID, commType, channel, direction, toAddress, fromAddress, subject, content)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.UserCommunication), args.Error(1)
}

func (m *MockUserCommunicationService) GetUserCommunications(
	ctx context.Context,
	userID, tenantID sharedDomain.ID,
	filters userDomain.CommunicationFilters,
	limit, offset int,
) ([]*userDomain.UserCommunication, error) {
	args := m.Called(ctx, userID, tenantID, filters, limit, offset)
	return args.Get(0).([]*userDomain.UserCommunication), args.Error(1)
}

func (m *MockUserCommunicationService) MarkAsSent(ctx context.Context, communicationID, tenantID sharedDomain.ID, externalID string) error {
	args := m.Called(ctx, communicationID, tenantID, externalID)
	return args.Error(0)
}


func (m *MockUserCommunicationService) MarkAsFailed(ctx context.Context, communicationID, tenantID sharedDomain.ID, failureReason string) error {
	args := m.Called(ctx, communicationID, tenantID, failureReason)
	return args.Error(0)
}


func (m *MockUserCommunicationService) ScheduleRetry(ctx context.Context, communicationID, tenantID sharedDomain.ID, retryAfter time.Duration) error {
	args := m.Called(ctx, communicationID, tenantID, retryAfter)
	return args.Error(0)
}

func (m *MockUserCommunicationService) AddAttachment(ctx context.Context, communicationID, tenantID sharedDomain.ID, attachment userDomain.Attachment) error {
	args := m.Called(ctx, communicationID, tenantID, attachment)
	return args.Error(0)
}


func (m *MockUserCommunicationService) AddTag(ctx context.Context, communicationID, tenantID sharedDomain.ID, tag string) error {
	args := m.Called(ctx, communicationID, tenantID, tag)
	return args.Error(0)
}

func (m *MockUserCommunicationService) RemoveTag(ctx context.Context, communicationID, tenantID sharedDomain.ID, tag string) error {
	args := m.Called(ctx, communicationID, tenantID, tag)
	return args.Error(0)
}

func (m *MockUserCommunicationService) GetDeliveryMetrics(ctx context.Context, userID, tenantID sharedDomain.ID, timeRange time.Duration) (map[string]interface{}, error) {
	args := m.Called(ctx, userID, tenantID, timeRange)
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockUserCommunicationService) GetCommunicationStatistics(ctx context.Context, userID, tenantID sharedDomain.ID, timeRange time.Duration) (map[string]interface{}, error) {
	args := m.Called(ctx, userID, tenantID, timeRange)
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockUserCommunicationService) SendTemplatedCommunication(ctx context.Context, userID, tenantID sharedDomain.ID, communicationType userDomain.CommunicationType, channel userDomain.Channel, toAddress string, templateName string, variables map[string]interface{}) (*userDomain.UserCommunication, error) {
	args := m.Called(ctx, userID, tenantID, communicationType, channel, toAddress, templateName, variables)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.UserCommunication), args.Error(1)
}

func (m *MockUserCommunicationService) GetCommunicationHistory(ctx context.Context, userID, tenantID sharedDomain.ID, limit, offset int) ([]*userDomain.UserCommunication, error) {
	args := m.Called(ctx, userID, tenantID, limit, offset)
	return args.Get(0).([]*userDomain.UserCommunication), args.Error(1)
}

func (m *MockUserCommunicationService) GetCommunicationThread(ctx context.Context, threadID string, tenantID sharedDomain.ID) ([]*userDomain.UserCommunication, error) {
	args := m.Called(ctx, threadID, tenantID)
	return args.Get(0).([]*userDomain.UserCommunication), args.Error(1)
}

func (m *MockUserCommunicationService) ProcessPendingRetries(ctx context.Context, tenantID sharedDomain.ID) error {
	args := m.Called(ctx, tenantID)
	return args.Error(0)
}

func (m *MockUserCommunicationService) GetEngagementAnalytics(ctx context.Context, userID, tenantID sharedDomain.ID, period time.Time) (map[string]interface{}, error) {
	args := m.Called(ctx, userID, tenantID, period)
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockUserCommunicationService) GetDeliveryAnalytics(ctx context.Context, tenantID sharedDomain.ID, period time.Time) (map[string]interface{}, error) {
	args := m.Called(ctx, tenantID, period)
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockUserCommunicationService) GetChannelPerformance(ctx context.Context, tenantID sharedDomain.ID, period time.Time) (map[string]interface{}, error) {
	args := m.Called(ctx, tenantID, period)
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockUserCommunicationService) SendBulkCommunication(ctx context.Context, userIDs []sharedDomain.ID, tenantID sharedDomain.ID, communicationType userDomain.CommunicationType, channel userDomain.Channel, subject, content string, templateName string, variables map[string]interface{}) ([]sharedDomain.ID, error) {
	args := m.Called(ctx, userIDs, tenantID, communicationType, channel, subject, content, templateName, variables)
	return args.Get(0).([]sharedDomain.ID), args.Error(1)
}

func (m *MockUserCommunicationService) CleanupOldCommunications(ctx context.Context, tenantID sharedDomain.ID, retentionPeriod time.Duration) (int64, error) {
	args := m.Called(ctx, tenantID, retentionPeriod)
	return args.Get(0).(int64), args.Error(1)
}

// Add missing interface methods
func (m *MockUserCommunicationService) SendCommunication(ctx context.Context, userID, tenantID sharedDomain.ID, communicationType userDomain.CommunicationType, channel userDomain.Channel, toAddress string, subject, content string) (*userDomain.UserCommunication, error) {
	args := m.Called(ctx, userID, tenantID, communicationType, channel, toAddress, subject, content)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.UserCommunication), args.Error(1)
}

func (m *MockUserCommunicationService) MarkAsDelivered(ctx context.Context, communicationIDs []sharedDomain.ID, tenantID sharedDomain.ID) error {
	args := m.Called(ctx, communicationIDs, tenantID)
	return args.Error(0)
}

func (m *MockUserCommunicationService) MarkAsRead(ctx context.Context, communicationIDs []sharedDomain.ID, tenantID sharedDomain.ID) error {
	args := m.Called(ctx, communicationIDs, tenantID)
	return args.Error(0)
}

func (m *MockUserCommunicationService) MarkAsClicked(ctx context.Context, communicationID, tenantID sharedDomain.ID, clickedURL string) error {
	args := m.Called(ctx, communicationID, tenantID, clickedURL)
	return args.Error(0)
}

func (m *MockUserCommunicationService) MarkAsBounced(ctx context.Context, communicationID, tenantID sharedDomain.ID, bounceReason string) error {
	args := m.Called(ctx, communicationID, tenantID, bounceReason)
	return args.Error(0)
}

func (m *MockUserCommunicationService) RemoveAttachment(ctx context.Context, communicationID, tenantID sharedDomain.ID, filename string) error {
	args := m.Called(ctx, communicationID, tenantID, filename)
	return args.Error(0)
}

// UserCommunicationHandlerTestSuite is the test suite for UserCommunicationHandler
type UserCommunicationHandlerTestSuite struct {
	suite.Suite
	router  *gin.Engine
	handler *UserCommunicationHandler
	service *MockUserCommunicationService
}

// SetupSuite sets up the test suite
func (suite *UserCommunicationHandlerTestSuite) SetupSuite() {
	gin.SetMode(gin.TestMode)
	suite.service = new(MockUserCommunicationService)
	suite.handler = NewUserCommunicationHandler(suite.service)
	
	suite.router = gin.New()
	
	// Add middleware to set tenant_id and user_id for testing
	suite.router.Use(func(c *gin.Context) {
		tenantID, _ := sharedDomain.ParseID("123e4567-e89b-12d3-a456-426614174000")
		userID, _ := sharedDomain.ParseID("123e4567-e89b-12d3-a456-426614174001")
		c.Set("tenant_id", tenantID)
		c.Set("user_id", userID)
		c.Next()
	})
	
	// Register routes
	v1 := suite.router.Group("/api/v1")
	users := v1.Group("/users")
	comms := v1.Group("/communications")
	
	// User-specific communication routes
	users.POST("/:id/communications", suite.handler.TrackCommunication)
	users.GET("/:id/communications", suite.handler.GetUserCommunications)
	users.GET("/:id/communications/stats", suite.handler.GetCommunicationStatistics)
	
	// Communication management routes
	comms.PUT("/:id/sent", suite.handler.MarkAsSent)
	comms.PUT("/:id/delivered", suite.handler.MarkAsDelivered)
	comms.PUT("/:id/read", suite.handler.MarkAsRead)
	comms.PUT("/:id/clicked", suite.handler.MarkAsClicked)
	comms.PUT("/:id/failed", suite.handler.MarkAsFailed)
	comms.PUT("/:id/bounced", suite.handler.MarkAsBounced)
	comms.POST("/:id/retry", suite.handler.ScheduleRetry)
	comms.POST("/:id/attachments", suite.handler.AddAttachment)
	comms.DELETE("/:id/attachments/:attachmentId", suite.handler.RemoveAttachment)
	comms.POST("/:id/tags", suite.handler.AddTag)
	comms.DELETE("/:id/tags/:tag", suite.handler.RemoveTag)
	comms.GET("/:id/metrics", suite.handler.GetDeliveryMetrics)
}

// SetupTest sets up each test
func (suite *UserCommunicationHandlerTestSuite) SetupTest() {
	suite.service.ExpectedCalls = nil
	suite.service.Calls = nil
}

// TestTrackCommunication tests the TrackCommunication endpoint
func (suite *UserCommunicationHandlerTestSuite) TestTrackCommunication() {
	userID, _ := sharedDomain.ParseID("123e4567-e89b-12d3-a456-426614174001")
	tenantID, _ := sharedDomain.ParseID("123e4567-e89b-12d3-a456-426614174000")
	
	reqBody := TrackCommunicationRequest{
		Type:      userDomain.CommunicationTypeWelcome,
		Channel:   userDomain.ChannelEmail,
		Direction: userDomain.DirectionOutbound,
		ToAddress: "user@example.com",
		Subject:   "Welcome to MAAGI",
		Content:   "Welcome message content",
		Template:  "welcome_template",
		Variables: map[string]interface{}{"name": "John Doe"},
		Priority:  userDomain.PriorityNormal,
		Tags:      []string{"onboarding"},
		Metadata:  map[string]interface{}{"source": "signup"},
	}

	communication := userDomain.NewUserCommunication(
		userID, tenantID,
		reqBody.Type, reqBody.Channel, reqBody.Direction,
		reqBody.ToAddress, reqBody.Subject, reqBody.Content,
	)

	suite.service.On("TrackCommunication", mock.Anything, userID, tenantID,
		reqBody.Type, reqBody.Channel, reqBody.Direction,
		reqBody.ToAddress, "", reqBody.Subject, reqBody.Content).Return(communication, nil)
	
	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", "/api/v1/users/123e4567-e89b-12d3-a456-426614174001/communications", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	
	suite.router.ServeHTTP(resp, req)
	
	assert.Equal(suite.T(), http.StatusCreated, resp.Code)
	suite.service.AssertExpectations(suite.T())
}

// TestTrackCommunicationInvalidUserID tests TrackCommunication with invalid user ID
func (suite *UserCommunicationHandlerTestSuite) TestTrackCommunicationInvalidUserID() {
	reqBody := TrackCommunicationRequest{
		Type:      userDomain.CommunicationTypeWelcome,
		Channel:   userDomain.ChannelEmail,
		Direction: userDomain.DirectionOutbound,
		ToAddress: "user@example.com",
		Subject:   "Welcome",
		Content:   "Welcome message",
	}

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", "/api/v1/users/invalid-id/communications", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	suite.router.ServeHTTP(resp, req)

	assert.Equal(suite.T(), http.StatusBadRequest, resp.Code)

	var response map[string]interface{}
	err := json.Unmarshal(resp.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	// Handler returns "Bad Request" as the error message, not "Invalid user ID"
	assert.Contains(suite.T(), response["error"], "Bad Request")
}

// TestGetUserCommunications tests the GetUserCommunications endpoint
func (suite *UserCommunicationHandlerTestSuite) TestGetUserCommunications() {
	userID, _ := sharedDomain.ParseID("123e4567-e89b-12d3-a456-426614174001")
	tenantID, _ := sharedDomain.ParseID("123e4567-e89b-12d3-a456-426614174000")
	
	communications := []*userDomain.UserCommunication{}
	filters := userDomain.CommunicationFilters{}
	
	suite.service.On("GetUserCommunications", mock.Anything, userID, tenantID, filters, 20, 0).Return(communications, nil)
	
	req, _ := http.NewRequest("GET", "/api/v1/users/123e4567-e89b-12d3-a456-426614174001/communications", nil)
	resp := httptest.NewRecorder()
	
	suite.router.ServeHTTP(resp, req)
	
	assert.Equal(suite.T(), http.StatusOK, resp.Code)
	suite.service.AssertExpectations(suite.T())
}

// TestGetUserCommunicationsWithFilters tests GetUserCommunications with query filters
func (suite *UserCommunicationHandlerTestSuite) TestGetUserCommunicationsWithFilters() {
	userID, _ := sharedDomain.ParseID("123e4567-e89b-12d3-a456-426614174001")
	tenantID, _ := sharedDomain.ParseID("123e4567-e89b-12d3-a456-426614174000")
	
	communications := []*userDomain.UserCommunication{}
	
	// Expected filters based on query parameters
	filters := userDomain.CommunicationFilters{}
	channel := userDomain.ChannelEmail
	filters.Channel = &channel
	status := userDomain.MessageStatusSent
	filters.Status = &status
	commType := userDomain.CommunicationTypeWelcome
	filters.Type = &commType
	
	suite.service.On("GetUserCommunications", mock.Anything, userID, tenantID, filters, 10, 5).Return(communications, nil)
	
	req, _ := http.NewRequest("GET", "/api/v1/users/123e4567-e89b-12d3-a456-426614174001/communications?channel=email&status=sent&type=welcome&limit=10&offset=5", nil)
	resp := httptest.NewRecorder()
	
	suite.router.ServeHTTP(resp, req)
	
	assert.Equal(suite.T(), http.StatusOK, resp.Code)
	suite.service.AssertExpectations(suite.T())
}

// TestMarkAsSent tests the MarkAsSent endpoint
func (suite *UserCommunicationHandlerTestSuite) TestMarkAsSent() {
	communicationID, _ := sharedDomain.ParseID("123e4567-e89b-12d3-a456-426614174002")
	tenantID, _ := sharedDomain.ParseID("123e4567-e89b-12d3-a456-426614174000")
	
	reqBody := MarkAsSentRequest{
		ExternalID: "external-123",
	}
	
	suite.service.On("MarkAsSent", mock.Anything, communicationID, tenantID, "external-123").Return(nil)
	
	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("PUT", "/api/v1/communications/123e4567-e89b-12d3-a456-426614174002/sent", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	
	suite.router.ServeHTTP(resp, req)
	
	assert.Equal(suite.T(), http.StatusOK, resp.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(resp.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "Communication marked as sent", response["message"])
	
	suite.service.AssertExpectations(suite.T())
}

// TestMarkAsDelivered tests the MarkAsDelivered endpoint
func (suite *UserCommunicationHandlerTestSuite) TestMarkAsDelivered() {
	communicationID, _ := sharedDomain.ParseID("123e4567-e89b-12d3-a456-426614174002")
	tenantID, _ := sharedDomain.ParseID("123e4567-e89b-12d3-a456-426614174000")

	// Handler passes communicationID as a slice
	suite.service.On("MarkAsDelivered", mock.Anything, []sharedDomain.ID{communicationID}, tenantID).Return(nil)

	req, _ := http.NewRequest("PUT", "/api/v1/communications/123e4567-e89b-12d3-a456-426614174002/delivered", nil)
	resp := httptest.NewRecorder()

	suite.router.ServeHTTP(resp, req)

	assert.Equal(suite.T(), http.StatusOK, resp.Code)

	var response map[string]interface{}
	err := json.Unmarshal(resp.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "Communication marked as delivered", response["message"])

	suite.service.AssertExpectations(suite.T())
}

// TestScheduleRetry tests the ScheduleRetry endpoint
func (suite *UserCommunicationHandlerTestSuite) TestScheduleRetry() {
	communicationID, _ := sharedDomain.ParseID("123e4567-e89b-12d3-a456-426614174002")
	tenantID, _ := sharedDomain.ParseID("123e4567-e89b-12d3-a456-426614174000")
	
	reqBody := ScheduleRetryRequest{
		RetryAfterMinutes: 30,
	}
	
	expectedDuration := 30 * time.Minute
	suite.service.On("ScheduleRetry", mock.Anything, communicationID, tenantID, expectedDuration).Return(nil)
	
	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", "/api/v1/communications/123e4567-e89b-12d3-a456-426614174002/retry", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	
	suite.router.ServeHTTP(resp, req)
	
	assert.Equal(suite.T(), http.StatusOK, resp.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(resp.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "Retry scheduled successfully", response["message"])
	
	suite.service.AssertExpectations(suite.T())
}

// TestAddAttachment tests the AddAttachment endpoint
func (suite *UserCommunicationHandlerTestSuite) TestAddAttachment() {
	communicationID, _ := sharedDomain.ParseID("123e4567-e89b-12d3-a456-426614174002")
	tenantID, _ := sharedDomain.ParseID("123e4567-e89b-12d3-a456-426614174000")
	
	reqBody := AddAttachmentRequest{
		FileName:    "contract.pdf",
		ContentType: "application/pdf",
		URL:         "https://storage.example.com/contract.pdf",
		StoragePath: "/storage/contracts/contract.pdf",
		Size:        1024000,
	}
	
	expectedAttachment := userDomain.Attachment{
		FileName:    "contract.pdf",
		ContentType: "application/pdf",
		URL:         "https://storage.example.com/contract.pdf",
		StoragePath: "/storage/contracts/contract.pdf",
		Size:        1024000,
	}
	
	suite.service.On("AddAttachment", mock.Anything, communicationID, tenantID, expectedAttachment).Return(nil)
	
	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", "/api/v1/communications/123e4567-e89b-12d3-a456-426614174002/attachments", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	
	suite.router.ServeHTTP(resp, req)
	
	assert.Equal(suite.T(), http.StatusOK, resp.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(resp.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "Attachment added successfully", response["message"])
	
	suite.service.AssertExpectations(suite.T())
}

// TestGetDeliveryMetrics tests the GetDeliveryMetrics endpoint
func (suite *UserCommunicationHandlerTestSuite) TestGetDeliveryMetrics() {
	communicationID, _ := sharedDomain.ParseID("123e4567-e89b-12d3-a456-426614174002")
	tenantID, _ := sharedDomain.ParseID("123e4567-e89b-12d3-a456-426614174000")

	expectedMetrics := map[string]interface{}{
		"sent_at":              "2025-08-12T20:30:00Z",
		"delivery_time_seconds": 30,
		"read_time_seconds":     300,
		"retry_count":          0,
		"status":               "delivered",
	}

	suite.service.On("GetDeliveryMetrics", mock.Anything, communicationID, tenantID, mock.AnythingOfType("time.Duration")).Return(expectedMetrics, nil)

	req, _ := http.NewRequest("GET", "/api/v1/communications/123e4567-e89b-12d3-a456-426614174002/metrics", nil)
	resp := httptest.NewRecorder()

	suite.router.ServeHTTP(resp, req)

	assert.Equal(suite.T(), http.StatusOK, resp.Code)

	var response map[string]interface{}
	err := json.Unmarshal(resp.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	// Response is wrapped in success envelope with "data" field
	data := response["data"].(map[string]interface{})
	assert.Equal(suite.T(), expectedMetrics["status"], data["status"])

	suite.service.AssertExpectations(suite.T())
}

// TestGetCommunicationStatistics tests the GetCommunicationStatistics endpoint
func (suite *UserCommunicationHandlerTestSuite) TestGetCommunicationStatistics() {
	userID, _ := sharedDomain.ParseID("123e4567-e89b-12d3-a456-426614174001")
	tenantID, _ := sharedDomain.ParseID("123e4567-e89b-12d3-a456-426614174000")

	expectedStats := map[string]interface{}{
		"total_sent":    150,
		"delivery_rate": 98.5,
		"open_rate":     45.2,
		"click_rate":    12.8,
		"bounce_rate":   1.5,
		"by_channel": map[string]interface{}{
			"email": 120,
			"sms":   25,
			"push":  5,
		},
	}

	suite.service.On("GetCommunicationStatistics", mock.Anything, userID, tenantID, mock.AnythingOfType("time.Duration")).Return(expectedStats, nil)

	req, _ := http.NewRequest("GET", "/api/v1/users/123e4567-e89b-12d3-a456-426614174001/communications/stats?period=30d", nil)
	resp := httptest.NewRecorder()

	suite.router.ServeHTTP(resp, req)

	assert.Equal(suite.T(), http.StatusOK, resp.Code)

	var response map[string]interface{}
	err := json.Unmarshal(resp.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	// Response is wrapped in success envelope with "data" field
	data := response["data"].(map[string]interface{})
	assert.Equal(suite.T(), float64(150), data["total_sent"])

	suite.service.AssertExpectations(suite.T())
}

// Run the test suite
func TestUserCommunicationHandlerSuite(t *testing.T) {
	suite.Run(t, new(UserCommunicationHandlerTestSuite))
}