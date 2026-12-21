// Account Types for Renter/Owner Account Ledger System

// ============================================================
// Money Value Object
// ============================================================

export interface Money {
  amount: number
  currency: string
}

// ============================================================
// Account Types Enum
// ============================================================

export type AccountType = 'renter' | 'owner' | 'agency'

// ============================================================
// Renter Account
// ============================================================

export type RenterAccountStatus =
  | 'current'
  | 'in_arrears'
  | 'settling'
  | 'awaiting_payment'
  | 'awaiting_refund'
  | 'in_collections'
  | 'settled'
  | 'written_off'

export interface RenterAccount {
  id: string
  tenantId: string
  renterId: string
  renterName?: string
  /** The renter's title code; none for a company. */
  renterSalutation?: string
  renterEmail?: string
  renterPhone?: string
  leaseId: string
  propertyId: string
  unitId?: string
  ownerId: string
  status: RenterAccountStatus
  balance: Money
  currency: string
  securityDepositHeld: Money
  settlementDueDate?: string
  settlementInvoiceId?: string
  openedAt: string
  closedAt?: string
  notes?: string
  createdAt: string
  updatedAt: string
  version: number
}

// ============================================================
// Owner Account
// ============================================================

export type OwnerAccountStatus =
  | 'active'
  | 'pending_payout'
  | 'payout_processing'
  | 'overpaid'
  | 'suspended'
  | 'closed'

// Owner relationship lifecycle (Model B two-axis status model), projected from
// the engagement portfolio. Display labels: draft→Onboarding, dormant→Paused.
export type OwnerLifecycle = 'draft' | 'active' | 'dormant' | 'inactive'

export interface OwnerAccount {
  id: string
  tenantId: string
  ownerId: string
  ownerName?: string
  /** The owner's title code; none for a company. */
  ownerSalutation?: string
  ownerEmail?: string
  ownerPhone?: string
  status: OwnerAccountStatus
  // Relationship lifecycle, projected from the engagement portfolio (Model B
  // two-axis status model): draft/active/dormant/inactive.
  lifecycle?: OwnerLifecycle
  hasNoManagedProperties?: boolean
  balance: Money
  currency: string
  commissionType?: string
  commissionRate: number
  paymentScheduleId?: string
  primaryBankAccountId?: string
  taxManagement?: string
  lastStatementId?: string
  lastPayoutDate?: string
  openedAt: string
  closedAt?: string
  notes?: string
  createdAt: string
  updatedAt: string
  version: number
}

// ============================================================
// Agency Account
// ============================================================

export type AgencyAccountStatus = 'active' | 'suspended' | 'closed'

export interface AgencyAccount {
  id: string
  tenantId: string
  name: string
  status: AgencyAccountStatus
  balance: Money
  currency: string
  fiscalYearStart: number
  openedAt: string
  closedAt?: string
  notes?: string
  createdAt: string
  updatedAt: string
  version: number
}

export interface AgencyStats {
  account?: AgencyAccount
  netBalance: Money
  mtdIncome: Money
  mtdExpenses: Money
  // Trust cash held = client money the agency holds (collections − disbursements).
  // Distinct from netBalance (commission/P&L). A negative value is a
  // data-integrity signal (disbursed more than collected in the recorded data).
  trustCash?: Money
  /** Explains trustCash: where it came from and who it is held for. */
  trustBreakdown?: AgencyTrustBreakdown
}

/**
 * Explains the trust cash held, to date.
 * collected − paidToOwners − otherPaidOut = trust cash, and
 * ownersInCredit + ownersOwing + agencyEarnings + renterCredit + depositsHeld
 *   + otherHeld − ownerOpeningBalances + unexplained = trust cash.
 */
export interface AgencyTrustBreakdown {
  collected: Money
  paidToOwners: Money
  otherPaidOut: Money
  ownersInCredit: Money
  /** Zero or negative. */
  ownersOwing: Money
  agencyEarnings: Money
  renterCredit: Money
  depositsHeld: Money
  otherHeld: Money
  ownerOpeningBalances: Money
  /** Trust cash advanced to owners and not yet recovered. */
  lentToOwners: Money
  /** Cash paid on lines not placed yet (under review). */
  underReview: Money
  unexplained: Money
}

