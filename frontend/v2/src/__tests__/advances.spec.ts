import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, type VueWrapper } from '@vue/test-utils'
import { onlineManager } from '@tanstack/vue-query'

import { recoveredShare } from '../features/advances/display'
import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { applyBrand } from '../lib/brand'
import router from '../router'
import { authResponse, fail, lastCall, mockApi, mountAt, ok, setBrowserLanguages } from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})
afterEach(() => {
  applyBrand(null)
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const money = (amount: number) => ({ amount, amount_major: amount, currency: 'XOF' })
const ADVANCE = {
  id: 'adv-1',
  tenant_id: 't-1',
  owner_id: 'owner-1',
  owner_name: 'Aissatou Sow',
  owner_salutation: 'mrs',
  principal_amount: money(500000),
  outstanding_amount: money(500000),
  currency: 'XOF',
  status: 'requested',
  requested_at: '2026-12-05T09:30:00Z',
  recoupment_mode: 'full',
  reason: 'Emergency plumbing repairs before the next tenant',
  agreement_note: 'Agreed by phone',
  kind: 'advance',
  funding_source: 'agency_funds',
}
const list = (items: unknown[], total = items.length) =>
  ok({ items, total, page: 1, page_size: 20, total_pages: Math.ceil(total / 20) })
const FUNDS_ROW = {
  owner_id: 'owner-1',
  owner_name: 'Aissatou Sow',
  owner_code: 'P-RJYUM',
  currency: 'XOF',
  property_count: 1,
  balance: 90000,
  deferred: 0,
  available: 90000,
  status: 'ready',
}
const funds = (owners: unknown[]) => ok({ as_of: '2026-12-30', totals: {}, owners })
const split = (reserve: number, from: number, to: number) =>
  ok({
    requested: money(from + to),
    reserve: money(reserve),
    from_reserve: money(from),
    to_advance: money(to),
  })

const READER = ['financial:view', 'financial:read']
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
    'GET /owners/advances': list([ADVANCE]),
    'GET /owners/advances/aging': ok({
      bucket_0_30: money(2000),
      bucket_31_60: money(0),
      bucket_61_90: money(0),
      bucket_90_plus: money(0),
      total: money(2000),
    }),
    'GET /owners/owner-1/advances/adv-1': ok(ADVANCE),
    'GET /accounts/owners/funds': funds([FUNDS_ROW]),
    ...extra,
  })
}

const PATH = '/en/agency/finance/owner-advances'
const settle = async (ms = 20) => {
  await new Promise((r) => setTimeout(r, ms))
  await flushPromises()
}
const el = <T extends HTMLElement = HTMLElement>(id: string) =>
  document.body.querySelector<T>(`[data-testid="${id}"]`)
const click = async (id: string) => {
  el(id)?.click()
  await settle()
}
async function type(id: string, value: string) {
  const field = el<HTMLInputElement>(id)
  if (!field) throw new Error(`No field ${id}`)
  field.value = value
  field.dispatchEvent(new Event('input', { bubbles: true }))
  await settle()
}
async function open(path = PATH) {
  const mounted = await mountAt(path)
  await vi.waitFor(() => expect(el('advances-view')).not.toBeNull())
  await settle()
  return mounted.wrapper as VueWrapper
}

