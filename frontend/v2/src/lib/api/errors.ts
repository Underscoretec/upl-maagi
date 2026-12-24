/**
 * Every failed API call becomes an ApiError.
 *
 * `code` is what the UI branches on and translates (auth.errors.<code>, …). It is
 * the backend's own code when it sends one (e.g. invalid_credentials,
 * tenant_selection_required), otherwise derived from the HTTP status.
 * Never show `message` to users: it is the backend's English text, for logs.
 */
export class ApiError extends Error {
  readonly status: number
  readonly code: string
  readonly details: unknown

  constructor(status: number, code: string, message: string, details?: unknown) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.details = details
  }
}

export function isApiError(error: unknown): error is ApiError {
  return error instanceof ApiError
}

const CODE_BY_STATUS: Record<number, string> = {
  400: 'bad_request',
  401: 'unauthorized',
  403: 'forbidden',
  404: 'not_found',
  409: 'conflict',
  422: 'validation_failed',
  429: 'rate_limited',
}

/** Backend error body: { error, message?, code?, details? } (internal/shared/presentation). */
interface ErrorBody {
  error?: string
  message?: string
  code?: string
  details?: unknown
  /** Some endpoints refuse with the success envelope: per-item reasons are here. */
  data?: unknown
}

export function toApiError(status: number, body: unknown, statusText = ''): ApiError {
  const b = (typeof body === 'object' && body !== null ? body : {}) as ErrorBody
  const code = b.code || CODE_BY_STATUS[status] || (status >= 500 ? 'server_error' : 'unknown')
  return new ApiError(status, code, b.message || b.error || statusText || code, b.details ?? b.data)
}

export const networkError = (cause: unknown) =>
  new ApiError(0, 'network_error', cause instanceof Error ? cause.message : 'Network error')
