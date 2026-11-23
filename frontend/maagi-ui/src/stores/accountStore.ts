import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { accountApi } from '@/services/accountApi'
import { getDefaultCurrency } from '@/utils/currency'
import type {
  RenterAccount,
  OwnerAccount,
  AgencyAccount,
  AgencyStats,
  AgencyPeriodSummary,
  LedgerEntry,
  RenterAccountStatus,
  OwnerAccountStatus,
  RenterAccountStats,
  OwnerAccountStats,
  AccountFilters,
  LedgerFilters,
  CreateRenterAccountRequest,
  CreateOwnerAccountRequest,
  PostEntryRequest,
  PostPayoutRequest,
  PostDoubleEntryPaymentRequest,
  DoubleEntryResult,
  InitiateSettlementRequest,
  WriteOffRequest,
  EscalateRequest
} from '@/types/account'

export const useAccountStore = defineStore('account', () => {
  // ==========================================================================
  // State
  // ==========================================================================

  // Renter accounts
  const renterAccounts = ref<RenterAccount[]>([])
  const currentRenterAccount = ref<RenterAccount | null>(null)
  const renterStats = ref<RenterAccountStats | null>(null)

  // Owner accounts
  const ownerAccounts = ref<OwnerAccount[]>([])
  const currentOwnerAccount = ref<OwnerAccount | null>(null)
  const ownerStats = ref<OwnerAccountStats | null>(null)
  const pendingPayoutAccounts = ref<OwnerAccount[]>([])

  // Ledger entries
  const ledgerEntries = ref<LedgerEntry[]>([])

  // Loading states
  const isLoading = ref(false)
  const isLoadingStats = ref(false)
  const isLoadingLedger = ref(false)
  const isCreating = ref(false)
  const isUpdating = ref(false)

  // Pagination
  const pagination = ref({
    page: 1,
    pageSize: 20,
    totalItems: 0,
    totalPages: 0
  })

  const ledgerPagination = ref({
    page: 1,
    pageSize: 20,
    totalItems: 0,
    totalPages: 0
  })

  // Agency account
  const agencyStats = ref<AgencyStats | null>(null)
  const agencyLedgerEntries = ref<LedgerEntry[]>([])
  const isLoadingAgency = ref(false)

  // P2 — Agency period summary (three-card header on the agency tab)
  const agencyPeriodSummary = ref<AgencyPeriodSummary | null>(null)
  const isLoadingAgencyPeriodSummary = ref(false)

  // Active tab (renter vs owner vs agency)
  const activeTab = ref<'renter' | 'owner' | 'agency'>('renter')

  // Filters
  const filters = ref<AccountFilters>({})

  // P10 — unified ledger filters (all three tabs share this shape)
  const ledgerFilters = ref<LedgerFilters>({})

  // Count of applied (non-empty) ledger filters for the badge
  const appliedFilterCount = computed(() => {
    const f = ledgerFilters.value
    let count = 0
    if (f.dateFrom || f.dateTo) count++
    if (f.propertyCode || f.propertyId) count++
    if (f.renterCode) count++
    if (f.status) count++
    if (f.category) count++
    if (f.entryType) count++
    if (f.sourceType) count++
    if (f.q) count++
    if (f.amountMin != null || f.amountMax != null) count++
    if (f.counterpartyAccountId) count++
    if (f.sourceId) count++
    return count
  })

  // Error state
  const error = ref<string | null>(null)

  // ==========================================================================
  // Getters
  // ==========================================================================

  const hasRenterAccounts = computed(() => renterAccounts.value.length > 0)
  const hasOwnerAccounts = computed(() => ownerAccounts.value.length > 0)

  const renterAccountsInArrears = computed(() =>
    renterAccounts.value.filter(a => a.status === 'in_arrears')
  )

  const activeOwnerAccounts = computed(() =>
    ownerAccounts.value.filter(a => a.status === 'active')
  )

  const totalRenterOutstanding = computed(() =>
    renterStats.value?.totalOutstanding || { amount: 0, currency: getDefaultCurrency() }
  )

  const totalOwnerOwed = computed(() =>
    ownerStats.value?.totalOwed || { amount: 0, currency: getDefaultCurrency() }
  )

  // ==========================================================================
  // Renter Account Actions
  // ==========================================================================

  async function fetchRenterAccounts(newFilters?: Partial<AccountFilters>) {
    isLoading.value = true
    error.value = null

    try {
      if (newFilters) {
        filters.value = { ...filters.value, ...newFilters }
      }

      const response = await accountApi.listRenterAccounts({
        ...filters.value,
        page: pagination.value.page,
        pageSize: pagination.value.pageSize
      })

      renterAccounts.value = response.accounts
      pagination.value = {
        ...pagination.value,
        totalItems: response.totalCount,
        totalPages: response.totalPages
      }

      return response
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch renter accounts'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  async function fetchRenterAccount(id: string) {
    isLoading.value = true
    error.value = null

    try {
      const account = await accountApi.getRenterAccount(id)
      currentRenterAccount.value = account
      return account
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch renter account'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  async function createRenterAccount(data: CreateRenterAccountRequest) {
    isCreating.value = true
    error.value = null

    try {
      const account = await accountApi.createRenterAccount(data)
      renterAccounts.value.unshift(account)
      return account
    } catch (err: any) {
      error.value = err.message || 'Failed to create renter account'
      throw err
    } finally {
      isCreating.value = false
    }
  }

  async function fetchRenterStats() {
    isLoadingStats.value = true
    error.value = null

    try {
      const stats = await accountApi.getRenterAccountStats()
      renterStats.value = stats
      return stats
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch renter stats'
      throw err
    } finally {
      isLoadingStats.value = false
    }
  }

  async function initiateSettlement(accountId: string, data: InitiateSettlementRequest) {
    isUpdating.value = true
    error.value = null

    try {
      const account = await accountApi.initiateSettlement(accountId, data)
      updateAccountInList(renterAccounts.value, account)
      if (currentRenterAccount.value?.id === accountId) {
        currentRenterAccount.value = account
      }
      return account
    } catch (err: any) {
      error.value = err.message || 'Failed to initiate settlement'
      throw err
    } finally {
      isUpdating.value = false
    }
  }

  async function completeSettlement(accountId: string) {
    isUpdating.value = true
    error.value = null

    try {
      const account = await accountApi.completeSettlement(accountId)
      updateAccountInList(renterAccounts.value, account)
      if (currentRenterAccount.value?.id === accountId) {
        currentRenterAccount.value = account
      }
      return account
    } catch (err: any) {
      error.value = err.message || 'Failed to complete settlement'
      throw err
    } finally {
      isUpdating.value = false
    }
  }

  async function writeOffAccount(accountId: string, data: WriteOffRequest) {
    isUpdating.value = true
    error.value = null

    try {
      const account = await accountApi.writeOffAccount(accountId, data)
      updateAccountInList(renterAccounts.value, account)
      if (currentRenterAccount.value?.id === accountId) {
        currentRenterAccount.value = account
      }
      return account
    } catch (err: any) {
      error.value = err.message || 'Failed to write off account'
      throw err
    } finally {
      isUpdating.value = false
    }
  }

  async function escalateToCollections(accountId: string, data: EscalateRequest) {
    isUpdating.value = true
    error.value = null

    try {
      const account = await accountApi.escalateToCollections(accountId, data)
      updateAccountInList(renterAccounts.value, account)
      if (currentRenterAccount.value?.id === accountId) {
        currentRenterAccount.value = account
      }
      return account
    } catch (err: any) {
      error.value = err.message || 'Failed to escalate account'
      throw err
    } finally {
      isUpdating.value = false
    }
  }

  // ==========================================================================
  // Owner Account Actions
  // ==========================================================================

  async function fetchOwnerAccounts(newFilters?: Partial<AccountFilters>) {
    isLoading.value = true
    error.value = null

    try {
      if (newFilters) {
        filters.value = { ...filters.value, ...newFilters }
      }

      const response = await accountApi.listOwnerAccounts({
        ...filters.value,
        page: pagination.value.page,
        pageSize: pagination.value.pageSize
      })

      ownerAccounts.value = response.accounts
      pagination.value = {
        ...pagination.value,
        totalItems: response.totalCount,
        totalPages: response.totalPages
      }

      return response
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch owner accounts'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  async function fetchOwnerAccount(id: string) {
    isLoading.value = true
    error.value = null

    try {
      const account = await accountApi.getOwnerAccount(id)
      currentOwnerAccount.value = account
      return account
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch owner account'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  async function createOwnerAccount(data: CreateOwnerAccountRequest) {
    isCreating.value = true
    error.value = null

    try {
      const account = await accountApi.createOwnerAccount(data)
      ownerAccounts.value.unshift(account)
      return account
    } catch (err: any) {
      error.value = err.message || 'Failed to create owner account'
      throw err
    } finally {
      isCreating.value = false
    }
  }

  async function fetchOwnerStats() {
    isLoadingStats.value = true
    error.value = null

    try {
      const stats = await accountApi.getOwnerAccountStats()
      ownerStats.value = stats
      return stats
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch owner stats'
      throw err
    } finally {
      isLoadingStats.value = false
    }
  }

  async function fetchPendingPayout() {
    isLoading.value = true
    error.value = null

    try {
      const response = await accountApi.listPendingPayout()
      pendingPayoutAccounts.value = response.accounts
      return response
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch pending payouts'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  // ==========================================================================
  // Agency Account Actions
  // ==========================================================================

  async function fetchAgencyStats() {
    isLoadingAgency.value = true
    error.value = null

    try {
      const stats = await accountApi.getAgencyStats()
      agencyStats.value = stats
      return stats
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch agency stats'
      throw err
    } finally {
      isLoadingAgency.value = false
    }
  }

  // P2 — Fetch agency period summary (three cards above the ledger table).
  async function fetchAgencyPeriodSummary(dateFrom?: string, dateTo?: string) {
    isLoadingAgencyPeriodSummary.value = true
    error.value = null

    try {
      const summary = await accountApi.getAgencyPeriodSummary(dateFrom, dateTo)
      agencyPeriodSummary.value = summary
      return summary
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch agency period summary'
      throw err
    } finally {
      isLoadingAgencyPeriodSummary.value = false
    }
  }

  async function fetchAgencyLedgerEntries(ledgerFilters?: LedgerFilters) {
    isLoadingLedger.value = true
    error.value = null

    try {
      const effectiveFilters = {
        ...ledgerFilters,
        page: ledgerPagination.value.page,
        pageSize: ledgerPagination.value.pageSize
      }

      const response = await accountApi.getAgencyLedgerEntries(effectiveFilters)
      agencyLedgerEntries.value = response.entries
      ledgerPagination.value = {
        ...ledgerPagination.value,
        totalItems: response.totalCount,
        totalPages: response.totalPages
      }

      return response
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch agency ledger'
      throw err
    } finally {
      isLoadingLedger.value = false
    }
  }

  async function postAgencyIncome(data: PostEntryRequest) {
    isCreating.value = true
    error.value = null

    try {
      const entry = await accountApi.postAgencyIncome(data)
      agencyLedgerEntries.value.unshift(entry)
      // Refresh stats to update balances
      await fetchAgencyStats()
      return entry
    } catch (err: any) {
      error.value = err.message || 'Failed to post agency income'
      throw err
    } finally {
      isCreating.value = false
    }
  }

  async function postAgencyExpense(data: PostEntryRequest) {
    isCreating.value = true
    error.value = null

    try {
      const entry = await accountApi.postAgencyExpense(data)
      agencyLedgerEntries.value.unshift(entry)
      // Refresh stats to update balances
      await fetchAgencyStats()
      return entry
    } catch (err: any) {
      error.value = err.message || 'Failed to post agency expense'
      throw err
    } finally {
      isCreating.value = false
    }
  }

  // ==========================================================================
  // Ledger Actions
  // ==========================================================================

  async function fetchLedger(accountId: string, accountType: 'renter' | 'owner', ledgerFilters?: LedgerFilters) {
    isLoadingLedger.value = true
    error.value = null

    try {
      const effectiveFilters = {
        ...ledgerFilters,
        page: ledgerPagination.value.page,
        pageSize: ledgerPagination.value.pageSize
      }

      const response = accountType === 'renter'
        ? await accountApi.getRenterLedger(accountId, effectiveFilters)
        : await accountApi.getOwnerLedger(accountId, effectiveFilters)

      ledgerEntries.value = response.entries
      ledgerPagination.value = {
        ...ledgerPagination.value,
        totalItems: response.totalCount,
        totalPages: response.totalPages
      }

      return response
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch ledger'
      throw err
    } finally {
      isLoadingLedger.value = false
    }
  }

  async function postCharge(accountId: string, data: PostEntryRequest) {
    isCreating.value = true
    error.value = null

    try {
      const entry = await accountApi.postChargeToRenter(accountId, data)
      ledgerEntries.value.unshift(entry)
      return entry
    } catch (err: any) {
      error.value = err.message || 'Failed to post charge'
      throw err
    } finally {
      isCreating.value = false
    }
  }

  async function postPayment(accountId: string, data: PostEntryRequest) {
    isCreating.value = true
    error.value = null

    try {
      const entry = await accountApi.postPaymentToRenter(accountId, data)
      ledgerEntries.value.unshift(entry)
      return entry
    } catch (err: any) {
      error.value = err.message || 'Failed to post payment'
      throw err
    } finally {
      isCreating.value = false
    }
  }

  async function postOwnerCredit(accountId: string, data: PostEntryRequest) {
    isCreating.value = true
    error.value = null

    try {
      const entry = await accountApi.postOwnerCredit(accountId, data)
      ledgerEntries.value.unshift(entry)
      return entry
    } catch (err: any) {
      error.value = err.message || 'Failed to post owner credit'
      throw err
    } finally {
      isCreating.value = false
    }
  }

  async function postOwnerDebit(accountId: string, data: PostEntryRequest) {
    isCreating.value = true
    error.value = null

    try {
      const entry = await accountApi.postOwnerDebit(accountId, data)
      ledgerEntries.value.unshift(entry)
      return entry
    } catch (err: any) {
      error.value = err.message || 'Failed to post owner debit'
      throw err
    } finally {
      isCreating.value = false
    }
  }

  async function postOwnerPayout(accountId: string, data: PostPayoutRequest) {
    isCreating.value = true
    error.value = null

    try {
      const result = await accountApi.postOwnerPayout(accountId, data)
      // Refresh the account to get updated balance
      await fetchOwnerAccount(accountId)
      return result
    } catch (err: any) {
      error.value = err.message || 'Failed to post owner payout'
      throw err
    } finally {
      isCreating.value = false
    }
  }

  async function postDoubleEntryPayment(renterAccountId: string, data: PostDoubleEntryPaymentRequest) {
    isCreating.value = true
    error.value = null

    try {
      const result = await accountApi.postDoubleEntryPayment(renterAccountId, data)
      if (result.renterEntry) {
        ledgerEntries.value.unshift(result.renterEntry)
      }
      return result
    } catch (err: any) {
      error.value = err.message || 'Failed to post double-entry payment'
      throw err
    } finally {
      isCreating.value = false
    }
  }

  // ==========================================================================
  // Pagination & Filter Actions
  // ==========================================================================

  function setPage(page: number) {
    pagination.value.page = page
    if (activeTab.value === 'renter') {
      fetchRenterAccounts()
    } else {
      fetchOwnerAccounts()
    }
  }

  function setPageSize(size: number) {
    pagination.value.pageSize = size
    pagination.value.page = 1
    if (activeTab.value === 'renter') {
      fetchRenterAccounts()
    } else {
      fetchOwnerAccounts()
    }
  }

  function setLedgerPage(page: number) {
    ledgerPagination.value.page = page
    if (activeTab.value === 'agency') {
      fetchAgencyLedgerEntries()
    }
  }

  function setFilters(newFilters: Partial<AccountFilters>) {
    filters.value = { ...filters.value, ...newFilters }
    pagination.value.page = 1
    if (activeTab.value === 'renter') {
      fetchRenterAccounts()
    } else {
      fetchOwnerAccounts()
    }
  }

  function clearFilters() {
    filters.value = {}
    pagination.value.page = 1
    if (activeTab.value === 'renter') {
      fetchRenterAccounts()
    } else {
      fetchOwnerAccounts()
    }
  }

  function setActiveTab(tab: 'renter' | 'owner' | 'agency') {
    // B12 fix: clear the shared ledger filter state on tab switch so that
    // field values entered on one tab (e.g. renterCode on the renter tab)
    // do not leak into the next tab's request. Operators re-apply filters
    // on the new tab — this is the "reset on switch" model.
    if (activeTab.value !== tab) {
      ledgerFilters.value = {}
    }
    activeTab.value = tab
    pagination.value.page = 1
    if (tab === 'renter') {
      fetchRenterAccounts()
      fetchRenterStats()
    } else if (tab === 'owner') {
      fetchOwnerAccounts()
      fetchOwnerStats()
    } else {
      fetchAgencyStats()
      // B12 fix: pass the current ledgerFilters so the agency ledger
      // respects any filters the operator has applied.
      fetchAgencyLedgerEntries(ledgerFilters.value)
    }
  }

  // ==========================================================================
  // Utility
  // ==========================================================================

  function updateAccountInList<T extends { id: string }>(list: T[], updated: T) {
    const index = list.findIndex(a => a.id === updated.id)
    if (index !== -1) {
      list[index] = updated
    }
  }

  function clearCurrentAccount() {
    currentRenterAccount.value = null
    currentOwnerAccount.value = null
    ledgerEntries.value = []
  }

  function clearError() {
    error.value = null
  }

  // P10: set/clear ledger filter state
  function setLedgerFilters(newFilters: LedgerFilters) {
    ledgerFilters.value = { ...newFilters }
  }

  function clearLedgerFilters() {
    ledgerFilters.value = {}
  }

  // P10: seed ledger filters from URL query params (call in onMounted on AccountsListView)
  function applyDeepLinkFilters(routeQuery: Record<string, string | string[]>) {
    const get = (key: string): string | undefined => {
      const v = routeQuery[key]
      return Array.isArray(v) ? v[0] : v
    }
    const getNum = (key: string): number | undefined => {
      const v = get(key)
      if (!v) return undefined
      const n = Number(v)
      return isNaN(n) ? undefined : n
    }

    ledgerFilters.value = {
      page: getNum('page'),
      pageSize: getNum('page_size'),
      dateFrom: get('date_from'),
      dateTo: get('date_to'),
      propertyId: get('property_id'),
      propertyCode: get('property_code'),
      renterCode: get('renter_code'),
      status: get('status'),
      counterpartyAccountId: get('counterparty_account_id'),
      // P4: counterparty_owner_id — resolves to the owner's account on the renter ledger.
      // Set by "View owner side" cross-link on renter rows.
      counterpartyOwnerId: get('counterparty_owner_id'),
      category: get('category'),
      entryType: get('entry_type'),
      sourceType: get('source_type'),
      sourceId: get('source_id'),
      q: get('q'),
      amountMin: getNum('amount_min'),
      amountMax: getNum('amount_max'),
    }
  }

  function reset() {
    renterAccounts.value = []
    ownerAccounts.value = []
    currentRenterAccount.value = null
    currentOwnerAccount.value = null
    renterStats.value = null
    ownerStats.value = null
    pendingPayoutAccounts.value = []
    ledgerEntries.value = []
    agencyStats.value = null
    agencyLedgerEntries.value = []
    error.value = null
    pagination.value = { page: 1, pageSize: 20, totalItems: 0, totalPages: 0 }
    ledgerPagination.value = { page: 1, pageSize: 20, totalItems: 0, totalPages: 0 }
    filters.value = {}
    ledgerFilters.value = {}
    activeTab.value = 'renter'
  }

  // ==========================================================================
  // Return Store
  // ==========================================================================

  return {
    // State
    renterAccounts,
    ownerAccounts,
    currentRenterAccount,
    currentOwnerAccount,
    renterStats,
    ownerStats,
    pendingPayoutAccounts,
    ledgerEntries,
    isLoading,
    isLoadingStats,
    isLoadingLedger,
    isCreating,
    isUpdating,
    pagination,
    ledgerPagination,
    activeTab,
    filters,
    error,

    // Getters
    hasRenterAccounts,
    hasOwnerAccounts,
    renterAccountsInArrears,
    activeOwnerAccounts,
    totalRenterOutstanding,
    totalOwnerOwed,

    // Renter Actions
    fetchRenterAccounts,
    fetchRenterAccount,
    createRenterAccount,
    fetchRenterStats,
    initiateSettlement,
    completeSettlement,
    writeOffAccount,
    escalateToCollections,

    // Owner Actions
    fetchOwnerAccounts,
    fetchOwnerAccount,
    createOwnerAccount,
    fetchOwnerStats,
    fetchPendingPayout,

    // Agency Actions
    agencyStats,
    agencyLedgerEntries,
    isLoadingAgency,
    fetchAgencyStats,
    fetchAgencyLedgerEntries,
    postAgencyIncome,
    postAgencyExpense,

    // P2 — Agency Period Summary
    agencyPeriodSummary,
    isLoadingAgencyPeriodSummary,
    fetchAgencyPeriodSummary,

    // Ledger Actions
    fetchLedger,
    postCharge,
    postPayment,
    postOwnerCredit,
    postOwnerDebit,
    postOwnerPayout,
    postDoubleEntryPayment,

    // Pagination & Filters
    setPage,
    setPageSize,
    setLedgerPage,
    setFilters,
    clearFilters,
    setActiveTab,

    // P10 — Ledger filters
    ledgerFilters,
    appliedFilterCount,
    setLedgerFilters,
    clearLedgerFilters,
    applyDeepLinkFilters,

    // Utility
    clearCurrentAccount,
    clearError,
    reset
  }
})
