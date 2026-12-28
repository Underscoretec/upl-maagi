import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { balanceTone, entryLabel, presetRange } from '../features/ledger/display'
import type { LedgerEntry, OwnerAccount, RenterAccount } from '../features/ledger/types'
import { applyBrand } from '../lib/brand'
import { i18n } from '../i18n'
import { authResponse, fail, mockApi, mountAt, ok, router, setBrowserLanguages } from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
  Element.prototype.scrollIntoView ??= () => {}
})
afterEach(() => {
  applyBrand(null)
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const PAGE = '/en/agency/finance/ledger'
const xof = (amount: number) => ({ amount, currency: 'XOF' })

const AICHA: RenterAccount = {
  id: 'ra-1',
  renter_id: 'renter-1',
  renter_name: 'Aïcha Bamba',
  renter_salutation: 'mrs',
  renter_email: 'aicha.bamba@example.com',
  lease_id: 'lease-1',
  property_id: 'prop-1',
  owner_id: 'owner-1',
  status: 'in_arrears',
  balance: xof(165_000),
  currency: 'XOF',
  security_deposit_held: xof(500_000),
  opened_at: '2026-11-26T00:00:00Z',
}
const SEYDOU: RenterAccount = {
  ...AICHA,
  id: 'ra-2',
  renter_id: 'renter-2',
  renter_name: 'Seydou Ouattara',
  renter_salutation: 'mr',
  renter_email: 'seydou.ouattara@example.com',
  status: 'settling',
  balance: xof(0),
}
const IVOIRE: OwnerAccount = {
  id: 'oa-1',
  owner_id: 'owner-1',
  owner_name: 'Ivoire Habitat SARL',
  owner_email: 'contact@ivoire-habitat.ci',
  status: 'pending_payout',
  balance: xof(1_725_000),
  currency: 'XOF',
  commission_type: 'percentage',
  commission_rate: 8,
  tax_management: 'agency',
  last_payout_date: '2026-11-30T00:00:00Z',
  opened_at: '2026-10-01T00:00:00Z',
  has_no_managed_properties: false,
  lifecycle: 'active',
}
const TRAORE: OwnerAccount = {
  ...IVOIRE,
  id: 'oa-2',
  owner_id: 'owner-2',
  owner_name: 'Mariam Traoré',
  owner_salutation: 'mrs',
  status: 'active',
  balance: xof(0),
  last_payout_date: undefined,
  has_no_managed_properties: true,
  lifecycle: 'draft',
}
const entry = (over: Partial<LedgerEntry>): LedgerEntry => ({
  id: 'e-x',
  account_id: 'ra-1',
  account_type: 'renter',
  entry_type: 'charge',
  description: '',
  amount: xof(0),
  balance: xof(0),
  occurred_at: '2026-12-26T09:00:00Z',
  ...over,
})
const RENT = entry({
  id: 'e-1',
  entry_type: 'charge',
  category: 'renter_charge',
  source_type: 'invoice',
  description: 'Invoice INV-R-GPDR7-2026-0013',
  amount: xof(265_000),
  balance: xof(265_000),
})
const PAID = entry({
  id: 'e-2',
  entry_type: 'payment',
  category: 'rent_collection',
  source_type: 'payment_allocation',
  description: 'Payment ESP-BAMBA-DEC26-01',
  // As the API sends it: a renter's payment comes without a sign.
  amount: xof(100_000),
  balance: xof(165_000),
  occurred_at: '2026-12-26T15:30:00Z',
  counterparty_account_id: 'oa-1',
  counterparty_account_type: 'owner',
  transaction_id: 'tx-1',
  metadata: { payment_method: 'cash', amount_paid: 100_000 },
})
const COMMISSION = entry({
  id: 'ag-1',
  account_id: 'agency',
  account_type: 'agency',
  entry_type: 'credit',
  category: 'agency_commission_earned',
  source_type: 'agency_commission',
  description: 'Commission on payment',
  amount: xof(8_000),
  balance: xof(152_400),
  counterparty_account_id: 'oa-1',
  counterparty_account_type: 'owner',
  transaction_id: 'tx-1',
})
const VENDOR = entry({
  id: 'ag-2',
  account_id: 'agency',
  account_type: 'agency',
  entry_type: 'debit',
  category: 'expense_payment',
  description: 'Plomberie Koffi — réparation fuite B4',
  amount: xof(-45_000),
  balance: xof(144_400),
})
const page = <T>(accounts: T[]) => ({
  accounts,
  total_count: accounts.length,
  page: 1,
  page_size: 20,
  total_pages: accounts.length ? 1 : 0,
})
const entriesOf = (entries: LedgerEntry[], extra: Record<string, unknown> = {}) => ({
  entries,
  total_count: entries.length,
  page: 1,
  page_size: 20,
  total_pages: entries.length ? 1 : 0,
  ...extra,
})
const SUMMARY = {
  commission_earned: xof(152_400),
  fees_earned: xof(25_000),
  operating_outflow: xof(45_000),
  net_position: xof(132_400),
  period_start: '2026-12-01',
  period_end: '2026-12-28',
  cash_flow: {
    opening_cash: xof(950_000),
    money_in: xof(2_032_500),
    money_out: xof(1_282_500),
    closing_cash: xof(1_700_000),
    in_lines: [{ category: 'trust_cash_in', amount: xof(2_032_500) }],
    out_lines: [{ category: 'owner_period_payout', amount: xof(1_282_500) }],
  },
}
const zero = xof(0)
const AGENCY_STATS = {
  net_balance: xof(144_400),
  trust_cash: xof(1_700_000),
  trust_breakdown: {
    collected: xof(4_215_000),
    paid_to_owners: xof(2_515_000),
    other_paid_out: zero,
    owners_in_credit: xof(1_100_000),
    owners_owing: zero,
    agency_earnings: xof(100_000),
    renter_credit: zero,
    deposits_held: xof(500_000),
    other_held: zero,
    owner_opening_balances: zero,
    lent_to_owners: zero,
    under_review: zero,
    unexplained: zero,
  },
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
    'GET /accounts/renters': (_b, _i, q) =>
      ok(page(q?.q === 'nobody' ? [] : q?.status === 'settling' ? [SEYDOU] : [AICHA, SEYDOU])),
    'GET /accounts/renters/stats': ok({
      counts_by_status: { in_arrears: 1, settling: 1 },
      total_count: 2,
      total_outstanding: xof(165_000),
    }),
    'GET /accounts/owners': ok(page([IVOIRE, TRAORE])),
    'GET /accounts/owners/stats': ok({
      counts_by_status: { pending_payout: 1, active: 1 },
      total_count: 2,
      total_owed: xof(1_725_000),
    }),
    'GET /accounts/agency/stats': ok(AGENCY_STATS),
    'GET /accounts/agency/period-summary': ok(SUMMARY),
    'GET /accounts/agency/ledger': ok(entriesOf([COMMISSION, VENDOR])),
    'GET /accounts/renters/ra-1': ok(AICHA),
    'GET /accounts/renters/ra-2': ok(SEYDOU),
    'GET /accounts/owners/oa-1': ok(IVOIRE),
    'GET /accounts/renters/ra-1/ledger': ok(
      entriesOf([PAID, RENT], {
        credit_balance: xof(0),
        credit_entries: null,
      }),
    ),
    'GET /accounts/renters/ra-2/ledger': ok(entriesOf([])),
    'GET /accounts/owners/oa-1/ledger': ok(
      entriesOf([
        entry({
          id: 'o-1',
          account_id: 'oa-1',
          account_type: 'owner',
          entry_type: 'debit',
          category: 'owner_period_payout',
          source_type: 'owner_period_payout',
          description: 'Disbursement November',
          amount: xof(-1_282_500),
          balance: xof(1_725_000),
        }),
      ]),
    ),
    'GET /transactions/tx-1/legs': ok({
      transaction_id: 'tx-1',
      legs: [
        {
          id: 'l-1',
          leg_index: 1,
          account_type: 'renter',
          entry_type: 'payment',
          amount: xof(-100_000),
          description: 'Payment ESP-BAMBA-DEC26-01',
          occurred_at: '2026-12-26T15:30:00Z',
        },
        {
          id: 'l-2',
          leg_index: 2,
          account_type: 'owner',
          entry_type: 'credit',
          amount: xof(92_000),
          description: 'Owner share',
          occurred_at: '2026-12-26T15:30:00Z',
        },
        {
          id: 'l-3',
          leg_index: 3,
          account_type: 'agency',
          entry_type: 'credit',
          amount: xof(8_000),
          description: 'Commission',
          occurred_at: '2026-12-26T15:30:00Z',
        },
      ],
      total_count: 3,
    }),
    ...extra,
  })
}

