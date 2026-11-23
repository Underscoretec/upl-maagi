package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"maagi/internal/modules/user/application/services"
	userDomain "maagi/internal/modules/user/domain"
	userRepos "maagi/internal/modules/user/infrastructure/repositories"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/presentation"
)

// AuthenticationServiceInterface defines the minimal interface needed for token generation
// This allows us to depend on the auth module without circular dependencies
type AuthenticationServiceInterface interface {
	GenerateTokens(user *userDomain.User) (accessToken string, refreshToken string, err error)
}

// TeamInvitationHandler handles team invitation HTTP requests
type TeamInvitationHandler struct {
	invitationService *services.TeamInvitationService
	authService       AuthenticationServiceInterface
	logger            domain.Logger
	// Optional deps for RLS-aware public endpoints
	pool           *pgxpool.Pool
	invitationRepo *userRepos.PostgresTeamInvitationRepository

	// renterPort lets the canonical public endpoints (ValidateInvitation,
	// AcceptInvitation) fall back to the renter invitation flow when a token
	// does not resolve as a team invitation, so renter-invitation emails can
	// point at this same canonical path (/api/v1/invitations/{validate,accept})
	// instead of the rental-module-specific /api/v1/rental/invitations/*.
	// Optional — nil skips the fallback (team-only behavior, unchanged).
	renterPort services.RenterInvitationPort
}

// NewTeamInvitationHandler creates a new team invitation handler
func NewTeamInvitationHandler(
	invitationService *services.TeamInvitationService,
	authService AuthenticationServiceInterface,
	logger domain.Logger,
) *TeamInvitationHandler {
	return &TeamInvitationHandler{
		invitationService: invitationService,
		authService:       authService,
		logger:            logger,
	}
}

// SetRLSDeps configures the pilot pool and repo public endpoints need to run the
// accept/decline flow inside a single tenant-scoped pgx transaction: a SECURITY
// DEFINER lookup resolves the tenant, then RunInTenantTx on the pilot pool scopes
// the writes (invitation update, membership, event) so they enlist and commit
// atomically (GORM-exit Phase 3).
func (h *TeamInvitationHandler) SetRLSDeps(pool *pgxpool.Pool, repo *userRepos.PostgresTeamInvitationRepository) {
	h.pool = pool
	h.invitationRepo = repo
}

// SetRenterPort wires the renter-token fallback for the canonical public
// invitation endpoints. See the renterPort field doc.
func (h *TeamInvitationHandler) SetRenterPort(port services.RenterInvitationPort) {
	h.renterPort = port
}

// CreateBulkInvitations handles POST /api/v1/users/invitations/bulk
func (h *TeamInvitationHandler) CreateBulkInvitations(c *gin.Context) {
	// CRITICAL: Extract tenant_id from JWT context
	tenantIDValue, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in context", nil)
		return
	}

	// Auth middleware stores domain.ID directly in context, not strings
	tenantID, ok := tenantIDValue.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid tenant ID type", nil)
		return
	}

	// Extract user_id from JWT context
	userIDValue, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User ID not found in context", nil)
		return
	}

	// Auth middleware stores domain.ID directly in context, not strings
	userID, ok := userIDValue.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid user ID type", nil)
		return
	}

	// Bind request
	type BulkInvitationPayload struct {
		Invitations []struct {
			Email  string `json:"email" binding:"required,email"`
			Role   string `json:"role" binding:"required"`
			Locale string `json:"locale,omitempty"`
		} `json:"invitations" binding:"required,dive"`
	}

	var req BulkInvitationPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Convert to service requests
	serviceRequests := make([]services.CreateInvitationRequest, len(req.Invitations))
	for i, inv := range req.Invitations {
		serviceRequests[i] = services.CreateInvitationRequest{
			Email:     inv.Email,
			Role:      inv.Role,
			Locale:    inv.Locale,
			InvitedBy: userID,
			TenantID:  tenantID,
		}
	}

	// Create invitations
	result, err := h.invitationService.CreateBulkInvitations(c.Request.Context(), serviceRequests)
	if err != nil {
		h.handleError(c, err)
		return
	}

	// Build response
	successful := make([]gin.H, len(result.Successful))
	for i, inv := range result.Successful {
		successful[i] = gin.H{
			"id":         inv.ID.String(),
			"email":      inv.Email.String(),
			"role":       inv.Role,
			"status":     inv.Status,
			"expires_at": inv.ExpiresAt,
		}
	}

	response := gin.H{
		"successful": successful,
		"failed":     result.Failed,
		"summary": gin.H{
			"total":               len(req.Invitations),
			"successful":          len(result.Successful),
			"failed":              len(result.Failed),
			"email_send_failures": len(result.EmailSendFailures),
		},
	}

	// Include email send failures if any
	if len(result.EmailSendFailures) > 0 {
		response["email_send_failures"] = result.EmailSendFailures
	}

	// Determine HTTP status code
	statusCode := http.StatusCreated
	message := "Invitations processed successfully"

	if len(result.Failed) > 0 && len(result.Successful) == 0 {
		// All failed
		statusCode = http.StatusBadRequest
		message = "All invitations failed"
	} else if len(result.EmailSendFailures) > 0 {
		// Some emails failed to send
		message = "Invitations created but some emails failed to send"
	} else if len(result.Failed) > 0 {
		// Partial success
		message = "Some invitations processed successfully"
	}

	presentation.SendSuccessResponse(c, statusCode, message, response)
}

