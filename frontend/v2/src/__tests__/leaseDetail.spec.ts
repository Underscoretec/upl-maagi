import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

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