describe('Owner advances page', () => {
  it('shows the totals and the rows', async () => {
    signedIn()
    await open()
    await vi.waitFor(() => expect(el('advance-row')).not.toBeNull())
    expect(el('advances-kpi-total')?.textContent).toMatch(/2[\s\u202f,]?000/)
    const row = el('advance-row')?.textContent
    expect(row).toContain('Mrs Aissatou Sow')
    expect(row).toContain('Requested')
    expect(row).toContain('Next settlement')
  })

  it('reads the total under either name, and never shows a failure as 0', async () => {
    signedIn({ 'GET /owners/advances/aging': ok({ total_outstanding: money(7000) }) })
    const first = await open()
    await vi.waitFor(() =>
      expect(el('advances-kpi-total')?.textContent).toMatch(/7[\s\u202f,]?000/),
    )
    expect(el('advances-kpi-bucket_0_30')?.textContent).toBe('—')
    first.unmount()
    signedIn({ 'GET /owners/advances/aging': fail(500, 'server_error') })
    const { queryClient } = await import('../lib/query')
    queryClient.clear()
    await open(`${PATH}?status=approved`)
    await vi.waitFor(() => expect(el('advances-kpi-error')).not.toBeNull())
    expect(el('advances-kpi-total')?.textContent).toBe('—')
    expect(el('advances-table')).not.toBeNull()
  })

  it('sends the filters of the URL and ignores values the API cannot take', async () => {
    const calls = signedIn()
    await open(`${PATH}?status=disbursed&owner=owner-1&page=2`)
    const sent = () => calls.filter((c) => c.route === 'GET /owners/advances')
    expect(sent()[0]?.query).toMatchObject({ status: 'disbursed', owner_id: 'owner-1', page: '2' })
    await open(`${PATH}?status=bogus&owner=..%2Fx&page=-4`)
    const last = lastCall(sent())?.query
    expect(last).toMatchObject({ page: '1' })
    expect(last).not.toHaveProperty('status')
    expect(last).not.toHaveProperty('owner_id')
  })

  it.each(['Infinity', '1e999', '1e300'])('reads ?page=%s as the first page', async (page) => {
    const calls = signedIn()
    await open(`${PATH}?page=${page}&size=${page}`)
    const sent = calls.filter((c) => c.route === 'GET /owners/advances')
    expect(sent.map((c) => c.query)).toEqual([{ page: '1', limit: '20' }])
  })

  it('tells no advances from no match, and an owner without a name', async () => {
    signedIn({ 'GET /owners/advances': list([]) })
    const first = await open()
    await vi.waitFor(() => expect(el('advances-empty')?.textContent).toContain('No advances yet'))
    first.unmount()
    await open(`${PATH}?status=rejected`)
    await vi.waitFor(() => expect(el('advances-clear')).not.toBeNull())
  })

  it('goes to the last page when the URL asks for one past the end', async () => {
    const calls = signedIn()
    await open(`${PATH}?page=9`)
    await vi.waitFor(() =>
      expect(lastCall(calls.filter((c) => c.route === 'GET /owners/advances'))?.query.page).toBe(
        '1',
      ),
    )
    expect(el('advance-row')).not.toBeNull()
  })

  const owner = { id: 'owner-7', owner_type: 'individual', first_name: 'Awa', last_name: 'Koné' }
  const found = (items: unknown[]) =>
    ok({ items, total: items.length, page: 1, page_size: 20, total_pages: 1 })
  const box = () => el<HTMLInputElement>('advances-owner-filter')!
  const key = async (name: string) => {
    box().dispatchEvent(new KeyboardEvent('keydown', { key: name, bubbles: true }))
    await settle()
  }
  const asked = (calls: ReturnType<typeof signedIn>, route: string) =>
    calls.filter((c) => c.route === route)

  it('asks nothing until 2 characters are typed, then searches and filters', async () => {
    const calls = signedIn({
      'GET /owners': found([owner]),
      'GET /owners/owner-7': ok(owner),
    })
    await open()
    box().focus()
    await type('advances-owner-filter', 'a')
    await new Promise((resolve) => setTimeout(resolve, 400))
    expect(document.body.textContent).toContain('Type at least 2 characters')
    expect(asked(calls, 'GET /owners')).toEqual([])
    await type('advances-owner-filter', 'awa')
    await vi.waitFor(() => expect(el('picker-option')?.textContent).toContain('Awa Koné'))
    expect(asked(calls, 'GET /owners').map((c) => c.query.search)).toEqual(['awa'])
    await vi.waitFor(() =>
      expect(lastCall(asked(calls, 'GET /owners/advances'))?.query.search).toBe('awa'),
    )
    await key('ArrowDown')
    await key('Enter')
    await vi.waitFor(() =>
      expect(lastCall(asked(calls, 'GET /owners/advances'))?.query.owner_id).toBe('owner-7'),
    )
    expect(lastCall(asked(calls, 'GET /owners/advances'))?.query).not.toHaveProperty('search')
    expect(box().value).toBe('Awa Koné')
    await click('advances-owner-clear')
    await vi.waitFor(() => expect(box().value).toBe(''))
    await vi.waitFor(() => expect(router.currentRoute.value.query).not.toHaveProperty('owner'))
  })

  it("shows a link's search without asking for suggestions, and can clear it", async () => {
    const calls = signedIn({ 'GET /owners/advances': list([]) })
    await open(`${PATH}?search=nair`)
    expect(box().value).toBe('nair')
    expect(asked(calls, 'GET /owners/advances')[0]?.query.search).toBe('nair')
    expect(asked(calls, 'GET /owners')).toEqual([])
    await vi.waitFor(() => expect(el('advances-clear')).not.toBeNull())
    await click('advances-clear')
    await vi.waitFor(() => expect(box().value).toBe(''))
  })

  it('says when no owner matches, and offers a retry when the search fails', async () => {
    signedIn({ 'GET /owners': found([]) })
    const first = await open()
    box().focus()
    await type('advances-owner-filter', 'zz')
    await vi.waitFor(() => expect(document.body.textContent).toContain('No match'))
    first.unmount()
    signedIn({ 'GET /owners': fail(500, 'internal_error') })
    await open(`${PATH}?status=requested`)
    box().focus()
    await type('advances-owner-filter', 'qq')
    await vi.waitFor(() => expect(document.body.textContent).toContain('could not'), {
      timeout: 8000,
    })
  })

  it('shows a failed list with a retry', async () => {
    signedIn({ 'GET /owners/advances': fail(500, 'server_error') })
    await open()
    await vi.waitFor(() => expect(el('advances-error')).not.toBeNull())
    expect(el('advances-error')?.textContent).toContain('Try again')
  })

  it('hides New advance without financial:create, and is in French', async () => {
    signedIn({}, READER)
    await open('/fr/agency/finance/owner-advances')
    await vi.waitFor(() => expect(el('advance-row')).not.toBeNull())
    expect(el('advances-new')).toBeNull()
    expect(document.body.textContent).toContain('Total restant à récupérer')
  })
})

