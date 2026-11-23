package handlers

import (
	"net/http"

	"maagi/internal/modules/auth/application/services"
	"maagi/internal/shared/presentation"

	"github.com/gin-gonic/gin"
)

// PasswordResetHandler handles password reset HTTP endpoints
type PasswordResetHandler struct {
	passwordResetService *services.PasswordResetService
}

// NewPasswordResetHandler creates a new password reset handler
func NewPasswordResetHandler(passwordResetService *services.PasswordResetService) *PasswordResetHandler {
	return &PasswordResetHandler{
		passwordResetService: passwordResetService,
	}
}

// ForgotPasswordRequest represents the request body for forgot password
// @Description Request to initiate password reset
type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email" example:"user@example.com"`
}

// ForgotPasswordResponse represents the response for forgot password
// @Description Response after initiating password reset
type ForgotPasswordResponse struct {
	Message string `json:"message" example:"If an account exists with this email, you will receive a password reset link."`
}

// ForgotPassword handles POST /api/v1/auth/forgot-password
// @Summary Request password reset
// @Description Initiates a password reset flow by sending a reset link to the user's email
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body ForgotPasswordRequest true "Email address for password reset"
// @Success 200 {object} presentation.Response{data=ForgotPasswordResponse} "Password reset email sent (if account exists)"
// @Failure 400 {object} presentation.APIErrorResponse "Invalid request payload"
// @Failure 500 {object} presentation.APIErrorResponse "Internal server error"
// @Router /api/v1/auth/forgot-password [post]
func (h *PasswordResetHandler) ForgotPassword(c *gin.Context) {
	var req ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Get client info for audit
	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	input := services.RequestPasswordResetInput{
		Email:     req.Email,
		IPAddress: ipAddress,
		UserAgent: userAgent,
	}

	result, err := h.passwordResetService.RequestPasswordReset(c.Request.Context(), input)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to process password reset request", err)
		return
	}

	// Always return success for security (don't reveal if email exists)
	presentation.SendSuccessResponse(c, http.StatusOK, result.Message, ForgotPasswordResponse{
		Message: result.Message,
	})
}

// ValidateResetTokenRequest represents the query parameters for token validation
// @Description Query parameters for validating a reset token
type ValidateResetTokenRequest struct {
	Token string `form:"token" binding:"required"`
}

// ValidateResetTokenResponse represents the response for token validation
// @Description Response after validating a reset token
type ValidateResetTokenResponse struct {
	Valid            bool   `json:"valid" example:"true"`
	MaskedEmail      string `json:"masked_email,omitempty" example:"u***@example.com"`
	ExpiresInSeconds int    `json:"expires_in_seconds,omitempty" example:"3600"`
	Message          string `json:"message,omitempty"`
}

// ValidateResetToken handles GET /api/v1/auth/reset-password/validate
// @Summary Validate reset token
// @Description Validates a password reset token without consuming it
// @Tags Authentication
// @Accept json
// @Produce json
// @Param token query string true "Password reset token"
// @Success 200 {object} presentation.Response{data=ValidateResetTokenResponse} "Token validation result"
// @Failure 400 {object} presentation.APIErrorResponse "Invalid request"
// @Router /api/v1/auth/reset-password/validate [get]
func (h *PasswordResetHandler) ValidateResetToken(c *gin.Context) {
	var req ValidateResetTokenRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Token is required", err)
		return
	}

	input := services.ValidateResetTokenInput{
		Token: req.Token,
	}

	result, err := h.passwordResetService.ValidateResetToken(c.Request.Context(), input)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to validate token", err)
		return
	}

	response := ValidateResetTokenResponse{
		Valid:            result.Valid,
		MaskedEmail:      result.MaskedEmail,
		ExpiresInSeconds: result.ExpiresInSeconds,
		Message:          result.Message,
	}

	if result.Valid {
		presentation.SendSuccessResponse(c, http.StatusOK, "Token is valid", response)
	} else {
		presentation.SendSuccessResponse(c, http.StatusOK, result.Message, response)
	}
}

// ResetPasswordRequest represents the request body for resetting password
// @Description Request to reset password with a valid token
type ResetPasswordRequest struct {
	Token       string `json:"token" binding:"required" example:"eyJhbGciOiJIUzI1NiIs..."`
	NewPassword string `json:"new_password" binding:"required,min=6" example:"newSecurePassword123"`
}

// ResetPasswordResponse represents the response for password reset
// @Description Response after successfully resetting password
type ResetPasswordResponse struct {
	Success bool   `json:"success" example:"true"`
	Message string `json:"message" example:"Your password has been reset successfully."`
}

// ResetPassword handles POST /api/v1/auth/reset-password
// @Summary Reset password
// @Description Resets the user's password using a valid reset token
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body ResetPasswordRequest true "Token and new password"
// @Success 200 {object} presentation.Response{data=ResetPasswordResponse} "Password reset successful"
// @Failure 400 {object} presentation.APIErrorResponse "Invalid request payload or token"
// @Failure 500 {object} presentation.APIErrorResponse "Internal server error"
// @Router /api/v1/auth/reset-password [post]
func (h *PasswordResetHandler) ResetPassword(c *gin.Context) {
	var req ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Validate password length
	if len(req.NewPassword) < 6 {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Password must be at least 6 characters", nil)
		return
	}

	// Get client info for audit
	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	input := services.ConfirmPasswordResetInput{
		Token:       req.Token,
		NewPassword: req.NewPassword,
		IPAddress:   ipAddress,
		UserAgent:   userAgent,
	}

	result, err := h.passwordResetService.ConfirmPasswordReset(c.Request.Context(), input)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to reset password", err)
		return
	}

	response := ResetPasswordResponse{
		Success: result.Success,
		Message: result.Message,
	}

	if result.Success {
		presentation.SendSuccessResponse(c, http.StatusOK, result.Message, response)
	} else {
		presentation.SendErrorResponse(c, http.StatusBadRequest, result.Message, nil)
	}
}
