import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, type VueWrapper } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import {
  billPaidSchema,
  disbursementActionSchema,
  disbursementFormSchema,
  disbursementPaymentSchema,
  emptyDisbursement,
} from '../features/payouts/schemas'
import { applyBrand } from '../lib/brand'
import { authResponse, fail, lastCall, mockApi, mountAt, ok, setBrowserLanguages } from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
  // jsdom has no scrollIntoView; shadcn's Select scrolls its chosen option into view.
  Element.prototype.scrollIntoView ??= () => {}
})
afterEach(() => {
  applyBrand(null)
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const owner = (over: Record<string, unknown>) => ({
  account_id: `acc-${over.owner_id}`,
  owner_salutation: '',
  currency: 'XOF',
  has_primary_bank: true,
  period_start: '2026-12-01T00:00:00Z',
  brought_forward: 0,
  collected: 0,
  commission: 0,
  deductions: 0,
  adjustments: 0,
  property_count: 1,
  balance: 0,
  in_progress: 0,
  not_cleared: 0,
  deferred: 0,
  available: 0,
  status: 'nothing_to_pay',
  ...over,
})
const YAO = owner({
  owner_id: 'owner-1',
  owner_name: 'Kouassi Yao',
  owner_salutation: 'mr',
  owner_code: 'P-0012',
  property_count: 2,
  brought_forward: 120000,
  collected: 650000,
  commission: 65000,
  deductions: 70000,
  balance: 700000,
  in_progress: 250000,
  available: 450000,
  status: 'ready',
})
const DIALLO = owner({
  owner_id: 'owner-2',
  owner_name: 'Aminata Diallo',
  owner_salutation: 'mrs',
  owner_code: 'P-0027',
  has_primary_bank: false,
  balance: 673400,
  available: 673400,
  not_cleared: 85000,
  status: 'ready',
})
const PALMIERS = owner({
  owner_id: 'owner-3',
  owner_name: 'SCI Les Palmiers',
  owner_code: 'P-0031',
  property_count: 4,
  balance: -120000,
  available: -120000,
  status: 'owes_agency',
})
const FUNDS = {
  as_of: '2026-12-23T00:00:00Z',
  totals: {
    currency: 'XOF',
    available: 1123400,
    owners_ready: 2,
    in_progress: 250000,
    owners_in_flight: 1,
    not_cleared: 85000,
    owed_by_owners: 120000,
    owners_owing: 1,
  },
  owners: [YAO, DIALLO, PALMIERS],
}
const DESTINATIONS = {
  items: [
    {
      id: 'dest-1',
      payee_type: 'owner',
      payee_id: 'owner-1',
      kind: 'bank_transfer',
      label: 'Ecobank CI',
      is_primary: true,
      verified: true,
      active: true,
      details: { bank_name: 'Ecobank CI', account_number: '••••4821' },
    },
  ],
}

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
    'GET /accounts/owners/funds': ok(FUNDS),
    'GET /accounts/owners/funds/owner-1': ok({
      as_of: FUNDS.as_of,
      summary: YAO,
      lines: [],
      open_disbursements: [],
      uncleared_payments: [],
      unexplained: 0,
    }),
    'GET /accounts/agency/funds': ok({
      currency: 'XOF',
      agency_funds: 2000000,
      advances_outstanding: 0,
      approved_unpaid: 0,
      available: 2000000,
      awaiting_approval: 0,
    }),
    'GET /payment-destinations': ok(DESTINATIONS),
    ...extra,
  })
}

const settle = async () => {
  await new Promise((r) => setTimeout(r, 20))
  await flushPromises()
}
const body = () => document.body
const node = <T extends HTMLElement = HTMLElement>(id: string) =>
  body().querySelector<T>(`[data-testid="${id}"]`)
async function click(id: string) {
  const el = node(id)
  if (!el) throw new Error(`No ${id}`)
  el.click()
  await settle()
}
async function type(id: string, value: string) {
  const input = node<HTMLInputElement>(id)
  if (!input) throw new Error(`No ${id}`)
  input.value = value
  input.dispatchEvent(new Event('input'))
  await settle()
}
async function open(path = '/en/agency/finance/payouts') {
  const mounted = await mountAt(path)
  await vi.waitFor(() => expect(node('funds-row-owner-1')).not.toBeNull())
  await settle()
  return mounted
}
const rows = (w: VueWrapper) =>
  w
    .findAll('[data-testid^="funds-row-"]')
    .filter((r) => !r.attributes('data-testid')?.includes('skeleton'))

