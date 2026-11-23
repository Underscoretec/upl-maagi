import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { engagementApi } from '@/services/engagementApi'
import type {
  Engagement,
  EngagementStatistics,
  EngagementFilters,
  CreateEngagementRequest,
  UpdateEngagementRequest,
} from '@/types/engagement'

export const useEngagementStore = defineStore('engagement', () => {
  const engagements = ref<Engagement[]>([])
  const currentEngagement = ref<Engagement | null>(null)
  const statistics = ref<EngagementStatistics>({
    total: 0,
    by_status: {},
    by_type: {},
    by_type_and_status: {},
    expiring_soon: 0,
    drafts_count: 0,
  })

  const isLoading = ref(false)
  const isLoadingStats = ref(false)
  const error = ref<string | null>(null)

  const page = ref(1)
  const pageSize = ref(20)
  const totalItems = ref(0)
  const totalPages = ref(0)

  const filters = ref<{
    status?: string
    engagement_type?: string
    property_id?: string
    owner_id?: string
    search?: string
  }>({})

  const pagination = computed(() => ({
    page: page.value,
    pageSize: pageSize.value,
    totalItems: totalItems.value,
    totalPages: totalPages.value,
  }))

  const activeEngagements = computed(() => engagements.value.filter((e) => e.status === 'active'))
  const engagementsByType = computed(() => {
    const grouped: Record<string, Engagement[]> = {}
    engagements.value.forEach((e) => {
      const key = e.engagement_type
      if (!grouped[key]) grouped[key] = []
      grouped[key].push(e)
    })
    return grouped
  })

  async function fetchEngagements() {
    isLoading.value = true
    error.value = null
    try {
      const query: EngagementFilters = {
        page: page.value,
        limit: pageSize.value,
        offset: (page.value - 1) * pageSize.value,
        ...(filters.value.status ? { status: filters.value.status as Engagement['status'] } : {}),
        ...(filters.value.engagement_type ? { engagement_type: filters.value.engagement_type as Engagement['engagement_type'] } : {}),
        ...(filters.value.property_id ? { property_id: filters.value.property_id } : {}),
        ...(filters.value.owner_id ? { owner_id: filters.value.owner_id } : {}),
        ...(filters.value.search ? { search: filters.value.search } : {}),
      }
      const res = await engagementApi.getEngagements(query)
      engagements.value = res.engagements
      totalItems.value = res.total
      totalPages.value = Math.ceil(res.total / pageSize.value) || 1
      return res
    } catch (err) {
      error.value = err instanceof Error ? err.message : String(err)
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
      currentEngagement.value = await engagementApi.getEngagement(id)
      return currentEngagement.value
    } catch (err) {
      error.value = err instanceof Error ? err.message : String(err)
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
      error.value = err instanceof Error ? err.message : String(err)
    } finally {
      isLoadingStats.value = false
    }
  }

  async function createEngagement(data: CreateEngagementRequest) {
    error.value = null
    const engagement = await engagementApi.createEngagement(data)
    engagements.value.unshift(engagement)
    return engagement
  }

  async function updateEngagement(id: string, data: UpdateEngagementRequest) {
    error.value = null
    const updated = await engagementApi.updateEngagement(id, data)
    const idx = engagements.value.findIndex((e) => e.id === id)
    if (idx !== -1) engagements.value[idx] = updated
    if (currentEngagement.value?.id === id) currentEngagement.value = updated
    return updated
  }

  async function activate(id: string) {
    error.value = null
    const updated = await engagementApi.activateEngagement(id)
    const idx = engagements.value.findIndex((e) => e.id === id)
    if (idx !== -1) engagements.value[idx] = updated
    if (currentEngagement.value?.id === id) currentEngagement.value = updated
    return updated
  }

  async function pause(id: string) {
    error.value = null
    const updated = await engagementApi.pauseEngagement(id)
    const idx = engagements.value.findIndex((e) => e.id === id)
    if (idx !== -1) engagements.value[idx] = updated
    if (currentEngagement.value?.id === id) currentEngagement.value = updated
    return updated
  }

  async function close(id: string) {
    error.value = null
    const updated = await engagementApi.closeEngagement(id)
    const idx = engagements.value.findIndex((e) => e.id === id)
    if (idx !== -1) engagements.value[idx] = updated
    if (currentEngagement.value?.id === id) currentEngagement.value = updated
    return updated
  }

  async function fetchByProperty(propertyId: string) {
    isLoading.value = true
    error.value = null
    try {
      const list = await engagementApi.getByProperty(propertyId)
      engagements.value = list
      return list
    } catch (err) {
      error.value = err instanceof Error ? err.message : String(err)
      throw err
    } finally {
      isLoading.value = false
    }
  }

  function setFilters(newFilters: Partial<typeof filters.value>) {
    filters.value = { ...filters.value, ...newFilters }
    page.value = 1
  }

  function setPage(p: number) {
    page.value = p
  }

  function clearCurrentEngagement() {
    currentEngagement.value = null
  }

  return {
    engagements,
    currentEngagement,
    statistics,
    isLoading,
    isLoadingStats,
    error,
    pagination,
    filters,
    page,
    pageSize,
    totalItems,
    totalPages,
    activeEngagements,
    engagementsByType,
    fetchEngagements,
    fetchEngagement,
    fetchStatistics,
    createEngagement,
    updateEngagement,
    activate,
    pause,
    close,
    fetchByProperty,
    setFilters,
    setPage,
    clearCurrentEngagement,
  }
})
