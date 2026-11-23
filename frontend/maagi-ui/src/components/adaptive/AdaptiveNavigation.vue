<!--
  AdaptiveNavigation Component
  
  Dynamic navigation that adapts based on the user's UI profile and permissions.
  Provides different navigation structures for different types of users.
-->
<template>
  <nav :class="navigationClass">
    <!-- Loading state -->
    <div v-if="isLoading" class="p-4">
      <div class="animate-pulse space-y-2">
        <div class="h-4 bg-gray-200 rounded w-3/4"></div>
        <div class="h-4 bg-gray-200 rounded w-1/2"></div>
        <div class="h-4 bg-gray-200 rounded w-2/3"></div>
      </div>
    </div>

    <!-- Navigation content -->
    <div v-else-if="navigationItems.length > 0" class="space-y-1">
      <!-- User info section -->
      <div v-if="showUserInfo" class="p-4 border-b border-gray-200">
        <div class="flex items-center space-x-3">
          <div class="flex-shrink-0">
            <div class="w-8 h-8 bg-blue-500 rounded-full flex items-center justify-center text-white text-sm font-medium">
              {{ userContext.userInitials.value }}
            </div>
          </div>
          <div class="flex-1 min-w-0">
            <p class="text-sm font-medium text-gray-900 truncate">
              {{ userContext.userFullName.value }}
            </p>
            <p class="text-sm text-gray-500 truncate">
              {{ userContext.primaryRole.value?.name }}
            </p>
          </div>
        </div>
      </div>

      <!-- Navigation items -->
      <div class="px-2">
        <template v-for="item in navigationItems" :key="item.id">
          <!-- Section header -->
          <div v-if="item.type === 'section'" class="px-3 py-2 text-xs font-semibold text-gray-500 uppercase tracking-wide">
            {{ item.label }}
          </div>
          
          <!-- Navigation link -->
          <router-link
            v-else-if="item.type === 'link'"
            :to="item.to"
            :class="[
              'group flex items-center px-3 py-2 text-sm font-medium rounded-md transition-colors duration-150',
              isCurrentRoute(item.to) 
                ? 'bg-blue-100 text-blue-900 border-r-2 border-blue-500'
                : 'text-gray-600 hover:bg-gray-100 hover:text-gray-900'
            ]"
          >
            <component 
              :is="item.icon" 
              v-if="item.icon"
              :class="[
                'mr-3 flex-shrink-0 h-5 w-5 transition-colors duration-150',
                isCurrentRoute(item.to) ? 'text-blue-500' : 'text-gray-400 group-hover:text-gray-500'
              ]"
            />
            {{ item.label }}
            <span v-if="item.badge" class="ml-auto inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-red-100 text-red-800">
              {{ item.badge }}
            </span>
          </router-link>
          
          <!-- Expandable group -->
          <div v-else-if="item.type === 'group'" class="space-y-1">
            <button
              @click="toggleGroup(item.id)"
              :class="[
                'w-full group flex items-center px-3 py-2 text-sm font-medium rounded-md transition-colors duration-150',
                'text-gray-600 hover:bg-gray-100 hover:text-gray-900'
              ]"
            >
              <component 
                :is="item.icon" 
                v-if="item.icon"
                class="mr-3 flex-shrink-0 h-5 w-5 text-gray-400 group-hover:text-gray-500"
              />
              {{ item.label }}
              <ChevronDownIcon 
                :class="[
                  'ml-auto h-4 w-4 transition-transform duration-150',
                  expandedGroups.includes(item.id) ? 'transform rotate-180' : ''
                ]"
              />
            </button>
            
            <div v-if="expandedGroups.includes(item.id)" class="ml-6 space-y-1">
              <router-link
                v-for="subItem in item.children"
                :key="subItem.id"
                :to="subItem.to"
                :class="[
                  'group flex items-center px-3 py-2 text-sm font-medium rounded-md transition-colors duration-150',
                  isCurrentRoute(subItem.to)
                    ? 'bg-blue-50 text-blue-700'
                    : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'
                ]"
              >
                <component 
                  :is="subItem.icon" 
                  v-if="subItem.icon"
                  :class="[
                    'mr-3 flex-shrink-0 h-4 w-4 transition-colors duration-150',
                    isCurrentRoute(subItem.to) ? 'text-blue-500' : 'text-gray-400 group-hover:text-gray-500'
                  ]"
                />
                {{ subItem.label }}
              </router-link>
            </div>
          </div>
        </template>
      </div>
    </div>

    <!-- Empty state -->
    <div v-else class="p-4 text-center text-gray-500">
      <p class="text-sm">No navigation available</p>
    </div>
  </nav>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useUserContext } from '@/composables/useUserContext'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import { UIProfile, RoleCategory } from '@/types/roles'
