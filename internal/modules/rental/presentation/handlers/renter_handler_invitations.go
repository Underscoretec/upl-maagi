package handlers

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/jackc/pgx/v5"

	"maagi/internal/modules/rental/application/services"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/presentation"
)

// SendRenterInvitation sends a portal access invitation to a renter
// @Summary Send renter portal invitation
// @Description Send an invitation to a renter to access the renter portal. Used for bulk-imported renters who don't have user accounts.
// @Tags Renter Profiles
// @Accept json
// @Produce json
// @Param renter_id path string true "Renter ID"
// @Success 200 {object} presentation.APISuccessResponse{data=services.RenterInvitationResult}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/{renter_id}/invite [post]
func (h *RenterProfileHandler) SendRenterInvitation(c *gin.Context) {
	if h.invitationService == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Invitation service not configured", nil)
		return
	}

	renterIDStr := c.Param("id")
	if renterIDStr == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Renter ID is required", nil)
		return
	}

	renterID, err := domain.ParseID(renterIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid renter ID", err)
		return
	}

	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", err)
		return
	}

	userID, err := getUserIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", err)
		return
	}

	result, err := h.invitationService.SendInvitation(c.Request.Context(), services.SendRenterInvitationRequest{
		RenterID: renterID,
		TenantID: tenantID,
		SentBy:   userID,
	})
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to send invitation", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Invitation sent successfully", result)
}

// ResendRenterInvitation resends a portal access invitation to a renter
// @Summary Resend renter portal invitation
// @Description Resend an invitation to a renter, generating a new invitation token
// @Tags Renter Profiles
// @Accept json
// @Produce json
// @Param renter_id path string true "Renter ID"
// @Success 200 {object} presentation.APISuccessResponse{data=services.RenterInvitationResult}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/{renter_id}/invite/resend [post]
func (h *RenterProfileHandler) ResendRenterInvitation(c *gin.Context) {
	if h.invitationService == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Invitation service not configured", nil)
		return
	}

	renterIDStr := c.Param("id")
	if renterIDStr == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Renter ID is required", nil)
		return
	}

	renterID, err := domain.ParseID(renterIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid renter ID", err)
		return
	}

	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", err)
		return
	}

	userID, err := getUserIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", err)
		return
	}

	result, err := h.invitationService.ResendInvitation(c.Request.Context(), renterID, tenantID, userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to resend invitation", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Invitation resent successfully", result)
}

// CancelRenterInvitation cancels a pending portal invitation
// @Summary Cancel renter portal invitation
// @Description Cancel a pending invitation to a renter
// @Tags Renter Profiles
// @Produce json
// @Param renter_id path string true "Renter ID"
// @Success 200 {object} presentation.APISuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/{renter_id}/invite [delete]
func (h *RenterProfileHandler) CancelRenterInvitation(c *gin.Context) {
	if h.invitationService == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Invitation service not configured", nil)
		return
	}

	renterIDStr := c.Param("id")
	if renterIDStr == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Renter ID is required", nil)
		return
	}

	renterID, err := domain.ParseID(renterIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid renter ID", err)
		return
	}

	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", err)
		return
	}

	err = h.invitationService.CancelInvitation(c.Request.Context(), renterID, tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to cancel invitation", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Invitation cancelled successfully", nil)
}

// ValidateRenterInvitationToken runs the RLS-safe validate flow for a renter
// invitation token — lookup the tenant via the SECURITY DEFINER function,
// then validate inside a tenant-scoped transaction — with no HTTP concerns,
// so the logic lives in exactly one place for both the direct public
// endpoint (ValidateRenterInvitation, below) and the team-invitation
// handler's canonical-endpoint fallback (user module's RenterInvitationPort).
//
// found=false means the token does not resolve to any renter invitation at
// all — the caller should treat it as "not a renter token" and fall back to
// its own not-found handling. found=true with a non-nil err means the token
// IS a renter invitation token but failed validation (expired, already
// accepted, etc.) — that error should be surfaced to the caller as-is.
func (h *RenterProfileHandler) ValidateRenterInvitationToken(ctx context.Context, token string) (found bool, details *services.RenterInvitationDetails, err error) {
	if h.invitationService == nil || h.renterRepo == nil || h.pool == nil {
		return false, nil, fmt.Errorf("renter invitation validation not configured")
	}

	tenantID, _, lookupErr := h.renterRepo.LookupInvitationTenant(ctx, token)
	if lookupErr != nil {
		// Token doesn't resolve to a renter invitation at all.
		return false, nil, lookupErr
	}

	err = database.RunInTenantTx(ctx, h.pool, tenantID.String(), "tenant", func(txCtx context.Context, _ pgx.Tx) error {
		var innerErr error
		details, innerErr = h.invitationService.ValidateInvitation(txCtx, token)
		return innerErr
	})
	return true, details, err
}

