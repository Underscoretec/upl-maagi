import DatePicker from '@/components/DatePicker.vue'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { DOMWrapper, flushPromises } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { leaseStage } from '../features/leases/display'
import type { ApiLease, ApiLeasePaymentRow, ApiLeasePaymentSummary } from '../features/leases/types'
import { applyBrand } from '../lib/brand'
import { formatMoney } from '../lib/format'
import {
  authResponse,
  fail,
  mockApi,
  mountAt,
  ok,
  router,
  setBrowserLanguages,
  type ApiCall,
} from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})

afterEach(() => {
  applyBrand(null)
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const XOF = (amount: number) => ({ amount, currency: 'XOF' })
const fcfa = (amount: number, locale = 'en') => formatMoney(XOF(amount), locale)

// Invented places and people (docs/DEVELOPMENT_GUIDE.md §16).
function lease(extra: Partial<ApiLease> = {}): ApiLease {
  return {
    id: 'lease-1',
    lease_number: 'LSE-0001',
    status: 'pending',
    sub_status: 'awaiting_initial_payment',
    property_id: 'property-1',
    unit_id: 'unit-1',
    renter_id: 'renter-1',
    engagement_id: 'eng-1',
    monthly_rent: XOF(150000),
    total_monthly_charges: XOF(165000),
    security_deposit: XOF(300000),
    deposit_custody: 'held_by_agency',
    start_date: '2026-03-01T00:00:00Z',
    end_date: '2027-02-28T00:00:00Z',
    signed_date: '2026-02-20T00:00:00Z',
    property_name: 'Résidence Test',
    property_code: 'VTEST-1',
    unit_number: 'B2',
    renter_name: 'Kouassi Yao',
    renter_code: 'RNT-0001',
    renter_email: 'kouassi@example.com',
    renter_phone: '+2250700000000',
    lease_terms: {
      payment_day: 5,
      payment_frequency: 'monthly',
      grace_period_days: 3,
      special_conditions: ['No subletting'],
    },
    rental_conditions: {
      fees: {
        recurring_fees: [
          { id: 'f1', name: 'Building charges', amount: XOF(15000), frequency: 'monthly' },
        ],
      },
    },
    initial_obligation: {
      deposit: XOF(300000),
      prepaid_rent: XOF(150000),
      fees: [{ code: 'registration', label: 'Registration', amount: XOF(25000) }],
      total: XOF(475000),
      paid: XOF(200000),
      outstanding: XOF(275000),
      settled: false,
    },
    created_at: '2026-02-10T09:00:00Z',
    updated_at: '2026-02-20T09:00:00Z',
    ...extra,
  }
}

const SUMMARY: ApiLeasePaymentSummary = {
  period: { from: '2026-03-01', to: '2026-12-22' },
  total_due: 475000,
  total_paid: 200000,
  total_arrears: 275000,
  total_outstanding: 275000,
  collection_rate: 42.1,
  currency: 'XOF',
}

const PAYMENTS: ApiLeasePaymentRow[] = [
  {
    id: 'inv-1',
    source: 'invoice',
    invoice_id: 'inv-1',
    invoice_number: 'FAC-0001',
    amount_due: XOF(475000),
    amount_paid: XOF(200000),
    due_date: '2026-03-01T00:00:00Z',
    period: { index: 0, label: 'Mar 2026' },
    status: 'partial',
  },
  {
    id: 'pay-1',
    source: 'advance',
    amount_due: XOF(0),
    amount_paid: XOF(0),
    due_date: '2026-03-05T00:00:00Z',
    status: 'pending',
    clearance_status: 'pending',
    pending_amount: 100000,
  },
]

type Handlers = Parameters<typeof mockApi>[0]

/** The agency's first-payment rules, which the edit form starts from. */
const RULES = {
  billing_role: 'first',
  rules_only: true,
  currency: 'XOF',
  deposit_months: 2,
  prepaid_months: 2,
  profile_rules: [],
  fee_rules: [],
  lines: [],
}

function signedIn(extra: Handlers = {}) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  const role = {
    name: 'Agency Administrator',
    slug: 'agency_admin',
    ui_profile: 'agency_dashboard',
    permissions: [{ slug: '*:*' }],
  }
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role: role })),
    'GET /settings/brand': ok({}),
    'GET /tenants/current': ok({ id: 'tenant-1', name: 'MAAGI Demo Company', currency: 'XOF' }),
    'GET /leases/lease-1': ok({ lease: lease() }),
    'GET /leases/lease-1/payment-summary': ok(SUMMARY),
    'GET /leases/lease-1/payments': ok({ payments: PAYMENTS, total: 2, total_count: 2 }),
    'GET /files': ok({ files: [], total: 0 }),
    ...extra,
  })
}

const calls = (all: ApiCall[], route: string) => all.filter((call) => call.route === route)

describe('lease stage', () => {
  it('says where a lease that has not started stands, and nothing for the others', () => {
    expect(leaseStage({ status: 'draft', sub_status: 'ready_for_signature' })).toBe(
      'ready_for_signature',
    )
    expect(leaseStage({ status: 'pending', sub_status: 'ready_to_activate' })).toBe(
      'ready_to_activate',
    )
    expect(leaseStage({ status: 'active', sub_status: 'active' })).toBeNull()
    expect(leaseStage({ status: 'draft', sub_status: undefined })).toBeNull()
    expect(leaseStage({ status: 'draft', sub_status: 'something_new' })).toBeNull()
  })
})

