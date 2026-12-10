package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"maagi/internal/modules/auth/application/interfaces"
	"maagi/internal/modules/auth/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// MagicLinkHandler handles magic link authentication HTTP requests
type MagicLinkHandler struct {
	magicLinkService   *services.MagicLinkService
	userRepo           interfaces.AuthUserRepository
	tenantNameResolver TenantNameResolver
	selfSignupChecker  SelfSignupChecker
}

// NewMagicLinkHandler creates a new magic link handler
func NewMagicLinkHandler(magicLinkService *services.MagicLinkService, userRepo interfaces.AuthUserRepository, opts ...func(*MagicLinkHandler)) *MagicLinkHandler {
	h := &MagicLinkHandler{
		magicLinkService: magicLinkService,
		userRepo:         userRepo,
	}
	for _, opt := range opts {
		opt(h)
	}
	return h
}

// WithMagicLinkSelfSignupChecker sets the self-signup checker on the magic link handler
func WithMagicLinkSelfSignupChecker(c SelfSignupChecker) func(*MagicLinkHandler) {
	return func(h *MagicLinkHandler) {
		h.selfSignupChecker = c
	}
}

// WithMagicLinkTenantNameResolver sets the tenant name resolver on the magic link handler
func WithMagicLinkTenantNameResolver(r TenantNameResolver) func(*MagicLinkHandler) {
	return func(h *MagicLinkHandler) {
		h.tenantNameResolver = r
	}
}

// RequestMagicLink handles POST /api/v1/auth/magic-link/request
func (h *MagicLinkHandler) RequestMagicLink(c *gin.Context) {
	type RequestMagicLinkPayload struct {
		Email       string `json:"email" binding:"required,email"`
		TenantID    string `json:"tenant_id" binding:"omitempty,uuid"` // Optional for new signups
		RedirectURL string `json:"redirect_url"`                       // Optional redirect after verification
	}

	var req RequestMagicLinkPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Parse tenant ID if provided, otherwise lookup user to determine tenant ID
	var tenantID domain.ID
	if req.TenantID != "" {
		parsedID, err := domain.ParseID(req.TenantID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
			return
		}
		tenantID = parsedID
	} else {
		// Try to find existing user(s) to determine their tenant_id
		email, err := domain.NewEmail(req.Email)
		if err == nil {
			users, err := h.userRepo.FindAllByEmail(c.Request.Context(), email)
			if err == nil && len(users) == 1 {
				// Single tenant — use their tenant ID
				tenantID = users[0].GetTenantID()
			} else if err == nil && len(users) > 1 {
				// Multiple tenants — require selection
				tenantOptions := make([]map[string]string, 0, len(users))
				for _, u := range users {
					tenantName := ""
					if h.tenantNameResolver != nil {
						tenantName = h.tenantNameResolver.GetTenantName(c.Request.Context(), u.GetTenantID())
					}
					role := ""
					roleSlug := ""
					if u.PrimaryRole != nil {
						role = u.PrimaryRole.Name
						roleSlug = u.PrimaryRole.Slug
					}
					tenantOptions = append(tenantOptions, map[string]string{
						"tenant_id":      u.GetTenantID().String(),
						"tenant_name":    tenantName,
						"user_role":      role,
						"user_role_slug": roleSlug,
					})
				}
				presentation.SendErrorResponseWithDetails(c, http.StatusConflict,
					"tenant_selection_required",
					"Multiple organizations found. Please select one.",
					map[string]interface{}{"tenants": tenantOptions})
				return
			} else {
				// User doesn't exist — return success without sending email
				// to prevent email enumeration attacks (no-op for non-existent users)
				presentation.SendSuccessResponse(c, http.StatusOK, "Magic link request processed", gin.H{
					"message": "If an account exists with this email, you will receive a magic link shortly.",
				})
				return
			}
		} else {
			// Invalid email - use zero ID and let the service handle validation
			tenantID = domain.ID{}
		}
	}

	// Generate and send magic link
	if err := h.magicLinkService.GenerateMagicLink(c.Request.Context(), req.Email, tenantID); err != nil {
		// Check error type for appropriate response
		switch err.(type) {
		case *domain.ValidationError:
			presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		case *domain.BusinessLogicError:
			// Could be rate limiting or other business logic errors
			if err.Error() == "rate_limit_exceeded" {
				presentation.SendErrorResponse(c, http.StatusTooManyRequests, "Too many magic link requests, please try again later", err)
				return
			}
			presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		default:
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to send magic link", err)
		}
		return
	}

	// Return success response
	presentation.SendSuccessResponse(c, http.StatusOK, "Magic link sent successfully", gin.H{
		"email":      req.Email,
		"expires_in": 900, // 15 minutes in seconds
		"message":    "Please check your email for the magic link",
	})
}

