package lease

import (
	"context"
	"fmt"

	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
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
	LeaseSvc       *rentalServices.LeaseService
	PaymentRepo    rentalDomain.RentPaymentRepository

	// PortalInviteFn + RenterStatusFn + NotifyFn delegate to the existing
	// event-handler implementations. Kept as funcs (not direct handler
	// dependencies) so the workflow package doesn't pull the handler
	// import graph in — the bootstrap wires the right closures.
	PortalInviteFn  func(ctx context.Context, tenantID, leaseID domain.ID, renterIDs []domain.ID) (int, error)
	RenterStatusFn  func(ctx context.Context, tenantID domain.ID, renterIDs []domain.ID) (int, error)
	NotifyFn        func(ctx context.Context, tenantID, leaseID domain.ID) (bool, error)
}

// EnsurePaymentScheduleGenerated checks that the recurring schedule
// already exists for the lease and returns immediately. Schedule
// generation happens at lease creation today (lease_service.go:708);
// this activity exists so the workflow can verify the precondition
// rather than assume it. If schedule generation is ever moved to the
// activation step, this is the seam to extend.
func (a *ActivationActivities) EnsurePaymentScheduleGenerated(ctx context.Context, in EnsureScheduleInput) (EnsureScheduleOutput, error) {
	leaseID, err := domain.ParseID(in.LeaseID)
	if err != nil {
		return EnsureScheduleOutput{}, fmt.Errorf("invalid lease id: %w", err)
	}
	tenantID, err := domain.ParseID(in.TenantID)
	if err != nil {
		return EnsureScheduleOutput{}, fmt.Errorf("invalid tenant id: %w", err)
	}

	// Count existing recurring payment rows. If non-zero, schedule existed.
	payments, err := a.PaymentRepo.FindByLeaseAndStatus(ctx, leaseID, rentalDomain.PaymentStatusPending, tenantID)
	if err != nil {
		return EnsureScheduleOutput{}, fmt.Errorf("failed to query existing schedule: %w", err)
	}
	if len(payments) > 0 {
		return EnsureScheduleOutput{Existed: true}, nil
	}
	// Phase 0 leaves schedule generation to lease creation (existing
	// behavior); if a lease somehow lacks one, the workflow surfaces it.
	// Phase 1+ may move generation here behind a feature flag.
	return EnsureScheduleOutput{Existed: false}, nil
}

// VerifyFirstPaymentCollected re-runs the activation gate. The lease
// has already been activated at the service layer when the workflow
// runs, but this defends against the workflow being triggered for a
// lease whose first payment was reversed between activation and the
// workflow's first scheduling slot.
func (a *ActivationActivities) VerifyFirstPaymentCollected(ctx context.Context, in VerifyFirstPaymentInput) (VerifyFirstPaymentOutput, error) {
	leaseID, err := domain.ParseID(in.LeaseID)
	if err != nil {
		return VerifyFirstPaymentOutput{}, fmt.Errorf("invalid lease id: %w", err)
	}
	tenantID, err := domain.ParseID(in.TenantID)
	if err != nil {
		return VerifyFirstPaymentOutput{}, fmt.Errorf("invalid tenant id: %w", err)
	}

	fp, err := a.PaymentRepo.FindFirstPaymentByLease(ctx, leaseID, tenantID)
	if err != nil {
		return VerifyFirstPaymentOutput{}, fmt.Errorf("failed to query first payment: %w", err)
	}
	if fp == nil {
		// Legacy lease without a first-payment row — gate considered open.
		return VerifyFirstPaymentOutput{Collected: true}, nil
	}
	if fp.Status != rentalDomain.PaymentStatusPaid && fp.Status != rentalDomain.PaymentStatusOverpaid {
		return VerifyFirstPaymentOutput{
			Collected: false,
			Reason:    fmt.Sprintf("status=%s", fp.Status),
		}, nil
	}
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