describe('lease page', () => {
  it('shows where the lease stands, what the renter pays, its dates and its people', async () => {
    signedIn()
    const { wrapper } = await mountAt('/en/agency/leases/lease-1')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-detail-header"]'))

    const header = wrapper.get('[data-testid="lease-detail-header"]').text()
    expect(header).toContain('LSE-0001')
    expect(header).toContain('Pending')
    expect(header).toContain('Résidence Test · Unit B2 · VTEST-1')
    expect(document.title).toBe('Lease · MAAGI')

    const stage = wrapper.get('[data-testid="lease-stage"]').text()
    expect(stage).toContain('Waiting for the first payment')
    expect(stage).toContain('Signed on Feb 20, 2026.')

    const rent = wrapper.get('[data-testid="lease-rent"]').text()
    expect(wrapper.get('[data-testid="lease-detail-rent"]').text()).toBe(fcfa(150000))
    expect(wrapper.get('[data-testid="lease-detail-total"]').text()).toBe(fcfa(165000))
    expect(rent).toContain('Monthly')
    expect(rent).toContain('Day 5 of the month')
    expect(rent).toContain('3 days')
    expect(wrapper.get('[data-testid="lease-detail-deposit"]').text()).toContain(fcfa(300000))
    expect(wrapper.get('[data-testid="lease-detail-deposit"]').text()).toContain(
      'Held by the agency',
    )
    expect(wrapper.get('[data-testid="lease-recurring-fees"]').text()).toContain('Building charges')

    expect(wrapper.get('[data-testid="lease-date-start"]').text()).toBe('Mar 1, 2026')
    expect(wrapper.get('[data-testid="lease-date-end"]').text()).toBe('Feb 28, 2027')
    expect(wrapper.get('[data-testid="lease-date-signed"]').text()).toBe('Feb 20, 2026')
    expect(wrapper.get('[data-testid="lease-date-moveIn"]').text()).toBe('Not yet')
    expect(wrapper.get('[data-testid="lease-conditions"]').text()).toContain('No subletting')

    expect(wrapper.get('[data-testid="lease-renter-name"]').text()).toBe('Kouassi Yao')
    expect(wrapper.get('[data-testid="lease-renter"]').text()).toContain('kouassi@example.com')
    expect(wrapper.get('[data-testid="lease-unit"]').text()).toBe('B2')
  })

  it('shows the first payment and what is left to pay', async () => {
    signedIn()
    const { wrapper } = await mountAt('/en/agency/leases/lease-1')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-first-payment"]'))

    const card = wrapper.get('[data-testid="lease-first-payment"]').text()
    expect(card).toContain('Security deposit')
    expect(card).toContain('Rent paid ahead')
    expect(card).toContain('Registration')
    expect(wrapper.get('[data-testid="lease-first-total"]').text()).toBe(fcfa(475000))
    expect(wrapper.get('[data-testid="lease-first-outstanding"]').text()).toBe(fcfa(275000))
    expect(wrapper.get('[data-testid="lease-first-payment-status"]').text()).toBe(
      'Not paid in full',
    )
  })

  it('shows the billing so far, each invoice and a payment still clearing', async () => {
    signedIn()
    const { wrapper } = await mountAt('/en/agency/leases/lease-1')
    await vi.waitFor(() =>
      expect(wrapper.findAll('[data-testid="lease-payment-row"]')).toHaveLength(2),
    )

    expect(wrapper.get('[data-testid="lease-figure-billed"]').text()).toBe(fcfa(475000))
    expect(wrapper.get('[data-testid="lease-figure-collected"]').text()).toBe(fcfa(200000))
    expect(wrapper.get('[data-testid="lease-figure-arrears"]').text()).toBe(fcfa(275000))
    expect(wrapper.get('[data-testid="lease-figure-arrears"]').classes()).toContain(
      'text-destructive',
    )
    expect(wrapper.get('[data-testid="lease-figure-rate"]').text()).toBe('42%')

    const [invoice, advance] = wrapper.findAll('[data-testid="lease-payment-row"]')
    expect(invoice!.text()).toContain('FAC-0001')
    expect(invoice!.text()).toContain('Mar 2026')
    expect(invoice!.text()).toContain('Partly paid')
    expect(advance!.text()).toContain('Advance payment')
    expect(advance!.text()).toContain(`${fcfa(100000)} clearing`)
    expect(advance!.find('[data-testid="lease-payment-clearing"]').exists()).toBe(true)
  })

  it('says how a lease that is running stands, without the steps before it', async () => {
    signedIn({
      'GET /leases/lease-1': ok({
        lease: lease({
          status: 'active',
          sub_status: 'active',
          initial_obligation: null,
          move_in_date: '2026-03-01T00:00:00Z',
        }),
      }),
      'GET /leases/lease-1/payments': ok({ payments: null, total: 0 }),
    })
    const { wrapper } = await mountAt('/en/agency/leases/lease-1')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-payments-empty"]'))

    expect(wrapper.get('[data-testid="lease-status"]').text()).toBe('Active')
    expect(wrapper.find('[data-testid="lease-stage"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="lease-first-payment"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="lease-date-moveIn"]').text()).toBe('Mar 1, 2026')
    expect(wrapper.text()).toContain('No invoices yet.')
  })

  it('says why a lease was terminated', async () => {
    signedIn({
      'GET /leases/lease-1': ok({
        lease: lease({
          status: 'terminated',
          sub_status: 'terminated',
          termination_date: '2026-09-30T00:00:00Z',
          termination_reason: 'Renter left the country',
        }),
      }),
    })
    const { wrapper } = await mountAt('/en/agency/leases/lease-1')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-termination-reason"]'))
    expect(wrapper.get('[data-testid="lease-date-terminated"]').text()).toBe('Sep 30, 2026')
    expect(wrapper.get('[data-testid="lease-termination-reason"]').text()).toBe(
      'Renter left the country',
    )
  })

  it('says when a draft has no renter yet, and that it waits for signature', async () => {
    signedIn({
      'GET /leases/lease-1': ok({
        lease: lease({
          status: 'draft',
          sub_status: 'ready_for_signature',
          signed_date: null,
          renter_id: null,
          renter_name: null,
          renter_code: null,
          renter_email: null,
          renter_phone: null,
          initial_obligation: null,
        }),
      }),
    })
    const { wrapper } = await mountAt('/en/agency/leases/lease-1')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-no-renter"]'))
    expect(wrapper.get('[data-testid="lease-stage"]').text()).toContain('Waiting for signature')
    expect(wrapper.get('[data-testid="lease-date-signed"]').text()).toBe('Not signed yet')
  })

  it('opens the property and the engagement', async () => {
    signedIn()
    const { wrapper } = await mountAt('/en/agency/leases/lease-1')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-engagement-link"]'))
    expect(wrapper.get('[data-testid="lease-engagement-link"]').attributes('href')).toBe(
      '/en/agency/engagements/eng-1',
    )
    await wrapper.get('[data-testid="lease-detail-property-link"]').trigger('click')
    await vi.waitFor(() =>
      expect(router.currentRoute.value.fullPath).toBe('/en/agency/properties/property-1'),
    )
  })

  it('keeps the page when only the billing could not be loaded', async () => {
    signedIn({
      'GET /leases/lease-1/payment-summary': fail(500, 'INTERNAL_ERROR'),
      'GET /leases/lease-1/payments': fail(500, 'INTERNAL_ERROR'),
    })
    const { wrapper } = await mountAt('/en/agency/leases/lease-1')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-payments-error"]'))
    expect(wrapper.get('[data-testid="lease-summary-error"]').text()).toContain(
      'The billing figures could not be loaded.',
    )
    expect(wrapper.get('[data-testid="lease-detail-header"]').text()).toContain('LSE-0001')
  })

  it('says when the lease does not exist, without offering to try again', async () => {
    signedIn({ 'GET /leases/lease-1': fail(404, 'Not Found') })
    const { wrapper } = await mountAt('/en/agency/leases/lease-1')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-load-error"]'))
    expect(wrapper.text()).toContain('This lease could not be found.')
    expect(wrapper.get('[data-testid="lease-load-error"]').find('button').exists()).toBe(false)
  })

  it('tries again when the lease could not be loaded', async () => {
    let fails = true
    const api = signedIn({
      'GET /leases/lease-1': () => (fails ? fail(500, 'INTERNAL_ERROR') : ok({ lease: lease() })),
    })
    const { wrapper } = await mountAt('/en/agency/leases/lease-1')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-load-error"]'))
    expect(wrapper.text()).toContain('This lease could not be loaded.')
    fails = false
    await wrapper.get('[data-testid="lease-load-error"] button').trigger('click')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-detail-header"]'))
    expect(calls(api, 'GET /leases/lease-1')).toHaveLength(2)
  })

  it('opens from the list, by its number or anywhere on its row', async () => {
    signedIn({
      'GET /leases': ok({
        items: [lease()],
        total: 1,
        page: 1,
        page_size: 20,
        total_pages: 1,
      }),
      'GET /leases/stats': ok({
        total: 1,
        active: 0,
        draft: 0,
        expiring_soon: 0,
        expired: 0,
        terminated: 0,
        total_monthly_rent: 0,
      }),
    })
    const { wrapper } = await mountAt('/en/agency/leases')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-row"]'))
    expect(wrapper.get('[data-testid="lease-link"]').attributes('href')).toBe(
      '/en/agency/leases/lease-1',
    )

    // The renter's name is plain text: the click goes to the row.
    await wrapper.get('[data-testid="lease-row"]').findAll('td')[2]!.trigger('click')
    await vi.waitFor(() =>
      expect(router.currentRoute.value.fullPath).toBe('/en/agency/leases/lease-1'),
    )
    await vi.waitFor(() => wrapper.get('[data-testid="lease-detail-header"]'))
  })

  it('speaks French', async () => {
    signedIn()
    const { wrapper } = await mountAt('/fr/agency/leases/lease-1')
    await vi.waitFor(() =>
      expect(wrapper.findAll('[data-testid="lease-payment-row"]')).toHaveLength(2),
    )
    expect(wrapper.get('[data-testid="lease-stage"]').text()).toContain(
      'En attente du premier paiement',
    )
    expect(wrapper.get('[data-testid="lease-stage"]').text()).toContain('Signé le 20 févr. 2026.')
    expect(wrapper.get('[data-testid="lease-detail-rent"]').text()).toBe(fcfa(150000, 'fr'))
    expect(wrapper.text()).toContain('Le 5 du mois')
    expect(wrapper.text()).toContain('3 jours')
    expect(wrapper.text()).toContain('Détenu par l’agence')
    expect(wrapper.text()).toContain('Partiellement payé')
    expect(document.title).toBe('Bail · MAAGI')
  })
})

