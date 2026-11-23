package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// TeamInvitationCreatedEvent is published when a team invitation is created
// This event is handled by notification services to send invitation emails
type TeamInvitationCreatedEvent struct {
	domain.BaseDomainEvent

	// Invitation details
	InvitationID  domain.ID              `json:"invitation_id"`
	Email         string                 `json:"email"`
	Role          string                 `json:"role"`
	Token         string                 `json:"token"`
	InvitedBy     domain.ID              `json:"invited_by"`
	InviterName   string                 `json:"inviter_name"`
	TenantID      domain.ID              `json:"tenant_id"`
	TenantName    string                 `json:"tenant_name"`
	InvitationURL string                 `json:"invitation_url"`
	ExpiresAt     time.Time              `json:"expires_at"`
	Locale string `json:"locale,omitempty"` // Preferred language for the invitation email
	// Metadata for cross-module linking (e.g., owner_id for owner invitations)
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// NewTeamInvitationCreatedEvent creates a new team invitation created event
func NewTeamInvitationCreatedEvent(
	invitationID domain.ID,
	email string,
	role string,
	token string,
	invitedBy domain.ID,
	inviterName string,
	tenantID domain.ID,
	tenantName string,
	invitationURL string,
	expiresAt time.Time,
) *TeamInvitationCreatedEvent {
	return NewTeamInvitationCreatedEventWithMetadata(
		invitationID, email, role, token, invitedBy, inviterName,
		tenantID, tenantName, invitationURL, expiresAt, nil, "",
	)
}

// NewTeamInvitationCreatedEventWithMetadata creates a new team invitation created event with metadata
func NewTeamInvitationCreatedEventWithMetadata(
	invitationID domain.ID,
	email string,
	role string,
	token string,
	invitedBy domain.ID,
	inviterName string,
	tenantID domain.ID,
	tenantName string,
	invitationURL string,
	expiresAt time.Time,
	metadata map[string]interface{},
	locale string,
) *TeamInvitationCreatedEvent {
	return &TeamInvitationCreatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"user.invitation.created",
			invitationID,
			"TeamInvitation",
			invitedBy,
			tenantID,
		),
		InvitationID:  invitationID,
		Email:         email,
		Role:          role,
		Token:         token,
		InvitedBy:     invitedBy,
		InviterName:   inviterName,
		TenantID:      tenantID,
		TenantName:    tenantName,
		InvitationURL: invitationURL,
		ExpiresAt:     expiresAt,
		Locale:        locale,
		Metadata:      metadata,
	}
}

// GetPayload returns the event payload for serialization
func (e *TeamInvitationCreatedEvent) GetPayload() interface{} {
	payload := map[string]interface{}{
		"invitation_id":  e.InvitationID.String(),
		"email":          e.Email,
		"role":           e.Role,
		"token":          e.Token,
		"invited_by":     e.InvitedBy.String(),
		"inviter_name":   e.InviterName,
		"tenant_id":      e.TenantID.String(),
		"tenant_name":    e.TenantName,
		"invitation_url": e.InvitationURL,
		"expires_at":     e.ExpiresAt,
		"locale":         e.Locale,
	}
	if e.Metadata != nil {
		payload["metadata"] = e.Metadata
	}
	return payload
}

// TeamInvitationAcceptedEvent is published when a team invitation is accepted
type TeamInvitationAcceptedEvent struct {
	domain.BaseDomainEvent

	InvitationID domain.ID `json:"invitation_id"`
	Email        string    `json:"email"`
	Role         string    `json:"role"`
	UserID       domain.ID `json:"user_id"` // The created/existing user ID
	TenantID     domain.ID `json:"tenant_id"`
	AcceptedAt   time.Time `json:"accepted_at"`
	// Metadata passed from invitation for cross-module linking (e.g., owner_id)
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// NewTeamInvitationAcceptedEvent creates a new team invitation accepted event
func NewTeamInvitationAcceptedEvent(
	invitationID domain.ID,
	email string,
	role string,
	userID domain.ID,
	tenantID domain.ID,
) *TeamInvitationAcceptedEvent {
	return NewTeamInvitationAcceptedEventWithMetadata(
		invitationID, email, role, userID, tenantID, nil,
	)
}

// NewTeamInvitationAcceptedEventWithMetadata creates a new team invitation accepted event with metadata
func NewTeamInvitationAcceptedEventWithMetadata(
	invitationID domain.ID,
	email string,
	role string,
	userID domain.ID,
	tenantID domain.ID,
	metadata map[string]interface{},
) *TeamInvitationAcceptedEvent {
	return &TeamInvitationAcceptedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"user.invitation.accepted",
			invitationID,
			"TeamInvitation",
			userID,
			tenantID,
		),
		InvitationID: invitationID,
		Email:        email,
		Role:         role,
		UserID:       userID,
		TenantID:     tenantID,
		AcceptedAt:   time.Now(),
		Metadata:     metadata,
	}
}

// GetPayload returns the event payload for serialization
func (e *TeamInvitationAcceptedEvent) GetPayload() interface{} {
	payload := map[string]interface{}{
		"invitation_id": e.InvitationID.String(),
		"email":         e.Email,
		"role":          e.Role,
		"user_id":       e.UserID.String(),
		"tenant_id":     e.TenantID.String(),
		"accepted_at":   e.AcceptedAt,
	}
	if e.Metadata != nil {
		payload["metadata"] = e.Metadata
	}
	return payload
}

// TeamInvitationRevokedEvent is published when a team invitation is revoked
type TeamInvitationRevokedEvent struct {
	domain.BaseDomainEvent

	InvitationID domain.ID `json:"invitation_id"`
	Email        string    `json:"email"`
	RevokedBy    domain.ID `json:"revoked_by"`
	TenantID     domain.ID `json:"tenant_id"`
	RevokedAt    time.Time `json:"revoked_at"`
}

// NewTeamInvitationRevokedEvent creates a new team invitation revoked event
func NewTeamInvitationRevokedEvent(
	invitationID domain.ID,
	email string,
	revokedBy domain.ID,
	tenantID domain.ID,
) *TeamInvitationRevokedEvent {
	return &TeamInvitationRevokedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"user.invitation.revoked",
			invitationID,
			"TeamInvitation",
			revokedBy,
			tenantID,
		),
		InvitationID: invitationID,
		Email:        email,
		RevokedBy:    revokedBy,
		TenantID:     tenantID,
		RevokedAt:    time.Now(),
	}
}

// GetPayload returns the event payload for serialization
func (e *TeamInvitationRevokedEvent) GetPayload() interface{} {
	return map[string]interface{}{
		"invitation_id": e.InvitationID.String(),
		"email":         e.Email,
		"revoked_by":    e.RevokedBy.String(),
		"tenant_id":     e.TenantID.String(),
		"revoked_at":    e.RevokedAt,
	}
}
