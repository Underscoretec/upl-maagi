import { getCurrencyExponent } from '@/utils/currency'

/** Currency label shown next to amounts (the mockup's "FCFA" for XOF). */
export function currencyLabelOf(currency: string): string {
  return currency === 'XOF' || currency === 'XAF' ? 'FCFA' : currency
}

/** Amount (whole currency units) grouped the way the UI language writes numbers: 120,000 / 120 000. */
export function formatFormNumber(amount: number, locale: string, currency: string): string {
  return new Intl.NumberFormat(locale.startsWith('fr') ? 'fr-FR' : 'en-US', {
    minimumFractionDigits: 0,
    maximumFractionDigits: getCurrencyExponent(currency),
  }).format(amount)
}

export function formatFormMoney(amount: number, locale: string, currency: string): string {
  return `${formatFormNumber(amount, locale, currency)} ${currencyLabelOf(currency)}`
}
