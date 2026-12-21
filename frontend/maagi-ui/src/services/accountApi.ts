import { createApiClient, handleApiResponse, buildQueryParams } from './apiClient'
import { getDefaultCurrency } from '@/utils/currency'
import type { AxiosInstance } from 'axios'
import type { ApiResponse } from '@/types/api'
import type {
  RenterAccount,
  OwnerAccount,
  AgencyAccount,
  AgencyStats,
  AgencyPeriodSummary,
  AgencyTrustBreakdown,
  AgencyCashFlow,
  LedgerEntry,
  RenterAccountStatus,
  OwnerAccountStatus,
  AccountListResponse,
  LedgerListResponse,
  RenterAccountStats,
  OwnerAccountStats,
  CreateRenterAccountRequest,
  CreateOwnerAccountRequest,
  PostEntryRequest,
  PostPayoutRequest,
  PostDoubleEntryPaymentRequest,
  DoubleEntryResult,
  InitiateSettlementRequest,
  WriteOffRequest,
  EscalateRequest,
  AccountFilters,
  LedgerFilters,
  FilteredLedgerRequest,
  FilteredLedgerResponse,
  Money,
  BatchLedgerRequest,
  BatchLedgerResponse,
  TransactionLegsData
} from '@/types/account'

// Re-export so consumers of accountApi can use without touching types directly
export type { FilteredLedgerRequest, FilteredLedgerResponse }

// Map snake_case API response to camelCase RenterAccount
function mapRenterAccount(raw: any): RenterAccount {
  return {
    id: raw.id,
    tenantId: raw.tenant_id || raw.tenantId,
    renterId: raw.renter_id || raw.renterId,
    renterName: raw.renter_name || raw.renterName || '',
    renterSalutation: raw.renter_salutation || raw.renterSalutation || undefined,
    renterEmail: raw.renter_email || raw.renterEmail || '',
    renterPhone: raw.renter_phone || raw.renterPhone || '',
    leaseId: raw.lease_id || raw.leaseId,
    propertyId: raw.property_id || raw.propertyId,
    unitId: raw.unit_id || raw.unitId,
    ownerId: raw.owner_id || raw.ownerId,
    status: raw.status,
    balance: raw.balance || { amount: 0, currency: getDefaultCurrency() },
    currency: raw.currency || getDefaultCurrency(),
    securityDepositHeld: raw.security_deposit_held || raw.securityDepositHeld || { amount: 0, currency: getDefaultCurrency() },
    settlementDueDate: raw.settlement_due_date || raw.settlementDueDate,
    settlementInvoiceId: raw.settlement_invoice_id || raw.settlementInvoiceId,
    openedAt: raw.opened_at || raw.openedAt || raw.created_at || raw.createdAt,
    closedAt: raw.closed_at || raw.closedAt,
    notes: raw.notes,
    createdAt: raw.created_at || raw.createdAt,
    updatedAt: raw.updated_at || raw.updatedAt,
    version: raw.version || 0,
  }
}

// Map snake_case API response to camelCase OwnerAccount
function mapOwnerAccount(raw: any): OwnerAccount {
  return {
    id: raw.id,
    tenantId: raw.tenant_id || raw.tenantId,
    ownerId: raw.owner_id || raw.ownerId,
    ownerName: raw.owner_name || raw.ownerName || '',
    ownerSalutation: raw.owner_salutation || raw.ownerSalutation || undefined,
    lifecycle: raw.lifecycle,
    ownerEmail: raw.owner_email || raw.ownerEmail || '',
    ownerPhone: raw.owner_phone || raw.ownerPhone || '',
    status: raw.status,
    balance: raw.balance || { amount: 0, currency: getDefaultCurrency() },
    currency: raw.currency || getDefaultCurrency(),
    commissionType: raw.commission_type || raw.commissionType,
    commissionRate: raw.commission_rate ?? raw.commissionRate ?? 0,
    paymentScheduleId: raw.payment_schedule_id || raw.paymentScheduleId,
    primaryBankAccountId: raw.primary_bank_account_id || raw.primaryBankAccountId,
    taxManagement: raw.tax_management || raw.taxManagement,
    lastStatementId: raw.last_statement_id || raw.lastStatementId,
    lastPayoutDate: raw.last_payout_date || raw.lastPayoutDate,
    openedAt: raw.opened_at || raw.openedAt || raw.created_at || raw.createdAt,
    closedAt: raw.closed_at || raw.closedAt,
    notes: raw.notes,
    createdAt: raw.created_at || raw.createdAt,
    updatedAt: raw.updated_at || raw.updatedAt,
    version: raw.version || 0,
  }
}

