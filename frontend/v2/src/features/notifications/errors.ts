import { isApiError } from '@/lib/api'

/** The translation key for a failed call; the API's own text is never shown. */
export function notificationErrorKey(error: unknown, fallback: 'load' | 'save' = 'load') {
  const status = isApiError(error) ? error.status : undefined
  const kind =
    status === 0 ? 'offline' : status === 403 ? 'forbidden' : status === 429 ? 'busy' : fallback
  return `notifications.errors.${kind}`
}
