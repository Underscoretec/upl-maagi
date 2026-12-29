/**
 * Standardized API client for MAAGI system
 * Provides consistent configuration, error handling, and authentication
 */

import axios, { 
  type AxiosInstance, 
  type AxiosRequestConfig, 
  type AxiosResponse, 
  type AxiosError,
  type InternalAxiosRequestConfig 
} from 'axios'
import type { 
  ApiResponse, 
  ApiError, 
  ApiRequestConfig,
  FileUploadOptions 
} from '@/types/api'

// Module-level flag set by the router guard to indicate whether the current route
// requires authentication. This avoids a circular dependency (apiClient → router → auth → apiClient).
let _currentRouteRequiresAuth = true

/**
 * Call from the router's beforeEach guard to keep the flag in sync.
 * Guest pages (requiresAuth: false) should not be force-redirected to /login on 401.
 */
export function setCurrentRouteRequiresAuth(value: boolean): void {
  _currentRouteRequiresAuth = value
}

// Extended request config types for internal use
interface ExtendedAxiosRequestConfig extends AxiosRequestConfig {
  metadata?: {
    startTime?: number
    requestId?: string
    [key: string]: any
  }
  skipAuth?: boolean
  skipAuthRedirect?: boolean  // Skip auto-redirect on 401 errors
}

interface ExtendedInternalAxiosRequestConfig extends InternalAxiosRequestConfig {
  metadata?: {
    startTime?: number
    requestId?: string
    [key: string]: any
  }
  skipAuth?: boolean
  skipAuthRedirect?: boolean  // Skip auto-redirect on 401 errors
  _retry?: boolean  // Flag to prevent infinite retry loops
}

// Custom error class for API errors
export class MAAGIApiError extends Error {
  public readonly status: number
  public readonly code?: string
  public readonly details?: any
  public readonly timestamp: string
  public readonly path?: string

  constructor(error: ApiError) {
    super(error.message)
    this.name = 'MAAGIApiError'
    this.status = error.status
    this.code = error.code
    this.details = error.details
    this.timestamp = error.timestamp
    this.path = error.path
  }
}

// Configuration options for API client
interface ApiClientConfig {
  baseURL?: string
  timeout?: number
  retries?: number
  retryDelay?: number
  enableLogging?: boolean
}

// Default configuration
const DEFAULT_CONFIG: Required<ApiClientConfig> = {
  baseURL: import.meta.env.VITE_API_URL || '/api/v1',
  timeout: 30000, // 30 seconds
  retries: 3,
  retryDelay: 1000, // 1 second
  enableLogging: import.meta.env.DEV
}

// Retry configuration
interface RetryConfig {
  retries: number
  retryDelay: number
  retryCondition?: (error: AxiosError) => boolean
}

