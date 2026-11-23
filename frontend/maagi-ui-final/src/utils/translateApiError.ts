/**
 * Maps common backend error strings to i18n translation keys.
 * Backend always returns English — this gives users a localized version.
 */

import i18next from 'i18next'

const ERROR_PATTERNS: [RegExp, string][] = [
  // Duplicate / conflict errors
  [/already exists/i, 'apiErrors.alreadyExists'],
  [/duplicate/i, 'apiErrors.duplicate'],
  [/conflict/i, 'apiErrors.conflict'],
  // Not found
  [/not found/i, 'apiErrors.notFound'],
  // Permission / auth
  [/unauthorized/i, 'apiErrors.unauthorized'],
  [/forbidden/i, 'apiErrors.forbidden'],
  [/permission denied/i, 'apiErrors.permissionDenied'],
  // Validation
  [/required/i, 'apiErrors.fieldRequired'],
  [/invalid/i, 'apiErrors.invalid'],
  [/too (long|short)/i, 'apiErrors.invalidLength'],
  // Rate limiting
  [/too many requests/i, 'apiErrors.tooManyRequests'],
  // Server errors
  [/internal server error/i, 'apiErrors.serverError'],
  [/service unavailable/i, 'apiErrors.serviceUnavailable'],
]

/**
 * Attempt to translate a backend error message.
 * Returns the translated string if a pattern matches, otherwise the original message.
 */
export function translateApiError(message: string): string {
  if (!message) return message

  for (const [pattern, key] of ERROR_PATTERNS) {
    if (pattern.test(message)) {
      const translated = i18next.t(key, { defaultValue: '' })
      if (translated && translated !== key) return translated
    }
  }

  return message
}

/**
 * Extract the best error message from an API error response, translated.
 */
export function getApiErrorMessage(
  error: unknown,
  fallbackKey: string,
  fallbackText: string,
): string {
  const e = error as { response?: { data?: { message?: string; details?: string } }; message?: string }
  const raw = e?.response?.data?.details || e?.response?.data?.message || e?.message || ''
  if (raw) return translateApiError(raw)
  return i18next.t(fallbackKey, fallbackText)
}
