import { describe, it, expect } from 'vitest'
import {
  candidateKey,
  candidatesForArticle,
  isEditable,
  lineKey,
  lookupIssue,
  normalizeReceipt,
  orderCandidates,
  paidWindow,
  paymentsBody,
  prefillKeys,
  prefillQuery,
  readPrefill,
  receiptFields,
  emptyReceiptForm,
  statusBadge,
  sumAmounts,
  tickByArticle,
  verifyBlock,
  type Receipt,
  type ReceiptCandidate
} from '../taxReceipts'
import { receiptErrorMessage } from '../taxReceiptErrors'

function cand(over: Partial<ReceiptCandidate>): ReceiptCandidate {
  return {
    kind: 'allocation', id: 'a1', dossier_id: 'd1', owner_id: 'o1', owner_name: 'Adjo', owner_salutation: '', asset_label: 'Villa', fiscal_year: 2026,
    instalment_number: 1, accounting_post: '908', article_number: '20260000000001', amount: 100000, currency: 'XOF', paid_on: '2026-03-02', ...over
  }
}

describe('statusBadge', () => {
  it('maps each status to a tone and a label key, the DGI check apart', () => {
    expect(statusBadge({ status: 'reading' })).toEqual({ tone: 'info', key: 'reading' })
    expect(statusBadge({ status: 'to_complete' })).toEqual({ tone: 'warning', key: 'to_complete' })
    expect(statusBadge({ status: 'received' })).toEqual({ tone: 'neutral', key: 'received' })
    expect(statusBadge({ status: 'verified', verified_source: 'agent' })).toEqual({ tone: 'success', key: 'verified' })
    expect(statusBadge({ status: 'verified', verified_source: 'dgi' })).toEqual({ tone: 'success', key: 'verified_dgi' })
  })
  it('lets a receipt be edited until it is verified', () => {
    expect(isEditable(null)).toBe(true)
    expect(isEditable({ status: 'received' })).toBe(true)
    expect(isEditable({ status: 'verified' })).toBe(false)
  })
})

describe('lookupIssue', () => {
  it('keeps the article number of a row issue and never returns a raw code as text', () => {
    expect(lookupIssue('amount_mismatch:2026-123')).toEqual({ key: 'amount_mismatch', params: { article: '2026-123' } })
    expect(lookupIssue('row_unmatched:A:B')).toEqual({ key: 'row_unmatched', params: { article: 'A:B' } })
  })
  it('has a sentence for a row issue without an article and for each plain code', () => {
    expect(lookupIssue('post_mismatch').key).toBe('post_mismatch_any')
    for (const c of ['unreachable', 'unreadable', 'ncc_mismatch', 'ncc_missing', 'ncc_unchecked', 'taxpayer_unknown', 'duplicate_number', 'number_mismatch', 'not_pdf', 'too_large', 'redirect_refused']) {
      expect(lookupIssue(c).key).toBe(c)
    }
  })
  it('falls back to a generic sentence for an unknown code', () => {
    expect(lookupIssue('something_new:9').key).toBe('other')
  })
})

describe('verifyBlock', () => {
  it('needs the file and a payment, and waits while the receipt is read', () => {
    expect(verifyBlock({ status: 'reading', file_id: 'f', lines: [{} as never] })).toBe('reading')
    expect(verifyBlock({ status: 'received', file_id: null, lines: [{} as never] })).toBe('file')
    expect(verifyBlock({ status: 'received', file_id: 'f', lines: [] })).toBe('payments')
    expect(verifyBlock({ status: 'received', file_id: 'f', lines: [{} as never] })).toBe('')
  })
})

describe('candidates', () => {
  it('asks for the payments paid within the days around the receipt date', () => {
    expect(paidWindow('2026-03-15', 30)).toEqual({ from: '2026-02-13', to: '2026-04-14' })
    expect(paidWindow('', 30)).toBeNull()
  })

  it('puts the tax file the screen was opened from first, then the newest paid', () => {
    const list = [cand({ id: 'x', dossier_id: 'd2', paid_on: '2026-03-09' }), cand({ id: 'y', dossier_id: 'd1', paid_on: '2026-01-01' }), cand({ id: 'z', dossier_id: 'd2', paid_on: '2026-03-20' })]
    expect(orderCandidates(list, 'd1').map((c) => c.id)).toEqual(['y', 'z', 'x'])
    expect(orderCandidates(list).map((c) => c.id)).toEqual(['z', 'x', 'y'])
  })

  it('matches an article number typed whatever its spaces and case, and nothing for an empty one', () => {
    const list = [cand({ id: 'a', article_number: 'ab 12' }), cand({ id: 'b', article_number: 'XY9' }), cand({ id: 'c', article_number: '' })]
    expect(candidatesForArticle(list, ' AB12 ').map((c) => c.id)).toEqual(['a'])
    expect(candidatesForArticle(list, '')).toEqual([])
  })

  it('ticks the payment of the article typed and keeps what is already ticked', () => {
    const list = [cand({ id: 'a', article_number: 'A1' }), cand({ id: 'p', kind: 'payment', article_number: 'B2' })]
    const first = tickByArticle(list, new Set(), 'A1')
    expect([...first]).toEqual(['allocation:a'])
    const both = tickByArticle(list, first, 'b2')
    expect([...both].sort()).toEqual(['allocation:a', 'payment:p'])
    expect([...tickByArticle(list, both, 'nope')].sort()).toEqual(['allocation:a', 'payment:p'])
  })
})

