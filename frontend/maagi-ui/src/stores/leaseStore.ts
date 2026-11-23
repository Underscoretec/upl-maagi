import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { leaseApi } from '@/services/leaseApi'
import { reportingApi } from '@/services/reportingApi'
import { getDefaultCurrency } from '@/utils/currency'
import type {
  Lease,
  LeaseStatus,
  LeaseFilters,
  LeaseListFilters,
  LeaseStatistics,
  LeaseStatsSummary,
  ExpiringLease,
  CreateLeaseRequest,
  UpdateLeaseRequest,
  LeaseRenewalRequest,
  LeaseTerminationRequest,
  LeasePaginationMeta,
  BulkUpdateStatusResponse
} from '@/types/lease'

export const useLeaseStore = defineStore('lease', () => {
  // ==========================================================================
  // State
  // ==========================================================================

  // Lease list state
  const leases = ref<Lease[]>([])
  const currentLease = ref<Lease | null>(null)
  const expiringLeases = ref<ExpiringLease[]>([])

  // Statistics
  const statistics = ref<LeaseStatistics | null>(null)
  const statsSummary = ref<LeaseStatsSummary>({
    totalLeases: 0,
    activeLeases: 0,
    draftLeases: 0,
    expiringLeases: 0,
    expiredLeases: 0,
    terminatedLeases: 0,
    totalMonthlyRent: 0,
    averageRent: 0,
    currency: getDefaultCurrency(),
    occupancyRate: 0,
    renewalRate: 0,
    leasesCreatedThisMonth: 0,
    leasesRenewedThisMonth: 0,
    leasesTerminatedThisMonth: 0
  })

  // Loading states
  const isLoading = ref(false)
  const isLoadingStats = ref(false)
  const isCreating = ref(false)
  const isUpdating = ref(false)
  const isDeleting = ref(false)

  // Pagination
  const pagination = ref<LeasePaginationMeta>({
    page: 1,
    pageSize: 20,
    totalItems: 0,
    totalPages: 0,
    hasNextPage: false,
    hasPreviousPage: false
  })

  // Filters - NOTE: Don't set default sortBy/sortOrder to avoid backend issue
  const filters = ref<LeaseListFilters>({
    // sortBy: 'createdAt',  // Removed - backend returns 0 results when sort_by is sent
    // sortOrder: 'desc',
    preset: 'all'
  })

  // Error state
  const error = ref<string | null>(null)

  // ==========================================================================
  // Getters (Computed)
  // ==========================================================================

  const hasLeases = computed(() => leases.value.length > 0)

  const activeLeases = computed(() =>
    leases.value.filter(l => l.status === 'active')
  )

  const draftLeases = computed(() =>
    leases.value.filter(l => l.status === 'draft')
  )

  const pendingLeases = computed(() =>
    leases.value.filter(l => l.status === 'pending' || l.status === 'pending_approval')
  )

  const expiringSoonLeases = computed(() =>
    leases.value.filter(l => l.status === 'expiring_soon')
  )

  const leasesByStatus = computed(() => {
    const grouped: Record<LeaseStatus, Lease[]> = {
      draft: [],
      pending: [],
      pending_approval: [],
      active: [],
      expiring_soon: [],
      expired: [],
      terminated: [],
      renewed: [],
      cancelled: []
    }
    leases.value.forEach(lease => {
      if (grouped[lease.status]) {
        grouped[lease.status].push(lease)
      }
    })
    return grouped
  })

  const leasesByProperty = computed(() => {
    const grouped: Record<string, Lease[]> = {}
    leases.value.forEach(lease => {
      const key = lease.propertyId
      if (!grouped[key]) {
        grouped[key] = []
      }
      grouped[key].push(lease)
    })
    return grouped
  })

  const totalMonthlyRent = computed(() =>
    activeLeases.value.reduce((sum, lease) => sum + (lease.rentAmount || 0), 0)
  )

  // ==========================================================================
  // Actions
  // ==========================================================================

  /**
   * Fetch leases with optional filters
   */
  async function fetchLeases(newFilters?: Partial<LeaseListFilters>) {
    isLoading.value = true
    error.value = null

    try {
      if (newFilters) {
        filters.value = { ...filters.value, ...newFilters }
      }

      // Build query filters - DON'T blindly spread filters.value as it may contain stale data
      const queryFilters: LeaseFilters = {
        page: pagination.value.page,
        limit: pagination.value.pageSize
      }

      // Only include explicit filters (not preset-derived ones)
      if (filters.value.search) {
        queryFilters.search = filters.value.search
      }
      if (filters.value.propertyId) {
        queryFilters.propertyId = filters.value.propertyId
      }
      if (filters.value.renterId) {
        queryFilters.renterId = filters.value.renterId
      }
      if (filters.value.sortBy) {
        queryFilters.sortBy = filters.value.sortBy
      }
      if (filters.value.sortOrder) {
        queryFilters.sortOrder = filters.value.sortOrder
      }

      // Handle presets - these set status filters
      if (filters.value.preset === 'active') {
        queryFilters.status = 'active'
      } else if (filters.value.preset === 'expiring-soon') {
        // Expiring Soon = active leases ending within the next 60 days (explicit).
        queryFilters.expiringInDays = 60
      } else if (filters.value.preset === 'draft') {
        queryFilters.status = 'draft'
      } else if (filters.value.preset === 'needs-attention') {
        // Backend applies one predicate: (active & ending ≤60d) OR draft — so the
        // list matches the KPI/needs-attention count. No fictitious status value.
        queryFilters.needsAttention = true
      }
      // preset === 'all' means no status filter

      const response = await leaseApi.getLeases(queryFilters)
      leases.value = response.leases

      pagination.value = {
        ...pagination.value,
        totalItems: response.total,
        totalPages: Math.ceil(response.total / pagination.value.pageSize),
        hasNextPage: response.hasMore,
        hasPreviousPage: pagination.value.page > 1
      }

      return response
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch leases'
      leases.value = []
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * Fetch a single lease by ID
   */
  async function fetchLeaseById(id: string) {
    isLoading.value = true
    error.value = null

    try {
      const lease = await leaseApi.getLease(id)
      currentLease.value = lease
      return lease
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch lease'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * Fetch lease statistics
   */
  async function fetchStatistics() {
    isLoadingStats.value = true
    error.value = null

    try {
      // Occupancy is units-based (rented units / total units), from the same KPI
      // the Overview shows. active / total leases is not occupancy: every
      // terminated lease would count as a vacant unit.
      const [stats, kpi] = await Promise.all([
        leaseApi.getLeaseStatistics(),
        reportingApi.getKPIDashboard().catch(() => null),
      ])
      statistics.value = stats
      const unitOccupancy = kpi?.unit_stats?.occupancy_rate

      // Build summary from statistics
      statsSummary.value = {
        totalLeases: stats.total,
        activeLeases: stats.active,
        draftLeases: stats.draft,
        expiringLeases: stats.expiringSoon,
        expiredLeases: stats.expired,
        terminatedLeases: stats.terminated,
        totalMonthlyRent: stats.totalMonthlyRent,
        averageRent: stats.averageRentAmount,
        currency: getDefaultCurrency(),
        occupancyRate: typeof unitOccupancy === 'number' ? unitOccupancy : 0,
        renewalRate: stats.renewalRate,
        leasesCreatedThisMonth: 0, // TODO: Add to backend stats
        leasesRenewedThisMonth: 0,
        leasesTerminatedThisMonth: 0
      }

      return stats
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch statistics'
      throw err
    } finally {
      isLoadingStats.value = false
    }
  }

  /**
   * Fetch expiring leases
   */
  async function fetchExpiringLeases(daysAhead: number = 30) {
    isLoading.value = true
    error.value = null

    try {
      const result = await leaseApi.getExpiringLeases(daysAhead)

      // Enhance with days remaining and urgency
      const now = new Date()
      expiringLeases.value = result.map(lease => {
        const endDate = new Date(lease.endDate)
        const daysRemaining = Math.ceil((endDate.getTime() - now.getTime()) / (1000 * 60 * 60 * 24))

        let urgencyLevel: 'critical' | 'warning' | 'notice'
        if (daysRemaining <= 7) {
          urgencyLevel = 'critical'
        } else if (daysRemaining <= 14) {
          urgencyLevel = 'warning'
        } else {
          urgencyLevel = 'notice'
        }

        return {
          ...lease,
          daysRemaining,
          urgencyLevel
        }
      })

      return expiringLeases.value
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch expiring leases'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * Create a new lease
   */
  async function createLease(data: CreateLeaseRequest) {
    isCreating.value = true
    error.value = null

    try {
      const lease = await leaseApi.createLease(data)
      leases.value.unshift(lease)
      return lease
    } catch (err: any) {
      error.value = err.message || 'Failed to create lease'
      throw err
    } finally {
      isCreating.value = false
    }
  }

  /**
   * Update an existing lease
   */
  async function updateLease(id: string, data: UpdateLeaseRequest) {
    isUpdating.value = true
    error.value = null

    try {
      const updatedLease = await leaseApi.updateLease(id, data)

      // Update in list
      const index = leases.value.findIndex(l => l.id === id)
      if (index !== -1) {
        leases.value[index] = updatedLease
      }

      // Update current if viewing
      if (currentLease.value?.id === id) {
        currentLease.value = updatedLease
      }

      return updatedLease
    } catch (err: any) {
      error.value = err.message || 'Failed to update lease'
      throw err
    } finally {
      isUpdating.value = false
    }
  }

  /**
   * Delete a lease
   */
  async function deleteLease(id: string) {
    isDeleting.value = true
    error.value = null

    try {
      await leaseApi.deleteLease(id)

      // Remove from list
      leases.value = leases.value.filter(l => l.id !== id)

      // Clear current if viewing deleted
      if (currentLease.value?.id === id) {
        currentLease.value = null
      }
    } catch (err: any) {
      error.value = err.message || 'Failed to delete lease'
      throw err
    } finally {
      isDeleting.value = false
    }
  }

  /**
   * Sign a lease — attaches the signed contract URL and transitions to
   * 'pending' status. Uses PATCH-on-action under the hood (F7 Phase 2).
   */
  async function signLease(leaseId: string, signedContractUrl: string) {
    isUpdating.value = true
    error.value = null

    try {
      const signed = await leaseApi.signLease(leaseId, signedContractUrl)

      const index = leases.value.findIndex(l => l.id === leaseId)
      if (index !== -1) {
        leases.value[index] = signed
      }
      if (currentLease.value?.id === leaseId) {
        currentLease.value = signed
      }
      return signed
    } catch (err: any) {
      error.value = err.message || 'Failed to sign lease'
      throw err
    } finally {
      isUpdating.value = false
    }
  }

  /**
   * Renew a lease
   */
  async function renewLease(data: LeaseRenewalRequest) {
    isUpdating.value = true
    error.value = null

    try {
      const renewedLease = await leaseApi.renewLease(data)

      // Update in list
      const index = leases.value.findIndex(l => l.id === data.leaseId)
      if (index !== -1) {
        leases.value[index] = renewedLease
      }

      // Update current if viewing
      if (currentLease.value?.id === data.leaseId) {
        currentLease.value = renewedLease
      }

      // Remove from expiring list
      expiringLeases.value = expiringLeases.value.filter(l => l.id !== data.leaseId)

      return renewedLease
    } catch (err: any) {
      error.value = err.message || 'Failed to renew lease'
      throw err
    } finally {
      isUpdating.value = false
    }
  }

  /**
   * Terminate a lease
   */
  async function terminateLease(data: LeaseTerminationRequest) {
    isUpdating.value = true
    error.value = null

    try {
      const terminatedLease = await leaseApi.terminateLease(data)

      // Update in list
      const index = leases.value.findIndex(l => l.id === data.leaseId)
      if (index !== -1) {
        leases.value[index] = terminatedLease
      }

      // Update current if viewing
      if (currentLease.value?.id === data.leaseId) {
        currentLease.value = terminatedLease
      }

      return terminatedLease
    } catch (err: any) {
      error.value = err.message || 'Failed to terminate lease'
      throw err
    } finally {
      isUpdating.value = false
    }
  }

  /**
   * Bulk update status for multiple leases
   */
  async function bulkUpdateStatus(leaseIds: string[], status: LeaseStatus): Promise<BulkUpdateStatusResponse> {
    isUpdating.value = true
    error.value = null

    try {
      const response = await leaseApi.bulkUpdateStatus(leaseIds, status)

      // Update successful leases in the local list
      for (const result of response.results) {
        if (result.success) {
          const index = leases.value.findIndex(l => l.id === result.leaseId)
          if (index !== -1) {
            leases.value[index] = { ...leases.value[index], status }
          }

          // Update current if viewing one of the updated leases
          if (currentLease.value?.id === result.leaseId) {
            currentLease.value = { ...currentLease.value, status }
          }
        }
      }

      return response
    } catch (err: any) {
      error.value = err.message || 'Failed to bulk update leases'
      throw err
    } finally {
      isUpdating.value = false
    }
  }

  // ==========================================================================
  // Pagination Actions
  // ==========================================================================

  function setPage(page: number) {
    pagination.value.page = page
    fetchLeases()
  }

  function setPageSize(size: number) {
    pagination.value.pageSize = size
    pagination.value.page = 1 // Reset to first page
    fetchLeases()
  }

  function nextPage() {
    if (pagination.value.hasNextPage) {
      setPage(pagination.value.page + 1)
    }
  }

  function previousPage() {
    if (pagination.value.hasPreviousPage) {
      setPage(pagination.value.page - 1)
    }
  }

  // ==========================================================================
  // Filter Actions
  // ==========================================================================

  function setFilters(newFilters: Partial<LeaseListFilters>) {
    filters.value = { ...filters.value, ...newFilters }
    pagination.value.page = 1 // Reset to first page
    fetchLeases()
  }

  function clearFilters() {
    filters.value = {
      preset: 'all'
    }
    pagination.value.page = 1
    fetchLeases()
  }

  function setPreset(preset: LeaseListFilters['preset']) {
    setFilters({ preset })
  }

  // ==========================================================================
  // Utility Actions
  // ==========================================================================

  function clearCurrentLease() {
    currentLease.value = null
  }

  function clearError() {
    error.value = null
  }

  function reset() {
    leases.value = []
    currentLease.value = null
    expiringLeases.value = []
    statistics.value = null
    statsSummary.value = {
      totalLeases: 0,
      activeLeases: 0,
      draftLeases: 0,
      expiringLeases: 0,
      expiredLeases: 0,
      terminatedLeases: 0,
      totalMonthlyRent: 0,
      averageRent: 0,
      currency: getDefaultCurrency(),
      occupancyRate: 0,
      renewalRate: 0,
      leasesCreatedThisMonth: 0,
      leasesRenewedThisMonth: 0,
      leasesTerminatedThisMonth: 0
    }
    error.value = null
    pagination.value = {
      page: 1,
      pageSize: 20,
      totalItems: 0,
      totalPages: 0,
      hasNextPage: false,
      hasPreviousPage: false
    }
    filters.value = {
      preset: 'all'
    }
  }

  // ==========================================================================
  // Return Store
  // ==========================================================================

  return {
    // State
    leases,
    currentLease,
    expiringLeases,
    statistics,
    statsSummary,
    isLoading,
    isLoadingStats,
    isCreating,
    isUpdating,
    isDeleting,
    pagination,
    filters,
    error,

    // Getters
    hasLeases,
    activeLeases,
    draftLeases,
    pendingLeases,
    expiringSoonLeases,
    leasesByStatus,
    leasesByProperty,
    totalMonthlyRent,

    // Actions - CRUD
    fetchLeases,
    fetchLeaseById,
    fetchStatistics,
    fetchExpiringLeases,
    createLease,
    updateLease,
    deleteLease,
    signLease,
    renewLease,
    terminateLease,
    bulkUpdateStatus,

    // Actions - Pagination
    setPage,
    setPageSize,
    nextPage,
    previousPage,

    // Actions - Filters
    setFilters,
    clearFilters,
    setPreset,

    // Actions - Utility
    clearCurrentLease,
    clearError,
    reset
  }
})
