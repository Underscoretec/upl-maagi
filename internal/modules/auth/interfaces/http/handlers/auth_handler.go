package handlers

import (
	"context"
	"errors"
	"net/http"

	"maagi/internal/modules/auth/application/services"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
	"maagi/internal/grpc/bridge"

	"github.com/gin-gonic/gin"
)

// SelfSignupChecker checks whether self-signup is enabled.
type SelfSignupChecker interface {
	IsSelfSignupEnabled() bool
}

type AuthHandler struct {
	authService bridge.AuthServiceInterface
	userProvisioningService UserProvisioningService
	tenantNameResolver TenantNameResolver
	selfSignupChecker SelfSignupChecker
}

// UserProvisioningService interface for activation functionality
type UserProvisioningService interface {
	ActivateUser(ctx context.Context, email, activationCode, password string) (*userDomain.User, error)
	ResendActivationCodeByEmail(ctx context.Context, email string) error
}

// TenantNameResolver resolves a tenant ID to a display name
type TenantNameResolver interface {
	GetTenantName(ctx context.Context, tenantID domain.ID) string
}

func NewAuthHandler(authService bridge.AuthServiceInterface, userProvisioningService UserProvisioningService, opts ...AuthHandlerOption) *AuthHandler {
	h := &AuthHandler{
		authService: authService,
		userProvisioningService: userProvisioningService,
	}
	for _, opt := range opts {
		opt(h)
	}
	return h
}

// AuthHandlerOption is a functional option for AuthHandler
type AuthHandlerOption func(*AuthHandler)

// WithSelfSignupChecker sets the self-signup feature flag checker
func WithSelfSignupChecker(c SelfSignupChecker) AuthHandlerOption {
	return func(h *AuthHandler) {
		h.selfSignupChecker = c
	}
}

// WithTenantNameResolver sets the tenant name resolver
func WithTenantNameResolver(r TenantNameResolver) AuthHandlerOption {
	return func(h *AuthHandler) {
		h.tenantNameResolver = r
	}
}

// TenantServiceAdapter adapts a tenant service to the TenantNameResolver interface
type TenantServiceAdapter struct {
	getTenant func(ctx context.Context, id domain.ID) (string, error)
}

// NewTenantServiceAdapter creates an adapter from any service that can look up tenant names
func NewTenantServiceAdapter(getTenantName func(ctx context.Context, id domain.ID) (string, error)) *TenantServiceAdapter {
	return &TenantServiceAdapter{getTenant: getTenantName}
}

func (a *TenantServiceAdapter) GetTenantName(ctx context.Context, tenantID domain.ID) string {
	if a.getTenant == nil {
		return ""
	}
	name, err := a.getTenant(ctx, tenantID)
	if err != nil {
		return ""
	}
	return name
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req services.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	result, err := h.authService.Login(c.Request.Context(), req)
	if err != nil {
		if sendPortalNotAvailable(c, err) {
			return
		}
		// Check for multi-tenant error (user must select a tenant)
		var multiTenantErr *services.MultiTenantError
		if errors.As(err, &multiTenantErr) {
			presentation.SendErrorResponseWithDetails(c, http.StatusConflict,
				"tenant_selection_required",
				"Multiple organizations found. Please select one.",
				map[string]interface{}{
					"tenants":            multiTenantErr.Tenants,
					"preferred_language": multiTenantErr.PreferredLanguage,
				})
			return
		}

		switch err {
		case services.ErrInvalidCredentials:
			presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "invalid_credentials",
				"Invalid email or password", err)
		case services.ErrTenantSuspended:
			presentation.SendErrorResponseWithCode(c, http.StatusForbidden, "tenant_suspended",
				"Your organization's account has been suspended. Please contact your administrator.", err)
		case services.ErrTenantInactive:
			presentation.SendErrorResponseWithCode(c, http.StatusForbidden, "tenant_inactive",
				"Your organization's account has been deactivated. Please contact support.", err)
		default:
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to authenticate user", err)
		}
		return
	}

	// Build enhanced response with ui_profile at top level for frontend compatibility
	user := result.User

	// Resolve tenant name for display
	tenantName := ""
	if h.tenantNameResolver != nil && !user.TenantID.IsEmpty() {
		tenantName = h.tenantNameResolver.GetTenantName(c.Request.Context(), user.TenantID)
	}

	responseData := map[string]interface{}{
		"user": map[string]interface{}{
			"id":                 user.GetID().String(),
			"email":              user.Email.String(),
			"first_name":         user.FirstName,
			"last_name":          user.LastName,
			"phone":              user.Phone.String(),
			"status":             user.Status,
			"tenant_id":          user.TenantID.String(),
			"tenant_name":        tenantName,
			"roles":              user.Roles,
			"primary_role":       user.PrimaryRole,
			"primary_role_id":    user.PrimaryRoleID,
			"ui_profile":         user.GetUIProfile(),
			"preferred_language": user.PreferredLanguage,
			"metadata":           user.Metadata,
			"last_login_at":      user.LastLoginAt,
			"created_at":         user.CreatedAt,
		},
		"access_token":  result.AccessToken,
		"refresh_token": result.RefreshToken,
		"expires_in":    result.ExpiresIn,
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Login successful", responseData)
}

