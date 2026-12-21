import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import { createExpense } from '../features/finance/api'
import { toCreateExpensePayload } from '../features/finance/payload'
import { createExpenseSchema, emptyCreateExpense } from '../features/finance/schemas'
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

const valid = (over: Record<string, string> = {}) => ({
  ...emptyCreateExpense(),
  owner_id: 'owner-1',
  description: 'Pump repair',
  amount: '1200,5',
  ...over,
})
const issues = (input: object) => {
  const r = createExpenseSchema.safeParse(input)
  return r.success ? [] : r.error.issues.map((i) => `${i.path.join('.')}:${i.message}`)
}

describe('new expense form rules', () => {
  it('accepts a complete owner expense and builds the POST fields', () => {
    const r = createExpenseSchema.safeParse(valid({ tax_amount: '10', reference: ' R1 ' }))
    expect(r.success).toBe(true)
    if (!r.success) return
    expect(toCreateExpensePayload(r.data)).toMatchObject({
      bearerType: 'owner',
      bearerId: 'owner-1',
      amount: 1200.5,
      taxAmount: 10,
      reference: 'R1',
      purpose: undefined,
      fundedBy: undefined,
    })
  })

  it('needs an owner for owner and pass-through, not for the agency', () => {
    expect(issues(valid({ owner_id: '' }))).toContain('owner_id:finance.validation.ownerRequired')
    expect(issues(valid({ bearer_type: 'passthrough', owner_id: '' }))).toContain(
      'owner_id:finance.validation.ownerRequired',
    )
    const agency = createExpenseSchema.safeParse(
      valid({ bearer_type: 'agency', owner_id: '', purpose: 'agency_cost' }),
    )
    expect(agency.success).toBe(true)
    if (agency.success) {
      expect(toCreateExpensePayload(agency.data)).toMatchObject({
        bearerId: undefined,
        propertyId: undefined,
        fundedBy: undefined,
        purpose: 'agency_cost',
      })
    }
  })

  it('refuses a purpose or funding source that does not fit the bearer', () => {
    expect(issues(valid({ bearer_type: 'agency', owner_id: '', purpose: 'owner_cost' }))).toContain(
      'purpose:finance.validation.purposeMismatch',
    )
    expect(issues(valid({ purpose: 'agency_cost' }))).toContain(
      'purpose:finance.validation.purposeMismatch',
    )
    expect(
      issues(valid({ bearer_type: 'agency', owner_id: '', funded_by: 'owner_funds' })),
    ).toContain('funded_by:finance.validation.fundingMismatch')
  })

  it('checks amounts, currency and dates', () => {
    expect(issues(valid({ amount: '' }))).toContain('amount:finance.validation.amountInvalid')
    expect(issues(valid({ amount: '0' }))).toContain('amount:finance.validation.amountInvalid')
    expect(issues(valid({ amount: '-5' }))).toContain('amount:finance.validation.amountInvalid')
    expect(issues(valid({ amount: '1.234' }))).toContain('amount:finance.validation.amountInvalid')
    expect(issues(valid({ tax_amount: 'abc' }))).toContain(
      'tax_amount:finance.validation.taxInvalid',
    )
    expect(issues(valid({ currency: 'XO' }))).toContain(
      'currency:finance.validation.currencyInvalid',
    )
    expect(issues(valid({ incurred_date: '2026-02-31' }))).toContain(
      'incurred_date:finance.validation.dateInvalid',
    )
    expect(issues(valid({ incurred_date: '2999-01-01' }))).toContain(
      'incurred_date:finance.validation.dateFuture',
    )
    expect(issues(valid({ incurred_date: '2026-05-10', due_date: '2026-05-01' }))).toContain(
      'due_date:finance.validation.dueBeforeIncurred',
    )
    expect(issues(valid({ description: '   ' }))).toContain(
      'description:finance.validation.descriptionRequired',
    )
    expect(issues(valid({ description: 'x'.repeat(2001) }))).toContain(
      'description:finance.validation.tooLong',
    )
  })
})

