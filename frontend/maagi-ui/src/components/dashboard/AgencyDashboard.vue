<!--
  AgencyDashboard Component
  
  Main container for the Agency Dashboard with SmartRoleWrapper integration,
  performance monitoring, and comprehensive role-based access control.
  Serves as the primary layout for all agency management functionality.
-->
<template>
  <SmartRoleWrapper
    component="main"
    :adaptive-classes="true"
    :adaptive-props="true"
    layout-mode="dashboard"
    performance-mode="optimized"
    :requires-ui-profiles="['AGENCY_DASHBOARD']"
    :requires-permissions="['agency:access']"
    class="agency-dashboard"
    :aria-label="$t('dashboard.accessibility.agencyDashboard')"
    @role-adapted="onRoleAdapted"
    @performance-update="onPerformanceUpdate"
  >
    <!-- Dashboard Loading State -->
    <div
      v-if="isLoading"
      class="dashboard-loading"
      :aria-label="$t('common.loading')"
    >
      <div class="loading-container">
        <div class="loading-spinner" />
        <p class="loading-text">{{ $t('dashboard.loading.initializing') }}</p>
        <div class="loading-progress">
          <div class="progress-bar" :style="{ width: `${loadingProgress}%` }" />
        </div>
      </div>
    </div>

    <!-- Main Dashboard Layout -->
    <div
      v-else
      class="dashboard-layout"
      :class="{
        'layout-desktop': isDesktop,
        'layout-tablet': isTablet,
        'layout-mobile': isMobile,
        'navigation-collapsed': navigationCollapsed
      }"
    >
      <!-- Dashboard Navigation -->
      <AdaptiveNavigation
        :show-quick-actions="true"
        :show-performance-metrics="showPerformanceMetrics"
        :collapsible="true"
        :default-collapsed="isMobile"
        class="dashboard-navigation"
        @navigation-changed="onNavigationChanged"
        @quick-action-executed="onQuickActionExecuted"
        @performance-update="onNavigationPerformanceUpdate"
      />

      <!-- Dashboard Content Area -->
      <div class="dashboard-content">
        <!-- Dashboard Header -->
        <header class="dashboard-header">
          <div class="header-content">
            <!-- Page Title and Breadcrumbs -->
            <div class="header-title-section">
              <h1 class="dashboard-title">
                {{ currentPageTitle }}
              </h1>
              <nav class="dashboard-breadcrumbs" aria-label="Breadcrumb">
                <ol class="breadcrumb-list">
                  <li
                    v-for="(crumb, index) in breadcrumbs"
                    :key="crumb.id"
                    class="breadcrumb-item"
                    :class="{ 'breadcrumb-active': index === breadcrumbs.length - 1 }"
                  >
                    <router-link
                      v-if="crumb.route && index < breadcrumbs.length - 1"
                      :to="crumb.route"
                      class="breadcrumb-link"
                    >
                      {{ $t(crumb.labelKey) }}
                    </router-link>
                    <span v-else class="breadcrumb-current">
                      {{ $t(crumb.labelKey) }}
                    </span>
                    <Icon
                      v-if="index < breadcrumbs.length - 1"
                      name="chevron-right"
                      class="breadcrumb-separator"
                      :aria-hidden="true"
                    />
                  </li>
                </ol>
              </nav>
            </div>

            <!-- Dashboard Actions -->
            <div class="header-actions">
              <!-- Global Search -->
              <div class="search-container">
                <div class="search-input-wrapper">
                  <Icon name="search" class="search-icon" :aria-hidden="true" />
                  <input
                    v-model="searchQuery"
                    type="search"
                    class="search-input"
                    :placeholder="$t('dashboard.search.placeholder')"
                    :aria-label="$t('dashboard.search.ariaLabel')"
                    @input="onSearchInput"
                    @keydown.enter="onSearchEnter"
                  />
                  <button
                    v-if="searchQuery"
                    type="button"
                    class="search-clear"
                    :aria-label="$t('dashboard.search.clear')"
                    @click="clearSearch"
                  >
                    <Icon name="x" class="w-4 h-4" />
                  </button>
                </div>
                <!-- Search Suggestions -->
                <div
                  v-if="searchSuggestions.length > 0"
                  class="search-suggestions"
                >
                  <button
                    v-for="suggestion in searchSuggestions"
                    :key="suggestion.id"
                    type="button"
                    class="suggestion-item"
                    @click="selectSuggestion(suggestion)"
                  >
                    <Icon :name="suggestion.icon" class="suggestion-icon" />
                    <span class="suggestion-text">{{ suggestion.text }}</span>
                    <span class="suggestion-type">{{ $t(suggestion.typeKey) }}</span>
                  </button>
                </div>
              </div>

              <!-- User Profile Menu -->
              <div class="profile-menu">
                <button
                  type="button"
                  class="profile-trigger"
                  :aria-label="$t('dashboard.userMenu.ariaLabel')"
                  @click="toggleUserMenu"
                >
                  <div class="profile-avatar">
                    {{ userInitials }}
                  </div>
                  <Icon
                    name="chevron-down"
                    class="profile-chevron"
                    :class="{ 'chevron-up': userMenuOpen }"
                  />
                </button>
                
                <!-- User Menu Dropdown -->
                <div
                  v-if="userMenuOpen"
                  class="user-menu-dropdown"
                  @click.stop
                >
                  <div class="menu-user-info">
                    <div class="menu-avatar">{{ userInitials }}</div>
                    <div class="menu-user-details">
                      <p class="menu-user-name">{{ userName }}</p>
                      <p class="menu-user-role">{{ userRoleLabel }}</p>
                    </div>
                  </div>
                  <hr class="menu-separator" />
                  <nav class="menu-nav">
                    <button
                      v-for="item in userMenuItems"
                      :key="item.id"
                      type="button"
                      class="menu-item"
                      @click="executeMenuItem(item)"
                    >
                      <Icon :name="item.icon" class="menu-item-icon" />
                      <span>{{ $t(item.labelKey) }}</span>
                    </button>
                  </nav>
                </div>
              </div>
            </div>
          </div>
        </header>

        <!-- Dashboard Main Content -->
        <main class="dashboard-main" role="main">
          <!-- Dashboard KPI Overview — Option C: Compact Command Center -->
          <section
            v-if="showDashboardStats"
            class="dashboard-kpi"
            :aria-label="$t('dashboard.stats.sectionLabel')"
          >
            <!-- Row 1: Wide Stat Cards -->
            <div class="kpi-row kpi-row-wide">
              <!-- Portfolio Card (always visible) -->
              <WideStatCard
                :title="$t('dashboard.kpi.portfolio.title')"
                icon="building"
                color="blue"
                :loading="statsLoading"
                :sections="portfolioSections"
              />

              <!-- Leasing Card (gated by leases:read) -->
              <WideStatCard
                v-if="hasPermission('leases', 'read')"
                :title="$t('dashboard.kpi.leasing.title')"
                icon="file-text"
                color="green"
                :loading="statsLoading"
                :sections="leasingSections"
              />

              <!-- Revenue Pulse Card (gated by financial:read) -->
              <WideStatCard
                v-if="hasPermission('financial', 'read')"
                :title="$t('dashboard.kpi.revenuePulse.title')"
                icon="dollar-sign"
                color="purple"
                :loading="statsLoading"
                :sections="revenueSections"
              />
            </div>

            <!-- Row 2: Engagement + Maintenance + Action Items -->
            <div class="kpi-row kpi-row-standard">
              <!-- Engagement Donut Chart -->
              <EngagementDonutChart
                :data="engagementStats"
                :loading="statsLoading"
              />

              <!-- Maintenance Card -->
              <WideStatCard
                :title="$t('dashboard.kpi.maintenance.title')"
                icon="wrench"
                color="yellow"
                :loading="statsLoading"
                :sections="maintenanceSections"
              />

              <!-- Action Items Card -->
              <ActionItemsCard
                :engagement-stats="engagementStats"
                :arrears-count="arrearsCount"
                :maintenance-pending="maintenancePending"
                :loading="statsLoading"
              />
            </div>

            <!-- Legacy DashboardStats (kept for backward compatibility during transition) -->
            <DashboardStats
              :stats="dashboardStats"
              :loading="statsLoading"
              :show-footer="true"
              class="sr-only"
              @stat-clicked="onStatClicked"
              @refresh-requested="refreshDashboardStats"
            />
          </section>

          <!-- Phase 11 — Financial cards (gated by financial:read) -->
          <section
            v-if="hasPermission('financial', 'read')"
            class="dashboard-phase11-cards"
          >
            <div class="grid grid-cols-1 lg:grid-cols-3 gap-6 mb-6">
              <ExpensesSummaryCard />
              <VendorPayablesCard />
              <AdvanceExposureCard />
            </div>
          </section>

          <!-- Main Content Router View -->
          <section class="dashboard-router-content">
            <router-view
              v-slot="{ Component, route }"
              class="router-view-container"
            >
              <transition
                name="page-transition"
                mode="out-in"
                appear
                @before-enter="onPageTransitionStart"
                @after-enter="onPageTransitionComplete"
              >
                <SmartSection
                  v-if="Component"
                  :key="route.path"
                  :section-id="currentSectionId"
                  :title="currentPageTitle"
                  :loading="pageLoading"
                  class="page-section"
                >
                  <component :is="Component" />
                </SmartSection>
              </transition>
            </router-view>
          </section>
        </main>

        <!-- Dashboard Footer -->
        <footer class="dashboard-footer">
          <div class="footer-content">
            <div class="footer-info">
              <p class="footer-version">
                {{ $t('dashboard.footer.version') }} {{ appVersion }}
              </p>
              <p
                v-if="lastUpdated"
                class="footer-updated"
              >
                {{ $t('dashboard.footer.lastUpdated') }} {{ formatLastUpdated(lastUpdated) }}
              </p>
            </div>
            
            <div class="footer-performance" v-if="showPerformanceMetrics">
              <SmartBadge
                :config="{
                  id: 'performance-indicator',
                  text: `${performanceScore}%`,
                  variant: performanceScore > 90 ? 'success' : performanceScore > 70 ? 'warning' : 'danger',
                  tooltip: 'dashboard.performance.tooltip'
                }"
                size="sm"
              />
              <span class="performance-label">
                {{ $t('dashboard.performance.label') }}
              </span>
            </div>
          </div>
        </footer>
      </div>
    </div>

    <!-- Mobile Overlay -->
    <div
      v-if="isMobile && (userMenuOpen || searchSuggestions.length > 0)"
      class="mobile-overlay"
      @click="closeMobileMenus"
    />

    <!-- Global Notifications -->
    <div class="global-notifications">
      <transition-group name="notification" tag="div">
        <div
          v-for="notification in globalNotifications"
          :key="notification.id"
          class="notification-item"
          :class="`notification-${notification.type}`"
          @click="dismissNotification(notification.id)"
        >
          <Icon :name="getNotificationIcon(notification.type)" class="notification-icon" />
          <div class="notification-content">
            <p class="notification-title">{{ notification.title }}</p>
            <p class="notification-message">{{ notification.message }}</p>
          </div>
          <button
            type="button"
            class="notification-dismiss"
            :aria-label="$t('dashboard.notifications.dismiss')"
            @click.stop="dismissNotification(notification.id)"
          >
            <Icon name="x" class="w-4 h-4" />
          </button>
        </div>
      </transition-group>
    </div>
  </SmartRoleWrapper>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch, nextTick } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useUserContext } from '@/composables/useUserContext'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import { useNavigationState } from '@/composables/useNavigationState'
