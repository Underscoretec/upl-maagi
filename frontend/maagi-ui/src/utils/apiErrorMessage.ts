/**
 * Map a backend API error to a localized message.
 *
 * The backend returns:
 *   { error: "...", message: "...", details: "...", code: "PROCESS_FAILED" }
 *
 * Errors reach the FE in one of two shapes:
 *   - Raw axios error: code/message live under `err.response.data.{code,message}`
 *   - MAAGIApiError (the wrapper produced by `transformApiError` in
 *     services/apiClient.ts): code/message are lifted to top-level `err.code`
 *     and `err.message`. The original `err.response` is NOT preserved.
 *
 * The frontend prefers translating by `code` because `message` is always
 * English (per project convention `feedback_backend_error_codes_not_i18n.md`).
 *
 * Lookup order:
 *   1. i18n key `errors.api.<CODE>` (CODE lowercased)
 *   2. the caller's `fallbackKey` translation
 *
 * The backend `message` and transport messages ("Network Error") are English
 * and technical: they are never shown to the user.
 */
export function apiErrorMessage(
  err: any,
  t: (key: string, params?: Record<string, unknown>) => string,
  fallbackKey: string,
): string {
  // Read the code from BOTH shapes — MAAGIApiError (top-level) AND raw axios
  // (nested under response.data).
  const code: string | undefined = err?.code ?? err?.response?.data?.code

  if (code) {
    const key = `errors.api.${code.toLowerCase()}`
    const translated = t(key)
    // vue-i18n returns the key itself when the entry is missing.
    if (translated !== key) {
      return translated
    }
  }

  return t(fallbackKey)
}
