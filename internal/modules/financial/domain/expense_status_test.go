package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExpenseStatus_IsValid(t *testing.T) {
	t.Run("valid statuses", func(t *testing.T) {
		valid := []ExpenseStatus{
			ExpenseStatusDraft, ExpenseStatusPendingApproval, ExpenseStatusApproved,
			ExpenseStatusRejected, ExpenseStatusPaid, ExpenseStatusVoided,
		}
		for _, s := range valid {
			assert.True(t, s.IsValid(), "expected %s to be valid", s)
		}
	})

	t.Run("invalid statuses", func(t *testing.T) {
		invalid := []ExpenseStatus{"", "unknown", "Draft", "APPROVED"}
		for _, s := range invalid {
			assert.False(t, s.IsValid(), "expected %s to be invalid", s)
		}
	})
}

func TestExpenseStatus_CanTransitionTo(t *testing.T) {
	tests := []struct {
		from    ExpenseStatus
		to      ExpenseStatus
		allowed bool
	}{
		// Valid transitions
		{ExpenseStatusDraft, ExpenseStatusPendingApproval, true},
		{ExpenseStatusPendingApproval, ExpenseStatusApproved, true},
		{ExpenseStatusPendingApproval, ExpenseStatusRejected, true},
		{ExpenseStatusApproved, ExpenseStatusPaid, true},
		{ExpenseStatusApproved, ExpenseStatusVoided, true},
		{ExpenseStatusPaid, ExpenseStatusVoided, true},

		// Invalid transitions
		{ExpenseStatusDraft, ExpenseStatusApproved, false},
		{ExpenseStatusDraft, ExpenseStatusPaid, false},
		{ExpenseStatusDraft, ExpenseStatusVoided, false},
		{ExpenseStatusDraft, ExpenseStatusRejected, false},
		{ExpenseStatusPendingApproval, ExpenseStatusDraft, false},
		{ExpenseStatusPendingApproval, ExpenseStatusPaid, false},
		{ExpenseStatusPendingApproval, ExpenseStatusVoided, false},
		{ExpenseStatusApproved, ExpenseStatusDraft, false},
		{ExpenseStatusApproved, ExpenseStatusPendingApproval, false},
		{ExpenseStatusApproved, ExpenseStatusRejected, false},
		{ExpenseStatusPaid, ExpenseStatusApproved, false},
		{ExpenseStatusPaid, ExpenseStatusDraft, false},
		{ExpenseStatusPaid, ExpenseStatusRejected, false},
		// Terminal states: rejected
		{ExpenseStatusRejected, ExpenseStatusDraft, false},
		{ExpenseStatusRejected, ExpenseStatusApproved, false},
		{ExpenseStatusRejected, ExpenseStatusPaid, false},
		{ExpenseStatusRejected, ExpenseStatusVoided, false},
		// Terminal states: voided
		{ExpenseStatusVoided, ExpenseStatusDraft, false},
		{ExpenseStatusVoided, ExpenseStatusApproved, false},
		{ExpenseStatusVoided, ExpenseStatusPaid, false},
	}

	for _, tt := range tests {
		t.Run(string(tt.from)+"->"+string(tt.to), func(t *testing.T) {
			got := tt.from.CanTransitionTo(tt.to)
			assert.Equal(t, tt.allowed, got)
		})
	}
}