import { useDashboardRealtimeKPIs } from '@/composables/useDashboardRealtimeKPIs'
import { useRolePermissions } from '@/composables/useRolePermissions'
import SmartRoleWrapper from '@/components/SmartRoleWrapper.vue'
import AdaptiveNavigation from './AdaptiveNavigation.vue'
import SmartSection from './SmartSection.vue'
import SmartBadge from './SmartBadge.vue'
import DashboardStats from './DashboardStats.vue'
import WideStatCard from './WideStatCard.vue'
import EngagementDonutChart from './EngagementDonutChart.vue'
import ActionItemsCard from './ActionItemsCard.vue'
import Icon from '@/components/BaseIcon.vue'
import ExpensesSummaryCard from '@/features/dashboard/components/widgets/ExpensesSummaryCard.vue'
import VendorPayablesCard from '@/features/dashboard/components/widgets/VendorPayablesCard.vue'
import AdvanceExposureCard from '@/features/dashboard/components/widgets/AdvanceExposureCard.vue'
import { formatMoney } from '@/utils/currency'
import type {
  RoleAdaptationConfig,
  PerformanceMetrics,
  NavigationSection,
  QuickAction
} from '@/types/smartRoleWrapper'

// Props
interface AgencyDashboardProps {
  showDashboardStats?: boolean
  showPerformanceMetrics?: boolean
  enableGlobalSearch?: boolean
  autoRefreshInterval?: number
}

