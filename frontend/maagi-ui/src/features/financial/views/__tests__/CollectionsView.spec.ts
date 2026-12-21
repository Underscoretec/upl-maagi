import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import type { CollectionsPage } from '@/types/collections'
import enCollections from '@/locales/enhanced/en/collections.json'
import commonEn from '@/locales/enhanced/en/common.json'

const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { collections: enCollections, common: commonEn } } })

const mockList = vi.fn()

vi.mock('@/services/collectionsService', () => ({
  collectionsService: { list: mockList },
}))

const PermissionGuardStub = { template: '<div><slot /></div>' }
const IconStub = { template: '<span />' }

const { default: CollectionsView } = await import('../CollectionsView.vue')

const SAMPLE_KPIS = {
  received_this_month: { amount: 100000, count: 2, currency: 'XOF' },
  in_transit: { amount: 50000, count: 1, currency: 'XOF' },
  to_be_matched: { amount: 25000, count: 1, currency: 'XOF' },
  reconciled: { amount: 75000, count: 3, currency: 'XOF' },
  ready_to_pay: { amount: 10000, count: 1, currency: 'XOF' },
}

const SAMPLE_ITEM = {
  id: 'pay-1',
  date: '2026-10-10',
  payer_name: 'Jane Renter',
  property_unit: 'Villa 12 / Unit A',
  channel: 'wave',
  reference: 'REF-001',
  amount: 150000,
  currency: 'XOF',
  allocated_amount: 100000,
  unallocated_amount: 50000,
  clearance_state: 'flagged',
}

function makePage(overrides: Partial<CollectionsPage> = {}): CollectionsPage {
  return { kpis: SAMPLE_KPIS, items: [SAMPLE_ITEM], total: 1, page: 1, page_size: 20, total_pages: 1, ...overrides }
}

function mountView() {
  return mount(CollectionsView, {
    global: {
      plugins: [i18n],
      stubs: {
        PermissionGuard: PermissionGuardStub,
        ExclamationTriangleIcon: IconStub,
        BanknotesIcon: IconStub,
        ClockIcon: IconStub,
        ChevronDownIcon: IconStub,
        MagnifyingGlassIcon: IconStub,
        XMarkIcon: IconStub,
      },
    },
  })
}

describe('CollectionsView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.useFakeTimers()
    mockList.mockResolvedValue(makePage())
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('loads the first page with the "all" tab and no filters on mount', async () => {
    mountView()
    await flushPromises()

    expect(mockList).toHaveBeenCalledWith({
      tab: 'all',
      search: undefined,
      channel: undefined,
      date_from: undefined,
      date_to: undefined,
      page: 1,
      page_size: 20,
    })
  })

  it('renders the KPI header cards from the response', async () => {
    const wrapper = mountView()
    await flushPromises()

    const text = wrapper.text()
    expect(text).toContain(enCollections.kpis.receivedThisMonth)
    expect(text).toContain(enCollections.kpis.inTransit)
    expect(text).toContain(enCollections.kpis.toBeMatched)
    expect(text).toContain(enCollections.kpis.reconciled)
    expect(text).toContain(enCollections.kpis.readyToPay)
  })

  it('debounces search input and refetches server-side with the search param, resetting to page 1', async () => {
    const wrapper = mountView()
    await flushPromises()
    mockList.mockClear()

    const input = wrapper.find('input[type="search"]')
    await input.setValue('Jane')

    expect(mockList).not.toHaveBeenCalled()

    vi.advanceTimersByTime(250)
    await flushPromises()

    expect(mockList).toHaveBeenCalledWith(
      expect.objectContaining({ search: 'Jane', page: 1 })
    )
  })

  it('switches tabs server-side and resets to page 1', async () => {
    mockList.mockResolvedValue(makePage({ total: 60, total_pages: 3 }))
    const wrapper = mountView()
    await flushPromises()
    mockList.mockClear()

    const tabs = wrapper.findAll('[role="tab"]')
    const reconciliationTab = tabs.find((t) => t.text().toLowerCase().includes('reconciliation'))
    await reconciliationTab!.trigger('click')
    await flushPromises()

    expect(mockList).toHaveBeenCalledWith(
      expect.objectContaining({ tab: 'reconciliation', page: 1 })
    )
  })

  it('renders an empty/coming-soon state for the Import history tab instead of a table', async () => {
    mockList.mockResolvedValue(makePage({ items: [] }))
    const wrapper = mountView()
    await flushPromises()
    mockList.mockClear()

    const tabs = wrapper.findAll('[role="tab"]')
    const importTab = tabs.find((t) => t.text().toLowerCase().includes('import'))
    await importTab!.trigger('click')
    await flushPromises()

    expect(mockList).toHaveBeenCalledWith(expect.objectContaining({ tab: 'import_history' }))
    expect(wrapper.find('table').exists()).toBe(false)
    expect(wrapper.text()).toContain(enCollections.importHistory.title)
  })

  it('renders a distinct clearance-state badge per row', async () => {
    const wrapper = mountView()
    await flushPromises()

    const badge = wrapper.findAll('span').find((s) => s.text() === enCollections.clearanceState.flagged)
    expect(badge).toBeTruthy()
    expect(badge!.classes().join(' ')).toContain('bg-red-100')
  })

  it('shows renter and property in one column, and opens the secondary details on a row click', async () => {
    mockList.mockResolvedValue(makePage())
    const wrapper = mountView()
    await flushPromises()

    const headers = wrapper.findAll('th').map(th => th.text())
    expect(headers).toContain('Renter')
    expect(headers.join(' ')).not.toMatch(/Payer|Property \/ Unit|Channel|Reference/)

    const row = wrapper.find('[data-testid="collection-row-pay-1"]')
    expect(row.text()).toContain('Jane Renter')
    expect(row.text()).toContain('Villa 12 / Unit A')
    expect(row.text()).toContain('unallocated')
    expect(wrapper.find('[data-testid="collection-details-pay-1"]').exists()).toBe(false)

    await row.trigger('click')
    const details = wrapper.find('[data-testid="collection-details-pay-1"]')
    expect(details.exists()).toBe(true)
    expect(details.text()).toContain('Wave')
    expect(details.text()).toContain('REF-001')
    expect(details.text()).toContain('Next step')

    await row.trigger('click')
    expect(wrapper.find('[data-testid="collection-details-pay-1"]').exists()).toBe(false)
  })

  it('paginates by page number, not offset', async () => {
    mockList.mockResolvedValue(makePage({ total: 60, total_pages: 3 }))
    const wrapper = mountView()
    await flushPromises()
    mockList.mockClear()
    mockList.mockResolvedValue(makePage({ items: [], total: 60, total_pages: 3 }))

    const pageButtons = wrapper.findAll('button').filter((b) => b.text() === '3')
    expect(pageButtons.length).toBeGreaterThan(0)
    await pageButtons[0].trigger('click')
    await flushPromises()

    expect(mockList).toHaveBeenCalledWith(expect.objectContaining({ page: 3, page_size: 20 }))
  })

  it('applies the channel filter server-side and resets to page 1', async () => {
    const wrapper = mountView()
    await flushPromises()
    mockList.mockClear()

    const select = wrapper.find('select')
    await select.setValue('wave')
    await select.trigger('change')
    await flushPromises()

    expect(mockList).toHaveBeenCalledWith(expect.objectContaining({ channel: 'wave', page: 1 }))
  })
})
