import { useI18n } from 'vue-i18n'

/** The fields a ledger entry (or transaction leg) needs to be labelled. */
export interface LabelledLedgerEntry {
  accountType?: string
  entryType?: string
  sourceType?: string
  description?: string
  metadata?: Record<string, string | number | boolean | null> | null
}

// Invoice references inside stored descriptions, e.g. "#INV-R-NTVBG-2026-1803".
const INVOICE_REF = /#?(INV-[A-Z0-9][A-Z0-9-]*[A-Z0-9])/

/**
 * Ledger descriptions are stored as written when the entry was posted, in
 * whichever language that code path used, so they can't be translated as text.
 * The label is built instead from what the entry is (account, source, direction)
 * under accounts.entryLabel, with the invoice reference or payout period kept.
 * Entries of an unknown kind show their stored description.
 */
export function useLedgerEntryLabel() {
  const { t, te } = useI18n()

  function ledgerEntryLabel(entry: LabelledLedgerEntry): string {
    const source = entry.sourceType
    const stored = entry.description ?? ''
    if (!source) return stored
    const keys = [
      `${entry.accountType}__${source}__${entry.entryType}`,
      `${entry.accountType}__${source}`,
      source
    ].map((k) => `accounts.entryLabel.${k}`)
    const key = keys.find((k) => te(k))
    if (!key) return stored

    const label = t(key)
    const invoice = stored.match(INVOICE_REF)?.[1]
    if (invoice) return `${label} — ${invoice}`
    const start = entry.metadata?.period_start
    const end = entry.metadata?.period_end
    if (typeof start === 'string' && typeof end === 'string') return `${label} — ${start} → ${end}`
    return label
  }

  return { ledgerEntryLabel }
}
