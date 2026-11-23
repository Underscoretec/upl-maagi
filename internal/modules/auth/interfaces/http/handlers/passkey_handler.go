package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-webauthn/webauthn/protocol"

	"maagi/internal/modules/auth/application/services"
	authDomain "maagi/internal/modules/auth/domain"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// PasskeyHandler handles WebAuthn/Passkey HTTP requests
type PasskeyHandler struct {
	passkeyService     *services.PasskeyService
	tenantNameResolver TenantNameResolver
}

// NewPasskeyHandler creates a new passkey handler
func NewPasskeyHandler(passkeyService *services.PasskeyService, opts ...func(*PasskeyHandler)) *PasskeyHandler {
	h := &PasskeyHandler{
		passkeyService: passkeyService,
	}
	for _, opt := range opts {
		opt(h)
	}
	return h
}

// WithPasskeyTenantNameResolver sets the tenant name resolver on the passkey handler
func WithPasskeyTenantNameResolver(r TenantNameResolver) func(*PasskeyHandler) {
	return func(h *PasskeyHandler) {
		h.tenantNameResolver = r
	}
}

// BeginRegistration handles POST /api/v1/auth/passkey/register/begin
// @Summary Begin passkey registration
// @Description Start the WebAuthn registration flow for invitation acceptance
// @Tags passkey
// @Accept json
// @Produce json
// @Param body body beginRegistrationRequest true "Registration request"
// @Success 200 {object} presentation.APIResponse{data=beginRegistrationResponse}
// @Failure 400 {object} presentation.APIResponse
// @Failure 500 {object} presentation.APIResponse
// @Router /api/v1/auth/passkey/register/begin [post]
func (h *PasskeyHandler) BeginRegistration(c *gin.Context) {
	var req beginRegistrationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	result, err := h.passkeyService.BeginRegistration(c.Request.Context(), services.BeginRegistrationRequest{
		Email:           req.Email,
		InvitationToken: req.InvitationToken,
		FirstName:       req.FirstName,
		LastName:        req.LastName,
	})
	if err != nil {
		h.handleError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Passkey registration started", beginRegistrationResponse{
		Options:   result.Options,
		SessionID: result.SessionID,
	})
}

// BeginAuthenticatedRegistration handles POST /api/v1/auth/passkey/register/authenticated/begin
// @Summary Begin passkey registration for authenticated users
// @Description Start the WebAuthn registration flow for already authenticated users to add a passkey to their account
// @Tags passkey
// @Produce json
// @Success 200 {object} presentation.APIResponse{data=beginRegistrationResponse}
// @Failure 401 {object} presentation.APIResponse
// @Failure 500 {object} presentation.APIResponse
// @Security BearerAuth
// @Router /api/v1/auth/passkey/register/authenticated/begin [post]
func (h *PasskeyHandler) BeginAuthenticatedRegistration(c *gin.Context) {
	// Extract user ID and tenant ID from JWT context
	userID, err := getUserIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	tenantIDValue, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Missing tenant context", nil)
		return
	}

	tenantID, ok := tenantIDValue.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Invalid tenant ID in context", nil)
		return
	}

	result, err := h.passkeyService.BeginAuthenticatedRegistration(c.Request.Context(), userID, tenantID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Passkey registration started", beginRegistrationResponse{
		Options:   result.Options,
		SessionID: result.SessionID,
	})
}

// FinishRegistration handles POST /api/v1/auth/passkey/register/finish
// Note: This endpoint is typically called by the invitation acceptance service,
// not directly by the frontend. The invitation service handles user creation
// and calls the passkey service to store the credential.
// @Summary Finish passkey registration
// @Description Complete the WebAuthn registration with credential response
// @Tags passkey
// @Accept json
// @Produce json
// @Param body body finishRegistrationRequest true "Credential response"
// @Success 200 {object} presentation.APIResponse{data=finishRegistrationResponse}
// @Failure 400 {object} presentation.APIResponse
// @Failure 500 {object} presentation.APIResponse
// @Router /api/v1/auth/passkey/register/finish [post]
func (h *PasskeyHandler) FinishRegistration(c *gin.Context) {
	var req finishRegistrationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Parse the credential response from the request JSON field
	credentialResponse, err := parseCredentialCreationFromJSON(req.CredentialResponse)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid credential response", err)
		return
	}

	// Parse user and tenant IDs
	userID, err := domain.ParseID(req.UserID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	tenantID, err := domain.ParseID(req.TenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	credential, err := h.passkeyService.FinishRegistration(
		c.Request.Context(),
		req.SessionID,
		credentialResponse,
		req.CredentialName,
		userID,
		tenantID,
	)
	if err != nil {
		h.handleError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Passkey registered successfully", finishRegistrationResponse{
		CredentialID: credential.ID.String(),
		Name:         credential.Name,
		CreatedAt:    credential.CreatedAt.String(),
	})
}

