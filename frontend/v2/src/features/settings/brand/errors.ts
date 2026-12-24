import { isApiError } from '@/lib/api'

type Action = 'load' | 'save' | 'reset'

/** A failed load, save or reset as a translation key. The API's own text is never shown. */
export function brandErrorKey(error: unknown, action: Action): string {
  return `settings.brand.errors.${action}.${errorName(error, action)}`
}

function errorName(error: unknown, action: Action): string {
  if (!isApiError(error)) return 'generic'
  if (error.status === 0) return 'network'
  if (error.status === 403) return 'forbidden'
  if (error.status === 429) return 'rateLimited'
  if (action === 'save' && error.status === 413) return 'tooLarge'
  // The backend answers 500 to bad input too, so a save cannot blame the server alone.
  if (action === 'save' && [400, 422, 500].includes(error.status)) return 'rejected'
  return error.status >= 500 ? 'server' : 'generic'
}