describe('Payouts: Funds', () => {
  it('shows the totals and every owner, the one with the most to pay first', async () => {
    signedIn()
    const { wrapper } = await open()
    expect(node('funds-kpi-available-value')?.textContent).toMatch(/1\D?123\D?400/)
    expect(rows(wrapper).map((r) => r.attributes('data-testid'))).toEqual([
      'funds-row-owner-2',
      'funds-row-owner-1',
      'funds-row-owner-3',
    ])
    expect(node('funds-row-owner-1')?.textContent).toContain('Mr Kouassi Yao')
    expect(node('funds-status-owner-3')?.textContent).toContain('Owes the agency')
    // Nothing to pay to an owner who owes the agency.
    expect(node<HTMLButtonElement>('funds-disburse-owner-3')?.disabled).toBe(true)
  })

  it('narrows the table to owners who owe the agency from the KPI, and back', async () => {
    signedIn()
    const { wrapper } = await open()
    await click('funds-kpi-owed-filter')
    expect(rows(wrapper).map((r) => r.attributes('data-testid'))).toEqual(['funds-row-owner-3'])
    await click('funds-kpi-owed-filter')
    expect(rows(wrapper)).toHaveLength(3)
  })

  it('finds an owner by name, accents ignored, and keeps the search in the URL', async () => {
    signedIn()
    const { wrapper } = await open()
    await type('payouts-search', 'aminàta')
    await new Promise((r) => setTimeout(r, 250))
    await settle()
    expect(rows(wrapper).map((r) => r.attributes('data-testid'))).toEqual(['funds-row-owner-2'])
    const { router } = await import('./helpers')
    expect(router.currentRoute.value.query.q).toBe('aminàta')
  })

  it('says plainly when the funds cannot be read', async () => {
    signedIn({ 'GET /accounts/owners/funds': fail(500, 'internal_error') })
    await mountAt('/en/agency/finance/payouts')
    await vi.waitFor(() => expect(node('funds-error')).not.toBeNull())
    expect(node('funds-error')?.textContent).toContain('Owner funds could not be loaded')
  })

  it('opens the legacy ?tab=owners link on Funds', async () => {
    signedIn()
    await open('/en/agency/finance/payouts?tab=owners')
    expect(node('payouts-tab-funds')?.getAttribute('data-state')).toBe('active')
  })
})

describe('Payouts: a batch from the selection', () => {
  it('prepares a batch for the owners selected, with their available funds', async () => {
    const calls = signedIn({
      'POST /payment-batches': ok({
        id: 'batch-1',
        reference: 'LOT-2026-014',
        notes: '',
        created_at: '2026-12-23T10:00:00Z',
        status: 'prepared',
        currency: 'XOF',
        total: 1123400,
        from_funds_total: 1123400,
        advance_total: 0,
        rows_total: 2,
        rows_failed: 0,
        rows_awaiting_approval: 0,
        rows: [],
      }),
    })
    await open()
    await click('funds-select-owner-1')
    await click('funds-select-owner-2')
    expect(node('funds-selection-count')?.textContent).toContain('2 owners selected')
    expect(node('funds-selection-total')?.textContent).toMatch(/1\D?123\D?400/)
    await click('funds-prepare-batch')
    await vi.waitFor(() => expect(node('batch-plan-row-owner-1')).not.toBeNull())
    await click('batch-plan-submit')
    await vi.waitFor(() =>
      expect(calls.some((c) => c.route === 'POST /payment-batches')).toBe(true),
    )
    const sent = calls.find((c) => c.route === 'POST /payment-batches')!.body as {
      rows: { owner_id: string; amount: number; advance: number; method: string }[]
    }
    expect(sent.rows).toEqual(
      expect.arrayContaining([
        { owner_id: 'owner-1', amount: 450000, advance: 0, method: 'bank_transfer' },
        // No bank on file: Mobile Money.
        { owner_id: 'owner-2', amount: 673400, advance: 0, method: 'mobile_money' },
      ]),
    )
    await vi.waitFor(() => expect(node('batch-plan-result')?.textContent).toContain('LOT-2026-014'))
  })
})

