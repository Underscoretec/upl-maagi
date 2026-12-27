import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { DOMWrapper, flushPromises, type VueWrapper } from '@vue/test-utils'

import DatePicker from '@/components/DatePicker.vue'
import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import {
  agingVariant,
  isOpenPromise,
  nextActionOf,
  priorityOf,
  promiseVariant,
  propertyLabel,
  share,
} from '../features/arrears/display'
import { promiseSchema, toPromisePayload } from '../features/arrears/schema'
import type { ArrearsCase, PaymentPromise } from '../features/arrears/types'
import { currentMonth, shiftMonth } from '../features/statements/display'
import { applyBrand } from '../lib/brand'
import { authResponse, fail, mockApi, mountAt, ok, setBrowserLanguages } from './helpers'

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

const PAGE = '/en/agency/finance/arrears'
const MONTH = currentMonth()
const LAST_MONTH = shiftMonth(MONTH, -1)
const TODAY = new Date().toISOString().slice(0, 10)
const LATER = new Date(Date.now() + 10 * 86_400_000).toISOString().slice(0, 10)

const KONE: ArrearsCase = {
  renter_id: 'renter-kone',
  renter_name: 'Aminata Koné',
  renter_salutation: 'mrs',
  property_title: 'Résidence Les Palmiers — B4',
  property_count: 2,
  outstanding_amount: 285000,
  currency: 'XOF',
  overdue_invoice_count: 2,
  oldest_due_date: '2026-10-05T00:00:00Z',
  days_overdue: 82,
  active_promise: {
    id: 'prom-1',
    promised_amount: 150000,
    currency: 'XOF',
    promised_date: '2027-01-10',
    status: 'pending',
  },
}
const TRAORE: ArrearsCase = {
  renter_id: 'renter-traore',
  renter_name: 'Moussa Traoré',
  renter_salutation: 'mr',
  property_title: 'Immeuble Plateau — 3A',
  property_count: 1,
  outstanding_amount: 120000,
  currency: 'XOF',
  overdue_invoice_count: 1,
  oldest_due_date: '2026-12-05T00:00:00Z',
  days_overdue: 21,
}
const SUMMARY = {
  total_outstanding: 405000,
  currency: 'XOF',
  tenants_concerned: 2,
  avg_outstanding: 202500,
  avg_days_overdue: 51,
  aging: { d1_7: 0, d8_30: 1, d31_60: 0, d60_plus: 1 },
}
const promise = (over: Partial<PaymentPromise>): PaymentPromise => ({
  id: 'prom-x',
  renter_id: 'renter-kone',
  promised_amount: 0,
  currency: 'XOF',
  promised_date: '2027-01-10',
  status: 'pending',
  outstanding_at_creation: 285000,
  channel: 'phone',
  notes: '',
  created_at: '2026-12-20T10:00:00Z',
  updated_at: '2026-12-20T10:00:00Z',
  created_by: 'user-1',
  ...over,
})
const PROMISES = [
  promise({
    id: 'prom-1',
    promised_amount: 150000,
    notes: 'Will pay after her salary on the 5th.',
  }),
  promise({
    id: 'prom-0',
    promised_amount: 100000,
    promised_date: '2026-11-30',
    status: 'broken',
    channel: 'in_person',
  }),
]

const pageOf = (cases: ArrearsCase[], over: Record<string, unknown> = {}) => ({
  summary: SUMMARY,
  cases,
  total: cases.length,
  page: 1,
  page_size: 20,
  month: MONTH,
  ...over,
})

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
    'GET /arrears': (_b, _i, query) =>
      ok(
        query?.search === 'nobody'
          ? pageOf([])
          : query?.search
            ? pageOf([KONE])
            : query?.month === LAST_MONTH
              ? pageOf([], {
                  summary: { ...SUMMARY, total_outstanding: 0, tenants_concerned: 0 },
                })
              : pageOf([KONE, TRAORE]),
      ),
    'GET /arrears/promises': () => ok({ promises: PROMISES, total: 2, page: 1, page_size: 50 }),
    ...extra,
  })
}

