package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/user/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// InvitationHandler is the unified invitation surface (POST /api/v1/invitations
// and /invitations/bulk) over the InvitationFacade — it routes by party_type to
// the staff/owner engine or the renter flow. See
// docs/proposals/architecture/unified-invitation-service.md.
type InvitationHandler struct {
	facade *services.InvitationFacade
	logger domain.Logger
}

// NewInvitationHandler constructs the unified invitation handler.
func NewInvitationHandler(facade *services.InvitationFacade, logger domain.Logger) *InvitationHandler {
	return &InvitationHandler{facade: facade, logger: logger}
}

type createInvitationBody struct {
	PartyType string                 `json:"party_type"` // staff|owner|renter|vendor (default staff)
	Email     string                 `json:"email"`      // staff/owner
	Role      string                 `json:"role"`       // staff/owner
	PartyID   string                 `json:"party_id"`   // renter_id for party_type=renter
	Locale    string                 `json:"locale"`
	Metadata  map[string]interface{} `json:"metadata"`
}

func (b createInvitationBody) toUnified(tenantID, userID domain.ID) (services.UnifiedCreateRequest, error) {
	req := services.UnifiedCreateRequest{
		PartyType: b.PartyType,
		Email:     b.Email,
		Role:      b.Role,
		Locale:    b.Locale,
		Metadata:  b.Metadata,
		InvitedBy: userID,
		TenantID:  tenantID,
	}
	if b.PartyID != "" {
		pid, err := domain.ParseID(b.PartyID)
		if err != nil {
			return req, err
		}
		req.PartyID = pid
	}
	return req, nil
}

func invitationContext(c *gin.Context) (tenantID, userID domain.ID, ok bool) {
	tv, e1 := c.Get("tenant_id")
	uv, e2 := c.Get("user_id")
	if !e1 || !e2 {
		return domain.ID{}, domain.ID{}, false
	}
	t, err1 := presentation.ParseIDFromContext(tv)
	u, err2 := presentation.ParseIDFromContext(uv)
	if err1 != nil || err2 != nil {
		return domain.ID{}, domain.ID{}, false
	}
	return t, u, true
}

// Create handles POST /api/v1/invitations — one invitation, routed by party_type.
func (h *InvitationHandler) Create(c *gin.Context) {
	tenantID, userID, ok := invitationContext(c)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant/user context not resolved", nil)
		return
	}
	var body createInvitationBody
	if err := c.ShouldBindJSON(&body); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}
	req, err := body.toUnified(tenantID, userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid party_id", err)
		return
	}
	summary, err := h.facade.Create(c.Request.Context(), req)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to create invitation", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "Invitation created", summary)
}

type actionInvitationBody struct {
	Action    string `json:"action"`     // revoke|resend
	PartyType string `json:"party_type"` // staff|owner|renter|vendor (default staff)
}

// Action handles PATCH /api/v1/invitations/:id — unified revoke/resend,
// routed by party_type to the team-invitations engine (ID = team_invitation
// id) or the renter flow (ID = renter_id). See
// docs/proposals/architecture/unified-invitation-service.md.
func (h *InvitationHandler) Action(c *gin.Context) {
	tenantID, userID, ok := invitationContext(c)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant/user context not resolved", nil)
		return
	}
	id, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid invitation ID", err)
		return
	}
	var body actionInvitationBody
	if err := c.ShouldBindJSON(&body); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}
	req := services.UnifiedActionRequest{
		PartyType: body.PartyType,
		ID:        id,
		TenantID:  tenantID,
		ActedBy:   userID,
	}
	switch body.Action {
	case "revoke":
		if err := h.facade.Revoke(c.Request.Context(), req); err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to revoke invitation", err)
			return
		}
		presentation.SendSuccessResponse(c, http.StatusOK, "Invitation revoked", nil)
	case "resend":
		if err := h.facade.Resend(c.Request.Context(), req); err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to resend invitation", err)
			return
		}
		presentation.SendSuccessResponse(c, http.StatusOK, "Invitation resent", nil)
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Unknown action (expected revoke or resend)", nil)
	}
}

// List handles GET /api/v1/invitations — aggregates team (staff/owner/vendor)
// and renter invitations into one party-type-agnostic listing. Optional
// ?party_type= and ?status= filters narrow the result.
func (h *InvitationHandler) List(c *gin.Context) {
	tenantID, _, ok := invitationContext(c)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant/user context not resolved", nil)
		return
	}
	req := services.UnifiedListRequest{
		PartyType: c.Query("party_type"),
		Status:    c.Query("status"),
		TenantID:  tenantID,
	}
	items, err := h.facade.List(c.Request.Context(), req)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to list invitations", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Invitations retrieved", gin.H{
		"invitations": items,
		"count":       len(items),
	})
}

// CreateBulk handles POST /api/v1/invitations/bulk — many invitations with
// partial-success semantics (per-row Successful/Failed), mixed party types allowed.
func (h *InvitationHandler) CreateBulk(c *gin.Context) {
	tenantID, userID, ok := invitationContext(c)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant/user context not resolved", nil)
		return
	}
	var body struct {
		Invitations []createInvitationBody `json:"invitations" binding:"required,dive"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}
	reqs := make([]services.UnifiedCreateRequest, 0, len(body.Invitations))
	for _, b := range body.Invitations {
		req, err := b.toUnified(tenantID, userID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid party_id in one of the invitations", err)
			return
		}
		reqs = append(reqs, req)
	}
	result := h.facade.CreateBulk(c.Request.Context(), reqs)
	presentation.SendSuccessResponse(c, http.StatusOK, "Bulk invitations processed", result)
}
