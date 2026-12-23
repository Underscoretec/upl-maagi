import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, type VueWrapper } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { createLeaseErrorKey } from '../features/leases/api'
import { firstInvoiceLineLabel } from '../features/leases/display'
import { leaseRelease } from '../features/leases/release'
import {
  defaultEndDate,
  leaseDateLimits,
  leaseFormSchema,
  monthBefore,
  emptyLeaseForm,
  termMonths,
  toCreateLeasePayload,
  type LeaseFormValues,
} from '../features/leases/create/schema'
import type { ApiFirstInvoicePreview } from '../features/leases/types'
import type { ApiEngagement } from '../features/engagements/types'
import { applyBrand } from '../lib/brand'
import { ApiError } from '../lib/api'
import { formatMoney } from '../lib/format'
import { i18n } from '../i18n'
import {
  authResponse,
  lastCall,
  mockApi,
  mountAt,
  ok,
  router,
  setBrowserLanguages,
  type ApiCall,
} from './helpers'

beforeEach(() => {
  // The forms' date rules count from today: a fixed day keeps these tests true.
  vi.useFakeTimers({ toFake: ['Date'] })
  vi.setSystemTime(new Date('2026-12-22T09:00:00Z'))
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})

afterEach(() => {
  vi.useRealTimers()
  leaseRelease.newRenterInline = false
  applyBrand(null)
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const fcfa = (amount: number) => formatMoney({ amount, currency: 'XOF' }, 'en')

// Invented places and people (docs/DEVELOPMENT_GUIDE.md §16).
const ENGAGEMENT: ApiEngagement = {
  id: 'eng-1',
  reference: 'ENG-0001',
  property_id: 'property-1',
  owner_id: 'owner-1',
  engagement_type: 'rental',
  status: 'active',
  commission_type: 'percent',
  commission_rate: 10,
  property_title: 'Résidence Test',
  property_city: 'Abidjan',
  owner_name: 'Aya Test',
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z',
}
const UNIT = {
  id: 'unit-1',
  unit_number: 'B2',
  unit_type: 'apartment',
  bedrooms: 2,
  bathrooms: 1,
  status: 'available',
}
const COMPANY = {
  id: 'renter-2',
  renter_code: 'RNT-0002',
  renter_type: 'company',
  full_name: 'Société Test SARL',
  company_name: 'Société Test SARL',
  email: 'compta@example.com',
  phone: '+2250700000001',
  status: 'active',
}
const RENTER = {
  id: 'renter-1',
  renter_code: 'RNT-0001',
  renter_type: 'individual',
  full_name: 'Kouassi Yao',
  first_name: 'Kouassi',
  last_name: 'Yao',
  email: 'kouassi@example.com',
  phone: '+2250700000000',
  status: 'active',
}

const RULES = {
  billing_role: 'first',
  rules_only: true,
  currency: 'XOF',
  deposit_months: 2,
  prepaid_months: 2,
  profile_rules: [
    { name: 'frequency', value: 'monthly', level: 'country' },
    { name: 'due_day', value: 1, level: 'country' },
  ],
  fee_rules: [
    {
      code: 'stamp_duty',
      kind: 'fixed_per_unit',
      amount: '500',
      applies_here: true,
      in_fee_codes: true,
      operator_input: false,
      quantity: 15,
      applied: true,
    },
  ],
  lines: null,
  total_minor: 0,
} satisfies ApiFirstInvoicePreview & Record<string, unknown>

/** The first invoice the agency's rules give: computed from the query like the server would. */
function preview(query: Record<string, string>): ApiFirstInvoicePreview {
  if (!query.rent) return RULES
  const rent = Number(query.rent)
  const deposit = Number(query.deposit_months ?? 2)
  const prepaid = Number(query.prepaid_rent_months ?? 2)
  const lines = [
    {
      code: 'prepaid_rent',
      description: 'Rent paid ahead',
      kind: 'prepaid_rent',
      quantity: prepaid,
      unit_price_minor: rent,
      total_minor: prepaid * rent,
    },
    {
      code: 'security_deposit',
      description: 'Security deposit',
      kind: 'deposit',
      quantity: deposit,
      unit_price_minor: rent,
      total_minor: deposit * rent,
    },
    {
      code: 'stamp_duty',
      description: 'Stamp duty',
      kind: 'fee',
      quantity: 15,
      unit_price_minor: 500,
      total_minor: 7500,
    },
  ]
  return {
    ...RULES,
    rules_only: false,
    lines,
    total_minor: lines.reduce((sum, l) => sum + l.total_minor, 0),
  }
}

/** GET /settings/financial/effective: the agency's payment terms and first payment. */
const FINANCIAL = {
  payment_profile: {
    effective: { basis: 'advance', due_day: 1, frequency: 'monthly', grace_days: 5 },
  },
  first_payment: { effective: { deposit_months: 2, prepaid_rent_months: 2 } },
}

type Handlers = Parameters<typeof mockApi>[0]

function signedIn(extra: Handlers = {}, permissions: string[] = ['*:*']) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  const role = {
    name: 'Agency Administrator',
    slug: 'agency_admin',
    ui_profile: 'agency_dashboard',
    permissions: permissions.map((slug) => ({ slug })),
  }
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role: role })),
    'GET /settings/brand': ok({}),
    'GET /tenants/current': ok({ id: 'tenant-1', name: 'MAAGI Demo Company', currency: 'XOF' }),
    'GET /settings/config/first-invoice': (_body, _init, query) => ok(preview(query)),
    'GET /settings/financial/effective': ok(FINANCIAL),
    'GET /settings/config/effective': ok({
      knobs: [{ key: 'leasing.deposit_custody_default', value: 'held_by_agency' }],
    }),
    'GET /commission-rules/effective': ok(null),
    'GET /leases/withholding-rule': ok({
      available: true,
      rule: {
        renter_types: ['company'],
        lease_types: [],
        rates: [
          { rate_category: 'individual', rate_bps: 1200 },
          { rate_category: 'legal_entity', rate_bps: 1500 },
        ],
      },
    }),
    'POST /leases/lease-9/parties': [201, { success: true, message: 'ok', data: {} }],
    'GET /engagements': ok({
      items: [ENGAGEMENT],
      total: 1,
      page: 1,
      page_size: 20,
      total_pages: 1,
      has_next: false,
      has_previous: false,
    }),
    'GET /properties/property-1/units': ok({ units: [UNIT] }),
    'GET /renters': ok({ renter_profiles: [RENTER, COMPANY], total: 2, page: 1, page_size: 20 }),
    'POST /leases': [
      201,
      {
        success: true,
        message: 'Lease created successfully',
        data: { lease: { id: 'lease-9', lease_number: 'LSE-0009' } },
      },
    ],
    'GET /leases/lease-9': ok({
      lease: {
        id: 'lease-9',
        lease_number: 'LSE-0009',
        status: 'draft',
        sub_status: 'ready_for_signature',
        property_id: 'property-1',
        unit_id: 'unit-1',
        renter_id: 'renter-1',
        engagement_id: 'eng-1',
        monthly_rent: { amount: 150000, currency: 'XOF' },
        security_deposit: { amount: 300000, currency: 'XOF' },
        deposit_custody: 'held_by_agency',
        start_date: '2027-01-01T00:00:00Z',
        end_date: '2027-12-31T00:00:00Z',
        property_name: 'Résidence Test',
        unit_number: 'B2',
        renter_name: 'Kouassi Yao',
        created_at: '2026-12-22T09:00:00Z',
        updated_at: '2026-12-22T09:00:00Z',
      },
    }),
    'GET /leases/lease-9/payment-summary': ok({
      period: { from: '2027-01-01', to: '2027-01-01' },
      total_due: 0,
      total_paid: 0,
      total_arrears: 0,
      total_outstanding: 0,
      collection_rate: 0,
      currency: 'XOF',
    }),
    'GET /leases/lease-9/payments': ok({ payments: [], total: 0 }),
    ...extra,
  })
}

