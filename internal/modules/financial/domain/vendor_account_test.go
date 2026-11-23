package domain

import (
	"errors"
	"testing"

	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestVendorAccount(t *testing.T) *VendorAccount {
	t.Helper()
	account, err := NewVendorAccount(
		sharedDomain.NewID(),
		sharedDomain.NewID(),
		"XOF",
		sharedDomain.NewID(),
	)
	require.NoError(t, err)
	require.NotNil(t, account)
	return account
}

// --- Constructor ---

func TestNewVendorAccount_Success(t *testing.T) {
	tenantID := sharedDomain.NewID()
	vendorID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	account, err := NewVendorAccount(tenantID, vendorID, "XOF", createdBy)

	require.NoError(t, err)
	require.NotNil(t, account)
	assert.Equal(t, vendorID, account.VendorID)
	assert.Equal(t, "XOF", account.Currency)
	assert.Equal(t, VendorAccountStatusActive, account.Status)
	assert.True(t, account.Balance.IsZero())
	assert.False(t, account.ID.IsEmpty())
}

func TestNewVendorAccount_ValidationCases(t *testing.T) {
	tests := []struct {
		name      string
		vendorID  sharedDomain.ID
		currency  string
		errType   string
	}{
		{
			name:     "empty vendor ID",
			vendorID: sharedDomain.ID{},
			currency: "XOF",
			errType:  "invalid_vendor_id",
		},
		{
			name:     "empty currency",
			vendorID: sharedDomain.NewID(),
			currency: "",
			errType:  "invalid_currency",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			account, err := NewVendorAccount(sharedDomain.NewID(), tt.vendorID, tt.currency, sharedDomain.NewID())
			require.Error(t, err)
			assert.Nil(t, account)
			var de *sharedDomain.DomainError
			require.True(t, errors.As(err, &de))
			assert.Equal(t, tt.errType, de.Type)
		})
	}
}

// --- Credit ---

func TestVendorAccount_Credit_HappyPath(t *testing.T) {
	a := newTestVendorAccount(t)
	amount := sharedDomain.NewMoneyFromMinorUnits(100000, "XOF")

	err := a.Credit(amount)

	require.NoError(t, err)
	assert.Equal(t, int64(100000), a.Balance.Amount)
}

func TestVendorAccount_Credit_AccumulatesBalance(t *testing.T) {
	a := newTestVendorAccount(t)

	require.NoError(t, a.Credit(sharedDomain.NewMoneyFromMinorUnits(50000, "XOF")))
	require.NoError(t, a.Credit(sharedDomain.NewMoneyFromMinorUnits(30000, "XOF")))

	assert.Equal(t, int64(80000), a.Balance.Amount)
}

func TestVendorAccount_Credit_CurrencyMismatch(t *testing.T) {
	a := newTestVendorAccount(t) // XOF account
	amount := sharedDomain.NewMoneyFromMinorUnits(100, "USD")

	err := a.Credit(amount)

	require.Error(t, err)
	var de *sharedDomain.DomainError
	require.True(t, errors.As(err, &de))
	assert.Equal(t, "currency_mismatch", de.Type)
}

func TestVendorAccount_Credit_ZeroAmount(t *testing.T) {
	a := newTestVendorAccount(t)
	amount := sharedDomain.NewMoneyFromMinorUnits(0, "XOF")

	err := a.Credit(amount)

	require.Error(t, err)
	var de *sharedDomain.DomainError
	require.True(t, errors.As(err, &de))
	assert.Equal(t, "invalid_amount", de.Type)
}

// --- Debit ---

func TestVendorAccount_Debit_HappyPath(t *testing.T) {
	a := newTestVendorAccount(t)
	require.NoError(t, a.Credit(sharedDomain.NewMoneyFromMinorUnits(100000, "XOF")))

	err := a.Debit(sharedDomain.NewMoneyFromMinorUnits(40000, "XOF"))

	require.NoError(t, err)
	assert.Equal(t, int64(60000), a.Balance.Amount)
}

func TestVendorAccount_Debit_InsufficientBalance(t *testing.T) {
	a := newTestVendorAccount(t)
	require.NoError(t, a.Credit(sharedDomain.NewMoneyFromMinorUnits(10000, "XOF")))

	err := a.Debit(sharedDomain.NewMoneyFromMinorUnits(20000, "XOF"))

	require.Error(t, err)
	var de *sharedDomain.DomainError
	require.True(t, errors.As(err, &de))
	assert.Equal(t, "insufficient_balance", de.Type)
}

