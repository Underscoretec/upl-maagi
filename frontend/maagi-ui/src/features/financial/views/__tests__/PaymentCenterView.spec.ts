/**
 * PaymentCenterView.spec.ts
 *
 * Covers:
 *  - Renders KPI strip with mocked store
 *  - Type/status chip filter updates store.filters + re-fetches
 *  - Empty state copy renders when items=[]
 *  - Pagination renders + clicking page 2 triggers setFilter({page:2}) + fetchList()
 *  - Sub-tab filter chips (F1 remap): client-side filter over store.items,
 *    no backend fetch; "Batches" tab is disabled (no data source yet)
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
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
    useRoute: () => ({ query: {} }),
    useRouter: () => ({ replace: vi.fn() }),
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
    pendingValidationCount: 0,
    pendingValidationTotal: 0,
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
        PrepareWaveDrawer: {
          template: '<div v-if="modelValue" data-testid="prepare-wave-drawer" />',
          props: ['modelValue'],
          emits: ['update:modelValue', 'created'],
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
    mockFetchList.mockReset().mockResolvedValue(undefined)
    mockFetchKPIs.mockReset().mockResolvedValue(undefined)
    mockSetFilter.mockReset()
  })

  it('calls fetchList and fetchKPIs on mount', async () => {
    mountView()
    await new Promise(resolve => setTimeout(resolve, 10))
    expect(mockFetchList).toHaveBeenCalledOnce()
    expect(mockFetchKPIs).toHaveBeenCalledOnce()
  })

  it('renders KPI strip when kpis has non-zero values', async () => {
    mockKpis = makeKPIs()
    const wrapper = mountView()
    await wrapper.vm.$nextTick()
    expect(wrapper.find('[data-testid="kpi-strip"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="kpi-pending-signature"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="kpi-pending-deposit"]').exists()).toBe(true)
  })

  it('renders KPI strip with zero-state styling when all counts are zero', async () => {
    // Updated 2026-05-24 polish: the strip is ALWAYS rendered so operators
    // see what's being tracked even when there's no backlog. Empty tiles use
    // muted styling (neutral border + dimmed count text) to read as "no
    // current backlog" rather than alarming red zeros.
    mockKpis = makeKPIs({
      pendingSignatureCount: 0, pendingSignatureTotal: 0,
      pendingDepositCount: 0, pendingDepositTotal: 0,
      pendingConfirmationCount: 0, pendingConfirmationTotal: 0,
      pendingValidationCount: 0, pendingValidationTotal: 0,
      dueWithin7dCount: 0, dueWithin7dTotal: 0,
    })
    const wrapper = mountView()
    await wrapper.vm.$nextTick()
    expect(wrapper.find('[data-testid="kpi-strip"]').exists()).toBe(true)
    // All five tiles still mount but with muted styling.
    expect(wrapper.find('[data-testid="kpi-pending-signature"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="kpi-pending-deposit"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="kpi-pending-confirmation"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="kpi-pending-validation"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="kpi-due-7d"]').exists()).toBe(true)
    // Muted styling = neutral border + opacity-70 on the tile.
    expect(wrapper.find('[data-testid="kpi-pending-signature"]').classes()).toContain('opacity-70')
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

  it('type filter chip click calls setFilter and fetchList', async () => {
    const wrapper = mountView()
    await wrapper.vm.$nextTick()

    // Click "owner" filter chip via data-testid
    await wrapper.find('[data-testid="type-chip-owner"]').trigger('click')
    await new Promise(resolve => setTimeout(resolve, 10))

    expect(mockSetFilter).toHaveBeenCalledWith(expect.objectContaining({ payeeType: 'owner', page: 1 }))
    expect(mockFetchList).toHaveBeenCalled()
  })

  it('status filter chip click calls setFilter and fetchList', async () => {
    const wrapper = mountView()
    await wrapper.vm.$nextTick()

    await wrapper.find('[data-testid="status-chip-draft"]').trigger('click')
    await new Promise(resolve => setTimeout(resolve, 10))

    expect(mockSetFilter).toHaveBeenCalledWith(expect.objectContaining({ status: 'draft', page: 1 }))
    expect(mockFetchList).toHaveBeenCalled()
  })

  it('clicking "all" status filter clears status filter', async () => {
    const wrapper = mountView()
    await wrapper.vm.$nextTick()

    await wrapper.find('[data-testid="status-chip-all"]').trigger('click')
    await new Promise(resolve => setTimeout(resolve, 10))

    expect(mockSetFilter).toHaveBeenCalledWith(expect.objectContaining({ status: undefined, page: 1 }))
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

  describe('sub-tabs', () => {
    beforeEach(() => {
      mockItems = [
        makeDisbursement('d-draft', { status: 'draft', payeeType: 'owner' }),
        makeDisbursement('d-pending', { status: 'pending_signature', payeeType: 'owner' }),
        makeDisbursement('d-deposited', { status: 'deposited', payeeType: 'vendor' }),
        makeDisbursement('d-confirmed', { status: 'confirmed', payeeType: 'vendor' }),
        makeDisbursement('d-validated', { status: 'validated', payeeType: 'owner' }),
        makeDisbursement('d-cancelled', { status: 'cancelled', payeeType: 'owner' }),
        makeDisbursement('d-failed', { status: 'failed', payeeType: 'vendor' }),
      ]
    })

    it('defaults to the Payables tab, showing not-yet-paid statuses only', async () => {
      const wrapper = mountView()
      await wrapper.vm.$nextTick()

      expect(wrapper.find('[data-testid="payment-center-tab-payables"]').attributes('aria-selected')).toBe('true')
      const rows = wrapper.findAll('[data-testid^="disbursement-row-"]')
      // draft, pending_signature, deposited, confirmed = 4 rows
      expect(rows).toHaveLength(4)
      expect(wrapper.find('[data-testid="disbursement-row-d-validated"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="disbursement-row-d-failed"]').exists()).toBe(false)
    })

    it('Owners tab filters to payeeType=owner without calling fetchList', async () => {
      const wrapper = mountView()
      await wrapper.vm.$nextTick()
      mockFetchList.mockClear()

      await wrapper.find('[data-testid="payment-center-tab-owners"]').trigger('click')
      await wrapper.vm.$nextTick()

      const rows = wrapper.findAll('[data-testid^="disbursement-row-"]')
      expect(rows).toHaveLength(4) // d-draft, d-pending, d-validated, d-cancelled -> owner ones
      expect(wrapper.find('[data-testid="disbursement-row-d-deposited"]').exists()).toBe(false)
      // Purely client-side — no new backend fetch.
      expect(mockFetchList).not.toHaveBeenCalled()
    })

    it('Vendors tab filters to payeeType=vendor', async () => {
      const wrapper = mountView()
      await wrapper.vm.$nextTick()

      await wrapper.find('[data-testid="payment-center-tab-vendors"]').trigger('click')
      await wrapper.vm.$nextTick()

      const rows = wrapper.findAll('[data-testid^="disbursement-row-"]')
      expect(rows).toHaveLength(3) // d-deposited, d-confirmed, d-failed
    })

    it('Approvals tab maps to status=pending_signature', async () => {
      const wrapper = mountView()
      await wrapper.vm.$nextTick()

      await wrapper.find('[data-testid="payment-center-tab-approvals"]').trigger('click')
      await wrapper.vm.$nextTick()

      const rows = wrapper.findAll('[data-testid^="disbursement-row-"]')
      expect(rows).toHaveLength(1)
      expect(wrapper.find('[data-testid="disbursement-row-d-pending"]').exists()).toBe(true)
    })

    it('Blocked tab maps to status=failed', async () => {
      const wrapper = mountView()
      await wrapper.vm.$nextTick()

      await wrapper.find('[data-testid="payment-center-tab-blocked"]').trigger('click')
      await wrapper.vm.$nextTick()

      const rows = wrapper.findAll('[data-testid^="disbursement-row-"]')
      expect(rows).toHaveLength(1)
      expect(wrapper.find('[data-testid="disbursement-row-d-failed"]').exists()).toBe(true)
    })

    it('History tab shows validated/confirmed/cancelled', async () => {
      const wrapper = mountView()
      await wrapper.vm.$nextTick()

      await wrapper.find('[data-testid="payment-center-tab-history"]').trigger('click')
      await wrapper.vm.$nextTick()

      const rows = wrapper.findAll('[data-testid^="disbursement-row-"]')
      expect(rows).toHaveLength(3) // validated, confirmed, cancelled
    })

    it('Batches tab is disabled and clicking it does not change the active tab', async () => {
      const wrapper = mountView()
      await wrapper.vm.$nextTick()

      const batchesTab = wrapper.find('[data-testid="payment-center-tab-batches"]')
      expect(batchesTab.attributes('disabled')).toBeDefined()

      await batchesTab.trigger('click')
      await wrapper.vm.$nextTick()

      // Still on Payables — the click on a disabled tab was a no-op.
      expect(wrapper.find('[data-testid="payment-center-tab-payables"]').attributes('aria-selected')).toBe('true')
    })

    it('shows the tab-empty-state when disbursements exist but none match the active tab', async () => {
      mockItems = [makeDisbursement('d-validated-only', { status: 'validated', payeeType: 'owner' })]
      const wrapper = mountView()
      await wrapper.vm.$nextTick()

      // Default Payables tab excludes validated -> no rows, but items exist.
      expect(wrapper.find('[data-testid="empty-state"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="tab-empty-state"]').exists()).toBe(true)
    })
  })
})
