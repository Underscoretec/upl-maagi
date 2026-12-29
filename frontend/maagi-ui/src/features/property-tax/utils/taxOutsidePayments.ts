/**
 * Payments of a tax file made outside the Payment Center (by the owner, from a DGI account statement, paid
 * to date), merged with the Payment Center's own, and the bodies of the actions that record them.
 * Amounts are minor units.
 */
import type { TaxPaymentAllocation } from '@/services/taxPaymentApi'
import type { Instalment } from './taxFiles'

export type OutsideSource = 'owner_direct' | 'dgi_statement' | 'migration' | 'expense'
export type OutsideStatus = 'completed' | 'in_progress' | 'cancelled'
export type OutsideReceiptStatus = 'missing' | 'received' | 'verified' | 'statement' | ''

export interface OutsidePayment {
  id: string
  payment_id?: string | null
  source: OutsideSource
  status: OutsideStatus
  instalment_id?: string | null
  instalment_number?: number
  due_date?: string | null
  fiscal_year: number
  amount: number
  currency: string
  payment_date: string
  accounting_post?: string
  receipt_number?: string
  /** The receipt that proves the payment. */
  receipt_id?: string | null
  receipt_status?: OutsideReceiptStatus
  statement_id?: string | null
  counts_as_paid: boolean
  cancellable: boolean
  replaced_amount: number
  created_at: string
}

export type PaymentSource = 'payment_center' | OutsideSource
export type PaymentState = 'planned' | 'paid' | 'in_progress' | 'released' | 'cancelled'

/** One line of the Payments section, whatever its source. */
export interface PaymentLine {
  key: string
  /** When the row was written; orders payments of the same date. */
  createdAt: string
  source: PaymentSource
  state: PaymentState
  date: string
  instalmentNumber?: number
  fiscalYear: number
  amount: number
  currency: string
  fromReserve?: number
  /** Translation key suffix under receiptStatus; empty for no receipt cell. */
  receipt: 'missing' | 'received' | 'verified' | 'statement' | 'toConfirm' | ''
  receiptNumber?: string
  /** The receipt that proves the payment. */
  receiptId?: string
  statementId?: string
  paymentId?: string
  /** The Payment Center allocation (payment_center) or the payment row (owner_direct) a receipt is recorded for. */
  recordId: string
  /** The accounting post of the payment; empty when not known. */
  post: string
  cancellable: boolean
  replacedAmount: number
  /** Counts in what is paid: false for planned, released, in progress and cancelled ones. */
  counts: boolean
}

function centerLine(p: TaxPaymentAllocation): PaymentLine {
  const state: PaymentState = p.status === 'sent' ? 'paid' : p.status
  return {
    key: `pc-${p.id}`,
    createdAt: p.created_at,
    source: 'payment_center',
    state,
    date: p.sent_at || p.created_at,
    instalmentNumber: p.instalment_number,
    fiscalYear: p.fiscal_year,
    amount: p.amount,
    currency: p.currency,
    fromReserve: p.from_reserve,
    receipt: p.status === 'sent' ? p.receipt_status : '',
    receiptNumber: p.receipt_number || undefined,
    receiptId: p.receipt_id || undefined,
    recordId: p.id,
    post: p.accounting_post || '',
    cancellable: false,
    replacedAmount: 0,
    counts: p.status === 'sent'
  }
}

function outsideReceipt(p: OutsidePayment): PaymentLine['receipt'] {
  if (p.status !== 'completed') return ''
  if (p.source === 'migration') return 'toConfirm'
  if (p.receipt_status === 'missing' || p.receipt_status === 'received' || p.receipt_status === 'verified' || p.receipt_status === 'statement') {
    return p.receipt_status
  }
  return ''
}

function outsideLine(p: OutsidePayment): PaymentLine {
  const state: PaymentState = p.status === 'completed' ? 'paid' : p.status
  return {
    key: `out-${p.id}`,
    createdAt: p.created_at,
    source: p.source,
    state,
    date: p.payment_date || p.created_at,
    instalmentNumber: p.instalment_number || undefined,
    fiscalYear: p.fiscal_year,
    amount: p.amount,
    currency: p.currency,
    receipt: outsideReceipt(p),
    receiptNumber: p.receipt_number || undefined,
    receiptId: p.receipt_id || undefined,
    recordId: p.id,
    post: p.accounting_post || '',
    statementId: p.statement_id || undefined,
    paymentId: p.payment_id || undefined,
    cancellable: p.cancellable,
    replacedAmount: p.replaced_amount || 0,
    counts: p.counts_as_paid
  }
}

/** Payment Center payments and outside payments together, newest first (written last first within a date). A payment of several instalments keeps its rows together. */
export function mergePayments(center: TaxPaymentAllocation[] | null | undefined, outside: OutsidePayment[] | null | undefined): PaymentLine[] {
  const lines = [...(center ?? []).map(centerLine), ...(outside ?? []).map(outsideLine)]
  return lines.sort((a, b) => {
    const d = new Date(b.date).getTime() - new Date(a.date).getTime()
    if (d !== 0) return d
    const c = new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime()
    if (c !== 0) return c
    return (a.paymentId ?? a.key).localeCompare(b.paymentId ?? b.key)
  })
}

/** Whether this row carries the cancel action: the first of its payment (a payment by the owner can span several rows). */
export function showsCancel(lines: PaymentLine[], index: number): boolean {
  const l = lines[index]
  if (!l?.cancellable || !l.paymentId) return false
  return lines.findIndex((x) => x.paymentId === l.paymentId) === index
}

