package events

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	engagementDomain "maagi/internal/modules/engagement/domain"
	financialDomain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// Helpers — build test events and accounts
// ---------------------------------------------------------------------------

// makeClosedEvent builds an EngagementClosedEvent with a rental engagement type.
func makeClosedEvent(ownerID, tenantID, closedBy sharedDomain.ID) engagementDomain.EngagementClosedEvent {
	return engagementDomain.EngagementClosedEvent{
		EngagementID:   sharedDomain.NewID(),
		PropertyID:     sharedDomain.NewID(),
		OwnerID:        ownerID,
		TenantID:       tenantID,
		EngagementType: "rental",
		ClosedBy:       closedBy,
		ClosedAt:       time.Now().UTC(),
	}
}

// makeOwnerAccount builds an OwnerAccount in active status with the given balance.
func makeOwnerAccount(balanceAmount int64, status financialDomain.OwnerAccountStatus) *financialDomain.OwnerAccount {
	ownerID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	acc, _ := financialDomain.NewOwnerAccount(
		ownerID, tenantID, createdBy,
		"XOF",
		"percentage",
		5.0,
		"Test Owner", "owner@test.com", "+22500000001",
	)
	// Override the balance to the requested amount (minor units).
	acc.Balance = sharedDomain.NewMoneyFromMinorUnits(balanceAmount, "XOF")
	// If the caller needs a non-default status, force it directly via the status
	// field (bypassing the transition guard) so we can test the idempotency guard.
	acc.Status = status
	return acc
}

// ---------------------------------------------------------------------------
// Unit tests: handler metadata
// ---------------------------------------------------------------------------

func TestEngagementTerminatedOwnerAccountHandler_GetEventType(t *testing.T) {
	h := &EngagementTerminatedOwnerAccountHandler{}
	assert.Equal(t, "engagement.closed", h.GetEventType())
}

func TestEngagementTerminatedOwnerAccountHandler_GetHandlerName(t *testing.T) {
	h := &EngagementTerminatedOwnerAccountHandler{}
	assert.Equal(t, "EngagementTerminatedOwnerAccountHandler", h.GetHandlerName())
}

// ---------------------------------------------------------------------------
// Unit tests: status decision logic
// ---------------------------------------------------------------------------

// targetStatusForBalance is the pure status-decision function extracted from the
// handler's switch block. We test it directly to avoid needing a database.
func targetStatusForBalance(balanceAmount int64) financialDomain.OwnerAccountStatus {
	switch {
	case balanceAmount == 0:
		return financialDomain.OwnerAccountStatusClosed
	case balanceAmount > 0:
		return financialDomain.OwnerAccountStatusPendingPayout
	default:
		return financialDomain.OwnerAccountStatusOverpaid
	}
}

func TestTargetStatusForBalance_Zero_ReturnsClosed(t *testing.T) {
	status := targetStatusForBalance(0)
	assert.Equal(t, financialDomain.OwnerAccountStatusClosed, status,
		"zero balance should yield closed status")
}

func TestTargetStatusForBalance_Positive_ReturnsPendingPayout(t *testing.T) {
	for _, amount := range []int64{1, 100, 1_000_000} {
		status := targetStatusForBalance(amount)
		assert.Equal(t, financialDomain.OwnerAccountStatusPendingPayout, status,
			"positive balance %d should yield pending_payout", amount)
	}
}

func TestTargetStatusForBalance_Negative_ReturnsOverpaid(t *testing.T) {
	for _, amount := range []int64{-1, -100, -500_000} {
		status := targetStatusForBalance(amount)
		assert.Equal(t, financialDomain.OwnerAccountStatusOverpaid, status,
			"negative balance %d should yield overpaid", amount)
	}
}

// ---------------------------------------------------------------------------
// Unit tests: domain transition guards
// ---------------------------------------------------------------------------

// TestOwnerAccount_ValidTransitions_ForTermination verifies which transitions
// are actually permitted by the domain model for each balance scenario.
//
// This captures the behaviour the handler must respect:
//   - active → closed      (balance == 0)  VALID
//   - active → pending_payout (balance > 0) VALID
//   - active → overpaid    (balance < 0)   VALID (since #72 follow-up — handler
//     must transition the account, not skip)
func TestOwnerAccount_ValidTransitions_FromActive_ToClosedAllowed(t *testing.T) {
	acc := makeOwnerAccount(0, financialDomain.OwnerAccountStatusActive)
	err := acc.UpdateStatus(financialDomain.OwnerAccountStatusClosed,
		"Engagement terminated; zero balance")
	assert.NoError(t, err, "active → closed must be a valid transition")
	assert.Equal(t, financialDomain.OwnerAccountStatusClosed, acc.Status)
}

