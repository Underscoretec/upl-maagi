import type { BadgeVariants } from '@/components/ui/badge'
import { formatMoney, formatMonth, type Money } from '@/lib/format'
import type { LedgerEntry } from './types'

type Translate = (key: string, named?: Record<string, unknown>) => string
type Has = (key: string) => boolean

/** A key's text when it exists, else the value as the API sends it. */
const labelOr = (t: Translate, te: Has, key: string, raw: string) => (te(key) ? t(key) : raw)

/** A renter account's state, coloured as the old badges. */
export function renterStatusVariant(status: string): BadgeVariants['variant'] {
  switch (status) {
    case 'current':
    case 'settled':
      return 'success'
    case 'in_arrears':
    case 'in_collections':
      return 'destructive'
    case 'settling':
    case 'awaiting_payment':
      return 'warning'
    case 'awaiting_refund':
      return 'info'
    default:
      return 'muted'
  }
}

/** An owner account's state. */
export function ownerStatusVariant(status: string): BadgeVariants['variant'] {
  switch (status) {
    case 'active':
      return 'success'
    case 'pending_payout':
      return 'warning'
    case 'payout_processing':
      return 'info'
    case 'overpaid':
    case 'suspended':
      return 'destructive'
    default:
      return 'muted'
  }
}

export const statusLabel = (t: Translate, te: Has, type: 'renter' | 'owner', status: string) =>
  labelOr(t, te, `ledger.status.${type}.${status}`, status)
export const categoryLabel = (t: Translate, te: Has, category: string) =>
  category ? labelOr(t, te, `ledger.category.${category}`, category.replace(/_/g, ' ')) : ''
export const entryTypeLabel = (t: Translate, te: Has, type: string) =>
  labelOr(t, te, `ledger.entryType.${type}`, type)
export const accountTypeLabel = (t: Translate, te: Has, type: string) =>
  labelOr(t, te, `ledger.accountType.${type}`, type)
export const methodLabel = (t: Translate, te: Has, method: string) =>
  labelOr(t, te, `ledger.method.${method}`, method)
/** A cash-flow line: its own words, else the category's, else the raw category. */
export function cashFlowLabel(t: Translate, te: Has, category: string) {
  const own = `ledger.cashFlow.category.${category}`
  return te(own) ? t(own) : categoryLabel(t, te, category)
}

const INVOICE_REF = /#?(INV-[A-Z0-9][A-Z0-9-]*[A-Z0-9])/

/**
 * What an entry is, in the reader's language (old app: useLedgerEntryLabel):
 * the label for its account, source and type, else for its account and
 * source, else for its source, with the invoice or period it is for. An entry
 * with no source, or one the page does not know, keeps its stored words.
 */
export function entryLabel(
  t: Translate,
  te: Has,
  entry: Pick<
    LedgerEntry,
    'account_type' | 'entry_type' | 'source_type' | 'description' | 'metadata'
  >,
): string {
  const stored = entry.description ?? ''
  const source = entry.source_type
  if (!source) return stored
  const key = [
    `${entry.account_type}__${source}__${entry.entry_type}`,
    `${entry.account_type}__${source}`,
    source,
  ]
    .map((k) => `ledger.entryLabel.${k}`)
    .find((k) => te(k))
  if (!key) return stored
  const label = t(key)
  const invoice = INVOICE_REF.exec(stored)?.[1]
  if (invoice) return `${label} — ${invoice}`
  const start = entry.metadata?.period_start
  const end = entry.metadata?.period_end
  if (typeof start === 'string' && typeof end === 'string') return `${label} — ${start} → ${end}`
  return label
}

/** Money in: an entry that adds to what the account holds or is paid. */
export const isMoneyIn = (entryType: string) => ['payment', 'credit', 'refund'].includes(entryType)

/**
 * A balance's colour: a renter's balance is what they owe (red above zero),
 * an owner's is what the agency holds for them (green above zero).
 */
export function balanceTone(type: 'renter' | 'owner' | 'agency', amount: number) {
  if (amount === 0) return 'text-muted-foreground'
  const good = type === 'renter' ? amount < 0 : amount > 0
  return good ? 'text-success' : 'text-destructive'
}

