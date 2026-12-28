import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import {
  balanceOf,
  canCancel,
  canMarkPaid,
  canSend,
  externalIdOf,
  invoiceStatusVariant,
  paidOf,
  showsTax,
} from '../features/invoices/display'
import {
  markPaidSchema,
  sendSchema,
  toMarkPaidPayload,
  toSendPayload,
} from '../features/invoices/schema'
import type { Invoice, RentNotice } from '../features/invoices/types'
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

const PAGE = '/en/agency/finance/invoices'
const DETAIL = '/en/agency/finance/invoices/inv-1'

const invoice = (over: Partial<Invoice>): Invoice => ({
  id: 'inv-x',
  invoice_number: 'INV-X',
  client_id: 'renter-x',
  client_name: 'Someone',
  title: 'Loyer',
  status: 'sent',
  currency: 'XOF',
  subtotal_amount: 0,
  tax_amount: 0,
  total_amount: 0,
  tax_rate: 0,
  items: [],
  issue_date: '2026-12-01T00:00:00Z',
  due_date: '2026-12-05T00:00:00Z',
  ...over,
})

const SEYDOU = invoice({
  id: 'inv-1',
  invoice_number: 'INV-R-PCXGM-2026-0012',
  client_id: 'renter-seydou',
  client_name: 'Seydou Ouattara',
  client_salutation: 'mr',
  client_email: 'seydou.ouattara@example.com',
  title: 'Loyer décembre 2026 — Bel Air RDC-1',
  status: 'partial',
  subtotal_amount: 190000,
  total_amount: 190000,
  paid_amount: 100000,
  outstanding_amount: 90000,
  show_tax_line: false,
  issue_date: '2026-12-01T00:00:00Z',
  due_date: '2026-12-05T00:00:00Z',
  sent_date: '2026-12-01T09:00:00Z',
  notes: 'Merci de régler avant le 5.',
  terms: 'Paiement à réception.',
  metadata: { legacy_ref: 'OLD-4471' },
  items: [
    {
      id: 'line-1',
      description: 'Loyer décembre 2026',
      quantity: 1,
      unit_price: 180000,
      total_price: 180000,
      tax_rate: 0,
      tax_amount: 0,
    },
    {
      id: 'line-2',
      description: 'Charges décembre 2026',
      quantity: 1,
      unit_price: 10000,
      total_price: 10000,
      tax_rate: 0,
      tax_amount: 0,
    },
  ],
  allocations: [
    {
      id: 'alloc-1',
      payment_id: 'pay-1',
      amount: 100000,
      currency: 'XOF',
      applied_at: '2026-12-10T10:00:00Z',
      method: 'cash',
      receipt_ref: 'REC-2026-0091',
    },
  ],
})
const AICHA = invoice({
  id: 'inv-2',
  invoice_number: 'INV-R-GPDR7-2026-0010',
  client_id: 'renter-aicha',
  client_name: 'Aïcha Bamba',
  client_salutation: 'mrs',
  status: 'paid',
  total_amount: 1312500,
})
const CANCELLED = invoice({
  id: 'inv-3',
  invoice_number: 'INV-C65F6E-2026-0009',
  client_name: 'Jean-Marc Kouadio',
  status: 'cancelled',
  total_amount: 150000,
})

const NOTICE: RentNotice = {
  id: 'notice-1',
  statement_number: 'AE-2026-0012',
  lease_id: 'lease-1',
  client_id: 'renter-seydou',
  period_start: '2026-12-01',
  period_end: '2026-12-31',
  current_charge: 190000,
  arrears_total: 0,
  total_due: 190000,
  currency: 'XOF',
  invoice_id: 'inv-1',
  document_id: 'doc-1',
  has_pdf: true,
  can_send: true,
  recipient_email: 'seydou.ouattara@example.com',
}

const pageOf = (items: Invoice[], over: Record<string, unknown> = {}) => ({
  items,
  total: items.length,
  page: 1,
  page_size: 20,
  total_pages: items.length ? 1 : 0,
  ...over,
})

