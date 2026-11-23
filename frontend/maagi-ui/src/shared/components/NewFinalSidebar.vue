<template>
  <div class="flex min-h-0 flex-1 flex-col border-r border-gray-200 bg-white" :class="{ 'sidebar-collapsed': collapsed }">
    <!-- Logo + collapse toggle -->
    <div class="flex flex-1 flex-col overflow-y-auto pt-5 pb-4">
      <div class="flex flex-shrink-0 items-center px-4" :class="collapsed ? 'justify-center' : 'justify-between'">
        <span v-show="!collapsed" class="text-xl font-bold text-primary-600">MAAGI</span>
        <button
          type="button"
          @click="toggle"
          :title="collapsed ? t('navigation.expandSidebar', 'Expand sidebar') : t('navigation.collapseSidebar', 'Collapse sidebar')"
          :aria-label="collapsed ? t('navigation.expandSidebar', 'Expand sidebar') : t('navigation.collapseSidebar', 'Collapse sidebar')"
          class="rounded-md p-1.5 text-gray-400 hover:bg-gray-100 hover:text-gray-600 focus:outline-none focus:ring-2 focus:ring-primary-500"
        >
          <ChevronDoubleLeftIcon v-if="!collapsed" class="h-5 w-5" aria-hidden="true" />
          <ChevronDoubleRightIcon v-else class="h-5 w-5" aria-hidden="true" />
        </button>
      </div>

      <!-- Loading state while auth is initializing -->
      <div v-if="isAuthLoading" class="mt-8 flex-1 space-y-2 px-4">
        <!-- Skeleton loader for navigation -->
        <div class="animate-pulse space-y-3">
          <div class="h-8 bg-gray-200 rounded w-3/4"></div>
          <div class="h-8 bg-gray-200 rounded w-full"></div>
          <div class="h-8 bg-gray-200 rounded w-5/6"></div>
          <div class="h-8 bg-gray-200 rounded w-2/3"></div>
          <div class="mt-6 h-4 bg-gray-100 rounded w-1/2"></div>
          <div class="h-8 bg-gray-200 rounded w-full"></div>
          <div class="h-8 bg-gray-200 rounded w-4/5"></div>
          <div class="h-8 bg-gray-200 rounded w-3/4"></div>
        </div>
      </div>

      <!-- Navigation based on user role (only shown after auth is initialized) -->
      <nav v-else class="mt-8 flex-1 space-y-1 bg-white px-2">

        <!-- Debug Info (Development Only) - Hidden for now -->
        <div v-if="false && isDevelopment" class="p-2 bg-gray-800 text-white border border-gray-600 rounded text-xs font-mono">
          <div class="text-yellow-400 font-bold">🔍 Debug Info:</div>
          <div class="text-green-300">✉️ Email: {{ authStore.user?.email }}</div>
          <div class="text-cyan-300">🎭 UI Profile: {{ authStore.uiProfile || 'undefined' }}</div>
          <div class="text-purple-300">👑 Is System Admin: {{ isSystemAdmin }}</div>
          <div class="text-orange-300">📝 Roles: {{ authStore.user?.roles?.map(r => typeof r === 'string' ? r : r.name).join(', ') }}</div>
          <div class="text-green-400">✅ Navigation Working: {{ authStore.uiProfile === 'ADMIN_DASHBOARD' ? 'YES' : 'NO' }}</div>
          <div class="text-red-300">🛠️ Detection Method: {{ getDetectionMethod() }}</div>
        </div>

        <!-- System Administrator View -->
        <template v-if="isSystemAdmin">
          <SystemAdminNavigation @express-tenant-creation="handleExpressTenantCreation" />
        </template>

        <!-- Property Manager View - Enhanced Option 3 (prioritized) -->
        <template v-else-if="isPropertyManager">
          <StableEnhancedNavigation
            :cache-strategy="'aggressive'"
            :performance-mode="'optimized'"
            :badge-update-strategy="'real-time'"
            :show-updates-indicator="true"
            :enable-smart-role-adaptation="true"
            :debug-mode="isDevelopment"
            @navigation-ready="handleNavigationReady"
            @section-changed="handleSectionChanged"
            @action-executed="handleActionExecuted"
            @performance-alert="handlePerformanceAlert"
            class="w-full"
          />
        </template>

        <!-- Financial Manager View - Enhanced Option 3 -->
        <template v-else-if="isFinancialManager">
          <FinancialEnhancedNavigation
            :cache-strategy="'aggressive'"
            :performance-mode="'optimized'"
            :badge-update-strategy="'real-time'"
            :show-updates-indicator="true"
            :enable-smart-role-adaptation="true"
            :debug-mode="isDevelopment"
            @navigation-ready="handleNavigationReady"
            @section-changed="handleSectionChanged"
            @action-executed="handleActionExecuted"
            @performance-alert="handlePerformanceAlert"
            class="w-full"
          />
        </template>

        <!-- Agency Administrator View (Enhanced Option 3) -->
        <template v-else-if="isAgencyAdmin">
          <StableEnhancedNavigation
            :cache-strategy="'aggressive'"
            :performance-mode="'optimized'"
            :badge-update-strategy="'real-time'"
            :show-updates-indicator="true"
            :enable-smart-role-adaptation="true"
            :debug-mode="isDevelopment"
            @navigation-ready="handleNavigationReady"
            @section-changed="handleSectionChanged"
            @action-executed="handleActionExecuted"
            @performance-alert="handlePerformanceAlert"
            class="w-full"
          />
        </template>

        <!-- Property Owner View -->
        <template v-else-if="isPropertyOwner">
          <PropertyOwnerNavigation :has-tax-engagement="hasTaxEngagement" />
        </template>

        <!-- Tenant/Renter View -->
        <template v-else-if="isTenant">
          <RenterNavigation />
        </template>

        <!-- Fallback for unknown roles -->
        <template v-else>
          <div class="p-4 text-center text-gray-500">
            <p class="text-sm">{{ $t('navigation.accessDenied', 'Access not configured for your role') }}</p>
          </div>
        </template>

      </nav>
    </div>

    <!-- User info at bottom -->
    <div class="flex flex-shrink-0 border-t border-gray-200 p-4">
      <div class="flex items-center" :class="{ 'justify-center w-full': collapsed }">
        <div :title="collapsed ? userFullName : undefined">
          <div class="inline-block h-9 w-9 rounded-full bg-primary-600 text-white flex items-center justify-center">
            {{ userInitials }}
          </div>
        </div>
        <div v-show="!collapsed" class="ml-3">
          <p class="text-sm font-medium text-gray-700">{{ userFullName }}</p>
          <button
            @click="handleLogout"
            class="text-xs font-medium text-gray-500 hover:text-gray-700"
          >
            {{ $t('navigation.signOut') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { AGENCY_ADMIN_ROLES } from '@/utils/agencyAdmin'
import { computed, ref, watch, provide } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ChevronDoubleLeftIcon, ChevronDoubleRightIcon } from '@heroicons/vue/24/outline'
import { useAuthStore } from '@/stores/auth'
import { useTenantStore } from '@/stores/tenant'
import { useOwnerPortal } from '@/composables/useOwnerPortal'
import { useSidebarCollapsed } from '@/composables/useSidebarCollapsed'

// Icon-rail collapse state, shared with MainLayout (width) and provided to
// CollapsibleSection children so they render icon-only when collapsed.
const { collapsed, toggle, set } = useSidebarCollapsed()
provide('sidebarCollapsed', collapsed)
provide('expandSidebar', () => set(false))

// Import role-specific navigation components
import SystemAdminNavigation from './navigation/SystemAdminNavigation.vue'
import EnhancedNavigationSystem from '@/components/navigation/EnhancedNavigationSystem.vue'
import SimpleEnhancedNavigation from '@/components/navigation/SimpleEnhancedNavigation.vue'
import StableEnhancedNavigation from '@/components/navigation/StableEnhancedNavigation.vue'
import FinancialEnhancedNavigation from '@/components/navigation/FinancialEnhancedNavigation.vue'
import FinancialManagerNavigation from './navigation/FinancialManagerNavigation.vue'
import PropertyManagerNavigation from './navigation/PropertyManagerNavigation.vue'
import PropertyOwnerNavigation from './navigation/PropertyOwnerNavigation.vue'
import RenterNavigation from './navigation/RenterNavigation.vue'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const tenantStore = useTenantStore()
const { t } = useI18n()
const { hasTaxEngagement, fetchEngagements } = useOwnerPortal()

// Selected owner state for agency users
const selectedOwner = ref(null)

// Development mode detection
const isDevelopment = computed(() => import.meta.env.DEV)

// Auth loading state - show skeleton while auth is initializing
const isAuthLoading = computed(() => {
  return !authStore.isInitialized || authStore.isLoading
})

// Organization name from tenant context (resolved during login)
const organizationName = computed(() => {
  // Priority 1: Tenant store (populated from user data during login)
  if (tenantStore.tenantName &&
      tenantStore.tenantName !== 'My Organization' &&
      tenantStore.tenantName !== 'Unknown Tenant') {
    return tenantStore.tenantName
  }
  // Priority 2: EnhancedUser organizationContext (set from login API tenant_name)
  const user = authStore.user as any
  if (user?.organizationContext?.organizationName &&
      user.organizationContext.organizationName !== 'Organization') {
    return user.organizationContext.organizationName
  }
  // Fallback: Application name
  return 'MAAGI'
})

const userFullName = computed(() => {
  const user = authStore.user
  if (user) {
    const firstName = user.firstName || user.first_name || ''
    const lastName = user.lastName || user.last_name || ''
    if (firstName && lastName) {
      return `${firstName} ${lastName}`
    }
  }
  return 'User'
})

const userInitials = computed(() => {
  const user = authStore.user
  if (user) {
    const firstName = user.firstName || user.first_name || ''
    const lastName = user.lastName || user.last_name || ''

    if (firstName && lastName) {
      return `${firstName[0]}${lastName[0]}`.toUpperCase()
    }

    // Fallback to email initial if name not available
    if (user.email) {
      return user.email[0].toUpperCase()
    }
  }
  return 'U'
})

// Role detection - enhanced to work with UI profiles and role objects
const isSystemAdmin = computed(() => {
  const user = authStore.user
  if (!user) return false

  // First check auth store's computed uiProfile (most reliable)
  if (authStore.uiProfile === 'ADMIN_DASHBOARD') {
    return true
  }

  // Fallback to role names for backwards compatibility
  const userRoles = user.roles || []
  const result = userRoles.some(role => {
    const roleName = typeof role === 'string' ? role : role.name
    return roleName === 'Platform Administrator' ||
           roleName === 'System Admin' ||
           roleName === 'System Administrator' ||
           roleName === 'admin' ||
           roleName === 'system_admin' ||
           roleName === 'platform_administrator'
  })

  // Debug logging
  if (import.meta.env.DEV) {
    console.log('System Admin Detection Debug:', {
      authStoreUiProfile: authStore.uiProfile,
      userRoles: userRoles.map(r => typeof r === 'string' ? r : r.name),
      isSystemAdmin: result || authStore.uiProfile === 'ADMIN_DASHBOARD'
    })
  }

  return result || authStore.uiProfile === 'ADMIN_DASHBOARD'
})

const isAgencyAdmin = computed(() => {
  const user = authStore.user
  if (!user) return false

  // Check UI profile first (most reliable)
  if (authStore.uiProfile === 'AGENCY_DASHBOARD') {
    return true
  }

  const userRoles = user.roles || []
  return userRoles.some(role => {
    const roleName = typeof role === 'string' ? role : role.name
    // Agency administration: admin or owner (src/utils/agencyAdmin.ts)
    return AGENCY_ADMIN_ROLES.includes(roleName)
  })
})

const isFinancialManager = computed(() => {
  // Check UI profile first (reflects JWT, correct after tenant switch)
  if (authStore.uiProfile === 'FINANCIAL_DASHBOARD') {
    return true
  }

  const user = authStore.user
  if (!user) return false

  // First check user_type (primary indicator)
  if (user.userType === 'finance_manager') {
    return true
  }

  // Then check roles if user_type is not set
  const userRoles = user.roles || []
  return userRoles.some(role => {
    const roleName = typeof role === 'string' ? role : role.name
    return roleName === 'Agency Financial Manager' ||
           roleName === 'Financial Manager' ||
           roleName === 'Finance Manager' ||
           roleName === 'financial_manager' ||
           roleName === 'finance_manager'
  })
})

const isPropertyManager = computed(() => {
  const user = authStore.user
  if (!user) return false
  
  const userRoles = user.roles || []
  const result = userRoles.some(role => {
    const roleName = typeof role === 'string' ? role : role.name
    return roleName === 'Agency Property Manager' ||
           roleName === 'Property Manager' ||
           roleName === 'property_manager' ||
           roleName === 'Leasing Agent' ||
           roleName === 'leasing_agent' ||
           roleName === 'Leasing Coordinator' ||
           roleName === 'leasing_coordinator' ||
           roleName === 'Assistant Property Manager' ||
           roleName === 'assistant_property_manager'
  })
  
  // Debug logging
  if (import.meta.env.DEV) {
    console.log('Property Manager Detection Debug:', {
      userRoles: userRoles.map(r => typeof r === 'string' ? r : r.name),
      isPropertyManager: result
    })
  }
  
  return result
})

const isPropertyOwner = computed(() => {
  // In a switched context, the JWT uiProfile is authoritative.
  // If it's not OWNER_PORTAL, this user is NOT acting as an owner right now.
  if (authStore.uiProfile && authStore.uiProfile !== 'OWNER_PORTAL') {
    return false
  }

  const user = authStore.user
  if (!user) return false

  const userRoles = user.roles || []
  return userRoles.some(role => {
    const roleName = typeof role === 'string' ? role : role.name
    return roleName === 'Property Owner' ||
           roleName === 'owner' ||
           user.userType === 'owner'
  })
})

watch(isPropertyOwner, (isOwner) => {
  if (isOwner) fetchEngagements()
}, { immediate: true })

const isTenant = computed(() => {
  const user = authStore.user
  if (!user) return false
  
  // First check user_type (primary indicator)
  if (user.userType === 'tenant' || user.userType === 'renter') {
    return true
  }
  
  // Then check roles if user_type is not set
  const userRoles = user.roles || []
  return userRoles.some(role => {
    const roleName = typeof role === 'string' ? role : role.name
    return roleName === 'Tenant' ||
           roleName === 'Renter' ||
           roleName === 'tenant'
  })
})

// Handle owner selection from Owner Selector
const handleOwnerSelection = (owner: any) => {
  selectedOwner.value = owner
}

// Enhanced Navigation System event handlers
const handleNavigationReady = (config: any[]) => {
  if (isDevelopment.value) {
    console.log('Enhanced Navigation Ready:', config.length, 'sections loaded')
  }
}

const handleSectionChanged = (sectionId: string) => {
  if (isDevelopment.value) {
    console.log('Navigation: Section changed to', sectionId)
  }
}

const handleActionExecuted = (actionId: string, sectionId: string) => {
  if (isDevelopment.value) {
    console.log('Navigation: Quick action executed', { actionId, sectionId })
  }
}

const handlePerformanceAlert = (metric: string, value: number) => {
  console.warn(`Navigation Performance Alert: ${metric} = ${value}`)

  // Handle critical performance issues
  if (metric === 'lowPerformanceScore' && value < 40) {
    console.warn('Navigation performance critically low, consider page refresh')
  }
}

// Debug helper to show how system admin was detected
const getDetectionMethod = () => {
  const user = authStore.user
  if (!user) return 'No user'

  if (user.uiProfile === 'ADMIN_DASHBOARD') {
    return 'UI Profile'
  }

  const userRoles = user.roles || []
  const hasAdminRole = userRoles.some(role => {
    const roleName = typeof role === 'string' ? role : role.name
    return roleName === 'System Admin' ||
           roleName === 'System Administrator' ||
           roleName === 'admin' ||
           roleName === 'system_admin'
  })

  if (hasAdminRole) {
    return 'Role Name Match'
  }

  return 'Not Detected'
}

// Handle express tenant creation from navigation quick action
const handleExpressTenantCreation = () => {
  // Navigate to the tenant operations center where the modal will be triggered
  router.push({ name: 'tenant-operations-center', query: { action: 'express-create' } })
}

async function handleLogout() {
  try {
    await authStore.logout()
    await router.push({ name: 'login' })
  } catch (error) {
    console.error('Logout failed:', error)
  }
}
</script>
<style scoped>
/* Icon-only rail when collapsed: hide labels/badges, center icons.
   Targets the shared nav-item classes used by the enhanced navigations. */
.sidebar-collapsed :deep(.nav-label),
.sidebar-collapsed :deep(.nav-badge) {
  display: none;
}
.sidebar-collapsed :deep(.nav-item) {
  justify-content: center;
}
.sidebar-collapsed :deep(.nav-icon) {
  margin-right: 0;
}
.sidebar-collapsed :deep(.nav-subitem) {
  padding-left: 0;
}
</style>