const settle = async () => {
  await new Promise((r) => setTimeout(r, 20))
  await flushPromises()
}
const node = <T extends HTMLElement = HTMLElement>(id: string) =>
  document.body.querySelector<T>(`[data-testid="${id}"]`)
const text = (id: string) => node(id)?.textContent?.replace(/\s+/g, ' ').trim() ?? ''
async function click(id: string) {
  const el = node(id)
  if (!el) throw new Error(`No ${id}`)
  el.click()
  await settle()
}
async function type(id: string, value: string) {
  const input = node<HTMLInputElement | HTMLTextAreaElement>(id)
  if (!input) throw new Error(`No ${id}`)
  input.value = value
  input.dispatchEvent(new Event('input'))
  await settle()
}
async function open(path: string, ready: string) {
  const mounted = await mountAt(path)
  await vi.waitFor(() => expect(node(ready)).not.toBeNull())
  await settle()
  return mounted
}
const callsTo = (calls: ReturnType<typeof mockApi>, route: string) =>
  calls.filter((c) => c.route === route)
const last = (calls: ReturnType<typeof mockApi>, route: string) => callsTo(calls, route).pop()!
async function pick(pill: string, label: string) {
  const trigger = node(pill)
  if (!trigger) throw new Error(`No ${pill}`)
  trigger.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
  await flushPromises()
  const found = await vi.waitFor(() => {
    const el = [...document.body.querySelectorAll<HTMLElement>('[role="menuitemradio"]')].find(
      (e) => e.textContent?.trim() === label,
    )
    if (!el) throw new Error(`No ${label} in ${pill}`)
    return el
  })
  found.click()
  await settle()
}
const toasts = () => document.body.querySelector('[data-sonner-toaster]')?.textContent ?? ''