// Map snake_case API response to camelCase AgencyAccount
type RawMoney = { amount: number; currency: string } | undefined
type RawCashFlowLine = { category?: string; amount?: RawMoney }
type RawCashFlow = Record<'opening_cash' | 'money_in' | 'money_out' | 'closing_cash', RawMoney> & {
  in_lines?: RawCashFlowLine[] | null
  out_lines?: RawCashFlowLine[] | null
}

function mapTrustBreakdown(raw: Record<string, RawMoney>): AgencyTrustBreakdown {
  const zero = () => ({ amount: 0, currency: getDefaultCurrency() })
  return {
    collected: raw.collected || zero(),
    paidToOwners: raw.paid_to_owners || zero(),
    otherPaidOut: raw.other_paid_out || zero(),
    ownersInCredit: raw.owners_in_credit || zero(),
    ownersOwing: raw.owners_owing || zero(),
    agencyEarnings: raw.agency_earnings || zero(),
    renterCredit: raw.renter_credit || zero(),
    depositsHeld: raw.deposits_held || zero(),
    otherHeld: raw.other_held || zero(),
    ownerOpeningBalances: raw.owner_opening_balances || zero(),
    lentToOwners: raw.lent_to_owners || zero(),
    underReview: raw.under_review || zero(),
    unexplained: raw.unexplained || zero()
  }
}

function mapCashFlow(raw: RawCashFlow): AgencyCashFlow {
  const zero = () => ({ amount: 0, currency: getDefaultCurrency() })
  const lines = (l?: RawCashFlowLine[] | null) =>
    (l ?? []).map((x) => ({ category: x.category ?? '', amount: x.amount || zero() }))
  return {
    openingCash: raw.opening_cash || zero(),
    moneyIn: raw.money_in || zero(),
    moneyOut: raw.money_out || zero(),
    closingCash: raw.closing_cash || zero(),
    inLines: lines(raw.in_lines),
    outLines: lines(raw.out_lines)
  }
}

function mapAgencyAccount(raw: any): AgencyAccount {
  return {
    id: raw.id,
    tenantId: raw.tenant_id || raw.tenantId,
    name: raw.name || 'Agency Account',
    status: raw.status,
    balance: raw.balance || { amount: 0, currency: getDefaultCurrency() },
    currency: raw.currency || getDefaultCurrency(),
    fiscalYearStart: raw.fiscal_year_start ?? raw.fiscalYearStart ?? 1,
    openedAt: raw.opened_at || raw.openedAt || raw.created_at || raw.createdAt,
    closedAt: raw.closed_at || raw.closedAt,
    notes: raw.notes,
    createdAt: raw.created_at || raw.createdAt,
    updatedAt: raw.updated_at || raw.updatedAt,
    version: raw.version || 0,
  }
}

// Map snake_case API response to camelCase LedgerEntry
function mapLedgerEntry(raw: any): LedgerEntry {
  return {
    id: raw.id,
    tenantId: raw.tenant_id || raw.tenantId,
    accountId: raw.account_id || raw.accountId,
    accountType: raw.account_type || raw.accountType,
    entryType: raw.entry_type || raw.entryType,
    category: raw.category,
    description: raw.description,
    amount: raw.amount || { amount: 0, currency: getDefaultCurrency() },
    balance: raw.balance || { amount: 0, currency: getDefaultCurrency() },
    counterpartyAccountId: raw.counterparty_account_id || raw.counterpartyAccountId,
    counterpartyAccountType: raw.counterparty_account_type || raw.counterpartyAccountType,
    sourceType: raw.source_type || raw.sourceType,
    sourceId: raw.source_id || raw.sourceId,
    transactionId: raw.transaction_id || raw.transactionId,
    propertyId: raw.property_id || raw.propertyId,
    occurredAt: raw.occurred_at || raw.occurredAt,
    postedAt: raw.posted_at || raw.postedAt,
    postedBy: raw.posted_by || raw.postedBy,
    notes: raw.notes,
    metadata: raw.metadata,
    createdAt: raw.created_at || raw.createdAt,
  }
}

