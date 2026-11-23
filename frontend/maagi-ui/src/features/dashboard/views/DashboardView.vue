<template>
  <div v-if="isInitialLoading" class="min-h-screen flex items-center justify-center">
    <div class="text-center">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 mx-auto"></div>
      <p class="mt-4 text-gray-600">Loading dashboard...</p>
    </div>
  </div>

  <div v-else class="p-6">
    <div class="mb-8">
      <h1 class="text-2xl font-bold text-gray-900">{{ $t('navigation.dashboard.default') }}</h1>
      <p class="mt-1 text-sm text-gray-500">
        {{ $t('dashboard.welcome.default', { name: userFullName }) }}
      </p>
    </div>

    <!-- Onboarding Welcome Banner -->
    <OnboardingWelcomeBanner class="mb-8" />

      <!-- KPI Cards — Row 1: Portfolio, Leasing, Revenue Pulse -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6 mb-8">
        <!-- Portfolio Card (per-section routing: properties/occupancy → properties, owners → owners) -->
        <WideStatCard
          :title="$t('dashboard.kpi.portfolio.title')"
          icon="building"
          color="blue"
          :loading="statsLoading"
          :sections="portfolioSections"
        />

        <!-- Leasing Card (gated by leases:read) -->
        <router-link v-if="hasLeasesRead" :to="{ name: 'leases' }" class="block no-underline h-full">
          <WideStatCard
            :title="$t('dashboard.kpi.leasing.title')"
            icon="file-text"
            color="green"
            :loading="statsLoading"
            :sections="leasingSections"
          />
        </router-link>

        <!-- Revenue Pulse Card (gated by financial:read, vertical for long currency values) -->
        <router-link v-if="hasFinancialRead" :to="{ name: 'financial-overview' }" class="block no-underline h-full">
          <WideStatCard
            :title="$t('dashboard.kpi.revenuePulse.title')"
            icon="dollar-sign"
            color="purple"
            :loading="statsLoading"
            :sections="revenueSections"
            layout="vertical"
          />
        </router-link>
      </div>

      <!-- KPI Cards — Row 2: Engagement, Maintenance, Action Items -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6 mb-8">
        <!-- Engagement Donut Chart -->
        <router-link :to="{ name: 'engagements' }" class="block no-underline h-full">
          <EngagementDonutChart
            :data="engagementStats"
            :loading="statsLoading"
          />
        </router-link>

        <!-- Maintenance Card -->
        <router-link :to="{ name: 'agency-maintenance-requests' }" class="block no-underline h-full">
          <WideStatCard
            :title="$t('dashboard.kpi.maintenance.title')"
            icon="wrench"
            color="yellow"
            :loading="statsLoading"
            :sections="maintenanceKpiSections"
          />
        </router-link>

        <!-- Action Items Card -->
        <ActionItemsCard
          :engagement-stats="engagementStats"
          :arrears-count="kpiArrearsCount"
          :maintenance-pending="maintenanceAwaitingAction"
          :loading="statsLoading"
        />
      </div>

      <!-- Recent Activity -->
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <div class="card">
          <div class="px-6 py-4 border-b border-gray-200">
            <h3 class="text-lg font-medium text-gray-900">
              {{ $t('dashboard.recentActivity.title.default') }}
            </h3>
          </div>
          <div class="p-6">
            <div class="flow-root">
              <ul class="-mb-8">
                <li v-for="(item, index) in recentActivity" :key="index">
                  <div class="relative pb-8" :class="{ 'pb-0': index === recentActivity.length - 1 }">
                    <span
                      v-if="index !== recentActivity.length - 1"
                      class="absolute top-4 left-4 -ml-px h-full w-0.5 bg-gray-200"
                      aria-hidden="true"
                    />
                    <div class="relative flex space-x-3">
                      <div>
                        <span class="h-8 w-8 rounded-full flex items-center justify-center ring-8 ring-white"
                              :class="item.iconBg">
                          <component :is="item.icon" class="h-5 w-5 text-white" aria-hidden="true" />
                        </span>
                      </div>
                      <div class="flex min-w-0 flex-1 justify-between space-x-4 pt-1.5">
                        <div>
                          <p class="text-sm text-gray-500">{{ item.text }}</p>
                        </div>
                        <div class="whitespace-nowrap text-right text-sm text-gray-500">
                          {{ item.time }}
                        </div>
                      </div>
                    </div>
                  </div>
                </li>
              </ul>
            </div>
          </div>
        </div>

        <div class="card">
          <div class="px-6 py-4 border-b border-gray-200">
            <h3 class="text-lg font-medium text-gray-900">
              {{ $t('dashboard.quickActions.title.default') }}
            </h3>
          </div>
          <div class="p-6">
            <div class="space-y-4">
              <router-link
                :to="{ name: 'owners-create' }"
                class="block w-full btn-primary text-center"
              >
                <PlusIcon class="h-5 w-5 mr-2" />
                {{ $t('navigation.addOwner') }}
              </router-link>
              
              <router-link
                :to="{ name: 'properties-create' }"
                class="block w-full btn-outline text-center"
              >
                <BuildingOfficeIcon class="h-5 w-5 mr-2" />
                {{ $t('property.create') }}
              </router-link>
              
              <router-link
                :to="{ name: 'owners-list' }"
                class="block w-full btn-outline text-center"
              >
                <UsersIcon class="h-5 w-5 mr-2" />
                {{ $t('navigation.manageOwners') }}
              </router-link>
              
              <router-link
                :to="{ name: 'properties-list' }"
                class="block w-full btn-outline text-center"
              >
                <BuildingOfficeIcon class="h-5 w-5 mr-2" />
                {{ $t('property.listTitle') }}
              </router-link>
            </div>
          </div>
        </div>
      </div>
    </div>