describe('Payouts: New disbursement', () => {
  it("pays an owner from the row's $ into their primary account, as a draft", async () => {
    const calls = signedIn({
      'POST /disbursements': ok({
        id: 'd-9',
        payee_type: 'owner',
        payee_id: 'owner-1',
        amount: { amount: 300000, currency: 'XOF' },
        method: 'bank_transfer',
        status: 'draft',
        created_at: '2026-12-23T10:00:00Z',
      }),
    })
    await open()
    await click('funds-disburse-owner-1')
    // Straight to step 2, the owner's figures and their available funds filled in.
    await vi.waitFor(() => expect(node('disbursement-owner-funds')).not.toBeNull())
    await vi.waitFor(() =>
      expect(node<HTMLInputElement>('disbursement-amount')?.value).toBe('450000'),
    )
    await vi.waitFor(() =>
      expect(node('destination-option-dest-1')?.getAttribute('data-state')).toBe('checked'),
    )
    await type('disbursement-amount', '300000')
    await click('new-disbursement-next')
    await vi.waitFor(() => expect(node('disbursement-review-step')).not.toBeNull())
    expect(node('review-payTo')?.textContent).toContain('Mr Kouassi Yao')
    expect(node('review-into')?.textContent).toContain('Ecobank CI')
    await type('disbursement-notes', 'December rent, Cocody villa')
    await click('new-disbursement-submit')
    await vi.waitFor(() => expect(calls.some((c) => c.route === 'POST /disbursements')).toBe(true))
    expect(calls.find((c) => c.route === 'POST /disbursements')!.body).toEqual({
      payee_type: 'owner',
      payee_id: 'owner-1',
      amount: { amount: 300000, currency: 'XOF' },
      method: 'bank_transfer',
      destination_id: 'dest-1',
      notes: 'December rent, Cocody villa',
      payee_name_hint: 'Mr Kouassi Yao',
    })
    await vi.waitFor(() => expect(node('payouts-notice')?.textContent).toContain('Mr Kouassi Yao'))
  })

  it('asks how to pay more than the owner has, and sends an advance as a one-owner batch', async () => {
    const calls = signedIn({
      'POST /payment-batches': ok({
        id: 'batch-2',
        reference: 'LOT-2026-015',
        notes: '',
        created_at: '2026-12-23T10:00:00Z',
        status: 'awaiting_approval',
        currency: 'XOF',
        total: 600000,
        from_funds_total: 450000,
        advance_total: 150000,
        rows_total: 1,
        rows_failed: 0,
        rows_awaiting_approval: 1,
        rows: [],
      }),
    })
    await open()
    await click('funds-disburse-owner-1')
    await vi.waitFor(() =>
      expect(node<HTMLInputElement>('disbursement-amount')?.value).toBe('450000'),
    )
    await type('disbursement-amount', '600000')
    await vi.waitFor(() => expect(node('disbursement-shortfall')).not.toBeNull())
    await click('new-disbursement-next')
    // No choice made: it stays on step 2.
    expect(node('disbursement-amount-step')).not.toBeNull()
    await click('shortfall-advance')
    await click('new-disbursement-next')
    await vi.waitFor(() => expect(node('disbursement-review-step')).not.toBeNull())
    expect(node('new-disbursement-submit')?.textContent).toContain('Send for approval')
    await click('new-disbursement-submit')
    await vi.waitFor(() =>
      expect(calls.some((c) => c.route === 'POST /payment-batches')).toBe(true),
    )
    expect(calls.find((c) => c.route === 'POST /payment-batches')!.body).toEqual({
      notes: '',
      rows: [{ owner_id: 'owner-1', amount: 600000, advance: 150000, method: 'bank_transfer' }],
    })
    expect(calls.some((c) => c.route === 'POST /disbursements')).toBe(false)
  })

  it('pays the tax authority by name, in cash by hand', async () => {
    const calls = signedIn({
      'GET /payment-destinations': ok({ items: [] }),
      'POST /disbursements': ok({
        id: 'd-10',
        payee_type: 'tax_authority',
        payee_id: 'x',
        amount: { amount: 95000, currency: 'XOF' },
        method: 'cash',
        status: 'draft',
        created_at: '2026-12-23T10:00:00Z',
      }),
    })
    await open()
    await click('payouts-new')
    await vi.waitFor(() => expect(node('disbursement-payee-step')).not.toBeNull())
    await click('payee-type-tax_authority')
    await type('payee-free-name', 'DGI Abidjan-Plateau')
    await click('new-disbursement-next')
    await vi.waitFor(() => expect(node('disbursement-amount-step')).not.toBeNull())
    await type('disbursement-amount', '95000')
    await click('new-disbursement-next')
    await vi.waitFor(() => expect(node('disbursement-review-step')).not.toBeNull())
    expect(node('review-into')?.textContent).toContain('Cash, paid by hand')
    await click('new-disbursement-submit')
    await vi.waitFor(() => expect(calls.some((c) => c.route === 'POST /disbursements')).toBe(true))
    const sent = calls.find((c) => c.route === 'POST /disbursements')!.body as Record<
      string,
      unknown
    >
    expect(sent).toMatchObject({
      payee_type: 'tax_authority',
      amount: { amount: 95000, currency: 'XOF' },
      method: 'cash',
      destination_id: null,
      payee_name_hint: 'DGI Abidjan-Plateau',
    })
    expect(sent.payee_id).toMatch(/^[0-9a-f-]{36}$/)
  })

  it('asks for an account only once the step is confirmed', async () => {
    signedIn({ 'GET /payment-destinations': ok({ items: [] }) })
    await open()
    await click('payouts-new')
    await vi.waitFor(() => expect(node('disbursement-payee-step')).not.toBeNull())
    await click('payee-type-other')
    await type('payee-free-name', 'Mairie de Cocody')
    await click('new-disbursement-next')
    await vi.waitFor(() => expect(node('disbursement-amount-step')).not.toBeNull())
    await type('disbursement-amount', '75000')
    await type('disbursement-reason', "Taxe d'enlèvement des ordures 2026, immeuble Les Lauriers")
    await click('method-bank_transfer')
    const step = () => node('disbursement-amount-step')?.textContent ?? ''
    expect(step()).not.toContain('Choose the account the money goes into')
    await click('new-disbursement-next')
    expect(step()).toContain('Choose the account the money goes into')
    // Back to a payment by hand: the error goes.
    await click('method-cash')
    expect(step()).not.toContain('Choose the account the money goes into')
  })

  it('adds an account in its own dialog and uses it for the payment', async () => {
    let saved: unknown[] = []
    const calls = signedIn({
      'GET /payment-destinations': () => ok({ items: saved }),
      'POST /payment-destinations': (b) => {
        const d = {
          id: 'dest-9',
          payee_type: 'owner',
          payee_id: 'owner-2',
          kind: 'mobile_money',
          label: (b as { display_label: string }).display_label,
          is_primary: true,
          verified: false,
          active: true,
          details: { provider: 'orange', phone: '•••• 47 12' },
        }
        saved = [d]
        return ok(d)
      },
    })
    await open()
    await click('funds-disburse-owner-2')
    await vi.waitFor(() => expect(node('disbursement-amount-step')).not.toBeNull())
    await click('method-bank_transfer')
    await click('add-destination-toggle')
    await vi.waitFor(() => expect(node('destination-dialog')).not.toBeNull())
    // Its title in the header, its actions in the footer.
    const dialog = node('destination-dialog')!
    expect(dialog.querySelector('[data-slot="dialog-header"]')?.textContent).toContain(
      'Add new destination',
    )
    expect(
      dialog.querySelector('[data-slot="dialog-footer"] [data-testid="destination-save"]'),
    ).not.toBeNull()
    // Mobile Money, with the owner's name already as the holder.
    const kind = node('destination-kind')!
    kind.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await settle()
    const option = [...body().querySelectorAll<HTMLElement>('[role="option"]')].find((o) =>
      o.textContent?.includes('Mobile Money'),
    )
    option?.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await settle()
    expect(node<HTMLInputElement>('destination-account_name')?.value).toBe('Mrs Aminata Diallo')
    await type('destination-label', 'Orange Money perso')
    await type('destination-phone', '+225 07 08 47 12 12')
    await click('destination-save')
    await vi.waitFor(() =>
      expect(calls.some((c) => c.route === 'POST /payment-destinations')).toBe(true),
    )
    expect(calls.find((c) => c.route === 'POST /payment-destinations')!.body).toMatchObject({
      payee_type: 'owner',
      payee_id: 'owner-2',
      payee_name: 'Mrs Aminata Diallo',
      destination_kind: 'mobile_money',
      display_label: 'Orange Money perso',
      details: {
        provider: 'wave',
        phone: '+225 07 08 47 12 12',
        account_name: 'Mrs Aminata Diallo',
      },
    })
    await vi.waitFor(() => expect(node('destination-dialog')).toBeNull())
    await vi.waitFor(() =>
      expect(node('destination-option-dest-9')?.getAttribute('data-state')).toBe('checked'),
    )
    expect(node('method-mobile_money')?.getAttribute('data-state')).toBe('checked')
  })

  it('says the accounts could not be loaded, and still pays by hand', async () => {
    const calls = signedIn({
      'GET /payment-destinations': fail(500, 'PAYMENT_DESTINATION_UNEXPECTED_ERROR'),
      'POST /disbursements': ok({
        id: 'd-11',
        payee_type: 'owner',
        payee_id: 'owner-1',
        amount: { amount: 100000, currency: 'XOF' },
        method: 'cash',
        status: 'draft',
        created_at: '2026-12-23T10:00:00Z',
      }),
    })
    await open()
    await click('funds-disburse-owner-1')
    await vi.waitFor(() => expect(node('disbursement-accounts-error')).not.toBeNull())
    expect(node('disbursement-no-account')).toBeNull()
    await type('disbursement-amount', '100000')
    await click('new-disbursement-next')
    await vi.waitFor(() => expect(node('disbursement-review-step')).not.toBeNull())
    await click('new-disbursement-submit')
    await vi.waitFor(() => expect(calls.some((c) => c.route === 'POST /disbursements')).toBe(true))
    expect(calls.find((c) => c.route === 'POST /disbursements')!.body).toMatchObject({
      method: 'cash',
      destination_id: null,
    })
  })

  it('names an owner by their code when the account has no name', async () => {
    signedIn({
      'GET /accounts/owners/funds': ok({
        ...FUNDS,
        owners: [{ ...YAO, owner_name: '', owner_salutation: '' }],
      }),
    })
    await open()
    expect(node('funds-row-owner-1')?.textContent).toContain('P-0012')
    expect(node('funds-disburse-owner-1')?.getAttribute('aria-label')).toBe('Disburse to P-0012')
  })

  it('needs a name before leaving step 1', async () => {
    signedIn()
    await open()
    await click('payouts-new')
    await vi.waitFor(() => expect(node('disbursement-payee-step')).not.toBeNull())
    await click('new-disbursement-next')
    expect(node('disbursement-payee-step')?.textContent).toContain('Choose who is paid.')
  })
})

