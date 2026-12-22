import type { BadgeVariants } from '@/components/ui/badge'
import type { ApiLease, ApiLeaseListItem, ApiRentalFee } from './types'

type Translate = (key: string, params?: Record<string, unknown>) => string

const STATUS_VARIANT: Record<string, BadgeVariants['variant']> = {
  draft: 'muted',
  pending: 'info',
  active: 'success',
  expired: 'warning',
  terminated: 'destructive',
  renewed: 'violet',
  cancelled: 'muted',
}
export const leaseStatusVariant = (status: string) => STATUS_VARIANT[status] ?? 'muted'

/** A value's label from leases.<group>, or the raw value for one the app does not know yet. */
export function leaseEnumLabel(
  t: Translate,
  te: (key: string) => boolean,
  group: string,
  value: string,
) {
  const key = `leases.${group}.${value}`
  return te(key) ? t(key) : value
}

export const leaseStatusLabel = (t: Translate, te: (key: string) => boolean, status: string) =>
  leaseEnumLabel(t, te, 'statuses', status)

/**
 * Where a draft or pending lease stands before it can start, from the API's
 * sub_status: to sign, waiting for the first payment, or ready to activate.
 * null for any other status (the status says it all).
 */
export const LEASE_STAGES = [
  'ready_for_signature',
  'awaiting_initial_payment',
  'ready_to_activate',
] as const
export type LeaseStage = (typeof LEASE_STAGES)[number]
export function leaseStage(lease: Pick<ApiLease, 'status' | 'sub_status'>): LeaseStage | null {
  if (lease.status !== 'draft' && lease.status !== 'pending') return null
  return (LEASE_STAGES as readonly string[]).includes(lease.sub_status ?? '')
    ? (lease.sub_status as LeaseStage)
    : null
}

const PAYMENT_VARIANT: Record<string, BadgeVariants['variant']> = {
  paid: 'success',
  partial: 'info',
  pending: 'muted',
  overdue: 'destructive',
  cancelled: 'muted',
  refunded: 'violet',
  failed: 'destructive',
}
export const paymentStatusVariant = (status: string) => PAYMENT_VARIANT[status] ?? 'muted'

/** The lease's recurring fees (on top of the rent), without empty entries. */
export function recurringFees(lease: ApiLease): ApiRentalFee[] {
  return (lease.rental_conditions?.fees?.recurring_fees ?? []).filter((fee) => fee?.name)
}

/**
 * "Unit B2 · PRP-0012": what tells the unit apart under the property's name.
 * A whole-property unit is numbered with the property's code: said once.
 */
export function leaseUnitLine(lease: ApiLeaseListItem, t: Translate) {
  const code =
    lease.property_code && lease.property_code !== lease.unit_number ? lease.property_code : ''
  return [lease.unit_number ? t('leases.table.unit', { unit: lease.unit_number }) : '', code]
    .filter(Boolean)
    .join(' · ')
}

/** Rent plus recurring charges, when the lease has charges on top of the rent. */
export function hasCharges(lease: ApiLeaseListItem) {
  const total = lease.total_monthly_charges
  return !!total && total.amount > lease.monthly_rent.amount
}

/** Lines of the first invoice the app names itself: the server sends them in one language only. */
const FIRST_INVOICE_LINE_KEYS: Record<string, string> = {
  prepaid_rent: 'leases.detail.first.prepaidRent',
  security_deposit: 'leases.detail.first.deposit',
}

/**
 * A first-invoice line's name in the reader's language: the catalog's
 * translation, else the app's own name for the deposit and the rent ahead,
 * else the server's text (a custom fee keeps the name it was given).
 */
export function firstInvoiceLineLabel(
  t: Translate,
  locale: string,
  line: { code: string; description: string; translations?: Record<string, string> | null },
): string {
  const language = locale.split('-')[0]!
  const translated = line.translations?.[language]
  if (translated) return translated
  const key = FIRST_INVOICE_LINE_KEYS[line.code]
  if (key) return t(key)
  return line.description || line.code
}