describe('Ledger: renter and owner accounts', () => {
  it('lists the renter accounts with what each owes, and the figures', async () => {
    signedIn()
    await open(PAGE, 'ledger-renter-ra-1')
    expect(text('ledger-renter-ra-1')).toContain('Mrs Aïcha Bamba')
    expect(text('ledger-renter-ra-1')).toContain('In arrears')
    expect(text('ledger-renter-ra-1-balance')).toMatch(/165,000/)
    expect(node('ledger-renter-ra-1-balance')?.className).toContain('text-destructive')
    expect(text('ledger-tab-renter')).toContain('2')
    expect(text('ledger-kpis-arrears-value')).toBe('1')
    expect(text('ledger-kpis-outstanding-value')).toMatch(/165,000/)
    // Received to date comes from the agency's trust figures.
    expect(text('ledger-kpis-received-value')).toMatch(/4,215,000/)
  })

  it('searches and filters on the status, in the URL, and says when nothing matches', async () => {
    const calls = signedIn()
    await open(PAGE, 'ledger-renter-ra-1')
    await pick('ledger-status', 'Settling')
    await vi.waitFor(() =>
      expect(last(calls, 'GET /accounts/renters').query.status).toBe('settling'),
    )
    expect(router.currentRoute.value.query.status).toBe('settling')
    await vi.waitFor(() => expect(node('ledger-renter-ra-1')).toBeNull())

    await type('ledger-search', 'nobody')
    await vi.waitFor(() => expect(last(calls, 'GET /accounts/renters').query.q).toBe('nobody'))
    await vi.waitFor(() => expect(text('ledger-empty')).toContain('Nothing matches these filters.'))
    await click('ledger-clear')
    await vi.waitFor(() => expect(node('ledger-renter-ra-1')).not.toBeNull())
    expect(router.currentRoute.value.query).toEqual({})
  })

  it('opens an account from its row', async () => {
    signedIn()
    await open(PAGE, 'ledger-renter-ra-1')
    node('ledger-renter-ra-1')!.click()
    await vi.waitFor(() =>
      expect(router.currentRoute.value.fullPath).toBe('/en/agency/finance/ledger/renter/ra-1'),
    )
  })

  it('lists the owner accounts with their state, onboarding and links', async () => {
    signedIn()
    await open(`${PAGE}?tab=owner`, 'ledger-owner-oa-1')
    expect(text('ledger-owner-oa-1')).toContain('Pending disbursement')
    expect(text('ledger-owner-oa-1')).toContain('8 %')
    expect(text('ledger-owner-oa-2')).toContain('Mrs Mariam Traoré')
    expect(text('ledger-owner-oa-2')).toContain('Onboarding')
    expect(node('ledger-owner-oa-2-no-property')).not.toBeNull()
    expect(text('ledger-kpis-owed-value')).toMatch(/1,725,000/)
    expect(text('ledger-kpis-paid-value')).toMatch(/2,515,000/)
    const links = [...node('ledger-owner-oa-1')!.querySelectorAll('a')].map((a) =>
      a.getAttribute('href'),
    )
    expect(links).toContain('/en/agency/finance/statements?owner=owner-1')
    expect(links).toContain('/en/agency/owners/owner-1')
  })

  it('says when the list fails, and tries again', async () => {
    let answer = fail(500, 'boom')
    signedIn({ 'GET /accounts/renters': () => answer })
    await open(PAGE, 'ledger-error')
    answer = ok(page([AICHA]))
    node('ledger-error')!.querySelector('button')!.click()
    await vi.waitFor(() => expect(node('ledger-renter-ra-1')).not.toBeNull())
  })
})