// VerifyMagicLink handles POST /api/v1/auth/magic-link/verify
func (h *MagicLinkHandler) VerifyMagicLink(c *gin.Context) {
	type VerifyMagicLinkPayload struct {
		Token string `json:"token" binding:"required"`
	}

	var req VerifyMagicLinkPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Validate magic link and authenticate user
	result, err := h.magicLinkService.ValidateMagicLink(c.Request.Context(), req.Token)
	if err != nil {
		if sendPortalNotAvailable(c, err) {
			return
		}
		if sendTenantNotActive(c, err) {
			return
		}
		// Check error type for appropriate response
		switch e := err.(type) {
		case *domain.ValidationError:
			presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		case *domain.BusinessLogicError:
			// Check if this is a new signup that needs to complete wizard
			// Use SendErrorResponseWithCode to include the error code in response
			if e.Code == "signup_incomplete" {
				presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, e.Code, e.Message, nil)
				return
			}
			// For other business logic errors (expired, used, etc.)
			presentation.SendErrorResponse(c, http.StatusUnauthorized, "Invalid or expired magic link", err)
		case *domain.NotFoundError:
			presentation.SendErrorResponse(c, http.StatusUnauthorized, "Invalid or expired magic link", err)
		default:
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to verify magic link", err)
		}
		return
	}

	// Resolve tenant name for display
	tenantName := ""
	if h.tenantNameResolver != nil && !result.User.TenantID.IsEmpty() {
		tenantName = h.tenantNameResolver.GetTenantName(c.Request.Context(), result.User.TenantID)
	}

	// Return authentication response
	responseData := gin.H{
		"user": gin.H{
			"id":           result.User.GetID().String(),
			"email":        result.User.Email.String(),
			"first_name":   result.User.FirstName,
			"last_name":    result.User.LastName,
			"tenant_id":    result.User.TenantID.String(),
			"tenant_name":  tenantName,
			"status":       result.User.Status,
			"primary_role": func() *string {
				if role := result.User.GetPrimaryRole(); role != nil {
					return &role.Name
				}
				return nil
			}(),
			"roles":      result.User.GetRoleNames(),
			"ui_profile": result.User.GetUIProfile(),
		},
		"access_token":  result.AccessToken,
		"refresh_token": result.RefreshToken,
		"expires_in":    result.ExpiresIn,
		"token_type":    "Bearer",
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Authentication successful", responseData)
}

// CompleteSignup handles POST /api/v1/auth/magic-link/complete-signup
// This endpoint initiates async agency signup wizard by:
// 1. Validating the magic link token
// 2. Creating the tenant/organization
// 3. Returning correlation ID for tracking async provisioning
//
// User provisioning happens asynchronously via event handlers.
// Frontend should poll GET /auth/wizard-status/:correlation_id or use SSE stream.
func (h *MagicLinkHandler) CompleteSignup(c *gin.Context) {
	if h.selfSignupChecker != nil && !h.selfSignupChecker.IsSelfSignupEnabled() {
		presentation.SendErrorResponse(c, http.StatusForbidden, "Self-service registration is currently disabled", nil)
		return
	}

	type CompleteSignupPayload struct {
		MagicLinkToken string `json:"magic_link_token" binding:"required"`
		Email          string `json:"email" binding:"required,email"`
		AgencyBasics   struct {
			AgencyName string `json:"agency_name" binding:"required,min=2,max=100"`
			FirstName  string `json:"first_name" binding:"required,min=2,max=50"`
			LastName   string `json:"last_name" binding:"required,min=2,max=50"`
		} `json:"agency_basics" binding:"required"`
		SubscriptionPlan string `json:"subscription_plan" binding:"required,oneof=starter professional enterprise"`
		SetupPreferences struct {
			TeamSize         string `json:"team_size" binding:"required,oneof=solo 2-10 10+"`
			HasMigrationData bool   `json:"has_migration_data"`
		} `json:"setup_preferences" binding:"required"`
	}

	var req CompleteSignupPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Generate correlation ID for tracking async completion
	correlationID := domain.NewID().String()

	// Call the service to initiate async signup
	result, err := h.magicLinkService.CompleteSignup(
		c.Request.Context(),
		correlationID,
		req.MagicLinkToken,
		req.AgencyBasics.AgencyName,
		req.AgencyBasics.FirstName,
		req.AgencyBasics.LastName,
		req.SubscriptionPlan,
	)

	if err != nil {
		// Check error type for appropriate response
		switch err.(type) {
		case *domain.ValidationError:
			presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		case *domain.BusinessLogicError:
			// Could be expired, used, or invalid token
			presentation.SendErrorResponse(c, http.StatusUnauthorized, "Invalid or expired magic link", err)
		case *domain.NotFoundError:
			presentation.SendErrorResponse(c, http.StatusUnauthorized, "Invalid or expired magic link", err)
		default:
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to initiate signup", err)
		}
		return
	}

	// Return 202 Accepted with correlation ID for async tracking
	responseData := gin.H{
		"correlation_id": result.CorrelationID,
		"tenant_id":      result.TenantID,
		"status_url":     "/api/v1/auth/wizard-status/" + result.CorrelationID,
		"stream_url":     "/api/v1/auth/wizard-status/" + result.CorrelationID + "/stream",
		"message":        "Account setup in progress - user provisioning happening asynchronously",
	}

	presentation.SendSuccessResponse(c, http.StatusAccepted, "Signup initiated successfully", responseData)
}