const calls = (all: ApiCall[], route: string) => all.filter((call) => call.route === route)

/** Pick a day on a DatePicker: open its calendar, step to the month, click the day. */
async function pickDate(testid: string, day: string) {
  document.querySelector<HTMLElement>(`[data-testid="${testid}"]`)!.click()
  await flushPromises()
  const calendar = () => document.querySelector<HTMLElement>('[data-testid="date-picker"]')!
  const month = day.slice(0, 7)
  for (let i = 0; i < 120; i++) {
    const shown = calendar()
      .querySelector<HTMLElement>('[data-value]:not([data-outside-view])')!
      .getAttribute('data-value')!
      .slice(0, 7)
    if (shown === month) break
    const arrow = month < shown ? 'calendar-prev-button' : 'calendar-next-button'
    calendar().querySelector<HTMLElement>(`[data-slot="${arrow}"]`)!.click()
    await flushPromises()
  }
  calendar().querySelector<HTMLElement>(`[data-value="${day}"]:not([data-outside-view])`)!.click()
  await flushPromises()
}

/** Choose an option of a shadcn Select: open it from the keyboard, then pick by its text. */
async function chooseOption(wrapper: VueWrapper, testid: string, text: string) {
  await wrapper.get(`[data-testid="${testid}"]`).trigger('keydown', { key: 'Enter' })
  await flushPromises()
  const option = [...document.querySelectorAll<HTMLElement>('[role="option"]')].find((o) =>
    o.textContent?.includes(text),
  )
  if (!option) throw new Error(`No option "${text}" in ${testid}`)
  option.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
  await flushPromises()
}

