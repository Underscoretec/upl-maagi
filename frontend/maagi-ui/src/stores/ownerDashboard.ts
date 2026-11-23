import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { ownerPortalService } from '@/services/ownerPortalService'

export interface MonthlyDataPoint {
  month: string
  value: number
}

export interface PropertyPerformanceRow {
  propertyId: string
  propertyName: string
  totalUnits: number
  occupiedUnits: number
  occupancyRate: number
  monthlyRent: number
  collected: number
  yield: number
}

export const useOwnerDashboardStore = defineStore('ownerDashboard', () => {
  // KPIs
  const totalProperties = ref(0)
  const occupancyRate = ref(0)
  const monthlyRevenue = ref(0)
  const netIncome = ref(0)
  const unreadMessages = ref(0)
  const hasTaxEngagement = ref(false)

  // Analytics
  const revenueTrend = ref<MonthlyDataPoint[]>([])
  const occupancyTrend = ref<MonthlyDataPoint[]>([])
  const propertyPerformance = ref<PropertyPerformanceRow[]>([])

  // Activity feed
  const recentActivities = ref<any[]>([])

  // State
  const isInitialized = ref(false)
  const isLoading = ref(false)
  const error = ref<string | null>(null)

  // Computed
  const hasError = computed(() => error.value !== null)

  async function initialize() {
    if (isInitialized.value) return
    isLoading.value = true
    error.value = null

    try {
      const [home, agreements, analytics] = await Promise.all([
        ownerPortalService.getMyHome(),
        ownerPortalService.getMyAgreements(),
        ownerPortalService.getMyAnalytics().catch(() => null),
      ])

      // Populate KPIs from home dashboard response
      if (home) {
        totalProperties.value = home.owner_profile?.total_properties ?? 0
        monthlyRevenue.value = home.financial_summary?.current_balance?.amount ?? 0
        netIncome.value = home.financial_summary?.net_income?.amount ?? 0
        unreadMessages.value = home.alerts?.unread_messages ?? 0
        recentActivities.value = home.recent_activities ?? []
      }

      // Populate analytics (revenue/occupancy trends, property performance)
      if (analytics) {
        occupancyRate.value = analytics.occupancy_rate ?? 0
        if (analytics.revenue_trend) revenueTrend.value = analytics.revenue_trend
        if (analytics.occupancy_trend) occupancyTrend.value = analytics.occupancy_trend
        if (analytics.monthly_revenue !== undefined) monthlyRevenue.value = analytics.monthly_revenue
        if (analytics.property_performance) propertyPerformance.value = analytics.property_performance
      }

      // Determine whether the owner has an active tax management engagement
      if (agreements?.data) {
        hasTaxEngagement.value = agreements.data.some(
          (a: any) => a.agreement_type === 'tax' && a.status === 'active'
        )
      }

      isInitialized.value = true
    } catch (err: any) {
      error.value = err.message || 'Failed to load dashboard'
    } finally {
      isLoading.value = false
    }
  }

  /**
   * Apply a dashboard-update SSE payload to KPI state.
   * Only fields present in the payload are updated.
   */
  function applyDashboardUpdate(data: any) {
    if (data.totalProperties !== undefined) totalProperties.value = data.totalProperties
    if (data.occupancyRate !== undefined) occupancyRate.value = data.occupancyRate
    if (data.monthlyRevenue !== undefined) monthlyRevenue.value = data.monthlyRevenue
    if (data.netIncome !== undefined) netIncome.value = data.netIncome
    if (data.unreadMessages !== undefined) unreadMessages.value = data.unreadMessages
  }

  /**
   * Prepend a new activity to the feed, capping the list at 20 entries.
   */
  function addActivity(activity: any) {
    recentActivities.value.unshift(activity)
    if (recentActivities.value.length > 20) {
      recentActivities.value.pop()
    }
  }

  function $reset() {
    totalProperties.value = 0
    occupancyRate.value = 0
    monthlyRevenue.value = 0
    netIncome.value = 0
    unreadMessages.value = 0
    hasTaxEngagement.value = false
    revenueTrend.value = []
    occupancyTrend.value = []
    propertyPerformance.value = []
    recentActivities.value = []
    isInitialized.value = false
    isLoading.value = false
    error.value = null
  }

  return {
    // State (mutable refs — callers should treat them as read-only by convention)
    totalProperties,
    occupancyRate,
    monthlyRevenue,
    netIncome,
    unreadMessages,
    hasTaxEngagement,
    revenueTrend,
    occupancyTrend,
    propertyPerformance,
    recentActivities,
    isInitialized,
    isLoading,
    error,

    // Computed
    hasError,

    // Actions
    initialize,
    applyDashboardUpdate,
    addActivity,
    $reset,
  }
})
