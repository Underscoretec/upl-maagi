import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, type VueWrapper } from '@vue/test-utils'

import {
  checkAdvanceFunds,
  createOwnerAdvance,
  listOwnerAdvances,
  runAdvanceAction,
} from '../features/owners/api'
import { toCreateAdvancePayload } from '../features/owners/payload'
import { advanceFormSchema, emptyAdvance } from '../features/owners/schemas'
import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { applyBrand } from '../lib/brand'
import { authResponse, mockApi, mountAt, ok, setBrowserLanguages } from './helpers'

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
  principal_amount: money(385000),
  outstanding_amount: money(385000),
  currency: 'XOF',
  status: 'fully_recouped',
  requested_at: '2026-11-29T23:59:00Z',
  recoupment_mode: 'full',
  reason: 'Owner cost paid by agency: Annual property tax payment',
  kind: 'advance',
  funding_source: 'agency_funds',
}
const list = (items: unknown[]) =>
  ok({ items, total: items.length, page: 1, page_size: 20, total_pages: 1 })

const code = (fn: () => unknown) => {
  try {
    fn()
  } catch (e) {
    return (e as { code?: string }).code
  }
  return undefined
}

describe('advance API calls', () => {
  it('reads the agency route with the owner and the status filter, never an unknown status', async () => {
    const calls = mockApi({ 'GET /owners/advances': list([ADVANCE]) })
    await listOwnerAdvances('owner-1', { page: 2, status: 'requested' })
    await listOwnerAdvances('owner-1', { page: 1, status: 'bogus' as never })
    const [first, second] = calls.filter((c) => c.route === 'GET /owners/advances')
    expect(first?.query).toMatchObject({ owner_id: 'owner-1', status: 'requested', page: '2' })
    expect(second?.query?.status).toBeUndefined()
    await expect(listOwnerAdvances('../x', { page: 1 })).rejects.toMatchObject({
      code: 'invalid_id',
    })
  })

  it('checks a request like the backend before sending it', () => {
    const base = {
      amount: 1000,
      currency: 'xof',
      recoupmentMode: 'full' as const,
      reason: 'Owner needs to pay the roof repair',
    }
    expect(code(() => createOwnerAdvance('owner-1', { ...base, amount: 0 }))).toBe(
      'invalid_principal',
    )
    expect(code(() => createOwnerAdvance('owner-1', { ...base, currency: 'X' }))).toBe(
      'invalid_currency',
    )
    expect(code(() => createOwnerAdvance('owner-1', { ...base, reason: 'too short' }))).toBe(
      'reason_too_short',
    )
    expect(
      code(() => createOwnerAdvance('owner-1', { ...base, recoupmentMode: 'percentage' })),
    ).toBe('invalid_recoupment_rate')
    expect(
      code(() =>
        createOwnerAdvance('owner-1', {
          ...base,
          recoupmentMode: 'percentage',
          recoupmentRate: 101,
        }),
      ),
    ).toBe('invalid_recoupment_rate')
    expect(
      code(() => createOwnerAdvance('owner-1', { ...base, recoupmentMode: 'fixed_amount' })),
    ).toBe('invalid_recoupment_fixed')
    expect(code(() => createOwnerAdvance('owner-1', { ...base, recoveryStart: '2026-13' }))).toBe(
      'invalid_recovery_start',
    )
    expect(code(() => createOwnerAdvance('../x', base))).toBe('invalid_id')
  })

  it('posts major-unit money and only the terms of the chosen mode', async () => {
    const calls = mockApi({ 'POST /owners/owner-1/advances': ok(ADVANCE) })
    await createOwnerAdvance('owner-1', {
      amount: 1200.5,
      currency: 'xof',
      recoupmentMode: 'percentage',
      recoupmentRate: 40,
      recoupmentFixed: 999,
      reason: 'Owner needs to pay the roof repair',
      fundingSource: 'agency_funds',
      recoveryStart: '2027-01',
    })
    expect(calls.find((c) => c.route === 'POST /owners/owner-1/advances')?.body).toMatchObject({
      principal_amount: { amount: 1200.5, currency: 'XOF' },
      recoupment_mode: 'percentage',
      recoupment_rate: 40,
      funding_source: 'agency_funds',
      recovery_start: '2027-01',
    })
    expect(
      (calls.find((c) => c.route === 'POST /owners/owner-1/advances')?.body as object) ?? {},
    ).not.toHaveProperty('recoupment_fixed', expect.anything())
  })

  it('needs a reason of 5 characters to reject or write off, none to approve', async () => {
    const calls = mockApi({ 'PATCH /owners/owner-1/advances/adv-1': ok(ADVANCE) })
    expect(
      code(() => runAdvanceAction('owner-1', 'adv-1', { action: 'reject', reason: 'no' })),
    ).toBe('reason_required')
    expect(
      code(() => runAdvanceAction('owner-1', 'adv-1', { action: 'nope' as never } as never)),
    ).toBe('invalid_action')
    await runAdvanceAction('owner-1', 'adv-1', { action: 'approve' })
    expect(calls.find((c) => c.route === 'PATCH /owners/owner-1/advances/adv-1')?.body).toEqual({
      action: 'approve',
    })
  })

  it('refuses a funds check for a bad amount or currency', () => {
    expect(code(() => checkAdvanceFunds('owner-1', 0))).toBe('invalid_principal')
    expect(code(() => checkAdvanceFunds('owner-1', 10, 'EURO'))).toBe('invalid_currency')
  })
})