describe('paymentsBody', () => {
  const list = [cand({ id: 'a', amount: 100000 }), cand({ id: 'p', kind: 'payment', amount: 40000, article_number: '' })]

  it('sends each ticked payment with its own amount unless one was typed', () => {
    const body = paymentsBody(new Set([candidateKey(list[0]), candidateKey(list[1])]), list, [], { 'payment:p': 35000 })
    expect(body).toEqual([
      { allocation_id: 'a', amount: 100000, article_number: '20260000000001' },
      { payment_id: 'p', amount: 35000, article_number: undefined }
    ])
    expect(sumAmounts(body)).toBe(135000)
  })

  it('keeps a line the receipt already has while it is ticked, and drops it when unticked', () => {
    const kept = [{ allocation_id: 'k', dossier_id: 'd', owner_id: 'o', article_number: 'K1', amount: 5000 }]
    expect(paymentsBody(new Set([lineKey(kept[0])]), [], kept, {})).toEqual([{ allocation_id: 'k', amount: 5000, article_number: 'K1' }])
    expect(paymentsBody(new Set(), [], kept, {})).toEqual([])
  })
})

describe('prefill', () => {
  it('round-trips the post, the tax file and the payments through the query', () => {
    const q = prefillQuery({ post: '908', dossier: 'd1', allocations: ['a1', 'a2'], payments: ['p1'] })
    expect(q).toEqual({ post: '908', dossier: 'd1', allocations: 'a1,a2', payments: 'p1' })
    const back = readPrefill(q)
    expect(back.allocations).toEqual(['a1', 'a2'])
    expect([...prefillKeys(back)].sort()).toEqual(['allocation:a1', 'allocation:a2', 'payment:p1'])
  })
  it('leaves out what is empty', () => {
    expect(prefillQuery({ post: '', allocations: [] })).toEqual({})
  })
})

describe('receipt data', () => {
  it('turns Go null lists into empty ones and keeps the calendar day of the date', () => {
    const r = normalizeReceipt({ id: 'r', lookup_issues: null, lines: null, receipt_date: '2026-03-15T00:00:00Z' } as unknown as Receipt)
    expect(r.lookup_issues).toEqual([])
    expect(r.lines).toEqual([])
    expect(r.receipt_date).toBe('2026-03-15')
  })
  it('builds the fields with the amount in minor units and trimmed text', () => {
    const f = { ...emptyReceiptForm('XOF'), number: ' Q-1 ', receipt_date: '2026-03-15', accounting_post: ' 908 ' }
    expect(receiptFields(f, 150000)).toMatchObject({ number: 'Q-1', receipt_date: '2026-03-15', accounting_post: '908', amount: 150000, currency: 'XOF' })
  })
})

describe('receiptErrorMessage', () => {
  const t = (k: string) => `T(${k})`
  const known = new Set(['tax.receipts.errors.tax_receipt_duplicate', 'tax.receipts.errors.tax_owner_portal_owner_not_resolved'])
  const te = (k: string) => known.has(k)
  it('gives a sentence for a known code and the generic one otherwise, never the code', () => {
    expect(receiptErrorMessage({ code: 'tax.receipt.duplicate' }, t, te)).toBe('T(tax.receipts.errors.tax_receipt_duplicate)')
    expect(receiptErrorMessage({ code: 'tax.owner_portal.owner_not_resolved' }, t, te)).toBe('T(tax.receipts.errors.tax_owner_portal_owner_not_resolved)')
    expect(receiptErrorMessage({ code: 'tax.receipt.whatever' }, t, te)).toBe('T(tax.files.errors.generic)')
    expect(receiptErrorMessage(new Error('boom'), t, te)).toBe('T(tax.files.errors.generic)')
  })
})