describe('Ledger: agency', () => {
  it('shows the period, the cash in and out, the trust cash and the entries', async () => {
    const calls = signedIn()
    await open(`${PAGE}?tab=agency`, 'ledger-entry-ag-1')
    // No days: the month so far, as the backend reads it.
    expect(last(calls, 'GET /accounts/agency/period-summary').query).toEqual({})
    expect(text('ledger-kpis-commission-value')).toMatch(/152,400/)
    expect(text('ledger-kpis-net')).toContain('Month to date')
    expect(text('ledger-cash-in')).toContain('Rent and charges collected')
    expect(text('ledger-cash-out')).toContain('Paid out to owners')
    expect(text('ledger-trust-total')).toMatch(/1,700,000/)
    expect(node('ledger-trust-deposits_held')).not.toBeNull()
    // A usually-zero line shows only when it is not zero.
    expect(node('ledger-trust-unexplained')).toBeNull()

    expect(text('ledger-entry-ag-1')).toContain('Commission on rent payment')
    expect(text('ledger-entry-ag-1')).toContain('Agency commission')
    expect(text('ledger-entry-ag-1-amount')).toMatch(/^\+.*8,000/)
    expect(text('ledger-entry-ag-2')).toContain('Plomberie Koffi — réparation fuite B4')
    expect(text('ledger-entry-ag-2-amount')).toMatch(/^−.*45,000/)
    expect(text('ledger-entry-ag-2')).toContain('Expense payment')
    expect(node<HTMLAnchorElement>('ledger-entry-ag-1-owner')?.getAttribute('href')).toBe(
      '/en/agency/finance/ledger/owner/oa-1',
    )
  })

  it('filters the entries and keeps the filters in the URL, and a link opens them filtered', async () => {
    const calls = signedIn()
    await open(`${PAGE}?tab=agency&cat=rent_collection&cp=oa-1`, 'ledger-entry-ag-1')
    expect(last(calls, 'GET /accounts/agency/ledger').query).toMatchObject({
      category: 'rent_collection',
      counterparty_account_id: 'oa-1',
    })
    expect(node('ledger-counterparty')).not.toBeNull()

    await pick('ledger-entry-type', 'Debit')
    await vi.waitFor(() =>
      expect(last(calls, 'GET /accounts/agency/ledger').query).toMatchObject({
        category: 'rent_collection',
        entry_type: 'debit',
      }),
    )
    expect(router.currentRoute.value.query).toMatchObject({ tab: 'agency', type: 'debit' })

    await pick('ledger-preset', 'Last month')
    const range = presetRange('lastMonth')
    await vi.waitFor(() =>
      expect(last(calls, 'GET /accounts/agency/period-summary').query).toEqual({
        date_from: range.from,
        date_to: range.to,
      }),
    )
    expect(last(calls, 'GET /accounts/agency/ledger').query).toMatchObject({
      date_from: range.from,
      date_to: range.to,
      entry_type: 'debit',
    })
  })

  it('does not ask for a start after the end', async () => {
    const calls = signedIn()
    await open(`${PAGE}?tab=agency&from=2026-12-20&to=2026-12-01`, 'ledger-bad-range')
    expect(callsTo(calls, 'GET /accounts/agency/ledger')).toHaveLength(0)
  })

  it('shows every leg of a transaction', async () => {
    signedIn()
    await open(`${PAGE}?tab=agency`, 'ledger-entry-ag-1')
    await click('ledger-entry-ag-1-legs')
    await vi.waitFor(() => expect(node('ledger-leg-2')).not.toBeNull())
    expect(text('ledger-legs-dialog')).toContain('tx-1')
    expect(text('ledger-leg-0')).toContain('Renter')
    expect(text('ledger-leg-2')).toContain('Agency')
  })
})

