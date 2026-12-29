import { isApiError } from '@/lib/api'

/** A failed load or action, as a translation key. The API's own text is never shown. */
export function templateErrorKey(error: unknown): string {
  const name = () => {
    if (!isApiError(error)) return 'generic'
    if (error.status === 0) return 'network'
    if (error.status === 400) return 'refused'
    if (error.status === 403) return 'forbidden'
    if (error.status === 404) return 'notFound'
    if (error.status === 429) return 'rateLimited'
    return error.status >= 500 ? 'server' : 'generic'
  }
  return `templates.errors.${name()}`
}
