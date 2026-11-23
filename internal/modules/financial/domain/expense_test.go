package domain

import (
	"errors"
	"testing"
	"time"

	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// helpers

func newTestMoney(amount float64) sharedDomain.Money {
	m, err := sharedDomain.NewMoney(amount, "XOF")
	if err != nil {
		panic(err)
	}
	return m
}

func newTestExpense(t *testing.T) *Expense {
	t.Helper()
	expense, err := NewExpense(
		sharedDomain.NewID(),
		sharedDomain.NewID(),
		CategoryRepair,
		"Replace broken window",
		newTestMoney(50000),
		ExpenseBearerOwner,
		ExpenseSourceManual,
		time.Now().UTC().Add(-24*time.Hour),
	)
	require.NoError(t, err)
	require.NotNil(t, expense)
	return expense
}

// --- Constructor validation ---

func TestNewExpense_Success(t *testing.T) {
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	incurred := time.Now().UTC().Add(-48 * time.Hour)

	expense, err := NewExpense(
		tenantID,
		createdBy,
		CategoryMaintenance,
		"Fix AC unit",
		newTestMoney(75000),
		ExpenseBearerOwner,
		ExpenseSourceManual,
		incurred,
	)

	require.NoError(t, err)
	require.NotNil(t, expense)

	assert.Equal(t, ExpenseStatusDraft, expense.Status)
	assert.Equal(t, CategoryMaintenance, expense.Category)
	assert.Equal(t, "Fix AC unit", expense.Description)
	assert.Equal(t, ExpenseBearerOwner, expense.BearerType)
	assert.Equal(t, ExpenseSourceManual, expense.SourceType)
	assert.Equal(t, tenantID, expense.TenantID)
	assert.False(t, expense.ID.IsEmpty())
	assert.NotNil(t, expense.Receipts)
	assert.Len(t, expense.Receipts, 0)

	// Constructor emits ExpenseCreatedEvent
	events := expense.GetEvents()
	require.Len(t, events, 1)
	assert.Equal(t, "expense.created", events[0].GetEventType())
}

func TestNewExpense_ValidationCases(t *testing.T) {
	past := time.Now().UTC().Add(-24 * time.Hour)
	future := time.Now().UTC().Add(48 * time.Hour)
	goodAmount := newTestMoney(10000)
	zeroAmount := newTestMoney(0)

	tests := []struct {
		name        string
		description string
		amount      sharedDomain.Money
		category    ExpenseCategory
		bearerType  ExpenseBearerType
		sourceType  ExpenseSourceType
		incurred    time.Time
		errType     string
	}{
		{
			name:        "empty description",
			description: "",
			amount:      goodAmount,
			category:    CategoryRepair,
			bearerType:  ExpenseBearerOwner,
			sourceType:  ExpenseSourceManual,
			incurred:    past,
			errType:     "invalid_description",
		},
		{
			name:        "zero amount",
			description: "desc",
			amount:      zeroAmount,
			category:    CategoryRepair,
			bearerType:  ExpenseBearerOwner,
			sourceType:  ExpenseSourceManual,
			incurred:    past,
			errType:     "invalid_amount",
		},
		{
			name:        "negative amount",
			description: "desc",
			amount:      sharedDomain.NewMoneyFromMinorUnits(-100, "XOF"),
			category:    CategoryRepair,
			bearerType:  ExpenseBearerOwner,
			sourceType:  ExpenseSourceManual,
			incurred:    past,
			errType:     "invalid_amount",
		},
		{
			name:        "future incurred date",
			description: "desc",
			amount:      goodAmount,
			category:    CategoryRepair,
			bearerType:  ExpenseBearerOwner,
			sourceType:  ExpenseSourceManual,
			incurred:    future,
			errType:     "invalid_incurred_date",
		},
		{
			name:        "invalid category",
			description: "desc",
			amount:      goodAmount,
			category:    ExpenseCategory("bogus"),
			bearerType:  ExpenseBearerOwner,
			sourceType:  ExpenseSourceManual,
			incurred:    past,
			errType:     "invalid_category",
		},
		{
			name:        "invalid bearer type",
			description: "desc",
			amount:      goodAmount,
			category:    CategoryRepair,
			bearerType:  ExpenseBearerType("bogus"),
			sourceType:  ExpenseSourceManual,
			incurred:    past,
			errType:     "invalid_bearer_type",
		},
		{
			name:        "invalid source type",
			description: "desc",
			amount:      goodAmount,
			category:    CategoryRepair,
			bearerType:  ExpenseBearerOwner,
			sourceType:  ExpenseSourceType("bogus"),
			incurred:    past,
			errType:     "invalid_source_type",
		},
		{
			name:        "all valid",
			description: "All good",
			amount:      goodAmount,
			category:    CategoryRepair,
			bearerType:  ExpenseBearerOwner,
			sourceType:  ExpenseSourceManual,
			incurred:    past,
			errType:     "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expense, err := NewExpense(
				sharedDomain.NewID(), sharedDomain.NewID(),
				tt.category, tt.description, tt.amount,
				tt.bearerType, tt.sourceType, tt.incurred,
			)
			if tt.errType != "" {
				require.Error(t, err)
				assert.Nil(t, expense)
				var de *sharedDomain.DomainError
				require.True(t, errors.As(err, &de), "expected DomainError, got %T: %v", err, err)
				assert.Equal(t, tt.errType, de.Type)
			} else {
				require.NoError(t, err)
				require.NotNil(t, expense)
			}
		})
	}
}

