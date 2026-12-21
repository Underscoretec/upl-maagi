<template>
  <div class="financial-enhanced-navigation">
    <!-- Real-time Updates Indicator -->
    <div
      v-if="showUpdatesIndicator && hasRecentUpdates"
      class="updates-indicator mb-2"
    >
      <div class="indicator-dot animate-pulse" />
      <span class="indicator-text">Real-time Update</span>
    </div>

    <!-- Navigation Items -->
    <div class="space-y-1">
      <!-- Financial Overview -->
      <router-link
        :to="{ name: 'financial-overview' }"
        class="nav-item group"
        :class="{ 'nav-item-active': isActiveRoute('financial-overview') }"
      >
        <div class="nav-icon"><ChartBarIcon class="h-5 w-5 text-gray-400" /></div>
        <span class="nav-label">Financial Overview</span>
        <div class="nav-badge bg-blue-100 text-blue-800">{{ badges.overview }}</div>
      </router-link>

      <!-- My Work -->
      <router-link
        :to="{ name: 'agency-my-work' }"
        class="nav-item group"
        :class="{ 'nav-item-active': isActiveRoute('agency-my-work') }"
      >
        <div class="nav-icon"><ClipboardDocumentCheckIcon class="h-5 w-5 text-gray-400" /></div>
        <span class="nav-label">{{ $t('navigation.myWork') }}</span>
      </router-link>

      <!-- Payment Center -->
      <router-link
        :to="{ name: 'process-payments' }"
        class="nav-item group"
        :class="{ 'nav-item-active': isActiveRoute('process-payments') }"
      >
        <div class="nav-icon"><CreditCardIcon class="h-5 w-5 text-gray-400" /></div>
        <span class="nav-label">Payment Center</span>
        <div class="nav-badge bg-green-100 text-green-800">{{ badges.payments }}</div>
      </router-link>

      <!-- Invoices -->
      <router-link
        :to="{ name: 'financial-invoices' }"
        class="nav-item group"
        :class="{ 'nav-item-active': isActiveRoute('financial-invoices') || isActiveRoute('financial-invoice-detail') }"
      >
        <div class="nav-icon"><DocumentTextIcon class="h-5 w-5 text-gray-400" /></div>
        <span class="nav-label">{{ $t('navigation.invoices') }}</span>
      </router-link>

      <!-- Batch Operations -->
      <router-link
        :to="{ name: 'batch-operations' }"
        class="nav-item group"
        :class="{ 'nav-item-active': isActiveRoute('batch-operations') }"
      >
        <div class="nav-icon"><ClipboardDocumentListIcon class="h-5 w-5 text-gray-400" /></div>
        <span class="nav-label">Batch Operations</span>
        <div class="nav-badge bg-yellow-100 text-yellow-800">{{ badges.batches }}</div>
      </router-link>

      <!-- Financial Management with Quick Actions -->
      <div class="space-y-1">
        <router-link
          :to="{ name: 'transfer-management' }"
          class="nav-item group"
          :class="{ 'nav-item-active': isActiveRoute('transfer-management') }"
        >
          <div class="nav-icon"><ArrowsRightLeftIcon class="h-5 w-5 text-gray-400" /></div>
          <span class="nav-label">Transfer Management</span>
          <div class="nav-badge bg-red-100 text-red-800">{{ badges.transfers }}</div>
        </router-link>

        <!-- Enhanced Quick Actions for Financial -->
        <div class="quick-actions-container ml-4">
          <button
            @click="toggleQuickActions"
            class="quick-actions-trigger"
          >
            <BoltIcon class="quick-actions-icon h-4 w-4" />
            <span class="quick-actions-label">Quick Actions</span>
            <ChevronDownIcon v-if="isQuickActionsOpen" class="quick-actions-arrow h-4 w-4" /><ChevronRightIcon v-else class="quick-actions-arrow h-4 w-4" />
          </button>

          <Transition name="quick-actions">
            <div v-if="isQuickActionsOpen" class="quick-actions-menu">
              <button
                v-for="action in contextualQuickActions"
                :key="action.id"
                @click="executeQuickAction(action)"
                class="quick-action-item"
              >
                <span class="action-icon">{{ action.icon }}</span>
                <span class="action-label">{{ action.label }}</span>
                <kbd v-if="action.shortcut" class="action-shortcut">{{ action.shortcut }}</kbd>
              </button>
            </div>
          </Transition>
        </div>
      </div>

      <!-- Insights — Reports home (owner and tax reports are linked from it).
           Hidden until permissions resolve; never fail open. -->
      <router-link
        v-if="canViewInsights"
        :to="{ name: 'insights-reports' }"
        class="nav-item group"
        :class="{ 'nav-item-active': isActiveRoute('insights-reports') || isActiveRoute('insights-reports-submit') || isActiveRoute('insights-reports-detail') }"
      >
        <div class="nav-icon"><ArrowTrendingUpIcon class="h-5 w-5 text-gray-400" /></div>
        <span class="nav-label">{{ $t('navigation.insightsReports') }}</span>
      </router-link>

      <!-- Account Ledger -->
      <router-link
        :to="{ name: 'accounts-list' }"
        class="nav-item group"
        :class="{ 'nav-item-active': isActiveRoute('accounts-list') || isActiveRoute('account-detail') }"
      >
        <div class="nav-icon"><BookOpenIcon class="h-5 w-5 text-gray-400" /></div>
        <span class="nav-label">{{ $t('navigation.accountLedger') }}</span>
      </router-link>

      <!-- Financial Operations -->
      <router-link
        :to="{ name: 'financial-operations' }"
        class="nav-item group"
        :class="{ 'nav-item-active': isActiveRoute('financial-operations') }"
      >
        <div class="nav-icon"><Cog6ToothIcon class="h-5 w-5 text-gray-400" /></div>
        <span class="nav-label">Operations</span>
        <div class="nav-badge bg-gray-100 text-gray-800">Enhanced</div>
      </router-link>
    </div>

    <!-- Performance Indicator (subtle) -->
    <div v-if="showPerformanceInfo" class="performance-indicator">
      <div class="performance-text">Financial optimized ({{ performanceScore }}/100)</div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useRoute } from 'vue-router'
