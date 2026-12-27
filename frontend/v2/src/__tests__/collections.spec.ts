import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, type VueWrapper } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { channelLabel, clearanceLabel, clearanceVariant } from '../features/collections/display'
import type { CollectionItem } from '../features/collections/types'
import { applyBrand } from '../lib/brand'
import { formatDate } from '../lib/format'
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

const PAGE = '/en/agency/finance/collections'
const kpi = (amount: number, count: number) => ({ amount, count, currency: 'XOF' })
const KPIS = {
  received_this_month: kpi(2499700, 8),
  in_transit: kpi(0, 0),
  to_be_matched: kpi(0, 0),
  reconciled: kpi(2499700, 8),
  ready_to_pay: kpi(2049700, 7),
}
const item = (over: Partial<CollectionItem>): CollectionItem => ({
  id: 'pay-x',
  date: '2026-12-23T00:00:00Z',
  payer_name: 'Renter',
  property_unit: '',
  channel: 'cash',
  reference: '',
  amount: 0,
  currency: 'XOF',
  allocated_amount: 0,
  unallocated_amount: 0,
  clearance_state: 'matched',
  ...over,
})
const KONE = item({
  id: 'pay-1',
  date: '2026-12-22T00:00:00Z',
  payer_name: 'Aminata Koné',
  payer_salutation: 'mrs',
  property_unit: 'Résidence Les Palmiers — B4',
  channel: 'orange_money',
  reference: 'OM-2212-7845123',
  amount: 1282500,
  allocated_amount: 1282500,
})
const DAS = item({
  id: 'pay-2',
  payer_name: 'Satyajit Das',
  payer_salutation: 'mr',
  property_unit: 'Westside Apartment — 2',
  amount: 450000,
  allocated_amount: 38500,
  unallocated_amount: 411500,
  clearance_state: 'allocated',
})
const NOBODY = item({
  id: 'pay-3',
  payer_name: '',
  channel: 'bank_transfer',
  reference: 'VIR-2026-0042',
  amount: 85000,
  clearance_state: 'flagged',
})
const pageOf = (items: CollectionItem[], over: Record<string, unknown> = {}) => ({
  kpis: KPIS,
  items,
  total: items.length,
  page: 1,
  page_size: 20,
  total_pages: items.length ? 1 : 0,
  ...over,
})

function signedIn(extra: Parameters<typeof mockApi>[0] = {}) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  const role = {
    name: 'Agency Administrator',
    slug: 'agency_admin',
    ui_profile: 'agency_dashboard',
    permissions: [{ slug: '*:*' }],
  }
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role: role })),
    'GET /collections': (_b, _i, query) =>
      ok(pageOf(query?.tab === 'partial' ? [DAS] : query?.search ? [KONE] : [KONE, DAS, NOBODY])),
    ...extra,
  })
}

const settle = async () => {
  await new Promise((r) => setTimeout(r, 20))
  await flushPromises()
}
const node = <T extends HTMLElement = HTMLElement>(id: string) =>
  document.body.querySelector<T>(`[data-testid="${id}"]`)
async function click(id: string) {
  const el = node(id)
  if (!el) throw new Error(`No ${id}`)
  el.click()
  await settle()
}
async function open(path = PAGE) {
  const mounted = await mountAt(path)
  await vi.waitFor(() => expect(node('collections-row-pay-1')).not.toBeNull())
  await settle()
  return mounted
}
const listCalls = (calls: ReturnType<typeof mockApi>) =>
  calls.filter((c) => c.route === 'GET /collections')
const lastList = (calls: ReturnType<typeof mockApi>) => {
  const list = listCalls(calls)
  return list[list.length - 1]!
}
const rowIds = (w: VueWrapper) =>
  w
    .findAll('[data-testid^="collections-row-"]')
    .map((r) => r.attributes('data-testid'))
    .filter((id) => !id?.includes('skeleton'))
async function pick(wrapper: VueWrapper, pill: string, label: string) {
  await wrapper.get(`[data-testid="${pill}"]`).trigger('keydown', { key: 'Enter' })
  await flushPromises()
  const found = await vi.waitFor(() => {
    const el = [...document.body.querySelectorAll<HTMLElement>('[role="menuitemradio"]')].find(
      (e) => e.textContent?.trim() === label,
    )
    if (!el) throw new Error(`No ${label} in ${pill}`)
    return el
  })
  found.click()
  await settle()
}

