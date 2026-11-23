package domain

import (
	"context"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// RenterAccountRepository defines the data access contract for renter accounts.
type RenterAccountRepository interface {
	// CRUD
	Create(ctx context.Context, account *RenterAccount) error
	GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*RenterAccount, error)
	GetByRenterID(ctx context.Context, renterID, tenantID sharedDomain.ID) (*RenterAccount, error)
	GetByLeaseID(ctx context.Context, leaseID, tenantID sharedDomain.ID) (*RenterAccount, error)
	GetActiveByRenter(ctx context.Context, renterID, tenantID sharedDomain.ID) (*RenterAccount, error)
	Update(ctx context.Context, account *RenterAccount) error

	// Queries
	FindAll(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*RenterAccount, int64, error)
	FindByStatus(ctx context.Context, status RenterAccountStatus, tenantID sharedDomain.ID, limit, offset int) ([]*RenterAccount, int64, error)
	FindByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID, limit, offset int) ([]*RenterAccount, int64, error)
	FindInArrears(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*RenterAccount, int64, error)
	FindAwaitingRefund(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*RenterAccount, int64, error)
	FindOverdueRefunds(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*RenterAccount, int64, error)

	// FindFiltered returns renter accounts matching the provided filters (P10b).
	// All filter fields are optional — nil/zero values are excluded from the WHERE clause.
	FindFiltered(ctx context.Context, tenantID sharedDomain.ID, filters RenterAccountFilters, limit, offset int) ([]*RenterAccount, int64, error)

	// Aggregations
	GetTotalOutstanding(ctx context.Context, tenantID sharedDomain.ID) (sharedDomain.Money, error)
	CountByStatus(ctx context.Context, tenantID sharedDomain.ID) (map[RenterAccountStatus]int64, error)
	CountAll(ctx context.Context, tenantID sharedDomain.ID) (int64, error)
}

// RenterAccountFilters provides query filtering parameters for the renter account list (P10b).
// All fields are optional — nil/zero values are excluded from the WHERE clause.
// Applied filters are AND-ed together.
//
// Note: category, entry_type, and source_type are entry-level concepts that do not map
// to account lists. They are silently ignored when received on this endpoint (no 400).
type RenterAccountFilters struct {
	// Status filters by financial.renter_accounts.status (exact match).
	// Allow-list: current, in_arrears, settling, awaiting_payment, awaiting_refund,
	// in_collections, settled, written_off.
	Status *RenterAccountStatus `json:"status,omitempty"`

	// PropertyID filters by financial.renter_accounts.property_id (exact UUID match).
	PropertyID *sharedDomain.ID `json:"property_id,omitempty"`

	// PropertyCode filters by a case-insensitive partial match (ILIKE '%code%') against
	// property.properties.property_code, joined via renter_accounts.property_id.
	PropertyCode *string `json:"property_code,omitempty"`

	// RenterCode filters by a case-insensitive partial match (ILIKE '%code%') against
	// rental.renters.renter_code, joined via renter_accounts.renter_id.
	RenterCode *string `json:"renter_code,omitempty"`

	// Q is a free-text search applied case-insensitively (ILIKE) against
	// renter_name and renter_email columns on renter_accounts. Max 200 chars.
	Q *string `json:"q,omitempty"`

	// DateFrom / DateTo filter accounts whose updated_at falls in the range (inclusive).
	// updated_at is used as a proxy for last activity: it changes on every balance update.
	DateFrom *time.Time `json:"date_from,omitempty"`
	DateTo   *time.Time `json:"date_to,omitempty"`

	// AmountMin / AmountMax filter by abs((balance->>'amount')::numeric) (minor units, inclusive).
	AmountMin *int64 `json:"amount_min,omitempty"`
	AmountMax *int64 `json:"amount_max,omitempty"`

	// RenterID is used internally (not exposed as a query param); kept for backward compat.
	RenterID *sharedDomain.ID `json:"renter_id,omitempty"`
}

