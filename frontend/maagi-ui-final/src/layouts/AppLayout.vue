<script setup lang="ts">
import { computed } from 'vue'
import { useTranslation } from 'i18next-vue'
import { useRoute } from 'vue-router'
import { useRolePermissions, CANONICAL_ROLES } from '@/composables/useRolePermissions'
import { useFeatureFlagsStore } from '@/stores/featureFlags'
import SidebarLayout from '@/components/layouts/SidebarLayout.vue'
import AppHeader from '@/components/layouts/AppHeader.vue'
import OnboardingTourFab from '@/components/onboarding-tour/OnboardingTourFab.vue'
import type { Component } from 'vue'

// Sidebar icons use Iconify strings (see src/utils/icons.ts) for variety: mdi, carbon, tabler

const { t } = useTranslation()
const route = useRoute()
const { canAccessSettings, hasRole, isSystemAdminRole, isDenied } = useRolePermissions()
const featureFlags = useFeatureFlagsStore()

// Helper to safely get translation strings
const getLabel = (key: string, fallback: string): string => {
  const result = t(key)
  // If result is an object, return fallback
  if (typeof result === 'object' && result !== null) {
    return fallback
  }
  return result || fallback
}

// Check if user is a renter (for external role navigation)
const isRenter = computed(() => {
  return hasRole([CANONICAL_ROLES.RENTER])
})

// Check if user is an owner (for external role navigation)
const isOwner = computed(() => {
  return hasRole([CANONICAL_ROLES.PROPERTY_OWNER])
})


// Platform / System Admin only: Organizations, Users, Roles, Permissions, Audit trail, Security (no agency sections)
// In this app "system admin" = Platform Administrator role; this menu is what they are supposed to see.
const platformAdminNavigationGroups = computed(() => [
  {
    id: 'platform',
    label: getLabel('admin.navCategory.platform', 'Platform administration'),
    items: [
      {
        id: 'organizations',
        label: getLabel('admin.organizations.navLabel', 'Organizations'),
        icon: 'mdi:domain',
        route: { name: 'organizations-list' },
        isActive: Boolean(route.name === 'organizations-list' || route.name === 'organizations-detail'),
      },
      {
        id: 'users',
        label: getLabel('features.navigation.users', 'Users'),
        icon: 'mdi:account-group',
        route: { name: 'platform-users' },
        isActive: Boolean(route.name === 'platform-users' || route.name === 'users-detail' || route.name === 'users-edit'),
      },
      {
        id: 'roles',
        label: getLabel('admin.roles.navLabel', 'Roles'),
        icon: 'mdi:shield-account',
        route: { name: 'roles-list' },
        isActive: Boolean(
          route.name === 'roles-list' ||
            route.name === 'roles-detail' ||
            route.name === 'roles-edit' ||
            route.name === 'roles-create',
        ),
      },
      {
        id: 'permissions',
        label: getLabel('admin.permissions.navLabel', 'Permissions'),
        icon: 'mdi:key-variant',
        route: { name: 'permissions-matrix' },
        isActive: Boolean(route.name === 'permissions-matrix'),
      },
      {
        id: 'security',
        label: getLabel('admin.security.navLabel', 'Security'),
        icon: 'mdi:shield-check',
        route: { name: 'admin-security' },
        isActive: Boolean(route.name === 'admin-security'),
      },
    ],
  },
])

