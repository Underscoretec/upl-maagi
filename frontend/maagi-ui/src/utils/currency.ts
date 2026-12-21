/**
 * Centralized currency formatting utilities.
 *
 * IMPORTANT — Money amounts from the MAAGI backend are stored and transmitted as
 * WHOLE UNITS (not minor units / cents).  XOF, the primary currency, has zero
 * decimal places (ISO 4217 exponent = 0).  Never divide by 100 before display.
 *
 * If multi-currency support with minor-unit storage is added later, update the
 * `fromMinorUnits` / `toMinorUnits` helpers below — every call-site that imports
 * from this module will pick up the change automatically.
 */

/** Minimal Money shape — avoids circular imports from type modules. */
export interface MoneyLike {
  amount: number
  currency: string
}

// ---------------------------------------------------------------------------
// ISO 4217 currency exponents
// 0 = no subunits (XOF, XAF, JPY …), 2 = cents (USD, EUR …), 3 = fils (KWD …)
// ---------------------------------------------------------------------------
export const CURRENCY_EXPONENTS: Record<string, number> = {
  // Zero-decimal currencies
  XOF: 0, XAF: 0, JPY: 0, KRW: 0, VND: 0, CLP: 0, GNF: 0, PYG: 0,
  // Three-decimal currencies
  KWD: 3, BHD: 3, OMR: 3,
  // Two-decimal currencies (common)
  USD: 2, EUR: 2, GBP: 2, CAD: 2, CHF: 2, AUD: 2,
}

/** Return the ISO 4217 exponent for a currency code (defaults to 2). */
export function getCurrencyExponent(currency: string): number {
  return CURRENCY_EXPONENTS[currency?.toUpperCase()] ?? 2
}

// ---------------------------------------------------------------------------
// Minor-unit conversion helpers
//
// The MAAGI backend currently stores amounts as WHOLE UNITS.  These helpers
// exist so that if the backend ever switches to minor-unit storage the change
// is localised here.
// ---------------------------------------------------------------------------

/** Convert a backend amount to a display-ready number. */
export function fromMinorUnits(amount: number, currency: string): number {
  const exp = getCurrencyExponent(currency)
  return exp === 0 ? amount : amount / Math.pow(10, exp)
}

/** Convert a user-entered display amount to the backend storage format. */
export function toMinorUnits(amount: number, currency: string): number {
  const exp = getCurrencyExponent(currency)
  return exp === 0 ? Math.round(amount) : Math.round(amount * Math.pow(10, exp))
}

// ---------------------------------------------------------------------------
// Display formatting
// ---------------------------------------------------------------------------

const FALLBACK_CURRENCY = 'XOF'
const DEFAULT_LOCALE = 'fr-FR'

/**
 * Returns the agency's configured default currency from the tenant store.
 * Falls back to 'XOF' only when the store is not yet initialised.
 *
 * Safe to call anywhere (services, composables, components).  Pinia must be
 * installed on the app before the first call — which is always the case in
 * MAAGI because the tenant store is bootstrapped at app startup.
 */
export function getDefaultCurrency(): string {
  try {
    // Lazy-import avoids circular deps and lets the helper work in non-Vue
    // contexts (e.g. unit-tests) where Pinia may not be active yet.
    const { useTenantStore } = require('@/stores/tenant')
    const store = useTenantStore()
    return store.tenantCurrency || FALLBACK_CURRENCY
  } catch {
    return FALLBACK_CURRENCY
  }
}

/**
 * Format a Money object ({ amount, currency }) for display.
 *
 * Accepts several call signatures so every call-site can migrate easily:
 *   formatMoney(moneyObj)
 *   formatMoney(amount, currency?)
 */
export function formatMoney(moneyOrAmount: MoneyLike | number | null | undefined, currency?: string): string {
  if (moneyOrAmount == null) return '-'

  let amount: number
  let cur: string

  if (typeof moneyOrAmount === 'object') {
    amount = moneyOrAmount.amount ?? 0
    cur = moneyOrAmount.currency || getDefaultCurrency()
  } else {
    amount = moneyOrAmount
    cur = currency || getDefaultCurrency()
  }

  if (isNaN(amount)) return '-'

  const exp = getCurrencyExponent(cur)

  return new Intl.NumberFormat(DEFAULT_LOCALE, {
    style: 'currency',
    currency: cur,
    minimumFractionDigits: 0,
    maximumFractionDigits: exp,
  }).format(amount)
}

/**
 * Format a raw number as currency using Intl options (legacy compat).
 */
export function formatCurrency(amount: number, options: Intl.NumberFormatOptions = {}): string {
  const cur = (options.currency as string) || getDefaultCurrency()
  const exp = getCurrencyExponent(cur)
  return new Intl.NumberFormat(DEFAULT_LOCALE, {
    style: 'currency',
    currency: cur,
    minimumFractionDigits: 0,
    maximumFractionDigits: exp,
    ...options,
  }).format(amount)
}

/** Parse a formatted currency string back to a number. */
export function parseAmount(value: string): number {
  return parseFloat(value.replace(/[^0-9.-]/g, '')) || 0
}

/** Format a decimal ratio as a percentage string (e.g. 0.15 → "15.00%"). */
export function formatPercentage(value: number, decimals: number = 2): string {
  return `${(value * 100).toFixed(decimals)}%`
}

/** Format an amount without the currency symbol, for dense tables that state the currency once. */
export function formatAmount(amount: number | null | undefined, currency?: string): string {
  if (amount == null || isNaN(amount)) return '-'
  const exp = getCurrencyExponent(currency || getDefaultCurrency())
  return new Intl.NumberFormat(DEFAULT_LOCALE, {
    minimumFractionDigits: 0,
    maximumFractionDigits: exp,
  }).format(amount)
}

/** The display symbol for a currency (XOF → "F CFA"), as formatMoney would print it. */
export function currencySymbol(currency?: string): string {
  const cur = currency || getDefaultCurrency()
  const part = new Intl.NumberFormat(DEFAULT_LOCALE, { style: 'currency', currency: cur })
    .formatToParts(0)
    .find(p => p.type === 'currency')
  return part?.value ?? cur
}
