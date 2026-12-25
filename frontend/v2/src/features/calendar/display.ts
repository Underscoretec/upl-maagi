import type { CalendarSource } from './types'

/**
 * A marker per source: a solid, dashed or double line, as on the calendar's
 * items, so colour is not the only difference. The source is also written out.
 */
export const SOURCE_MARK: Record<CalendarSource, string> = {
  event: 'border-info border-solid',
  maintenance: 'border-warning border-dashed',
  lease: 'border-violet border-double',
}
export const SOURCES: CalendarSource[] = ['event', 'maintenance', 'lease']