// OwnerAccountFilters provides query filtering parameters for the owner account list (P10b).
// All fields are optional — nil/zero values are excluded from the WHERE clause.
// Applied filters are AND-ed together.
//
// Note: category, entry_type, source_type, and renter_code are entry-level or
// renter-specific concepts. They are silently ignored when received on this endpoint (no 400).
type OwnerAccountFilters struct {
	// Status filters by financial.owner_accounts.status (exact match).
	// Allow-list: active, pending_payout, payout_processing, overpaid, suspended, closed.
	Status *OwnerAccountStatus `json:"status,omitempty"`

	// PropertyID is not directly on owner_accounts but is accepted for API uniformity.
	// When set, the repository filters via an EXISTS subquery on renter_accounts.property_id
	// whose owner_id matches the owner account.
	PropertyID *sharedDomain.ID `json:"property_id,omitempty"`

	// PropertyCode filters by a case-insensitive partial match (ILIKE '%code%') against
	// property.properties.property_code, via the owner_id → properties.owner_id join.
	PropertyCode *string `json:"property_code,omitempty"`

	// Q is a free-text search applied case-insensitively (ILIKE) against
	// owner_name and owner_email columns on owner_accounts. Max 200 chars.
	Q *string `json:"q,omitempty"`

	// DateFrom / DateTo filter accounts whose updated_at falls in the range (inclusive).
	// updated_at is used as a proxy for last activity: it changes on every balance update.
	DateFrom *time.Time `json:"date_from,omitempty"`
	DateTo   *time.Time `json:"date_to,omitempty"`

	// AmountMin / AmountMax filter by abs((balance->>'amount')::numeric) (minor units, inclusive).
	AmountMin *int64 `json:"amount_min,omitempty"`
	AmountMax *int64 `json:"amount_max,omitempty"`
}

// OwnerAccountRepository defines the data access contract for owner accounts.
type OwnerAccountRepository interface {
	// CRUD
	Create(ctx context.Context, account *OwnerAccount) error
	GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*OwnerAccount, error)
	GetByOwnerID(ctx context.Context, ownerID, tenantID sharedDomain.ID) (*OwnerAccount, error)
	GetActiveByOwner(ctx context.Context, ownerID, tenantID sharedDomain.ID) (*OwnerAccount, error)
	Update(ctx context.Context, account *OwnerAccount) error

	// Queries
	FindAll(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*OwnerAccount, int64, error)
	FindByStatus(ctx context.Context, status OwnerAccountStatus, tenantID sharedDomain.ID, limit, offset int) ([]*OwnerAccount, int64, error)
	FindPendingPayout(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*OwnerAccount, int64, error)

	// FindFiltered returns owner accounts matching the provided filters (P10b).
	// All filter fields are optional — nil/zero values are excluded from the WHERE clause.
	FindFiltered(ctx context.Context, tenantID sharedDomain.ID, filters OwnerAccountFilters, limit, offset int) ([]*OwnerAccount, int64, error)

	// Aggregations
	GetTotalOwed(ctx context.Context, tenantID sharedDomain.ID) (sharedDomain.Money, error)
	CountByStatus(ctx context.Context, tenantID sharedDomain.ID) (map[OwnerAccountStatus]int64, error)
	CountAll(ctx context.Context, tenantID sharedDomain.ID) (int64, error)
}

// AgencyAccountRepository defines the data access contract for the agency account.
type AgencyAccountRepository interface {
	// CRUD
	Create(ctx context.Context, account *AgencyAccount) error
	GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*AgencyAccount, error)
	GetByTenantID(ctx context.Context, tenantID sharedDomain.ID) (*AgencyAccount, error)
	Update(ctx context.Context, account *AgencyAccount) error

	// GetOrCreate finds the commission_revenue agency account for a tenant, or
	// creates one if none exists.  Callers that need the cash account should use
	// FindByTenantAndKind instead.
	GetOrCreate(ctx context.Context, tenantID, createdBy sharedDomain.ID, currency string) (*AgencyAccount, error)

	// FindByTenantAndKind returns the agency account for the given tenant and kind.
	// Returns a NotFoundError when no matching row exists.
	FindByTenantAndKind(ctx context.Context, tenantID sharedDomain.ID, kind AgencyAccountKind) (*AgencyAccount, error)
}

