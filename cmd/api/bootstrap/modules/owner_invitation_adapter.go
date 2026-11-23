package modules

import (
	"context"

	ownerServices "maagi/internal/modules/owner/application/services"
	userServices "maagi/internal/modules/user/application/services"
	"maagi/internal/shared/domain"
)

// OwnerInvitationAdapter adapts TeamInvitationService to OwnerInvitationService interface
// This adapter enables the owner module to send invitations through the user module's
// invitation infrastructure without circular dependencies.
type OwnerInvitationAdapter struct {
	teamInvitationService *userServices.TeamInvitationService
	tenantLookup          TenantLanguageLookupInterface
	logger                domain.Logger
}

// TenantLanguageLookupInterface is satisfied by TenantLanguageAdapter
type TenantLanguageLookupInterface interface {
	GetPrimaryLanguage(ctx context.Context, tenantID domain.ID) (string, error)
}

// NewOwnerInvitationAdapter creates a new adapter wrapping the TeamInvitationService
func NewOwnerInvitationAdapter(
	teamInvitationService *userServices.TeamInvitationService,
	logger domain.Logger,
) *OwnerInvitationAdapter {
	return &OwnerInvitationAdapter{
		teamInvitationService: teamInvitationService,
		logger:                logger,
	}
}

// SetTenantLookup sets the tenant language lookup for locale resolution on owner invitations
func (a *OwnerInvitationAdapter) SetTenantLookup(lookup TenantLanguageLookupInterface) {
	a.tenantLookup = lookup
}

// CreateOwnerInvitation implements OwnerInvitationService interface
// It creates a team invitation with the "property_owner" role and includes
// owner_id in the metadata for linking when the invitation is accepted.
func (a *OwnerInvitationAdapter) CreateOwnerInvitation(
	ctx context.Context,
	req ownerServices.CreateOwnerInvitationRequest,
) (*ownerServices.OwnerInvitationResult, error) {
	// Resolve the tenant's locale for the invitation email
	locale := ""
	if a.tenantLookup != nil && !req.TenantID.IsEmpty() {
		if lang, err := a.tenantLookup.GetPrimaryLanguage(ctx, req.TenantID); err == nil && lang != "" {
			locale = lang
		}
	}

	// Build the team invitation request with owner metadata
	inviteReq := userServices.CreateInvitationRequest{
		Email:     req.Email,
		Role:      "property_owner",
		Locale:    locale,
		InvitedBy: req.InvitedBy,
		TenantID:  req.TenantID,
		Metadata: map[string]interface{}{
			"owner_id":        req.OwnerID.String(),
			"owner_type":      req.OwnerType,
			"invitation_type": "owner_portal",
		},
	}

	// Create the invitation through the user module's service
	invitation, err := a.teamInvitationService.CreateInvitation(ctx, inviteReq)
	if err != nil {
		return nil, err
	}

	// Return the result
	return &ownerServices.OwnerInvitationResult{
		InvitationID: invitation.ID,
		Email:        invitation.Email.String(),
		Status:       string(invitation.Status),
	}, nil
}
