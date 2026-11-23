import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import type { ControlCenterResponse } from '@/types/controlCenter'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import enControlCenter from '@/locales/enhanced/en/controlCenter.json'
import commonEn from '@/locales/enhanced/en/common.json'
import errorsEn from '@/locales/enhanced/en/errors.json'

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: { en: { controlCenter: enControlCenter, common: commonEn, errors: errorsEn } },
})

const mockGetControlCenter = vi.fn()
const mockToggleCloseTask = vi.fn()

vi.mock('@/services/controlCenterService', () => ({
  controlCenterService: {
    getControlCenter: mockGetControlCenter,
    toggleCloseTask: mockToggleCloseTask,
  },
}))

const mockPush = vi.fn()
vi.mock('vue-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-router')>()
  return {
    ...actual,
    useRouter: () => ({ push: mockPush }),
  }
})

const { default: ControlCenterView } = await import('../ControlCenterView.vue')

// Mirrors the enriched contract from the task spec.
const SAMPLE_RESPONSE: ControlCenterResponse = {
  amount_to_pay: { amount: 1250000, count: 3, currency: 'XOF' },
  funds_in_transit: { amount: 500000, count: 2, currency: 'XOF' },
  reconciled_receipts: { amount: 37083000, count: 98, currency: 'XOF', rate_percent: 60.15 },
  expected_income: { amount: 61700000, currency: 'XOF' },
  receivables: {
    to_match: { amount: 35803000, count: 97, currency: 'XOF' },
    to_reconcile: 0,
    to_process: 4,
    awaiting_reconciliation: 2,
  },
  payables: {
    ready: { amount: 1250000, count: 3, currency: 'XOF' },
    blocked: { amount: 200000, count: 1, currency: 'XOF' },
    owners_ready: 2,
    suppliers_ready: 1,
    batches_awaiting_approval: 1,
  },
  cycle_stepper: [
    { key: 'invoices_issued', label: 'Invoices issued', done: true, count: 0 },
    { key: 'receipts_received', label: 'Receipts received', done: true, count: 0 },
    { key: 'funds_cleared', label: 'Funds cleared', done: false, count: 2 },
    { key: 'receipts_matched', label: 'Receipts matched', done: false, count: 97 },
    { key: 'payables_prepared', label: 'Payables prepared', done: true, count: 0 },
    { key: 'payables_paid', label: 'Payables cleared', done: false, count: 1 },
  ],
  exceptions: [
    {
      type: 'collections_to_match',
      description: '97 payments received but not yet matched to an invoice',
      amount: { amount: 35803000, currency: 'XOF' },
      responsible: 'Collections team',
      sla: '2 days',
      action: 'match',
      link_target: 'collections?tab=exceptions',
    },
    {
      type: 'disbursements_blocked',
      description: '1 owner payout blocked on a missing bank reference',
      amount: { amount: 200000, currency: 'XOF' },
      responsible: 'Finance manager',
      sla: 'Overdue',
      action: 'resolve',
      link_target: 'financial/payment-center?tab=blocked',
    },
  ],
  exceptions_count: 98,
  upcoming_deadlines: [
    { key: 'rent_notices', label: 'October rent notices due', due_date: '2026-10-31', kind: 'invoice' },
    { key: 'owner_payout', label: 'Owner payout batch due', due_date: '2026-11-03', kind: 'payment' },
  ],
  statements: { owner_verified: 10, owner_to_correct: 1, owner_errors: 0, renter_total: 25, renter_delivered: 23, renter_errors: 2 },
  month_end_close: {
    enabled: true,
    period_month: '2026-10',
    percent_complete: 40,
    tasks: [
      { key: 'invoices_issued', label_key: 'control_center.close.invoices_issued', done: true, auto: true, done_by: 'system', done_at: '2026-10-05T00:00:00Z' },
      { key: 'statements_sent', label_key: 'control_center.close.statements_sent', done: false, auto: false },
    ],
  },
  is_current_month: true,
  last_updated: '2026-10-17T12:00:00Z',
}