</template>

<script setup lang="ts">
import { computed, ref, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  BuildingOfficeIcon,
  UsersIcon,
  WrenchScrewdriverIcon,
  CurrencyDollarIcon,
  PlusIcon,
  CheckCircleIcon,
  ExclamationTriangleIcon,
  ClockIcon,
  ArrowPathIcon,
  HomeModernIcon
} from '@heroicons/vue/24/outline'
import { useAuthStore } from '@/stores/auth'
import { useOwnerStore } from '@/stores/owner'
import { usePropertyStore } from '@/stores/property'
import { leaseApi } from '@/services/leaseApi'
import { financialApi } from '@/services/financialApi'
import { reportingApi } from '@/services/reportingApi'
// Testing consolidated WebSocket service (v2)
import { useDashboardRealtimeKPIs } from '@/composables/useDashboardRealtimeKPIs.v2'
import OwnerSelector from '@/shared/components/OwnerSelector.vue'
import type { OwnerSelectorItem } from '@/types/owner'
import OnboardingWelcomeBanner from '@/components/dashboard/OnboardingWelcomeBanner.vue'
import WideStatCard from '@/components/dashboard/WideStatCard.vue'
import EngagementDonutChart from '@/components/dashboard/EngagementDonutChart.vue'
import ActionItemsCard from '@/components/dashboard/ActionItemsCard.vue'
import type { EngagementKPIStats, AgencyFinancialStats } from '@/services/analyticsService'
// Lease widgets moved to LeaseDashboardView
import { getDefaultCurrency } from '@/utils/currency'

const { t } = useI18n()
const router = useRouter()
const authStore = useAuthStore()
const ownerStore = useOwnerStore()
const propertyStore = usePropertyStore()

