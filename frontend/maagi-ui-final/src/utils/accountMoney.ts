/**
 * Account ledger money formatting.
 * Backend stores amounts in minor units (int64); XOF uses exponent 0, USD uses 2.
 */

import i18next from 'i18next'

const CURRENCY_EXPONENT: Record<string, number> = {
  XOF: 0,
  XAF: 0,
  XPF: 0,
  JPY: 0,
  KRW: 0,
  USD: 2,
  EUR: 2,
  GBP: 2,
  CHF: 2,
  CAD: 2,
  AUD: 2,
  BHD: 3,
  KWD: 3,
}

function getExponent(currency: string): number {
  const c = (currency || 'XOF').toUpperCase().trim()
  return CURRENCY_EXPONENT[c] ?? 2
}

/** Convert minor units (from API) to major units for display. */
export function minorToMajor(amountMinor: number, currency: string): number {
  const exp = getExponent(currency)
  const divisor = Math.pow(10, exp)
  return amountMinor / divisor
}

/** Convert major units (user input) to minor units for API. */
export function majorToMinor(amountMajor: number, currency: string): number {
  const exp = getExponent(currency)
  const multiplier = Math.pow(10, exp)
  return Math.round(amountMajor * multiplier)
}

/** Format amount (in minor units from API) for display.
 *  Locale follows i18next active language so French renders 20 112 123 (spaces)
 *  rather than 20,112,123 (commas). */
export function formatMoneyFromMinor(
  amountMinor: number,
  currency: string,
  options?: Intl.NumberFormatOptions,
): string {
  const major = minorToMajor(amountMinor, currency)
  const c = (currency || 'XOF').trim()
  const lang = i18next.language || undefined
  return new Intl.NumberFormat(lang, {
    style: 'currency',
    currency: c || 'XOF',
    minimumFractionDigits: getExponent(currency),
    maximumFractionDigits: getExponent(currency),
    ...options,
  }).format(major)
}