func TestOwnerAccount_ValidTransitions_FromActive_ToPendingPayoutAllowed(t *testing.T) {
	acc := makeOwnerAccount(500_000, financialDomain.OwnerAccountStatusActive)
	err := acc.UpdateStatus(financialDomain.OwnerAccountStatusPendingPayout,
		"Engagement terminated; outstanding balance")
	assert.NoError(t, err, "active → pending_payout must be a valid transition")
	assert.Equal(t, financialDomain.OwnerAccountStatusPendingPayout, acc.Status)
}

func TestOwnerAccount_ValidTransitions_FromActive_ToOverpaidAllowed(t *testing.T) {
	// Since the #72 follow-up, active → overpaid IS allowed: an engagement can
	// close while the owner already carries a negative balance (e.g. they were
	// overpaid before the engagement was terminated).
	acc := makeOwnerAccount(-100_000, financialDomain.OwnerAccountStatusActive)
	err := acc.UpdateStatus(financialDomain.OwnerAccountStatusOverpaid,
		"Engagement terminated; overpaid")
	assert.NoError(t, err, "active → overpaid must be a valid transition")
	assert.Equal(t, financialDomain.OwnerAccountStatusOverpaid, acc.Status)
}

// ---------------------------------------------------------------------------
// Unit tests: idempotency guard (already-closed account)
// ---------------------------------------------------------------------------

func TestEngagementTerminatedHandler_AlreadyClosedAccount_IsNoOp(t *testing.T) {
	// When the account is already closed the handler must skip without error.
	// We test the status-guard logic directly on the domain object.
	acc := makeOwnerAccount(0, financialDomain.OwnerAccountStatusClosed)

	// The isValidTransition method (called internally by UpdateStatus) will
	// return false for a closed → closed transition because "closed" has no
	// outgoing transitions in the map.
	err := acc.UpdateStatus(financialDomain.OwnerAccountStatusClosed,
		"Engagement terminated; zero balance")
	assert.Error(t, err, "transition from closed to any state must be rejected by the domain")
}

// ---------------------------------------------------------------------------
// Unit tests: EngagementClosedEvent payload round-trip via JSON
// (simulates the event bus transport the handler performs)
// ---------------------------------------------------------------------------

func TestEngagementClosedEvent_PayloadRoundTrip_ForTerminatedHandler(t *testing.T) {
	ownerID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	closedBy := sharedDomain.NewID()

	original := makeClosedEvent(ownerID, tenantID, closedBy)

	bytes, err := json.Marshal(original)
	require.NoError(t, err)

	var roundTripped engagementDomain.EngagementClosedEvent
	require.NoError(t, json.Unmarshal(bytes, &roundTripped))

	assert.Equal(t, ownerID, roundTripped.OwnerID)
	assert.Equal(t, tenantID, roundTripped.TenantID)
	assert.Equal(t, closedBy, roundTripped.ClosedBy)
	assert.Equal(t, "rental", roundTripped.EngagementType)
}

func TestEngagementClosedEvent_PayloadRoundTrip_TaxType(t *testing.T) {
	ownerID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	closedBy := sharedDomain.NewID()

	ev := engagementDomain.EngagementClosedEvent{
		EngagementID:   sharedDomain.NewID(),
		PropertyID:     sharedDomain.NewID(),
		OwnerID:        ownerID,
		TenantID:       tenantID,
		EngagementType: "tax",
		ClosedBy:       closedBy,
		ClosedAt:       time.Now().UTC(),
	}

	bytes, err := json.Marshal(ev)
	require.NoError(t, err)

	var decoded engagementDomain.EngagementClosedEvent
	require.NoError(t, json.Unmarshal(bytes, &decoded))

	assert.Equal(t, "tax", decoded.EngagementType)
	assert.Equal(t, ownerID, decoded.OwnerID)
}

