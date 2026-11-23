<template>
  <nav
    class="adaptive-navigation"
    :data-performance-mode="performanceMode"
    :data-cache-strategy="cacheStrategy"
    role="navigation"
    :aria-label="$t('common.accessibility.navigationMenu')"
  >
    <!-- Performance Monitor (debug mode only) -->
    <NavigationPerformanceMonitor
      v-if="performanceMode === 'debug'"
      :stats="navigationStats"
      class="mb-4"
    />

    <!-- Loading State -->
    <div
      v-if="isLoading"
      class="loading-state"
      :aria-label="$t('navigation.performance.loading')"
    >
      <div class="animate-pulse space-y-2">
        <div
          v-for="i in 6"
          :key="i"
          class="h-10 bg-gray-200 dark:bg-gray-700 rounded-lg"
        />
      </div>
    </div>

    <!-- Navigation Sections -->
    <div
      v-else
      class="navigation-sections"
      role="menubar"
    >
      <NavigationSection
        v-for="section in adaptiveNavigationConfig"
        :key="section.id"
        :section="section"
        :badges="getBadgesForSection(section.id)"
        :animate="performanceMode !== 'optimized'"
        @section-click="handleSectionClick"
        @section-toggle="handleSectionToggle"
        @quick-action="handleQuickAction"
        @badge-update="handleBadgeUpdate"
        class="navigation-section-item"
      />
    </div>

    <!-- Real-time Updates Indicator -->
    <div
      v-if="showUpdatesIndicator && hasRecentUpdates"
      class="updates-indicator"
      :aria-label="$t('navigation.performance.realTimeUpdate')"
    >
      <div class="indicator-dot animate-pulse" />
      <span class="indicator-text">
        {{ $t('navigation.performance.realTimeUpdate') }}
      </span>
    </div>

    <!-- Cache Status (debug mode) -->
    <div
      v-if="performanceMode === 'debug'"
      class="cache-status mt-4 p-2 bg-gray-50 dark:bg-gray-800 rounded text-xs"
    >
      <div>Cache Hit Rate: {{ Math.round(cacheHitRate) }}%</div>
      <div>Cache Size: {{ cacheSize }} entries</div>
      <div>Performance Score: {{ performanceScore }}/100</div>
    </div>
  </nav>
</template>

<script setup lang="ts">
import { computed, onMounted, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import NavigationSection from './NavigationSection.vue'
import NavigationPerformanceMonitor from './NavigationPerformanceMonitor.vue'
import { useNavigationStore } from '@/stores/navigationStore'
import { useBadgeCountStore } from '@/stores/badgeCountStore'
import { useUserContext } from '@/composables/useUserContext'
import { useRolePermissions } from '@/composables/useRolePermissions'
import type { NavigationSection as NavigationSectionType } from '@/stores/navigationStore'
import type { QuickAction } from '@/config/quickActionsConfig'

interface Props {
  config?: NavigationSectionType[]
  cacheStrategy?: 'aggressive' | 'moderate' | 'minimal'
  performanceMode?: 'optimized' | 'standard' | 'debug'
  badgeUpdateStrategy?: 'real-time' | 'polling' | 'manual'
  showUpdatesIndicator?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  config: () => [],
  cacheStrategy: 'aggressive',
  performanceMode: 'optimized',
  badgeUpdateStrategy: 'real-time',
  showUpdatesIndicator: true
})

const emit = defineEmits<{
  sectionActivated: [section: NavigationSectionType]
  quickActionExecuted: [action: QuickAction, section: NavigationSectionType]
  performanceUpdate: [stats: any]
}>()

const { t } = useI18n()
const navigationStore = useNavigationStore()
const badgeStore = useBadgeCountStore()
const { user } = useUserContext()
const { hasPermission } = useRolePermissions()

// Reactive state
const hasRecentUpdates = ref(false)
const lastUpdateTime = ref<Date>(new Date())
const refreshIntervalId = ref<number | null>(null)