const ZERO_RESPONSE: ControlCenterResponse = {
  amount_to_pay: { amount: 0, count: 0, currency: 'XOF' },
  funds_in_transit: { amount: 0, count: 0, currency: 'XOF' },
  reconciled_receipts: { amount: 0, count: 0, currency: 'XOF', rate_percent: 0 },
  expected_income: { amount: 0, currency: 'XOF' },
  receivables: { to_match: { amount: 0, count: 0, currency: 'XOF' }, to_reconcile: 0, to_process: 0, awaiting_reconciliation: 0 },
  payables: { ready: { amount: 0, count: 0, currency: 'XOF' }, blocked: { amount: 0, count: 0, currency: 'XOF' }, owners_ready: 0, suppliers_ready: 0, batches_awaiting_approval: 0 },
  cycle_stepper: [
    { key: 'invoices_issued', label: 'Invoices issued', done: true, count: 0 },
    { key: 'receipts_received', label: 'Receipts received', done: true, count: 0 },
    { key: 'funds_cleared', label: 'Funds cleared', done: true, count: 0 },
    { key: 'receipts_matched', label: 'Receipts matched', done: true, count: 0 },
    { key: 'payables_prepared', label: 'Payables prepared', done: true, count: 0 },
    { key: 'payables_paid', label: 'Payables cleared', done: true, count: 0 },
  ],
  exceptions: [],
  exceptions_count: 0,
  upcoming_deadlines: [],
  statements: { owner_verified: 0, owner_to_correct: 0, owner_errors: 0, renter_total: 0, renter_delivered: 0, renter_errors: 0 },
  month_end_close: { enabled: true, period_month: '2026-10', percent_complete: 100, tasks: [] },
  is_current_month: true,
  last_updated: '2026-10-17T12:00:00Z',
}

const PermissionGuardStub = { template: '<div><slot /></div>' }
const IconStub = { template: '<span />' }

function mountView() {
  return mount(ControlCenterView, {
    global: {
      plugins: [i18n],
      stubs: {
        PermissionGuard: PermissionGuardStub,
        ExclamationTriangleIcon: IconStub,
        CheckCircleIcon: IconStub,
        ShieldCheckIcon: IconStub,
        CalendarIcon: IconStub,
        ChevronDownIcon: IconStub,
        InformationCircleIcon: IconStub,
        LockClosedIcon: IconStub,
        ClockIcon: IconStub,
        ArrowRightIcon: IconStub,
      },
    },
  })
}