// Request interceptor to add auth token and logging
const requestInterceptor = (config: ExtendedInternalAxiosRequestConfig): ExtendedInternalAxiosRequestConfig => {
  // Attach the global abort signal so all requests can be cancelled at once (e.g., on logout).
  // Only attach if the request does not already carry its own signal.
  if (!config.signal) {
    config.signal = _globalAbortController.signal
  }

  // Add timestamp for request tracking
  config.metadata = {
    ...config.metadata,
    startTime: Date.now(),
    requestId: generateRequestId()
  }

  // Initialize headers if needed
  config.headers = config.headers || {}

  // A form (file upload) goes out as multipart. The client's default JSON content type would make axios
  // serialize the form to JSON, which the server rejects.
  if (typeof FormData !== 'undefined' && config.data instanceof FormData) {
    (config.headers as any)['Content-Type'] = 'multipart/form-data'
  }

  // Phase 3 — propagate the current i18n locale so the backend can render
  // locale-aware values (period labels, error messages, etc.). Read from the
  // live i18n instance instead of localStorage because the locale may be set
  // from a server-side user preference at boot without ever being persisted
  // to localStorage (the toggle in the UI is the only writer of that key).
  // Fall back to document.documentElement.lang, then localStorage, then en.
  const uiLocale =
    (typeof window !== 'undefined' && (window as any).__MAAGI_LOCALE__) ||
    (typeof document !== 'undefined' && document.documentElement.lang) ||
    (typeof localStorage !== 'undefined' && localStorage.getItem('locale')) ||
    'en'
  if (uiLocale) {
    (config.headers as any)['Accept-Language'] = uiLocale
  }

  // Add authentication token if available
  const token = localStorage.getItem('maagi_access_token') || localStorage.getItem('token')
  if (token && !config.skipAuth) {
    (config.headers as any)['Authorization'] = `Bearer ${token}`
  } else if (!config.skipAuth && !token) {
    // No token and auth is required — reject immediately instead of sending
    // an unauthenticated request that will hang until timeout.
    const url = config.url || ''
    // Allow public endpoints (login, register, etc.) to pass through
    const isPublic = url.includes('/auth/login') || url.includes('/auth/register')
      || url.includes('/auth/forgot-password') || url.includes('/auth/magic-link/')
      || url.includes('/invitations/')
    if (!isPublic) {
      return Promise.reject(new axios.Cancel(`No auth token for ${url}`)) as any
    }
  }

  // Add request ID for tracing (only if CORS allows it)
  // (config.headers as any)['X-Request-ID'] = config.metadata!.requestId || ''

  // Log request in development
  if (DEFAULT_CONFIG.enableLogging) {
    console.group(`🚀 API Request: ${config.method?.toUpperCase()} ${config.url}`)
    console.log('Config:', {
      url: config.url,
      method: config.method,
      params: config.params,
      data: config.data,
      headers: config.headers
    })
    console.groupEnd()
  }

  return config
}

// AbortController for cancelling all in-flight requests on logout
let _globalAbortController = new AbortController()

/**
 * Cancel all in-flight API requests (e.g., on logout).
 * A fresh controller is created immediately so new requests after this call work normally.
 */
export function cancelAllRequests(): void {
  _globalAbortController.abort()
  _globalAbortController = new AbortController()
}

/**
 * Returns the signal for the current global abort controller.
 * Pass this to individual requests that should be cancelled on logout.
 */
export function getGlobalAbortSignal(): AbortSignal {
  return _globalAbortController.signal
}

// Track if we're redirecting to login to prevent error propagation
let isRedirectingToLogin = false

// Response success interceptor
const responseSuccessInterceptor = (response: AxiosResponse) => {
  const config = response.config as ExtendedInternalAxiosRequestConfig
  const duration = Date.now() - (config.metadata?.startTime || Date.now())

  if (DEFAULT_CONFIG.enableLogging) {
    console.group(`✅ API Response: ${response.config.method?.toUpperCase()} ${response.config.url}`)
    console.log('Status:', response.status)
    console.log('Duration:', `${duration}ms`)
    console.log('Data:', response.data)
    console.groupEnd()
  }

  return response
}

// Max network error retries during dev (e.g., backend hot-reload)
const MAX_NETWORK_RETRIES = 3

