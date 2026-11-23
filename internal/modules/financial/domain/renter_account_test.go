package domain

import (
	"testing"

	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestRenterAccount(t *testing.T) *RenterAccount {
	t.Helper()
	renterID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	deposit := sharedDomain.NewMoneyFromMinorUnits(500000, "XOF")

	account, err := NewRenterAccount(
		renterID, leaseID, propertyID, ownerID, tenantID, createdBy,
		nil, deposit, "XOF", "Test Renter", "test@example.com", "+225001234",
	)
	require.NoError(t, err)
	require.NotNil(t, account)
	return account
}

func TestNewRenterAccount_Success(t *testing.T) {
	account := newTestRenterAccount(t)

	assert.Equal(t, RenterAccountStatusCurrent, account.Status)
	assert.True(t, account.Balance.IsZero())
	assert.Equal(t, "XOF", account.Currency)
	assert.Equal(t, "Test Renter", account.RenterName)
	assert.Equal(t, int64(500000), account.SecurityDepositHeld.Amount)
	assert.Nil(t, account.ClosedAt)
	assert.NotEmpty(t, account.GetID())
	assert.False(t, account.IsClosed())

	// Should emit an opened event
	events := account.GetEvents()
	require.Len(t, events, 1)
	assert.Equal(t, "account.renter.opened", events[0].GetEventType())
}

func TestNewRenterAccount_ValidationErrors(t *testing.T) {
	tests := []struct {
		name      string
		renterID  sharedDomain.ID
		leaseID   sharedDomain.ID
		propertyID sharedDomain.ID
		ownerID   sharedDomain.ID
		wantErr   string
	}{
		{
			name:      "empty renter ID",
			renterID:  sharedDomain.ID{},
			leaseID:   sharedDomain.NewID(),
			propertyID: sharedDomain.NewID(),
			ownerID:   sharedDomain.NewID(),
			wantErr:   "invalid_renter_id",
		},
		{
			name:      "empty lease ID",
			renterID:  sharedDomain.NewID(),
			leaseID:   sharedDomain.ID{},
			propertyID: sharedDomain.NewID(),
			ownerID:   sharedDomain.NewID(),
			wantErr:   "invalid_lease_id",
		},
		{
			name:      "empty property ID",
			renterID:  sharedDomain.NewID(),
			leaseID:   sharedDomain.NewID(),
			propertyID: sharedDomain.ID{},
			ownerID:   sharedDomain.NewID(),
			wantErr:   "invalid_property_id",
		},
		{
			name:      "empty owner ID",
			renterID:  sharedDomain.NewID(),
			leaseID:   sharedDomain.NewID(),
			propertyID: sharedDomain.NewID(),
			ownerID:   sharedDomain.ID{},
			wantErr:   "invalid_owner_id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tenantID := sharedDomain.NewID()
			createdBy := sharedDomain.NewID()
			deposit := sharedDomain.NewMoneyFromMinorUnits(0, "XOF")

			account, err := NewRenterAccount(
				tt.renterID, tt.leaseID, tt.propertyID, tt.ownerID, tenantID, createdBy,
				nil, deposit, "XOF", "", "", "",
			)
			assert.Nil(t, account)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestRenterAccount_StatusTransitions(t *testing.T) {
	tests := []struct {
		name      string
		from      RenterAccountStatus
		to        RenterAccountStatus
		expectErr bool
	}{
		// Valid transitions from current
		{"current->in_arrears", RenterAccountStatusCurrent, RenterAccountStatusInArrears, false},
		{"current->settling", RenterAccountStatusCurrent, RenterAccountStatusSettling, false},
		{"current->settled", RenterAccountStatusCurrent, RenterAccountStatusSettled, false},

		// Valid transitions from in_arrears
		{"in_arrears->current", RenterAccountStatusInArrears, RenterAccountStatusCurrent, false},
		{"in_arrears->settling", RenterAccountStatusInArrears, RenterAccountStatusSettling, false},

		// Valid transitions from settling
		{"settling->awaiting_payment", RenterAccountStatusSettling, RenterAccountStatusAwaitingPayment, false},
		{"settling->awaiting_refund", RenterAccountStatusSettling, RenterAccountStatusAwaitingRefund, false},
		{"settling->settled", RenterAccountStatusSettling, RenterAccountStatusSettled, false},

		// Valid transitions from awaiting_payment
		{"awaiting_payment->settled", RenterAccountStatusAwaitingPayment, RenterAccountStatusSettled, false},
		{"awaiting_payment->in_collections", RenterAccountStatusAwaitingPayment, RenterAccountStatusInCollections, false},
		{"awaiting_payment->written_off", RenterAccountStatusAwaitingPayment, RenterAccountStatusWrittenOff, false},

		// Valid transitions from awaiting_refund
		{"awaiting_refund->settled", RenterAccountStatusAwaitingRefund, RenterAccountStatusSettled, false},

		// Valid transitions from in_collections
		{"in_collections->settled", RenterAccountStatusInCollections, RenterAccountStatusSettled, false},
		{"in_collections->written_off", RenterAccountStatusInCollections, RenterAccountStatusWrittenOff, false},

		// Invalid transitions
		{"current->awaiting_payment", RenterAccountStatusCurrent, RenterAccountStatusAwaitingPayment, true},
		{"current->written_off", RenterAccountStatusCurrent, RenterAccountStatusWrittenOff, true},
		{"settling->current", RenterAccountStatusSettling, RenterAccountStatusCurrent, true},
		{"settled->current (terminal)", RenterAccountStatusSettled, RenterAccountStatusCurrent, true},
		{"written_off->current (terminal)", RenterAccountStatusWrittenOff, RenterAccountStatusCurrent, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			account := newTestRenterAccount(t)
			account.Status = tt.from
			account.ClearEvents()

			err := account.UpdateStatus(tt.to, "test transition")
			if tt.expectErr {
				assert.Error(t, err)
				assert.Equal(t, tt.from, account.Status, "Status should not change on invalid transition")
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.to, account.Status)
				// Should emit a status changed event
				events := account.GetEvents()
				require.Len(t, events, 1)
				assert.Equal(t, "account.renter.status_changed", events[0].GetEventType())
			}
		})
	}
}

func TestRenterAccount_InitiateSettlement(t *testing.T) {
	account := newTestRenterAccount(t)
	account.ClearEvents()

	dueDate := account.OpenedAt.AddDate(0, 1, 0)
	err := account.InitiateSettlement(dueDate)

	assert.NoError(t, err)
	assert.Equal(t, RenterAccountStatusSettling, account.Status)
	assert.NotNil(t, account.SettlementDueDate)
	assert.Equal(t, dueDate, *account.SettlementDueDate)
}

func TestRenterAccount_CompleteSettlement(t *testing.T) {
	t.Run("zero balance -> settled", func(t *testing.T) {
		account := newTestRenterAccount(t)
		account.Status = RenterAccountStatusSettling
		account.ClearEvents()

		err := account.CompleteSettlement()
		assert.NoError(t, err)
		assert.Equal(t, RenterAccountStatusSettled, account.Status)
	})

	t.Run("positive balance -> awaiting_payment", func(t *testing.T) {
		account := newTestRenterAccount(t)
		account.Status = RenterAccountStatusSettling
		account.Balance = sharedDomain.NewMoneyFromMinorUnits(100000, "XOF")
		account.ClearEvents()

		err := account.CompleteSettlement()
		assert.NoError(t, err)
		assert.Equal(t, RenterAccountStatusAwaitingPayment, account.Status)
	})

	t.Run("negative balance -> awaiting_refund", func(t *testing.T) {
		account := newTestRenterAccount(t)
		account.Status = RenterAccountStatusSettling
		account.Balance = sharedDomain.NewMoneyFromMinorUnits(-50000, "XOF")
		account.ClearEvents()

		err := account.CompleteSettlement()
		assert.NoError(t, err)
		assert.Equal(t, RenterAccountStatusAwaitingRefund, account.Status)
	})
}

func TestRenterAccount_Close(t *testing.T) {
	t.Run("zero balance -> closes successfully", func(t *testing.T) {
		account := newTestRenterAccount(t)
		account.ClearEvents()

		err := account.Close()
		assert.NoError(t, err)
		assert.True(t, account.IsClosed())
		assert.NotNil(t, account.ClosedAt)
	})

	t.Run("non-zero balance -> error", func(t *testing.T) {
		account := newTestRenterAccount(t)
		account.Balance = sharedDomain.NewMoneyFromMinorUnits(100000, "XOF")

		err := account.Close()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "cannot_close_with_balance")
		assert.False(t, account.IsClosed())
	})
}

func TestRenterAccount_WriteOff(t *testing.T) {
	t.Run("with balance -> writes off", func(t *testing.T) {
		account := newTestRenterAccount(t)
		account.Status = RenterAccountStatusAwaitingPayment
		account.Balance = sharedDomain.NewMoneyFromMinorUnits(100000, "XOF")
		account.ClearEvents()

		err := account.WriteOff(sharedDomain.NewID(), "Bad debt")
		assert.NoError(t, err)
		assert.Equal(t, RenterAccountStatusWrittenOff, account.Status)
		assert.True(t, account.IsClosed())
	})

	t.Run("zero balance -> error", func(t *testing.T) {
		account := newTestRenterAccount(t)

		err := account.WriteOff(sharedDomain.NewID(), "No reason")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "no_balance_to_write_off")
	})
}