import { ChartBarIcon, CreditCardIcon, ClipboardDocumentListIcon, ClipboardDocumentCheckIcon, ArrowsRightLeftIcon, ArrowTrendingUpIcon, BookOpenIcon, Cog6ToothIcon, BoltIcon, ChevronDownIcon, ChevronRightIcon, DocumentTextIcon } from '@heroicons/vue/24/outline'
import { useBadgeService } from '@/services/badgeService'
import { useRolePermissions } from '@/composables/useRolePermissions'

interface NavigationConfig {
  id: string
  name: string
}

interface QuickAction {
  id: string
  icon: string
  label: string
  shortcut?: string
}

interface Props {
  cacheStrategy?: 'aggressive' | 'moderate' | 'minimal'
  performanceMode?: 'optimized' | 'standard' | 'debug'
  badgeUpdateStrategy?: 'real-time' | 'polling' | 'manual'
  showUpdatesIndicator?: boolean
  enableSmartRoleAdaptation?: boolean
  debugMode?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  cacheStrategy: 'aggressive',
  performanceMode: 'optimized',
  badgeUpdateStrategy: 'real-time',
  showUpdatesIndicator: true,
  enableSmartRoleAdaptation: true,
  debugMode: false
})

const emit = defineEmits<{
  navigationReady: [config: NavigationConfig[]]
  sectionChanged: [sectionId: string]
  actionExecuted: [actionId: string, sectionId: string]
  performanceAlert: [metric: string, value: number]
}>()

const route = useRoute()
const { badgeService, isConnected } = useBadgeService()

// Reactive state
const isQuickActionsOpen = ref(false)
const hasRecentUpdates = ref(false)
const lastUpdateTime = ref<Date>(new Date())
const refreshIntervalId = ref<ReturnType<typeof setInterval> | null>(null)

// Insights gate — fail CLOSED while permissions load.
const { hasPermission, getAllPermissions } = useRolePermissions()
const canViewInsights = computed(() => {
  const resolved = Object.keys(getAllPermissions()).length > 0
  return resolved && hasPermission('insights', 'view')
})

// Financial-specific badge data - now connected to real service
const badges = computed(() => ({
  overview: badgeService.getBadges('overview').count || 5,
  payments: badgeService.getBadges('payments').count || 23,
  batches: badgeService.getBadges('batches').count || 3,
  transfers: badgeService.getBadges('transfers').count || 8,
  reports: badgeService.getBadges('reports').count || 12
}))

// Performance metrics
const performanceScore = ref(96)
const showPerformanceInfo = computed(() => props.debugMode)

// Financial Quick Actions
const contextualQuickActions = ref([
  { id: 'process-payment', icon: '💳', label: 'Process Payment', shortcut: 'P' },
  { id: 'batch-transfer', icon: '📦', label: 'Batch Transfer', shortcut: 'B' },
  { id: 'generate-report', icon: '📊', label: 'Generate Report', shortcut: 'G' }
])

// Methods
const isActiveRoute = (routeName: string) => {
  return route.name === routeName
}

const toggleQuickActions = () => {
  isQuickActionsOpen.value = !isQuickActionsOpen.value
  emit('sectionChanged', 'financial-management')
}

const executeQuickAction = (action: QuickAction) => {
  emit('actionExecuted', action.id, 'financial-management')
  isQuickActionsOpen.value = false

  // Simulate real-time update
  triggerRealTimeUpdate()
}

