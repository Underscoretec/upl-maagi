import type { CalendarSource } from './types'

/** A marker per source, in the shade its chips have. The source is also written out. */
export const SOURCE_MARK: Record<CalendarSource, string> = {
  event: 'border-primary',
  maintenance: 'border-[color-mix(in_oklab,var(--primary)_65%,var(--foreground))]',
  lease: 'border-[color-mix(in_oklab,var(--primary)_88%,white)]',
}
export const SOURCES: CalendarSource[] = ['event', 'maintenance', 'lease']
