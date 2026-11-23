/**
 * authErrorMessage.ts
 *
 * Maps a backend error response to a localised string. The PREFERRED path is
 * a stable code on the response body (`response.data.code`) — the frontend
 * looks up the i18n key for that code. This keeps i18n on the frontend and
 * the backend stateless about user language.
 *
 * As a SAFETY NET (for older deployments / non-coded responses) we also
 * pattern-match a few known English `message` strings, so a user on a stale
 * backend still gets translated text. Once all auth handlers have been
 * migrated to SendErrorResponseWithCode the regex branches can be retired.
 *
 * Usage:
 *   import { mapAuthError } from '@/features/auth/utils/authErrorMessage'
 *   errorMessage.value = mapAuthError(error, t) || t('auth.loginFailed')
 */

import type { ComposerTranslation } from 'vue-i18n'

// Stable backend error codes → frontend i18n keys.
// Keep in sync with internal/modules/auth/interfaces/http/handlers/*.go
// (SendErrorResponseWithCode call sites).
const CODE_TO_I18N_KEY: Record<string, string> = {
  invalid_credentials: 'auth.invalidCredentials',
  tenant_suspended: 'auth.tenantSuspended',
  tenant_inactive: 'auth.tenantInactive',
  portal_not_available: 'auth.portalNotAvailable',
}

// Legacy message-pattern fallbacks. Used only when the backend response has
// no `code` (older deployments, non-auth handlers not yet migrated).
const MESSAGE_PATTERNS: Array<{ re: RegExp; key: string }> = [
  { re: /^invalid (email or password|credentials)$/i, key: 'auth.invalidCredentials' },
  { re: /^invalid or expired magic link$/i,           key: 'auth.magicLink.errors.invalid' },
  { re: /^failed to send magic link$/i,               key: 'auth.magicLink.errors.failed' },
  { re: /^failed to (start|complete) passkey (login|registration)$/i, key: 'auth.passkey.errors.failed' },
]

/**
 * Maps a backend error to a localised string using the provided vue-i18n `t`.
 * Returns `null` when the error is empty so callers can fall back to a
 * generic key.
 *
 * Resolution order:
 *   1. `error.response.data.code` (preferred — stable contract)
 *   2. `error.code`               (axios-shaped variants)
 *   3. legacy regex match on the message string
 *   4. the original message string (unknown error — surface as-is)
 */
export function mapAuthError(
  error: unknown,
  t: ComposerTranslation
): string | null {
  if (!error) return null

  const err = error as any
  const code: string | undefined =
    err?.response?.data?.code ?? err?.code

  if (code && CODE_TO_I18N_KEY[code]) {
    return t(CODE_TO_I18N_KEY[code])
  }

  // Message resolution: top-level `message` first (Error instances, our own
  // throw new Error(...) sites), then the axios response body, then fall back
  // to a string conversion. Empty strings count as "no message".
  const msg: string =
    err?.message ||
    err?.response?.data?.message ||
    (typeof error === 'string' ? error : '')
  if (!msg) return null

  for (const { re, key } of MESSAGE_PATTERNS) {
    if (re.test(msg)) return t(key)
  }

  return msg
}
