export interface QuickAction {
  id: string
  icon: string
  labelKey: string
  action: string
  requiresPermission?: string
  shortcut?: string
  href?: string
}

export const quickActionsMap: Record<string, QuickAction[]> = {
  'property-owners': [
    {
      id: 'add-client',
      icon: 'PlusIcon',
      labelKey: 'navigation.quickActions.addClient',
      action: 'navigate',
      href: '/owners/create',
      requiresPermission: 'property_owners:write',
      shortcut: '⌘+N'
    },
    {
      id: 'analytics',
      icon: 'ChartBarIcon',
      labelKey: 'navigation.quickActions.analytics',
      action: 'navigate',
      href: '/owners/analytics',
      requiresPermission: 'property_owners:read',
      shortcut: '⌘+A'
    },
    {
      id: 'bulk-process',
      icon: 'BoltIcon',
      labelKey: 'navigation.quickActions.bulkProcess',
      action: 'modal',
      requiresPermission: 'property_owners:write',
      shortcut: '⌘+B'
    }
  ],

  'properties': [
    {
      id: 'add-property',
      icon: 'PlusIcon',
      labelKey: 'navigation.quickActions.addProperty',
      action: 'navigate',
      href: '/properties/create',
      requiresPermission: 'properties:write',
      shortcut: '⌘+P'
    },
    {
      id: 'assign-property',
      icon: 'ArrowRightIcon',
      labelKey: 'navigation.quickActions.assignProperty',
      action: 'modal',
      requiresPermission: 'properties:write',
      shortcut: '⌘+⇧+A'
    },
    {
      id: 'vacancy-management',
      icon: 'MapPinIcon',
      labelKey: 'navigation.quickActions.vacancyManagement',
      action: 'navigate',
      href: '/properties/vacancy',
      requiresPermission: 'properties:read',
      shortcut: '⌘+V'
    }
  ],

  'renter-management': [
    {
      id: 'screen-applicant',
      icon: 'MagnifyingGlassIcon',
      labelKey: 'navigation.quickActions.screenApplicant',
      action: 'navigate',
      href: '/renters/screening',
      requiresPermission: 'renters:write',
      shortcut: '⌘+S'
    },
    {
      id: 'onboard-tenant',
      icon: 'DocumentPlusIcon',
      labelKey: 'navigation.quickActions.onboardTenant',
      action: 'navigate',
      href: '/renters/onboarding',
      requiresPermission: 'renters:write',
      shortcut: '⌘+O'
    },
    {
      id: 'process-renewal',
      icon: 'ArrowPathIcon',
      labelKey: 'navigation.quickActions.processRenewal',
      action: 'modal',
      requiresPermission: 'renters:write',
      shortcut: '⌘+R'
    }
  ],

  'sales-management': [
    {
      id: 'close-deals',
      icon: 'HandshakeIcon',
      labelKey: 'navigation.quickActions.closeDeals',
      action: 'modal',
      requiresPermission: 'sales:write',
      shortcut: '⌘+D'
    }
  ],

  'operations': [
    {
      id: 'staff-management',
      icon: 'UserGroupIcon',
      labelKey: 'navigation.quickActions.staffManagement',
      action: 'navigate',
      href: '/operations/staff',
      requiresPermission: 'operations:read',
      shortcut: '⌘+⇧+S'
    },
    {
      id: 'performance-analytics',
      icon: 'PresentationChartBarIcon',
      labelKey: 'navigation.quickActions.performanceAnalytics',
      action: 'navigate',
      href: '/operations/analytics',
      requiresPermission: 'operations:read',
      shortcut: '⌘+⇧+A'
    },
    {
      id: 'generate-report',
      icon: 'DocumentChartBarIcon',
      labelKey: 'navigation.quickActions.generateReport',
      action: 'modal',
      requiresPermission: 'operations:read',
      shortcut: '⌘+⇧+R'
    }
  ]
}

export const getQuickActionsForSection = (sectionId: string): QuickAction[] => {
  return quickActionsMap[sectionId] || []
}