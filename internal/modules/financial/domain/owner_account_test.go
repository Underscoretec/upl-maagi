package domain

import (
	"testing"

	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestOwnerAccount(t *testing.T) *OwnerAccount {
	t.Helper()
	ownerID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	account, err := NewOwnerAccount(
		ownerID, tenantID, createdBy,
		"XOF", "percentage", 10.0,
		"Test Owner", "owner@example.com", "+225009999",
	)
	require.NoError(t, err)
	require.NotNil(t, account)
	return account
}

func TestNewOwnerAccount_Success(t *testing.T) {
	account := newTestOwnerAccount(t)

	assert.Equal(t, OwnerAccountStatusActive, account.Status)
	assert.True(t, account.Balance.IsZero())
	assert.Equal(t, "XOF", account.Currency)
	assert.Equal(t, "Test Owner", account.OwnerName)
	assert.Equal(t, "percentage", account.CommissionType)
	assert.Equal(t, 10.0, account.CommissionRate)
	assert.Equal(t, "owner", account.TaxManagement)
	assert.Nil(t, account.ClosedAt)

	events := account.GetEvents()
	require.Len(t, events, 1)
	assert.Equal(t, "account.owner.opened", events[0].GetEventType())
}

func TestNewOwnerAccount_EmptyOwnerID(t *testing.T) {
	account, err := NewOwnerAccount(
		sharedDomain.ID{}, sharedDomain.NewID(), sharedDomain.NewID(),
		"XOF", "percentage", 10.0,
		"", "", "",
	)
	assert.Nil(t, account)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid_owner_id")
}

func TestNewOwnerAccount_DefaultCurrency(t *testing.T) {
	account, err := NewOwnerAccount(
		sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(),
		"", "percentage", 10.0,
		"", "", "",
	)
	require.NoError(t, err)
	assert.Equal(t, "XOF", account.Currency)
}

func TestOwnerAccount_StatusTransitions(t *testing.T) {
	tests := []struct {
		name      string
		from      OwnerAccountStatus
		to        OwnerAccountStatus
		expectErr bool
	}{
		// Valid transitions
		{"active->pending_payout", OwnerAccountStatusActive, OwnerAccountStatusPendingPayout, false},
		{"active->overpaid", OwnerAccountStatusActive, OwnerAccountStatusOverpaid, false},
		{"active->suspended", OwnerAccountStatusActive, OwnerAccountStatusSuspended, false},
		{"active->closed", OwnerAccountStatusActive, OwnerAccountStatusClosed, false},
		{"pending_payout->payout_processing", OwnerAccountStatusPendingPayout, OwnerAccountStatusPayoutProcessing, false},
		{"pending_payout->active", OwnerAccountStatusPendingPayout, OwnerAccountStatusActive, false},
		{"payout_processing->active", OwnerAccountStatusPayoutProcessing, OwnerAccountStatusActive, false},
		{"payout_processing->overpaid", OwnerAccountStatusPayoutProcessing, OwnerAccountStatusOverpaid, false},
		{"overpaid->active", OwnerAccountStatusOverpaid, OwnerAccountStatusActive, false},
		{"suspended->active", OwnerAccountStatusSuspended, OwnerAccountStatusActive, false},
		{"suspended->closed", OwnerAccountStatusSuspended, OwnerAccountStatusClosed, false},

		// Invalid transitions
		{"closed->active (terminal)", OwnerAccountStatusClosed, OwnerAccountStatusActive, true},
		{"pending_payout->closed", OwnerAccountStatusPendingPayout, OwnerAccountStatusClosed, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			account := newTestOwnerAccount(t)
			account.Status = tt.from
			account.ClearEvents()

			err := account.UpdateStatus(tt.to, "test transition")
			if tt.expectErr {
				assert.Error(t, err)
				assert.Equal(t, tt.from, account.Status)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.to, account.Status)
				events := account.GetEvents()
				require.Len(t, events, 1)
				assert.Equal(t, "account.owner.status_changed", events[0].GetEventType())
			}
		})
	}
}

func TestOwnerAccount_RecordPayout(t *testing.T) {
	account := newTestOwnerAccount(t)

	now := account.OpenedAt
	statementID := sharedDomain.NewID()

	account.RecordPayout(now, &statementID)

	assert.NotNil(t, account.LastPayoutDate)
	assert.Equal(t, now, *account.LastPayoutDate)
	assert.NotNil(t, account.LastStatementID)
	assert.Equal(t, statementID, *account.LastStatementID)
}

func TestOwnerAccount_TableName(t *testing.T) {
	assert.Equal(t, "financial.owner_accounts", OwnerAccount{}.TableName())
}

// --- Reopen tests (Bug E) ---

func TestOwnerAccount_Reopen_FromClosed_Succeeds(t *testing.T) {
	account := newTestOwnerAccount(t)
	// Force status to closed (bypass normal path since closed is terminal in UpdateStatus).
	account.Status = OwnerAccountStatusClosed
	account.ClearEvents()

	err := account.Reopen("Legacy import reconciliation: 2 active engagement(s) detected")
	require.NoError(t, err)
	assert.Equal(t, OwnerAccountStatusActive, account.Status)

	events := account.GetEvents()
	require.Len(t, events, 1)
	assert.Equal(t, "account.owner.reopened", events[0].GetEventType())
}

func TestOwnerAccount_Reopen_FromActive_ReturnsError(t *testing.T) {
	account := newTestOwnerAccount(t)
	// account is already active
	account.ClearEvents()

	err := account.Reopen("should fail")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "reopen_requires_closed")
	assert.Equal(t, OwnerAccountStatusActive, account.Status)
	assert.Empty(t, account.GetEvents())
}

func TestOwnerAccount_Reopen_FromPendingPayout_ReturnsError(t *testing.T) {
	account := newTestOwnerAccount(t)
	account.Status = OwnerAccountStatusPendingPayout
	account.ClearEvents()

	err := account.Reopen("should fail")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "reopen_requires_closed")
	assert.Equal(t, OwnerAccountStatusPendingPayout, account.Status)
}