// ListInvitations handles GET /api/v1/users/invitations
func (h *TeamInvitationHandler) ListInvitations(c *gin.Context) {
	// CRITICAL: Extract tenant_id from JWT context
	tenantIDValue, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in context", nil)
		return
	}

	// Auth middleware stores domain.ID directly in context, not strings
	tenantID, ok := tenantIDValue.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid tenant ID type", nil)
		return
	}

	// Parse query parameters
	filters := services.InvitationFilters{
		Limit:  10,
		Offset: 0,
	}

	// Status filter
	if statusStr := c.Query("status"); statusStr != "" {
		status := userDomain.InvitationStatus(statusStr)
		filters.Status = &status
	}

	// Email filter
	if emailStr := c.Query("email"); emailStr != "" {
		email, err := domain.NewEmail(emailStr)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid email format", err)
			return
		}
		filters.Email = &email
	}

	// Role filter
	if role := c.Query("role"); role != "" {
		filters.Role = &role
	}

	// Party type filter (unified invitation party_type: staff|owner|renter|vendor)
	if partyType := c.Query("party_type"); partyType != "" {
		filters.PartyType = &partyType
	}

	// Pagination
	if limit := c.Query("limit"); limit != "" {
		var limitInt int
		if _, err := fmt.Sscanf(limit, "%d", &limitInt); err == nil && limitInt > 0 {
			filters.Limit = limitInt
		}
	}

	if offset := c.Query("offset"); offset != "" {
		var offsetInt int
		if _, err := fmt.Sscanf(offset, "%d", &offsetInt); err == nil && offsetInt >= 0 {
			filters.Offset = offsetInt
		}
	}

	// List invitations
	invitations, err := h.invitationService.ListInvitations(c.Request.Context(), tenantID, filters)
	if err != nil {
		h.handleError(c, err)
		return
	}

	// Build response
	response := make([]gin.H, len(invitations))
	for i, inv := range invitations {
		response[i] = gin.H{
			"id":         inv.ID.String(),
			"email":      inv.Email.String(),
			"role":       inv.Role,
			"party_type": inv.PartyType(),
			"invited_by": inv.InvitedBy.String(),
			"status":     inv.Status,
			"expires_at": inv.ExpiresAt,
			"created_at": inv.CreatedAt,
		}

		if inv.AcceptedAt != nil {
			response[i]["accepted_at"] = *inv.AcceptedAt
		}

		if inv.RevokedAt != nil {
			response[i]["revoked_at"] = *inv.RevokedAt
			if inv.RevokedBy != nil {
				response[i]["revoked_by"] = inv.RevokedBy.String()
			}
		}
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Invitations retrieved successfully", gin.H{
		"invitations": response,
		"count":       len(response),
	})
}