describe('createExpense', () => {
  const base = {
    bearerType: 'owner' as const,
    bearerId: 'owner-1',
    category: 'repair',
    description: 'Pump',
    amount: 100,
    currency: 'xof',
    incurredDate: '2026-12-01',
  }
  const code = (fn: () => unknown) => {
    try {
      fn()
    } catch (e) {
      return (e as { code?: string }).code
    }
    return undefined
  }

  it('refuses what the backend would refuse, without sending', () => {
    expect(code(() => createExpense({ ...base, bearerId: undefined }))).toBe('bearer_required')
    expect(code(() => createExpense({ ...base, bearerType: 'agency' }))).toBe('bearer_not_allowed')
    expect(code(() => createExpense({ ...base, amount: 0 }))).toBe('invalid_amount')
    expect(code(() => createExpense({ ...base, currency: 'X' }))).toBe('invalid_currency')
    expect(code(() => createExpense({ ...base, category: 'nope' }))).toBe('invalid_category')
    expect(code(() => createExpense({ ...base, bearerId: '../x' }))).toBe('invalid_id')
    expect(code(() => createExpense({ ...base, purpose: 'agency_cost' }))).toBe(
      'purpose_bearer_mismatch',
    )
    expect(
      code(() =>
        createExpense({
          ...base,
          bearerType: 'agency',
          bearerId: undefined,
          fundedBy: 'owner_funds',
        }),
      ),
    ).toBe('funded_by_not_owner_share')
    expect(code(() => createExpense({ ...base, incurredDate: 'yesterday' }))).toBe(
      'invalid_incurred_date',
    )
  })

  it('posts major-unit money, with the bearer and an upper-case currency', async () => {
    const calls = mockApi({ 'POST /expenses': ok({ id: 'ex-9' }) })
    await createExpense({ ...base, taxAmount: 5, propertyId: 'p-1' })
    expect(calls.find((c) => c.route === 'POST /expenses')?.body).toMatchObject({
      bearer_type: 'owner',
      bearer_id: 'owner-1',
      property_id: 'p-1',
      amount: { amount: 100, currency: 'XOF' },
      tax_amount: { amount: 5, currency: 'XOF' },
    })
  })
})

function signedIn(permissions: string[]) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  const role = {
    name: 'Agency Administrator',
    slug: 'agency_admin',
    ui_profile: 'agency_dashboard',
    permissions: permissions.map((slug) => ({ slug })),
  }
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role: role })),
    'GET /owners': ok({ items: [], total: 0, page: 1, page_size: 100, total_pages: 0 }),
    'POST /expenses': ok({ id: 'ex-9' }),
  })
}
const settle = async () => {
  await new Promise((r) => setTimeout(r, 20))
  await flushPromises()
}
const PATH = '/en/agency/finance/expenses/new'

describe('new expense page', () => {
  it('is refused without financial:create', async () => {
    const calls = signedIn(['financial:read', 'owners:read'])
    const { wrapper } = await mountAt(PATH)
    await settle()
    expect(wrapper.find('[data-testid="expense-form"]').exists()).toBe(false)
    expect(calls.some((c) => c.route === 'GET /owners')).toBe(false)
  })

  it('shows the form, and sends nothing while it is incomplete', async () => {
    const calls = signedIn(['financial:create', 'owners:read'])
    const { wrapper } = await mountAt(PATH)
    await vi.waitFor(() => expect(wrapper.find('[data-testid="expense-form"]').exists()).toBe(true))
    await wrapper.find('[data-testid="expense-form-submit"]').trigger('click')
    await settle()
    expect(calls.some((c) => c.route === 'POST /expenses')).toBe(false)
    expect(wrapper.text()).toContain('Choose an owner.')
    expect(wrapper.text()).toContain('Describe the expense.')
    expect(wrapper.text()).toContain('Enter an amount above 0')
  })

  it('does not ask for owners without owners:read, and says why', async () => {
    const calls = signedIn(['financial:create'])
    const { wrapper } = await mountAt(PATH)
    await vi.waitFor(() => expect(wrapper.find('[data-testid="expense-form"]').exists()).toBe(true))
    await settle()
    expect(calls.some((c) => c.route === 'GET /owners')).toBe(false)
    expect(wrapper.find('[data-testid="expense-owner-error"]').text()).toContain('owners:read')
  })
})

describe('new expense page from an owner', () => {
  it('opens with the owner of ?owner= chosen, ignoring a malformed id', async () => {
    signedIn(['financial:create', 'owners:read'])
    const { wrapper } = await mountAt(`${PATH}?owner=owner-1`)
    await vi.waitFor(() => expect(wrapper.find('[data-testid="expense-form"]').exists()).toBe(true))
    await settle()
    // Required-owner error does not appear for a preset owner on submit.
    await wrapper.find('[data-testid="expense-form-submit"]').trigger('click')
    await settle()
    expect(wrapper.text()).not.toContain('Choose an owner.')

    const bad = await mountAt(`${PATH}?owner=${encodeURIComponent('../x')}`)
    await vi.waitFor(() =>
      expect(bad.wrapper.find('[data-testid="expense-form"]').exists()).toBe(true),
    )
    await bad.wrapper.find('[data-testid="expense-form-submit"]').trigger('click')
    await settle()
    expect(bad.wrapper.text()).toContain('Choose an owner.')
  })
})
