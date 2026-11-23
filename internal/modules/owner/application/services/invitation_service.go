package services

import (
	"context"

	"maagi/internal/shared/domain"
)

// OwnerInvitationService defines the interface for sending owner invitations
// This interface is satisfied by TeamInvitationService from the user module
// and allows the owner module to send invitations without circular dependencies.
type OwnerInvitationService interface {
	// CreateOwnerInvitation creates an invitation for an owner to access the owner portal
	CreateOwnerInvitation(ctx context.Context, req CreateOwnerInvitationRequest) (*OwnerInvitationResult, error)
}

// CreateOwnerInvitationRequest represents the request to create an owner invitation
type CreateOwnerInvitationRequest struct {
	Email     string    `json:"email"`
	OwnerID   domain.ID `json:"owner_id"`
	OwnerType string    `json:"owner_type"`
	InvitedBy domain.ID `json:"-"`
	TenantID  domain.ID `json:"-"`
}

// OwnerInvitationResult represents the result of creating an owner invitation
type OwnerInvitationResult struct {
	InvitationID domain.ID `json:"invitation_id"`
	Email        string    `json:"email"`
	Status       string    `json:"status"`
}
