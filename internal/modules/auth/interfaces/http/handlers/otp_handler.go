package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"maagi/internal/modules/auth/application/services"
	authDomain "maagi/internal/modules/auth/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// OTPHandler handles OTP-based authentication HTTP requests
type OTPHandler struct {
	otpService         *services.OTPService
	tenantNameResolver TenantNameResolver
}

// NewOTPHandler creates a new OTP handler
func NewOTPHandler(otpService *services.OTPService, opts ...func(*OTPHandler)) *OTPHandler {
	h := &OTPHandler{
		otpService: otpService,
	}
	for _, opt := range opts {
		opt(h)
	}
	return h
}

// WithOTPTenantNameResolver sets the tenant name resolver on the OTP handler
func WithOTPTenantNameResolver(r TenantNameResolver) func(*OTPHandler) {
	return func(h *OTPHandler) {
		h.tenantNameResolver = r
	}
}

// SendOTPRequest represents the request body for sending an OTP
type SendOTPRequest struct {
	PhoneNumber string `json:"phone_number" binding:"required"`
	Purpose     string `json:"purpose,omitempty"` // login, verification, password_reset
}

// VerifyOTPRequest represents the request body for verifying an OTP
type VerifyOTPRequest struct {
	SessionID string `json:"session_id" binding:"required"`
	Code      string `json:"code" binding:"required,len=6"`
	// UserID is the account chosen when several accounts share the phone number.
	UserID string `json:"user_id,omitempty"`
}

// ResendOTPRequest represents the request body for resending an OTP
type ResendOTPRequest struct {
	SessionID string `json:"session_id" binding:"required"`
}

// SendOTP handles POST /api/v1/auth/otp/send
// @Summary Send OTP code
// @Description Sends a one-time password to the specified phone number.
// @Description Rate limited to 3 OTPs per hour per phone number.
// @Tags auth
// @Accept json
// @Produce json
// @Param request body SendOTPRequest true "OTP send request"
// @Success 200 {object} presentation.SuccessResponse{data=services.SendOTPResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 429 {object} presentation.APIErrorResponse
// @Router /api/v1/auth/otp/send [post]
func (h *OTPHandler) SendOTP(c *gin.Context) {
	var req SendOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"INVALID_REQUEST", "Invalid request payload", nil)
		return
	}

	// Map purpose string to domain type
	purpose := authDomain.OTPPurposeLogin
	switch req.Purpose {
	case "verification":
		purpose = authDomain.OTPPurposeVerification
	case "password_reset":
		purpose = authDomain.OTPPurposePasswordReset
	}

	// Get client info
	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	// Send OTP
	response, err := h.otpService.SendOTP(c.Request.Context(), services.SendOTPRequest{
		PhoneNumber: req.PhoneNumber,
		Purpose:     purpose,
		IPAddress:   ipAddress,
		UserAgent:   userAgent,
	})

	if err != nil {
		// Handle specific error types
		switch err {
		case authDomain.ErrOTPRateLimited:
			presentation.SendErrorResponseWithCode(c, http.StatusTooManyRequests,
				"RATE_LIMITED", "Too many OTP requests. Please try again later.", nil)
			return
		case authDomain.ErrOTPCooldownActive:
			presentation.SendErrorResponseWithCode(c, http.StatusTooManyRequests,
				"COOLDOWN_ACTIVE", "Please wait before requesting another code.", nil)
			return
		}

		// Check for validation errors
		if validationErr, ok := err.(*domain.ValidationError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"VALIDATION_ERROR", validationErr.Error(), nil)
			return
		}

		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to send OTP", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Verification code sent successfully", response)
}