/**
 * How an entry moves an account's balance. The backend sends renter and owner
 * amounts without a sign (a renter's payment comes as +952 500 although it
 * lowers what they owe), so on those accounts the entry type decides. The
 * agency ledger sends signed amounts, which are kept as they are.
 */
export function signedAmount(type: 'renter' | 'owner' | 'agency', entry: LedgerEntry): Money {
  const size = Math.abs(entry.amount.amount)
  const lowers =
    type === 'renter'
      ? ['payment', 'credit', 'write_off'].includes(entry.entry_type)
      : type === 'owner'
        ? ['debit', 'payout'].includes(entry.entry_type)
        : entry.amount.amount < 0
  return { amount: lowers ? -size : size, currency: entry.amount.currency }
}

/** An amount with its sign: "+1 500 F CFA" or "−1 500 F CFA". */
export function signedMoney(money: Money, locale: string) {
  const text = formatMoney({ amount: Math.abs(money.amount), currency: money.currency }, locale)
  if (money.amount > 0) return `+${text}`
  if (money.amount < 0) return `−${text}`
  return text
}

/** Totals by type of the entries shown (old app: the strip above the list). */
export function totalsByType(entries: LedgerEntry[]) {
  const totals: Record<string, number> = {}
  for (const entry of entries) {
    totals[entry.entry_type] = (totals[entry.entry_type] ?? 0) + Math.abs(entry.amount.amount)
  }
  return totals
}

/** The details an entry carries: method, period, due and paid, approval, statement month. */
export function entryFacts(
  t: Translate,
  te: Has,
  entry: LedgerEntry,
  locale: string,
): { id: string; text: string }[] {
  const meta = entry.metadata ?? {}
  const facts: { id: string; text: string }[] = []
  const method = meta.payment_method
  if (typeof method === 'string' && method) {
    facts.push({ id: 'method', text: `${t('ledger.meta.method')}: ${methodLabel(t, te, method)}` })
  }
  if (meta.period_start || meta.period_end) {
    facts.push({
      id: 'period',
      text: `${t('ledger.meta.period')}: ${String(meta.period_start ?? '…')} → ${String(meta.period_end ?? '…')}`,
    })
  }
  for (const [id, field] of [
    ['due', 'amount_due'],
    ['paid', 'amount_paid'],
  ] as const) {
    const value = Number(meta[field])
    if (meta[field] !== undefined && meta[field] !== null && Number.isFinite(value)) {
      facts.push({
        id,
        text: `${t(`ledger.meta.${id}`)}: ${formatMoney({ amount: value, currency: entry.amount.currency }, locale)}`,
      })
    }
  }
  const approval = meta.expense_approval_status
  if (typeof approval === 'string' && te(`ledger.meta.approval.${approval}`)) {
    facts.push({ id: 'approval', text: t(`ledger.meta.approval.${approval}`) })
  }
  const month = (entry.occurred_at ?? '').slice(0, 7)
  const monthText = formatMonth(month, locale)
  if (monthText)
    facts.push({ id: 'month', text: t('ledger.meta.statementMonth', { month: monthText }) })
  return facts
}

/** A day as YYYY-MM-DD in UTC. */
const day = (date: Date) => date.toISOString().slice(0, 10)

/** The old filter's quick periods, as from and to days. */
export function presetRange(
  preset: 'month' | 'lastMonth' | 'year' | 'all',
  now = new Date(),
): { from: string; to: string } {
  const y = now.getUTCFullYear()
  const m = now.getUTCMonth()
  switch (preset) {
    case 'month':
      return { from: day(new Date(Date.UTC(y, m, 1))), to: day(now) }
    case 'lastMonth':
      return { from: day(new Date(Date.UTC(y, m - 1, 1))), to: day(new Date(Date.UTC(y, m, 0))) }
    case 'year':
      return { from: day(new Date(Date.UTC(y, 0, 1))), to: day(now) }
    default:
      return { from: '', to: '' }
  }
}
