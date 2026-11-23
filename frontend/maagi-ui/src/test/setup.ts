import { beforeAll, afterAll, beforeEach, afterEach, vi } from 'vitest'
import { config } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { createPinia, setActivePinia } from 'pinia'
import { createRouter, createWebHistory } from 'vue-router'

// Mock i18n for tests
const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: {
    en: {
      common: {
        loading: 'Loading...',
        error: 'Error',
        success: 'Success',
        cancel: 'Cancel',
        save: 'Save',
        delete: 'Delete',
        edit: 'Edit',
        view: 'View',
        create: 'Create',
        update: 'Update',
        refresh: 'Refresh',
        search: 'Search',
        filter: 'Filter',
        actions: 'Actions',
        dismiss: 'Dismiss',
        viewAll: 'View All',
        payments: 'payments',
        ofMonth: 'of month'
      },
      navigation: {
        dashboard: 'Dashboard',
        financialManagement: 'Financial Management',
        customerExperience: 'Customer Experience',
        ownerPayments: 'Owner Payments',
        statements: 'Statements',
        commissions: 'Commissions',
        transferOrders: 'Transfer Orders',
        tenantOnboarding: 'Tenant Onboarding',
        messages: 'Messages',
        notifications: 'Notifications'
      },
      financial: {
        dashboard: {
          title: 'Financial Overview',
          subtitle: 'Manage owner payments, statements, commissions, and transfers',
          createBatch: 'Create Batch',
          kpi: {
            lastMonth: 'Last month',
            allTime: 'All time',
            noDataForPeriod: 'No data for this period — showing all-time figures',
            viewAllTime: 'View all-time',
            periodLabel: '{from} – {to}',
            loading: 'Loading KPIs…',
            totalRentCollected: 'Total Rent Collected',
            totalCommissions: 'Total Commissions',
            totalExpenses: 'Total Expenses',
            netRevenue: 'Net Revenue'
          }
        },
        metrics: {
          pendingPayments: 'Pending Payments',
          activeStatements: 'Active Statements',
          totalCommissions: 'Total Commissions',
          pendingTransfers: 'Pending Transfers'
        },
        sections: {
          ownerPayments: 'Owner Payments',
          ownerPaymentsDesc: 'Schedule and manage owner payment batches',
          financialStatements: 'Financial Statements',
          financialStatementsDesc: 'Generate and manage financial statements',
          commissionCalculator: 'Commission Calculator',
          commissionCalculatorDesc: 'Calculate and track property management commissions',
          transferOrders: 'Transfer Orders',
          transferOrdersDesc: 'Manage bank transfer orders and reconciliation'
        },
        status: {
          pending: 'Pending',
          completed: 'Completed',
          scheduled: 'Scheduled'
        }
      },
      paymentCenter: {
        title: 'Payment Center',
        subtitle: 'Owner payout batches, expenses, and refunds'
      },
      months: {
        january: 'January',
        february: 'February',
        march: 'March',
        april: 'April',
        may: 'May',
        june: 'June',
        july: 'July',
        august: 'August',
        september: 'September',
        october: 'October',
        november: 'November',
        december: 'December'
      },
      maintenanceRequest: {
        title: 'Submit Maintenance Request',
        success: {
          title: 'Request submitted successfully!',
          message: 'Your maintenance request has been submitted and will be reviewed shortly.'
        },
        form: {
          submit: 'Submit Request',
          cancel: 'Cancel'
        },
        categories: {
          plumbing: 'Plumbing',
          electrical: 'Electrical',
          hvac: 'HVAC',
          appliances: 'Appliances',
          general: 'General Maintenance'
        },
        priorities: {
          low: 'Low',
          medium: 'Medium',
          high: 'High',
          urgent: 'Urgent'
        },
        contactMethods: {
          email: 'Email',
          phone: 'Phone',
          sms: 'SMS'
        }
      }
    }
  }
})

// Mock router for tests
const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'dashboard', component: { template: '<div>Dashboard</div>' } },
    { path: '/financial', name: 'financial-dashboard', component: { template: '<div>Financial</div>' } },
    { path: '/owner-payments', name: 'owner-payments', component: { template: '<div>Payments</div>' } },
    { path: '/renter/dashboard', name: 'renter-dashboard', component: { template: '<div>Renter Dashboard</div>' } },
    { path: '/renter/maintenance', name: 'renter-maintenance-request', component: { template: '<div>Maintenance Request</div>' } }
  ]
})

// Global test configuration
config.global.plugins = [i18n, router]
config.global.stubs = {
  'router-link': {
    template: '<a :href="href"><slot /></a>',
    props: ['to'],
    computed: {
      href() {
        if (typeof this.to === 'string') {
          return this.to
        }
        if (this.to && this.to.name) {
          // Convert route names to paths
          const routeMap: Record<string, string> = {
            'renter-dashboard': '/renter/dashboard',
            'renter-maintenance-request': '/renter/maintenance',
            'financial-dashboard': '/financial',
            'owner-payments': '/owner-payments',
            'dashboard': '/'
          }
          return routeMap[this.to.name] || '/'
        }
        return this.to || '#'
      }
    }
  },
  'router-view': {
    template: '<div><slot /></div>'
  }
}

// Mock axios globally for tests
vi.mock('axios', async () => {
  const actual = await vi.importActual('axios')
  return {
    default: {
      create: vi.fn(() => ({
        request: vi.fn(),
        get: vi.fn(),
        post: vi.fn(),
        put: vi.fn(),
        delete: vi.fn(),
        patch: vi.fn(),
        interceptors: {
          request: {
            use: vi.fn(),
            eject: vi.fn()
          },
          response: {
            use: vi.fn(),
            eject: vi.fn()
          }
        }
      })),
      request: vi.fn(),
      get: vi.fn(),
      post: vi.fn(),
      put: vi.fn(),
      delete: vi.fn(),
      patch: vi.fn()
    }
  }
})

// Setup Pinia for each test
beforeEach(() => {
  const pinia = createPinia()
  setActivePinia(pinia)
})

// Mock common browser APIs
beforeAll(() => {
  // Mock localStorage with authentication tokens
  Object.defineProperty(window, 'localStorage', {
    value: {
      getItem: vi.fn((key: string) => {
        if (key === 'maagi_access_token' || key === 'token') {
          return 'mock-jwt-token'
        }
        return null
      }),
      setItem: vi.fn(),
      removeItem: vi.fn(),
      clear: vi.fn()
    },
    writable: true
  })

  // Mock window.matchMedia
  Object.defineProperty(window, 'matchMedia', {
    writable: true,
    value: vi.fn().mockImplementation(query => ({
      matches: false,
      media: query,
      onchange: null,
      addListener: vi.fn(),
      removeListener: vi.fn(),
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      dispatchEvent: vi.fn(),
    })),
  })

  // Mock ResizeObserver
  global.ResizeObserver = vi.fn().mockImplementation(() => ({
    observe: vi.fn(),
    unobserve: vi.fn(),
    disconnect: vi.fn(),
  }))

  // Mock IntersectionObserver
  global.IntersectionObserver = vi.fn().mockImplementation(() => ({
    observe: vi.fn(),
    unobserve: vi.fn(),
    disconnect: vi.fn(),
  }))
})

afterAll(() => {
  vi.clearAllMocks()
})