import { ChevronDownIcon } from '@heroicons/vue/24/outline'

// Icons (these would be imported based on actual icon library)
const iconMap = {
  dashboard: 'ViewfinderCircleIcon',
  properties: 'BuildingOfficeIcon',
  users: 'UsersIcon',
  roles: 'ShieldCheckIcon',
  financial: 'CurrencyDollarIcon',
  reports: 'ChartBarIcon',
  settings: 'CogIcon',
  maintenance: 'WrenchScrewdriverIcon',
  communication: 'ChatBubbleLeftIcon',
  documents: 'DocumentIcon'
}

interface Props {
  showUserInfo?: boolean
  navigationClass?: string
  compact?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  showUserInfo: true,
  navigationClass: 'w-64 h-full bg-white shadow-lg',
  compact: false
})

// State
const expandedGroups = ref<string[]>(['main'])
const route = useRoute()

// Composables
const userContext = useUserContext()
const rolePermissions = useRolePermissions()
const { tr, navigationLabel } = useRoleAwareI18n()

// Computed
const isLoading = computed(() => !userContext.isAuthenticated.value && userContext.user.value === null)

// Enhanced navigation configuration with role hierarchy and contextual awareness
const navigationConfig = computed(() => {
  const primaryRole = userContext.primaryRole.value
  const allRoles = userContext.allRoles.value
  const organizationContext = userContext.organizationContext.value

  return {
    [UIProfile.ADMIN_DASHBOARD]: {
      sections: [
        {
          id: 'system_management',
          titleKey: 'navigation.sections.systemAdmin',
          priority: 1,
          icon: 'CogIcon',
          requiresPermission: 'system:admin',
          items: [
            { 
              id: 'dashboard',
              route: 'admin-dashboard',
              labelKey: 'navigation.dashboard.ADMIN_DASHBOARD',
              icon: iconMap.dashboard,
              permission: 'system:read',
              badge: () => getSystemAlertCount()
            },
            { 
              id: 'users',
              route: 'system-users',
              labelKey: 'navigation.users.ADMIN_DASHBOARD',
              icon: iconMap.users,
              permission: 'users:read',
              badge: () => getPendingUserCount()
            },
            { 
              id: 'roles',
              route: 'system-roles',
              labelKey: 'navigation.roles',
              icon: iconMap.roles,
              permission: 'roles:read'
            }
          ]
        },
        {
          id: 'monitoring',
          titleKey: 'navigation.sections.monitoring',
          priority: 2,
          items: [
            {
              id: 'system-health',
              route: 'system-health',
              labelKey: 'navigation.systemHealth',
              icon: 'HeartIcon',
              permission: 'system:monitor'
            }
          ]
        }
      ]
    },

    [UIProfile.AGENCY_DASHBOARD]: {
      sections: [
        {
          id: 'agency_core',
          titleKey: 'navigation.sections.main',
          priority: 1,
          items: [
            {
              id: 'dashboard',
              route: 'agency-dashboard',
              labelKey: 'navigation.dashboard.AGENCY_DASHBOARD',
              icon: iconMap.dashboard,
              permission: 'properties:read',
              customLabel: () => tr('navigation.dashboard.AGENCY_DASHBOARD', { 
                orgName: organizationContext.organizationName 
              })
            }
          ]
        },
        {
          id: 'client_management',
          titleKey: 'navigation.sections.propertyOps',
          priority: 2,
          requiresCategory: RoleCategory.AGENCY,
          items: [
            {
              id: 'properties',
              route: 'properties',
              labelKey: 'navigation.properties.AGENCY_DASHBOARD',
              icon: iconMap.properties,
              permission: 'properties:read',
              badge: () => getPropertiesUnderManagement()
            },
            {
              id: 'owners',
              route: 'owners-list',
              labelKey: 'navigation.propertyOwners',
              icon: iconMap.users,
              permission: 'users:read',
              subItems: [
                {
                  id: 'add-owner',
                  route: 'owners-create',
                  labelKey: 'navigation.addOwner',
                  icon: 'PlusIcon',
                  permission: 'users:create',
                  quickAction: true
                }
              ]
            }
          ]
        },
        {
          id: 'financial_ops',
          titleKey: 'navigation.sections.financial',
          priority: 3,
          requiresPermission: 'financial:read',
          items: [
            {
              id: 'financial-dashboard',
              route: 'financial-dashboard',
              labelKey: 'navigation.financial.AGENCY_DASHBOARD',
              icon: iconMap.financial,
              permission: 'financial:read'
            },
            {
              id: 'reports',
              route: 'agency-reports',
              labelKey: 'navigation.reports.AGENCY_DASHBOARD',
              icon: iconMap.reports,
              permission: 'reports:view'
            }
          ]
        }
      ]
    },

    [UIProfile.PROPERTY_DASHBOARD]: {
      sections: [
        {
          id: 'property_ops',
          titleKey: 'navigation.sections.propertyManagement',
          priority: 1,
          contextualTitle: () => {
            const assignedProperties = getAssignedPropertiesCount()
            return tr('navigation.sections.myProperties', { count: assignedProperties })
          },
          items: [
            {
              id: 'dashboard',
              route: 'property-overview',
              labelKey: 'navigation.dashboard.PROPERTY_DASHBOARD',
              icon: iconMap.dashboard,
              permission: 'properties:read'
            },
            {
              id: 'maintenance',
              route: 'property-maintenance',
              labelKey: 'navigation.maintenance.PROPERTY_DASHBOARD',
              icon: iconMap.maintenance,
              permission: 'maintenance:read',
              badge: () => getOpenMaintenanceRequests(),
              urgent: () => getUrgentMaintenanceCount() > 0
            }
          ]
        }
      ]
    },

    [UIProfile.OWNER_PORTAL]: {
      sections: [
        {
          id: 'my_properties',
          titleKey: 'navigation.sections.myProperties',
          priority: 1,
          contextualTitle: () => {
            const propertyCount = getOwnerPropertiesCount()
            return tr('navigation.sections.myProperties', { count: propertyCount })
          },
          items: [
            {
              id: 'dashboard',
              route: 'owner-dashboard',
              labelKey: 'navigation.dashboard.OWNER_PORTAL',
              icon: iconMap.dashboard,
              permission: 'properties:read'
            },
            {
              id: 'properties',
              route: 'my-properties',
              labelKey: 'navigation.properties.OWNER_PORTAL',
              icon: iconMap.properties,
              permission: 'properties:read'
            },
            {
              id: 'statements',
              route: 'owner-statements',
              labelKey: 'navigation.financial.OWNER_PORTAL',
              icon: 'DocumentTextIcon',
              permission: 'financial:read',
              badge: () => getUnreadStatementsCount()
            }
          ]
        }
      ]
    },

    [UIProfile.VENDOR_PORTAL]: {
      sections: [
        {
          id: 'work_management',
          titleKey: 'navigation.sections.workManagement',
          priority: 1,
          items: [
            {
              id: 'dashboard',
              route: 'vendor-dashboard',
              labelKey: 'navigation.dashboard.VENDOR_PORTAL',
              icon: iconMap.dashboard,
              permission: 'maintenance:read'
            },
            {
              id: 'work-orders',
              route: 'work-orders',
              labelKey: 'navigation.maintenance.VENDOR_PORTAL',
              icon: iconMap.maintenance,
              permission: 'maintenance:read',
              badge: () => getActiveWorkOrders(),
              urgent: () => getUrgentWorkOrders() > 0
            }
          ]
        }
      ]
    },

    [UIProfile.RENTER_PORTAL]: {
      sections: [
        {
          id: 'my_home',
          titleKey: 'navigation.sections.myRental',
          priority: 1,
          items: [
            {
              id: 'dashboard',
              route: 'renter-dashboard',
              labelKey: 'navigation.dashboard.RENTER_PORTAL',
              icon: iconMap.dashboard,
              permission: 'rentals:read'
            },
            {
              id: 'maintenance-requests',
              route: 'maintenance-requests',
              labelKey: 'navigation.maintenance.RENTER_PORTAL',
              icon: iconMap.maintenance,
              permission: 'maintenance:create',
              badge: () => getMyMaintenanceRequests()
            },
            {
              id: 'messages',
              route: 'renter-messages',
              labelKey: 'navigation.communication.RENTER_PORTAL',
              icon: iconMap.communication,
              permission: 'communication:read',
              badge: () => getUnreadMessages()
            }
          ]
        }
      ]
    }
  }
})

