import { isApiError } from '@/lib/api'

/** The words for a list or figures that did not load. */
export function moveErrorKey(error: unknown): string {
  if (!isApiError(error)) return 'moves.errors.generic'
  if (error.code === 'network_error') return 'moves.errors.network'
  if (error.status === 403) return 'moves.errors.forbidden'
  if (error.status === 429) return 'moves.errors.rateLimited'
  return 'moves.errors.generic'
}

/** The words for a handover the server did not schedule. */
export function scheduleErrorKey(error: unknown): string {
  if (!isApiError(error)) return 'moves.schedule.errors.generic'
  // The request may have arrived: say to look before trying again.
  if (error.code === 'network_error') return 'moves.schedule.errors.network'
  if (error.status === 400) return 'moves.schedule.errors.invalid'
  if (error.status === 403) return 'moves.schedule.errors.forbidden'
  if (error.status === 404) return 'moves.schedule.errors.leaseGone'
  if (error.status === 409) return 'moves.schedule.errors.conflict'
  if (error.status === 429) return 'moves.schedule.errors.rateLimited'
  return 'moves.schedule.errors.generic'
}

/** The words for a handover that did not open. */
export function moveLoadErrorKey(error: unknown): string {
  if (isApiError(error) && (error.status === 404 || error.status === 400)) {
    return 'moves.detail.errors.notFound'
  }
  if (isApiError(error) && error.status === 403) return 'moves.errors.forbidden'
  return 'moves.detail.errors.load'
}

/** The words for a step the server did not take. */
export function moveActionErrorKey(error: unknown): string {
  if (!isApiError(error)) return 'moves.detail.errors.action'
  if (error.code === 'network_error') return 'moves.detail.errors.network'
  if (error.status === 400 || error.status === 409) return 'moves.detail.errors.refused'
  if (error.status === 403) return 'moves.detail.errors.actionForbidden'
  if (error.status === 404) return 'moves.detail.errors.notFound'
  if (error.status === 429) return 'moves.errors.rateLimited'
  return 'moves.detail.errors.action'
}
