package services

import (
	"context"
	"fmt"
	"log"
	"time"

	propertyDomain "maagi/internal/modules/property/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// LinkRenter links a renter to a draft/pending lease and captures the signature,
// stopping at "ready to activate" — it does NOT activate the lease. Activation is
// a distinct, gated transition (ActivateLease) governed by the effective
// date/policy; on activation the renter is derived to Active (via
// LeaseActivatedEvent → RenterStatusEventHandler). This is the "conversion ≠
// activation" decoupling: the New-Lease / prospect-conversion flow links the
// renter (who becomes Upcoming) and captures signature, and a later explicit step
// activates. Unit occupancy is also an activation concern and is handled by
// ActivateLease (markUnitOccupied), not here.
func (s *LeaseService) LinkRenter(ctx context.Context, leaseID, tenantID, renterID, updatedBy domain.ID, moveInDate *time.Time) error {
	lease, err := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil {
		return fmt.Errorf("lease not found: %w", err)
	}

	lease.RenterID = &renterID
	if moveInDate != nil {
		lease.MoveInDate = moveInDate
	}
	lease.UpdatedBy = updatedBy

	// Capture signature if not yet signed (moves draft→pending via the domain
	// state machine). Deliberately stops here — no activation.
	justSigned := false
	if lease.SignedDate == nil && (lease.Status == rentalDomain.LeaseStatusDraft || lease.Status == rentalDomain.LeaseStatusPending) {
		signedURL := ""
		if lease.ContractURL != nil {
			signedURL = *lease.ContractURL
		}
		if err := lease.Sign(updatedBy, signedURL); err != nil {
			return fmt.Errorf("lease %s cannot be signed: %w", lease.ID, err)
		}
		justSigned = true
	}

	if err := s.leaseRepo.Update(ctx, lease); err != nil {
		return fmt.Errorf("failed to update lease: %w", err)
	}

	// Phase 8 — materialize the pre-activation First Invoice (invoice-mode
	// leases only; no-op for schedule-mode / flag-off). Best-effort: a failure
	// here must not undo the renter link + signature that just persisted.
	if justSigned {
		s.triggerFirstInvoiceOnSign(ctx, lease, updatedBy)
	}

	return nil
}

// AssociateRenter sets the renter on a draft lease WITHOUT signing or
// activating it — unlike LinkRenter, which captures the signature (moving
// draft→pending). Used by the prospect create_lease transition to make the
// renter that was just created for the prospect resolvable on the lease (so
// the lease contract document can render the tenant block) ahead of the
// formal conversion step (convert_to_renter → LinkRenter, which signs).
//
// Only acts while the lease is still Draft. A lease that has already moved
// past Draft (e.g. linked/signed through some other path) is left untouched
// — this is a no-op, not an error, so a caller using it as a best-effort
// step never needs to special-case "already associated".
func (s *LeaseService) AssociateRenter(ctx context.Context, leaseID, tenantID, renterID, updatedBy domain.ID) error {
	lease, err := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil {
		return fmt.Errorf("lease not found: %w", err)
	}

	if lease.Status != rentalDomain.LeaseStatusDraft {
		return nil
	}

	lease.RenterID = &renterID
	lease.UpdatedBy = updatedBy

	if err := s.leaseRepo.Update(ctx, lease); err != nil {
		return fmt.Errorf("failed to update lease: %w", err)
	}

	return nil
}

// LinkRenterAndActivate is the one-shot convenience that links the renter and
// then immediately activates the lease. It is now composed from the decoupled
// steps (LinkRenter + ActivateLease) so callers that genuinely want immediate
// activation (e.g. imports/grandfathered leases) keep a single entry point, while
// the prospect-conversion flow uses LinkRenter alone (conversion ≠ activation).
func (s *LeaseService) LinkRenterAndActivate(ctx context.Context, leaseID, tenantID, renterID, updatedBy domain.ID, moveInDate *time.Time) error {
	if err := s.LinkRenter(ctx, leaseID, tenantID, renterID, updatedBy, moveInDate); err != nil {
		return err
	}
	if _, err := s.ActivateLease(ctx, leaseID, tenantID, updatedBy); err != nil {
		return fmt.Errorf("lease %s linked but activation failed: %w", leaseID, err)
	}
	return nil
}

// SignLease marks a lease as signed
func (s *LeaseService) SignLease(ctx context.Context, leaseID domain.ID, req SignLeaseRequest, tenantID, signedBy domain.ID) (*LeaseResponse, error) {
	lease, err := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil {
		return nil, ErrLeaseNotFound
	}

	// Sign the lease
	if err := lease.Sign(signedBy, req.SignedContractURL); err != nil {
		return nil, err
	}

	// Save updates
	if err := s.leaseRepo.Update(ctx, lease); err != nil {
		return nil, fmt.Errorf("failed to update lease: %w", err)
	}

	// Phase 8 — materialize the pre-activation First Invoice (invoice-mode
	// leases only; no-op for schedule-mode / flag-off). Best-effort.
	s.triggerFirstInvoiceOnSign(ctx, lease, signedBy)

	// TODO: Publish lease signed event when event interface is properly implemented

	return &LeaseResponse{Lease: lease}, nil
}

// ActivateLease activates a signed lease.
//
// Phase 0 of the Temporal.io pilot wires the LeaseActivatedEvent publish
// through the outbox so:
//  1. Existing fire-and-forget handlers (PortalInviteEventHandler,
//     RenterStatusEventHandler) start firing — they were wired but never
//     received the event before this fix.
//  2. The Workflow Starter Consumer (internal/workflows/starter) can
//     trigger the lease activation workflow on this event.
//
// When the outbox is wired (production path), the lease/unit/event writes
// happen in a single transaction so the event is durable iff the lease is
// active. Fallback path (outbox unwired) preserves the pre-pilot behavior:
// lease state updates commit, event is best-effort via eventPublisher.
func (s *LeaseService) ActivateLease(ctx context.Context, leaseID, tenantID, activatedBy domain.ID) (*LeaseResponse, error) {
	lease, err := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil {
		return nil, ErrLeaseNotFound
	}

	// Activate the lease (Design A activation gate).
	if err := s.activateLeaseWithGate(ctx, lease, activatedBy); err != nil {
		return nil, fmt.Errorf("lease %s cannot be activated: %w", lease.ID, err)
	}

	// Build the LeaseActivatedEvent up front so its fields (especially the
	// activation timestamp) reflect a single canonical moment, regardless of
	// whether we take the transactional or fallback path below.
	event := buildLeaseActivatedEvent(lease, activatedBy)

	if s.txWriter != nil {
		// Transactional path — lease update, unit status flip, and event
		// persistence all commit together or all roll back.
		if err := s.txWriter.ActivateLeaseWithEvent(ctx, lease, event, func(txCtx context.Context) error {
			return s.markUnitOccupied(txCtx, lease, activatedBy)
		}); err != nil {
			return nil, err
		}
	} else {
		// Fallback path — preserves pre-pilot behavior. Lease + unit updates
		// commit individually; event publish is best-effort.
		if err := s.leaseRepo.Update(ctx, lease); err != nil {
			return nil, fmt.Errorf("failed to update lease: %w", err)
		}
		if err := s.markUnitOccupied(ctx, lease, activatedBy); err != nil {
			return nil, err
		}
		if s.eventPublisher != nil {
			if err := s.eventPublisher.PublishEvent(ctx, event); err != nil {
				log.Printf("WARNING: failed to publish lease activated event: %v", err)
			}
		}
	}

	// Track KPI change for real-time dashboard updates (outside the TX —
	// reporting failures must never block activation).
	if s.kpiTracker != nil {
		if err := s.kpiTracker.TrackRenterCount(ctx, tenantID, &lease.PropertyID, "lease_activated"); err != nil {
			log.Printf("WARNING: failed to track KPI on lease activation: %v", err)
		}
	}

	return &LeaseResponse{Lease: lease}, nil
}

// TerminateLease terminates an active lease
func (s *LeaseService) TerminateLease(ctx context.Context, leaseID domain.ID, req TerminateLeaseRequest, tenantID, terminatedBy domain.ID) (*LeaseResponse, error) {
	lease, err := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil {
		return nil, ErrLeaseNotFound
	}

	// Terminate the lease
	if err := lease.Terminate(terminatedBy, req.Reason, req.TerminationDate, req.NoticeDays); err != nil {
		return nil, err
	}

	// Save updates
	if err := s.leaseRepo.Update(ctx, lease); err != nil {
		return nil, fmt.Errorf("failed to update lease: %w", err)
	}

	// Track KPI change for real-time dashboard updates
	if s.kpiTracker != nil {
		if err := s.kpiTracker.TrackRenterCount(ctx, tenantID, &lease.PropertyID, "lease_terminated"); err != nil {
			// Log error but don't fail the operation
			// TODO: Add proper logging when logger is available
		}
	}

	// Route unit deactivation through the domain method so CurrentLeaseID
	// gets cleared and the UnitVacated event fires. unitRepo.UpdateStatus
	// alone would leave current_lease_id stale (F8).
	if lease.UnitID != nil && s.unitRepo != nil {
		unitEntity, err := s.unitRepo.FindByID(ctx, *lease.UnitID)
		if err != nil {
			return nil, fmt.Errorf("failed to find unit for vacate: %w", err)
		}
		if unitEntity != nil && unitEntity.Status == propertyDomain.UnitStatusRented {
			if err := unitEntity.Vacate(lease.ID, terminatedBy); err != nil {
				return nil, fmt.Errorf("failed to vacate unit: %w", err)
			}
			if err := s.unitRepo.Save(ctx, unitEntity); err != nil {
				return nil, fmt.Errorf("failed to save vacated unit: %w", err)
			}
		}
	}

	// TODO: Publish lease terminated event when event interface is properly implemented

	return &LeaseResponse{Lease: lease}, nil
}

// CancelLease cancels a draft or pending lease before it becomes active
// This releases any unit reservation
func (s *LeaseService) CancelLease(ctx context.Context, leaseID domain.ID, req CancelLeaseRequest, tenantID, cancelledBy domain.ID) (*LeaseResponse, error) {
	lease, err := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil {
		return nil, ErrLeaseNotFound
	}

	// Cancel the lease (validates status transition in domain)
	if err := lease.Cancel(cancelledBy, req.Reason); err != nil {
		return nil, err
	}

	// Save updates
	if err := s.leaseRepo.Update(ctx, lease); err != nil {
		return nil, fmt.Errorf("failed to update lease: %w", err)
	}

	// Release unit reservation when lease is cancelled
	if lease.UnitID != nil && s.unitRepo != nil {
		unitEntity, err := s.unitRepo.FindByID(ctx, *lease.UnitID)
		if err != nil {
			return nil, fmt.Errorf("failed to find unit %s for reservation release: %w", lease.UnitID, err)
		}
		if unitEntity != nil && unitEntity.Status == propertyDomain.UnitStatusReserved {
			if err := unitEntity.CancelReservation(lease.ID, cancelledBy); err != nil {
				return nil, fmt.Errorf("failed to cancel unit reservation: %w", err)
			}
			if err := s.unitRepo.Save(ctx, unitEntity); err != nil {
				return nil, fmt.Errorf("failed to save unit available status: %w", err)
			}
		}
	}

	// Track KPI change for real-time dashboard updates
	if s.kpiTracker != nil {
		if err := s.kpiTracker.TrackRenterCount(ctx, tenantID, &lease.PropertyID, "lease_cancelled"); err != nil {
			// Log error but don't fail the operation
		}
	}

	// TODO: Publish lease cancelled event when event interface is properly implemented

	return &LeaseResponse{Lease: lease}, nil
}

// RenewLease renews an expiring lease
func (s *LeaseService) RenewLease(ctx context.Context, leaseID domain.ID, req RenewLeaseRequest, tenantID, renewedBy domain.ID) (*LeaseResponse, error) {
	// Get existing lease
	existingLease, err := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil {
		return nil, ErrLeaseNotFound
	}

	// Determine new monthly rent
	monthlyRent := existingLease.MonthlyRent
	if req.NewMonthlyRent != nil {
		monthlyRent = *req.NewMonthlyRent
	}

	// Determine lease terms
	leaseTerms := &existingLease.LeaseTerms
	if req.UpdatedTerms != nil {
		leaseTerms = req.UpdatedTerms
	}

	// Create new lease for renewal.
	// Renewals use the default numbering fallback (nil generator) so they don't
	// consume a sequence slot unnecessarily. The new lease gets its own unique number.
	newLease, err := rentalDomain.NewLease(
		ctx,
		existingLease.PropertyID,
		existingLease.RenterID,
		tenantID,
		renewedBy,
		monthlyRent,
		existingLease.SecurityDeposit,
		existingLease.EndDate.AddDate(0, 0, 1), // Start day after current lease ends
		req.NewEndDate,
		leaseTerms,
		nil,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create renewal lease: %w", err)
	}

	// The renewal carries over what the lease is, not only its rent and dates:
	// the unit, the engagement, the fees and conditions, the payment settings
	// and the deposit custody. NewLease starts all of these empty.
	carryOverForRenewal(existingLease, newLease)

	// Mark the old lease renewed. Renew checks that its status allows it, that
	// it is renewable and that the new end date is later, so it runs before
	// anything is saved; a refusal must not leave a new lease behind.
	// Arguments: (renewedBy, newLeaseID, newEndDate).
	if err := existingLease.Renew(renewedBy, newLease.ID, req.NewEndDate); err != nil {
		return nil, fmt.Errorf("cannot renew lease: %w", err)
	}
	newLease.RenewedFromLeaseID = &existingLease.ID

	// Save both leases as one unit when a tx manager is wired: a failed update
	// of the old lease must not leave a second, unlinked lease on the unit.
	if err := s.persistLeaseWithOverrideSync(ctx, tenantID, newLease, func(c context.Context) error {
		if err := s.leaseRepo.Create(c, newLease); err != nil {
			return fmt.Errorf("failed to create renewal lease: %w", err)
		}
		if err := s.leaseRepo.Update(c, existingLease); err != nil {
			return fmt.Errorf("failed to update existing lease: %w", err)
		}
		return nil
	}); err != nil {
		return nil, err
	}

	// TODO: Publish lease renewed event when event interface is properly implemented

	return &LeaseResponse{Lease: newLease}, nil
}

// BulkUpdateStatus updates the status of multiple leases at once.
//
// Every supported transition is routed through its proper domain method so
// the same invariants + side effects + events fire as the per-lease path:
//
//   - Active     → ActivateLease (gate, unit occupy, KPI, event publish)
//   - Cancelled  → CancelLease (releases unit reservation, cancels pending payments)
//   - Terminated → TerminateLease (move-out flow, KPI, event)
//
// Other target statuses (Draft, Pending, Expired, Renewed) return a
// per-item error pointing the caller to the appropriate per-lease endpoint —
// bulk operations on those don't have a well-defined semantic without
// per-lease parameters that this endpoint can't carry cleanly.
//
// Historically (pre-2026-06-07) this method did a raw `lease.Status = X` +
// `leaseRepo.Update` for every status, bypassing all four activation
// invariants (signed, dates, first payment, status transition) AND the
// equivalent invariants for cancel/terminate. The dev DB audit on
// 2026-06-07 found 100% of active leases in an invariant-violating state
// as a result. See temporal-io-pilot/FOLLOW-UPS.md (F1 + F4).
func (s *LeaseService) BulkUpdateStatus(ctx context.Context, req BulkUpdateStatusRequest, tenantID, updatedBy domain.ID) (*BulkUpdateStatusResponse, error) {
	results := make([]BulkUpdateStatusResult, 0, len(req.LeaseIDs))
	successCount := 0
	failureCount := 0

	// Per-request validation of action-specific fields. Fail-fast so we
	// don't half-apply across the batch.
	switch req.Status {
	case rentalDomain.LeaseStatusCancelled:
		if req.Reason == "" {
			return nil, fmt.Errorf("reason is required when bulk-cancelling leases")
		}
	case rentalDomain.LeaseStatusTerminated:
		if req.Reason == "" {
			return nil, fmt.Errorf("reason is required when bulk-terminating leases")
		}
	}

	for _, leaseID := range req.LeaseIDs {
		result := BulkUpdateStatusResult{LeaseID: leaseID}
		var err error

		switch req.Status {
		case rentalDomain.LeaseStatusActive:
			_, err = s.ActivateLease(ctx, leaseID, tenantID, updatedBy)
		case rentalDomain.LeaseStatusCancelled:
			_, err = s.CancelLease(ctx, leaseID, CancelLeaseRequest{Reason: req.Reason}, tenantID, updatedBy)
		case rentalDomain.LeaseStatusTerminated:
			termDate := time.Now()
			if req.TerminationDate != nil {
				termDate = *req.TerminationDate
			}
			_, err = s.TerminateLease(ctx, leaseID, TerminateLeaseRequest{
				Reason:          req.Reason,
				TerminationDate: termDate,
				NoticeDays:      req.NoticeDays,
			}, tenantID, updatedBy)
		default:
			err = fmt.Errorf("bulk transition to status %q is not supported — use the per-lease endpoint for this transition", req.Status)
		}

		if err != nil {
			result.Success = false
			result.Error = err.Error()
			results = append(results, result)
			failureCount++
			continue
		}
		result.Success = true
		results = append(results, result)
		successCount++
	}

	return &BulkUpdateStatusResponse{
		Results:      results,
		SuccessCount: successCount,
		FailureCount: failureCount,
	}, nil
}

// GetAvailableTransitions returns the list of action names that are valid for
// a lease in the given status, resolved against the effective workflow for the
// tenant.
//
// Three categories of actions are included:
//   - Forward: the single next enabled stage translated via leaseStageToActionMap.
//   - Universal: built-in exit transitions (e.g. "cancel") allowed from any
//     non-terminal state.
//   - Reopen: the "reopen" action when the current state is listed as reopenable.
func (s *LeaseService) GetAvailableTransitions(
	ctx context.Context,
	status rentalDomain.LeaseStatus,
	tenantID domain.ID,
) ([]string, error) {
	if s.workflowService == nil {
		return nil, fmt.Errorf("workflow service is not configured")
	}

	workflow, err := s.workflowService.ResolveWorkflow(ctx, tenantID, "lease_lifecycle")
	if err != nil {
		return nil, err
	}

	var actions []string

	// Forward transition: the single next active stage (if one exists).
	if next := workflow.NextActiveStage(string(status)); next != "" {
		if action, ok := leaseStageToActionMap[next]; ok {
			actions = append(actions, action)
		}
	}

	// Universal transitions are allowed from every non-terminal state.
	if !workflow.IsTerminal(string(status)) {
		actions = append(actions, workflow.UniversalTransitions...)
	}

	// Reopenable states expose the "reopen" action.
	if workflow.IsReopenable(string(status)) {
		actions = append(actions, "reopen")
	}

	return actions, nil
}

// TransitionLease validates the requested action against the effective workflow
// and dispatches to the appropriate domain method.
//
// For actions that map to well-known domain methods (sign/submit_for_approval,
// activate, terminate, renew, cancel) the existing domain methods are called so
// that domain events and business-rule enforcement remain consistent. The
// "reopen" action resets the lease back to draft status.
func (s *LeaseService) TransitionLease(
	ctx context.Context,
	leaseID, tenantID, userID domain.ID,
	req TransitionLeaseRequest,
) (*rentalDomain.Lease, error) {
	// Fetch the lease.
	lease, err := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil {
		return nil, ErrLeaseNotFound
	}

	// Validate the requested action against the config-driven available list.
	available, err := s.GetAvailableTransitions(ctx, lease.Status, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve available transitions: %w", err)
	}

	actionAllowed := false
	for _, a := range available {
		if a == req.Action {
			actionAllowed = true
			break
		}
	}
	if !actionAllowed {
		return nil, ErrLeaseTransitionActionNotAvailable
	}

	// Dispatch to the correct domain method.
	switch req.Action {
	case "submit_for_approval":
		// Sign the lease (moves draft → pending for final approval).
		if err := lease.Sign(userID, ""); err != nil {
			return nil, fmt.Errorf("failed to submit lease for approval: %w", err)
		}

	case "activate":
		// Design A activation gate.
		if err := s.activateLeaseWithGate(ctx, lease, userID); err != nil {
			return nil, fmt.Errorf("lease %s cannot be activated: %w", lease.ID, err)
		}

	case "terminate":
		if req.TerminationDate == nil {
			return nil, fmt.Errorf("termination_date is required for the terminate action")
		}
		if err := lease.Terminate(userID, req.Reason, *req.TerminationDate, req.NoticeDays); err != nil {
			return nil, fmt.Errorf("failed to terminate lease: %w", err)
		}

	case "renew":
		if req.NewEndDate == nil {
			return nil, fmt.Errorf("new_end_date is required for the renew action")
		}
		if err := lease.Renew(userID, domain.NewID(), *req.NewEndDate); err != nil {
			return nil, fmt.Errorf("failed to renew lease: %w", err)
		}

	case "cancel", "cancelled":
		if err := lease.Cancel(userID, req.Reason); err != nil {
			return nil, fmt.Errorf("failed to cancel lease: %w", err)
		}

	case "reopen":
		// Reopen resets the lease back to draft status for re-processing.
		lease.Status = rentalDomain.LeaseStatusDraft
		lease.UpdatedBy = userID
		lease.UpdatedAt = time.Now()

	default:
		return nil, ErrLeaseTransitionActionNotAvailable
	}

	// Persist the updated lease.
	if err := s.leaseRepo.Update(ctx, lease); err != nil {
		return nil, fmt.Errorf("failed to save lease after transition: %w", err)
	}

	return lease, nil
}

// carryOverForRenewal copies onto a renewal lease what NewLease leaves empty:
// the unit and engagement, the rental conditions (fees included), the payment
// settings, the deposit custody, the type and fee-composition track, and the
// portal-invite choice. Values are copied, so editing the renewal never edits
// the lease it came from.
func carryOverForRenewal(from, to *rentalDomain.Lease) {
	if from.UnitID != nil {
		unitID := *from.UnitID
		to.UnitID = &unitID
	}
	if from.EngagementID != nil {
		engagementID := *from.EngagementID
		to.EngagementID = &engagementID
	}
	to.RentalConditions = from.RentalConditions
	to.RentalConditions.Fees.RecurringFees = append([]rentalDomain.RentalFee(nil), from.RentalConditions.Fees.RecurringFees...)
	if from.Settings != nil {
		settings := *from.Settings
		to.Settings = &settings
	}
	to.DepositCustody = from.DepositCustody
	if from.LeaseType != "" {
		to.LeaseType = from.LeaseType
	}
	if from.FirstPaymentCompositionChoice != "" {
		to.FirstPaymentCompositionChoice = from.FirstPaymentCompositionChoice
	}
	to.SendPortalInvite = from.SendPortalInvite
}
