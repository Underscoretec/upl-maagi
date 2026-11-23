<template>
  <div class="enhanced-navigation-system">
    <!-- Navigation with SmartRoleWrapper Integration -->
    <SmartRoleWrapper
      :adaptive-layout="true"
      :adaptive-props="true"
      :adaptive-classes="true"
      layout-mode="panel"
      density="comfortable"
      :debug-mode="debugMode"
    >
      <template #default="{ roleContext }">
        <AdaptiveNavigation
          :config="enhancedNavigationConfig"
          :cache-strategy="cacheStrategy"
          :performance-mode="performanceMode"
          :badge-update-strategy="badgeUpdateStrategy"
          :show-updates-indicator="showUpdatesIndicator"
          @section-activated="handleSectionActivated"
          @quick-action-executed="handleQuickActionExecuted"
          @performance-update="handlePerformanceUpdate"
          class="role-adapted-navigation"
          :class="getRoleBasedNavigationClasses(roleContext)"
        />
      </template>
    </SmartRoleWrapper>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import SmartRoleWrapper from '@/components/adaptive/SmartRoleWrapper.vue'
import AdaptiveNavigation from './AdaptiveNavigation.vue'
import { useUserContext } from '@/composables/useUserContext'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { useBadgeCountStore } from '@/stores/badgeCountStore'
import { useNavigationStore } from '@/stores/navigationStore'
import type { NavigationSection } from '@/stores/navigationStore'
import type { QuickAction } from '@/config/quickActionsConfig'
import type { UIProfile } from '@/types/roles'

interface Props {
  // Performance settings
  cacheStrategy?: 'aggressive' | 'moderate' | 'minimal'
  performanceMode?: 'optimized' | 'standard' | 'debug'
  badgeUpdateStrategy?: 'real-time' | 'polling' | 'manual'
  showUpdatesIndicator?: boolean
  debugMode?: boolean

  // Customization
  enableSmartRoleAdaptation?: boolean
  customNavigationConfig?: NavigationSection[]
}

const props = withDefaults(defineProps<Props>(), {
  cacheStrategy: 'aggressive',
  performanceMode: 'optimized',
  badgeUpdateStrategy: 'real-time',
  showUpdatesIndicator: true,
  debugMode: false,
  enableSmartRoleAdaptation: true
})

const emit = defineEmits<{
  navigationReady: [config: NavigationSection[]]
  sectionChanged: [sectionId: string]
  actionExecuted: [actionId: string, sectionId: string]
  performanceAlert: [metric: string, value: number]
}>()

const router = useRouter()
const { user, uiProfile } = useUserContext()
const { hasPermission } = useRolePermissions()
const badgeStore = useBadgeCountStore()
const navigationStore = useNavigationStore()

// Enhanced navigation configuration with SmartRoleWrapper integration
const enhancedNavigationConfig = computed(() => {
  if (props.customNavigationConfig) {
    return props.customNavigationConfig
  }

  return generateRoleBasedNavigationConfig()
})

