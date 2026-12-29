/**
 * Shared rules of the tax overview, tax files and register screens (property tax redesign, screens on the design
 * system). Everything is read from the register rows, so the three screens agree: the notice status of a tax file,
 * the year's coverage, grouping by taxpayer or accounting post, the payment status, the work list and what is
 * coming up. Amounts are minor units.
 */
import type { CampaignCategory, Declaration } from '@/services/propertyDeclarationApi'
import type { MissingTaxFile } from './taxFiles'
import type { RegisterRow } from './taxRegister'

/** missing: no notice; to_complete: recorded by its total, lines to enter; imported: imported, not yet checked. */
export type NoticeStatus = 'missing' | 'to_complete' | 'imported' | 'confirmed'

export function noticeStatus(r: Pick<RegisterRow, 'documents'>): NoticeStatus {
  if (r.documents.notice === 'missing') return 'missing'
  if (r.documents.notice === 'to_complete') return 'to_complete'
  return r.documents.notice_imported ? 'imported' : 'confirmed'
}

/** A notice counts as verified once its amounts are known: confirmed, or imported from the agency's records. */
export const isVerified = (s: NoticeStatus) => s === 'confirmed' || s === 'imported'

export const NOTICE_TONE: Record<NoticeStatus, 'neutral' | 'warning' | 'info' | 'success'> = {
  missing: 'neutral',
  to_complete: 'warning',
  imported: 'info',
  confirmed: 'success'
}

export interface Coverage {
  taxpayers: number
  eligible: number
  files: number
  verified: number
  toComplete: number
  missing: number
  noFile: number
  /** Files with a notice but no accounting post. */
  noPost: number
  /** files + noFile: the base of the coverage share, so a property without a file lowers it. */
  base: number
  /** Verified share of the base, in percent with one decimal. */
  percent: number
}

export function coverageOf(rows: RegisterRow[], eligible: number | undefined, missingFiles: MissingTaxFile[] | undefined): Coverage {
  const c = { taxpayers: new Set(rows.map((r) => r.owner.id)).size, files: rows.length, verified: 0, toComplete: 0, missing: 0, noPost: 0 }
  for (const r of rows) {
    const s = noticeStatus(r)
    if (isVerified(s)) c.verified++
    else if (s === 'to_complete') c.toComplete++
    else c.missing++
    if (s !== 'missing' && !r.accounting_post) c.noPost++
  }
  const noFile = missingFiles?.length ?? 0
  const base = c.files + noFile
  return {
    ...c,
    noFile,
    eligible: eligible ?? base,
    base,
    percent: base === 0 ? 0 : Math.round((c.verified / base) * 1000) / 10
  }
}

/** Where a tax file stands on payment; amounts and statuses are shown apart. */
export type PaymentStatus = 'overdue' | 'upcoming' | 'paid' | 'not_started' | 'incomplete'

export const PAYMENT_TONE: Record<PaymentStatus, 'danger' | 'info' | 'success' | 'neutral' | 'warning'> = {
  overdue: 'danger',
  upcoming: 'info',
  paid: 'success',
  not_started: 'neutral',
  incomplete: 'warning'
}

export function paymentStatus(r: RegisterRow): PaymentStatus {
  if (r.overdue_amount > 0) return 'overdue'
  if (noticeStatus(r) === 'missing' || r.obligations === 0) return 'not_started'
  return r.remaining > 0 ? 'upcoming' : 'paid'
}

export type GroupBy = 'taxpayer' | 'post' | 'none'

export interface RowGroup {
  key: string
  /** The taxpayer (by taxpayer) or the post code; '' is "no post yet". */
  label: string
  salutation?: string
  ownerId?: string
  taxpayerType?: string
  rows: RegisterRow[]
  verified: number
  assessed: number
  paid: number
  remaining: number
  overdue: number
  /** Overdue if any file is; incomplete when a notice is not verified (never shown as paid); else from the sums. */
  payment: PaymentStatus
}

const paidOf = (r: RegisterRow) => r.paid.total + r.paid.credits_withholding + r.paid.credits_relief

/** Groups rows by taxpayer (stable owner id, never the name) or accounting post, in the rows' order. */
export function groupRows(rows: RegisterRow[], by: Exclude<GroupBy, 'none'>): RowGroup[] {
  const groups = new Map<string, RowGroup>()
  for (const r of rows) {
    const key = by === 'taxpayer' ? r.owner.id : r.accounting_post || ''
    let g = groups.get(key)
    if (!g) {
      g = {
        key,
        label: by === 'taxpayer' ? r.owner.name : r.accounting_post || '',
        salutation: by === 'taxpayer' ? r.owner.salutation : undefined,
        ownerId: by === 'taxpayer' ? r.owner.id : undefined,
        taxpayerType: by === 'taxpayer' ? r.taxpayer_type : undefined,
        rows: [], verified: 0, assessed: 0, paid: 0, remaining: 0, overdue: 0, payment: 'not_started'
      }
      groups.set(key, g)
    }
    g.rows.push(r)
    if (isVerified(noticeStatus(r))) g.verified++
    g.assessed += r.assessed
    g.paid += paidOf(r)
    g.remaining += r.remaining
    g.overdue += r.overdue_amount
  }
  for (const g of groups.values()) {
    if (g.overdue > 0) g.payment = 'overdue'
    else if (g.verified < g.rows.length) g.payment = g.verified === 0 && g.assessed === 0 ? 'not_started' : 'incomplete'
    else g.payment = g.remaining > 0 ? 'upcoming' : 'paid'
  }
  return [...groups.values()]
}

