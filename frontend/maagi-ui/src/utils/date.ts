import { useI18n } from 'vue-i18n'

/**
 * Maps app i18n locale keys to Intl locale strings. Single source of truth
 * for the {app locale} <-> {Intl locale} translation. Extend this map when
 * new languages are added to the application.
 */
const LOCALE_MAP: Record<string, string> = {
  en: 'en-US',
  fr: 'fr-FR',
}

function resolveLocale(locale?: string): string {
  if (locale && LOCALE_MAP[locale]) return LOCALE_MAP[locale]
  // Try a useI18n() read (works inside Vue setup contexts)
  try {
    const { locale: i18nLocale } = useI18n()
    return LOCALE_MAP[i18nLocale.value] || 'en-US'
  } catch {
    return 'en-US'
  }
}

/**
 * Format a calendar date (no time-of-day semantics) — backend-sourced
 * fields like lease.start_date, payment.due_date, expense.incurred_date.
 *
 * Forces timeZone: 'UTC' so the calendar day matches what the backend
 * stored, regardless of viewer timezone. Uses the app's i18n locale
 * so the formatting follows the in-app language choice.
 *
 * Do NOT use this for real timestamps (created_at, updated_at, paid_at).
 * Use formatTimestamp for those instead.
 */
export function formatCalendarDate(
  iso: string | Date | null | undefined,
  opts?: { locale?: string; format?: Intl.DateTimeFormatOptions }
): string {
  if (!iso) return '-'
  const date = iso instanceof Date ? iso : new Date(iso)
  if (isNaN(date.getTime())) return '-'
  return new Intl.DateTimeFormat(resolveLocale(opts?.locale), {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    timeZone: 'UTC',
    ...opts?.format,
  }).format(date)
}

/**
 * Format a real instant in time (created_at, updated_at, paid_at, signed_at, etc.).
 * Uses the viewer's local timezone — this is correct for timestamps because
 * "when did the operator click the button" is relative to them.
 */
export function formatTimestamp(
  iso: string | Date | null | undefined,
  opts?: { locale?: string; format?: Intl.DateTimeFormatOptions }
): string {
  if (!iso) return '-'
  const date = iso instanceof Date ? iso : new Date(iso)
  if (isNaN(date.getTime())) return '-'
  return new Intl.DateTimeFormat(resolveLocale(opts?.locale), {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    ...opts?.format,
  }).format(date)
}

/**
 * Convenience wrapper around formatTimestamp for the common
 * "date + time, viewer's locale" case. Equivalent to
 * `formatTimestamp(iso, { locale })` — exists so callers don't repeat that
 * boilerplate. Pass the i18n locale string (e.g. `useI18n().locale.value`),
 * or omit and let resolveLocale read it from the setup context.
 */
export function formatDateTime(
  iso: string | Date | null | undefined,
  locale?: string,
): string {
  return formatTimestamp(iso, { locale })
}

/**
 * Convenience: month + year only (e.g. "janv. 2026"). Calendar semantics
 * — uses UTC so a month boundary doesn't shift the displayed month.
 */
export function formatMonthYear(
  iso: string | Date | null | undefined,
  opts?: { locale?: string }
): string {
  return formatCalendarDate(iso, {
    locale: opts?.locale,
    format: { year: 'numeric', month: 'short', day: undefined },
  })
}

/**
 * Normalise a date-ish input to RFC3339 for backend submission.
 *
 * Go's `time.Time` JSON unmarshal requires full RFC3339
 * (`2026-06-07T00:00:00Z`). HTML <input type="date"> elements emit
 * `YYYY-MM-DD` only, so any FE → BE adapter that passes those through
 * unchanged blows up server-side with errors like
 * `parsing time "2026-06-07" as "2006-01-02T15:04:05Z07:00"`. Use this
 * helper at every FE → BE date submission boundary instead.
 *
 * Accepts:
 *   - `"YYYY-MM-DD"` (HTML date input) → midnight UTC
 *   - `"YYYY-MM-DDTHH:mm:ss(.sss)Z"` (already RFC3339) → passthrough
 *   - `Date` object → `.toISOString()`
 *   - `null` / `undefined` → passthrough (caller decides whether to send)
 *
 * Throws on unparseable strings so the bug surfaces at the call site
 * instead of as a confusing server-side 400 later.
 */
export function toRFC3339(
  v: string | Date | null | undefined
): string | null | undefined {
  if (v === null || v === undefined) return v
  if (v instanceof Date) return v.toISOString()
  if (typeof v === 'string') {
    // Already RFC3339 with a T separator → passthrough
    if (v.includes('T')) return v
    // YYYY-MM-DD → append midnight UTC
    if (/^\d{4}-\d{2}-\d{2}$/.test(v)) return `${v}T00:00:00Z`
    // Anything else: let Date parse + format, throw if invalid
    const d = new Date(v)
    if (Number.isNaN(d.getTime())) {
      throw new Error(`toRFC3339: cannot parse date value: ${JSON.stringify(v)}`)
    }
    return d.toISOString()
  }
  throw new Error(`toRFC3339: unsupported date value type ${typeof v}`)
}