function signedIn(
  extra: Parameters<typeof mockApi>[0] = {},
  permissions = ['*:*'],
  culture = 'notice_first',
) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  const role = {
    name: 'Agency Administrator',
    slug: 'agency_admin',
    ui_profile: 'agency_dashboard',
    permissions: permissions.map((slug) => ({ slug })),
  }
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role: role })),
    'GET /settings/renter-document-culture': ok({
      renter_document_culture: culture,
      source: 'country',
    }),
    'GET /invoices': (_b, _i, query) =>
      ok(
        query?.q === 'nobody'
          ? pageOf([])
          : query?.status === 'paid'
            ? pageOf([AICHA])
            : pageOf([SEYDOU, AICHA, CANCELLED]),
      ),
    'GET /invoices/inv-1': ok(SEYDOU),
    'GET /invoices/inv-2': ok(AICHA),
    'GET /invoices/inv-3': ok(CANCELLED),
    'GET /rent-notices': (_b, _i, query) =>
      ok({ items: query?.invoice_id === 'inv-1' ? [NOTICE] : [], total: 1, page: 1 }),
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
  const input = node<HTMLInputElement>(id)
  if (!input) throw new Error(`No ${id}`)
  input.value = value
  input.dispatchEvent(new Event('input'))
  await settle()
}
async function openList(path = PAGE) {
  const mounted = await mountAt(path)
  await vi.waitFor(() => expect(node('invoices-row-inv-1')).not.toBeNull())
  await settle()
  return mounted
}
async function openDetail(path = DETAIL, ready = 'invoice-number') {
  const mounted = await mountAt(path)
  await vi.waitFor(() => expect(node(ready)).not.toBeNull())
  await settle()
  return mounted
}
const lists = (calls: ReturnType<typeof mockApi>) =>
  calls.filter((c) => c.route === 'GET /invoices')
const lastList = (calls: ReturnType<typeof mockApi>) => {
  const all = lists(calls)
  return all[all.length - 1]!
}
const patches = (calls: ReturnType<typeof mockApi>, route: string) =>
  calls.filter((c) => c.route === route).map((c) => c.body)

describe('Invoices: list', () => {
  it('lists the invoices with the renter, the dates, the total and the status', async () => {
    const calls = signedIn()
    await openList()
    expect(lastList(calls).query).toEqual({ page: '1', page_size: '20' })
    expect(text('invoices-row-inv-1')).toContain('INV-R-PCXGM-2026-0012')
    expect(text('invoices-client-inv-1')).toBe('Mr Seydou Ouattara')
    expect(text('invoices-row-inv-1')).toContain('seydou.ouattara@example.com')
    expect(text('invoices-row-inv-1')).toContain('Dec 5, 2026')
    expect(text('invoices-total-inv-2')).toMatch(/1\D?312\D?500/)
    expect(text('invoices-status-inv-1')).toBe('Partly paid')
    expect(text('invoices-status-inv-3')).toBe('Cancelled')
    // A rent-notice agency sees the page under that name, as the old app.
    expect(text('invoices-title')).toBe('Rent notices')
  })

  it('names the page Invoices where the agency issues invoices', async () => {
    signedIn({}, ['*:*'], 'invoice_first')
    await openList()
    await vi.waitFor(() => expect(text('invoices-title')).toBe('Invoices'))
  })

  it('reads the status and the days from the address and sends them', async () => {
    const calls = signedIn()
    await mountAt(`${PAGE}?status=paid&from=2026-12-01&to=2026-12-31`)
    await vi.waitFor(() => expect(node('invoices-row-inv-2')).not.toBeNull())
    expect(lastList(calls).query).toMatchObject({
      status: 'paid',
      from_date: '2026-12-01',
      to_date: '2026-12-31',
    })
    expect(node('invoices-row-inv-1')).toBeNull()
  })

  it('does not ask for a start after the end, and says why', async () => {
    const calls = signedIn()
    await mountAt(`${PAGE}?from=2026-12-20&to=2026-12-01`)
    await vi.waitFor(() => expect(node('invoices-bad-range')).not.toBeNull())
    expect(lists(calls)).toHaveLength(0)
  })

  it('searches, and clears a search that finds nothing', async () => {
    const calls = signedIn()
    await openList()
    await type('invoices-search', 'nobody')
    await vi.waitFor(() => expect(lastList(calls).query.q).toBe('nobody'))
    expect(router.currentRoute.value.query.q).toBe('nobody')
    await vi.waitFor(() =>
      expect(text('invoices-empty')).toContain('No invoice matches these filters.'),
    )
    await click('invoices-clear')
    await vi.waitFor(() => expect(node('invoices-row-inv-1')).not.toBeNull())
    expect(router.currentRoute.value.query.q).toBeUndefined()
  })

  it('says when there is no invoice at all', async () => {
    signedIn({ 'GET /invoices': ok(pageOf([])) })
    await mountAt(PAGE)
    await vi.waitFor(() => expect(text('invoices-empty')).toContain('No invoices yet'))
    expect(node('invoices-clear')).toBeNull()
  })

  it('says when the list fails, and tries again', async () => {
    let fails = true
    signedIn({
      'GET /invoices': () => (fails ? fail(500, 'internal_error') : ok(pageOf([SEYDOU]))),
    })
    await mountAt(PAGE)
    await vi.waitFor(() => expect(node('invoices-error')).not.toBeNull())
    fails = false
    node('invoices-error')!.querySelector('button')!.click()
    await vi.waitFor(() => expect(node('invoices-row-inv-1')).not.toBeNull())
  })

  it('goes back to the last page when the link asks for one past the end', async () => {
    const calls = signedIn({
      'GET /invoices': (_b, _i, query) =>
        ok(
          query?.page === '9'
            ? pageOf([], { total: 3, page: 9, total_pages: 1 })
            : pageOf([SEYDOU, AICHA, CANCELLED]),
        ),
    })
    await openList(`${PAGE}?page=9`)
    expect(router.currentRoute.value.query.page).toBeUndefined()
    expect(lastList(calls).query.page).toBe('1')
  })

  it('opens an invoice from its row', async () => {
    signedIn()
    await openList()
    await click('invoices-row-inv-1')
    await vi.waitFor(() =>
      expect(router.currentRoute.value.fullPath).toBe('/en/agency/finance/invoices/inv-1'),
    )
    await vi.waitFor(() => expect(text('invoice-number')).toBe('INV-R-PCXGM-2026-0012'))
  })

  it('hides Invoices from a user without financial:read', async () => {
    signedIn({}, ['financial:view'])
    await mountAt(PAGE)
    await vi.waitFor(() => expect(router.currentRoute.value.path).not.toBe(PAGE))
  })
})

