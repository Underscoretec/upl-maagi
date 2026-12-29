import { isApiError } from '@/lib/api'

/** The words for a list that did not load. */
export function requestListErrorKey(error: unknown): string {
  if (!isApiError(error)) return 'maintenance.requests.errors.generic'
  if (error.code === 'network_error') return 'maintenance.requests.errors.network'
  if (error.status === 403) return 'maintenance.requests.errors.forbidden'
  if (error.status === 429) return 'maintenance.requests.errors.rateLimited'
  return 'maintenance.requests.errors.generic'
}

/** The words for an approval the server did not accept. */
export function approveErrorKey(error: unknown): string {
  if (!isApiError(error)) return 'maintenance.requests.approve.errors.generic'
  if (error.code === 'network_error') return 'maintenance.requests.approve.errors.network'
  if (error.status === 403) return 'maintenance.requests.approve.errors.forbidden'
  if (error.status === 404) return 'maintenance.requests.approve.errors.notFound'
  if (error.status === 429) return 'maintenance.requests.approve.errors.rateLimited'
  return 'maintenance.requests.approve.errors.generic'
}

/** The words for a request that did not open. */
export function requestLoadErrorKey(error: unknown): string {
  if (!isApiError(error)) return 'maintenance.requests.detail.errors.generic'
  if (error.code === 'network_error') return 'maintenance.requests.detail.errors.network'
  if (error.status === 404 || error.status === 400) {
    return 'maintenance.requests.detail.errors.notFound'
  }
  if (error.status === 403) return 'maintenance.requests.detail.errors.forbidden'
  if (error.status === 429) return 'maintenance.requests.detail.errors.rateLimited'
  return 'maintenance.requests.detail.errors.generic'
}

/** The words for a change the server did not accept. */
export function requestActionErrorKey(error: unknown): string {
  if (!isApiError(error)) return 'maintenance.requests.action.errors.generic'
  if (error.code === 'network_error') return 'maintenance.requests.action.errors.network'
  if (error.status === 403) return 'maintenance.requests.action.errors.forbidden'
  if (error.status === 404) return 'maintenance.requests.action.errors.notFound'
  if (error.status === 429) return 'maintenance.requests.action.errors.rateLimited'
  return 'maintenance.requests.action.errors.generic'
}