const settle = async () => {
  await new Promise((r) => setTimeout(r, 20))
  await flushPromises()
}
const body = () => new DOMWrapper(document.body)
const node = <T extends HTMLElement = HTMLElement>(id: string) =>
  document.body.querySelector<T>(`[data-testid="${id}"]`)
async function click(id: string) {
  const el = await vi.waitFor(() => {
    const found = node(id)
    if (!found) throw new Error(`No ${id}`)
    return found
  })
  el.click()
  await settle()
}
async function open(path = PAGE) {
  const mounted = await mountAt(path)
  await vi.waitFor(() => expect(node('arrears-row-renter-kone')).not.toBeNull())
  await settle()
  return mounted
}
const of = (calls: ReturnType<typeof mockApi>, route: string) =>
  calls.filter((c) => c.route === route)
const lastList = (calls: ReturnType<typeof mockApi>) => {
  const list = of(calls, 'GET /arrears')
  return list[list.length - 1]!
}
const text = (id: string) => node(id)?.textContent?.replace(/\s+/g, ' ').trim() ?? ''
const query = (w: VueWrapper) => w.vm.$router.currentRoute.value.query
const lastPicker = (w: VueWrapper) => {
  const pickers = w.findAllComponents(DatePicker)
  return pickers[pickers.length - 1]!
}

