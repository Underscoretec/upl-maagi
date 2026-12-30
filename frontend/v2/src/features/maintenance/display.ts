import { formatDate } from '@/lib/format'

/** The categories the old app had words for (maintenance.categories.*). */
export const CATEGORIES = [
  'plumbing',
  'electrical',
  'hvac',
  'appliance',
  'carpentry',
  'painting',
  'flooring',
  'roofing',
  'landscaping',
  'security',
  'cleaning',
  'general',
  'emergency',
  'other',
]

/** A category's name; one we have no words for is shown readably ("pest_control" → "Pest control"). */
export function categoryLabel(category: string, t: (key: string) => string): string {
  if (CATEGORIES.includes(category)) return t(`maintenance.categories.${category}`)
  const words = category.replace(/[_-]+/g, ' ').trim()
  return words.charAt(0).toUpperCase() + words.slice(1)
}

/**
 * "Just now", "5m ago", "3h ago", "2d ago", then the date, as the old app had
 * it. A time slightly ahead of this device's clock is "just now".
 */
export function activityTime(iso: string, locale: string, justNow: string, now = Date.now()) {
  const minutes = Math.floor((now - Date.parse(iso)) / 60_000)
  if (minutes < 1) return justNow
  const format = new Intl.RelativeTimeFormat(locale, { style: 'narrow' })
  if (minutes < 60) return format.format(-minutes, 'minute')
  if (minutes < 1440) return format.format(-Math.floor(minutes / 60), 'hour')
  if (minutes < 10_080) return format.format(-Math.floor(minutes / 1440), 'day')
  return formatDate(iso, locale)
}
