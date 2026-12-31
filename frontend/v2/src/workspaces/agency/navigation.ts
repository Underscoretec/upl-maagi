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
 *
 * Release: an entry marked `released: false` is not part of the current
 * release. It is left out of the menu, the search and the routes (its URL shows
 * "page not found"), but stays defined here: switching it on later is removing
 * that one line.
 */

export interface NavPage {
  /** Route name; also the key of its label: agency.nav.pages.<id>. */
  id: string
  /** Path under /:locale/agency. */
  path: string
  permission?: string
  /** Agency administrators and owners only. */
  adminOnly?: true
  /** false: not in this release (hidden and not routed). */
  released?: false
}

export interface NavSection {
  /** Key of the label: agency.nav.sections.<id>. */
  id: string
  icon: Component
  permission?: string
  /** false: the whole section is not in this release. */
  released?: false
  /** A single link (Settings, Notifications) … */
  page?: NavPage
  /** … or a collapsible group of pages. */
  pages?: NavPage[]
}

export const AGENCY_NAV: NavSection[] = [
  {
    id: 'home',
    icon: House,
    pages: [
      { id: 'home', path: '' },
      { id: 'myWork', path: 'my-work' },
    ],
  },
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
    released: false,
    pages: [{ id: 'sales', path: 'sales' }],
  },
  {
    id: 'tax',
    icon: Landmark,
    permission: 'tax:view',
    released: false,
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
      { id: 'ownerAdvances', path: 'finance/owner-advances', permission: 'financial:read' },
      { id: 'collections', path: 'finance/collections', permission: 'collections:view' },
      { id: 'arrears', path: 'finance/arrears', permission: 'collections:view' },
      { id: 'invoices', path: 'finance/invoices', permission: 'financial:read' },
      { id: 'expenses', path: 'finance/expenses', permission: 'financial:read' },
      { id: 'statements', path: 'finance/statements', permission: 'agency_financials:view' },
      { id: 'ledger', path: 'finance/ledger', permission: 'financial_control:view' },
    ],
  },
  {
    id: 'documents',
    icon: FolderOpen,
    released: false,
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
      { id: 'communication', path: 'operations/communication', released: false },
      { id: 'schedules', path: 'operations/schedules' },
      { id: 'calendar', path: 'operations/calendar' },
      { id: 'team', path: 'operations/team', permission: 'users:read' },
      { id: 'financialReports', path: 'operations/reports/financial', released: false },
      { id: 'performance', path: 'operations/reports/performance', released: false },
    ],
  },
]

/** Pinned to the bottom of the sidebar, above the user. */
export const AGENCY_NAV_FOOTER: NavSection[] = [
  { id: 'settings', icon: Settings, page: { id: 'settings', path: 'settings', adminOnly: true } },
  { id: 'notifications', icon: Bell, page: { id: 'notifications', path: 'notifications' } },
]

/** Route name of an agency page. */
export const agencyRouteName = (page: NavPage) => `agency.${page.id}`

/** The pages of a section that are in this release. */
export function sectionPages(section: NavSection): NavPage[] {
  if (section.released === false) return []
  const pages = section.page ? [section.page] : (section.pages ?? [])
  return pages.filter((page) => page.released !== false)
}

/**
 * The sections and pages this user may see: released, and allowed by their
 * permissions. A section with no page left is hidden too.
 */
export function visibleNav(
  sections: readonly NavSection[],
  can: (permission: string) => boolean,
  isAgencyAdmin = false,
): NavSection[] {
  const allowed = (permission?: string) => !permission || can(permission)
  return sections.flatMap((section) => {
    if (!allowed(section.permission)) return []
    const pages = sectionPages(section).filter(
      (page) => allowed(page.permission) && (!page.adminOnly || isAgencyAdmin),
    )
    if (pages.length === 0) return []
    return section.page ? [section] : [{ ...section, pages }]
  })
}

/** Every released page of the menu, with the permissions of its section, for routes. */
export function allAgencyPages(): { page: NavPage; permissions: string[] }[] {
  return [...AGENCY_NAV, ...AGENCY_NAV_FOOTER].flatMap((section) =>
    sectionPages(section).map((page) => ({
      page,
      permissions: [section.permission, page.permission].filter((p): p is string => !!p),
    })),
  )
}

/** Whether a menu section (e.g. "sales", "tax") is part of this release. */
export function isSectionReleased(id: string): boolean {
  const section = [...AGENCY_NAV, ...AGENCY_NAV_FOOTER].find((s) => s.id === id)
  return !!section && section.released !== false
}
