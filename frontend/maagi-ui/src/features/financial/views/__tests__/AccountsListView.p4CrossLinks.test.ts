/**
 * P4 — Row cross-links: Vitest rendering matrix
 *
 * Verifies that each tab renders the correct cross-link buttons/links for
 * the fixture rows, and that the button click handlers call router.push
 * with the expected query/params.
 *
 * Matrix:
 *  Renter tab
 *    - open-lease-btn   : rendered when leaseId is present
 *    - view-owner-side-btn : rendered when ownerId is present; calls router.push
 *                             with { tab:'owner', counterparty_owner_id: ownerId }
 *  Owner tab
 *    - view-commissions-btn : always rendered; calls router.push
 *                              with { tab:'agency', counterparty_account_id, category:'rent_collection' }
 *    - open-owner-profile-btn : rendered when ownerId is present
 *  Agency tab (ledger rows)
 *    - open-expense-btn     : rendered only when category === 'vendor_payment' && sourceId present
 *    - view-owner-credit-btn : rendered only when category === 'rent_collection' && counterpartyAccountId present
 */

import { describe, it, expect, beforeEach, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { ref } from 'vue'
import type { RenterAccount, OwnerAccount, LedgerEntry } from '@/types/account'

// ─── RouterLink stub that renders the `to` prop as JSON on a data attribute ──
const RouterLinkStub = {
  template: '<a :data-to="JSON.stringify(to)"><slot /></a>',
  props: ['to'],
}

// ─── Fixture: one renter account WITH leaseId and ownerId ─────────────────────
const mockRenterAccounts: RenterAccount[] = [
  {
    id: 'renter-acc-1',
    tenantId: 'tenant-1',
    renterId: 'renter-uuid-1',
    leaseId: 'lease-uuid-1',
    propertyId: 'prop-uuid-1',
    ownerId: 'owner-uuid-1',
    renterName: 'Marie Curie',
    renterEmail: 'marie@example.com',
    status: 'current',
    balance: { amount: 0, currency: 'XOF' },
    securityDepositHeld: { amount: 50000, currency: 'XOF' },
    currency: 'XOF',
    openedAt: '2024-01-01T00:00:00Z',
    createdAt: '2024-01-01T00:00:00Z',
    updatedAt: '2024-01-01T00:00:00Z',
    version: 1,
  },
]

// ─── Fixture: one owner account WITH ownerId ──────────────────────────────────
const mockOwnerAccounts: OwnerAccount[] = [
  {
    id: 'owner-acc-1',
    tenantId: 'tenant-1',
    ownerId: 'owner-uuid-1',
    ownerName: 'Pierre Martin',
    ownerEmail: 'pierre@example.com',
    status: 'active',
    balance: { amount: 20000, currency: 'XOF' },
    currency: 'XOF',
    commissionRate: 8,
    openedAt: '2024-01-01T00:00:00Z',
    createdAt: '2024-01-01T00:00:00Z',
    updatedAt: '2024-01-01T00:00:00Z',
    version: 1,
    hasNoManagedProperties: false,
  },
]

// ─── Fixture: two agency ledger entries (vendor_payment + rent_collection) ────
const mockAgencyLedger: LedgerEntry[] = [
  {
    id: 'entry-vendor-1',
    tenantId: 'tenant-1',
    accountId: 'agency-acc-1',
    accountType: 'agency',
    entryType: 'debit',
    category: 'vendor_payment',
    description: 'Plumber invoice',
    amount: { amount: 15000, currency: 'XOF' },
    balance: { amount: 200000, currency: 'XOF' },
    sourceType: 'expense',
    sourceId: 'expense-uuid-1',
    transactionId: 'txn-1',
    occurredAt: '2024-03-10T00:00:00Z',
    postedAt: '2024-03-10T00:00:00Z',
    postedBy: 'system',
    createdAt: '2024-03-10T00:00:00Z',
  },
  {
    id: 'entry-rent-1',
    tenantId: 'tenant-1',
    accountId: 'agency-acc-1',
    accountType: 'agency',
    entryType: 'credit',
    category: 'rent_collection',
    description: 'March rent commission',
    amount: { amount: 8000, currency: 'XOF' },
    balance: { amount: 208000, currency: 'XOF' },
    counterpartyAccountId: 'owner-acc-1',
    transactionId: 'txn-2',
    occurredAt: '2024-03-05T00:00:00Z',
    postedAt: '2024-03-05T00:00:00Z',
    postedBy: 'system',
    createdAt: '2024-03-05T00:00:00Z',
  },
]

const mockPagination = { page: 1, pageSize: 20, totalItems: 1, totalPages: 1 }

// ─── Reactive tab so tests can control which tab is mounted ───────────────────
const activeTab = ref<'renter' | 'owner' | 'agency'>('renter')

// ─── Capturable router mock ───────────────────────────────────────────────────
const mockRouterPush = vi.fn()

vi.mock('@/stores/accountStore', () => ({
  useAccountStore: () => ({
    get activeTab() { return activeTab.value },
    get renterAccounts() { return activeTab.value === 'renter' ? mockRenterAccounts : [] },
    get ownerAccounts() { return activeTab.value === 'owner' ? mockOwnerAccounts : [] },
    get agencyLedgerEntries() { return activeTab.value === 'agency' ? mockAgencyLedger : [] },
    agencyAccount: null,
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
  useRouter: () => ({ push: mockRouterPush, replace: vi.fn() }),
  useRoute: () => ({ query: {} }),
  RouterLink: RouterLinkStub,
}))

// Common stubs for icons and child components that are irrelevant to P4
const commonStubs = {
  RouterLink: RouterLinkStub,
  EyeIcon: { template: '<span data-icon="eye" />' },
  DocumentChartBarIcon: { template: '<span data-icon="chart" />' },
  DocumentTextIcon: { template: '<span data-icon="document-text" />' },
  ArrowsRightLeftIcon: { template: '<span data-icon="arrows-right-left" />' },
  UserIcon: { template: '<span data-icon="user" />' },
  BuildingOfficeIcon: { template: '<span />' },
  BuildingOffice2Icon: { template: '<span />' },
  BanknotesIcon: { template: '<span />' },
  QueueListIcon: { template: '<span />' },
  MagnifyingGlassIcon: { template: '<span />' },
  PlusIcon: { template: '<span />' },
  FunnelIcon: { template: '<span />' },
  ArrowPathIcon: { template: '<span />' },
  ChevronDownIcon: { template: '<span />' },
  BatchLedgerWizard: { template: '<div />' },
  LedgerFilterBar: { template: '<div />', props: ['activeTab', 'modelValue'] },
  AgencyPeriodSummary: { template: '<div />', props: ['summary'] },
  TransactionLegsModal: { template: '<div />', props: ['transactionId', 'open'] },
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

// ─── Helper: traverse vnode tree to find a node by data-testid prop ───────────
function findByTestIdInVnodes(vnode: any, testId: string): any {
  if (!vnode) return null
  const props = vnode.props || {}
  if (props['data-testid'] === testId) return vnode
  const children = vnode.children
  if (!children) return null
  if (Array.isArray(children)) {
    for (const c of children) {
      const r = findByTestIdInVnodes(c, testId)
      if (r) return r
    }
  } else if (typeof children === 'object') {
    for (const k of Object.keys(children)) {
      const c = children[k]
      if (typeof c === 'function') {
        try { const r = findByTestIdInVnodes(c(), testId); if (r) return r } catch { /* skip */ }
      } else {
        const r = findByTestIdInVnodes(c, testId)
        if (r) return r
      }
    }
  }
  return null
}

describe('AccountsListView — P4 Cross-link buttons', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    mockRouterPush.mockClear()
  })

  // ─── Renter tab ─────────────────────────────────────────────────────────────

  describe('Renter tab', () => {
    beforeEach(() => { activeTab.value = 'renter' })

    it('renders open-lease-btn when the renter account has a leaseId', () => {
      const wrapper = mountView()
      expect(wrapper.find('[data-testid="open-lease-btn"]').exists()).toBe(true)
      wrapper.unmount()
    })

    it('open-lease-btn routes to lease-detail with the correct leaseId', () => {
      const wrapper = mountView()
      // Walk the vnode tree to read the `to` prop bound to the router-link.
      // (same pattern proven in AccountsListView.generateStatement.test.ts)
      const linkNode = findByTestIdInVnodes((wrapper.vm as any).$.subTree, 'open-lease-btn')
      expect(linkNode).not.toBeNull()
      expect(linkNode!.props.to.name).toBe('leases-detail')
      expect(linkNode!.props.to.params.id).toBe('lease-uuid-1')
      wrapper.unmount()
    })

    it('renders view-owner-side-btn when the renter account has an ownerId', () => {
      const wrapper = mountView()
      expect(wrapper.find('[data-testid="view-owner-side-btn"]').exists()).toBe(true)
      wrapper.unmount()
    })

    it('view-owner-side-btn calls router.push with owner tab and counterparty_owner_id', async () => {
      const wrapper = mountView()
      const btn = wrapper.find('[data-testid="view-owner-side-btn"]')
      await btn.trigger('click')
      expect(mockRouterPush).toHaveBeenCalledWith(
        expect.objectContaining({
          name: 'accounts-list',
          query: expect.objectContaining({
            tab: 'owner',
            counterparty_owner_id: 'owner-uuid-1',
          }),
        })
      )
      wrapper.unmount()
    })

    it('does not render view-commissions-btn on the renter tab', () => {
      const wrapper = mountView()
      expect(wrapper.find('[data-testid="view-commissions-btn"]').exists()).toBe(false)
      wrapper.unmount()
    })

    it('does not render open-owner-profile-btn on the renter tab', () => {
      const wrapper = mountView()
      expect(wrapper.find('[data-testid="open-owner-profile-btn"]').exists()).toBe(false)
      wrapper.unmount()
    })

    it('does not render open-expense-btn on the renter tab', () => {
      const wrapper = mountView()
      expect(wrapper.find('[data-testid="open-expense-btn"]').exists()).toBe(false)
      wrapper.unmount()
    })

    it('does not render view-owner-credit-btn on the renter tab', () => {
      const wrapper = mountView()
      expect(wrapper.find('[data-testid="view-owner-credit-btn"]').exists()).toBe(false)
      wrapper.unmount()
    })
  })

  // ─── Owner tab ──────────────────────────────────────────────────────────────

  describe('Owner tab', () => {
    beforeEach(() => { activeTab.value = 'owner' })

    it('renders view-commissions-btn on the owner tab', () => {
      const wrapper = mountView()
      expect(wrapper.find('[data-testid="view-commissions-btn"]').exists()).toBe(true)
      wrapper.unmount()
    })

    it('view-commissions-btn calls router.push to agency tab filtered to rent_collection', async () => {
      const wrapper = mountView()
      const btn = wrapper.find('[data-testid="view-commissions-btn"]')
      await btn.trigger('click')
      expect(mockRouterPush).toHaveBeenCalledWith(
        expect.objectContaining({
          name: 'accounts-list',
          query: expect.objectContaining({
            tab: 'agency',
            counterparty_account_id: 'owner-acc-1',
            category: 'rent_collection',
          }),
        })
      )
      wrapper.unmount()
    })

    it('renders open-owner-profile-btn when the owner account has an ownerId', () => {
      const wrapper = mountView()
      expect(wrapper.find('[data-testid="open-owner-profile-btn"]').exists()).toBe(true)
      wrapper.unmount()
    })

    it('open-owner-profile-btn routes to owners-detail with the correct ownerId', () => {
      const wrapper = mountView()
      const linkNode = findByTestIdInVnodes((wrapper.vm as any).$.subTree, 'open-owner-profile-btn')
      expect(linkNode).not.toBeNull()
      expect(linkNode!.props.to.name).toBe('owners-detail')
      expect(linkNode!.props.to.params.id).toBe('owner-uuid-1')
      wrapper.unmount()
    })

    it('also renders generate-statement-btn on the owner tab (P3 regression guard)', () => {
      const wrapper = mountView()
      expect(wrapper.find('[data-testid="generate-statement-btn"]').exists()).toBe(true)
      wrapper.unmount()
    })

    it('does not render open-lease-btn on the owner tab', () => {
      const wrapper = mountView()
      expect(wrapper.find('[data-testid="open-lease-btn"]').exists()).toBe(false)
      wrapper.unmount()
    })

    it('does not render view-owner-side-btn on the owner tab', () => {
      const wrapper = mountView()
      expect(wrapper.find('[data-testid="view-owner-side-btn"]').exists()).toBe(false)
      wrapper.unmount()
    })
  })

  // ─── Agency tab ─────────────────────────────────────────────────────────────

  describe('Agency tab', () => {
    beforeEach(() => { activeTab.value = 'agency' })

    it('renders open-expense-btn for the vendor_payment row (has sourceId)', () => {
      const wrapper = mountView()
      expect(wrapper.find('[data-testid="open-expense-btn"]').exists()).toBe(true)
      wrapper.unmount()
    })

    it('open-expense-btn routes to expenses-detail with the correct sourceId', () => {
      const wrapper = mountView()
      const linkNode = findByTestIdInVnodes((wrapper.vm as any).$.subTree, 'open-expense-btn')
      expect(linkNode).not.toBeNull()
      expect(linkNode!.props.to.name).toBe('expenses-detail')
      expect(linkNode!.props.to.params.id).toBe('expense-uuid-1')
      wrapper.unmount()
    })

    it('renders view-owner-credit-btn for the rent_collection row (has counterpartyAccountId)', () => {
      const wrapper = mountView()
      expect(wrapper.find('[data-testid="view-owner-credit-btn"]').exists()).toBe(true)
      wrapper.unmount()
    })

    it('view-owner-credit-btn calls router.push to owner tab filtered by counterparty_account_id', async () => {
      const wrapper = mountView()
      const btn = wrapper.find('[data-testid="view-owner-credit-btn"]')
      await btn.trigger('click')
      expect(mockRouterPush).toHaveBeenCalledWith(
        expect.objectContaining({
          name: 'accounts-list',
          query: expect.objectContaining({
            tab: 'owner',
            counterparty_account_id: 'owner-acc-1',
          }),
        })
      )
      wrapper.unmount()
    })

    it('does not render open-expense-btn for the rent_collection row', () => {
      // The rent_collection row has no sourceId, so open-expense-btn should
      // not appear for it. We verify that only ONE open-expense-btn total exists
      // (for the vendor_payment row only).
      const wrapper = mountView()
      const expenseBtns = wrapper.findAll('[data-testid="open-expense-btn"]')
      expect(expenseBtns).toHaveLength(1)
      wrapper.unmount()
    })

    it('does not render view-owner-credit-btn for the vendor_payment row', () => {
      // The vendor_payment row has no counterpartyAccountId, so
      // view-owner-credit-btn appears only once (for the rent_collection row).
      const wrapper = mountView()
      const creditBtns = wrapper.findAll('[data-testid="view-owner-credit-btn"]')
      expect(creditBtns).toHaveLength(1)
      wrapper.unmount()
    })

    it('does not render renter-tab-only buttons on the agency tab', () => {
      const wrapper = mountView()
      expect(wrapper.find('[data-testid="open-lease-btn"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="view-owner-side-btn"]').exists()).toBe(false)
      wrapper.unmount()
    })

    it('does not render owner-tab-only buttons on the agency tab', () => {
      const wrapper = mountView()
      expect(wrapper.find('[data-testid="generate-statement-btn"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="view-commissions-btn"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="open-owner-profile-btn"]').exists()).toBe(false)
      wrapper.unmount()
    })
  })
})
