package modules

import (
	"context"
	"strings"

	"maagi/cmd/api/bootstrap"
	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// ownerEligibilityPortAdapter adapts the owner module's OwnerRepository to the
// user module's OwnerEligibilityPort, so the unified InvitationFacade can gate
// party_type=owner invitations (active + not already linked to a user) without
// a user→owner dependency (mirrors renterInvitationPortAdapter).
//
// It resolves the owner repository LAZILY from the repository registry at call
// time (like renterInvitationPortAdapter), so wiring order between the owner
// and user modules' bootstrap phases never matters.
type ownerEligibilityPortAdapter struct {
	repos *bootstrap.RepositoryRegistry
}

func (a ownerEligibilityPortAdapter) IsOwnerInvitable(ctx context.Context, tenantID, ownerID domain.ID) (bool, string, error) {
	repo, ok := bootstrap.GetTypedRepo[ownerDomain.OwnerRepository](a.repos, "owner.owner")
	if !ok || repo == nil {
		// Repository not available — skip the gate rather than block invitations.
		return true, "", nil
	}

	owner, err := repo.GetByID(ctx, tenantID, ownerID)
	if err != nil {
		return false, "", err
	}

	if owner.UserID != nil {
		return false, "owner is already linked to a user account", nil
	}
	if owner.Status != "active" {
		return false, "owner is not active", nil
	}
	return true, "", nil
}

// OwnerName resolves an owner's display name (company, else first+last, else
// manager) for the invitation list, so owner rows show the name not the email.
func (a ownerEligibilityPortAdapter) OwnerName(ctx context.Context, tenantID, ownerID domain.ID) (string, bool) {
	repo, ok := bootstrap.GetTypedRepo[ownerDomain.OwnerRepository](a.repos, "owner.owner")
	if !ok || repo == nil {
		return "", false
	}
	owner, err := repo.GetByID(ctx, tenantID, ownerID)
	if err != nil || owner == nil {
		return "", false
	}
	if n := strings.TrimSpace(owner.CompanyName); n != "" {
		return n, true
	}
	if n := strings.TrimSpace(owner.FirstName + " " + owner.LastName); n != "" {
		return n, true
	}
	if n := strings.TrimSpace(owner.ManagerName); n != "" {
		return n, true
	}
	return "", false
}