async function openForm() {
  const { wrapper } = await mountAt('/en/agency/leases/new')
  await vi.waitFor(() => wrapper.get('[data-testid="lease-form"]'))
  return wrapper
}

/** Property (its only unit is picked for it), renter, a year from 1 Jan 2027, and the rent. */
async function fillIn(wrapper: VueWrapper, rent = '150000') {
  await vi.waitFor(() => wrapper.get('[data-testid="lease-form-property-eng-1"]'))
  await wrapper.get('[data-testid="lease-form-property-eng-1"]').trigger('click')
  await vi.waitFor(() => wrapper.get('[data-testid="lease-form-property"]'))
  await vi.waitFor(() =>
    expect(wrapper.find('[data-testid="lease-form-unit"]').exists()).toBe(true),
  )

  await vi.waitFor(() => wrapper.get('[data-testid="lease-form-renter-renter-1"]'))
  await wrapper.get('[data-testid="lease-form-renter-renter-1"]').trigger('click')
  await vi.waitFor(() => wrapper.get('[data-testid="lease-form-renter"]'))

  await pickDate('lease-form-start', '2027-01-01')
  await wrapper.get('input[name="monthly_rent"]').setValue(rent)
  await flushPromises()
}

const values = (extra: Partial<LeaseFormValues> = {}): LeaseFormValues => ({
  ...emptyLeaseForm(),
  engagement_id: 'eng-1',
  property_id: 'property-1',
  unit_id: 'unit-1',
  renter_id: 'renter-1',
  start_date: '2027-01-01',
  end_date: '2027-12-31',
  monthly_rent: '150 000',
  deposit_months: '2',
  prepaid_months: '2',
  ...extra,
})