describe('Invoices: one invoice', () => {
  it('shows who it is for, its lines, the payments and what is still due', async () => {
    signedIn()
    await openDetail()
    expect(text('invoice-status')).toBe('Partly paid')
    expect(text('invoice-fact-client')).toContain('Mr Seydou Ouattara')
    expect(text('invoice-fact-email')).toContain('seydou.ouattara@example.com')
    expect(text('invoice-fact-due')).toContain('Dec 5, 2026')
    expect(text('invoice-fact-external')).toContain('OLD-4471')
    expect(node('invoice-fact-paid')).toBeNull() // not paid in full yet
    expect(text('invoice-line-0')).toContain('Loyer décembre 2026')
    expect(text('invoice-line-1')).toMatch(/10\D?000/)
    // No tax column where invoices carry no tax.
    expect(text('invoice-lines')).not.toContain('Tax rate')
    expect(text('invoice-total')).toMatch(/190\D?000/)
    expect(text('invoice-payment-alloc-1')).toContain('Cash')
    expect(text('invoice-payment-alloc-1')).toContain('REC-2026-0091')
    expect(text('invoice-paid')).toMatch(/100\D?000/)
    expect(text('invoice-balance')).toMatch(/90\D?000/)
    expect(text('invoice-notes')).toContain('Merci de régler avant le 5.')
    expect(text('rent-notice-number')).toBe('AE-2026-0012 · December 2026')
    expect(node('invoice-back')?.getAttribute('href')).toBe('/en/agency/finance/invoices')
  })

  it('says when the invoice cannot be found, also for a mangled link', async () => {
    signedIn({ 'GET /invoices/inv-1': fail(404, 'not_found') })
    await openDetail(DETAIL, 'invoice-error')
    expect(text('invoice-error')).toContain('This invoice could not be found.')
    expect(node('invoice-error')?.querySelector('button')).toBeNull()

    signedIn({ 'GET /invoices/inv-1': fail(400, 'validation_error') })
    await openDetail(DETAIL, 'invoice-error')
    expect(text('invoice-error')).toContain('This invoice could not be found.')
  })

  it('sends a draft by email to the renter, or to another address', async () => {
    const calls = signedIn({
      'GET /invoices/inv-1': ok({ ...SEYDOU, status: 'draft' }),
      'PATCH /invoices/inv-1': ok({ ...SEYDOU, status: 'sent' }),
    })
    await openDetail()
    await click('invoice-send')
    await vi.waitFor(() => expect(node('invoice-send-dialog')).not.toBeNull())
    expect(node<HTMLInputElement>('invoice-send-recipient')?.value).toBe(
      'seydou.ouattara@example.com',
    )
    await type('invoice-send-recipient', 'not-an-email')
    await click('invoice-send-submit')
    await vi.waitFor(() =>
      expect(text('invoice-send-dialog')).toContain('Enter a valid email address.'),
    )
    expect(patches(calls, 'PATCH /invoices/inv-1')).toHaveLength(0)

    await type('invoice-send-recipient', 'comptabilite.ouattara@example.com')
    await type('invoice-send-message', 'Voici votre facture de décembre.')
    await click('invoice-send-submit')
    await vi.waitFor(() =>
      expect(patches(calls, 'PATCH /invoices/inv-1')).toEqual([
        {
          action: 'send',
          recipient_email: 'comptabilite.ouattara@example.com',
          message: 'Voici votre facture de décembre.',
        },
      ]),
    )
    await vi.waitFor(() =>
      expect(text('invoice-outcome')).toContain(
        'Invoice sent to comptabilite.ouattara@example.com.',
      ),
    )
    expect(node('invoice-outcome')?.closest('[data-sonner-toaster]')).not.toBeNull()
    await vi.waitFor(() => expect(node('invoice-send-dialog')).toBeNull())
  })

  it('marks it paid by hand with the method and the reference', async () => {
    const calls = signedIn({ 'PATCH /invoices/inv-1': ok({ ...SEYDOU, status: 'paid' }) })
    await openDetail()
    await click('invoice-mark-paid')
    await vi.waitFor(() => expect(node('invoice-mark-paid-dialog')).not.toBeNull())
    expect(text('invoice-mark-paid-dialog')).toMatch(/90\D?000/)
    node('invoice-mark-paid-method')!.dispatchEvent(
      new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }),
    )
    await settle()
    const cash = [...document.querySelectorAll<HTMLElement>('[role="option"]')].find(
      (o) => o.textContent?.trim() === 'Cash',
    )
    cash?.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await settle()
    await type('invoice-mark-paid-reference', 'ESP-OUATTARA-DEC26')
    await click('invoice-mark-paid-submit')
    await vi.waitFor(() =>
      expect(patches(calls, 'PATCH /invoices/inv-1')).toEqual([
        { action: 'mark-paid', payment_method: 'cash', payment_reference: 'ESP-OUATTARA-DEC26' },
      ]),
    )
    await vi.waitFor(() =>
      expect(text('invoice-outcome')).toContain('Invoice INV-R-PCXGM-2026-0012 marked as paid.'),
    )
  })

  it('keeps the dialog open when marking paid is refused', async () => {
    signedIn({ 'PATCH /invoices/inv-1': fail(400, 'already_paid') })
    await openDetail()
    await click('invoice-mark-paid')
    await click('invoice-mark-paid-submit')
    await vi.waitFor(() =>
      expect(text('invoice-outcome')).toContain('The invoice could not be marked as paid.'),
    )
    expect(node('invoice-mark-paid-dialog')).not.toBeNull()
  })

  it('cancels it once confirmed, and not when kept', async () => {
    const calls = signedIn({ 'PATCH /invoices/inv-1': ok({ ...SEYDOU, status: 'cancelled' }) })
    await openDetail()
    await click('invoice-cancel')
    await vi.waitFor(() => expect(node('invoice-cancel-dialog')).not.toBeNull())
    const keep = [...node('invoice-cancel-dialog')!.querySelectorAll('button')].find(
      (b) => b.textContent?.trim() === 'Keep it',
    )!
    keep.click()
    await settle()
    expect(patches(calls, 'PATCH /invoices/inv-1')).toHaveLength(0)

    await click('invoice-cancel')
    await click('invoice-cancel-confirm')
    await vi.waitFor(() =>
      expect(patches(calls, 'PATCH /invoices/inv-1')).toEqual([{ action: 'cancel' }]),
    )
    await vi.waitFor(() =>
      expect(text('invoice-outcome')).toContain('Invoice INV-R-PCXGM-2026-0012 cancelled.'),
    )
  })

  it('offers only what the status allows', async () => {
    signedIn()
    await openDetail()
    // Only a draft is sent: the backend refuses the others.
    expect(node('invoice-send')).toBeNull()
    expect(node('invoice-mark-paid')).not.toBeNull()

    await openDetail('/en/agency/finance/invoices/inv-2')
    expect(node('invoice-send')).toBeNull()
    expect(node('invoice-mark-paid')).toBeNull()
    expect(node('invoice-cancel')).toBeNull()
    // No notice for this one: the card is not shown.
    expect(node('rent-notice-card')).toBeNull()

    await openDetail('/en/agency/finance/invoices/inv-3')
    expect(node('invoice-send')).toBeNull()
    expect(node('invoice-preview')).not.toBeNull()
  })

  it('shows a reader no action', async () => {
    signedIn({}, ['financial:view', 'financial:read'])
    await openDetail()
    await vi.waitFor(() => expect(node('rent-notice-card')).not.toBeNull())
    expect(node('invoice-send')).toBeNull()
    expect(node('invoice-mark-paid')).toBeNull()
    expect(node('invoice-cancel')).toBeNull()
    expect(node('rent-notice-send')).toBeNull()
    expect(node('rent-notice-regenerate')).toBeNull()
    expect(node('rent-notice-open')).not.toBeNull()
  })

  it('previews it in a frame where nothing can run', async () => {
    const calls = signedIn({ 'GET /invoices/inv-1/preview': [200, { html: true }] })
    await openDetail()
    await click('invoice-preview')
    await vi.waitFor(() => expect(node('invoice-preview-frame')).not.toBeNull())
    expect(calls.some((c) => c.route === 'GET /invoices/inv-1/preview')).toBe(true)
    expect(node('invoice-preview-frame')?.getAttribute('sandbox')).toBe('')
  })
})

