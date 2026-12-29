/**
 * DGI receipts (quittances): types, status wording, the picker of the payments a receipt proves and the request
 * bodies. Amounts are minor units; dates are calendar days (YYYY-MM-DD).
 */
import type { DsBadgeTone } from '@/shared/components/ds'

export type ReceiptStatus = 'reading' | 'to_complete' | 'received' | 'verified'
export type VerifiedSource = 'agent' | 'dgi' | ''

export interface ReceiptLine {
  allocation_id?: string | null
  payment_id?: string | null
  dossier_id: string
  owner_id: string
  article_number: string
  amount: number
}

export interface Receipt {
  id: string
  number: string
  receipt_date: string | null
  accounting_post: string
  taxpayer_profile_id?: string | null
  payer_name: string
  payment_mode: string
  payment_reference: string
  amount: number
  currency: string
  file_id?: string | null
  photo_file_id?: string | null
  file_missing: boolean
  status: ReceiptStatus
  verified_by?: string | null
  verified_at?: string | null
  verified_source?: VerifiedSource
  dgi_link?: string
  lookup_error?: string
  lookup_issues: string[]
  notes: string
  line_count: number
  lines_total: number
  gap: number
  lines: ReceiptLine[]
  created_at: string
  updated_at: string
}

/** A payment no receipt proves yet (GET /tax/receipts/candidates). */
export interface ReceiptCandidate {
  kind: 'allocation' | 'payment'
  id: string
  dossier_id: string
  owner_id: string
  owner_name: string
  owner_salutation: string
  asset_label: string
  fiscal_year: number
  instalment_number: number
  accounting_post: string
  article_number: string
  amount: number
  currency: string
  paid_on: string
}

/** A receipt as the screen edits it. */
export interface ReceiptForm {
  number: string
  receipt_date: string
  accounting_post: string
  /** Major units as typed. */
  amountText: string
  currency: string
  payment_mode: string
  payment_reference: string
  payer_name: string
  taxpayer_profile_id: string
  notes: string
}

export function emptyReceiptForm(currency = ''): ReceiptForm {
  return { number: '', receipt_date: '', accounting_post: '', amountText: '', currency, payment_mode: '', payment_reference: '', payer_name: '', taxpayer_profile_id: '', notes: '' }
}

export function candidateKey(c: Pick<ReceiptCandidate, 'kind' | 'id'>): string {
  return `${c.kind}:${c.id}`
}

export function lineKey(l: Pick<ReceiptLine, 'allocation_id' | 'payment_id'>): string {
  return l.allocation_id ? `allocation:${l.allocation_id}` : `payment:${l.payment_id ?? ''}`
}

/** Go sends null for an empty list: the receipt always has its lists. */
export function normalizeReceipt(r: Receipt): Receipt {
  return { ...r, lookup_issues: r.lookup_issues ?? [], lines: r.lines ?? [], receipt_date: r.receipt_date ? r.receipt_date.slice(0, 10) : null }
}

// ── status ─────────────────────────────────────────────────────────────

/** Badge of a receipt: its tone and the translation key under tax.receipts.status. */
export function statusBadge(r: Pick<Receipt, 'status' | 'verified_source'>): { tone: DsBadgeTone; key: string } {
  switch (r.status) {
    case 'reading':
      return { tone: 'info', key: 'reading' }
    case 'to_complete':
      return { tone: 'warning', key: 'to_complete' }
    case 'received':
      return { tone: 'neutral', key: 'received' }
    case 'verified':
      return { tone: 'success', key: r.verified_source === 'dgi' ? 'verified_dgi' : 'verified' }
    default:
      return { tone: 'neutral', key: 'received' }
  }
}

/** A receipt is edited until it is verified. */
export function isEditable(r: Pick<Receipt, 'status'> | null): boolean {
  return !r || r.status !== 'verified'
}