// AcceptInvitation handles POST /api/v1/invitations/accept
// This is a PUBLIC endpoint (no authentication required)
// @Summary     Accept team invitation
// @Description Accepts a team invitation and creates user account with provided credentials
// @Tags        invitations
// @Accept      json
// @Produce     json
// @Param       invitation body services.AcceptInvitationRequest true "Invitation acceptance details"
// @Success     200 {object} presentation.SuccessResponse{data=object}
// @Failure     400 {object} presentation.APIErrorResponse
// @Failure     404 {object} presentation.APIErrorResponse
// @Router      /api/v1/invitations/accept [post]
func (h *TeamInvitationHandler) AcceptInvitation(c *gin.Context) {
	var req services.AcceptInvitationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Public endpoint: use SECURITY DEFINER lookup + RunInBackgroundRLSContext if available.
	var user *userDomain.User
	if h.invitationRepo != nil && h.pool != nil {
		tenantID, _, lookupErr := h.invitationRepo.LookupInvitationTenant(c.Request.Context(), req.Token)
		if lookupErr != nil {
			if isInvitationTokenNotFound(lookupErr) && h.handleRenterAcceptFallback(c, req) {
				return
			}
			h.handleError(c, lookupErr)
			return
		}

		err := database.RunInTenantTx(c.Request.Context(), h.pool, tenantID.String(), "tenant", func(ctx context.Context, _ pgx.Tx) error {
			var innerErr error
			user, innerErr = h.invitationService.AcceptInvitation(ctx, req)
			return innerErr
		})
		if err != nil {
			h.handleError(c, err)
			return
		}
	} else {
		// Fallback: direct call (works when RLS is not enforced)
		var err error
		user, err = h.invitationService.AcceptInvitation(c.Request.Context(), req)
		if err != nil {
			if isInvitationTokenNotFound(err) && h.handleRenterAcceptFallback(c, req) {
				return
			}
			h.handleError(c, err)
			return
		}
	}

	// User should always be returned now (either created or existing)
	if user == nil {
		h.logger.Error("AcceptInvitation returned nil user - this should not happen")
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Unexpected error during invitation acceptance", nil)
		return
	}

	h.respondWithTokens(c, user, http.StatusOK, "Invitation accepted successfully")
}

// handleRenterAcceptFallback attempts the renter-token fallback for the
// canonical accept endpoint when the token didn't resolve as a team
// invitation. It returns true once it has fully handled the HTTP response
// (success or a renter-specific error) — the caller must return immediately
// in that case. It returns false when the renter port isn't wired or the
// token doesn't resolve as a renter invitation either, so the caller falls
// back to its own original team-side "invalid or expired" error.
//
// Renter acceptance via this fallback is password-based only (mirrors the
// dedicated /api/v1/rental/invitations/accept endpoint) — there is no
// magic-link variant, and AcceptInvitationRequest carries no locale, so the
// linked user's preferred language is left at its default.
func (h *TeamInvitationHandler) handleRenterAcceptFallback(c *gin.Context, req services.AcceptInvitationRequest) bool {
	if h.renterPort == nil {
		return false
	}
	found, user, err := h.renterPort.PublicAcceptToken(c.Request.Context(), req.Token, req.FirstName, req.LastName, req.Password, "")
	if !found {
		return false
	}
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return true
	}
	h.respondWithTokens(c, user, http.StatusOK, "Invitation accepted successfully")
	return true
}

// respondWithTokens generates JWT tokens for user and sends the canonical
// {user, access_token, refresh_token} success response — the single shape
// both the team-invitation path and the renter-token fallback return.
func (h *TeamInvitationHandler) respondWithTokens(c *gin.Context, user *userDomain.User, status int, message string) {
	accessToken, refreshToken, err := h.authService.GenerateTokens(user)
	if err != nil {
		h.logger.Error("Failed to generate tokens after invitation acceptance",
			domain.Field{Key: "user_id", Value: user.GetID().String()},
			domain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "User created but failed to generate authentication tokens", err)
		return
	}

	response := gin.H{
		"user": gin.H{
			"id":         user.GetID().String(),
			"email":      user.Email.String(),
			"first_name": user.FirstName,
			"last_name":  user.LastName,
			"tenant_id":  user.GetTenantID().String(),
			"roles":      h.formatRoles(user.Roles),
		},
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	}

	presentation.SendSuccessResponse(c, status, message, response)
}

