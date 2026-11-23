package domain

import (
	"testing"
	"time"

	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewLedgerEntry_Success(t *testing.T) {
	accountID := sharedDomain.NewID()
	transactionID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	postedBy := sharedDomain.NewID()
	amount := sharedDomain.NewMoneyFromMinorUnits(100000, "XOF")
	balance := sharedDomain.NewMoneyFromMinorUnits(100000, "XOF")
	occurredAt := time.Now().UTC()

	entry, err := NewLedgerEntry(
		accountID, AccountTypeRenter, LedgerEntryTypeCharge,
		"rent", "Monthly rent charge",
		amount, balance,
		transactionID, tenantID, postedBy, occurredAt,
	)

	require.NoError(t, err)
	require.NotNil(t, entry)
	assert.Equal(t, accountID, entry.AccountID)
	assert.Equal(t, AccountTypeRenter, entry.AccountType)
	assert.Equal(t, LedgerEntryTypeCharge, entry.EntryType)
	assert.Equal(t, "rent", entry.Category)
	assert.Equal(t, "Monthly rent charge", entry.Description)
	assert.Equal(t, amount, entry.Amount)
	assert.Equal(t, balance, entry.Balance)
	assert.Equal(t, transactionID, entry.TransactionID)
	assert.Equal(t, occurredAt, entry.OccurredAt)
	assert.NotEmpty(t, entry.GetID())
}

func TestNewLedgerEntry_ValidationErrors(t *testing.T) {
	validAccountID := sharedDomain.NewID()
	validTransactionID := sharedDomain.NewID()
	validTenantID := sharedDomain.NewID()
	validPostedBy := sharedDomain.NewID()
	validAmount := sharedDomain.NewMoneyFromMinorUnits(100000, "XOF")
	validBalance := sharedDomain.NewMoneyFromMinorUnits(100000, "XOF")
	now := time.Now().UTC()

	tests := []struct {
		name          string
		accountID     sharedDomain.ID
		transactionID sharedDomain.ID
		description   string
		wantErr       string
	}{
		{
			name:          "empty account ID",
			accountID:     sharedDomain.ID{},
			transactionID: validTransactionID,
			description:   "test",
			wantErr:       "invalid_account_id",
		},
		{
			name:          "empty transaction ID",
			accountID:     validAccountID,
			transactionID: sharedDomain.ID{},
			description:   "test",
			wantErr:       "invalid_transaction_id",
		},
		{
			name:          "empty description",
			accountID:     validAccountID,
			transactionID: validTransactionID,
			description:   "",
			wantErr:       "invalid_description",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry, err := NewLedgerEntry(
				tt.accountID, AccountTypeRenter, LedgerEntryTypeCharge,
				"category", tt.description,
				validAmount, validBalance,
				tt.transactionID, validTenantID, validPostedBy, now,
			)
			assert.Nil(t, entry)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestLedgerEntry_WithCounterparty(t *testing.T) {
	entry := createTestEntry(t)

	counterpartyID := sharedDomain.NewID()
	result := entry.WithCounterparty(counterpartyID, AccountTypeOwner)

	assert.Same(t, entry, result) // Returns same pointer for chaining
	assert.NotNil(t, entry.CounterpartyAccountID)
	assert.Equal(t, counterpartyID, *entry.CounterpartyAccountID)
	assert.NotNil(t, entry.CounterpartyAccountType)
	assert.Equal(t, AccountTypeOwner, *entry.CounterpartyAccountType)
}

func TestLedgerEntry_WithSource(t *testing.T) {
	entry := createTestEntry(t)

	sourceID := sharedDomain.NewID()
	result := entry.WithSource("invoice", sourceID)

	assert.Same(t, entry, result)
	assert.Equal(t, "invoice", entry.SourceType)
	assert.NotNil(t, entry.SourceID)
	assert.Equal(t, sourceID, *entry.SourceID)
}

func TestLedgerEntry_WithProperty(t *testing.T) {
	entry := createTestEntry(t)

	propertyID := sharedDomain.NewID()
	result := entry.WithProperty(propertyID)

	assert.Same(t, entry, result)
	assert.NotNil(t, entry.PropertyID)
	assert.Equal(t, propertyID, *entry.PropertyID)
}

func TestLedgerEntry_WithNotes(t *testing.T) {
	entry := createTestEntry(t)

	result := entry.WithNotes("Important note")

	assert.Same(t, entry, result)
	assert.Equal(t, "Important note", entry.Notes)
}

func TestLedgerEntry_TableName(t *testing.T) {
	assert.Equal(t, "financial.ledger_entries", LedgerEntry{}.TableName())
}

func TestAccountType_Constants(t *testing.T) {
	assert.Equal(t, AccountType("renter"), AccountTypeRenter)
	assert.Equal(t, AccountType("owner"), AccountTypeOwner)
	assert.Equal(t, AccountType("agency"), AccountTypeAgency)
}

func TestLedgerEntryType_Constants(t *testing.T) {
	assert.Equal(t, LedgerEntryType("charge"), LedgerEntryTypeCharge)
	assert.Equal(t, LedgerEntryType("payment"), LedgerEntryTypePayment)
	assert.Equal(t, LedgerEntryType("credit"), LedgerEntryTypeCredit)
	assert.Equal(t, LedgerEntryType("debit"), LedgerEntryTypeDebit)
	assert.Equal(t, LedgerEntryType("refund"), LedgerEntryTypeRefund)
	assert.Equal(t, LedgerEntryType("write_off"), LedgerEntryTypeWriteOff)
}

func createTestEntry(t *testing.T) *LedgerEntry {
	t.Helper()
	entry, err := NewLedgerEntry(
		sharedDomain.NewID(), AccountTypeRenter, LedgerEntryTypeCharge,
		"rent", "Monthly rent",
		sharedDomain.NewMoneyFromMinorUnits(100000, "XOF"),
		sharedDomain.NewMoneyFromMinorUnits(100000, "XOF"),
		sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(),
		time.Now().UTC(),
	)
	require.NoError(t, err)
	return entry
}