// Computed properties
const isLoading = computed(() => navigationStore.isLoading)
const navigationStats = computed(() => navigationStore.navigationStats)
const cacheHitRate = computed(() => navigationStore.performance.cacheHitRate)
const cacheSize = computed(() => navigationStore.navigationStats.cacheSize)
const performanceScore = computed(() => navigationStore.navigationStats.performanceScore)

const adaptiveNavigationConfig = computed(() => {
  try {
    if (props.config.length > 0) {
      return props.config.filter(section => {
        if (!section.requiresPermission) return true
        try {
          return hasPermission(section.requiresPermission)
        } catch (error) {
          console.warn('Permission check failed:', error)
          return false
        }
      })
    }

    // Default configuration based on user role
    return getDefaultNavigationConfig()
  } catch (error) {
    console.warn('AdaptiveNavigation config error:', error)
    return []
  }
})

// Methods
const getDefaultNavigationConfig = (): NavigationSectionType[] => {
  // Proposal A: Functional Grouping navigation structure
  // Groups: Portfolio, Leasing, Finance, Documents, Operations, Settings
  return [
    // ── Dashboard (standalone) ──
    {
      id: 'dashboard',
      titleKey: 'navigation.dashboard.default',
      icon: 'HomeIcon',
      route: { name: 'dashboard' },
      priority: 1,
      badgeType: 'count',
      quickActions: ['generateReport']
    },

    // ── PORTFOLIO ──
    {
      id: 'portfolio',
      titleKey: 'navigation.groups.portfolio',
      icon: 'BriefcaseIcon',
      priority: 2,
      badgeType: 'enhanced',
      quickActions: ['addClient', 'addProperty'],
      subsections: [
        {
          id: 'property-owners',
          titleKey: 'navigation.propertyOwners',
          route: { name: 'owners-list' },
          badges: ['new-clients']
        },
        {
          id: 'properties',
          titleKey: 'navigation.properties.default',
          route: { name: 'properties-list' }
        },
        {
          id: 'engagements',
          titleKey: 'navigation.engagements',
          route: { name: 'engagements' }
        },
      ]
    },

    // ── LEASING ──
    {
      id: 'leasing',
      titleKey: 'navigation.groups.leasing',
      icon: 'DocumentTextIcon',
      priority: 3,
      badgeType: 'enhanced',
      quickActions: ['screenApplicant', 'onboardTenant', 'processRenewal'],
      subsections: [
        {
          id: 'leases',
          titleKey: 'navigation.leases',
          route: { name: 'leases' }
        },
        {
          id: 'renters',
          titleKey: 'navigation.renters',
          route: { name: 'active-renters' }
        },
        {
          id: 'prospects-screening',
          titleKey: 'navigation.prospectsAndScreening',
          route: { name: 'prospects' },
          badges: ['new-prospects', 'pending-applications']
        }
      ]
    },

    // ── FINANCE ──
    {
      id: 'finance',
      titleKey: 'navigation.groups.finance',
      icon: 'BanknotesIcon',
      priority: 4,
      badgeType: 'enhanced',
      quickActions: ['generateReport'],
      subsections: [
        {
          id: 'financial-overview',
          titleKey: 'navigation.financialOverview',
          route: { name: 'dashboard' }
        },
        {
          id: 'payment-center',
          titleKey: 'navigation.paymentCenter',
          route: { name: 'dashboard' }
        },
        {
          id: 'tax-center',
          titleKey: 'navigation.taxCenter',
          route: { name: 'property-tax-dashboard' }
        },
        {
          id: 'schedules',
          titleKey: 'navigation.schedules',
          route: { name: 'schedules' }
        }
      ]
    },

    // ── DOCUMENTS ──
    {
      id: 'documents',
      titleKey: 'navigation.groups.documents',
      icon: 'FolderOpenIcon',
      priority: 5,
      subsections: [
        {
          id: 'documents-hub',
          titleKey: 'navigation.documentsHub',
          route: { name: 'documents-hub' }
        },
        {
          id: 'contracts-leases',
          titleKey: 'navigation.contractsAndLeases',
          route: { name: 'leases' }
        },
        {
          id: 'invoices-receipts',
          titleKey: 'navigation.invoicesAndReceipts',
          route: { name: 'dashboard' }
        },
        {
          id: 'statements',
          titleKey: 'navigation.statements',
          route: { name: 'dashboard' }
        },
        {
          id: 'tax-documents',
          titleKey: 'navigation.taxDocuments',
          route: { name: 'property-tax-dashboard' }
        }
      ]
    },

    // ── OPERATIONS ──
    {
      id: 'operations',
      titleKey: 'navigation.groups.operations',
      icon: 'WrenchScrewdriverIcon',
      priority: 6,
      badgeType: 'enhanced',
      quickActions: ['staffManagement', 'performanceAnalytics'],
      subsections: [
        {
          id: 'maintenance',
          titleKey: 'navigation.maintenance.default',
          route: { name: 'agency-maintenance-dashboard' }
        },
        {
          id: 'communication-center',
          titleKey: 'navigation.communicationCenter',
          route: { name: 'communication-center' }
        },
        {
          id: 'agency-operations',
          titleKey: 'navigation.agencyOperations',
          route: { name: 'dashboard' }
        }
      ]
    },

    // ── SETTINGS ──
    {
      id: 'settings',
      titleKey: 'navigation.groups.settings',
      icon: 'CogIcon',
      priority: 7,
      subsections: [
        {
          id: 'configuration',
          titleKey: 'navigation.configuration',
          route: { name: 'settings' }
        }
      ]
    }
  ]
}