/** A receipt is verified from a file, with at least one payment and not while the DGI lookup is reading it. */
export function verifyBlock(r: Pick<Receipt, 'status' | 'file_id' | 'lines'>): 'file' | 'payments' | 'reading' | '' {
  if (r.status === 'reading') return 'reading'
  if (!r.file_id) return 'file'
  if ((r.lines ?? []).length === 0) return 'payments'
  return ''
}

// ── lookup issues ──────────────────────────────────────────────────────

const ISSUES_WITH_ARTICLE = ['row_unmatched', 'amount_mismatch', 'post_mismatch', 'currency_mismatch'] as const
const KNOWN_ISSUES = [
  ...ISSUES_WITH_ARTICLE,
  'unreachable',
  'unreadable',
  'ncc_mismatch',
  'ncc_missing',
  'ncc_unchecked',
  'taxpayer_unknown',
  'duplicate_number',
  'number_mismatch',
  'not_pdf',
  'too_large',
  'redirect_refused'
] as const

/** The translation key (under tax.receipts.issues) and parameters of a lookup issue; unknown codes get a generic sentence. */
export function lookupIssue(code: string): { key: string; params: { article: string } } {
  const [name, ...rest] = code.split(':')
  const article = rest.join(':')
  if ((KNOWN_ISSUES as readonly string[]).includes(name)) {
    const withArticle = (ISSUES_WITH_ARTICLE as readonly string[]).includes(name)
    return { key: withArticle && !article ? `${name}_any` : name, params: { article } }
  }
  return { key: 'other', params: { article: '' } }
}

export const RECEIPT_ERROR_CODES = [
  'tax.receipt.not_found',
  'tax.receipt.duplicate',
  'tax.receipt.payment_already_proven',
  'tax.receipt.payment_not_found',
  'tax.receipt.other_post',
  'tax.receipt.verified',
  'tax.receipt.file_required',
  'tax.receipt.payments_required',
  'tax.receipt.number_required',
  'tax.receipt.date_required',
  'tax.receipt.invalid_line',
  'tax.receipt.taxpayer_not_found',
  'tax.receipt.link_number_mismatch',
  'tax.owner_portal.owner_not_resolved'
] as const

// ── picker of the payments ─────────────────────────────────────────────

const DAY_MS = 86_400_000

function dayNumber(day: string): number {
  return Math.floor(new Date(`${day.slice(0, 10)}T00:00:00Z`).getTime() / DAY_MS)
}

function dayString(n: number): string {
  return new Date(n * DAY_MS).toISOString().slice(0, 10)
}

/** The days a payment may be paid on to be offered: within `days` of the receipt date. Empty without a date. */
export function paidWindow(receiptDate: string, days: number): { from: string; to: string } | null {
  if (!receiptDate || Number.isNaN(dayNumber(receiptDate))) return null
  const n = dayNumber(receiptDate)
  return { from: dayString(n - days), to: dayString(n + days) }
}

/** The candidates in display order: the tax file the screen was opened from first, then newest paid first. */
export function orderCandidates(list: ReceiptCandidate[], dossierId = ''): ReceiptCandidate[] {
  return [...list].sort((a, b) => {
    const here = Number(b.dossier_id === dossierId && !!dossierId) - Number(a.dossier_id === dossierId && !!dossierId)
    if (here !== 0) return here
    return b.paid_on.localeCompare(a.paid_on) || a.id.localeCompare(b.id)
  })
}

/** Normalises an article number typed or printed: spaces and case do not matter. */
export function normalizeArticle(s: string): string {
  return s.replace(/\s+/g, '').toUpperCase()
}

/** The candidates whose notice article number is the one typed (nothing for an empty one). */
export function candidatesForArticle(list: ReceiptCandidate[], typed: string): ReceiptCandidate[] {
  const a = normalizeArticle(typed)
  if (!a) return []
  return list.filter((c) => c.article_number && normalizeArticle(c.article_number) === a)
}

/** Ticks what the article number typed matches, keeping what is already ticked. */
export function tickByArticle(list: ReceiptCandidate[], ticked: ReadonlySet<string>, typed: string): Set<string> {
  const next = new Set(ticked)
  for (const c of candidatesForArticle(list, typed)) next.add(candidateKey(c))
  return next
}

