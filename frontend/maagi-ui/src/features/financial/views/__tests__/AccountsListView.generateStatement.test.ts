import { describe, it, expect, beforeEach, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import type { OwnerAccount } from '@/types/account'
import { ref } from 'vue'

// ─── Router-link stub that exposes the `to` prop as a data attribute ──────────
const RouterLinkStub = {
  template: '<a :data-to="JSON.stringify(to)"><slot /></a>',
  props: ['to'],
}

// ─── Fixture data ─────────────────────────────────────────────────────────────
const mockOwnerAccounts: OwnerAccount[] = [
  {
    id: 'acc-owner-1',
    tenantId: 'tenant-1',
    ownerId: 'owner-uuid-1',
    ownerName: 'Chloé Lefebvre',
    ownerEmail: 'chloe@example.com',
    status: 'active',
    balance: { amount: 8000, currency: 'XOF' },
    currency: 'XOF',
    commissionRate: 7,
    openedAt: '2024-03-01T00:00:00Z',
    createdAt: '2024-03-01T00:00:00Z',
    updatedAt: '2024-03-01T00:00:00Z',
    version: 1,
    hasNoManagedProperties: false,
  },
]

const mockRenterAccounts = [
  {
    id: 'acc-renter-1',
    tenantId: 'tenant-1',
    renterId: 'renter-uuid-1',
    renterName: 'Jean Durand',
    renterEmail: 'jean@example.com',
    status: 'current',
    balance: { amount: 0, currency: 'XOF' },
    securityDepositHeld: { amount: 500, currency: 'XOF' },
    currency: 'XOF',
    openedAt: '2024-03-01T00:00:00Z',
    createdAt: '2024-03-01T00:00:00Z',
    updatedAt: '2024-03-01T00:00:00Z',
    version: 1,
  },
]

const mockPagination = { page: 1, pageSize: 20, totalItems: 1, totalPages: 1 }

// ─── Reactive tab so each test can control which tab is rendered ───────────────
const activeTab = ref<'owner' | 'renter' | 'agency'>('owner')

vi.mock('@/stores/accountStore', () => ({
  useAccountStore: () => ({
    get activeTab() { return activeTab.value },
    get ownerAccounts() { return activeTab.value === 'owner' ? mockOwnerAccounts : [] },
    get renterAccounts() { return activeTab.value === 'renter' ? mockRenterAccounts : [] },
    agencyAccount: null,
    agencyLedgerEntries: [],
    agencyStats: null,
    ownerStats: null,
    renterStats: null,
    isLoading: false,
    isLoadingAgency: false,
    error: null,
    ownerFilters: {},
    renterFilters: {},
    pagination: mockPagination,
    ledgerPagination: mockPagination,
    fetchOwnerAccounts: vi.fn().mockResolvedValue(undefined),
    fetchOwnerStats: vi.fn().mockResolvedValue(undefined),
    fetchRenterAccounts: vi.fn().mockResolvedValue(undefined),
    fetchRenterStats: vi.fn().mockResolvedValue(undefined),
    fetchAgencyAccount: vi.fn().mockResolvedValue(undefined),
    fetchAgencyStats: vi.fn().mockResolvedValue(undefined),
    fetchAgencyLedger: vi.fn().mockResolvedValue(undefined),
    fetchAgencyPeriodSummary: vi.fn().mockResolvedValue(undefined),
    agencyPeriodSummary: null,
    isLoadingAgencyPeriodSummary: false,
    totalRenterOutstanding: { amount: 0, currency: 'XOF' },
    totalOwnerOwed: { amount: 0, currency: 'XOF' },
    clearError: vi.fn(),
    setFilters: vi.fn(),
    setPage: vi.fn(),
    setLedgerPage: vi.fn(),
    setActiveTab: vi.fn(),
    ledgerFilters: {},
    appliedFilterCount: 0,
    setLedgerFilters: vi.fn(),
    clearLedgerFilters: vi.fn(),
    applyDeepLinkFilters: vi.fn(),
  }),
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn(), replace: vi.fn() }),
  useRoute: () => ({ query: {} }),
  RouterLink: RouterLinkStub,
}))

const commonStubs = {
  RouterLink: RouterLinkStub,
  EyeIcon: { template: '<span />' },
  DocumentChartBarIcon: { template: '<span />' },
  DocumentTextIcon: { template: '<span />' },
  ArrowsRightLeftIcon: { template: '<span />' },
  UserIcon: { template: '<span />' },
  BuildingOfficeIcon: { template: '<span />' },
  BuildingOffice2Icon: { template: '<span />' },
  BanknotesIcon: { template: '<span />' },
  QueueListIcon: { template: '<span />' },
  MagnifyingGlassIcon: { template: '<span />' },
  BatchLedgerWizard: { template: '<div />' },
  LedgerFilterBar: { template: '<div />', props: ['activeTab', 'modelValue'] },
  AgencyPeriodSummary: { template: '<div />', props: ['summary'] },
}

// Import AFTER mocks are registered
const { default: AccountsListView } = await import('../AccountsListView.vue')

function mountView() {
  return mount(AccountsListView, {
    global: {
      plugins: [createPinia()],
      stubs: commonStubs,
      mocks: { $t: (key: string) => key },
    },
  })
}

describe('AccountsListView — P3 Generate statement button', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('renders the generate-statement button on the owner tab', () => {
    activeTab.value = 'owner'
    const wrapper = mountView()
    const btn = wrapper.find('[data-testid="generate-statement-btn"]')
    expect(btn.exists()).toBe(true)
    wrapper.unmount()
  })

  it('routes to financial-statements with ownerId and YYYY-MM period', () => {
    activeTab.value = 'owner'
    const wrapper = mountView()
    const btn = wrapper.find('[data-testid="generate-statement-btn"]')
    expect(btn.exists()).toBe(true)

    // The <router-link> renders as a real <a> in jsdom because vue-router is
    // fully mocked at module level. Inspect the vnode subtree to read the `to`
    // prop that was bound to the router-link element in the template.
    const vm = wrapper.vm as any

    function findStatementRoute(vnode: any): any {
      if (!vnode) return null
      if (vnode.props?.to?.name === 'financial-statements') return vnode.props.to
      const children = vnode.children
      if (!children) return null
      if (Array.isArray(children)) {
        for (const c of children) { const r = findStatementRoute(c); if (r) return r }
      } else if (typeof children === 'object') {
        for (const k of Object.keys(children)) {
          const c = children[k]
          if (typeof c === 'function') {
            try { const r = findStatementRoute(c()); if (r) return r } catch { /* skip */ }
          } else { const r = findStatementRoute(c); if (r) return r }
        }
      }
      return null
    }

    const to = findStatementRoute(vm.$.subTree)
    expect(to).not.toBeNull()
    expect(to!.name).toBe('financial-statements')
    expect(to!.query.ownerId).toBe('owner-uuid-1')
    expect(to!.query.period).toMatch(/^\d{4}-\d{2}$/)
    wrapper.unmount()
  })

  it('does not render the generate-statement button on the renter tab', () => {
    activeTab.value = 'renter'
    const wrapper = mountView()
    expect(wrapper.find('[data-testid="generate-statement-btn"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('does not render the generate-statement button on the agency tab', () => {
    activeTab.value = 'agency'
    const wrapper = mountView()
    expect(wrapper.find('[data-testid="generate-statement-btn"]').exists()).toBe(false)
    wrapper.unmount()
  })
})
