import { computed } from 'vue'
import { storeToRefs } from 'pinia'
import { useLeaseStore } from '@/stores/leaseStore'
import { useToast } from '@/composables/useToast'
import { useI18n } from 'vue-i18n'
import { formatMoney as currencyFormatMoney, getDefaultCurrency } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import type {
  Lease,
  LeaseListFilters,
  CreateLeaseRequest,
  UpdateLeaseRequest,
  LeaseRenewalRequest,
  LeaseTerminationRequest
} from '@/types/lease'

/**
 * Composable for lease management operations
 * Wraps the lease store with toast notifications and convenience methods
 */
export function useLease() {
  const store = useLeaseStore()
  const toast = useToast()
  const { t, locale } = useI18n()

  // Extract reactive refs from store
  const {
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
    hasLeases,
    activeLeases,
    draftLeases,
    expiringSoonLeases,
    leasesByStatus,
    leasesByProperty,
    totalMonthlyRent
  } = storeToRefs(store)

  // ==========================================================================
  // CRUD Operations with Toast Notifications
  // ==========================================================================

  /**
   * Fetch leases with optional filters
   */
  async function fetchLeases(newFilters?: Partial<LeaseListFilters>) {
    try {
      await store.fetchLeases(newFilters)
    } catch (err: any) {
      toast.error(t('leases.errors.fetchFailed'))
      throw err
    }
  }

  /**
   * Fetch a single lease by ID
   */
  async function fetchLeaseById(id: string) {
    try {
      return await store.fetchLeaseById(id)
    } catch (err: any) {
      toast.error(t('leases.errors.fetchOneFailed'))
      throw err
    }
  }

  /**
   * Load lease statistics
   */
  async function loadStatistics() {
    try {
      await store.fetchStatistics()
    } catch (err: any) {
      toast.error(t('leases.errors.statsFailed'))
      throw err
    }
  }

  /**
   * Load expiring leases
   */
  async function loadExpiringLeases(daysAhead: number = 30) {
    try {
      return await store.fetchExpiringLeases(daysAhead)
    } catch (err: any) {
      toast.error(t('leases.errors.expiringFailed'))
      throw err
    }
  }

  /**
   * Create a new lease
   */
  async function createLease(data: CreateLeaseRequest) {
    try {
      const lease = await store.createLease(data)
      toast.success(t('leases.messages.createSuccess'))
      return lease
    } catch (err: any) {
      toast.error(t('leases.errors.createFailed'))
      throw err
    }
  }

  /**
   * Update an existing lease
   */
  async function updateLease(id: string, data: UpdateLeaseRequest) {
    try {
      const lease = await store.updateLease(id, data)
      toast.success(t('leases.messages.updateSuccess'))
      return lease
    } catch (err: any) {
      toast.error(t('leases.errors.updateFailed'))
      throw err
    }
  }

  /**
   * Delete a lease
   */
  async function deleteLease(id: string) {
    try {
      await store.deleteLease(id)
      toast.success(t('leases.messages.deleteSuccess'))
    } catch (err: any) {
      toast.error(t('leases.errors.deleteFailed'))
      throw err
    }
  }

  /**
   * Sign a lease — records the signed contract URL and transitions to
   * 'pending' so first payment can be collected before activation.
   */
  async function signLease(leaseId: string, signedContractUrl: string) {
    try {
      const lease = await store.signLease(leaseId, signedContractUrl)
      toast.success(t('leases.actions.signLeaseSuccess'))
      return lease
    } catch (err: any) {
      toast.error(t('leases.actions.signLeaseError'))
      throw err
    }
  }

  /**
   * Renew a lease
   */
  async function renewLease(data: LeaseRenewalRequest) {
    try {
      const lease = await store.renewLease(data)
      toast.success(t('leases.messages.renewSuccess'))
      return lease
    } catch (err: any) {
      toast.error(t('leases.errors.renewFailed'))
      throw err
    }
  }

  /**
   * Terminate a lease
   */
  async function terminateLease(data: LeaseTerminationRequest) {
    try {
      const lease = await store.terminateLease(data)
      toast.success(t('leases.messages.terminateSuccess'))
      return lease
    } catch (err: any) {
      toast.error(t('leases.errors.terminateFailed'))
      throw err
    }
  }

  // ==========================================================================
  // Convenience Methods
  // ==========================================================================

  /**
   * Get a lease by ID from the current list (no API call)
   */
  function getLeaseFromList(id: string): Lease | undefined {
    return leases.value.find(l => l.id === id)
  }

  /**
   * Check if a lease is expiring soon (within 60 days)
   */
  function isExpiringSoon(lease: Lease): boolean {
    const endDate = new Date(lease.endDate)
    const now = new Date()
    const daysRemaining = Math.ceil((endDate.getTime() - now.getTime()) / (1000 * 60 * 60 * 24))
    return daysRemaining <= 60 && daysRemaining > 0
  }

  /**
   * Calculate days remaining on a lease
   */
  function getDaysRemaining(lease: Lease): number {
    const endDate = new Date(lease.endDate)
    const now = new Date()
    return Math.ceil((endDate.getTime() - now.getTime()) / (1000 * 60 * 60 * 24))
  }

  /**
   * Get urgency level for a lease based on days remaining
   */
  function getUrgencyLevel(lease: Lease): 'critical' | 'warning' | 'notice' | 'normal' {
    const days = getDaysRemaining(lease)
    if (days <= 0) return 'critical'
    if (days <= 7) return 'critical'
    if (days <= 14) return 'warning'
    if (days <= 30) return 'notice'
    return 'normal'
  }

  /**
   * Format lease status for display
   */
  function formatStatus(status: string): string {
    return t(`leases.status.${status}`)
  }

  /**
   * Get status color class
   */
  function getStatusColor(status: string): string {
    const colors: Record<string, string> = {
      draft: 'bg-gray-100 text-gray-800',
      pending_approval: 'bg-yellow-100 text-yellow-800',
      active: 'bg-green-100 text-green-800',
      expiring_soon: 'bg-orange-100 text-orange-800',
      expired: 'bg-red-100 text-red-800',
      terminated: 'bg-red-100 text-red-800',
      renewed: 'bg-blue-100 text-blue-800'
    }
    return colors[status] || 'bg-gray-100 text-gray-800'
  }

  /**
   * Format currency amount
   */
  function formatCurrency(amount: number, currency: string = getDefaultCurrency()): string {
    return currencyFormatMoney(amount, currency)
  }

  /**
   * Format date for display - uses current i18n locale.
   *
   * Calendar-date semantics: the backend stores lease/payment dates as
   * midnight UTC (`time.Date(y, m, d, 0, 0, 0, 0, time.UTC)`). Without
   * `timeZone: 'UTC'`, a viewer in a negative-offset timezone (Pacific etc.)
   * sees the date roll back to the previous day — e.g., a payment due
   * `2026-01-01` would display as `31 déc. 2025`. Bug observed 2026-05-16.
   *
   * If you ever need to format a timestamp (e.g. `paid_at` which is a real
   * instant), use `formatDateTime` instead — do NOT call this with a
   * timestamp argument.
   */
  function formatDate(dateString: string | undefined | null): string {
    return formatCalendarDate(dateString, { format: { year: 'numeric', month: 'short', day: 'numeric' } })
  }

  // ==========================================================================
  // Filter Presets
  // ==========================================================================

  // Use statistics for total counts (not current page counts)
  const filterPresets = computed(() => [
    { key: 'all', label: t('leases.filters.all'), count: statsSummary.value.totalLeases },
    { key: 'active', label: t('leases.filters.active'), count: statsSummary.value.activeLeases },
    { key: 'expiring-soon', label: t('leases.filters.expiringSoon'), count: statsSummary.value.expiringLeases },
    { key: 'draft', label: t('leases.filters.draft'), count: statsSummary.value.draftLeases },
    { key: 'needs-attention', label: t('leases.filters.needsAttention'), count: statsSummary.value.expiringLeases + statsSummary.value.draftLeases }
  ])

  // ==========================================================================
  // Return
  // ==========================================================================

  return {
    // State (reactive refs)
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

    // Computed
    hasLeases,
    activeLeases,
    draftLeases,
    expiringSoonLeases,
    leasesByStatus,
    leasesByProperty,
    totalMonthlyRent,
    filterPresets,

    // CRUD Operations
    fetchLeases,
    fetchLeaseById,
    loadStatistics,
    loadExpiringLeases,
    createLease,
    updateLease,
    deleteLease,
    signLease,
    renewLease,
    terminateLease,

    // Pagination
    setPage: store.setPage,
    setPageSize: store.setPageSize,
    nextPage: store.nextPage,
    previousPage: store.previousPage,

    // Filters
    setFilters: store.setFilters,
    clearFilters: store.clearFilters,
    setPreset: store.setPreset,

    // Utility
    getLeaseFromList,
    isExpiringSoon,
    getDaysRemaining,
    getUrgencyLevel,
    formatStatus,
    getStatusColor,
    formatCurrency,
    formatDate,
    clearCurrentLease: store.clearCurrentLease,
    clearError: store.clearError,
    reset: store.reset
  }
}
