import type { RouteRecordRaw } from 'vue-router'

import { AGENCY_PROFILES } from '@/features/auth/workspace'
import { agencyRouteName, allAgencyPages } from './navigation'

/**
 * Agency workspace: /:locale/agency/... (manager, property and finance views
 * share it). One route per menu page (navigation.ts). Pages not built yet show
 * a "coming soon" page; replace the component as each one lands.
 */
const BUILT: Record<string, () => Promise<unknown>> = {
  home: () => import('@/features/home/views/DashboardView.vue'),
  myWork: () => import('@/features/home/views/MyWorkView.vue'),
  expenses: () => import('@/features/finance/views/ExpensesListView.vue'),
  owners: () => import('@/features/owners/views/OwnersListView.vue'),
  properties: () => import('@/features/properties/views/PropertiesListView.vue'),
  engagements: () => import('@/features/engagements/views/EngagementsListView.vue'),
  prospects: () => import('@/features/prospects/views/ProspectsListView.vue'),
  leases: () => import('@/features/leases/views/LeasesListView.vue'),
  controlCenter: () => import('@/features/control-center/views/ControlCenterView.vue'),
  payouts: () => import('@/features/payouts/views/PayoutsView.vue'),
  ownerAdvances: () => import('@/features/advances/views/OwnerAdvancesView.vue'),
  statements: () => import('@/features/statements/views/StatementsView.vue'),
  collections: () => import('@/features/collections/views/CollectionsView.vue'),
  ledger: () => import('@/features/ledger/views/LedgerView.vue'),
  arrears: () => import('@/features/arrears/views/ArrearsView.vue'),
  invoices: () => import('@/features/invoices/views/InvoicesView.vue'),
  renters: () => import('@/features/renters/views/RentersListView.vue'),
  team: () => import('@/features/team/views/TeamView.vue'),
  schedules: () => import('@/features/schedules/views/SchedulesListView.vue'),
  calendar: () => import('@/features/calendar/views/CalendarView.vue'),
  maintenance: () => import('@/features/maintenance/views/MaintenanceDashboardView.vue'),
  maintenanceRequests: () => import('@/features/maintenance/views/MaintenanceRequestsView.vue'),
  moves: () => import('@/features/moves/views/MovesView.vue'),
  vendors: () => import('@/features/vendors/views/VendorsListView.vue'),
  settings: () => import('@/features/settings/views/SettingsView.vue'),
  notifications: () => import('@/features/notifications/views/NotificationsView.vue'),
}

