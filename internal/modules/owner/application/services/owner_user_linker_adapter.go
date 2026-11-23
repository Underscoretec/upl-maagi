package services

import (
	"context"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// OwnerUserLinkerAdapter implements user/services.OwnerUserLinker over OwnerRepository.
type OwnerUserLinkerAdapter struct {
	repo ownerDomain.OwnerRepository
}

func NewOwnerUserLinkerAdapter(repo ownerDomain.OwnerRepository) *OwnerUserLinkerAdapter {
	return &OwnerUserLinkerAdapter{repo: repo}
}

func (a *OwnerUserLinkerAdapter) LinkUserByEmail(ctx context.Context, tenantID, userID domain.ID, email string) error {
	_, err := a.repo.LinkUserByEmail(ctx, tenantID, userID, email)
	return err
}

// LinkOnAccept implements user/services.InvitationLinker, so this adapter can
// be registered under party_type "owner" on TeamInvitationService's accept-side
// linker registry (RegisterLinker), alongside LinkUserByEmail used directly by
// UserProvisioningService.
func (a *OwnerUserLinkerAdapter) LinkOnAccept(ctx context.Context, tenantID, userID domain.ID, email string) error {
	return a.LinkUserByEmail(ctx, tenantID, userID, email)
}
