/**
 * Shared wording and badge colours for owner advances (list, detail drawer).
 */
import { useI18n } from 'vue-i18n'
import { formatMoney } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import type { OwnerAdvance } from '@/services/ownerAdvanceApi'

const STATUS_CLASSES: Record<string, string> = {
  requested: 'bg-blue-100 text-blue-800',
  approved: 'bg-indigo-100 text-indigo-800',
  rejected: 'bg-red-100 text-red-800',
  disbursed: 'bg-yellow-100 text-yellow-800',
  partially_recouped: 'bg-orange-100 text-orange-800',
  fully_recouped: 'bg-green-100 text-green-800',
  written_off: 'bg-gray-100 text-gray-600',
}

export const ADVANCE_STATUSES = [
  'requested',
  'disbursed',
  'partially_recouped',
  'fully_recouped',
  'rejected',
  'written_off',
] as const

export function useAdvanceLabels() {
  const { t, te, locale } = useI18n()

  /** The reason as written, or for a tax payment's shortfall advance its sentence in the reader's language. */
  const advanceReason = (a: Pick<OwnerAdvance, 'reason' | 'source'>) =>
    a.source === 'tax_payment' ? t('owner.advances.taxPaymentReason') : a.reason
  const statusClass = (s: string) => STATUS_CLASSES[s] ?? 'bg-gray-100 text-gray-600'
  const statusLabel = (s: string) => (te(`owner.advances.status.${s}`) ? t(`owner.advances.status.${s}`) : s)
  const kindLabel = (k?: string) => t(k === 'loan' ? 'owner.advances.kind.loan' : 'owner.advances.kind.advance')
  const fundingLabel = (f?: string) =>
    f && te(`owner.advances.fundingSource.${f}`) ? t(`owner.advances.fundingSource.${f}`) : t('owner.advances.fundingSource.agency_funds')

  function recoveryLabel(ym?: string): string {
    if (!ym || !/^\d{4}-\d{2}$/.test(ym)) return t('owner.advances.recovery.nextSettlement')
    const month = formatCalendarDate(`${ym}-01`, {
      locale: locale.value,
      format: { year: 'numeric', month: 'long', day: undefined },
    })
    return t('owner.advances.recovery.from', { month })
  }

  function recoupmentLabel(a: OwnerAdvance): string {
    if (a.recoupment_mode === 'percentage' && a.recoupment_rate) {
      return `${t('owner.advances.recoupmentModes.percentage')} (${a.recoupment_rate}%)`
    }
    if (a.recoupment_mode === 'fixed_amount' && a.recoupment_fixed) {
      const f = a.recoupment_fixed
      return `${t('owner.advances.recoupmentModes.fixed_amount')} (${formatMoney(f.amount_major ?? f.amount, f.currency)})`
    }
    const key = `owner.advances.recoupmentModes.${a.recoupment_mode}`
    return te(key) ? t(key) : t('owner.advances.recoupmentModes.full')
  }

  return { advanceReason, statusClass, statusLabel, kindLabel, fundingLabel, recoveryLabel, recoupmentLabel }
}
