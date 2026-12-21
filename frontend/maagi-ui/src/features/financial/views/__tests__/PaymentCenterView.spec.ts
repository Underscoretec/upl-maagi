/**
 * PaymentCenterView.spec.ts
 *
 * Covers:
 *  - Renders KPI strip with mocked store
 *  - Type/status chip filter updates store.filters + re-fetches
 *  - Empty state copy renders when items=[]
 *  - Pagination renders + clicking page 2 triggers setFilter({page:2}) + fetchList()
 *  - Tabs: Funds is the default (owner funds view); Payables, Approvals and
 *    exceptions, and History filter store.items client-side; "Batches" is
 *    disabled; old ?tab= values (owners, vendors, blocked) still land somewhere
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import PaymentCenterView from '../PaymentCenterView.vue'
import type { Disbursement, DisbursementKPIs, DisbursementPagination } from '@/stores/disbursements'

// ─── Mocks ────────────────────────────────────────────────────────────────────

const mockFetchList = vi.fn().mockResolvedValue(undefined)
const mockFetchKPIs = vi.fn().mockResolvedValue(undefined)
const mockSetFilter = vi.fn()
const mockTransition = vi.fn().mockResolvedValue(null)

let mockItems: Disbursement[] = []
let mockKpis: DisbursementKPIs | null = null
let mockPagination: DisbursementPagination | null = null
// Most tests exercise the disbursement list, so they open on ?tab=payables.
let mockQuery: Record<string, string> = { tab: 'payables' }
const mockReplace = vi.fn()

const mockStore = {
  items: [] as Disbursement[],
  kpis: null as DisbursementKPIs | null,
  pagination: null as DisbursementPagination | null,
  loading: false,
  error: null as string | null,
  filters: {},
  fetchList: mockFetchList,
  fetchKPIs: mockFetchKPIs,
  fetchById: vi.fn(),
  create: vi.fn().mockResolvedValue(null),
  transition: mockTransition,
  updateDraft: vi.fn(),
  setFilter: mockSetFilter,
  resetFilters: vi.fn(),
  clearError: vi.fn(),
}

// Partial-mock vue-router — keep createRouter / RouterLink (used by other
// imports loaded transitively), but stub the composables the view calls so
// the URL-sync code path is a no-op in tests.
vi.mock('vue-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-router')>()
  return {
    ...actual,
    useRoute: () => ({ query: mockQuery }),
    useRouter: () => ({ replace: mockReplace }),
  }
})

const mockBatchList = vi.fn()
vi.mock('@/services/disbursementBatchesApi', () => ({
  disbursementBatchesApi: { list: (...args: unknown[]) => mockBatchList(...args) },
}))

const mockExceptionList = vi.fn()
vi.mock('@/services/paymentExceptionsApi', () => ({
  paymentExceptionsApi: { list: (...args: unknown[]) => mockExceptionList(...args) },
}))

const mockExpenseList = vi.fn()
vi.mock('@/features/expenses/services/expenseApi', () => ({
  expensesApiClient: { listExpenses: (...args: unknown[]) => mockExpenseList(...args) },
}))

const mockDisbList = vi.fn()
vi.mock('@/services/disbursementApi', () => ({
  disbursementApi: { list: (...args: unknown[]) => mockDisbList(...args) },
}))

let sseHandler: (() => void) | null = null
vi.mock('@/composables/useSSE', async () => {
  const { ref } = await import('vue')
  return {
    useSSE: (opts: { endpoint: string; onEvent: () => void }) => {
      if (opts.endpoint === 'financial') sseHandler = opts.onEvent
      return { isConnected: ref(true) }
    },
  }
})

vi.mock('@/stores/disbursements', () => ({
  useDisbursementsStore: () => ({
    get items() { return mockItems },
    get kpis() { return mockKpis },
    get pagination() { return mockPagination },
    loading: false,
    error: null,
    filters: {},
    fetchList: mockFetchList,
    fetchKPIs: mockFetchKPIs,
    fetchById: vi.fn(),
    create: vi.fn().mockResolvedValue(null),
    transition: mockTransition,
    updateDraft: vi.fn(),
    setFilter: mockSetFilter,
    resetFilters: vi.fn(),
    clearError: vi.fn(),
  }),
}))

// Sub-component stubs are applied in mountView() stubs option

// ─── Helpers ──────────────────────────────────────────────────────────────────

function makeDisbursement(id: string, overrides: Partial<Disbursement> = {}): Disbursement {
  return {
    id,
    tenantId: 't1',
    payeeType: 'owner',
    payeeId: 'o1',
    payeeSnapshot: { name: 'Alice Martin' },
    amount: { amount: 100000, currency: 'XOF' },
    method: 'bank_transfer',
    destinationId: null,
    destinationSnapshot: null,
    referencePeriodStart: null,
    referencePeriodEnd: null,
    linkedArtefactType: null,
    linkedArtefactId: null,
    status: 'draft',
    notes: '',
    pendingSignatureAt: null,
    depositedAt: null,
    depositDocumentId: null,
    confirmedAt: null,
    confirmationDocumentId: null,
    validatedAt: null,
    validatedBy: null,
    cancelledAt: null,
    cancelReason: null,
    failedAt: null,
    failureReason: null,
    createdAt: new Date().toISOString(),
    updatedAt: new Date().toISOString(),
    ...overrides,
  }
}

function makeKPIs(overrides: Partial<DisbursementKPIs> = {}): DisbursementKPIs {
  return {
    pendingSignatureCount: 3,
    pendingSignatureTotal: 300000,
    pendingDepositCount: 2,
    pendingDepositTotal: 200000,
    pendingConfirmationCount: 1,
    pendingConfirmationTotal: 100000,
    dueWithin7dCount: 4,
    dueWithin7dTotal: 400000,
    currency: 'XOF',
    ...overrides,
  }
}

function mountView() {
  return mount(PaymentCenterView, {
    global: {
      plugins: [createPinia()],
      stubs: {
        RouterLink: { template: '<a><slot /></a>' },
        Teleport: true,
        Transition: { template: '<div><slot /></div>' },
        RecordDisbursementModal: {
          template: '<div v-if="modelValue" data-testid="record-modal" />',
          props: ['modelValue'],
          emits: ['update:modelValue', 'created'],
        },
        DisbursementTransitionMenu: {
          template: '<div data-testid="transition-menu" />',
          props: ['disbursement'],
          emits: ['transitioned'],
        },
        DisbursementDetailDrawer: {
          template: '<div v-if="modelValue" data-testid="detail-drawer" />',
          props: ['modelValue', 'disbursementId'],
          emits: ['update:modelValue', 'transitioned'],
        },
        PaymentCenterFundsTab: {
          template: '<div data-testid="funds-tab" :data-as-of="asOf" @click="$emit(\'update:asOf\', \'2026-09-30\')"><button data-testid="stub-prepare-batch" @click.stop="$emit(\'prepareBatch\', [{ ownerId: \'kone\' }])" /></div>',
          props: ['search', 'asOf'],
          emits: ['disburse', 'update:asOf', 'prepareBatch'],
          methods: { reload: () => undefined, readyOwners: () => [{ ownerId: 'all-ready' }] },
        },
        PaymentCenterBatchesTab: {
          template: '<div data-testid="batches-tab" />',
          emits: ['loaded'],
          methods: { reload: () => undefined, open: () => undefined },
        },
        PayablesBillsPanel: {
          template: '<div data-testid="bills-panel" :data-mode="mode" @click="$emit(\'loaded\', 2)" />',
          props: ['mode', 'paidFrom', 'paidTo'],
          emits: ['loaded', 'summary', 'paid'],
          methods: { reload: () => undefined },
        },
        PaymentCenterApprovalsTab: {
          template: '<div data-testid="approvals-tab"><button data-testid="stub-open-disbursement" @click="$emit(\'openDisbursement\', \'d-pending\')" /></div>',
          emits: ['loaded', 'openDisbursement', 'viewBatch', 'disburse', 'changed'],
        },
        BatchPlanDrawer: {
          template: '<div v-if="modelValue" data-testid="batch-plan-drawer" :data-owners="owners.map(o => o.ownerId).join(\',\')" />',
          props: ['modelValue', 'owners'],
          emits: ['update:modelValue', 'created', 'view'],
        },
      },
    },
  })
}

// ─── Tests ────────────────────────────────────────────────────────────────────

describe('PaymentCenterView', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    mockItems = []
    mockKpis = null
    mockPagination = null
    mockQuery = { tab: 'payables' }
    mockReplace.mockReset()
    mockBatchList.mockReset().mockResolvedValue([])
    mockExceptionList.mockReset().mockResolvedValue({ items: [], counts: {}, total: 0 })
    mockDisbList.mockReset().mockImplementation(async (f: { statuses?: string[] }) => ({ items: [], total: f.statuses?.includes('draft') ? 7 : 40, page: 1 }))
    sseHandler = null
    mockExpenseList.mockReset().mockResolvedValue({ expenses: [], total: 4, amount_total: 340000, currency: 'XOF' })
    mockFetchList.mockReset().mockResolvedValue(undefined)
    mockFetchKPIs.mockReset().mockResolvedValue(undefined)
    mockSetFilter.mockReset()
  })

  it('refetches when the financial stream announces a payment change', async () => {
    vi.useFakeTimers()
    try {
      const wrapper = mountView()
      await flushPromises()
      expect(wrapper.find('[data-testid="payment-center-live"]').exists()).toBe(true)
      mockFetchList.mockClear()
      mockExceptionList.mockClear()

      sseHandler?.()
      sseHandler?.() // bursts are debounced into one refetch
      await vi.advanceTimersByTimeAsync(900)

      expect(mockFetchList).toHaveBeenCalledTimes(1)
      expect(mockExceptionList).toHaveBeenCalledTimes(1)
    } finally {
      vi.useRealTimers()
    }
  })

  it('calls fetchList and fetchKPIs on mount', async () => {
    mountView()
    await new Promise(resolve => setTimeout(resolve, 10))
    expect(mockFetchList).toHaveBeenCalledOnce()
    expect(mockFetchKPIs).toHaveBeenCalledOnce()
  })

  it('shows one card per Payables step, with its count and total', async () => {
    mockKpis = makeKPIs()
    mockQuery = { tab: 'payables' }
    const wrapper = mountView()
    await wrapper.vm.$nextTick()
    expect(wrapper.findAll('[data-testid^="payables-step-"]').map(c => c.attributes('data-testid')))
      .toEqual(['payables-step-draft', 'payables-step-pending_signature', 'payables-step-deposited', 'payables-step-bills'])
    expect(wrapper.find('[data-testid="payables-step-draft"]').text()).toContain('paymentCenter.payables.steps.draft')
    expect(wrapper.find('[data-testid="kpi-strip"]').exists()).toBe(false)
  })

  it('a step card filters the list to that step, and a second click shows every step again', async () => {
    mockQuery = { tab: 'payables' }
    const wrapper = mountView()
    await wrapper.vm.$nextTick()
    mockSetFilter.mockClear()

    await wrapper.find('[data-testid="payables-step-draft"]').trigger('click')
    await flushPromises()
    expect(mockSetFilter).toHaveBeenLastCalledWith({ status: 'draft', page: 1 })
    expect(wrapper.find('[data-testid="payables-step-draft"]').attributes('aria-pressed')).toBe('true')
    expect(wrapper.find('[data-testid="bills-panel"]').exists()).toBe(false)

    await wrapper.find('[data-testid="payables-step-draft"]').trigger('click')
    await flushPromises()
    expect(mockSetFilter).toHaveBeenLastCalledWith({ status: undefined, statuses: ['draft', 'pending_signature', 'deposited'], page: 1 })
  })

  it('the bills card shows only the supplier bills', async () => {
    mockQuery = { tab: 'payables' }
    const wrapper = mountView()
    await wrapper.vm.$nextTick()
    await wrapper.find('[data-testid="payables-step-bills"]').trigger('click')
    expect(wrapper.find('[data-testid="bills-panel"]').exists()).toBe(true)
    expect(wrapper.findAll('[data-testid^="disbursement-row-"]')).toHaveLength(0)
  })

  it('renders empty state when items is empty', async () => {
    mockItems = []
    const wrapper = mountView()
    await wrapper.vm.$nextTick()
    expect(wrapper.find('[data-testid="empty-state"]').exists()).toBe(true)
  })

  it('renders one table row per disbursement', async () => {
    mockItems = [
      makeDisbursement('d1'),
      makeDisbursement('d2'),
    ]
    const wrapper = mountView()
    await wrapper.vm.$nextTick()

    const rows = wrapper.findAll('[data-testid^="disbursement-row-"]')
    expect(rows).toHaveLength(2)
  })

  it('the payee type is a dropdown that filters the list', async () => {
    mockQuery = { tab: 'payables' }
    const wrapper = mountView()
    await wrapper.vm.$nextTick()

    await wrapper.find('[data-testid="type-filter"]').setValue('owner')
    await flushPromises()

    expect(mockSetFilter).toHaveBeenCalledWith(expect.objectContaining({ payeeType: 'owner', page: 1 }))
    expect(mockFetchList).toHaveBeenCalled()
    expect(wrapper.find('[data-testid="status-filter"]').exists()).toBe(false) // Payables filters steps with its cards
  })

  it('pagination renders and clicking page 2 calls setFilter({page:2}) + fetchList', async () => {
    mockItems = [makeDisbursement('d1')]
    mockPagination = {
      total: 50,
      page: 1,
      pageSize: 25,
      totalPages: 2,
      hasNext: true,
      hasPrevious: false,
    }
    const wrapper = mountView()
    await wrapper.vm.$nextTick()

    const pagination = wrapper.find('[data-testid="pagination"]')
    expect(pagination.exists()).toBe(true)

    // Find page 2 button
    const page2 = pagination.findAll('button').find(b => b.text() === '2')
    await page2?.trigger('click')
    await new Promise(resolve => setTimeout(resolve, 10))

    expect(mockSetFilter).toHaveBeenCalledWith({ page: 2 })
    expect(mockFetchList).toHaveBeenCalled()
  })

  it('clicking "new disbursement" button opens the modal', async () => {
    const wrapper = mountView()
    await wrapper.vm.$nextTick()

    await wrapper.find('[data-testid="new-disbursement-btn"]').trigger('click')
    // The stub modal should now be rendered
    expect(wrapper.find('[data-testid="record-modal"]').exists()).toBe(true)
  })

  it('typing in the search box fires setFilter({q, page:1}) + fetchList after debounce', async () => {
    vi.useFakeTimers()
    const wrapper = mountView()
    await wrapper.vm.$nextTick()
    mockSetFilter.mockClear()
    mockFetchList.mockClear()

    const input = wrapper.find('[data-testid="search-input"]')
    await input.setValue('King')
    // Before the debounce elapses, no fetch.
    expect(mockSetFilter).not.toHaveBeenCalled()
    expect(mockFetchList).not.toHaveBeenCalled()

    vi.advanceTimersByTime(310)
    // Allow any queued microtasks (setFilter + fetchList) to settle.
    await Promise.resolve()

    expect(mockSetFilter).toHaveBeenCalledWith(expect.objectContaining({ q: 'King', page: 1 }))
    expect(mockFetchList).toHaveBeenCalled()
    vi.useRealTimers()
  })

  it('clear-search button resets q immediately without debounce', async () => {
    const wrapper = mountView()
    await wrapper.vm.$nextTick()
    // Type something so the clear button renders.
    await wrapper.find('[data-testid="search-input"]').setValue('foo')
    await wrapper.vm.$nextTick()
    mockSetFilter.mockClear()
    mockFetchList.mockClear()

    await wrapper.find('[data-testid="search-clear"]').trigger('click')
    await Promise.resolve()

    expect(mockSetFilter).toHaveBeenCalledWith(expect.objectContaining({ q: undefined, page: 1 }))
    expect(mockFetchList).toHaveBeenCalled()
  })

  it('clicking a disbursement row opens the detail drawer', async () => {
    mockItems = [makeDisbursement('d-detail-1')]
    const wrapper = mountView()
    await wrapper.vm.$nextTick()

    // Drawer is hidden until a row is clicked.
    expect(wrapper.find('[data-testid="detail-drawer"]').exists()).toBe(false)

    await wrapper.find('[data-testid="disbursement-row-d-detail-1"]').trigger('click')
    await wrapper.vm.$nextTick()

    expect(wrapper.find('[data-testid="detail-drawer"]').exists()).toBe(true)
  })

  // ─── Sub-tabs (F1 remap) ──────────────────────────────────────────────────

  describe('tabs', () => {
    beforeEach(() => {
      mockItems = [
        makeDisbursement('d-draft', { status: 'draft', payeeType: 'owner' }),
        makeDisbursement('d-pending', { status: 'pending_signature', payeeType: 'owner' }),
        makeDisbursement('d-deposited', { status: 'deposited', payeeType: 'vendor' }),
        makeDisbursement('d-confirmed', { status: 'confirmed', payeeType: 'vendor' }),
        makeDisbursement('d-paid', { status: 'confirmed', payeeType: 'owner' }),
        makeDisbursement('d-cancelled', { status: 'cancelled', payeeType: 'owner' }),
        makeDisbursement('d-failed', { status: 'failed', payeeType: 'vendor' }),
      ]
    })

    it('opens on the Funds tab by default, without the disbursement list', async () => {
      mockQuery = {}
      const wrapper = mountView()
      await wrapper.vm.$nextTick()

      expect(wrapper.find('[data-testid="payment-center-tab-funds"]').attributes('aria-selected')).toBe('true')
      expect(wrapper.find('[data-testid="funds-tab"]').exists()).toBe(true)
      expect(wrapper.find('[data-testid="kpi-strip"]').exists()).toBe(false)
      expect(wrapper.findAll('[data-testid^="disbursement-row-"]')).toHaveLength(0)
    })

    it('Payables shows what has not been sent yet', async () => {
      const wrapper = mountView()
      await wrapper.vm.$nextTick()

      expect(wrapper.find('[data-testid="payment-center-tab-payables"]').attributes('aria-selected')).toBe('true')
      const rows = wrapper.findAll('[data-testid^="disbursement-row-"]')
      // draft, pending_signature, deposited — confirmed has left and is in History.
      expect(rows).toHaveLength(3)
      expect(wrapper.find('[data-testid="disbursement-row-d-confirmed"]').exists()).toBe(false)
    })

    it('Approvals and exceptions shows the queue, counted before the tab is opened', async () => {
      mockExceptionList.mockResolvedValue({ items: [], counts: {}, total: 10, actionTotal: 4 })
      const wrapper = mountView()
      await flushPromises()
      expect(wrapper.find('[data-testid="payment-center-tab-approvals"]').text()).toContain('4')
      mockFetchList.mockClear()

      await wrapper.find('[data-testid="payment-center-tab-approvals"]').trigger('click')
      await wrapper.vm.$nextTick()

      expect(wrapper.find('[data-testid="approvals-tab"]').exists()).toBe(true)
      expect(wrapper.findAll('[data-testid^="disbursement-row-"]')).toHaveLength(0)
      expect(mockFetchList).not.toHaveBeenCalled()
      expect(mockReplace).toHaveBeenLastCalledWith({ query: { tab: 'approvals' } })

      await wrapper.find('[data-testid="stub-open-disbursement"]').trigger('click')
      expect(mockReplace.mock.lastCall?.[0].query.d).toBe('d-pending')
    })

    it('History shows paid, cancelled and failed, asking the server for those steps', async () => {
      const wrapper = mountView()
      await wrapper.vm.$nextTick()
      mockSetFilter.mockClear()

      await wrapper.find('[data-testid="payment-center-tab-history"]').trigger('click')
      await wrapper.vm.$nextTick()

      expect(wrapper.findAll('[data-testid^="disbursement-row-"]')).toHaveLength(4)
      expect(mockSetFilter).toHaveBeenCalledWith({ status: undefined, statuses: ['confirmed', 'cancelled', 'failed'], page: 1 })
      expect(wrapper.findAll('[data-testid="status-filter"] option').map(o => o.attributes('value')))
        .toEqual(['all', 'confirmed', 'cancelled', 'failed'])
      await wrapper.find('[data-testid="status-filter"]').setValue('failed')
      expect(mockSetFilter).toHaveBeenLastCalledWith({ status: 'failed', page: 1 })
    })

    it('History filters by the day the money left, and shows that day', async () => {
      mockQuery = { tab: 'history' }
      const wrapper = mountView()
      await wrapper.vm.$nextTick()
      expect(wrapper.find('[data-testid="paid-on-d-paid"]').exists()).toBe(true)
      expect(wrapper.find('[data-testid="kpi-strip"]').exists()).toBe(false) // the step cards belong to Payables
      mockSetFilter.mockClear()

      await wrapper.find('[data-testid="history-paid-from"]').setValue('2026-09-01')
      await wrapper.find('[data-testid="history-paid-from"]').trigger('change')
      await wrapper.find('[data-testid="history-paid-to"]').setValue('2026-09-30')
      await wrapper.find('[data-testid="history-paid-to"]').trigger('change')
      expect(mockSetFilter).toHaveBeenLastCalledWith({ paidFrom: '2026-09-01', paidTo: '2026-09-30', page: 1 })

      await wrapper.find('[data-testid="history-period-clear"]').trigger('click')
      expect(mockSetFilter).toHaveBeenLastCalledWith({ paidFrom: undefined, paidTo: undefined, page: 1 })
      expect(wrapper.find('[data-testid="history-period"]').exists()).toBe(true)

      await wrapper.find('[data-testid="payment-center-tab-payables"]').trigger('click')
      expect(wrapper.find('[data-testid="history-period"]').exists()).toBe(false)
    })

    it('History totals the payments and the supplier bills paid, and can list those bills', async () => {
      mockQuery = { tab: 'history' }
      mockPagination = { total: 87, page: 1, pageSize: 25, totalPages: 4, hasNext: true, hasPrevious: false, amountTotal: 24000000, currency: 'XOF' }
      const wrapper = mountView()
      await flushPromises()

      expect(wrapper.find('[data-testid="history-total"]').text()).toMatch(/paymentCenter.history.bills.payments.+24.000.000/)
      expect(wrapper.find('[data-testid="history-bills-summary"]').text()).toMatch(/340.000/)
      expect(mockExpenseList).toHaveBeenCalledWith({ status: 'paid' }, 1, 1)

      await wrapper.find('[data-testid="history-bills-show"]').trigger('click')
      await flushPromises()
      expect(wrapper.find('[data-testid="bills-panel"]').attributes('data-mode')).toBe('paid')
      expect(wrapper.findAll('[data-testid^="disbursement-row-"]')).toHaveLength(0)
      expect(wrapper.find('[data-testid="status-filter"]').exists()).toBe(false)
      expect((wrapper.find('[data-testid="type-filter"]').element as HTMLSelectElement).value).toBe('bills')

      await wrapper.find('[data-testid="history-paid-from"]').setValue('2026-09-01')
      await wrapper.find('[data-testid="history-paid-from"]').trigger('change')
      await flushPromises()
      expect(mockExpenseList).toHaveBeenLastCalledWith({ status: 'paid', paid_from: '2026-09-01' }, 1, 1)
    })

    it('the Payables cards follow the payee type', async () => {
      mockQuery = { tab: 'payables' }
      const wrapper = mountView()
      await wrapper.vm.$nextTick()
      mockFetchKPIs.mockClear()
      await wrapper.find('[data-testid="type-filter"]').setValue('vendor')
      await flushPromises()
      expect(mockFetchKPIs).toHaveBeenCalledWith('vendor')
      expect(wrapper.findAll('[data-testid="type-filter"] option').map(o => o.attributes('value'))).not.toContain('bills')
    })

    it('counts every payable and past payment from the server, bills included', async () => {
      const wrapper = mountView()
      await flushPromises()
      expect(wrapper.find('[data-testid="payment-center-tab-payables"]').text()).toContain('7')
      expect(wrapper.find('[data-testid="payment-center-tab-history"]').text()).toContain('44') // 40 payments + 4 bills paid

      await wrapper.find('[data-testid="payment-center-tab-payables"]').trigger('click')
      await wrapper.find('[data-testid="bills-panel"]').trigger('click') // 2 bills to pay
      expect(wrapper.find('[data-testid="payment-center-tab-payables"]').text()).toContain('9')
    })

    it('shows each payable\'s funding, with the advance paid with it', async () => {
      mockItems = [makeDisbursement('d-adv', {
        status: 'pending_signature', payeeType: 'owner',
        funding: { source: 'owner_funds', advance: 50000, advanceStatus: 'approved', batchId: 'b3', batchReference: 'B20261207-03' },
      })]
      mockQuery = { tab: 'payables' }
      const wrapper = mountView()
      await wrapper.vm.$nextTick()
      const cell = wrapper.find('[data-testid="disbursement-funding-d-adv"]')
      // This spec renders translation keys.
      expect(cell.text()).toContain('paymentCenter.funding.owner_funds')
      expect(cell.text()).toContain('paymentCenter.payables.plusAdvance')
      expect(cell.text()).toContain('paymentCenter.batches.advanceStatus.approved')
      expect(cell.text()).toContain('B20261207-03')
    })

    it('each disbursement is in exactly one of Payables or History', async () => {
      const wrapper = mountView()
      await wrapper.vm.$nextTick()
      const payables = wrapper.findAll('[data-testid^="disbursement-row-"]').map(r => r.attributes('data-testid'))

      await wrapper.find('[data-testid="payment-center-tab-history"]').trigger('click')
      await wrapper.vm.$nextTick()
      const history = wrapper.findAll('[data-testid^="disbursement-row-"]').map(r => r.attributes('data-testid'))

      expect(payables.filter(id => history.includes(id))).toEqual([])
    })

    it.each([
      ['owners', 'funds'],
      ['vendors', 'payables'],
      ['blocked', 'approvals'],
    ])('an old ?tab=%s link opens %s', async (legacy, expected) => {
      mockQuery = { tab: legacy }
      const wrapper = mountView()
      await wrapper.vm.$nextTick()

      expect(wrapper.find(`[data-testid="payment-center-tab-${expected}"]`).attributes('aria-selected')).toBe('true')
    })

    it.each([
      ['funds', ['prepare-wave-btn', 'new-disbursement-btn', 'funds-search'], ['generate-statement-btn', 'upload-bank-file-btn', 'search-input']],
      ['payables', ['new-disbursement-btn', 'upload-bank-file-btn', 'search-input'], ['prepare-wave-btn', 'generate-statement-btn', 'funds-search']],
      ['approvals', [], ['search-input', 'new-disbursement-btn', 'prepare-wave-btn', 'generate-statement-btn', 'upload-bank-file-btn']],
      ['history', ['generate-statement-btn', 'search-input'], ['new-disbursement-btn', 'prepare-wave-btn', 'upload-bank-file-btn']],
    ])('on %s, shows only the actions for that tab and one search', async (tab, shown, hidden) => {
      mockQuery = { tab }
      const wrapper = mountView()
      await wrapper.vm.$nextTick()

      for (const id of shown) expect(wrapper.find(`[data-testid="${id}"]`).exists(), id).toBe(true)
      for (const id of hidden) expect(wrapper.find(`[data-testid="${id}"]`).exists(), id).toBe(false)
      expect(wrapper.findAll('input[type="search"]')).toHaveLength(tab === 'approvals' ? 0 : 1)
    })

    it('a past ?as_of= shows the funds as they stood then, without disbursement actions', async () => {
      mockQuery = { as_of: '2026-09-30' }
      const wrapper = mountView()
      await wrapper.vm.$nextTick()

      expect(wrapper.find('[data-testid="funds-tab"]').attributes('data-as-of')).toBe('2026-09-30')
      expect(wrapper.find('[data-testid="prepare-wave-btn"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="new-disbursement-btn"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="funds-search"]').exists()).toBe(true)
    })

    it('ignores an as-of day that is not in the past', async () => {
      mockQuery = { as_of: '2999-01-01' }
      const wrapper = mountView()
      await wrapper.vm.$nextTick()

      expect(wrapper.find('[data-testid="funds-tab"]').attributes('data-as-of')).toBe('')
      expect(wrapper.find('[data-testid="new-disbursement-btn"]').exists()).toBe(true)
    })

    it('keeps the chosen as-of day in the URL', async () => {
      mockQuery = {}
      const wrapper = mountView()
      await wrapper.vm.$nextTick()

      await wrapper.find('[data-testid="funds-tab"]').trigger('click')
      expect(mockReplace).toHaveBeenLastCalledWith({ query: { as_of: '2026-09-30' } })
      expect(wrapper.find('[data-testid="new-disbursement-btn"]').exists()).toBe(false)
    })

    it('Batches lists the batches, with their count on the tab', async () => {
      mockBatchList.mockResolvedValueOnce([{ id: 'b1' }, { id: 'b2' }])
      const wrapper = mountView()
      await flushPromises()

      const batchesTab = wrapper.find('[data-testid="payment-center-tab-batches"]')
      expect(batchesTab.attributes('disabled')).toBeUndefined()
      expect(batchesTab.text()).toContain('2')

      await batchesTab.trigger('click')
      await wrapper.vm.$nextTick()
      expect(wrapper.find('[data-testid="batches-tab"]').exists()).toBe(true)
      expect(mockReplace).toHaveBeenLastCalledWith({ query: { tab: 'batches' } })
    })

    it('prepares a batch for the owners selected on Funds, or for every ready owner from the toolbar', async () => {
      mockQuery = {}
      const wrapper = mountView()
      await wrapper.vm.$nextTick()

      await wrapper.find('[data-testid="stub-prepare-batch"]').trigger('click')
      expect(wrapper.find('[data-testid="batch-plan-drawer"]').attributes('data-owners')).toBe('kone')

      const fromToolbar = mountView()
      await fromToolbar.vm.$nextTick()
      await fromToolbar.find('[data-testid="prepare-wave-btn"]').trigger('click')
      expect(fromToolbar.find('[data-testid="batch-plan-drawer"]').attributes('data-owners')).toBe('all-ready')
    })

    it('shows the tab-empty-state when disbursements exist but none match the active tab', async () => {
      mockItems = [makeDisbursement('d-paid-only', { status: 'confirmed', payeeType: 'owner' })]
      const wrapper = mountView()
      await wrapper.vm.$nextTick()

      expect(wrapper.find('[data-testid="empty-state"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="tab-empty-state"]').exists()).toBe(true)
    })
  })
})