const props = withDefaults(defineProps<AgencyDashboardProps>(), {
  showDashboardStats: true,
  showPerformanceMetrics: false,
  enableGlobalSearch: true,
  autoRefreshInterval: 30000
})

// Emits
interface AgencyDashboardEmits {
  'dashboard-ready': []
  'performance-update': [metrics: PerformanceMetrics]
  'navigation-changed': [sectionId: string]
  'search-performed': [query: string]
}

const emit = defineEmits<AgencyDashboardEmits>()

// Composables
const router = useRouter()
const route = useRoute()
const { t } = useRoleAwareI18n()
const { userContext, isMobile, isTablet, isDesktop } = useUserContext()
const {
  navigationSections,
  activeSection,
  updateActiveSection
} = useNavigationState()

// RBAC permission checking
const { hasPermission } = useRolePermissions()

// Real-time KPI updates via WebSocket
const {
  isConnected: wsConnected,
  connect: connectWebSocket,
  disconnect: disconnectWebSocket,
  subscribe: subscribeToKPI,
  propertyCount: wsPropertyCount,
  renterCount: wsRenterCount,
  maintenanceCounts: wsMaintenanceCounts,
  monthlyRevenue: wsMonthlyRevenue
} = useDashboardRealtimeKPIs()

// Reactive state
const isLoading = ref(true)
const loadingProgress = ref(0)
const navigationCollapsed = ref(false)
const pageLoading = ref(false)
const statsLoading = ref(false)
const searchQuery = ref('')
const searchSuggestions = ref([])
const userMenuOpen = ref(false)
const performanceScore = ref(95)
const lastUpdated = ref<Date | null>(null)
const globalNotifications = ref([])

