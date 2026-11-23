/**
 * Error Handling Composable for Renter Portal
 * 
 * Provides centralized error handling, retry logic, and fallback mechanisms
 * for API failures and network issues in the renter portal.
 */

import { ref, reactive, computed } from 'vue'
import { useI18n } from 'vue-i18n'

interface ErrorState {
  hasError: boolean
  message: string | null
  code: string | null
  timestamp: string | null
  retryCount: number
  canRetry: boolean
  isCritical: boolean
}

interface RetryConfig {
  maxRetries: number
  initialDelay: number
  backoffMultiplier: number
  maxDelay: number
}

export function useErrorHandling() {
  const { t } = useI18n()
  
  // Error state management
  const errorState = reactive<ErrorState>({
    hasError: false,
    message: null,
    code: null,
    timestamp: null,
    retryCount: 0,
    canRetry: true,
    isCritical: false
  })
  
  // Retry configuration
  const retryConfig: RetryConfig = {
    maxRetries: 3,
    initialDelay: 1000,
    backoffMultiplier: 2,
    maxDelay: 10000
  }
  
  // Network connectivity
  const isOnline = ref(navigator.onLine)
  const connectionStatus = ref<'online' | 'offline' | 'slow'>('online')
  
  // Error categorization
  const errorCategories = {
    NETWORK: ['NETWORK_ERROR', 'TIMEOUT', 'CONNECTION_REFUSED'],
    AUTH: ['UNAUTHORIZED', 'FORBIDDEN', 'TOKEN_EXPIRED'],
    VALIDATION: ['BAD_REQUEST', 'VALIDATION_ERROR'],
    SERVER: ['INTERNAL_SERVER_ERROR', 'SERVICE_UNAVAILABLE', 'BAD_GATEWAY'],
    NOT_FOUND: ['NOT_FOUND', 'RESOURCE_NOT_FOUND'],
    RATE_LIMIT: ['TOO_MANY_REQUESTS', 'RATE_LIMIT_EXCEEDED']
  }
  
  // Computed properties
  const errorType = computed(() => {
    if (!errorState.code) return null
    
    for (const [category, codes] of Object.entries(errorCategories)) {
      if (codes.includes(errorState.code)) return category
    }
    return 'UNKNOWN'
  })
  
  const shouldShowRetryButton = computed(() => {
    return errorState.hasError && 
           errorState.canRetry && 
           errorState.retryCount < retryConfig.maxRetries &&
           !['AUTH', 'VALIDATION'].includes(errorType.value || '')
  })
  
  const errorDisplayMessage = computed(() => {
    if (!errorState.hasError) return null
    
    // Use i18n for user-friendly error messages
    switch (errorType.value) {
      case 'NETWORK':
        return isOnline.value 
          ? t('errors.network.connectionIssue')
          : t('errors.network.offline')
      case 'AUTH':
        return t('errors.auth.sessionExpired')
      case 'VALIDATION':
        return t('errors.validation.invalidData')
      case 'SERVER':
        return t('errors.server.temporaryIssue')
      case 'NOT_FOUND':
        return t('errors.notFound.resourceNotFound')
      case 'RATE_LIMIT':
        return t('errors.rateLimit.tooManyRequests')
      default:
        return errorState.message || t('errors.general.unknownError')
    }
  })
  
  // Network monitoring
  const setupNetworkMonitoring = () => {
    const updateOnlineStatus = () => {
      isOnline.value = navigator.onLine
      connectionStatus.value = navigator.onLine ? 'online' : 'offline'
    }
    
    window.addEventListener('online', updateOnlineStatus)
    window.addEventListener('offline', updateOnlineStatus)
    
    // Connection speed estimation
    if ('connection' in navigator) {
      const connection = (navigator as any).connection
      if (connection) {
        const updateConnectionStatus = () => {
          if (!navigator.onLine) {
            connectionStatus.value = 'offline'
          } else if (connection.effectiveType === 'slow-2g' || connection.effectiveType === '2g') {
            connectionStatus.value = 'slow'
          } else {
            connectionStatus.value = 'online'
          }
        }
        
        connection.addEventListener('change', updateConnectionStatus)
        updateConnectionStatus()
      }
    }
    
    return () => {
      window.removeEventListener('online', updateOnlineStatus)
      window.removeEventListener('offline', updateOnlineStatus)
    }
  }
  
  // Error handling functions
  const handleError = (error: any, context?: string) => {
    console.error(`Error in ${context || 'unknown context'}:`, error)
    
    // Extract error information
    const message = error?.message || 'Unknown error occurred'
    let code = error?.code || error?.response?.status?.toString() || 'UNKNOWN'
    
    // Map HTTP status codes to error codes
    if (error?.response?.status) {
      const status = error.response.status
      switch (status) {
        case 401:
          code = 'UNAUTHORIZED'
          break
        case 403:
          code = 'FORBIDDEN'
          break
        case 404:
          code = 'NOT_FOUND'
          break
        case 429:
          code = 'TOO_MANY_REQUESTS'
          break
        case 500:
          code = 'INTERNAL_SERVER_ERROR'
          break
        case 502:
          code = 'BAD_GATEWAY'
          break
        case 503:
          code = 'SERVICE_UNAVAILABLE'
          break
        default:
          code = `HTTP_${status}`
      }
    }
    
    // Network-specific errors
    if (error?.code === 'NETWORK_ERROR' || !navigator.onLine) {
      code = 'NETWORK_ERROR'
    }
    
    // Update error state
    errorState.hasError = true
    errorState.message = message
    errorState.code = code
    errorState.timestamp = new Date().toISOString()
    errorState.isCritical = ['AUTH', 'SERVER'].includes(errorType.value || '')
    errorState.canRetry = !['AUTH', 'VALIDATION'].includes(errorType.value || '')
  }
  
  const clearError = () => {
    errorState.hasError = false
    errorState.message = null
    errorState.code = null
    errorState.timestamp = null
    errorState.retryCount = 0
    errorState.canRetry = true
    errorState.isCritical = false
  }
  
  // Retry with exponential backoff
  const retry = async (operation: () => Promise<any>, context?: string): Promise<any> => {
    const delay = Math.min(
      retryConfig.initialDelay * Math.pow(retryConfig.backoffMultiplier, errorState.retryCount),
      retryConfig.maxDelay
    )
    
    // Wait before retry
    await new Promise(resolve => setTimeout(resolve, delay))
    
    try {
      errorState.retryCount++
      const result = await operation()
      clearError() // Clear error on success
      return result
    } catch (error) {
      if (errorState.retryCount >= retryConfig.maxRetries) {
        errorState.canRetry = false
      }
      handleError(error, context)
      throw error
    }
  }
  
  // Resilient API call wrapper
  const withErrorHandling = async <T>(
    operation: () => Promise<T>,
    context?: string,
    fallbackValue?: T
  ): Promise<T | undefined> => {
    try {
      clearError()
      return await operation()
    } catch (error) {
      handleError(error, context)
      
      // Auto-retry for retryable errors
      if (shouldShowRetryButton.value && errorState.retryCount === 0) {
        try {
          return await retry(operation, context)
        } catch (retryError) {
          // If retry fails, continue with fallback logic
        }
      }
      
      // Return fallback value if provided
      if (fallbackValue !== undefined) {
        console.warn(`Using fallback value for ${context}`)
        return fallbackValue
      }
      
      // For critical errors, re-throw
      if (errorState.isCritical) {
        throw error
      }
      
      return undefined
    }
  }
  
  // Graceful degradation helpers
  const withFallback = <T>(primary: T | null | undefined, fallback: T): T => {
    return primary ?? fallback
  }
  
  const isFunctionalityAvailable = (requiredAPIs: string[]): boolean => {
    // Check if core functionality is available
    // This could be enhanced to check specific API endpoints
    return isOnline.value && !errorState.isCritical
  }
  
  return {
    // State
    errorState,
    isOnline,
    connectionStatus,
    
    // Computed
    errorType,
    shouldShowRetryButton,
    errorDisplayMessage,
    
    // Methods
    handleError,
    clearError,
    retry,
    withErrorHandling,
    withFallback,
    isFunctionalityAvailable,
    setupNetworkMonitoring,
    
    // Configuration
    retryConfig
  }
}

// Error boundary composable for components
export function useErrorBoundary() {
  const { handleError, clearError, errorState } = useErrorHandling()
  
  const catchError = (error: any, context?: string) => {
    handleError(error, context)
    
    // Log to external service if available
    if (process.env.NODE_ENV === 'production') {
      // Could integrate with Sentry, LogRocket, etc.
      console.error('Production error:', { error, context, timestamp: new Date().toISOString() })
    }
  }
  
  return {
    catchError,
    clearError,
    errorState
  }
}