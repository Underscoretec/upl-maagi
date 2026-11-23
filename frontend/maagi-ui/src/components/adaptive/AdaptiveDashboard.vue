<!--
  AdaptiveDashboard Component
  
  Dashboard layout that adapts its structure and content based on the user's
  UI profile and role permissions. Provides different dashboard experiences
  for different types of users.
-->
<template>
  <div :class="dashboardClass">
    <!-- Dashboard header -->
    <div class="dashboard-header mb-8">
      <div class="flex items-center justify-between">
        <div>
          <h1 class="text-2xl font-bold text-gray-900">
            {{ dashboardTitle }}
          </h1>
          <p class="text-gray-600">
            {{ dashboardSubtitle }}
          </p>
        </div>
        <div class="flex items-center space-x-4">
          <!-- Quick actions based on role -->
          <PermissionGuard 
            v-for="action in quickActions" 
            :key="action.id"
            :requires-permission="action.permission"
            :requires-role="action.role"
          >
            <button
              @click="handleQuickAction(action)"
              :class="[
                'inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm',
                action.primary 
                  ? 'text-white bg-blue-600 hover:bg-blue-700' 
                  : 'text-gray-700 bg-white border-gray-300 hover:bg-gray-50'
              ]"
            >
              <component :is="action.icon" v-if="action.icon" class="mr-2 h-4 w-4" />
              {{ action.label }}
            </button>
          </PermissionGuard>
        </div>
      </div>
    </div>

    <!-- Dashboard content grid -->
    <div :class="gridClass">
      <!-- Key metrics/stats cards -->
      <div v-if="showMetrics" :class="metricsGridClass">
        <template v-for="metric in dashboardMetrics" :key="metric.id">
          <PermissionGuard 
            :requires-permission="metric.permission"
            :requires-role="metric.role"
          >
            <div class="bg-white overflow-hidden shadow rounded-lg">
              <div class="p-5">
                <div class="flex items-center">
                  <div class="flex-shrink-0">
                    <component 
                      :is="metric.icon" 
                      :class="['h-6 w-6', metric.iconColor || 'text-gray-400']"
                    />
                  </div>
                  <div class="ml-5 w-0 flex-1">
                    <dl>
                      <dt class="text-sm font-medium text-gray-500 truncate">
                        {{ metric.label }}
                      </dt>
                      <dd class="text-lg font-medium text-gray-900">
                        {{ formatMetricValue(metric) }}
                      </dd>
                    </dl>
                  </div>
                </div>
                <div v-if="metric.change" class="mt-2">
                  <div :class="[
                    'flex items-center text-sm',
                    metric.change.direction === 'up' ? 'text-green-600' : 
                    metric.change.direction === 'down' ? 'text-red-600' : 'text-gray-600'
                  ]">
                    <span>{{ metric.change.value }}</span>
                    <span class="ml-1">{{ metric.change.label }}</span>
                  </div>
                </div>
              </div>
            </div>
          </PermissionGuard>
        </template>
      </div>

      <!-- Main content sections -->
      <div class="dashboard-sections space-y-6">
        <template v-for="section in dashboardSections" :key="section.id">
          <PermissionGuard 
            :requires-permission="section.permission"
            :requires-role="section.role"
            :requires-u-i-profile="section.uiProfile"
          >
            <div class="bg-white shadow rounded-lg">
              <div class="px-4 py-5 sm:p-6">
                <div class="flex items-center justify-between mb-4">
                  <h3 class="text-lg leading-6 font-medium text-gray-900">
                    {{ section.title }}
                  </h3>
                  <router-link
                    v-if="section.viewAllLink"
                    :to="section.viewAllLink"
                    class="text-sm text-blue-600 hover:text-blue-500"
                  >
                    View all
                  </router-link>
                </div>
                
                <!-- Dynamic section content -->
                <component 
                  :is="section.component" 
                  v-if="section.component"
                  :data="section.data"
                  :config="section.config"
                  @action="handleSectionAction"
                />
                
                <!-- Fallback content -->
                <div v-else-if="section.content" v-html="section.content" />
                
                <!-- Empty state -->
                <div v-else class="text-center py-8 text-gray-500">
                  <p>{{ section.emptyMessage || 'No data available' }}</p>
                </div>
              </div>
            </div>
          </PermissionGuard>
        </template>
      </div>

      <!-- Side panel (for applicable UI profiles) -->
      <div v-if="showSidePanel" class="dashboard-sidebar space-y-6">
        <template v-for="panel in sidePanels" :key="panel.id">
          <PermissionGuard 
            :requires-permission="panel.permission"
            :requires-role="panel.role"
          >
            <div class="bg-white shadow rounded-lg">
              <div class="px-4 py-5 sm:p-6">
                <h4 class="text-sm font-medium text-gray-900 mb-3">
                  {{ panel.title }}
                </h4>
                <component 
                  :is="panel.component" 
                  v-if="panel.component"
                  :data="panel.data"
                  :config="panel.config"
                />
                <div v-else-if="panel.content" v-html="panel.content" />
              </div>
            </div>
          </PermissionGuard>
        </template>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { getDefaultCurrency } from '@/utils/currency'
