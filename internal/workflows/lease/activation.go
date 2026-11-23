package lease

import (
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

// TaskQueueActivation is the Temporal task queue this workflow's worker
// listens on. Registered by cmd/api/bootstrap/modules/temporal.go.
const TaskQueueActivation = "lease-activation-task-queue"

// ActivationWorkflow drives the post-activation side-effects of a lease
// becoming active. Triggered by the Workflow Starter Consumer when it
// observes a "rental.lease.activated" event on JetStream.
//
// Determinism rules (proposal §5.4):
//   - NEVER call time.Now(), rand, http.Get, or any external API directly.
//   - Use workflow.Now(ctx) for time, workflow.SideEffect for impure but
//     deterministic values, or activities for everything else.
//
// The workflow is additive in Phase 0 — the existing fire-and-forget
// event handlers (PortalInviteEventHandler, RenterStatusEventHandler)
// continue to run in parallel. At pilot cutover (Phase 0.D.4) they're
// removed and the workflow becomes the sole handler.
func ActivationWorkflow(ctx workflow.Context, in ActivationInput) (ActivationOutput, error) {
	activityOpts := workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Second,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    time.Second,
			BackoffCoefficient: 2.0,
			MaximumAttempts:    5,
		},
	}
	ctx = workflow.WithActivityOptions(ctx, activityOpts)

	out := ActivationOutput{}

	// Step 1 — ensure the recurring payment schedule exists. Idempotent;
	// no-op if generatePaymentSchedule already ran at lease creation.
	var scheduleOut EnsureScheduleOutput
	if err := workflow.ExecuteActivity(ctx, "EnsurePaymentScheduleGenerated", EnsureScheduleInput{
		LeaseID:  in.LeaseID,
		TenantID: in.TenantID,
	}).Get(ctx, &scheduleOut); err != nil {
		return out, err
	}
	out.ScheduleEnsured = true

	// Step 2 — re-validate the activation gate. Defends against the
	// workflow being triggered for a lease whose first payment was
	// reversed/refunded between activation and workflow start.
	var gateOut VerifyFirstPaymentOutput
	if err := workflow.ExecuteActivity(ctx, "VerifyFirstPaymentCollected", VerifyFirstPaymentInput{
		LeaseID:  in.LeaseID,
		TenantID: in.TenantID,
	}).Get(ctx, &gateOut); err != nil {
		return out, err
	}
	if !gateOut.Collected {
		return out, temporal.NewNonRetryableApplicationError(
			"first payment not collected: "+gateOut.Reason,
			"first_payment_not_collected",
			nil,
		)
	}

	// Step 3 — send portal invites. Conditional on the upstream event's
	// SendPortalInvite flag (operator-controlled).
	if in.SendPortalInvite && len(in.RenterIDs) > 0 {
		var inviteOut SendPortalInviteOutput
		if err := workflow.ExecuteActivity(ctx, "SendPortalInvite", SendPortalInviteInput{
			LeaseID:   in.LeaseID,
			TenantID:  in.TenantID,
			RenterIDs: in.RenterIDs,
		}).Get(ctx, &inviteOut); err != nil {
			return out, err
		}
		out.PortalInvitesSent = inviteOut.Sent
	}

	// Step 4 — flip renter aggregate status to active. Idempotent via
	// the renter aggregate's internal state machine.
	if len(in.RenterIDs) > 0 {
		var statusOut UpdateRenterStatusOutput
		if err := workflow.ExecuteActivity(ctx, "UpdateRenterStatus", UpdateRenterStatusInput{
			TenantID:  in.TenantID,
			RenterIDs: in.RenterIDs,
		}).Get(ctx, &statusOut); err != nil {
			return out, err
		}
		out.RenterStatusUpdated = statusOut.Updated
	}

	// Step 5 — non-blocking activation notification. Failure here does
	// NOT roll back the workflow; the operator can re-trigger from the
	// Web UI. Lower retry budget than the others.
	notifyOpts := workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Second,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    time.Second,
			BackoffCoefficient: 2.0,
			MaximumAttempts:    2,
		},
	}
	notifyCtx := workflow.WithActivityOptions(ctx, notifyOpts)
	var notifyOut NotifyOutput
	if err := workflow.ExecuteActivity(notifyCtx, "NotifyActivationComplete", NotifyInput{
		LeaseID:  in.LeaseID,
		TenantID: in.TenantID,
	}).Get(notifyCtx, &notifyOut); err != nil {
		// Log via workflow logger and swallow — non-blocking step.
		workflow.GetLogger(ctx).Warn("NotifyActivationComplete failed; continuing",
			"lease_id", in.LeaseID, "error", err.Error())
	} else {
		out.NotificationDelivered = notifyOut.Delivered
	}

	out.CompletedAt = workflow.Now(ctx)
	return out, nil
}
