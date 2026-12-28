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
  category: 'maintenance' as const,
  description: 'Pump repair',
  amount: '1200',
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
      amount: 1200,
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
    // parse() throws when the agency expense is not valid.
    const agency = createExpenseSchema.parse(
      valid({ bearer_type: 'agency', owner_id: '', purpose: 'agency_cost' }),
    )
    expect(toCreateExpensePayload(agency)).toMatchObject({
      bearerId: undefined,
      propertyId: undefined,
      fundedBy: undefined,
      purpose: 'agency_cost',
    })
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

  it('refuses an amount or a tax too large to send exactly', () => {
    const huge = '99999999999999999999'
    expect(issues(valid({ amount: huge }))).toContain('amount:finance.validation.amountTooLarge')
    expect(issues(valid({ tax_amount: huge }))).toContain(
      'tax_amount:finance.validation.amountTooLarge',
    )
    expect(issues(valid({ amount: '999999999999' }))).toEqual([])
  })

  it('checks amounts, currency and dates', () => {
    expect(issues(valid({ amount: '' }))).toContain('amount:finance.validation.amountInvalid')
    expect(issues(valid({ amount: '0' }))).toContain('amount:finance.validation.amountInvalid')
    expect(issues(valid({ amount: '-5' }))).toContain('amount:finance.validation.amountInvalid')
    expect(issues(valid({ amount: '1.234' }))).toContain('amount:finance.validation.amountInvalid')
    expect(issues(valid({ tax_amount: 'abc' }))).toContain(
      'tax_amount:finance.validation.taxInvalid',
    )
    // XOF has no decimals; the euro has two, with a comma or a point.
    expect(issues(valid({ amount: '12,5' }))).toContain('amount:finance.validation.noDecimals')
    expect(issues(valid({ amount: '12,5', currency: 'EUR' }))).toEqual([])
    expect(issues(valid({ category: '' }))).toContain(
      'category:finance.validation.categoryRequired',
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

describe('the fields added for a renter and a payment', () => {
  it('books a renter expense on their lease, and needs one', () => {
    const renter = valid({ bearer_type: 'renter', owner_id: '' })
    expect(issues(renter)).toContain('lease_id:finance.validation.leaseRequired')
    const parsed = createExpenseSchema.parse({
      ...renter,
      lease_id: 'l-1',
      renter_id: 'r-1',
      property_id: 'p-1',
      unit_id: 'u-1',
    })
    expect(toCreateExpensePayload(parsed)).toMatchObject({
      bearerId: 'r-1',
      leaseId: 'l-1',
      propertyId: 'p-1',
      unitId: 'u-1',
      purpose: undefined,
      fundedBy: undefined,
    })
  })

  it('sends the vendor and payment fields, and no recipient name without a type', async () => {
    const calls = mockApi({ 'POST /expenses': ok({ id: 'ex-9' }) })
    const parsed = createExpenseSchema.parse(
      valid({
        vendor_id: 'v-1',
        channel: 'cash',
        payment_reference: ' PR-1 ',
        recipient_name: 'Someone',
      }),
    )
    await createExpense(toCreateExpensePayload(parsed))
    const body = calls.find((c) => c.route === 'POST /expenses')?.body
    expect(body).toMatchObject({
      vendor_id: 'v-1',
      channel: 'cash',
      payment_reference: 'PR-1',
    })
    expect(body).not.toHaveProperty('recipient_name')
    expect(body).not.toHaveProperty('unit_id')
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
async function chooseCategory(wrapper: Awaited<ReturnType<typeof mountAt>>['wrapper']) {
  await wrapper.get('[data-testid="expense-category-maintenance"]').trigger('click')
  await settle()
}
/** The form's main button, or Enter: the next step. */
async function next(wrapper: Awaited<ReturnType<typeof mountAt>>['wrapper']) {
  await wrapper.get('[data-testid="expense-form"]').trigger('submit')
  await settle()
}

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
    await next(wrapper)
    expect(wrapper.text()).toContain('Choose a category.')
    expect(wrapper.text()).toContain('Step 1 of 4')
    await chooseCategory(wrapper)
    await next(wrapper)
    await next(wrapper)
    expect(wrapper.text()).toContain('Choose an owner.')
    expect(wrapper.text()).toContain('Step 2 of 4')
    expect(calls.some((c) => c.route === 'POST /expenses')).toBe(false)
  })

  it('has no English step text in French', async () => {
    signedIn(['financial:create', 'owners:read'])
    const { wrapper } = await mountAt(PATH.replace('/en/', '/fr/'))
    await vi.waitFor(() => expect(wrapper.find('[data-testid="expense-form"]').exists()).toBe(true))
    await settle()
    expect(wrapper.text()).toContain('Étape 1 sur 4')
    expect(wrapper.text()).not.toContain('Step 1 of 4')
  })

  it('walks the steps, reviews, then records an agency expense', async () => {
    const calls = signedIn(['financial:create', 'owners:read'])
    const { wrapper } = await mountAt(PATH)
    await vi.waitFor(() => expect(wrapper.find('[data-testid="expense-form"]').exists()).toBe(true))
    // Nothing chosen yet: the side summary shows no made-up values or raw keys.
    const summary = () => wrapper.get('[data-testid="expense-summary"]').text()
    expect(summary()).toContain('What you enter appears here.')
    expect(summary()).not.toContain('owners.expenses')
    await chooseCategory(wrapper)
    expect(summary()).toContain('Maintenance')
    await next(wrapper)
    await wrapper.get('[data-testid="expense-bearer-agency"]').trigger('click')
    await settle()
    await next(wrapper)
    expect(wrapper.text()).toContain('Step 3 of 4')

    // What this step needs is asked before it is left.
    await next(wrapper)
    expect(wrapper.text()).toContain('Describe the expense.')
    expect(wrapper.text()).toContain('Enter an amount above 0')
    await wrapper.get('textarea').setValue('Office paper')
    await wrapper.get('input[inputmode="decimal"]').setValue('12.5')
    await next(wrapper)
    expect(wrapper.text()).toContain('This currency does not take that many decimals.')
    await wrapper.get('input[inputmode="decimal"]').setValue('5000')
    await next(wrapper)
    expect(wrapper.text()).toContain('Step 4 of 4')
    expect(wrapper.get('[data-testid="expense-review-description"]').text()).toBe('Office paper')
    expect(wrapper.get('[data-testid="expense-review-bearer"]').text()).toBe('Agency')
    expect(calls.some((c) => c.route === 'POST /expenses')).toBe(false)

    // Back to an earlier step keeps what was typed.
    await wrapper.get('[data-testid="expense-edit-details"]').trigger('click')
    await settle()
    expect(wrapper.get('textarea').element.value).toBe('Office paper')
    await next(wrapper)
    await wrapper.get('[data-testid="expense-form"]').trigger('submit')
    await vi.waitFor(() =>
      expect(calls.find((c) => c.route === 'POST /expenses')?.body).toMatchObject({
        bearer_type: 'agency',
        description: 'Office paper',
        amount: { amount: 5000, currency: 'XOF' },
      }),
    )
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
    // A preset owner lets the bearer step be left.
    await chooseCategory(wrapper)
    await next(wrapper)
    await next(wrapper)
    expect(wrapper.text()).toContain('Step 3 of 4')

    const bad = await mountAt(`${PATH}?owner=${encodeURIComponent('../x')}`)
    await vi.waitFor(() =>
      expect(bad.wrapper.find('[data-testid="expense-form"]').exists()).toBe(true),
    )
    await chooseCategory(bad.wrapper)
    await next(bad.wrapper)
    await next(bad.wrapper)
    expect(bad.wrapper.text()).toContain('Choose an owner.')
  })
})