describe('disbursementFormSchema', () => {
  const ctx = { currency: 'XOF', ownerAvailable: 450000, ownerOwes: false, agencyAvailable: 100000 }
  const issues = (values: object, c = ctx) => {
    const r = disbursementFormSchema(c).safeParse({ ...emptyDisbursement(), ...values })
    return r.success ? [] : r.error.issues.map((i) => `${i.path.join('.')}:${i.message}`)
  }
  const base = { payee_id: 'owner-1', payee_name: 'Mr Kouassi Yao', amount: '300000' }

  it('accepts a payment within what the owner has', () => {
    expect(issues(base)).toEqual([])
  })
  it('asks for a choice above it, and refuses an advance the agency cannot fund', () => {
    expect(issues({ ...base, amount: '500000' })).toContain(
      'shortfall:payouts.new.validation.shortfallChoice',
    )
    expect(issues({ ...base, amount: '500000', shortfall: 'advance' })).toEqual([])
    expect(issues({ ...base, amount: '600000', shortfall: 'advance' })).toContain(
      'shortfall:payouts.new.validation.agencyShort',
    )
  })
  it('pays nothing to an owner who owes the agency', () => {
    expect(issues(base, { ...ctx, ownerOwes: true })).toContain(
      'amount:payouts.new.validation.ownerOwes',
    )
  })
  it('needs an account for a transfer, a reason for "other", bills for a vendor', () => {
    expect(issues({ ...base, method: 'bank_transfer' })).toContain(
      'destination_id:payouts.new.validation.accountRequired',
    )
    expect(
      issues({ payee_type: 'other', payee_name: 'Mairie de Cocody', amount: '5000', notes: 'x' }),
    ).toContain('notes:payouts.new.validation.reasonRequired')
    expect(
      issues({ payee_type: 'vendor', payee_id: 'v-1', payee_name: 'Plomberie Kassi' }),
    ).toContain('bill_ids:payouts.new.validation.billsRequired')
  })
  it('refuses an amount XOF cannot have', () => {
    expect(issues({ ...base, amount: '12.5' })).toContain(
      'amount:payouts.new.validation.amountInvalid',
    )
  })
})

