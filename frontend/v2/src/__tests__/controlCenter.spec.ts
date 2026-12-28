import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import {
  blockingCount,
  kindLabel,
  linkRoute,
  slaText,
  stepStates,
} from '../features/control-center/display'
import type { ControlCenter } from '../features/control-center/types'
import { currentMonth, shiftMonth } from '../features/statements/display'
import { applyBrand } from '../lib/brand'
import { i18n } from '../i18n'
import { authResponse, fail, mockApi, mountAt, ok, router, setBrowserLanguages } from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
  Element.prototype.scrollIntoView ??= () => {}
})
afterEach(() => {
  applyBrand(null)
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const PAGE = '/en/agency/finance'
const THIS_MONTH = currentMonth()
const LAST_MONTH = shiftMonth(THIS_MONTH, -1)
const xof = (amount: number, count = 0) => ({ amount, count, currency: 'XOF' })

const COCKPIT: ControlCenter = {
  expected_income: { amount: 2_680_000, currency: 'XOF' },
  reconciled_receipts: { ...xof(1_412_500, 3), rate_percent: 52.7 },
  funds_in_transit: xof(190_000, 1),
  amount_to_pay: xof(1_725_000, 2),
  receivables: {
    to_match: xof(165_000, 1),
    to_reconcile: 0,
    to_process: 1,
    awaiting_reconciliation: 2,
  },
  payables: {
    ready: xof(1_725_000, 2),
    blocked: xof(320_000, 1),
    owners_ready: 2,
    suppliers_ready: 1,
    batches_awaiting_approval: 1,
  },
  cycle_stepper: [
    { key: 'invoices_issued', label: 'Invoices issued', done: true, count: 3 },
    { key: 'receipts_received', label: 'Receipts received', done: true, count: 0 },
    { key: 'funds_cleared', label: 'Funds cleared (no transit)', done: false, count: 1 },
    { key: 'receipts_matched', label: 'Receipts matched', done: false, count: 1 },
    { key: 'payables_prepared', label: 'Payables prepared', done: false, count: 2 },
    { key: 'payables_paid', label: 'Payables cleared (no blocked)', done: true, count: 0 },
  ],
  exceptions: [
    {
      type: 'receipt',
      description: 'Payment awaiting matching',
      amount: { amount: 165_000, currency: 'XOF' },
      responsible: 'Aïcha Bamba',
      sla: '3 days overdue',
      action: 'match',
      link_target: 'collections?tab=exceptions',
    },
    {
      type: 'owner_payment',
      description: 'Owner payout blocked',
      amount: { amount: 320_000, currency: 'XOF' },
      responsible: 'Ivoire Habitat SARL',
      sla: 'Pending',
      action: 'resolve',
      link_target: 'payment-center?tab=blocked',
    },
    {
      type: 'audit',
      description: 'Exception requires review',
      amount: { amount: 0, currency: 'XOF' },
      responsible: '',
      sla: 'Pending',
      action: 'view',
      link_target: '',
    },
  ],
  exceptions_count: 4,
  upcoming_deadlines: [
    {
      key: 'sch-1',
      label: 'Génération des avis de janvier',
      due_date: '2026-12-30T09:00:00Z',
      kind: 'deadline',
    },
    {
      key: 'sch-2',
      label: 'Versements propriétaires',
      due_date: '2026-12-31T00:00:00Z',
      kind: 'recurring',
    },
  ],
  statements: {
    owner_verified: 2,
    owner_to_correct: 1,
    owner_errors: 0,
    renter_total: 3,
    renter_delivered: 1,
    renter_errors: 0,
  },
  month_end_close: {
    enabled: true,
    period_month: THIS_MONTH,
    percent_complete: 40,
    tasks: [
      {
        key: 'invoices_issued',
        label_key: 'control_center.close.invoices_issued',
        done: true,
        auto: true,
      },
      {
        key: 'receipts_reconciled',
        label_key: 'control_center.close.receipts_reconciled',
        done: false,
        auto: true,
      },
      {
        key: 'statements_sent',
        label_key: 'control_center.close.statements_sent',
        done: false,
        auto: false,
      },
      {
        key: 'payouts_prepared',
        label_key: 'control_center.close.payouts_prepared',
        done: true,
        auto: true,
      },
      {
        key: 'exceptions_cleared',
        label_key: 'control_center.close.exceptions_cleared',
        done: false,
        auto: true,
      },
    ],
  },
  is_current_month: true,
  last_updated: '2026-12-28T08:15:00Z',
}

function signedIn(extra: Parameters<typeof mockApi>[0] = {}, permissions = ['*:*']) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  const role = {
    name: 'Agency Administrator',
    slug: 'agency_admin',
    ui_profile: 'agency_dashboard',
    permissions: permissions.map((slug) => ({ slug })),
  }
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role: role })),
    'GET /reporting/control-center': (_b, _i, query) =>
      ok(query?.month ? { ...COCKPIT, is_current_month: false } : COCKPIT),
    ...extra,
  })
}