// --- State transition happy paths ---

func TestExpense_Submit_HappyPath(t *testing.T) {
	e := newTestExpense(t)
	e.ClearEvents()

	err := e.Submit()

	require.NoError(t, err)
	assert.Equal(t, ExpenseStatusPendingApproval, e.Status)
	events := e.GetEvents()
	require.Len(t, events, 1)
	assert.Equal(t, "expense.submitted", events[0].GetEventType())
}

func TestExpense_Approve_HappyPath(t *testing.T) {
	e := newTestExpense(t)
	require.NoError(t, e.Submit())
	e.ClearEvents()

	approver := sharedDomain.NewID()
	err := e.Approve(approver)

	require.NoError(t, err)
	assert.Equal(t, ExpenseStatusApproved, e.Status)
	require.NotNil(t, e.ApprovedBy)
	assert.Equal(t, approver, *e.ApprovedBy)
	require.NotNil(t, e.ApprovedAt)

	events := e.GetEvents()
	require.Len(t, events, 1)
	assert.Equal(t, "expense.approved", events[0].GetEventType())
}

func TestExpense_Reject_HappyPath(t *testing.T) {
	e := newTestExpense(t)
	require.NoError(t, e.Submit())
	e.ClearEvents()

	rejecter := sharedDomain.NewID()
	err := e.Reject(rejecter, "amount exceeds budget")

	require.NoError(t, err)
	assert.Equal(t, ExpenseStatusRejected, e.Status)
	require.NotNil(t, e.RejectedBy)
	assert.Equal(t, rejecter, *e.RejectedBy)
	require.NotNil(t, e.RejectedAt)
	assert.Equal(t, "amount exceeds budget", e.RejectionNote)

	events := e.GetEvents()
	require.Len(t, events, 1)
	assert.Equal(t, "expense.rejected", events[0].GetEventType())
}

func TestExpense_MarkPaid_HappyPath(t *testing.T) {
	e := newTestExpense(t)
	require.NoError(t, e.Submit())
	require.NoError(t, e.Approve(sharedDomain.NewID()))
	e.ClearEvents()

	paidAt := time.Now().UTC()
	err := e.MarkPaid(paidAt)

	require.NoError(t, err)
	assert.Equal(t, ExpenseStatusPaid, e.Status)
	require.NotNil(t, e.PaidDate)

	events := e.GetEvents()
	require.Len(t, events, 1)
	assert.Equal(t, "expense.paid", events[0].GetEventType())
}

func TestExpense_Void_FromApproved(t *testing.T) {
	e := newTestExpense(t)
	require.NoError(t, e.Submit())
	require.NoError(t, e.Approve(sharedDomain.NewID()))
	e.ClearEvents()

	err := e.Void("vendor cancelled invoice")

	require.NoError(t, err)
	assert.Equal(t, ExpenseStatusVoided, e.Status)

	events := e.GetEvents()
	require.Len(t, events, 1)
	assert.Equal(t, "expense.voided", events[0].GetEventType())
}

func TestExpense_Void_FromPaid(t *testing.T) {
	e := newTestExpense(t)
	require.NoError(t, e.Submit())
	require.NoError(t, e.Approve(sharedDomain.NewID()))
	require.NoError(t, e.MarkPaid(time.Now()))
	e.ClearEvents()

	err := e.Void("payment reversed")

	require.NoError(t, err)
	assert.Equal(t, ExpenseStatusVoided, e.Status)
}

// --- Invalid state transitions ---

