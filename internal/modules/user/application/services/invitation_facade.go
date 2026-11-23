package services

import (
	"context"
	"fmt"
	"time"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// RenterInvitationPort lets the unified facade delegate renter-party invitations
// to the rental module without a direct dependency (wired at bootstrap, like
// OwnerUserLinker). Renter invitations live on the renter entity, so they are
// addressed by renter_id, not email; the port returns the renter's email for
// result reporting.
type RenterInvitationPort interface {
	SendRenterInvitation(ctx context.Context, tenantID, renterID, sentBy domain.ID) (email string, err error)

	// ListRenterInvitations lists renter-party invitations for the unified read
	// path (GET /api/v1/invitations). status, when non-empty, filters by the
	// renter's invitation_status (pending|accepted|expired|cancelled).
	ListRenterInvitations(ctx context.Context, tenantID domain.ID, status string) ([]RenterInvitationItem, error)

	// ValidateToken resolves a public invitation token against the renter
	// flow, for the canonical TeamInvitationHandler.ValidateInvitation
	// fallback (GET /api/v1/invitations/validate) — the single public,
	// auth-less entry point for both team and renter tokens.
	//
	// found=false means the token does not resolve to a renter invitation at
	// all; the caller falls back to its own "invalid or expired" response.
	// found=true with a non-nil err means the token IS a renter invitation
	// but failed validation (expired, already accepted, etc.) — that error
	// should be surfaced to the caller as-is, not swallowed into a fallback.
	ValidateToken(ctx context.Context, token string) (found bool, details *RenterTokenDetails, err error)

	// PublicAcceptToken runs the renter public-accept flow (create a user
	// account with the renter role, link the renter profile) for a token that
	// resolves as a renter invitation, for the canonical
	// TeamInvitationHandler.AcceptInvitation fallback
	// (POST /api/v1/invitations/accept). It issues no JWT tokens — the caller
	// does, exactly as it does for its own team-invitation acceptance — so
	// both paths return the same {user, access_token, refresh_token} shape.
	//
	// found=false means the token does not resolve to a renter invitation at
	// all. Renter acceptance is password-based only (mirrors the dedicated
	// /rental/invitations/accept endpoint) — there is no magic-link variant.
	PublicAcceptToken(ctx context.Context, token, firstName, lastName, password, locale string) (found bool, user *userDomain.User, err error)

	// CancelRenterInvitation cancels a pending renter-party invitation, for the
	// unified action surface (PATCH /api/v1/invitations/{id} action=revoke,
	// party_type=renter). renterID is the id addressed by the unified request.
	CancelRenterInvitation(ctx context.Context, tenantID, renterID domain.ID) error

	// ResendRenterInvitation resends a renter-party invitation (new token), for
	// the unified action surface (PATCH /api/v1/invitations/{id} action=resend,
	// party_type=renter).
	ResendRenterInvitation(ctx context.Context, tenantID, renterID, actedBy domain.ID) error
}

// RenterTokenDetails is the renter-side projection returned by
// RenterInvitationPort.ValidateToken — enough to render the canonical,
// party-type-agnostic invitation-validate response (ValidateInvitationTokenResponse)
// without the user module needing to know about rental's RenterInvitationDetails type.
type RenterTokenDetails struct {
	RenterID  domain.ID
	TenantID  domain.ID
	Email     string
	FullName  string
	ExpiresAt time.Time
	Status    string
	PartyType string // always userDomain.PartyTypeRenter ("renter") — carried for callers that just want the string
}

// RenterInvitationItem is one renter-party row returned by RenterInvitationPort.ListRenterInvitations.
type RenterInvitationItem struct {
	RenterID  domain.ID
	Email     string
	Name      string
	Status    string
	SentAt    *time.Time
	ExpiresAt *time.Time
}

// OwnerEligibilityPort lets the facade check, at invitation time, whether an
// owner record is eligible to receive a party_type=owner invitation (active and
// not already linked to a user). Optional — wired at bootstrap like
// RenterInvitationPort; when unset, the eligibility gate is skipped (current
// behavior preserved for callers/tests that don't wire it).
type OwnerEligibilityPort interface {
	IsOwnerInvitable(ctx context.Context, tenantID, ownerID domain.ID) (ok bool, reason string, err error)
	// OwnerName returns the owner's display name (company, or first+last) for the
	// invitation list, so owner rows show the name instead of the email. found=false
	// when the owner can't be resolved.
	OwnerName(ctx context.Context, tenantID, ownerID domain.ID) (name string, found bool)
}

// UnifiedCreateRequest is the party-type-agnostic create request for the facade.
// Staff/owner carry email+role; renter carries party_id (the renter_id).
type UnifiedCreateRequest struct {
	PartyType string // staff|owner|renter|vendor — defaults to staff
	Email     string // staff/owner
	Role      string // staff/owner
	PartyID   domain.ID
	Locale    string
	InvitedBy domain.ID
	TenantID  domain.ID
	Metadata  map[string]interface{}
}

func (r UnifiedCreateRequest) partyType() string {
	if r.PartyType == "" {
		return userDomain.PartyTypeStaff
	}
	return r.PartyType
}

// enrichForParty injects the party-scoped metadata the team-invitations engine
// uses to classify non-staff invitations, so a facade caller passes
// party_type + party_id (symmetric with how renter passes party_id=renter_id)
// instead of hand-building metadata. Existing keys are preserved.
//
//   - owner: metadata.owner_id (also drives the owner-user backfill on accept).
//   - vendor: metadata.party_type=vendor + metadata.vendor_id. Vendors are not
//     active yet — this records the classification so TeamInvitation.PartyType()
//     returns "vendor" and a VendorLinker can be registered (RegisterLinker) at
//     activation with no rework. Activation also needs the accept-side registry
//     dispatch (the deferred Phase-2 unification) + a vendor→user link.
func enrichForParty(partyType string, partyID domain.ID, metadata map[string]interface{}) map[string]interface{} {
	ensure := func(m map[string]interface{}) map[string]interface{} {
		if m == nil {
			return map[string]interface{}{}
		}
		return m
	}
	switch partyType {
	case userDomain.PartyTypeOwner:
		if !partyID.IsEmpty() {
			metadata = ensure(metadata)
			if _, ok := metadata["owner_id"]; !ok {
				metadata["owner_id"] = partyID.String()
			}
		}
	case userDomain.PartyTypeVendor:
		metadata = ensure(metadata)
		if _, ok := metadata["party_type"]; !ok {
			metadata["party_type"] = userDomain.PartyTypeVendor
		}
		if !partyID.IsEmpty() {
			if _, ok := metadata["vendor_id"]; !ok {
				metadata["vendor_id"] = partyID.String()
			}
		}
	}
	return metadata
}

// InvitationSummary is a party-type-agnostic summary of a created invitation.
type InvitationSummary struct {
	PartyType string `json:"party_type"`
	Target    string `json:"target"` // email (staff/owner) or renter_id (renter)
	Status    string `json:"status"`
}

// UnifiedBulkResult reports per-row outcomes for a bulk create (partial success).
type UnifiedBulkResult struct {
	Successful []InvitationSummary      `json:"successful"`
	Failed     []UnifiedInvitationError `json:"failed"`
}

// UnifiedInvitationError is one rejected bulk row.
type UnifiedInvitationError struct {
	PartyType string `json:"party_type"`
	Target    string `json:"target"`
	Error     string `json:"error"`
}

// UnifiedListRequest is the party-type-agnostic list request for the facade's
// read path (GET /api/v1/invitations).
type UnifiedListRequest struct {
	PartyType string // "" (all), staff|owner|renter|vendor
	Status    string // "" (all) — team side maps to InvitationStatus; renter side matches the renter's invitation_status verbatim
	TenantID  domain.ID
}

// InvitationListItem is one party-type-agnostic row in the unified invitation
// listing, normalized across the team-invitations engine and the renter flow.
type InvitationListItem struct {
	ID        string     `json:"id"`
	PartyType string     `json:"party_type"`
	Target    string     `json:"target"` // email (staff/owner) or renter_id (renter)
	Email     string     `json:"email"`
	Role      string     `json:"role"`
	Status    string     `json:"status"`
	SentAt    *time.Time `json:"sent_at,omitempty"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	InvitedBy string     `json:"invited_by,omitempty"`
	// Linked-user fields, populated for accepted rows (the invitee now has a user
	// account). They let the invitations UI offer account actions (reset password,
	// deactivate) alongside resend/revoke. Resolved by email (globally unique).
	UserID     string `json:"user_id,omitempty"`
	UserActive *bool  `json:"user_active,omitempty"`
}

// InvitationFacade is the unified entry point for invitations: it routes by
// party_type to the team-invitations engine (staff/owner/vendor — creates the
// user on accept) or the renter-entity flow (renter — links an existing user on
// accept). One surface, party-type-aware bulk. See
// docs/proposals/architecture/unified-invitation-service.md.
type InvitationFacade struct {
	team       *TeamInvitationService
	renterPort RenterInvitationPort // optional — renter invitations rejected until wired
	ownerPort  OwnerEligibilityPort // optional — owner eligibility gate skipped until wired
	logger     domain.Logger
}

// NewInvitationFacade constructs the facade over the team engine.
func NewInvitationFacade(team *TeamInvitationService, logger domain.Logger) *InvitationFacade {
	return &InvitationFacade{team: team, logger: logger}
}

// SetRenterPort wires the renter delegate.
func (f *InvitationFacade) SetRenterPort(p RenterInvitationPort) { f.renterPort = p }

// SetOwnerEligibilityPort wires the owner-eligibility gate.
func (f *InvitationFacade) SetOwnerEligibilityPort(p OwnerEligibilityPort) { f.ownerPort = p }

// Create issues one invitation, routing by party_type.
func (f *InvitationFacade) Create(ctx context.Context, req UnifiedCreateRequest) (*InvitationSummary, error) {
	switch req.partyType() {
	case userDomain.PartyTypeVendor:
		// Vendors are not activated yet — reject until the vendor flow ships
		// (see enrichForParty's vendor-infra comment).
		return nil, domain.NewValidationError("party_type", "vendor invitations are not available yet")
	case userDomain.PartyTypeRenter:
		if f.renterPort == nil {
			return nil, fmt.Errorf("renter invitations are not available (renter port not wired)")
		}
		if req.PartyID.IsEmpty() {
			return nil, domain.NewValidationError("party_id", "renter invitation requires party_id (renter_id)")
		}
		email, err := f.renterPort.SendRenterInvitation(ctx, req.TenantID, req.PartyID, req.InvitedBy)
		if err != nil {
			return nil, err
		}
		return &InvitationSummary{PartyType: userDomain.PartyTypeRenter, Target: email, Status: "pending"}, nil
	case userDomain.PartyTypeOwner:
		// Eligibility gate: an owner must be active and not already linked to a
		// user account. Skipped when the port isn't wired (keeps existing
		// behavior for callers/tests that don't set it up).
		if f.ownerPort != nil && !req.PartyID.IsEmpty() {
			ok, reason, err := f.ownerPort.IsOwnerInvitable(ctx, req.TenantID, req.PartyID)
			if err != nil {
				return nil, err
			}
			if !ok {
				if reason == "" {
					reason = "owner is not eligible for an invitation"
				}
				return nil, domain.NewValidationError("party_id", reason)
			}
		}
		return f.createViaTeam(ctx, req)
	default: // staff goes through the team-invitations engine
		return f.createViaTeam(ctx, req)
	}
}

// createViaTeam routes staff/owner through the team-invitations engine, which
// creates the user account on accept.
func (f *InvitationFacade) createViaTeam(ctx context.Context, req UnifiedCreateRequest) (*InvitationSummary, error) {
	inv, err := f.team.CreateInvitation(ctx, CreateInvitationRequest{
		Email:     req.Email,
		Role:      req.Role,
		Locale:    req.Locale,
		InvitedBy: req.InvitedBy,
		TenantID:  req.TenantID,
		Metadata:  enrichForParty(req.partyType(), req.PartyID, req.Metadata),
	})
	if err != nil {
		return nil, err
	}
	return &InvitationSummary{PartyType: inv.PartyType(), Target: inv.Email.String(), Status: string(inv.Status)}, nil
}

// CreateBulk issues many invitations with partial-success semantics: each row is
// independent, a failure lands in Failed and never aborts the batch. Mixed party
// types are allowed.
func (f *InvitationFacade) CreateBulk(ctx context.Context, reqs []UnifiedCreateRequest) *UnifiedBulkResult {
	result := &UnifiedBulkResult{
		Successful: make([]InvitationSummary, 0, len(reqs)),
		Failed:     make([]UnifiedInvitationError, 0),
	}
	for _, req := range reqs {
		summary, err := f.Create(ctx, req)
		if err != nil {
			target := req.Email
			if target == "" {
				target = req.PartyID.String()
			}
			result.Failed = append(result.Failed, UnifiedInvitationError{
				PartyType: req.partyType(),
				Target:    target,
				Error:     err.Error(),
			})
			continue
		}
		result.Successful = append(result.Successful, *summary)
	}
	return result
}

// includesTeamPartyType reports whether a List party_type filter should
// include the team-invitations engine's side (staff/owner/vendor), or "" for
// all party types.
func includesTeamPartyType(partyType string) bool {
	switch partyType {
	case "", userDomain.PartyTypeStaff, userDomain.PartyTypeOwner, userDomain.PartyTypeVendor:
		return true
	default:
		return false
	}
}

// List aggregates team + renter invitations into one party-type-agnostic
// listing for the unified read path (GET /api/v1/invitations).
func (f *InvitationFacade) List(ctx context.Context, req UnifiedListRequest) ([]InvitationListItem, error) {
	items := make([]InvitationListItem, 0)

	// Team side: staff/owner/vendor invitations (also covers the "all" case).
	if f.team != nil && includesTeamPartyType(req.PartyType) {
		filters := InvitationFilters{}
		if req.Status != "" {
			status := userDomain.InvitationStatus(req.Status)
			filters.Status = &status
		}
		if req.PartyType != "" {
			pt := req.PartyType
			filters.PartyType = &pt
		}
		teamInvitations, err := f.team.ListInvitations(ctx, req.TenantID, filters)
		if err != nil {
			return nil, err
		}
		for _, inv := range teamInvitations {
			createdAt := inv.CreatedAt
			expiresAt := inv.ExpiresAt
			// Prefer the owner's name over the email for owner rows (resolved from
			// the owner entity via metadata.owner_id), mirroring the renter name.
			target := inv.Email.String()
			if inv.PartyType() == userDomain.PartyTypeOwner && f.ownerPort != nil && inv.Metadata != nil {
				if ownerIDStr, ok := inv.Metadata["owner_id"].(string); ok && ownerIDStr != "" {
					if ownerID, perr := domain.ParseID(ownerIDStr); perr == nil {
						if name, found := f.ownerPort.OwnerName(ctx, req.TenantID, ownerID); found && name != "" {
							target = name
						}
					}
				}
			}
			items = append(items, InvitationListItem{
				ID:        inv.ID.String(),
				PartyType: inv.PartyType(),
				Target:    target,
				Email:     inv.Email.String(),
				Role:      inv.Role,
				Status:    string(inv.Status),
				SentAt:    &createdAt,
				ExpiresAt: &expiresAt,
				InvitedBy: inv.InvitedBy.String(),
			})
		}
	}

	// Renter side.
	if f.renterPort != nil && (req.PartyType == "" || req.PartyType == userDomain.PartyTypeRenter) {
		renterInvitations, err := f.renterPort.ListRenterInvitations(ctx, req.TenantID, req.Status)
		if err != nil {
			return nil, err
		}
		for _, inv := range renterInvitations {
			if req.Status != "" && inv.Status != req.Status {
				continue
			}
			target := inv.Name
			if target == "" {
				target = inv.Email
			}
			items = append(items, InvitationListItem{
				ID:        inv.RenterID.String(),
				PartyType: userDomain.PartyTypeRenter,
				Target:    target,
				Email:     inv.Email,
				Status:    inv.Status,
				SentAt:    inv.SentAt,
				ExpiresAt: inv.ExpiresAt,
			})
		}
	}

	// Enrich accepted rows with their linked user (by email — globally unique) so
	// the UI can offer account actions (reset password / deactivate) on members who
	// have accepted, alongside resend/revoke on pending ones.
	if f.team != nil {
		for i := range items {
			if items[i].Status != string(userDomain.InvitationStatusAccepted) || items[i].Email == "" {
				continue
			}
			if userID, active, found := f.team.FindMemberByEmail(ctx, req.TenantID, items[i].Email); found {
				items[i].UserID = userID.String()
				a := active
				items[i].UserActive = &a
			}
		}
	}

	return items, nil
}

// UnifiedActionRequest is the party-type-agnostic request for the unified
// action surface (PATCH /api/v1/invitations/{id}, action=revoke|resend). ID
// is the team_invitation id for staff/owner/vendor, or the renter_id for
// party_type=renter (symmetric with InvitationListItem.ID).
type UnifiedActionRequest struct {
	PartyType string // staff|owner|renter|vendor — defaults to staff (team engine)
	ID        domain.ID
	TenantID  domain.ID
	ActedBy   domain.ID
}

func (r UnifiedActionRequest) isRenter() bool {
	return r.PartyType == userDomain.PartyTypeRenter
}

// Revoke cancels a pending invitation, routing by party_type: renter goes
// through the renter port (ID = renter_id); staff/owner/vendor (and the
// default) go through the team-invitations engine (ID = team_invitation id).
func (f *InvitationFacade) Revoke(ctx context.Context, req UnifiedActionRequest) error {
	if req.isRenter() {
		if f.renterPort == nil {
			return fmt.Errorf("renter invitations are not available (renter port not wired)")
		}
		return f.renterPort.CancelRenterInvitation(ctx, req.TenantID, req.ID)
	}
	if f.team == nil {
		return fmt.Errorf("team invitations are not available")
	}
	return f.team.RevokeInvitation(ctx, req.ID, req.ActedBy, req.TenantID)
}

// Resend re-sends a pending invitation (new token/expiry), routing by
// party_type the same way Revoke does.
func (f *InvitationFacade) Resend(ctx context.Context, req UnifiedActionRequest) error {
	if req.isRenter() {
		if f.renterPort == nil {
			return fmt.Errorf("renter invitations are not available (renter port not wired)")
		}
		return f.renterPort.ResendRenterInvitation(ctx, req.TenantID, req.ID, req.ActedBy)
	}
	if f.team == nil {
		return fmt.Errorf("team invitations are not available")
	}
	return f.team.ResendInvitation(ctx, req.ID, req.TenantID)
}