// Factory: creates a response error interceptor with access to the client instance.
// The client reference is needed so retries go through the full interceptor chain.
const createResponseErrorInterceptor = (client: AxiosInstance) => {
  return async (error: AxiosError) => {
    const config = error.config as ExtendedInternalAxiosRequestConfig | undefined
    const duration = Date.now() - (config?.metadata?.startTime || Date.now())

    // Only log API errors when they're actionable. A 401 with no token in storage
    // is expected (app startup on the login page probes session status) — not an error.
    const hasToken = !!(localStorage.getItem('maagi_access_token') || localStorage.getItem('token'))
    const isExpected401 = error.response?.status === 401 && !hasToken
    if (DEFAULT_CONFIG.enableLogging && !isExpected401) {
      console.group(`❌ API Error: ${error.config?.method?.toUpperCase()} ${error.config?.url}`)
      console.log('Status:', error.response?.status)
      console.log('Duration:', `${duration}ms`)
      console.log('Error:', error.response?.data || error.message)
      console.groupEnd()
    }

    // Handle specific error cases
    // Skip auto-redirect for requests with skipAuthRedirect flag (e.g., magic link verification)
    // Also skip if this is already a retry attempt to prevent infinite loops
    if (error.response?.status === 401 && !config?.skipAuthRedirect && !config?._retry) {
      // Try to refresh token before clearing everything
      const tokenRefreshed = await handleUnauthorizedError(config)

      // If token was refreshed successfully, retry the original request
      if (tokenRefreshed && config) {
        // Mark this as a retry to prevent infinite loops
        config._retry = true

        // Get the fresh token from storage
        const newToken = localStorage.getItem('maagi_access_token') || localStorage.getItem('token')
        if (newToken && config.headers) {
          config.headers['Authorization'] = `Bearer ${newToken}`
        }

        if (DEFAULT_CONFIG.enableLogging) {
          console.log('🔄 Retrying request after token refresh:', config.url)
        }

        // Retry the original request with the new token
        return client.request(config)
      }

      // If token was NOT refreshed, we're redirecting to login
      // Return a special "cancelled" rejection to prevent stores from clearing data
      if (!tokenRefreshed) {
        isRedirectingToLogin = true
        // Return a rejection that indicates session expired - stores should not clear data
        const sessionExpiredError = new MAAGIApiError({
          message: 'Session expired - redirecting to login',
          status: 401,
          code: 'SESSION_EXPIRED_REDIRECT',
          timestamp: new Date().toISOString(),
          path: error.config?.url
        })
        return Promise.reject(sessionExpiredError)
      }
    }

    // The user's organization was suspended or deactivated: sign out and show why on the
    // login page. Every authenticated request gets this answer, so staying signed in serves no purpose.
    const errorCode = (error.response?.data as any)?.code
    if (error.response?.status === 403 && isTenantNotActiveCode(errorCode)) {
      isRedirectingToLogin = true
      clearAuthAndRedirect(errorCode)
    }

    // Retry on network errors (no response = backend unreachable, e.g., during hot-reload)
    // HTTP errors (4xx/5xx with a response body) are NOT retried.
    // Cancelled requests (AbortError) are also not retried.
    if (!error.response && config && error.code !== 'ERR_CANCELED' && error.code !== 'ECONNABORTED') {
      const retryCount: number = (config as any).__networkRetryCount || 0
      if (retryCount < MAX_NETWORK_RETRIES) {
        (config as any).__networkRetryCount = retryCount + 1
        const delay = (retryCount + 1) * 1000 // 1s, 2s, 3s

        if (DEFAULT_CONFIG.enableLogging) {
          console.log(
            `🔄 Network error, retrying (${retryCount + 1}/${MAX_NETWORK_RETRIES}) in ${delay}ms:`,
            config.url
          )
        }

        await new Promise(resolve => setTimeout(resolve, delay))
        return client.request(config)
      }
    }

    return Promise.reject(transformApiError(error))
  }
}

// Export function to check if we're redirecting
export const isSessionExpiredRedirect = (): boolean => isRedirectingToLogin

// Reset the redirect flag (called after successful login)
export const resetSessionExpiredFlag = (): void => {
  isRedirectingToLogin = false
}

// Track if we're currently handling a 401 to prevent loops
let isHandling401 = false

// Handle unauthorized errors with token refresh attempt
const handleUnauthorizedError = async (originalRequest?: AxiosRequestConfig): Promise<boolean> => {
  // Prevent concurrent 401 handling
  if (isHandling401) {
    return false
  }

  isHandling401 = true

  try {
    // Try to refresh the token first
    const refreshToken = localStorage.getItem('maagi_refresh_token') || localStorage.getItem('refreshToken')

    if (refreshToken) {
      try {
        // Import authApi dynamically to avoid circular dependency
        const { authApi } = await import('./authApi')
        await authApi.refreshToken()

        // Token refreshed successfully - caller can retry the request
        isHandling401 = false
        return true // Indicates token was refreshed successfully
      } catch (refreshError) {
        console.warn('Token refresh failed during 401 handling:', refreshError)
        // Continue to clear session
      }
    }

    // Token refresh failed or no refresh token - clear everything
    clearAuthAndRedirect()
    return false
  } finally {
    isHandling401 = false
  }
}

// Codes the API answers when the user's organization is suspended or deactivated.
const TENANT_NOT_ACTIVE_CODES = ['tenant_suspended', 'tenant_inactive']