/** What the payments count as paid, and what is in progress (shown apart, not counted). */
export function paymentTotals(lines: PaymentLine[]): { counted: number; inProgress: number } {
  return {
    counted: lines.filter((l) => l.counts).reduce((s, l) => s + l.amount, 0),
    inProgress: lines.filter((l) => l.state === 'in_progress').reduce((s, l) => s + l.amount, 0)
  }
}

export interface AllocationInput {
  installment_id: string
  amount: number
}

/** Instalments a payment can still pay: not paid, cancelled or waived, with something outstanding. */
export function payableInstalments(list: Instalment[] | null | undefined): Instalment[] {
  return (list ?? [])
    .filter((i) => i.status !== 'cancelled' && i.status !== 'waived' && i.outstanding.amount > 0)
    .sort((a, b) => new Date(a.due_date).getTime() - new Date(b.due_date).getTime() || a.number - b.number)
}

/** An instalment a payment by the owner can pay: this tax file's, or another file's of the same taxpayer. */
export interface OwnerPaymentInstalment extends Instalment {
  fiscal_year: number
  /** On the tax file the payment is entered on. */
  here: boolean
}

/**
 * The instalments a payment by the owner can pay: this tax file's first by due date, then the taxpayer's other
 * tax files by fiscal year and due date. Another file's instalment counts what it still owes less what open
 * Payment Center drafts hold.
 */
export function ownerPaymentInstalments(
  fileId: string,
  fileYear: number,
  fileInstalments: Instalment[] | null | undefined,
  ownerRows: (Instalment & { fiscal_year: number })[] | null | undefined
): OwnerPaymentInstalment[] {
  const here = payableInstalments(fileInstalments).map((i) => ({ ...i, fiscal_year: fileYear, here: true }))
  const elsewhere = (ownerRows ?? [])
    .filter((r) => r.dossier_id !== fileId)
    .map((r) => ({ ...r, outstanding: r.payable ?? r.outstanding, here: false }))
    .filter((r) => r.status !== 'cancelled' && r.status !== 'waived' && r.outstanding.amount > 0)
    .sort((a, b) => a.fiscal_year - b.fiscal_year || new Date(a.due_date).getTime() - new Date(b.due_date).getTime() || a.number - b.number)
  return [...here, ...elsewhere]
}

/** The amount spread over the instalments by due date, each up to what it still has outstanding. Returns minor units per instalment id. */
export function suggestAllocations(instalments: Instalment[], amount: number): Record<string, number> {
  const out: Record<string, number> = {}
  let left = Math.max(0, amount)
  for (const i of payableInstalments(instalments)) {
    const part = Math.min(left, i.outstanding.amount)
    if (part > 0) out[i.id] = part
    left -= part
  }
  return out
}

export interface OwnerPaymentForm {
  date: string
  /** Minor units. */
  amount: number
  accounting_post: string
  receipt_number: string
  notes: string
  /** Per instalment id, minor units; null when the server spreads the payment by due date. */
  allocations: Record<string, number> | null
}

export function ownerPaymentValid(f: OwnerPaymentForm, instalments: Instalment[]): boolean {
  if (!f.date || !(f.amount > 0)) return false
  if (f.allocations === null) return true
  const outstanding = new Map(instalments.map((i) => [i.id, i.outstanding.amount]))
  const entries = Object.entries(f.allocations).filter(([, v]) => v > 0)
  if (entries.length === 0) return false
  if (entries.some(([id, v]) => v > (outstanding.get(id) ?? 0))) return false
  return entries.reduce((s, [, v]) => s + v, 0) === f.amount
}

export function ownerPaymentBody(f: OwnerPaymentForm) {
  const allocations =
    f.allocations === null
      ? undefined
      : Object.entries(f.allocations)
          .filter(([, v]) => v > 0)
          .map(([installment_id, amount]) => ({ installment_id, amount }))
  return {
    action: 'record_owner_payment' as const,
    date: `${f.date}T00:00:00Z`,
    amount: f.amount,
    accounting_post: f.accounting_post.trim() || undefined,
    receipt_number: f.receipt_number.trim() || undefined,
    notes: f.notes.trim() || undefined,
    allocations
  }
}

export function paidToDateBody(date: string, amount: number) {
  return { action: 'record_paid_to_date' as const, date: `${date}T00:00:00Z`, amount }
}

export function cancelPaymentBody(paymentId: string) {
  return { action: 'cancel_payment' as const, payment_id: paymentId }
}

export interface RecordedPayment {
  payment_id?: string
  source: string
  amount: number
  currency: string
  receipt_status?: string
  applied: { installment_id: string; instalment_number: number; fiscal_year: number; amount: number }[] | null
  replaced_opening_payment: number
  held?: number
}

/** Whether the payment can be given a receipt: it counts as paid, comes from the Payment Center or the owner, and has none. */
export function canRecordReceipt(l: PaymentLine): boolean {
  return l.state === 'paid' && l.receipt === 'missing' && (l.source === 'payment_center' || l.source === 'owner_direct')
}

/**
 * What "Record a receipt" on a payment opens the receipt page with: the payment ticked (all the rows of a payment
 * by the owner that have no receipt), its post and the tax file.
 */
export function receiptPrefillFor(lines: PaymentLine[], line: PaymentLine, fileId: string, filePost: string) {
  const same = line.paymentId ? lines.filter((x) => x.paymentId === line.paymentId && canRecordReceipt(x)) : [line]
  const rows = same.length ? same : [line]
  return {
    post: line.post || filePost || undefined,
    dossier: fileId,
    allocations: rows.filter((x) => x.source === 'payment_center').map((x) => x.recordId),
    payments: rows.filter((x) => x.source === 'owner_direct').map((x) => x.recordId)
  }
}