// Real-time KPI updates via WebSocket
console.log('🎬 [DashboardView] About to call useDashboardRealtimeKPIs...')
const {
  isConnected: realtimeConnected,
  ownerCount: realtimeOwnerCount,
  propertyCount: realtimePropertyCount,
  renterCount: realtimeRenterCount,
  maintenanceCounts: realtimeMaintenanceCounts,
  monthlyRevenue: realtimeMonthlyRevenue,
  leaseStats: realtimeLeaseStats,
  connect: connectRealtime,
  disconnect: disconnectRealtime
} = useDashboardRealtimeKPIs()
console.log('✅ [DashboardView] useDashboardRealtimeKPIs returned successfully')

const isInitialLoading = ref(true)
const statsLoading = ref(true)

// Fallback values from API calls (when real-time is not available)
const fallbackOwnerCount = ref(0)
const activeOwnerCount = ref(0)
const inactiveOwnerCount = ref(0)
const propertiesWithLeases = ref(0)
const propertiesVacant = ref(0)
const fallbackPropertyCount = ref(0)
const fallbackActiveTenantsCount = ref(0)
const fallbackMaintenanceCount = ref(0)
const fallbackMonthlyRevenue = ref(0)

// Unit statistics from KPI API
const unitStats = ref({
  totalUnits: 0,
  occupiedUnits: 0,
  vacantUnits: 0,
  maintenanceUnits: 0,
  occupancyRate: 0
})

// Extended KPI state for Option C dashboard cards
const engagementStats = ref<EngagementKPIStats | undefined>(undefined)
const agencyFinancials = ref<AgencyFinancialStats | undefined>(undefined)
const kpiArrearsCount = ref(0)
const kpiLeaseCount = ref(0)

// Permission checking for RBAC-gated cards
const hasFinancialRead = computed(() => authStore.hasPermission('financial', 'read'))
const hasLeasesRead = computed(() => authStore.hasPermission('leases', 'read'))

// Currency formatter for financial values
const formatFinancialAmount = (amount: number, currency = getDefaultCurrency()): string => {
  return new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency,
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(amount)
}

// Computed sections for WideStatCard components
const portfolioSections = computed(() => [
  {
    id: 'owners',
    label: t('dashboard.kpi.portfolio.owners'),
    value: totalOwnersCount.value,
    subtitle: `${activeOwnerCount.value} ${t('dashboard.kpi.portfolio.active')} · ${inactiveOwnerCount.value} ${t('dashboard.kpi.portfolio.inactive')}`,
    route: { name: 'owners-list' }
  },
  {
    id: 'properties',
    label: t('dashboard.kpi.portfolio.properties'),
    value: totalPropertiesCount.value,
    subtitle: `${propertiesWithLeases.value} ${t('dashboard.kpi.portfolio.withLeases')} · ${propertiesVacant.value} ${t('dashboard.kpi.portfolio.vacant')}`,
    route: { name: 'properties-list' }
  },
  {
    id: 'occupancy',
    label: t('dashboard.kpi.portfolio.occupancy'),
    value: totalUnitsCount.value > 0
      ? `${occupancyRateFormatted.value}`
      : '0%',
    subtitle: `${occupiedUnitsCount.value} / ${totalUnitsCount.value} ${t('dashboard.kpi.portfolio.units')}`,
    route: { name: 'properties-list' }
  }
])

const leasingSections = computed(() => [
  {
    id: 'active-leases',
    label: t('dashboard.kpi.leasing.activeLeases'),
    value: kpiLeaseCount.value || realtimeLeaseStats.value?.activeLeases || 0,
    subtitle: `${activeTenantsCount.value} ${t('dashboard.kpi.leasing.renters')}`
  },
  {
    id: 'managed-units',
    label: t('dashboard.kpi.leasing.managedUnits'),
    value: totalUnitsCount.value,
    subtitle: `${occupiedUnitsCount.value} ${t('dashboard.kpi.leasing.occupied')} · ${vacantUnitsCount.value} ${t('dashboard.kpi.leasing.vacant')}`
  },
  {
    id: 'arrears',
    label: t('dashboard.kpi.leasing.inArrears'),
    value: kpiArrearsCount.value,
    badge: kpiArrearsCount.value > 0
      ? { text: `${kpiArrearsCount.value}`, variant: 'danger' as const }
      : undefined
  }
])