export const isTenantNotActiveCode = (code: unknown): code is string =>
  typeof code === 'string' && TENANT_NOT_ACTIVE_CODES.includes(code)

// Clear auth state and redirect to login. `reason` (an API error code) is passed to the
// login page so it can tell the user why they were signed out.
const clearAuthAndRedirect = (reason?: string) => {
  // Clear auth tokens - handle both storage key formats
  localStorage.removeItem('token')
  localStorage.removeItem('refreshToken')
  localStorage.removeItem('maagi_access_token')
  localStorage.removeItem('maagi_refresh_token')
  localStorage.removeItem('maagi_user_data')

  // Only redirect to login for routes that require authentication.
  // Guest pages (e.g., invitation accept) should stay put on a 401.
  if (_currentRouteRequiresAuth && window.location.pathname !== '/login') {
    window.location.href = reason ? `/login?reason=${encodeURIComponent(reason)}` : '/login'
  }
}

// Transform Axios error to standardized API error
const transformApiError = (error: AxiosError): MAAGIApiError => {
  const responseData = error.response?.data as any
  const apiError: ApiError = {
    message: responseData?.message || error.message || 'An unexpected error occurred',
    status: error.response?.status || 500,
    code: responseData?.code || error.code,
    details: responseData?.errors || responseData,
    timestamp: new Date().toISOString(),
    path: error.config?.url
  }

  return new MAAGIApiError(apiError)
}

// Generate unique request ID
const generateRequestId = (): string => {
  return `req_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`
}

// Retry logic implementation
const retryRequest = async (
  client: AxiosInstance, 
  originalRequest: AxiosRequestConfig, 
  retryConfig: RetryConfig
): Promise<AxiosResponse> => {
  const { retries, retryDelay, retryCondition } = retryConfig
  let lastError: AxiosError | undefined

  for (let attempt = 0; attempt <= retries; attempt++) {
    try {
      if (attempt > 0) {
        // Add delay between retries
        await new Promise(resolve => setTimeout(resolve, retryDelay * attempt))
        
        if (DEFAULT_CONFIG.enableLogging) {
          console.log(`🔄 Retrying request (attempt ${attempt}/${retries}):`, originalRequest.url)
        }
      }

      return await client.request(originalRequest)
    } catch (error) {
      lastError = error as AxiosError
      
      // Check if we should retry this error
      if (retryCondition && !retryCondition(lastError)) {
        throw lastError
      }
      
      // Don't retry on the last attempt
      if (attempt === retries) {
        throw lastError
      }
    }
  }

  throw lastError
}

// Default retry condition - retry on network errors and 5xx status codes
const defaultRetryCondition = (error: AxiosError): boolean => {
  return !error.response || (error.response.status >= 500 && error.response.status < 600)
}

/**
 * Create a standardized API client instance
 */
export const createApiClient = (config?: Partial<ApiClientConfig>): AxiosInstance => {
  const finalConfig = { ...DEFAULT_CONFIG, ...config }

  const client = axios.create({
    baseURL: finalConfig.baseURL,
    timeout: finalConfig.timeout,
    withCredentials: true,
    headers: {
      'Content-Type': 'application/json',
      'Accept': 'application/json'
    }
  })

  // Add request interceptor
  client.interceptors.request.use(requestInterceptor)

  // Add response interceptor (factory gives the error handler access to `client` for retries)
  client.interceptors.response.use(
    responseSuccessInterceptor,
    createResponseErrorInterceptor(client)
  )

  return client
}

/**
 * Create API client with retry capability
 */
export const createApiClientWithRetry = (config?: Partial<ApiClientConfig & RetryConfig>): AxiosInstance => {
  const client = createApiClient(config)
  
  const retryConfig: RetryConfig = {
    retries: config?.retries || DEFAULT_CONFIG.retries,
    retryDelay: config?.retryDelay || DEFAULT_CONFIG.retryDelay,
    retryCondition: config?.retryCondition || defaultRetryCondition
  }

  // Override the request method to add retry logic
  const originalRequest = client.request.bind(client)
  client.request = async <T = any, R = AxiosResponse<T>>(config: AxiosRequestConfig): Promise<R> => {
    try {
      return await originalRequest(config) as R
    } catch (error) {
      if (retryConfig.retries > 0) {
        return retryRequest(client, config, retryConfig) as Promise<R>
      }
      throw error
    }
  }

  return client
}

