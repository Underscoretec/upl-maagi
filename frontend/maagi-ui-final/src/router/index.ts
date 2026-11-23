import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useFeatureFlagsStore } from '@/stores/featureFlags'
import { isRenter } from '@/utils/userRole'
import { useRolePermissions, urlToDomain } from '@/composables/useRolePermissions'
import { setPermissionChecker } from '@/services/apiClient'
import AppLayout from '@/layouts/AppLayout.vue'
import LoginPage from '@/views/LoginPage.vue'
import HomePage from '@/views/HomePage.vue'
import PropertiesPage from '@/views/PropertiesPage.vue'
import CreateTemplatePage from '@/views/CreateTemplatePage.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/login',
      name: 'login',
      component: LoginPage,
    },
    {
      path: '/invitations/accept',
      name: 'invitation-accept',
      component: () => import('@/views/InvitationAcceptPage.vue'),
    },
    {
      path: '/activate',
      name: 'activate-account',
      component: () => import('@/views/ActivateAccountPage.vue'),
    },
    {
      path: '/forgot-password',
      name: 'forgot-password',
      component: () => import('@/views/ForgotPasswordPage.vue'),
    },
    {
      path: '/reset-password',
      name: 'reset-password',
      component: () => import('@/views/ResetPasswordPage.vue'),
    },
    {
      path: '/auth/verify',
      name: 'magic-link-verify',
      component: () => import('@/views/MagicLinkVerifyPage.vue'),
    },
    {
      path: '/privacy',
      name: 'privacy-policy',
      component: () => import('@/views/PrivacyPolicyPage.vue'),
    },
    {
      path: '/onboarding/welcome',
      name: 'onboarding-welcome',
      component: () => import('@/views/onboarding/OnboardingWelcomePage.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/onboarding/setup',
      name: 'setup-wizard',
      redirect: { name: 'onboarding-welcome' },
    },
    {
      path: '/onboarding/team',
      name: 'team-setup',
      redirect: { name: 'onboarding-welcome' },
    },
    {
      path: '/',
      component: AppLayout,
      children: [
        {
          path: '',
          name: 'home',
          component: HomePage,
        },
        {
          path: 'payments',
          name: 'payments',
          component: () => import('@/views/ManagerPaymentProcessingPage.vue'),
        },
        {
          path: 'finance/overview',
          name: 'finance-overview',
          component: () => import('@/views/FinancialOverviewPage.vue'),
        },
        {
          path: 'finance/account-ledger',
          name: 'finance-account-ledger',
          component: () => import('@/views/FinanceAccountLedgerPage.vue'),
        },
        {
          path: 'finance/payment-center',
          name: 'finance-payment-center',
          component: () => import('@/views/PaymentCenterPage.vue'),
        },
        {
          path: 'property-owners',
          component: () => import('@/views/PropertyOwnersHubPage.vue'),
          children: [
            {
              path: '',
              name: 'property-owners',
              component: () => import('@/views/OwnerManagementPage.vue'),
            },
            {
              path: 'groups',
              name: 'owner-groups',
              component: () => import('@/views/OwnerGroupsPage.vue'),
            },
          ],
        },
        {
          path: 'properties',
          name: 'properties',
          component: PropertiesPage,
        },
        {
          path: 'properties/search',
          name: 'properties-search',
          component: PropertiesPage,
        },
        {
          path: 'properties/create',
          name: 'create-property',
          component: () => import('@/views/CreatePropertyPage.vue'),
        },
        {
          path: 'properties/:id/edit',
          name: 'property-edit',
          component: () => import('@/views/CreatePropertyPage.vue'),
        },
        {
          path: 'properties/:id',
          name: 'property-detail',
          component: () => import('@/views/PropertyDetailPage.vue'),
          beforeEnter: (to, _from, next) => {
            const { hasRole, CANONICAL_ROLES } = useRolePermissions()
            if (hasRole([CANONICAL_ROLES.PROPERTY_OWNER])) {
              next({
                name: 'owner-property-detail',
                params: { id: to.params.id as string },
                replace: true,
              })
            } else {
              next()
            }
          },
        },
        {
          path: 'renter-management',
          name: 'renter-management',
          component: () => import('@/views/RenterManagementPage.vue'),
        },
        {
          path: 'renter-management/onboard',
          name: 'renter-onboard',
          component: () => import('@/views/RenterOnboardingPage.vue'),
        },
        {
          path: 'renter-management/:id',
          name: 'renter-detail',
          component: () => import('@/views/RenterDetailPage.vue'),
        },
        {
          path: 'renter-management/:id/edit',
          name: 'renter-edit',
          component: () => import('@/views/RenterEditPage.vue'),
        },
        {
          path: 'renter-dashboard',
          name: 'renter-dashboard',
          component: () => import('@/views/RenterDashboardPage.vue'),
        },
        {
          path: 'payment/return',
          name: 'payment-return',
          component: () => import('@/views/PaymentReturnPage.vue'),
        },
        {
          path: 'payment/:id',
          name: 'renter-payment',
          component: () => import('@/views/RenterPaymentPage.vue'),
        },
        {
          path: 'renter-payment-history',
          name: 'renter-payment-history',
          component: () => import('@/views/RenterPaymentHistoryPage.vue'),
        },
        {
          path: 'renter-payment-methods',
          name: 'renter-payment-methods',
          component: () => import('@/views/PlaceholderPage.vue'),
          meta: { title: 'Payment methods', subtitle: 'Manage your payment methods.', breadcrumb: 'Payment methods' },
        },
        {
          path: 'renter-maintenance',
          name: 'renter-maintenance-list',
          component: () => import('@/views/RenterMaintenanceHistoryPage.vue'),
          meta: { title: 'Maintenance requests', subtitle: 'View and submit maintenance requests.', breadcrumb: 'Maintenance' },
        },
        {
          path: 'renter-maintenance/history',
          name: 'renter-maintenance-history',
          component: () => import('@/views/RenterMaintenanceHistoryPage.vue'),
          meta: { title: 'Maintenance history', subtitle: 'Past maintenance requests.', breadcrumb: 'Maintenance history' },
        },
        {
          path: 'renter-maintenance/:id',
          name: 'renter-maintenance-detail',
          component: () => import('@/views/MaintenanceRequestDetailPage.vue'),
          meta: { title: 'Maintenance request', subtitle: 'Request details.', breadcrumb: 'Request detail' },
        },
        {
          path: 'renter-notifications',
          name: 'renter-notifications',
          component: () => import('@/views/PlaceholderPage.vue'),
          meta: { title: 'Notifications', subtitle: 'Your notifications.', breadcrumb: 'Notifications' },
        },
        {
          path: 'renter-preferences',
          name: 'renter-preferences',
          component: () => import('@/views/PlaceholderPage.vue'),
          meta: { title: 'Preferences', subtitle: 'Account and notification preferences.', breadcrumb: 'Preferences' },
        },
        {
          path: 'renter-messages',
          name: 'renter-messages',
          component: () => import('@/views/PlaceholderPage.vue'),
          meta: { title: 'Messages', subtitle: 'Your messages.', breadcrumb: 'Messages' },
        },
        {
          path: 'renter-announcements',
          name: 'renter-announcements',
          component: () => import('@/views/PlaceholderPage.vue'),
          meta: { title: 'Announcements', subtitle: 'Building and agency announcements.', breadcrumb: 'Announcements' },
        },
        {
          path: 'renter-documents',
          name: 'renter-property-documents',
          component: () => import('@/views/PlaceholderPage.vue'),
          meta: { title: 'Documents', subtitle: 'Your property and lease documents.', breadcrumb: 'Documents' },
        },
        {
          path: 'renter-statements',
          name: 'renter-statements',
          component: () => import('@/views/PlaceholderPage.vue'),
          meta: { title: 'Statements', subtitle: 'Your billing statements.', breadcrumb: 'Statements' },
        },
        {
          path: 'renter-receipts',
          name: 'renter-receipts',
          component: () => import('@/views/PlaceholderPage.vue'),
          meta: { title: 'Receipts', subtitle: 'Payment receipts.', breadcrumb: 'Receipts' },
        },
        {
          path: 'renter-lease',
          name: 'renter-lease-overview',
          component: () => import('@/views/PlaceholderPage.vue'),
          meta: { title: 'Lease overview', subtitle: 'Your current lease.', breadcrumb: 'Lease' },
        },
        {
          path: 'renter-lease/renewal',
          name: 'renter-renewal-options',
          component: () => import('@/views/PlaceholderPage.vue'),
          meta: { title: 'Renewal options', subtitle: 'Lease renewal options.', breadcrumb: 'Renewal' },
        },
        {
          path: 'renter-lease/move-in',
          name: 'renter-move-in-checklist',
          component: () => import('@/views/PlaceholderPage.vue'),
          meta: { title: 'Move-in checklist', subtitle: 'Move-in steps and checklist.', breadcrumb: 'Move-in' },
        },
        {
          path: 'renter-lease/move-out',
          name: 'renter-move-out-process',
          component: () => import('@/views/PlaceholderPage.vue'),
          meta: { title: 'Move-out process', subtitle: 'Move-out steps and instructions.', breadcrumb: 'Move-out' },
        },
        {
          path: 'renter-lease/modifications',
          name: 'renter-lease-modifications',
          component: () => import('@/views/PlaceholderPage.vue'),
          meta: { title: 'Lease modifications', subtitle: 'Request lease changes.', breadcrumb: 'Modifications' },
        },
        {
          path: 'owner-dashboard',
          name: 'owner-dashboard',
          component: () => import('@/views/OwnerDashboardPage.vue'),
        },
        {
          path: 'owner-financial',
          name: 'owner-financial',
          component: () => import('@/views/OwnerFinancialPage.vue'),
        },
        {
          path: 'owner-tax',
          name: 'owner-tax',
          component: () => import('@/views/OwnerTaxCenterPage.vue'),
        },
        {
          path: 'owner-property/:id',
          name: 'owner-property-detail',
          component: () => import('@/views/OwnerPropertyDetailPage.vue'),
        },
        {
          path: 'owner-document/:id',
          name: 'owner-document-detail',
          component: () => import('@/views/OwnerDocumentDetailPage.vue'),
          beforeEnter: (to, _from, next) => {
            const id = to.params.id as string
            const invalidIds = ['return', 'pay', 'generate', 'templates', 'create']
            if (invalidIds.includes(id)) {
              next({ name: 'owner-financial' })
              return
            }
            const uuidRegex = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i
            if (!uuidRegex.test(id)) {
              next({ name: 'owner-financial' })
              return
            }
            next()
          },
        },
        {
          path: 'owner-messages',
          name: 'owner-messages',
          component: () => import('@/views/PlaceholderPage.vue'),
          meta: { title: 'Messages', subtitle: 'Your messages.', breadcrumb: 'Messages' },
        },
        {
          path: 'owner-announcements',
          name: 'owner-announcements',
          component: () => import('@/views/PlaceholderPage.vue'),
          meta: { title: 'Announcements', subtitle: 'Agency and property announcements.', breadcrumb: 'Announcements' },
        },
        {
          path: 'prospect-management',
          name: 'prospect-management',
          component: () => import('@/views/ProspectManagementPage.vue'),
        },
        {
          path: 'prospect-management/:id',
          name: 'prospect-detail',
          component: () => import('@/views/ProspectDetailPage.vue'),
        },
        {
          path: 'prospect-management/:id/calendar',
          name: 'prospect-calendar',
          component: () => import('@/views/ProspectCalendarPage.vue'),
        },
        {
          path: 'schedules',
          name: 'schedules',
          component: () => import('@/views/SchedulesManagementPage.vue'),
        },
        {
          path: 'schedules/calendar',
          name: 'schedules-calendar',
          component: () => import('@/views/SchedulesCalendarPage.vue'),
        },
        {
          path: 'schedules/create',
          name: 'schedules-create',
          component: () => import('@/views/CreateSchedulePage.vue'),
        },
        {
          path: 'schedules/:id',
          name: 'schedule-detail',
          component: () => import('@/views/ScheduleDetailPage.vue'),
        },
        {
          path: 'schedules/:id/history',
          name: 'schedule-history',
          component: () => import('@/views/ScheduleHistoryPage.vue'),
        },
        {
          path: 'prospect-management/create',
          name: 'prospect-create',
          component: () => import('@/views/CreateProspectPage.vue'),
        },
        {
          path: 'prospect-management/:id/edit',
          name: 'prospect-edit',
          component: () => import('@/views/EditProspectPage.vue'),
        },
        {
          path: 'owner-management',
          name: 'owner-management',
          component: () => import('@/views/OwnerManagementPage.vue'),
        },
        {
          path: 'draft-approvals',
          name: 'draft-approvals',
          component: () => import('@/views/DraftApprovalsPage.vue'),
          meta: { requiresAdmin: true },
        },
        {
          path: 'owner-management/onboard',
          name: 'owner-onboard',
          component: () => import('@/views/OwnerOnboardingPage.vue'),
        },
        {
          path: 'owner-management/payment-waves',
          name: 'owner-payment-waves',
          component: () => import('@/views/PaymentWavesPage.vue'),
        },
        {
          path: 'owner-management/groups',
          redirect: { name: 'owner-groups' },
        },
        {
          path: 'owner-management/:id',
          name: 'owner-detail',
          component: () => import('@/views/OwnerDetailPage.vue'),
        },
        {
          path: 'owner-management/:id/edit',
          name: 'owner-edit',
          component: () => import('@/views/OwnerEditPage.vue'),
        },
        {
          path: 'owner-management/:ownerId/financial',
          name: 'owner-management-financial',
          component: () => import('@/views/OwnerFinancialPage.vue'),
        },
        {
          path: 'owner-management/:ownerId/statements/:statementId',
          name: 'owner-statement-detail',
          // Detail page removed — redirect to the owner's detail (statements list/tab)
          redirect: (to: any) => ({ name: 'owner-detail', params: { id: to.params.ownerId } }),
        },
        {
          path: 'sales-management',
          name: 'sales-management',
          component: () => import('@/views/SalesManagementPage.vue'),
        },
        {
          path: 'agency-operations',
          name: 'agency-operations',
          component: () => import('@/views/AgencyOperationsPage.vue'),
          beforeEnter: (to, from, next) => {
            const { isAgencyRole, hasRole, CANONICAL_ROLES } = useRolePermissions()
            if (!isAgencyRole.value) {
              // Redirect external roles to their dashboards
              if (hasRole([CANONICAL_ROLES.PROPERTY_OWNER])) {
                next({ name: 'owner-dashboard', replace: true })
              } else if (hasRole([CANONICAL_ROLES.RENTER])) {
                next({ name: 'renter-dashboard', replace: true })
              } else {
                next({ name: 'home', replace: true })
              }
            } else {
              next()
            }
          },
        },
        {
          path: 'maintenance/dashboard',
          name: 'maintenance-dashboard',
          redirect: { name: 'maintenance-requests' },
        },
        {
          path: 'maintenance/requests',
          name: 'maintenance-requests',
          component: () => import('@/views/MaintenanceRequestsPage.vue'),
        },
        {
          path: 'maintenance/requests/create',
          name: 'maintenance-request-create',
          component: () => import('@/views/CreateMaintenanceRequestPage.vue'),
          beforeEnter: (to, _from, next) => {
            if (isRenter()) {
              next({ path: '/renter/maintenance/requests/create', query: to.query, replace: true })
            } else {
              next()
            }
          },
        },
        {
          path: 'renter/maintenance/requests/create',
          name: 'renter-maintenance-request-create',
          component: () => import('@/views/RenterCreateMaintenanceRequestPage.vue'),
        },
        {
          path: 'maintenance/requests/:id',
          name: 'maintenance-request-detail',
          component: () => import('@/views/MaintenanceRequestDetailPage.vue'),
        },
        {
          path: 'maintenance/work-orders',
          name: 'maintenance-work-orders',
          component: () => import('@/views/WorkOrdersPage.vue'),
        },
        {
          path: 'maintenance/work-orders/:id',
          name: 'maintenance-work-order-detail',
          component: () => import('@/views/WorkOrderDetailPage.vue'),
        },
        {
          path: 'maintenance/contractors',
          name: 'maintenance-contractors',
          component: () => import('@/views/ContractorsPage.vue'),
        },
        {
          path: 'invoices',
          name: 'invoices',
          component: () => import('@/views/InvoiceManagementPage.vue'),
          beforeEnter: (to, _from, next) => {
            if (isRenter()) {
              next({ name: 'renter-invoices', query: to.query, replace: true })
            } else {
              next()
            }
          },
        },
        {
          path: 'renter-invoices',
          name: 'renter-invoices',
          component: () => import('@/views/RenterInvoicePage.vue'),
        },
        {
          path: 'documents/generate/invoice',
          name: 'generate-invoice',
          component: () => import('@/views/GenerateInvoicePage.vue'),
        },
        {
          path: 'invoices/generate',
          name: 'invoice-generation',
          redirect: '/documents/generate/invoice',
        },
        {
          path: 'invoices/:id',
          name: 'invoice-detail',
          component: () => import('@/views/InvoiceDetailPage.vue'),
          meta: { title: 'Invoice', subtitle: 'Invoice details and line items', breadcrumb: 'Invoice' },
        },
        {
          path: 'accounts',
          name: 'accounts',
          component: () => import('@/views/AccountsListView.vue'),
          meta: { title: 'Accounts', subtitle: 'Renter and owner ledgers', breadcrumb: 'Accounts' },
        },
        {
          path: 'accounts/:type/:id',
          name: 'account-detail',
          component: () => import('@/views/AccountDetailView.vue'),
          meta: { title: 'Account', subtitle: 'Ledger and settlement', breadcrumb: 'Account' },
          beforeEnter: (to, _from, next) => {
            const type = to.params.type as string
            const id = to.params.id as string
            if (type !== 'renter' && type !== 'owner') {
              next({ name: 'accounts' })
              return
            }
            const uuidRegex = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i
            if (!uuidRegex.test(id)) {
              next({ name: 'accounts' })
              return
            }
            next()
          },
        },
        {
          path: 'engagements',
          name: 'engagements',
          component: () => import('@/views/engagements/EngagementListView.vue'),
          meta: { title: 'Engagements', subtitle: 'Agency–property–service mandates', breadcrumb: 'Engagements' },
        },
        {
          path: 'engagements/create',
          name: 'engagements-create',
          component: () => import('@/views/engagements/EngagementCreateView.vue'),
          meta: { title: 'New engagement', subtitle: 'Create mandate', breadcrumb: 'New engagement' },
        },
        {
          path: 'engagements/:id',
          name: 'engagements-detail',
          component: () => import('@/views/engagements/EngagementDetailView.vue'),
          meta: { title: 'Engagement', subtitle: 'Mandate detail', breadcrumb: 'Engagement' },
          beforeEnter: (to, _from, next) => {
            const id = to.params.id as string
            const uuidRegex = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i
            if (!uuidRegex.test(id)) {
              next({ name: 'engagements' })
              return
            }
            next()
          },
        },
        {
          path: 'engagements/:id/edit',
          name: 'engagements-edit',
          component: () => import('@/views/engagements/EngagementEditView.vue'),
          meta: { title: 'Edit engagement', subtitle: 'Edit mandate', breadcrumb: 'Edit' },
          beforeEnter: (to, _from, next) => {
            const id = to.params.id as string
            const uuidRegex = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i
            if (!uuidRegex.test(id)) {
              next({ name: 'engagements' })
              return
            }
            next()
          },
        },
        {
          path: 'properties/:id/engagements',
          name: 'property-engagements',
          component: () => import('@/views/engagements/EngagementListView.vue'),
          meta: { title: 'Property engagements', subtitle: 'Mandates for this property', breadcrumb: 'Engagements' },
        },
        {
          path: 'lease-management',
          name: 'lease-management',
          component: () => import('@/views/LeaseManagementPage.vue'),
        },
        {
          path: 'lease-management/dashboard',
          name: 'lease-dashboard',
          component: () => import('@/views/LeaseDashboardPage.vue'),
        },
        {
          path: 'lease-management/rent-payments',
          name: 'rent-payments',
          component: () => import('@/views/RentPaymentsPage.vue'),
        },
        {
          path: 'lease-management/create',
          name: 'lease-create',
          component: () => import('@/views/CreateLeasePage.vue'),
        },
        {
          path: 'lease-management/:id',
          name: 'lease-detail',
          component: () => import('@/views/LeaseDetailPage.vue'),
          beforeEnter: (to, from, next) => {
            const leaseId = to.params.id as string

            // Prevent route conflicts with reserved paths
            const reservedPaths = ['create', 'edit']
            if (reservedPaths.includes(leaseId)) {
              next({ name: 'lease-management' })
              return
            }

            // Validate UUID format to prevent invalid API calls
            const uuidRegex = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i
            if (!uuidRegex.test(leaseId)) {
              console.warn(
                `Invalid lease ID format: "${leaseId}". Redirecting to lease management page.`,
              )
              next({ name: 'lease-management' })
              return
            }

            next()
          },
        },
        {
          path: 'lease-management/:id/edit',
          name: 'lease-edit',
          component: () => import('@/views/EditLeasePage.vue'),
        },
        // ━━━ EXPENSE MODULE ━━━
        {
          path: 'expenses',
          name: 'expenses',
          component: () => import('@/views/expenses/ExpensesListPage.vue'),
          meta: { title: 'Expenses', breadcrumb: 'Expenses' },
        },
        {
          path: 'expenses/new',
          name: 'expense-create',
          component: () => import('@/views/expenses/ExpenseCreatePage.vue'),
          meta: { title: 'Record expense', breadcrumb: 'New expense' },
        },
        {
          path: 'expenses/:id',
          name: 'expense-detail',
          component: () => import('@/views/expenses/ExpenseDetailPage.vue'),
          meta: { title: 'Expense', breadcrumb: 'Expense' },
          beforeEnter: (to, _from, next) => {
            const id = to.params.id as string
            if (id === 'new') { next({ name: 'expense-create', replace: true }); return }
            const uuidRegex = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i
            if (!uuidRegex.test(id)) { next({ name: 'expenses', replace: true }); return }
            next()
          },
        },
        {
          // Edit reuses the create page in `isEditMode`. Backend only allows
          // editing draft expenses and a subset of fields (description,
          // reference, amount, tax_amount, due_date, subcategory, metadata).
          path: 'expenses/:id/edit',
          name: 'expense-edit',
          component: () => import('@/views/expenses/ExpenseCreatePage.vue'),
          meta: { title: 'Edit expense', breadcrumb: 'Edit expense' },
        },
        {
          path: 'vendors',
          name: 'vendors',
          component: () => import('@/views/expenses/VendorsListPage.vue'),
          meta: { title: 'Vendors', breadcrumb: 'Vendors' },
        },
        {
          path: 'vendors/new',
          name: 'vendor-create',
          component: () => import('@/views/expenses/VendorCreatePage.vue'),
          meta: { title: 'Add vendor', breadcrumb: 'New vendor' },
        },
        {
          path: 'vendors/:id',
          name: 'vendor-detail',
          component: () => import('@/views/expenses/VendorDetailPage.vue'),
          meta: { title: 'Vendor', breadcrumb: 'Vendor' },
          beforeEnter: (to, _from, next) => {
            const id = to.params.id as string
            if (id === 'new') { next({ name: 'vendor-create', replace: true }); return }
            const uuidRegex = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i
            if (!uuidRegex.test(id)) { next({ name: 'vendors', replace: true }); return }
            next()
          },
        },
        // Legacy property-scoped expense recording → redirect to new module
        {
          path: 'properties/:propertyId/expenses/record',
          name: 'record-expense-legacy',
          redirect: (to) => ({
            name: 'expense-create',
            query: { property_id: to.params.propertyId as string },
          }),
        },
        // Ledger adjustments (four-eyes approval flow)
        {
          path: 'ledger-adjustments',
          name: 'ledger-adjustments',
          component: () => import('@/views/ledger/LedgerAdjustmentsPage.vue'),
          meta: { title: 'Ledger adjustments', breadcrumb: 'Ledger adjustments' },
        },
        {
          path: 'ledger-adjustments/new',
          name: 'ledger-adjustment-create',
          component: () => import('@/views/ledger/LedgerAdjustmentCreatePage.vue'),
          meta: { title: 'New adjustment', breadcrumb: 'New adjustment' },
        },
        {
          path: 'ledger-adjustments/:id',
          name: 'ledger-adjustment-detail',
          component: () => import('@/views/ledger/LedgerAdjustmentDetailPage.vue'),
          meta: { title: 'Adjustment', breadcrumb: 'Adjustment' },
          beforeEnter: (to, _from, next) => {
            const id = to.params.id as string
            if (id === 'new') { next({ name: 'ledger-adjustment-create', replace: true }); return }
            const uuidRegex = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i
            if (!uuidRegex.test(id)) { next({ name: 'ledger-adjustments', replace: true }); return }
            next()
          },
        },
        // Recurring expense schedules
        {
          path: 'expense-schedules',
          name: 'expense-schedules',
          component: () => import('@/views/schedules/ExpenseSchedulesPage.vue'),
          meta: { title: 'Recurring schedules', breadcrumb: 'Recurring schedules' },
        },
        {
          path: 'expense-schedules/new',
          name: 'expense-schedule-create',
          component: () => import('@/views/schedules/ExpenseScheduleCreatePage.vue'),
          meta: { title: 'New schedule', breadcrumb: 'New schedule' },
        },
        {
          path: 'documents',
          name: 'documents',
          component: () => import('@/views/DocumentsManagementPage.vue'),
        },
        // Bulk Import Center – hidden/commented out
        {
          path: 'bulk-import',
          name: 'bulk-import',
          component: () => import('@/views/BulkImportPage.vue'),
        },
        {
          path: 'documents/templates/gallery',
          name: 'template-gallery',
          component: () => import('@/views/TemplateGalleryPage.vue'),
          beforeEnter: (to, from, next) => {
            if (isRenter()) {
              next('/renter-dashboard')
            } else {
              next()
            }
          },
        },
        {
          path: 'documents/templates/create',
          name: 'create-template',
          component: CreateTemplatePage,
          beforeEnter: (to, from, next) => {
            if (isRenter()) {
              next('/renter-dashboard')
            } else {
              next()
            }
          },
        },
        {
          path: 'documents/templates/:id/edit',
          name: 'edit-template',
          component: CreateTemplatePage,
          beforeEnter: (to, from, next) => {
            if (isRenter()) {
              next('/renter-dashboard')
            } else {
              next()
            }
          },
        },
        {
          path: 'profile',
          redirect: { name: 'profile' },
        },
        {
          path: 'configuration',
          redirect: { name: 'profile' },
        },
        {
          path: 'settings',
          component: () => import('@/layouts/SettingsLayout.vue'),
          children: [
            {
              path: '',
              name: 'settings',
              redirect: { name: 'profile' },
            },
            {
              path: 'profile',
              name: 'profile',
              component: () => import('@/views/ProfilePage.vue'),
            },
            {
              path: 'branding',
              name: 'branding',
              component: () => import('@/views/BrandSettingsPage.vue'),
            },
            {
              path: 'workflows',
              name: 'workflow-settings',
              component: () => import('@/views/WorkflowSettingsPage.vue'),
            },
            {
              path: 'lease-numbering',
              name: 'lease-numbering-settings',
              component: () => import('@/views/LeaseNumberingPage.vue'),
            },
            // Agency configuration disabled for now (was causing logout; backend context key mismatch)
            {
              path: 'agency',
              name: 'agency-configuration',
              redirect: { name: 'profile' },
            },
          ],
        },
        {
          path: 'reports',
          name: 'reports',
          component: () => import('@/views/ReportsPage.vue'),
        },
        {
          path: 'notifications',
          name: 'notification-center',
          component: () => import('@/views/NotificationCenterPage.vue'),
        },
        {
          path: 'communication',
          name: 'communication-center',
          component: () => import('@/views/CommunicationCenterPage.vue'),
        },
        {
          path: 'property-tax',
          name: 'property-tax-dashboard',
          component: () => import('@/views/PropertyTaxCenterPage.vue'),
          meta: { title: 'Property tax', subtitle: 'Property tax overview and management.', breadcrumb: 'Property tax' },
        },
        {
          path: 'property-tax/notices',
          name: 'property-tax-notices',
          component: () => import('@/views/PlaceholderPage.vue'),
          meta: { title: 'Tax notices', subtitle: 'Property tax notices.', breadcrumb: 'Tax notices' },
        },
        {
          path: 'property-tax/notices/create',
          name: 'property-tax-notice-create',
          component: () => import('@/views/PlaceholderPage.vue'),
          meta: { title: 'Create tax notice', subtitle: 'Add a new tax notice.', breadcrumb: 'Create notice' },
        },
        {
          path: 'property-tax/notices/:id',
          name: 'property-tax-notice-detail',
          component: () => import('@/views/PlaceholderPage.vue'),
          meta: { title: 'Tax notice', subtitle: 'Notice details.', breadcrumb: 'Notice detail' },
        },
        {
          path: 'property-tax/notices/:id/edit',
          name: 'property-tax-notice-edit',
          component: () => import('@/views/PlaceholderPage.vue'),
          meta: { title: 'Edit tax notice', subtitle: 'Edit notice.', breadcrumb: 'Edit notice' },
        },
        {
          path: 'property-tax/payments',
          name: 'property-tax-payments',
          component: () => import('@/views/TaxPaymentsPage.vue'),
          meta: { title: 'Tax payments', subtitle: 'Property tax payments.', breadcrumb: 'Tax payments' },
        },
        {
          path: 'property-tax/legal',
          name: 'property-tax-legal',
          component: () => import('@/views/TaxLegalPage.vue'),
          meta: { title: 'Legal proceedings', subtitle: 'Tax-related legal proceedings.', breadcrumb: 'Legal' },
        },
        {
          path: 'property-tax/reports',
          name: 'property-tax-reports',
          component: () => import('@/views/TaxReportsPage.vue'),
          meta: { title: 'Tax reports', subtitle: 'Property tax reports.', breadcrumb: 'Tax reports' },
        },
        {
          path: 'property-tax/declarations',
          name: 'property-tax-declarations',
          component: () => import('@/views/TaxDeclarationsPage.vue'),
          meta: { title: 'Tax declarations', subtitle: 'Property tax declarations.', breadcrumb: 'Declarations' },
        },
        {
          path: 'property-tax/declarations/:id',
          name: 'property-tax-declaration-detail',
          component: () => import('@/views/TaxDeclarationDetailPage.vue'),
          meta: { title: 'Declaration detail', subtitle: 'Declaration details.', breadcrumb: 'Declaration detail' },
        },
        {
          path: 'sales/pipeline',
          name: 'sales-pipeline',
          component: () => import('@/views/SalesManagementPage.vue'),
        },
        {
          path: 'sales/leads',
          name: 'lead-management',
          component: () => import('@/views/SalesManagementPage.vue'),
        },
        {
          path: 'sales/listings/create',
          name: 'sales-listing-create',
          component: () => import('@/views/sales/CreateSalesListingPage.vue'),
          meta: { title: 'Create listing', breadcrumb: 'Create listing' },
        },
        {
          path: 'sales/listings/:id',
          name: 'sales-listing-detail',
          component: () => import('@/views/sales/SalesListingDetailPage.vue'),
          meta: { title: 'Listing detail', breadcrumb: 'Listing' },
        },
        {
          path: 'sales/listings/:id/edit',
          name: 'sales-listing-edit',
          component: () => import('@/views/sales/EditSalesListingPage.vue'),
          meta: { title: 'Edit listing', breadcrumb: 'Edit listing' },
        },
        {
          path: 'import-history',
          name: 'import-history',
          component: () => import('@/views/ImportHistoryPage.vue'),
        },
        {
          path: 'audit-trail',
          name: 'audit-trail',
          component: () => import('@/views/AuditTrailPage.vue'),
        },
        {
          path: 'security',
          name: 'security-dashboard',
          redirect: { name: 'audit-trail' },
        },
        {
          path: 'agency/owner-agreements',
          name: 'owner-agreements',
          component: () => import('@/views/OwnerAgreementsPage.vue'),
        },
        {
          path: 'users',
          name: 'users-list',
          redirect: { name: 'agency-operations', query: { tab: 'team-members' } },
        },
        {
          path: 'users/create',
          name: 'users-create',
          redirect: { name: 'agency-operations', query: { tab: 'team', invite: '1' } },
        },
        {
          path: 'users/:id',
          name: 'users-detail',
          component: () => import('@/views/users/UserDetailPage.vue'),
        },
        {
          path: 'users/:id/edit',
          name: 'users-edit',
          component: () => import('@/views/users/UserEditPage.vue'),
        },
        {
          path: 'roles',
          name: 'roles-list',
          component: () => import('@/views/roles/RolesListPage.vue'),
        },
        {
          path: 'roles/create',
          name: 'roles-create',
          component: () => import('@/views/roles/RoleCreatePage.vue'),
        },
        {
          path: 'roles/:id',
          name: 'roles-detail',
          component: () => import('@/views/roles/RoleDetailPage.vue'),
        },
        {
          path: 'roles/:id/edit',
          name: 'roles-edit',
          component: () => import('@/views/roles/RoleEditPage.vue'),
        },
        {
          path: 'permissions/matrix',
          name: 'permissions-matrix',
          component: () => import('@/views/roles/PermissionsMatrixPage.vue'),
        },
        {
          path: 'admin/organizations',
          name: 'organizations-list',
          component: () => import('@/views/admin/OrganizationsPage.vue'),
          meta: { title: 'Organizations', breadcrumb: 'Organizations' },
        },
        {
          path: 'admin/organizations/create',
          name: 'organizations-create',
          component: () => import('@/views/admin/OrganizationCreatePage.vue'),
          meta: { title: 'Add organization', breadcrumb: 'Add organization' },
        },
        {
          path: 'admin/organizations/:id',
          name: 'organizations-detail',
          component: () => import('@/views/admin/OrganizationDetailPage.vue'),
          meta: { title: 'Organization details', breadcrumb: 'Organization' },
        },
        {
          path: 'admin/organizations/:id/edit',
          name: 'organizations-edit',
          component: () => import('@/views/admin/OrganizationEditPage.vue'),
          meta: { title: 'Edit organization', breadcrumb: 'Edit' },
        },
        {
          path: 'admin/users',
          name: 'platform-users',
          component: () => import('@/views/admin/PlatformUsersPage.vue'),
          meta: { title: 'Users', breadcrumb: 'Users' },
        },
        {
          path: 'admin/overview',
          name: 'system-overview',
          component: () => import('@/views/admin/SystemOverviewPage.vue'),
        },
        {
          path: 'admin/security',
          name: 'admin-security',
          component: () => import('@/views/admin/SecurityPage.vue'),
          meta: { title: 'Security', breadcrumb: 'Security' },
        },
        {
          path: 'settings/document-branding',
          redirect: { name: 'branding' },
        },
        {
          path: 'administration/templates',
          name: 'administration-templates',
          component: () => import('@/views/DocumentTemplatesAdminPage.vue'),
          beforeEnter: (to, from, next) => {
            if (isRenter()) {
              next('/renter-dashboard')
            } else {
              next()
            }
          },
        },
        {
          path: 'administration/templates/setup',
          name: 'administration-templates-setup',
          component: () => import('@/views/TemplateOnboardingPage.vue'),
          beforeEnter: (to, from, next) => {
            if (isRenter()) {
              next('/renter-dashboard')
            } else {
              next()
            }
          },
        },
        {
          path: 'administration/templates/manage',
          name: 'administration-templates-manage',
          redirect: { name: 'administration-templates' },
        },
        {
          path: 'documents/generate',
          name: 'generate-document',
          component: () => import('@/views/GenerateDocumentPage.vue'),
          beforeEnter: (to, from, next) => {
            if (isRenter()) {
              next('/renter-dashboard')
            } else {
              next()
            }
          },
        },
        {
          path: 'documents/generate/lease',
          name: 'generate-lease',
          component: () => import('@/views/GenerateLeasePage.vue'),
        },
        {
          path: 'documents/generate/receipt',
          name: 'generate-receipt',
          component: () => import('@/views/GenerateReceiptPage.vue'),
        },
        {
          path: 'documents/generate/termination',
          name: 'generate-termination',
          component: () => import('@/views/GenerateTerminationPage.vue'),
        },
        {
          path: 'documents/generate/renewal',
          name: 'generate-renewal',
          component: () => import('@/views/GenerateRenewalPage.vue'),
        },
        {
          path: 'documents/generate/statement',
          name: 'generate-statement',
          component: () => import('@/views/GenerateStatementPage.vue'),
        },
        {
          path: 'documents/generate/proposal-invoice',
          name: 'generate-proposal-invoice',
          component: () => import('@/views/GenerateProformaPage.vue'),
        },
        {
          path: 'documents/generate/proforma',
          redirect: { name: 'generate-proposal-invoice' },
        },
        {
          path: 'documents/:id',
          name: 'document-detail',
          component: () => import('@/views/DocumentDetailPage.vue'),
          beforeEnter: (to, from, next) => {
            const documentId = to.params.id as string

            // Prevent common route conflicts: "return", "pay", "generate", etc.
            const invalidIds = ['return', 'pay', 'generate', 'templates', 'create']
            if (invalidIds.includes(documentId)) {
              if (documentId === 'return') {
                next({ name: 'payment-return', query: to.query })
              } else {
                next({ name: 'documents' })
              }
              return
            }

            const uuidRegex = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i
            if (!uuidRegex.test(documentId)) {
              console.warn(
                `Invalid document ID format: "${documentId}". Redirecting to documents page.`,
              )
              next({ name: 'documents' })
              return
            }

            // Owners use the dedicated owner document page (view + print only)
            const { hasRole, CANONICAL_ROLES } = useRolePermissions()
            if (hasRole([CANONICAL_ROLES.PROPERTY_OWNER])) {
              next({ name: 'owner-document-detail', params: { id: documentId }, replace: true })
              return
            }

            next()
          },
        },
        {
          path: 'permission-denied',
          name: 'permission-denied',
          component: () => import('@/views/PermissionDeniedPage.vue'),
        },
        {
          path: ':pathMatch(.*)*',
          name: 'not-found',
          component: () => import('@/views/NotFoundPage.vue'),
        },
      ],
    },
    {
      path: '/:pathMatch(.*)*',
      name: 'not-found-root',
      component: () => import('@/views/NotFoundPage.vue'),
    },
  ],
})