// Dashboard stats
const dashboardStats = ref([
  {
    id: 'total-properties',
    labelKey: 'dashboard.stats.totalProperties',
    value: 0,
    trend: '+5%',
    icon: 'building',
    color: 'blue'
  },
  {
    id: 'active-renters',
    labelKey: 'dashboard.stats.activeRenters', 
    value: 0,
    trend: '+12%',
    icon: 'users',
    color: 'green'
  },
  {
    id: 'pending-applications',
    labelKey: 'dashboard.stats.pendingApplications',
    value: 0,
    trend: '-8%',
    icon: 'clipboard-list',
    color: 'yellow'
  },
  {
    id: 'revenue-month',
    labelKey: 'dashboard.stats.monthlyRevenue',
    value: '$0',
    trend: '+18%', 
    icon: 'dollar-sign',
    color: 'purple'
  }
])

// Extended KPI state for Option C dashboard
import type { EngagementKPIStats, AgencyFinancialStats } from '@/services/analyticsService'

const engagementStats = ref<EngagementKPIStats | undefined>(undefined)
const agencyFinancials = ref<AgencyFinancialStats | undefined>(undefined)
const arrearsCount = ref(0)
const leaseCount = ref(0)
const ownerCount = ref(0)
const maintenancePending = ref(0)
const maintenanceInProgress = ref(0)
const maintenanceCompleted = ref(0)

// Format money for display
// formatMoney imported from @/utils/currency

// Computed sections for WideStatCards
const portfolioSections = computed(() => [
  {
    id: 'properties',
    label: t('dashboard.kpi.portfolio.properties'),
    value: dashboardStats.value.find(s => s.id === 'total-properties')?.value || 0
  },
  {
    id: 'owners',
    label: t('dashboard.kpi.portfolio.owners'),
    value: ownerCount.value
  },
  {
    id: 'occupancy',
    label: t('dashboard.kpi.portfolio.occupancy'),
    value: dashboardStats.value.find(s => s.id === 'total-properties')?.value
      ? `${Math.round(((dashboardStats.value.find(s => s.id === 'active-renters')?.value as number || 0) / (dashboardStats.value.find(s => s.id === 'total-properties')?.value as number || 1)) * 100)}%`
      : '0%',
    subtitle: `${dashboardStats.value.find(s => s.id === 'active-renters')?.value || 0} / ${dashboardStats.value.find(s => s.id === 'total-properties')?.value || 0}`
  }
])

const leasingSections = computed(() => [
  {
    id: 'active-leases',
    label: t('dashboard.kpi.leasing.activeLeases'),
    value: leaseCount.value
  },
  {
    id: 'renters',
    label: t('dashboard.kpi.leasing.renters'),
    value: dashboardStats.value.find(s => s.id === 'active-renters')?.value || 0
  },
  {
    id: 'arrears',
    label: t('dashboard.kpi.leasing.inArrears'),
    value: arrearsCount.value,
    badge: arrearsCount.value > 0
      ? { text: `${arrearsCount.value}`, variant: 'danger' as const }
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
      value: income ? formatMoney(income.amount, income.currency) : formatMoney(0)
    },
    {
      id: 'mtd-expenses',
      label: t('dashboard.kpi.revenuePulse.mtdExpenses'),
      value: expenses ? formatMoney(expenses.amount, expenses.currency) : formatMoney(0)
    },
    {
      id: 'net-balance',
      label: t('dashboard.kpi.revenuePulse.netBalance'),
      value: balance ? formatMoney(balance.amount, balance.currency) : formatMoney(0)
    }
  ]
})