export const agencyRoutes: RouteRecordRaw[] = [
  {
    path: 'agency',
    component: () => import('./AgencyLayout.vue'),
    meta: { requiresAuth: true, profiles: AGENCY_PROFILES, agencyBrand: true },
    children: [
      ...allAgencyPages().map(({ page, permissions }) => ({
        path: page.path,
        name: agencyRouteName(page),
        component: BUILT[page.id] ?? (() => import('./views/ComingSoonView.vue')),
        meta: {
          titleKey: `agency.nav.pages.${page.id}`,
          ...(permissions.length > 0 ? { permissions } : {}),
          ...(page.adminOnly ? { agencyAdmin: true } : {}),
        },
      })),
      // Pages reached from a menu page, not in the menu themselves.
      {
        path: 'owners/new',
        name: 'agency.owners.new',
        component: () => import('@/features/owners/views/OwnerCreateView.vue'),
        meta: {
          titleKey: 'owners.create.title',
          permissions: ['owners:create'],
          navRoute: 'agency.owners',
        },
      },
      {
        path: 'operations/vendors/:id',
        name: 'agency.vendors.view',
        component: () => import('@/features/vendors/views/VendorDetailView.vue'),
        props: true,
        meta: { titleKey: 'vendors.detail.title', navRoute: 'agency.vendors' },
      },
      {
        path: 'operations/maintenance/contractors',
        name: 'agency.contractors',
        component: () => import('@/features/maintenance/views/ContractorsView.vue'),
        meta: { titleKey: 'maintenance.contractors.title', navRoute: 'agency.maintenance' },
      },
      {
        path: 'operations/maintenance/requests/new',
        name: 'agency.maintenanceRequests.new',
        component: () => import('@/features/maintenance/views/MaintenanceRequestCreateView.vue'),
        meta: {
          titleKey: 'maintenance.requests.create.title',
          navRoute: 'agency.maintenanceRequests',
        },
      },
      {
        path: 'operations/maintenance/requests/:id',
        name: 'agency.maintenanceRequests.view',
        component: () => import('@/features/maintenance/views/MaintenanceRequestView.vue'),
        props: true,
        meta: {
          titleKey: 'maintenance.requests.detail.title',
          navRoute: 'agency.maintenanceRequests',
        },
      },
      {
        path: 'finance/expenses/:id',
        name: 'agency.expenses.view',
        component: () => import('@/features/finance/views/ExpenseDetailView.vue'),
        props: true,
        meta: {
          titleKey: 'finance.detail.title',
          permissions: ['financial:read'],
          navRoute: 'agency.expenses',
        },
      },
      {
        path: 'finance/expenses/new',
        name: 'agency.expenses.new',
        component: () => import('@/features/finance/views/ExpenseCreateView.vue'),
        meta: {
          titleKey: 'finance.create.title',
          permissions: ['financial:create'],
          navRoute: 'agency.expenses',
        },
      },
      {
        path: 'finance/ledger/:type(renter|owner)/:id',
        name: 'agency.ledger.account',
        component: () => import('@/features/ledger/views/AccountDetailView.vue'),
        props: true,
        meta: {
          titleKey: 'ledger.accountTitle',
          permissions: ['financial:view', 'financial_control:view'],
          navRoute: 'agency.ledger',
        },
      },
      {
        path: 'finance/invoices/:id',
        name: 'agency.invoices.view',
        component: () => import('@/features/invoices/views/InvoiceDetailView.vue'),
        props: true,
        meta: {
          titleKey: 'invoices.title',
          permissions: ['financial:read'],
          navRoute: 'agency.invoices',
        },
      },
      {
        path: 'finance/statements/:ownerId/:statementId',
        name: 'agency.statements.review',
        component: () => import('@/features/statements/views/StatementReviewView.vue'),
        props: true,
        meta: {
          titleKey: 'statements.review.pageTitle',
          permissions: ['agency_financials:view'],
          navRoute: 'agency.statements',
        },
      },
      {
        path: 'properties/new',
        name: 'agency.properties.new',
        component: () => import('@/features/properties/views/PropertyCreateView.vue'),
        meta: {
          titleKey: 'properties.create.title',
          permissions: ['properties:create'],
          navRoute: 'agency.properties',
        },
      },
      {
        path: 'properties/:id',
        name: 'agency.properties.view',
        component: () => import('@/features/properties/views/PropertyDetailView.vue'),
        props: true,
        meta: { titleKey: 'properties.detail.pageTitle', navRoute: 'agency.properties' },
      },
      {
        path: 'properties/:id/edit',
        name: 'agency.properties.edit',
        component: () => import('@/features/properties/views/PropertyEditView.vue'),
        props: true,
        meta: {
          titleKey: 'properties.edit.pageTitle',
          permissions: ['properties:update'],
          navRoute: 'agency.properties',
        },
      },
      {
        path: 'engagements/new',
        name: 'agency.engagements.new',
        component: () => import('@/features/engagements/views/EngagementCreateView.vue'),
        meta: { titleKey: 'engagements.form.newTitle', navRoute: 'agency.engagements' },
      },
      {
        path: 'engagements/:id',
        name: 'agency.engagements.view',
        component: () => import('@/features/engagements/views/EngagementDetailView.vue'),
        props: true,
        meta: { titleKey: 'engagements.detail.pageTitle', navRoute: 'agency.engagements' },
      },
      {
        path: 'engagements/:id/edit',
        name: 'agency.engagements.edit',
        component: () => import('@/features/engagements/views/EngagementEditView.vue'),
        props: true,
        meta: { titleKey: 'engagements.form.pageTitle', navRoute: 'agency.engagements' },
      },
      // Schedules: the backend checks no permission on them.
      {
        path: 'operations/schedules/:id',
        name: 'agency.schedules.view',
        component: () => import('@/features/schedules/views/ScheduleDetailView.vue'),
        props: true,
        meta: { titleKey: 'schedules.detail.pageTitle', navRoute: 'agency.schedules' },
      },
      // Prospects: the backend checks no permission on them (backend request #4).
      // New and edit open in a dialog; the long forms have their own page.
      {
        path: 'prospects/:id',
        name: 'agency.prospects.view',
        component: () => import('@/features/prospects/views/ProspectDetailView.vue'),
        props: true,
        meta: { titleKey: 'prospects.detail.pageTitle', navRoute: 'agency.prospects' },
      },
      {
        path: 'prospects/:id/application',
        name: 'agency.prospects.application',
        component: () => import('@/features/prospects/views/ProspectApplicationView.vue'),
        props: true,
        meta: { titleKey: 'prospects.application.pageTitle', navRoute: 'agency.prospects' },
      },
      {
        path: 'prospects/:id/lease',
        name: 'agency.prospects.lease',
        component: () => import('@/features/prospects/views/ProspectLeaseView.vue'),
        props: true,
        meta: {
          titleKey: 'prospects.lease.pageTitle',
          permissions: ['leases:create'],
          navRoute: 'agency.prospects',
        },
      },
      // The third Leasing tab, beside Renters and Leases.
      {
        path: 'leasing/calendar',
        name: 'agency.leasing.calendar',
        component: () => import('@/features/calendar/views/CalendarView.vue'),
        meta: { titleKey: 'calendar.tabs.title', navRoute: 'agency.leases' },
      },
      {
        path: 'leases/new',
        name: 'agency.leases.new',
        component: () => import('@/features/leases/views/LeaseCreateView.vue'),
        meta: {
          titleKey: 'leases.form.title',
          permissions: ['leases:create'],
          navRoute: 'agency.leases',
        },
      },
      {
        path: 'leases/:id/edit',
        name: 'agency.leases.edit',
        component: () => import('@/features/leases/views/LeaseEditView.vue'),
        props: true,
        meta: {
          titleKey: 'leases.detail.edit.pageTitle',
          permissions: ['leases:write'],
          navRoute: 'agency.leases',
        },
      },
      {
        path: 'leases/:id',
        name: 'agency.leases.view',
        component: () => import('@/features/leases/views/LeaseDetailView.vue'),
        props: true,
        meta: { titleKey: 'leases.detail.pageTitle', navRoute: 'agency.leases' },
      },
      {
        path: 'renters/:id/statement',
        name: 'agency.renters.statement',
        component: () => import('@/features/renters/views/RenterStatementView.vue'),
        props: true,
        meta: {
          titleKey: 'renters.statement.title',
          permissions: ['agency_financials:view'],
          navRoute: 'agency.renters',
        },
      },
      {
        path: 'renters/:id/edit',
        name: 'agency.renters.edit',
        component: () => import('@/features/renters/views/RenterEditView.vue'),
        props: true,
        meta: {
          titleKey: 'renters.edit.pageTitle',
          permissions: ['renters:write'],
          navRoute: 'agency.renters',
        },
      },
      {
        path: 'renters/:id',
        name: 'agency.renters.detail',
        component: () => import('@/features/renters/views/RenterDetailView.vue'),
        props: true,
        meta: {
          titleKey: 'renters.detail.title',
          permissions: ['renters:read'],
          navRoute: 'agency.renters',
        },
      },
      {
        path: 'owners/:id',
        name: 'agency.owners.detail',
        component: () => import('@/features/owners/views/OwnerDetailView.vue'),
        props: true,
        meta: {
          titleKey: 'owners.detail.title',
          permissions: ['owners:read'],
          navRoute: 'agency.owners',
        },
      },
      {
        path: 'owners/:id/expenses/:expenseId',
        name: 'agency.owners.expense',
        // The Finance expense page, held to this owner's expenses.
        component: () => import('@/features/finance/views/ExpenseDetailView.vue'),
        props: (route) => ({
          id: String(route.params.expenseId),
          ownerId: String(route.params.id),
        }),
        meta: {
          titleKey: 'owners.expenses.page.title',
          permissions: ['financial:read'],
          navRoute: 'agency.owners',
        },
      },
      {
        path: 'owners/:id/advances/:advanceId',
        name: 'agency.owners.advance',
        component: () => import('@/features/owners/views/OwnerAdvanceDetailView.vue'),
        props: true,
        meta: {
          titleKey: 'owners.advances.page.title',
          permissions: ['financial:read'],
          navRoute: 'agency.owners',
        },
      },
      {
        // The statements live in the owner's Statements tab; the old address still works.
        path: 'owners/:id/statements',
        redirect: (to) => ({
          name: 'agency.owners.detail',
          params: { locale: to.params.locale, id: to.params.id },
          query: { tab: 'statements' },
        }),
      },
      {
        path: 'owners/:id/edit',
        name: 'agency.owners.edit',
        component: () => import('@/features/owners/views/OwnerEditView.vue'),
        props: true,
        meta: {
          titleKey: 'owners.edit.title',
          permissions: ['owners:write'],
          navRoute: 'agency.owners',
        },
      },
    ],
  },
]
