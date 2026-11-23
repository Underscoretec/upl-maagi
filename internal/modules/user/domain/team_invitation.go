package domain

import (
	"crypto/rand"
	"encoding/base64"
	"time"

	"maagi/internal/shared/domain"
)

// InvitationStatus represents the status of a team invitation
type InvitationStatus string

const (
	InvitationStatusPending  InvitationStatus = "pending"
	InvitationStatusAccepted InvitationStatus = "accepted"
	InvitationStatusRevoked  InvitationStatus = "revoked"
	InvitationStatusExpired  InvitationStatus = "expired"
)

// Invitation recipient types for the unified invitation flow
// (see docs/proposals/architecture/unified-invitation-service.md).
const (
	PartyTypeStaff  = "staff"
	PartyTypeOwner  = "owner"
	PartyTypeRenter = "renter"
	PartyTypeVendor = "vendor"
)

// TeamInvitation represents an invitation for a user to join a team
type TeamInvitation struct {
	domain.Entity
	Email      domain.Email     `json:"email"`
	Role       string           `json:"role"`
	InvitedBy  domain.ID        `json:"invited_by"`
	Token      string           `json:"token"`
	Status     InvitationStatus `json:"status"`
	ExpiresAt  time.Time        `json:"expires_at"`
	AcceptedAt *time.Time       `json:"accepted_at,omitempty"`
	RevokedAt  *time.Time       `json:"revoked_at,omitempty"`
	RevokedBy  *domain.ID       `json:"revoked_by,omitempty"`
	// Metadata for passing context to event handlers (e.g., owner_id for owner invitations)
	Metadata domain.JSONMap `json:"metadata,omitempty"`
	Locale   string         `json:"locale,omitempty"`
}

// TableName overrides the table name
func (TeamInvitation) TableName() string {
	return "identity.team_invitations"
}

// NewTeamInvitation creates a new team invitation with cryptographically secure token
func NewTeamInvitation(email domain.Email, role string, invitedBy domain.ID, tenantID domain.ID) (*TeamInvitation, error) {
	return NewTeamInvitationWithMetadata(email, role, invitedBy, tenantID, nil, "")
}

// NewTeamInvitationWithMetadata creates a new team invitation with metadata for cross-module linking
func NewTeamInvitationWithMetadata(email domain.Email, role string, invitedBy domain.ID, tenantID domain.ID, metadata domain.JSONMap, locale string) (*TeamInvitation, error) {
	if email.IsEmpty() {
		return nil, domain.NewValidationError("email", "email is required")
	}

	if role == "" {
		return nil, domain.NewValidationError("role", "role is required")
	}

	if invitedBy.IsEmpty() {
		return nil, domain.NewValidationError("invited_by", "invited_by is required")
	}

	if tenantID.IsEmpty() {
		return nil, domain.NewValidationError("tenant_id", "tenant ID is required")
	}

	// Generate cryptographically secure token (64 bytes = 512 bits)
	token, err := generateSecureToken(64)
	if err != nil {
		return nil, domain.NewDomainError("token_generation_failed", "failed to generate secure token")
	}

	// Initialize metadata if nil
	if metadata == nil {
		metadata = make(domain.JSONMap)
	}

	if locale == "" {
		locale = "en"
	}

	invitation := &TeamInvitation{
		Entity:    domain.NewEntity(domain.NewID(), tenantID, invitedBy),
		Email:     email,
		Role:      role,
		InvitedBy: invitedBy,
		Token:     token,
		Status:    InvitationStatusPending,
		ExpiresAt: time.Now().UTC().Add(7 * 24 * time.Hour), // 7 days expiration
		Metadata:  metadata,
		Locale:    locale,
	}

	return invitation, nil
}

// Accept marks the invitation as accepted
func (i *TeamInvitation) Accept() error {
	if !i.IsValid() {
		if i.IsExpired() {
			return domain.NewBusinessLogicError("invitation_expired", "invitation has expired")
		}
		if i.Status == InvitationStatusAccepted {
			return domain.NewBusinessLogicError("invitation_already_accepted", "invitation has already been accepted")
		}
		if i.Status == InvitationStatusRevoked {
			return domain.NewBusinessLogicError("invitation_revoked", "invitation has been revoked")
		}
		return domain.NewBusinessLogicError("invitation_invalid", "invitation is not valid")
	}

	now := time.Now().UTC()
	i.AcceptedAt = &now
	i.Status = InvitationStatusAccepted
	i.UpdatedAt = now

	return nil
}

// PartyType classifies the invitation recipient for the unified invitation flow.
// Until a stored party_type column lands (unified-invitation-service Phase 2, when
// renter invitations fold into this aggregate), it is derived: an invitation
// carrying an owner_id in metadata is an owner invitation; an explicit
// metadata.party_type wins if set; everything else is staff.
func (i *TeamInvitation) PartyType() string {
	if i.Metadata != nil {
		if v, ok := i.Metadata["owner_id"]; ok && v != nil {
			return PartyTypeOwner
		}
		if pt, ok := i.Metadata["party_type"].(string); ok && pt != "" {
			return pt
		}
	}
	return PartyTypeStaff
}

// Revoke marks the invitation as revoked
func (i *TeamInvitation) Revoke(revokedBy domain.ID) error {
	if revokedBy.IsEmpty() {
		return domain.NewValidationError("revoked_by", "revoked_by is required")
	}

	if i.Status == InvitationStatusAccepted {
		return domain.NewBusinessLogicError("invitation_already_accepted", "cannot revoke an accepted invitation")
	}

	if i.Status == InvitationStatusRevoked {
		return domain.NewBusinessLogicError("invitation_already_revoked", "invitation has already been revoked")
	}

	now := time.Now().UTC()
	i.RevokedAt = &now
	i.RevokedBy = &revokedBy
	i.Status = InvitationStatusRevoked
	i.UpdatedAt = now

	return nil
}

// IsExpired checks if the invitation has expired
func (i *TeamInvitation) IsExpired() bool {
	return time.Now().UTC().After(i.ExpiresAt)
}

// IsValid checks if the invitation is valid (pending, not expired)
func (i *TeamInvitation) IsValid() bool {
	return i.Status == InvitationStatusPending && !i.IsExpired()
}

// CanBeResent checks if the invitation can be resent
func (i *TeamInvitation) CanBeResent() bool {
	// Can resend if expired or revoked, but not if accepted
	return i.Status != InvitationStatusAccepted
}

// RegenerateToken generates a new token and resets the invitation
func (i *TeamInvitation) RegenerateToken() error {
	if i.Status == InvitationStatusAccepted {
		return domain.NewBusinessLogicError("invitation_already_accepted", "cannot regenerate token for accepted invitation")
	}

	// Generate new token
	token, err := generateSecureToken(64)
	if err != nil {
		return domain.NewDomainError("token_generation_failed", "failed to generate secure token")
	}

	now := time.Now().UTC()
	i.Token = token
	i.Status = InvitationStatusPending
	i.ExpiresAt = now.Add(7 * 24 * time.Hour)
	i.RevokedAt = nil
	i.RevokedBy = nil
	i.UpdatedAt = now

	return nil
}

// generateSecureToken generates a cryptographically secure random token
func generateSecureToken(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes), nil
}
