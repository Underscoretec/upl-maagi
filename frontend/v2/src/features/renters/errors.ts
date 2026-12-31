import { isApiError } from '@/lib/api'

/**
 * A failed renter call as a translation key, from the codes and statuses the
 * API docs list. The API's own English text is never shown.
 */
const BY_CODE: Record<string, string> = {
  network_error: 'network',
  NAME_REQUIRED: 'nameRequired',
  INVALID_EMAIL: 'invalidEmail',
  INVALID_PHONE: 'invalidPhone',
  invalid_postal_address: 'invalidAddress',
  INVALID_RENTER_TYPE: 'invalidType',
  'entitlement.quota_exceeded': 'quota',
  export_invalid: 'exportInvalid',
  invalid_id: 'notFound',
  invalid_response: 'server',
  document_preparing: 'pdfPreparing',
  document_render_failed: 'pdfFailed',
}

const BY_STATUS: Record<number, string> = {
  403: 'forbidden',
  404: 'notFound',
  409: 'conflict',
  429: 'rateLimited',
}

/** What was being done: a 409 means something else for each. */
export type RenterAction = 'save' | 'delete'

const CONFLICT: Record<RenterAction, string> = {
  save: 'duplicateContact',
  delete: 'cannotDelete',
}

export function renterErrorKey(error: unknown, action?: RenterAction): string {
  return `renters.errors.${errorName(error, action)}`
}

function errorName(error: unknown, action?: RenterAction): string {
  if (!isApiError(error)) return 'generic'
  const coded = BY_CODE[error.code]
  if (coded) return coded
  if (error.status === 409 && action) return CONFLICT[action]
  return BY_STATUS[error.status] ?? (error.status >= 500 ? 'server' : 'generic')
}

/** Whether "Try again" can help: the same request may succeed a moment later. */
export function isRetryable(error: unknown): boolean {
  if (!isApiError(error)) return true
  return error.status === 0 || error.status === 429 || error.status >= 500
}