// LedgerEntryFilters holds optional filter parameters for ListEntries queries.
// All fields are optional — zero/nil values are excluded from the WHERE clause.
// Applied filters are AND-ed together.
type LedgerEntryFilters struct {
	// DateFrom filters entries where occurred_at >= DateFrom (inclusive).
	DateFrom *time.Time `json:"date_from,omitempty"`
	// DateTo filters entries where occurred_at <= DateTo (inclusive).
	DateTo *time.Time `json:"date_to,omitempty"`
	// PropertyID filters entries by property_id (exact UUID match).
	PropertyID *sharedDomain.ID `json:"property_id,omitempty"`
	// PropertyCode filters by a case-insensitive partial match (ILIKE '%code%') against
	// property.properties.property_code. Requires a JOIN on property_id.
	PropertyCode *string `json:"property_code,omitempty"`
	// RenterCode filters by a case-insensitive partial match against
	// rental.renters.renter_code via the lease→renter chain.
	// On the agency endpoint this is silently ignored (no renter scope).
	RenterCode *string `json:"renter_code,omitempty"`
	// Category filters by the movement-category column (e.g. "rent_collection",
	// "owner_period_payout", "vendor_payment"). This is the P10 rename of the old
	// EntryType field which held category-meaning values.
	Category string `json:"category,omitempty"`
	// EntryType filters by the true LedgerEntry.EntryType column
	// (charge | payment | credit | debit | refund | write_off).
	// This is the NEW field introduced in P10; it maps to the entry_type DB column.
	EntryType string `json:"entry_type,omitempty"`
	// SourceType filters entries by source_type column.
	// Allow-list: import_job | expense | rent_payment | manual | system.
	SourceType string `json:"source_type,omitempty"`
	// SourceID filters by source_id (exact UUID match).
	SourceID *sharedDomain.ID `json:"source_id,omitempty"`
	// CounterpartyAccountID filters by the counterparty_account_id UUID.
	CounterpartyAccountID *sharedDomain.ID `json:"counterparty_account_id,omitempty"`
	// CounterpartyOwnerID is a convenience filter for the renter-ledger endpoint:
	// it resolves to a WHERE counterparty_account_id IN (SELECT id FROM
	// financial.owner_accounts WHERE owner_id = ? AND tenant_id = ?).
	// Proposal §5.3 — defensive; allows "View owner side" deep-links from renter rows.
	CounterpartyOwnerID *sharedDomain.ID `json:"counterparty_owner_id,omitempty"`
	// Q is a free-text search applied case-insensitively (ILIKE) against
	// description, notes, and metadata::text. Max 200 chars.
	Q *string `json:"q,omitempty"`
	// AmountMin / AmountMax filter on abs(amount->>'amount')::numeric (minor units, inclusive).
	AmountMin *int64 `json:"amount_min,omitempty"`
	AmountMax *int64 `json:"amount_max,omitempty"`
	// Status filters by the account status. Per-tab allow-lists are validated in the handler.
	// Requires a JOIN on the appropriate account table (renter_accounts / owner_accounts).
	Status *string `json:"status,omitempty"`

	// --- Legacy compatibility (deprecated) ---
	// Source was the old field for source_type. Kept so existing callers of GetEntriesFiltered
	// that set Source still work. New code should use SourceType.
	Source string `json:"source,omitempty"`
	// Counterparty was the old free-form counterparty_account_type string filter.
	Counterparty string `json:"counterparty,omitempty"`
}

