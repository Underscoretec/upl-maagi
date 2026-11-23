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

	authDomain "maagi/internal/modules/auth/domain"
	authServices "maagi/internal/modules/auth/application/services"
	authRepos "maagi/internal/modules/auth/infrastructure/repositories"
	"maagi/internal/modules/auth/interfaces/http/handlers"
	userRepos "maagi/internal/modules/user/infrastructure/repositories"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/integration_tests"
	"maagi/internal/shared/infrastructure/logger"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"go.uber.org/zap"
)

// OTPIntegrationTestSuite tests the OTP authentication flow
type OTPIntegrationTestSuite struct {
	suite.Suite
	integration_tests.BaseIntegrationTestSuite
	server     *gin.Engine
	otpService *authServices.OTPService
	otpRepo    *authRepos.OTPRepository
	pool       *pgxpool.Pool
	zapLogger  *zap.Logger
}

func (suite *OTPIntegrationTestSuite) SetupSuite() {
	t := suite.T()

	// Initialize base suite with identity schema
	suite.BaseIntegrationTestSuite.SetupSuite(t, "identity")

	// Create a zap logger for tests
	suite.zapLogger, _ = zap.NewDevelopment()

	// The clone is already goose-migrated (identity + auth schemas, users /
	// roles / sessions / otp_codes tables all exist) — no AutoMigrate needed.

	// Open a pgx pool over the same test container for the sqlc-migrated auth repos.
	pool, err := database.NewPilotPgxPool(context.Background(), suite.TestDB.DSN)
	if err != nil {
		t.Fatalf("Failed to open auth test pgx pool: %v", err)
	}
	suite.pool = pool

	gin.SetMode(gin.TestMode)
}

func (suite *OTPIntegrationTestSuite) SetupTest() {
	t := suite.T()

	// Clean up database before each test
	tablesToClean := []string{
		"identity.users",
		"identity.roles",
		"identity.sessions",
		"identity.otp_codes",
	}
	suite.BaseIntegrationTestSuite.SetupTest(t, tablesToClean)

	// Create real repositories using TestContainer database
	userRepo := userRepos.NewSuperUserRepository(suite.pool)
	sessionRepo := authRepos.NewSessionRepository(suite.pool)
	suite.otpRepo = authRepos.NewOTPRepository(suite.pool).(*authRepos.OTPRepository)

	// Create logger adapter
	loggerAdapter := logger.NewZapLoggerAdapter(suite.zapLogger)

	// Create authentication service
	authService := authServices.NewAuthenticationService(
		userRepo,
		sessionRepo,
		nil, // No tenant repo for integration tests
		"test-jwt-secret",
		time.Hour*24,
		nil, // No event bus for integration tests
		loggerAdapter,
	)

	// Create OTP service with nil SMS service (for testing)
	suite.otpService = authServices.NewOTPService(
		suite.otpRepo,
		userRepo,
		nil, // No SMS service for tests - codes will be logged
		authService,
		loggerAdapter,
	)

	// Create handler
	otpHandler := handlers.NewOTPHandler(suite.otpService)

	// Setup server
	suite.server = gin.New()

	// Setup auth routes manually
	authGroup := suite.server.Group("/api/v1/auth")
	{
		otp := authGroup.Group("/otp")
		{
			otp.POST("/send", otpHandler.SendOTP)
			otp.POST("/verify", otpHandler.VerifyOTP)
			otp.POST("/resend", otpHandler.ResendOTP)
		}
	}
}

func (suite *OTPIntegrationTestSuite) TearDownSuite() {
	t := suite.T()
	if suite.pool != nil {
		suite.pool.Close()
	}
	suite.BaseIntegrationTestSuite.TearDownSuite(t)
}

func (suite *OTPIntegrationTestSuite) TestSendOTPSuccess() {
	reqBody := map[string]interface{}{
		"phone_number": "+14155551234",
		"purpose":      "login",
	}
	body, err := json.Marshal(reqBody)
	assert.NoError(suite.T(), err)

	req, err := http.NewRequest("POST", "/api/v1/auth/otp/send", bytes.NewBuffer(body))
	assert.NoError(suite.T(), err)
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.server.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)

	assert.Equal(suite.T(), true, response["success"])

	data, ok := response["data"].(map[string]interface{})
	assert.True(suite.T(), ok, "response should have data field")

	// Should have session_id and timing info
	assert.NotEmpty(suite.T(), data["session_id"])
	assert.NotNil(suite.T(), data["expires_in"])
	assert.NotNil(suite.T(), data["resend_cooldown"])
	assert.NotNil(suite.T(), data["attempts_allowed"])
}