describe('new lease helpers', () => {
  it('limits the dates to a lease that can still be activated', () => {
    expect(monthBefore('2027-03-31')).toBe('2027-02-28')
    expect(monthBefore('2027-01-15')).toBe('2026-12-15')
    expect(leaseDateLimits('2026-12-22')).toEqual({
      earliestStart: '2026-11-22',
      earliestEnd: '2026-12-23',
    })
    expect(leaseDateLimits('2026-12-22', '2027-01-01').earliestEnd).toBe('2027-01-02')

    const schema = leaseFormSchema({
      currency: 'XOF',
      defaultDepositMonths: 2,
      today: '2026-12-22',
    })
    const dateIssues = (start: string, end: string) =>
      (schema.safeParse(values({ start_date: start, end_date: end })).error?.issues ?? [])
        .filter((i) => i.path[0] === 'start_date' || i.path[0] === 'end_date')
        .map((i) => `${String(i.path[0])}:${i.message}`)
    expect(dateIssues('2026-12-01', '2027-11-30')).toEqual([])
    expect(dateIssues('2026-11-21', '2027-11-20')).toEqual([
      'start_date:leases.form.validation.startTooEarly',
    ])
    expect(dateIssues('2026-11-25', '2026-12-20')).toEqual([
      'end_date:leases.form.validation.endPast',
    ])
    expect(dateIssues('2027-01-01', '2027-01-01')).toEqual([
      'end_date:leases.form.validation.endBeforeStart',
    ])
  })

  it('names the first-invoice lines in the reader’s language', () => {
    const t = (key: string) => i18n.global.t(key)
    const fee = {
      code: 'agency_fee',
      description: 'Honoraires Agence',
      translations: { en: 'Agency fee', fr: 'Honoraires Agence' },
    }
    expect(firstInvoiceLineLabel(t, 'en', fee)).toBe('Agency fee')
    expect(firstInvoiceLineLabel(t, 'en-US', fee)).toBe('Agency fee')
    // Sent only in French by the server: the app names it.
    expect(
      firstInvoiceLineLabel(t, 'en', { code: 'security_deposit', description: 'Caution' }),
    ).toBe('Security deposit')
    // A custom fee keeps the name it was given.
    expect(firstInvoiceLineLabel(t, 'en', { code: 'custom_1', description: 'Nettoyage' })).toBe(
      'Nettoyage',
    )
  })

  it('ends a lease the day before its anniversary and counts whole months', () => {
    expect(defaultEndDate('2027-01-01')).toBe('2027-12-31')
    expect(defaultEndDate('2026-03-15')).toBe('2027-03-14')
    expect(defaultEndDate('2028-02-29')).toBe('2029-02-27')
    // The backend's own examples (first_invoice_wiring.go leaseTermMonths).
    expect(termMonths('2026-12-01', '2027-11-30')).toBe(12)
    expect(termMonths('2026-09-01', '2027-09-01')).toBe(12)
    expect(termMonths('2027-01-01', '2027-01-10')).toBe(1)
  })

  it('sends the deposit as months of rent and the months only when they differ', () => {
    const defaults = { depositMonths: 2, prepaidMonths: 2 }
    const same = toCreateLeasePayload(values(), 'XOF', defaults)
    expect(same).toEqual({
      property_id: 'property-1',
      unit_id: 'unit-1',
      engagement_id: 'eng-1',
      renter_id: 'renter-1',
      monthly_rent: { amount: 150000, currency: 'XOF' },
      security_deposit: { amount: 300000, currency: 'XOF' },
      start_date: '2027-01-01T00:00:00Z',
      end_date: '2027-12-31T00:00:00Z',
      lease_type: 'residential',
    })

    const changed = toCreateLeasePayload(
      values({
        deposit_months: '3',
        prepaid_months: '0',
        deposit_custody: 'held_by_owner',
        recurring_fees: [{ name: ' Service charges ', amount: '15000', frequency: 'monthly' }],
        one_time_fees: [{ name: 'Welcome discount', amount: '5000', discount: true }],
        fee_quantities: { stamp_duty: '10' },
        fee_amounts: { key_money: '' },
      }),
      'XOF',
      defaults,
    )
    expect(changed.security_deposit).toEqual({ amount: 450000, currency: 'XOF' })
    expect(changed.deposit_custody).toBe('held_by_owner')
    expect(changed.settings).toEqual({
      payment_profile: { first_payment: { deposit_months: 3, prepaid_rent_months: 0 } },
      first_payment: { fee_quantities: { stamp_duty: 10 } },
    })
    expect(changed.rental_conditions?.fees?.recurring_fees).toEqual([
      {
        name: 'Service charges',
        amount: { amount: 15000, currency: 'XOF' },
        fee_type: 'recurring',
        frequency: 'monthly',
        refundable: false,
        mandatory: true,
        tax_exempt: false,
      },
    ])
    expect(changed.rental_conditions?.fees?.one_time_fees[0]).toMatchObject({
      name: 'Welcome discount',
      amount: { amount: 5000, currency: 'XOF' },
      fee_type: 'one_time',
      discount: true,
    })
  })

  it('sends a new renter instead of an existing one', () => {
    const payload = toCreateLeasePayload(
      values({
        renter_mode: 'new',
        renter_id: '',
        new_renter: {
          renter_type: 'company',
          first_name: 'ignored',
          last_name: '',
          company_name: ' Test SARL ',
          email: 'contact@example.com',
          phone: '+2250700000001',
        },
      }),
      'XOF',
      { depositMonths: 2, prepaidMonths: 2 },
    )
    expect(payload.renter_id).toBeUndefined()
    expect(payload.new_renter).toEqual({
      renter_type: 'company',
      first_name: '',
      last_name: '',
      company_name: 'Test SARL',
      email: 'contact@example.com',
      phone: '+2250700000001',
    })
  })

  it('turns failures into sentences, including those sent only as a message', () => {
    const err = (status: number, code: string, message = code) =>
      new ApiError(status, code, message)
    expect(createLeaseErrorKey(err(400, 'bad_request', 'no_rental_engagement'))).toBe(
      'leases.form.errors.noEngagement',
    )
    expect(createLeaseErrorKey(err(400, 'bad_request', 'lease_engagement_state_mismatch'))).toBe(
      'leases.form.errors.engagementNotActive',
    )
    expect(createLeaseErrorKey(err(400, 'INVALID_FIRST_PAYMENT_INPUTS', 'x'))).toBe(
      'leases.form.errors.firstPaymentInputs',
    )
    expect(createLeaseErrorKey(err(409, 'conflict', 'Property is already leased'))).toBe(
      'leases.form.errors.unitTaken',
    )
    expect(createLeaseErrorKey(err(500, 'server_error', 'Failed to create lease'))).toBe(
      'leases.form.errors.generic',
    )
    expect(createLeaseErrorKey(new Error('boom'))).toBe('leases.form.errors.generic')
  })
})

