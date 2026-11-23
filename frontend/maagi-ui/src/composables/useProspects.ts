import { ref, computed } from 'vue'
import { prospectApi } from '@/services/prospectApi'
import type {
  Prospect,
  ProspectStatus,
  CreateProspectRequest,
  UpdateProspectRequest,
  SubmitApplicationRequest,
  VettingStatus
} from '@/types/prospect'

export function useProspects() {
  const prospects = ref<Prospect[]>([])
  const currentProspect = ref<Prospect | null>(null)
  const vettingStatus = ref<VettingStatus | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)

  // Pagination
  const currentPage = ref(1)
  const pageSize = ref(20)
  const totalProspects = ref(0)

  // Filters
  const statusFilter = ref<ProspectStatus | ''>('')
  const sourceFilter = ref('')

  // Computed
  const totalPages = computed(() => Math.ceil(totalProspects.value / pageSize.value))

  const prospectsByStatus = computed(() => {
    return prospects.value.reduce((acc, prospect) => {
      if (!acc[prospect.status]) {
        acc[prospect.status] = []
      }
      acc[prospect.status].push(prospect)
      return acc
    }, {} as Record<ProspectStatus, Prospect[]>)
  })

  // Methods
  async function fetchProspects() {
    loading.value = true
    error.value = null
    try {
      const response = await prospectApi.listProspects({
        status: statusFilter.value || undefined,
        source: sourceFilter.value || undefined,
        page: currentPage.value,
        limit: pageSize.value
      })
      // Backend serializes an empty list as null (nil slice) — coalesce so the
      // list computeds (filter/length) never hit null on a 0-prospect tenant.
      prospects.value = response.data.prospects ?? []
      totalProspects.value = response.data.total ?? 0
    } catch (e: any) {
      error.value = e.message || 'Failed to fetch prospects'
      throw e
    } finally {
      loading.value = false
    }
  }

  async function fetchProspect(id: string) {
    loading.value = true
    error.value = null
    try {
      currentProspect.value = await prospectApi.getProspect(id)
      return currentProspect.value
    } catch (e: any) {
      error.value = e.message || 'Failed to fetch prospect'
      throw e
    } finally {
      loading.value = false
    }
  }

  async function createProspect(data: CreateProspectRequest) {
    loading.value = true
    error.value = null
    try {
      const prospect = await prospectApi.createProspect(data)
      prospects.value.unshift(prospect)
      return prospect
    } catch (e: any) {
      error.value = e.message || 'Failed to create prospect'
      throw e
    } finally {
      loading.value = false
    }
  }

  async function updateProspect(id: string, data: UpdateProspectRequest) {
    loading.value = true
    error.value = null
    try {
      const prospect = await prospectApi.updateProspect(id, data)
      updateProspectInList(prospect)
      currentProspect.value = prospect
      return prospect
    } catch (e: any) {
      error.value = e.message || 'Failed to update prospect'
      throw e
    } finally {
      loading.value = false
    }
  }

  async function submitApplication(id: string, data: SubmitApplicationRequest) {
    loading.value = true
    error.value = null
    try {
      const prospect = await prospectApi.submitApplication(id, data)
      updateProspectInList(prospect)
      currentProspect.value = prospect
      return prospect
    } catch (e: any) {
      error.value = e.message || 'Failed to submit application'
      throw e
    } finally {
      loading.value = false
    }
  }

  async function fetchVettingStatus(id: string) {
    loading.value = true
    error.value = null
    try {
      const response = await prospectApi.getVettingStatus(id)
      vettingStatus.value = response.data
      return vettingStatus.value
    } catch (e: any) {
      error.value = e.message || 'Failed to fetch vetting status'
      throw e
    } finally {
      loading.value = false
    }
  }

  async function approveProspect(id: string, reason?: string) {
    loading.value = true
    error.value = null
    try {
      const prospect = await prospectApi.approveProspect(id, reason ? { reason } : undefined)
      updateProspectInList(prospect)
      currentProspect.value = prospect
      return prospect
    } catch (e: any) {
      error.value = e.message || 'Failed to approve prospect'
      throw e
    } finally {
      loading.value = false
    }
  }

  async function rejectProspect(id: string, reason: string) {
    loading.value = true
    error.value = null
    try {
      const prospect = await prospectApi.rejectProspect(id, { reason })
      updateProspectInList(prospect)
      currentProspect.value = prospect
      return prospect
    } catch (e: any) {
      error.value = e.message || 'Failed to reject prospect'
      throw e
    } finally {
      loading.value = false
    }
  }

  async function startVetting(id: string, data?: { workflow_type?: string; auto_approve?: boolean }) {
    loading.value = true
    error.value = null
    try {
      const prospect = await prospectApi.startVetting(id, data)
      updateProspectInList(prospect)
      currentProspect.value = prospect
      return prospect
    } catch (e: any) {
      error.value = e.message || 'Failed to start vetting'
      throw e
    } finally {
      loading.value = false
    }
  }

  async function convertToRenter(id: string, data: { property_id: string; move_in_date: string; lease_id?: string; notes?: string }) {
    loading.value = true
    error.value = null
    try {
      const prospect = await prospectApi.convertToRenter(id, data)
      updateProspectInList(prospect)
      currentProspect.value = prospect
      return prospect
    } catch (e: any) {
      error.value = e.message || 'Failed to convert to renter'
      throw e
    } finally {
      loading.value = false
    }
  }

  function updateProspectInList(updatedProspect: Prospect) {
    const index = prospects.value.findIndex(p => p.id === updatedProspect.id)
    if (index !== -1) {
      prospects.value[index] = updatedProspect
    }
  }

  function setStatusFilter(status: ProspectStatus | '') {
    statusFilter.value = status
    currentPage.value = 1
    fetchProspects()
  }

  function setSourceFilter(source: string) {
    sourceFilter.value = source
    currentPage.value = 1
    fetchProspects()
  }

  function nextPage() {
    if (currentPage.value < totalPages.value) {
      currentPage.value++
      fetchProspects()
    }
  }

  function previousPage() {
    if (currentPage.value > 1) {
      currentPage.value--
      fetchProspects()
    }
  }

  function goToPage(page: number) {
    if (page >= 1 && page <= totalPages.value) {
      currentPage.value = page
      fetchProspects()
    }
  }

  return {
    // State
    prospects,
    currentProspect,
    vettingStatus,
    loading,
    error,
    currentPage,
    pageSize,
    totalProspects,
    statusFilter,
    sourceFilter,

    // Computed
    totalPages,
    prospectsByStatus,

    // Methods
    fetchProspects,
    fetchProspect,
    createProspect,
    updateProspect,
    submitApplication,
    fetchVettingStatus,
    approveProspect,
    rejectProspect,
    startVetting,
    convertToRenter,
    setStatusFilter,
    setSourceFilter,
    nextPage,
    previousPage,
    goToPage
  }
}