const getBadgesForSection = (sectionId: string) => {
  try {
    const sectionCounts = badgeStore.getCountForSection(sectionId)
    const badges = []

    if (sectionCounts && sectionCounts.total > 0) {
      badges.push({
        count: sectionCounts.total,
        type: 'count',
        threshold: 0
      })
    }

    if (sectionCounts && sectionCounts.urgent > 0) {
      badges.push({
        count: sectionCounts.urgent,
        type: 'urgent',
        threshold: 0
      })
    }

    return badges
  } catch (error) {
    console.warn('Badge section error:', error)
    return []
  }
}

const handleSectionClick = (section: NavigationSectionType) => {
  navigationStore.setActiveSection(section.id)
  emit('sectionActivated', section)
}

const handleSectionToggle = (section: NavigationSectionType) => {
  navigationStore.toggleSectionExpansion(section.id)
}

const handleQuickAction = (action: QuickAction, section: NavigationSectionType) => {
  emit('quickActionExecuted', action, section)

  // Handle different action types
  switch (action.action) {
    case 'navigate':
      if (action.href) {
        // Use router for internal navigation or window.location for external
        if (action.href.startsWith('/')) {
          // Internal navigation would be handled by the parent component
          // or router integration
        } else {
          window.location.href = action.href
        }
      }
      break
    case 'modal':
      // Emit event for parent to handle modal opening
      break
  }
}

const updateTimeoutId = ref<number | null>(null)

const handleBadgeUpdate = (section: NavigationSectionType, count: number) => {
  try {
    hasRecentUpdates.value = true
    lastUpdateTime.value = new Date()

    // Clear existing timeout to debounce updates
    if (updateTimeoutId.value) {
      clearTimeout(updateTimeoutId.value)
    }

    // Reset indicator after 2 seconds
    updateTimeoutId.value = window.setTimeout(() => {
      hasRecentUpdates.value = false
      updateTimeoutId.value = null
    }, 2000)
  } catch (error) {
    console.warn('Badge update error:', error)
  }
}

const setupBadgeUpdates = () => {
  if (props.badgeUpdateStrategy === 'real-time') {
    // In a real application, this would connect to WebSocket or SSE
    refreshIntervalId.value = badgeStore.startAutoRefresh()
  } else if (props.badgeUpdateStrategy === 'polling') {
    // Manual polling setup
    refreshIntervalId.value = window.setInterval(() => {
      badgeStore.refreshAllCounts()
    }, 30000) // 30 seconds
  }
}