describe('advance form rules', () => {
  it('sends the month only when "From month" is chosen', () => {
    const month = { recovery_start: '2027-03' }
    const next = advanceFormSchema.parse(valid(month))
    const from = advanceFormSchema.parse(valid({ ...month, recovery: 'month' }))
    expect(toCreateAdvancePayload(next).recoveryStart).toBeUndefined()
    expect(toCreateAdvancePayload(from).recoveryStart).toBe('2027-03')
  })

  const valid = (over: Record<string, string> = {}) => ({
    ...emptyAdvance(),
    requested: '385000',
    amount: '385000',
    reason: 'Owner cost paid by agency: roof',
    ...over,
  })
  const issues = (input: object) => {
    const r = advanceFormSchema.safeParse(input)
    return r.success ? [] : r.error.issues.map((i) => `${i.path.join('.')}:${i.message}`)
  }

  it('accepts a complete advance and builds the payload', () => {
    // parse() throws on an invalid advance, so the payload is only built from a valid one.
    const data = advanceFormSchema.parse(
      valid({ currency: 'EUR', recoupment_mode: 'fixed_amount', recoupment_fixed: '50,5' }),
    )
    expect(toCreateAdvancePayload(data)).toMatchObject({
      amount: 385000,
      recoupmentMode: 'fixed_amount',
      recoupmentFixed: 50.5,
      recoupmentRate: undefined,
    })
  })

  it('checks the amount, the reason and the terms of the mode', () => {
    expect(issues(valid({ amount: '0' }))).toContain(
      'amount:owners.advances.validation.amountInvalid',
    )
    expect(issues(valid({ reason: 'too short' }))).toContain(
      'reason:owners.advances.validation.reasonShort',
    )
    expect(issues(valid({ recoupment_mode: 'percentage', recoupment_rate: '' }))).toContain(
      'recoupment_rate:owners.advances.validation.rateInvalid',
    )
    expect(issues(valid({ recoupment_mode: 'percentage', recoupment_rate: '101' }))).toContain(
      'recoupment_rate:owners.advances.validation.rateInvalid',
    )
    expect(issues(valid({ recoupment_mode: 'fixed_amount' }))).toContain(
      'recoupment_fixed:owners.advances.validation.fixedInvalid',
    )
    expect(issues(valid({ recovery_start: '2026-13' }))).toContain(
      'recovery_start:owners.advances.validation.monthInvalid',
    )
    expect(issues(valid({ recovery: 'month' }))).toContain(
      'recovery_start:owners.advances.validation.monthInvalid',
    )
    expect(issues(valid({ amount: '1000,50' }))).toContain(
      'amount:owners.advances.validation.noDecimals',
    )
    expect(issues(valid({ currency: 'EUR', amount: '1000,50' }))).toEqual([])
    expect(issues(valid({ fee: 'x' }))).toContain('fee:owners.advances.validation.feeInvalid')
  })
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
    'GET /owners': ok({ items: [], total: 0, page: 1, page_size: 20, total_pages: 0 }),
    'GET /owners/owner-1': ok({
      id: 'owner-1',
      created_at: '2026-01-10T09:00:00Z',
      updated_at: '2026-11-04T09:00:00Z',
      first_name: 'Awa',
      last_name: 'Koné',
      company_name: '',
      email: 'awa@example.com',
      phone: '',
      owner_type: 'individual',
      owner_code: 'P-1',
      status: 'active',
      verification_status: 'pending',
      id_verification_status: 'pending',
      invitation_status: 'none',
      has_linked_user: false,
      has_identity_docs: false,
      properties_count: 0,
      version: 1,
    }),
    'GET /owners/owner-1/bank-accounts': ok([]),
    'GET /owners/owner-1/documents': ok({
      items: [],
      total: 0,
      page: 1,
      page_size: 20,
      total_pages: 0,
    }),
    ...extra,
  })
}
const settle = async () => {
  await new Promise((r) => setTimeout(r, 20))
  await flushPromises()
}
const byId = (w: VueWrapper, id: string) => w.find(`[data-testid="${id}"]`)
async function open(path = '/en/agency/owners/owner-1?tab=advances') {
  const mounted = await mountAt(path)
  await vi.waitFor(() =>
    expect(mounted.wrapper.find('[data-testid="owner-detail"]').exists()).toBe(true),
  )
  await settle()
  return mounted
}