describe('sign and activate', () => {
  const body = () => new DOMWrapper(document.body)
  const unsigned = () =>
    lease({ status: 'draft', sub_status: 'ready_for_signature', signed_date: null })
  const ready = (extra: Partial<ApiLease> = {}) =>
    lease({
      sub_status: 'ready_to_activate',
      start_date: '2020-01-01T00:00:00Z',
      end_date: '2099-01-01T00:00:00Z',
      ...extra,
    })

  async function open(value: ApiLease, extra: Parameters<typeof signedIn>[0] = {}) {
    const all = signedIn({ 'GET /leases/lease-1': ok({ lease: value }), ...extra })
    const { wrapper } = await mountAt('/en/agency/leases/lease-1')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-detail-header"]'))
    return { wrapper, all }
  }

  async function submitContract(file?: File) {
    await vi.waitFor(() => body().get('[data-testid="lease-sign-file"]'))
    if (file) {
      const input = body().get('[data-testid="lease-sign-file"]')
      Object.defineProperty(input.element, 'files', { value: [file], configurable: true })
      await input.trigger('change')
    }
    await body().get('#lease-sign-form').trigger('submit')
  }
  const pdf = () => new File(['%PDF'], 'contract.pdf', { type: 'application/pdf' })

  it('shows the chosen contract before sending it, and only a file it accepts', async () => {
    URL.createObjectURL = vi.fn<(file: Blob | MediaSource) => string>(() => 'blob:contract')
    URL.revokeObjectURL = vi.fn<(url: string) => void>()
    const { wrapper } = await open(unsigned())
    await wrapper.get('[data-testid="lease-sign"]').trigger('click')
    const choose = async (file: File) => {
      await vi.waitFor(() => body().get('[data-testid="lease-sign-file"]'))
      const input = body().get('[data-testid="lease-sign-file"]')
      Object.defineProperty(input.element, 'files', { value: [file], configurable: true })
      await input.trigger('change')
    }
    await choose(pdf())
    await vi.waitFor(() =>
      expect(body().get('[data-testid="lease-sign-preview"] iframe').attributes('src')).toBe(
        'blob:contract',
      ),
    )
    await choose(new File(['<svg/>'], 'x.svg', { type: 'image/svg+xml' }))
    await vi.waitFor(() =>
      expect(body().find('[data-testid="lease-sign-preview"]').exists()).toBe(false),
    )
    expect(URL.revokeObjectURL).toHaveBeenCalledWith('blob:contract')
  })

  it('uploads the contract, then signs with its address', async () => {
    const { wrapper, all } = await open(unsigned(), {
      'POST /files': ok({ file: { id: 'file-9' } }),
      'PATCH /leases/lease-1': ok({}),
    })
    await wrapper.get('[data-testid="lease-sign"]').trigger('click')
    await submitContract(pdf())
    await vi.waitFor(() => expect(document.body.textContent).toContain('Lease signed.'))
    expect(calls(all, 'PATCH /leases/lease-1')[0]!.body).toEqual({
      action: 'sign',
      signed_contract_url: '/api/v1/files/file-9/download',
    })
  })

  it.each([
    ['no file', undefined, 'Choose the signed contract.'],
    ['a web page', new File(['<p>'], 'a.html', { type: 'text/html' }), 'Use a PDF, JPG or PNG'],
    ['an empty file', new File([], 'a.pdf', { type: 'application/pdf' }), 'This file is empty.'],
  ])('refuses %s without sending anything', async (_name, file, message) => {
    const { wrapper, all } = await open(unsigned())
    await wrapper.get('[data-testid="lease-sign"]').trigger('click')
    await submitContract(file)
    await vi.waitFor(() => expect(document.body.textContent).toContain(message))
    expect(calls(all, 'POST /files')).toHaveLength(0)
    expect(calls(all, 'PATCH /leases/lease-1')).toHaveLength(0)
  })

  it('does not upload the same file again when signing is retried', async () => {
    const { wrapper, all } = await open(unsigned(), {
      'POST /files': ok({ file: { id: 'file-9' } }),
      'PATCH /leases/lease-1': fail(500, 'x', 'x'),
    })
    await wrapper.get('[data-testid="lease-sign"]').trigger('click')
    await submitContract(pdf())
    await vi.waitFor(() => expect(document.body.textContent).toContain('could not be signed'))
    await body().get('#lease-sign-form').trigger('submit')
    await vi.waitFor(() => expect(calls(all, 'PATCH /leases/lease-1')).toHaveLength(2))
    expect(calls(all, 'POST /files')).toHaveLength(1)
  })

  it('never signs a lease that was signed meanwhile', async () => {
    let reads = 0
    const { wrapper, all } = await open(unsigned(), {
      'GET /leases/lease-1': () => ok({ lease: reads++ ? ready() : unsigned() }),
    })
    await wrapper.get('[data-testid="lease-sign"]').trigger('click')
    await submitContract(pdf())
    await vi.waitFor(() => expect(document.body.textContent).toContain('already signed'))
    expect(calls(all, 'POST /files')).toHaveLength(0)
    expect(calls(all, 'PATCH /leases/lease-1')).toHaveLength(0)
  })

  async function confirmActivation(wrapper: Awaited<ReturnType<typeof open>>['wrapper']) {
    await wrapper.get('[data-testid="lease-activate"]').trigger('click')
    await vi.waitFor(() => body().get('[data-testid="confirm-action-confirm"]'))
    await body().get('[data-testid="confirm-action-confirm"]').trigger('click')
  }

  it('activates after confirmation', async () => {
    const { wrapper, all } = await open(ready(), { 'PATCH /leases/lease-1': ok({}) })
    await confirmActivation(wrapper)
    await vi.waitFor(() => expect(document.body.textContent).toContain('Lease activated.'))
    expect(calls(all, 'PATCH /leases/lease-1')[0]!.body).toEqual({ action: 'activate' })
  })

  it('says when the first payment is still missing', async () => {
    const { wrapper } = await open(ready(), {
      'PATCH /leases/lease-1': fail(409, 'LEASE_FIRST_PAYMENT_NOT_COLLECTED', 'x'),
    })
    await confirmActivation(wrapper)
    await vi.waitFor(() =>
      expect(document.body.textContent).toContain('first payment has not been collected'),
    )
  })

  it('waits for the start date', async () => {
    const { wrapper } = await open(ready({ start_date: '2098-01-01T00:00:00Z' }))
    expect(wrapper.get('[data-testid="lease-activate"]').attributes('disabled')).toBeDefined()
    expect(wrapper.get('[data-testid="lease-stage"]').text()).toContain('when the lease starts')
  })

  it('offers nothing without leases:write', async () => {
    const { wrapper } = await open(unsigned(), {
      'POST /auth/refresh': () =>
        ok(
          authResponse('agency_dashboard', {
            primary_role: {
              name: 'Viewer',
              slug: 'viewer',
              ui_profile: 'agency_dashboard',
              permissions: [{ slug: 'leases:read' }],
            },
          }),
        ),
    })
    expect(wrapper.find('[data-testid="lease-sign"]').exists()).toBe(false)
  })

  const awaiting = () => lease({ sub_status: 'awaiting_initial_payment' })
  const rows = (extra: Partial<ApiLeasePaymentRow> = {}) =>
    ok({ payments: [{ ...PAYMENTS[0]!, ...extra }] })

  it('records the first payment against the unpaid invoice', async () => {
    const { wrapper } = await open(awaiting(), {
      'GET /payments/methods': ok({ items: [] }),
    })
    await wrapper.get('[data-testid="lease-record-payment"]').trigger('click')
    await vi.waitFor(() =>
      expect(body().get('[data-testid="record-payment-target"]').text()).toContain('FAC-0001'),
    )
    expect(
      (body().get('[data-testid="record-payment-amount"]').element as HTMLInputElement).value,
    ).toBe('275000')
  })

  it.each([
    ['a payment is clearing', { clearance_status: 'pending', pending_amount: 275000 }, 'to clear'],
    ['nothing is unpaid', { status: 'paid' }, 'no unpaid invoice'],
  ])('asks for no second payment when %s', async (_name, row, message) => {
    const { wrapper } = await open(awaiting(), { 'GET /leases/lease-1/payments': rows(row) })
    await wrapper.get('[data-testid="lease-record-payment"]').trigger('click')
    await vi.waitFor(() => expect(document.body.textContent).toContain(message))
    expect(body().find('[data-testid="record-payment-dialog"]').exists()).toBe(false)
  })

  it('groups the lease in tabs and opens the one in the address', async () => {
    const { wrapper } = await open(lease())
    expect(wrapper.get('[data-testid="lease-tab-information"]').attributes('aria-selected')).toBe(
      'true',
    )
    await wrapper.get('[data-testid="lease-tab-timeline"]').trigger('mousedown', { button: 0 })
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="lease-tab-timeline"]').attributes('aria-selected')).toBe(
        'true',
      ),
    )
    expect(wrapper.get('[data-testid="lease-timeline"]').text()).toContain('Lease created')
  })

  it('records a payment on a running lease, from its invoice or without one', async () => {
    const { wrapper } = await open(lease(), {
      'GET /payments/methods': ok({ items: [] }),
      'GET /leases/lease-1/payments': rows({ status: 'overdue' }),
    })
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="lease-payment-record"]').exists()).toBe(true),
    )
    await wrapper.get('[data-testid="lease-payment-record"]').trigger('click')
    await vi.waitFor(() =>
      expect(body().get('[data-testid="record-payment-target"]').text()).toContain('FAC-0001'),
    )
    expect(wrapper.find('[data-testid="lease-payments-record"]').exists()).toBe(true)
  })

  const cheque = () =>
    rows({ clearance_status: 'pending', pending_amount: 275000, payment_id: 'pay-7' })
  const PATCH = 'PATCH /payments/invoice-settlement/pay-7'

  it.each([
    ['lease-payment-clear', 'Payment cleared.', { action: 'clear' }],
    ['lease-payment-reverse', 'Payment reversed.', { action: 'reverse', reason: 'Bounced' }],
  ])('settles a clearing payment with %s', async (button, message, sent) => {
    const { wrapper, all } = await open(awaiting(), {
      'GET /leases/lease-1/payments': cheque(),
      [PATCH]: ok({}),
    })
    await vi.waitFor(() => wrapper.get(`[data-testid="${button}"]`))
    await wrapper.get(`[data-testid="${button}"]`).trigger('click')
    await vi.waitFor(() => body().get('#clearance-form'))
    if ('reason' in sent) await body().get('#clearance-form textarea').setValue(sent.reason)
    await body().get('#clearance-form').trigger('submit')
    await vi.waitFor(() => expect(document.body.textContent).toContain(message))
    expect(calls(all, PATCH)[0]!.body).toEqual(sent)
  })

  it('asks why before reversing, and says when the payment has moved on', async () => {
    const { wrapper, all } = await open(awaiting(), {
      'GET /leases/lease-1/payments': cheque(),
      [PATCH]: fail(400, 'payment_not_pending_clearance', 'x'),
    })
    await vi.waitFor(() => wrapper.get('[data-testid="lease-payment-reverse"]'))
    await wrapper.get('[data-testid="lease-payment-reverse"]').trigger('click')
    await vi.waitFor(() => body().get('#clearance-form'))
    await body().get('#clearance-form').trigger('submit')
    await vi.waitFor(() => expect(document.body.textContent).toContain('Say why'))
    expect(calls(all, PATCH)).toHaveLength(0)
    await body().get('#clearance-form textarea').setValue('Bounced')
    await body().get('#clearance-form').trigger('submit')
    await vi.waitFor(() =>
      expect(document.body.textContent).toContain('already cleared or reversed'),
    )
  })

  async function openEdit(lease = unsigned(), extra: Parameters<typeof signedIn>[0] = {}) {
    const all = signedIn({
      'GET /leases/lease-1': ok({ lease }),
      'GET /settings/config/first-invoice': ok(RULES),
      ...extra,
    })
    const opened = await mountAt('/en/agency/leases/lease-1/edit')
    await vi.waitFor(() => opened.wrapper.get('[data-testid="lease-edit-form"]'))
    return { ...opened, all }
  }

  it('opens Edit as its own page, with the place and renter fixed', async () => {
    const { wrapper } = await openEdit()
    expect(wrapper.get('[data-testid="lease-edit-fixed"]').text()).toContain('Status')
  })

  /** A lease with saved terms, fees and billing: the ones an edit could overwrite. */
  const detailed = () =>
    ready({
      status: 'active',
      lease_terms: { payment_day: 5, grace_period_days: 3, late_fee_percentage: 200 },
      rental_conditions: {
        fees: {
          recurring_fees: [{ name: 'Maintenance', amount: XOF(10000), fee_type: 'recurring' }],
        },
      },
      settings: { payment_profile: { due_day: 5 } },
    } as Partial<ApiLease>)

  const submitForm = (wrapper: Awaited<ReturnType<typeof openEdit>>['wrapper']) =>
    wrapper.get('[data-testid="lease-edit-form"]').trigger('submit')

  type Page = Awaited<ReturnType<typeof openEdit>>['wrapper']
  const route = (wrapper: Page) => wrapper.vm.$router.currentRoute.value.name
  const heading = (wrapper: Page) =>
    wrapper.get('[data-testid="lease-edit-form"]').attributes('data-step')
  const next = async (wrapper: Page) => {
    const from = heading(wrapper)
    await wrapper.get('[data-testid="lease-edit-next"]').trigger('click')
    await vi.waitFor(() => expect(heading(wrapper)).not.toBe(from))
  }
  const goToReview = async (wrapper: Page) => {
    for (let i = 0; i < 4; i++) await next(wrapper)
    await vi.waitFor(() => wrapper.get('[data-testid="lease-edit-review"]'))
  }
  const setEnd = async (wrapper: Page, day: string) => {
    wrapper.findAllComponents(DatePicker)[1]!.vm.$emit('update:modelValue', day)
    await flushPromises()
  }

  it('walks the old app’s steps, and saves nothing when nothing changed', async () => {
    const { wrapper, all } = await openEdit(detailed())
    expect(heading(wrapper)).toBe('parties')
    await goToReview(wrapper)
    expect(wrapper.get('[data-testid="lease-edit-review"]').text()).toContain('No changes yet')
    expect(wrapper.get('[data-testid="lease-edit-submit"]').attributes('disabled')).toBeDefined()
    await submitForm(wrapper)
    await vi.waitFor(() => expect(route(wrapper)).toBe('agency.leases.view'))
    expect(calls(all, 'PATCH /leases/lease-1')).toHaveLength(0)
  })

  it('stops on the step with a mistake', async () => {
    const { wrapper } = await openEdit(detailed())
    await next(wrapper)
    await wrapper.get('[data-testid="lease-form-rent"]').setValue('0')
    await wrapper.get('[data-testid="lease-edit-next"]').trigger('click')
    await vi.waitFor(() => expect(wrapper.text()).toContain('Enter an amount above zero'))
    expect(heading(wrapper)).toBe('basics')
  })

  it('shows the old and new value on Review, then sends only the change', async () => {
    const { wrapper, all } = await openEdit(detailed(), { 'PATCH /leases/lease-1': ok({}) })
    await setEnd(wrapper, '2099-06-30')
    await goToReview(wrapper)
    const review = wrapper.get('[data-testid="lease-edit-review"]').text()
    expect(review).toContain('1 change to save')
    expect(review).toContain('2099')
    expect(calls(all, 'PATCH /leases/lease-1')).toHaveLength(0)
    await submitForm(wrapper)
    await vi.waitFor(() => expect(route(wrapper)).toBe('agency.leases.view'))
    expect(calls(all, 'PATCH /leases/lease-1')[0]!.body).toEqual({
      end_date: '2099-06-30T00:00:00Z',
    })
  })

  it('stays on the page and says why when the server refuses', async () => {
    const { wrapper } = await openEdit(detailed(), {
      'PATCH /leases/lease-1': fail(400, 'bad'),
    })
    await setEnd(wrapper, '2099-06-30')
    await goToReview(wrapper)
    await submitForm(wrapper)
    await vi.waitFor(() => wrapper.get('[data-testid="lease-edit-error"]'))
    expect(route(wrapper)).toBe('agency.leases.edit')
  })

  it('links to Edit from a signed lease too', async () => {
    const { wrapper } = await open(ready())
    expect(wrapper.get('[data-testid="lease-edit"]').attributes('href')).toContain(
      '/leases/lease-1/edit',
    )
  })

  const active = () => ready({ status: 'active', sub_status: 'active' })
  const AMENDMENT = {
    id: 'amd-1',
    amendment_number: 'AMD-0001',
    amendment_type: 'rent_change',
    status: 'draft',
    effective_date: '2026-06-01T00:00:00Z',
    description: 'Yearly review',
    previous_rent: XOF(150000),
    new_rent: XOF(160000),
  }
  const LIST = 'GET /leases/lease-1/amendments'

  it('creates a rent amendment', async () => {
    const { wrapper, all } = await open(active(), {
      [LIST]: ok([]),
      'POST /leases/lease-1/amendments': ok(AMENDMENT),
    })
    await wrapper.get('[data-testid="amendment-new"]').trigger('click')
    await vi.waitFor(() => body().get('#amendment-form'))
    await body().get('#amendment-form').trigger('submit')
    await vi.waitFor(() => expect(document.body.textContent).toContain('Enter a valid amount.'))
    expect(calls(all, 'POST /leases/lease-1/amendments')).toHaveLength(0)
  })

  it('approves an amendment after confirmation', async () => {
    const approve = 'POST /leases/lease-1/amendments/amd-1/approve'
    const { wrapper, all } = await open(active(), { [LIST]: ok([AMENDMENT]), [approve]: ok({}) })
    await vi.waitFor(() => wrapper.get('[data-testid="amendment-approve"]'))
    await wrapper.get('[data-testid="amendment-approve"]').trigger('click')
    expect(calls(all, approve)).toHaveLength(0)
    await vi.waitFor(() => body().get('[data-testid="confirm-action-confirm"]'))
    await body().get('[data-testid="confirm-action-confirm"]').trigger('click')
    await vi.waitFor(() => expect(document.body.textContent).toContain('approved and applied'))
    expect(calls(all, approve)).toHaveLength(1)
  })

  it('will not approve an extension the lease has already passed', async () => {
    const { wrapper } = await open(active(), {
      [LIST]: ok([{ ...AMENDMENT, new_rent: null, new_end_date: '2030-01-01T00:00:00Z' }]),
    })
    await vi.waitFor(() => wrapper.get('[data-testid="amendment-approve"]'))
    expect(wrapper.get('[data-testid="amendment-approve"]').attributes('disabled')).toBeDefined()
  })

  const TRANSFER = {
    id: 'tr-1',
    from_renter_id: 'renter-1',
    to_renter_id: 'renter-2',
    transfer_type: 'full_transfer',
    status: 'draft',
    effective_date: '2026-06-01T00:00:00Z',
    description: 'Moving out',
    deposit_action: 'transfer',
  }
  const transfersOf = (extra: Record<string, unknown> = {}) => ({
    [LIST]: ok([]),
    'GET /leases/lease-1/transfers': ok([{ ...TRANSFER, ...extra }]),
    'GET /renters/renter-1': ok({ renter: { id: 'renter-1', first_name: 'Kouassi' } }),
    'GET /renters/renter-2': ok({ renter: { id: 'renter-2', first_name: 'Awa' } }),
  })

  it('approves a transfer, naming the new renter', async () => {
    const approve = 'POST /leases/lease-1/transfers/tr-1/approve'
    const { wrapper, all } = await open(active(), { ...transfersOf(), [approve]: ok({}) })
    await vi.waitFor(() => expect(wrapper.get('[data-testid="transfer"]').text()).toContain('Awa'))
    await wrapper.get('[data-testid="transfer-approve"]').trigger('click')
    await vi.waitFor(() => expect(document.body.textContent).toContain('moves to Awa now'))
    await body().get('[data-testid="confirm-action-confirm"]').trigger('click')
    await vi.waitFor(() => expect(calls(all, approve)).toHaveLength(1))
  })

  it('will not approve a transfer made for a former renter', async () => {
    const { wrapper } = await open(active(), transfersOf({ from_renter_id: 'renter-9' }))
    await vi.waitFor(() => wrapper.get('[data-testid="transfer-approve"]'))
    expect(wrapper.get('[data-testid="transfer-approve"]').attributes('disabled')).toBeDefined()
  })

  it('turns auto-renewal off, with a reason', async () => {
    const route = 'POST /leases/lease-1/opt-out-renewal'
    const { wrapper, all } = await open(
      { ...active(), lease_terms: { auto_renewal: true } },
      { [LIST]: ok([]), [route]: ok(null) },
    )
    await wrapper.get('[data-testid="auto-renewal-off"]').trigger('click')
    await vi.waitFor(() => body().get('#reject-reason-form textarea'))
    await body().get('#reject-reason-form textarea').setValue('Renter is leaving')
    await body().get('#reject-reason-form').trigger('submit')
    await vi.waitFor(() => expect(calls(all, route)).toHaveLength(1))
    expect(calls(all, route)[0]!.body).toEqual({ reason: 'Renter is leaving' })
  })

  it('creates a payment link to copy', async () => {
    const issue = 'POST /payment-links'
    const { wrapper, all } = await open(active(), {
      [LIST]: ok([]),
      'GET /payment-links': ok({ items: [] }),
      [issue]: ok({ id: 'pl-1', url: 'https://example.test/pay/secret' }),
    })
    await vi.waitFor(() => wrapper.get('[data-testid="payment-link-form"]'))
    await wrapper.get('[data-testid="payment-link-form"]').trigger('submit')
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="payment-link-url"]').element).toHaveProperty(
        'value',
        'https://example.test/pay/secret',
      ),
    )
    expect(calls(all, issue)[0]!.body).toEqual({ lease_id: 'lease-1', channel: 'none' })
  })

  it('confirms a transfer that is waiting, from the top of the page', async () => {
    const settle = 'PATCH /payments/invoice-settlement/pay-9'
    const { wrapper, all } = await open(
      ready({ status: 'pending', sub_status: 'awaiting_initial_payment' }),
      {
        'GET /leases/lease-1/payments': ok({
          payments: [
            {
              id: 'row-1',
              invoice_id: 'inv-1',
              payment_id: 'pay-9',
              clearance_status: 'pending',
              pending_amount: 50500,
              status: 'overdue',
              due_date: '2026-03-01T00:00:00Z',
              amount_due: XOF(50500),
              amount_paid: XOF(0),
            },
          ],
        }),
        [settle]: ok({}),
      },
    )
    await vi.waitFor(() => wrapper.get('[data-testid="lease-confirm-money"]'))
    expect(wrapper.find('[data-testid="lease-record-payment"]').exists()).toBe(false)
    await wrapper.get('[data-testid="lease-confirm-money"]').trigger('click')
    await vi.waitFor(() => body().get('form'))
    await body().get('form').trigger('submit')
    await vi.waitFor(() => expect(calls(all, settle)).toHaveLength(1))
    expect(calls(all, settle)[0]!.body).toMatchObject({ action: 'clear' })
  })
})