/** The receipt's payments: each ticked candidate (or kept line) with its amount, which defaults to the payment's. */
export function paymentsBody(
  ticked: ReadonlySet<string>,
  candidates: ReceiptCandidate[],
  kept: ReceiptLine[],
  amounts: Record<string, number>
): { allocation_id?: string; payment_id?: string; amount: number; article_number?: string }[] {
  const out: { allocation_id?: string; payment_id?: string; amount: number; article_number?: string }[] = []
  const seen = new Set<string>()
  for (const c of candidates) {
    const key = candidateKey(c)
    if (!ticked.has(key)) continue
    seen.add(key)
    const body = c.kind === 'allocation' ? { allocation_id: c.id } : { payment_id: c.id }
    out.push({ ...body, amount: amounts[key] ?? c.amount, article_number: c.article_number || undefined })
  }
  // A line the receipt already has is not a candidate any more (a receipt holds it): it stays unless unticked.
  for (const l of kept) {
    const key = lineKey(l)
    if (seen.has(key) || !ticked.has(key)) continue
    const body = l.allocation_id ? { allocation_id: l.allocation_id } : { payment_id: l.payment_id ?? undefined }
    out.push({ ...body, amount: amounts[key] ?? l.amount, article_number: l.article_number || undefined })
  }
  return out
}

export function sumAmounts(lines: { amount: number }[]): number {
  return lines.reduce((s, l) => s + l.amount, 0)
}

// ── request bodies ─────────────────────────────────────────────────────

export function receiptFormFrom(r: Receipt): ReceiptForm {
  return {
    number: r.number,
    receipt_date: r.receipt_date ?? '',
    accounting_post: r.accounting_post,
    amountText: '',
    currency: r.currency,
    payment_mode: r.payment_mode,
    payment_reference: r.payment_reference,
    payer_name: r.payer_name,
    taxpayer_profile_id: r.taxpayer_profile_id ?? '',
    notes: r.notes
  }
}

/** Fields of the form as the API takes them; `amount` in minor units. */
export function receiptFields(f: ReceiptForm, amount: number) {
  return {
    number: f.number.trim(),
    receipt_date: f.receipt_date,
    accounting_post: f.accounting_post.trim(),
    amount,
    currency: f.currency || undefined,
    payment_mode: f.payment_mode.trim(),
    payment_reference: f.payment_reference.trim(),
    payer_name: f.payer_name.trim(),
    notes: f.notes.trim()
  }
}

/** Query of the receipt page opened for payments: the post, the tax file and what is ticked. */
export interface ReceiptPrefill {
  post?: string
  dossier?: string
  allocations?: string[]
  payments?: string[]
}

export function prefillQuery(p: ReceiptPrefill): Record<string, string> {
  const q: Record<string, string> = {}
  if (p.post) q.post = p.post
  if (p.dossier) q.dossier = p.dossier
  if (p.allocations?.length) q.allocations = p.allocations.join(',')
  if (p.payments?.length) q.payments = p.payments.join(',')
  return q
}

function listParam(v: unknown): string[] {
  const s = Array.isArray(v) ? v[0] : v
  return typeof s === 'string' && s ? s.split(',').filter(Boolean) : []
}

export function readPrefill(query: Record<string, unknown>): ReceiptPrefill & { allocations: string[]; payments: string[] } {
  const one = (v: unknown) => (typeof (Array.isArray(v) ? v[0] : v) === 'string' ? ((Array.isArray(v) ? v[0] : v) as string) : '')
  return { post: one(query.post), dossier: one(query.dossier), allocations: listParam(query.allocations), payments: listParam(query.payments) }
}

/** Keys of the candidates the prefill ticks. */
export function prefillKeys(p: { allocations: string[]; payments: string[] }): Set<string> {
  return new Set([...p.allocations.map((id) => `allocation:${id}`), ...p.payments.map((id) => `payment:${id}`)])
}