import { useUserContext } from '@/composables/useUserContext'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import { UIProfile } from '@/types/roles'
import PermissionGuard from './PermissionGuard.vue'

// Props
interface Props {
  dashboardClass?: string
  showMetrics?: boolean
  showSidePanel?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  dashboardClass: 'p-6',
  showMetrics: true,
  showSidePanel: true
})

// Composables
const router = useRouter()
const userContext = useUserContext()
const rolePermissions = useRolePermissions()
const { tr, dashboardTitle, dashboardSubtitle } = useRoleAwareI18n()

// Computed properties
const primaryRole = computed(() => userContext.primaryRole.value)
const uiProfile = computed(() => primaryRole.value?.uiProfile)

const computedDashboardTitle = computed(() => {
  return dashboardTitle()
})

const computedDashboardSubtitle = computed(() => {
  const userName = userContext.userFullName.value
  return dashboardSubtitle(userName)
})

const gridClass = computed(() => {
  if (props.showSidePanel) {
    return 'grid grid-cols-1 lg:grid-cols-4 gap-6'
  }
  return 'space-y-6'
})

const metricsGridClass = computed(() => {
  if (props.showSidePanel) {
    return 'col-span-1 lg:col-span-4 grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4'
  }
  return 'grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4 mb-6'
})

// Interfaces
interface QuickAction {
  id: string
  label: string
  permission?: string
  role?: string
  primary?: boolean
  icon?: string
}

interface DashboardMetric {
  id: string
  label: string
  value: number
  permission?: string
  role?: string
  format?: 'currency' | 'percentage'
  icon?: string
  iconColor?: string
  change?: {
    value: string
    label: string
    direction: 'up' | 'down' | 'stable'
  }
}

interface DashboardSection {
  id: string
  title: string
  permission?: string
  role?: string
  uiProfile?: UIProfile | UIProfile[]
  viewAllLink?: string
  component?: string
  data?: any
  config?: any
  content?: string
  emptyMessage?: string
}

interface SidePanel {
  id: string
  title: string
  permission?: string
  role?: string
  component?: string
  data?: any
  config?: any
  content?: string
}

// Quick actions based on UI profile
const quickActions = computed((): QuickAction[] => {
  const actions: QuickAction[] = []
  
  switch (uiProfile.value) {
    case UIProfile.ADMIN_DASHBOARD:
      actions.push(
        { id: 'create-user', label: 'Create User', permission: 'users:create', primary: true },
        { id: 'system-settings', label: 'Settings', permission: 'settings:manage' }
      )
      break
    
    case UIProfile.AGENCY_DASHBOARD:
      actions.push(
        { id: 'add-property', label: 'Add Property', permission: 'properties:create', primary: true },
        { id: 'create-user', label: 'Add User', permission: 'users:create' }
      )
      break
    
    case UIProfile.PROPERTY_DASHBOARD:
      actions.push(
        { id: 'maintenance-request', label: 'New Request', permission: 'maintenance:create', primary: true },
        { id: 'schedule-inspection', label: 'Schedule Inspection', permission: 'inspections:create' }
      )
      break
    
    case UIProfile.OWNER_PORTAL:
      actions.push(
        { id: 'contact-manager', label: 'Contact Manager', primary: true },
        { id: 'view-statements', label: 'View Statements' }
      )
      break
    
    case UIProfile.VENDOR_PORTAL:
      actions.push(
        { id: 'submit-invoice', label: 'Submit Invoice', primary: true },
        { id: 'update-availability', label: 'Update Availability' }
      )
      break
    
    case UIProfile.RENTER_PORTAL:
      actions.push(
        { id: 'maintenance-request', label: 'Request Maintenance', primary: true },
        { id: 'pay-rent', label: 'Pay Rent' }
      )
      break
  }
  
  return actions
})