describe('rent withholding and commission', () => {
  const RATE = {
    id: 'rate-1',
    scope: 'lease',
    calc_type: 'percentage',
    rate_percent: 8,
    effective_from: '2026-03-01T00:00:00Z',
  }
  async function open(extra: Parameters<typeof signedIn>[0] = {}) {
    const all = signedIn({
      'GET /leases/lease-1': ok({
        lease: lease({ rent_withholding: { from: '2026-03-01T00:00:00Z' } }),
      }),
      'GET /leases/withholding-rule': ok({
        available: true,
        rule: { rates: [{ rate_bps: 1500 }, { rate_bps: 1200 }] },
      }),
      'GET /commission-rules': ok([RATE]),
      'GET /commission-rules/effective': ok(RATE),
      ...extra,
    })
    const { wrapper } = await mountAt('/en/agency/leases/lease-1')
    await vi.waitFor(() => wrapper.get('[data-testid="commission-rate-row"]'))
    return { wrapper, all }
  }

  it('shows the withholding and the rate that applies', async () => {
    const { wrapper } = await open()
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="withholding-status"]').text()).toContain('Withheld since'),
    )
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="withholding-rate"]').text()).toMatch(/12%.*15%/),
    )
    expect(wrapper.get('[data-testid="commission-effective"]').text()).toContain('8 %')
    expect(wrapper.get('[data-testid="commission-effective"]').text()).toContain(
      'Set on this lease',
    )
  })

  it('stops the withholding only after a confirmation', async () => {
    const { wrapper, all } = await open({ 'PATCH /leases/lease-1': ok({}) })
    await vi.waitFor(() => wrapper.get('[data-testid="withholding-stop"]'))
    await wrapper.get('[data-testid="withholding-stop"]').trigger('click')
    expect(calls(all, 'PATCH /leases/lease-1')).toHaveLength(0)
    const body = new DOMWrapper(document.body)
    await vi.waitFor(() => body.get('[data-testid="confirm-action-confirm"]'))
    await body.get('[data-testid="confirm-action-confirm"]').trigger('click')
    await vi.waitFor(() => expect(calls(all, 'PATCH /leases/lease-1')).toHaveLength(1))
    expect(calls(all, 'PATCH /leases/lease-1')[0]!.body).toEqual({
      rent_withholding: { from: null },
    })
  })
})

