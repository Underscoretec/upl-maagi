import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { engagementApi } from '@/services/engagementApi'
import type {
  Engagement,
  EngagementFilters,
  EngagementListFilters,
  EngagementStatistics,
  CreateEngagementRequest,
  UpdateEngagementRequest
} from '@/types/engagement'

export const useEngagementStore = defineStore('engagement', () => {
  // State
  const engagements = ref<Engagement[]>([])
  const currentEngagement = ref<Engagement | null>(null)
  const statistics = ref<EngagementStatistics>({
    total: 0,
    by_status: {},
    by_type: {},
    by_type_and_status: {},
    expiring_soon: 0,
    drafts_count: 0
  })

  /**
   * Bumped after every successful mutation (create, update, activate/schedule, unschedule, pause, close).
   * Screens watch it to refresh their statistics, lists and open detail in one place.
   */
  const mutationVersion = ref(0)
  function bumpMutation() {
    mutationVersion.value++
  }

  const isLoading = ref(false)
  const isLoadingStats = ref(false)
  const isCreating = ref(false)
  const isUpdating = ref(false)
  const error = ref<string | null>(null)

  const pagination = ref({
    page: 1,
    pageSize: 20,
    totalItems: 0,
    totalPages: 0,
    hasNextPage: false,
    hasPreviousPage: false
  })

  const filters = ref<EngagementListFilters>({
    preset: 'all'
  })

  // Getters
  const hasEngagements = computed(() => engagements.value.length > 0)

  const activeEngagements = computed(() =>
    engagements.value.filter(e => e.status === 'active')
  )

  const engagementsByType = computed(() => {
    const grouped: Record<string, Engagement[]> = {}
    engagements.value.forEach(e => {
      const key = e.engagement_type
      if (!grouped[key]) grouped[key] = []
      grouped[key].push(e)
    })
    return grouped
  })

  const engagementsByStatus = computed(() => {
    const grouped: Record<string, Engagement[]> = {
      draft: [],
      scheduled: [],
      active: [],
      paused: [],
      closed: []
    }
    engagements.value.forEach(e => {
      if (grouped[e.status]) {
        grouped[e.status].push(e)
      }
    })
    return grouped
  })

  // Actions
  async function fetchEngagements(newFilters?: Partial<EngagementListFilters>) {
    isLoading.value = true
    error.value = null

    try {
      if (newFilters) {
        filters.value = { ...filters.value, ...newFilters }
      }

      const queryFilters: EngagementFilters = {
        page: pagination.value.page,
        limit: pagination.value.pageSize
      }

      if (filters.value.search) queryFilters.search = filters.value.search
      if (filters.value.engagement_type) queryFilters.engagement_type = filters.value.engagement_type
      if (filters.value.property_id) queryFilters.property_id = filters.value.property_id
      if (filters.value.owner_id) queryFilters.owner_id = filters.value.owner_id
      if (filters.value.expiring) queryFilters.expiring = true
      if (filters.value.status) queryFilters.status = filters.value.status
      if (filters.value.sortBy) queryFilters.sortBy = filters.value.sortBy
      if (filters.value.sortOrder) queryFilters.sortOrder = filters.value.sortOrder

      // Handle presets
      if (filters.value.preset === 'active') {
        queryFilters.status = 'active'
      } else if (filters.value.preset === 'draft') {
        queryFilters.status = 'draft'
      } else if (filters.value.preset === 'scheduled') {
        queryFilters.status = 'scheduled'
      } else if (filters.value.preset === 'paused') {
        queryFilters.status = 'paused'
      } else if (filters.value.preset === 'closed') {
        queryFilters.status = 'closed'
      }

      const response = await engagementApi.getEngagements(queryFilters)
      engagements.value = response.engagements

      pagination.value = {
        ...pagination.value,
        totalItems: response.total,
        totalPages: Math.ceil(response.total / pagination.value.pageSize),
        hasNextPage: (response.offset + response.limit) < response.total,
        hasPreviousPage: pagination.value.page > 1
      }

      return response
    } catch (err) {
      error.value = (err instanceof Error ? err.message : null) || 'Failed to fetch engagements'
      engagements.value = []
      throw err
    } finally {
      isLoading.value = false
    }
  }

  async function fetchEngagement(id: string) {
    isLoading.value = true
    error.value = null

    try {
      const engagement = await engagementApi.getEngagement(id)
      currentEngagement.value = engagement
      return engagement
    } catch (err) {
      error.value = (err instanceof Error ? err.message : null) || 'Failed to fetch engagement'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  async function fetchStatistics() {
    isLoadingStats.value = true
    try {
      statistics.value = await engagementApi.getStatistics()
    } catch (err) {
      error.value = (err instanceof Error ? err.message : null) || 'Failed to fetch statistics'
    } finally {
      isLoadingStats.value = false
    }
  }

  async function createEngagement(data: CreateEngagementRequest) {
    isCreating.value = true
    error.value = null

    try {
      const engagement = await engagementApi.createEngagement(data)
      bumpMutation()
      engagements.value.unshift(engagement)
      return engagement
    } catch (err) {
      error.value = (err instanceof Error ? err.message : null) || 'Failed to create engagement'
      throw err
    } finally {
      isCreating.value = false
    }
  }

  async function updateEngagement(id: string, data: UpdateEngagementRequest) {
    isUpdating.value = true
    error.value = null

    try {
      const updated = await engagementApi.updateEngagement(id, data)
      bumpMutation()
      const index = engagements.value.findIndex(e => e.id === id)
      if (index !== -1) engagements.value[index] = updated
      if (currentEngagement.value?.id === id) currentEngagement.value = updated
      return updated
    } catch (err) {
      error.value = (err instanceof Error ? err.message : null) || 'Failed to update engagement'
      throw err
    } finally {
      isUpdating.value = false
    }
  }

  async function activateEngagement(id: string, options?: { replaceActive?: boolean }) {
    isUpdating.value = true
    error.value = null

    try {
      const updated = await engagementApi.activateEngagement(id, options)
      bumpMutation()
      const index = engagements.value.findIndex(e => e.id === id)
      if (index !== -1) engagements.value[index] = updated
      if (currentEngagement.value?.id === id) currentEngagement.value = updated
      return updated
    } catch (err) {
      error.value = (err instanceof Error ? err.message : null) || 'Failed to activate engagement'
      throw err
    } finally {
      isUpdating.value = false
    }
  }

  async function unscheduleEngagement(id: string) {
    isUpdating.value = true
    error.value = null

    try {
      const updated = await engagementApi.unscheduleEngagement(id)
      bumpMutation()
      const index = engagements.value.findIndex(e => e.id === id)
      if (index !== -1) engagements.value[index] = updated
      if (currentEngagement.value?.id === id) currentEngagement.value = updated
      return updated
    } catch (err) {
      error.value = (err instanceof Error ? err.message : null) || 'Failed to unschedule engagement'
      throw err
    } finally {
      isUpdating.value = false
    }
  }

  async function pauseEngagement(id: string) {
    isUpdating.value = true
    error.value = null

    try {
      const updated = await engagementApi.pauseEngagement(id)
      bumpMutation()
      const index = engagements.value.findIndex(e => e.id === id)
      if (index !== -1) engagements.value[index] = updated
      if (currentEngagement.value?.id === id) currentEngagement.value = updated
      return updated
    } catch (err) {
      error.value = (err instanceof Error ? err.message : null) || 'Failed to pause engagement'
      throw err
    } finally {
      isUpdating.value = false
    }
  }

  async function closeEngagement(id: string, endDate?: string) {
    isUpdating.value = true
    error.value = null

    try {
      const updated = await engagementApi.closeEngagement(id, endDate)
      bumpMutation()
      const index = engagements.value.findIndex(e => e.id === id)
      if (index !== -1) engagements.value[index] = updated
      if (currentEngagement.value?.id === id) currentEngagement.value = updated
      return updated
    } catch (err) {
      error.value = (err instanceof Error ? err.message : null) || 'Failed to close engagement'
      throw err
    } finally {
      isUpdating.value = false
    }
  }

  async function fetchByProperty(propertyId: string) {
    isLoading.value = true
    error.value = null

    try {
      const result = await engagementApi.getByProperty(propertyId)
      engagements.value = result
      return result
    } catch (err) {
      error.value = (err instanceof Error ? err.message : null) || 'Failed to fetch engagements for property'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  // Pagination
  function setPage(page: number) {
    pagination.value.page = page
    fetchEngagements()
  }

  function setPageSize(size: number) {
    pagination.value.pageSize = size
    pagination.value.page = 1
    fetchEngagements()
  }

  // Filters
  function setFilters(newFilters: Partial<EngagementListFilters>) {
    filters.value = { ...filters.value, ...newFilters }
    pagination.value.page = 1
    fetchEngagements()
  }

  function clearFilters() {
    filters.value = { preset: 'all' }
    pagination.value.page = 1
    fetchEngagements()
  }

  function setPreset(preset: string) {
    setFilters({ preset })
  }

  // Utility
  function clearCurrentEngagement() {
    currentEngagement.value = null
  }

  function clearError() {
    error.value = null
  }

  function reset() {
    engagements.value = []
    currentEngagement.value = null
    statistics.value = { total: 0, by_status: {}, by_type: {}, by_type_and_status: {}, expiring_soon: 0, drafts_count: 0 }
    error.value = null
    pagination.value = {
      page: 1,
      pageSize: 20,
      totalItems: 0,
      totalPages: 0,
      hasNextPage: false,
      hasPreviousPage: false
    }
    filters.value = { preset: 'all' }
  }

  return {
    // State
    engagements,
    currentEngagement,
    statistics,
    mutationVersion,
    isLoading,
    isLoadingStats,
    isCreating,
    isUpdating,
    error,
    pagination,
    filters,

    // Getters
    hasEngagements,
    activeEngagements,
    engagementsByType,
    engagementsByStatus,

    // Actions
    fetchEngagements,
    fetchEngagement,
    fetchStatistics,
    createEngagement,
    updateEngagement,
    activateEngagement,
    unscheduleEngagement,
    pauseEngagement,
    closeEngagement,
    fetchByProperty,

    // Pagination
    setPage,
    setPageSize,

    // Filters
    setFilters,
    clearFilters,
    setPreset,

    // Utility
    clearCurrentEngagement,
    clearError,
    reset
  }
})