func (suite *OTPIntegrationTestSuite) TestSendOTPInvalidPhoneNumber() {
	testCases := []struct {
		name          string
		phoneNumber   string
		expectedError string
	}{
		{
			name:          "empty phone number",
			phoneNumber:   "",
			expectedError: "Invalid",
		},
		{
			name:          "too short",
			phoneNumber:   "+123",
			expectedError: "digits",
		},
	}

	for _, tc := range testCases {
		suite.Run(tc.name, func() {
			reqBody := map[string]interface{}{
				"phone_number": tc.phoneNumber,
				"purpose":      "login",
			}
			body, err := json.Marshal(reqBody)
			assert.NoError(suite.T(), err)

			req, err := http.NewRequest("POST", "/api/v1/auth/otp/send", bytes.NewBuffer(body))
			assert.NoError(suite.T(), err)
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			suite.server.ServeHTTP(w, req)

			assert.Equal(suite.T(), http.StatusBadRequest, w.Code)

			var response map[string]interface{}
			err = json.Unmarshal(w.Body.Bytes(), &response)
			assert.NoError(suite.T(), err)

			// Check for error message in response (could be in "message", "error", or "details")
			msg := ""
			if m, ok := response["message"].(string); ok {
				msg = m
			}
			if e, ok := response["error"].(string); ok {
				msg += " " + e
			}
			if d, ok := response["details"].(string); ok {
				msg += " " + d
			}
			assert.Contains(suite.T(), msg, tc.expectedError)
		})
	}
}

func (suite *OTPIntegrationTestSuite) TestSendOTPRateLimiting() {
	phoneNumber := "+14155559999"

	// Send OTPs until rate limited
	// The limit is 3 per hour
	for i := 0; i < 4; i++ {
		// Wait for cooldown between requests (60 seconds in config)
		// For testing, we'll directly create OTPs in the database
		otp, _ := authDomain.NewOTP(phoneNumber, authDomain.OTPPurposeLogin, "127.0.0.1", "test-agent")
		// Set creation time to past to bypass cooldown
		otp.CreatedAt = time.Now().Add(-time.Minute * time.Duration(i+1))
		err := suite.otpRepo.Create(suite.Ctx, otp)
		require.NoError(suite.T(), err)
	}

	// Now try to send another one - should be rate limited
	reqBody := map[string]interface{}{
		"phone_number": phoneNumber,
		"purpose":      "login",
	}
	body, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/v1/auth/otp/send", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.server.ServeHTTP(w, req)

	// Should be rate limited (429 or 400)
	assert.True(suite.T(), w.Code >= 400, "should be rejected due to rate limiting")

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	// Check for rate limit message in response
	msg := ""
	if m, ok := response["message"].(string); ok {
		msg = m
	}
	if e, ok := response["error"].(string); ok {
		msg += " " + e
	}
	// The message says "Too many OTP requests" which contains "many"
	assert.Contains(suite.T(), msg, "many")
}

func (suite *OTPIntegrationTestSuite) TestVerifyOTPSuccess() {
	// First, create an OTP directly in the database
	phoneNumber := "+14155551111"
	otp, err := authDomain.NewOTP(phoneNumber, authDomain.OTPPurposeVerification, "127.0.0.1", "test-agent")
	require.NoError(suite.T(), err)

	err = suite.otpRepo.Create(suite.Ctx, otp)
	require.NoError(suite.T(), err)

	// Now verify the OTP
	reqBody := map[string]interface{}{
		"session_id": otp.SessionID,
		"code":       otp.Code, // Use the actual code
	}
	body, err := json.Marshal(reqBody)
	assert.NoError(suite.T(), err)

	req, err := http.NewRequest("POST", "/api/v1/auth/otp/verify", bytes.NewBuffer(body))
	assert.NoError(suite.T(), err)
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.server.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)

	data, ok := response["data"].(map[string]interface{})
	assert.True(suite.T(), ok)
	assert.Equal(suite.T(), true, data["success"])
}

func (suite *OTPIntegrationTestSuite) TestVerifyOTPInvalidCode() {
	// First, create an OTP
	phoneNumber := "+14155552222"
	otp, err := authDomain.NewOTP(phoneNumber, authDomain.OTPPurposeLogin, "127.0.0.1", "test-agent")
	require.NoError(suite.T(), err)

	err = suite.otpRepo.Create(suite.Ctx, otp)
	require.NoError(suite.T(), err)

	// Try to verify with wrong code
	reqBody := map[string]interface{}{
		"session_id": otp.SessionID,
		"code":       "000000", // Wrong code
	}
	body, err := json.Marshal(reqBody)
	assert.NoError(suite.T(), err)

	req, err := http.NewRequest("POST", "/api/v1/auth/otp/verify", bytes.NewBuffer(body))
	assert.NoError(suite.T(), err)
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.server.ServeHTTP(w, req)

	// The handler returns 401 for verification failures
	assert.Equal(suite.T(), http.StatusUnauthorized, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)

	// Check message contains "Invalid" or verification failure info
	msg := ""
	if m, ok := response["message"].(string); ok {
		msg = m
	}
	assert.Contains(suite.T(), msg, "Invalid")

	// Should have attempts remaining in details
	if details, ok := response["details"].(map[string]interface{}); ok {
		if attemptsRemaining, ok := details["attempts_remaining"].(float64); ok {
			assert.True(suite.T(), attemptsRemaining > 0)
		}
	}
}

