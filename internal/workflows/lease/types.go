// Package lease holds the Temporal.io workflows and activities for the
// lease lifecycle. Phase 0 of the pilot covers lease activation only
// (proposal §6). Subsequent phases add the payment matcher import
// (Phase 1), owner-statement monthly run (Phase 1), and rental vetting
// saga (Phase 1).
//
// All exported types in this package are serialized across the Temporal
// gRPC boundary, so they MUST be JSON-marshalable (use json tags, avoid
// channels / funcs / unexported fields).
package lease

import "time"

// ActivationInput is the payload that triggers ActivationWorkflow.
// Derived from rentalDomain.LeaseActivatedEvent by the Workflow Starter
// Consumer (internal/workflows/starter). All fields are deterministic
// inputs — the workflow MUST NOT pull additional state from the
// database without going through an activity.
type ActivationInput struct {
	LeaseID     string    `json:"lease_id"`
	TenantID    string    `json:"tenant_id"`
	PropertyID  string    `json:"property_id"`
	ActivatedBy string    `json:"activated_by"`
	ActivatedAt time.Time `json:"activated_at"`
	UnitID      string    `json:"unit_id,omitempty"`
	RenterIDs   []string  `json:"renter_ids,omitempty"`

	// SendPortalInvite mirrors the same field on the upstream event.
	// When false, the SendPortalInvite activity is skipped entirely
	// (operator already invited the renter through another channel).
	SendPortalInvite bool `json:"send_portal_invite"`
}

// ActivationOutput is returned to callers that synchronously wait for
// the workflow to complete. Most callers fire-and-forget; this is for
// diagnostics + the integration test surface.
type ActivationOutput struct {
	CompletedAt          time.Time `json:"completed_at"`
	ScheduleEnsured      bool      `json:"schedule_ensured"`
	PortalInvitesSent    int       `json:"portal_invites_sent"`
	RenterStatusUpdated  int       `json:"renter_status_updated"`
	NotificationDelivered bool     `json:"notification_delivered"`
}

// EnsureScheduleInput / Output for the EnsurePaymentScheduleGenerated activity.
type EnsureScheduleInput struct {
	LeaseID  string `json:"lease_id"`
	TenantID string `json:"tenant_id"`
}

type EnsureScheduleOutput struct {
	Created int  `json:"created"`
	Existed bool `json:"existed"`
}

// VerifyFirstPaymentInput / Output for the VerifyFirstPaymentCollected
// activity. This re-checks the gate that activateLeaseWithGate enforces
// at the service layer; the workflow re-validates so a workflow that
// was retried after activation rollback doesn't drift past a bad state.
type VerifyFirstPaymentInput struct {
	LeaseID  string `json:"lease_id"`
	TenantID string `json:"tenant_id"`
}

type VerifyFirstPaymentOutput struct {
	Collected bool   `json:"collected"`
	Reason    string `json:"reason,omitempty"`
}

// SendPortalInviteInput / Output for the SendPortalInvite activity.
type SendPortalInviteInput struct {
	LeaseID   string   `json:"lease_id"`
	TenantID  string   `json:"tenant_id"`
	RenterIDs []string `json:"renter_ids"`
}

type SendPortalInviteOutput struct {
	Sent int `json:"sent"`
}

// UpdateRenterStatusInput / Output for the UpdateRenterStatus activity.
type UpdateRenterStatusInput struct {
	TenantID  string   `json:"tenant_id"`
	RenterIDs []string `json:"renter_ids"`
}

type UpdateRenterStatusOutput struct {
	Updated int `json:"updated"`
}

// NotifyInput / Output for the non-blocking NotifyActivationComplete activity.
type NotifyInput struct {
	LeaseID  string `json:"lease_id"`
	TenantID string `json:"tenant_id"`
}

type NotifyOutput struct {
	Delivered bool `json:"delivered"`
}