// Register handles user registration
func (h *AuthHandler) Register(c *gin.Context) {
	if h.selfSignupChecker != nil && !h.selfSignupChecker.IsSelfSignupEnabled() {
		presentation.SendErrorResponse(c, http.StatusForbidden, "Self-service registration is currently disabled", nil)
		return
	}

	var req services.RegisterUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Validate required fields
	if req.Email == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Email is required", nil)
		return
	}
	if req.Password == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Password is required", nil)
		return
	}
	if req.FirstName == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "First name is required", nil)
		return
	}
	if req.LastName == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Last name is required", nil)
		return
	}
	if req.InitialRoleSlug == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Initial role is required", nil)
		return
	}
	if req.TenantID.IsEmpty() {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Tenant ID is required", nil)
		return
	}

	// Password validation - minimum 8 characters
	if len(req.Password) < 8 {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Password must be at least 8 characters long", nil)
		return
	}

	user, err := h.authService.RegisterUser(c.Request.Context(), req)
	if err != nil {
		switch err {
		case services.ErrUserAlreadyExists:
			presentation.SendErrorResponse(c, http.StatusConflict, "User already exists with this email", err)
		default:
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to register user", err)
		}
		return
	}

	// Return success without sensitive user data
	responseData := map[string]interface{}{
		"user_id":    user.GetID().String(),
		"email":      user.Email.String(),
		"first_name": user.FirstName,
		"last_name":  user.LastName,
		"primary_role": func() *string {
			if role := user.GetPrimaryRole(); role != nil {
				return &role.Name
			}
			return nil
		}(),
		"roles":        user.GetRoleNames(),
		"ui_profile":   user.GetUIProfile(),
		"tenant_id":  user.TenantID.String(),
		"status":     user.Status,
		"created_at": user.CreatedAt,
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "User registered successfully", responseData)
}


func (h *AuthHandler) RefreshToken(c *gin.Context) {
	type RefreshTokenRequest struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}

	var req RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	result, err := h.authService.RefreshToken(c.Request.Context(), req.RefreshToken)
	if err != nil {
		if sendPortalNotAvailable(c, err) {
			return
		}
		switch err {
		case services.ErrInvalidToken:
			presentation.SendErrorResponse(c, http.StatusUnauthorized, "Invalid refresh token", err)
		case services.ErrTokenExpired:
			presentation.SendErrorResponse(c, http.StatusUnauthorized, "Refresh token has expired", err)
		case services.ErrTenantSuspended:
			presentation.SendErrorResponseWithCode(c, http.StatusForbidden, "tenant_suspended",
				"Your organization's account has been suspended. Please contact your administrator.", err)
		case services.ErrTenantInactive:
			presentation.SendErrorResponseWithCode(c, http.StatusForbidden, "tenant_inactive",
				"Your organization's account has been deactivated. Please contact support.", err)
		default:
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to refresh token", err)
		}
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Token refreshed successfully", result)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	type LogoutRequest struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}

	var req LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	if err := h.authService.Logout(c.Request.Context(), req.RefreshToken); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to logout user", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Logout successful", nil)
}

