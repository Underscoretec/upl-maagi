import { computed } from 'vue'
import { storeToRefs } from 'pinia'
import { useEngagementStore } from '@/stores/engagementStore'
import { useToast } from '@/composables/useToast'
import { useI18n } from 'vue-i18n'
import { formatCalendarDate } from '@/utils/date'
import type {
  EngagementListFilters,
  CreateEngagementRequest,
  UpdateEngagementRequest
} from '@/types/engagement'

export function useEngagement() {
  const store = useEngagementStore()
  const toast = useToast()
  const { t, locale } = useI18n()

  const {
    engagements,
    currentEngagement,
    statistics,
    isLoading,
    isLoadingStats,
    isCreating,
    isUpdating,
    pagination,
    filters,
    error,
    hasEngagements,
    activeEngagements,
    engagementsByType,
    engagementsByStatus
  } = storeToRefs(store)

  // CRUD with toast notifications
  async function fetchEngagements(newFilters?: Partial<EngagementListFilters>) {
    try {
      await store.fetchEngagements(newFilters)
    } catch (err) {
      toast.error(t('engagements.errors.fetchFailed'))
      throw err
    }
  }

  async function fetchEngagement(id: string) {
    try {
      return await store.fetchEngagement(id)
    } catch (err) {
      toast.error(t('engagements.errors.fetchOneFailed'))
      throw err
    }
  }

  async function loadStatistics() {
    try {
      await store.fetchStatistics()
    } catch (err) {
      toast.error(t('engagements.errors.statsFailed'))
      throw err
    }
  }

  async function createEngagement(data: CreateEngagementRequest) {
    try {
      const engagement = await store.createEngagement(data)
      toast.success(t('engagements.messages.createSuccess'))
      return engagement
    } catch (err) {
      toast.error(t('engagements.errors.createFailed'))
      throw err
    }
  }

  async function updateEngagement(id: string, data: UpdateEngagementRequest) {
    try {
      const engagement = await store.updateEngagement(id, data)
      toast.success(t('engagements.messages.updateSuccess'))
      return engagement
    } catch (err) {
      toast.error(t('engagements.errors.updateFailed'))
      throw err
    }
  }

  async function activateEngagement(id: string) {
    try {
      const engagement = await store.activateEngagement(id)
      toast.success(t('engagements.messages.activateSuccess'))
      return engagement
    } catch (err) {
      toast.error(t('engagements.errors.activateFailed'))
      throw err
    }
  }

  async function pauseEngagement(id: string) {
    try {
      const engagement = await store.pauseEngagement(id)
      toast.success(t('engagements.messages.pauseSuccess'))
      return engagement
    } catch (err) {
      toast.error(t('engagements.errors.pauseFailed'))
      throw err
    }
  }

  async function closeEngagement(id: string) {
    try {
      const engagement = await store.closeEngagement(id)
      toast.success(t('engagements.messages.closeSuccess'))
      return engagement
    } catch (err) {
      toast.error(t('engagements.errors.closeFailed'))
      throw err
    }
  }

  // Formatting helpers
  function formatStatus(status: string): string {
    return t(`engagements.status.${status}`)
  }

  function formatType(type: string): string {
    return t(`engagements.types.${type}`)
  }

  function getStatusColor(status: string): string {
    const colors: Record<string, string> = {
      draft: 'bg-gray-100 text-gray-700',
      active: 'bg-green-100 text-green-800',
      paused: 'bg-yellow-100 text-yellow-800',
      closed: 'bg-red-100 text-red-800'
    }
    return colors[status] || 'bg-gray-100 text-gray-700'
  }

  function getTypeColor(type: string): string {
    const colors: Record<string, string> = {
      rental: 'bg-blue-100 text-blue-800',
      sales: 'bg-purple-100 text-purple-800',
      tax: 'bg-amber-100 text-amber-800'
    }
    return colors[type] || 'bg-gray-100 text-gray-700'
  }

  function formatDate(dateString: string | undefined | null): string {
    return formatCalendarDate(dateString, { format: { year: 'numeric', month: 'short', day: 'numeric' } })
  }

  function formatCommission(rate: number | undefined | null): string {
    if (rate == null) return '-'
    return `${rate}%`
  }

  // Filter presets
  const filterPresets = computed(() => [
    { key: 'all', label: t('engagements.filters.all'), count: statistics.value.total },
    { key: 'active', label: t('engagements.filters.active'), count: statistics.value.by_status?.active || 0 },
    { key: 'paused', label: t('engagements.filters.paused'), count: statistics.value.by_status?.paused || 0 },
    { key: 'draft', label: t('engagements.filters.draft'), count: statistics.value.by_status?.draft || 0 },
    { key: 'closed', label: t('engagements.filters.closed'), count: statistics.value.by_status?.closed || 0 }
  ])

  return {
    // State
    engagements,
    currentEngagement,
    statistics,
    isLoading,
    isLoadingStats,
    isCreating,
    isUpdating,
    pagination,
    filters,
    error,

    // Computed
    hasEngagements,
    activeEngagements,
    engagementsByType,
    engagementsByStatus,
    filterPresets,

    // CRUD
    fetchEngagements,
    fetchEngagement,
    loadStatistics,
    createEngagement,
    updateEngagement,
    activateEngagement,
    pauseEngagement,
    closeEngagement,

    // Pagination
    setPage: store.setPage,
    setPageSize: store.setPageSize,

    // Filters
    setFilters: store.setFilters,
    clearFilters: store.clearFilters,
    setPreset: store.setPreset,

    // Formatting
    formatStatus,
    formatType,
    getStatusColor,
    getTypeColor,
    formatDate,
    formatCommission,

    // Utility
    clearCurrentEngagement: store.clearCurrentEngagement,
    clearError: store.clearError,
    reset: store.reset
  }
}