const maintenanceSections = computed(() => [
  {
    id: 'pending',
    label: t('dashboard.kpi.maintenance.pending'),
    value: maintenancePending.value,
    badge: maintenancePending.value > 0
      ? { text: `${maintenancePending.value}`, variant: 'warning' as const }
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

// User menu items
const userMenuItems = ref([
  {
    id: 'profile',
    labelKey: 'userMenu.profile',
    icon: 'user',
    action: () => router.push('/profile')
  },
  {
    id: 'settings',
    labelKey: 'userMenu.settings',
    icon: 'settings',
    action: () => router.push('/settings')
  },
  {
    id: 'help',
    labelKey: 'userMenu.help',
    icon: 'help-circle',
    action: () => openHelpCenter()
  },
  {
    id: 'logout',
    labelKey: 'userMenu.logout',
    icon: 'log-out',
    action: () => logout()
  }
])

// Computed properties
const userName = computed(() => {
  const user = userContext.value.user
  return `${user.firstName} ${user.lastName}`.trim() || user.email
})

const userInitials = computed(() => {
  const user = userContext.value.user
  const first = user.firstName?.[0]?.toUpperCase() || ''
  const last = user.lastName?.[0]?.toUpperCase() || ''
  return first + last || user.email?.[0]?.toUpperCase() || 'U'
})

const userRoleLabel = computed(() => {
  return userContext.value.primaryRole?.name || t('roles.unknown')
})

const currentSectionId = computed(() => {
  return activeSection.value || 'dashboard'
})

const currentPageTitle = computed(() => {
  const section = navigationSections.value.find(s => s.id === activeSection.value)
  return section ? t(section.labelKey) : t('dashboard.title.AGENCY_DASHBOARD')
})

const breadcrumbs = computed(() => {
  const crumbs = [
    { id: 'dashboard', labelKey: 'navigation.dashboard', route: '/agency' }
  ]
  
  const section = navigationSections.value.find(s => s.id === activeSection.value)
  if (section) {
    crumbs.push({
      id: section.id,
      labelKey: section.labelKey,
      route: section.route
    })
  }
  
  return crumbs
})

const appVersion = computed(() => {
  return process.env.VITE_APP_VERSION || '1.0.0'
})

// Methods
const initializeDashboard = async () => {
  try {
    isLoading.value = true
    loadingProgress.value = 0
    
    // Simulate initialization steps
    const steps = [
      { name: 'Loading user context', progress: 20 },
      { name: 'Initializing navigation', progress: 40 },
      { name: 'Loading dashboard data', progress: 60 },
      { name: 'Setting up real-time updates', progress: 80 },
      { name: 'Finalizing setup', progress: 100 }
    ]
    
    for (const step of steps) {
      await new Promise(resolve => setTimeout(resolve, 200))
      loadingProgress.value = step.progress
    }
    
    // Load initial data
    await Promise.all([
      loadDashboardStats(),
      initializeRealTimeUpdates()
    ])
    
    lastUpdated.value = new Date()
    isLoading.value = false
    
    emit('dashboard-ready')
  } catch (error) {
    console.error('Dashboard initialization failed:', error)
    showNotification('error', 'Failed to initialize dashboard', 'Please refresh the page')
    isLoading.value = false
  }
}

const loadDashboardStats = async () => {
  try {
    statsLoading.value = true

    // Call real analytics service instead of mock data
    const { AnalyticsService } = await import('@/services/analyticsService')
    const stats = await AnalyticsService.getDashboardStats()

    dashboardStats.value = [
      {
        id: 'total-properties',
        labelKey: 'dashboard.stats.totalProperties',
        value: stats.totalProperties,
        trend: '+5%',
        icon: 'building',
        color: 'blue'
      },
      {
        id: 'active-renters',
        labelKey: 'dashboard.stats.activeRenters',
        value: stats.activeRenters,
        trend: '+12%',
        icon: 'users',
        color: 'green'
      },
      {
        id: 'pending-applications',
        labelKey: 'dashboard.stats.pendingApplications',
        value: stats.pendingApplications,
        trend: '-8%',
        icon: 'clipboard-list',
        color: 'yellow'
      },
      {
        id: 'revenue-month',
        labelKey: 'dashboard.stats.monthlyRevenue',
        value: stats.monthlyRevenue,
        trend: '+18%',
        icon: 'dollar-sign',
        color: 'purple'
      }
    ]

    // Populate extended KPI state for Option C cards
    engagementStats.value = stats.engagementStats
    agencyFinancials.value = stats.agencyFinancials
    arrearsCount.value = stats.arrearsCount || 0
    leaseCount.value = stats.leaseCount || 0
    ownerCount.value = stats.ownerCount || 0
    maintenancePending.value = stats.maintenancePending || 0
    maintenanceInProgress.value = stats.maintenanceInProgress || 0
    maintenanceCompleted.value = stats.maintenanceCompleted || 0

    statsLoading.value = false
  } catch (error) {
    console.error('Failed to load dashboard stats:', error)
    showNotification('error', 'Dashboard Error', 'Failed to load dashboard statistics')
    statsLoading.value = false
  }
}

const initializeRealTimeUpdates = async () => {
  console.log('[AgencyDashboard] Initializing real-time dashboard updates via WebSocket')

  // WebSocket will connect automatically via composable
  // Subscribe to all KPI updates to log them
  subscribeToKPI('*', (update: any) => {
    console.log('[AgencyDashboard] Received KPI update:', update)
    // Stats will update automatically via watchers below
  })

  // Watch for WebSocket property count changes
  watch(wsPropertyCount, (newCount) => {
    console.log(`[AgencyDashboard] Property count updated via WebSocket: ${newCount}`)
    const statIndex = dashboardStats.value.findIndex(s => s.id === 'total-properties')
    if (statIndex !== -1) {
      dashboardStats.value[statIndex].value = newCount
    }
  })

  // Watch for WebSocket renter count changes
  watch(wsRenterCount, (newCount) => {
    console.log(`[AgencyDashboard] Renter count updated via WebSocket: ${newCount}`)
    const statIndex = dashboardStats.value.findIndex(s => s.id === 'active-renters')
    if (statIndex !== -1) {
      dashboardStats.value[statIndex].value = newCount
    }
  })

  // Watch for WebSocket maintenance count changes
  watch(wsMaintenanceCounts, (newCounts) => {
    console.log('[AgencyDashboard] Maintenance counts updated via WebSocket:', newCounts)
    const statIndex = dashboardStats.value.findIndex(s => s.id === 'pending-applications')
    if (statIndex !== -1) {
      dashboardStats.value[statIndex].value = newCounts.pending || 0
    }
    // Update Option C maintenance sections in real-time
    maintenancePending.value = newCounts.pending || newCounts.submitted || 0
    maintenanceInProgress.value = newCounts.in_progress || 0
    maintenanceCompleted.value = newCounts.completed || 0
  })

  // Watch for WebSocket revenue changes
  watch(wsMonthlyRevenue, (newRevenue) => {
    console.log('[AgencyDashboard] Revenue updated via WebSocket:', newRevenue)
    const statIndex = dashboardStats.value.findIndex(s => s.id === 'revenue-month')
    if (statIndex !== -1) {
      const formatter = new Intl.NumberFormat('en-US', {
        style: 'currency',
        currency: newRevenue.currency || 'XOF',
        minimumFractionDigits: 0,
        maximumFractionDigits: 0
      })
      dashboardStats.value[statIndex].value = formatter.format(newRevenue.amount)
    }
  })

  console.log('[AgencyDashboard] ✅ Real-time updates initialized successfully')
}

const onRoleAdapted = (config: RoleAdaptationConfig) => {
  console.log('Dashboard adapted for role:', config.roleContext.primaryRole.slug)
}

const onPerformanceUpdate = (metrics: PerformanceMetrics) => {
  performanceScore.value = Math.round((1 - metrics.errorRate) * 100)
  emit('performance-update', metrics)
}

const onNavigationChanged = (sectionId: string) => {
  updateActiveSection(sectionId)
  emit('navigation-changed', sectionId)
}

const onQuickActionExecuted = (actionId: string) => {
  console.log('Quick action executed:', actionId)
  showNotification('info', 'Action completed', `Quick action ${actionId} was executed`)
}

const onNavigationPerformanceUpdate = (metrics: PerformanceMetrics) => {
  // Handle navigation-specific performance updates
  console.log('Navigation performance:', metrics)
}

const onSearchInput = () => {
  // Implement search suggestions logic
  // This would integrate with global search API
}

const onSearchEnter = () => {
  if (searchQuery.value.trim()) {
    performSearch(searchQuery.value)
  }
}

const performSearch = (query: string) => {
  emit('search-performed', query)
  // Implement actual search logic
  console.log('Performing search:', query)
}

const clearSearch = () => {
  searchQuery.value = ''
  searchSuggestions.value = []
}

const selectSuggestion = (suggestion: any) => {
  searchQuery.value = suggestion.text
  searchSuggestions.value = []
  performSearch(suggestion.text)
}

const toggleUserMenu = () => {
  userMenuOpen.value = !userMenuOpen.value
}

const executeMenuItem = (item: any) => {
  userMenuOpen.value = false
  item.action()
}

const openHelpCenter = () => {
  window.open('/help', '_blank')
}

const logout = () => {
  // Implement logout logic
  router.push('/auth/login')
}

const closeMobileMenus = () => {
  userMenuOpen.value = false
  searchSuggestions.value = []
}

const onStatClicked = (statId: string) => {
  // Handle dashboard stat click - navigate to relevant section
  const statRoutes = {
    'total-properties': '/agency/properties',
    'active-renters': '/agency/renters/active',
    'pending-applications': '/agency/renters/screening',
    'revenue-month': '/agency/operations/analytics'
  }
  
  const route = statRoutes[statId]
  if (route) {
    router.push(route)
  }
}

const refreshDashboardStats = async () => {
  await loadDashboardStats()
  lastUpdated.value = new Date()
}

const onPageTransitionStart = () => {
  pageLoading.value = true
}

const onPageTransitionComplete = () => {
  pageLoading.value = false
  nextTick(() => {
    // Focus management for accessibility
    const mainContent = document.querySelector('.dashboard-main')
    if (mainContent) {
      mainContent.focus()
    }
  })
}

const formatLastUpdated = (date: Date) => {
  return new Intl.RelativeTimeFormat('en', { numeric: 'auto' })
    .format(Math.floor((date.getTime() - Date.now()) / 60000), 'minute')
}

const showNotification = (type: string, title: string, message: string) => {
  const notification = {
    id: Date.now().toString(),
    type,
    title,
    message
  }
  
  globalNotifications.value.push(notification)
  
  // Auto-dismiss after 5 seconds
  setTimeout(() => {
    dismissNotification(notification.id)
  }, 5000)
}

const dismissNotification = (id: string) => {
  const index = globalNotifications.value.findIndex(n => n.id === id)
  if (index > -1) {
    globalNotifications.value.splice(index, 1)
  }
}

const getNotificationIcon = (type: string) => {
  const icons = {
    success: 'check-circle',
    error: 'x-circle',
    warning: 'alert-triangle',
    info: 'info'
  }
  return icons[type] || 'info'
}

// Lifecycle
onMounted(() => {
  initializeDashboard()
  
  // Handle clicks outside dropdowns
  document.addEventListener('click', (event) => {
    const target = event.target as Element
    if (!target.closest('.profile-menu') && !target.closest('.search-container')) {
      userMenuOpen.value = false
      searchSuggestions.value = []
    }
  })
})

onUnmounted(() => {
  // Clean up WebSocket connection
  console.log('[AgencyDashboard] Cleaning up - disconnecting WebSocket')
  disconnectWebSocket()
})

// Watch for route changes
watch(() => route.path, () => {
  closeMobileMenus()
  pageLoading.value = false
})
</script>

<style scoped>
.agency-dashboard {
  @apply min-h-screen bg-gray-50;
}

/* Loading State */
.dashboard-loading {
  @apply flex items-center justify-center min-h-screen;
}

.loading-container {
  @apply text-center;
}

.loading-spinner {
  @apply w-8 h-8 border-4 border-blue-600 border-t-transparent rounded-full animate-spin mx-auto mb-4;
}

.loading-text {
  @apply text-gray-600 mb-4;
}

.loading-progress {
  @apply w-64 h-2 bg-gray-200 rounded-full overflow-hidden;
}

.progress-bar {
  @apply h-full bg-blue-600 transition-all duration-300;
}

/* Dashboard Layout */
.dashboard-layout {
  @apply flex min-h-screen;
}

.layout-desktop .dashboard-navigation {
  @apply w-64 flex-shrink-0;
}

.layout-tablet .dashboard-navigation {
  @apply w-full max-w-none;
}

.layout-mobile .dashboard-navigation {
  @apply fixed top-0 left-0 right-0 z-50;
}

.dashboard-content {
  @apply flex-1 flex flex-col overflow-hidden;
}

/* Dashboard Header */
.dashboard-header {
  @apply bg-white border-b border-gray-200 px-6 py-4;
}

.header-content {
  @apply flex items-center justify-between;
}

.header-title-section {
  @apply flex-1;
}

.dashboard-title {
  @apply text-2xl font-bold text-gray-900 mb-1;
}

.dashboard-breadcrumbs {
  @apply text-sm;
}

.breadcrumb-list {
  @apply flex items-center space-x-2;
}

.breadcrumb-item {
  @apply flex items-center;
}

.breadcrumb-link {
  @apply text-gray-500 hover:text-gray-700 transition-colors;
}

.breadcrumb-current {
  @apply text-gray-900 font-medium;
}

.breadcrumb-separator {
  @apply w-4 h-4 text-gray-400 mx-2;
}

/* Header Actions */
.header-actions {
  @apply flex items-center space-x-4;
}

.search-container {
  @apply relative;
}

.search-input-wrapper {
  @apply relative flex items-center;
}

.search-input {
  @apply w-80 pl-10 pr-10 py-2 border border-gray-300 rounded-lg;
  @apply focus:ring-2 focus:ring-blue-500 focus:border-blue-500;
}

.search-icon {
  @apply absolute left-3 w-5 h-5 text-gray-400;
}

.search-clear {
  @apply absolute right-3 text-gray-400 hover:text-gray-600;
}

.search-suggestions {
  @apply absolute top-full left-0 right-0 mt-1 bg-white border border-gray-200 rounded-lg shadow-lg z-50;
}

.suggestion-item {
  @apply w-full flex items-center px-4 py-3 text-left hover:bg-gray-50 transition-colors;
}

.suggestion-icon {
  @apply w-5 h-5 text-gray-400 mr-3;
}

.suggestion-text {
  @apply flex-1;
}

.suggestion-type {
  @apply text-sm text-gray-500;
}

/* Profile Menu */
.profile-menu {
  @apply relative;
}

.profile-trigger {
  @apply flex items-center space-x-2 p-2 rounded-lg hover:bg-gray-50 transition-colors;
}

.profile-avatar {
  @apply w-8 h-8 bg-blue-600 text-white rounded-full flex items-center justify-center text-sm font-semibold;
}

.profile-chevron {
  @apply w-4 h-4 text-gray-400 transition-transform;
}

.chevron-up {
  @apply transform rotate-180;
}

.user-menu-dropdown {
  @apply absolute top-full right-0 mt-2 w-64 bg-white border border-gray-200 rounded-lg shadow-lg z-50;
}

.menu-user-info {
  @apply flex items-center p-4;
}

.menu-avatar {
  @apply w-12 h-12 bg-blue-600 text-white rounded-full flex items-center justify-center text-lg font-semibold mr-3;
}

.menu-user-details {
  @apply flex-1;
}

.menu-user-name {
  @apply font-semibold text-gray-900;
}

.menu-user-role {
  @apply text-sm text-gray-500;
}

.menu-separator {
  @apply border-gray-200;
}

.menu-nav {
  @apply py-2;
}

.menu-item {
  @apply w-full flex items-center px-4 py-2 text-left hover:bg-gray-50 transition-colors;
}

.menu-item-icon {
  @apply w-5 h-5 text-gray-400 mr-3;
}

/* Dashboard Main */
.dashboard-main {
  @apply flex-1 overflow-auto p-6;
}

.dashboard-stats {
  @apply mb-8;
}

/* KPI Grid — Option C Layout */
.dashboard-kpi {
  @apply mb-8 space-y-6;
}

.kpi-row {
  @apply grid gap-6;
}

.kpi-row-wide {
  @apply grid-cols-1 md:grid-cols-2 lg:grid-cols-3;
}

.kpi-row-standard {
  @apply grid-cols-1 md:grid-cols-2 lg:grid-cols-3;
}

.dashboard-router-content {
  @apply flex-1;
}

.router-view-container {
  @apply h-full;
}

.page-section {
  @apply h-full;
}

/* Page Transitions */
.page-transition-enter-active,
.page-transition-leave-active {
  @apply transition-all duration-200;
}

.page-transition-enter-from {
  @apply opacity-0 transform translate-x-4;
}

.page-transition-leave-to {
  @apply opacity-0 transform -translate-x-4;
}

/* Dashboard Footer */
.dashboard-footer {
  @apply bg-white border-t border-gray-200 px-6 py-4;
}

.footer-content {
  @apply flex items-center justify-between;
}

.footer-info {
  @apply text-sm text-gray-500;
}

.footer-version {
  @apply mb-1;
}

.footer-performance {
  @apply flex items-center space-x-2;
}

.performance-label {
  @apply text-sm text-gray-500;
}

/* Mobile Overlay */
.mobile-overlay {
  @apply fixed inset-0 bg-black bg-opacity-50 z-40;
}

/* Global Notifications */
.global-notifications {
  @apply fixed top-4 right-4 z-50 space-y-2;
}

.notification-item {
  @apply flex items-start p-4 bg-white border-l-4 rounded-lg shadow-lg min-w-80 max-w-96;
}

.notification-success {
  @apply border-green-500;
}

.notification-error {
  @apply border-red-500;
}

.notification-warning {
  @apply border-yellow-500;
}

.notification-info {
  @apply border-blue-500;
}

.notification-icon {
  @apply w-5 h-5 mr-3 mt-0.5;
}

.notification-success .notification-icon {
  @apply text-green-500;
}

.notification-error .notification-icon {
  @apply text-red-500;
}

.notification-warning .notification-icon {
  @apply text-yellow-500;
}

.notification-info .notification-icon {
  @apply text-blue-500;
}

.notification-content {
  @apply flex-1;
}

.notification-title {
  @apply font-semibold text-gray-900 mb-1;
}

.notification-message {
  @apply text-sm text-gray-600;
}

.notification-dismiss {
  @apply text-gray-400 hover:text-gray-600 ml-4;
}

/* Notification Transitions */
.notification-enter-active,
.notification-leave-active {
  @apply transition-all duration-300;
}

.notification-enter-from {
  @apply opacity-0 transform translate-x-full;
}

.notification-leave-to {
  @apply opacity-0 transform translate-x-full;
}

/* Responsive Adjustments */
@media (max-width: 768px) {
  .layout-mobile .dashboard-content {
    @apply pt-16;
  }
  
  .search-input {
    @apply w-64;
  }
  
  .header-actions {
    @apply space-x-2;
  }
  
  .dashboard-main {
    @apply p-4;
  }
  
  .global-notifications {
    @apply left-4 right-4;
  }
  
  .notification-item {
    @apply min-w-full;
  }
}

@media (min-width: 769px) and (max-width: 1024px) {
  .layout-tablet .dashboard-layout {
    @apply flex-col;
  }
}

/* High Contrast Mode */
@media (prefers-contrast: high) {
  .dashboard-header,
  .dashboard-footer,
  .user-menu-dropdown,
  .search-suggestions {
    @apply border-2 border-black;
  }
}

/* Reduced Motion */
@media (prefers-reduced-motion: reduce) {
  .loading-spinner,
  .page-transition-enter-active,
  .page-transition-leave-active,
  .notification-enter-active,
  .notification-leave-active {
    @apply transition-none animate-none;
  }
}

/* Print Styles */
@media print {
  .dashboard-navigation,
  .header-actions,
  .global-notifications {
    @apply hidden;
  }
  
  .dashboard-content {
    @apply bg-white;
  }
}
</style>