const revenueSections = computed(() => {
  const income = agencyFinancials.value?.mtdIncome
  const expenses = agencyFinancials.value?.mtdExpenses
  const balance = agencyFinancials.value?.netBalance
  return [
    {
      id: 'mtd-income',
      label: t('dashboard.kpi.revenuePulse.mtdIncome'),
      value: income ? formatFinancialAmount(income.amount, income.currency) : formatFinancialAmount(0)
    },
    {
      id: 'mtd-expenses',
      label: t('dashboard.kpi.revenuePulse.mtdExpenses'),
      value: expenses ? formatFinancialAmount(expenses.amount, expenses.currency) : formatFinancialAmount(0)
    },
    {
      id: 'net-balance',
      label: t('dashboard.kpi.revenuePulse.netBalance'),
      value: balance ? formatFinancialAmount(balance.amount, balance.currency) : formatFinancialAmount(0)
    }
  ]
})

const maintenanceKpiSections = computed(() => [
  {
    id: 'pending',
    label: t('dashboard.kpi.maintenance.pending'),
    value: maintenanceAwaitingAction.value,
    badge: maintenanceAwaitingAction.value > 0
      ? { text: `${maintenanceAwaitingAction.value}`, variant: 'warning' as const }
      : undefined
  },
  {
    id: 'in-progress',
    label: t('dashboard.kpi.maintenance.inProgress'),
    value: maintenanceInProgress.value
  },
  {
    id: 'completed',
    label: t('dashboard.kpi.maintenance.completed'),
    value: maintenanceCompleted.value
  }
])

const userFullName = computed(() => authStore.userFullName)

// Computed properties for dashboard stats - use real-time values if connected, fallback to API data
const totalOwnersCount = computed(() => {
  // If real-time is connected and has a value, use it
  if (realtimeConnected.value && realtimeOwnerCount.value > 0) {
    return realtimeOwnerCount.value
  }
  // Otherwise fall back to store value
  return ownerStore.totalOwners
})

const totalPropertiesCount = computed(() => {
  // If real-time is connected and has a value, use it
  if (realtimeConnected.value && realtimePropertyCount.value > 0) {
    return realtimePropertyCount.value
  }

  // Otherwise fall back to calculated value from stores
  const propertiesFromOwners = ownerStore.owners.reduce((total, owner) => {
    return total + (owner.properties_count || owner.propertiesCount || 0)
  }, 0)
  const propertiesFromStore = propertyStore.totalProperties
  return Math.max(propertiesFromOwners, propertiesFromStore)
})

const activeTenantsCount = computed(() => {
  // Use real-time renter count if available
  if (realtimeConnected.value && realtimeRenterCount.value > 0) {
    return realtimeRenterCount.value
  }
  return fallbackActiveTenantsCount.value
})

// Option A: Comprehensive Maintenance Tracking with 4 Metrics

// 1. Active Maintenance Requests (Awaiting Action) - submitted status
const maintenanceAwaitingAction = computed(() => {
  const connected = realtimeConnected.value
  const submitted = realtimeMaintenanceCounts.value.submitted || 0
  const fallback = fallbackMaintenanceCount.value

  console.log('🟡 [DashboardView] maintenanceAwaitingAction computed:', {
    connected,
    submitted,
    fallback,
    finalValue: connected ? submitted : fallback
  })

  return connected ? submitted : fallback
})

// 2. In Progress (Being Resolved) - in_progress status
const maintenanceInProgress = computed(() => {
  const connected = realtimeConnected.value
  const inProgress = realtimeMaintenanceCounts.value.in_progress || 0

  console.log('🔵 [DashboardView] maintenanceInProgress computed:', {
    connected,
    inProgress,
    finalValue: inProgress
  })

  return inProgress
})