func (h *AuthHandler) GetProfile(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	// The auth middleware stores user_id as domain.ID; handle both types for safety.
	var id domain.ID
	switch v := userIDVal.(type) {
	case domain.ID:
		id = v
	case string:
		parsed, err := domain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
			return
		}
		id = parsed
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID type", nil)
		return
	}

	user, err := h.authService.GetUserProfile(c.Request.Context(), id)
	if err != nil {
		switch err {
		case services.ErrUserNotFound:
			presentation.SendErrorResponse(c, http.StatusNotFound, "User not found", err)
		default:
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to fetch user profile", err)
		}
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Profile retrieved successfully", user)
}

func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	id, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	user, err := h.authService.UpdateUserProfile(c.Request.Context(), id, updates)
	if err != nil {
		switch err {
		case services.ErrUserNotFound:
			presentation.SendErrorResponse(c, http.StatusNotFound, "User not found", err)
		default:
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update user profile", err)
		}
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Profile updated successfully", user)
}

// ActivateUser handles user account activation
func (h *AuthHandler) ActivateUser(c *gin.Context) {
	type ActivateUserRequest struct {
		Email          string `json:"email" binding:"required"`
		ActivationCode string `json:"activation_code" binding:"required"`
		Password       string `json:"password" binding:"required"`
	}

	var req ActivateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Validate inputs
	if req.Email == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Email is required", nil)
		return
	}
	if req.ActivationCode == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Activation code is required", nil)
		return
	}
	if req.Password == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Password is required", nil)
		return
	}
	if len(req.Password) < 6 {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Password must be at least 6 characters long", nil)
		return
	}

	// Clean activation code (remove dashes)
	cleanCode := req.ActivationCode
	if len(cleanCode) == 9 && cleanCode[4] == '-' {
		cleanCode = cleanCode[:4] + cleanCode[5:]
	}

	user, err := h.userProvisioningService.ActivateUser(c.Request.Context(), req.Email, cleanCode, req.Password)
	if err != nil {
		// Check if it's a validation error by type assertion
		var validationErr *domain.ValidationError
		if errors.As(err, &validationErr) {
			presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		} else {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to activate user account", err)
		}
		return
	}

	// Return success response with user data
	responseData := map[string]interface{}{
		"user_id":      user.GetID().String(),
		"email":        user.Email.String(),
		"first_name":   user.FirstName,
		"last_name":    user.LastName,
		"tenant_id":    user.TenantID.String(),
		"status":       user.Status,
		"activated_at": user.EmailVerifiedAt,
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Account activated successfully", responseData)
}

// ResendActivationCode handles resending activation codes
func (h *AuthHandler) ResendActivationCode(c *gin.Context) {
	type ResendActivationRequest struct {
		Email string `json:"email" binding:"required"`
	}

	var req ResendActivationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Validate email
	if req.Email == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Email is required", nil)
		return
	}

	if _, err := domain.NewEmail(req.Email); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid email format", err)
		return
	}

	// The form has no tenant: the pending account is found by its email.
	err := h.userProvisioningService.ResendActivationCodeByEmail(c.Request.Context(), req.Email)
	if err != nil {
		// Check if it's a validation error by type assertion
		var validationErr *domain.ValidationError
		if errors.As(err, &validationErr) {
			presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		} else {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to resend activation code", err)
		}
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Activation code sent successfully", nil)
}