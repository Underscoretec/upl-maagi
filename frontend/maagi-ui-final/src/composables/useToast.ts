import { toast as sonner } from 'vue-sonner'
import { useTranslation } from 'i18next-vue'

export type ToastType = 'success' | 'error' | 'warning' | 'info' | 'default'

interface ToastOptions {
  timeout?: number
  duration?: number
  onClose?: () => void
  onClick?: () => void
  description?: string
}

/**
 * Toast composable powered by vue-sonner
 */
export function useToast() {
  const { t } = useTranslation()

  const resolve = (message: string | { key: string; fallback: string; params?: Record<string, any> }): string => {
    if (typeof message === 'object' && 'key' in message) {
      try {
        const result = t(message.key, message.params)
        if (typeof result === 'object' && result !== null) return message.fallback
        return result || message.fallback
      } catch {
        return message.fallback
      }
    }
    return message
  }

  type Msg = string | { key: string; fallback: string; params?: Record<string, any> }

  const show = (type: ToastType, message: Msg, options?: ToastOptions) => {
    const text = resolve(message)
    const dur = options?.duration ?? options?.timeout ?? (type === 'error' ? 4000 : 3000)
    const opts = { duration: dur, description: options?.description }

    switch (type) {
      case 'success': return sonner.success(text, opts)
      case 'error':   return sonner.error(text, opts)
      case 'warning': return sonner.warning(text, opts)
      case 'info':    return sonner.info(text, opts)
      default:        return sonner(text, opts)
    }
  }

  return {
    toast: show,
    success: (msg: Msg, opts?: ToastOptions) => show('success', msg, opts),
    error:   (msg: Msg, opts?: ToastOptions) => show('error', msg, { ...opts, duration: opts?.duration ?? opts?.timeout ?? 4000 }),
    warning: (msg: Msg, opts?: ToastOptions) => show('warning', msg, opts),
    info:    (msg: Msg, opts?: ToastOptions) => show('info', msg, opts),
    dismiss: (id?: string | number) => { id !== undefined ? sonner.dismiss(id) : sonner.dismiss() },
    clear:   () => sonner.dismiss(),
    dismissAll: () => sonner.dismiss(),
  }
}
