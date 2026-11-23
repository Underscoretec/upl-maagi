/**
 * useNavigationState Composable
 * 
 * Manages the navigation state for the Agency Dashboard, including sections,
 * quick actions, active states, and role-based filtering. Integrates with
 * SmartRoleWrapper caching for optimal performance.
 */

import { ref, computed, watch, reactive } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useUserContext } from './useUserContext'
import { useRolePermissions } from './useRolePermissions'
import { useRoleAwareI18n } from './useRoleAwareI18n'
import { useOwnerStore } from '@/stores/owner'
import { usePropertyStore } from '@/stores/property'
import type {
  NavigationSection,
  NavigationSubsection,
  QuickAction,
  BadgeConfig
} from '@/types/smartRoleWrapper'
import type { UIProfile } from '@/types/roles'

// Navigation state interface
interface NavigationState {
  activeSection: string | null
  activeSubsection: string | null
  expandedSections: Set<string>
  sectionLoadingStates: Record<string, boolean>
  badgeUpdates: Record<string, number>
}

// Agency Dashboard navigation configuration
const AGENCY_NAVIGATION_SECTIONS: NavigationSection[] = [
  {
    id: 'property-owners',
    labelKey: 'navigation.propertyOwners',
    icon: 'users',
    route: '/agency/property-owners',
    requiredUIProfiles: ['AGENCY_DASHBOARD'],
    permissions: ['properties:read', 'clients:read'],
    priority: 'high',
    order: 1,
    badge: {
      id: 'property-owners-badge',
      variant: 'primary',
      count: 0,
      realTime: true,
      hideWhenZero: true,
      labelKey: 'navigation.newOwners'
    }
  },
  {
    id: 'properties',
    labelKey: 'navigation.properties',
    icon: 'building',
    route: '/agency/properties',
    requiredUIProfiles: ['AGENCY_DASHBOARD'],
    permissions: ['properties:read'],
    priority: 'high',
    order: 2,
    badge: {
      id: 'properties-badge',
      variant: 'warning',
      count: 0,
      realTime: true,
      hideWhenZero: true,
      labelKey: 'navigation.vacantProperties'
    },
    subsections: [
      {
        id: 'properties-rental',
        labelKey: 'navigation.rentalAssignments',
        icon: 'key',
        route: '/agency/properties/rental',
        permissions: ['rentals:read']
      },
      {
        id: 'properties-sale',
        labelKey: 'navigation.saleAssignments',
        icon: 'dollar-sign',
        route: '/agency/properties/sale',
        permissions: ['sales:read']
      }
    ],
    expandable: true,
    autoExpand: false
  },
  {
    id: 'renters',
    labelKey: 'navigation.renters',
    icon: 'user-check',
    route: '/agency/renters',
    requiredUIProfiles: ['AGENCY_DASHBOARD'],
    permissions: ['rentals:read', 'tenants:read'],
    priority: 'medium',
    order: 3,
    badge: {
      id: 'renters-badge',
      variant: 'info',
      count: 0,
      realTime: true,
      hideWhenZero: true,
      labelKey: 'navigation.pendingApplications'
    },
    subsections: [
      {
        id: 'renters-screening',
        labelKey: 'navigation.applicantScreening',
        icon: 'clipboard-list',
        route: '/agency/renters/screening',
        permissions: ['rentals:screening']
      },
      {
        id: 'renters-onboarding',
        labelKey: 'navigation.onboarding',
        icon: 'user-plus',
        route: '/agency/renters/onboarding',
        permissions: ['rentals:onboarding']
      },
      {
        id: 'renters-active',
        labelKey: 'navigation.activeRenters',
        icon: 'users',
        route: '/agency/renters/active',
        permissions: ['rentals:manage']
      },
      {
        id: 'renters-offboarding',
        labelKey: 'navigation.offboarding',
        icon: 'user-minus',
        route: '/agency/renters/offboarding',
        permissions: ['rentals:offboarding']
      }
    ],
    expandable: true,
    autoExpand: false
  },
  {
    id: 'operations',
    labelKey: 'navigation.operations',
    icon: 'settings',
    route: '/agency/operations',
    requiredUIProfiles: ['AGENCY_DASHBOARD'],
    permissions: ['agency:operations'],
    priority: 'low',
    order: 5,
    badge: {
      id: 'operations-badge',
      variant: 'default',
      count: 0,
      realTime: false,
      hideWhenZero: true,
      labelKey: 'navigation.pendingTasks'
    },
    subsections: [
      {
        id: 'operations-staff',
        labelKey: 'navigation.staffManagement',
        icon: 'users',
        route: '/agency/operations/staff',
        permissions: ['agency:staff']
      },
      {
        id: 'operations-analytics',
        labelKey: 'navigation.performanceAnalytics',
        icon: 'activity',
        route: '/agency/operations/analytics',
        permissions: ['agency:analytics']
      },
      {
        id: 'operations-reports',
        labelKey: 'navigation.reports',
        icon: 'file-text',
        route: '/agency/operations/reports',
        permissions: ['agency:reports']
      },
      {
        id: 'operations-financial-reports',
        labelKey: 'navigation.financialReports',
        icon: 'file-text',
        route: '/analytics/reports',
        permissions: ['agency:reports']
      }
    ],
    expandable: true,
    autoExpand: false
  }
]