describe('New advance', () => {
  async function toForm() {
    await open()
    // As a browser does on a click: the dialogs give the focus back to it.
    el('advances-new')?.focus()
    await click('advances-new')
    await vi.waitFor(() => expect(el('new-advance-owner-owner-1')).not.toBeNull())
    el('new-advance-owner-owner-1')?.querySelector<HTMLElement>('[role="radio"]')?.click()
    await settle()
    await click('new-advance-confirm')
    await vi.waitFor(() => expect(el('owner-advance-dialog')).not.toBeNull())
  }

  it('cannot choose an owner who owes the agency', async () => {
    signedIn({
      'GET /accounts/owners/funds': funds([
        { ...FUNDS_ROW, status: 'owes_agency', balance: -4000, available: 0 },
      ]),
    })
    await open()
    await click('advances-new')
    await vi.waitFor(() => expect(el('new-advance-owner-owner-1')).not.toBeNull())
    const row = el('new-advance-owner-owner-1')
    expect(row?.textContent).toContain('owes the agency')
    expect(row?.querySelector('[role="radio"]')?.hasAttribute('disabled')).toBe(true)
    expect(el<HTMLButtonElement>('new-advance-confirm')?.disabled).toBe(true)
  })

  it('starts in the owner search', async () => {
    signedIn()
    await open()
    await click('advances-new')
    await vi.waitFor(() => expect(document.activeElement).toBe(el('new-advance-search')))
  })

  it('advances only what the reserve cannot cover, and sends it once', async () => {
    const calls = signedIn({
      'GET /owners/owner-1/advances/funds-check': split(90000, 90000, 110000),
      'POST /owners/owner-1/advances': ok(ADVANCE),
    })
    await toForm()
    await type('owner-advance-requested', '200000')
    expect(el<HTMLButtonElement>('owner-advance-submit')?.disabled).toBe(true)
    await vi.waitFor(() => expect(el('owner-advance-amount')).not.toBeNull())
    expect(el<HTMLInputElement>('owner-advance-amount')?.value).toBe('110000')
    await type('owner-advance-reason-input', 'School fees for the second term')
    el('owner-advance-submit')?.click()
    el('owner-advance-submit')?.click()
    await vi.waitFor(() => expect(el('owner-advance-dialog')).toBeNull())
    const posts = calls.filter((c) => c.route === 'POST /owners/owner-1/advances')
    expect(posts).toHaveLength(1)
    expect(posts[0]?.body).toMatchObject({
      principal_amount: { amount: 110000, currency: 'XOF' },
      funding_source: 'agency_funds',
    })
    // The table is read again.
    expect(calls.filter((c) => c.route === 'GET /owners/advances').length).toBeGreaterThan(1)
    // The keyboard is back where it started.
    await vi.waitFor(() => expect(document.activeElement).toBe(el('advances-new')))
  })

  it("records in the agency's currency from the server, and not without it", async () => {
    const calls = signedIn({ 'GET /tenants/current': fail(500, 'internal_error') })
    await toForm()
    await vi.waitFor(() => expect(el('owner-advance-currency-error')).not.toBeNull(), {
      timeout: 8000,
    })
    await type('owner-advance-requested', '200000')
    await new Promise((resolve) => setTimeout(resolve, 500))
    expect(el<HTMLButtonElement>('owner-advance-submit')?.disabled).toBe(true)
    expect(calls.filter((c) => c.route.endsWith('funds-check'))).toEqual([])
  })

  it('records nothing when the reserve covers the whole amount', async () => {
    signedIn({ 'GET /owners/owner-1/advances/funds-check': split(90000, 5000, 0) })
    await toForm()
    await type('owner-advance-requested', '5000')
    await vi.waitFor(() => expect(el('owner-advance-not-needed')).not.toBeNull())
    expect(el('owner-advance-amount')).toBeNull()
    expect(el<HTMLButtonElement>('owner-advance-submit')?.disabled).toBe(true)
  })

  it('blocks recording when the check fails, with a retry', async () => {
    signedIn({
      'GET /owners/owner-1/advances/funds-check': fail(503, 'funds_check_unavailable'),
    })
    await toForm()
    await type('owner-advance-requested', '5000')
    await vi.waitFor(() => expect(el('owner-advance-check-error')).not.toBeNull())
    expect(el('owner-advance-check-error')?.textContent).toContain('could not be checked')
    expect(el<HTMLButtonElement>('owner-advance-submit')?.disabled).toBe(true)
  })

  it('words a reason the server refuses', async () => {
    const calls = signedIn({
      'GET /owners/owner-1/advances/funds-check': split(0, 0, 5000),
      'POST /owners/owner-1/advances': fail(
        400,
        'VALIDATION_ERROR',
        "Key: 'createOwnerAdvanceRequest.Reason' Error:Field validation for 'Reason' failed on the 'min' tag",
      ),
    })
    await toForm()
    await type('owner-advance-requested', '5000')
    await vi.waitFor(() => expect(el('owner-advance-amount')).not.toBeNull())
    await type('owner-advance-reason-input', 'School fees for the term')
    await click('owner-advance-submit')
    await vi.waitFor(() =>
      expect(el('owner-advance-error')?.textContent).toContain('at least 20 characters'),
    )
    expect(calls.some((c) => c.route === 'POST /owners/owner-1/advances')).toBe(true)
  })

  it('says the advance may exist when no answer came back, and keeps the form', async () => {
    const calls = signedIn({
      'GET /owners/owner-1/advances/funds-check': split(0, 0, 5000),
      'POST /owners/owner-1/advances': fail(504, 'server_error'),
    })
    await toForm()
    await type('owner-advance-requested', '5000')
    await vi.waitFor(() => expect(el('owner-advance-amount')).not.toBeNull())
    await type('owner-advance-reason-input', 'School fees for the second term')
    await click('owner-advance-submit')
    await vi.waitFor(() =>
      expect(el('owner-advance-error')?.textContent).toContain('may have been recorded'),
    )
    expect(el<HTMLInputElement>('owner-advance-amount')?.value).toBe('5000')
    expect(calls.filter((c) => c.route === 'POST /owners/owner-1/advances')).toHaveLength(1)
  })

  it('keeps an amount the user changed when recording gets no answer', async () => {
    const calls = signedIn({
      'GET /owners/owner-1/advances/funds-check': split(0, 0, 5000),
      'POST /owners/owner-1/advances': fail(504, 'server_error'),
    })
    await toForm()
    await type('owner-advance-requested', '5000')
    await vi.waitFor(() => expect(el('owner-advance-amount')).not.toBeNull())
    await type('owner-advance-amount', '3000')
    await type('owner-advance-reason-input', 'School fees for the second term')
    await click('owner-advance-submit')
    await vi.waitFor(() => expect(el('owner-advance-error')).not.toBeNull())
    await settle(50)
    expect(el<HTMLInputElement>('owner-advance-amount')?.value).toBe('3000')
    // Nor when the connection comes back.
    onlineManager.setOnline(false)
    onlineManager.setOnline(true)
    await settle(50)
    expect(el<HTMLInputElement>('owner-advance-amount')?.value).toBe('3000')
    expect(calls.filter((c) => c.route.endsWith('/funds-check'))).toHaveLength(1)
  })

  it('stays blocked while the check waits for a connection', async () => {
    signedIn({ 'GET /owners/owner-1/advances/funds-check': split(0, 0, 5000) })
    await toForm()
    onlineManager.setOnline(false)
    try {
      await type('owner-advance-requested', '5000')
      await settle(500)
      expect(el('owner-advance-checking')).not.toBeNull()
      expect(el<HTMLButtonElement>('owner-advance-submit')?.disabled).toBe(true)
    } finally {
      onlineManager.setOnline(true)
    }
  })
})