// FinishAuthenticatedRegistration handles POST /api/v1/auth/passkey/register/authenticated/finish
// @Summary Finish passkey registration for authenticated users
// @Description Complete WebAuthn registration for authenticated users (gets user/tenant from JWT context)
// @Tags passkey
// @Accept json
// @Produce json
// @Param body body finishAuthenticatedRegistrationRequest true "Credential response"
// @Success 200 {object} presentation.APIResponse{data=finishRegistrationResponse}
// @Failure 400 {object} presentation.APIResponse
// @Failure 401 {object} presentation.APIResponse
// @Failure 500 {object} presentation.APIResponse
// @Security BearerAuth
// @Router /api/v1/auth/passkey/register/authenticated/finish [post]
func (h *PasskeyHandler) FinishAuthenticatedRegistration(c *gin.Context) {
	// Extract user ID and tenant ID from JWT context
	userID, err := getUserIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	tenantIDValue, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Missing tenant context", nil)
		return
	}

	tenantID, ok := tenantIDValue.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Invalid tenant ID in context", nil)
		return
	}

	var req finishAuthenticatedRegistrationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Parse the credential response from the request JSON field
	credentialResponse, err := parseCredentialCreationFromJSON(req.CredentialResponse)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid credential response", err)
		return
	}

	credential, err := h.passkeyService.FinishRegistration(
		c.Request.Context(),
		req.SessionID,
		credentialResponse,
		req.CredentialName,
		userID,
		tenantID,
	)
	if err != nil {
		h.handleError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Passkey registered successfully", finishRegistrationResponse{
		CredentialID: credential.ID.String(),
		Name:         credential.Name,
		CreatedAt:    credential.CreatedAt.String(),
	})
}

// BeginLogin handles POST /api/v1/auth/passkey/login/begin
// @Summary Begin passkey login
// @Description Start the WebAuthn authentication flow
// @Tags passkey
// @Accept json
// @Produce json
// @Param body body beginLoginRequest true "Login request"
// @Success 200 {object} presentation.APIResponse{data=beginLoginResponse}
// @Failure 400 {object} presentation.APIResponse
// @Failure 500 {object} presentation.APIResponse
// @Router /api/v1/auth/passkey/login/begin [post]
func (h *PasskeyHandler) BeginLogin(c *gin.Context) {
	var req beginLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	result, err := h.passkeyService.BeginLogin(c.Request.Context(), services.BeginLoginRequest{
		Email:    req.Email,
		TenantID: req.TenantID,
	})
	if err != nil {
		h.handleError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Passkey login started", beginLoginResponse{
		Options:   result.Options,
		SessionID: result.SessionID,
	})
}

// FinishLogin handles POST /api/v1/auth/passkey/login/finish
// @Summary Finish passkey login
// @Description Complete WebAuthn authentication and get JWT tokens
// @Tags passkey
// @Accept json
// @Produce json
// @Param body body finishLoginRequest true "Assertion response"
// @Success 200 {object} presentation.APIResponse{data=authResponse}
// @Failure 400 {object} presentation.APIResponse
// @Failure 401 {object} presentation.APIResponse
// @Failure 500 {object} presentation.APIResponse
// @Router /api/v1/auth/passkey/login/finish [post]
func (h *PasskeyHandler) FinishLogin(c *gin.Context) {
	var req finishLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Parse the credential assertion response
	credentialResponse, err := parseCredentialAssertionFromJSON(req.CredentialResponse)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid credential response", err)
		return
	}

	result, err := h.passkeyService.FinishLogin(c.Request.Context(), req.SessionID, credentialResponse)
	if err != nil {
		if sendPortalNotAvailable(c, err) {
			return
		}
		h.handleError(c, err)
		return
	}

	// Build response using exact same pattern as auth_handler.Login for consistency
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