// Dynamic navigation items with enhanced intelligence
const navigationItems = computed(() => {
  const primaryRole = userContext.primaryRole.value
  const uiProfile = primaryRole?.uiProfile
  const config = navigationConfig.value[uiProfile as keyof typeof navigationConfig.value]
  
  if (!config) return []

  const items: any[] = []
  
  // Process sections based on configuration
  config.sections
    .filter((section: Record<string, unknown>) => shouldShowSection(section))
    .sort((a: { priority: number }, b: { priority: number }) => a.priority - b.priority)
    .forEach((section: Record<string, any>) => {
      // Add section header
      items.push({
        id: `${section.id}-header`,
        type: 'section',
        label: section.contextualTitle ? section.contextualTitle() : tr(section.titleKey as string)
      })

      // Add section items
      section.items
        .filter((item: Record<string, unknown>) => shouldShowNavigationItem(item))
        .forEach((item: Record<string, any>) => {
          const navItem = {
            id: item.id,
            type: 'link',
            to: `/${item.route}`,
            label: item.customLabel ? item.customLabel() : tr(item.labelKey),
            icon: item.icon,
            badge: item.badge ? item.badge() : null,
            urgent: item.urgent ? item.urgent() : false
          }

          items.push(navItem)

          // Add sub-items if they exist and should be shown
          if (item.subItems) {
            item.subItems
              .filter((subItem: Record<string, unknown>) => shouldShowNavigationItem(subItem))
              .forEach((subItem: Record<string, any>) => {
                items.push({
                  id: subItem.id,
                  type: 'link',
                  to: `/${subItem.route}`,
                  label: tr(subItem.labelKey),
                  icon: subItem.icon,
                  subItem: true,
                  quickAction: subItem.quickAction
                })
              })
          }
        })
    })

  return items
})

