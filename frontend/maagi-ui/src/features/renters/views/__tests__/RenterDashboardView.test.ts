import { describe, it, expect, beforeEach, vi, afterEach } from 'vitest'
import { mount, flushPromises, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { ref, computed } from 'vue'

// ── Hoisted mocks ─────────────────────────────────────────────────────────────

const mocks = vi.hoisted(() => ({
  getMyHome: vi.fn(),
  getMyPayments: vi.fn(),
  getMyMaintenance: vi.fn(),
  getMyDocuments: vi.fn(),
  downloadDocument: vi.fn(),
  loadGateways: vi.fn(),
  useSSE: vi.fn(),
  gatewayProviders: { value: [] as string[] }
}))

vi.mock('@/services/renterService', () => ({
  renterService: {
    getMyHome: mocks.getMyHome,
    getMyPayments: mocks.getMyPayments,
    getMyMaintenance: mocks.getMyMaintenance,
    getMyDocuments: mocks.getMyDocuments,
    downloadDocument: mocks.downloadDocument
  }
}))

vi.mock('@/features/renters/services/paymentApi', () => ({
  paymentApi: { getLeasePaymentSummary: vi.fn() },
  default: { getEnabledGateways: vi.fn() }
}))

vi.mock('@/features/renters/composables/useMobileMoneyGateways', () => ({
  useMobileMoneyGateways: () => {
    const providers = ref<string[]>(mocks.gatewayProviders.value)
    return {
      providers,
      loading: ref(false),
      error: ref(null),
      loaded: ref(true),
      isEnabled: computed(() => providers.value.length > 0),
      load: mocks.loadGateways
    }
  }
}))

vi.mock('@/composables/useSSE', () => ({
  useSSE: (...args: unknown[]) => mocks.useSSE(...args)
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({
    user: { firstName: 'John', lastName: 'Doe', roles: [{ name: 'Renter' }] },
    userFullName: 'John Doe',
    isAuthenticated: true
  })
}))

// Heavy child components are not under test here
vi.mock('../../components/payment/AccountSummaryCard.vue', () => ({
  default: { name: 'AccountSummaryCard', template: '<div data-testid="account-summary-card" />' }
}))
vi.mock('../../components/payment/MobileMoneyPaymentModal.vue', () => ({
  default: { name: 'MobileMoneyPaymentModal', template: '<div />' }
}))

import RenterDashboardView from '../RenterDashboardView.vue'

// ── Fixtures ──────────────────────────────────────────────────────────────────

const makeLease = (overrides: Record<string, unknown> = {}) => ({
  id: 'lease-1',
  lease_number: 'L-001',
  property_name: 'Sunset Residence',
  property_address: '12 Palm Street',
  unit_number: 'A12',
  bedrooms: 2,
  bathrooms: 1,
  floor_number: 3,
  days_until_expiry: 200,
  status: 'active',
  monthly_rent_amount: 250000,
  payment_day: 5,
  start_date: '2026-01-01',
  end_date: '2026-12-31',
  ...overrides
})

const makeHome = (overrides: Record<string, unknown> = {}) => ({
  leases: [makeLease()],
  next_payment: null,
  recent_payments: [],
  active_maintenance_count: 0,
  unread_message_count: 0,
  urgency_banner: null,
  account_summary: null,
  ...overrides
})

function mountView(): VueWrapper {
  // Global plugins (i18n, router) and the router-link stub come from src/test/setup.ts
  return mount(RenterDashboardView, {
    global: {
      plugins: [createPinia()],
      mocks: { $t: (key: string) => key }
    }
  })
}

const tabButtons = (w: VueWrapper) => w.findAll('nav button')

// ── Tests ─────────────────────────────────────────────────────────────────────

describe('RenterDashboardView', () => {
  let wrapper: VueWrapper | undefined

  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
    mocks.gatewayProviders.value = []
    mocks.getMyHome.mockResolvedValue(makeHome())
    mocks.getMyPayments.mockResolvedValue({ items: [], summary: null })
    mocks.getMyMaintenance.mockResolvedValue({ items: [] })
    mocks.getMyDocuments.mockResolvedValue({ items: [] })
    mocks.loadGateways.mockResolvedValue(undefined)
    vi.spyOn(console, 'error').mockImplementation(() => {})
  })

  afterEach(() => {
    wrapper?.unmount()
    wrapper = undefined
    vi.restoreAllMocks()
  })

  describe('Loading and data fetching', () => {
    it('shows a loading skeleton until the dashboard data resolves', async () => {
      let resolveHome: (v: unknown) => void = () => {}
      mocks.getMyHome.mockReturnValue(new Promise(resolve => { resolveHome = resolve }))

      wrapper = mountView()
      expect(wrapper.find('.animate-pulse').exists()).toBe(true)
      expect(wrapper.find('h1').exists()).toBe(false)

      resolveHome(makeHome())
      await flushPromises()

      expect(wrapper.find('.animate-pulse').exists()).toBe(false)
      expect(wrapper.find('h1').exists()).toBe(true)
    })

    it('fetches the renter home on mount and loads the mobile-money gateways', async () => {
      wrapper = mountView()
      await flushPromises()

      expect(mocks.getMyHome).toHaveBeenCalledTimes(1)
      expect(mocks.loadGateways).toHaveBeenCalledTimes(1)
    })

    it('subscribes to renter-dashboard SSE events and refetches on event', async () => {
      wrapper = mountView()
      await flushPromises()

      expect(mocks.useSSE).toHaveBeenCalledWith(
        expect.objectContaining({
          endpoint: 'renter-dashboard',
          events: expect.arrayContaining(['payment-received', 'maintenance-update', 'message-received'])
        })
      )

      const { onEvent } = mocks.useSSE.mock.calls[0][0] as { onEvent: () => void }
      onEvent()
      await flushPromises()

      expect(mocks.getMyHome).toHaveBeenCalledTimes(2)
    })

    it('does not crash and still renders the page when the home request fails', async () => {
      mocks.getMyHome.mockRejectedValue(new Error('network down'))

      wrapper = mountView()
      await flushPromises()

      expect(wrapper.find('.animate-pulse').exists()).toBe(false)
      expect(wrapper.find('h1').text()).toBe('navigation.myHomeDashboard')
      // No lease data available: summary card is not rendered
      expect(wrapper.find('.bg-gradient-to-r').exists()).toBe(false)
    })
  })

  describe('Header and lease summary', () => {
    it('displays the dashboard title and welcome message', async () => {
      wrapper = mountView()
      await flushPromises()

      expect(wrapper.find('h1').text()).toBe('navigation.myHomeDashboard')
      expect(wrapper.find('p').text()).toBe('dashboard.renterWelcome')
    })

    it('renders the selected lease summary', async () => {
      wrapper = mountView()
      await flushPromises()

      expect(wrapper.text()).toContain('Sunset Residence')
      expect(wrapper.text()).toContain('12 Palm Street')
      expect(wrapper.text()).toContain('A12')
    })

    it('shows the lease selector only when there are several leases', async () => {
      wrapper = mountView()
      await flushPromises()
      expect(wrapper.findAll('button.flex-shrink-0')).toHaveLength(0)
      wrapper.unmount()

      mocks.getMyHome.mockResolvedValue(makeHome({
        leases: [
          makeLease(),
          makeLease({ id: 'lease-2', unit_number: 'B07', property_name: 'Other Place' })
        ]
      }))
      wrapper = mountView()
      await flushPromises()

      const selectorButtons = wrapper.findAll('button.flex-shrink-0')
      expect(selectorButtons).toHaveLength(2)
      expect(selectorButtons.map(b => b.text())).toEqual(['A12', 'B07'])
    })

    it('shows an urgency banner when a payment is overdue', async () => {
      mocks.getMyHome.mockResolvedValue(makeHome({
        urgency_banner: { type: 'overdue', message: 'Your rent is overdue', amount: 250000, currency: 'XOF', days_left: -3 }
      }))

      wrapper = mountView()
      await flushPromises()

      expect(wrapper.text()).toContain('Your rent is overdue')
      expect(wrapper.find('.bg-red-50').exists()).toBe(true)
    })

    it('renders the account summary card when the home payload has one', async () => {
      mocks.getMyHome.mockResolvedValue(makeHome({ account_summary: { balance: 0 } }))

      wrapper = mountView()
      await flushPromises()

      expect(wrapper.find('[data-testid="account-summary-card"]').exists()).toBe(true)
    })
  })

  describe('Overview tab', () => {
    it('shows the four tabs with overview selected by default', async () => {
      wrapper = mountView()
      await flushPromises()

      const buttons = tabButtons(wrapper)
      expect(buttons).toHaveLength(4)
      expect(buttons[0].classes()).toContain('border-blue-600')
    })

    it('shows the active maintenance count as a tab badge', async () => {
      mocks.getMyHome.mockResolvedValue(makeHome({ active_maintenance_count: 3, unread_message_count: 2 }))

      wrapper = mountView()
      await flushPromises()

      expect(tabButtons(wrapper)[2].find('span').text()).toBe('3')
    })

    it('renders quick action links', async () => {
      wrapper = mountView()
      await flushPromises()

      expect(wrapper.text()).toContain('renter.payment.payRent')
      expect(wrapper.text()).toContain('renter.maintenance.submitRequest')
      expect(wrapper.text()).toContain('renter.profile.title')
      expect(wrapper.text()).toContain('renter.payment.paymentHistory')
    })

    it('lists recent payments in the activity feed', async () => {
      mocks.getMyHome.mockResolvedValue(makeHome({
        recent_payments: [{ amount: 250000, status: 'paid', payment_date: '2026-03-05' }]
      }))

      wrapper = mountView()
      await flushPromises()

      expect(wrapper.text()).toContain('(paid)')
    })

    it('shows a placeholder entry when there are no recent payments', async () => {
      wrapper = mountView()
      await flushPromises()

      expect(wrapper.find('.bg-blue-500').exists()).toBe(true)
      expect(wrapper.text()).not.toContain('(paid)')
    })
  })

  describe('Tab data loading', () => {
    it('fetches payments for the selected lease when the payments tab is opened', async () => {
      wrapper = mountView()
      await flushPromises()
      expect(mocks.getMyPayments).not.toHaveBeenCalled()

      await tabButtons(wrapper)[1].trigger('click')
      await flushPromises()

      expect(mocks.getMyPayments).toHaveBeenCalledWith({ lease_id: 'lease-1', limit: 20 })
    })

    it('fetches maintenance requests when the maintenance tab is opened', async () => {
      wrapper = mountView()
      await flushPromises()

      await tabButtons(wrapper)[2].trigger('click')
      await flushPromises()

      expect(mocks.getMyMaintenance).toHaveBeenCalledWith({ limit: 20 })
    })

    it('fetches documents when the documents tab is opened', async () => {
      wrapper = mountView()
      await flushPromises()

      await tabButtons(wrapper)[3].trigger('click')
      await flushPromises()

      expect(mocks.getMyDocuments).toHaveBeenCalledWith({ limit: 50 })
    })

    it('only fetches a tab once', async () => {
      wrapper = mountView()
      await flushPromises()

      const buttons = tabButtons(wrapper)
      await buttons[1].trigger('click')
      await flushPromises()
      await buttons[0].trigger('click')
      await buttons[1].trigger('click')
      await flushPromises()

      expect(mocks.getMyPayments).toHaveBeenCalledTimes(1)
    })
  })

  describe('Pay rent action', () => {
    it('hides the pay rent button when no mobile-money gateway is enabled', async () => {
      wrapper = mountView()
      await flushPromises()
      await tabButtons(wrapper)[1].trigger('click')
      await flushPromises()

      expect(wrapper.find('button.btn-primary').exists()).toBe(false)
    })

    it('shows the pay rent button on the payments tab when a gateway is enabled', async () => {
      mocks.gatewayProviders.value = ['wave']

      wrapper = mountView()
      await flushPromises()
      await tabButtons(wrapper)[1].trigger('click')
      await flushPromises()

      expect(wrapper.find('button.btn-primary').exists()).toBe(true)
    })
  })

  describe('Accessibility and layout', () => {
    it('has a labelled tab navigation landmark', async () => {
      wrapper = mountView()
      await flushPromises()

      expect(wrapper.find('nav[aria-label="Dashboard tabs"]').exists()).toBe(true)
    })

    it('uses mobile-first responsive grid classes', async () => {
      wrapper = mountView()
      await flushPromises()

      expect(wrapper.html()).toContain('grid-cols-1')
      expect(wrapper.html()).toContain('lg:grid-cols-2')
    })

    it('does not require any props', async () => {
      wrapper = mountView()
      await flushPromises()

      expect(Object.keys(wrapper.props())).toHaveLength(0)
    })
  })
})