// 3. Completed (All Time) - completed status
const maintenanceCompleted = computed(() => {
  const connected = realtimeConnected.value
  const completed = realtimeMaintenanceCounts.value.completed || 0

  console.log('🟢 [DashboardView] maintenanceCompleted computed:', {
    connected,
    completed,
    finalValue: completed
  })

  return completed
})

// 4. Total Active Requests (Awaiting + In Progress)
const maintenanceTotalActive = computed(() => {
  return maintenanceAwaitingAction.value + maintenanceInProgress.value
})

// ===== Unit-Level KPIs =====
// Uses actual unit statistics from the KPI dashboard API (unit_stats field)

// Total units count - from backend aggregate
const totalUnitsCount = computed(() => {
  return unitStats.value.totalUnits || 0
})

// Occupied units - units with status 'rented'
const occupiedUnitsCount = computed(() => {
  return unitStats.value.occupiedUnits || 0
})

// Vacant units - units with status 'available'
const vacantUnitsCount = computed(() => {
  return unitStats.value.vacantUnits || 0
})

// Units under maintenance - units with status 'maintenance' or 'renovation'
const unitsUnderMaintenance = computed(() => {
  return unitStats.value.maintenanceUnits || 0
})

// Occupancy rate formatted as percentage (from backend calculation)
const occupancyRateFormatted = computed(() => {
  const rate = unitStats.value.occupancyRate || 0
  return `${rate.toFixed(1)}%`
})

const monthlyRevenue = computed(() => {
  // Use real-time revenue if available
  if (realtimeConnected.value && realtimeMonthlyRevenue.value.amount > 0) {
    return realtimeMonthlyRevenue.value.amount
  }
  return fallbackMonthlyRevenue.value
})

// Currency formatter
const formatCurrency = (amount: number): string => {
  return new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency: getDefaultCurrency(),
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(amount)
}