describe('lease parties', () => {
  it('lists none, with a way to add one', async () => {
    signedIn({ 'GET /leases/lease-1/parties': ok({ parties: [], total: 0 }) })
    const { wrapper } = await mountAt('/en/agency/leases/lease-1')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-party-add"]'))
    expect(wrapper.get('[data-testid="lease-parties"]').text()).toContain(
      'No parties on this lease yet.',
    )
  })

  it('edits the details of a person who is not a renter', async () => {
    const all = signedIn({
      'GET /leases/lease-1/parties': ok({
        parties: [{ id: 'p1', role: 'occupant', full_name: 'Awa', phone: '12' }],
        total: 1,
      }),
      'PATCH /leases/lease-1/parties/p1': ok({ party: {} }),
    })
    const { wrapper } = await mountAt('/en/agency/leases/lease-1')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-party-edit"]'))
    await wrapper.get('[data-testid="lease-party-edit"]').trigger('click')
    await wrapper.get('[data-testid="lease-party-name"]').setValue('Awa Brou')
    await wrapper.get('[data-testid="lease-party-email"]').setValue('awa@example.com')
    await wrapper.get('[data-testid="lease-party-form"]').trigger('submit')
    await vi.waitFor(() => expect(calls(all, 'PATCH /leases/lease-1/parties/p1')).toHaveLength(1))
    // The old phone number, short as it is, does not block the change.
    expect(calls(all, 'PATCH /leases/lease-1/parties/p1')[0]!.body).toEqual({
      role: 'occupant',
      notes: '',
      salutation: '',
      full_name: 'Awa Brou',
      phone: '12',
      email: 'awa@example.com',
    })
  })

  it('adds an existing renter with a share and a note', async () => {
    const all = signedIn({
      'GET /leases/lease-1/parties': ok({ parties: [], total: 0 }),
      'GET /renters': ok({
        renter_profiles: [{ id: 'renter-2', full_name: 'Awa Brou', status: 'active' }],
        total: 1,
      }),
      'POST /leases/lease-1/parties': ok({ party: {} }),
    })
    const { wrapper } = await mountAt('/en/agency/leases/lease-1')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-party-add"]'))
    await wrapper.get('[data-testid="lease-party-add"]').trigger('click')
    await wrapper.get('[data-testid="lease-party-search"]').setValue('awa')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-party-result"]'))
    await wrapper.get('[data-testid="lease-party-result"]').trigger('click')
    await wrapper.get('[data-testid="lease-party-share"]').setValue('40')
    await wrapper.get('[data-testid="lease-party-notes"]').setValue('Sister')
    await wrapper.get('[data-testid="lease-party-form"]').trigger('submit')
    await vi.waitFor(() => expect(calls(all, 'POST /leases/lease-1/parties')).toHaveLength(1))
    expect(calls(all, 'POST /leases/lease-1/parties')[0]!.body).toEqual({
      renter_id: 'renter-2',
      role: 'occupant',
      responsible_share: 40,
      notes: 'Sister',
    })
  })

  it('adds another person, who is not a renter', async () => {
    const all = signedIn({
      'GET /leases/lease-1/parties': ok({ parties: [], total: 0 }),
      'POST /leases/lease-1/parties': ok({ party: {} }),
    })
    const { wrapper } = await mountAt('/en/agency/leases/lease-1')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-party-add"]'))
    await wrapper.get('[data-testid="lease-party-add"]').trigger('click')
    await wrapper.get('[data-testid="lease-party-who-person"]').trigger('click')
    await wrapper.get('[data-testid="lease-party-name"]').setValue(' testing ')
    await wrapper.get('[data-testid="lease-party-email"]').setValue('someone@example.com')
    await wrapper.get('[data-testid="lease-party-form"]').trigger('submit')
    await vi.waitFor(() => expect(calls(all, 'POST /leases/lease-1/parties')).toHaveLength(1))
    expect(calls(all, 'POST /leases/lease-1/parties')[0]!.body).toEqual({
      full_name: 'testing',
      email: 'someone@example.com',
      role: 'occupant',
    })
  })

  it('edits and removes a party', async () => {
    const all = signedIn({
      'GET /leases/lease-1/parties': ok({
        parties: [{ id: 'p1', role: 'occupant', full_name: 'testing', responsible_share: 20 }],
        total: 1,
      }),
      'PATCH /leases/lease-1/parties/p1': ok({ party: {} }),
      'DELETE /leases/lease-1/parties/p1': ok({}),
    })
    const { wrapper } = await mountAt('/en/agency/leases/lease-1')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-party-row"]'))
    await wrapper.get('[data-testid="lease-party-edit"]').trigger('click')
    await wrapper.get('[data-testid="lease-party-share"]').setValue('30')
    await wrapper.get('[data-testid="lease-party-form"]').trigger('submit')
    await vi.waitFor(() => expect(calls(all, 'PATCH /leases/lease-1/parties/p1')).toHaveLength(1))
    expect(calls(all, 'PATCH /leases/lease-1/parties/p1')[0]!.body).toEqual({
      role: 'occupant',
      notes: '',
      responsible_share: 30,
      salutation: '',
      full_name: 'testing',
      phone: '',
      email: '',
    })
    await wrapper.get('[data-testid="lease-party-remove"]').trigger('click')
    await vi.waitFor(() =>
      expect(document.querySelector('[data-testid="confirm-action-confirm"]')).not.toBeNull(),
    )
    document.querySelector<HTMLElement>('[data-testid="confirm-action-confirm"]')!.click()
    await vi.waitFor(() => expect(calls(all, 'DELETE /leases/lease-1/parties/p1')).toHaveLength(1))
  })

  it('terminates a running lease with a reason and a date', async () => {
    const all = signedIn({
      'GET /leases/lease-1': ok({ lease: lease({ status: 'active' }) }),
      'PATCH /leases/lease-1': ok({}),
    })
    const { wrapper } = await mountAt('/en/agency/leases/lease-1')
    const body = () => new DOMWrapper(document.body)
    await vi.waitFor(() => wrapper.get('[data-testid="lease-more"]'))
    await wrapper.get('[data-testid="lease-more"]').trigger('keydown', { key: 'Enter' })
    await vi.waitFor(() => body().get('[data-testid="lease-more-end"]'))
    await body().get('[data-testid="lease-more-end"]').trigger('keydown', { key: 'Enter' })
    await vi.waitFor(() => body().get('#lease-end-form'))
    await body().get('[data-testid="lease-end-reason"]').setValue('Moving out')
    await body().get('#lease-end-form').trigger('submit')
    await vi.waitFor(() => expect(calls(all, 'PATCH /leases/lease-1')).toHaveLength(1))
    expect(calls(all, 'PATCH /leases/lease-1')[0]!.body).toMatchObject({
      action: 'terminate',
      reason: 'Moving out',
    })
  })

  it('downloads the agreement the server builds from the lease', async () => {
    const all = signedIn({
      'GET /leases/lease-1': ok({ lease: lease({ status: 'active' }) }),
      'POST /documents/generate': ok({ document_id: 'doc-1', download_url: 'https://files/x.pdf' }),
    })
    const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    const { wrapper } = await mountAt('/en/agency/leases/lease-1')
    const body = () => new DOMWrapper(document.body)
    await vi.waitFor(() => wrapper.get('[data-testid="lease-more"]'))
    await wrapper.get('[data-testid="lease-more"]').trigger('keydown', { key: 'Enter' })
    await vi.waitFor(() => body().get('[data-testid="lease-more-agreement"]'))
    await body().get('[data-testid="lease-more-agreement"]').trigger('keydown', { key: 'Enter' })
    await vi.waitFor(() => expect(click).toHaveBeenCalled())
    expect(calls(all, 'POST /documents/generate')[0]!.body).toMatchObject({
      document_type: 'lease',
      entity_ref: 'lease:lease-1',
    })
    click.mockRestore()
  })

  it('sends reminders only after saying they go to every active lease', async () => {
    const all = signedIn({
      'GET /leases/lease-1': ok({ lease: lease({ status: 'active' }) }),
      'POST /reminders/process': ok({ rent_due: 'processed', overdue: 'processed' }),
    })
    const { wrapper } = await mountAt('/en/agency/leases/lease-1')
    const body = () => new DOMWrapper(document.body)
    await vi.waitFor(() => wrapper.get('[data-testid="lease-more"]'))
    await wrapper.get('[data-testid="lease-more"]').trigger('keydown', { key: 'Enter' })
    await vi.waitFor(() => body().get('[data-testid="lease-more-reminder"]'))
    await body().get('[data-testid="lease-more-reminder"]').trigger('keydown', { key: 'Enter' })
    await vi.waitFor(() => body().get('[data-testid="confirm-action"]'))
    expect(body().get('[data-testid="confirm-action"]').text()).toContain('every active lease')
    expect(calls(all, 'POST /reminders/process')).toHaveLength(0)
    await body().get('[data-testid="confirm-action-confirm"]').trigger('click')
    await vi.waitFor(() => expect(calls(all, 'POST /reminders/process')).toHaveLength(1))
  })
})

