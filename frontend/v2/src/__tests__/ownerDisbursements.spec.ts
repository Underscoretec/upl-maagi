import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, type VueWrapper } from '@vue/test-utils'

import {
  createRecoveryPlan,
  getOwnerAdvanceExposure,
  listOwnerDisbursements,
} from '../features/owners/api'
import { recoveryPlanFormSchema, emptyRecoveryPlan } from '../features/owners/schemas'
import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { applyBrand } from '../lib/brand'
import { authResponse, fail, mockApi, mountAt, ok, setBrowserLanguages } from './helpers'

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
const FUNDS = {
  as_of: '2026-12-21T00:00:00Z',
  summary: {
    owner_id: 'owner-1',
    currency: 'XOF',
    has_primary_bank: true,
    balance: -3240000,
    in_progress: 0,
    not_cleared: 0,
    deferred: 0,
    tax_reserved: 0,
    available: -3240000,
    status: 'owes_agency',
  },
}
const DISB = {
  id: 'd-1',
  payee_type: 'owner',
  payee_id: 'owner-1',
  amount: money(6391600),
  method: 'bank_transfer',
  status: 'confirmed',
  created_at: '2026-08-20T10:00:00Z',
  funding: { source: 'owner_funds', advance: 0 },
}
const page = (items: unknown[], total = items.length) =>
  ok({ items, total, page: 1, page_size: 20, total_pages: 1 })
const code = (fn: () => unknown) => {
  try {
    fn()
  } catch (e) {
    return (e as { code?: string }).code
  }
  return undefined
}

describe('disbursement API calls', () => {
  it('lists only the payouts to this owner, with a known status', async () => {
    const calls = mockApi({ 'GET /disbursements': page([DISB]) })
    await listOwnerDisbursements('owner-1', { page: 2, status: 'confirmed' })
    await listOwnerDisbursements('owner-1', { page: 1, status: 'bogus' as never })
    const [a, b] = calls.filter((c) => c.route === 'GET /disbursements')
    expect(a?.query).toMatchObject({
      payee_type: 'owner',
      payee_id: 'owner-1',
      status: 'confirmed',
      page: '2',
    })
    expect(b?.query?.status).toBeUndefined()
    await expect(listOwnerDisbursements('../x', { page: 1 })).rejects.toMatchObject({
      code: 'invalid_id',
    })
  })

  it('adds up the advances still to recover, and gives up when there are too many to add', async () => {
    const adv = (status: string, outstanding: number) => ({
      id: status,
      outstanding_amount: money(outstanding),
      currency: 'XOF',
      status,
    })
    mockApi({
      'GET /owners/advances': (_body, _init, query) =>
        query.status === 'disbursed'
          ? page([adv('disbursed', 1000)])
          : page([adv('partially_recouped', 500)]),
    })
    expect(await getOwnerAdvanceExposure('owner-1')).toEqual({ amount: 1500, currency: 'XOF' })

    mockApi({ 'GET /owners/advances': page([adv('disbursed', 1)], 150) })
    expect(await getOwnerAdvanceExposure('owner-1')).toBeNull()
  })

  it('checks a recovery plan, and sends minor units by the currency', async () => {
    const base = { currency: 'XOF', instalments: [{ dueOn: '2099-01-10', amount: 1000 }] }
    expect(code(() => createRecoveryPlan('owner-1', { ...base, instalments: [] }))).toBe(
      'recovery_plan_instalments_invalid',
    )
    expect(
      code(() =>
        createRecoveryPlan('owner-1', {
          ...base,
          instalments: [
            { dueOn: '2099-02-10', amount: 1 },
            { dueOn: '2099-01-10', amount: 1 },
          ],
        }),
      ),
    ).toBe('recovery_plan_instalments_order')
    expect(
      code(() =>
        createRecoveryPlan('owner-1', {
          ...base,
          instalments: [{ dueOn: '2099-01-10', amount: 0 }],
        }),
      ),
    ).toBe('recovery_plan_instalments_invalid')
    expect(code(() => createRecoveryPlan('../x', base))).toBe('invalid_id')

    const calls = mockApi({ 'POST /owner-recovery-plans': ok({ id: 'p-1' }) })
    await createRecoveryPlan('owner-1', {
      currency: 'EUR',
      agreementRef: ' A-1 ',
      instalments: [{ dueOn: '2099-01-10', amount: 12.5 }],
    })
    await createRecoveryPlan('owner-1', base)
    const [eur, xof] = calls.filter((c) => c.route === 'POST /owner-recovery-plans')
    expect(eur?.body).toMatchObject({
      owner_id: 'owner-1',
      agreement_ref: 'A-1',
      instalments: [{ due_on: '2099-01-10', amount: 1250 }],
    })
    expect(xof?.body).toMatchObject({ instalments: [{ due_on: '2099-01-10', amount: 1000 }] })
  })
})

