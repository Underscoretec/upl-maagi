import { isApiError } from '@/lib/api'

/** Backend codes with their own message in auth.errors.* (en + fr). */
const KNOWN_CODES = [
  'invalid_credentials',
  'tenant_suspended',
  'tenant_inactive',
  'rate_limited',
  'network_error',
] as const

/** i18n key of the message to show for a failed sign-in step. */
export function authErrorKey(error: unknown): string {
  if (isApiError(error)) {
    if ((KNOWN_CODES as readonly string[]).includes(error.code)) return `auth.errors.${error.code}`
    if (error.status === 401) return 'auth.errors.invalid_credentials'
    if (error.status >= 500) return 'auth.errors.server_error'
  }
  return 'auth.errors.unknown'
}
