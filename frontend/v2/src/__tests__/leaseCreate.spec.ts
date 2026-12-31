import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, type VueWrapper } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { createLeaseErrorKey, createLeaseRefusedField } from '../features/leases/api'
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
  fail,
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
    'GET /renters': ok({ renter_profiles: [RENTER], total: 1, page: 1, page_size: 20 }),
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
        recurring_fees: [
          { name: ' Service charges ', amount: '15000', frequency: 'monthly', discount: false },
        ],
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

  it('sends the extra terms only when they are set', () => {
    const payload = toCreateLeasePayload(
      values({
        payment_frequency: 'quarterly',
        billing_basis: 'arrears',
        due_day: '5',
        commission_type: 'percent',
        commission_value: '7,5',
        special_conditions: 'No pets\n\n  No subletting  ',
        withholding: true,
      }),
      'XOF',
      { depositMonths: 2, prepaidMonths: 2 },
    )
    expect(payload.settings?.payment_profile).toEqual({
      frequency: 'quarterly',
      basis: 'arrears',
      due_day: 5,
    })
    expect(payload.lease_terms).toMatchObject({
      payment_day: 5,
      payment_frequency: 'quarterly',
      grace_period_days: 3,
      late_fee_percentage: 200,
      special_conditions: ['No pets', 'No subletting'],
    })
    expect(payload.commission_override).toEqual({ type: 'percent', rate_percent: 7.5 })
    expect(payload.rent_withholding).toEqual({ from: '2027-01-01T00:00:00Z' })
  })

  it('sends a new renter instead of an existing one', () => {
    const payload = toCreateLeasePayload(
      values({
        renter_mode: 'new',
        renter_id: '',
        new_renter: {
          renter_type: 'company',
          salutation: '',
          registration_number: '',
          contact_person_name: '',
          legal_form: 'sarl',
          address_line1: ' BP 12 ',
          address_line2: '',
          address_locality: 'Abidjan',
          address_region: 'hidden at home',
          address_postal_code: '',
          address_country: '',
          address_kind: 'po_box',
          id_type: '',
          id_number: '',
          first_name: 'ignored',
          last_name: '',
          company_name: ' Test SARL ',
          email: 'contact@example.com',
          phone: '+2250700000001',
          tax_number: '',
        },
      }),
      'XOF',
      { depositMonths: 2, prepaidMonths: 2, renterAddress: { asks: () => true, country: 'CI' } },
    )
    expect(payload.renter_id).toBeUndefined()
    expect(payload.new_renter).toEqual({
      renter_type: 'company',
      first_name: '',
      last_name: '',
      company_name: 'Test SARL',
      legal_form: 'sarl',
      postal_address: { fields: { kind: 'po_box', line1: 'BP 12', locality: 'Abidjan' } },
      email: 'contact@example.com',
      phone: '+2250700000001',
    })
  })

  it('sends a fixed late fee without the percentage', () => {
    const payload = toCreateLeasePayload(values({ late_fee_amount: '5000' }), 'XOF', {
      depositMonths: 2,
      prepaidMonths: 2,
    })
    expect(payload.lease_terms).toMatchObject({
      late_fee_percentage: 0,
      late_fee_amount: { amount: 5000, currency: 'XOF' },
    })
  })

  it('bills the service charges monthly and on the first invoice, and sends the formality', () => {
    const payload = toCreateLeasePayload(
      values({ monthly_charges: '5000', composition_choice: 'legalisation' }),
      'XOF',
      { depositMonths: 2, prepaidMonths: 2 },
    )
    expect(payload.composition_choice).toBe('legalisation')
    expect(payload.settings?.first_payment?.fee_amounts).toEqual({ recurring_fees: 5000 })
    expect(payload.rental_conditions?.fees?.recurring_fees[0]).toMatchObject({
      name: 'Charges locatives',
      amount: { amount: 5000, currency: 'XOF' },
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

  it('starts from the agency’s deposit and advance, and asks only active renters', async () => {
    const api = signedIn()
    const wrapper = await openForm()
    expect(document.title).toBe('New lease · MAAGI')

    expect(wrapper.get<HTMLInputElement>('input[name="deposit_months"]').element.value).toBe('2')
    expect(wrapper.get<HTMLInputElement>('input[name="prepaid_months"]').element.value).toBe('2')
    expect(wrapper.get('[data-testid="lease-form-cadence"]').text()).toContain('Monthly')
    expect(wrapper.find('[data-testid="lease-form-preview-waiting"]').exists()).toBe(true)

    // Only properties under an active rental engagement; only active renters.
    await vi.waitFor(() => expect(calls(api, 'GET /engagements')).not.toHaveLength(0))
    expect(lastCall(calls(api, 'GET /engagements'))?.query).toMatchObject({
      type: 'rental',
      status: 'active',
    })
    await vi.waitFor(() => expect(calls(api, 'GET /renters')).not.toHaveLength(0))
    expect(lastCall(calls(api, 'GET /renters'))?.query).toMatchObject({ status: 'active' })

    // "New renter" is switched off in these tests; the other two ways are offered.
    expect(wrapper.find('[data-testid="lease-form-renter-mode-new"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="lease-form-renter-mode-prospect"]').exists()).toBe(true)
  })

  it('creates a draft lease and opens it', async () => {
    const api = signedIn()
    const wrapper = await openForm()
    await fillIn(wrapper)

    // The last day follows the first; the term shows.
    expect(wrapper.get('[data-testid="lease-form-term"]').text()).toBe('12 months')
    expect(wrapper.get('[data-testid="lease-form-deposit-amount"]').text()).toBe(
      `${fcfa(300000)} in all.`,
    )

    await vi.waitFor(() => wrapper.get('[data-testid="lease-form-preview-total"]'), {
      timeout: 2000,
    })
    expect(wrapper.get('[data-testid="lease-form-preview-total"]').text()).toBe(fcfa(607500))
    expect(lastCall(calls(api, 'GET /settings/config/first-invoice'))?.query).toMatchObject({
      rent: '150000',
      currency: 'XOF',
      lease_type: 'residential',
      term_months: '12',
      deposit_months: '2',
      prepaid_rent_months: '2',
    })

    await wrapper.get('[data-testid="lease-form"]').trigger('submit')
    await vi.waitFor(() => expect(calls(api, 'POST /leases')).toHaveLength(1))
    expect(lastCall(calls(api, 'POST /leases'))?.body).toEqual({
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

    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.leases.view'))
    expect(router.currentRoute.value.params.id).toBe('lease-9')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-created"]'))
    expect(wrapper.get('[data-testid="lease-created"]').text()).toContain(
      'Lease LSE-0009 was created as a draft.',
    )
  })

  it('asks a chosen organisation for its tax number once it withholds', async () => {
    const company = { ...RENTER, renter_type: 'company' }
    signedIn({
      'GET /renters': ok({ renter_profiles: [company], total: 1 }),
      'GET /renters/renter-1': ok({ renter: company }),
      'GET /leases/withholding-rule': ok({ available: true, rule: {} }),
    })
    const wrapper = await openForm()
    await fillIn(wrapper)
    expect(wrapper.find('[data-testid="renter-tax-number-input"]').exists()).toBe(false)
    await vi.waitFor(() => wrapper.get('[name="withholding"], [role="checkbox"]'))
    const tick = wrapper
      .findAll('[data-slot="form-item"]')
      .find((item) => item.text().includes('withholds'))!
    await tick.get('[role="checkbox"]').trigger('click')
    await vi.waitFor(() => wrapper.get('[data-testid="renter-tax-number-input"]'))
  })

  it('previews and sends a different deposit', async () => {
    const api = signedIn()
    const wrapper = await openForm()
    await fillIn(wrapper)
    await wrapper.get('input[name="deposit_months"]').setValue('3')
    await flushPromises()

    await vi.waitFor(
      () =>
        expect(
          lastCall(calls(api, 'GET /settings/config/first-invoice'))?.query.deposit_months,
        ).toBe('3'),
      { timeout: 2000 },
    )
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="lease-form-preview-total"]').text()).toBe(fcfa(757500)),
    )

    await wrapper.get('[data-testid="lease-form"]').trigger('submit')
    await vi.waitFor(() => expect(calls(api, 'POST /leases')).toHaveLength(1))
    expect(lastCall(calls(api, 'POST /leases'))?.body).toMatchObject({
      security_deposit: { amount: 450000, currency: 'XOF' },
      settings: { payment_profile: { first_payment: { deposit_months: 3 } } },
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
    expect(text).toContain('Choose the first day.')
    expect(text).toContain('Enter the monthly rent.')
    expect(calls(api, 'POST /leases')).toHaveLength(0)
  })

  it('refuses a deposit below one month when the agency asks one', async () => {
    const api = signedIn()
    const wrapper = await openForm()
    await fillIn(wrapper)
    await wrapper.get('input[name="deposit_months"]').setValue('0')
    await wrapper.get('[data-testid="lease-form"]').trigger('submit')
    await vi.waitFor(() => expect(wrapper.text()).toContain('At least 1 month'))
    expect(calls(api, 'POST /leases')).toHaveLength(0)
  })

  it('names the wrong fields at the top of the form', async () => {
    signedIn()
    const wrapper = await openForm()
    await wrapper.get('[data-testid="lease-form-submit"]').trigger('click')
    await wrapper.get('[data-testid="lease-form"]').trigger('submit')
    await vi.waitFor(() =>
      expect(
        wrapper.get('[data-testid="lease-form-problems"]').findAll('li').length,
      ).toBeGreaterThan(1),
    )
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

  it('cannot start without the agency’s rules, and retries', async () => {
    let fails = true
    signedIn({
      'GET /settings/config/first-invoice': (_b, _i, query) =>
        fails ? [500, { error: 'Internal Server Error' }] : ok(preview(query)),
    })
    const { wrapper } = await mountAt('/en/agency/leases/new')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-form-load-error"]'), { timeout: 5000 })
    expect(wrapper.find('[data-testid="lease-form"]').exists()).toBe(false)

    fails = false
    await wrapper.get('[data-testid="lease-form-retry"]').trigger('click')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-form"]'))
  })
})

describe('new lease with a new renter', () => {
  it('creates the renter first, and only once when the lease fails', async () => {
    leaseRelease.newRenterInline = true
    const api = signedIn({
      'GET /renters': ok({ renter_profiles: [], total: 0 }),
      'POST /renters': ok({ renter: { id: 'renter-new' } }),
      'POST /leases': fail(409, 'conflict'),
    })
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
    expect(body.renter_id).toBe('renter-new')
    expect(body.new_renter).toBeUndefined()
    expect(calls(api, 'POST /renters')[0]!.body).toMatchObject({ email: 'adjoua@example.com' })

    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="lease-form-error"]').text()).toContain('already saved'),
    )
    await wrapper.get('[data-testid="lease-form"]').trigger('submit')
    await vi.waitFor(() => expect(calls(api, 'POST /leases')).toHaveLength(2))
    expect(calls(api, 'POST /renters')).toHaveLength(1)
  })

  it('makes the lease for an approved prospect, not one who already has an offer', async () => {
    const person = (id: string, extra: Record<string, unknown> = {}) => ({
      id,
      first_name: 'Awa',
      last_name: id,
      email: `${id}@example.com`,
      status: 'approved',
      ...extra,
    })
    const api = signedIn({
      'GET /prospects': ok({ prospects: [person('p-1'), person('p-2', { lease_id: 'l-9' })] }),
    })
    const wrapper = await openForm()

    await vi.waitFor(() => wrapper.get('[data-testid="lease-form-renter-mode-prospect"]'))
    await wrapper.get('[data-testid="lease-form-renter-mode-prospect"]').trigger('click')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-form-prospect-p-1"]'))
    expect(
      wrapper.get('[data-testid="lease-form-prospect-p-2"]').attributes('disabled'),
    ).toBeDefined()
    await wrapper.get('[data-testid="lease-form-prospect-p-1"]').trigger('click')

    await vi.waitFor(() => wrapper.get('[data-testid="lease-form-property-eng-1"]'))
    await wrapper.get('[data-testid="lease-form-property-eng-1"]').trigger('click')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-form-unit"]'))
    await pickDate('lease-form-start', '2027-01-01')
    await wrapper.get('input[name="monthly_rent"]').setValue('150000')
    await flushPromises()
    await wrapper.get('[data-testid="lease-form"]').trigger('submit')

    await vi.waitFor(() => expect(calls(api, 'POST /leases')).toHaveLength(1))
    const body = lastCall(calls(api, 'POST /leases'))?.body as Record<string, unknown>
    expect(body.prospect_id).toBe('p-1')
    expect(body.renter_id).toBeUndefined()
  })

  it('saves a draft with no renter, with the additional terms', async () => {
    const api = signedIn()
    const wrapper = await openForm()
    await wrapper.get('[data-testid="lease-form-draft"]').trigger('click')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-form-property-eng-1"]'))
    await wrapper.get('[data-testid="lease-form-property-eng-1"]').trigger('click')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-form-unit"]'))
    await pickDate('lease-form-start', '2027-01-01')
    await wrapper.get('input[name="monthly_rent"]').setValue('150000')
    await wrapper.get('[data-testid="lease-form-more-terms"]').trigger('click')
    await wrapper.get('input[name="parking_spaces"]').setValue('2')
    await wrapper.get('input[name="rent_increase"]').setValue('5')
    await flushPromises()
    await wrapper.get('[data-testid="lease-form"]').trigger('submit')

    await vi.waitFor(() => expect(calls(api, 'POST /leases')).toHaveLength(1))
    const body = lastCall(calls(api, 'POST /leases'))?.body as Record<string, unknown>
    expect(body.renter_id).toBeUndefined()
    expect(body.rental_conditions).toMatchObject({ parking_included: true, parking_spaces: 2 })
    expect(body.lease_terms).toMatchObject({
      late_fee_percentage: 200,
      rent_increase_on_renewal: 500,
    })
  })
})

describe('createLeaseRefusedField', () => {
  const refused = (details: string) =>
    createLeaseRefusedField(new ApiError(500, 'server_error', 'Failed to create lease', details))

  it('names the field of a server refusal', () => {
    expect(
      refused('invalid lease terms: cannot specify both late fee percentage and fixed amount'),
    ).toBe('late_fee_amount')
    expect(refused('unit already has a lease that overlaps with the requested period')).toBe(
      'unit_id',
    )
    expect(refused('database is down')).toBeNull()
  })
})

describe('new lease from a property', () => {
  const open = async (engagements: object[]) => {
    signedIn({ 'GET /properties/property-1/engagements': ok(engagements) })
    const { wrapper } = await mountAt('/en/agency/leases/new?propertyId=property-1')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-form"]'))
    return wrapper
  }

  it('chooses the property’s only active rental engagement', async () => {
    const wrapper = await open([ENGAGEMENT])
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="lease-form-change-property"]').exists()).toBe(true),
    )
  })

  it('leaves the choice to the user when none is active', async () => {
    const wrapper = await open([{ ...ENGAGEMENT, status: 'terminated' }])
    await vi.waitFor(() => wrapper.get('[data-testid="lease-form-property-eng-1"]'))
    expect(wrapper.find('[data-testid="lease-form-change-property"]').exists()).toBe(false)
  })
})