// GetCredentials handles GET /api/v1/auth/passkey/credentials
// @Summary List user passkey credentials
// @Description Get all passkey credentials for the authenticated user
// @Tags passkey
// @Produce json
// @Success 200 {object} presentation.APIResponse{data=[]credentialResponse}
// @Failure 401 {object} presentation.APIResponse
// @Failure 500 {object} presentation.APIResponse
// @Security BearerAuth
// @Router /api/v1/auth/passkey/credentials [get]
func (h *PasskeyHandler) GetCredentials(c *gin.Context) {
	userID, err := getUserIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	credentials, err := h.passkeyService.GetUserCredentials(c.Request.Context(), userID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response := make([]credentialResponse, len(credentials))
	for i, cred := range credentials {
		response[i] = credentialResponse{
			ID:         cred.ID.String(),
			Name:       cred.Name,
			CreatedAt:  cred.CreatedAt.String(),
			LastUsedAt: formatOptionalTime(cred.LastUsedAt),
			IsActive:   cred.IsActive,
		}
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Credentials retrieved", response)
}

// DeleteCredential handles DELETE /api/v1/auth/passkey/credentials/:id
// @Summary Delete a passkey credential
// @Description Remove a passkey credential (cannot delete last credential)
// @Tags passkey
// @Param id path string true "Credential ID"
// @Success 200 {object} presentation.APIResponse
// @Failure 400 {object} presentation.APIResponse
// @Failure 401 {object} presentation.APIResponse
// @Failure 404 {object} presentation.APIResponse
// @Security BearerAuth
// @Router /api/v1/auth/passkey/credentials/{id} [delete]
func (h *PasskeyHandler) DeleteCredential(c *gin.Context) {
	userID, err := getUserIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	credentialIDStr := c.Param("id")
	credentialID, err := domain.ParseID(credentialIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid credential ID", err)
		return
	}

	if err := h.passkeyService.DeleteCredential(c.Request.Context(), credentialID, userID); err != nil {
		h.handleError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Credential deleted successfully", nil)
}

// RenameCredential handles PUT /api/v1/auth/passkey/credentials/:id
// @Summary Rename a passkey credential
// @Description Change the display name of a passkey credential
// @Tags passkey
// @Accept json
// @Param id path string true "Credential ID"
// @Param body body renameCredentialRequest true "New name"
// @Success 200 {object} presentation.APIResponse
// @Failure 400 {object} presentation.APIResponse
// @Failure 401 {object} presentation.APIResponse
// @Failure 404 {object} presentation.APIResponse
// @Security BearerAuth
// @Router /api/v1/auth/passkey/credentials/{id} [put]
func (h *PasskeyHandler) RenameCredential(c *gin.Context) {
	userID, err := getUserIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	credentialIDStr := c.Param("id")
	credentialID, err := domain.ParseID(credentialIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid credential ID", err)
		return
	}

	var req renameCredentialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	if err := h.passkeyService.RenameCredential(c.Request.Context(), credentialID, userID, req.Name); err != nil {
		h.handleError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Credential renamed successfully", nil)
}

// handleError converts service errors to appropriate HTTP responses
func (h *PasskeyHandler) handleError(c *gin.Context, err error) {
	switch err {
	case services.ErrPasskeySessionNotFound:
		presentation.SendErrorResponse(c, http.StatusNotFound, "Passkey session not found", err)
	case services.ErrPasskeySessionExpired:
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Passkey session expired", err)
	case services.ErrPasskeyVerificationFailed:
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Passkey verification failed", err)
	case services.ErrUserAlreadyHasPasskey:
		presentation.SendErrorResponse(c, http.StatusConflict, "Credential already exists", err)
	case authDomain.ErrCredentialNotFound:
		presentation.SendErrorResponse(c, http.StatusNotFound, "Credential not found", err)
	default:
		switch err.(type) {
		case *domain.ValidationError:
			presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		case *domain.BusinessLogicError:
			presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		case *domain.NotFoundError:
			presentation.SendErrorResponse(c, http.StatusNotFound, err.Error(), err)
		default:
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Internal server error", err)
		}
	}
}

// Request/Response types

type beginRegistrationRequest struct {
	Email           string `json:"email" binding:"required,email"`
	InvitationToken string `json:"invitation_token" binding:"required"`
	FirstName       string `json:"first_name"`
	LastName        string `json:"last_name"`
}

type beginRegistrationResponse struct {
	Options   *protocol.CredentialCreation `json:"options"`
	SessionID string                       `json:"session_id"`
}

type finishRegistrationRequest struct {
	SessionID          string `json:"session_id" binding:"required"`
	CredentialResponse string `json:"credential_response" binding:"required"`
	CredentialName     string `json:"credential_name"`
	UserID             string `json:"user_id" binding:"required"`
	TenantID           string `json:"tenant_id" binding:"required"`
}

type finishAuthenticatedRegistrationRequest struct {
	SessionID          string `json:"session_id" binding:"required"`
	CredentialResponse string `json:"credential_response" binding:"required"`
	CredentialName     string `json:"credential_name"`
	// Note: UserID and TenantID are not in the request - they come from JWT context
}

type finishRegistrationResponse struct {
	CredentialID string `json:"credential_id"`
	Name         string `json:"name"`
	CreatedAt    string `json:"created_at"`
}

type beginLoginRequest struct {
	Email    string `json:"email"`    // Optional for discoverable credentials
	TenantID string `json:"tenant_id"` // Optional
}

type beginLoginResponse struct {
	Options   *protocol.CredentialAssertion `json:"options"`
	SessionID string                        `json:"session_id"`
}

type finishLoginRequest struct {
	SessionID          string `json:"session_id" binding:"required"`
	CredentialResponse string `json:"credential_response" binding:"required"`
}

type authResponse struct {
	User         map[string]interface{} `json:"user"`
	AccessToken  string                 `json:"access_token"`
	RefreshToken string                 `json:"refresh_token"`
	ExpiresIn    int64                  `json:"expires_in"`
}

type credentialResponse struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	CreatedAt  string  `json:"created_at"`
	LastUsedAt *string `json:"last_used_at,omitempty"`
	IsActive   bool    `json:"is_active"`
}

type renameCredentialRequest struct {
	Name string `json:"name" binding:"required"`
}

// Helper functions

func getUserIDFromContext(c *gin.Context) (domain.ID, error) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		return domain.ID{}, domain.NewBusinessLogicError("unauthorized", "user ID not found in context")
	}

	// The auth middleware stores user_id as domain.ID directly, not as a string
	userID, ok := userIDValue.(domain.ID)
	if !ok {
		return domain.ID{}, domain.NewBusinessLogicError("invalid_user_id", "invalid user ID type in context")
	}

	return userID, nil
}

func formatOptionalTime(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format(time.RFC3339)
	return &s
}

func mapUserToResponse(user interface{}) map[string]interface{} {
	if user == nil {
		return nil
	}

	// Type assert to *userDomain.User for proper field extraction
	domainUser, ok := user.(*userDomain.User)
	if !ok {
		// Fallback for unexpected types - use JSON marshaling
		result := make(map[string]interface{})
		jsonBytes, err := json.Marshal(user)
		if err != nil {
			return result
		}
		json.Unmarshal(jsonBytes, &result)
		return result
	}

	// Build the same response format as auth_handler.Login() for consistency
	return map[string]interface{}{
		"id":                 domainUser.GetID().String(),
		"email":              domainUser.Email.String(),
		"first_name":         domainUser.FirstName,
		"last_name":          domainUser.LastName,
		"phone":              domainUser.Phone.String(),
		"status":             domainUser.Status,
		"tenant_id":          domainUser.TenantID.String(),
		"roles":              domainUser.Roles,
		"primary_role":       domainUser.PrimaryRole,
		"primary_role_id":    domainUser.PrimaryRoleID,
		"ui_profile":         domainUser.GetUIProfile(),
		"preferred_language": domainUser.PreferredLanguage,
		"metadata":           domainUser.Metadata,
		"last_login_at":      domainUser.LastLoginAt,
		"created_at":         domainUser.CreatedAt,
	}
}

func parseCredentialCreationFromJSON(jsonStr string) (*protocol.ParsedCredentialCreationData, error) {
	var ccr protocol.CredentialCreationResponse
	if err := json.Unmarshal([]byte(jsonStr), &ccr); err != nil {
		return nil, err
	}

	return ccr.Parse()
}

func parseCredentialAssertionFromJSON(jsonStr string) (*protocol.ParsedCredentialAssertionData, error) {
	var car protocol.CredentialAssertionResponse
	if err := json.Unmarshal([]byte(jsonStr), &car); err != nil {
		return nil, err
	}

	return car.Parse()
}
