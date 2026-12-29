import { isApiError } from '@/lib/api'

/** The words for a dashboard that did not load. */
export function maintenanceErrorKey(error: unknown): string {
  if (!isApiError(error)) return 'maintenance.errors.generic'
  if (error.code === 'network_error') return 'maintenance.errors.network'
  if (error.status === 403) return 'maintenance.errors.forbidden'
  if (error.status === 429) return 'maintenance.errors.rateLimited'
  return 'maintenance.errors.generic'
}

/** Asking again cannot help with a refusal. */
export const canRetry = (error: unknown) => !isApiError(error) || error.status !== 403