func TestRenterAccount_CheckArrearsStatus(t *testing.T) {
	t.Run("current with positive balance -> in_arrears", func(t *testing.T) {
		account := newTestRenterAccount(t)
		account.Balance = sharedDomain.NewMoneyFromMinorUnits(100000, "XOF")
		account.ClearEvents()

		err := account.CheckArrearsStatus()
		assert.NoError(t, err)
		assert.Equal(t, RenterAccountStatusInArrears, account.Status)
	})

	t.Run("in_arrears with zero balance -> current", func(t *testing.T) {
		account := newTestRenterAccount(t)
		account.Status = RenterAccountStatusInArrears
		account.Balance = sharedDomain.NewMoneyFromMinorUnits(0, "XOF")
		account.ClearEvents()

		err := account.CheckArrearsStatus()
		assert.NoError(t, err)
		assert.Equal(t, RenterAccountStatusCurrent, account.Status)
	})

	t.Run("settling status -> no change", func(t *testing.T) {
		account := newTestRenterAccount(t)
		account.Status = RenterAccountStatusSettling
		account.Balance = sharedDomain.NewMoneyFromMinorUnits(100000, "XOF")

		err := account.CheckArrearsStatus()
		assert.NoError(t, err)
		assert.Equal(t, RenterAccountStatusSettling, account.Status)
	})
}

func TestRenterAccount_EscalateToCollections(t *testing.T) {
	account := newTestRenterAccount(t)
	account.Status = RenterAccountStatusAwaitingPayment
	account.ClearEvents()

	err := account.EscalateToCollections("Non-payment after 60 days")
	assert.NoError(t, err)
	assert.Equal(t, RenterAccountStatusInCollections, account.Status)
}

func TestRenterAccount_TableName(t *testing.T) {
	assert.Equal(t, "financial.renter_accounts", RenterAccount{}.TableName())
}