// Fetch dashboard statistics (initialize real-time values with current data)
const fetchDashboardStats = async () => {
  statsLoading.value = true

  try {
    // Fetch KPI dashboard data
    const kpiData = await reportingApi.getKPIDashboard()

    // Initialize WebSocket reactive refs with current KPI data
    // This ensures the dashboard shows data immediately before WebSocket updates arrive
    realtimeOwnerCount.value = kpiData.owner_count || 0
    activeOwnerCount.value = kpiData.active_owner_count || 0
    inactiveOwnerCount.value = kpiData.inactive_owner_count || 0
    realtimePropertyCount.value = kpiData.property_count || 0
    propertiesWithLeases.value = kpiData.properties_with_leases || 0
    propertiesVacant.value = kpiData.properties_vacant || 0
    realtimeRenterCount.value = kpiData.renter_count || 0

    // Update the maintenance counts object directly
    realtimeMaintenanceCounts.value.submitted = kpiData.maintenance_count?.submitted || 0
    realtimeMaintenanceCounts.value.in_progress = kpiData.maintenance_count?.in_progress || 0
    realtimeMaintenanceCounts.value.completed = kpiData.maintenance_count?.completed || 0

    realtimeMonthlyRevenue.value = {
      amount: kpiData.revenue?.amount || 0,
      currency: kpiData.revenue?.currency || getDefaultCurrency()
    }

    // Initialize lease stats if provided by backend KPI endpoint
    if (kpiData.lease_stats) {
      realtimeLeaseStats.value = {
        totalLeases: kpiData.lease_stats.total_leases || 0,
        activeLeases: kpiData.lease_stats.active_leases || 0,
        draftLeases: kpiData.lease_stats.draft_leases || 0,
        expiringLeases: kpiData.lease_stats.expiring_leases || 0,
        expiredLeases: kpiData.lease_stats.expired_leases || 0,
        terminatedLeases: kpiData.lease_stats.terminated_leases || 0,
        totalMonthlyRent: kpiData.lease_stats.total_monthly_rent || 0,
        averageRent: kpiData.lease_stats.average_rent || 0,
        occupancyRate: kpiData.lease_stats.occupancy_rate || 0,
        renewalRate: kpiData.lease_stats.renewal_rate || 0
      }
    } else {
      // Fallback: Fetch lease stats from dedicated endpoint
      try {
        const leaseStatsData = await leaseApi.getLeaseStatistics()
        console.log('📊 [DashboardView] Lease stats from API:', leaseStatsData)
        realtimeLeaseStats.value = {
          totalLeases: leaseStatsData.total || 0,
          activeLeases: leaseStatsData.active || 0,
          draftLeases: leaseStatsData.draft || 0,
          expiringLeases: leaseStatsData.expiringSoon || 0,
          expiredLeases: leaseStatsData.expired || 0,
          terminatedLeases: leaseStatsData.terminated || 0,
          totalMonthlyRent: leaseStatsData.totalMonthlyRent || 0,
          averageRent: leaseStatsData.averageRentAmount || 0,
          occupancyRate: leaseStatsData.occupancyRate || 0,
          renewalRate: leaseStatsData.renewalRate || 0
        }
      } catch (leaseError) {
        console.warn('📊 [DashboardView] Failed to fetch lease stats:', leaseError)
      }
    }

    // Also update fallback values for components that might use them
    fallbackOwnerCount.value = kpiData.owner_count || 0
    fallbackPropertyCount.value = kpiData.property_count || 0
    fallbackActiveTenantsCount.value = kpiData.renter_count || 0
    fallbackMaintenanceCount.value = kpiData.maintenance_count?.submitted || 0
    fallbackMonthlyRevenue.value = kpiData.revenue?.amount || 0

    // Initialize unit statistics from KPI endpoint
    if (kpiData.unit_stats) {
      unitStats.value = {
        totalUnits: kpiData.unit_stats.total_units || 0,
        occupiedUnits: kpiData.unit_stats.occupied_units || 0,
        vacantUnits: kpiData.unit_stats.vacant_units || 0,
        maintenanceUnits: kpiData.unit_stats.maintenance_units || 0,
        occupancyRate: kpiData.unit_stats.occupancy_rate || 0
      }
      console.log('🏠 [DashboardView] Unit stats loaded:', unitStats.value)
    }

    // Populate extended KPI stats for Option C cards
    if (kpiData.engagement_stats) {
      engagementStats.value = {
        total: kpiData.engagement_stats.total,
        byStatus: kpiData.engagement_stats.by_status || {},
        byType: kpiData.engagement_stats.by_type || {},
        byTypeAndStatus: kpiData.engagement_stats.by_type_and_status || {},
        expiringSoon: kpiData.engagement_stats.expiring_soon,
        draftsCount: kpiData.engagement_stats.drafts_count
      }
    }
    if (kpiData.agency_financials) {
      agencyFinancials.value = {
        netBalance: kpiData.agency_financials.net_balance,
        mtdIncome: kpiData.agency_financials.mtd_income,
        mtdExpenses: kpiData.agency_financials.mtd_expenses
      }
    }
    kpiArrearsCount.value = kpiData.arrears_count || 0
    kpiLeaseCount.value = kpiData.lease_count || 0

    console.log('📊 Dashboard KPI stats loaded and WebSocket values initialized:', {
      owners: realtimeOwnerCount.value,
      properties: realtimePropertyCount.value,
      activeTenants: realtimeRenterCount.value,
      maintenanceCounts: {
        submitted: realtimeMaintenanceCounts.value.submitted,
        in_progress: realtimeMaintenanceCounts.value.in_progress,
        completed: realtimeMaintenanceCounts.value.completed
      },
      revenue: realtimeMonthlyRevenue.value,
      leaseStats: realtimeLeaseStats.value
    })
  } catch (error) {
    console.error('Error fetching KPI dashboard stats:', error)
  } finally {
    statsLoading.value = false
  }
}