// ValidateRenterInvitation validates an invitation token (public endpoint)
// @Summary Validate renter invitation token
// @Description Validate an invitation token and return renter details for acceptance form
// @Tags Renter Invitations
// @Produce json
// @Param token path string true "Invitation token"
// @Success 200 {object} presentation.APISuccessResponse{data=services.RenterInvitationDetails}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 410 {object} presentation.APIErrorResponse
// @Router /rental/invitations/{token}/validate [get]
//
// Deprecated: superseded by the canonical GET /api/v1/invitations/validate
// (registered in cmd/api/bootstrap/modules/user.go), which resolves both team
// and renter tokens. Kept working — already-sent invitation emails may embed
// this URL — via the Deprecated middleware at the route registration site
// (cmd/api/bootstrap/modules/rental.go).
func (h *RenterProfileHandler) ValidateRenterInvitation(c *gin.Context) {
	if h.invitationService == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Invitation service not configured", nil)
		return
	}

	token := c.Param("token")
	if token == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invitation token is required", nil)
		return
	}

	// Public endpoint: no tenant context from middleware.
	// Use the SECURITY DEFINER lookup function to find the tenant, then set RLS context.
	if h.renterRepo != nil && h.pool != nil {
		_, details, err := h.ValidateRenterInvitationToken(c.Request.Context(), token)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid or expired invitation", err)
			return
		}
		presentation.SendSuccessResponse(c, http.StatusOK, "Invitation is valid", details)
		return
	}

	// Fallback: direct call (works when RLS is not enforced)
	details, err := h.invitationService.ValidateInvitation(c.Request.Context(), token)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid or expired invitation", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Invitation is valid", details)
}

// AcceptRenterInvitation accepts an invitation and links a user account
// @Summary Accept renter invitation
// @Description Accept an invitation and link the renter profile to a user account
// @Tags Renter Invitations
// @Accept json
// @Produce json
// @Param token path string true "Invitation token"
// @Param body body AcceptRenterInvitationRequest true "User account to link"
// @Success 200 {object} presentation.APISuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 410 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /rental/invitations/{token}/accept [post]
func (h *RenterProfileHandler) AcceptRenterInvitation(c *gin.Context) {
	if h.invitationService == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Invitation service not configured", nil)
		return
	}

	token := c.Param("token")
	if token == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invitation token is required", nil)
		return
	}

	var req AcceptRenterInvitationRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	userID, err := domain.ParseID(req.UserID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	err = h.invitationService.AcceptInvitation(c.Request.Context(), services.AcceptRenterInvitationRequest{
		Token:  token,
		UserID: userID,
	})
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to accept invitation", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Invitation accepted successfully", nil)
}

