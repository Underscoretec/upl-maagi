/**
 * Number formatting in the page language (docs/DEVELOPMENT_GUIDE.md §10).
 * French writes 1 234,5 (narrow space, comma); English 1,234.5.
 * Pass the active locale: `useI18n().locale.value`.
 */

export function formatNumber(value: number, locale: string): string {
  return new Intl.NumberFormat(locale).format(value)
}

/** A change in percent, always signed: +10.1 % / −2.2 %. `value` is in percent (10.1, not 0.101). */
export function formatPercentChange(value: number, locale: string): string {
  return new Intl.NumberFormat(locale, {
    style: 'percent',
    signDisplay: 'exceptZero',
    maximumFractionDigits: 1,
  }).format(value / 100)
}

/** An amount as the API sends it: an integer in the currency's minor units (XOF has none). */
export interface Money {
  amount: number
  currency: string
}

/**
 * 1 500 F CFA / CFA 1,500 / 15,00 €: the amount converted with the currency's
 * own exponent (never a hard-coded 100) and formatted for the locale.
 */
/** The currency as amounts show it ("F CFA", "€"), so an input's unit matches the totals; the code when it has no symbol. */
export function currencySymbol(currency: string, locale: string): string {
  if (!currency) return ''
  try {
    const parts = new Intl.NumberFormat(locale, { style: 'currency', currency }).formatToParts(0)
    return parts.find((part) => part.type === 'currency')?.value ?? currency
  } catch {
    return currency
  }
}

export function formatMoney(money: Money, locale: string): string {
  try {
    const format = new Intl.NumberFormat(locale, { style: 'currency', currency: money.currency })
    const exponent = format.resolvedOptions().maximumFractionDigits ?? 2
    return format.format(money.amount / 10 ** exponent)
  } catch {
    // Not an ISO 4217 code: show the raw amount with its code rather than nothing.
    return `${formatNumber(money.amount, locale)} ${money.currency}`
  }
}

const DAY = 86_400_000

/**
 * "today", "3 days ago", "last month", "in 2 weeks": how far a timestamp is
 * from now, in the largest unit that reads naturally.
 */
export function formatRelativeTime(iso: string, locale: string, now = Date.now()): string {
  const days = (new Date(iso).getTime() - now) / DAY
  const format = new Intl.RelativeTimeFormat(locale, { numeric: 'auto' })
  const abs = Math.abs(days)
  if (abs < 7) return format.format(Math.round(days), 'day')
  if (abs < 30) return format.format(Math.round(days / 7), 'week')
  if (abs < 365) return format.format(Math.round(days / 30), 'month')
  return format.format(Math.round(days / 365), 'year')
}

/** Not a date, or the API's empty one (year 1, "0001-01-01T00:00:00Z"). */
const isUnset = (date: Date) => Number.isNaN(date.getTime()) || date.getUTCFullYear() <= 1

/** "Nov 4, 2026" / "4 nov. 2026": a date from the API (UTC) in the reader's language. */
export function formatDate(iso: string, locale: string): string {
  const date = new Date(iso)
  if (isUnset(date)) return ''
  return new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeZone: 'UTC' }).format(date)
}

/** "Nov 29, 2026, 11:59 PM": a moment from the API in the reader's language, in UTC like formatDate. */
export function formatDateTime(iso: string, locale: string): string {
  const date = new Date(iso)
  if (isUnset(date)) return ''
  return new Intl.DateTimeFormat(locale, {
    dateStyle: 'medium',
    timeStyle: 'short',
    timeZone: 'UTC',
  }).format(date)
}

/** "December 2026": a YYYY-MM month, or '' when it is not one. */
export function formatMonth(yearMonth: string, locale: string): string {
  if (!/^\d{4}-(0[1-9]|1[0-2])$/.test(yearMonth)) return ''
  return new Intl.DateTimeFormat(locale, {
    month: 'long',
    year: 'numeric',
    timeZone: 'UTC',
  }).format(new Date(`${yearMonth}-01T00:00:00Z`))
}

/** 75 % / 75 %: a share in percent (75, not 0.75), whole numbers. */
export function formatPercent(value: number, locale: string): string {
  return new Intl.NumberFormat(locale, { style: 'percent', maximumFractionDigits: 0 }).format(
    value / 100,
  )
}

/** "1.2 MB" / "1,2 Mo": a file size in the reader's language. */
export function formatFileSize(bytes: number, locale: string): string {
  const units = ['byte', 'kilobyte', 'megabyte', 'gigabyte'] as const
  let value = bytes
  let unit = 0
  while (value >= 1024 && unit < units.length - 1) {
    value /= 1024
    unit++
  }
  return new Intl.NumberFormat(locale, {
    style: 'unit',
    unit: units[unit],
    unitDisplay: 'short',
    maximumFractionDigits: unit === 0 ? 0 : 1,
  }).format(value)
}