/* ---------------- Payables ---------------- */

const disbursement = (over: Record<string, unknown>) => ({
  payee_type: 'owner',
  payee_id: 'owner-1',
  payee_snapshot: { name: 'Kouassi Yao', code: 'P-0012' },
  payee_salutation: 'mr',
  amount: { amount: 300000, currency: 'XOF' },
  method: 'bank_transfer',
  status: 'draft',
  created_at: '2026-12-20T09:00:00Z',
  funding: { source: 'owner_funds', advance: 0, batch_id: null },
  destination_snapshot: { label: 'Ecobank CI', kind: 'bank_transfer', number_tail: '4821' },
  ...over,
})
const DRAFT = disbursement({ id: 'd-1' })
const DRAFT_2 = disbursement({
  id: 'd-2',
  payee_id: 'owner-2',
  payee_snapshot: { name: 'Aminata Diallo', code: 'P-0027' },
  payee_salutation: 'mrs',
  amount: { amount: 150000, currency: 'XOF' },
  method: 'mobile_money',
  destination_snapshot: { label: 'Orange Money 07 •• 18', kind: 'mobile_money' },
})
const SIGNING = disbursement({
  id: 'd-3',
  payee_type: 'vendor',
  payee_id: 'vendor-1',
  payee_snapshot: { display_name: 'Plomberie Akwaba SARL', code: 'V-0004' },
  payee_salutation: '',
  amount: { amount: 85000, currency: 'XOF' },
  method: 'check',
  status: 'pending_signature',
  signature_requested_at: '2026-12-21T10:00:00Z',
  destination_snapshot: null,
})
const page = (items: unknown[]) => ({
  items,
  total: items.length,
  page: 1,
  page_size: 20,
  total_pages: 1,
  has_next: false,
  has_previous: false,
  amount_total: (items as { amount: { amount: number } }[]).reduce(
    (s, i) => s + i.amount.amount,
    0,
  ),
  currency: 'XOF',
})
const KPIS = {
  pending_signature_count: 2,
  pending_signature_total: 450000,
  pending_deposit_count: 1,
  pending_deposit_total: 85000,
  pending_confirmation_count: 0,
  pending_confirmation_total: 0,
  due_within_7d_count: 0,
  due_within_7d_total: 0,
  currency: 'XOF',
}
const BILL = {
  id: 'bill-1',
  reference: 'FAC-2026-118',
  description: 'Réparation fuite cuisine, villa Cocody',
  total_amount: { amount: 85000, currency: 'XOF' },
  vendor_id: 'vendor-1',
  vendor_name: 'Plomberie Akwaba SARL',
  bearer_type: 'owner',
  due_date: '2026-12-10',
}
const CASH_BILL = {
  id: 'bill-2',
  description: 'Achat ampoules parties communes',
  total_amount: { amount: 12500, currency: 'XOF' },
  recipient_name: 'Quincaillerie du Plateau',
  bearer_type: 'agency',
  funded_by: 'agency',
}

