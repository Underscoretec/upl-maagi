/**
 * apiErrors — normalises backend `APIErrorResponse` envelopes into
 * friendly, localised strings.
 *
 * Backend shape (internal/shared/presentation/errors.go):
 *   { error: "Bad Request", message: "...", code: "invalid_category", details: "..." }
 *
 * Known codes live in the financial domain/service layer. This map only
 * covers the codes the UI surfaces today; any unknown code falls back to
 * the backend `message` (which is already human readable in English).
 */
import type { AxiosError } from 'axios'
import i18next from 'i18next'

interface BackendErrorEnvelope {
  error?: string
  message?: string
  code?: string
  details?: unknown
}

/**
 * i18n key for a known backend error string. Backends in this project use
 * EITHER `code` (financial modules) OR `error` (auth middleware) to carry a
 * machine-readable identifier, so we match both. Keys live under
 * `errors.api.*` in `src/i18n/locales/*.json`.
 */
const CODE_TO_I18N_KEY: Record<string, string> = {
  // Expense
  invalid_description: 'errors.api.invalidDescription',
  invalid_amount: 'errors.api.invalidAmount',
  invalid_incurred_date: 'errors.api.invalidIncurredDate',
  invalid_category: 'errors.api.invalidCategory',
  invalid_bearer_type: 'errors.api.invalidBearerType',
  invalid_source_type: 'errors.api.invalidSourceType',
  missing_rejection_reason: 'errors.api.missingRejectionReason',
  missing_void_reason: 'errors.api.missingVoidReason',
  receipt_not_found: 'errors.api.receiptNotFound',

  // Ledger adjustment
  invalid_state: 'errors.api.invalidState',
  second_approval_required: 'errors.api.secondApprovalRequired',
  missing_counterparty: 'errors.api.missingCounterparty',
  unsupported_account_type: 'errors.api.unsupportedAccountType',
  unsupported_entry_type: 'errors.api.unsupportedEntryType',

  // Schedule
  schedule_not_ready: 'errors.api.scheduleNotReady',
  invalid_status: 'errors.api.invalidStatus',
  invalid_frequency: 'errors.api.invalidFrequency',
  invalid_items: 'errors.api.invalidItems',

  // Vendor
  invalid_display_name: 'errors.api.invalidDisplayName',
  invalid_vendor_kind: 'errors.api.invalidVendorKind',
  missing_suspension_reason: 'errors.api.missingSuspensionReason',

  // Shared workflow
  invalid_status_transition: 'errors.api.invalidStatusTransition',
  status_unchanged: 'errors.api.statusUnchanged',

  // Auth / permissions (backend uses `error` rather than `code` for these)
  insufficient_permissions: 'errors.api.forbidden',
  permission_denied: 'errors.api.forbidden',
  permission_check_failed: 'errors.api.forbidden',
  forbidden: 'errors.api.forbidden',
  invalid_token: 'errors.api.unauthorized',
  missing_token: 'errors.api.unauthorized',
  token_expired: 'errors.api.unauthorized',
  unauthenticated: 'errors.api.unauthorized',
  unauthorized: 'errors.api.unauthorized',

  // Infra
  tenant_required: 'errors.api.tenantRequired',
}

function extractEnvelope(err: unknown): BackendErrorEnvelope | null {
  const ax = err as AxiosError<BackendErrorEnvelope> | undefined
  const data = ax?.response?.data
  if (!data || typeof data !== 'object') return null
  return data as BackendErrorEnvelope
}

function extractStatus(err: unknown): number | undefined {
  const ax = err as AxiosError | undefined
  return ax?.response?.status
}

/**
 * Translate via i18next. If the key resolves to itself (missing key) or an
 * empty string, returns `null` so callers can fall through. Uses the object
 * form of `t()` for i18next v25 which is stricter about defaults.
 */
function translate(key: string): string | null {
  const out = i18next.t(key) as string
  if (!out || out === key) return null
  return out
}

/**
 * Return a friendly localised message for an axios error thrown from
 * the backend.
 *
 * Resolution order:
 *   1. Known backend identifier (`code` OR `error`) → scoped i18n key.
 *   2. HTTP status → shared i18n key (401/403/404/409/429/5xx). The backend
 *      emits English strings like "You don't have permission to perform
 *      this action"; we translate those to the active locale instead of
 *      surfacing raw English.
 *   3. Server-provided `message` (last resort — already human-readable).
 *   4. Native `Error.message`.
 *   5. Generic localised fallback.
 */
export function friendlyApiError(err: unknown): string {
  const env = extractEnvelope(err)
  // The backend is inconsistent: financial modules populate `code`, the auth
  // middleware populates `error`. Try both.
  const codeLike = env?.code ?? env?.error
  const status = extractStatus(err)
  const serverMessage = env?.message
  const fallback = translate('errors.api.generic') || 'Something went wrong. Please try again.'

  if (codeLike && CODE_TO_I18N_KEY[codeLike]) {
    const translated = translate(CODE_TO_I18N_KEY[codeLike])
    if (translated) return translated
  }

  if (status) {
    const key = STATUS_TO_I18N_KEY[status]
    if (key) {
      const translated = translate(key)
      if (translated) return translated
    }
    if (status >= 500) {
      const translated = translate('errors.api.serverError')
      if (translated) return translated
    }
  }

  if (serverMessage) return serverMessage

  if (err instanceof Error && err.message) return err.message

  return fallback
}

/**
 * HTTP status → i18n key. Only statuses whose backend messages tend to
 * leak English into the UI are mapped; everything else falls through to
 * the server message.
 */
const STATUS_TO_I18N_KEY: Record<number, string> = {
  401: 'errors.api.unauthorized',
  403: 'errors.api.forbidden',
  404: 'errors.api.notFound',
  409: 'errors.api.conflict',
  429: 'errors.api.tooManyRequests',
}

/**
 * Predicate — true if the error has a specific backend identifier. Checks
 * both the `code` (financial modules) and `error` (auth middleware) fields.
 */
export function hasApiErrorCode(err: unknown, code: string): boolean {
  const env = extractEnvelope(err)
  return env?.code === code || env?.error === code
}