// LedgerRepository defines the data access contract for ledger entries.
// Shared across all account types.
type LedgerRepository interface {
	// Write
	PostEntry(ctx context.Context, entry *LedgerEntry) error
	PostEntries(ctx context.Context, entries []*LedgerEntry) error // Atomic batch for double-entry

	// Read by account
	GetEntries(ctx context.Context, accountID, tenantID sharedDomain.ID, limit, offset int) ([]*LedgerEntry, int64, error)
	GetEntriesByDateRange(ctx context.Context, accountID, tenantID sharedDomain.ID, from, to time.Time, limit, offset int) ([]*LedgerEntry, int64, error)
	GetEntriesByProperty(ctx context.Context, accountID, propertyID, tenantID sharedDomain.ID, from, to time.Time, limit, offset int) ([]*LedgerEntry, int64, error)
	GetEntriesByCategory(ctx context.Context, accountID, tenantID sharedDomain.ID, category string, limit, offset int) ([]*LedgerEntry, int64, error)

	// GetEntriesFiltered returns paginated ledger entries for an account with optional
	// multi-dimensional filtering. Empty/nil filter fields are ignored (unfiltered query).
	// All provided filters are AND-ed together.
	GetEntriesFiltered(ctx context.Context, accountID, tenantID sharedDomain.ID, filters LedgerEntryFilters, limit, offset int) ([]*LedgerEntry, int64, error)

	// Read by transaction (for reconciliation — retrieves all sides of a double-entry)
	GetEntriesByTransactionID(ctx context.Context, transactionID, tenantID sharedDomain.ID) ([]*LedgerEntry, error)

	// Idempotency — check if an entry already exists for a given source
	ExistsBySource(ctx context.Context, sourceType string, sourceID, tenantID sharedDomain.ID) (bool, error)

	// Reconciliation
	GetUnbalancedTransactions(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]UnbalancedTransaction, int64, error)

	// Latest balance
	GetLatestEntry(ctx context.Context, accountID, tenantID sharedDomain.ID) (*LedgerEntry, error)

	// SumOwnerExpensesByPeriod returns the absolute total of expense-related debit
	// entries posted against an owner account during the given period.
	//
	// It sums ledger_entries WHERE account_type='owner' AND account_id=ownerAccountID
	// AND source_type IN ('expense_accrual','expense_void') AND occurred_at BETWEEN
	// periodStart AND periodEnd. Void entries (positive) naturally cancel accrual
	// entries (negative) so voided expenses net to zero automatically.
	//
	// The returned Money is always non-negative (magnitude only). Currency is derived
	// from the entries; defaults to "XOF" if no entries exist.
	//
	// NOTE: This query covers only expenses posted through the Phase 2 ledger path.
	// Legacy owner expenses that were never accrued to financial.ledger_entries
	// (i.e. rows in owner.owner_expenses that pre-date Phase 2 and whose bearer_id
	// was nil) are NOT included. On the dev DB this is a non-issue because
	// owner.owner_expenses was empty at Phase 1 completion.
	SumOwnerExpensesByPeriod(ctx context.Context, ownerAccountID, tenantID sharedDomain.ID, periodStart, periodEnd time.Time) (sharedDomain.Money, error)
}

// HistoricalCommissionRateRepository defines the data access contract for
// historical commission rate records used by CommissionLookupService (P6a)
// and populated by OwnerDisbursementImportProcessor (P6b).
type HistoricalCommissionRateRepository interface {
	// FindRateAt returns the HistoricalCommissionRate whose period covers asOf
	// for the given owner and tenant. When multiple rows overlap (should not
	// happen in practice), the row with the most recent period_start wins.
	// Returns (nil, nil) when no matching row exists.
	FindRateAt(ctx context.Context, ownerID sharedDomain.ID, asOf time.Time, tenantID sharedDomain.ID) (*HistoricalCommissionRate, error)

	// Create persists a new HistoricalCommissionRate row. Used by
	// OwnerDisbursementImportProcessor (P6b) during CSV ingestion.
	Create(ctx context.Context, row *HistoricalCommissionRate) error
}

// UnbalancedTransaction represents a transaction whose entries don't net to zero.
type UnbalancedTransaction struct {
	TransactionID sharedDomain.ID `json:"transaction_id"`
	EntryCount    int             `json:"entry_count"`
	NetAmount     int64           `json:"net_amount"`
}
