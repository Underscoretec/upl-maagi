/**
 * Payout and collection account history: labels for what changed, and the
 * "number changed recently" rule. Payouts are only recorded in MAAGI, so a
 * recent change of an account's number is a warning, never a block.
 */
import type { AccountChange } from '@/services/paymentDestinationApi'

/** How long after a number change payments into the account carry a warning. */
export const NUMBER_CHANGE_WARNING_DAYS = 30

/** True when the account's number changed within the last NUMBER_CHANGE_WARNING_DAYS days. */
export function numberChangedRecently(at: string | null | undefined, now: Date = new Date()): boolean {
  if (!at) return false
  const changed = new Date(at).getTime()
  if (Number.isNaN(changed)) return false
  return now.getTime() - changed <= NUMBER_CHANGE_WARNING_DAYS * 24 * 60 * 60 * 1000
}

/** Keeps the last four characters: "003395090008" → "••••0008"; a value already masked is kept. */
export function maskTail(value: unknown): string {
  const v = String(value ?? '').replace(/\s/g, '')
  if (!v) return ''
  if (v.startsWith('•')) return v
  return v.length <= 4 ? '•'.repeat(v.length) : `••••${v.slice(-4)}`
}

/** The masked number money goes to: the account number, else the IBAN, else a Mobile Money phone. */
export function accountNumberTail(account: { destinationKind: string; details: Record<string, unknown> }): string {
  const d = account.details ?? {}
  return maskTail(d.account_number || d.iban || (account.destinationKind === 'mobile_money' ? d.phone : ''))
}

/** Fields not shown in the history: internal ids, already told by another field. */
const HIDDEN_FIELDS = new Set(['bank_id'])

/** The history fields of an entry worth showing, in a stable order. */
export function visibleChanges(entry: AccountChange): Array<[string, { from: unknown; to: unknown }]> {
  return Object.entries(entry.changes ?? {})
    .filter(([field]) => !HIDDEN_FIELDS.has(field))
    .sort(([a], [b]) => a.localeCompare(b))
}

type Translate = (key: string, values?: Record<string, unknown>) => string
type Exists = (key: string) => boolean

const P = 'paymentAccounts.history'

/** A field's name in the viewer's language. */
export function fieldLabel(t: Translate, te: Exists, field: string): string {
  const key = `${P}.fields.${field}`
  return te(key) ? t(key) : t(`${P}.fields.other`)
}

/** A value as the history shows it; masked numbers are shown as they are. */
export function fieldValue(t: Translate, te: Exists, field: string, value: unknown): string {
  if (value === null || value === undefined || value === '') return t(`${P}.noValue`)
  if (typeof value === 'boolean') return t(value ? `${P}.yes` : `${P}.no`)
  if (Array.isArray(value)) {
    if (value.length === 0) return t(`${P}.noValue`)
    return value.map(v => {
      const key = `${P}.purposes.${String(v)}`
      return field === 'purposes' && te(key) ? t(key) : String(v)
    }).join(', ')
  }
  if (field === 'verification_method') {
    const key = `${P}.verificationMethods.${String(value)}`
    return te(key) ? t(key) : t(`${P}.verificationMethods.other`)
  }
  if (field === 'provider') {
    const key = `${P}.providers.${String(value)}`
    return te(key) ? t(key) : String(value)
  }
  return String(value)
}