describe('Ledger: one account', () => {
  const ACCOUNT = '/en/agency/finance/ledger/renter/ra-1'

  it('shows who it is, the balance, the facts and the entries with the balance after each', async () => {
    signedIn()
    await open(ACCOUNT, 'ledger-entry-e-2')
    expect(text('ledger-account-name')).toBe('Mrs Aïcha Bamba')
    expect(text('ledger-account-status')).toBe('In arrears')
    expect(text('ledger-account-balance')).toMatch(/165,000/)
    expect(text('ledger-fact-deposit')).toMatch(/500,000/)
    expect(node<HTMLAnchorElement>('ledger-fact-lease')?.getAttribute('href')).toBe(
      '/en/agency/leases/lease-1',
    )
    expect(text('ledger-entry-e-1')).toContain('Invoice — INV-R-GPDR7-2026-0013')
    expect(text('ledger-entry-e-2')).toContain('Payment received')
    expect(text('ledger-entry-e-2-method')).toBe('Method: Cash')
    expect(text('ledger-entry-e-2-paid')).toMatch(/Paid: .*100,000/)
    expect(text('ledger-entry-e-2-month')).toBe('Statement: December 2026')
    expect(text('ledger-entry-e-2-after')).toMatch(/Balance after: .*165,000/)
    // A payment lowers what the renter owes, a charge raises it.
    expect(text('ledger-entry-e-2-amount')).toMatch(/^−.*100,000/)
    expect(node('ledger-entry-e-2-amount')?.className).toContain('text-success')
    expect(text('ledger-entry-e-1-amount')).toMatch(/^\+.*265,000/)
    expect(node('ledger-entry-e-1-amount')?.className).toContain('text-destructive')
    // The owner on the other side, by name.
    await vi.waitFor(() =>
      expect(text('ledger-counterparty-oa-1')).toBe('Owner: Ivoire Habitat SARL'),
    )
    expect(text('ledger-total-charge')).toMatch(/Charged.*265,000/)
    expect(text('ledger-total-payment')).toMatch(/Received.*100,000/)
    expect(text('ledger-entries-count')).toBe('2 entries')
  })

  it('starts a settlement with its due day, once the day is picked', async () => {
    const calls = signedIn({
      'PATCH /accounts/renters/ra-1': ok({ ...AICHA, status: 'settling' }),
    })
    await open(ACCOUNT, 'ledger-entry-e-2')
    await click('ledger-initiate')
    await vi.waitFor(() => expect(node('ledger-initiate-dialog')).not.toBeNull())
    await click('ledger-initiate-submit')
    await vi.waitFor(() =>
      expect(text('ledger-initiate-dialog')).toContain('Pick the day the settlement is due.'),
    )
    expect(callsTo(calls, 'PATCH /accounts/renters/ra-1')).toHaveLength(0)
  })

  it('completes a settlement once confirmed', async () => {
    const calls = signedIn({
      'GET /accounts/renters/ra-1': ok({ ...AICHA, status: 'settling' }),
      'PATCH /accounts/renters/ra-1': ok({ ...AICHA, status: 'settled' }),
    })
    await open(ACCOUNT, 'ledger-complete')
    await click('ledger-complete')
    await vi.waitFor(() => expect(node('confirm-action-confirm')).not.toBeNull())
    await click('confirm-action-confirm')
    await vi.waitFor(() => expect(callsTo(calls, 'PATCH /accounts/renters/ra-1')).toHaveLength(1))
    expect(last(calls, 'PATCH /accounts/renters/ra-1').body).toEqual({
      action: 'complete-settlement',
    })
    await vi.waitFor(() =>
      expect(toasts()).toContain('The settlement of Mrs Aïcha Bamba is complete.'),
    )
  })

  it('sends to collections with a reason, and says when it is refused', async () => {
    const calls = signedIn({
      'GET /accounts/renters/ra-1': ok({ ...AICHA, status: 'awaiting_payment' }),
      'PATCH /accounts/renters/ra-1': fail(400, 'Failed to escalate'),
    })
    await open(ACCOUNT, 'ledger-escalate')
    await click('ledger-escalate')
    await vi.waitFor(() => expect(node('ledger-escalate-dialog')).not.toBeNull())
    await click('ledger-escalate-submit')
    await vi.waitFor(() => expect(text('ledger-escalate-dialog')).toContain('Say why.'))
    await type('ledger-escalate-reason', 'Trois relances sans réponse depuis le 5 décembre')
    await click('ledger-escalate-submit')
    await vi.waitFor(() => expect(callsTo(calls, 'PATCH /accounts/renters/ra-1')).toHaveLength(1))
    expect(last(calls, 'PATCH /accounts/renters/ra-1').body).toEqual({
      action: 'escalate',
      reason: 'Trois relances sans réponse depuis le 5 décembre',
    })
    await vi.waitFor(() =>
      expect(toasts()).toContain('The account could not be sent to collections.'),
    )
    expect(node('ledger-escalate-dialog')).not.toBeNull()
  })

  it('offers no settlement to a user who cannot update', async () => {
    signedIn({}, ['financial:view', 'financial_control:view', 'financial:read'])
    await open(ACCOUNT, 'ledger-entry-e-2')
    expect(node('ledger-settlement')).toBeNull()
  })

  it('links an owner payout to the commissions on that owner', async () => {
    signedIn()
    await open('/en/agency/finance/ledger/owner/oa-1', 'ledger-entry-o-1')
    expect(text('ledger-fact-commission')).toContain('8 % · percentage')
    // A disbursement lowers what the agency holds for the owner.
    expect(text('ledger-entry-o-1-amount')).toMatch(/^−.*1,282,500/)
    expect(node<HTMLAnchorElement>('ledger-entry-o-1-commissions')?.getAttribute('href')).toBe(
      '/en/agency/finance/ledger?tab=agency&cat=rent_collection&cp=oa-1',
    )
    expect(node('ledger-settlement')).toBeNull()
  })

  it('says when the account cannot be found', async () => {
    signedIn({ 'GET /accounts/renters/missing': fail(404, 'Renter account not found') })
    await open('/en/agency/finance/ledger/renter/missing', 'ledger-account-error')
    expect(text('ledger-account-error')).toBe('This account could not be found.')
  })

  it('speaks French', async () => {
    setBrowserLanguages(['fr-FR'])
    signedIn()
    await open('/fr/agency/finance/ledger/renter/ra-1', 'ledger-entry-e-2')
    expect(text('ledger-account-status')).toBe('En arriérés')
    expect(text('ledger-entry-e-2')).toContain('Paiement reçu')
    expect(text('ledger-entries-count')).toBe('2 écritures')
  })
})