const generateRoleBasedNavigationConfig = (): NavigationSection[] => {
  const currentProfile = uiProfile.value
  const baseConfig: NavigationSection[] = []

  // Dashboard - Always present
  baseConfig.push({
    id: 'dashboard',
    titleKey: `navigation.dashboard.${currentProfile}`,
    icon: 'HomeIcon',
    route: { name: 'dashboard' },
    priority: 1,
    badgeType: 'count',
    quickActions: ['generateReport'],
    metadata: { category: 'core', alwaysVisible: true }
  })

  // Property Owners - Enhanced with role adaptation
  if (hasPermission('property_owners:read')) {
    baseConfig.push({
      id: 'property-owners',
      titleKey: 'navigation.propertyOwners',
      icon: 'UsersIcon',
      route: { name: 'owners-list' },
      priority: 2,
      badgeType: 'enhanced',
      requiresPermission: 'property_owners:read',
      quickActions: ['addClient', 'analytics', 'bulkProcess'],
      subsections: [
        {
          id: 'owner-dashboard',
          titleKey: 'navigation.ownerDashboard',
          route: { name: 'owner-dashboard' },
          badges: ['new-clients'],
          requiresPermission: 'property_owners:read'
        },
        {
          id: 'owner-agreements',
          titleKey: 'navigation.ownerAgreements',
          route: { name: 'owner-agreements' },
          requiresPermission: 'property_owners:write'
        }
      ],
      metadata: { category: 'management', priority: 'high' }
    })
  }

  // Properties - Enhanced
  if (hasPermission('properties:read')) {
    baseConfig.push({
      id: 'properties',
      titleKey: `navigation.properties.${currentProfile}`,
      icon: 'BuildingOfficeIcon',
      route: { name: 'properties-list' },
      priority: 3,
      badgeType: 'enhanced',
      requiresPermission: 'properties:read',
      quickActions: ['addProperty', 'assignProperty', 'vacancyManagement'],
      subsections: [
        {
          id: 'rental-assignments',
          titleKey: 'navigation.rentalAssignments',
          route: { name: 'rental-assignments' },
          requiresPermission: 'properties:write'
        },
        {
          id: 'sale-assignments',
          titleKey: 'navigation.saleAssignments',
          route: { name: 'sale-assignments' },
          requiresPermission: 'properties:write'
        }
      ],
      metadata: { category: 'management', priority: 'high' }
    })
  }

  // Renter Management - NEW Phase 4 Section
  if (hasPermission('renters:read')) {
    baseConfig.push({
      id: 'renter-management',
      titleKey: 'dashboard.smartDashboard.sections.renters.title',
      icon: 'UserGroupIcon',
      priority: 4,
      badgeType: 'new',
      requiresPermission: 'renters:read',
      quickActions: ['screenApplicant', 'onboardTenant', 'processRenewal'],
      subsections: [
        {
          id: 'renter-screening',
          titleKey: 'dashboard.smartDashboard.sections.renters.applicantScreening',
          route: { name: 'renter-screening' },
          badges: ['pending-applications'],
          requiresPermission: 'renters:write'
        },
        {
          id: 'renter-onboarding',
          titleKey: 'dashboard.smartDashboard.sections.renters.renterOnboarding',
          route: { name: 'renter-onboarding' },
          requiresPermission: 'renters:write'
        },
        {
          id: 'active-renters',
          titleKey: 'dashboard.smartDashboard.sections.renters.activeRenters',
          route: { name: 'active-renters' },
          requiresPermission: 'renters:read'
        },
        {
          id: 'renter-offboarding',
          titleKey: 'dashboard.smartDashboard.sections.renters.offboarding',
          route: { name: 'renter-offboarding' },
          requiresPermission: 'renters:write'
        }
      ],
      metadata: { category: 'workflow', priority: 'new', phase: 4 }
    })
  }

  // Operations - NEW Phase 4 Section
  if (hasPermission('operations:read')) {
    baseConfig.push({
      id: 'operations',
      titleKey: 'dashboard.smartDashboard.sections.operations.title',
      icon: 'CogIcon',
      priority: 6,
      badgeType: 'enhanced',
      requiresPermission: 'operations:read',
      quickActions: ['staffManagement', 'performanceAnalytics', 'generateReport'],
      subsections: [
        {
          id: 'staff-management',
          titleKey: 'dashboard.smartDashboard.sections.operations.staffManagement',
          route: { name: 'staff-management' },
          badges: ['staff-alerts'],
          requiresPermission: 'operations:read'
        },
        {
          id: 'performance-analytics',
          titleKey: 'dashboard.smartDashboard.sections.operations.performanceAnalytics',
          route: { name: 'performance-analytics' },
          requiresPermission: 'operations:read'
        }
      ],
      metadata: { category: 'management', priority: 'enhanced' }
    })
  }

  return baseConfig.sort((a, b) => a.priority - b.priority)
}