// Dashboard metrics/stats
const dashboardMetrics = computed((): DashboardMetric[] => {
  // This would be populated with real data from stores/APIs
  const metrics: DashboardMetric[] = []
  
  switch (uiProfile.value) {
    case UIProfile.AGENCY_DASHBOARD:
      metrics.push(
        { id: 'total-properties', label: 'Total Properties', value: 0, permission: 'properties:read' },
        { id: 'active-leases', label: 'Active Leases', value: 0, permission: 'leases:read' },
        { id: 'monthly-revenue', label: 'Monthly Revenue', value: 0, format: 'currency', permission: 'financial:read' },
        { id: 'maintenance-requests', label: 'Open Requests', value: 0, permission: 'maintenance:read' }
      )
      break
    
    case UIProfile.OWNER_PORTAL:
      metrics.push(
        { id: 'my-properties', label: 'My Properties', value: 0 },
        { id: 'monthly-income', label: 'Monthly Income', value: 0, format: 'currency' },
        { id: 'occupancy-rate', label: 'Occupancy Rate', value: 0, format: 'percentage' }
      )
      break
      
    // Add other profile metrics...
  }
  
  return metrics
})

// Dashboard sections
const dashboardSections = computed((): DashboardSection[] => {
  const sections: DashboardSection[] = []
  
  switch (uiProfile.value) {
    case UIProfile.AGENCY_DASHBOARD:
      sections.push(
        {
          id: 'recent-properties',
          title: 'Recent Properties',
          permission: 'properties:read',
          viewAllLink: '/properties',
          component: 'PropertyList',
          config: { limit: 5, showActions: true }
        },
        {
          id: 'pending-tasks',
          title: 'Pending Tasks',
          permission: 'tasks:read',
          component: 'TaskList',
          config: { status: 'pending', limit: 10 }
        }
      )
      break
      
    // Add other profile sections...
  }
  
  return sections
})

// Side panels
const sidePanels = computed((): SidePanel[] => {
  const panels: SidePanel[] = []
  
  switch (uiProfile.value) {
    case UIProfile.AGENCY_DASHBOARD:
      panels.push(
        {
          id: 'recent-activity',
          title: 'Recent Activity',
          component: 'ActivityFeed',
          config: { limit: 10 }
        },
        {
          id: 'notifications',
          title: 'Notifications',
          component: 'NotificationList',
          config: { limit: 5 }
        }
      )
      break
      
    // Add other profile panels...
  }
  
  return panels
})

// Methods
const handleQuickAction = (action: QuickAction) => {
  switch (action.id) {
    case 'create-user':
      router.push('/users/create')
      break
    case 'add-property':
      router.push('/properties/create')
      break
    case 'maintenance-request':
      router.push('/maintenance/create')
      break
    // Add other action handlers...
    default:
      console.log('Quick action:', action.id)
  }
}

const handleSectionAction = (action: string, data: any) => {
  console.log('Section action:', action, data)
  // Handle section-specific actions
}

const formatMetricValue = (metric: DashboardMetric) => {
  const value = metric.value || 0
  
  switch (metric.format) {
    case 'currency':
      return new Intl.NumberFormat('en-US', {
        style: 'currency',
        currency: getDefaultCurrency()
      }).format(value)
    case 'percentage':
      return `${value}%`
    default:
      return value.toLocaleString()
  }
}
</script>

<style scoped>
.dashboard-sections {
  grid-column: 1 / -1;
}

@media (min-width: 1024px) {
  .dashboard-sections {
    grid-column: 1 / 4;
  }
  
  .dashboard-sidebar {
    grid-column: 4 / 5;
  }
}
</style>