const PAYMENT_ORDER: Record<PaymentStatus, number> = { overdue: 0, upcoming: 1, incomplete: 2, paid: 3, not_started: 4 }

/** The register's order: overdue (largest first), then by next due date, paid, then unknown assessments. */
export function byDueDate(rows: RegisterRow[]): RegisterRow[] {
  return [...rows].sort((a, b) => {
    const pa = PAYMENT_ORDER[paymentStatus(a)]
    const pb = PAYMENT_ORDER[paymentStatus(b)]
    if (pa !== pb) return pa - pb
    if (pa === 0 && a.overdue_amount !== b.overdue_amount) return b.overdue_amount - a.overdue_amount
    const da = a.next_due_date ?? '9999'
    const db = b.next_due_date ?? '9999'
    if (da !== db) return da.localeCompare(db)
    return a.dossier_id.localeCompare(b.dossier_id)
  })
}

/** What files without a notice are expected to cost: the estimate given to the owner, else last year's amount. */
export function notConfirmed(rows: RegisterRow[]): { amount: number; files: number } {
  let amount = 0
  let files = 0
  for (const r of rows) {
    if (noticeStatus(r) !== 'missing') continue
    const v = r.estimated ?? r.previous_assessed
    if (v != null && v > 0) {
      amount += v
      files++
    }
  }
  return { amount, files }
}

export type WorkKind = 'overdue_instalment' | 'no_file' | 'no_notice' | 'lines_to_complete' | 'no_post' | 'declaration'

export interface WorkItem {
  id: string
  kind: WorkKind
  priority: 'high' | 'normal'
  ownerName: string
  salutation?: string
  scope: string
  dossierId?: string
  declarationId?: string
  /** The declaration's status, for its label. */
  declarationStatus?: string
  date?: string
}

/** The overview's work list: what needs doing on the files and declarations, high priority first. */
export function workItems(rows: RegisterRow[], missingFiles: MissingTaxFile[], declarations: Declaration[]): WorkItem[] {
  const out: WorkItem[] = []
  for (const r of rows) {
    const base = { ownerName: r.owner.name, salutation: r.owner.salutation, scope: r.asset_label, dossierId: r.dossier_id }
    if (r.overdue_amount > 0) out.push({ ...base, id: `overdue-${r.dossier_id}`, kind: 'overdue_instalment', priority: 'high' })
    const s = noticeStatus(r)
    if (s === 'missing') out.push({ ...base, id: `notice-${r.dossier_id}`, kind: 'no_notice', priority: 'normal' })
    if (s === 'to_complete') out.push({ ...base, id: `lines-${r.dossier_id}`, kind: 'lines_to_complete', priority: 'normal' })
    if (s !== 'missing' && !r.accounting_post) out.push({ ...base, id: `post-${r.dossier_id}`, kind: 'no_post', priority: 'normal' })
  }
  for (const m of missingFiles) {
    out.push({ id: `file-${m.property_id}-${m.owner.owner_id}`, kind: 'no_file', priority: 'normal', ownerName: m.owner.name, salutation: m.owner.salutation, scope: m.property_name })
  }
  for (const d of declarations) {
    const late = d.deadline_state !== 'on_track'
    if (!late && d.status !== 'declaration_required') continue
    out.push({
      id: `decl-${d.id}`, kind: 'declaration', priority: d.deadline_state === 'legally_overdue' ? 'high' : 'normal',
      ownerName: d.owner.name, salutation: d.owner.salutation, scope: d.asset_label, dossierId: d.dossier_id,
      declarationId: d.id, declarationStatus: d.status, date: d.statutory_due_date
    })
  }
  return out.sort((a, b) => (a.priority === b.priority ? 0 : a.priority === 'high' ? -1 : 1))
}

export interface ComingUp {
  date: string
  kind: 'instalments' | 'declarations'
  count: number
  category?: string
}

/**
 * The next deadlines: instalment due dates (from the files, how many fall due that day) and the declaration
 * deadlines of the country rules (how many files they concern). Only dates from today on, soonest first.
 */
export function comingUp(rows: RegisterRow[], campaigns: CampaignCategory[], today: string, limit = 4): ComingUp[] {
  const byDate = new Map<string, number>()
  for (const r of rows) {
    const d = r.next_due_date?.slice(0, 10)
    if (d && d >= today && r.next_due_amount > 0) byDate.set(d, (byDate.get(d) ?? 0) + 1)
  }
  const out: ComingUp[] = [...byDate].map(([date, count]) => ({ date, kind: 'instalments', count }))
  for (const c of campaigns) {
    const d = c.statutory_due_date?.slice(0, 10)
    if (d && d >= today && c.tax_files > 0) out.push({ date: d, kind: 'declarations', count: c.tax_files, category: c.code })
  }
  return out.sort((a, b) => a.date.localeCompare(b.date)).slice(0, limit)
}

/** Client-side paging of a list (groups or rows). */
export function pageOf<T>(items: T[], page: number, size: number): { items: T[]; from: number; to: number; pages: number } {
  const pages = Math.max(1, Math.ceil(items.length / size))
  const p = Math.min(Math.max(1, page), pages)
  const start = (p - 1) * size
  const slice = items.slice(start, start + size)
  return { items: slice, from: items.length === 0 ? 0 : start + 1, to: start + slice.length, pages }
}
