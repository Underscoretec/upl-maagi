export const CALENDAR_VIEWS = ['dayGridMonth', 'timeGridWeek', 'timeGridDay', 'listMonth'] as const
export type CalendarViewName = (typeof CALENDAR_VIEWS)[number]

/** The date one period before or after, for the view shown. */
export function shiftDate(day: string, view: CalendarViewName, step: 1 | -1): string {
  const date = new Date(`${day}T00:00:00Z`)
  if (view === 'timeGridWeek') date.setUTCDate(date.getUTCDate() + 7 * step)
  else if (view === 'timeGridDay') date.setUTCDate(date.getUTCDate() + step)
  // From the 1st, so a month is never skipped (31 January + 1 month).
  else date.setUTCMonth(date.getUTCMonth() + step, 1)
  return date.toISOString().slice(0, 10)
}