describe('new lease form', () => {
  it('is offered on the list only to those who may create leases', async () => {
    signedIn({
      'GET /leases': ok({ items: [], total: 0, page: 1, page_size: 20, total_pages: 0 }),
      'GET /leases/stats': ok({ total_leases: 0 }),
    })
    const { wrapper } = await mountAt('/en/agency/leases')
    await vi.waitFor(() => wrapper.get('[data-testid="leases-empty"]'))
    expect(wrapper.get('[data-testid="new-lease"]').attributes('href')).toBe(
      '/en/agency/leases/new',
    )
    expect(wrapper.find('[data-testid="leases-empty-new"]').exists()).toBe(true)
  })

  it('is neither offered nor opened without leases:create', async () => {
    signedIn(
      {
        'GET /leases': ok({ items: [], total: 0, page: 1, page_size: 20, total_pages: 0 }),
        'GET /leases/stats': ok({ total_leases: 0 }),
      },
      ['leases:read'],
    )
    const { wrapper } = await mountAt('/en/agency/leases')
    await vi.waitFor(() => wrapper.get('[data-testid="leases-empty"]'))
    expect(wrapper.find('[data-testid="new-lease"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="leases-empty-new"]').exists()).toBe(false)

    await router.push('/en/agency/leases/new')
    await flushPromises()
    expect(wrapper.find('[data-testid="lease-form"]').exists()).toBe(false)
  })

  it('starts from the agency’s payment terms and deposit, and asks only active renters', async () => {
    const api = signedIn()
    const wrapper = await openForm()
    expect(document.title).toBe('New lease · MAAGI')

    // The old New Lease's sections, in its order (residential: payment terms after the term).
    const titles = wrapper.findAll('h2').map((h) => h.text())
    expect(titles).toEqual([
      'Parties & property',
      'Lease type & terms',
      'Payment terms',
      'Financial terms',
      'Fees & charges',
      'Additional terms (optional)',
    ])

    expect(wrapper.get('[data-testid="lease-form-frequency"]').text()).toContain('Monthly')
    expect(wrapper.get('[data-testid="lease-form-basis"]').text()).toContain('In advance')
    expect(wrapper.get('[data-testid="lease-form-due-day"]').text()).toContain('1')
    expect(wrapper.get<HTMLInputElement>('input[name="grace_days"]').element.value).toBe('5')
    expect(wrapper.get<HTMLInputElement>('input[name="deposit_months"]').element.value).toBe('2')
    expect(wrapper.get('[data-testid="lease-form-custody"]').text()).toContain('Held by the agency')
    // Effective today, for a year.
    expect(wrapper.get('[data-testid="lease-form-ends"]').text()).toBe('Ends Dec 21, 2027')
    // No first invoice is previewed: a direct lease has none.
    expect(calls(api, 'GET /settings/config/first-invoice')).toHaveLength(0)

    // Only properties under an active rental engagement; only active renters.
    await vi.waitFor(() => expect(calls(api, 'GET /engagements')).not.toHaveLength(0))
    expect(lastCall(calls(api, 'GET /engagements'))?.query).toMatchObject({
      type: 'rental',
      status: 'active',
    })
    await vi.waitFor(() => expect(calls(api, 'GET /renters')).not.toHaveLength(0))
    expect(lastCall(calls(api, 'GET /renters'))?.query).toMatchObject({ status: 'active' })

    // "New renter" (#22) and "Approved prospect" (#23) are switched off.
    expect(wrapper.find('[data-testid="lease-form-renter-mode"]').exists()).toBe(false)
  })

  it('creates a direct lease with no first invoice and opens it', async () => {
    const api = signedIn()
    const wrapper = await openForm()
    await fillIn(wrapper)

    // The engagement's commission is the default; the summary prices one period.
    await vi.waitFor(() =>
      expect(wrapper.get<HTMLInputElement>('input[name="commission_value"]').element.value).toBe(
        '10',
      ),
    )
    expect(wrapper.get('[data-testid="lease-form-deposit-total"]').text()).toContain(
      `${fcfa(300000)} in all.`,
    )
    expect(wrapper.get('[data-testid="lease-summary-billed"]').text()).toBe(fcfa(150000))
    expect(wrapper.get('[data-testid="lease-summary-commission"]').text()).toBe(fcfa(15000))
    expect(wrapper.get('[data-testid="lease-summary-approval"]').text()).toContain(
      'Matches the agency defaults',
    )

    await wrapper.get('[data-testid="lease-form"]').trigger('submit')
    await vi.waitFor(() => expect(calls(api, 'POST /leases')).toHaveLength(1))
    expect(lastCall(calls(api, 'POST /leases'))?.body).toEqual({
      property_id: 'property-1',
      unit_id: 'unit-1',
      engagement_id: 'eng-1',
      renter_id: 'renter-1',
      monthly_rent: { amount: 150000, currency: 'XOF' },
      security_deposit: { amount: 300000, currency: 'XOF' },
      deposit_custody: 'held_by_agency',
      start_date: '2027-01-01T00:00:00Z',
      end_date: '2027-12-31T00:00:00Z',
      lease_type: 'residential',
      lease_terms: {
        payment_day: 1,
        payment_frequency: 'monthly',
        grace_period_days: 5,
        auto_renewal: false,
        termination_notice_days: 30,
        pets_allowed: false,
        sublet_allowed: false,
        renewable: false,
        renewal_notice_period: 30,
        max_occupants: 1,
        security_deposit_refundable: true,
      },
      rental_conditions: { utilities_included: [] },
      settings: {
        payment_profile: {
          basis: 'advance',
          frequency: 'monthly',
          due_day: 1,
          first_payment: { deposit_months: 2 },
        },
        first_payment: { skip: true },
      },
    })
    expect(calls(api, 'POST /leases/lease-9/parties')).toHaveLength(0)

    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.leases.view'))
    expect(router.currentRoute.value.params.id).toBe('lease-9')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-created"]'))
    expect(wrapper.get('[data-testid="lease-created"]').text()).toContain(
      'Lease LSE-0009 was created as a draft.',
    )
  })

  it('sends the terms that differ, the fees, the optional terms and the other parties', async () => {
    const api = signedIn()
    const wrapper = await openForm()
    await fillIn(wrapper)

    await chooseOption(wrapper, 'lease-form-frequency', 'Quarterly')
    await wrapper.get('input[name="grace_days"]').setValue('10')
    await wrapper.get('input[name="deposit_months"]').setValue('0')
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="lease-form-custody"]').text()).toContain(
        'No deposit required',
      ),
    )
    await vi.waitFor(() =>
      expect(wrapper.get<HTMLInputElement>('input[name="commission_value"]').element.value).toBe(
        '10',
      ),
    )
    await wrapper.get('input[name="commission_value"]').setValue('8')
    await wrapper.get('input[name="charges"]').setValue('10000')
    await wrapper.get('[data-testid="lease-form-add-fee"]').trigger('click')
    await wrapper.get('input[name="fees[0].name"]').setValue('Remise fidélité')
    await wrapper.get('input[name="fees[0].amount"]').setValue('2000')
    await chooseOption(wrapper, 'lease-form-fee-kind-0', 'Discount')

    await wrapper.get('[data-testid="lease-form-add-party"]').trigger('click')
    await chooseOption(wrapper, 'lease-form-party-renter-0', 'Société Test SARL')
    await chooseOption(wrapper, 'lease-form-party-role-0', 'Guarantor')

    await wrapper.get('[data-testid="lease-form-additional-terms"]').trigger('click')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-form-auto-renewal"]'))
    await wrapper.get('[data-testid="lease-form-auto-renewal"]').trigger('click')
    await wrapper.get('input[name="rent_increase"]').setValue('5')
    await wrapper.get('input[name="late_fee"]').setValue('5000')
    await wrapper.get('[data-testid="lease-form-utility-water"]').trigger('click')
    await wrapper.get('[data-testid="lease-form-pets"]').trigger('click')
    await vi.waitFor(() => wrapper.get('input[name="pet_deposit"]'))
    await wrapper.get('input[name="pet_deposit"]').setValue('20000')
    await flushPromises()

    // (150 000 + 10 000 − 2 000) × 3 months.
    expect(wrapper.get('[data-testid="lease-summary-billed"]').text()).toBe(fcfa(474000))
    const approval = wrapper.get('[data-testid="lease-summary-approval"]').text()
    expect(approval).toContain('Agency-owner approval required')
    expect(approval).toContain('Deposit changed')
    expect(approval).toContain('Commission changed')
    expect(approval).toContain('Discount · Remise fidélité')

    await wrapper.get('[data-testid="lease-form"]').trigger('submit')
    await vi.waitFor(() => expect(calls(api, 'POST /leases')).toHaveLength(1))
    expect(lastCall(calls(api, 'POST /leases'))?.body).toMatchObject({
      security_deposit: { amount: 0, currency: 'XOF' },
      deposit_custody: 'no_deposit_required',
      lease_terms: {
        payment_frequency: 'quarterly',
        grace_period_days: 10,
        auto_renewal: true,
        renewable: true,
        rent_increase_on_renewal: 500,
        late_fee_amount: { amount: 5000, currency: 'XOF' },
        pets_allowed: true,
        max_occupants: 1,
      },
      rental_conditions: {
        utilities_included: ['water'],
        pet_deposit: { amount: 20000, currency: 'XOF' },
        fees: {
          one_time_fees: [],
          recurring_fees: [
            expect.objectContaining({
              name: 'Charges locatives',
              amount: { amount: 10000, currency: 'XOF' },
              fee_type: 'recurring',
              frequency: 'monthly',
            }),
            expect.objectContaining({
              name: 'Remise fidélité',
              amount: { amount: 2000, currency: 'XOF' },
              discount: true,
            }),
          ],
        },
      },
      settings: {
        payment_profile: {
          frequency: 'quarterly',
          grace_days: 10,
          first_payment: { deposit_months: 0 },
        },
        first_payment: { skip: true },
      },
      commission_override: { type: 'percent', rate_percent: 8 },
    })
    // The other party goes on once the lease exists.
    await vi.waitFor(() => expect(calls(api, 'POST /leases/lease-9/parties')).toHaveLength(1))
    expect(lastCall(calls(api, 'POST /leases/lease-9/parties'))?.body).toEqual({
      renter_id: 'renter-2',
      role: 'guarantor',
    })
  })

  it('puts payment terms last on a commercial lease', async () => {
    signedIn()
    const wrapper = await openForm()
    await wrapper.get('[data-testid="lease-form-type-commercial"]').trigger('click')
    await flushPromises()
    const titles = wrapper.findAll('h2').map((h) => h.text())
    expect(titles.indexOf('Payment terms')).toBe(titles.indexOf('Fees & charges') + 1)
  })

  it('creates a draft without a renter', async () => {
    const api = signedIn()
    const wrapper = await openForm()
    await wrapper.get('[data-testid="lease-form-as-draft"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="lease-form-renter-search"]').exists()).toBe(false)

    await vi.waitFor(() => wrapper.get('[data-testid="lease-form-property-eng-1"]'))
    await wrapper.get('[data-testid="lease-form-property-eng-1"]').trigger('click')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-form-unit"]'))
    await wrapper.get('input[name="monthly_rent"]').setValue('150000')
    await flushPromises()
    await wrapper.get('[data-testid="lease-form"]').trigger('submit')
    await vi.waitFor(() => expect(calls(api, 'POST /leases')).toHaveLength(1))
    const body = lastCall(calls(api, 'POST /leases'))?.body as Record<string, unknown>
    expect(body.renter_id).toBeUndefined()
    expect(body.new_renter).toBeUndefined()
    expect(body.prospect_id).toBeUndefined()
    expect(body.start_date).toBe('2026-12-22T00:00:00Z')
    expect(body.end_date).toBe('2027-12-21T00:00:00Z')
  })

  it('offers the renter withholding only to a renter the country’s rule allows', async () => {
    const api = signedIn()
    const wrapper = await openForm()
    await vi.waitFor(() => wrapper.get('[data-testid="lease-form-renter-renter-1"]'))
    await wrapper.get('[data-testid="lease-form-renter-renter-1"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="lease-form-withholding"]').exists()).toBe(false)

    await wrapper.get('[data-testid="lease-form-change-renter"]').trigger('click')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-form-renter-renter-2"]'))
    await wrapper.get('[data-testid="lease-form-renter-renter-2"]').trigger('click')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-form-withholding"]'))
    expect(wrapper.get('[data-testid="lease-form-withholding"]').text()).toContain(
      'Withheld at 12% or 15% of the rent',
    )
    await wrapper.get('[data-testid="lease-form-withholds"]').trigger('click')

    await vi.waitFor(() => wrapper.get('[data-testid="lease-form-property-eng-1"]'))
    await wrapper.get('[data-testid="lease-form-property-eng-1"]').trigger('click')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-form-unit"]'))
    await wrapper.get('input[name="monthly_rent"]').setValue('150000')
    await flushPromises()
    await wrapper.get('[data-testid="lease-form"]').trigger('submit')
    await vi.waitFor(() => expect(calls(api, 'POST /leases')).toHaveLength(1))
    expect(lastCall(calls(api, 'POST /leases'))?.body).toMatchObject({
      renter_id: 'renter-2',
      rent_withholding: { from: '2026-12-22T00:00:00Z' },
    })
  })

  it('says what is missing and sends nothing', async () => {
    const api = signedIn()
    const wrapper = await openForm()
    await wrapper.get('[data-testid="lease-form"]').trigger('submit')
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="lease-form"]').text()).toContain('Choose a property.'),
    )

    const text = wrapper.get('[data-testid="lease-form"]').text()
    expect(text).toContain('Choose a renter.')
    expect(text).toContain('Enter the monthly rent.')
    expect(calls(api, 'POST /leases')).toHaveLength(0)
  })

  it('refuses a lease that has already ended', async () => {
    const api = signedIn()
    const wrapper = await openForm()
    await fillIn(wrapper)
    await pickDate('lease-form-start', '2025-06-01')
    await wrapper.get('[data-testid="lease-form"]').trigger('submit')
    await vi.waitFor(() => expect(wrapper.text()).toContain('a lease that has ended'))
    expect(calls(api, 'POST /leases')).toHaveLength(0)
  })

  it('says why the backend refused the lease and keeps what was entered', async () => {
    signedIn({
      'POST /leases': [400, { error: 'Bad Request', message: 'no_rental_engagement' }],
    })
    const wrapper = await openForm()
    await fillIn(wrapper)
    await wrapper.get('[data-testid="lease-form"]').trigger('submit')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-form-error"]'))
    expect(wrapper.get('[data-testid="lease-form-error"]').text()).toBe(
      'This property has no rental engagement. Add one before leasing it.',
    )
    expect(router.currentRoute.value.name).toBe('agency.leases.new')
    expect(wrapper.get<HTMLInputElement>('input[name="monthly_rent"]').element.value).toBe('150000')
  })

  it('says when no renter can be chosen yet', async () => {
    signedIn({ 'GET /renters': ok({ renter_profiles: [], total: 0, page: 1, page_size: 20 }) })
    const wrapper = await openForm()
    await vi.waitFor(() => wrapper.get('[data-testid="lease-form-no-renters"]'))
    expect(wrapper.get('[data-testid="lease-form-no-renters"]').text()).toContain(
      'Creating a renter with the lease is not available yet.',
    )
  })

  it('cannot start without the agency’s payment terms, and retries', async () => {
    let fails = true
    signedIn({
      'GET /settings/financial/effective': () =>
        fails ? [500, { error: 'Internal Server Error' }] : ok(FINANCIAL),
    })
    const { wrapper } = await mountAt('/en/agency/leases/new')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-form-load-error"]'), { timeout: 5000 })
    expect(wrapper.find('[data-testid="lease-form"]').exists()).toBe(false)

    fails = false
    await wrapper.get('[data-testid="lease-form-retry"]').trigger('click')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-form"]'))
  })
})

