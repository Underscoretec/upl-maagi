/**
 * useBusinessDays — Wave 4 utility composable.
 *
 * Computes the number of elapsed business days (Mon–Fri) between two dates.
 * Weekend days (Sat, Sun) are excluded. Public holidays are NOT excluded
 * (out-of-scope for MVP; the proposal calls for "5 business days" as a simple
 * Mon–Fri count).
 */

/**
 * Count the number of business days (Mon–Fri) between `start` and `end`,
 * inclusive of `start`, exclusive of `end` — same convention as Date diff.
 *
 * Returns a non-negative integer. If `end <= start`, returns 0.
 */
export function businessDaysBetween(start: Date, end: Date): number {
  if (end <= start) return 0

  let count = 0
  const current = new Date(start)
  current.setHours(0, 0, 0, 0)
  const endDay = new Date(end)
  endDay.setHours(0, 0, 0, 0)

  while (current < endDay) {
    const day = current.getDay()
    // 0 = Sun, 6 = Sat
    if (day !== 0 && day !== 6) {
      count++
    }
    current.setDate(current.getDate() + 1)
  }

  return count
}

/**
 * Returns the number of business days that have elapsed since `dateString`
 * (ISO 8601 string) up to now.
 */
export function elapsedBusinessDays(dateString: string | undefined | null): number {
  if (!dateString) return 0
  const start = new Date(dateString)
  if (isNaN(start.getTime())) return 0
  return businessDaysBetween(start, new Date())
}

export function useBusinessDays() {
  return { businessDaysBetween, elapsedBusinessDays }
}