class AccountApiService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({ timeout: 15000 })
  }

  // ============================================================
  // Renter Account Endpoints
  // ============================================================

  async createRenterAccount(data: CreateRenterAccountRequest): Promise<RenterAccount> {
    const payload = {
      renter_id: data.renterId,
      lease_id: data.leaseId,
      property_id: data.propertyId,
      owner_id: data.ownerId,
      unit_id: data.unitId,
      security_deposit: data.securityDeposit,
      currency: data.currency,
      renter_name: data.renterName,
      renter_email: data.renterEmail,
      renter_phone: data.renterPhone
    }
    const response = await this.client.post<ApiResponse<any>>('/accounts/renters', payload)
    return mapRenterAccount(handleApiResponse(response))
  }

  async getRenterAccount(id: string): Promise<RenterAccount> {
    const response = await this.client.get<ApiResponse<any>>(`/accounts/renters/${id}`)
    const raw = handleApiResponse(response)
    // Handler returns { account: {...} } wrapper
    return mapRenterAccount(raw.account || raw)
  }

  async listRenterAccounts(filters?: AccountFilters): Promise<AccountListResponse<RenterAccount>> {
    // P10b: forward all new filter dimensions as snake_case query params.
    // category, entry_type, source_type are NOT forwarded (entry-level concepts
    // silently ignored by the backend account-list endpoint anyway).
    const params = buildQueryParams({
      status: filters?.status,
      property_id: filters?.propertyId,
      property_code: filters?.propertyCode,
      renter_code: filters?.renterCode,
      q: filters?.q,
      date_from: filters?.dateFrom,
      date_to: filters?.dateTo,
      amount_min: filters?.amountMin,
      amount_max: filters?.amountMax,
      page: filters?.page,
      page_size: filters?.pageSize
    })
    const response = await this.client.get<ApiResponse<any>>(`/accounts/renters?${params}`)
    const data = handleApiResponse(response)
    return {
      accounts: (data.items || data.accounts || []).map(mapRenterAccount),
      totalCount: data.total || data.total_count || 0,
      page: data.page || 1,
      pageSize: data.page_size || 20,
      totalPages: data.total_pages || 0
    }
  }

  async getRenterAccountStats(): Promise<RenterAccountStats> {
    const response = await this.client.get<ApiResponse<any>>('/accounts/renters/stats')
    const data = handleApiResponse(response)
    const countsByStatus = data.counts_by_status || {}
    const totalFromCounts = Object.values(countsByStatus).reduce((sum: number, n: any) => sum + (n as number), 0)
    return {
      countsByStatus,
      totalCount: data.total_count || totalFromCounts,
      totalOutstanding: data.total_outstanding || { amount: 0, currency: getDefaultCurrency() }
    }
  }

  async initiateSettlement(accountId: string, data: InitiateSettlementRequest): Promise<RenterAccount> {
    try {
      const payload = { action: 'initiate-settlement', settlement_due_date: data.settlementDueDate }
      const response = await this.client.patch<ApiResponse<any>>(
        `/accounts/renters/${accountId}`,
        payload
      )
      return mapRenterAccount(handleApiResponse(response))
    } catch (error: any) {
      console.warn('Initiate settlement failed:', error.message)
      throw error
    }
  }

  async completeSettlement(accountId: string): Promise<RenterAccount> {
    try {
      const response = await this.client.patch<ApiResponse<any>>(
        `/accounts/renters/${accountId}`,
        { action: 'complete-settlement' }
      )
      return mapRenterAccount(handleApiResponse(response))
    } catch (error: any) {
      console.warn('Complete settlement failed:', error.message)
      throw error
    }
  }

  async writeOffAccount(accountId: string, data: WriteOffRequest): Promise<RenterAccount> {
    try {
      const response = await this.client.patch<ApiResponse<any>>(
        `/accounts/renters/${accountId}`,
        { action: 'write-off', ...data }
      )
      return mapRenterAccount(handleApiResponse(response))
    } catch (error: any) {
      console.warn('Write off failed:', error.message)
      throw error
    }
  }

  async escalateToCollections(accountId: string, data: EscalateRequest): Promise<RenterAccount> {
    try {
      const response = await this.client.patch<ApiResponse<any>>(
        `/accounts/renters/${accountId}`,
        { action: 'escalate', ...data }
      )
      return mapRenterAccount(handleApiResponse(response))
    } catch (error: any) {
      console.warn('Escalate failed:', error.message)
      throw error
    }
  }

  // ============================================================
  // Renter Ledger Endpoints
  // ============================================================

  async postChargeToRenter(accountId: string, data: PostEntryRequest): Promise<LedgerEntry> {
    try {
      const payload = {
        amount: data.amount,
        currency: data.currency,
        category: data.category,
        description: data.description,
        occurred_at: data.occurredAt,
        source_type: data.sourceType,
        source_id: data.sourceId,
        property_id: data.propertyId,
        notes: data.notes
      }
      const response = await this.client.post<ApiResponse<LedgerEntry>>(
        `/accounts/renters/${accountId}/ledger/charges`,
        payload
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Post charge failed:', error.message)
      throw error
    }
  }

  async postPaymentToRenter(accountId: string, data: PostEntryRequest): Promise<LedgerEntry> {
    try {
      const payload = {
        amount: data.amount,
        currency: data.currency,
        category: data.category,
        description: data.description,
        occurred_at: data.occurredAt,
        source_type: data.sourceType,
        source_id: data.sourceId,
        property_id: data.propertyId,
        notes: data.notes
      }
      const response = await this.client.post<ApiResponse<LedgerEntry>>(
        `/accounts/renters/${accountId}/ledger/payments`,
        payload
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Post payment failed:', error.message)
      throw error
    }
  }

  async getRenterLedger(accountId: string, filters?: LedgerFilters): Promise<LedgerListResponse> {
    const params = buildQueryParams({
      page: filters?.page,
      page_size: filters?.pageSize,
      // Date range — prefer new names; fall back to legacy names for backward compat
      date_from: filters?.dateFrom || filters?.fromDate,
      date_to: filters?.dateTo || filters?.toDate,
      // P10 new filter dimensions
      property_id: filters?.propertyId,
      property_code: filters?.propertyCode,
      renter_code: filters?.renterCode,
      status: filters?.status,
      counterparty_account_id: filters?.counterpartyAccountId,
      // P4: counterparty_owner_id resolves to the owner's account on the renter ledger
      counterparty_owner_id: filters?.counterpartyOwnerId,
      category: filters?.category,
      entry_type: filters?.entryType,
      source_type: filters?.sourceType,
      source_id: filters?.sourceId,
      q: filters?.q,
      amount_min: filters?.amountMin,
      amount_max: filters?.amountMax,
    })
    const response = await this.client.get<ApiResponse<any>>(
      `/accounts/renters/${accountId}/ledger?${params}`
    )
    const data = handleApiResponse(response)
    return {
      entries: (data.entries || []).map(mapLedgerEntry),
      totalCount: data.total_count || 0,
      page: data.page || 1,
      pageSize: data.page_size || 20,
      totalPages: data.total_pages || 0,
      creditBalance: data.credit_balance || undefined,
      creditEntries: (data.credit_entries || []).map((e: {
        id: string
        amount?: Money
        reason?: string
        source_payment_id?: string
        created_at: string
      }) => ({
        id: e.id,
        amount: e.amount || { amount: 0, currency: getDefaultCurrency() },
        reason: e.reason || undefined,
        sourcePaymentId: e.source_payment_id || undefined,
        createdAt: e.created_at,
      })),
    }
  }

  // ============================================================
  // Owner Account Endpoints
  // ============================================================

  async createOwnerAccount(data: CreateOwnerAccountRequest): Promise<OwnerAccount> {
    const payload = {
      owner_id: data.ownerId,
      currency: data.currency,
      commission_type: data.commissionType,
      commission_rate: data.commissionRate,
      owner_name: data.ownerName,
      owner_email: data.ownerEmail,
      owner_phone: data.ownerPhone
    }
    const response = await this.client.post<ApiResponse<any>>('/accounts/owners', payload)
    return mapOwnerAccount(handleApiResponse(response))
  }

  async getOwnerAccount(id: string): Promise<OwnerAccount> {
    const response = await this.client.get<ApiResponse<any>>(`/accounts/owners/${id}`)
    const raw = handleApiResponse(response)
    // Handler returns { account: {...} } wrapper
    return mapOwnerAccount(raw.account || raw)
  }

  async listOwnerAccounts(filters?: AccountFilters): Promise<AccountListResponse<OwnerAccount>> {
    // P10b: forward all applicable new filter dimensions as snake_case query params.
    // renter_code is intentionally omitted (owner endpoint silently ignores it, but we
    // keep the boundary clean by not forwarding a renter-specific param to owner calls).
    const params = buildQueryParams({
      status: filters?.status,
      property_id: filters?.propertyId,
      property_code: filters?.propertyCode,
      q: filters?.q,
      date_from: filters?.dateFrom,
      date_to: filters?.dateTo,
      amount_min: filters?.amountMin,
      amount_max: filters?.amountMax,
      page: filters?.page,
      page_size: filters?.pageSize
    })
    const response = await this.client.get<ApiResponse<any>>(`/accounts/owners?${params}`)
    const data = handleApiResponse(response)
    return {
      accounts: (data.items || data.accounts || []).map(mapOwnerAccount),
      totalCount: data.total || data.total_count || 0,
      page: data.page || 1,
      pageSize: data.page_size || 20,
      totalPages: data.total_pages || 0
    }
  }

  async getOwnerAccountStats(): Promise<OwnerAccountStats> {
    const response = await this.client.get<ApiResponse<any>>('/accounts/owners/stats')
    const data = handleApiResponse(response)
    const countsByStatus = data.counts_by_status || {}
    const totalFromCounts = Object.values(countsByStatus).reduce((sum: number, n: any) => sum + (n as number), 0)
    return {
      countsByStatus,
      totalCount: data.total_count || totalFromCounts,
      totalOwed: data.total_owed || { amount: 0, currency: getDefaultCurrency() }
    }
  }

  async listPendingPayout(filters?: AccountFilters): Promise<AccountListResponse<OwnerAccount>> {
    const params = buildQueryParams({
      page: filters?.page,
      page_size: filters?.pageSize
    })
    const response = await this.client.get<ApiResponse<any>>(`/accounts/owners/pending-payout?${params}`)
    const data = handleApiResponse(response)
    return {
      accounts: (data.items || data.accounts || []).map(mapOwnerAccount),
      totalCount: data.total || data.total_count || 0,
      page: data.page || 1,
      pageSize: data.page_size || 20,
      totalPages: data.total_pages || 0
    }
  }

  async getOwnerLedger(accountId: string, filters?: LedgerFilters): Promise<LedgerListResponse> {
    const params = buildQueryParams({
      page: filters?.page,
      page_size: filters?.pageSize,
      date_from: filters?.dateFrom || filters?.fromDate,
      date_to: filters?.dateTo || filters?.toDate,
      property_id: filters?.propertyId,
      property_code: filters?.propertyCode,
      renter_code: filters?.renterCode,
      status: filters?.status,
      counterparty_account_id: filters?.counterpartyAccountId,
      category: filters?.category,
      entry_type: filters?.entryType,
      source_type: filters?.sourceType,
      source_id: filters?.sourceId,
      q: filters?.q,
      amount_min: filters?.amountMin,
      amount_max: filters?.amountMax,
    })
    const response = await this.client.get<ApiResponse<any>>(
      `/accounts/owners/${accountId}/ledger?${params}`
    )
    const data = handleApiResponse(response)
    return {
      entries: (data.entries || []).map(mapLedgerEntry),
      totalCount: data.total_count || 0,
      page: data.page || 1,
      pageSize: data.page_size || 20,
      totalPages: data.total_pages || 0
    }
  }

  // ============================================================
  // Owner Ledger POST Endpoints
  // ============================================================

  async postOwnerCredit(accountId: string, data: PostEntryRequest): Promise<LedgerEntry> {
    try {
      const payload = {
        amount: data.amount,
        currency: data.currency,
        category: data.category,
        description: data.description,
        occurred_at: data.occurredAt,
        source_type: data.sourceType,
        source_id: data.sourceId,
        property_id: data.propertyId,
        notes: data.notes
      }
      const response = await this.client.post<ApiResponse<LedgerEntry>>(
        `/accounts/owners/${accountId}/ledger/credits`,
        payload
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Post owner credit failed:', error.message)
      throw error
    }
  }

  async postOwnerDebit(accountId: string, data: PostEntryRequest): Promise<LedgerEntry> {
    try {
      const payload = {
        amount: data.amount,
        currency: data.currency,
        category: data.category,
        description: data.description,
        occurred_at: data.occurredAt,
        source_type: data.sourceType,
        source_id: data.sourceId,
        property_id: data.propertyId,
        notes: data.notes
      }
      const response = await this.client.post<ApiResponse<LedgerEntry>>(
        `/accounts/owners/${accountId}/ledger/debits`,
        payload
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Post owner debit failed:', error.message)
      throw error
    }
  }

  async postOwnerPayout(accountId: string, data: PostPayoutRequest): Promise<any> {
    try {
      const payload = {
        amount: data.amount,
        currency: data.currency,
        payout_reference: data.payoutReference,
        statement_id: data.statementId,
        notes: data.notes
      }
      const response = await this.client.post<ApiResponse<any>>(
        `/accounts/owners/${accountId}/ledger/payouts`,
        payload
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Post owner payout failed:', error.message)
      throw error
    }
  }

  async postDoubleEntryPayment(renterAccountId: string, data: PostDoubleEntryPaymentRequest): Promise<DoubleEntryResult> {
    try {
      const payload = {
        amount: data.amount,
        currency: data.currency,
        description: data.description,
        owner_account_id: data.ownerAccountId,
        commission_rate: data.commissionRate,
        property_id: data.propertyId,
        engagement_id: data.engagementId,
        source_type: data.sourceType,
        source_id: data.sourceId,
        occurred_at: data.occurredAt
      }
      const response = await this.client.post<ApiResponse<any>>(
        `/accounts/renters/${renterAccountId}/ledger/double-entry-payment`,
        payload
      )
      const raw = handleApiResponse(response)
      return {
        renterEntry: raw.renter_entry || raw.renterEntry,
        ownerEntry: raw.owner_entry || raw.ownerEntry,
        transactionId: raw.transaction_id || raw.transactionId,
        commissionAmount: raw.commission_amount ?? raw.commissionAmount ?? 0,
        ownerAmount: raw.owner_amount ?? raw.ownerAmount ?? 0
      }
    } catch (error: any) {
      console.warn('Post double-entry payment failed:', error.message)
      throw error
    }
  }

  // ============================================================
  // Batch Ledger Endpoints
  // ============================================================

  async postBatchRenterEntries(data: BatchLedgerRequest): Promise<BatchLedgerResponse> {
    const payload = {
      entry_type: data.entryType,
      entries: data.entries.map((e) => ({
        account_id: e.accountId,
        amount: e.amount,
        currency: e.currency,
        category: e.category,
        description: e.description,
        occurred_at: e.occurredAt,
        property_id: e.propertyId,
        notes: e.notes
      }))
    }
    const response = await this.client.post<ApiResponse<any>>(
      '/accounts/renters/ledger/batch',
      payload
    )
    const raw = handleApiResponse(response)
    return {
      totalCount: raw.total_count ?? raw.totalCount ?? 0,
      successCount: raw.success_count ?? raw.successCount ?? 0,
      failureCount: raw.failure_count ?? raw.failureCount ?? 0,
      totalAmount: raw.total_amount ?? raw.totalAmount ?? { amount: 0, currency: getDefaultCurrency() },
      results: (raw.results || []).map((r: any) => ({
        accountId: r.account_id ?? r.accountId,
        success: r.success,
        entryId: r.entry_id ?? r.entryId,
        error: r.error
      }))
    }
  }

  async postBatchOwnerEntries(data: BatchLedgerRequest): Promise<BatchLedgerResponse> {
    const payload = {
      entry_type: data.entryType,
      entries: data.entries.map((e) => ({
        account_id: e.accountId,
        amount: e.amount,
        currency: e.currency,
        category: e.category,
        description: e.description,
        occurred_at: e.occurredAt,
        property_id: e.propertyId,
        notes: e.notes
      }))
    }
    const response = await this.client.post<ApiResponse<any>>(
      '/accounts/owners/ledger/batch',
      payload
    )
    const raw = handleApiResponse(response)
    return {
      totalCount: raw.total_count ?? raw.totalCount ?? 0,
      successCount: raw.success_count ?? raw.successCount ?? 0,
      failureCount: raw.failure_count ?? raw.failureCount ?? 0,
      totalAmount: raw.total_amount ?? raw.totalAmount ?? { amount: 0, currency: getDefaultCurrency() },
      results: (raw.results || []).map((r: any) => ({
        accountId: r.account_id ?? r.accountId,
        success: r.success,
        entryId: r.entry_id ?? r.entryId,
        error: r.error
      }))
    }
  }

  // ============================================================
  // P7 — Filtered Ledger Endpoint
  // ============================================================

  async getAccountLedgerFiltered(
    accountId: string,
    accountType: 'renter' | 'owner',
    filters: FilteredLedgerRequest
  ): Promise<FilteredLedgerResponse> {
    const params = buildQueryParams({
      date_from: filters.date_from,
      date_to: filters.date_to,
      property_id: filters.property_id,
      entry_type: filters.entry_type,
      source: filters.source,
      counterparty: filters.counterparty,
      page: filters.page,
      page_size: filters.page_size
    })
    const segment = accountType === 'renter' ? 'renters' : 'owners'
    const response = await this.client.get<ApiResponse<any>>(
      `/accounts/${segment}/${accountId}/ledger/filtered?${params}`
    )
    const data = handleApiResponse(response)
    return {
      entries: (data.entries || []).map(mapLedgerEntry),
      total_count: data.total_count ?? 0,
      page: data.page ?? 1,
      page_size: data.page_size ?? 20,
      total_pages: data.total_pages ?? 0
    }
  }

  // ============================================================
  // Agency Account Endpoints
  // ============================================================

  async getAgencyAccount(): Promise<AgencyAccount> {
    try {
      const response = await this.client.get<ApiResponse<any>>('/accounts/agency')
      const raw = handleApiResponse(response)
      return mapAgencyAccount(raw.account || raw)
    } catch (error: any) {
      console.warn('Get agency account failed:', error.message)
      throw error
    }
  }

  async getAgencyLedgerEntries(filters?: LedgerFilters): Promise<LedgerListResponse> {
    try {
      const params = buildQueryParams({
        page: filters?.page,
        page_size: filters?.pageSize,
        date_from: filters?.dateFrom || filters?.fromDate,
        date_to: filters?.dateTo || filters?.toDate,
        property_id: filters?.propertyId,
        property_code: filters?.propertyCode,
        // renter_code: NOT forwarded for agency tab (silently ignored by backend anyway)
        counterparty_account_id: filters?.counterpartyAccountId,
        category: filters?.category,
        entry_type: filters?.entryType,
        source_type: filters?.sourceType,
        source_id: filters?.sourceId,
        q: filters?.q,
        amount_min: filters?.amountMin,
        amount_max: filters?.amountMax,
      })
      const response = await this.client.get<ApiResponse<any>>(`/accounts/agency/ledger?${params}`)
      const data = handleApiResponse(response)
      return {
        entries: (data.entries || []).map(mapLedgerEntry),
        totalCount: data.total || data.total_count || 0,
        page: data.page || 1,
        pageSize: data.limit || data.page_size || 20,
        totalPages: data.total_pages || 0
      }
    } catch (error: any) {
      console.warn('Get agency ledger failed:', error.message)
      throw error
    }
  }

  async getAgencyStats(): Promise<AgencyStats> {
    try {
      const response = await this.client.get<ApiResponse<any>>('/accounts/agency/stats')
      const data = handleApiResponse(response)
      return {
        account: data.account ? mapAgencyAccount(data.account) : undefined,
        netBalance: data.net_balance || data.netBalance || { amount: 0, currency: getDefaultCurrency() },
        mtdIncome: data.mtd_income || data.mtdIncome || { amount: 0, currency: getDefaultCurrency() },
        mtdExpenses: data.mtd_expenses || data.mtdExpenses || { amount: 0, currency: getDefaultCurrency() },
        trustCash: data.trust_cash || data.trustCash || { amount: 0, currency: getDefaultCurrency() },
        trustBreakdown: data.trust_breakdown ? mapTrustBreakdown(data.trust_breakdown) : undefined
      }
    } catch (error: any) {
      console.warn('Get agency stats failed:', error.message)
      return {
        netBalance: { amount: 0, currency: getDefaultCurrency() },
        mtdIncome: { amount: 0, currency: getDefaultCurrency() },
        mtdExpenses: { amount: 0, currency: getDefaultCurrency() },
        trustCash: { amount: 0, currency: getDefaultCurrency() }
      }
    }
  }

  async postAgencyIncome(data: PostEntryRequest): Promise<LedgerEntry> {
    try {
      const payload = {
        amount: data.amount,
        currency: data.currency,
        category: data.category,
        description: data.description,
        occurred_at: data.occurredAt,
        property_id: data.propertyId,
        notes: data.notes
      }
      const response = await this.client.post<ApiResponse<LedgerEntry>>(
        '/accounts/agency/ledger/income',
        payload
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Post agency income failed:', error.message)
      throw error
    }
  }

  async postAgencyExpense(data: PostEntryRequest): Promise<LedgerEntry> {
    try {
      const payload = {
        amount: data.amount,
        currency: data.currency,
        category: data.category,
        description: data.description,
        occurred_at: data.occurredAt,
        property_id: data.propertyId,
        notes: data.notes
      }
      const response = await this.client.post<ApiResponse<LedgerEntry>>(
        '/accounts/agency/ledger/expense',
        payload
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Post agency expense failed:', error.message)
      throw error
    }
  }

  // ============================================================
  // P2 — Agency Period Summary
  // GET /api/v1/accounts/agency/period-summary
  // ============================================================

  // ============================================================
  // P5 — Transaction Legs Modal
  // GET /api/v1/transactions/{id}/legs
  // ============================================================

  async getTransactionLegs(transactionId: string): Promise<TransactionLegsData> {
    const response = await this.client.get<ApiResponse<any>>(
      `/transactions/${transactionId}/legs`
    )
    const raw = handleApiResponse(response)
    return {
      transactionId: raw.transaction_id || transactionId,
      legs: (raw.legs || []).map((l: any) => ({
        id: l.id,
        legIndex: l.leg_index ?? null,
        accountType: l.account_type,
        entryType: l.entry_type,
        amount: l.amount || { amount: 0, currency: getDefaultCurrency() },
        description: l.description,
        occurredAt: l.occurred_at,
        metadata: l.metadata
      })),
      totalCount: raw.total_count || 0
    }
  }

  async getAgencyPeriodSummary(dateFrom?: string, dateTo?: string): Promise<AgencyPeriodSummary> {
    try {
      const params = buildQueryParams({
        date_from: dateFrom,
        date_to: dateTo
      })
      const response = await this.client.get<ApiResponse<any>>(
        `/accounts/agency/period-summary?${params}`
      )
      const raw = handleApiResponse(response)
      return {
        commissionEarned: raw.commission_earned || { amount: 0, currency: getDefaultCurrency() },
        feesEarned: raw.fees_earned || { amount: 0, currency: getDefaultCurrency() },
        operatingOutflow: raw.operating_outflow || { amount: 0, currency: getDefaultCurrency() },
        netPosition: raw.net_position || { amount: 0, currency: getDefaultCurrency() },
        periodStart: raw.period_start || '',
        periodEnd: raw.period_end || '',
        cashFlow: raw.cash_flow ? mapCashFlow(raw.cash_flow) : undefined
      }
    } catch (error: any) {
      console.warn('Get agency period summary failed:', error.message)
      return {
        commissionEarned: { amount: 0, currency: getDefaultCurrency() },
        feesEarned: { amount: 0, currency: getDefaultCurrency() },
        operatingOutflow: { amount: 0, currency: getDefaultCurrency() },
        netPosition: { amount: 0, currency: getDefaultCurrency() },
        periodStart: '',
        periodEnd: ''
      }
    }
  }

}

export const accountApi = new AccountApiService()