// Check if user is a tenant and redirect to tenant dashboard
onMounted(async () => {
  console.log('📊 [DashboardView] onMounted START')

  // Set a maximum timeout for loading - if something hangs, show the dashboard anyway
  // Using a separate flag to track if we've already shown the dashboard
  let hasCompletedLoading = false
  const loadingTimeout = setTimeout(() => {
    if (!hasCompletedLoading && isInitialLoading.value) {
      console.warn('📊 [DashboardView] Loading timeout reached after 5s, showing dashboard anyway')
      isInitialLoading.value = false
      statsLoading.value = false
      hasCompletedLoading = true
    }
  }, 5000) // 5 second timeout (reduced from 10)

  try {
    // Wait a moment for auth store to be fully initialized
    await new Promise(resolve => setTimeout(resolve, 100))
    console.log('📊 [DashboardView] Auth wait complete')

    const user = authStore.user
    const primaryRole = authStore.primaryRole
    console.log('📊 Dashboard: Checking user for redirect, user exists:', !!user)
    if (user) {
      console.log('🔍 Dashboard redirect check:', {
        email: user.email,
        uiProfile: primaryRole?.uiProfile,
        roles: user.roles?.map(r => typeof r === 'string' ? r : r.name)
      })

      // Redirect users to their role-appropriate dashboard based on UI profile.
      // This is critical for security: non-agency users must NOT see agency-level data.
      const uiProfile = primaryRole?.uiProfile
      if (uiProfile) {
        const profileRedirects: Record<string, string> = {
          'ADMIN_DASHBOARD': 'system-overview',
          'OWNER_PORTAL': 'owner-portal-home',
          'RENTER_PORTAL': 'renter-dashboard',
          'FINANCIAL_DASHBOARD': 'financial-overview',
          // AGENCY_DASHBOARD and PROPERTY_DASHBOARD stay on this dashboard
        }
        const targetRoute = profileRedirects[uiProfile]
        if (targetRoute) {
          console.log(`🚀 Redirecting ${uiProfile} user to ${targetRoute}`)
          await router.push({ name: targetRoute })
          return
        }
      }

      // Fallback: check legacy role names and userType for users without a uiProfile
      const userRoles = user.roles || []
      const isSystemAdmin = userRoles.some(role => {
        const roleName = typeof role === 'string' ? role : role.name
        return roleName === 'System Admin' ||
               roleName === 'System Administrator' ||
               roleName === 'admin' ||
               roleName === 'system_admin'
      })

      if (isSystemAdmin) {
        console.log('🚀 Redirecting role-based admin to system overview')
        await router.push({ name: 'system-overview' })
        return
      }

      if (user.userType === 'tenant' || user.userType === 'renter') {
        await router.push({ name: 'renter-dashboard' })
        return
      }

      if (user.userType === 'owner' || user.userType === 'property_owner') {
        await router.push({ name: 'owner-portal-home' })
        return
      }

      if (user.userType === 'finance_manager') {
        await router.push({ name: 'financial-overview' })
        return
      }

      // Then check other roles if user_type is not set
      const isTenant = userRoles.some(role => {
        const roleName = typeof role === 'string' ? role : role.name
        return roleName === 'Tenant' ||
               roleName === 'Renter' ||
               roleName === 'tenant'
      })

      if (isTenant) {
        await router.push({ name: 'renter-dashboard' })
        return
      }

      const isOwner = userRoles.some(role => {
        const roleName = typeof role === 'string' ? role : role.name
        return roleName === 'Property Owner' ||
               roleName === 'Owner' ||
               roleName === 'property_owner' ||
               roleName === 'owner'
      })

      if (isOwner) {
        await router.push({ name: 'owner-portal-home' })
        return
      }

      const isFinancialManager = userRoles.some(role => {
        const roleName = typeof role === 'string' ? role : role.name
        return roleName === 'Finance Manager' ||
               roleName === 'Financial Manager' ||
               roleName === 'finance_manager'
      })

      if (isFinancialManager) {
        await router.push({ name: 'financial-overview' })
        return
      }
    }

    // After role checks, fetch dashboard data
    // Use Promise.allSettled to prevent one failure from blocking others
    // Add individual timeouts to prevent any single fetch from blocking
    const withTimeout = <T>(promise: Promise<T>, name: string, ms = 5000): Promise<T> => {
      return Promise.race([
        promise,
        new Promise<T>((_, reject) =>
          setTimeout(() => reject(new Error(`${name} timed out after ${ms}ms`)), ms)
        )
      ])
    }

    console.log('📊 [DashboardView] No redirect needed, starting data fetches...')

    // Start fetches but don't block on them - they have their own timeouts
    // If they complete, great. If not, the 5s master timeout will show the dashboard anyway
    Promise.allSettled([
      withTimeout(ownerStore.fetchOwners(), 'fetchOwners'),
      withTimeout(propertyStore.fetchProperties(), 'fetchProperties'),
      withTimeout(fetchDashboardStats(), 'fetchDashboardStats')
    ]).then(results => {
      console.log('📊 [DashboardView] All data fetches completed')
      results.forEach((result, index) => {
        const names = ['fetchOwners', 'fetchProperties', 'fetchDashboardStats']
        if (result.status === 'rejected') {
          console.warn(`📊 [DashboardView] ${names[index]} failed:`, result.reason)
        } else {
          console.log(`📊 [DashboardView] ${names[index]} succeeded`)
        }
      })
    })

    // Log real-time connection status
    console.log('📊 [DashboardView] Real-time connection status:', {
      connected: realtimeConnected.value,
      ownerCount: realtimeOwnerCount.value,
      propertyCount: realtimePropertyCount.value,
      renterCount: realtimeRenterCount.value
    })

  } catch (error) {
    console.warn('📊 [DashboardView] Dashboard initialization failed:', error)
  } finally {
    console.log('📊 [DashboardView] Finally block - setting loading to false')
    // Clear the timeout since we finished loading
    clearTimeout(loadingTimeout)
    // Always set loading to false, even if there were errors
    if (!hasCompletedLoading) {
      isInitialLoading.value = false
      hasCompletedLoading = true
    }
  }
})

