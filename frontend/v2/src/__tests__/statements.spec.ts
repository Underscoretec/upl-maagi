import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, type VueWrapper } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import {
  bucketOf,
  isPickableMonth,
  monthRange,
  recentMonths,
  rentLinesTotal,
  renterBucketOf,
  renterName,
  reviewActions,
  rowActions,
  shiftMonth,
} from '../features/statements/display'
import { statementReasonSchema } from '../features/statements/schemas'
import type { OwnerMonthRow, OwnerMonthStatement } from '../features/statements/types'
import { applyBrand } from '../lib/brand'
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

const MONTH = '2026-11'
const xof = (amount: number) => ({ amount, currency: 'XOF' })
const PAGE = `/en/agency/finance/statements?month=${MONTH}`

// The backend leaves sent_at out until the statement is sent.
const statement = (over: Partial<OwnerMonthStatement>): OwnerMonthStatement => ({
  id: 'st-x',
  statement_number: 'RLV-2026-11-0000',
  status: 'draft',
  gross_rental_income: xof(0),
  net_amount: xof(0),
  review_reasons: [],
  ...over,
})
const YAO: OwnerMonthRow = {
  owner_id: 'owner-1',
  owner_name: 'Kouassi Yao',
  salutation: 'mr',
  owner_code: 'P-0012',
  has_email: true,
  statement: null,
}
const DIALLO: OwnerMonthRow = {
  owner_id: 'owner-2',
  owner_name: 'Aminata Diallo',
  salutation: 'mrs',
  owner_code: 'P-0027',
  has_email: true,
  statement: statement({
    id: 'st-2',
    statement_number: 'RLV-2026-11-0027',
    status: 'pending_review',
    gross_rental_income: xof(450000),
    net_amount: xof(382500),
    review_reasons: [
      { code: 'net_change', percent: 34.6 },
      { code: 'held_lines', count: 2 },
    ],
  }),
}
const PALMIERS: OwnerMonthRow = {
  owner_id: 'owner-3',
  owner_name: 'SCI Les Palmiers',
  owner_code: 'P-0031',
  has_email: false,
  statement: statement({
    id: 'st-3',
    statement_number: 'RLV-2026-11-0031',
    status: 'finalized',
    gross_rental_income: xof(1200000),
    net_amount: xof(1020000),
  }),
}
const KONAN: OwnerMonthRow = {
  owner_id: 'owner-4',
  owner_name: 'Konan Affoué',
  salutation: 'mrs',
  owner_code: 'P-0044',
  has_email: true,
  statement: statement({
    id: 'st-4',
    statement_number: 'RLV-2026-11-0044',
    status: 'sent',
    gross_rental_income: xof(275000),
    net_amount: xof(233750),
    sent_at: '2026-12-02T09:14:00Z',
  }),
}
const TRAORE: OwnerMonthRow = {
  owner_id: 'owner-5',
  owner_name: 'Moussa Traoré',
  salutation: 'mr',
  owner_code: 'P-0052',
  has_email: true,
  statement: statement({
    id: 'st-5',
    statement_number: 'RLV-2026-11-0052',
    status: 'finalized',
    gross_rental_income: xof(180000),
    net_amount: xof(153000),
  }),
}
const MONTH_DATA = { period: MONTH, owners: [YAO, DIALLO, PALMIERS, KONAN, TRAORE] }