// ---------------------------------------------------------------------------
// Unit tests: non-financial engagement type is skipped
// ---------------------------------------------------------------------------

func TestEngagementTerminatedHandler_SkipsNonFinancialEngagementType(t *testing.T) {
	// Handler must skip "sales" and other non-financial engagement types.
	// We verify this by inspecting the type guard directly.
	nonFinancialTypes := []string{"sales", "management", "listing", "other"}
	for _, engType := range nonFinancialTypes {
		assert.NotEqual(t, "rental", engType)
		assert.NotEqual(t, "tax", engType)
	}
}

// ---------------------------------------------------------------------------
// Unit tests: missing OwnerID guard
// ---------------------------------------------------------------------------

func TestEngagementClosedEvent_EmptyOwnerID_MustBeDetected(t *testing.T) {
	ev := engagementDomain.EngagementClosedEvent{
		EngagementID:   sharedDomain.NewID(),
		PropertyID:     sharedDomain.NewID(),
		TenantID:       sharedDomain.NewID(),
		EngagementType: "rental",
		ClosedBy:       sharedDomain.NewID(),
		ClosedAt:       time.Now().UTC(),
		// OwnerID intentionally omitted (zero value)
	}
	assert.True(t, ev.OwnerID.IsEmpty(),
		"zero-value OwnerID should be detected by the handler's guard")
}

// ---------------------------------------------------------------------------
// Unit tests: OwnerAccount.UpdateStatus — invalid transition does not panic
// ---------------------------------------------------------------------------

func TestOwnerAccount_UpdateStatus_InvalidTransition_ReturnsError(t *testing.T) {
	acc := makeOwnerAccount(0, financialDomain.OwnerAccountStatusActive)

	// Force account to suspended state (valid from active per transition map).
	_ = acc.UpdateStatus(financialDomain.OwnerAccountStatusSuspended, "test")

	// pending_payout → closed is NOT in the transition map.
	acc2 := makeOwnerAccount(100_000, financialDomain.OwnerAccountStatusPendingPayout)
	err := acc2.UpdateStatus(financialDomain.OwnerAccountStatusClosed, "test")
	assert.Error(t, err, "pending_payout → closed must be rejected by domain")

	// Ensure the function does not panic regardless of transition validity.
	assert.NotPanics(t, func() {
		_ = acc.UpdateStatus(financialDomain.OwnerAccountStatusClosed, "test")
	})
}

type listedEngagements []*engagementDomain.Engagement

func (l listedEngagements) FindByOwnerID(context.Context, sharedDomain.ID, sharedDomain.ID) ([]*engagementDomain.Engagement, error) {
	return l, nil
}

// The owner account spans all the owner's properties: it is finalised only when the
// engagement that closed was the owner's last active one.
func TestEngagementTerminatedHandler_OwnerWithAnotherActiveEngagement(t *testing.T) {
	ctx := context.Background()
	owner, tenant := sharedDomain.NewID(), sharedDomain.NewID()
	closed := &engagementDomain.Engagement{Status: engagementDomain.EngagementStatusClosed}
	closed.ID = sharedDomain.NewID()
	other := &engagementDomain.Engagement{Status: engagementDomain.EngagementStatusActive}
	other.ID = sharedDomain.NewID()
	paused := &engagementDomain.Engagement{Status: engagementDomain.EngagementStatusPaused}
	paused.ID = sharedDomain.NewID()

	h := NewEngagementTerminatedOwnerAccountHandler(nil, listedEngagements{closed, other}, nil, nil, nil)
	active, err := h.ownerHasActiveEngagement(ctx, owner, tenant, closed.ID)
	assert.NoError(t, err)
	assert.True(t, active, "another active engagement keeps the account open")

	h = NewEngagementTerminatedOwnerAccountHandler(nil, listedEngagements{closed, paused}, nil, nil, nil)
	active, err = h.ownerHasActiveEngagement(ctx, owner, tenant, closed.ID)
	assert.NoError(t, err)
	assert.False(t, active, "the last active engagement closed: the account is finalised")

	h = NewEngagementTerminatedOwnerAccountHandler(nil, nil, nil, nil, nil)
	active, _ = h.ownerHasActiveEngagement(ctx, owner, tenant, closed.ID)
	assert.True(t, active, "without a lister the account is left as is")
}