describe('Arrears', () => {
  it('shows the month’s figures, how late the renters are and who owes', async () => {
    const calls = signedIn()
    await open()

    expect(lastList(calls).query).toMatchObject({ month: MONTH, page: '1', page_size: '20' })
    expect(text('arrears-kpi-outstanding-value')).toContain('405,000')
    expect(text('arrears-kpi-renters-value')).toBe('2')
    expect(text('arrears-kpi-average-value')).toContain('202,500')
    expect(text('arrears-kpi-days-value')).toBe('51 days late')
    expect(text('arrears-aging-d8_30')).toContain('1 renter · 50%')
    expect(text('arrears-aging-d60_plus')).toContain('1 renter · 50%')
    expect(text('arrears-aging-d1_7')).toContain('0 renters · 0%')

    const kone = text('arrears-row-renter-kone')
    expect(kone).toContain('Mrs Aminata Koné')
    expect(kone).toContain('Résidence Les Palmiers — B4 +1')
    expect(kone).toContain('2 overdue invoices')
    expect(text('arrears-owed-renter-kone')).toContain('285,000')
    expect(text('arrears-late-renter-kone')).toBe('82 days late')
    expect(text('arrears-next-renter-kone')).toBe('Escalate')
    expect(node('arrears-priority-renter-kone')?.getAttribute('aria-label')).toBe('High priority')
    expect(text('arrears-promise-renter-kone')).toContain('Promised')
    expect(text('arrears-promise-renter-kone')).toContain('Jan 10, 2027')

    expect(text('arrears-renter-renter-traore')).toBe('Mr Moussa Traoré')
    expect(text('arrears-next-renter-traore')).toBe('Send a reminder')
    expect(node('arrears-priority-renter-traore')?.getAttribute('aria-label')).toBe('Low priority')
    expect(node('arrears-promise-renter-traore')).toBeNull()
  })

  it('reads the month from the address and says when nothing is owed', async () => {
    const calls = signedIn()
    await mountAt(`${PAGE}?month=${LAST_MONTH}`)
    await vi.waitFor(() => expect(node('arrears-empty')).not.toBeNull())
    expect(lastList(calls).query.month).toBe(LAST_MONTH)
    expect(text('arrears-empty')).toContain('No arrears')
    const label = new Intl.DateTimeFormat('en', {
      month: 'long',
      year: 'numeric',
      timeZone: 'UTC',
    }).format(new Date(`${LAST_MONTH}-01T00:00:00Z`))
    expect(text('arrears-empty')).toContain(`All rent due in ${label}`)
  })

  it('moves to the month before and back', async () => {
    const calls = signedIn()
    const { wrapper } = await open()
    await click('statements-month-previous')
    await vi.waitFor(() => expect(lastList(calls).query.month).toBe(LAST_MONTH))
    expect(query(wrapper).month).toBe(LAST_MONTH)
    await click('statements-month-next')
    // This month is still cached: it shows again without a new call.
    await vi.waitFor(() => expect(query(wrapper).month).toBeUndefined())
    await vi.waitFor(() => expect(node('arrears-row-renter-kone')).not.toBeNull())
  })

  it('goes back to the last page when the link asks for one past the end', async () => {
    const calls = signedIn({
      'GET /arrears': (_b, _i, q) =>
        ok(q?.page === '7' ? pageOf([], { total: 2, page: 7 }) : pageOf([KONE, TRAORE])),
    })
    const { wrapper } = await open(`${PAGE}?page=7`)
    expect(query(wrapper).page).toBeUndefined()
    expect(lastList(calls).query.page).toBe('1')
    expect(node('arrears-empty')).toBeNull()
  })

  it('searches, and clears a search that finds nobody', async () => {
    const calls = signedIn()
    const { wrapper } = await open()
    await wrapper.get('[data-testid="arrears-search"]').setValue('kone')
    await vi.waitFor(() => expect(lastList(calls).query.search).toBe('kone'))
    await vi.waitFor(() => expect(node('arrears-row-renter-traore')).toBeNull())

    await wrapper.get('[data-testid="arrears-search"]').setValue('nobody')
    await vi.waitFor(() => expect(node('arrears-empty')).not.toBeNull())
    expect(text('arrears-empty')).toContain('No renter matches this search.')
    await click('arrears-clear')
    await vi.waitFor(() => expect(node('arrears-row-renter-traore')).not.toBeNull())
    expect(query(wrapper).q).toBeUndefined()
  })

  it('opens a renter’s case with their promises and where to go next', async () => {
    const calls = signedIn()
    const { wrapper } = await open()
    await click('arrears-row-renter-kone')

    await vi.waitFor(() => expect(node('arrears-case')).not.toBeNull())
    expect(query(wrapper).renter).toBe('renter-kone')
    expect(text('arrears-case-name')).toBe('Mrs Aminata Koné')
    expect(text('arrears-case-owed')).toContain('285,000')
    expect(text('arrears-case-next')).toBe('Escalate')

    await vi.waitFor(() => expect(node('arrears-promise-item-prom-1')).not.toBeNull())
    expect(of(calls, 'GET /arrears/promises')[0]!.query).toMatchObject({
      renter_id: 'renter-kone',
    })
    const open1 = text('arrears-promise-item-prom-1')
    expect(open1).toContain('150,000')
    expect(open1).toContain('By Jan 10, 2027')
    expect(open1).toContain('Phone')
    expect(open1).toContain('owed')
    expect(open1).toContain('Will pay after her salary on the 5th.')
    expect(text('arrears-promise-status-prom-1')).toBe('Pending')
    expect(text('arrears-promise-status-prom-0')).toBe('Broken')
    expect(node('arrears-promise-kept-prom-1')).not.toBeNull()
    expect(node('arrears-promise-kept-prom-0')).toBeNull()

    expect(
      node('arrears-case-statement')?.closest('a')?.getAttribute('href') ??
        node('arrears-case-statement')?.getAttribute('href'),
    ).toBe('/en/agency/renters/renter-kone/statement')
    const follow =
      node('arrears-case-collections')?.getAttribute('href') ??
      node('arrears-case-collections')?.closest('a')?.getAttribute('href')
    expect(follow).toContain('/en/agency/finance/collections?q=Aminata')
  })

  it('opens the case named in the address', async () => {
    signedIn()
    await open(`${PAGE}?renter=renter-traore`)
    await vi.waitFor(() => expect(text('arrears-case-name')).toBe('Mr Moussa Traoré'))
    await vi.waitFor(() => expect(node('arrears-promises-none')).toBeNull())
  })

  it('records a promise, proposing what the renter owes', async () => {
    const calls = signedIn({
      'POST /arrears/promises': (b) => ok(promise({ id: 'prom-2', ...(b as object) })),
    })
    const { wrapper } = await open(`${PAGE}?renter=renter-traore`)
    await click('arrears-record-promise')
    await vi.waitFor(() => expect(node('promise-dialog')).not.toBeNull())
    const amount = body().get('[data-testid="promise-amount"]')
    expect((amount.element as HTMLInputElement).value).toBe('120000')

    // No day yet: refused.
    await body().get('#promise-form').trigger('submit')
    await vi.waitFor(() =>
      expect(node('promise-dialog')?.textContent).toContain('Pick the day they will pay by.'),
    )
    // A day in the past: refused too.
    lastPicker(wrapper).vm.$emit('update:modelValue', '2020-01-01')
    await body().get('#promise-form').trigger('submit')
    await vi.waitFor(() =>
      expect(node('promise-dialog')?.textContent).toContain('Pick today or a later day.'),
    )
    expect(of(calls, 'POST /arrears/promises')).toHaveLength(0)

    await amount.setValue('60 000')
    lastPicker(wrapper).vm.$emit('update:modelValue', LATER)
    await body()
      .get('[data-testid="promise-notes"]')
      .setValue('Half now, half at the end of January.')
    await body().get('#promise-form').trigger('submit')

    await vi.waitFor(() => expect(of(calls, 'POST /arrears/promises')).toHaveLength(1))
    expect(of(calls, 'POST /arrears/promises')[0]!.body).toEqual({
      renter_id: 'renter-traore',
      promised_amount: 60000,
      currency: 'XOF',
      promised_date: LATER,
      channel: 'phone',
      notes: 'Half now, half at the end of January.',
    })
    await vi.waitFor(() =>
      expect(text('arrears-outcome')).toContain('Promise recorded for Mr Moussa Traoré.'),
    )
    expect(node('arrears-outcome')?.closest('[data-sonner-toaster]')).not.toBeNull()
    await vi.waitFor(() => expect(of(calls, 'GET /arrears').length).toBeGreaterThan(1))
  })

  it('keeps the dialog open and says so when the promise is refused', async () => {
    signedIn({ 'POST /arrears/promises': fail(400, 'validation_error') })
    const { wrapper } = await open(`${PAGE}?renter=renter-traore`)
    await click('arrears-record-promise')
    await vi.waitFor(() => expect(node('promise-dialog')).not.toBeNull())
    lastPicker(wrapper).vm.$emit('update:modelValue', TODAY)
    await body().get('#promise-form').trigger('submit')
    await vi.waitFor(() =>
      expect(text('arrears-outcome')).toContain('The promise couldn’t be recorded.'),
    )
    expect(node('promise-dialog')).not.toBeNull()
  })

  it('marks a promise kept, or cancels it, after asking', async () => {
    const calls = signedIn({
      'PATCH /arrears/promises/prom-1': (b) =>
        ok(promise({ id: 'prom-1', status: (b as { action: string }).action })),
    })
    await open(`${PAGE}?renter=renter-kone`)
    await click('arrears-promise-kept-prom-1')
    await vi.waitFor(() => expect(node('arrears-promise-confirm')).not.toBeNull())
    expect(text('arrears-promise-confirm')).toContain('Mark this promise kept?')
    expect(of(calls, 'PATCH /arrears/promises/prom-1')).toHaveLength(0)
    await click('arrears-promise-confirm-yes')
    await vi.waitFor(() =>
      expect(of(calls, 'PATCH /arrears/promises/prom-1')[0]?.body).toEqual({ action: 'mark_kept' }),
    )
    await vi.waitFor(() => expect(text('arrears-outcome')).toContain('marked kept'))

    await click('arrears-promise-cancel-prom-1')
    await vi.waitFor(() =>
      expect(text('arrears-promise-confirm')).toContain('Cancel this promise?'),
    )
    await click('arrears-promise-confirm-yes')
    await vi.waitFor(() =>
      expect(of(calls, 'PATCH /arrears/promises/prom-1')[1]?.body).toEqual({ action: 'cancel' }),
    )
  })

  it('shows promises but no way to change them without collections:manage', async () => {
    signedIn({}, ['financial:view', 'collections:view'])
    await open(`${PAGE}?renter=renter-kone`)
    await vi.waitFor(() => expect(node('arrears-promise-item-prom-1')).not.toBeNull())
    expect(node('arrears-record-promise')).toBeNull()
    expect(node('arrears-promise-kept-prom-1')).toBeNull()
    expect(node('arrears-promise-cancel-prom-1')).toBeNull()
    expect(node('arrears-case-statement')).toBeNull()
    expect(node('arrears-case-collections')).not.toBeNull()
  })

  it('says when arrears can’t be loaded, and tries again', async () => {
    let failing = true
    signedIn({
      'GET /arrears': () => (failing ? fail(500, 'arrears_query_failed') : ok(pageOf([KONE]))),
    })
    await mountAt(PAGE)
    await vi.waitFor(() => expect(node('arrears-error')).not.toBeNull(), { timeout: 4000 })
    expect(text('arrears-error')).toContain('Arrears couldn’t be loaded. Try again in a moment.')
    failing = false
    const retry = [...document.body.querySelectorAll('button')].find(
      (b) => b.textContent?.trim() === 'Try again',
    )!
    retry.click()
    await vi.waitFor(() => expect(node('arrears-row-renter-kone')).not.toBeNull())
  })

  it('speaks French', async () => {
    signedIn()
    await open('/fr/agency/finance/arrears')
    expect(text('arrears-late-renter-kone')).toBe('82 jours de retard')
    expect(text('arrears-next-renter-kone')).toBe('Escalader')
    expect(text('arrears-kpi-days-value')).toBe('51 jours de retard')
  })
})

