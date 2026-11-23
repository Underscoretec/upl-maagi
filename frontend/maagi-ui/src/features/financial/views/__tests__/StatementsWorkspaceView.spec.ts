import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import type { StatementsPage } from '@/types/statements'

const mockList = vi.fn()

vi.mock('@/services/statementsService', () => ({
  statementsService: { list: mockList },
}))

const RouterLinkStub = { template: '<a><slot /></a>', props: ['to'] }
const PermissionGuardStub = { template: '<div><slot /></div>' }
const IconStub = { template: '<span />' }

const { default: StatementsWorkspaceView } = await import('../StatementsWorkspaceView.vue')

const SAMPLE_STATEMENT = {
  id: 'lease-1',
  statement_number: '',
  party_type: 'renter' as const,
  party_id: 'renter-1',
  party_name: 'John Renter',
  status: 'issued',
  amount_due: 75000,
  currency: 'XOF',
  has_pdf: false,
}

function makePage(overrides: Partial<StatementsPage> = {}): StatementsPage {
  return { statements: [SAMPLE_STATEMENT], total_count: 1, ...overrides }
}

function mountView() {
  return mount(StatementsWorkspaceView, {
    global: {
      stubs: {
        PermissionGuard: PermissionGuardStub,
        RouterLink: RouterLinkStub,
        ExclamationTriangleIcon: IconStub,
        DocumentChartBarIcon: IconStub,
        EyeIcon: IconStub,
        MagnifyingGlassIcon: IconStub,
        XMarkIcon: IconStub,
      },
    },
  })
}

describe('StatementsWorkspaceView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.useFakeTimers()
    mockList.mockResolvedValue(makePage())
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('loads the first page with no search on mount', async () => {
    mountView()
    await flushPromises()

    expect(mockList).toHaveBeenCalledWith({
      party_type: undefined,
      search: undefined,
      limit: 25,
      offset: 0,
    })
  })

  it('debounces search input and refetches server-side with the search param, resetting to page 1', async () => {
    const wrapper = mountView()
    await flushPromises()
    mockList.mockClear()

    const input = wrapper.find('input[type="search"]')
    await input.setValue('Jane')

    // Not yet fired — debounce window hasn't elapsed.
    expect(mockList).not.toHaveBeenCalled()

    vi.advanceTimersByTime(250)
    await flushPromises()

    expect(mockList).toHaveBeenCalledWith({
      party_type: undefined,
      search: 'Jane',
      limit: 25,
      offset: 0,
    })
  })

  it('converts page -> offset using pageSize 25 and does not render a Status column', async () => {
    mockList.mockResolvedValue(
      makePage({
        statements: [
          {
            id: 'lease-1',
            statement_number: '',
            party_type: 'renter',
            party_id: 'renter-1',
            party_name: 'John Renter',
            status: 'issued',
            amount_due: 75000,
            currency: 'XOF',
            has_pdf: false,
          },
        ],
        total_count: 60,
      })
    )
    const wrapper = mountView()
    await flushPromises()

    // No "Status" header/column left in the table.
    const headers = wrapper.findAll('th').map((th) => th.text())
    expect(headers.some((h) => h.toLowerCase().includes('status'))).toBe(false)

    mockList.mockClear()
    mockList.mockResolvedValue(makePage({ statements: [], total_count: 60 }))

    // Page 3 -> offset (3-1)*25 = 50.
    const pageButtons = wrapper.findAll('button').filter((b) => b.text() === '3')
    expect(pageButtons.length).toBeGreaterThan(0)
    await pageButtons[0].trigger('click')
    await flushPromises()

    expect(mockList).toHaveBeenCalledWith({
      party_type: undefined,
      search: undefined,
      limit: 25,
      offset: 50,
    })
  })

  it('resets to page 1 when the party-type tab changes', async () => {
    mockList.mockResolvedValue(makePage({ total_count: 60 }))
    const wrapper = mountView()
    await flushPromises()

    const pageButtons = wrapper.findAll('button').filter((b) => b.text() === '2')
    await pageButtons[0].trigger('click')
    await flushPromises()
    mockList.mockClear()

    const renterTab = wrapper.findAll('[role="tab"]').find((t) => t.text().toLowerCase().includes('renter'))
    await renterTab!.trigger('click')
    await flushPromises()

    expect(mockList).toHaveBeenCalledWith(
      expect.objectContaining({ party_type: 'renter', offset: 0 })
    )
  })
})