const settle = async () => {
  await new Promise((r) => setTimeout(r, 20))
  await flushPromises()
}
const node = <T extends HTMLElement = HTMLElement>(id: string) =>
  document.body.querySelector<T>(`[data-testid="${id}"]`)
const text = (id: string) => node(id)?.textContent?.replace(/\s+/g, ' ').trim() ?? ''
async function click(id: string) {
  const el = node(id)
  if (!el) throw new Error(`No ${id}`)
  el.click()
  await settle()
}
async function open(path = PAGE, ready = 'control-exception-0') {
  const mounted = await mountAt(path)
  await vi.waitFor(() => expect(node(ready)).not.toBeNull())
  await settle()
  return mounted
}
const href = (id: string) => node<HTMLAnchorElement>(id)?.getAttribute('href') ?? ''
const cockpitCalls = (calls: ReturnType<typeof mockApi>) =>
  calls.filter((c) => c.route === 'GET /reporting/control-center')

describe('Control center', () => {
  it('shows the four figures, the cycle, the queues, the close, the exceptions and the deadlines', async () => {
    const calls = signedIn()
    await open()
    // This month: no month is asked for, as the old page.
    expect(cockpitCalls(calls)[0]!.query).toEqual({})

    expect(text('control-kpi-expected_income')).toMatch(/2,680,000/)
    expect(text('control-kpi-reconciled_receipts')).toMatch(/1,412,500/)
    expect(text('control-kpi-reconciled_receipts-hint')).toBe('53% of expected income')
    expect(text('control-kpi-funds_in_transit-hint')).toBe('1 payment')
    expect(text('control-kpi-amount_to_pay-hint')).toBe('2 beneficiaries')

    expect(node('control-step-invoices_issued')?.dataset.state).toBe('done')
    expect(node('control-step-funds_cleared')?.dataset.state).toBe('current')
    expect(text('control-step-funds_cleared')).toContain('In progress · 1 waiting')
    expect(node('control-step-payables_prepared')?.dataset.state).toBe('attention')
    expect(text('control-step-payables_prepared')).toContain('Needs a look · 2 waiting')

    expect(text('control-receivables-to-match')).toMatch(/165,000 \(1\)/)
    expect(text('control-payables-blocked')).toMatch(/320,000 \(1\)/)
    expect(text('control-statements-to-correct')).toContain('1')

    expect(text('control-close-percent')).toBe('40%')
    expect(text('control-close-blocking')).toBe('4 items to resolve before the close')

    expect(text('control-exceptions-count')).toBe('4 exceptions')
    expect(text('control-exception-0')).toContain('Payment awaiting matching')
    expect(text('control-exception-0')).toContain('Aïcha Bamba')
    expect(text('control-exception-0')).toContain('3 days overdue')
    expect(text('control-exception-1')).toContain('Owner payout blocked')
    // A type the page does not know keeps the backend's words.
    expect(text('control-exception-2')).toContain('Exception requires review')

    expect(text('control-deadline-sch-1')).toContain('Génération des avis de janvier')
    expect(text('control-deadline-sch-1')).toContain('Deadline')
    expect(text('control-deadline-sch-2')).toContain('Recurring')
    expect(text('control-updated')).toMatch(/Updated Dec 28, 2026/)
  })

  it('links each figure to where it is handled', async () => {
    signedIn()
    await open()
    const kpiLink = (id: string) =>
      node(`control-kpi-${id}`)?.querySelector('a')?.getAttribute('href') ?? ''
    expect(kpiLink('expected_income')).toBe('/en/agency/finance/invoices')
    expect(kpiLink('reconciled_receipts')).toBe('/en/agency/finance/collections?tab=reconciliation')
    expect(kpiLink('funds_in_transit')).toBe('/en/agency/finance/collections?tab=follow_up')
    expect(kpiLink('amount_to_pay')).toBe('/en/agency/finance/payouts?tab=payables')

    expect(href('control-receivables-to-match')).toBe('/en/agency/finance/collections?tab=partial')
    expect(href('control-payables-owners')).toBe('/en/agency/finance/payouts')
    expect(href('control-payables-blocked')).toBe('/en/agency/finance/payouts?tab=approvals')
    expect(href('control-statements-renters')).toBe('/en/agency/finance/statements?tab=renter')

    // The backend's old-app links land on the v2 pages; the Payment center reads the old tab name.
    expect(href('control-exception-0-action')).toBe('/en/agency/finance/collections?tab=exceptions')
    expect(text('control-exception-0-action')).toBe('Match')
    expect(href('control-exception-1-action')).toBe('/en/agency/finance/payouts?tab=blocked')
    expect(node('control-exception-2-action')).toBeNull()
  })

  it('shows a figure without a link to a page the user cannot open', async () => {
    signedIn({}, ['financial:view'])
    await open()
    expect(node('control-kpi-funds_in_transit')?.querySelector('a')).toBeNull()
    expect(node('control-receivables-to-match')?.tagName).toBe('DIV')
    expect(node('control-receivables-open')).toBeNull()
    expect(text('control-kpi-funds_in_transit')).toMatch(/190,000/)
  })

  it('reads another month, says which figures are today, and keeps the close read only', async () => {
    const calls = signedIn()
    await open()
    await click('control-month-previous')
    await vi.waitFor(() => expect(node('control-past-month')).not.toBeNull())
    expect(cockpitCalls(calls).pop()!.query).toEqual({ month: LAST_MONTH })
    expect(router.currentRoute.value.query.month).toBe(LAST_MONTH)
    expect(text('control-past-month')).toContain('are as of today, not that month')
    expect(node<HTMLButtonElement>('control-task-statements_sent-toggle')?.disabled).toBe(true)
    expect(href('control-statements-verified')).toBe(
      `/en/agency/finance/statements?month=${LAST_MONTH}`,
    )
  })

  it('ticks a task done by hand, and never an automatic one', async () => {
    const calls = signedIn({
      'PATCH /reporting/control-center/close': ok({
        ...COCKPIT.month_end_close,
        percent_complete: 60,
      }),
    })
    await open()
    expect(node<HTMLButtonElement>('control-task-receipts_reconciled-toggle')?.disabled).toBe(true)
    await click('control-task-statements_sent-toggle')
    await vi.waitFor(() =>
      expect(calls.filter((c) => c.route === 'PATCH /reporting/control-center/close')).toHaveLength(
        1,
      ),
    )
    expect(calls.find((c) => c.route === 'PATCH /reporting/control-center/close')!.body).toEqual({
      task_key: 'statements_sent',
      done: true,
    })
    await vi.waitFor(() =>
      expect(document.body.querySelector('[data-sonner-toaster]')?.textContent).toContain(
        '“Statements sent” is done.',
      ),
    )
    // The page is read again for the new state.
    await vi.waitFor(() => expect(cockpitCalls(calls).length).toBeGreaterThan(1))
  })

  it('says when a task cannot be ticked', async () => {
    signedIn({
      'PATCH /reporting/control-center/close': fail(
        400,
        'cannot toggle an auto-derived close task',
      ),
    })
    await open()
    await click('control-task-statements_sent-toggle')
    await vi.waitFor(() =>
      expect(document.body.querySelector('[data-sonner-toaster]')?.textContent).toContain(
        'The task could not be updated.',
      ),
    )
  })

  it('hides the close when the agency turned it off', async () => {
    signedIn({
      'GET /reporting/control-center': ok({
        ...COCKPIT,
        month_end_close: {
          enabled: false,
          period_month: THIS_MONTH,
          percent_complete: 0,
          tasks: null,
        },
      }),
    })
    await open()
    expect(node('control-close')).toBeNull()
    expect(node('control-statements')).not.toBeNull()
  })

  it('shows calm cards when nothing waits, and an empty answer does not break', async () => {
    signedIn({
      'GET /reporting/control-center': ok({
        cycle_stepper: null,
        exceptions: null,
        upcoming_deadlines: null,
      }),
    })
    await open(PAGE, 'control-exceptions-empty')
    expect(text('control-exceptions-empty')).toContain('No exception: everything is in order')
    expect(text('control-deadlines-empty')).toBe('No deadline this month.')
    expect(text('control-kpi-funds_in_transit-hint')).toBe('No payment')
    expect(text('control-close')).toContain('No close task for this month yet.')
  })

  it('says when it cannot load, and tries again', async () => {
    let answer = fail(500, 'boom')
    const calls = signedIn({ 'GET /reporting/control-center': () => answer })
    await open(PAGE, 'control-error')
    expect(text('control-error')).toContain('The control center could not be loaded.')
    answer = ok(COCKPIT)
    await click('control-retry')
    await vi.waitFor(() => expect(node('control-exception-0')).not.toBeNull())
    expect(cockpitCalls(calls).length).toBeGreaterThanOrEqual(2)
  })

  it('offers no retry to a user without access', async () => {
    signedIn({ 'GET /reporting/control-center': fail(403, 'financial:view permission required') })
    await open(PAGE, 'control-error')
    expect(text('control-error')).toContain('You do not have access to the control center.')
    expect(node('control-retry')).toBeNull()
  })

  it('speaks French', async () => {
    setBrowserLanguages(['fr-FR'])
    signedIn()
    await open('/fr/agency/finance')
    expect(text('control-center-view')).toContain('Centre de contrôle')
    expect(text('control-exception-0')).toContain('Paiement en attente de rapprochement')
    expect(text('control-exception-0')).toContain('3 jours de retard')
    expect(text('control-close-blocking')).toBe('4 éléments à résoudre avant la clôture')
  })
})