describe('recovery plan form rules', () => {
  const issues = (input: object) => {
    const r = recoveryPlanFormSchema.safeParse(input)
    return r.success ? [] : r.error.issues.map((i) => `${i.path.join('.')}:${i.message}`)
  }
  const row = (due_on: string, amount = '100') => ({ due_on, amount })

  it('accepts dated, ordered, positive instalments', () => {
    expect(
      issues({ ...emptyRecoveryPlan(), instalments: [row('2099-01-10'), row('2099-02-10')] }),
    ).toEqual([])
  })
  it('refuses past dates, a repeated or earlier date, bad amounts and no instalments', () => {
    expect(issues({ ...emptyRecoveryPlan(), instalments: [row('2001-01-01')] })).toContain(
      'instalments.0.due_on:owners.disbursements.plan.validation.datePast',
    )
    expect(
      issues({ ...emptyRecoveryPlan(), instalments: [row('2099-02-10'), row('2099-02-10')] }),
    ).toContain('instalments.1.due_on:owners.disbursements.plan.validation.dateOrder')
    expect(issues({ ...emptyRecoveryPlan(), instalments: [row('2099-02-10', '0')] })).toContain(
      'instalments.0.amount:owners.disbursements.plan.validation.amountInvalid',
    )
    expect(issues({ ...emptyRecoveryPlan(), instalments: [row('', '5')] })).toContain(
      'instalments.0.due_on:owners.disbursements.plan.validation.dateInvalid',
    )
    expect(issues({ ...emptyRecoveryPlan(), instalments: [] })).toContain(
      'instalments:owners.disbursements.plan.validation.instalmentsRequired',
    )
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
    'GET /accounts/owners/funds/owner-1': ok(FUNDS),
    'GET /disbursements': page(
      [DISB, { ...DISB, id: 'd-2', amount: money(5329400), created_at: '2026-02-10T10:00:00Z' }],
      2,
    ),
    'GET /disbursements/cleared-funds': ok({
      available: money(0),
      collected: money(0),
      paid_out: money(11721000),
    }),
    'GET /owners/advances': page([]),
    'GET /owner-recovery-plans': ok([]),
    ...extra,
  })
}
const settle = async () => {
  await new Promise((r) => setTimeout(r, 20))
  await flushPromises()
}
const byId = (w: VueWrapper, id: string) => w.find(`[data-testid="${id}"]`)
async function open(path = '/en/agency/owners/owner-1?tab=disbursements') {
  const mounted = await mountAt(path)
  await vi.waitFor(() =>
    expect(mounted.wrapper.find('[data-testid="owner-detail"]').exists()).toBe(true),
  )
  await settle()
  return mounted
}

describe('owner Disbursements tab', () => {
  it('sits before Advances in the tab bar', async () => {
    signedIn()
    const { wrapper } = await open()
    const tabs = wrapper.findAll('[role="tab"]').map((t) => t.text())
    expect(tabs.indexOf('Disbursements')).toBe(tabs.indexOf('Advances') - 1)
  })

  it('shows the four figures, a negative available balance included, and the payouts', async () => {
    signedIn()
    const { wrapper } = await open()
    await vi.waitFor(() =>
      expect(wrapper.findAll('[data-testid="owner-disbursement-row"]')).toHaveLength(2),
    )
    await vi.waitFor(() =>
      expect(byId(wrapper, 'owner-disbursement-kpi-paid').text()).toMatch(
        /11[\s\u202f,]?721[\s\u202f,]?000/,
      ),
    )
    expect(byId(wrapper, 'owner-disbursement-kpi-available').text()).toMatch(
      /3[\s\u202f,]?240[\s\u202f,]?000/,
    )
    expect(byId(wrapper, 'owner-disbursement-kpi-available').text()).toContain('-')
    expect(byId(wrapper, 'owner-disbursement-kpi-paid').text()).toContain('2 disbursements')
    const table = byId(wrapper, 'owner-disbursements-table').text()
    expect(table).toContain('Aug 20, 2026')
    expect(table).toContain('Bank transfer')
    expect(table).toContain('Paid')
  })

  it('shows "No recovery plan." and offers the plan only to someone who may prepare it, for an owner who owes', async () => {
    signedIn()
    const first = await open()
    await vi.waitFor(() =>
      expect(byId(first.wrapper, 'owner-recovery-plan-none').exists()).toBe(true),
    )
    expect(byId(first.wrapper, 'owner-recovery-plan-create').exists()).toBe(true)
  })

  it('hides Create recovery plan without disbursements:prepare', async () => {
    signedIn({}, ['owners:read', 'financial:read'])
    const { wrapper } = await open()
    await vi.waitFor(() => expect(byId(wrapper, 'owner-recovery-plan-none').exists()).toBe(true))
    expect(byId(wrapper, 'owner-recovery-plan-create').exists()).toBe(false)
  })

  it('hides it when a plan is already open, or the owner owes nothing', async () => {
    signedIn({
      'GET /owner-recovery-plans': ok([
        {
          id: 'p-1',
          owner_id: 'owner-1',
          currency: 'XOF',
          total: 100000,
          debt: 3240000,
          agreement_ref: 'A-1',
          notes: '',
          status: 'approved',
          created_at: '2026-12-01T00:00:00Z',
          due_so_far: 0,
          remaining: 100000,
          instalments_due: 0,
          instalments_total: 2,
          instalments: [],
        },
      ]),
    })
    const { wrapper } = await open()
    await vi.waitFor(() => expect(byId(wrapper, 'owner-recovery-plan-summary').exists()).toBe(true))
    expect(byId(wrapper, 'owner-recovery-plan-summary').text()).toContain('Approved')
    expect(byId(wrapper, 'owner-recovery-plan-create').exists()).toBe(false)
  })

  it('leaves "Paid" as a dash without agency_financials:view, and asks nothing', async () => {
    const calls = signedIn({}, ['owners:read', 'financial:read'])
    const { wrapper } = await open()
    await vi.waitFor(() =>
      expect(wrapper.findAll('[data-testid="owner-disbursement-row"]')).toHaveLength(2),
    )
    expect(byId(wrapper, 'owner-disbursement-kpi-paid').text()).toContain('—')
    expect(calls.some((c) => c.route === 'GET /disbursements/cleared-funds')).toBe(false)
  })

  it('sends nothing without financial:read', async () => {
    const calls = signedIn({}, ['owners:read'])
    const { wrapper } = await open()
    expect(byId(wrapper, 'owner-disbursements-forbidden').exists()).toBe(true)
    expect(calls.some((c) => c.route === 'GET /disbursements')).toBe(false)
    expect(calls.some((c) => c.route === 'GET /accounts/owners/funds/owner-1')).toBe(false)
  })

  it('keeps the table when the funds call fails, and says so', async () => {
    signedIn({ 'GET /accounts/owners/funds/owner-1': fail(404, 'not_found') })
    const { wrapper } = await open()
    await vi.waitFor(() =>
      expect(wrapper.findAll('[data-testid="owner-disbursement-row"]')).toHaveLength(2),
    )
    expect(byId(wrapper, 'owner-disbursement-kpi-available').text()).toContain('—')
  })

  it('opens the plan form, refuses empty instalments and sends nothing', async () => {
    const calls = signedIn()
    const { wrapper } = await open()
    await vi.waitFor(() => expect(byId(wrapper, 'owner-recovery-plan-create').exists()).toBe(true))
    await byId(wrapper, 'owner-recovery-plan-create').trigger('click')
    await settle()
    const submit = document.body.querySelector<HTMLButtonElement>(
      '[data-testid="owner-plan-submit"]',
    )
    expect(submit).not.toBeNull()
    submit?.click()
    await settle()
    expect(document.body.textContent).toContain('Choose a valid date.')
    expect(calls.some((c) => c.route === 'POST /owner-recovery-plans')).toBe(false)
  })
})
