import type { RentPayment } from '@/services/rentalPaymentApi'

export interface InsightOverview {
  totalBilled: number
  totalPaid: number
  outstanding: number
  refunds: number
  collectionRate: number
}

/** Overview KPIs aligned with Rent Payments semantics (~30d window). */
export function computeInsightOverview(payments: RentPayment[]): InsightOverview {
  let totalBilled = 0
  let totalPaid = 0
  let outstanding = 0
  let refunds = 0

  for (const p of payments) {
    const due = p.amount_due?.amount ?? 0
    totalBilled += due
    if (p.status === 'paid' || p.status === 'partial') {
      totalPaid += p.amount_paid?.amount ?? 0
    }
    if (p.status === 'pending' || p.status === 'partial' || p.status === 'overdue') {
      const billable = due + (p.late_fee_amount?.amount ?? 0)
      const paidAmt = p.amount_paid?.amount ?? 0
      outstanding += Math.max(0, billable - paidAmt)
    }
    if (p.status === 'refunded') {
      refunds += due
    }
  }

  const collectionRate =
    totalBilled > 0 ? Math.min(100, Math.round((totalPaid / totalBilled) * 100)) : totalPaid > 0 ? 100 : 0

  return { totalBilled, totalPaid, outstanding, refunds, collectionRate }
}

export interface StatusBreakdownRow {
  status: string
  count: number
  billed: number
}

export function computeStatusBreakdown(payments: RentPayment[]): StatusBreakdownRow[] {
  const map = new Map<string, { count: number; billed: number }>()
  for (const p of payments) {
    const st = p.status || 'pending'
    const cur = map.get(st) ?? { count: 0, billed: 0 }
    cur.count += 1
    cur.billed += p.amount_due?.amount ?? 0
    map.set(st, cur)
  }
  return [...map.entries()]
    .map(([status, v]) => ({ status, count: v.count, billed: v.billed }))
    .filter((r) => r.count > 0)
    .sort((a, b) => b.billed - a.billed)
}

export interface LeaseBreakdownRow {
  leaseId: string
  count: number
  billed: number
  paid: number
  outstanding: number
}

export function computeLeaseBreakdown(payments: RentPayment[], limit = 10): LeaseBreakdownRow[] {
  const byLease = new Map<string, { billed: number; paid: number; count: number }>()
  for (const p of payments) {
    const id = p.lease_id?.trim() || '—'
    if (!byLease.has(id)) byLease.set(id, { billed: 0, paid: 0, count: 0 })
    const L = byLease.get(id)!
    L.billed += p.amount_due?.amount ?? 0
    if (p.status === 'paid' || p.status === 'partial') {
      L.paid += p.amount_paid?.amount ?? 0
    }
    L.count += 1
  }
  return [...byLease.entries()]
    .map(([leaseId, v]) => ({
      leaseId,
      count: v.count,
      billed: v.billed,
      paid: v.paid,
      outstanding: Math.max(0, v.billed - v.paid),
    }))
    .sort((a, b) => b.billed - a.billed)
    .slice(0, limit)
}
