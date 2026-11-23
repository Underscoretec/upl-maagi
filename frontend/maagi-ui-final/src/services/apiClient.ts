import axios, {
  type AxiosInstance,
  type AxiosRequestConfig,
  type InternalAxiosRequestConfig,
  type AxiosError,
  type AxiosResponse,
} from 'axios'
import { toast } from '@/utils/toast'
import { useAuthStore } from '@/stores/auth'

interface ExtendedAxiosRequestConfig extends AxiosRequestConfig {
  skipAuth?: boolean
  skipAuthRedirect?: boolean
  skipPermissionRedirect?: boolean // Skip redirect to /permission-denied on 403
}

interface ExtendedInternalAxiosRequestConfig extends InternalAxiosRequestConfig {
  skipAuth?: boolean
  skipAuthRedirect?: boolean
  skipPermissionRedirect?: boolean
}

interface ApiClientConfig {
  baseURL?: string
  timeout?: number
}

/** Legacy 403 permission checker hook (no longer used; kept for backward compatibility). */
// eslint-disable-next-line @typescript-eslint/no-unused-vars
export function setPermissionChecker(fn: (url: string) => boolean): void {
  // No-op: 403s are now handled inline by pages instead of global redirects
}

/**
 * If error is a 403 response, record the permission in the auth store and return defaultValue.
 * Otherwise rethrow. Use in API catch blocks for permission-gated data so safeCan() stays in sync.
 */
export function on403Return<T>(error: unknown, permission: string, defaultValue: T): T {
  const err = error as { response?: { status?: number } }
  if (err?.response?.status === 403) {
    useAuthStore().record403Permission(permission)
    return defaultValue
  }
  throw error
}

/**
 * Creates a configured Axios instance with authentication and error handling
 */
export const createApiClient = (config?: ApiClientConfig): AxiosInstance => {
  const baseURL =
    config?.baseURL ||
    import.meta.env.VITE_API_URL ||
    import.meta.env.VITE_API_BASE_URL ||
    '/api/v1'

  const client = axios.create({
    baseURL,
    timeout: config?.timeout ?? 30000,
    headers: {
      'Content-Type': 'application/json',
      Accept: 'application/json',
    },
  })

  /**
   * Request interceptor to add authentication token
   */
  const requestInterceptor = (
    config: ExtendedInternalAxiosRequestConfig,
  ): ExtendedInternalAxiosRequestConfig => {
    const token = localStorage.getItem('maagi_access_token') || localStorage.getItem('token')

    if (token && !config.skipAuth && config.headers) {
      config.headers.Authorization = `Bearer ${token}`
    }

    if (import.meta.env.DEV) {
    }

    return config
  }

  /**
   * Response interceptor for error handling and logging
   */
  const responseErrorInterceptor = (error: AxiosError): Promise<AxiosError> => {
    if (import.meta.env.DEV) {
      const method = error.config?.method?.toUpperCase() ?? 'UNKNOWN'
      const url = error.config?.url ?? 'unknown'
      const status = error.response?.status
      const message = error.response?.data || error.message

      console.error(`❌ API Error: ${method} ${url}`, { status, message })
    }

    // Handle 401 Unauthorized errors
    if (error.response?.status === 401 && !(error.config as ExtendedAxiosRequestConfig)?.skipAuthRedirect) {
      const requestUrl =
        (error.config?.baseURL ?? '') + (error.config?.url ?? '') || (error.config?.url ?? '')
      const isOwnerPortalMe = /\/owners\/me(\/|$)/.test(requestUrl)

      // Do not clear auth or redirect for /owners/me/* 401s: owner portal may return 401 when
      // user is not linked as owner; the dashboard handles that and keeps the user logged in.
      if (!isOwnerPortalMe) {
        const authKeys = [
          'maagi_access_token',
          'maagi_refresh_token',
          'maagi_user_data',
          'token',
          'refreshToken',
        ]
        authKeys.forEach((key) => {
          localStorage.removeItem(key)
        })
        if (window.location.pathname !== '/login') {
          window.location.href = '/login'
        }
      }
    }

    // Handle 403 Forbidden: reject so callers can record permission and show lock overlay. No toast — UI handles it via isDenied().
    if (error.response?.status === 403 && !(error.config as ExtendedAxiosRequestConfig)?.skipPermissionRedirect) {
      return Promise.reject(error)
    }

    return Promise.reject(error)
  }

  /**
   * Response success interceptor for logging
   */
  const responseSuccessInterceptor = (response: AxiosResponse): AxiosResponse => {
    // Intentionally minimal; add verbose logging here if needed in development.
    return response
  }

  // Register interceptors
  client.interceptors.request.use(requestInterceptor)
  client.interceptors.response.use(responseSuccessInterceptor, responseErrorInterceptor)

  return client
}

export const apiClient = createApiClient()
