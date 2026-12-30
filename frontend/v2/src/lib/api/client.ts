import { networkError, toApiError } from './errors'

/**
 * The only way the app talks to the MAAGI API (docs/DEVELOPMENT_GUIDE.md §7).
 *
 * - Unwraps the success envelope { success, message, data } and returns `data`.
 * - Sends bodies as JSON, or a FormData body as it is (file uploads).
 * - Throws ApiError for every failure (HTTP error or network).
 * - Sends the access token, and on a 401 asks the auth layer to refresh once,
 *   then retries; if that fails the session is over.
 * - Opens event streams with the same rules (EventSource cannot send a header,
 *   and a token must never be put in a URL).
 * - Sends Accept-Language from the page language (set by the router).
 */

export type QueryValue = string | number | boolean | null | undefined
export type Query = Record<string, QueryValue | QueryValue[]>

export interface RequestOptions {
  query?: Query
  body?: unknown
  signal?: AbortSignal
  /** Extra request headers (e.g. X-Change-Reason); they cannot replace the token. */
  headers?: Record<string, string>
  /** false for public endpoints (login, refresh…): no token, no refresh on 401. */
  auth?: boolean
  /**
   * 'blob' for file content (images): the body comes back as a Blob, not JSON.
   * 'stream' for server-sent events: the body comes back unread.
   */
  responseType?: 'json' | 'blob' | 'stream'
}

/** Provided by the auth layer at startup; keeps this module free of store imports. */
export interface ApiAuthHooks {
  getAccessToken(): string | null
  /** Get a new access token; resolves false if the session cannot be renewed. */
  refresh(): Promise<boolean>
  /** Called when a 401 could not be fixed by refreshing. */
  onSessionExpired(): void
}

let authHooks: ApiAuthHooks | null = null

export function configureApiAuth(hooks: ApiAuthHooks | null): void {
  authHooks = hooks
}

const BASE_URL = (import.meta.env.VITE_API_BASE_URL ?? '/api/v1').replace(/\/+$/, '')

function buildUrl(path: string, query?: Query): string {
  const url = `${BASE_URL}${path.startsWith('/') ? path : `/${path}`}`
  if (!query) return url

  const params = new URLSearchParams()
  for (const [key, value] of Object.entries(query)) {
    for (const v of Array.isArray(value) ? value : [value]) {
      if (v !== undefined && v !== null && v !== '') params.append(key, String(v))
    }
  }
  const qs = params.toString()
  return qs ? `${url}?${qs}` : url
}

async function readBody(response: Response): Promise<unknown> {
  if (response.status === 204) return undefined
  const text = await response.text()
  if (!text) return undefined
  try {
    return JSON.parse(text)
  } catch {
    return text
  }
}

function unwrap(body: unknown): unknown {
  if (typeof body === 'object' && body !== null && 'success' in body && 'data' in body) {
    return (body as { data: unknown }).data
  }
  return body
}

async function send(method: string, path: string, options: RequestOptions, retried: boolean) {
  const useAuth = options.auth !== false
  const headers: Record<string, string> = {
    ...options.headers,
    Accept: options.responseType === 'stream' ? 'text/event-stream' : 'application/json',
    'Accept-Language': document.documentElement.lang || 'en',
  }
  let body: BodyInit | undefined
  if (options.body instanceof FormData) {
    // Multipart upload: fetch sets the Content-Type with its boundary.
    body = options.body
  } else if (options.body !== undefined) {
    headers['Content-Type'] = 'application/json'
    body = JSON.stringify(options.body)
  }
  const token = useAuth ? authHooks?.getAccessToken() : null
  if (token) headers.Authorization = `Bearer ${token}`

  let response: Response
  try {
    response = await fetch(buildUrl(path, options.query), {
      method,
      headers,
      body,
      signal: options.signal,
    })
  } catch (error) {
    // A cancelled request is not an error worth showing: let callers see the AbortError.
    if (error instanceof DOMException && error.name === 'AbortError') throw error
    throw networkError(error)
  }

  if (response.status === 401 && useAuth && token && authHooks && !retried) {
    if (await authHooks.refresh()) return send(method, path, options, true)
    authHooks.onSessionExpired()
  }

  if (response.ok && options.responseType === 'blob') return response.blob()
  if (response.ok && options.responseType === 'stream') return response.body
  const payload = await readBody(response)
  if (!response.ok) throw toApiError(response.status, payload, response.statusText)
  return unwrap(payload)
}

export function request<T>(method: string, path: string, options: RequestOptions = {}) {
  return send(method, path, options, false) as Promise<T>
}

export const api = {
  get: <T>(path: string, options?: Omit<RequestOptions, 'body'>) =>
    request<T>('GET', path, options),
  post: <T>(path: string, body?: unknown, options?: RequestOptions) =>
    request<T>('POST', path, { ...options, body }),
  put: <T>(path: string, body?: unknown, options?: RequestOptions) =>
    request<T>('PUT', path, { ...options, body }),
  patch: <T>(path: string, body?: unknown, options?: RequestOptions) =>
    request<T>('PATCH', path, { ...options, body }),
  delete: <T>(path: string, options?: RequestOptions) => request<T>('DELETE', path, options),
  /** GET a file's content with the session's token (in the header, never in the URL). */
  blob: (path: string, options?: Omit<RequestOptions, 'body' | 'responseType'>) =>
    request<Blob>('GET', path, { ...options, responseType: 'blob' }),
  /** GET an event stream; abort the signal to close it. */
  stream: (path: string, options?: Omit<RequestOptions, 'body' | 'responseType'>) =>
    request<ReadableStream<Uint8Array> | null>('GET', path, {
      ...options,
      responseType: 'stream',
    }),
}