// ============================================================
// P2 — Agency Period Summary
// (GET /api/v1/accounts/agency/period-summary)
// ============================================================

export interface AgencyPeriodSummary {
  commissionEarned: Money
  /** Agency fee revenue (surcharges/fees), distinct from commission. B-collect-2. */
  feesEarned: Money
  operatingOutflow: Money
  netPosition: Money
  periodStart: string
  periodEnd: string
  /** Trust cash movement over the period: opening + in − out = closing. */
  cashFlow?: AgencyCashFlow
}

export interface AgencyCashFlowLine {
  /** Ledger category, e.g. trust_cash_in, owner_period_payout. */
  category: string
  /** Always positive. */
  amount: Money
}

export interface AgencyCashFlow {
  openingCash: Money
  moneyIn: Money
  moneyOut: Money
  closingCash: Money
  inLines: AgencyCashFlowLine[]
  outLines: AgencyCashFlowLine[]
}

// ============================================================
// Ledger Entry
// ============================================================

export type LedgerEntryType =
  | 'charge'
  | 'payment'
  | 'credit'
  | 'debit'
  | 'refund'
  | 'write_off'

export interface LedgerEntry {
  id: string
  tenantId: string
  accountId: string
  accountType: AccountType
  entryType: LedgerEntryType
  category?: string
  description: string
  amount: Money
  balance: Money
  counterpartyAccountId?: string
  counterpartyAccountType?: AccountType
  sourceType?: string
  sourceId?: string
  transactionId: string
  propertyId?: string
  occurredAt: string
  postedAt: string
  postedBy: string
  notes?: string
  // Import-derived context populated by the LedgerProjector.
  // Whitelisted keys: payment_method, period_start, period_end,
  // amount_due, amount_paid.
  metadata?: Record<string, string | number | boolean | null>
  createdAt: string
}

// ============================================================
// Request Types
// ============================================================

export interface CreateRenterAccountRequest {
  renterId: string
  leaseId: string
  propertyId: string
  ownerId: string
  unitId?: string
  securityDeposit: number
  currency?: string
  renterName?: string
  renterEmail?: string
  renterPhone?: string
}

export interface CreateOwnerAccountRequest {
  ownerId: string
  currency?: string
  commissionType?: string
  commissionRate: number
  ownerName?: string
  ownerEmail?: string
  ownerPhone?: string
}

export interface PostEntryRequest {
  amount: number
  currency?: string
  category?: string
  description: string
  occurredAt?: string
  sourceType?: string
  sourceId?: string
  propertyId?: string
  notes?: string
}

export interface PostPayoutRequest {
  amount: number
  currency?: string
  payoutReference?: string
  statementId?: string
  notes?: string
}

export interface PostDoubleEntryPaymentRequest {
  amount: number
  currency?: string
  description: string
  ownerAccountId: string
  commissionRate: number
  propertyId?: string
  engagementId?: string
  sourceType?: string
  sourceId?: string
  occurredAt?: string
}

export interface DoubleEntryResult {
  renterEntry: LedgerEntry
  ownerEntry: LedgerEntry
  transactionId: string
  commissionAmount: number
  ownerAmount: number
}

export interface InitiateSettlementRequest {
  settlementDueDate: string
}

export interface WriteOffRequest {
  reason: string
}

export interface EscalateRequest {
  reason: string
}

// ============================================================
// Response / List Types
// ============================================================

export interface AccountListResponse<T> {
  accounts: T[]
  totalCount: number
  page: number
  pageSize: number
  totalPages: number
}

// A standing-credit movement (overpayment or opening-balance seed) for a renter.
// Shown on the renter Account Ledger so overpayments aren't invisible (the AR legs
// only reflect the amount applied to invoices; the excess lands in credit).
export interface RenterCreditEntry {
  id: string
  amount: Money
  reason?: string
  sourcePaymentId?: string
  createdAt: string
}

export interface LedgerListResponse {
  entries: LedgerEntry[]
  totalCount: number
  page: number
  pageSize: number
  totalPages: number
  // Renter ledger only: standing credit balance + movements (optional).
  creditBalance?: Money
  creditEntries?: RenterCreditEntry[]
}

export interface RenterAccountStats {
  countsByStatus: Record<RenterAccountStatus, number>
  totalCount: number
  totalOutstanding: Money
}