// Quick actions configuration
const AGENCY_QUICK_ACTIONS: QuickAction[] = [
  {
    id: 'add-property',
    labelKey: 'quickActions.addProperty',
    icon: 'plus',
    variant: 'primary',
    permissions: ['properties:create'],
    action: async () => {
      console.log('Add Property action')
      // This would navigate to add property form
    }
  },
  {
    id: 'new-client',
    labelKey: 'quickActions.newClient',
    icon: 'user-plus',
    variant: 'default',
    permissions: ['clients:create'],
    action: async () => {
      console.log('New Client action')
      // This would navigate to add client form
    }
  },
  {
    id: 'process-application',
    labelKey: 'quickActions.processApplication',
    icon: 'clipboard-check',
    variant: 'default',
    permissions: ['rentals:screening'],
    badge: {
      id: 'pending-applications',
      variant: 'warning',
      count: 0,
      hideWhenZero: true
    },
    action: async () => {
      console.log('Process Application action')
      // This would navigate to application processing
    }
  },
  {
    id: 'generate-report',
    labelKey: 'quickActions.generateReport',
    icon: 'download',
    variant: 'secondary',
    permissions: ['agency:reports'],
    action: async () => {
      console.log('Generate Report action')
      // This would open report generation modal
    }
  }
]