function payablesApi(extra: Parameters<typeof mockApi>[0] = {}) {
  return signedIn({
    'GET /disbursements': (_b, _i, query) =>
      ok(
        page(
          [DRAFT, DRAFT_2, SIGNING].filter((d) =>
            String(query?.status ?? '')
              .split(',')
              .includes(d.status as string),
          ),
        ),
      ),
    'GET /disbursements/kpis': ok(KPIS),
    'GET /expenses': ok({ items: [CASH_BILL, BILL], total: 2, page: 1, has_next: false }),
    'GET /payments/methods': ok({
      items: [
        {
          code: 'cash',
          label_en: 'Cash',
          label_fr: 'Espèces',
          sort_order: 1,
          settles_async: false,
        },
        { code: 'wave', label_en: 'Wave', label_fr: 'Wave', sort_order: 2, settles_async: false },
      ],
    }),
    ...extra,
  })
}
async function openPayables(query = '') {
  const mounted = await mountAt(`/en/agency/finance/payouts?tab=payables${query}`)
  await vi.waitFor(() => expect(node('payables-row-d-1')).not.toBeNull())
  await settle()
  return mounted
}
async function menu(wrapper: VueWrapper, trigger: string, item: string) {
  await wrapper.get(`[data-testid="${trigger}"]`).trigger('keydown', { key: 'Enter' })
  await flushPromises()
  const el = await vi.waitFor(() => {
    const found = node(item)
    if (!found) throw new Error(`No ${item} in the menu`)
    return found
  })
  el.click()
  await settle()
}
const patches = (calls: ReturnType<typeof mockApi>, route: string) =>
  calls.filter((c) => c.route === route).map((c) => c.body)

