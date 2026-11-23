/**
 * Locale-specific formatting utilities for dates, currencies, and numbers
 */

/**
 * Format a date according to the current locale
 */
export function formatDate(date: Date | string, locale: string = 'en-US'): string {
  const dateObj = typeof date === 'string' ? new Date(date) : date

  const options: Intl.DateTimeFormatOptions = {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  }

  return new Intl.DateTimeFormat(locale, options).format(dateObj)
}

/**
 * Format a date with full format including weekday and month name
 */
export function formatDateLong(date: Date | string, locale: string = 'en-US'): string {
  const dateObj = typeof date === 'string' ? new Date(date) : date

  const options: Intl.DateTimeFormatOptions = {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  }

  return new Intl.DateTimeFormat(locale, options).format(dateObj)
}

/**
 * Format a date with time
 */
export function formatDateTime(date: Date | string, locale: string = 'en-US'): string {
  const dateObj = typeof date === 'string' ? new Date(date) : date

  const options: Intl.DateTimeFormatOptions = {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  }

  return new Intl.DateTimeFormat(locale, options).format(dateObj)
}

/**
 * Format a number according to the current locale
 */
/**
 * Format number with space as thousands separator (universal, no commas)
 */
function spaceGrouped(value: number, decimals: number = 0): string {
  const fixed = value.toFixed(decimals)
  const parts = fixed.split('.')
  const grouped = (parts[0] ?? '').replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return parts[1] !== undefined ? `${grouped}.${parts[1]}` : grouped
}

export function formatNumber(value: number, _locale: string = 'en-US'): string {
  return spaceGrouped(value, value % 1 === 0 ? 0 : 2)
}

/**
 * Format a currency amount (space-grouped, no commas)
 */
export function formatCurrency(
  amount: number,
  _locale: string = 'en-US',
  currency?: string,
): string {
  const formatted = spaceGrouped(amount, 0)
  if (!currency) return formatted
  if (currency === 'XOF' || currency === 'CFA' || currency === 'XAF') return `${formatted} FCFA`
  if (currency === 'EUR') return `€${formatted}`
  if (currency === 'USD') return `$${formatted}`
  if (currency === 'GBP') return `£${formatted}`
  return `${formatted} ${currency}`
}

/**
 * Format currency with custom patterns (space-grouped, no commas)
 */
export function formatCurrencyCustom(amount: number, _locale: string, currency?: string): string {
  const formatted = spaceGrouped(amount, 0)
  if (!currency) return formatted
  if (currency === 'XOF' || currency === 'CFA' || currency === 'XAF') return `${formatted} FCFA`
  return `${formatted} ${currency}`
}

/**
 * Format a percentage
 */
export function formatPercent(value: number, locale: string = 'en-US'): string {
  return new Intl.NumberFormat(locale, {
    style: 'percent',
    minimumFractionDigits: 0,
    maximumFractionDigits: 2,
  }).format(value / 100)
}

/**
 * Format relative time (e.g., "2 days ago")
 */
export function formatRelativeTime(date: Date, locale: string = 'en-US'): string {
  const rtf = new Intl.RelativeTimeFormat(locale, { numeric: 'auto' })
  const now = new Date()
  const diff = now.getTime() - date.getTime()

  const seconds = Math.floor(diff / 1000)
  const minutes = Math.floor(seconds / 60)
  const hours = Math.floor(minutes / 60)
  const days = Math.floor(hours / 24)
  const weeks = Math.floor(days / 7)
  const months = Math.floor(days / 30)
  const years = Math.floor(days / 365)

  if (years > 0) return rtf.format(-years, 'year')
  if (months > 0) return rtf.format(-months, 'month')
  if (weeks > 0) return rtf.format(-weeks, 'week')
  if (days > 0) return rtf.format(-days, 'day')
  if (hours > 0) return rtf.format(-hours, 'hour')
  if (minutes > 0) return rtf.format(-minutes, 'minute')
  return rtf.format(-seconds, 'second')
}

/**
 * Get the currency symbol for a locale
 */
export function getCurrencySymbol(locale: string): string {
  if (locale.startsWith('fr')) {
    return 'F.CFA'
  }
  return '$'
}

/**
 * Get the currency code (ISO 4217) for a locale
 */
export function getCurrencyCode(locale: string): string {
  if (locale.startsWith('fr')) {
    return 'XOF'
  }
  return 'USD'
}
