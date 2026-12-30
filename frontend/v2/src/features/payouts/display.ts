import type { BadgeVariants } from '@/components/ui/badge'
import { salutationCode } from '@/features/owners/display'
import { neutralizeCell, toCsv } from '@/lib/csv'
import type {
  ApiBatch,
  ApiBatchRow,
  ApiDisbursementRow,
  ApprovedBill,
  DestinationKind,
  DisbursementMethod,
  ExceptionKind,
  ApiException,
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

/* ---------------- batches ---------------- */

/** The badge of a batch's status. */
export function batchVariant(status: string): NonNullable<BadgeVariants['variant']> {
  switch (status) {
    case 'awaiting_approval':
      return 'warning'
    case 'ready':
    case 'sending':
      return 'info'
    case 'completed':
      return 'success'
    case 'failed':
      return 'destructive'
    default:
      return 'muted' // cancelled
  }
}

/** What the owner receives for a row: their funds and any advance, as one payment. */
export const batchRowPayment = (row: Pick<ApiBatchRow, 'from_funds' | 'advance'>) =>
  row.from_funds + row.advance

const prepared = (row: ApiBatchRow) => row.state !== 'failed'

/** Rows whose disbursement still needs sending for signature (the server's RequestSignatures). */
export const batchDraftRows = (batch: Pick<ApiBatch, 'rows'>) =>
  (batch.rows ?? []).filter((r) => prepared(r) && r.disbursement_status === 'draft')

/**
 * Rows that can be recorded as sent now (the server's MarkSent): signed, or an
 * approved advance alone; never with an advance still waiting for approval, a
 * draft, or a cancelled or failed disbursement.
 */
export const batchSendableRows = (batch: Pick<ApiBatch, 'rows'>) =>
  (batch.rows ?? []).filter((r) => {
    if (!prepared(r) || r.advance_status === 'requested') return false
    if (['draft', 'cancelled', 'failed'].includes(r.disbursement_status ?? '')) return false
    const funds = !!r.disbursement_id && r.disbursement_status === 'pending_signature'
    const advance = !!r.advance_id && r.advance_status === 'approved'
    return funds || advance
  })

/** Still to go out: prepared, its disbursement not sent yet (or an advance alone not paid yet). */
function stillToSend(row: ApiBatchRow) {
  if (!prepared(row)) return false
  if (row.disbursement_id)
    return ['draft', 'pending_signature'].includes(row.disbursement_status ?? '')
  return row.advance_status === 'requested' || row.advance_status === 'approved'
}

const METHOD_ORDER = ['bank_transfer', 'mobile_money', 'check', 'cash']

/** The sending instructions: the rows still to go out, by method, with each method's total. */
export function batchInstructionGroups(batch: Pick<ApiBatch, 'rows'>) {
  const byMethod = new Map<string, ApiBatchRow[]>()
  for (const row of (batch.rows ?? []).filter(stillToSend)) {
    byMethod.set(row.method, [...(byMethod.get(row.method) ?? []), row])
  }
  const rank = (m: string) => METHOD_ORDER.indexOf(m) + 1 || 99
  return [...byMethod.entries()]
    .sort(([a], [b]) => rank(a) - rank(b))
    .map(([method, rows]) => ({
      method,
      rows,
      total: rows.reduce((sum, r) => sum + batchRowPayment(r), 0),
    }))
}

/** Bank transfers and mobile money need an account to send to. */
export const methodNeedsAccount = (method: string) =>
  method === 'bank_transfer' || method === 'mobile_money'

/**
 * One method's payments as a CSV for the bank or the operator: who, which
 * account (its label), how much in major units, the currency and the batch
 * reference to quote. Names and labels cannot run as spreadsheet formulas.
 */
export function batchInstructionsCsv(
  t: Translate,
  batch: Pick<ApiBatch, 'reference'>,
  rows: ApiBatchRow[],
  digits: (currency: string) => number,
): string {
  const header = ['owner', 'account', 'amount', 'currency', 'reference'].map((k) =>
    t(`payouts.batches.instructions.csv.${k}`),
  )
  const lines = rows.map((r) => [
    neutralizeCell(titledName(t, r.owner_name, r.owner_salutation)),
    neutralizeCell(r.destination_label ?? ''),
    (batchRowPayment(r) / 10 ** digits(r.currency)).toFixed(digits(r.currency)),
    r.currency,
    neutralizeCell(batch.reference),
  ])
  return toCsv([header, ...lines])
}

/** A file name the app builds: the batch reference kept to safe characters. */
export const batchFileName = (reference: string, method: string) =>
  `${reference.replace(/[^A-Za-z0-9_-]/g, '') || 'batch'}-${method.replace(/[^a-z_]/g, '')}.csv`

/* ---------------- Approvals and exceptions ---------------- */

/** The three parts of the queue: what needs someone, what is only watched, what was closed. */
export const EXCEPTION_SECTIONS = ['queue', 'monitoring', 'closed'] as const
export type ExceptionSection = (typeof EXCEPTION_SECTIONS)[number]

export const QUEUE_KINDS: readonly ExceptionKind[] = [
  'advance_approval',
  'recovery_plan',
  'signature',
  'missing_bank',
  'failed_payment',
  'statement_line',
  'payout_held',
]
export const MONITORING_KINDS: readonly ExceptionKind[] = ['owes_agency', 'waiting_clearance']

export const sectionKinds = (section: ExceptionSection): readonly ExceptionKind[] =>
  section === 'queue'
    ? QUEUE_KINDS
    : section === 'monitoring'
      ? MONITORING_KINDS
      : [...QUEUE_KINDS, ...MONITORING_KINDS]

/** The colour of an item's kind and status (the old app's: amber approvals, red failures…). */
export function exceptionVariant(kind: string): NonNullable<BadgeVariants['variant']> {
  switch (kind) {
    case 'advance_approval':
    case 'missing_bank':
      return 'warning'
    case 'recovery_plan':
    case 'owes_agency':
      return 'violet'
    case 'signature':
    case 'waiting_clearance':
      return 'info'
    case 'failed_payment':
    case 'payout_held':
      return 'destructive'
    default:
      return 'muted'
  }
}

/**
 * Who handles an item, as the "Handled by" filter says it: '' anyone, 'queue'
 * nobody yet (the agency queue), 'me', or a team member's id.
 */
export function handledBy(item: Pick<ApiException, 'assignee_id'>, handler: string, me: string) {
  if (!handler) return true
  if (handler === 'queue') return !item.assignee_id
  if (handler === 'me') return !!me && item.assignee_id === me
  return item.assignee_id === handler
}

/** A statement line is closed only by sorting it out, never by resolving or dismissing it. */
export const canClose = (item: Pick<ApiException, 'kind'>) => item.kind !== 'statement_line'

/* ---------------- History ---------------- */

/** The day the money left, or the payment was stopped (old app: paidOn). */
export const leftOn = (
  row: Pick<ApiDisbursementRow, 'deposited_at' | 'confirmed_at' | 'cancelled_at' | 'failed_at'>,
) => row.deposited_at ?? row.confirmed_at ?? row.cancelled_at ?? row.failed_at ?? ''

/**
 * The month (YYYY-MM) an owner's payment belongs to on the statements page:
 * the month the History "Date" column shows, or the month it was created
 * (old app: statementPeriod).
 */
export const statementMonth = (
  row: Pick<
    ApiDisbursementRow,
    'deposited_at' | 'confirmed_at' | 'cancelled_at' | 'failed_at' | 'created_at'
  >,
) => /^\d{4}-\d{2}/.exec(leftOn(row) || row.created_at || '')?.[0]