// Navigation groups for Agency roles (filtered by domain access)
const adminNavigationGroups = computed(() => {
  // Platform/System admin: show only platform nav (Organizations, Users, Roles, Permissions, Audit, Security)
  if (isSystemAdminRole.value) {
    return platformAdminNavigationGroups.value
  }

  /** Aligns with SidebarLayout `NavigationItem.route` (supports `query` on named routes). */
  type NavRoute =
    | string
    | {
        name: string
        params?: Record<string, string>
        query?: Record<string, string | string[] | undefined>
      }
  type NavItem = {
    id: string
    label: string
    icon: Component | string
    route: NavRoute
    isActive: boolean
    locked?: boolean
  }
  const groups: Array<{
    id: string
    label?: string
    items: NavItem[]
  }> = []

  // ━━━ OVERVIEW ━━━
  groups.push({
    id: 'overview',
    label: getLabel('features.navigation.categories.overview', 'Overview'),
    items: [
      {
        id: 'dashboard',
        label: getLabel('features.navigation.dashboard', 'Dashboard'),
        icon: 'mdi:view-dashboard',
        route: '/',
        isActive: Boolean(route.path === '/'),
      },
      {
        id: 'reports',
        label: getLabel('features.navigation.reports', 'Reports'),
        icon: 'mdi:chart-box',
        route: { name: 'reports' },
        isActive: Boolean(route.name === 'reports'),
        locked: false, // financial gate removed — issue #477
      },
    ],
  })

  // ━━━ PROPERTY ━━━ — Assets, owners, mandates
  {
    const items: NavItem[] = [
      {
        id: 'properties',
        label: getLabel('features.navigation.properties', 'Properties'),
        icon: 'mdi:home-outline',
        route: { name: 'properties' },
        isActive: Boolean(route.name === 'properties'),
        locked: isDenied('properties:read'),
      },
      {
        id: 'propertyOwners',
        label: getLabel('features.navigation.propertyOwners', 'Property Owners'),
        icon: 'mdi:account-tie',
        route: { name: 'property-owners' },
        isActive: Boolean(route.name === 'property-owners' || route.name === 'owner-groups'),
        locked: isDenied('owners:read'),
      },
      {
        id: 'engagements',
        label: getLabel('engagements.title', 'Engagements'),
        icon: 'mdi:handshake',
        route: { name: 'engagements' },
        isActive: Boolean(
          route.name === 'engagements' ||
            route.name === 'engagements-create' ||
            route.name === 'engagements-detail' ||
            route.name === 'engagements-edit' ||
            route.name === 'property-engagements',
        ),
        locked: false, // financial gate removed — issue #477
      },
    ]
    if (featureFlags.salesModuleEnabled) {
      items.push({
        id: 'sales-pipeline',
        label: getLabel('features.navigation.salesPipeline', 'Sales Pipeline'),
        icon: 'mdi:pipe',
        route: { name: 'sales-pipeline' },
        isActive: Boolean(
          route.name === 'sales-pipeline' ||
            route.name === 'sales-management' ||
            route.name === 'lead-management',
        ),
        locked: isDenied('listings:read'),
      })
    }
    groups.push({
      id: 'property',
      label: getLabel('features.navigation.categories.propertyManagement', 'Property'),
      items,
    })
  }

  // ━━━ LEASING ━━━ — Full tenant lifecycle: prospect → renter → lease
  {
    const items: NavItem[] = [
      {
        id: 'lease-dashboard',
        label: getLabel('leases.dashboard.navTitle', 'Lease Dashboard'),
        icon: 'mdi:view-dashboard',
        route: { name: 'lease-dashboard' },
        isActive: route.name === 'lease-dashboard',
        locked: isDenied('leases:read'),
      },
      {
        id: 'leases',
        label: getLabel('features.navigation.leases', 'Leases'),
        icon: 'lucide:file-signature',
        route: { name: 'lease-management' },
        isActive: Boolean(
          route.name === 'lease-management' ||
            route.name === 'lease-detail' ||
            route.name === 'lease-edit' ||
            route.name === 'lease-create',
        ),
        locked: isDenied('leases:read'),
      },
      {
        id: 'renterManagement',
        label: getLabel('features.navigation.renterManagement', 'Renters'),
        icon: 'tabler:users',
        route: { name: 'renter-management' },
        isActive: Boolean(route.name === 'renter-management' || route.name === 'renter-detail' || route.name === 'renter-edit' || route.name === 'renter-onboard'),
        locked: isDenied('renters:read'),
      },
    ]
    if (featureFlags.prospectManagementEnabled) {
      items.push({
        id: 'prospectManagement',
        label: getLabel('features.navigation.prospectManagement', 'Prospects'),
        icon: 'mdi:account-search',
        route: { name: 'prospect-management' },
        isActive: Boolean(route.name === 'prospect-management' || route.name === 'prospect-detail' || route.name === 'prospect-edit' || route.name === 'prospect-create' || route.name === 'prospect-calendar'),
        locked: isDenied('prospects:read'),
      })
    }
    groups.push({
      id: 'leasing',
      label: getLabel('features.navigation.categories.leasing', 'Leasing'),
      items,
    })
  }

  // ━━━ FINANCE ━━━ — All money flows
  {
    const items: NavItem[] = [
      {
        id: 'financialOverview',
        label: getLabel('features.finance.overview.title', 'Financial Overview'),
        icon: 'mdi:chart-line',
        route: { name: 'finance-overview' },
        isActive: Boolean(route.name === 'finance-overview'),
        locked: false, // financial gate removed — issue #477
      },
      {
        id: 'paymentCenter',
        label: getLabel('features.finance.paymentCenter.title', 'Payment Center'),
        icon: 'mdi:credit-card-settings-outline',
        route: { name: 'finance-payment-center' },
        isActive: Boolean(route.name === 'finance-payment-center' || route.name === 'payments'),
        locked: false, // financial gate removed — issue #477
      },
      // Account Ledger is the canonical (read-only) ledger entry. It absorbs
      // what used to live under "Financial Ledger" / "Rent Payments". Those
      // pages still exist and are reachable from lease/account detail pages
      // — they're just no longer surfaced as separate sidebar entries.
      {
        id: 'accountLedger',
        label: getLabel('features.finance.accountLedger.title', 'Account Ledger'),
        icon: 'mdi:book-open-variant',
        route: { name: 'finance-account-ledger' },
        isActive: Boolean(
          route.name === 'finance-account-ledger'
            || route.name === 'accounts'
            || route.name === 'account-detail'
            || route.name === 'rent-payments',
        ),
        locked: false, // financial gate removed — issue #477
      },
      // Invoices sidebar entry intentionally hidden.
      // Users reach invoices via Documents → filter by document type.
      // Restore by un-commenting this block.
      // {
      //   id: 'invoices',
      //   label: getLabel('features.navigation.invoices', 'Invoices'),
      //   icon: 'lucide:receipt',
      //   route: { name: 'invoices' },
      //   isActive: Boolean(
      //     route.name === 'invoices' ||
      //       route.name === 'invoice-detail' ||
      //       route.name === 'invoice-generation' ||
      //       route.name === 'generate-invoice',
      //   ),
      //   locked: isDenied('financial:read'),
      // },
      {
        id: 'expenses',
        label: getLabel('features.navigation.expenses', 'Expenses'),
        icon: 'mdi:receipt-text-outline',
        route: { name: 'expenses' },
        isActive: Boolean(
          route.name === 'expenses' ||
            route.name === 'expense-detail' ||
            route.name === 'expense-create',
        ),
        locked: false, // financial gate removed — issue #477
      },
      {
        id: 'vendors',
        label: getLabel('features.navigation.vendors', 'Vendors'),
        icon: 'mdi:store-outline',
        route: { name: 'vendors' },
        isActive: Boolean(
          route.name === 'vendors' ||
            route.name === 'vendor-detail' ||
            route.name === 'vendor-create',
        ),
        locked: false, // financial gate removed — issue #477
      },
      // "Ledger adjustments" removed from sidebar — the ledger is read-only
      // by design, and adjustments don't belong as a primary nav entry. The
      // route itself (`ledger-adjustments` and its create/detail variants) is
      // still reachable from explicit links inside Account Ledger when an
      // operator has the right permissions.
      {
        id: 'statements',
        label: getLabel('features.navigation.statements', 'Statements'),
        icon: 'lucide:file-text',
        route: { name: 'documents', query: { document_type: 'statement' } },
        isActive: Boolean(
          route.name === 'documents' &&
            String(route.query?.document_type || '').toLowerCase() === 'statement',
        ),
        locked: isDenied('documents:read'),
      },
    ]
    if (featureFlags.taxModuleEnabled) {
      items.push({
        id: 'propertyTax',
        label: getLabel('owner.navigation.taxCenter', 'Tax Center'),
        icon: 'mdi:file-document-outline',
        route: { name: 'property-tax-dashboard' },
        isActive: Boolean(
          route.name === 'property-tax-dashboard' ||
            (route.name && typeof route.name === 'string' && route.name.startsWith('property-tax')),
        ),
        locked: isDenied('tax:read'),
      })
    }
    groups.push({
      id: 'finance',
      label: getLabel('features.navigation.categories.finance', 'Finance'),
      items,
    })
  }

  // ━━━ OPERATIONS ━━━ — Day-to-day work
  {
    const items: NavItem[] = [
      {
        id: 'maintenance',
        label: getLabel('features.navigation.maintenance', 'Maintenance'),
        icon: 'mdi:wrench',
        route: { name: 'maintenance-requests' },
        isActive: Boolean(
          route.name === 'maintenance-dashboard' ||
          route.name === 'maintenance-requests' ||
            route.name === 'maintenance-request-detail' ||
            route.name === 'maintenance-request-create' ||
            route.name === 'maintenance-work-orders' ||
            route.name === 'maintenance-work-order-detail' ||
            route.name === 'maintenance-contractors',
        ),
        locked: isDenied('maintenance:read'),
      },
      {
        id: 'documents',
        label: getLabel('features.navigation.documents', 'Documents'),
        icon: 'mdi:folder-open',
        route: { name: 'documents' },
        isActive: Boolean(
          route.name === 'documents' ||
            (route.name && typeof route.name === 'string' && route.name.startsWith('document')),
        ),
        locked: isDenied('documents:read'),
      },
    ]
    if (featureFlags.schedulingModuleEnabled) {
      items.push({
        id: 'schedules',
        label: getLabel('features.navigation.schedules', 'Schedules'),
        icon: 'mdi:calendar',
        route: { name: 'schedules' },
        isActive: Boolean(
          route.name === 'schedules' ||
            route.name === 'schedule-detail' ||
            route.name === 'schedules-create' ||
            route.name === 'schedules-calendar' ||
            route.name === 'schedule-history',
        ),
      })
    }
    if (featureFlags.communicationCenterEnabled) {
      items.push({
        id: 'communication',
        label: getLabel('features.navigation.communication', 'Communication'),
        icon: 'mdi:message-text',
        route: { name: 'communication-center' },
        isActive: Boolean(route.name === 'communication-center'),
      })
    }
    groups.push({
      id: 'operations',
      label: getLabel('features.navigation.categories.operations', 'Operations'),
      items,
    })
  }

  // ━━━ ADMINISTRATION ━━━ — Back-office config
  {
    const items: NavItem[] = [
      {
        id: 'agencyOperations',
        label: getLabel('features.navigation.agencyOperations', 'Team & Agency'),
        icon: 'mdi:account-group',
        route: { name: 'agency-operations' },
        isActive: Boolean(
          route.name === 'agency-operations' ||
            route.name === 'users-detail' ||
            route.name === 'users-edit',
        ),
      },
      {
        id: 'administrationTemplates',
        label: getLabel('admin.templates.navLabel', 'Document Templates'),
        icon: 'mdi:file-document-multiple',
        route: { name: 'administration-templates' },
        isActive: Boolean(route.name === 'administration-templates' || route.name === 'administration-templates-manage' || route.name === 'administration-templates-setup'),
        locked: isDenied('documents:read'),
      },
      {
        id: 'bulkImport',
        label: getLabel('admin.bulkImport', 'Bulk Import'),
        icon: 'mdi:upload',
        route: { name: 'bulk-import' },
        isActive: Boolean(route.name === 'bulk-import' || route.name === 'import-history'),
      },
    ]
    if (canAccessSettings.value) {
      items.push({
        id: 'settings',
        label: getLabel('features.navigation.settings', 'Settings'),
        icon: 'mdi:cog-outline',
        route: { name: 'settings' },
        isActive: Boolean(
          route.name === 'settings' ||
            route.name === 'branding' ||
            route.name === 'profile',
        ),
      })
    }
    groups.push({
      id: 'administration',
      label: getLabel('features.navigation.categories.administration', 'Administration'),
      items,
    })
  }

  return groups
})

