import type { Component } from 'vue'
import {
  Bell,
  BriefcaseBusiness,
  ChartLine,
  CircleDollarSign,
  FolderOpen,
  House,
  Landmark,
  Settings,
  SlidersHorizontal,
  Tag,
} from '@lucide/vue'

/**
 * The agency menu: one definition for every agency role. Each entry says who
 * may see it (`permission`), and the menu, the routes (routes.ts) and the ⌘K
 * search are all built from it, so names and access stay in one place.
 *
 * Permissions follow the old app's menu (StableEnhancedNavigation.vue). They
 * hide what a user can't use; the backend still checks every request.
 */

export interface NavPage {
  /** Route name; also the key of its label: agency.nav.pages.<id>. */
  id: string
  /** Path under /:locale/agency. */
  path: string
  permission?: string
}

export interface NavSection {
  /** Key of the label: agency.nav.sections.<id>. */
  id: string
  icon: Component
  permission?: string
  /** A single link (Home, Settings…) … */
  page?: NavPage
  /** … or a collapsible group of pages. */
  pages?: NavPage[]
}

export const AGENCY_NAV: NavSection[] = [
  { id: 'home', icon: House, page: { id: 'home', path: '' } },
  {
    id: 'portfolio',
    icon: BriefcaseBusiness,
    pages: [
      { id: 'owners', path: 'owners' },
      { id: 'properties', path: 'properties' },
      { id: 'engagements', path: 'engagements' },
    ],
  },
  {
    id: 'leasing',
    icon: ChartLine,
    pages: [
      { id: 'prospects', path: 'prospects' },
      { id: 'leases', path: 'leases' },
      { id: 'renters', path: 'renters' },
    ],
  },
  {
    id: 'sales',
    icon: Tag,
    pages: [{ id: 'sales', path: 'sales' }],
  },
  {
    id: 'tax',
    icon: Landmark,
    permission: 'tax:view',
    pages: [
      { id: 'taxCenter', path: 'tax' },
      { id: 'taxDocuments', path: 'tax/documents' },
    ],
  },
  {
    id: 'finance',
    icon: CircleDollarSign,
    permission: 'financial:view',
    pages: [
      { id: 'controlCenter', path: 'finance' },
      { id: 'payouts', path: 'finance/payouts', permission: 'disbursements:prepare' },
      { id: 'collections', path: 'finance/collections', permission: 'collections:view' },
      { id: 'arrears', path: 'finance/arrears', permission: 'collections:view' },
      { id: 'invoices', path: 'finance/invoices' },
      { id: 'expenses', path: 'finance/expenses' },
      { id: 'statements', path: 'finance/statements', permission: 'agency_financials:view' },
      { id: 'ledger', path: 'finance/ledger', permission: 'financial_control:view' },
    ],
  },
  {
    id: 'documents',
    icon: FolderOpen,
    pages: [{ id: 'documents', path: 'documents' }],
  },
  {
    id: 'operations',
    icon: SlidersHorizontal,
    pages: [
      { id: 'maintenance', path: 'operations/maintenance' },
      { id: 'maintenanceRequests', path: 'operations/maintenance/requests' },
      { id: 'moves', path: 'operations/moves', permission: 'move:view' },
      { id: 'vendors', path: 'operations/vendors' },
      { id: 'communication', path: 'operations/communication' },
      { id: 'schedules', path: 'operations/schedules' },
      { id: 'calendar', path: 'operations/calendar' },
      { id: 'team', path: 'operations/team' },
      { id: 'financialReports', path: 'operations/reports/financial' },
      { id: 'performance', path: 'operations/reports/performance' },
    ],
  },
]

/** Pinned to the bottom of the sidebar, above the user. */
export const AGENCY_NAV_FOOTER: NavSection[] = [
  { id: 'settings', icon: Settings, page: { id: 'settings', path: 'settings' } },
  { id: 'notifications', icon: Bell, page: { id: 'notifications', path: 'notifications' } },
]

/** Route name of an agency page. */
export const agencyRouteName = (page: NavPage) => `agency.${page.id}`

export function sectionPages(section: NavSection): NavPage[] {
  return section.page ? [section.page] : (section.pages ?? [])
}

/**
 * The sections and pages this user may see. A section whose pages are all
 * hidden is hidden too.
 */
export function visibleNav(
  sections: readonly NavSection[],
  can: (permission: string) => boolean,
): NavSection[] {
  const allowed = (permission?: string) => !permission || can(permission)
  return sections.flatMap((section) => {
    if (!allowed(section.permission)) return []
    if (section.page) return allowed(section.page.permission) ? [section] : []
    const pages = (section.pages ?? []).filter((page) => allowed(page.permission))
    return pages.length > 0 ? [{ ...section, pages }] : []
  })
}

/** Every page of the menu, with the permissions of its section, for routes. */
export function allAgencyPages(): { page: NavPage; permissions: string[] }[] {
  return [...AGENCY_NAV, ...AGENCY_NAV_FOOTER].flatMap((section) =>
    sectionPages(section).map((page) => ({
      page,
      permissions: [section.permission, page.permission].filter((p): p is string => !!p),
    })),
  )
}
