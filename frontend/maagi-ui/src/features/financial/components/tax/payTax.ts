/**
 * Pure logic of the Pay tax dialog: grouping the payable instalments by accounting post,
 * the default ticks, the per-owner reserve check and the payloads.
 * All amounts are minor units.
 */
import type { PayableInstalment } from '@/services/taxPaymentApi'
import type { TaxAllocationInput } from '@/services/taxPaymentApi'

/**
 * Product defaults, as decided by the product owner (PC1, PC2, PC5, PC6); change them here, nowhere else.
 */
export const PAY_TAX_DEFAULTS = {
  /** An instalment due within this many days is ticked by default (with overdue and past-year ones). */
  dueWindowDays: 30,
  /**
   * Order by due date only, past fiscal years included: arrears can be deferred by agreement with the
   * tax office, so they do not jump ahead; they stay ticked and the agency can untick them.
   */
  arrearsFirst: false,
  /** The reserve amount of a row starts as the whole remaining amount. */
  prefillFullRemaining: true,
  /** One payment (disbursement) per accounting post. */
  oneDisbursementPerPost: true,
  /** The agency may advance an owner's shortfall, whatever the plan's shortfall rule (PC1, P0.4c). */
  offerAdvance: true,
} as const

export interface PayTaxRow {
  instalment: PayableInstalment
  ticked: boolean
  /** What the row pays: from the owner's reserve, the rest advanced by the agency when the owner is advanced. */
  amount: number
}

export interface PayTaxGroup {
  /** The accounting post code; empty for the authority itself. */
  post: string
  rows: PayTaxRow[]
}

export interface OwnerReserveSummary {
  ownerId: string
  /** Reserve available less what other open drafts already plan. */
  available: number
  /** What the ticked rows pay for the owner. */
  planned: number
  shortfall: number
}

/** Compares two instalments by due date (past fiscal years first only when arrearsFirst is set). */
export function compareInstalments(a: PayableInstalment, b: PayableInstalment, arrearsFirst: boolean = PAY_TAX_DEFAULTS.arrearsFirst): number {
  if (arrearsFirst && a.fiscal_year !== b.fiscal_year) return a.fiscal_year - b.fiscal_year
  const d = new Date(a.due_date).getTime() - new Date(b.due_date).getTime()
  if (d !== 0) return d
  return a.number - b.number
}

/** A past fiscal year's instalment, or an overdue one. */
export function isArrears(i: PayableInstalment, currentYear: number): boolean {
  return i.fiscal_year < currentYear
}

/** Ticked by default: overdue, of a past year, or due within the window. */
export function isTickedByDefault(i: PayableInstalment, now: Date, currentYear: number = now.getFullYear()): boolean {
  if (i.status === 'overdue' || isArrears(i, currentYear)) return true
  const due = new Date(i.due_date).getTime()
  return due <= now.getTime() + PAY_TAX_DEFAULTS.dueWindowDays * 86_400_000
}

/** The owner's reserve that is free to plan: available less open drafts. */
export function freeReserve(i: PayableInstalment): number {
  return Math.max(0, (i.reserve_available?.amount ?? 0) - (i.reserve_committed?.amount ?? 0))
}

/** Rows grouped by accounting post (first appearance after sorting decides the group order), by due date. */
export function buildGroups(instalments: PayableInstalment[], now: Date = new Date()): PayTaxGroup[] {
  const sorted = [...instalments].filter(i => (i.payable?.amount ?? 0) > 0).sort((a, b) => compareInstalments(a, b))
  const groups = new Map<string, PayTaxGroup>()
  for (const i of sorted) {
    const post = i.accounting_post ?? ''
    let g = groups.get(post)
    if (!g) {
      g = { post, rows: [] }
      groups.set(post, g)
    }
    // An asset behind on its instalments pays its catch-up (P0.4g): the amount the server shared over its rows,
    // oldest due first; a row it does not reach is left unticked.
    const catchUp = i.catch_up?.amount
    g.rows.push({
      instalment: i,
      ticked: catchUp !== undefined ? catchUp > 0 : isTickedByDefault(i, now),
      amount: catchUp !== undefined ? Math.min(catchUp, i.payable.amount) : PAY_TAX_DEFAULTS.prefillFullRemaining ? i.payable.amount : 0,
    })
  }
  return [...groups.values()]
}

