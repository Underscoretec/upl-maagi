package domain

import (
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// LedgerEntry is an immutable line in the unified ledger.
// All account types (renter, owner, agency) share the same LedgerEntry schema.
// One business event may create entries on multiple accounts (double-entry),
// linked by TransactionID and CounterpartyAccountID.
type LedgerEntry struct {
	sharedDomain.AggregateRoot

	// Which account this entry belongs to
	AccountID   sharedDomain.ID `json:"account_id"`
	AccountType AccountType     `json:"account_type"`

	// AgencyBucket classifies which sub-account of the tenant's single agency
	// account this leg affects (cash / commission / deposit_liability / other).
	// Set iff AccountType == agency; nil for renter/owner/vendor legs (M2).
	// Replaces the former "one agency_accounts row per kind" — the bucket now
	// lives on the entry and per-bucket balances are projections.
	AgencyBucket *AgencyBucket `json:"agency_bucket,omitempty"`

	// OwnerBucket classifies an owner leg that belongs to a sub-account of the owner
	// (today only tax_reserve). Set only on AccountType == owner legs; nil means the
	// owner's available funds. The owner-side twin of AgencyBucket.
	OwnerBucket *OwnerBucket `json:"owner_bucket,omitempty"`

	// Entry details
	EntryType   LedgerEntryType    `json:"entry_type"`
	Category    string             `json:"category,omitempty"`
	Description string             `json:"description"`
	Amount      sharedDomain.Money `json:"amount"`
	Balance     sharedDomain.Money `json:"balance"` // Running balance after this entry

	// Double-entry link — the other side of this transaction
	CounterpartyAccountID   *sharedDomain.ID `json:"counterparty_account_id,omitempty"`
	CounterpartyAccountType *AccountType     `json:"counterparty_account_type,omitempty"`

	// Source reference — links back to the originating record
	SourceType string           `json:"source_type,omitempty"`
	SourceID   *sharedDomain.ID `json:"source_id,omitempty"`

	// Transaction grouping — all entries created by the same event share this ID.
	// For LedgerProjector-derived entries, this is the originating Transaction.ID.
	// For legacy entries written directly, this is an internal grouping UUID.
	TransactionID sharedDomain.ID `json:"transaction_id"`

	// LegIndex is the position of this entry within the paired legs produced by
	// LedgerProjector for a single transaction (0=debit, 1=credit, 2+=additional
	// legs such as agency commission). NULL for pre-Phase-P4 legacy entries.
	// Combined with TransactionID it forms the unique partial index
	// uq_ledger_entries_transaction_leg for projector idempotency.
	LegIndex *int16 `json:"leg_index,omitempty"`

	// Property context (for multi-property owners)
	PropertyID *sharedDomain.ID `json:"property_id,omitempty"`

	// Engagement context (links entry to a specific service engagement)
	EngagementID *sharedDomain.ID `json:"engagement_id,omitempty"`

	// Timestamps
	OccurredAt time.Time       `json:"occurred_at"` // When the financial event happened
	PostedAt   time.Time       `json:"posted_at"`   // When it was recorded in the ledger
	PostedBy   sharedDomain.ID `json:"posted_by"`

	Notes string `json:"notes,omitempty"`

	// Metadata carries import-derived context (payment_method, period_start,
	// period_end, amount_due, amount_paid) populated by LedgerProjector from
	// the source transaction event. Curated whitelist — see
	// LedgerProjector.entryMetadataWhitelist.
	Metadata sharedDomain.JSONRaw `json:"metadata,omitempty"`
}

// AccountType discriminates which kind of account an entry belongs to.
type AccountType string

const (
	AccountTypeRenter AccountType = "renter"
	AccountTypeOwner  AccountType = "owner"
	AccountTypeAgency AccountType = "agency"
	AccountTypeVendor AccountType = "vendor"
)

// LedgerEntryType describes the nature of a ledger entry.
type LedgerEntryType string

const (
	LedgerEntryTypeCharge   LedgerEntryType = "charge"
	LedgerEntryTypePayment  LedgerEntryType = "payment"
	LedgerEntryTypeCredit   LedgerEntryType = "credit"
	LedgerEntryTypeDebit    LedgerEntryType = "debit"
	LedgerEntryTypeRefund   LedgerEntryType = "refund"
	LedgerEntryTypeWriteOff LedgerEntryType = "write_off"
)

// TableName returns the GORM table name.
func (LedgerEntry) TableName() string {
	return "financial.ledger_entries"
}

// NewLedgerEntry creates a new immutable ledger entry.
func NewLedgerEntry(
	accountID sharedDomain.ID,
	accountType AccountType,
	entryType LedgerEntryType,
	category string,
	description string,
	amount sharedDomain.Money,
	balance sharedDomain.Money,
	transactionID sharedDomain.ID,
	tenantID sharedDomain.ID,
	postedBy sharedDomain.ID,
	occurredAt time.Time,
) (*LedgerEntry, error) {
	if accountID.IsEmpty() {
		return nil, sharedDomain.NewDomainError("invalid_account_id", "Account ID is required")
	}
	if transactionID.IsEmpty() {
		return nil, sharedDomain.NewDomainError("invalid_transaction_id", "Transaction ID is required")
	}
	if description == "" {
		return nil, sharedDomain.NewDomainError("invalid_description", "Description is required")
	}

	now := time.Now().UTC()

	entry := &LedgerEntry{
		AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, postedBy),
		AccountID:     accountID,
		AccountType:   accountType,
		EntryType:     entryType,
		Category:      category,
		Description:   description,
		Amount:        amount,
		Balance:       balance,
		TransactionID: transactionID,
		OccurredAt:    occurredAt,
		PostedAt:      now,
		PostedBy:      postedBy,
	}

	return entry, nil
}

// WithCounterparty sets the double-entry counterparty on this entry.
func (e *LedgerEntry) WithCounterparty(accountID sharedDomain.ID, accountType AccountType) *LedgerEntry {
	e.CounterpartyAccountID = &accountID
	e.CounterpartyAccountType = &accountType
	return e
}

// WithSource sets the source reference on this entry.
func (e *LedgerEntry) WithSource(sourceType string, sourceID sharedDomain.ID) *LedgerEntry {
	e.SourceType = sourceType
	e.SourceID = &sourceID
	return e
}

// WithProperty sets the property context on this entry.
func (e *LedgerEntry) WithProperty(propertyID sharedDomain.ID) *LedgerEntry {
	e.PropertyID = &propertyID
	return e
}

// WithEngagement sets the engagement context on this entry.
func (e *LedgerEntry) WithEngagement(engagementID sharedDomain.ID) *LedgerEntry {
	e.EngagementID = &engagementID
	return e
}

// WithNotes sets the notes on this entry.
func (e *LedgerEntry) WithNotes(notes string) *LedgerEntry {
	e.Notes = notes
	return e
}

// WithMetadata sets the entry's freeform metadata JSON.
func (e *LedgerEntry) WithMetadata(meta sharedDomain.JSONRaw) *LedgerEntry {
	e.Metadata = meta
	return e
}

// WithLegIndex stamps the projector leg position on this entry.
// Call this on every entry produced by LedgerProjector before persisting.
// The (TransactionID, LegIndex) pair maps to the unique partial index
// uq_ledger_entries_transaction_leg and ensures idempotent re-projection.
func (e *LedgerEntry) WithLegIndex(idx int16) *LedgerEntry {
	e.LegIndex = &idx
	return e
}