describe("the renter's tax number on withholding", () => {
  async function open(renter: Record<string, unknown>) {
    const all = signedIn({
      'GET /leases/lease-1': ok({
        lease: lease({
          renter_id: 'renter-1',
          rent_withholding: { from: '2026-03-01T00:00:00Z' },
        }),
      }),
      'GET /leases/withholding-rule': ok({
        available: true,
        rule: { requires_renter_tax_number: true, rates: [{ rate_bps: 1500 }] },
      }),
      'GET /renters/renter-1': ok({ renter: { id: 'renter-1', ...renter } }),
      'PATCH /renters/renter-1': ok({}),
    })
    const { wrapper } = await mountAt('/en/agency/leases/lease-1')
    await vi.waitFor(() => wrapper.get('[data-testid="withholding-edit"]'))
    return { wrapper, all, body: new DOMWrapper(document.body) }
  }

  it('asks an organisation without one and saves it on the renter', async () => {
    const { wrapper, all } = await open({ renter_type: 'company' })
    await vi.waitFor(() => wrapper.get('[data-testid="renter-tax-number-input"]'))
    await wrapper.get('[data-testid="renter-tax-number-input"]').setValue(' ci 123 ')
    await wrapper.get('[data-testid="renter-tax-number-save"]').trigger('click')
    await vi.waitFor(() => expect(calls(all, 'PATCH /renters/renter-1')).toHaveLength(1))
    expect(calls(all, 'PATCH /renters/renter-1')[0]!.body).toEqual({ tax_number: 'CI 123' })
  })

  it('keeps Save off in the dialog while the number is missing', async () => {
    const { wrapper, body } = await open({ renter_type: 'company' })
    await wrapper.get('[data-testid="withholding-edit"]').trigger('click')
    await vi.waitFor(() => body.get('[data-testid="withholding-needs-tax-number"]'))
    expect(body.get('[data-testid="withholding-save"]').attributes('disabled')).toBeDefined()
  })

  it('asks a private individual nothing', async () => {
    const { wrapper, all, body } = await open({ renter_type: 'individual' })
    await wrapper.get('[data-testid="withholding-edit"]').trigger('click')
    await vi.waitFor(() => expect(calls(all, 'GET /renters/renter-1').length).toBeGreaterThan(0))
    await vi.waitFor(() => body.get('[data-testid="withholding-save"]'))
    expect(body.find('[data-testid="renter-tax-number-input"]').exists()).toBe(false)
    expect(body.get('[data-testid="withholding-save"]').attributes('disabled')).toBeUndefined()
  })
})
