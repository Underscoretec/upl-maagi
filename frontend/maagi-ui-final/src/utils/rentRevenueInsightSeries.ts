import type { RentPayment } from '@/services/rentalPaymentApi'

/** One bucket per calendar due date (YYYY-MM-DD). */
export interface RevenueInsightDay {
  date: string
  billed: number
  paid: number
  outstanding: number
  refunds: number
}

function dueDateKey(dueDate: string): string {
  if (!dueDate) return ''
  return dueDate.length >= 10 ? dueDate.slice(0, 10) : dueDate
}

/**
 * Group rent payments by due_date and sum metrics aligned with Rent Payments KPIs:
 * - billed: Σ amount_due (all rows)
 * - paid: Σ amount_paid where status is paid or partial
 * - outstanding: Σ max(0, amount_due + late_fee − amount_paid) for pending, partial, overdue
 * - refunds: Σ amount_due where status is refunded
 */
export function buildRevenueInsightSeries(payments: RentPayment[]): RevenueInsightDay[] {
  const buckets = new Map<string, { billed: number; paid: number; outstanding: number; refunds: number }>()

  for (const p of payments) {
    const key = dueDateKey(p.due_date || '')
    if (!key) continue
    if (!buckets.has(key)) {
      buckets.set(key, { billed: 0, paid: 0, outstanding: 0, refunds: 0 })
    }
    const b = buckets.get(key)!
    b.billed += p.amount_due?.amount ?? 0
    if (p.status === 'paid' || p.status === 'partial') {
      b.paid += p.amount_paid?.amount ?? 0
    }
    if (p.status === 'pending' || p.status === 'partial' || p.status === 'overdue') {
      const billable = (p.amount_due?.amount ?? 0) + (p.late_fee_amount?.amount ?? 0)
      const paidAmt = p.amount_paid?.amount ?? 0
      b.outstanding += Math.max(0, billable - paidAmt)
    }
    if (p.status === 'refunded') {
      b.refunds += p.amount_due?.amount ?? 0
    }
  }

  return [...buckets.entries()]
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([date, v]) => ({ date, ...v }))
}

export function revenueInsightHasNonZero(points: RevenueInsightDay[]): boolean {
  return points.some((d) => d.billed > 0 || d.paid > 0 || d.outstanding > 0 || d.refunds > 0)
}
