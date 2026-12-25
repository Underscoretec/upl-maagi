/** Moments are shown and typed in the viewer's own time zone, and sent in UTC. */

const pad = (n: number) => String(n).padStart(2, '0')

export const localDay = (date: Date) =>
  `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`

export const localTime = (date: Date) => `${pad(date.getHours())}:${pad(date.getMinutes())}`

/** An API moment as the form's day and time; both '' when there is none. */
export function splitMoment(iso: string | null | undefined) {
  const date = iso ? new Date(iso) : null
  if (!date || Number.isNaN(date.getTime())) return { day: '', time: '' }
  return { day: localDay(date), time: localTime(date) }
}

/** The form's local day and time as an ISO instant; '' without a day. */
export function joinMoment(day: string, time: string): string {
  if (!day) return ''
  const date = new Date(`${day}T${time || '00:00'}:00`)
  return Number.isNaN(date.getTime()) ? '' : date.toISOString()
}

export function formatLocalDateTime(iso: string | null | undefined, locale: string): string {
  if (!iso) return ''
  const date = new Date(iso)
  if (Number.isNaN(date.getTime()) || date.getUTCFullYear() <= 1) return ''
  return new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short' }).format(date)
}

export const browserTimeZone = () => Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC'

// ES2022; not in the TypeScript lib this project compiles against.
const intl = Intl as typeof Intl & { supportedValuesOf: (key: 'timeZone') => string[] }

export function timeZones(current?: string): string[] {
  const zones = new Set(['UTC', ...intl.supportedValuesOf('timeZone'), browserTimeZone()])
  if (current) zones.add(current)
  return [...zones].sort()
}
