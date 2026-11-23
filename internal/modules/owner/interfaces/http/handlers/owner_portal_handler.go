package handlers

import (
	"github.com/gin-gonic/gin"

	ownerServices "maagi/internal/modules/owner/application/services"
	ownerDomain "maagi/internal/modules/owner/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// OwnerPortalHandler handles owner portal endpoints using the /me pattern
type OwnerPortalHandler struct {
	portalService *ownerServices.OwnerPortalService
	ownerRepo     ownerDomain.OwnerRepository
	// statementService is used for the richer /me/statements listing (Phase 1 F4).
	// Optional: when nil, the listing endpoint is unavailable.
	statementService *ownerServices.OwnerStatementService
}

// NewOwnerPortalHandler creates a new owner portal handler
func NewOwnerPortalHandler(
	portalService *ownerServices.OwnerPortalService,
) *OwnerPortalHandler {
	return &OwnerPortalHandler{
		portalService: portalService,
	}
}

// NewOwnerPortalHandlerWithRepo creates a new owner portal handler with owner repository
// This enables proper user_id to owner_id lookup for portal endpoints
func NewOwnerPortalHandlerWithRepo(
	portalService *ownerServices.OwnerPortalService,
	ownerRepo ownerDomain.OwnerRepository,
) *OwnerPortalHandler {
	return &OwnerPortalHandler{
		portalService: portalService,
		ownerRepo:     ownerRepo,
	}
}

// SetStatementService wires the statement service for F4 Phase 1 listing.
// Called from bootstrap after both services are constructed.
func (h *OwnerPortalHandler) SetStatementService(svc *ownerServices.OwnerStatementService) {
	h.statementService = svc
}

// getOwnerIDFromUserContext looks up the owner record by the authenticated user's ID
// Returns the owner's ID (not the user's ID) for use in portal endpoints
func (h *OwnerPortalHandler) getOwnerIDFromUserContext(c *gin.Context) (sharedDomain.ID, sharedDomain.ID, error) {
	userID, err := getIDFromContext(c, "user_id")
	if err != nil {
		return sharedDomain.ID{}, sharedDomain.ID{}, err
	}

	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		return sharedDomain.ID{}, sharedDomain.ID{}, err
	}

	// If owner repository is available, look up the owner by user_id
	if h.ownerRepo != nil {
		owner, err := h.ownerRepo.GetByUserID(c.Request.Context(), tenantID, userID)
		if err != nil {
			return sharedDomain.ID{}, tenantID, err
		}
		if owner != nil {
			return owner.ID, tenantID, nil
		}

		// Multi-tenant fallback: an owner record may exist in this tenant with the same
		// email but a NULL user_id (e.g. the user accepted an invite in a different
		// tenant first and only that record got the FK backfilled). Match by JWT email.
		if emailVal, ok := c.Get("email"); ok {
			if email, ok := emailVal.(string); ok && email != "" {
				owner, err := h.ownerRepo.GetByEmail(c.Request.Context(), tenantID, email)
				if err == nil && owner != nil {
					return owner.ID, tenantID, nil
				}
			}
		}

		return sharedDomain.ID{}, tenantID, sharedDomain.NewNotFoundError("owner", "no owner profile found for this user")
	}

	// Fallback: assume user_id == owner_id (legacy behavior, for backwards compatibility)
	return userID, tenantID, nil
}

// ========== Payment Status Endpoints ==========

// ========== Legal Document Endpoints ==========

// ========== Message Endpoints ==========

// SendMessageRequest represents a request to send a message to the agency
type SendMessageRequest struct {
	Topic       string           `json:"topic" binding:"required"`
	MessageText string           `json:"message_text" binding:"required"`
	PropertyID  *sharedDomain.ID `json:"property_id,omitempty"`
	ParentID    *sharedDomain.ID `json:"parent_id,omitempty"`
}

// ========== Activity Endpoints ==========

// ========== Home Dashboard Endpoint ==========

// ========== Property Endpoints ==========

// ========== Financial Endpoints ==========

// ========== Agreement Endpoints ==========

// ========== Engagement Endpoints ==========

// ========== Analytics Endpoint ==========

// ========== Maintenance Endpoint ==========

// ========== Reports Endpoints ==========

// ========== F4 — Statement List + Preview Endpoints ==========

// Note: Helper functions getIDFromContext and parseIntQuery are defined in owner_financial_handler.go
