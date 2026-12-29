/** Display helpers of the owner portal's tax files. Amounts are minor units. */
import type { OwnerTaxFile, OwnerTaxPayment } from '@/services/ownerTaxFilesApi'

export const PAID_PARTS = ['from_reserve', 'by_owner', 'renter_withholding', 'statement'] as const
export type PaidPart = (typeof PAID_PARTS)[number]

/** What was paid, by who: only the parts that are not zero, in a fixed order. */
export function paidParts(paid: OwnerTaxFile['paid']): { key: PaidPart; amount: number }[] {
  return PAID_PARTS.map((key) => ({ key, amount: paid?.[key] ?? 0 })).filter((p) => p.amount > 0)
}

/** The receipt wording of a payment: the key under owner.taxCenter.files.receipt. */
export function receiptKey(p: Pick<OwnerTaxPayment, 'receipt_status'>): 'missing' | 'received' | 'verified' | 'statement' {
  return p.receipt_status === 'verified' || p.receipt_status === 'received' || p.receipt_status === 'statement' ? p.receipt_status : 'missing'
}

/** The receipt can be opened only when it is verified and its id is given. */
export function canViewReceipt(p: Pick<OwnerTaxPayment, 'receipt_status' | 'receipt_id'>): boolean {
  return p.receipt_status === 'verified' && !!p.receipt_id
}

/** Years to offer: the current one first, then the years the files cover, newest first. */
export function yearOptions(files: { fiscal_year: number }[], current: number): number[] {
  const set = new Set<number>([current, ...files.map((f) => f.fiscal_year)])
  return [...set].sort((a, b) => b - a)
}