function signedIn(extra: Parameters<typeof mockApi>[0] = {}) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  const role = {
    name: 'Agency Administrator',
    slug: 'agency_admin',
    ui_profile: 'agency_dashboard',
    permissions: [{ slug: '*:*' }],
  }
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role: role })),
    'GET /owners/statements': ok(MONTH_DATA),
    'GET /owners/statements/estimates': ok({
      estimates: { 'owner-1': { gross_rental_income: xof(650000), net_amount: xof(552500) } },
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
async function open(path = PAGE) {
  const mounted = await mountAt(path)
  await vi.waitFor(() => expect(node('statements-row-owner-1')).not.toBeNull())
  await settle()
  return mounted
}
async function menu(wrapper: VueWrapper, owner: string, action: string) {
  await wrapper.get(`[data-testid="statements-menu-${owner}"]`).trigger('keydown', { key: 'Enter' })
  await flushPromises()
  const el = await vi.waitFor(() => {
    const found = node(`statements-${action}-${owner}`)
    if (!found) throw new Error(`No ${action} in the menu`)
    return found
  })
  el.click()
  await settle()
}
const rowIds = (w: VueWrapper) =>
  w
    .findAll('[data-testid^="statements-row-"]')
    .map((r) => r.attributes('data-testid'))
    .filter((id) => !id?.includes('skeleton'))
const bodies = (calls: ReturnType<typeof mockApi>, route: string) =>
  calls.filter((c) => c.route === route).map((c) => c.body)

describe('Statements: the month', () => {
  it('lists every owner with their statement, and counts them by state', async () => {
    const calls = signedIn()
    const { wrapper } = await open()
    expect(calls.find((c) => c.route === 'GET /owners/statements')!.query.period).toBe(MONTH)
    expect(rowIds(wrapper)).toHaveLength(5)
    expect(node('statements-kpi-none-value')?.textContent).toContain('1')
    expect(node('statements-kpi-review-value')?.textContent).toContain('1')
    expect(node('statements-kpi-ready-value')?.textContent).toContain('2')
    expect(node('statements-kpi-sent-value')?.textContent).toContain('1')

    expect(node('statements-owner-owner-2')?.textContent).toContain('Mrs Aminata Diallo')
    expect(node('statements-row-owner-2')?.textContent).toContain('RLV-2026-11-0027')
    expect(node('statements-status-owner-2')?.textContent).toContain('Needs review')
    expect(node('statements-reasons-owner-2')?.textContent).toContain('Net due +35% vs last month')
    expect(node('statements-reasons-owner-2')?.textContent).toContain('2 lines held for review')
    expect(node('statements-net-owner-2')?.textContent).toMatch(/382\D?500/)
    expect(node('statements-no-email-owner-3')?.textContent).toContain('No email address')
    expect(node('statements-hint')?.textContent).toContain('November 2026')
  })

  it('shows the figures computed now, in grey, for an owner without a statement', async () => {
    const calls = signedIn()
    await open()
    await vi.waitFor(() => expect(node('statements-estimate-net-owner-1')).not.toBeNull())
    expect(node('statements-estimate-rent-owner-1')?.textContent).toMatch(/650\D?000/)
    expect(node('statements-estimate-net-owner-1')?.textContent).toMatch(/552\D?500/)
    const estimate = calls.find((c) => c.route === 'GET /owners/statements/estimates')!
    // Only the owners without a statement are estimated.
    expect(estimate.query).toEqual({ period: MONTH, owner_id: 'owner-1' })
  })

  it('narrows the table to one state from its card, kept in the address, and back', async () => {
    signedIn()
    const { wrapper } = await open()
    await click('statements-kpi-ready-filter')
    expect(rowIds(wrapper)).toEqual(['statements-row-owner-3', 'statements-row-owner-5'])
    expect(router.currentRoute.value.query.status).toBe('ready')
    await click('statements-kpi-ready-filter')
    expect(rowIds(wrapper)).toHaveLength(5)
  })

  it('finds an owner by name, code or statement number, accents ignored', async () => {
    signedIn()
    const { wrapper } = await open()
    await type('statements-search', 'affoue')
    await new Promise((r) => setTimeout(r, 250))
    await settle()
    expect(rowIds(wrapper)).toEqual(['statements-row-owner-4'])
    await type('statements-search', 'RLV-2026-11-0052')
    await new Promise((r) => setTimeout(r, 250))
    await settle()
    expect(rowIds(wrapper)).toEqual(['statements-row-owner-5'])
    expect(router.currentRoute.value.query.q).toBe('RLV-2026-11-0052')
  })

  it('narrows to the owner a Payment center link names, by their code in the search', async () => {
    signedIn()
    const { wrapper } = await open(`${PAGE}&owner=owner-5`)
    await vi.waitFor(() => expect(router.currentRoute.value.query.q).toBe('P-0052'))
    expect(router.currentRoute.value.query.owner).toBeUndefined()
    expect(router.currentRoute.value.query.month).toBe(MONTH)
    await new Promise((r) => setTimeout(r, 250))
    await settle()
    expect(rowIds(wrapper)).toEqual(['statements-row-owner-5'])
    expect(node<HTMLInputElement>('statements-search')?.value).toBe('P-0052')
  })

  it('says so when the linked owner is not on the month’s list', async () => {
    signedIn()
    const { wrapper } = await open(`${PAGE}&owner=owner-gone`)
    await vi.waitFor(() =>
      expect(node('statements-outcome')?.textContent).toContain(
        'This owner isn’t on the list for November 2026',
      ),
    )
    expect(router.currentRoute.value.query.owner).toBeUndefined()
    expect(rowIds(wrapper)).toHaveLength(5)
  })

  it('says when nothing matches, and clears the filters', async () => {
    signedIn()
    const { wrapper } = await mountAt(`${PAGE}&q=zzz`)
    await vi.waitFor(() => expect(node('statements-empty')).not.toBeNull())
    expect(node('statements-empty')?.textContent).toContain('No owner matches')
    await click('statements-clear-filters')
    await vi.waitFor(() => expect(rowIds(wrapper)).toHaveLength(5))
  })

  it('moves to the previous month and asks for it', async () => {
    const calls = signedIn()
    await open()
    await click('statements-month-previous')
    await vi.waitFor(() =>
      expect(
        calls.some((c) => c.route === 'GET /owners/statements' && c.query.period === '2026-10'),
      ).toBe(true),
    )
    expect(router.currentRoute.value.query.month).toBe('2026-10')
  })

  it('says plainly when the month cannot be read', async () => {
    signedIn({ 'GET /owners/statements': fail(403, 'forbidden') })
    await mountAt(PAGE)
    await vi.waitFor(() => expect(node('statements-error')).not.toBeNull())
    expect(node('statements-error')?.textContent).toContain(
      'You do not have access to owner statements',
    )
  })

  it('writes the month in lower case inside a French sentence', async () => {
    setBrowserLanguages(['fr-FR'])
    signedIn()
    await open(`/fr/agency/finance/statements?month=${MONTH}`)
    expect(node('statements-hint')?.textContent).toContain('Relevés de novembre 2026.')
  })
})

describe('Statements: generating', () => {
  it('generates the month for every owner without one, and says what came out', async () => {
    const calls = signedIn({
      'POST /owners/statements': ok({
        generated: 1,
        ready_to_send: 0,
        needs_review: 1,
        skipped: 4,
        failed: 0,
      }),
    })
    await open()
    expect(node('statements-generate')?.textContent).toContain('Generate for all owners')
    await click('statements-generate')
    await vi.waitFor(() =>
      expect(bodies(calls, 'POST /owners/statements')).toEqual([{ period: MONTH }]),
    )
    await vi.waitFor(() =>
      expect(node('statements-outcome')?.textContent).toContain(
        '1 statement generated: 0 ready to send, 1 to review',
      ),
    )
    expect(node('statements-outcome')?.closest('[data-sonner-toaster]')).not.toBeNull()
  })

  it('generates only for the owners ticked', async () => {
    const calls = signedIn({
      'POST /owners/statements': ok({
        generated: 1,
        ready_to_send: 1,
        needs_review: 0,
        skipped: 0,
        failed: 0,
      }),
    })
    await open()
    // Only owners without a statement can be ticked.
    expect(node('statements-select-owner-2')).toBeNull()
    await click('statements-select-owner-1')
    expect(node('statements-generate')?.textContent).toContain('Generate for 1 owner')
    await click('statements-generate')
    await vi.waitFor(() =>
      expect(bodies(calls, 'POST /owners/statements')).toEqual([
        { period: MONTH, owner_ids: ['owner-1'] },
      ]),
    )
  })

  it("previews an owner's month with its totals, then generates it from there", async () => {
    const calls = signedIn({
      'GET /owners/owner-1/statements/preview': ok({
        currency: 'XOF',
        totals: {
          gross_rental_income: xof(650000),
          agency_commission: xof(65000),
          total_expenses: xof(32500),
          net_amount: xof(552500),
        },
      }),
      'POST /owners/owner-1/statements': ok({ id: 'st-1' }),
    })
    const { wrapper } = await open()
    await menu(wrapper, 'owner-1', 'preview')
    await vi.waitFor(() => expect(node('statements-preview-totals')).not.toBeNull())
    expect(node('statements-preview-sheet')?.textContent).toContain('Preview: Mr Kouassi Yao')
    expect(node('statements-preview-agency_commission')?.textContent).toMatch(/65\D?000/)
    const preview = calls.find((c) => c.route === 'GET /owners/owner-1/statements/preview')!
    expect(preview.query).toEqual({ start: '2026-11-01', end: '2026-11-30' })

    await click('statements-preview-generate')
    await vi.waitFor(() =>
      expect(bodies(calls, 'POST /owners/owner-1/statements')).toEqual([
        {
          period_start: '2026-11-01T00:00:00Z',
          period_end: '2026-11-30T23:59:59Z',
          statement_type: 'monthly',
        },
      ]),
    )
    await vi.waitFor(() => expect(node('statements-preview-sheet')).toBeNull())
    expect(node('statements-outcome')?.textContent).toContain(
      'Statement generated for Mr Kouassi Yao',
    )
  })
})

describe('Statements: review and sending', () => {
  it('approves a statement held for review', async () => {
    const calls = signedIn({ 'POST /owners/owner-2/statements/st-2/finalize': ok({}) })
    await open()
    expect(node('statements-primary-owner-2')?.textContent).toContain('Approve')
    await click('statements-primary-owner-2')
    await vi.waitFor(() =>
      expect(calls.some((c) => c.route === 'POST /owners/owner-2/statements/st-2/finalize')).toBe(
        true,
      ),
    )
    await vi.waitFor(() =>
      expect(node('statements-outcome')?.textContent).toContain(
        'The statement of Mrs Aminata Diallo is ready to send',
      ),
    )
  })

  it('explains why a statement could not move', async () => {
    signedIn({
      'POST /owners/owner-2/statements/st-2/finalize': fail(409, 'invalid_statement_transition'),
    })
    await open()
    await click('statements-primary-owner-2')
    await vi.waitFor(() =>
      expect(node('statements-outcome')?.textContent).toContain('This statement has changed'),
    )
  })

  it('asks before emailing one statement, and sends nothing on cancel', async () => {
    const calls = signedIn({ 'POST /owners/owner-5/statements/st-5/send': ok({}) })
    await open()
    await click('statements-primary-owner-5')
    await vi.waitFor(() => expect(node('statements-send-dialog')).not.toBeNull())
    expect(node('statements-send-dialog')?.textContent).toContain('Mr Moussa Traoré')
    expect(node('statements-send-dialog')?.textContent).toContain('RLV-2026-11-0052')
    expect(calls.some((c) => c.route.endsWith('/send'))).toBe(false)
    await click('statements-send-confirm')
    await vi.waitFor(() =>
      expect(calls.some((c) => c.route === 'POST /owners/owner-5/statements/st-5/send')).toBe(true),
    )
    await vi.waitFor(() =>
      expect(node('statements-outcome')?.textContent).toContain(
        'Statement emailed to Mr Moussa Traoré',
      ),
    )
  })

  it('never offers to email an owner without an email address', async () => {
    signedIn()
    const { wrapper } = await open()
    // With no address, its main step is opening the statement, not sending it.
    expect(node('statements-primary-owner-3')?.textContent).toContain('Open statement')
    expect(node('statements-primary-owner-5')?.textContent).toContain('Send')
    await wrapper
      .get('[data-testid="statements-menu-owner-3"]')
      .trigger('keydown', { key: 'Enter' })
    await vi.waitFor(() => expect(node('statements-backToReview-owner-3')).not.toBeNull())
    expect(node('statements-send-owner-3')).toBeNull()
  })

  it('emails every ready statement of the month after asking, and says who has no email', async () => {
    const calls = signedIn({
      'POST /owners/statements/deliveries': ok({ sent: 1, no_email: 1, failed: 0 }),
    })
    await open()
    expect(node('statements-send-ready')?.textContent).toContain('Send ready (2)')
    await click('statements-send-ready')
    await vi.waitFor(() => expect(node('statements-send-dialog')).not.toBeNull())
    expect(node('statements-send-dialog')?.textContent).toContain('Email 2 ready statements?')
    await click('statements-send-confirm')
    await vi.waitFor(() =>
      expect(bodies(calls, 'POST /owners/statements/deliveries')).toEqual([{ period: MONTH }]),
    )
    await vi.waitFor(() =>
      expect(node('statements-outcome')?.textContent).toContain('1 statement sent'),
    )
    expect(document.body.textContent).toContain('1 owner has no email address.')
  })

  it('sends a ready statement back to review only with a reason', async () => {
    const calls = signedIn({ 'PATCH /owners/owner-5/statements/st-5': ok({}) })
    const { wrapper } = await open()
    await menu(wrapper, 'owner-5', 'backToReview')
    await vi.waitFor(() => expect(node('statements-reason-dialog')).not.toBeNull())
    await click('statements-reason-submit')
    await vi.waitFor(() =>
      expect(node('statements-reason-dialog')?.textContent).toContain('Say why.'),
    )
    expect(bodies(calls, 'PATCH /owners/owner-5/statements/st-5')).toEqual([])

    await type('statements-reason', 'La facture d’eau de novembre a été saisie deux fois.')
    await click('statements-reason-submit')
    await vi.waitFor(() =>
      expect(bodies(calls, 'PATCH /owners/owner-5/statements/st-5')).toEqual([
        {
          action: 'return_to_review',
          reason: 'La facture d’eau de novembre a été saisie deux fois.',
        },
      ]),
    )
    await vi.waitFor(() => expect(node('statements-reason-dialog')).toBeNull())
    expect(node('statements-outcome')?.textContent).toContain(
      'The statement of Mr Moussa Traoré is back in review',
    )
  })

  it('amends a sent statement with a reason, and shows the refusal in the dialog', async () => {
    const calls = signedIn({
      'POST /owners/owner-4/statements/st-4/revisions': fail(409, 'STATEMENT_NOT_SENT'),
    })
    const { wrapper } = await open()
    await menu(wrapper, 'owner-4', 'amend')
    await vi.waitFor(() => expect(node('statements-reason-dialog')).not.toBeNull())
    expect(node('statements-reason-dialog')?.textContent).toContain('RLV-2026-11-0044')
    await type(
      'statements-reason',
      'La réparation de la plomberie a été imputée au mauvais propriétaire.',
    )
    await click('statements-reason-submit')
    await vi.waitFor(() =>
      expect(node('statements-reason-error')?.textContent).toContain(
        'Only a sent statement can be amended',
      ),
    )
    expect(bodies(calls, 'POST /owners/owner-4/statements/st-4/revisions')).toEqual([
      { reason: 'La réparation de la plomberie a été imputée au mauvais propriétaire.' },
    ])
  })
})

describe('statements display', () => {
  it('works out months across years, and their days', () => {
    expect(shiftMonth('2026-01', -1)).toBe('2025-12')
    expect(shiftMonth('2026-12', 1)).toBe('2027-01')
    expect(recentMonths('2026-02', 3)).toEqual(['2026-02', '2026-01', '2025-12'])
    expect(monthRange('2028-02')).toEqual({ start: '2028-02-01', end: '2028-02-29' })
    expect(isPickableMonth('2026-12', '2026-12')).toBe(true)
    expect(isPickableMonth('2027-01', '2026-12')).toBe(false)
    expect(isPickableMonth('2026-13', '2026-12')).toBe(false)
  })

  it('counts viewed and paid statements as sent', () => {
    const at = (status: string): OwnerMonthRow => ({ ...YAO, statement: statement({ status }) })
    expect(bucketOf({ statement: null })).toBe('none')
    expect(bucketOf(at('reopened'))).toBe('review')
    expect(bucketOf(at('finalized'))).toBe('ready')
    expect(bucketOf(at('viewed'))).toBe('sent')
    expect(bucketOf(at('paid'))).toBe('sent')
  })

  it('offers the next step first, and sending only with an email address', () => {
    expect(rowActions(YAO)).toEqual(['generate', 'preview'])
    expect(rowActions(DIALLO)[0]).toBe('approve')
    expect(rowActions(TRAORE)).toEqual(['send', 'review', 'pdf', 'backToReview'])
    expect(rowActions(PALMIERS)).toEqual(['review', 'pdf', 'backToReview'])
    expect(rowActions(KONAN)).toEqual(['review', 'pdf', 'send', 'amend'])
  })

  it('needs a reason of at most 500 characters', () => {
    expect(statementReasonSchema.safeParse({ reason: '   ' }).success).toBe(false)
    expect(statementReasonSchema.safeParse({ reason: 'x'.repeat(501) }).success).toBe(false)
    expect(statementReasonSchema.parse({ reason: '  Doublon  ' })).toEqual({ reason: 'Doublon' })
  })
})

/* ---------------- one statement, line by line ---------------- */

const DETAIL = {
  id: 'st-2',
  statement_number: 'RLV-2026-11-0027',
  status: 'pending_review',
  period: { start_date: '2026-11-01T00:00:00Z', end_date: '2026-11-30T23:59:59Z' },
  owner_id: 'owner-2',
  owner_name: 'Aminata Diallo',
  owner_salutation: 'mrs',
  owner_email: 'aminata.diallo@orange.ci',
  gross_rental_income: xof(450000),
  agency_commission: xof(45000),
  total_expenses: xof(22500),
  net_amount: xof(382500),
  tax_withheld: xof(0),
  amount_due: xof(382500),
  issued_date: '2026-12-01T08:00:00Z',
  metadata: { review_reasons: [{ code: 'net_change', percent: 34.6 }] },
  status_history: [
    { status: 'draft', timestamp: '2026-12-01T08:00:00Z', reason: 'Statement created' },
    {
      status: 'pending_review',
      timestamp: '2026-12-02T10:30:00Z',
      reason: 'Statement returned to review',
      details: 'La facture de plomberie de la Riviera 3 manque.',
    },
  ],
  rental_incomes: [
    {
      id: 'ri-1',
      property_address: 'Villa Riviera 3, Cocody',
      rent_period: 'November 2026',
      renter_name: 'Koffi Brou',
      monthly_rent: xof(300000),
      rent_received: xof(300000),
      outstanding_amount: xof(0),
      commission_amount: xof(30000),
    },
    {
      id: 'ri-2',
      property_address: 'Appartement Plateau B4',
      rent_period: 'November 2026',
      renter_name: 'Fatou Camara',
      monthly_rent: xof(175000),
      rent_received: xof(150000),
      outstanding_amount: xof(25000),
      commission_amount: xof(15000),
    },
  ],
  expenses: [
    {
      id: 'ex-1',
      property_address: 'Villa Riviera 3, Cocody',
      category: 'repair',
      description: 'Remplacement du chauffe-eau',
      vendor_name: 'Plomberie Akwaba SARL',
      invoice_reference: 'FAC-2026-118',
      amount: xof(22500),
      is_approved: true,
    },
    {
      id: 'ex-2',
      description: 'Peinture de la cage d’escalier',
      amount: xof(60000),
      is_approved: false,
    },
  ],
  adjustments: null,
}
const REVIEW = `/en/agency/finance/statements/owner-2/st-2`

function reviewApi(extra: Parameters<typeof mockApi>[0] = {}, detail: object = DETAIL) {
  return signedIn({ 'GET /owners/owner-2/statements/st-2': ok(detail), ...extra })
}
async function openReview(path = REVIEW) {
  const mounted = await mountAt(path)
  await vi.waitFor(() => expect(node('statement-review-totals')).not.toBeNull())
  await settle()
  return mounted
}

describe('Statements: one statement, line by line', () => {
  it('opens from the statement number in the month, with its totals, lines, reasons and history', async () => {
    reviewApi()
    await open()
    await click('statements-number-owner-2')
    await vi.waitFor(() => expect(node('statement-review-totals')).not.toBeNull())
    expect(router.currentRoute.value.name).toBe('agency.statements.review')

    expect(node('statement-review-number')?.textContent).toContain('RLV-2026-11-0027')
    expect(node('statement-review-status')?.textContent).toContain('Needs review')
    expect(node('statement-review-owner')?.textContent).toContain('Mrs Aminata Diallo')
    expect(node('statement-review-net_amount')?.textContent).toMatch(/382\D?500/)
    // No tax withheld: no tax line, no second "to pay" figure.
    expect(node('statement-review-tax_withheld')).toBeNull()
    expect(node('statement-review-reasons')?.textContent).toContain('Net due +35% vs last month')

    expect(node('statement-rent-line-1')?.textContent).toContain('Fatou Camara')
    expect(node('statement-rent-line-1')?.textContent).toMatch(/25\D?000/)
    expect(node('statement-review-rent')?.textContent).toMatch(/450\D?000/) // the total row
    expect(node('statement-expense-line-0')?.textContent).toContain('Plomberie Akwaba SARL')
    expect(node('statement-expense-line-0')?.textContent).toContain('Repair') // not the raw "repair"
    expect(node('statement-expense-line-1')?.textContent).toContain('Not approved, not counted')
    expect(node('statement-review-adjustments')).toBeNull()

    const history = node('statement-review-history')!.textContent!
    expect(history).toContain('La facture de plomberie de la Riviera 3 manque.')
    // Newest first.
    expect(history.indexOf('Needs review')).toBeLessThan(history.indexOf('Draft'))
    expect(node('statement-review-mismatch')).toBeNull()

    const back = node<HTMLAnchorElement>('statement-review-back')!
    expect(back.textContent).toContain('Statements for November 2026')
    expect(back.getAttribute('href')).toContain('month=2026-11')
  })

  it('warns when the rent lines do not add up to the saved total', async () => {
    reviewApi({}, { ...DETAIL, gross_rental_income: xof(0), net_amount: xof(0) })
    await openReview()
    expect(node('statement-review-mismatch')?.textContent).toMatch(/450\D?000/)
    expect(node('statement-review-mismatch')?.textContent).toContain('Check it before approving')
  })

  it('offers what the status allows: approve, refresh, PDF and discard in review', async () => {
    const calls = reviewApi({
      'POST /owners/owner-2/statements/st-2/finalize': ok({ ...DETAIL, status: 'finalized' }),
      'POST /owners/owner-2/statements/st-2/refresh': ok(DETAIL),
    })
    await openReview()
    const ids = [
      ...document.querySelectorAll('[data-testid="statement-review-actions"] button'),
    ].map((b) => b.getAttribute('data-testid'))
    expect(ids).toEqual([
      'statement-review-approve',
      'statement-review-refresh',
      'statement-review-pdf',
      'statement-review-discard',
    ])
    await click('statement-review-refresh')
    await vi.waitFor(() =>
      expect(calls.some((c) => c.route === 'POST /owners/owner-2/statements/st-2/refresh')).toBe(
        true,
      ),
    )
    await click('statement-review-approve')
    await vi.waitFor(() =>
      expect(node('statements-outcome')?.textContent).toContain(
        'The statement of Mrs Aminata Diallo is ready to send',
      ),
    )
  })

  it('discards only with a reason, then goes back to the month', async () => {
    const calls = reviewApi({
      'POST /owners/owner-2/statements/st-2/discard': ok({ ...DETAIL, status: 'discarded' }),
    })
    await openReview()
    await click('statement-review-discard')
    await vi.waitFor(() => expect(node('statements-reason-dialog')).not.toBeNull())
    await click('statements-reason-submit')
    await vi.waitFor(() =>
      expect(node('statements-reason-dialog')?.textContent).toContain('Say why.'),
    )
    await type('statements-reason', 'Généré avant l’enregistrement du loyer de novembre.')
    await click('statements-reason-submit')
    await vi.waitFor(() =>
      expect(bodies(calls, 'POST /owners/owner-2/statements/st-2/discard')).toEqual([
        { reason: 'Généré avant l’enregistrement du loyer de novembre.' },
      ]),
    )
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.statements'))
    expect(router.currentRoute.value.query.month).toBe('2026-11')
    expect(node('statements-outcome')?.textContent).toContain(
      'The statement of Mrs Aminata Diallo was discarded',
    )
  })

  it('records a ready statement as sent, after asking, when the owner has no email', async () => {
    const ready = { ...DETAIL, status: 'finalized', owner_email: '', metadata: null }
    const calls = reviewApi(
      { 'POST /owners/owner-2/statements/st-2/mark-sent': ok({ ...ready, status: 'sent' }) },
      ready,
    )
    await openReview()
    expect(node('statement-review-no-email')).not.toBeNull()
    expect(node('statement-review-send')).toBeNull()
    expect(node('statement-review-reasons')).toBeNull()
    await click('statement-review-markSent')
    await vi.waitFor(() => expect(node('statement-review-confirm')).not.toBeNull())
    expect(node('statement-review-confirm')?.textContent).toContain('No email is sent')
    expect(calls.some((c) => c.route.endsWith('/mark-sent'))).toBe(false)
    await click('statement-review-confirm-ok')
    await vi.waitFor(() =>
      expect(calls.some((c) => c.route === 'POST /owners/owner-2/statements/st-2/mark-sent')).toBe(
        true,
      ),
    )
    await vi.waitFor(() =>
      expect(node('statements-outcome')?.textContent).toContain('is recorded as sent'),
    )
  })

  it("names a company owner from the owner record when the statement's name is blank", async () => {
    const calls = reviewApi(
      {
        'GET /owners/owner-2': ok({
          id: 'owner-2',
          owner_type: 'company',
          company_name: 'SCI Les Palmiers',
          first_name: '',
          last_name: '',
          email: 'gestion@scilespalmiers.ci',
        }),
      },
      { ...DETAIL, owner_name: ' ', owner_salutation: undefined },
    )
    await openReview()
    await vi.waitFor(() =>
      expect(node('statement-review-owner')?.textContent).toContain('SCI Les Palmiers'),
    )
    expect(calls.some((c) => c.route === 'GET /owners/owner-2')).toBe(true)
  })

  it('says when the statement cannot be found', async () => {
    signedIn({ 'GET /owners/owner-2/statements/st-2': fail(404, 'owner_statement_not_found') })
    await mountAt(REVIEW)
    await vi.waitFor(() => expect(node('statement-review-error')).not.toBeNull())
    expect(node('statement-review-error')?.textContent).toContain('could not be found')
  })

  it('treats a mangled link as a statement that cannot be found', async () => {
    signedIn({ 'GET /owners/owner-2/statements/st-2': fail(400, 'validation_error') })
    await mountAt(REVIEW)
    await vi.waitFor(() => expect(node('statement-review-error')).not.toBeNull())
    expect(node('statement-review-error')?.textContent).toContain('could not be found')
    expect(node('statement-review-error')?.querySelector('button')).toBeNull()
  })
})

describe('statement review display', () => {
  it('allows refreshing and discarding only before approval', () => {
    const at = (status: string, owner_email = 'a@b.ci') => reviewActions({ status, owner_email })
    expect(at('draft')).toEqual(['openReview', 'refresh', 'pdf', 'discard'])
    expect(at('finalized')).toEqual(['send', 'markSent', 'pdf', 'backToReview'])
    expect(at('finalized', '')).toEqual(['markSent', 'pdf', 'backToReview'])
    expect(at('sent')).toEqual(['amend', 'send', 'pdf'])
    expect(at('discarded')).toEqual([])
  })

  it('adds up the rent received', () => {
    expect(rentLinesTotal(DETAIL as never)).toBe(450000)
    expect(rentLinesTotal({ rental_incomes: null })).toBe(0)
  })
})

/* ---------------- renters ---------------- */

const lease = (over: Record<string, unknown>) => ({
  statement_number: '',
  party_type: 'renter',
  status: 'issued',
  currency: 'XOF',
  has_pdf: false,
  period_start: '2026-03-01T00:00:00Z',
  ...over,
})
const RENTERS = {
  statements: [
    lease({
      id: 'lease-1',
      party_id: 'renter-1',
      party_name: 'Koffi Brou',
      salutation: 'mr',
      party_code: 'LOC-0101',
      amount_due: 0,
    }),
    lease({
      id: 'lease-2',
      party_id: 'renter-2',
      party_name: 'Fatou Camara',
      salutation: 'mrs',
      party_code: 'LOC-0102',
      amount_due: 175000,
    }),
    lease({
      id: 'lease-3',
      party_id: 'renter-3',
      party_name: 'Ébénisterie Kouamé SARL',
      party_code: 'LOC-0103',
      amount_due: 350000,
      period_start: '2025-09-15T00:00:00Z',
    }),
  ],
  total_count: 3,
}
const RENTERS_PAGE = '/en/agency/finance/statements?tab=renter'
async function openRenters(path = RENTERS_PAGE) {
  const mounted = await mountAt(path)
  await vi.waitFor(() => expect(node('renter-statements-row-lease-1')).not.toBeNull())
  await settle()
  return mounted
}
const renterRows = (w: VueWrapper) =>
  w
    .findAll('[data-testid^="renter-statements-row-"]')
    .map((r) => r.attributes('data-testid'))
    .filter((id) => !id?.includes('skeleton'))

describe('Statements: renters', () => {
  it('lists every active lease with what its renter owes, the most first', async () => {
    const calls = signedIn({ 'GET /statements': ok(RENTERS) })
    const { wrapper } = await openRenters()
    expect(calls.find((c) => c.route === 'GET /statements')!.query).toEqual({
      party_type: 'renter',
      limit: '5000',
      offset: '0',
    })
    // The owners' month is not read on this tab.
    expect(calls.some((c) => c.route === 'GET /owners/statements')).toBe(false)
    expect(renterRows(wrapper)).toEqual([
      'renter-statements-row-lease-3',
      'renter-statements-row-lease-2',
      'renter-statements-row-lease-1',
    ])
    expect(node('renter-statements-kpi-owes-value')?.textContent).toContain('2')
    expect(node('renter-statements-kpi-upToDate-value')?.textContent).toContain('1')
    expect(node('renter-statements-kpi-owed-value')?.textContent).toMatch(/525\D?000/)
    expect(node('renter-statements-name-lease-2')?.textContent).toContain('Mrs Fatou Camara')
    expect(node('renter-statements-row-lease-2')?.textContent).toContain('LOC-0102')
    expect(node('renter-statements-status-lease-1')?.textContent).toContain('Up to date')
    expect(node('renter-statements-status-lease-3')?.textContent).toContain('Owes')
    // No month, no generating or sending on this tab.
    expect(node('statements-month')).toBeNull()
    expect(node('statements-generate')).toBeNull()
    const open = node<HTMLAnchorElement>('renter-statements-open-lease-2')!
    expect(open.getAttribute('href')).toBe('/en/agency/renters/renter-2/statement?lease_id=lease-2')
    expect(open.getAttribute('aria-label')).toBe('Open the statement of Mrs Fatou Camara')
  })

  it('narrows to the renters who owe from the card, and finds one by code, accents ignored', async () => {
    signedIn({ 'GET /statements': ok(RENTERS) })
    const { wrapper } = await openRenters()
    await click('renter-statements-kpi-upToDate-filter')
    expect(renterRows(wrapper)).toEqual(['renter-statements-row-lease-1'])
    expect(router.currentRoute.value.query.status).toBe('upToDate')
    await click('renter-statements-kpi-upToDate-filter')
    await type('statements-search', 'ebenisterie')
    await new Promise((r) => setTimeout(r, 250))
    await settle()
    expect(renterRows(wrapper)).toEqual(['renter-statements-row-lease-3'])
  })

  it('switches between owners and renters, each with its own filters', async () => {
    signedIn({ 'GET /statements': ok(RENTERS) })
    const { wrapper } = await open(`${PAGE}&status=none`)
    expect(node('statements-tab-owner')?.getAttribute('data-state')).toBe('active')
    await wrapper.get('[data-testid="statements-tab-renter"]').trigger('mousedown', { button: 0 })
    await vi.waitFor(() => expect(node('renter-statements-row-lease-1')).not.toBeNull())
    expect(router.currentRoute.value.query.tab).toBe('renter')
    expect(router.currentRoute.value.query.status).toBeUndefined()
    // The owners' month stays for when they come back.
    expect(router.currentRoute.value.query.month).toBe(MONTH)
  })

  it('says plainly when the balances cannot be read', async () => {
    signedIn({ 'GET /statements': fail(403, 'forbidden') })
    await mountAt(RENTERS_PAGE)
    await vi.waitFor(() => expect(node('renter-statements-error')).not.toBeNull())
    expect(node('renter-statements-error')?.textContent).toContain(
      'You do not have access to owner statements',
    )
  })
})

describe('renter statements display', () => {
  it('counts a renter in credit as up to date, and names them with their title', () => {
    expect(renterBucketOf({ amount_due: 1 })).toBe('owes')
    expect(renterBucketOf({ amount_due: -5000 })).toBe('upToDate')
    const te = (key: string) => key === 'renters.salutations.mrs'
    const t = (key: string) => (key === 'renters.salutations.mrs' ? 'Mrs' : key)
    expect(renterName(t, te, { party_name: 'Fatou Camara', salutation: 'mrs' })).toBe(
      'Mrs Fatou Camara',
    )
    expect(renterName(t, te, { party_name: 'Fatou Camara', salutation: 'xyz' })).toBe(
      'Fatou Camara',
    )
    expect(renterName(t, te, { party_name: ' ', salutation: 'mrs' })).toBe(
      'statements.renters.unnamed',
    )
  })
})