// Authentication guard - protect all routes except login
router.beforeEach(async (to, from, next) => {
  const authStore = useAuthStore()

  // Routes that do NOT require authentication
  const publicRouteNames = new Set<string>([
    'login',
    'activate-account',
    'invitation-accept',
    'forgot-password',
    'reset-password',
    'magic-link-verify',
    'privacy-policy',
  ])
  const isPublicRoute = typeof to.name === 'string' && publicRouteNames.has(to.name)

  // Initialize auth store if not already initialized (for protected routes)
  if (!isPublicRoute && !authStore.isInitialized) {
    try {
      await authStore.initialize()
    } catch (error) {
      console.warn('Failed to initialize auth state:', error)
    }
  }

  const isAuthenticated = authStore.isAuthenticated
  const isLoginPage = to.name === 'login'

  // If trying to access login page while authenticated, redirect to home
  if (isLoginPage && isAuthenticated) {
    next({ name: 'home', replace: true })
    return
  }

  // If route is public, allow navigation
  if (isPublicRoute) {
    next()
    return
  }

  // If trying to access protected route without authentication, redirect to login
  if (!isAuthenticated) {
    next({ name: 'login', query: { redirect: to.fullPath }, replace: true })
    return
  }

  // Onboarding redirect: agency admins navigating to home get redirected if onboarding not completed
  const tenantId = authStore.user?.tenantId
  const primarySlug = (
    authStore.user?.primaryRole?.slug ??
    (authStore.user as Record<string, unknown> & { primary_role?: { slug?: string } })?.primary_role?.slug ??
    ''
  ).toLowerCase()
  const isAgencyAdmin = primarySlug === 'agency_administrator' || primarySlug === 'agency_admin' || primarySlug === 'agency_owner'
  let onboardingCompleted = tenantId
    ? localStorage.getItem(`onboarding_completed_${tenantId}`) === 'true'
    : true

  // If onboarding flag not set, check server-side signals to auto-skip onboarding.
  // This handles the cross-machine case: user completed onboarding on another browser.
  if (to.name === 'home' && isAgencyAdmin && !onboardingCompleted && tenantId) {
    try {
      const [{ dashboardApi }, { getCurrentTenant }] = await Promise.all([
        import('@/services/dashboardApi'),
        import('@/services/tenantApi'),
      ])
      const [kpis, tenant] = await Promise.all([
        dashboardApi.getKPIs().catch(() => null),
        getCurrentTenant().catch(() => null),
      ])

      const hasData = (kpis?.managedProperties ?? 0) > 0 || (kpis?.propertyOwners ?? 0) > 0
      // If tenant has phone/email in company_info, the wizard contact step was completed
      const hasCompanyInfo = !!(tenant?.company_info?.phone || tenant?.company_info?.email)

      if (hasData || hasCompanyInfo) {
        localStorage.setItem(`onboarding_completed_${tenantId}`, 'true')
        onboardingCompleted = true
      }
    } catch {
      // If checks fail, fall through to normal onboarding redirect
    }
  }

  if (to.name === 'home' && isAgencyAdmin && !onboardingCompleted) {
    next({ name: 'onboarding-welcome', replace: true })
    return
  }

  // Role-based route guards (after authentication check)
  const {
    canAccess,
    canManageTeam,
    hasRole,
    isAgencyRole,
    isSystemAdminRole,
    systemAdminFirstRoute,
    CANONICAL_ROLES,
    DOMAINS,
  } = useRolePermissions()

  // So 403 only redirects to permission-denied when user has no access per our matrix (e.g. admin with documents stays on page)
  setPermissionChecker((url) => {
    const domain = urlToDomain(url)
    return domain ? canAccess(domain, 'READ') : false
  })

  // Platform/System admin: block agency-only routes and redirect to audit-trail
  const agencyOnlyRouteNames = [
    'properties', 'property-detail', 'create-property', 'property-edit',
    'property-owners', 'owner-groups', 'owner-detail', 'owner-edit', 'owner-onboard',
    'engagements', 'engagements-create', 'engagements-detail', 'engagements-edit', 'property-engagements',
    'renter-management', 'renter-detail', 'renter-edit', 'renter-onboard',
    'prospect-management', 'prospect-detail', 'prospect-edit', 'prospect-create', 'prospect-calendar',
    'invoices', 'invoice-detail', 'invoice-generation', 'generate-invoice',
    'payments', 'accounts', 'account-detail', 'finance-overview', 'finance-account-ledger', 'finance-payment-center',
    'expenses', 'expense-create', 'expense-detail', 'vendors', 'vendor-create', 'vendor-detail',
    'ledger-adjustments', 'ledger-adjustment-create', 'ledger-adjustment-detail',
    'expense-schedules', 'expense-schedule-create',
    'property-tax-dashboard', 'property-tax-declarations', 'property-tax-payments', 'property-tax-legal', 'property-tax-reports',
    'lease-management', 'lease-detail', 'lease-edit', 'lease-create', 'lease-dashboard',
    'rent-payments', 'payment-waves', 'manager-payment-processing',
    'documents', 'document-detail', 'document-templates', 'administration-templates', 'administration-templates-manage', 'template-gallery', 'generate-document', 'generate-lease', 'generate-receipt', 'generate-statement',
    'maintenance-requests', 'maintenance-request-detail', 'maintenance-request-create',
    'maintenance-work-orders', 'maintenance-work-order-detail', 'maintenance-contractors',
    'schedules', 'schedule-detail', 'schedules-create', 'schedules-calendar', 'schedule-history',
    'sales-pipeline', 'sales-management', 'sales-listing-detail', 'sales-listing-create', 'sales-listing-edit',
    'agency-operations', 'reports', 'dashboard',
    'import-history', 'bulk-import', 'branding', 'workflow-settings', 'lease-numbering-settings', 'settings',
  ]
  if (isSystemAdminRole.value && to.name && agencyOnlyRouteNames.includes(to.name as string)) {
    next({ name: systemAdminFirstRoute.name, replace: true })
    return
  }

  // Dashboard (home) – agency roles see home; external roles redirect to their dashboard; pure system/platform admins redirect to admin area
  if (to.name === 'home' || to.path === '/') {
    if (hasRole([CANONICAL_ROLES.PROPERTY_OWNER])) {
      next({ name: 'owner-dashboard', replace: true })
      return
    }
    if (hasRole([CANONICAL_ROLES.RENTER])) {
      next({ name: 'renter-dashboard', replace: true })
      return
    }
    // System/platform admins who have no agency role don't get dashboard; redirect to first page they can access.
    // Users with both system and agency roles (e.g. admin@maagi-demo.com) stay on home dashboard.
    if (hasRole([CANONICAL_ROLES.PLATFORM_ADMIN, CANONICAL_ROLES.SYSTEM_ADMIN]) && !isAgencyRole.value) {
      next({ name: systemAdminFirstRoute.name, replace: true })
      return
    }
  }

  // Feature flags: redirect to home when module is disabled (aligned with release notes Section 7)
  // Tax routes (owner-tax, property-tax-*) are no longer gated so Tax Center and tax pages always work.
  const routeName = to.name as string | undefined
  if (routeName) {
    const flags = useFeatureFlagsStore()
    const salesRoutes = ['sales-pipeline', 'sales-management', 'lead-management', 'sales-listing-create', 'sales-listing-detail', 'sales-listing-edit']
    const prospectRoutes = ['prospect-management', 'prospect-detail', 'prospect-edit', 'prospect-create', 'prospect-calendar']
    if (salesRoutes.includes(routeName) && !flags.salesModuleEnabled) {
      next({ name: 'home', replace: true })
      return
    }
    if (prospectRoutes.includes(routeName) && !flags.prospectManagementEnabled) {
      next({ name: 'home', replace: true })
      return
    }
    if (routeName === 'property-tax-legal' && !flags.taxLegalEnabled) {
      next({ name: 'property-tax-dashboard', replace: true })
      return
    }
    if (routeName === 'communication-center' && !flags.communicationCenterEnabled) {
      next({ name: 'home', replace: true })
      return
    }
  }

  // Allow navigation for authenticated users with proper roles
  next()
})

export default router