export interface OwnerAccountStats {
  countsByStatus: Record<OwnerAccountStatus, number>
  totalCount: number
  totalOwed: Money
}

// ============================================================
// Batch Ledger Types
// ============================================================

export interface BatchLedgerEntryItem {
  accountId: string
  amount: number
  currency?: string
  category?: string
  description: string
  occurredAt?: string
  propertyId?: string
  notes?: string
}

export interface BatchLedgerRequest {
  entryType: string
  entries: BatchLedgerEntryItem[]
}

export interface BatchEntryResult {
  accountId: string
  success: boolean
  entryId?: string
  error?: string
}

export interface BatchLedgerResponse {
  totalCount: number
  successCount: number
  failureCount: number
  totalAmount: Money
  results: BatchEntryResult[]
}

// ============================================================
// Filter Types
// ============================================================

// P10b — extended account-list filters (renter and owner tabs).
// Mirrors the backend RenterAccountFilters / OwnerAccountFilters structs.
// Fields that are not applicable to a specific tab are silently ignored
// by the backend (category, entry_type, source_type are never forwarded
// from this interface to account-list calls).
export interface AccountFilters {
  // Already supported
  status?: string
  propertyId?: string
  page?: number
  pageSize?: number

  // P10b new dimensions
  // propertyCode: case-insensitive partial match on property.properties.property_code
  propertyCode?: string
  // renterCode: renter tab only — ILIKE on rental.renters.renter_code
  renterCode?: string
  // q: free-text search on name / email fields
  q?: string
  // dateFrom / dateTo: filter by updated_at (last-activity proxy); YYYY-MM-DD or RFC3339
  dateFrom?: string
  dateTo?: string
  // amountMin / amountMax: abs(balance) in minor units (inclusive)
  amountMin?: number
  amountMax?: number
}

// P10 — unified ledger filter type. All fields are optional (mirrors the backend contract).
export interface LedgerFilters {
  page?: number
  pageSize?: number
  // Date range
  dateFrom?: string    // YYYY-MM-DD or RFC3339
  dateTo?: string
  // Legacy date params (kept for backward compat with existing callers)
  fromDate?: string
  toDate?: string
  // Property
  propertyId?: string
  propertyCode?: string
  // Renter (hidden on agency tab)
  renterCode?: string
  // Account status (tab-specific allow-list; absent on agency tab)
  status?: string
  // Counterparty
  counterpartyAccountId?: string
  // P4: counterparty_owner_id — resolves to the owner's account on the renter ledger.
  // Used by "View owner side" cross-link from renter rows.
  counterpartyOwnerId?: string
  // Movement category (P10 rename of old entry_type)
  category?: string
  // True entry type (charge|payment|credit|debit|refund|write_off)
  entryType?: string
  // Source
  sourceType?: string
  sourceId?: string
  // Free-text search
  q?: string
  // Amount range (minor units)
  amountMin?: number
  amountMax?: number
}

// P7 filtered ledger — maps to GET /api/v1/accounts/{id}/ledger/filtered (legacy endpoint)
export type LedgerEntryTypeFilter =
  | 'rent_payment'
  | 'commission'
  | 'payout'
  | 'opening_balance'
  | 'adjustment'

export type LedgerSourceFilter = 'import' | 'manual' | 'system'

export interface FilteredLedgerRequest {
  date_from?: string       // RFC3339 or YYYY-MM-DD
  date_to?: string
  property_id?: string
  entry_type?: LedgerEntryTypeFilter
  source?: LedgerSourceFilter
  counterparty?: string
  page?: number
  page_size?: number
}

export interface FilteredLedgerResponse {
  entries: LedgerEntry[]
  total_count: number
  page: number
  page_size: number
  total_pages: number
}

// ============================================================
// P5 — Transaction Legs Modal
// (GET /api/v1/transactions/{id}/legs)
// ============================================================

export interface TransactionLeg {
  id: string
  legIndex: number | null
  accountType: string
  entryType: string
  amount: Money
  description: string
  occurredAt: string
  metadata?: Record<string, string | number | boolean | null>
}

export interface TransactionLegsData {
  transactionId: string
  legs: TransactionLeg[]
  totalCount: number
}