func TestVendorAccount_Debit_CurrencyMismatch(t *testing.T) {
	a := newTestVendorAccount(t)
	require.NoError(t, a.Credit(sharedDomain.NewMoneyFromMinorUnits(100000, "XOF")))

	err := a.Debit(sharedDomain.NewMoneyFromMinorUnits(1000, "USD"))

	require.Error(t, err)
	var de *sharedDomain.DomainError
	require.True(t, errors.As(err, &de))
	assert.Equal(t, "currency_mismatch", de.Type)
}

// --- Status transitions ---

func TestVendorAccount_StatusTransitions(t *testing.T) {
	tests := []struct {
		name      string
		from      VendorAccountStatus
		action    func(*VendorAccount) error
		to        VendorAccountStatus
		expectErr bool
		errType   string
	}{
		{
			name:   "active -> suspended",
			from:   VendorAccountStatusActive,
			action: func(a *VendorAccount) error { return a.Suspend() },
			to:     VendorAccountStatusSuspended,
		},
		{
			name:   "active -> closed",
			from:   VendorAccountStatusActive,
			action: func(a *VendorAccount) error { return a.Close() },
			to:     VendorAccountStatusClosed,
		},
		{
			name:   "suspended -> active",
			from:   VendorAccountStatusSuspended,
			action: func(a *VendorAccount) error { return a.Reactivate() },
			to:     VendorAccountStatusActive,
		},
		{
			name:   "suspended -> closed",
			from:   VendorAccountStatusSuspended,
			action: func(a *VendorAccount) error { return a.Close() },
			to:     VendorAccountStatusClosed,
		},
		// Invalid
		{
			name:      "closed -> active (terminal)",
			from:      VendorAccountStatusClosed,
			action:    func(a *VendorAccount) error { return a.Reactivate() },
			to:        VendorAccountStatusClosed,
			expectErr: true,
			errType:   "invalid_status_transition",
		},
		{
			name:      "closed -> suspended (terminal)",
			from:      VendorAccountStatusClosed,
			action:    func(a *VendorAccount) error { return a.Suspend() },
			to:        VendorAccountStatusClosed,
			expectErr: true,
			errType:   "invalid_status_transition",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := newTestVendorAccount(t)
			a.Status = tt.from

			err := tt.action(a)

			if tt.expectErr {
				require.Error(t, err)
				assert.Equal(t, tt.from, a.Status)
				var de *sharedDomain.DomainError
				require.True(t, errors.As(err, &de))
				assert.Equal(t, tt.errType, de.Type)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.to, a.Status)
			}
		})
	}
}

// --- Credit/Debit require active status ---

func TestVendorAccount_Credit_RequiresActive(t *testing.T) {
	a := newTestVendorAccount(t)
	require.NoError(t, a.Suspend())

	err := a.Credit(sharedDomain.NewMoneyFromMinorUnits(1000, "XOF"))

	require.Error(t, err)
	var de *sharedDomain.DomainError
	require.True(t, errors.As(err, &de))
	assert.Equal(t, "account_not_active", de.Type)
}

func TestVendorAccount_Debit_RequiresActive(t *testing.T) {
	a := newTestVendorAccount(t)
	require.NoError(t, a.Suspend())

	err := a.Debit(sharedDomain.NewMoneyFromMinorUnits(1000, "XOF"))

	require.Error(t, err)
	var de *sharedDomain.DomainError
	require.True(t, errors.As(err, &de))
	assert.Equal(t, "account_not_active", de.Type)
}

func TestVendorAccount_TableName(t *testing.T) {
	assert.Equal(t, "financial.vendor_accounts", VendorAccount{}.TableName())
}

func TestVendorAccountStatus_IsValid(t *testing.T) {
	valid := []VendorAccountStatus{VendorAccountStatusActive, VendorAccountStatusSuspended, VendorAccountStatusClosed}
	for _, s := range valid {
		assert.True(t, s.IsValid(), "expected %s to be valid", s)
	}
	assert.False(t, VendorAccountStatus("").IsValid())
	assert.False(t, VendorAccountStatus("bogus").IsValid())
}
