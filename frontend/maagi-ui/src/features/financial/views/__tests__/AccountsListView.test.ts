import { describe, it, expect, beforeEach, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import type { OwnerAccount } from '@/types/account'

// Minimal mock for router-link
const RouterLinkStub = { template: '<a><slot /></a>', props: ['to'] }

// Mock the account store before importing the component
const mockOwnerAccounts: OwnerAccount[] = [
  {
    id: 'acc-1',
    tenantId: 'tenant-1',
    ownerId: 'owner-1',
    ownerName: 'Alice Martin',
    ownerEmail: 'alice@example.com',
    status: 'active',
    balance: { amount: 5000, currency: 'EUR' },
    currency: 'EUR',
    commissionRate: 8,
    openedAt: '2024-01-01T00:00:00Z',
    createdAt: '2024-01-01T00:00:00Z',
    updatedAt: '2024-01-01T00:00:00Z',
    version: 1,
    hasNoManagedProperties: true,
  },
  {
    id: 'acc-2',
    tenantId: 'tenant-1',
    ownerId: 'owner-2',
    ownerName: 'Bob Dupont',
    ownerEmail: 'bob@example.com',
    status: 'active',
    balance: { amount: 12000, currency: 'EUR' },
    currency: 'EUR',
    commissionRate: 10,
    openedAt: '2024-02-01T00:00:00Z',
    createdAt: '2024-02-01T00:00:00Z',
    updatedAt: '2024-02-01T00:00:00Z',
    version: 1,
    hasNoManagedProperties: false,
  },
]

const mockPagination = { page: 1, pageSize: 20, totalItems: 2, totalPages: 1 }

vi.mock('@/stores/accountStore', () => ({
  useAccountStore: () => ({
    activeTab: 'owner',
    ownerAccounts: mockOwnerAccounts,
    renterAccounts: [],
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
    // P10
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

// Lazy import after mocks are set up
const { default: AccountsListView } = await import('../AccountsListView.vue')

describe('AccountsListView — no managed properties badge', () => {
  beforeEach(() => {
    const pinia = createPinia()
    setActivePinia(pinia)
  })

  it('renders the badge only for the owner with hasNoManagedProperties === true', async () => {
    const wrapper = mount(AccountsListView, {
      global: {
        plugins: [createPinia()],
        stubs: {
          RouterLink: RouterLinkStub,
          EyeIcon: { template: '<span />' },
          DocumentChartBarIcon: { template: '<span />' },
          DocumentTextIcon: { template: '<span />' },
          ArrowsRightLeftIcon: { template: '<span />' },
          UserIcon: { template: '<span />' },
          BuildingOfficeIcon: { template: '<span />' },
          BuildingOffice2Icon: { template: '<span />' },
          PlusIcon: { template: '<span />' },
          FunnelIcon: { template: '<span />' },
          ArrowPathIcon: { template: '<span />' },
          ChevronDownIcon: { template: '<span />' },
          BatchLedgerWizard: { template: '<div />' },
          LedgerFilterBar: { template: '<div />', props: ['activeTab', 'modelValue'] },
          AgencyPeriodSummary: { template: '<div />', props: ['summary'] },
          BanknotesIcon: { template: '<span />' },
          QueueListIcon: { template: '<span />' },
          MagnifyingGlassIcon: { template: '<span />' },
        },
        mocks: {
          $t: (key: string) => key,
          $router: { push: vi.fn() },
        },
      },
    })

    // All badge spans with the no_managed_properties key
    const badges = wrapper
      .findAll('span')
      .filter((s: any) => s.text() === 'owner.badge.no_managed_properties')

    // Only one badge should be rendered (for alice, hasNoManagedProperties === true)
    expect(badges).toHaveLength(1)

    // The badge should have the yellow styling
    expect(badges[0].classes()).toContain('bg-yellow-100')
    expect(badges[0].classes()).toContain('text-yellow-800')

    wrapper.unmount()
  })

  it('does not render the badge when hasNoManagedProperties is false', async () => {
    const wrapper = mount(AccountsListView, {
      global: {
        plugins: [createPinia()],
        stubs: {
          RouterLink: RouterLinkStub,
          EyeIcon: { template: '<span />' },
          DocumentChartBarIcon: { template: '<span />' },
          DocumentTextIcon: { template: '<span />' },
          ArrowsRightLeftIcon: { template: '<span />' },
          UserIcon: { template: '<span />' },
          BuildingOfficeIcon: { template: '<span />' },
          BuildingOffice2Icon: { template: '<span />' },
          PlusIcon: { template: '<span />' },
          FunnelIcon: { template: '<span />' },
          ArrowPathIcon: { template: '<span />' },
          ChevronDownIcon: { template: '<span />' },
          BatchLedgerWizard: { template: '<div />' },
          LedgerFilterBar: { template: '<div />', props: ['activeTab', 'modelValue'] },
          AgencyPeriodSummary: { template: '<div />', props: ['summary'] },
          BanknotesIcon: { template: '<span />' },
          QueueListIcon: { template: '<span />' },
          MagnifyingGlassIcon: { template: '<span />' },
        },
        mocks: {
          $t: (key: string) => key,
          $router: { push: vi.fn() },
        },
      },
    })

    // Verify Bob Dupont's row does NOT include the badge
    const allText = wrapper.text()
    // Bob should appear
    expect(allText).toContain('Bob Dupont')

    // Count badges — still only 1 (Alice's)
    const badges = wrapper
      .findAll('span')
      .filter((s: any) => s.text() === 'owner.badge.no_managed_properties')
    expect(badges).toHaveLength(1)

    wrapper.unmount()
  })
})