const optimizePerformance = () => {
  if (props.performanceMode === 'optimized') {
    navigationStore.setCacheStrategy('aggressive')
    navigationStore.optimizePerformance()
  }
}

// Lifecycle
onMounted(async () => {
  try {
    // Set performance settings first (non-reactive)
    navigationStore.setCacheStrategy(props.cacheStrategy)
    navigationStore.setPerformanceMode(props.performanceMode)

    // Initialize navigation with static config to prevent circular dependencies
    const staticConfig = adaptiveNavigationConfig.value.map(section => ({...section}))
    await navigationStore.initializeNavigation(staticConfig)

    // Setup badge updates after navigation is stable
    setupBadgeUpdates()

    // Initial badge refresh after setup is complete
    setTimeout(async () => {
      try {
        await badgeStore.refreshAllCounts()
      } catch (error) {
        console.warn('Badge refresh error:', error)
      }
    }, 100)

    // Optimize after everything is initialized
    setTimeout(() => {
      optimizePerformance()
    }, 200)
  } catch (error) {
    console.error('Navigation initialization error:', error)
  }
})

onBeforeUnmount(() => {
  if (refreshIntervalId.value) {
    clearInterval(refreshIntervalId.value)
  }
  if (updateTimeoutId.value) {
    clearTimeout(updateTimeoutId.value)
  }
  if (roleWatchTimeout) {
    clearTimeout(roleWatchTimeout)
  }
})

// Watch for performance updates with debouncing
watch(
  navigationStats,
  (newStats) => {
    try {
      emit('performanceUpdate', newStats)
    } catch (error) {
      console.warn('Performance update error:', error)
    }
  },
  { deep: true, flush: 'post' }
)

// Watch for user changes to reconfigure navigation with debouncing
let roleWatchTimeout: number | null = null
watch(
  () => user.value?.roles,
  (newRoles, oldRoles) => {
    try {
      // Only reinitialize if roles actually changed
      if (JSON.stringify(newRoles) === JSON.stringify(oldRoles)) {
        return
      }

      if (roleWatchTimeout) {
        clearTimeout(roleWatchTimeout)
      }

      roleWatchTimeout = window.setTimeout(() => {
        // Use static config copy to prevent reactive loops
        const staticConfig = adaptiveNavigationConfig.value.map(section => ({...section}))
        navigationStore.initializeNavigation(staticConfig)
        roleWatchTimeout = null
      }, 500) // Longer debounce to prevent rapid changes
    } catch (error) {
      console.warn('Role watch error:', error)
    }
  },
  { deep: true, flush: 'post' }
)
</script>

<style scoped>
.adaptive-navigation {
  @apply flex flex-col space-y-1;
}

.loading-state {
  @apply p-4;
}

.navigation-sections {
  @apply space-y-1;
}

.navigation-section-item {
  @apply transition-all duration-200;
}

.updates-indicator {
  @apply flex items-center gap-2 px-3 py-2;
  @apply text-xs text-green-600 dark:text-green-400;
  @apply bg-green-50 dark:bg-green-900 rounded-lg;
  @apply border border-green-200 dark:border-green-700;
}

.indicator-dot {
  @apply w-2 h-2 bg-green-500 rounded-full;
}

.indicator-text {
  @apply font-medium;
}

.cache-status {
  @apply border border-gray-200 dark:border-gray-600;
}

/* Performance mode specific styles */
[data-performance-mode="optimized"] .navigation-section-item {
  @apply transform-gpu;
}

[data-performance-mode="debug"] {
  @apply relative;
}

[data-performance-mode="debug"]::before {
  content: "DEBUG MODE";
  @apply absolute top-0 right-0 px-2 py-1;
  @apply text-xs font-mono text-orange-600 bg-orange-100;
  @apply rounded-bl border border-orange-200;
}

/* Cache strategy indicators */
[data-cache-strategy="aggressive"] {
  @apply border-l-2 border-green-500;
}

[data-cache-strategy="moderate"] {
  @apply border-l-2 border-yellow-500;
}

[data-cache-strategy="minimal"] {
  @apply border-l-2 border-red-500;
}
</style>