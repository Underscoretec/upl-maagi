import { defineStore } from 'pinia'
import { ref, computed, watch } from 'vue'
import { useOwnerStore } from './owner'
import { usePropertyStore } from './property'

export interface BadgeCount {
  pendingApplications: number
  activeRenters: number
  maintenanceRequests: number
  newClients: number
  hotLeads: number
  closingDeals: number
  staffAlerts: number
  overduePayments: number
  leaseRenewals: number
  propertyVacancies: number
  documentsPending: number
  systemNotifications: number
}

export interface BadgeCountState {
  counts: BadgeCount
  lastUpdated: Record<string, Date>
  isLoading: boolean
  refreshInterval: number
}

export const useBadgeCountStore = defineStore('badgeCount', () => {
  // State
  const counts = ref<BadgeCount>({
    pendingApplications: 0,
    activeRenters: 0,
    maintenanceRequests: 0,
    newClients: 0,
    hotLeads: 0,
    closingDeals: 0,
    staffAlerts: 0,
    overduePayments: 0,
    leaseRenewals: 0,
    propertyVacancies: 0,
    documentsPending: 0,
    systemNotifications: 0
  })

  const lastUpdated = ref<Record<string, Date>>({})
  const isLoading = ref(false)
  const refreshInterval = ref(30000) // 30 seconds

  // Getters
  const totalPendingTasks = computed(() => {
    return counts.value.pendingApplications +
           counts.value.maintenanceRequests +
           counts.value.overduePayments +
           counts.value.documentsPending
  })

  const urgentCount = computed(() => {
    return counts.value.overduePayments +
           counts.value.staffAlerts +
           counts.value.systemNotifications
  })

  // Use real data from stores for property-owners and properties
  const sectionCounts = computed(() => {
    // Get real counts from stores (will be 0 if stores haven't loaded yet)
    let ownerCount = 0
    let propertyCount = 0

    try {
      const ownerStore = useOwnerStore()
      ownerCount = ownerStore.totalOwners || 0
    } catch {
      // Store might not be available yet
    }

    try {
      const propertyStore = usePropertyStore()
      propertyCount = propertyStore.properties?.length || 0
    } catch {
      // Store might not be available yet
    }

    return {
      'property-owners': {
        total: ownerCount,
        urgent: 0
      },
      'properties': {
        total: propertyCount,
        urgent: 0
      },
      'renter-management': {
        total: counts.value.pendingApplications + counts.value.activeRenters,
        urgent: counts.value.pendingApplications
      },
      'sales-management': {
        total: counts.value.hotLeads + counts.value.closingDeals,
        urgent: counts.value.closingDeals
      },
      'operations': {
        total: counts.value.staffAlerts,
        urgent: counts.value.staffAlerts
      }
    }
  })

  // Actions
  const updateCounts = async (newCounts: Partial<BadgeCount>) => {
    isLoading.value = true
    try {
      // Simulate API delay for real-world usage
      await new Promise(resolve => setTimeout(resolve, 100))

      Object.assign(counts.value, newCounts)

      // Update timestamp for changed counts
      for (const [key, value] of Object.entries(newCounts)) {
        if (value !== undefined) {
          lastUpdated.value[key] = new Date()
        }
      }
    } catch (error) {
      console.error('Failed to update badge counts:', error)
    } finally {
      isLoading.value = false
    }
  }

  const updateSingleCount = async (key: keyof BadgeCount, value: number) => {
    await updateCounts({ [key]: value })
  }

  const incrementCount = async (key: keyof BadgeCount, increment = 1) => {
    const newValue = counts.value[key] + increment
    await updateSingleCount(key, Math.max(0, newValue))
  }

  const decrementCount = async (key: keyof BadgeCount, decrement = 1) => {
    const newValue = counts.value[key] - decrement
    await updateSingleCount(key, Math.max(0, newValue))
  }

  const refreshAllCounts = async () => {
    isLoading.value = true
    try {
      // Property owners and properties counts come from their respective stores
      // (handled in sectionCounts computed property)
      // Other counts would come from real APIs - for now set to 0
      const realCounts: BadgeCount = {
        pendingApplications: 0,
        activeRenters: 0,
        maintenanceRequests: 0,
        newClients: 0, // Not used - owner count comes from ownerStore
        hotLeads: 0,
        closingDeals: 0,
        staffAlerts: 0,
        overduePayments: 0,
        leaseRenewals: 0,
        propertyVacancies: 0, // Not used - property count comes from propertyStore
        documentsPending: 0,
        systemNotifications: 0
      }

      await updateCounts(realCounts)
    } catch (error) {
      console.error('Failed to refresh badge counts:', error)
    } finally {
      isLoading.value = false
    }
  }

  const startAutoRefresh = () => {
    const intervalId = setInterval(refreshAllCounts, refreshInterval.value)
    return intervalId
  }

  const getCountForSection = (sectionId: string) => {
    return sectionCounts.value[sectionId as keyof typeof sectionCounts.value] || { total: 0, urgent: 0 }
  }

  const getLastUpdated = (key: keyof BadgeCount) => {
    return lastUpdated.value[key] || null
  }

  const resetCounts = () => {
    counts.value = {
      pendingApplications: 0,
      activeRenters: 0,
      maintenanceRequests: 0,
      newClients: 0,
      hotLeads: 0,
      closingDeals: 0,
      staffAlerts: 0,
      overduePayments: 0,
      leaseRenewals: 0,
      propertyVacancies: 0,
      documentsPending: 0,
      systemNotifications: 0
    }
    lastUpdated.value = {}
  }

  return {
    // State
    counts,
    lastUpdated,
    isLoading,
    refreshInterval,

    // Getters
    totalPendingTasks,
    urgentCount,
    sectionCounts,

    // Actions
    updateCounts,
    updateSingleCount,
    incrementCount,
    decrementCount,
    refreshAllCounts,
    startAutoRefresh,
    getCountForSection,
    getLastUpdated,
    resetCounts
  }
})