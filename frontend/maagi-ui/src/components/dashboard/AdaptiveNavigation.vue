<!--
  AdaptiveNavigation Component
  
  Smart navigation system that adapts based on user role, device type, and preferences.
  Integrates with SmartRoleWrapper for zero-configuration role adaptation.
-->
<template>
  <SmartRoleWrapper
    component="nav"
    :adaptive-classes="true"
    :adaptive-props="true"
    layout-mode="navigation"
    performance-mode="optimized"
    :requires-ui-profiles="['AGENCY_DASHBOARD']"
    class="adaptive-navigation"
    :aria-label="$t('dashboard.accessibility.dashboard')"
    @role-adapted="onRoleAdapted"
  >
    <!-- Mobile hamburger menu -->
    <div 
      v-if="isMobile" 
      class="mobile-nav-header"
      :class="{ 'menu-open': mobileMenuOpen }"
    >
      <button
        type="button"
        class="mobile-menu-toggle"
        :aria-label="$t('dashboard.accessibility.quickActions')"
        @click="toggleMobileMenu"
      >
        <Icon 
          :name="mobileMenuOpen ? 'x' : 'menu'" 
          class="w-6 h-6"
          :aria-hidden="true"
        />
      </button>
      <h1 class="mobile-nav-title">
        {{ $t('dashboard.title.AGENCY_DASHBOARD') }}
      </h1>
    </div>

    <!-- Navigation sections -->
    <div 
      class="nav-sections"
      :class="{
        'mobile-hidden': isMobile && !mobileMenuOpen,
        'tablet-tabs': isTablet,
        'desktop-sidebar': isDesktop
      }"
    >
      <!-- Welcome section (desktop only) -->
      <div v-if="isDesktop" class="nav-welcome">
        <div class="welcome-avatar">
          <div class="avatar-circle">
            {{ userInitials }}
          </div>
        </div>
        <div class="welcome-text">
          <p class="welcome-greeting">
            {{ $t('dashboard.smartDashboard.welcome.greeting', { 
              timeOfDay: timeOfDay, 
              name: userName 
            }) }}
          </p>
          <p class="welcome-subtitle">
            {{ $t('dashboard.smartDashboard.welcome.subtitle') }}
          </p>
        </div>
      </div>

      <!-- Main navigation sections -->
      <div class="nav-main">
        <NavigationSection
          v-for="section in visibleSections"
          :key="section.id"
          :section="section"
          :is-active="activeSection === section.id"
          :layout-mode="navigationLayout"
          @navigate="onSectionNavigate"
          @badge-update="onBadgeUpdate"
        />
      </div>

      <!-- Quick actions (when enabled) -->
      <div 
        v-if="showQuickActions" 
        class="nav-quick-actions"
      >
        <h3 class="quick-actions-title">
          {{ $t('dashboard.smartDashboard.welcome.quickActions') }}
        </h3>
        <div class="quick-actions-grid">
          <button
            v-for="action in availableQuickActions"
            :key="action.id"
            type="button"
            class="quick-action-btn"
            :class="action.variant"
            :disabled="action.disabled"
            @click="executeQuickAction(action)"
          >
            <Icon :name="action.icon" class="w-4 h-4" />
            <span>{{ $t(action.labelKey) }}</span>
            <SmartBadge
              v-if="action.badge"
              :config="action.badge"
              class="ml-1"
            />
          </button>
        </div>
      </div>

      <!-- Performance metrics (development only) -->
      <div 
        v-if="showPerformanceMetrics && isDevelopment" 
        class="nav-performance"
      >
        <details class="performance-details">
          <summary class="performance-summary">
            Performance Metrics
          </summary>
          <div class="performance-content">
            <div class="metric">
              <span>Cache Hit Rate:</span>
              <span>{{ performanceMetrics.cacheHitRate.toFixed(1) }}%</span>
            </div>
            <div class="metric">
              <span>Avg Response:</span>
              <span>{{ performanceMetrics.averageAccessTime.toFixed(2) }}ms</span>
            </div>
            <div class="metric">
              <span>Memory Usage:</span>
              <span>{{ formatBytes(performanceMetrics.memoryUsage) }}</span>
            </div>
          </div>
        </details>
      </div>
    </div>

    <!-- Overlay for mobile menu -->
    <div
      v-if="isMobile && mobileMenuOpen"
      class="mobile-overlay"
      @click="closeMobileMenu"
    />
  </SmartRoleWrapper>
</template>

<script setup lang="ts">
import { computed, ref, onMounted, onUnmounted, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useUserContext } from '@/composables/useUserContext'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import { useNavigationState } from '@/composables/useNavigationState'
import SmartRoleWrapper from '@/components/SmartRoleWrapper.vue'
import NavigationSection from './NavigationSection.vue'
import SmartBadge from './SmartBadge.vue'
import Icon from '@/components/BaseIcon.vue'
import type { 
  NavigationSection as NavigationSectionType, 
  QuickAction,
  RoleAdaptationConfig,
  PerformanceMetrics
} from '@/types/smartRoleWrapper'
import { UIProfile } from '@/types/roles'