func TestExpense_InvalidTransitions(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(*Expense)
		action    func(*Expense) error
		errType   string
	}{
		{
			name:  "cannot approve from draft",
			setup: func(e *Expense) {},
			action: func(e *Expense) error {
				return e.Approve(sharedDomain.NewID())
			},
			errType: "invalid_status_transition",
		},
		{
			name:  "cannot mark paid from draft",
			setup: func(e *Expense) {},
			action: func(e *Expense) error {
				return e.MarkPaid(time.Now())
			},
			errType: "invalid_status_transition",
		},
		{
			name:  "cannot void from draft",
			setup: func(e *Expense) {},
			action: func(e *Expense) error {
				return e.Void("reason")
			},
			errType: "invalid_status_transition",
		},
		{
			name:  "cannot submit twice",
			setup: func(e *Expense) { _ = e.Submit() },
			action: func(e *Expense) error {
				return e.Submit()
			},
			errType: "invalid_status_transition",
		},
		{
			name: "cannot approve already approved",
			setup: func(e *Expense) {
				_ = e.Submit()
				_ = e.Approve(sharedDomain.NewID())
			},
			action: func(e *Expense) error {
				return e.Approve(sharedDomain.NewID())
			},
			errType: "invalid_status_transition",
		},
		{
			name: "cannot reject without reason",
			setup: func(e *Expense) {
				_ = e.Submit()
			},
			action: func(e *Expense) error {
				return e.Reject(sharedDomain.NewID(), "")
			},
			errType: "missing_rejection_reason",
		},
		{
			name:  "cannot void without reason",
			setup: func(e *Expense) {
				_ = e.Submit()
				_ = e.Approve(sharedDomain.NewID())
			},
			action: func(e *Expense) error {
				return e.Void("")
			},
			errType: "missing_void_reason",
		},
		{
			name: "cannot mark paid from pending",
			setup: func(e *Expense) {
				_ = e.Submit()
			},
			action: func(e *Expense) error {
				return e.MarkPaid(time.Now())
			},
			errType: "invalid_status_transition",
		},
		{
			name: "cannot void from rejected",
			setup: func(e *Expense) {
				_ = e.Submit()
				_ = e.Reject(sharedDomain.NewID(), "reason")
			},
			action: func(e *Expense) error {
				return e.Void("reason")
			},
			errType: "invalid_status_transition",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newTestExpense(t)
			tt.setup(e)
			err := tt.action(e)

			require.Error(t, err)
			var de *sharedDomain.DomainError
			require.True(t, errors.As(err, &de), "expected DomainError, got %T: %v", err, err)
			assert.Equal(t, tt.errType, de.Type)
		})
	}
}

// --- AttachReceipt / RemoveReceipt ---

func TestExpense_AttachReceipt(t *testing.T) {
	e := newTestExpense(t)
	fileID := sharedDomain.NewID()

	e.AttachReceipt(fileID)

	require.Len(t, e.Receipts, 1)
	assert.Equal(t, fileID, e.Receipts[0])
}

func TestExpense_RemoveReceipt_HappyPath(t *testing.T) {
	e := newTestExpense(t)
	fileA := sharedDomain.NewID()
	fileB := sharedDomain.NewID()

	e.AttachReceipt(fileA)
	e.AttachReceipt(fileB)
	require.Len(t, e.Receipts, 2)

	err := e.RemoveReceipt(fileA)

	require.NoError(t, err)
	require.Len(t, e.Receipts, 1)
	assert.Equal(t, fileB, e.Receipts[0])
}

func TestExpense_RemoveReceipt_NotFound(t *testing.T) {
	e := newTestExpense(t)
	e.AttachReceipt(sharedDomain.NewID())

	err := e.RemoveReceipt(sharedDomain.NewID())

	require.Error(t, err)
	var de *sharedDomain.DomainError
	require.True(t, errors.As(err, &de))
	assert.Equal(t, "receipt_not_found", de.Type)
}

// --- State predicates ---

func TestExpense_CanBeEdited(t *testing.T) {
	tests := []struct {
		status   ExpenseStatus
		expected bool
	}{
		{ExpenseStatusDraft, true},
		{ExpenseStatusPendingApproval, false},
		{ExpenseStatusApproved, false},
		{ExpenseStatusRejected, false},
		{ExpenseStatusPaid, false},
		{ExpenseStatusVoided, false},
	}
	for _, tt := range tests {
		t.Run(string(tt.status), func(t *testing.T) {
			e := newTestExpense(t)
			e.Status = tt.status
			assert.Equal(t, tt.expected, e.CanBeEdited())
		})
	}
}

func TestExpense_CanBeDeleted(t *testing.T) {
	tests := []struct {
		status   ExpenseStatus
		expected bool
	}{
		{ExpenseStatusDraft, true},
		{ExpenseStatusPendingApproval, false},
		{ExpenseStatusApproved, false},
		{ExpenseStatusRejected, false},
		{ExpenseStatusPaid, false},
		{ExpenseStatusVoided, false},
	}
	for _, tt := range tests {
		t.Run(string(tt.status), func(t *testing.T) {
			e := newTestExpense(t)
			e.Status = tt.status
			assert.Equal(t, tt.expected, e.CanBeDeleted())
		})
	}
}

func TestExpense_IsFinalized(t *testing.T) {
	tests := []struct {
		status   ExpenseStatus
		expected bool
	}{
		{ExpenseStatusDraft, false},
		{ExpenseStatusPendingApproval, false},
		{ExpenseStatusApproved, true},
		{ExpenseStatusRejected, true},
		{ExpenseStatusPaid, true},
		{ExpenseStatusVoided, true},
	}
	for _, tt := range tests {
		t.Run(string(tt.status), func(t *testing.T) {
			e := newTestExpense(t)
			e.Status = tt.status
			assert.Equal(t, tt.expected, e.IsFinalized())
		})
	}
}

// --- Table name ---

func TestExpense_TableName(t *testing.T) {
	assert.Equal(t, "financial.expenses", Expense{}.TableName())
}