describe('ControlCenterView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('loads the cockpit on mount with no params (current month)', async () => {
    mockGetControlCenter.mockResolvedValue(SAMPLE_RESPONSE)
    mountView()
    await flushPromises()

    expect(mockGetControlCenter).toHaveBeenCalledTimes(1)
    expect(mockGetControlCenter).toHaveBeenCalledWith()
  })

  it('renders the KPI cards with amounts, counts and the rate as "X% of expected"', async () => {
    mockGetControlCenter.mockResolvedValue(SAMPLE_RESPONSE)
    const wrapper = mountView()
    await flushPromises()

    const text = wrapper.text()
    expect(text).toContain(enControlCenter.kpis.expectedIncome)
    expect(text).toContain(enControlCenter.kpis.reconciledReceipts)
    expect(text).toContain(enControlCenter.kpis.fundsInTransit)
    expect(text).toContain(enControlCenter.kpis.amountToPay)

    expect(text).toContain(formatMoney(fromMinorUnits(61700000, 'XOF'), 'XOF'))
    expect(text).toContain(formatMoney(fromMinorUnits(37083000, 'XOF'), 'XOF'))
    expect(text).toContain('60.15')
    expect(text).toContain(enControlCenter.kpis.rate.replace('{rate}', '60.15'))
  })

  it('renders the 6-step cycle stepper with done/current/attention states', async () => {
    mockGetControlCenter.mockResolvedValue(SAMPLE_RESPONSE)
    const wrapper = mountView()
    await flushPromises()

    const steps = wrapper.findAll('[data-testid="cycle-step"]')
    expect(steps).toHaveLength(6)

    const invoicesStep = steps.find((s) => s.attributes('data-step-key') === 'invoices_issued')
    expect(invoicesStep!.attributes('data-step-state')).toBe('done')

    // First not-done step -> "current"
    const fundsClearedStep = steps.find((s) => s.attributes('data-step-key') === 'funds_cleared')
    expect(fundsClearedStep!.attributes('data-step-state')).toBe('current')

    // Not-done steps AFTER the first not-done one -> "attention"
    const receiptsMatchedStep = steps.find((s) => s.attributes('data-step-key') === 'receipts_matched')
    expect(receiptsMatchedStep!.attributes('data-step-state')).toBe('attention')
    const payablesPaidStep = steps.find((s) => s.attributes('data-step-key') === 'payables_paid')
    expect(payablesPaidStep!.attributes('data-step-state')).toBe('attention')
  })

  it('renders the receivables panel sub-counts and routes "Open Receivables" to Collections', async () => {
    mockGetControlCenter.mockResolvedValue(SAMPLE_RESPONSE)
    const wrapper = mountView()
    await flushPromises()

    const panel = wrapper.find('[data-testid="receivables-panel"]')
    expect(panel.text()).toContain('4') // to_process
    expect(panel.text()).toContain('2') // awaiting_reconciliation

    await wrapper.find('[data-testid="open-receivables-btn"]').trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'collections', query: { tab: 'reconciliation' } })
  })

  it('renders the payables panel sub-counts and routes "Open Payment Center" to Payment Center', async () => {
    mockGetControlCenter.mockResolvedValue(SAMPLE_RESPONSE)
    const wrapper = mountView()
    await flushPromises()

    const panel = wrapper.find('[data-testid="payables-panel"]')
    expect(panel.text()).toContain('2') // owners_ready
    expect(panel.text()).toContain('1') // suppliers_ready / batches_awaiting_approval

    await wrapper.find('[data-testid="open-payment-center-btn"]').trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'payment-center', query: { tab: 'payables' } })
  })

  it('renders the tenant statements panel and routes to the statements workspace', async () => {
    mockGetControlCenter.mockResolvedValue(SAMPLE_RESPONSE)
    const wrapper = mountView()
    await flushPromises()

    const panel = wrapper.find('[data-testid="statements-panel"]')
    expect(panel.text()).toContain('10') // owner_verified
    expect(panel.text()).toContain('25') // renter_total

    await wrapper.find('[data-testid="open-statements-btn"]').trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'statements-workspace', query: {} })
  })

  it('renders the priority exceptions table with action buttons that navigate to link_target', async () => {
    mockGetControlCenter.mockResolvedValue(SAMPLE_RESPONSE)
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.find('[data-testid="exceptions-empty"]').exists()).toBe(false)
    const rows = wrapper.findAll('[data-testid="exceptions-row"]')
    expect(rows).toHaveLength(2)

    const matchRow = rows.find((r) => r.attributes('data-exception-type') === 'collections_to_match')!
    expect(matchRow.text()).toContain(enControlCenter.exceptions.types.collections_to_match)
    expect(matchRow.text()).toContain('97 payments received but not yet matched to an invoice')
    expect(matchRow.text()).toContain('Collections team')
    expect(matchRow.text()).toContain('2 days')
    expect(matchRow.text()).toContain(enControlCenter.exceptions.actions.match)

    await matchRow.find('[data-testid="exception-action-btn"]').trigger('click')
    expect(mockPush).toHaveBeenCalledWith('/collections?tab=exceptions')

    const blockedRow = rows.find((r) => r.attributes('data-exception-type') === 'disbursements_blocked')!
    await blockedRow.find('[data-testid="exception-action-btn"]').trigger('click')
    expect(mockPush).toHaveBeenCalledWith('/financial/payment-center?tab=blocked')

    expect(wrapper.text()).toContain(enControlCenter.exceptions.count.replace('{count}', '98'))
  })

  it('renders the empty state when there are no exceptions', async () => {
    mockGetControlCenter.mockResolvedValue(ZERO_RESPONSE)
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.find('[data-testid="exceptions-list"]').exists()).toBe(false)
    const empty = wrapper.find('[data-testid="exceptions-empty"]')
    expect(empty.exists()).toBe(true)
    expect(empty.text()).toContain(enControlCenter.exceptions.empty)
  })

  it('renders upcoming deadlines, or the empty state when there are none', async () => {
    mockGetControlCenter.mockResolvedValue(SAMPLE_RESPONSE)
    const wrapper = mountView()
    await flushPromises()

    const items = wrapper.findAll('[data-testid="deadline-item"]')
    expect(items).toHaveLength(2)
    expect(items[0].text()).toContain('October rent notices due')
    expect(items[0].text()).toContain(enControlCenter.deadlines.kinds.invoice)

    mockGetControlCenter.mockResolvedValue(ZERO_RESPONSE)
    const wrapper2 = mountView()
    await flushPromises()
    expect(wrapper2.find('[data-testid="deadlines-empty"]').exists()).toBe(true)
  })

  it('renders the month-end checklist: a manual task toggle calls the service + refetches, an auto task is read-only', async () => {
    mockGetControlCenter.mockResolvedValueOnce(SAMPLE_RESPONSE)
    mockToggleCloseTask.mockResolvedValueOnce(undefined)
    const refetched = { ...SAMPLE_RESPONSE, month_end_close: { ...SAMPLE_RESPONSE.month_end_close, percent_complete: 60 } }
    mockGetControlCenter.mockResolvedValueOnce(refetched)

    const wrapper = mountView()
    await flushPromises()

    const tasks = wrapper.findAll('[data-testid="close-task"]')
    expect(tasks).toHaveLength(2)

    const autoTask = tasks.find((task) => task.attributes('data-task-key') === 'invoices_issued')!
    expect(autoTask.attributes('data-task-auto')).toBe('true')
    const autoCheckbox = autoTask.find('input[type="checkbox"]')
    expect((autoCheckbox.element as HTMLInputElement).disabled).toBe(true)
    await autoCheckbox.trigger('change')
    expect(mockToggleCloseTask).not.toHaveBeenCalled()

    const manualTask = tasks.find((task) => task.attributes('data-task-key') === 'statements_sent')!
    expect(manualTask.attributes('data-task-auto')).toBe('false')
    const manualCheckbox = manualTask.find('input[type="checkbox"]')
    expect((manualCheckbox.element as HTMLInputElement).disabled).toBe(false)

    await manualCheckbox.trigger('change')
    expect(mockToggleCloseTask).toHaveBeenCalledWith('statements_sent', true)
    await flushPromises()

    expect(mockGetControlCenter).toHaveBeenCalledTimes(2) // initial load + refetch after toggle
    expect(wrapper.text()).toContain('60%')
  })

  it('surfaces the blocking-exceptions note next to the close ring', async () => {
    mockGetControlCenter.mockResolvedValue(SAMPLE_RESPONSE)
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.find('[data-testid="blocking-exceptions-note"]').text()).toContain(
      enControlCenter.monthEndClose.blockingExceptions.replace('{count}', '98')
    )
  })

  it('refetches with ?month= when the month selector changes, and shows the past-month caveat', async () => {
    mockGetControlCenter.mockResolvedValueOnce(SAMPLE_RESPONSE)
    mockGetControlCenter.mockResolvedValueOnce({ ...SAMPLE_RESPONSE, is_current_month: false })

    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.find('[data-testid="past-month-caveat"]').exists()).toBe(false)

    await wrapper.find('[data-testid="month-selector-button"]').trigger('click')
    const menu = wrapper.find('[data-testid="month-selector-menu"]')
    expect(menu.exists()).toBe(true)

    const options = wrapper.findAll('[data-testid^="month-option-"]')
    expect(options.length).toBe(12)
    // Pick the second option (a past month, not the current one).
    await options[1].trigger('click')
    await flushPromises()

    expect(mockGetControlCenter).toHaveBeenCalledTimes(2)
    const secondCallArgs = mockGetControlCenter.mock.calls[1]
    expect(secondCallArgs).toHaveLength(1)
    expect(typeof secondCallArgs[0]).toBe('string')

    expect(wrapper.find('[data-testid="past-month-caveat"]').exists()).toBe(true)
  })

  it('renders a zero-data cockpit cleanly: no error state, all KPI cards and empty states present', async () => {
    mockGetControlCenter.mockResolvedValue(ZERO_RESPONSE)
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.text()).not.toContain(enControlCenter.loadFailed)
    expect(wrapper.text()).toContain(enControlCenter.kpis.expectedIncome)
    expect(wrapper.findAll('[data-testid="cycle-step"]')).toHaveLength(6)
    expect(wrapper.find('[data-testid="exceptions-empty"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="deadlines-empty"]').exists()).toBe(true)
  })

  it('shows the error state and retries on click', async () => {
    mockGetControlCenter.mockRejectedValueOnce(new Error('network down'))
    mockGetControlCenter.mockResolvedValueOnce(SAMPLE_RESPONSE)
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.text()).toContain('network down')

    await wrapper.find('[data-testid="retry-button"]').trigger('click')
    await flushPromises()

    expect(mockGetControlCenter).toHaveBeenCalledTimes(2)
    expect(wrapper.text()).toContain(enControlCenter.kpis.expectedIncome)
  })
})