// isInvitationTokenNotFound reports whether err signals "no team invitation
// matches this token" — the trigger for the renter-token fallback. The two
// call sites above surface this differently: the RLS lookup
// (LookupInvitationTenant) returns a typed *domain.NotFoundError, while
// TeamInvitationService.AcceptInvitation (the non-RLS fallback path) returns
// a *domain.BusinessLogicError{Code: "invalid_token"} instead.
func isInvitationTokenNotFound(err error) bool {
	if domain.IsNotFoundError(err) {
		return true
	}
	var ble *domain.BusinessLogicError
	if errors.As(err, &ble) {
		return ble.Code == "invalid_token"
	}
	return false
}

// formatRoles converts role objects to a structured array for the frontend
func (h *TeamInvitationHandler) formatRoles(roles []userDomain.Role) []gin.H {
	result := make([]gin.H, len(roles))
	for i, role := range roles {
		result[i] = gin.H{
			"id":                 role.ID.String(),
			"name":               role.Name,
			"slug":               role.Slug,
			"description":        role.Description,
			"category":           role.Category,
			"ui_profile":         role.UIProfile,
			"organization_level": role.OrganizationLevel,
		}
	}
	return result
}

// RevokeInvitation handles DELETE /api/v1/users/invitations/:id
func (h *TeamInvitationHandler) RevokeInvitation(c *gin.Context) {
	// CRITICAL: Extract tenant_id from JWT context
	tenantIDValue, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in context", nil)
		return
	}

	// Auth middleware stores domain.ID directly in context, not strings
	tenantID, ok := tenantIDValue.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid tenant ID type", nil)
		return
	}

	// Extract user_id from JWT context
	userIDValue, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User ID not found in context", nil)
		return
	}

	// Auth middleware stores domain.ID directly in context, not strings
	userID, ok := userIDValue.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid user ID type", nil)
		return
	}

	// Parse invitation ID
	invitationIDStr := c.Param("id")
	invitationID, err := domain.ParseID(invitationIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid invitation ID", err)
		return
	}

	// Revoke invitation
	if err := h.invitationService.RevokeInvitation(c.Request.Context(), invitationID, userID, tenantID); err != nil {
		h.handleError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Invitation revoked successfully", gin.H{
		"invitation_id": invitationIDStr,
	})
}

// ResendInvitation handles POST /api/v1/users/invitations/:id/resend
func (h *TeamInvitationHandler) ResendInvitation(c *gin.Context) {
	// CRITICAL: Extract tenant_id from JWT context
	tenantIDValue, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in context", nil)
		return
	}

	// Auth middleware stores domain.ID directly in context, not strings
	tenantID, ok := tenantIDValue.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid tenant ID type", nil)
		return
	}

	// Parse invitation ID
	invitationIDStr := c.Param("id")
	invitationID, err := domain.ParseID(invitationIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid invitation ID", err)
		return
	}

	// Resend invitation
	if err := h.invitationService.ResendInvitation(c.Request.Context(), invitationID, tenantID); err != nil {
		h.handleError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Invitation resent successfully", gin.H{
		"invitation_id": invitationIDStr,
	})
}

// ValidateInvitation handles GET /api/v1/users/invitations/validate?token={token}
// This is a PUBLIC endpoint (no authentication required)
// @Summary     Validate invitation token
// @Description Validates an invitation token and returns invitation details if valid
// @Tags        invitations
// @Accept      json
// @Produce     json
// @Param       token query string true "Invitation token"
// @Success     200 {object} presentation.SuccessResponse{data=services.ValidateInvitationTokenResponse}
// @Failure     400 {object} presentation.APIErrorResponse
// @Failure     404 {object} presentation.APIErrorResponse
// @Router      /api/v1/users/invitations/validate [get]
func (h *TeamInvitationHandler) ValidateInvitation(c *gin.Context) {
	// Extract token from query parameter
	token := c.Query("token")
	if token == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Missing token parameter", nil)
		return
	}

	// Public endpoint: no tenant context from middleware.
	// Use SECURITY DEFINER lookup + RunInBackgroundRLSContext if available.
	if h.invitationRepo != nil && h.pool != nil {
		tenantID, _, lookupErr := h.invitationRepo.LookupInvitationTenant(c.Request.Context(), token)
		if lookupErr != nil {
			if isInvitationTokenNotFound(lookupErr) && h.handleRenterValidateFallback(c, token) {
				return
			}
			h.handleError(c, lookupErr)
			return
		}

		var invitationDetails *services.ValidateInvitationTokenResponse
		err := database.RunInTenantTx(c.Request.Context(), h.pool, tenantID.String(), "tenant", func(ctx context.Context, _ pgx.Tx) error {
			var innerErr error
			invitationDetails, innerErr = h.invitationService.ValidateInvitationToken(ctx, token)
			return innerErr
		})
		if err != nil {
			h.handleError(c, err)
			return
		}
		presentation.SendSuccessResponse(c, http.StatusOK, "Invitation valid", invitationDetails)
		return
	}

	// Fallback: direct call (works when RLS is not enforced)
	invitationDetails, err := h.invitationService.ValidateInvitationToken(c.Request.Context(), token)
	if err != nil {
		if isInvitationTokenNotFound(err) && h.handleRenterValidateFallback(c, token) {
			return
		}
		h.handleError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Invitation valid", invitationDetails)
}