describe('Collections: the incoming payments', () => {
  it('shows the figures and every payment with its state', async () => {
    const calls = signedIn()
    const { wrapper } = await open()
    expect(lastList(calls).query).toEqual({ tab: 'all', page: '1', page_size: '20' })
    expect(node('collections-kpi-received_this_month-label')?.textContent).toContain(
      'Received this month',
    )
    expect(node('collections-kpi-received_this_month-value')?.textContent).toMatch(/2\D?499\D?700/)
    expect(node('collections-kpi-received_this_month-count')?.textContent).toContain('8 payments')
    expect(node('collections-kpi-ready_to_pay-value')?.textContent).toMatch(/2\D?049\D?700/)
    expect(node('collections-kpi-in_transit-count')?.textContent).toContain('0 payments')

    expect(rowIds(wrapper)).toEqual([
      'collections-row-pay-1',
      'collections-row-pay-2',
      'collections-row-pay-3',
    ])
    expect(node('collections-row-pay-1')?.textContent).toContain(formatDate('2026-12-22', 'en'))
    expect(node('collections-payer-pay-1')?.textContent).toContain('Mrs Aminata Koné')
    expect(node('collections-row-pay-1')?.textContent).toContain('Résidence Les Palmiers — B4')
    expect(node('collections-amount-pay-1')?.textContent).toMatch(/1\D?282\D?500/)
    expect(node('collections-state-pay-1')?.textContent).toContain('Compensated')
    expect(node('collections-unallocated-pay-1')).toBeNull()
    expect(node('collections-unallocated-pay-2')?.textContent).toMatch(/411\D?500 not applied/)
    expect(node('collections-state-pay-2')?.textContent).toContain('Allocated')
    expect(node('collections-payer-pay-3')?.textContent).toContain('Payer not found')
    expect(node('collections-state-pay-3')?.textContent).toContain('Flagged')
  })

  it('opens one payment at a time to show its channel, reference and next step', async () => {
    signedIn()
    await open()
    await click('collections-row-pay-1')
    const details = node('collections-details-pay-1')!
    expect(details.textContent).toContain('Orange Money')
    expect(details.textContent).toContain('OM-2212-7845123')
    expect(details.textContent).toContain('Applied and settled: nothing more to do.')
    expect(node('collections-toggle-pay-1')?.getAttribute('aria-expanded')).toBe('true')
    expect(node('collections-toggle-pay-1')?.getAttribute('aria-label')).toBe(
      'Details of the payment from Mrs Aminata Koné',
    )
    await click('collections-toggle-pay-3')
    expect(node('collections-details-pay-1')).toBeNull()
    expect(node('collections-details-pay-3')?.textContent).toContain('Bank transfer')
    expect(node('collections-next-pay-3')?.textContent).toContain('Review this payment')
    await click('collections-toggle-pay-3')
    expect(node('collections-details-pay-3')).toBeNull()
  })

  it('shows a tab, kept in the address, and opens one from a link', async () => {
    const calls = signedIn()
    const { wrapper } = await open()
    await wrapper.get('[data-testid="collections-tab-partial"]').trigger('mousedown', { button: 0 })
    await wrapper.get('[data-testid="collections-tab-partial"]').trigger('click')
    await vi.waitFor(() => expect(lastList(calls).query.tab).toBe('partial'))
    expect(router.currentRoute.value.query.tab).toBe('partial')
    await vi.waitFor(() => expect(rowIds(wrapper)).toEqual(['collections-row-pay-2']))

    await router.push(`${PAGE}?tab=exceptions`)
    await vi.waitFor(() => expect(lastList(calls).query.tab).toBe('exceptions'))
  })

  it('searches by renter or reference and narrows by channel', async () => {
    const calls = signedIn()
    const { wrapper } = await open()
    const input = node<HTMLInputElement>('collections-search')!
    input.value = 'OM-2212'
    input.dispatchEvent(new Event('input'))
    await vi.waitFor(() => expect(lastList(calls).query.search).toBe('OM-2212'))
    expect(router.currentRoute.value.query.q).toBe('OM-2212')
    await vi.waitFor(() => expect(rowIds(wrapper)).toEqual(['collections-row-pay-1']))

    await pick(wrapper, 'collections-channel-filter', 'Orange Money')
    await vi.waitFor(() => expect(lastList(calls).query.channel).toBe('orange_money'))
    expect(router.currentRoute.value.query.channel).toBe('orange_money')
  })

  it('reads the days received from the address, and names the period figures after them', async () => {
    const calls = signedIn()
    await open(`${PAGE}?from=2026-12-01&to=2026-12-15`)
    expect(lastList(calls).query).toMatchObject({ date_from: '2026-12-01', date_to: '2026-12-15' })
    expect(node('collections-kpi-received_this_month-label')?.textContent).toContain(
      'Received in the period',
    )
    expect(node('collections-kpi-reconciled-label')?.textContent).toContain(
      'Reconciled in the period',
    )
    expect(node('collections-kpi-in_transit-label')?.textContent).toContain('In transit')
    await click('collections-period-clear')
    expect(router.currentRoute.value.query.from).toBeUndefined()
    expect(router.currentRoute.value.query.to).toBeUndefined()
  })

  it('goes back to the last page when the link asks for one past the end', async () => {
    const calls = signedIn({
      'GET /collections': (_b, _i, query) =>
        ok(
          query?.page === '9'
            ? pageOf([], { total: 3, page: 9, total_pages: 1 })
            : pageOf([KONE, DAS, NOBODY]),
        ),
    })
    await open(`${PAGE}?page=9`)
    expect(router.currentRoute.value.query.page).toBeUndefined()
    expect(lastList(calls).query.page).toBe('1')
    expect(node('collections-empty')).toBeNull()
  })

  it('does not ask for a start after the end, and says why', async () => {
    const calls = signedIn()
    await mountAt(`${PAGE}?from=2026-12-20&to=2026-12-01`)
    await vi.waitFor(() => expect(node('collections-bad-range')).not.toBeNull())
    expect(node('collections-bad-range')?.textContent).toContain(
      'The start date must not be after the end date.',
    )
    expect(listCalls(calls)).toHaveLength(0)
  })

  it('says import history is not there yet', async () => {
    signedIn()
    await mountAt(`${PAGE}?tab=import_history`)
    await vi.waitFor(() => expect(node('collections-import-history')).not.toBeNull())
    expect(node('collections-import-history')?.textContent).toContain(
      'Import history is coming soon',
    )
    expect(node('collections-table')).toBeNull()
  })

  it('says when there are no payments, and clears filters that hide them', async () => {
    signedIn({ 'GET /collections': ok(pageOf([])) })
    await mountAt(PAGE)
    await vi.waitFor(() => expect(node('collections-empty')).not.toBeNull())
    expect(node('collections-empty')?.textContent).toContain('No payments yet')
    expect(node('collections-clear')).toBeNull()

    await router.push(`${PAGE}?channel=wave&q=zzz`)
    await vi.waitFor(() =>
      expect(node('collections-empty')?.textContent).toContain('No payments match these filters'),
    )
    await click('collections-clear')
    expect(router.currentRoute.value.query).toEqual({})
  })

  it('says why the payments could not be loaded, and tries again', async () => {
    const calls = signedIn({ 'GET /collections': fail(500, 'collections_query_failed') })
    await mountAt(PAGE)
    await vi.waitFor(() => expect(node('collections-error')).not.toBeNull())
    expect(node('collections-error')?.textContent).toContain('The payments could not be loaded.')
    const before = listCalls(calls).length
    const retry = [...node('collections-error')!.querySelectorAll('button')].find((b) =>
      b.textContent?.includes('Try again'),
    )!
    retry.click()
    await settle()
    expect(listCalls(calls).length).toBeGreaterThan(before)
  })

  it('reads in French', async () => {
    setBrowserLanguages(['fr-FR'])
    signedIn()
    await open('/fr/agency/finance/collections')
    expect(node('collections-kpi-received_this_month-label')?.textContent).toContain(
      'Reçu ce mois-ci',
    )
    expect(node('collections-state-pay-1')?.textContent).toContain('Compensé')
    expect(node('collections-unallocated-pay-2')?.textContent).toContain('non imputé')
    await click('collections-row-pay-1')
    expect(node('collections-details-pay-1')?.textContent).toContain('Orange Money')
    expect(node('collections-tab-follow_up')?.textContent).toContain('Suivi et relances')
  })
})

describe('Collections: display', () => {
  const t = (key: string) => key
  const te = (key: string) => !key.includes('weird')
  it('colours each state as the old app did', () => {
    expect(clearanceVariant('flagged')).toBe('destructive')
    expect(clearanceVariant('in_transit')).toBe('info')
    expect(clearanceVariant('received')).toBe('muted')
    expect(clearanceVariant('allocated')).toBe('violet')
    expect(clearanceVariant('matched')).toBe('success')
    expect(clearanceVariant('failed')).toBe('destructive')
    expect(clearanceVariant('refunded')).toBe('muted')
  })
  it('shows an unknown state or channel as the API sends it', () => {
    expect(clearanceLabel(t, te, 'weird_state')).toBe('weird_state')
    expect(clearanceLabel(t, te, 'matched')).toBe('collections.state.matched')
    expect(channelLabel(t, te, 'weird_rail')).toBe('weird_rail')
    expect(channelLabel(t, te, '')).toBe('—')
  })
})
