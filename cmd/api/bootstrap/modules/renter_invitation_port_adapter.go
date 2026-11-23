package modules

import (
	"context"
	"fmt"

	"maagi/cmd/api/bootstrap"
	rentalServices "maagi/internal/modules/rental/application/services"
	rentalHandlers "maagi/internal/modules/rental/presentation/handlers"
	userServices "maagi/internal/modules/user/application/services"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// renterInvitationPortAdapter adapts the rental module's RenterInvitationService
// to the user module's RenterInvitationPort, so the unified InvitationFacade can
// delegate party_type=renter invitations without a user→rental dependency
// (mirrors OwnerInvitationAdapter).
//
// It resolves the renter service LAZILY from the service registry at call time
// (like ownerRevenueAdapter): the rental module constructs it in RegisterRoutes,
// which — because userModule is registered before rentalModule — runs AFTER the
// user module's RegisterRoutes where this adapter is wired. By the time a request
// actually creates a renter invitation, the service is registered.
type renterInvitationPortAdapter struct {
	registry *bootstrap.ServiceRegistry
}

func (a renterInvitationPortAdapter) SendRenterInvitation(ctx context.Context, tenantID, renterID, sentBy domain.ID) (string, error) {
	svc, ok := bootstrap.GetTyped[rentalServices.RenterInvitationService](a.registry, "rental.renterInvitationService")
	if !ok || svc == nil {
		return "", fmt.Errorf("renter invitation service is not available")
	}
	res, err := svc.SendInvitation(ctx, rentalServices.SendRenterInvitationRequest{
		RenterID: renterID,
		TenantID: tenantID,
		SentBy:   sentBy,
	})
	if err != nil {
		return "", err
	}
	return res.Email, nil
}

// CancelRenterInvitation implements userServices.RenterInvitationPort for the
// unified action surface (PATCH /api/v1/invitations/{id}, action=revoke,
// party_type=renter). It delegates to the rental service's CancelInvitation.
func (a renterInvitationPortAdapter) CancelRenterInvitation(ctx context.Context, tenantID, renterID domain.ID) error {
	svc, ok := bootstrap.GetTyped[rentalServices.RenterInvitationService](a.registry, "rental.renterInvitationService")
	if !ok || svc == nil {
		return fmt.Errorf("renter invitation service is not available")
	}
	return svc.CancelInvitation(ctx, renterID, tenantID)
}

// ResendRenterInvitation implements userServices.RenterInvitationPort for the
// unified action surface (PATCH /api/v1/invitations/{id}, action=resend,
// party_type=renter). It delegates to the rental service's ResendInvitation.
func (a renterInvitationPortAdapter) ResendRenterInvitation(ctx context.Context, tenantID, renterID, actedBy domain.ID) error {
	svc, ok := bootstrap.GetTyped[rentalServices.RenterInvitationService](a.registry, "rental.renterInvitationService")
	if !ok || svc == nil {
		return fmt.Errorf("renter invitation service is not available")
	}
	_, err := svc.ResendInvitation(ctx, renterID, tenantID, actedBy)
	return err
}

// ListRenterInvitations lists renter-party invitations for the unified read
// path, mapping the rental service's summaries to the user module's port type.
func (a renterInvitationPortAdapter) ListRenterInvitations(ctx context.Context, tenantID domain.ID, status string) ([]userServices.RenterInvitationItem, error) {
	svc, ok := bootstrap.GetTyped[rentalServices.RenterInvitationService](a.registry, "rental.renterInvitationService")
	if !ok || svc == nil {
		return nil, fmt.Errorf("renter invitation service is not available")
	}
	summaries, err := svc.ListInvitations(ctx, tenantID, status)
	if err != nil {
		return nil, err
	}
	items := make([]userServices.RenterInvitationItem, 0, len(summaries))
	for _, s := range summaries {
		items = append(items, userServices.RenterInvitationItem{
			RenterID:  s.RenterID,
			Email:     s.Email,
			Name:      s.Name,
			Status:    s.Status,
			SentAt:    s.SentAt,
			ExpiresAt: s.ExpiresAt,
		})
	}
	return items, nil
}

// renterProfileHandler resolves the rental module's RenterProfileHandler from
// the registry, same lazy-resolution rationale as above: rental registers it
// (as "rental.renterProfileHandler") during its own RegisterRoutes, which runs
// after the user module wires this adapter. By request time it's always
// there.
func (a renterInvitationPortAdapter) renterProfileHandler() (*rentalHandlers.RenterProfileHandler, bool) {
	h, ok := bootstrap.GetTyped[*rentalHandlers.RenterProfileHandler](a.registry, "rental.renterProfileHandler")
	if !ok || h == nil {
		return nil, false
	}
	return h, true
}

// ValidateToken implements userServices.RenterInvitationPort for the
// canonical public validate endpoint's renter-token fallback (see
// TeamInvitationHandler.ValidateInvitation). It delegates to the rental
// handler's extracted, HTTP-free ValidateRenterInvitationToken so the lookup
// + RLS-tx + validate logic lives in exactly one place.
func (a renterInvitationPortAdapter) ValidateToken(ctx context.Context, token string) (bool, *userServices.RenterTokenDetails, error) {
	h, ok := a.renterProfileHandler()
	if !ok {
		return false, nil, nil
	}
	found, details, err := h.ValidateRenterInvitationToken(ctx, token)
	if !found {
		// Not a renter token — let the caller fall back to its own
		// "invalid or expired" response.
		return false, nil, nil
	}
	if err != nil {
		return true, nil, err
	}
	return true, &userServices.RenterTokenDetails{
		RenterID:  details.RenterID,
		TenantID:  details.TenantID,
		Email:     details.Email,
		FullName:  details.FullName,
		ExpiresAt: details.ExpiresAt,
		Status:    "pending", // only reachable when ValidateInvitation succeeded, which only returns for a still-pending, non-expired invitation
		PartyType: userDomain.PartyTypeRenter,
	}, nil
}

// PublicAcceptToken implements userServices.RenterInvitationPort for the
// canonical public accept endpoint's renter-token fallback (see
// TeamInvitationHandler.AcceptInvitation). It delegates to the rental
// handler's extracted, HTTP-free PublicAcceptRenterInvitationToken — same
// lookup + RLS-tx + create-user + link-renter flow the dedicated
// /rental/invitations/accept endpoint uses. JWT issuance stays with the
// caller.
func (a renterInvitationPortAdapter) PublicAcceptToken(ctx context.Context, token, firstName, lastName, password, locale string) (bool, *userDomain.User, error) {
	h, ok := a.renterProfileHandler()
	if !ok {
		return false, nil, nil
	}
	return h.PublicAcceptRenterInvitationToken(ctx, token, firstName, lastName, password, locale)
}