describe('Control center rules', () => {
  beforeEach(() => {
    ;(i18n.global.locale as unknown as { value: string }).value = 'en'
  })
  const { t, te } = i18n.global as unknown as {
    t: (key: string, named?: Record<string, unknown>, plural?: number) => string
    te: (key: string) => boolean
  }

  it('marks the first open step in progress and later open ones for a look', () => {
    expect(stepStates(COCKPIT.cycle_stepper).map((s) => s.state)).toEqual([
      'done',
      'done',
      'current',
      'attention',
      'attention',
      'done',
    ])
  })

  it('turns the backend links into v2 pages', () => {
    expect(linkRoute('collections?tab=exceptions')).toEqual({
      name: 'agency.collections',
      query: { tab: 'exceptions' },
    })
    expect(linkRoute('/payment-center?tab=blocked')).toEqual({
      name: 'agency.payouts',
      query: { tab: 'blocked' },
    })
    expect(linkRoute('')).toBeNull()
    expect(linkRoute('somewhere-else')).toBeNull()
  })

  it('reads the age in the reader language, and keeps anything else', () => {
    expect(slaText(t, 'Pending')).toBe('Pending')
    expect(slaText(t, '1 day overdue')).toBe('1 day overdue')
    expect(slaText(t, '12 days overdue')).toBe('12 days overdue')
    expect(slaText(t, 'SLA breached')).toBe('SLA breached')
  })

  it('names a deadline from the calendar, then the schedule, else as sent', () => {
    expect(kindLabel(t, te, 'inspection')).toBe('Inspection')
    expect(kindLabel(t, te, 'one_time')).toBe('One time')
    expect(kindLabel(t, te, 'payout_run')).toBe('payout_run')
  })

  it('counts what blocks the close', () => {
    expect(blockingCount(2, [])).toBe(2)
    expect(
      blockingCount(0, [
        { auto: true, done: false },
        { auto: false, done: false },
        { auto: true, done: true },
      ]),
    ).toBe(1)
  })
})
