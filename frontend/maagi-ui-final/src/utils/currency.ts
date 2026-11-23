/**
 * ISO 4217 currency exponent map.
 * Exponent = number of minor-unit digits (e.g. USD has 2 → 100 cents per dollar).
 * Currencies with exponent 0 have NO minor units (e.g. XOF: 1 XOF is the smallest unit).
 */
const currencyExponents: Record<string, number> = {
  XOF: 0, // West African CFA franc
  XAF: 0, // Central African CFA franc
  JPY: 0, // Japanese yen
  KRW: 0, // South Korean won
  VND: 0, // Vietnamese dong
  USD: 2,
  EUR: 2,
  GBP: 2,
  // Default is 2 for unknown currencies
}

/** Convert from backend minor-unit amount to display (major) amount. */
export function fromMinorUnits(amount: number, currency: string): number {
  const exp = currencyExponents[currency] ?? 2
  if (exp === 0) return amount
  return amount / Math.pow(10, exp)
}

/** Convert from display (major) amount to backend minor-unit amount. */
export function toMinorUnits(amount: number, currency: string): number {
  const exp = currencyExponents[currency] ?? 2
  if (exp === 0) return Math.round(amount)
  return Math.round(amount * Math.pow(10, exp))
}

// ---------------------------------------------------------------------------
// MoneyResponseDTO helpers
// ---------------------------------------------------------------------------

import type { MoneyResponseDTO } from '@/types/expense'

/**
 * Format a MoneyResponseDTO for display.
 * Always reads `amount_major` (the human-readable figure).
 * Uses Intl.NumberFormat with FR locale (space-grouped) for XOF/XAF,
 * or locale-appropriate formatting for other currencies.
 *
 * Examples:
 *   formatMoney({ amount: 500000, amount_major: 500000, currency: 'XOF' }) → "500 000 FCFA"
 *   formatMoney({ amount: 15000, amount_major: 150, currency: 'USD' })     → "$150.00"
 */
export function formatMoney(money: MoneyResponseDTO | null | undefined): string {
  if (!money) return '—'
  const value = money.amount_major ?? fromMinorUnits(money.amount, money.currency)
  const cur = money.currency || 'XOF'
  return formatAmount(value, cur)
}

/**
 * Format a raw numeric amount with a currency code.
 * Prefer `formatMoney(MoneyResponseDTO)` when you have the full DTO.
 */
export function formatAmount(amount: number, currency = 'XOF'): string {
  const exp = currencyExponents[currency] ?? 2
  const upperCur = currency.toUpperCase()

  // XOF / XAF / FCFA — no decimals, space grouping, suffix label
  if (upperCur === 'XOF' || upperCur === 'XAF' || upperCur === 'FCFA') {
    const formatted = new Intl.NumberFormat('fr-FR', {
      minimumFractionDigits: 0,
      maximumFractionDigits: 0,
    }).format(amount)
    return `${formatted} FCFA`
  }

  // All others — use Intl currency formatting
  try {
    return new Intl.NumberFormat('fr-FR', {
      style: 'currency',
      currency: upperCur,
      minimumFractionDigits: exp,
      maximumFractionDigits: exp,
    }).format(amount)
  } catch {
    // Unknown currency code fallback
    return `${amount.toLocaleString('fr-FR')} ${upperCur}`
  }
}

/** Sum an array of MoneyResponseDTOs (all must share the same currency). */
export function sumMoney(items: MoneyResponseDTO[]): MoneyResponseDTO {
  if (items.length === 0) {
    return { amount: 0, amount_major: 0, currency: 'XOF' }
  }
  const currency = items[0]!.currency
  const totalMajor = items.reduce((acc, m) => acc + (m.amount_major ?? 0), 0)
  const totalMinor = items.reduce((acc, m) => acc + (m.amount ?? 0), 0)
  return { amount: totalMinor, amount_major: totalMajor, currency }
}