/** Per owner: free reserve, what the ticked rows plan from it, and the shortfall. */
export function ownerSummaries(groups: PayTaxGroup[]): Map<string, OwnerReserveSummary> {
  const out = new Map<string, OwnerReserveSummary>()
  for (const g of groups) {
    for (const r of g.rows) {
      const id = r.instalment.taxpayer.owner_id
      let s = out.get(id)
      if (!s) {
        s = { ownerId: id, available: freeReserve(r.instalment), planned: 0, shortfall: 0 }
        out.set(id, s)
      }
      if (r.ticked) s.planned += r.amount
    }
  }
  for (const s of out.values()) s.shortfall = Math.max(0, s.planned - s.available)
  return out
}

/** Caps each ticked row (in list order) to what is left of its owner's free reserve. */
export function capToReserve(groups: PayTaxGroup[]): void {
  const left = new Map<string, number>()
  for (const g of groups) {
    for (const r of g.rows) {
      if (!r.ticked) continue
      const id = r.instalment.taxpayer.owner_id
      if (!left.has(id)) left.set(id, freeReserve(r.instalment))
      const remaining = left.get(id) ?? 0
      r.amount = Math.min(r.amount, remaining)
      left.set(id, remaining - r.amount)
    }
  }
}

/** A ticked row's amount is valid when it is above 0 and no more than what the instalment still owes. */
export function rowValid(r: PayTaxRow): boolean {
  return Number.isInteger(r.amount) && r.amount > 0 && r.amount <= r.instalment.payable.amount
}

export function groupTotal(g: PayTaxGroup): number {
  return g.rows.filter(r => r.ticked).reduce((sum, r) => sum + r.amount, 0)
}

/**
 * Whether the dialog can be submitted: something ticked, every ticked amount valid, and no owner over the reserve
 * unless the agency advances that owner's shortfall.
 */
export function canSubmit(groups: PayTaxGroup[], advanced: ReadonlySet<string> = new Set()): boolean {
  const ticked = groups.flatMap(g => g.rows.filter(r => r.ticked))
  if (ticked.length === 0) return false
  if (!ticked.every(rowValid)) return false
  for (const s of ownerSummaries(groups).values()) if (s.shortfall > 0 && !(PAY_TAX_DEFAULTS.offerAdvance && advanced.has(s.ownerId))) return false
  return true
}

export interface PayTaxPayload {
  post: string
  currency: string
  /** Sum of the allocations. */
  amount: number
  allocations: TaxAllocationInput[]
}

/**
 * One payload per group with ticked rows. Each row draws on its owner's free reserve in list order; for an advanced
 * owner, what the reserve does not cover is the advance part.
 */
export function buildPayloads(groups: PayTaxGroup[], advanced: ReadonlySet<string> = new Set()): PayTaxPayload[] {
  const out: PayTaxPayload[] = []
  const left = new Map<string, number>()
  for (const g of groups) {
    const ticked = g.rows.filter(r => r.ticked)
    if (ticked.length === 0) continue
    const allocations = ticked.map(r => {
      const id = r.instalment.taxpayer.owner_id
      if (!left.has(id)) left.set(id, freeReserve(r.instalment))
      const fromReserve = advanced.has(id) ? Math.min(r.amount, left.get(id) ?? 0) : r.amount
      left.set(id, (left.get(id) ?? 0) - fromReserve)
      return { obligation_id: r.instalment.id, from_reserve: fromReserve, advance: r.amount - fromReserve }
    })
    out.push({
      post: g.post,
      currency: ticked[0].instalment.payable.currency || ticked[0].instalment.amount.currency,
      amount: allocations.reduce((s, a) => s + a.from_reserve + a.advance, 0),
      allocations,
    })
  }
  return out
}