// handleRenterValidateFallback attempts the renter-token fallback for the
// canonical validate endpoint when the token didn't resolve as a team
// invitation. It returns true once it has fully handled the HTTP response
// (success or a renter-specific error) — the caller must return immediately
// in that case. It returns false when the renter port isn't wired or the
// token doesn't resolve as a renter invitation either, so the caller falls
// back to its own original team-side "invalid or expired" error.
func (h *TeamInvitationHandler) handleRenterValidateFallback(c *gin.Context, token string) bool {
	if h.renterPort == nil {
		return false
	}
	found, renterDetails, err := h.renterPort.ValidateToken(c.Request.Context(), token)
	if !found {
		return false
	}
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid or expired invitation", err)
		return true
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Invitation valid", renterTokenToValidateResponse(renterDetails))
	return true
}

// renterTokenToValidateResponse projects a renter-token fallback result onto
// the SAME ValidateInvitationTokenResponse shape the team path returns, so
// frontend consumers of the canonical GET /api/v1/invitations/validate see
// one contract regardless of which party_type the token resolved to.
func renterTokenToValidateResponse(d *services.RenterTokenDetails) *services.ValidateInvitationTokenResponse {
	firstName, lastName := splitFullName(d.FullName)
	return &services.ValidateInvitationTokenResponse{
		ID:        d.RenterID,
		Email:     d.Email,
		Role:      "renter",
		RoleName:  "Renter",
		ExpiresAt: d.ExpiresAt.Format(time.RFC3339),
		Status:    d.Status,
		FirstName: firstName,
		LastName:  lastName,
		PartyType: d.PartyType,
	}
}

// splitFullName best-effort splits a renter's full name into first/last for
// the validate response's pre-populated name fields (mirrors how the team
// path pre-populates names for a linked owner). The whole string becomes
// FirstName when there's no space.
func splitFullName(fullName string) (first, last string) {
	fullName = strings.TrimSpace(fullName)
	if fullName == "" {
		return "", ""
	}
	parts := strings.SplitN(fullName, " ", 2)
	if len(parts) == 1 {
		return parts[0], ""
	}
	return parts[0], parts[1]
}

// handleError handles errors and sends appropriate HTTP responses
func (h *TeamInvitationHandler) handleError(c *gin.Context, err error) {
	if errors.Is(err, userDomain.ErrUserQuotaExceeded) {
		presentation.SendErrorResponseWithCode(c, http.StatusConflict,
			"entitlement.quota_exceeded", "Your plan's team-member limit has been reached.", nil)
		return
	}
	switch err.(type) {
	case *domain.ValidationError:
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
	case *domain.NotFoundError:
		presentation.SendErrorResponse(c, http.StatusNotFound, err.Error(), err)
	case *domain.BusinessLogicError:
		presentation.SendErrorResponse(c, http.StatusUnprocessableEntity, err.Error(), err)
	case *domain.AuthorizationError:
		presentation.SendErrorResponse(c, http.StatusForbidden, err.Error(), err)
	default:
		h.logger.Error("Unexpected error in team invitation handler",
			domain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "An unexpected error occurred", err)
	}
}