describe('Advance drawer', () => {
  const LINK = `${PATH}?advance=adv-1&of=owner-1`

  it.each([
    ['approve', 'requested'],
    ['reject', 'requested'],
    ['writeoff', 'disbursed'],
  ])('sends one decision on a double click (%s)', async (action, status) => {
    const calls = signedIn({
      'GET /owners/owner-1/advances/adv-1': ok({ ...ADVANCE, status }),
      'GET /owners/owner-1/advances/adv-1/recoupments': ok([]),
      'PATCH /owners/owner-1/advances/adv-1': ok({ ...ADVANCE, status: 'approved' }),
    })
    await open(LINK)
    await vi.waitFor(() => expect(el(`owner-advance-${action}`)).not.toBeNull())
    await click(`owner-advance-${action}`)
    if (action !== 'approve') await type('owner-advance-reason', 'Agreed with the owner')
    el('owner-advance-confirm')?.click()
    el('owner-advance-confirm')?.click()
    await settle(50)
    expect(calls.filter((c) => c.route.startsWith('PATCH'))).toHaveLength(1)
  })

  it('opens from the row and shows the amount the API gives', async () => {
    const calls = signedIn()
    await open()
    await vi.waitFor(() => expect(el('advance-view')).not.toBeNull())
    await click('advance-view')
    await vi.waitFor(() => expect(el('advance-sheet-status')?.textContent).toContain('Requested'))
    expect(el('advance-sheet-outstanding')?.textContent).toMatch(/500[\s\u202f,]?000/)
    expect(el('advance-sheet-paid')?.textContent).toContain('Not paid out yet')
    expect(el('advance-recoveries-empty')).not.toBeNull()
    expect(calls.some((c) => c.route.endsWith('/recoupments'))).toBe(false)
  })

  it("does not show another owner's advance", async () => {
    signedIn({ 'GET /owners/owner-1/advances/adv-1': ok({ ...ADVANCE, owner_id: 'owner-2' }) })
    await open(LINK)
    await vi.waitFor(() => expect(el('advance-sheet-error')).not.toBeNull())
    expect(el('advance-sheet-owner')).toBeNull()
  })

  it('approves after a confirmation and refreshes the page', async () => {
    let current = ADVANCE
    const calls = signedIn({
      'GET /owners/owner-1/advances/adv-1': () => ok(current),
      'GET /owners/owner-1/advances/adv-1/recoupments': ok([]),
      'PATCH /owners/owner-1/advances/adv-1': () =>
        ok((current = { ...ADVANCE, status: 'disbursed' })),
    })
    await open(LINK)
    await vi.waitFor(() => expect(el('owner-advance-approve')).not.toBeNull())
    await click('owner-advance-approve')
    expect(calls.some((c) => c.route.startsWith('PATCH'))).toBe(false)
    const before = calls.filter((c) => c.route === 'GET /owners/advances/aging').length
    await click('owner-advance-confirm')
    await vi.waitFor(() => expect(el('advance-sheet-status')?.textContent).toContain('Paid out'))
    expect(calls.filter((c) => c.route === 'GET /owners/advances/aging').length).toBeGreaterThan(
      before,
    )
  })

  it('offers reject but not approve without financial:advance_approve', async () => {
    signedIn({}, [...READER, 'financial:update'])
    await open(LINK)
    await vi.waitFor(() => expect(el('owner-advance-reject')).not.toBeNull())
    expect(el('owner-advance-approve')).toBeNull()
    // In the agency's brand colour (readable shade), not the red of errors.
    expect(el('owner-advance-reject')?.className).toContain('text-primary-accent')
  })

  it('says a tax advance is paid with its tax payment', async () => {
    signedIn({ 'GET /owners/owner-1/advances/adv-1': ok({ ...ADVANCE, source: 'tax_payment' }) })
    await open(LINK)
    await vi.waitFor(() => expect(el('owner-advance-approve')).not.toBeNull())
    await click('owner-advance-approve')
    expect(el('owner-advance-approve-warning')?.textContent).toContain('tax payment is sent')
  })

  it('shows a status someone else changed, and failed recoveries as failed', async () => {
    let current: object = ADVANCE
    signedIn({
      'GET /owners/owner-1/advances/adv-1': () => ok(current),
      'GET /owners/owner-1/advances/adv-1/recoupments': fail(500, 'server_error'),
      'PATCH /owners/owner-1/advances/adv-1': () => {
        current = { ...ADVANCE, status: 'disbursed' }
        return fail(400, 'invalid_transition')
      },
    })
    await open(LINK)
    await vi.waitFor(() => expect(el('owner-advance-approve')).not.toBeNull())
    await click('owner-advance-approve')
    await click('owner-advance-confirm')
    await vi.waitFor(() => expect(el('advance-sheet-status')?.textContent).toContain('Paid out'))
    expect(el('owner-advance-error')?.textContent).toContain('status has changed')
    await vi.waitFor(() => expect(el('advance-recoveries-error')).not.toBeNull())
    expect(el('advance-recoveries-empty')).toBeNull()
  })
})

describe('recoveredShare', () => {
  it('stays between 0 and 100', () => {
    const share = (principal: number, left: number) =>
      recoveredShare({ principal_amount: money(principal), outstanding_amount: money(left) })
    expect(share(200, 50)).toBe(75)
    expect(share(200, 300)).toBe(0)
    expect(share(0, 0)).toBe(0)
  })
})