// GetWizardStatus handles GET /api/v1/auth/wizard-status/:correlation_id
// This is the polling fallback endpoint for checking async signup completion
func (h *MagicLinkHandler) GetWizardStatus(c *gin.Context) {
	correlationID := c.Param("correlation_id")

	if correlationID == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Correlation ID is required", nil)
		return
	}

	// Get wizard status from service
	status, err := h.magicLinkService.GetWizardStatus(c.Request.Context(), correlationID)
	if err != nil {
		// Check error type for appropriate response
		switch err.(type) {
		case *domain.NotFoundError:
			presentation.SendErrorResponse(c, http.StatusNotFound, "Wizard signup not found or expired", err)
		default:
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to check wizard status", err)
		}
		return
	}

	// Return status based on provisioning state
	switch status.Status {
	case "completed":
		// Signup completed - return user and tokens
		responseData := gin.H{
			"status":        status.Status,
			"tenant_id":     status.TenantID,
			"user":          status.User,
			"access_token":  status.AccessToken,
			"refresh_token": status.RefreshToken,
			"expires_in":    status.ExpiresIn,
			"token_type":    "Bearer",
			"message":       status.Message,
			"progress":      status.Progress,
		}
		presentation.SendSuccessResponse(c, http.StatusOK, status.Message, responseData)

	case "provisioning":
		// Still provisioning - return pending status
		responseData := gin.H{
			"status":    status.Status,
			"tenant_id": status.TenantID,
			"message":   status.Message,
			"progress":  status.Progress,
		}
		presentation.SendSuccessResponse(c, http.StatusOK, status.Message, responseData)

	case "failed":
		// Provisioning failed
		presentation.SendErrorResponse(c, http.StatusInternalServerError, status.Message, nil)

	default:
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Unknown wizard status", nil)
	}
}

// StreamWizardStatus handles GET /api/v1/auth/wizard-status/:correlation_id/stream
// This is the SSE endpoint for real-time wizard signup progress updates
func (h *MagicLinkHandler) StreamWizardStatus(c *gin.Context) {
	correlationID := c.Param("correlation_id")

	if correlationID == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Correlation ID is required", nil)
		return
	}

	// Set SSE headers
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no") // Disable nginx buffering
	c.Header("Access-Control-Allow-Origin", "*")

	// Flush headers immediately
	c.Writer.Flush()

	// Create a channel for completion signal
	done := make(chan bool)
	ticker := time.NewTicker(1 * time.Second) // Poll every second for updates
	timeout := time.After(90 * time.Second)   // 90-second timeout (increased for role provisioning)

	defer ticker.Stop()
	defer close(done)

	// Send initial connection event
	c.Writer.Write([]byte("event: connected\n"))
	c.Writer.Write([]byte("data: {\"message\":\"Connected to wizard status stream\"}\n\n"))
	c.Writer.Flush()

	for {
		select {
		case <-c.Request.Context().Done():
			// Client disconnected
			return

		case <-timeout:
			// Timeout reached
			c.Writer.Write([]byte("event: timeout\n"))
			c.Writer.Write([]byte("data: {\"message\":\"Stream timeout reached\"}\n\n"))
			c.Writer.Flush()
			return

		case <-ticker.C:
			// Poll wizard status
			status, err := h.magicLinkService.GetWizardStatus(c.Request.Context(), correlationID)
			if err != nil {
				// If not found, send error and close stream
				errData := fmt.Sprintf("data: {\"status\":\"error\",\"message\":\"%s\"}\n\n", err.Error())
				c.Writer.Write([]byte("event: error\n"))
				c.Writer.Write([]byte(errData))
				c.Writer.Flush()
				return
			}

			// Marshal status to JSON
			statusJSON, err := json.Marshal(status)
			if err != nil {
				continue
			}

			// Send status update
			c.Writer.Write([]byte("event: status\n"))
			c.Writer.Write([]byte(fmt.Sprintf("data: %s\n\n", statusJSON)))
			c.Writer.Flush()

			// If completed or failed, close the stream
			if status.Status == "completed" || status.Status == "failed" {
				return
			}
		}
	}
}
