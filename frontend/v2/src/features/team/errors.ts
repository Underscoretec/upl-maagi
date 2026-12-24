import { isApiError } from '@/lib/api'

/** A failed team call as a translation key. The API's own text is never shown. */
export function teamErrorKey(error: unknown): string {
  return `team.errors.${errorName(error)}`
}

/** A failed send: a 400 here is about what was typed, not a changed invitation. */
export function inviteErrorKey(error: unknown): string {
  return isApiError(error) && error.status === 400
    ? 'team.errors.inviteRejected'
    : teamErrorKey(error)
}

/** A failed change to a member's account. */
export function memberErrorKey(error: unknown): string {
  if (isApiError(error) && error.status === 404) return 'team.errors.memberGone'
  if (isApiError(error) && [400, 409, 422].includes(error.status))
    return 'team.errors.updateRejected'
  return teamErrorKey(error)
}

function errorName(error: unknown): string {
  if (!isApiError(error)) return 'generic'
  if (error.code === 'network_error') return 'network'
  if (error.code === 'entitlement.quota_exceeded') return 'quota'
  if (error.status === 403) return 'forbidden'
  if (error.status === 429) return 'rateLimited'
  // Resend and revoke refuse an invitation that is no longer pending.
  if ([400, 404, 422].includes(error.status)) return 'changed'
  return error.status >= 500 ? 'server' : 'generic'
}

/** Whether "Try again" can help. */
export function isRetryable(error: unknown): boolean {
  if (!isApiError(error)) return true
  return error.status === 0 || error.status === 429 || error.status >= 500
}
