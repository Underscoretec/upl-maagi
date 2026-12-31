import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, type VueWrapper } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import {
  advanceRejectSchema,
  billPaidSchema,
  disbursementActionSchema,
  disbursementFormSchema,
  disbursementPaymentSchema,
  emptyDisbursement,
  exceptionNoteSchema,
} from '../features/payouts/schemas'
import {
  batchDraftRows,
  batchFileName,
  batchInstructionsCsv,
  batchSendableRows,
} from '../features/payouts/display'
import type { ApiBatchRow } from '../features/payouts/types'
import { listDisbursements, listPaidBills } from '../features/payouts/api'
import { formatDate } from '../lib/format'
import { applyBrand } from '../lib/brand'
import { queryClient } from '../lib/query'
import { ownerKeys } from '../features/owners/api'
import {
  authResponse,
  fail,
  lastCall,
  mockApi,
  mountAt,
  ok,
  router,
  setBrowserLanguages,
} from './helpers'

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

  it('opens the batch it prepared in the Batches tab', async () => {
    const prepared = {
      id: 'batch-1',
      reference: 'LOT-2026-014',
      notes: '',
      created_at: '2026-12-23T10:00:00Z',
      status: 'ready',
      currency: 'XOF',
      total: 450000,
      from_funds_total: 450000,
      advance_total: 0,
      rows_total: 1,
      rows_failed: 0,
      rows_awaiting_approval: 0,
      rows: [BATCH_ROWS[0]],
    }
    signedIn({
      'POST /payment-batches': ok(prepared),
      'GET /payment-batches': ok([prepared]),
      'GET /payment-batches/batch-1': ok(prepared),
    })
    await open()
    await click('funds-select-owner-1')
    await click('funds-prepare-batch')
    await vi.waitFor(() => expect(node('batch-plan-row-owner-1')).not.toBeNull())
    await click('batch-plan-submit')
    await vi.waitFor(() => expect(node('batch-plan-view')).not.toBeNull())
    await click('batch-plan-view')
    await vi.waitFor(() => expect(node('batch-sheet-row-owner-1')).not.toBeNull())
    expect(router.currentRoute.value.query).toMatchObject({ tab: 'batches', b: 'batch-1' })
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

  it('starts the tax authority with a name and refuses it cleared', async () => {
    signedIn({ 'GET /payment-destinations': ok({ items: [] }) })
    await open()
    await click('payouts-new')
    await vi.waitFor(() => expect(node('disbursement-payee-step')).not.toBeNull())
    await click('payee-type-tax_authority')
    expect((node('payee-free-name') as HTMLInputElement).value).toBe('Tax authority')
    await type('payee-free-name', '   ')
    await click('new-disbursement-next')
    await vi.waitFor(() => expect(document.body.textContent).toContain("Enter the payee's name."))
    expect(node('disbursement-payee-step')).not.toBeNull()
    expect(node('disbursement-amount-step')).toBeNull()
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
    expect(node('funds-row-owner-1')?.textContent?.split('P-0012')).toHaveLength(2) // once, not twice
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

function payablesApi(extra: Parameters<typeof mockApi>[0] = {}, permissions?: string[]) {
  return signedIn(
    {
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
    },
    permissions,
  )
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
    // A toast, not a bar on the page.
    expect(node('payouts-notice')?.closest('[data-sonner-toaster]')).not.toBeNull()
    expect(node('payouts-view')?.querySelector('[data-testid="payouts-notice"]')).toBeNull()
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

  it('shows the steps, payments and "already paid" only with financial:update, as the API asks', async () => {
    payablesApi(
      {
        'GET /disbursements/d-3': ok(SIGNING),
        'GET /disbursements/d-3/payments': ok({
          payments: [],
          paid: { amount: 0, currency: 'XOF' },
          remaining: { amount: 85000, currency: 'XOF' },
        }),
      },
      ['financial:view', 'financial:read', 'disbursements:prepare'],
    )
    await openPayables()
    // No status menu, no drafts to tick.
    expect(node('payables-actions-d-1')).toBeNull()
    expect(node('payables-actions-d-3')).toBeNull()
    expect(node('payables-select-all')).toBeNull()
    expect(node('payables-select-d-1')).toBeNull()
    // A vendor's bill can still be prepared (disbursements:prepare); a bill with no vendor has nothing to do.
    expect(node('payables-bill-pay-bill-1')?.textContent).toContain('Prepare')
    expect(node('payables-bill-pay-bill-2')).toBeNull()
    // The side panel shows the disbursement, but none of its steps.
    await click('payables-view-d-3')
    await vi.waitFor(() => expect(node('disbursement-sheet-amount')).not.toBeNull())
    await settle()
    expect(node('disbursement-sheet-mark_deposited')).toBeNull()
    expect(node('disbursement-sheet-cancel')).toBeNull()
    expect(node('disbursement-sheet-add-payment')).toBeNull()
  })

  it('says plainly when the disbursements cannot be read', async () => {
    payablesApi({ 'GET /disbursements': fail(500, 'internal_error') })
    await mountAt('/en/agency/finance/payouts?tab=payables')
    await vi.waitFor(() => expect(node('payables-error')).not.toBeNull())
  })
})

const BATCH = {
  id: 'batch-7',
  reference: 'B20261222-01',
  notes: 'Reversements de décembre',
  created_at: '2026-12-22T09:30:00Z',
  created_by_name: 'Awa Traoré',
  status: 'awaiting_approval',
  has_issues: true,
  currency: 'XOF',
  total: 1500000,
  from_funds_total: 1273400,
  advance_total: 226600,
  rows_total: 4,
  rows_failed: 1,
  rows_awaiting_approval: 1,
  rows_advance_rejected: 0,
  rows_paid: 0,
  rows_stopped: 0,
}
const batchRow = <T extends Record<string, unknown>>(over: T) => ({
  currency: 'XOF',
  from_funds: 0,
  advance: 0,
  state: 'prepared',
  disbursement_id: null,
  advance_id: null,
  ...over,
})
const BATCH_ROWS = [
  batchRow({
    id: 'row-1',
    owner_id: 'owner-1',
    owner_name: 'Kouassi Yao',
    owner_salutation: 'mr',
    amount: 450000,
    from_funds: 450000,
    method: 'bank_transfer',
    disbursement_id: 'd-11',
    disbursement_status: 'draft',
    destination_label: 'Ecobank CI ••4821',
  }),
  batchRow({
    id: 'row-2',
    owner_id: 'owner-2',
    owner_name: 'Aminata Diallo',
    owner_salutation: 'mrs',
    amount: 800000,
    from_funds: 673400,
    advance: 126600,
    method: 'mobile_money',
    disbursement_id: 'd-12',
    disbursement_status: 'pending_signature',
    advance_id: 'adv-2',
    advance_status: 'approved',
  }),
  batchRow({
    id: 'row-3',
    owner_id: 'owner-4',
    owner_name: 'Ibrahim Koné',
    owner_salutation: 'mr',
    amount: 250000,
    from_funds: 150000,
    advance: 100000,
    method: 'bank_transfer',
    disbursement_id: 'd-13',
    disbursement_status: 'pending_signature',
    advance_id: 'adv-3',
    advance_status: 'requested',
    destination_label: 'SGBCI ••0917',
  }),
  batchRow({
    id: 'row-4',
    owner_id: 'owner-3',
    owner_name: 'SCI Les Palmiers',
    amount: 90000,
    method: 'check',
    state: 'failed',
    error_code: 'insufficient_funds',
  }),
]
const BATCH_DETAIL = { ...BATCH, rows: BATCH_ROWS }

function batchesApi(extra: Parameters<typeof mockApi>[0] = {}, permissions?: string[]) {
  return signedIn(
    {
      'GET /payment-batches': ok([BATCH]),
      'GET /payment-batches/batch-7': ok(BATCH_DETAIL),
      ...extra,
    },
    permissions,
  )
}
async function openBatches(query = '') {
  const mounted = await mountAt(`/en/agency/finance/payouts?tab=batches${query}`)
  await vi.waitFor(() => expect(node('batches-row-batch-7')).not.toBeNull())
  await settle()
  return mounted
}
async function openBatch() {
  await openBatches()
  await click('batches-view-batch-7')
  await vi.waitFor(() => expect(node('batch-sheet-row-owner-1')).not.toBeNull())
  await settle()
}

describe('Payouts: Batches', () => {
  it('lists the batches with their funding and status, and opens one in a wide panel kept in ?b=', async () => {
    batchesApi()
    await openBatches()
    const row = node('batches-row-batch-7')!
    expect(row.textContent).toContain('B20261222-01')
    expect(row.textContent).toContain('Awa Traoré')
    expect(node('batches-total-batch-7')?.textContent).toMatch(/1\D?500\D?000/)
    expect(node('batches-status-batch-7')?.textContent).toContain('Waiting for approval')
    expect(node('batches-issues-batch-7')?.textContent).toContain('Needs attention')

    row.querySelector('td')!.click()
    await vi.waitFor(() => expect(node('batch-sheet-row-owner-2')).not.toBeNull())
    expect(router.currentRoute.value.query.b).toBe('batch-7')
    expect(node('batch-sheet')?.className).toContain('sm:max-w-4xl')
    expect(node('batch-sheet-reference')?.textContent).toContain('B20261222-01')
    expect(node('batch-sheet-awaiting')?.textContent).toContain('1 advance waits')
    // One payment per owner: funds and advance together.
    expect(node('batch-sheet-payment-owner-2')?.textContent).toMatch(/800\D?000/)
    expect(node('batch-sheet-row-owner-2')?.textContent).toContain('Mrs Aminata Diallo')
    expect(node('batch-sheet-row-owner-2')?.textContent).toContain('Advance approved')
    expect(node('batch-sheet-advance-owner-2')?.getAttribute('href')).toBe(
      '/en/agency/owners/owner-2/advances/adv-2',
    )
    expect(node('batch-sheet-error-owner-3')?.textContent).toContain('funds changed')
  })

  it('opens a batch straight from ?b=', async () => {
    batchesApi()
    await mountAt('/en/agency/finance/payouts?tab=batches&b=batch-7')
    await vi.waitFor(() => expect(node('batch-sheet-row-owner-1')).not.toBeNull())
  })

  it('gives the sending instructions by method, and downloads each list as a CSV', async () => {
    batchesApi()
    const blobs: Blob[] = []
    vi.stubGlobal(
      'URL',
      Object.assign(URL, {
        createObjectURL: (blob: Blob) => (blobs.push(blob), 'blob:batch'),
        revokeObjectURL: () => {},
      }),
    )
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    await openBatch()
    const groups = [...body().querySelectorAll('[data-testid^="batch-sheet-instructions-"]')].map(
      (g) => g.getAttribute('data-testid'),
    )
    // Transfers first; the failed cheque row has nothing to send.
    expect(groups).toEqual([
      'batch-sheet-instructions-bank_transfer',
      'batch-sheet-instructions-mobile_money',
    ])
    expect(node('batch-sheet-instructions-bank_transfer')?.textContent).toContain('2 payments')
    expect(node('batch-sheet-no-account-owner-2')?.textContent).toContain('No account on file')
    await click('batch-sheet-download-bank_transfer')
    expect(blobs).toHaveLength(1)
    expect(blobs[0]!.type).toContain('text/csv')
  })

  it('sends the drafts for signature, and says which rows could not move', async () => {
    const signed = {
      ...BATCH_DETAIL,
      rows: BATCH_ROWS.map((r) =>
        r.id === 'row-1' ? { ...r, disbursement_status: 'pending_signature' } : r,
      ),
    }
    let current: typeof BATCH_DETAIL = BATCH_DETAIL
    const calls = batchesApi({
      'GET /payment-batches/batch-7': () => ok(current),
      'PATCH /payment-batches/batch-7': () => {
        current = signed
        return ok({
          batch: signed,
          done: 1,
          not_done: [
            {
              row_id: 'row-3',
              owner_name: 'Ibrahim Koné',
              owner_salutation: 'mr',
              code: 'advance_awaiting_approval',
            },
          ],
        })
      },
    })
    await openBatch()
    expect(node('batch-sheet-request-signature')?.textContent).toContain('Send for signature (1)')
    await click('batch-sheet-request-signature')
    await vi.waitFor(() =>
      expect(patches(calls, 'PATCH /payment-batches/batch-7')).toEqual([
        { action: 'request_signature' },
      ]),
    )
    await vi.waitFor(() =>
      expect(node('batch-sheet-outcome')?.textContent).toContain(
        '1 disbursement sent for signature.',
      ),
    )
    // A toast that stays: what moved, then each owner it could not move, and why.
    expect(node('batch-sheet-outcome')?.textContent).toContain(
      'Mr Ibrahim Koné: The advance is waiting for approval.',
    )
    expect(node('batch-sheet-outcome')?.closest('[data-sonner-toaster]')).not.toBeNull()
    // Yao is signed now: two payments can be recorded as sent.
    await vi.waitFor(() =>
      expect(node('batch-sheet-mark-sent')?.textContent).toContain('Record as sent (2)'),
    )
    expect(node('batch-sheet-request-signature')).toBeNull()
  })

  it('asks for the payment reference before recording the batch as sent', async () => {
    const calls = batchesApi({
      'PATCH /payment-batches/batch-7': ok({
        batch: {
          ...BATCH_DETAIL,
          rows: BATCH_ROWS.map((r) =>
            r.id === 'row-2'
              ? { ...r, disbursement_status: 'deposited', advance_status: 'disbursed' }
              : r,
          ),
        },
        done: 1,
        not_done: [],
      }),
    })
    await openBatch()
    // Koné's advance still waits for approval, so only Diallo can go.
    expect(node('batch-sheet-mark-sent')?.textContent).toContain('Record as sent (1)')
    await click('batch-sheet-mark-sent')
    await vi.waitFor(() => expect(node('batch-sent-dialog')).not.toBeNull())
    expect(node('batch-sent-dialog')?.textContent).toMatch(/1 payment, .*800\D?000/)
    await click('batch-sent-submit')
    await vi.waitFor(() =>
      expect(node('batch-sent-dialog')?.textContent).toContain('Enter the reference.'),
    )
    expect(patches(calls, 'PATCH /payment-batches/batch-7')).toEqual([])
    await type('batch-sent-reference', 'OM-7731-0045 Orange Money')
    await click('batch-sent-submit')
    await vi.waitFor(() =>
      expect(patches(calls, 'PATCH /payment-batches/batch-7')).toEqual([
        { action: 'mark_sent', reference: 'OM-7731-0045 Orange Money' },
      ]),
    )
    await vi.waitFor(() => expect(node('batch-sent-dialog')).toBeNull())
    expect(node('batch-sheet-outcome')?.textContent).toContain('1 payment recorded as sent.')
  })

  it('shows the batch but no actions without financial:create', async () => {
    batchesApi({}, ['financial:view', 'financial:read', 'disbursements:prepare'])
    await openBatch()
    expect(node('batch-sheet-reference')?.textContent).toContain('B20261222-01')
    expect(node('batch-sheet-request-signature')).toBeNull()
    expect(node('batch-sheet-mark-sent')).toBeNull()
  })

  it('opens the batch from its reference in Payables', async () => {
    payablesApi({
      'GET /disbursements': ok(
        page([
          {
            ...DRAFT,
            funding: {
              source: 'owner_funds',
              advance: 0,
              batch_id: 'batch-7',
              batch_reference: 'B20261222-01',
            },
          },
        ]),
      ),
      'GET /payment-batches': ok([BATCH]),
      'GET /payment-batches/batch-7': ok(BATCH_DETAIL),
    })
    await openPayables()
    await click('payables-batch-d-1')
    await vi.waitFor(() => expect(node('batch-sheet-row-owner-1')).not.toBeNull())
    expect(router.currentRoute.value.query).toMatchObject({ tab: 'batches', b: 'batch-7' })
  })

  it('says when there is no batch yet', async () => {
    batchesApi({ 'GET /payment-batches': ok([]) })
    await mountAt('/en/agency/finance/payouts?tab=batches')
    await vi.waitFor(() => expect(node('batches-empty')?.textContent).toContain('No batch yet'))
  })

  it('says plainly when the batches cannot be read', async () => {
    batchesApi({ 'GET /payment-batches': fail(500, 'internal_error') })
    await mountAt('/en/agency/finance/payouts?tab=batches')
    await vi.waitFor(() => expect(node('batches-error')).not.toBeNull())
  })
})

/* ---------------- Approvals and exceptions ---------------- */

const exception = (over: Record<string, unknown>) => ({
  group: 'approval',
  entity_id: 'e-1',
  payee_type: 'owner',
  payee_id: 'owner-1',
  payee_name: 'Kouassi Yao',
  payee_salutation: 'mr',
  amount: 0,
  currency: 'XOF',
  since: '2026-12-18T09:00:00Z',
  reference: '',
  batch_id: null,
  detail: '',
  assignee_id: null,
  assignee_name: '',
  note: '',
  note_by: '',
  note_at: null,
  ...over,
})
const ADVANCE = exception({
  key: 'advance_approval:adv-9',
  kind: 'advance_approval',
  entity_id: 'adv-9',
  amount: 350000,
  reference: 'B20261222-01',
  batch_id: 'batch-7',
})
const SIGNATURE = exception({
  key: 'signature:d-1',
  kind: 'signature',
  entity_id: 'd-1',
  payee_id: 'owner-2',
  payee_name: 'Aminata Diallo',
  payee_salutation: 'mrs',
  amount: 450000,
  assignee_id: 'user-1',
  assignee_name: 'Awa Traoré',
})
const MISSING_BANK = exception({
  key: 'missing_bank:d-4',
  kind: 'missing_bank',
  group: 'exception',
  entity_id: 'd-4',
  payee_id: 'owner-3',
  payee_name: 'Ibrahim Koné',
  amount: 180000,
  note: 'Appelé le 20/12, RIB promis pour lundi',
  note_by: 'Awa Traoré',
})
const FAILED = exception({
  key: 'failed_payment:d-5',
  kind: 'failed_payment',
  group: 'exception',
  entity_id: 'd-5',
  payee_id: 'owner-2',
  payee_name: 'Aminata Diallo',
  payee_salutation: 'mrs',
  amount: 95000,
  detail: 'Compte clôturé (SGBCI)',
  assignee_id: 'user-2',
  assignee_name: 'Moussa Bamba',
})
const STATEMENT = exception({
  key: 'statement_line:sl-1',
  kind: 'statement_line',
  group: 'exception',
  entity_id: 'sl-1',
  payee_name: 'Kouassi Yao',
  amount: 42000,
  description: 'FRAIS PLOMBERIE COCODY',
  detail: 'no_rule',
})
const OWES = exception({
  key: 'owes_agency:owner-1',
  kind: 'owes_agency',
  group: 'monitoring',
  entity_id: 'owner-1',
  amount: 60000,
})
const EXCEPTIONS = {
  items: [ADVANCE, SIGNATURE, MISSING_BANK, FAILED, STATEMENT, OWES],
  counts: {},
  group_counts: { approval: 2, exception: 3, monitoring: 1 },
  total: 6,
  action_total: 5,
  owed_total: 60000,
  currency: 'XOF',
  closed_total: 1,
}
const TEAM = {
  items: [
    { id: 'user-1', first_name: 'Awa', last_name: 'Traoré', ui_profile: 'agency_dashboard' },
    { id: 'user-2', first_name: 'Moussa', last_name: 'Bamba', ui_profile: 'financial_dashboard' },
    { id: 'user-3', first_name: 'Kouassi', last_name: 'Yao', ui_profile: 'owner_portal' },
  ],
  total: 3,
  page: 1,
  page_size: 100,
  total_pages: 1,
  has_next: false,
  has_previous: false,
}
function approvalsApi(extra: Parameters<typeof mockApi>[0] = {}, permissions?: string[]) {
  return signedIn(
    {
      'GET /payment-exceptions': ok(EXCEPTIONS),
      'GET /users': ok(TEAM),
      'PATCH /payment-exceptions/advance_approval%3Aadv-9': [204, undefined],
      'PATCH /payment-exceptions/signature%3Ad-1': [204, undefined],
      'PATCH /payment-exceptions/missing_bank%3Ad-4': [204, undefined],
      'PATCH /payment-exceptions/failed_payment%3Ad-5': [204, undefined],
      ...extra,
    },
    permissions,
  )
}
async function openApprovals() {
  const mounted = await mountAt('/en/agency/finance/payouts?tab=approvals')
  await vi.waitFor(() => expect(node('approvals-row-advance_approval:adv-9')).not.toBeNull())
  await settle()
  return mounted
}
const row = (key: string) => node(`approvals-row-${key}`)

describe('Payouts: Approvals and exceptions', () => {
  it('shows the work queue with its figures, and each card opens its part of it', async () => {
    approvalsApi()
    await openApprovals()
    expect(node('approvals-kpi-approval-value')?.textContent).toContain('2')
    expect(node('approvals-kpi-exception-value')?.textContent).toContain('3')
    // Diallo's signature is assigned to the signed-in user (user-1).
    expect(node('approvals-kpi-mine-value')?.textContent).toContain('1')
    expect(node('approvals-kpi-monitoring-value')?.textContent).toMatch(/60\D?000/)
    expect(node('payouts-tab-approvals-count')?.textContent).toContain('5')

    // To handle: approvals and exceptions, not what is only watched.
    expect(row('owes_agency:owner-1')).toBeNull()
    expect(row('advance_approval:adv-9')?.textContent).toContain('Advance to approve')
    expect(row('advance_approval:adv-9')?.textContent).toContain('Mr Kouassi Yao')
    expect(node('approvals-amount-advance_approval:adv-9')?.textContent).toMatch(/350\D?000/)
    expect(node('approvals-detail-failed_payment:d-5')?.textContent).toContain('Compte clôturé')
    expect(node('approvals-note-missing_bank:d-4')?.textContent).toContain(
      'RIB promis pour lundi — Awa Traoré',
    )
    expect(node('approvals-assignee-signature:d-1')?.textContent).toContain('Me')
    expect(node('approvals-assignee-failed_payment:d-5')?.textContent).toContain('Moussa Bamba')
    expect(node('approvals-assignee-missing_bank:d-4')?.textContent).toContain('Agency queue')

    await click('approvals-kpi-exception-filter')
    expect(row('advance_approval:adv-9')).toBeNull()
    expect(row('failed_payment:d-5')).not.toBeNull()
    await click('approvals-kpi-exception-filter')
    expect(row('advance_approval:adv-9')).not.toBeNull()

    await click('approvals-kpi-mine-filter')
    expect(row('signature:d-1')).not.toBeNull()
    expect(row('failed_payment:d-5')).toBeNull()
    await click('approvals-kpi-mine-filter')

    await click('approvals-kpi-monitoring-filter')
    expect(node('approvals-monitoring-hint')).not.toBeNull()
    expect(row('owes_agency:owner-1')?.textContent).toContain('Owes the agency')
    expect(row('advance_approval:adv-9')).toBeNull()
  })

  it('approves an advance after saying it pays it out', async () => {
    const calls = approvalsApi({
      'PATCH /owners/owner-1/advances/adv-9': ok({ id: 'adv-9', status: 'disbursed' }),
    })
    await openApprovals()
    // Owner advances, opened earlier, must not keep showing the old status.
    queryClient.setQueryData(ownerKeys.advanceAging(), {})
    await click('approvals-primary-advance_approval:adv-9')
    expect(node('approvals-advance-dialog')?.textContent).toMatch(
      /pays .*350\D?000.* to Mr Kouassi Yao/,
    )
    await click('approvals-advance-approve')
    await vi.waitFor(() =>
      expect(patches(calls, 'PATCH /owners/owner-1/advances/adv-9')).toEqual([
        { action: 'approve' },
      ]),
    )
    await vi.waitFor(() =>
      expect(node('approvals-outcome')?.textContent).toContain(
        'Advance approved and paid out to Mr Kouassi Yao',
      ),
    )
    expect(node('approvals-outcome')?.closest('[data-sonner-toaster]')).not.toBeNull()
    expect(queryClient.getQueryState(ownerKeys.advanceAging())?.isInvalidated).toBe(true)
  })

  it('rejects an advance only with a reason', async () => {
    const calls = approvalsApi({
      'PATCH /owners/owner-1/advances/adv-9': ok({ id: 'adv-9', status: 'rejected' }),
    })
    const { wrapper } = await openApprovals()
    await menu(
      wrapper,
      'approvals-menu-advance_approval:adv-9',
      'approvals-reject-advance_approval:adv-9',
    )
    await click('approvals-advance-reject')
    expect(node('approvals-reject-form')?.textContent).toContain('at least 5 characters')
    expect(patches(calls, 'PATCH /owners/owner-1/advances/adv-9')).toEqual([])
    await type('approvals-reject-reason', 'Loyers de janvier non encore encaissés')
    await click('approvals-advance-reject')
    await vi.waitFor(() =>
      expect(patches(calls, 'PATCH /owners/owner-1/advances/adv-9')).toEqual([
        { action: 'reject', reason: 'Loyers de janvier non encore encaissés' },
      ]),
    )
  })

  it('says why an advance cannot be approved', async () => {
    approvalsApi({
      'PATCH /owners/owner-1/advances/adv-9': fail(403, 'advance_approval_required'),
    })
    await openApprovals()
    await click('approvals-primary-advance_approval:adv-9')
    await click('approvals-advance-approve')
    await vi.waitFor(() => expect(node('approvals-advance-error')).not.toBeNull())
    expect(node('approvals-advance-dialog')).not.toBeNull()
  })

  it('assigns an item to me, and reassigns one to a team member', async () => {
    const calls = approvalsApi()
    const { wrapper } = await openApprovals()
    await menu(wrapper, 'approvals-menu-missing_bank:d-4', 'approvals-assign-me-missing_bank:d-4')
    await vi.waitFor(() =>
      expect(patches(calls, 'PATCH /payment-exceptions/missing_bank%3Ad-4')).toEqual([
        { action: 'assign', assignee_id: 'user-1' },
      ]),
    )
    await vi.waitFor(() =>
      expect(node('approvals-outcome')?.textContent).toContain('Mr Ibrahim Koné'),
    )
    // Already mine: no "assign to me".
    await menu(wrapper, 'approvals-menu-signature:d-1', 'approvals-reassign-signature:d-1')
    expect(node('approvals-assign-me-signature:d-1')).toBeNull()
    expect(node('approvals-assign-dialog')?.textContent).toContain('Reassign 1 item')
    await click('approvals-assign-save')
    await vi.waitFor(() =>
      expect(patches(calls, 'PATCH /payment-exceptions/signature%3Ad-1')).toEqual([
        { action: 'assign', assignee_id: 'user-1' },
      ]),
    )
  })

  it('offers only agency staff as handlers', async () => {
    approvalsApi()
    const { wrapper } = await openApprovals()
    await wrapper
      .get('[data-testid="approvals-handler-filter"]')
      .trigger('keydown', { key: 'Enter' })
    await flushPromises()
    await vi.waitFor(() => expect(body().textContent).toContain('Moussa Bamba'))
    // An owner's account is never offered.
    const items = [...body().querySelectorAll('[role="menuitemradio"]')].map((e) => e.textContent)
    expect(items.join('|')).not.toContain('Kouassi Yao')
  })

  it('saves a note', async () => {
    const calls = approvalsApi()
    const { wrapper } = await openApprovals()
    await menu(
      wrapper,
      'approvals-menu-failed_payment:d-5',
      'approvals-note-action-failed_payment:d-5',
    )
    await type('approvals-note-text', 'Nouveau RIB demandé à Mme Diallo par téléphone')
    await click('approvals-note-save')
    await vi.waitFor(() =>
      expect(patches(calls, 'PATCH /payment-exceptions/failed_payment%3Ad-5')).toEqual([
        { action: 'note', note: 'Nouveau RIB demandé à Mme Diallo par téléphone' },
      ]),
    )
    await vi.waitFor(() =>
      expect(node('approvals-outcome')?.textContent).toContain('Note saved on Mrs Aminata Diallo'),
    )
  })

  it('resolves the ticked items, and keeps ticked those that failed', async () => {
    const calls = approvalsApi({
      'PATCH /payment-exceptions/failed_payment%3Ad-5': fail(400, 'exception_not_open'),
    })
    await openApprovals()
    await click('approvals-select-missing_bank:d-4')
    await click('approvals-select-failed_payment:d-5')
    expect(node('approvals-bulk')?.textContent).toContain('2 items selected')
    await click('approvals-bulk-resolve')
    await vi.waitFor(() =>
      expect(patches(calls, 'PATCH /payment-exceptions/missing_bank%3Ad-4')).toEqual([
        { action: 'resolve' },
      ]),
    )
    await vi.waitFor(() =>
      expect(node('approvals-outcome')?.textContent).toContain('1 done, 1 could not be updated'),
    )
    expect(node('approvals-outcome')?.textContent).toContain(
      'Mrs Aminata Diallo: This item is not open in the queue any more.',
    )
    expect(node('approvals-bulk')?.textContent).toContain('1 item selected')
  })

  it('asks before dismissing, and never closes a statement line', async () => {
    const calls = approvalsApi()
    const { wrapper } = await openApprovals()
    expect(node('approvals-primary-statement_line:sl-1')?.textContent).toContain('Sort out')
    expect(row('statement_line:sl-1')?.textContent).toContain('FRAIS PLOMBERIE COCODY')
    expect(row('statement_line:sl-1')?.textContent).toContain('No import rule matched')
    await wrapper
      .get('[data-testid="approvals-menu-statement_line:sl-1"]')
      .trigger('keydown', { key: 'Enter' })
    await flushPromises()
    await vi.waitFor(() => expect(node('approvals-note-action-statement_line:sl-1')).not.toBeNull())
    expect(node('approvals-resolve-statement_line:sl-1')).toBeNull()
    expect(node('approvals-dismiss-statement_line:sl-1')).toBeNull()
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await settle()

    await menu(wrapper, 'approvals-menu-failed_payment:d-5', 'approvals-dismiss-failed_payment:d-5')
    expect(node('approvals-dismiss-dialog')?.textContent).toContain('until its amount changes')
    expect(patches(calls, 'PATCH /payment-exceptions/failed_payment%3Ad-5')).toEqual([])
    await click('approvals-dismiss-confirm')
    await vi.waitFor(() =>
      expect(patches(calls, 'PATCH /payment-exceptions/failed_payment%3Ad-5')).toEqual([
        { action: 'dismiss' },
      ]),
    )
  })

  it('lists what was resolved, and reopens it', async () => {
    const calls = approvalsApi({
      'GET /payment-exceptions': (_b, _i, query) =>
        query?.state === 'closed'
          ? ok({
              ...EXCEPTIONS,
              items: [{ ...MISSING_BANK, resolution: 'resolved', resolved_by: 'Awa Traoré' }],
            })
          : ok(EXCEPTIONS),
    })
    const { wrapper } = await openApprovals()
    await click('approvals-section-closed')
    await vi.waitFor(() =>
      expect(node('approvals-status-missing_bank:d-4')?.textContent).toContain('Resolved'),
    )
    expect(row('advance_approval:adv-9')).toBeNull()
    expect(node('approvals-primary-missing_bank:d-4')).toBeNull()
    await menu(wrapper, 'approvals-menu-missing_bank:d-4', 'approvals-reopen-missing_bank:d-4')
    await vi.waitFor(() =>
      expect(patches(calls, 'PATCH /payment-exceptions/missing_bank%3Ad-4')).toEqual([
        { action: 'reopen' },
      ]),
    )
  })

  it('opens where each item is fixed', async () => {
    approvalsApi()
    await openApprovals()
    await click('approvals-batch-advance_approval:adv-9')
    expect(router.currentRoute.value.query).toMatchObject({ tab: 'batches', b: 'batch-7' })

    await router.replace('/en/agency/finance/payouts?tab=approvals')
    await vi.waitFor(() => expect(row('signature:d-1')).not.toBeNull())
    await click('approvals-primary-signature:d-1')
    expect(router.currentRoute.value.query.d).toBe('d-1')

    await router.replace('/en/agency/finance/payouts?tab=approvals')
    await vi.waitFor(() => expect(row('missing_bank:d-4')).not.toBeNull())
    await click('approvals-primary-missing_bank:d-4')
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.owners.detail'))
    expect(router.currentRoute.value.params.id).toBe('owner-3')
    expect(router.currentRoute.value.query.tab).toBe('bank-accounts')
  })

  it("opens a debtor owner's funds from Monitoring", async () => {
    approvalsApi()
    await openApprovals()
    await click('approvals-section-monitoring')
    await click('approvals-primary-owes_agency:owner-1')
    await vi.waitFor(() => expect(node('owner-funds-sheet')).not.toBeNull())
  })

  it('shows the queue but no writes without financial:update', async () => {
    approvalsApi({}, ['financial:view', 'financial:read', 'disbursements:prepare'])
    const { wrapper } = await openApprovals()
    expect(node('approvals-select-all')).toBeNull()
    expect(node('approvals-primary-advance_approval:adv-9')?.textContent).toContain('View details')
    await wrapper
      .get('[data-testid="approvals-menu-missing_bank:d-4"]')
      .trigger('keydown', { key: 'Enter' })
    await flushPromises()
    await vi.waitFor(() => expect(node('approvals-view-missing_bank:d-4')).not.toBeNull())
    expect(node('approvals-assign-me-missing_bank:d-4')).toBeNull()
    expect(node('approvals-note-action-missing_bank:d-4')).toBeNull()
    expect(node('approvals-resolve-missing_bank:d-4')).toBeNull()
  })

  it('says when nothing needs attention, and when the queue cannot be read', async () => {
    approvalsApi({
      'GET /payment-exceptions': ok({
        ...EXCEPTIONS,
        items: [],
        group_counts: {},
        action_total: 0,
      }),
    })
    await mountAt('/en/agency/finance/payouts?tab=approvals')
    await vi.waitFor(() =>
      expect(node('approvals-empty')?.textContent).toContain('Nothing needs attention'),
    )
    expect(node('payouts-tab-approvals-count')).toBeNull()
  })

  it('says plainly when the queue cannot be read', async () => {
    approvalsApi({ 'GET /payment-exceptions': fail(500, 'payment_exceptions_failed') })
    await mountAt('/en/agency/finance/payouts?tab=approvals')
    await vi.waitFor(() => expect(node('approvals-error')).not.toBeNull())
  })
})

const PLAN_ITEM = exception({
  key: 'recovery_plan:plan-1',
  kind: 'recovery_plan',
  entity_id: 'plan-1',
  amount: 300000,
  reference: 'ACC-2026-014',
  detail: '3',
})
const PLAN = {
  id: 'plan-1',
  owner_id: 'owner-1',
  currency: 'XOF',
  total: 300000,
  debt: 360000,
  agreement_ref: 'ACC-2026-014',
  notes: 'Accord signé en agence le 20/12',
  status: 'requested',
  created_at: '2026-12-20T10:00:00Z',
  due_so_far: 0,
  remaining: 300000,
  instalments_due: 0,
  instalments_total: 3,
  instalments: [
    { seq: 1, due_on: '2027-01-31', amount: 100000, due: false },
    { seq: 2, due_on: '2027-02-28', amount: 100000, due: false },
    { seq: 3, due_on: '2027-03-31', amount: 100000, due: false },
  ],
}
const OWNERS_PAGE = {
  items: [
    {
      id: 'owner-1',
      owner_type: 'individual',
      first_name: 'Kouassi',
      last_name: 'Yao',
      owner_code: 'P-0012',
      email: 'k.yao@example.ci',
      status: 'active',
    },
    {
      id: 'owner-2',
      owner_type: 'individual',
      first_name: 'Aminata',
      last_name: 'Diallo',
      owner_code: 'P-0031',
      email: 'a.diallo@example.ci',
      status: 'active',
    },
  ],
  total: 2,
  page: 1,
  page_size: 20,
  total_pages: 1,
  has_next: false,
  has_previous: false,
}

describe('Payouts: a held payout', () => {
  it('words the status, hint and reason, and shows an unknown reason as sent', async () => {
    const held = (id: string, detail: string) =>
      exception({ key: `payout_held:${id}`, kind: 'payout_held', group: 'exception', detail })
    approvalsApi({
      'GET /payment-exceptions': ok({
        ...EXCEPTIONS,
        items: [ADVANCE, held('o-1', 'succession_not_verified'), held('o-2', 'new_code')],
      }),
    })
    await openApprovals()
    const text = row('payout_held:o-1')?.textContent
    expect(text).toContain('Payout held')
    expect(text).toContain('Held until the succession is cleared')
    expect(text).toContain('The succession has not been verified yet.')
    expect(row('payout_held:o-2')?.textContent).toContain('new_code')
  })
})

describe('Payouts: Approvals pass 2 (plans and statement lines)', () => {
  it("reviews a recovery plan's schedule and approves it", async () => {
    const calls = approvalsApi({
      'GET /payment-exceptions': ok({ ...EXCEPTIONS, items: [ADVANCE, PLAN_ITEM] }),
      'GET /owner-recovery-plans': ok([PLAN]),
      'PATCH /owner-recovery-plans/plan-1': ok({ ...PLAN, status: 'approved' }),
    })
    await openApprovals()
    expect(row('recovery_plan:plan-1')?.textContent).toContain('Owner debt over 3 instalments')
    await click('approvals-primary-recovery_plan:plan-1')
    await vi.waitFor(() => expect(node('plan-review-schedule')).not.toBeNull())
    const dialog = node('plan-review-dialog')!
    expect(dialog.textContent).toMatch(/300\D?000 over 3 instalments/)
    expect(dialog.textContent).toContain('Agreement: ACC-2026-014')
    expect(dialog.textContent).toContain('Accord signé en agence le 20/12')
    // The plan covers less than the debt: the rest stays due.
    expect(node('plan-review-rest')?.textContent).toMatch(/remaining .*60\D?000 stays due/)
    expect(node('plan-review-schedule')?.querySelectorAll('tbody tr')).toHaveLength(3)
    await click('plan-review-approve')
    await vi.waitFor(() =>
      expect(patches(calls, 'PATCH /owner-recovery-plans/plan-1')).toEqual([{ action: 'approve' }]),
    )
    await vi.waitFor(() =>
      expect(node('approvals-outcome')?.textContent).toContain(
        'Recovery plan for Mr Kouassi Yao approved',
      ),
    )
  })

  it('rejects a recovery plan with a reason', async () => {
    const calls = approvalsApi({
      'GET /payment-exceptions': ok({ ...EXCEPTIONS, items: [ADVANCE, PLAN_ITEM] }),
      'GET /owner-recovery-plans': ok([PLAN]),
      'PATCH /owner-recovery-plans/plan-1': ok({ ...PLAN, status: 'rejected' }),
    })
    await openApprovals()
    await click('approvals-primary-recovery_plan:plan-1')
    await vi.waitFor(() => expect(node('plan-review-reject')).not.toBeNull())
    await click('plan-review-reject')
    await type('plan-reject-reason', 'Échéances trop longues, revoir avec le propriétaire')
    await click('plan-review-reject-confirm')
    await vi.waitFor(() =>
      expect(patches(calls, 'PATCH /owner-recovery-plans/plan-1')).toEqual([
        { action: 'reject', reason: 'Échéances trop longues, revoir avec le propriétaire' },
      ]),
    )
  })

  it('shows the plan but no decision without financial:advance_approve', async () => {
    approvalsApi(
      {
        'GET /payment-exceptions': ok({ ...EXCEPTIONS, items: [ADVANCE, PLAN_ITEM] }),
        'GET /owner-recovery-plans': ok([PLAN]),
      },
      ['financial:view', 'financial:read', 'financial:update', 'disbursements:prepare'],
    )
    await openApprovals()
    await click('approvals-primary-recovery_plan:plan-1')
    await vi.waitFor(() => expect(node('plan-review-schedule')).not.toBeNull())
    expect(node('plan-review-approve')).toBeNull()
    expect(node('plan-review-reject')).toBeNull()
  })

  it('proposes a recovery plan for an owner who owes the agency', async () => {
    approvalsApi()
    const { wrapper } = await openApprovals()
    await click('approvals-section-monitoring')
    await menu(
      wrapper,
      'approvals-menu-owes_agency:owner-1',
      'approvals-recovery-owes_agency:owner-1',
    )
    await vi.waitFor(() => expect(node('owner-plan-dialog')).not.toBeNull())
    expect(node('owner-plan-dialog')?.textContent).toMatch(/owes the agency .*60\D?000/)
  })

  it('sorts out a statement line as an owner expense, for the owner on the line', async () => {
    const calls = approvalsApi({
      'GET /owners': ok(OWNERS_PAGE),
      'PATCH /financial/review-items/sl-1': ok({ id: 'sl-1', status: 'decided' }),
    })
    await openApprovals()
    await click('approvals-primary-statement_line:sl-1')
    await vi.waitFor(() => expect(node('sort-out-sheet')).not.toBeNull())
    expect(node('sort-out-line')?.textContent).toContain('FRAIS PLOMBERIE COCODY')
    expect(node('sort-out-line')?.textContent).toMatch(/42\D?000/)
    expect(node('sort-out-reason')?.textContent).toContain('No import rule matched')
    await vi.waitFor(() => expect(node('sort-out-owner-owner-1')).not.toBeNull())
    expect(node('sort-out-owner-owner-1')?.getAttribute('data-state')).toBe('checked')
    await type('sort-out-note', 'Facture plombier Cocody, intervention du 15/12')
    await click('sort-out-submit')
    await vi.waitFor(() =>
      expect(patches(calls, 'PATCH /financial/review-items/sl-1')).toEqual([
        {
          action: 'decide',
          outcome: 'owner_cost',
          owner_id: 'owner-1',
          category: 'other',
          note: 'Facture plombier Cocody, intervention du 15/12',
        },
      ]),
    )
    await vi.waitFor(() =>
      expect(node('approvals-outcome')?.textContent).toContain(
        'Line sorted out: An expense charged to the owner',
      ),
    )
  })

  it('asks whose line it is when it has no owner, and sends no owner for an agency expense', async () => {
    const calls = approvalsApi({
      'GET /payment-exceptions': ok({
        ...EXCEPTIONS,
        items: [ADVANCE, { ...STATEMENT, payee_id: '', payee_name: '', payee_salutation: '' }],
      }),
      'GET /owners': ok(OWNERS_PAGE),
      'PATCH /financial/review-items/sl-1': ok({ id: 'sl-1', status: 'decided' }),
    })
    await openApprovals()
    await click('approvals-primary-statement_line:sl-1')
    await vi.waitFor(() => expect(node('sort-out-owner-owner-2')).not.toBeNull())
    await click('sort-out-submit')
    await vi.waitFor(() =>
      expect(node('sort-out-form')?.textContent).toContain(
        'Choose the owner this line belongs to.',
      ),
    )
    expect(patches(calls, 'PATCH /financial/review-items/sl-1')).toEqual([])

    await click('sort-out-outcome-agency_cost')
    expect(node('sort-out-owner-list')).toBeNull()
    await click('sort-out-submit')
    await vi.waitFor(() =>
      expect(patches(calls, 'PATCH /financial/review-items/sl-1')).toEqual([
        { action: 'decide', outcome: 'agency_cost', category: 'other' },
      ]),
    )
  })

  it('says when someone already sorted the line out', async () => {
    approvalsApi({
      'GET /owners': ok(OWNERS_PAGE),
      'PATCH /financial/review-items/sl-1': fail(409, 'review_item_decided'),
    })
    await openApprovals()
    await click('approvals-primary-statement_line:sl-1')
    await vi.waitFor(() => expect(node('sort-out-owner-owner-1')).not.toBeNull())
    await click('sort-out-outcome-duplicate')
    await click('sort-out-submit')
    await vi.waitFor(() =>
      expect(node('sort-out-error')?.textContent).toContain('already been sorted out'),
    )
    expect(node('sort-out-sheet')).not.toBeNull()
  })

  it('offers no sorting out without financial:review_decide', async () => {
    approvalsApi({}, [
      'financial:view',
      'financial:read',
      'financial:update',
      'disbursements:prepare',
    ])
    await openApprovals()
    expect(node('approvals-primary-statement_line:sl-1')).toBeNull()
  })
})

describe('Approvals schemas', () => {
  it('takes a note of at most 1000 characters, and a reject reason of 5 to 500', () => {
    expect(exceptionNoteSchema.safeParse({ note: '' }).success).toBe(true)
    expect(exceptionNoteSchema.safeParse({ note: 'x'.repeat(1001) }).success).toBe(false)
    expect(advanceRejectSchema.safeParse({ reason: 'non' }).success).toBe(false)
    expect(advanceRejectSchema.safeParse({ reason: '  Non encaissé  ' }).data?.reason).toBe(
      'Non encaissé',
    )
    expect(advanceRejectSchema.safeParse({ reason: 'x'.repeat(501) }).success).toBe(false)
  })
})

describe('Batch helpers', () => {
  const batch = { reference: 'B20261222-01', rows: BATCH_ROWS as ApiBatchRow[] }
  it('signs only the drafts, and sends only what is signed with no advance waiting', () => {
    expect(batchDraftRows(batch).map((r) => r.id)).toEqual(['row-1'])
    expect(batchSendableRows(batch).map((r) => r.id)).toEqual(['row-2'])
    const cancelled = [{ ...BATCH_ROWS[1]!, disbursement_status: 'cancelled' }] as ApiBatchRow[]
    expect(batchSendableRows({ rows: cancelled })).toEqual([])
  })

  it('writes the CSV in major units, with names that cannot run as formulas', () => {
    const rows = [
      { ...BATCH_ROWS[1]!, owner_name: '=HYPERLINK("x")', owner_salutation: '' },
    ] as ApiBatchRow[]
    const csv = batchInstructionsCsv(
      (k) => k.split('.').pop()!,
      batch,
      rows,
      () => 0,
    )
    expect(csv.split('\n')[0]).toBe('owner,account,amount,currency,reference')
    expect(csv.split('\n')[1]).toBe(`"'=HYPERLINK(""x"")",,800000,XOF,B20261222-01`)
    expect(batchFileName('B2026/12..01', 'bank_transfer')).toBe('B20261201-bank_transfer.csv')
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

/* ---------------- History ---------------- */

const PAID = disbursement({
  id: 'h-1',
  status: 'confirmed',
  deposited_at: '2026-12-18T10:00:00Z',
  confirmed_at: '2026-12-19T09:00:00Z',
})
const STOPPED = disbursement({
  id: 'h-2',
  payee_type: 'vendor',
  payee_id: 'vendor-1',
  payee_snapshot: { display_name: 'Plomberie Akwaba SARL', code: 'V-0004' },
  payee_salutation: '',
  amount: { amount: 85000, currency: 'XOF' },
  method: 'check',
  status: 'cancelled',
  cancelled_at: '2026-12-15T16:30:00Z',
  destination_snapshot: null,
})
const BOUNCED = disbursement({
  id: 'h-3',
  payee_id: 'owner-2',
  payee_snapshot: { name: 'Aminata Diallo', code: 'P-0027' },
  payee_salutation: 'mrs',
  amount: { amount: 150000, currency: 'XOF' },
  method: 'mobile_money',
  status: 'failed',
  failed_at: '2026-12-12T08:00:00Z',
  destination_snapshot: { label: 'Orange Money 07 •• 18', kind: 'mobile_money' },
})
const PAID_BILL = { ...BILL, id: 'bill-9', paid_date: '2026-12-17' }
const billPage = (items: unknown[], limit: number) => ({
  items: items.slice(0, limit),
  total: items.length,
  page: 1,
  page_size: limit,
  total_pages: items.length ? 1 : 0,
  has_next: false,
  has_previous: false,
  amount_total: (items as { total_amount: { amount: number } }[]).reduce(
    (s, i) => s + i.total_amount.amount,
    0,
  ),
  currency: 'XOF',
})

function historyApi(extra: Parameters<typeof mockApi>[0] = {}, permissions?: string[]) {
  return signedIn(
    {
      'GET /disbursements': (_b, _i, query) =>
        ok(
          page(
            [PAID, STOPPED, BOUNCED].filter((d) =>
              String(query?.status ?? '')
                .split(',')
                .includes(d.status as string),
            ),
          ),
        ),
      'GET /disbursements/kpis': ok(KPIS),
      'GET /expenses': (_b, _i, query) => ok(billPage([PAID_BILL], Number(query?.limit ?? 20))),
      ...extra,
    },
    permissions,
  )
}
async function openHistory() {
  const mounted = await mountAt('/en/agency/finance/payouts?tab=history')
  await vi.waitFor(() => expect(node('payables-row-h-1')).not.toBeNull())
  await settle()
  return mounted
}
async function pick(wrapper: VueWrapper, pill: string, label: string) {
  await wrapper.get(`[data-testid="${pill}"]`).trigger('keydown', { key: 'Enter' })
  await flushPromises()
  const item = await vi.waitFor(() => {
    const found = [...body().querySelectorAll<HTMLElement>('[role="menuitemradio"]')].find(
      (e) => e.textContent?.trim() === label,
    )
    if (!found) throw new Error(`No ${label} in ${pill}`)
    return found
  })
  item.click()
  await settle()
}
const historyCalls = (calls: ReturnType<typeof mockApi>, route: string) =>
  calls.filter((c) => c.route === route)

describe('Payouts: History', () => {
  it('lists the finished payments with the day the money left, their total and nothing to tick', async () => {
    const calls = historyApi()
    await openHistory()
    expect(lastCall(historyCalls(calls, 'GET /disbursements'))!.query.status).toBe(
      'confirmed,cancelled,failed',
    )
    expect(node('payables-status-h-1')?.textContent).toContain('Paid')
    expect(node('payables-status-h-2')?.textContent).toContain('Cancelled')
    expect(node('payables-status-h-3')?.textContent).toContain('Failed')
    expect(node('payables-left-h-1')?.textContent).toBe(formatDate('2026-12-18T10:00:00Z', 'en'))
    expect(node('payables-left-h-2')?.textContent).toBe(formatDate('2026-12-15T16:30:00Z', 'en'))
    expect(node('payables-table')?.textContent).toContain('Date')
    expect(node('payables-select-all')).toBeNull()
    expect(node('payables-actions-h-1')).toBeNull()
    expect(node('history-total')?.textContent).toContain('3 payments')
    expect(node('history-total')?.textContent).toMatch(/535\D?000/)
    // The supplier bills paid in the period: only their count and total here.
    const summary = historyCalls(calls, 'GET /expenses').find((c) => c.query.status === 'paid')!
    expect(summary.query.limit).toBe('1')
    expect(node('history-bills-summary')?.textContent).toContain('1 supplier bill paid')
    expect(node('history-bills-summary')?.textContent).toMatch(/85\D?000/)
  })

  it('narrows by status, payee type and search', async () => {
    const calls = historyApi()
    const { wrapper } = await openHistory()
    await pick(wrapper, 'history-status-filter', 'Failed')
    await vi.waitFor(() =>
      expect(lastCall(historyCalls(calls, 'GET /disbursements'))!.query.status).toBe('failed'),
    )
    await vi.waitFor(() => expect(node('payables-row-h-1')).toBeNull())
    expect(node('payables-row-h-3')).not.toBeNull()
    await pick(wrapper, 'history-type-filter', 'Owner')
    await vi.waitFor(() =>
      expect(lastCall(historyCalls(calls, 'GET /disbursements'))!.query.payee_type).toBe('owner'),
    )
    await type('payouts-search', 'loyers décembre')
    await vi.waitFor(() =>
      expect(lastCall(historyCalls(calls, 'GET /disbursements'))!.query.q).toBe('loyers décembre'),
    )
  })

  it('shows the supplier bills paid instead of the payments', async () => {
    const calls = historyApi()
    await openHistory()
    await click('history-bills-show')
    await vi.waitFor(() => expect(node('history-bill-bill-9')).not.toBeNull())
    const list = lastCall(historyCalls(calls, 'GET /expenses'))!
    expect(list.query).toMatchObject({ status: 'paid', page: '1', limit: '20' })
    expect(node('history-bill-bill-9')?.textContent).toContain('Plomberie Akwaba SARL')
    expect(node('history-bill-bill-9')?.textContent).toContain('FAC-2026-118')
    expect(node('history-bill-bill-9')?.textContent).toContain(formatDate('2026-12-17', 'en'))
    expect(node('history-bills-total')?.textContent).toMatch(/85\D?000/)
    expect(node('history-status-filter')).toBeNull()
    expect(node('payables-table')).toBeNull()
  })

  it('opens a payment from its row and an owner’s statements from theirs', async () => {
    historyApi()
    await openHistory()
    const link = node<HTMLAnchorElement>('payables-statements-h-1')!
    // Finance › Statements for the month the money left, narrowed to that owner.
    expect(link.getAttribute('href')).toContain('/en/agency/finance/statements?')
    expect(link.getAttribute('href')).toContain('month=2026-12')
    expect(link.getAttribute('href')).toContain('owner=owner-1')
    expect(link.getAttribute('aria-label')).toBe('Statements of Mr Kouassi Yao')
    expect(node<HTMLAnchorElement>('payouts-generate-statement')?.getAttribute('href')).toBe(
      '/en/agency/finance/statements',
    )
    // A supplier has no statements here.
    expect(node('payables-statements-h-2')).toBeNull()
    await click('payables-view-h-1')
    expect(router.currentRoute.value.query.d).toBe('h-1')
  })

  it('offers no statements without agency_financials:view', async () => {
    historyApi({}, ['financial:view', 'financial:read', 'disbursements:prepare'])
    await openHistory()
    expect(node('payables-view-h-1')).not.toBeNull()
    expect(node('payables-statements-h-1')).toBeNull()
    expect(node('payouts-generate-statement')).toBeNull()
  })

  it('opens the statement a paid owner is on from the payment', async () => {
    historyApi({
      'GET /disbursements/h-1': ok({
        ...PAID,
        owner_statement: {
          id: 'stmt-7',
          statement_number: 'STMT-P-0007-2026-0012',
          period_start: '2026-12-01T00:00:00Z',
          period_end: '2026-12-31T00:00:00Z',
          status: 'sent',
        },
      }),
      'GET /disbursements/h-1/payments': ok({
        payments: [],
        paid: { amount: 0, currency: 'XOF' },
        remaining: { amount: 0, currency: 'XOF' },
      }),
    })
    await openHistory()
    await click('payables-view-h-1')
    await vi.waitFor(() => expect(node('disbursement-sheet-statement')).not.toBeNull())
    const link = node<HTMLAnchorElement>('disbursement-sheet-statement')!
    expect(link.textContent).toContain('STMT-P-0007-2026-0012')
    expect(link.getAttribute('href')).toBe(`/en/agency/finance/statements/${PAID.payee_id}/stmt-7`)
  })

  it('says when nothing is finished yet', async () => {
    historyApi({
      'GET /disbursements': ok(page([])),
      'GET /expenses': ok(billPage([], 1)),
    })
    await mountAt('/en/agency/finance/payouts?tab=history')
    await vi.waitFor(() => expect(node('history-empty')).not.toBeNull())
    expect(node('history-empty')?.textContent).toContain('No finished payment yet')
    expect(node('history-bills-summary')).toBeNull()
  })

  it('offers a retry when the history cannot load', async () => {
    historyApi({ 'GET /disbursements': fail(500, 'internal_error') })
    await mountAt('/en/agency/finance/payouts?tab=history')
    await vi.waitFor(() => expect(node('history-error')).not.toBeNull())
    expect(node('history-retry')).not.toBeNull()
  })

  it('asks for the period the money left in', async () => {
    const calls = historyApi()
    await listDisbursements({
      statuses: ['confirmed', 'cancelled', 'failed'],
      paidFrom: '2026-12-01',
      paidTo: '2026-12-24',
      page: 1,
      pageSize: 20,
    })
    expect(lastCall(historyCalls(calls, 'GET /disbursements'))!.query).toMatchObject({
      paid_from: '2026-12-01',
      paid_to: '2026-12-24',
    })
    await listPaidBills({ paidFrom: '2026-12-01', paidTo: '2026-12-24', page: 2, pageSize: 50 })
    expect(lastCall(historyCalls(calls, 'GET /expenses'))!.query).toEqual({
      status: 'paid',
      paid_from: '2026-12-01',
      paid_to: '2026-12-24',
      page: '2',
      limit: '50',
    })
  })
})
