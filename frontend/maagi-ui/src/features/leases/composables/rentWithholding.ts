import type { RentWithholdingRule } from '@/types/lease'

/** A rate in basis points as a percentage in the language's style ("12 %" in French, "12%" in English). */
export function formatRateBps(bps: number, locale: string): string {
  const fr = locale.startsWith('fr')
  const value = (bps / 100).toLocaleString(fr ? 'fr-FR' : 'en-US', { maximumFractionDigits: 2 })
  return fr ? `${value} %` : `${value}%`
}

/**
 * The rate line under the withholding switch: one rate, or the lowest and highest when the rate
 * depends on the owner. Empty without a rule.
 */
export function withholdingRateHint(
  rule: RentWithholdingRule | null,
  locale: string,
  t: (key: string, values?: Record<string, unknown>) => string,
): string {
  if (!rule || rule.rates.length === 0) return ''
  const rates = [...new Set(rule.rates.map((r) => r.rate_bps))].sort((a, b) => a - b)
  if (rates.length === 1) return t('leases.withholding.rateOne', { rate: formatRateBps(rates[0], locale) })
  return t('leases.withholding.rateByOwner', {
    low: formatRateBps(rates[0], locale),
    high: formatRateBps(rates[rates.length - 1], locale),
  })
}