describe('Invoices: rent notice', () => {
  it('tells the renter once confirmed', async () => {
    const calls = signedIn({ 'PATCH /rent-notices/notice-1': ok(NOTICE) })
    await openDetail()
    await vi.waitFor(() => expect(node('rent-notice-card')).not.toBeNull())
    await click('rent-notice-send')
    await vi.waitFor(() =>
      expect(text('rent-notice-confirm')).toContain('seydou.ouattara@example.com'),
    )
    await click('rent-notice-confirm-yes')
    await vi.waitFor(() =>
      expect(patches(calls, 'PATCH /rent-notices/notice-1')).toEqual([{ action: 'send' }]),
    )
    await vi.waitFor(() =>
      expect(text('notice-outcome')).toContain(
        'The renter was told by email (seydou.ouattara@example.com).',
      ),
    )
  })

  it('renders it again and lists each version', async () => {
    const calls = signedIn({
      'PATCH /rent-notices/notice-1': ok(NOTICE),
      'GET /documents/doc-1/revisions': ok({
        revisions: [
          {
            revision: 2,
            status: 'ready',
            reason: 'regenerate',
            created_at: '2026-12-26T10:00:00Z',
            updated_at: '2026-12-26T10:00:05Z',
          },
          {
            revision: 1,
            status: 'ready',
            reason: 'first_issue',
            created_at: '2026-12-01T08:00:00Z',
            updated_at: '2026-12-01T08:00:04Z',
          },
        ],
      }),
    })
    await openDetail()
    await vi.waitFor(() => expect(node('rent-notice-card')).not.toBeNull())
    await click('rent-notice-regenerate')
    await click('rent-notice-confirm-yes')
    await vi.waitFor(() =>
      expect(patches(calls, 'PATCH /rent-notices/notice-1')).toEqual([{ action: 'regenerate' }]),
    )
    await vi.waitFor(() =>
      expect(text('notice-outcome')).toContain('The rent notice was rendered again.'),
    )

    await click('rent-notice-history-toggle')
    await vi.waitFor(() => expect(text('rent-notice-history')).toContain('Version 2'))
    expect(text('rent-notice-history')).toContain('Current')
    expect(text('rent-notice-history')).toContain('First issue')
  })

  it('cannot be sent to a renter with no email', async () => {
    signedIn({
      'GET /rent-notices': ok({ items: [{ ...NOTICE, can_send: false, recipient_email: '' }] }),
    })
    await openDetail()
    await vi.waitFor(() => expect(node('rent-notice-card')).not.toBeNull())
    expect(node<HTMLButtonElement>('rent-notice-send')?.disabled).toBe(true)
    expect(text('rent-notice-no-email')).toContain('The renter has no email address')
  })

  it('asks for its first PDF when it has none, then shows it', async () => {
    const calls = signedIn({
      'GET /rent-notices': ok({ items: [{ ...NOTICE, has_pdf: false, document_id: null }] }),
      'PATCH /rent-notices/notice-1': ok({ ...NOTICE, has_pdf: true }),
    })
    // The PDF itself: a real PDF answer, which the JSON mock cannot give.
    const json = globalThis.fetch
    vi.stubGlobal('fetch', (input: RequestInfo | URL, init?: RequestInit) =>
      String(input).includes('/rent-notices/notice-1/document/content')
        ? Promise.resolve(
            new Response('%PDF-1.4', {
              status: 200,
              headers: { 'Content-Type': 'application/pdf' },
            }),
          )
        : json(input, init),
    )
    vi.stubGlobal(
      'URL',
      Object.assign(URL, { createObjectURL: () => 'blob:pdf', revokeObjectURL: () => {} }),
    )
    await openDetail()
    await vi.waitFor(() => expect(node('rent-notice-card')).not.toBeNull())
    expect(text('rent-notice-card')).toContain('Its PDF is prepared when you open it.')
    await click('rent-notice-open')
    await vi.waitFor(() => expect(node('notice-pdf-frame')).not.toBeNull())
    expect(patches(calls, 'PATCH /rent-notices/notice-1')).toEqual([{ action: 'generate' }])
    expect(node('notice-pdf-frame')?.getAttribute('src')).toBe('blob:pdf')
  })
})

