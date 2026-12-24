import { isApiError } from '@/lib/api'

/** A failed load as a translation key. The API's own text is never shown. */
export function workflowErrorKey(error: unknown): string {
  const name = () => {
    if (!isApiError(error)) return 'generic'
    if (error.status === 0) return 'network'
    if (error.status === 403) return 'forbidden'
    if (error.status === 404) return 'notFound'
    if (error.status === 429) return 'rateLimited'
    return error.status >= 500 ? 'server' : 'generic'
  }
  return `settings.workflows.errors.${name()}`
}

/** A refused save or reset, as a translation key. */
export function workflowSaveErrorKey(error: unknown): string {
  const name = () => {
    if (!isApiError(error)) return 'generic'
    if (error.status === 0) return 'network'
    if (error.code === 'CONFIG_CHANGE_REASON_REQUIRED') return 'reason'
    if (error.status === 400) return 'refused'
    if (error.status === 403) return 'forbidden'
    if (error.status === 404) return 'notFound'
    if (error.status === 429) return 'rateLimited'
    return error.status >= 500 ? 'server' : 'generic'
  }
  return `settings.workflows.saveErrors.${name()}`
}