func (suite *OTPIntegrationTestSuite) TestVerifyOTPExpired() {
	// Create an expired OTP directly
	phoneNumber := "+14155553333"
	otp, err := authDomain.NewOTP(phoneNumber, authDomain.OTPPurposeLogin, "127.0.0.1", "test-agent")
	require.NoError(suite.T(), err)

	// Set expiration to the past
	otp.ExpiresAt = time.Now().Add(-time.Hour)
	err = suite.otpRepo.Create(suite.Ctx, otp)
	require.NoError(suite.T(), err)

	// Try to verify
	reqBody := map[string]interface{}{
		"session_id": otp.SessionID,
		"code":       otp.Code,
	}
	body, err := json.Marshal(reqBody)
	assert.NoError(suite.T(), err)

	req, err := http.NewRequest("POST", "/api/v1/auth/otp/verify", bytes.NewBuffer(body))
	assert.NoError(suite.T(), err)
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.server.ServeHTTP(w, req)

	// The handler returns 401 for verification failures
	assert.Equal(suite.T(), http.StatusUnauthorized, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)

	// Check message contains "expired"
	msg := ""
	if m, ok := response["message"].(string); ok {
		msg = m
	}
	assert.Contains(suite.T(), msg, "expired")
}

func (suite *OTPIntegrationTestSuite) TestVerifyOTPMaxAttempts() {
	// Create an OTP with max attempts exceeded
	phoneNumber := "+14155554444"
	otp, err := authDomain.NewOTP(phoneNumber, authDomain.OTPPurposeLogin, "127.0.0.1", "test-agent")
	require.NoError(suite.T(), err)

	// Set attempts to max
	otp.Attempts = otp.MaxAttempts
	err = suite.otpRepo.Create(suite.Ctx, otp)
	require.NoError(suite.T(), err)

	// Try to verify
	reqBody := map[string]interface{}{
		"session_id": otp.SessionID,
		"code":       otp.Code,
	}
	body, err := json.Marshal(reqBody)
	assert.NoError(suite.T(), err)

	req, err := http.NewRequest("POST", "/api/v1/auth/otp/verify", bytes.NewBuffer(body))
	assert.NoError(suite.T(), err)
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.server.ServeHTTP(w, req)

	// The handler returns 401 for verification failures
	assert.Equal(suite.T(), http.StatusUnauthorized, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)

	// Check message contains "attempts" or "exceeded"
	msg := ""
	if m, ok := response["message"].(string); ok {
		msg = m
	}
	assert.Contains(suite.T(), msg, "attempts")
}

func (suite *OTPIntegrationTestSuite) TestResendOTP() {
	// First, create an OTP directly
	phoneNumber := "+14155555555"
	otp, err := authDomain.NewOTP(phoneNumber, authDomain.OTPPurposeLogin, "127.0.0.1", "test-agent")
	require.NoError(suite.T(), err)

	// Set creation time to past to bypass cooldown
	otp.CreatedAt = time.Now().Add(-time.Minute * 2)
	err = suite.otpRepo.Create(suite.Ctx, otp)
	require.NoError(suite.T(), err)

	// Try to resend
	reqBody := map[string]interface{}{
		"session_id": otp.SessionID,
	}
	body, err := json.Marshal(reqBody)
	assert.NoError(suite.T(), err)

	req, err := http.NewRequest("POST", "/api/v1/auth/otp/resend", bytes.NewBuffer(body))
	assert.NoError(suite.T(), err)
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.server.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)

	assert.Equal(suite.T(), true, response["success"])

	data, ok := response["data"].(map[string]interface{})
	assert.True(suite.T(), ok)

	// Should have a new session_id
	newSessionID, ok := data["session_id"].(string)
	assert.True(suite.T(), ok)
	assert.NotEmpty(suite.T(), newSessionID)
}

func (suite *OTPIntegrationTestSuite) TestResendOTPInvalidSession() {
	reqBody := map[string]interface{}{
		"session_id": "nonexistent-session-id",
	}
	body, err := json.Marshal(reqBody)
	assert.NoError(suite.T(), err)

	req, err := http.NewRequest("POST", "/api/v1/auth/otp/resend", bytes.NewBuffer(body))
	assert.NoError(suite.T(), err)
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.server.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusNotFound, w.Code)
}

func (suite *OTPIntegrationTestSuite) TestOTPCleanup() {
	// Create some expired OTPs
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		otp, _ := authDomain.NewOTP("+1415555666"+string(rune('0'+i)), authDomain.OTPPurposeLogin, "127.0.0.1", "test")
		otp.ExpiresAt = time.Now().Add(-time.Hour) // Expired
		suite.otpRepo.Create(ctx, otp)
	}

	// Run cleanup
	count, err := suite.otpService.CleanupExpiredOTPs(ctx)
	assert.NoError(suite.T(), err)
	assert.GreaterOrEqual(suite.T(), count, int64(3))
}

// Run the test suite
func TestOTPIntegrationTestSuite(t *testing.T) {
	suite.Run(t, new(OTPIntegrationTestSuite))
}