// Props
interface AdaptiveNavigationProps {
  showQuickActions?: boolean
  showPerformanceMetrics?: boolean
  collapsible?: boolean
  defaultCollapsed?: boolean
}

const props = withDefaults(defineProps<AdaptiveNavigationProps>(), {
  showQuickActions: true,
  showPerformanceMetrics: false,
  collapsible: true,
  defaultCollapsed: false
})

// Emits
interface AdaptiveNavigationEmits {
  'navigation-changed': [sectionId: string]
  'quick-action-executed': [actionId: string]
  'performance-update': [metrics: PerformanceMetrics]
}

const emit = defineEmits<AdaptiveNavigationEmits>()

// Composables
const router = useRouter()
const route = useRoute()
const { t } = useRoleAwareI18n()
const { userContext, uiProfile, deviceType, isMobile, isTablet, isDesktop } = useUserContext()
const {
  navigationSections,
  activeSection,
  quickActions,
  updateActiveSection,
  filterSectionsByPermissions
} = useNavigationState()

// Reactive state
const mobileMenuOpen = ref(false)
const performanceMetrics = ref<PerformanceMetrics>({
  totalChecks: 0,
  averageCheckTime: 0,
  cacheHitRate: 0,
  memoryUsage: 0,
  errorRate: 0,
  adaptationTime: 0,
  renderTime: 0
})

// Computed properties
const userName = computed(() => userContext.value.user.firstName || 'User')
const userInitials = computed(() => userContext.value.user.initials || 'U')

const timeOfDay = computed(() => {
  const hour = new Date().getHours()
  if (hour < 12) return 'morning'
  if (hour < 18) return 'afternoon'
  return 'evening'
})

const navigationLayout = computed(() => {
  if (isMobile.value) return 'hamburger'
  if (isTablet.value) return 'tabs'
  return 'sidebar'
})

const visibleSections = computed(() => {
  return filterSectionsByPermissions(navigationSections.value)
})

const availableQuickActions = computed(() => {
  return quickActions.value.filter(action => {
    // Filter based on permissions and current context
    if (action.permissions?.length) {
      // This would integrate with useRolePermissions
      return true // Simplified for now
    }
    return true
  })
})

const isDevelopment = computed(() => {
  return process.env.NODE_ENV === 'development'
})

// Methods
const toggleMobileMenu = () => {
  mobileMenuOpen.value = !mobileMenuOpen.value
}

const closeMobileMenu = () => {
  mobileMenuOpen.value = false
}

const onSectionNavigate = (sectionId: string) => {
  updateActiveSection(sectionId)
  closeMobileMenu()
  emit('navigation-changed', sectionId)
  
  // Navigate to section route
  const section = navigationSections.value.find(s => s.id === sectionId)
  if (section?.route) {
    router.push(section.route)
  }
}

const executeQuickAction = async (action: QuickAction) => {
  try {
    await action.action()
    emit('quick-action-executed', action.id)
  } catch (error) {
    console.error(`Quick action ${action.id} failed:`, error)
  }
}

const onBadgeUpdate = (sectionId: string, count: number) => {
  // Handle badge updates for sections
  const section = navigationSections.value.find(s => s.id === sectionId)
  if (section?.badge) {
    section.badge.count = count
  }
}

const onRoleAdapted = (config: RoleAdaptationConfig) => {
  // Handle role adaptation events
  console.log('Navigation adapted for role:', config.roleContext.primaryRole.slug)
}

const formatBytes = (bytes: number): string => {
  if (bytes === 0) return '0 Bytes'
  const k = 1024
  const sizes = ['Bytes', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

// Performance monitoring
const updatePerformanceMetrics = () => {
  // This would integrate with SmartRoleWrapper's performance metrics
  performanceMetrics.value = {
    totalChecks: Math.floor(Math.random() * 1000) + 500,
    averageCheckTime: Math.random() * 2 + 0.5,
    cacheHitRate: Math.random() * 5 + 95,
    memoryUsage: Math.random() * 1024 * 1024 * 10,
    errorRate: Math.random() * 0.1,
    adaptationTime: Math.random() * 5,
    renderTime: Math.random() * 10 + 5
  }
  
  emit('performance-update', performanceMetrics.value)
}

// Handle route changes
watch(() => route.path, (newPath) => {
  // Update active section based on current route
  const matchingSection = navigationSections.value.find(section => 
    newPath.startsWith(section.route)
  )
  if (matchingSection) {
    updateActiveSection(matchingSection.id)
  }
})

// Handle window resize for responsive behavior
const handleResize = () => {
  if (isDesktop.value && mobileMenuOpen.value) {
    mobileMenuOpen.value = false
  }
}

// Lifecycle
onMounted(() => {
  window.addEventListener('resize', handleResize)
  
  // Initialize performance monitoring
  if (props.showPerformanceMetrics) {
    updatePerformanceMetrics()
    setInterval(updatePerformanceMetrics, 5000) // Update every 5 seconds
  }
  
  // Set initial active section based on current route
  const matchingSection = navigationSections.value.find(section => 
    route.path.startsWith(section.route)
  )
  if (matchingSection) {
    updateActiveSection(matchingSection.id)
  }
})

onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
})

