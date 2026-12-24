import type { BadgeVariants } from '@/components/ui/badge'
import { salutationCode } from '@/features/owners/display'
import type {
  ApiDisbursementRow,
  ApprovedBill,
  DestinationKind,
  DisbursementMethod,
  OwnerFundsRow,
  PaymentDestination,
} from './types'

type Translate = (key: string, named?: Record<string, unknown>) => string

/** "Mr Henri-Pierre Asquet": the name with its title, when the API knows one. */
export function titledName(t: Translate, name: string | undefined, salutation?: string): string {
  const clean = (name ?? '').trim()
  const code = salutationCode(salutation)
  return code && clean ? `${t(`owners.salutations.${code}`)} ${clean}` : clean
}

/**
 * An owner's label: the titled name, else their code. Accounts opened without
 * a name copied onto them send owner_name "" (seen on the hosted dev data).
 */
export function ownerLabel(
  t: Translate,
  owner: Partial<Pick<OwnerFundsRow, 'owner_name' | 'owner_salutation' | 'owner_code'>> | undefined,
): string {
  return (
    titledName(t, owner?.owner_name, owner?.owner_salutation) || (owner?.owner_code ?? '').trim()
  )
}

/** The status badge of an owner's funds row. */
export function fundsStatusVariant(status: string): NonNullable<BadgeVariants['variant']> {
  switch (status) {
    case 'ready':
      return 'success'
    case 'in_progress':
      return 'info'
    case 'waiting_clearance':
      return 'warning'
    case 'owes_agency':
      return 'destructive'
    default:
      return 'muted' // nothing_to_pay
  }
}

/**
 * Owes the agency now: a debt on a recovery plan only counts for the
 * instalments that have fallen due. Such an owner cannot be paid.
 */
export const owesNow = (o: Pick<OwnerFundsRow, 'balance' | 'deferred'>) =>
  o.balance + o.deferred < 0

/** The groups of the "type" filter (old app's chips): who has money, who owes, who is at zero. */
export const FUNDS_GROUPS = ['with_funds', 'debit', 'zero'] as const
export type FundsGroup = (typeof FUNDS_GROUPS)[number]

export function fundsGroup(o: OwnerFundsRow): FundsGroup {
  if (o.available > 0) return 'with_funds'
  if (o.balance < 0) return 'debit'
  return 'zero'
}

/** The method a payment into this account is made with (old app: KIND_METHOD). */
export const KIND_METHOD: Record<DestinationKind, DisbursementMethod> = {
  bank_transfer: 'bank_transfer',
  mobile_money: 'mobile_money',
  cash_pickup: 'cash',
  check_to_payee: 'check',
  wire_swift: 'wire_swift',
  other: 'other',
}

/** The accounts a payment by `method` can go into: bank and SWIFT for a transfer, and so on. */
export function destinationsForMethod(
  destinations: PaymentDestination[],
  method: DisbursementMethod,
): PaymentDestination[] {
  return destinations
    .filter((d) => {
      const kindMethod = KIND_METHOD[d.kind as DestinationKind]
      if (method === 'bank_transfer')
        return kindMethod === 'bank_transfer' || kindMethod === 'wire_swift'
      return kindMethod === method
    })
    .sort((a, b) => Number(b.is_primary) - Number(a.is_primary))
}

/** The method actually sent for a payment into `destination` (a SWIFT account makes it a wire). */
export function methodFor(method: DisbursementMethod, destination?: PaymentDestination | null) {
  return destination ? (KIND_METHOD[destination.kind as DestinationKind] ?? method) : method
}

/** The last digits of an account's masked number ("••••0008"), when the server sends one. */
export function numberTail(destination: PaymentDestination): string {
  const details = destination.details ?? {}
  for (const key of ['account_number', 'iban', 'phone']) {
    const value = details[key]
    if (typeof value === 'string' && value.trim()) return value.trim()
  }
  return ''
}