// Role-based navigation styling
const getRoleBasedNavigationClasses = (roleContext: any) => {
  const classes = ['enhanced-nav']

  if (roleContext?.uiProfile) {
    classes.push(`nav-profile-${roleContext.uiProfile.toLowerCase()}`)
  }

  if (roleContext?.deviceType) {
    classes.push(`nav-device-${roleContext.deviceType}`)
  }

  // Performance mode styling
  if (props.performanceMode === 'debug') {
    classes.push('nav-debug-mode')
  }

  return classes.join(' ')
}

// Event handlers
const handleSectionActivated = (section: NavigationSection) => {
  emit('sectionChanged', section.id)

  // Track navigation analytics
  if (props.debugMode) {
    console.log('Enhanced Navigation: Section activated', section)
  }
}

const handleQuickActionExecuted = (action: QuickAction, section: NavigationSection) => {
  emit('actionExecuted', action.id, section.id)

  // Execute action based on type
  switch (action.action) {
    case 'navigate':
      if (action.href?.startsWith('/')) {
        router.push(action.href)
      }
      break
    case 'modal':
      // Emit event for parent to handle modal
      break
    case 'custom':
      // Handle custom actions
      break
  }

  if (props.debugMode) {
    console.log('Enhanced Navigation: Quick action executed', action, section)
  }
}

const handlePerformanceUpdate = (stats: any) => {
  // Monitor performance metrics
  if (stats.performanceScore < 60) {
    emit('performanceAlert', 'lowPerformanceScore', stats.performanceScore)
  }

  if (stats.cacheHitRate < 0.7) {
    emit('performanceAlert', 'lowCacheHitRate', stats.cacheHitRate)
  }

  if (props.debugMode) {
    console.log('Enhanced Navigation: Performance update', stats)
  }
}

// Lifecycle
onMounted(() => {
  // Initialize badge counts
  badgeStore.refreshAllCounts()

  // Emit ready event
  emit('navigationReady', enhancedNavigationConfig.value)

  if (props.debugMode) {
    console.log('Enhanced Navigation System: Initialized with config', enhancedNavigationConfig.value)
  }
})
</script>

<style scoped>
.enhanced-navigation-system {
  @apply w-full h-full;
}

.role-adapted-navigation {
  @apply transition-all duration-300 ease-in-out;
}

/* Profile-specific navigation styling */
.nav-profile-admin_dashboard {
  @apply border-l-2 border-red-500;
}

.nav-profile-agency_dashboard {
  @apply border-l-2 border-blue-500;
}

.nav-profile-property_dashboard {
  @apply border-l-2 border-green-500;
}

.nav-profile-financial_dashboard {
  @apply border-l-2 border-purple-500;
}

.nav-profile-owner_portal {
  @apply border-l-2 border-yellow-500;
}

.nav-profile-vendor_portal {
  @apply border-l-2 border-orange-500;
}

.nav-profile-renter_portal {
  @apply border-l-2 border-teal-500;
}

/* Device-specific styling */
.nav-device-mobile {
  @apply text-sm;
}

.nav-device-tablet {
  @apply text-base;
}

.nav-device-desktop {
  @apply text-sm;
}

/* Debug mode styling */
.nav-debug-mode {
  @apply relative;
}

.nav-debug-mode::before {
  content: "🔧 DEBUG";
  @apply absolute -top-6 right-0 px-2 py-1;
  @apply text-xs font-mono text-orange-600 bg-orange-100;
  @apply rounded border border-orange-200;
  @apply z-50;
}

/* Performance optimizations */
.enhanced-nav {
  @apply transform-gpu;
  will-change: transform;
}

/* Responsive design */
@media (max-width: 768px) {
  .role-adapted-navigation {
    @apply text-sm;
  }
}

@media (max-width: 640px) {
  .role-adapted-navigation {
    @apply text-xs;
  }
}
</style>