// Navigation groups for Renters
const renterNavigationGroups = computed(() => [
  {
    id: 'renter-overview',
    items: [
      {
        id: 'dashboard',
        label: getLabel('features.navigation.dashboard', 'My Dashboard'),
        icon: 'mdi:home',
        route: '/renter-dashboard',
        isActive: route.path === '/renter-dashboard',
      },
    ],
  },
  {
    id: 'renter-services',
    label: 'Services',
    items: [
      {
        id: 'my-invoices',
        label: getLabel('features.navigation.myInvoices', 'My Invoices'),
        icon: 'mdi:receipt-text-outline',
        route: { name: 'renter-invoices' },
        isActive: route.name === 'renter-invoices',
      },
      {
        id: 'payment-history',
        label: getLabel('renters.paymentHistory.title', 'Payment History'),
        icon: 'mdi:cash-clock',
        route: { name: 'renter-payment-history' },
        isActive: route.name === 'renter-payment-history',
      },
      {
        id: 'maintenance',
        label: getLabel('features.navigation.maintenance', 'Maintenance Requests'),
        icon: 'mdi:tools',
        route: '/renter-maintenance',
        isActive: route.path.startsWith('/renter-maintenance'),
      },
    ],
  },
])

// Navigation groups for Owners
const ownerNavigationGroups = computed(() => {
  type NavItem = {
    id: string
    label: string
    icon: Component | string
    route: string | { name: string }
    isActive: boolean
    locked?: boolean
  }
  const financialItems: NavItem[] = [
    {
      id: 'financial',
      label: getLabel('owner.navigation.financial', 'Financial Statements'),
      icon: 'tabler:report-money',
      route: '/owner-financial',
      isActive: route.path.includes('/financial') || route.path === '/owner-financial',
    },
  ]
  if (featureFlags.taxModuleEnabled) {
    financialItems.push({
      id: 'tax-center',
      label: getLabel('owner.navigation.taxCenter', 'Tax Center'),
      icon: 'tabler:receipt-tax',
      route: '/owner-tax',
      isActive: route.path === '/owner-tax',
    })
  }
  return [
  {
    id: 'owner-overview',
    items: [
      {
        id: 'dashboard',
        label: getLabel('features.navigation.dashboard', 'My Dashboard'),
        icon: 'tabler:layout-dashboard',
        route: '/owner-dashboard',
        isActive: route.path === '/owner-dashboard',
      },
    ],
  },
  {
    id: 'owner-properties',
    label: 'Properties',
    items: [
      {
        id: 'myProperties',
        label: getLabel('owner.navigation.myProperties', 'My Properties'),
        icon: 'tabler:building-skyscraper',
        route: '/properties',
        isActive: route.path.startsWith('/properties') && !route.path.includes('/create'),
      },
    ],
  },
  {
    id: 'owner-financial',
    label: 'Financial',
    items: financialItems,
  },
  ]
})

// Use appropriate navigation based on user role
const navigationGroups = computed(() => {
  if (isRenter.value) {
    return renterNavigationGroups.value
  } else if (isOwner.value) {
    return ownerNavigationGroups.value
  } else {
    return adminNavigationGroups.value
  }
})
</script>

<template>
  <SidebarLayout :navigation-groups="navigationGroups" brand-name="MAAGI">
    <div class="flex flex-col h-full">
      <AppHeader />
      <div class="flex-1 overflow-y-auto px-4 sm:px-6 lg:px-8 py-6">
        <RouterView />
      </div>
    </div>
  </SidebarLayout>
  <OnboardingTourFab />
</template>

<style scoped></style>
