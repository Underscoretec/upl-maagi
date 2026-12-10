package lease

import (
	"context"
	"fmt"

	rentalServices "maagi/internal/modules/rental/application/services"
	"maagi/internal/shared/domain"
)

// ActivationActivities holds the deps for the lease activation activities.
// Activities are plain Go methods — Temporal calls them with serialized
// inputs, the methods call into the existing domain services without
// further serialization (co-located worker, proposal §3 Option A).
//
// Each activity is idempotent. The workflow's RetryPolicy may invoke any
// activity multiple times after a transient failure; activity bodies
// MUST tolerate that. Where the underlying service uses the existing
// inbox/dedup patterns (e.g. PortalInviteEventHandler), idempotency is
// already enforced at that layer.
type ActivationActivities struct {
	LeaseSvc *rentalServices.LeaseService

	// PortalInviteFn + RenterStatusFn + NotifyFn delegate to the existing
	// event-handler implementations. Kept as funcs (not direct handler
	// dependencies) so the workflow package doesn't pull the handler
	// import graph in — the bootstrap wires the right closures.
	PortalInviteFn func(ctx context.Context, tenantID, leaseID domain.ID, renterIDs []domain.ID) (int, error)
	RenterStatusFn func(ctx context.Context, tenantID domain.ID, renterIDs []domain.ID) (int, error)
	NotifyFn       func(ctx context.Context, tenantID, leaseID domain.ID) (bool, error)
}

// EnsurePaymentScheduleGenerated and VerifyFirstPaymentCollected stay
// registered so activation workflows already in Temporal history replay
// unchanged. There is no payment schedule to check any more: rent is
// billed by invoices, generated on their own schedule, and the first-payment
// gate runs in the lease service before the lease is activated.
func (a *ActivationActivities) EnsurePaymentScheduleGenerated(context.Context, EnsureScheduleInput) (EnsureScheduleOutput, error) {
	return EnsureScheduleOutput{Existed: true}, nil
}

// VerifyFirstPaymentCollected: see EnsurePaymentScheduleGenerated.
func (a *ActivationActivities) VerifyFirstPaymentCollected(context.Context, VerifyFirstPaymentInput) (VerifyFirstPaymentOutput, error) {
	return VerifyFirstPaymentOutput{Collected: true}, nil
}

// SendPortalInvite delegates to the existing PortalInviteEventHandler
// logic via the injected closure. The closure-based wiring keeps the
// workflow package free of handler imports.
func (a *ActivationActivities) SendPortalInvite(ctx context.Context, in SendPortalInviteInput) (SendPortalInviteOutput, error) {
	if a.PortalInviteFn == nil {
		return SendPortalInviteOutput{}, nil
	}
	tenantID, err := domain.ParseID(in.TenantID)
	if err != nil {
		return SendPortalInviteOutput{}, fmt.Errorf("invalid tenant id: %w", err)
	}
	leaseID, err := domain.ParseID(in.LeaseID)
	if err != nil {
		return SendPortalInviteOutput{}, fmt.Errorf("invalid lease id: %w", err)
	}
	renterIDs := make([]domain.ID, 0, len(in.RenterIDs))
	for _, r := range in.RenterIDs {
		id, e := domain.ParseID(r)
		if e != nil {
			return SendPortalInviteOutput{}, fmt.Errorf("invalid renter id %q: %w", r, e)
		}
		renterIDs = append(renterIDs, id)
	}
	sent, err := a.PortalInviteFn(ctx, tenantID, leaseID, renterIDs)
	if err != nil {
		return SendPortalInviteOutput{}, err
	}
	return SendPortalInviteOutput{Sent: sent}, nil
}

// UpdateRenterStatus flips renter aggregate status from pending → active.
// Idempotent — re-applying to an already-active renter is a no-op.
func (a *ActivationActivities) UpdateRenterStatus(ctx context.Context, in UpdateRenterStatusInput) (UpdateRenterStatusOutput, error) {
	if a.RenterStatusFn == nil {
		return UpdateRenterStatusOutput{}, nil
	}
	tenantID, err := domain.ParseID(in.TenantID)
	if err != nil {
		return UpdateRenterStatusOutput{}, fmt.Errorf("invalid tenant id: %w", err)
	}
	renterIDs := make([]domain.ID, 0, len(in.RenterIDs))
	for _, r := range in.RenterIDs {
		id, e := domain.ParseID(r)
		if e != nil {
			return UpdateRenterStatusOutput{}, fmt.Errorf("invalid renter id %q: %w", r, e)
		}
		renterIDs = append(renterIDs, id)
	}
	updated, err := a.RenterStatusFn(ctx, tenantID, renterIDs)
	if err != nil {
		return UpdateRenterStatusOutput{}, err
	}
	return UpdateRenterStatusOutput{Updated: updated}, nil
}

// NotifyActivationComplete is a best-effort post-flight notification.
// The workflow swallows its errors — failure here doesn't roll back
// activation, the operator can re-trigger from the Web UI.
func (a *ActivationActivities) NotifyActivationComplete(ctx context.Context, in NotifyInput) (NotifyOutput, error) {
	if a.NotifyFn == nil {
		return NotifyOutput{Delivered: false}, nil
	}
	tenantID, err := domain.ParseID(in.TenantID)
	if err != nil {
		return NotifyOutput{}, fmt.Errorf("invalid tenant id: %w", err)
	}
	leaseID, err := domain.ParseID(in.LeaseID)
	if err != nil {
		return NotifyOutput{}, fmt.Errorf("invalid lease id: %w", err)
	}
	delivered, err := a.NotifyFn(ctx, tenantID, leaseID)
	if err != nil {
		return NotifyOutput{}, err
	}
	return NotifyOutput{Delivered: delivered}, nil
}