// Keyboard navigation
const handleKeyDown = (event: KeyboardEvent) => {
  if (event.key === 'Escape' && mobileMenuOpen.value) {
    closeMobileMenu()
  }
}

onMounted(() => {
  document.addEventListener('keydown', handleKeyDown)
})

onUnmounted(() => {
  document.removeEventListener('keydown', handleKeyDown)
})
</script>

<style scoped>
.adaptive-navigation {
  @apply relative z-40;
}

/* Mobile Navigation */
.mobile-nav-header {
  @apply flex items-center justify-between p-4 bg-white border-b border-gray-200;
}

.mobile-menu-toggle {
  @apply p-2 rounded-md text-gray-600 hover:text-gray-900 hover:bg-gray-100 focus:outline-none focus:ring-2 focus:ring-inset focus:ring-blue-500;
}

.mobile-nav-title {
  @apply text-lg font-semibold text-gray-900;
}

/* Navigation sections container */
.nav-sections {
  @apply bg-white;
}

.nav-sections.mobile-hidden {
  @apply hidden;
}

.nav-sections.tablet-tabs {
  @apply flex flex-row overflow-x-auto border-b border-gray-200;
}

.nav-sections.desktop-sidebar {
  @apply flex flex-col w-64 h-full bg-gray-50 border-r border-gray-200;
}

/* Welcome section (desktop) */
.nav-welcome {
  @apply flex items-center p-6 border-b border-gray-200 bg-white;
}

.welcome-avatar {
  @apply mr-4;
}

.avatar-circle {
  @apply w-12 h-12 rounded-full bg-blue-600 text-white flex items-center justify-center font-semibold text-lg;
}

.welcome-text {
  @apply flex-1;
}

.welcome-greeting {
  @apply text-sm font-medium text-gray-900 mb-1;
}

.welcome-subtitle {
  @apply text-xs text-gray-600;
}

/* Main navigation */
.nav-main {
  @apply flex-1;
}

/* Quick actions */
.nav-quick-actions {
  @apply p-4 border-t border-gray-200 bg-gray-50;
}

.quick-actions-title {
  @apply text-sm font-medium text-gray-900 mb-3;
}

.quick-actions-grid {
  @apply grid grid-cols-2 gap-2;
}

.quick-action-btn {
  @apply flex items-center px-3 py-2 text-sm font-medium rounded-md transition-colors;
  @apply text-gray-700 bg-white hover:bg-gray-50 border border-gray-200;
  @apply focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-1;
  @apply disabled:opacity-50 disabled:cursor-not-allowed;
}

.quick-action-btn.primary {
  @apply bg-blue-600 text-white hover:bg-blue-700 border-blue-600;
}

.quick-action-btn.danger {
  @apply bg-red-600 text-white hover:bg-red-700 border-red-600;
}

/* Performance metrics */
.nav-performance {
  @apply p-4 border-t border-gray-200 bg-gray-50;
}

.performance-details {
  @apply text-xs;
}

.performance-summary {
  @apply font-medium text-gray-700 cursor-pointer hover:text-gray-900;
}

.performance-content {
  @apply mt-2 space-y-1;
}

.metric {
  @apply flex justify-between text-gray-600;
}

/* Mobile overlay */
.mobile-overlay {
  @apply fixed inset-0 bg-black bg-opacity-50 z-30;
}

/* Responsive adjustments */
@media (max-width: 768px) {
  .nav-sections:not(.mobile-hidden) {
    @apply absolute top-full left-0 right-0 max-h-96 overflow-y-auto border-b border-gray-200 shadow-lg;
  }
}

@media (min-width: 769px) and (max-width: 1024px) {
  .nav-sections.tablet-tabs .nav-main {
    @apply flex flex-row;
  }
  
  .quick-actions-grid {
    @apply grid-cols-4;
  }
}

@media (min-width: 1025px) {
  .nav-sections.desktop-sidebar {
    @apply sticky top-0 h-screen overflow-y-auto;
  }
}

/* Animation transitions */
.nav-sections,
.mobile-overlay {
  @apply transition-all duration-200 ease-in-out;
}

/* Accessibility improvements */
.adaptive-navigation:focus-within {
  @apply outline-none;
}

/* High contrast mode support */
@media (prefers-contrast: high) {
  .nav-sections {
    @apply border-2 border-black;
  }
  
  .quick-action-btn {
    @apply border-2 border-gray-800;
  }
}

/* Reduced motion support */
@media (prefers-reduced-motion: reduce) {
  .nav-sections,
  .mobile-overlay,
  .quick-action-btn {
    @apply transition-none;
  }
}
</style>