describe('Arrears display', () => {
  it('ranks renters by how late they are, as the old app did', () => {
    expect([5, 8, 31, 61].map(priorityOf)).toEqual(['low', 'low', 'medium', 'high'])
    expect([5, 8, 31, 61].map(nextActionOf)).toEqual(['monitor', 'remind', 'call', 'escalate'])
    expect([10, 30, 91].map(agingVariant)).toEqual(['muted', 'warning', 'destructive'])
  })

  it('tells open promises apart and colours each status', () => {
    expect(['pending', 'partially_kept', 'kept', 'broken', 'cancelled'].map(isOpenPromise)).toEqual(
      [true, true, false, false, false],
    )
    expect(
      ['pending', 'partially_kept', 'kept', 'broken', 'cancelled'].map(promiseVariant),
    ).toEqual(['info', 'warning', 'success', 'destructive', 'muted'])
  })

  it('names the properties and the shares', () => {
    expect(propertyLabel({ property_title: 'Villa 12', property_count: 3 })).toBe('Villa 12 +2')
    expect(propertyLabel({ property_title: '', property_count: 0 })).toBe('')
    expect(share(1, 3)).toBe(33)
    expect(share(0, 0)).toBe(0)
  })

  it('checks a promise and sends whole minor units', async () => {
    const schema = promiseSchema('XOF', '2026-12-26')
    const bad = await schema.safeParseAsync({
      amount: '0',
      date: '2026-12-25',
      channel: 'phone',
      notes: '',
    })
    expect(bad.success).toBe(false)
    expect(bad.error?.issues.map((i) => i.message).sort()).toEqual([
      'arrears.validation.amountInvalid',
      'arrears.validation.datePast',
    ])
    const good = schema.parse({ amount: '75 000', date: '2026-12-26', channel: 'sms', notes: '' })
    expect(toPromisePayload(good, { renterId: 'r-1', currency: 'XOF' })).toEqual({
      renter_id: 'r-1',
      promised_amount: 75000,
      currency: 'XOF',
      promised_date: '2026-12-26',
      channel: 'sms',
    })
  })
})
