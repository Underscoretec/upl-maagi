/**
 * Shared date/time formatting for tables and detail views.
 * Uses numeric months (DD/MM/YYYY) so dates stay universal across locales (e.g. French).
 * Parses ISO 8601 strings (e.g. 2026-01-30T17:10:21.264675Z) and returns date + time.
 */

export interface FormattedDateTime {
  date: string
  time: string
}

const FALLBACK = { date: '—', time: '' }

/** Numeric date options: day/month/year as numbers (e.g. 30/01/2026 with en-GB). */
const NUMERIC_DATE_OPTIONS: Intl.DateTimeFormatOptions = {
  day: '2-digit',
  month: '2-digit',
  year: 'numeric',
}

/**
 * Format an ISO date-time string into date and time for display.
 * Date: numeric (e.g. "30/01/2026"), Time: "17:10". Returns FALLBACK for invalid/missing input.
 */
export function formatDateTime(isoString: string | null | undefined): FormattedDateTime {
  if (isoString == null || isoString === '') return FALLBACK
  const date = new Date(isoString)
  if (Number.isNaN(date.getTime())) return FALLBACK
  const dateStr = date.toLocaleDateString('en-GB', NUMERIC_DATE_OPTIONS)
  const timeStr = date.toLocaleTimeString('en-GB', {
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  })
  return { date: dateStr, time: timeStr }
}

/**
 * Single-line date only (for contexts where time is not shown).
 * Same locale/style as formatDateTime date part.
 */
export function formatDateOnly(isoString: string | null | undefined): string {
  return formatDateTime(isoString).date
}