describe('Payouts: Payables', () => {
  it('lists what is still to pay, by step, with the payee as the disbursement recorded them', async () => {
    const calls = payablesApi()
    await openPayables()
    expect(calls.find((c) => c.route === 'GET /disbursements')!.query.status).toBe(
      'draft,pending_signature,deposited',
    )
    expect(node('payables-row-d-1')?.textContent).toContain('Mr Kouassi Yao')
    expect(node('payables-row-d-1')?.textContent).toContain('P-0012')
    expect(node('payables-row-d-3')?.textContent).toContain('Plomberie Akwaba SARL')
    expect(node('payables-status-d-3')?.textContent).toContain('Awaiting signature')
    expect(node('payables-step-draft-value')?.textContent).toMatch(/450\D?000/)
    expect(node('payables-step-bills-value')?.textContent).toMatch(/97\D?500/)
    // The bills, soonest due first, the overdue one in red.
    const order = [...body().querySelectorAll('[data-testid="payables-bills"] tbody tr')].map((r) =>
      r.getAttribute('data-testid'),
    )
    expect(order).toEqual(['payables-bill-bill-1', 'payables-bill-bill-2'])
    expect(node('payables-bill-due-bill-1')?.className).toContain('text-destructive')
  })

  it('narrows the table to one step from its card, the cards above the tabs like Funds', async () => {
    const calls = payablesApi()
    await openPayables()
    const strip = node('payables-steps')!
    const tabs = body().querySelector('[role="tablist"]')!
    expect(strip.compareDocumentPosition(tabs) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    await click('payables-step-pending_signature-filter')
    await vi.waitFor(() =>
      expect(lastCall(calls.filter((c) => c.route === 'GET /disbursements'))!.query.status).toBe(
        'pending_signature',
      ),
    )
    await vi.waitFor(() => expect(node('payables-row-d-1')).toBeNull())
    expect(node('payables-row-d-3')).not.toBeNull()
  })

  it('requests a signature from the row menu at once', async () => {
    const calls = payablesApi({
      'PATCH /disbursements/d-1': ok({ ...DRAFT, status: 'pending_signature' }),
    })
    const { wrapper } = await openPayables()
    await menu(wrapper, 'payables-actions-d-1', 'payables-action-request_signature-d-1')
    await vi.waitFor(() =>
      expect(patches(calls, 'PATCH /disbursements/d-1')).toEqual([{ action: 'request_signature' }]),
    )
    await vi.waitFor(() =>
      expect(node('payouts-notice')?.textContent).toContain(
        'Signature requested for Mr Kouassi Yao',
      ),
    )
  })

  it('asks for the payment reference before recording a disbursement as sent', async () => {
    const calls = payablesApi({
      'PATCH /disbursements/d-3': ok({ ...SIGNING, status: 'deposited' }),
    })
    const { wrapper } = await openPayables()
    await menu(wrapper, 'payables-actions-d-3', 'payables-action-mark_deposited-d-3')
    await vi.waitFor(() => expect(node('disbursement-action-dialog')).not.toBeNull())
    expect(node('disbursement-action-dialog')?.textContent).toContain('Record as sent')
    await click('disbursement-action-submit')
    await vi.waitFor(() =>
      expect(node('disbursement-action-dialog')?.textContent).toContain('Enter the reference.'),
    )
    expect(patches(calls, 'PATCH /disbursements/d-3')).toEqual([])
    await type('disbursement-action-text', 'CHQ-0045871 SGBCI')
    await click('disbursement-action-submit')
    await vi.waitFor(() =>
      expect(patches(calls, 'PATCH /disbursements/d-3')).toEqual([
        { action: 'mark_deposited', deposit_reference: 'CHQ-0045871 SGBCI' },
      ]),
    )
    await vi.waitFor(() => expect(node('disbursement-action-dialog')).toBeNull())
    expect(node('payouts-notice')?.textContent).toContain('recorded as sent')
  })

  it('cancels with a reason, and shows the backend refusal in the dialog', async () => {
    const calls = payablesApi({
      'PATCH /disbursements/d-1': fail(409, 'disbursement_has_payments'),
    })
    const { wrapper } = await openPayables()
    await menu(wrapper, 'payables-actions-d-1', 'payables-action-cancel-d-1')
    await vi.waitFor(() => expect(node('disbursement-action-dialog')).not.toBeNull())
    await type('disbursement-action-text', 'Owner asked to hold it until January')
    await click('disbursement-action-submit')
    await vi.waitFor(() =>
      expect(node('disbursement-action-error')?.textContent).toContain(
        'can no longer be cancelled',
      ),
    )
    expect(patches(calls, 'PATCH /disbursements/d-1')).toEqual([
      { action: 'cancel', reason: 'Owner asked to hold it until January' },
    ])
  })

  it('requests the signatures of the drafts ticked, one by one', async () => {
    const calls = payablesApi({
      'PATCH /disbursements/d-1': ok({ ...DRAFT, status: 'pending_signature' }),
      'PATCH /disbursements/d-2': ok({ ...DRAFT_2, status: 'pending_signature' }),
    })
    await openPayables()
    expect(node('payables-select-d-3')).toBeNull() // only drafts can be ticked
    await click('payables-select-all')
    await vi.waitFor(() =>
      expect(node('payables-selection-count')?.textContent).toContain('2 selected'),
    )
    await click('payables-request-signatures')
    await vi.waitFor(() => {
      expect(patches(calls, 'PATCH /disbursements/d-1')).toEqual([{ action: 'request_signature' }])
      expect(patches(calls, 'PATCH /disbursements/d-2')).toEqual([{ action: 'request_signature' }])
    })
    await vi.waitFor(() =>
      expect(node('payouts-notice')?.textContent).toContain(
        'Signature requested for 2 disbursements',
      ),
    )
  })

  it('opens a disbursement from ?d=, with its lifecycle, ledger and payments, and adds a payment', async () => {
    const detail = {
      ...SIGNING,
      notes: 'Facture FAC-2026-118, fuite cuisine',
      bills: [
        {
          expense_id: 'bill-1',
          reference: 'FAC-2026-118',
          description: 'Réparation fuite cuisine, villa Cocody',
          amount: 85000,
          currency: 'XOF',
          expense_status: 'approved',
          released: false,
        },
      ],
      ledger_entries: [
        {
          account_type: 'agency',
          entry_type: 'debit',
          category: 'vendor_payment',
          agency_bucket: 'cash',
          amount: -30000,
          currency: 'XOF',
          occurred_at: '2026-12-22T10:00:00Z',
        },
      ],
    }
    const calls = payablesApi({
      'GET /disbursements/d-3': ok(detail),
      'GET /disbursements/d-3/payments': ok({
        payments: [
          {
            id: 'p-1',
            disbursement_id: 'd-3',
            amount: { amount: 30000, currency: 'XOF' },
            channel: 'cash',
            recipient_type: 'vendor',
            paid_at: '2026-12-22T00:00:00Z',
            reference: 'REC-0091',
            created_at: '2026-12-22T10:00:00Z',
          },
        ],
        paid: { amount: 30000, currency: 'XOF' },
        remaining: { amount: 55000, currency: 'XOF' },
      }),
      'POST /disbursements/d-3/payments': ok({ id: 'p-2' }),
    })
    await mountAt('/en/agency/finance/payouts?tab=payables&d=d-3')
    await vi.waitFor(() => expect(node('disbursement-sheet-amount')).not.toBeNull())
    await settle()
    expect(node('disbursement-sheet-name')?.textContent).toContain('Plomberie Akwaba SARL')
    expect(node('disbursement-sheet-event-signatureRequested')?.textContent).not.toContain(
      'Pending',
    )
    expect(node('disbursement-sheet-event-deposited')?.textContent).toContain('Pending')
    expect(node('disbursement-sheet-bills')?.textContent).toContain('FAC-2026-118')
    expect(node('disbursement-sheet-ledger')?.textContent).toContain('Agency account · cash held')
    await vi.waitFor(() =>
      expect(node('disbursement-sheet-remaining')?.textContent).toMatch(/55\D?000/),
    )
    // Actions in the pinned footer.
    expect(node('disbursement-sheet-mark_deposited')).not.toBeNull()
    expect(node('disbursement-sheet-cancel')).not.toBeNull()

    await click('disbursement-sheet-add-payment')
    await vi.waitFor(() => expect(node('disbursement-payment-dialog')).not.toBeNull())
    await type('disbursement-payment-amount', '60000')
    await click('disbursement-payment-submit')
    await vi.waitFor(() =>
      expect(node('disbursement-payment-dialog')?.textContent).toContain(
        'more than is still to pay',
      ),
    )
    await type('disbursement-payment-amount', '55000')
    await type('disbursement-payment-reference', 'REC-0102')
    await click('disbursement-payment-submit')
    await vi.waitFor(() =>
      expect(calls.some((c) => c.route === 'POST /disbursements/d-3/payments')).toBe(true),
    )
    const sent = calls.find((c) => c.route === 'POST /disbursements/d-3/payments')!.body as Record<
      string,
      unknown
    >
    expect(sent).toMatchObject({
      amount: { amount: 55000, currency: 'XOF' },
      channel: 'check',
      reference: 'REC-0102',
    })
    expect(sent.paid_at).toMatch(/^\d{4}-\d{2}-\d{2}$/)
  })

  it('records a bill with no vendor as already paid, with the day, method and reference', async () => {
    const calls = payablesApi({ 'PATCH /expenses/bill-2': ok({ ...CASH_BILL, status: 'paid' }) })
    await openPayables()
    await click('payables-bill-pay-bill-2')
    await vi.waitFor(() => expect(node('bill-paid-dialog')).not.toBeNull())
    expect(node('bill-paid-dialog')?.textContent).toContain('Quincaillerie du Plateau')
    await type('bill-paid-reference', 'Reçu n° 004512')
    await click('bill-paid-submit')
    await vi.waitFor(() =>
      expect(calls.some((c) => c.route === 'PATCH /expenses/bill-2')).toBe(true),
    )
    const sent = calls.find((c) => c.route === 'PATCH /expenses/bill-2')!.body as Record<
      string,
      unknown
    >
    expect(sent).toMatchObject({ action: 'mark-paid', payment_reference: 'Reçu n° 004512' })
    expect(Number.isNaN(Date.parse(String(sent.paid_at)))).toBe(false)
    await vi.waitFor(() =>
      expect(node('payouts-notice')?.textContent).toContain(
        'Quincaillerie du Plateau recorded as paid',
      ),
    )
  })

  it('prepares a vendor payment for a bill, with that bill ticked', async () => {
    payablesApi({ 'GET /vendors': ok({ items: [], total: 0, page: 1, has_next: false }) })
    const { wrapper } = await openPayables()
    await menu(wrapper, 'payables-bill-pay-bill-1', 'payables-bill-prepare-bill-1')
    await vi.waitFor(() => expect(node('bill-option-bill-1')).not.toBeNull())
    expect(node('bill-option-bill-1')?.getAttribute('data-state')).toBe('checked')
  })

  it('says plainly when the disbursements cannot be read', async () => {
    payablesApi({ 'GET /disbursements': fail(500, 'internal_error') })
    await mountAt('/en/agency/finance/payouts?tab=payables')
    await vi.waitFor(() => expect(node('payables-error')).not.toBeNull())
  })
})

describe('Payables schemas', () => {
  it('needs a reference to send or confirm, a reason to cancel or fail', () => {
    expect(disbursementActionSchema('mark_deposited').safeParse({ text: '  ' }).success).toBe(false)
    expect(disbursementActionSchema('confirm').safeParse({ text: 'VIR-889' }).success).toBe(true)
    const cancel = disbursementActionSchema('cancel').safeParse({ text: '' })
    expect(cancel.success).toBe(false)
    expect(cancel.error?.issues[0]?.message).toBe('payouts.payables.actionDialog.validation.reason')
  })

  it('takes a payment of at most what is still to pay', () => {
    const schema = disbursementPaymentSchema({ currency: 'XOF', remaining: 55000 })
    const base = { channel: 'cash', paid_at: '2026-12-22', reference: '' }
    expect(schema.safeParse({ ...base, amount: '55 000' }).success).toBe(true)
    expect(schema.safeParse({ ...base, amount: '55001' }).success).toBe(false)
    expect(schema.safeParse({ ...base, amount: '0' }).success).toBe(false)
    expect(schema.safeParse({ ...base, amount: '100.5' }).success).toBe(false)
  })

  it('refuses a bill paid in the future', () => {
    const schema = billPaidSchema('2026-12-23')
    const base = { channel: '', channel_detail: '', reference: '' }
    expect(schema.safeParse({ ...base, paid_at: '2026-12-23' }).success).toBe(true)
    expect(schema.safeParse({ ...base, paid_at: '2026-12-24' }).success).toBe(false)
    expect(schema.safeParse({ ...base, paid_at: '' }).success).toBe(false)
  })
})