/** The local calendar day, YYYY-MM-DD (the as-of picker works in the user's days). */
export function localDay(date = new Date()): string {
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`
}

/** A past day: the funds as they stood then, read-only. */
export function isPastDay(value: unknown): value is string {
  return typeof value === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(value) && value < localDay()
}

/** A v4 UUID for a payee with no record (tax authority, other), like the old app. */
export function newPayeeId(): string {
  return crypto.randomUUID()
}

/** Case- and accent-insensitive "contains" for the client-side owner search. */
export function matchesSearch(haystack: string, needle: string): boolean {
  const fold = (s: string) =>
    s
      .normalize('NFD')
      .replace(/\p{Diacritic}/gu, '')
      .toLowerCase()
  const n = fold(needle.trim())
  return !n || fold(haystack).includes(n)
}

/* ---------------- Payables ---------------- */

function snapshotText(row: Pick<ApiDisbursementRow, 'payee_snapshot'>, key: string): string {
  const value = row.payee_snapshot?.[key]
  return typeof value === 'string' ? value.replace(/\s+/g, ' ').trim() : ''
}

/** The payee's code as it was when the disbursement was made (P-KNX6P…), or ''. */
export const payeeCode = (row: Pick<ApiDisbursementRow, 'payee_snapshot'>) =>
  snapshotText(row, 'code')

/**
 * The payee as the disbursement recorded them: their titled name, else the tax
 * authority, else their code. The snapshot keeps the name of the day, so a
 * renamed owner still reads as they were paid.
 */
export function payeeLabel(
  t: Translate,
  row: Pick<ApiDisbursementRow, 'payee_snapshot' | 'payee_salutation' | 'payee_type'>,
): string {
  const name =
    snapshotText(row, 'name') ||
    snapshotText(row, 'display_name') ||
    [snapshotText(row, 'first_name'), snapshotText(row, 'last_name')].filter(Boolean).join(' ')
  return (
    titledName(t, name, row.payee_salutation) ||
    (row.payee_type === 'tax_authority' ? t('payouts.payeeTypes.tax_authority') : '') ||
    payeeCode(row)
  )
}

/** Whole days since `iso` (0 the same day). */
export function ageInDays(iso: string | undefined, now = Date.now()): number {
  const at = iso ? Date.parse(iso) : NaN
  if (!Number.isFinite(at)) return 0
  return Math.max(0, Math.floor((now - at) / 86_400_000))
}

/** What the destination column reads: the account label, "account not recorded" or "no destination". */
export function destinationText(t: Translate, row: ApiDisbursementRow): string {
  const label = row.destination_snapshot?.label
  if (typeof label === 'string' && label.trim()) return label.trim()
  return row.status === 'confirmed' &&
    (row.method === 'bank_transfer' || row.method === 'mobile_money')
    ? t('payouts.payables.table.accountNotRecorded')
    : t('payouts.payables.table.noDestination')
}

/** The actions each status allows (PATCH /disbursements/{id}), in the menu's order. */
export function actionsFor(status: string) {
  switch (status) {
    case 'draft':
      return ['request_signature', 'cancel', 'fail'] as const
    case 'pending_signature':
      return ['mark_deposited', 'cancel', 'fail'] as const
    case 'deposited':
      return ['confirm', 'fail'] as const
    default:
      return [] as const
  }
}

/** The badge of a disbursement's status, in the tints the Funds table uses. */
export function disbursementVariant(status: string): NonNullable<BadgeVariants['variant']> {
  switch (status) {
    case 'pending_signature':
      return 'warning'
    case 'deposited':
      return 'info'
    case 'confirmed':
      return 'success'
    case 'failed':
      return 'destructive'
    default:
      return 'muted' // draft, cancelled
  }
}

/** Which GET /disbursements/kpis figures a Payables step card shows (the old app's mapping). */
export const STEP_KPIS = {
  draft: ['pending_signature_count', 'pending_signature_total'],
  pending_signature: ['pending_deposit_count', 'pending_deposit_total'],
  deposited: ['pending_confirmation_count', 'pending_confirmation_total'],
} as const

/** The currency's symbol in this language ("F CFA", "€"), for the end of an amount field. */
export function currencyUnit(currency: string, locale: string): string {
  try {
    return (
      new Intl.NumberFormat(locale, { style: 'currency', currency })
        .formatToParts(0)
        .find((p) => p.type === 'currency')?.value ?? currency
    )
  } catch {
    return currency
  }
}

/** A picked day as RFC3339, at local noon so no timezone moves it to another day. */
export const dayToRfc3339 = (day: string) => new Date(`${day}T12:00:00`).toISOString()

/** Who a bill is owed to: the vendor, else the recipient typed on it. */
export const billSupplier = (t: Translate, bill: ApprovedBill) =>
  (bill.vendor_name || bill.recipient_name || '').trim() || t('payouts.payables.bills.noSupplier')
