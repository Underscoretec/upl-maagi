import { defineStore } from 'pinia'
import { ref, computed, readonly } from 'vue'
import {
  accountApi,
} from '@/services/accountApi'
import type {
  RenterAccount,
  OwnerAccount,
  LedgerEntry,
  RenterAccountStats,
  OwnerAccountStats,
  AgencyAccount,
  AgencyStats,
  PostAgencyIncomeRequest,
  PostAgencyExpenseRequest,
} from '@/types/account'

export const useAccountStore = defineStore('account', () => {
  // --- Renter accounts ---
  const renterAccounts = ref<RenterAccount[]>([])
  const renterTotalCount = ref(0)
  const renterPage = ref(1)
  const renterPageSize = ref(10)
  const renterTotalPages = ref(0)
  const renterStats = ref<RenterAccountStats | null>(null)
  const renterStatusFilter = ref<string>('')
  const renterPropertyId = ref<string>('')

  // --- Owner accounts ---
  const ownerAccounts = ref<OwnerAccount[]>([])
  const ownerTotalCount = ref(0)
  const ownerPage = ref(1)
  const ownerPageSize = ref(10)
  const ownerTotalPages = ref(0)
  const ownerStats = ref<OwnerAccountStats | null>(null)
  const ownerStatusFilter = ref<string>('')

  // --- Agency account (one per tenant) ---
  const agencyAccount = ref<AgencyAccount | null>(null)
  const agencyStats = ref<AgencyStats | null>(null)
  const agencyLedgerEntries = ref<LedgerEntry[]>([])
  const agencyLedgerPage = ref(1)
  const agencyLedgerPageSize = ref(20)
  const agencyLedgerTotal = ref(0)
  const agencyLedgerFromDate = ref<string>('')
  const agencyLedgerToDate = ref<string>('')
  const isLoadingAgency = ref(false)
  const isLoadingAgencyLedger = ref(false)

  // --- Current account (detail) ---
  const currentRenterAccount = ref<RenterAccount | null>(null)
  const currentOwnerAccount = ref<OwnerAccount | null>(null)

  // --- Ledger ---
  const ledgerEntries = ref<LedgerEntry[]>([])
  const ledgerTotalCount = ref(0)
  const ledgerPage = ref(1)
  const ledgerPageSize = ref(20)
  const ledgerTotalPages = ref(0)
  const ledgerFromDate = ref<string>('')
  const ledgerToDate = ref<string>('')

  // --- Loading & error ---
  const isLoadingRenters = ref(false)
  const isLoadingOwners = ref(false)
  const isLoadingDetail = ref(false)
  const isLoadingLedger = ref(false)
  const isLoadingStats = ref(false)
  const lastError = ref<string | null>(null)

  // --- Getters ---
  const currentAccount = computed(() => currentRenterAccount.value ?? currentOwnerAccount.value)

  // --- Actions: Renter list & stats ---
  async function fetchRenterAccounts() {
    isLoadingRenters.value = true
    lastError.value = null
    try {
      const res = await accountApi.listRenterAccounts({
        page: renterPage.value,
        page_size: renterPageSize.value,
        ...(renterStatusFilter.value ? { status: renterStatusFilter.value } : {}),
        ...(renterPropertyId.value ? { property_id: renterPropertyId.value } : {}),
      })
      renterAccounts.value = res.accounts ?? []
      renterTotalCount.value = res.total_count ?? 0
      renterPage.value = res.page ?? 1
      renterTotalPages.value = res.total_pages ?? 1
    } catch (e: unknown) {
      renterAccounts.value = []
      lastError.value = e instanceof Error ? e.message : String(e)
    } finally {
      isLoadingRenters.value = false
    }
  }

  async function fetchRenterStats() {
    isLoadingStats.value = true
    lastError.value = null
    try {
      renterStats.value = await accountApi.getRenterAccountStats()
    } catch (e: unknown) {
      renterStats.value = null
      lastError.value = e instanceof Error ? e.message : String(e)
    } finally {
      isLoadingStats.value = false
    }
  }

  // --- Actions: Owner list & stats ---
  async function fetchOwnerAccounts() {
    isLoadingOwners.value = true
    lastError.value = null
    try {
      const res = await accountApi.listOwnerAccounts({
        page: ownerPage.value,
        page_size: ownerPageSize.value,
        ...(ownerStatusFilter.value ? { status: ownerStatusFilter.value } : {}),
      })
      ownerAccounts.value = res.accounts ?? []
      ownerTotalCount.value = res.total_count ?? 0
      ownerPage.value = res.page ?? 1
      ownerTotalPages.value = res.total_pages ?? 1
    } catch (e: unknown) {
      ownerAccounts.value = []
      lastError.value = e instanceof Error ? e.message : String(e)
    } finally {
      isLoadingOwners.value = false
    }
  }

  async function fetchOwnerStats() {
    isLoadingStats.value = true
    lastError.value = null
    try {
      ownerStats.value = await accountApi.getOwnerAccountStats()
    } catch (e: unknown) {
      ownerStats.value = null
      lastError.value = e instanceof Error ? e.message : String(e)
    } finally {
      isLoadingStats.value = false
    }
  }

  // --- Actions: Agency ---
  async function fetchAgencyAccount() {
    isLoadingAgency.value = true
    lastError.value = null
    try {
      agencyAccount.value = await accountApi.getAgencyAccount()
      return agencyAccount.value
    } catch (e: unknown) {
      agencyAccount.value = null
      lastError.value = e instanceof Error ? e.message : String(e)
      throw e
    } finally {
      isLoadingAgency.value = false
    }
  }

  async function fetchAgencyStats() {
    lastError.value = null
    try {
      agencyStats.value = await accountApi.getAgencyStats()
      return agencyStats.value
    } catch (e: unknown) {
      agencyStats.value = null
      lastError.value = e instanceof Error ? e.message : String(e)
      throw e
    }
  }

  async function fetchAgencyLedger() {
    isLoadingAgencyLedger.value = true
    lastError.value = null
    try {
      const res = await accountApi.getAgencyLedger({
        page: agencyLedgerPage.value,
        page_size: agencyLedgerPageSize.value,
        ...(agencyLedgerFromDate.value ? { from_date: agencyLedgerFromDate.value } : {}),
        ...(agencyLedgerToDate.value ? { to_date: agencyLedgerToDate.value } : {}),
      })
      agencyLedgerEntries.value = res.entries ?? []
      agencyLedgerTotal.value = res.total ?? 0
      agencyLedgerPage.value = res.page ?? 1
    } catch (e: unknown) {
      agencyLedgerEntries.value = []
      lastError.value = e instanceof Error ? e.message : String(e)
    } finally {
      isLoadingAgencyLedger.value = false
    }
  }

  async function postAgencyIncome(body: PostAgencyIncomeRequest) {
    lastError.value = null
    const entry = await accountApi.postAgencyIncome(body)
    await Promise.all([fetchAgencyAccount(), fetchAgencyStats(), fetchAgencyLedger()])
    return entry
  }

  async function postAgencyExpense(body: PostAgencyExpenseRequest) {
    lastError.value = null
    const entry = await accountApi.postAgencyExpense(body)
    await Promise.all([fetchAgencyAccount(), fetchAgencyStats(), fetchAgencyLedger()])
    return entry
  }

  function setAgencyLedgerPage(p: number) {
    agencyLedgerPage.value = p
  }

  function setAgencyLedgerDateRange(from: string, to: string) {
    agencyLedgerFromDate.value = from
    agencyLedgerToDate.value = to
    agencyLedgerPage.value = 1
  }

  // --- Actions: Detail ---
  async function fetchRenterAccount(id: string) {
    isLoadingDetail.value = true
    lastError.value = null
    currentOwnerAccount.value = null
    try {
      currentRenterAccount.value = await accountApi.getRenterAccount(id)
      return currentRenterAccount.value
    } catch (e: unknown) {
      currentRenterAccount.value = null
      lastError.value = e instanceof Error ? e.message : String(e)
      throw e
    } finally {
      isLoadingDetail.value = false
    }
  }

  async function fetchOwnerAccount(id: string) {
    isLoadingDetail.value = true
    lastError.value = null
    currentRenterAccount.value = null
    try {
      currentOwnerAccount.value = await accountApi.getOwnerAccount(id)
      return currentOwnerAccount.value
    } catch (e: unknown) {
      currentOwnerAccount.value = null
      lastError.value = e instanceof Error ? e.message : String(e)
      throw e
    } finally {
      isLoadingDetail.value = false
    }
  }

  function clearCurrentAccount() {
    currentRenterAccount.value = null
    currentOwnerAccount.value = null
    ledgerEntries.value = []
    ledgerTotalCount.value = 0
    ledgerPage.value = 1
    ledgerTotalPages.value = 0
  }

  // --- Actions: Ledger ---
  async function fetchLedger(accountType: 'renter' | 'owner', accountId: string) {
    isLoadingLedger.value = true
    lastError.value = null
    try {
      const res =
        accountType === 'renter'
          ? await accountApi.getRenterLedger(accountId, {
              page: ledgerPage.value,
              page_size: ledgerPageSize.value,
              ...(ledgerFromDate.value ? { from_date: ledgerFromDate.value } : {}),
              ...(ledgerToDate.value ? { to_date: ledgerToDate.value } : {}),
            })
          : await accountApi.getOwnerLedger(accountId, {
              page: ledgerPage.value,
              page_size: ledgerPageSize.value,
            })
      ledgerEntries.value = res.entries ?? []
      ledgerTotalCount.value = res.total_count ?? 0
      ledgerPage.value = res.page ?? 1
      ledgerTotalPages.value = res.total_pages ?? 1
    } catch (e: unknown) {
      ledgerEntries.value = []
      lastError.value = e instanceof Error ? e.message : String(e)
    } finally {
      isLoadingLedger.value = false
    }
  }

  // --- Settlement / write-off / escalate (renter) ---
  async function initiateSettlement(accountId: string, settlementDueDate: string) {
    lastError.value = null
    const updated = await accountApi.initiateRenterSettlement(accountId, {
      settlement_due_date: settlementDueDate,
    })
    currentRenterAccount.value = updated
    return updated
  }

  async function completeSettlement(accountId: string) {
    lastError.value = null
    const updated = await accountApi.completeRenterSettlement(accountId)
    currentRenterAccount.value = updated
    return updated
  }

  async function writeOffAccount(accountId: string, reason: string) {
    lastError.value = null
    const updated = await accountApi.writeOffRenterAccount(accountId, { reason })
    currentRenterAccount.value = updated
    return updated
  }

  async function escalateAccount(accountId: string, reason: string) {
    lastError.value = null
    const updated = await accountApi.escalateRenterAccount(accountId, { reason })
    currentRenterAccount.value = updated
    return updated
  }

  // --- Pagination setters ---
  function setRenterPage(p: number) {
    renterPage.value = p
  }

  function setOwnerPage(p: number) {
    ownerPage.value = p
  }

  function setLedgerPage(p: number) {
    ledgerPage.value = p
  }

  function setRenterStatusFilter(status: string) {
    renterStatusFilter.value = status
    renterPage.value = 1
  }

  function setOwnerStatusFilter(status: string) {
    ownerStatusFilter.value = status
    ownerPage.value = 1
  }

  function setRenterPropertyFilter(propertyId: string) {
    renterPropertyId.value = propertyId
    renterPage.value = 1
  }

  function setLedgerDateRange(from: string, to: string) {
    ledgerFromDate.value = from
    ledgerToDate.value = to
  }

  return {
    renterAccounts: readonly(renterAccounts),
    renterTotalCount: readonly(renterTotalCount),
    renterPage: readonly(renterPage),
    renterPageSize: readonly(renterPageSize),
    renterTotalPages: readonly(renterTotalPages),
    renterStats: readonly(renterStats),
    renterStatusFilter: readonly(renterStatusFilter),
    renterPropertyId: readonly(renterPropertyId),
    agencyAccount: readonly(agencyAccount),
    agencyStats: readonly(agencyStats),
    agencyLedgerEntries: readonly(agencyLedgerEntries),
    agencyLedgerPage: readonly(agencyLedgerPage),
    agencyLedgerPageSize: readonly(agencyLedgerPageSize),
    agencyLedgerTotal: readonly(agencyLedgerTotal),
    agencyLedgerFromDate: readonly(agencyLedgerFromDate),
    agencyLedgerToDate: readonly(agencyLedgerToDate),
    isLoadingAgency: readonly(isLoadingAgency),
    isLoadingAgencyLedger: readonly(isLoadingAgencyLedger),
    ownerAccounts: readonly(ownerAccounts),
    ownerTotalCount: readonly(ownerTotalCount),
    ownerPage: readonly(ownerPage),
    ownerPageSize: readonly(ownerPageSize),
    ownerTotalPages: readonly(ownerTotalPages),
    ownerStats: readonly(ownerStats),
    ownerStatusFilter: readonly(ownerStatusFilter),
    ledgerFromDate: readonly(ledgerFromDate),
    ledgerToDate: readonly(ledgerToDate),
    currentRenterAccount: readonly(currentRenterAccount),
    currentOwnerAccount: readonly(currentOwnerAccount),
    currentAccount,
    ledgerEntries: readonly(ledgerEntries),
    ledgerTotalCount: readonly(ledgerTotalCount),
    ledgerPage: readonly(ledgerPage),
    ledgerPageSize: readonly(ledgerPageSize),
    ledgerTotalPages: readonly(ledgerTotalPages),
    isLoadingRenters: readonly(isLoadingRenters),
    isLoadingOwners: readonly(isLoadingOwners),
    isLoadingDetail: readonly(isLoadingDetail),
    isLoadingLedger: readonly(isLoadingLedger),
    isLoadingStats: readonly(isLoadingStats),
    lastError: readonly(lastError),

    fetchRenterAccounts,
    fetchRenterStats,
    fetchOwnerAccounts,
    fetchOwnerStats,
    fetchRenterAccount,
    fetchOwnerAccount,
    clearCurrentAccount,
    fetchLedger,
    initiateSettlement,
    completeSettlement,
    writeOffAccount,
    escalateAccount,
    setRenterPage,
    setOwnerPage,
    setLedgerPage,
    setRenterStatusFilter,
    setOwnerStatusFilter,
    setRenterPropertyFilter,
    setLedgerDateRange,
    fetchAgencyAccount,
    fetchAgencyStats,
    fetchAgencyLedger,
    postAgencyIncome,
    postAgencyExpense,
    setAgencyLedgerPage,
    setAgencyLedgerDateRange,
  }
})
