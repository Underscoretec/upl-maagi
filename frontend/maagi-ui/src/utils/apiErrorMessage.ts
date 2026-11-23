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
 *   1. i18n key `errors.api.<CODE>` (CODE lowercased) — preferred
 *   2. backend `message` — fallback when no i18n entry exists yet
 *   3. axios `err.message` — generic transport error
 *   4. `fallbackKey` translation
 */
export function apiErrorMessage(
  err: any,
  t: (key: string, params?: Record<string, unknown>) => string,
  fallbackKey: string,
): string {
  // Read code/message from BOTH shapes — MAAGIApiError (top-level) AND raw axios
  // (nested under response.data). Top-level wins because MAAGIApiError is the
  // shape most callers see after the apiClient interceptor runs.
  const code: string | undefined = err?.code ?? err?.response?.data?.code
  const backendMessage: string | undefined =
    err?.response?.data?.message ?? (err?.code ? err?.message : undefined)

  if (code) {
    const key = `errors.api.${code.toLowerCase()}`
    const translated = t(key)
    // vue-i18n returns the key itself when the entry is missing — fall through
    // to the backend message in that case so operators still see something.
    if (translated !== key) {
      return translated
    }
  }

  if (backendMessage) return backendMessage
  if (err?.message) return err.message
  return t(fallbackKey)
}