export function useNavigationState() {
  const router = useRouter()
  const route = useRoute()
  const { uiProfile, userContext } = useUserContext()
  const { hasPermission, hasAnyPermission, hasRole } = useRolePermissions()
  const { t } = useRoleAwareI18n()

  // Reactive navigation state
  const navigationState = reactive<NavigationState>({
    activeSection: null,
    activeSubsection: null,
    expandedSections: new Set(),
    sectionLoadingStates: {},
    badgeUpdates: {}
  })

  // Navigation sections (computed for reactivity)
  const navigationSections = computed(() => {
    return AGENCY_NAVIGATION_SECTIONS.sort((a, b) => (a.order || 0) - (b.order || 0))
  })

  // Quick actions (computed for reactivity)
  const quickActions = computed(() => {
    return AGENCY_QUICK_ACTIONS
  })

  // Active section (computed)
  const activeSection = computed(() => navigationState.activeSection)

  // Active subsection (computed)
  const activeSubsection = computed(() => navigationState.activeSubsection)

  // Filter sections by permissions
  const filterSectionsByPermissions = (sections: NavigationSection[]): NavigationSection[] => {
    return sections.filter(section => {
      // Check UI profile requirements
      if (section.requiredUIProfiles?.length) {
        const currentProfile = uiProfile.value
        if (!currentProfile || !section.requiredUIProfiles.includes(currentProfile)) {
          return false
        }
      }

      // Check permissions
      if (section.permissions?.length) {
        if (!hasAnyPermission(section.permissions)) {
          return false
        }
      }

      // Check roles
      if (section.requiredRoles?.length) {
        if (!section.requiredRoles.some(role => hasRole(role))) {
          return false
        }
      }

      return true
    })
  }

  // Filter subsections by permissions
  const filterSubsectionsByPermissions = (subsections: NavigationSubsection[]): NavigationSubsection[] => {
    return subsections.filter(subsection => {
      // Check permissions
      if (subsection.permissions?.length) {
        if (!hasAnyPermission(subsection.permissions)) {
          return false
        }
      }

      // Check roles
      if (subsection.requiredRoles?.length) {
        if (!subsection.requiredRoles.some(role => hasRole(role))) {
          return false
        }
      }

      return true
    })
  }

  // Update active section
  const updateActiveSection = (sectionId: string) => {
    navigationState.activeSection = sectionId
    
    // Auto-expand section if configured
    const section = navigationSections.value.find(s => s.id === sectionId)
    if (section?.autoExpand && section.expandable) {
      navigationState.expandedSections.add(sectionId)
    }
  }

  // Update active subsection
  const updateActiveSubsection = (subsectionId: string) => {
    navigationState.activeSubsection = subsectionId
  }

  // Toggle section expansion
  const toggleSectionExpansion = (sectionId: string) => {
    if (navigationState.expandedSections.has(sectionId)) {
      navigationState.expandedSections.delete(sectionId)
    } else {
      navigationState.expandedSections.add(sectionId)
    }
  }

  // Update badge count
  const updateBadgeCount = (sectionId: string, count: number) => {
    navigationState.badgeUpdates[sectionId] = count
    
    // Update the actual badge config
    const section = navigationSections.value.find(s => s.id === sectionId)
    if (section?.badge) {
      section.badge.count = count
    }
  }

  // Set section loading state
  const setSectionLoading = (sectionId: string, loading: boolean) => {
    navigationState.sectionLoadingStates[sectionId] = loading
  }

  // Get section by ID
  const getSectionById = (sectionId: string): NavigationSection | undefined => {
    return navigationSections.value.find(section => section.id === sectionId)
  }

  // Get subsection by ID
  const getSubsectionById = (parentSectionId: string, subsectionId: string): NavigationSubsection | undefined => {
    const section = getSectionById(parentSectionId)
    return section?.subsections?.find(subsection => subsection.id === subsectionId)
  }

  // Initialize navigation state from current route
  const initializeFromRoute = () => {
    const currentPath = route.path
    
    // Find matching section
    for (const section of navigationSections.value) {
      if (currentPath.startsWith(section.route)) {
        updateActiveSection(section.id)
        
        // Check for subsection match
        if (section.subsections) {
          for (const subsection of section.subsections) {
            if (currentPath.startsWith(subsection.route)) {
              updateActiveSubsection(subsection.id)
              break
            }
          }
        }
        break
      }
    }
  }

  // Real-time badge updates using actual store data
  const startRealTimeUpdates = () => {
    console.log('Starting real-time navigation updates')

    // Get stores for real data
    const ownerStore = useOwnerStore()
    const propertyStore = usePropertyStore()

    // Update badges with real data from stores
    const updateRealBadges = () => {
      // Use actual owner count from store (0 if not loaded yet)
      const ownerCount = ownerStore.totalOwners
      updateBadgeCount('property-owners', ownerCount)

      // Use actual property count from store (0 if not loaded yet)
      const propertyCount = propertyStore.properties?.length || 0
      updateBadgeCount('properties', propertyCount)

      // TODO: Update with real renter/sales counts when available
      // For now, keep renters and sales as 0 until we have real data
      updateBadgeCount('renters', 0)
      updateBadgeCount('sales', 0)
    }

    // Initial update
    setTimeout(updateRealBadges, 500)

    // Watch for store changes to update badges reactively
    watch(
      () => ownerStore.totalOwners,
      (newCount) => {
        console.log('Navigation: Owner count changed to', newCount)
        updateBadgeCount('property-owners', newCount)
      }
    )

    watch(
      () => propertyStore.properties?.length,
      (newCount) => {
        console.log('Navigation: Property count changed to', newCount || 0)
        updateBadgeCount('properties', newCount || 0)
      }
    )

    // Periodic refresh every 30 seconds as fallback
    setInterval(updateRealBadges, 30000)
  }

  // Stop real-time updates
  const stopRealTimeUpdates = () => {
    console.log('Stopping real-time navigation updates')
    // Clean up WebSocket connections or intervals
  }

  // Watch route changes to update active section
  watch(() => route.path, (newPath) => {
    initializeFromRoute()
  }, { immediate: true })

  // Initialize on first use
  initializeFromRoute()

  return {
    // State
    navigationSections,
    quickActions,
    activeSection,
    activeSubsection,
    expandedSections: computed(() => Array.from(navigationState.expandedSections)),
    sectionLoadingStates: computed(() => navigationState.sectionLoadingStates),
    badgeUpdates: computed(() => navigationState.badgeUpdates),
    
    // Methods
    filterSectionsByPermissions,
    filterSubsectionsByPermissions,
    updateActiveSection,
    updateActiveSubsection,
    toggleSectionExpansion,
    updateBadgeCount,
    setSectionLoading,
    getSectionById,
    getSubsectionById,
    initializeFromRoute,
    startRealTimeUpdates,
    stopRealTimeUpdates
  }
}