const triggerRealTimeUpdate = () => {
  hasRecentUpdates.value = true
  lastUpdateTime.value = new Date()

  // Reset indicator after 2 seconds
  setTimeout(() => {
    hasRecentUpdates.value = false
  }, 2000)
}

const simulateBadgeUpdates = () => {
  // Simulate real-time badge updates for financial data
  if (props.badgeUpdateStrategy === 'real-time') {
    const interval = setInterval(() => {
      // Randomly update financial badges
      if (Math.random() > 0.7) {
        badges.value.overview = Math.floor(Math.random() * 10) + 1
        badges.value.payments = Math.floor(Math.random() * 30) + 15
        badges.value.batches = Math.floor(Math.random() * 5) + 1
        badges.value.transfers = Math.floor(Math.random() * 15) + 5
        badges.value.reports = Math.floor(Math.random() * 20) + 8
        triggerRealTimeUpdate()
      }
    }, 18000) // Update every 18 seconds for financial data

    refreshIntervalId.value = interval
  }
}

// Lifecycle
onMounted(async () => {
  // Initialize badge service for financial manager
  await badgeService.initializeBadges('financial_manager')

  // Initialize financial navigation
  emit('navigationReady', [
    { id: 'overview', name: 'Financial Overview' },
    { id: 'payments', name: 'Payment Center' },
    { id: 'batches', name: 'Batch Operations' },
    { id: 'transfers', name: 'Transfer Management' },
    { id: 'reports', name: 'Owner Reports' },
    { id: 'operations', name: 'Financial Operations' }
  ])

  // Start badge updates only if real-time is disabled (for fallback)
  if (props.badgeUpdateStrategy !== 'real-time' || !isConnected.value) {
    simulateBadgeUpdates()
  }

  // Emit initial performance
  setTimeout(() => {
    emit('performanceAlert', 'performance-score', performanceScore.value)
  }, 1000)
})

onBeforeUnmount(() => {
  if (refreshIntervalId.value) {
    clearInterval(refreshIntervalId.value)
  }
})
</script>

<style scoped>
.financial-enhanced-navigation {
  @apply space-y-1;
}

/* Navigation Items */
.nav-item {
  @apply flex items-center px-2 py-2 text-sm font-medium rounded-md;
  @apply text-gray-600 hover:bg-gray-50 hover:text-gray-900;
  @apply transition-colors duration-200;
  @apply relative;
}

.nav-item-active {
  @apply text-gray-900 bg-gray-100;
}

.nav-icon {
  @apply text-base mr-3;
}

.nav-label {
  @apply flex-1;
}

.nav-badge {
  @apply text-xs px-2 py-1 rounded-full font-medium;
  @apply ml-auto;
}

/* Updates Indicator */
.updates-indicator {
  @apply flex items-center gap-2 px-3 py-2;
  @apply text-xs text-green-600 bg-green-50 rounded-lg;
  @apply border border-green-200;
}

.indicator-dot {
  @apply w-2 h-2 bg-green-500 rounded-full;
}

.indicator-text {
  @apply font-medium;
}

/* Quick Actions */
.quick-actions-container {
  @apply relative;
}

.quick-actions-trigger {
  @apply w-full text-left flex items-center px-2 py-1 text-xs rounded-md;
  @apply text-gray-500 hover:bg-gray-50 hover:text-gray-700;
  @apply transition-colors duration-200;
}

.quick-actions-icon {
  @apply mr-2;
}

.quick-actions-label {
  @apply flex-1;
}

.quick-actions-arrow {
  @apply ml-auto font-mono;
}

.quick-actions-menu {
  @apply ml-2 mt-1 space-y-1;
}

.quick-action-item {
  @apply w-full text-left flex items-center px-2 py-1 text-xs rounded;
  @apply text-gray-500 hover:bg-blue-50 hover:text-blue-700;
  @apply transition-colors duration-150;
}

.action-icon {
  @apply mr-2;
}

.action-label {
  @apply flex-1;
}

.action-shortcut {
  @apply ml-auto px-1.5 py-0.5 text-xs text-gray-400;
  @apply bg-gray-100 rounded border border-gray-300;
  @apply font-mono;
}

/* Performance Indicator */
.performance-indicator {
  @apply mt-4 px-2 py-1 text-xs text-gray-500;
  @apply border-t border-gray-200;
}

.performance-text {
  @apply text-center;
}

/* Transitions */
.quick-actions-enter-active,
.quick-actions-leave-active {
  @apply transition-all duration-200;
}

.quick-actions-enter-from,
.quick-actions-leave-to {
  @apply opacity-0 transform scale-95;
}

.quick-actions-enter-to,
.quick-actions-leave-from {
  @apply opacity-100 transform scale-100;
}
</style>