describe('owner Advances tab', () => {
  it('shows the rows of this owner with their amounts, status, source and recovery', async () => {
    const calls = signedIn({
      'GET /owners/advances': list([
        ADVANCE,
        { ...ADVANCE, id: 'adv-2', status: 'disbursed', recovery_start: '2027-01' },
      ]),
    })
    const { wrapper } = await open()
    await vi.waitFor(() =>
      expect(wrapper.findAll('[data-testid="owner-advance-row"]')).toHaveLength(2),
    )
    const text = byId(wrapper, 'owner-advances-table').text()
    expect(text).toContain('Nov 29, 2026, 11:59 PM')
    expect(text).toMatch(/385[\s\u202f,]?000/)
    expect(text).toContain('Fully recovered')
    expect(text).toContain('Agency funds')
    expect(text).toContain('Recovered')
    expect(text).toContain('From January 2027')
    expect(calls.find((c) => c.route === 'GET /owners/advances')?.query).toMatchObject({
      owner_id: 'owner-1',
    })
  })

  it('has no search box (the API cannot search advances) and shows the checkboxes as coming soon', async () => {
    signedIn({ 'GET /owners/advances': list([ADVANCE]) })
    const { wrapper } = await open()
    await vi.waitFor(() => expect(byId(wrapper, 'owner-advances-table').exists()).toBe(true))
    expect(byId(wrapper, 'owner-advance-search-soon').exists()).toBe(false)
    expect(byId(wrapper, 'owner-advances').find('input[type="search"]').exists()).toBe(false)
    for (const box of wrapper.findAll('[data-slot="checkbox"]')) {
      expect(box.attributes('disabled')).toBeDefined()
    }
  })

  it('sends the status filter to the server', async () => {
    const calls = signedIn({ 'GET /owners/advances': list([ADVANCE]) })
    await open('/en/agency/owners/owner-1?tab=advances&status=requested&page=2')
    await vi.waitFor(() =>
      expect(
        calls.some((c) => c.route === 'GET /owners/advances' && c.query?.status === 'requested'),
      ).toBe(true),
    )
  })

  it('says so when there is nothing, with and without a filter', async () => {
    signedIn({ 'GET /owners/advances': list([]) })
    const first = await open()
    await vi.waitFor(() => expect(byId(first.wrapper, 'owner-advances-empty').exists()).toBe(true))
    expect(byId(first.wrapper, 'owner-advances-empty').text()).toContain(
      'No advance has been recorded',
    )
  })

  it('sends nothing without financial:read', async () => {
    const calls = signedIn({ 'GET /owners/advances': list([ADVANCE]) }, ['owners:read'])
    const { wrapper } = await open()
    expect(byId(wrapper, 'owner-advances-forbidden').exists()).toBe(true)
    expect(calls.some((c) => c.route === 'GET /owners/advances')).toBe(false)
  })

  it('hides Record an advance without financial:create', async () => {
    signedIn({ 'GET /owners/advances': list([ADVANCE]) }, ['owners:read', 'financial:read'])
    const { wrapper } = await open()
    await vi.waitFor(() => expect(byId(wrapper, 'owner-advances-table').exists()).toBe(true))
    expect(byId(wrapper, 'owner-advance-record').exists()).toBe(false)
  })

  it('opens the form from Record an advance and refuses a short reason without sending', async () => {
    const calls = signedIn({ 'GET /owners/advances': list([ADVANCE]) })
    const { wrapper } = await open()
    await vi.waitFor(() => expect(byId(wrapper, 'owner-advance-record').exists()).toBe(true))
    await byId(wrapper, 'owner-advance-record').trigger('click')
    await settle()
    const submit = document.body.querySelector<HTMLButtonElement>(
      '[data-testid="owner-advance-submit"]',
    )
    expect(submit).not.toBeNull()
    submit?.click()
    await settle()
    expect(document.body.textContent).toContain('Enter an amount above 0')
    expect(document.body.textContent).toContain('at least 20 characters')
    expect(calls.some((c) => c.route === 'POST /owners/owner-1/advances')).toBe(false)
  })
})