describe('Ledger rules', () => {
  const { t, te } = i18n.global as unknown as {
    t: (key: string, named?: Record<string, unknown>) => string
    te: (key: string) => boolean
  }
  beforeEach(() => {
    ;(i18n.global.locale as unknown as { value: string }).value = 'en'
  })

  it('names an entry from its account, source and type, else keeps its words', () => {
    expect(entryLabel(t, te, RENT)).toBe('Invoice — INV-R-GPDR7-2026-0013')
    expect(
      entryLabel(
        t,
        te,
        entry({
          account_type: 'agency',
          source_type: 'renter_credit_application',
          entry_type: 'debit',
        }),
      ),
    ).toBe('Renter credit used to pay an invoice')
    expect(
      entryLabel(
        t,
        te,
        entry({
          source_type: 'owner_rent_collection',
          metadata: { period_start: '2026-12-01', period_end: '2026-12-31' },
        }),
      ),
    ).toBe('Owner share of rent collected (after commission) — 2026-12-01 → 2026-12-31')
    expect(
      entryLabel(t, te, entry({ source_type: 'something_new', description: 'Stored words' })),
    ).toBe('Stored words')
    expect(entryLabel(t, te, entry({ description: 'No source' }))).toBe('No source')
  })

  it('works out the quick periods', () => {
    const now = new Date('2026-12-28T10:00:00Z')
    expect(presetRange('month', now)).toEqual({ from: '2026-12-01', to: '2026-12-28' })
    expect(presetRange('lastMonth', now)).toEqual({ from: '2026-11-01', to: '2026-11-30' })
    expect(presetRange('year', now)).toEqual({ from: '2026-01-01', to: '2026-12-28' })
    expect(presetRange('all', now)).toEqual({ from: '', to: '' })
  })

  it('colours a balance from whose side it is', () => {
    expect(balanceTone('renter', 100)).toBe('text-destructive')
    expect(balanceTone('renter', -100)).toBe('text-success')
    expect(balanceTone('owner', 100)).toBe('text-success')
    expect(balanceTone('owner', 0)).toBe('text-muted-foreground')
  })
})