// Cleanup: Note that useDashboardRealtimeKPIs is a singleton, so we don't disconnect on unmount
// The WebSocket stays connected for the entire session
onUnmounted(() => {
  console.log('📊 Dashboard view unmounted (WebSocket remains connected)')
})

const canAccessUsers = computed(() => 
  authStore.hasPermission('users', 'read')
)

const recentActivity = [
  {
    icon: CheckCircleIcon,
    iconBg: 'bg-success-500',
    text: 'New tenant moved into Apartment 4B',
    time: '2 hours ago'
  },
  {
    icon: ExclamationTriangleIcon,
    iconBg: 'bg-warning-500',
    text: 'Maintenance request submitted for Unit 12',
    time: '4 hours ago'
  },
  {
    icon: BuildingOfficeIcon,
    iconBg: 'bg-primary-500',
    text: 'Property listing updated for 123 Main St',
    time: '1 day ago'
  }
]

// Owner Selector Event Handlers
const handleOwnerSelect = (owner: OwnerSelectorItem) => {
  console.log('Selected owner:', owner)
}

const handleToggleFavorite = (owner: OwnerSelectorItem) => {
  console.log('Toggled favorite for owner:', owner)
}

const handleOwnerLoading = (isLoading: boolean) => {
  console.log('Owner selector loading:', isLoading)
}

const handleOwnerError = (error: string | null) => {
  console.log('Owner selector error:', error)
}
</script>