// PublicAcceptRenterInvitationToken runs the full renter public-accept flow —
// lookup the tenant via the SECURITY DEFINER function, then inside a
// tenant-scoped transaction: validate the token, create a user account with
// the renter role, and link it to the renter profile. It issues no JWT
// tokens (the caller does, so each caller controls its own
// login/response shape) and has no HTTP concerns, so the logic lives in
// exactly one place for both the direct public endpoint
// (PublicAcceptRenterInvitation, below) and the team-invitation handler's
// canonical-endpoint fallback (user module's RenterInvitationPort).
//
// found=false means the token does not resolve to any renter invitation at
// all — the caller should treat it as "not a renter token" and fall back to
// its own not-found handling. found=true with a non-nil err means the token
// IS a renter invitation but acceptance failed (expired, role missing,
// weak password, etc.).
func (h *RenterProfileHandler) PublicAcceptRenterInvitationToken(ctx context.Context, token, firstName, lastName, password, locale string) (found bool, user *userDomain.User, err error) {
	if h.invitationService == nil || h.userRepo == nil || h.roleRepo == nil || h.renterRepo == nil || h.pool == nil {
		return false, nil, fmt.Errorf("renter invitation acceptance not configured")
	}

	// Step 1: RLS-safe lookup to find the tenant for this token.
	tenantID, _, lookupErr := h.renterRepo.LookupInvitationTenant(ctx, token)
	if lookupErr != nil {
		// Token doesn't resolve to a renter invitation at all.
		return false, nil, lookupErr
	}

	if len(password) < 8 {
		return true, nil, fmt.Errorf("password must be at least 8 characters")
	}

	// Step 2: Run the full accept flow inside an RLS-scoped transaction.
	err = database.RunInTenantTx(ctx, h.pool, tenantID.String(), "tenant", func(txCtx context.Context, _ pgx.Tx) error {
		// Validate the token and retrieve renter details (also checks expiry).
		details, vErr := h.invitationService.ValidateInvitation(txCtx, token)
		if vErr != nil {
			return fmt.Errorf("invalid or expired invitation: %w", vErr)
		}

		// Resolve the renter-portal role for this tenant. The slug is inconsistent
		// across tenants (legacy "tenant" vs the canonical "renter" — see the
		// tenant→renter role-slug migration), so try both before failing.
		role, rErr := h.roleRepo.FindBySlug(txCtx, details.TenantID, "renter")
		if rErr != nil {
			role, rErr = h.roleRepo.FindBySlug(txCtx, details.TenantID, "tenant")
		}
		if rErr != nil {
			return fmt.Errorf("renter role not configured: %w", rErr)
		}

		// Build the email value object from the invitation details.
		email, eErr := domain.NewEmail(details.Email)
		if eErr != nil {
			return fmt.Errorf("invalid email address in invitation: %w", eErr)
		}

		// Link the existing account when the email already has a user. The lookup is
		// GLOBAL (email is globally unique; a renter is one identity that can span
		// tenants), so we reuse the same user rather than create a per-tenant
		// duplicate — and avoid the idx_users_email_tenant_unique violation when the
		// account already exists (e.g. the renter accepted elsewhere, or the
		// invitation was resent). Otherwise create the account with the renter role.
		// Either way the account takes the renter's phone when it has none, so the
		// renter can sign in by phone.
		if existing, findErr := h.userRepo.FindByEmailGlobal(txCtx, email); findErr == nil && existing != nil {
			user = existing
			if user.AdoptPhoneIfEmpty(details.Phone) {
				if uErr := h.userRepo.Update(txCtx, user); uErr != nil {
					return fmt.Errorf("failed to save the phone on the account: %w", uErr)
				}
			}
		} else {
			var uErr error
			user, uErr = userDomain.NewUserWithRole(email, password, firstName, lastName, *role, details.TenantID)
			if uErr != nil {
				return fmt.Errorf("failed to create user account: %w", uErr)
			}
			if locale != "" {
				user.PreferredLanguage = locale
			}
			user.AdoptPhoneIfEmpty(details.Phone)
			if cErr := h.userRepo.Create(txCtx, user); cErr != nil {
				return fmt.Errorf("failed to save user account: %w", cErr)
			}
		}

		// Accept the invitation and link the user to the renter profile.
		if aErr := h.invitationService.AcceptInvitation(txCtx, services.AcceptRenterInvitationRequest{
			Token:    token,
			UserID:   user.GetID(),
			TenantID: details.TenantID,
		}); aErr != nil {
			return fmt.Errorf("failed to link renter profile: %w", aErr)
		}

		return nil
	})
	if err != nil {
		return true, nil, err
	}
	return true, user, nil
}

// PublicAcceptRenterInvitation handles POST /api/v1/rental/invitations/accept (public endpoint).
// It validates the invitation token, creates a user account for the renter, links that
// account to the renter profile, and returns JWT tokens so the renter is logged in
// immediately after accepting.
//
// @Summary Accept renter invitation (public)
// @Description Validate token, create user account, link renter profile, return JWT tokens
// @Tags Renter Invitations
// @Accept json
// @Produce json
// @Param body body PublicAcceptRenterInvitationRequest true "Invitation acceptance payload"
// @Success 200 {object} presentation.APISuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /rental/invitations/accept [post]
//
// Deprecated: superseded by the canonical POST /api/v1/invitations/accept
// (registered in cmd/api/bootstrap/modules/user.go), which resolves both team
// and renter tokens. Kept working — already-sent invitation emails may embed
// this URL — via the Deprecated middleware at the route registration site
// (cmd/api/bootstrap/modules/rental.go).
func (h *RenterProfileHandler) PublicAcceptRenterInvitation(c *gin.Context) {
	if h.invitationService == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Invitation service not configured", nil)
		return
	}
	if h.userRepo == nil || h.roleRepo == nil || h.authService == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "User creation not configured for renter invitations", nil)
		return
	}
	if h.renterRepo == nil || h.pool == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Database context not configured for renter invitations", nil)
		return
	}

	var req PublicAcceptRenterInvitationRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	if len(req.Password) < 8 {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Password must be at least 8 characters", nil)
		return
	}

	found, user, err := h.PublicAcceptRenterInvitationToken(c.Request.Context(), req.Token, req.FirstName, req.LastName, req.Password, req.PreferredLanguage)
	if !found {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid or expired invitation", err)
		return
	}
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Public renter invitation acceptance failed",
				domain.Field{Key: "error", Value: err.Error()})
		}
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	// Issue JWT tokens for immediate login (outside RLS context — no tenant scoping needed).
	accessToken, refreshToken, err := h.authService.GenerateTokens(user)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to generate tokens after renter invitation acceptance",
				domain.Field{Key: "user_id", Value: user.GetID().String()},
				domain.Field{Key: "error", Value: err.Error()})
		}
		// User and renter profile are linked — return success without tokens.
		presentation.SendSuccessResponse(c, http.StatusOK, "Invitation accepted successfully", gin.H{
			"user_id": user.GetID().String(),
		})
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Invitation accepted successfully", gin.H{
		"user_id":       user.GetID().String(),
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	})
}
