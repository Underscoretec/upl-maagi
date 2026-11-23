package domain

import (
	"fmt"

	sharedDomain "maagi/internal/shared/domain"
)

// ExpenseStatus represents the lifecycle state of an Expense aggregate.
type ExpenseStatus string

const (
	// ExpenseStatusDraft is the initial state — in-progress entry, not yet submitted.
	// Not posted to the ledger.
	ExpenseStatusDraft ExpenseStatus = "draft"

	// ExpenseStatusPendingApproval means the expense has been submitted and is awaiting
	// an approver decision. Not posted to the ledger.
	ExpenseStatusPendingApproval ExpenseStatus = "pending_approval"

	// ExpenseStatusApproved means accounting has recognized the liability.
	// Ledger accrual entries are posted at this transition.
	ExpenseStatusApproved ExpenseStatus = "approved"

	// ExpenseStatusRejected is a terminal state — the approver declined.
	ExpenseStatusRejected ExpenseStatus = "rejected"

	// ExpenseStatusPaid means the vendor/owner has been settled.
	// A second ledger entry (cash out) is posted at this transition.
	ExpenseStatusPaid ExpenseStatus = "paid"

	// ExpenseStatusVoided is a terminal state — a reversal entry is posted to undo
	// any previously-posted accrual.
	ExpenseStatusVoided ExpenseStatus = "voided"
)

// validExpenseTransitions defines the allowed status-to-status transitions.
var validExpenseTransitions = map[ExpenseStatus][]ExpenseStatus{
	ExpenseStatusDraft: {
		ExpenseStatusPendingApproval,
	},
	ExpenseStatusPendingApproval: {
		ExpenseStatusApproved,
		ExpenseStatusRejected,
	},
	ExpenseStatusApproved: {
		ExpenseStatusPaid,
		ExpenseStatusVoided,
	},
	ExpenseStatusPaid: {
		ExpenseStatusVoided,
	},
	// rejected and voided are terminal — no outbound transitions
}

var validExpenseStatuses = map[ExpenseStatus]struct{}{
	ExpenseStatusDraft:           {},
	ExpenseStatusPendingApproval: {},
	ExpenseStatusApproved:        {},
	ExpenseStatusRejected:        {},
	ExpenseStatusPaid:            {},
	ExpenseStatusVoided:          {},
}

// IsValid returns true if s is a known ExpenseStatus value.
func (s ExpenseStatus) IsValid() bool {
	_, ok := validExpenseStatuses[s]
	return ok
}

// CanTransitionTo returns true if transitioning from s to target is allowed.
func (s ExpenseStatus) CanTransitionTo(target ExpenseStatus) bool {
	allowed, exists := validExpenseTransitions[s]
	if !exists {
		return false
	}
	for _, next := range allowed {
		if next == target {
			return true
		}
	}
	return false
}

// transitionError returns a DomainError if the transition from s to target is not allowed.
func (s ExpenseStatus) transitionError(target ExpenseStatus) error {
	return sharedDomain.NewDomainError(
		"invalid_status_transition",
		fmt.Sprintf("cannot transition expense from %s to %s", s, target),
	)
}