// Enhanced permission checking with role hierarchy
const shouldShowSection = (section: any): boolean => {
  if (section.requiresPermission) {
    const [resource, action] = section.requiresPermission.split(':')
    if (!rolePermissions.hasPermission(resource, action)) {
      return false
    }
  }

  if (section.requiresRole) {
    const roles = Array.isArray(section.requiresRole) ? section.requiresRole : [section.requiresRole]
    if (!roles.some((role: string) => rolePermissions.hasRole(role))) {
      return false
    }
  }

  if (section.requiresCategory) {
    const primaryRole = userContext.primaryRole.value
    if (primaryRole?.category !== section.requiresCategory) {
      return false
    }
  }

  return true
}

const shouldShowNavigationItem = (item: any): boolean => {
  if (item.permission) {
    const [resource, action] = item.permission.split(':')
    return rolePermissions.hasPermission(resource, action)
  }
  return true
}

// Helper functions for dynamic badges and contextual information
const getSystemAlertCount = () => 0 // Implement based on system status
const getPendingUserCount = () => 0 // Implement based on user invitations
const getPropertiesUnderManagement = () => 0 // Implement based on user properties
const getAssignedPropertiesCount = () => 0 // Implement based on assigned properties
const getOpenMaintenanceRequests = () => 0 // Implement based on maintenance data
const getUrgentMaintenanceCount = () => 0 // Implement based on urgent maintenance
const getOwnerPropertiesCount = () => 0 // Implement based on owner properties
const getUnreadStatementsCount = () => 0 // Implement based on financial data
const getActiveWorkOrders = () => 0 // Implement based on work orders
const getUrgentWorkOrders = () => 0 // Implement based on urgent work orders
const getMyMaintenanceRequests = () => 0 // Implement based on renter requests
const getUnreadMessages = () => 0 // Implement based on communication data

// Methods
const isCurrentRoute = (to: string): boolean => {
  return route.path.startsWith(to) && to !== '/'
}

const toggleGroup = (groupId: string): void => {
  const index = expandedGroups.value.indexOf(groupId)
  if (index > -1) {
    expandedGroups.value.splice(index, 1)
  } else {
    expandedGroups.value.push(groupId)
  }
}

// Watch for route changes to auto-expand relevant groups
watch(() => route.path, (newPath) => {
  // Auto-expand groups based on current route
  if (newPath.startsWith('/users') || newPath.startsWith('/roles')) {
    if (!expandedGroups.value.includes('admin')) {
      expandedGroups.value.push('admin')
    }
  }
}, { immediate: true })
</script>