/**
 * Upload files with progress tracking
 */
export const uploadFiles = async (
  client: AxiosInstance,
  url: string,
  files: File[],
  options: FileUploadOptions = {}
): Promise<any> => {
  const formData = new FormData()
  
  // Validate files if options are provided
  if (options.allowedTypes) {
    files.forEach(file => {
      if (!options.allowedTypes!.includes(file.type)) {
        throw new Error(`File type ${file.type} not allowed`)
      }
    })
  }
  
  if (options.maxSize) {
    files.forEach(file => {
      if (file.size > options.maxSize!) {
        throw new Error(`File size ${file.size} exceeds maximum ${options.maxSize}`)
      }
    })
  }

  // Add files to form data
  files.forEach((file, index) => {
    formData.append('files', file)
  })

  const config: AxiosRequestConfig = {
    headers: {
      'Content-Type': 'multipart/form-data'
    },
    timeout: options.timeout || 60000, // 1 minute for uploads
    onUploadProgress: (progressEvent) => {
      if (options.onProgress) {
        const progress = {
          loaded: progressEvent.loaded,
          total: progressEvent.total || 0,
          percentage: progressEvent.total ? Math.round((progressEvent.loaded * 100) / progressEvent.total) : 0
        }
        options.onProgress(progress)
      }
    }
  }

  return client.post(url, formData, config)
}

/**
 * Default API client instance
 */
export const apiClient = createApiClient()

/**
 * API client with retry capability
 */
export const apiClientWithRetry = createApiClientWithRetry()

/**
 * Utility function to handle API responses
 */
export const handleApiResponse = <T>(response: AxiosResponse<ApiResponse<T>>): T => {
  // Handle 204 No Content responses
  if (response.status === 204) {
    return undefined as T
  }
  
  if (response.data.success) {
    return response.data.data
  } else {
    throw new MAAGIApiError({
      message: response.data.message || 'API request failed',
      status: response.status,
      details: response.data.errors,
      timestamp: new Date().toISOString()
    })
  }
}

/**
 * Utility function to build query parameters
 * Arrays are joined with commas (e.g., status=submitted,in_progress) to match backend expectations
 */
export const buildQueryParams = (params: Record<string, any>): URLSearchParams => {
  const searchParams = new URLSearchParams()

  Object.entries(params).forEach(([key, value]) => {
    if (value !== undefined && value !== null && value !== '') {
      if (Array.isArray(value)) {
        // Join array values with commas - backend expects status=val1,val2 format
        if (value.length > 0) {
          searchParams.append(key, value.join(','))
        }
      } else {
        searchParams.append(key, value.toString())
      }
    }
  })

  return searchParams
}

/**
 * Get the full API base URL for constructing direct links (e.g., for window.open())
 * In development, this returns the proxied path; in production, it returns the full URL.
 * Use this when you need to open a URL in a new window/tab, which bypasses Vite's proxy.
 */
export const getApiBaseUrl = (): string => {
  // In development with Vite proxy, VITE_API_URL should be set to the backend URL (e.g., http://localhost:8080/api/v1)
  // In production, VITE_API_URL should be set to the production API URL
  // If not set, we assume the API is on the same origin
  const envUrl = import.meta.env.VITE_API_URL
  if (envUrl && envUrl !== '/api/v1') {
    return envUrl
  }

  // For development without VITE_API_URL set, construct from current origin
  // This assumes a proxy or same-origin setup
  if (import.meta.env.DEV) {
    // In dev mode, default to localhost:8080 for the API
    return 'http://localhost:8080/api/v1'
  }

  // In production, use relative URL (same origin)
  return '/api/v1'
}

/**
 * Build a full download URL for a document
 * @param documentId The document ID
 * @returns Full URL that can be used with window.open()
 */
export const buildDocumentDownloadUrl = (documentId: string): string => {
  const baseUrl = getApiBaseUrl()
  return `${baseUrl}/documents/${documentId}/download`
}