describe('Invoices: in French', () => {
  it('speaks French', async () => {
    setBrowserLanguages(['fr-FR'])
    signedIn()
    await mountAt('/fr/agency/finance/invoices')
    await vi.waitFor(() => expect(node('invoices-row-inv-1')).not.toBeNull())
    expect(text('invoices-title')).toBe("Avis d'échéance")
    expect(text('invoices-status-inv-1')).toBe('Payée en partie')
    expect(text('invoices-table')).toContain('Échéance')
  })
})

describe('Invoices: rules', () => {
  it('colours the statuses as the old badge', () => {
    expect(invoiceStatusVariant('paid')).toBe('success')
    expect(invoiceStatusVariant('partial')).toBe('warning')
    expect(invoiceStatusVariant('overdue')).toBe('destructive')
    expect(invoiceStatusVariant('sent')).toBe('info')
    expect(invoiceStatusVariant('draft')).toBe('muted')
  })

  it('offers each action only where it makes sense', () => {
    expect(canSend('draft')).toBe(true)
    expect(canSend('sent')).toBe(false)
    expect(canSend('paid')).toBe(false)
    expect(canSend('cancelled')).toBe(false)
    expect(canMarkPaid('partial')).toBe(true)
    expect(canMarkPaid('refunded')).toBe(false)
    expect(canCancel('paid')).toBe(false)
    expect(canCancel('overdue')).toBe(true)
  })

  it('reads what was paid and what is due, stored figures first', () => {
    expect(paidOf(SEYDOU)).toBe(100000)
    expect(balanceOf(SEYDOU)).toBe(90000)
    const older = { ...SEYDOU, paid_amount: undefined, outstanding_amount: undefined }
    expect(paidOf(older)).toBe(100000)
    expect(balanceOf(older)).toBe(90000)
    expect(balanceOf({ ...SEYDOU, outstanding_amount: -5 })).toBe(0)
    // The backend keeps what was due on a cancelled invoice; nothing is due.
    expect(balanceOf({ ...SEYDOU, status: 'cancelled' })).toBe(0)
    expect(showsTax(SEYDOU)).toBe(false)
    expect(showsTax({ ...SEYDOU, show_tax_line: undefined, tax_amount: 1800 })).toBe(true)
    expect(externalIdOf(SEYDOU)).toBe('OLD-4471')
  })

  it('checks the forms and builds what is sent', () => {
    expect(sendSchema.safeParse({ recipient: '', message: '' }).success).toBe(false)
    expect(toSendPayload(sendSchema.parse({ recipient: ' a@example.com ', message: ' ' }))).toEqual(
      { recipient_email: 'a@example.com' },
    )
    expect(
      toMarkPaidPayload(markPaidSchema.parse({ method: 'mobile_money', reference: '' })),
    ).toEqual({ payment_method: 'mobile_money' })
    expect(markPaidSchema.safeParse({ method: 'bitcoin', reference: '' }).success).toBe(false)
  })
})
