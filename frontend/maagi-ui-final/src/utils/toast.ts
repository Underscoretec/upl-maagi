import { toast as sonner } from 'vue-sonner'
import i18next from 'i18next'

/**
 * Helper to get translated message using i18next directly
 */
export const getTranslatedMessage = (key: string, fallback: string, params?: Record<string, any>): string => {
  try {
    if (!i18next.isInitialized) return fallback
    const result = i18next.t(key, params || {})
    if (typeof result === 'object' && result !== null) return fallback
    if (result === key && key !== fallback) return fallback
    return result || fallback
  } catch {
    return fallback
  }
}

interface TranslatedMessage {
  key: string
  fallback: string
  params?: Record<string, any>
}

type ToastMessage = string | TranslatedMessage

function resolve(message: ToastMessage): string {
  return typeof message === 'object' && 'key' in message
    ? getTranslatedMessage(message.key, message.fallback, message.params)
    : message
}

/**
 * Toast helper powered by vue-sonner
 */
export const toast = {
  success: (message: ToastMessage, options?: any) => {
    return sonner.success(resolve(message), { duration: 3000, ...options })
  },
  error: (message: ToastMessage, options?: any) => {
    return sonner.error(resolve(message), { duration: 4000, ...options })
  },
  warning: (message: ToastMessage, options?: any) => {
    return sonner.warning(resolve(message), { duration: 3000, ...options })
  },
  info: (message: ToastMessage, options?: any) => {
    return sonner.info(resolve(message), { duration: 3000, ...options })
  },
  dismiss: (id?: string | number) => {
    if (id !== undefined) return sonner.dismiss(id)
    return sonner.dismiss()
  },
  clear: () => sonner.dismiss(),
}