// VerifyOTP handles POST /api/v1/auth/otp/verify
// @Summary Verify OTP code
// @Description Verifies the one-time password and returns authentication tokens if successful.
// @Description Limited to 5 attempts per OTP.
// @Tags auth
// @Accept json
// @Produce json
// @Param request body VerifyOTPRequest true "OTP verification request"
// @Success 200 {object} presentation.SuccessResponse{data=services.VerifyOTPResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Router /api/v1/auth/otp/verify [post]
func (h *OTPHandler) VerifyOTP(c *gin.Context) {
	var req VerifyOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"INVALID_REQUEST", "Invalid request payload", nil)
		return
	}

	// Get client info
	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	// Verify OTP
	response, err := h.otpService.VerifyOTP(c.Request.Context(), services.VerifyOTPRequest{
		SessionID: req.SessionID,
		Code:      req.Code,
		UserID:    req.UserID,
		IPAddress: ipAddress,
		UserAgent: userAgent,
	})

	if err != nil {
		if sendPortalNotAvailable(c, err) {
			return
		}
		if sendTenantNotActive(c, err) {
			return
		}
		if sendPhoneSignInRefused(c, err) {
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to verify OTP", err)
		return
	}

	// Return response based on verification result
	if !response.Success {
		// Verification failed but not an error - invalid code, expired, etc.
		statusCode := http.StatusUnauthorized
		errorCode := "VERIFICATION_FAILED"

		// For failed verification, return the response with success=false
		// which includes attempts_remaining and message
		c.JSON(statusCode, presentation.APIErrorResponse{
			Error:   http.StatusText(statusCode),
			Code:    errorCode,
			Message: response.Message,
			Details: map[string]interface{}{
				"attempts_remaining": response.AttemptsRemaining,
			},
		})
		return
	}

	// Enrich response with tenant_name if user data is available
	if h.tenantNameResolver != nil {
		if userData, ok := response.User.(map[string]interface{}); ok {
			if tenantID, ok := userData["tenant_id"].(string); ok && tenantID != "" {
				parsedID, err := domain.ParseID(tenantID)
				if err == nil {
					userData["tenant_name"] = h.tenantNameResolver.GetTenantName(c.Request.Context(), parsedID)
				}
			}
		}
	}

	// Successful verification
	presentation.SendSuccessResponse(c, http.StatusOK, response.Message, response)
}

// ResendOTP handles POST /api/v1/auth/otp/resend
// @Summary Resend OTP code
// @Description Resends a new OTP code for an existing session.
// @Description Subject to rate limiting (60 second cooldown between resends).
// @Tags auth
// @Accept json
// @Produce json
// @Param request body ResendOTPRequest true "OTP resend request"
// @Success 200 {object} presentation.SuccessResponse{data=services.SendOTPResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 429 {object} presentation.APIErrorResponse
// @Router /api/v1/auth/otp/resend [post]
func (h *OTPHandler) ResendOTP(c *gin.Context) {
	var req ResendOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"INVALID_REQUEST", "Invalid request payload", nil)
		return
	}

	// Get client info
	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	// Resend OTP
	response, err := h.otpService.ResendOTP(c.Request.Context(), req.SessionID, ipAddress, userAgent)
	if err != nil {
		// Handle specific error types
		switch err {
		case authDomain.ErrOTPRateLimited:
			presentation.SendErrorResponseWithCode(c, http.StatusTooManyRequests,
				"RATE_LIMITED", "Too many OTP requests. Please try again later.", nil)
			return
		case authDomain.ErrOTPCooldownActive:
			presentation.SendErrorResponseWithCode(c, http.StatusTooManyRequests,
				"COOLDOWN_ACTIVE", "Please wait before requesting another code.", nil)
			return
		}

		// Check for not found error
		if _, ok := err.(*domain.NotFoundError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound,
				"SESSION_NOT_FOUND", "OTP session not found or expired", nil)
			return
		}

		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to resend OTP", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Verification code resent successfully", response)
}

// sendPhoneSignInRefused answers a correct code that cannot sign in yet: several
// accounts share the phone (409, the person chooses and sends the code again with
// user_id), no account uses it, or the account is inactive.
func sendPhoneSignInRefused(c *gin.Context, err error) bool {
	var choose *services.AccountSelectionRequiredError
	switch {
	case errors.As(err, &choose):
		presentation.SendErrorResponseWithDetails(c, http.StatusConflict,
			"account_selection_required",
			"Several accounts use this phone number. Please choose one.",
			map[string]interface{}{"accounts": choose.Accounts})
	case errors.Is(err, services.ErrNoAccountForPhone):
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "no_account_for_phone",
			"No account uses this phone number.", nil)
	case errors.Is(err, services.ErrPhoneAccountInactive):
		presentation.SendErrorResponseWithCode(c, http.StatusForbidden, "account_inactive",
			"This account is not active. Please contact your agency.", nil)
	case errors.Is(err, services.ErrPhoneSignInUnavailable):
		presentation.SendErrorResponseWithCode(c, http.StatusServiceUnavailable, "phone_sign_in_unavailable",
			"Phone sign-in is not available.", nil)
	default:
		return false
	}
	return true
}
