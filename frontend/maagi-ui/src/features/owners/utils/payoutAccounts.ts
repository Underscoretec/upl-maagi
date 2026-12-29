/**
 * An owner's payout accounts as the screens show them: a masked destination ("Bank transfer · BACI · ••••5454 ·
 * Main account · Preferred"). Pure helpers shared by the wizard review, the owner page and the edit page.
 */
import type { BankAccountDraft, PayoutMethod } from './ownerWizard'

type Translate = (key: string, params?: Record<string, unknown>) => string

export interface PayoutAccountRow {
  id: string
  method: PayoutMethod
  /** The bank, the mobile money provider or the other method's name. */
  provider: string
  holder: string
  last4: string
  label: string
  isPrimary: boolean
}

export function payoutMethodOf(value: unknown): PayoutMethod {
  return value === 'mobile_money' || value === 'other' ? value : 'bank'
}

/** A row from GET /owners/:id/bank-accounts (masked: only the last four characters of the number). */
export function payoutAccountFromWire(raw: Record<string, unknown>): PayoutAccountRow {
  const text = (v: unknown) => (typeof v === 'string' ? v : '')
  return {
    id: text(raw.id),
    method: payoutMethodOf(raw.account_type),
    provider: text(raw.bank_name),
    holder: text(raw.account_name) || text(raw.account_holder_name),
    last4: text(raw.account_number_last4),
    label: text(raw.label),
    isPrimary: Boolean(raw.is_primary),
  }
}

export function payoutRowFromDraft(account: BankAccountDraft): PayoutAccountRow {
  return {
    id: '',
    method: account.method,
    provider: account.bankName,
    holder: account.accountHolderName,
    last4: account.accountNumber.trim().slice(-4),
    label: account.label.trim(),
    isPrimary: account.isPrimary,
  }
}

export function payoutMethodLabel(method: PayoutMethod, t: Translate): string {
  return t(`owner.payout.method.${method}`)
}

/** "Bank transfer · BACI · ••••5454 · Main account · Preferred". */
export function describePayoutAccount(row: PayoutAccountRow, t: Translate): string {
  return [
    payoutMethodLabel(row.method, t),
    row.provider,
    row.last4 ? `••••${row.last4}` : '',
    row.label,
    row.isPrimary ? t('owner.create.wizard.drawer.preferredBadge') : '',
  ]
    .filter(Boolean)
    .join(' · ')
}
