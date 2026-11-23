import { ref, computed, onMounted, onUnmounted } from 'vue'
import { apiClient } from '@/services/apiClient'
import { useAuthStore } from '@/stores/auth'
import { useRolePermissions } from '@/composables/useRolePermissions'

interface MaintenanceStats {
  total: number
  active: number
  submitted: number
  inProgress: number
  completed: number
}

const maintenanceStats = ref<MaintenanceStats>({
  total: 0,
  active: 0,
  submitted: 0,
  inProgress: 0,
  completed: 0
})

const isLoading = ref(false)
const error = ref<string | null>(null)

// Refresh interval (5 minutes)
const REFRESH_INTERVAL = 5 * 60 * 1000
let refreshTimer: NodeJS.Timeout | null = null

export function useMaintenance() {
  const authStore = useAuthStore()
  const { isRenter } = useRolePermissions()

  const fetchMaintenanceStats = async () => {
    try {
      isLoading.value = true
      error.value = null

      // Fetch with higher limit to get more accurate counts
      const response = await apiClient.get('/maintenance/requests?limit=100')

      const responseData = response.data
      let data = responseData?.data

      // If data is not in standard wrapper, try to use response.data directly
      if (!data && responseData && (responseData.requests || responseData.items || Array.isArray(responseData))) {
        data = responseData
      }

      if (!data) {
        return
      }

      // Handle different possible response structures
      // API returns { requests: [...], total: N } or { data: [...], meta: {...} }
      let requests: any[] = []
      if (Array.isArray(data?.requests)) {
        requests = data.requests
      } else if (Array.isArray(data?.items)) {
        requests = data.items
      } else if (Array.isArray(data?.data)) {
        requests = data.data
      } else if (Array.isArray(data)) {
        requests = data
      }

      // Filter by requestor_id for renter users only
      // Backend uses requestor_id field (not reported_by)
      // Agency/property managers should see all requests
      if (isRenter.value) {
        const userId = authStore.user?.id
        if (userId) {
          requests = requests.filter((item: any) => item.requestor_id === userId)
        }
      }

      // Use filtered count
      maintenanceStats.value.total = requests.length

      // Count active requests - aligned with backend MaintenanceRequestStatus
      // Active = any non-terminal status (not completed, cancelled, or rejected)
      const activeStatuses = ['submitted', 'reviewing', 'assessing', 'approved', 'assigned', 'scheduled', 'in_progress', 'on_hold', 'follow_up']
      maintenanceStats.value.active = requests.filter((item: any) =>
        activeStatuses.includes(item.status)
      ).length

      maintenanceStats.value.submitted = requests.filter((item: any) =>
        item.status === 'submitted'
      ).length

      maintenanceStats.value.inProgress = requests.filter((item: any) =>
        item.status === 'in_progress'
      ).length

      maintenanceStats.value.completed = requests.filter((item: any) =>
        item.status === 'completed'
      ).length
    } catch (err: any) {
      console.error('Error fetching maintenance stats:', err)
      error.value = err.message || 'Failed to load maintenance statistics'
    } finally {
      isLoading.value = false
    }
  }

  const startAutoRefresh = () => {
    if (refreshTimer) {
      clearInterval(refreshTimer)
    }
    refreshTimer = setInterval(fetchMaintenanceStats, REFRESH_INTERVAL)
  }

  const stopAutoRefresh = () => {
    if (refreshTimer) {
      clearInterval(refreshTimer)
      refreshTimer = null
    }
  }

  const refreshStats = () => {
    fetchMaintenanceStats()
  }

  // Computed values
  const activeCount = computed(() => maintenanceStats.value.active)
  const totalCount = computed(() => maintenanceStats.value.total)
  const submittedCount = computed(() => maintenanceStats.value.submitted)
  const inProgressCount = computed(() => maintenanceStats.value.inProgress)
  const completedCount = computed(() => maintenanceStats.value.completed)

  return {
    // State
    maintenanceStats: maintenanceStats.value,
    isLoading,
    error,
    
    // Computed
    activeCount,
    totalCount,
    submittedCount,
    inProgressCount,
    completedCount,
    
    // Methods
    fetchMaintenanceStats,
    refreshStats,
    startAutoRefresh,
    stopAutoRefresh
  }
}

// Global maintenance management
export function useMaintenanceManager() {
  // Get composable instance once (shares module-level state)
  const maintenance = useMaintenance()

  onMounted(() => {
    maintenance.fetchMaintenanceStats()
    maintenance.startAutoRefresh()
  })

  onUnmounted(() => {
    maintenance.stopAutoRefresh()
  })

  return maintenance
}