describe('new lease with a new renter (switched off until backend request #22)', () => {
  it('creates the renter with the lease when switched on', async () => {
    leaseRelease.newRenterInline = true
    const api = signedIn({ 'GET /renters': ok({ renter_profiles: [], total: 0 }) })
    const wrapper = await openForm()

    await vi.waitFor(() => wrapper.get('[data-testid="lease-form-no-renters"]'))
    expect(wrapper.get('[data-testid="lease-form-no-renters"]').text()).toContain('New renter')
    await wrapper.get('[data-testid="lease-form-renter-mode-new"]').trigger('click')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-form-new-renter"]'))

    await vi.waitFor(() => wrapper.get('[data-testid="lease-form-property-eng-1"]'))
    await wrapper.get('[data-testid="lease-form-property-eng-1"]').trigger('click')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-form-unit"]'))
    await wrapper.get('input[name="new_renter.first_name"]').setValue('Adjoua')
    await wrapper.get('input[name="new_renter.last_name"]').setValue('Test')
    await wrapper.get('input[name="new_renter.email"]').setValue('adjoua@example.com')
    await wrapper.get('input[name="new_renter.phone"]').setValue('+2250700000002')
    await pickDate('lease-form-start', '2027-01-01')
    await wrapper.get('input[name="monthly_rent"]').setValue('150000')
    await flushPromises()

    await wrapper.get('[data-testid="lease-form"]').trigger('submit')
    await vi.waitFor(() => expect(calls(api, 'POST /leases')).toHaveLength(1))
    const body = lastCall(calls(api, 'POST /leases'))?.body as Record<string, unknown>
    expect(body.renter_id).toBeUndefined()
    expect(body.new_renter).toEqual({
      renter_type: 'individual',
      first_name: 'Adjoua',
      last_name: 'Test',
      email: 'adjoua@example.com',
      phone: '+2250700000002',
    })
  })
})
