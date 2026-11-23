import { ref, readonly } from 'vue'

export type ToastType = 'success' | 'error' | 'info' | 'warning'

export interface ToastAction {
  label: string
  onClick: () => void
}

export interface ToastOptions {
  title?: string
  duration?: number
  action?: ToastAction
}

export interface Toast {
  id: string
  message: string
  type: ToastType
  duration?: number
  title?: string
  action?: ToastAction
}

const toasts = ref<Toast[]>([])
let nextId = 0

export function useToast() {
  const show = (message: string, type: ToastType = 'info', options?: ToastOptions) => {
    // Deduplicate: if an identical toast (same message + type) is already visible, skip
    const duplicate = toasts.value.find(t => t.message === message && t.type === type)
    if (duplicate) return duplicate.id

    const id = `toast-${nextId++}`
    const toast: Toast = {
      id,
      message,
      type,
      title: options?.title,
      duration: options?.duration || 5000,
      action: options?.action
    }

    toasts.value.push(toast)

    // Auto-remove after duration
    if (toast.duration && toast.duration > 0) {
      setTimeout(() => {
        remove(id)
      }, toast.duration)
    }

    return id
  }

  const remove = (id: string) => {
    const index = toasts.value.findIndex(t => t.id === id)
    if (index > -1) {
      toasts.value.splice(index, 1)
    }
  }

  const success = (message: string, title?: string, options?: ToastOptions) => {
    return show(message, 'success', { ...options, title: title || options?.title })
  }

  const error = (message: string, title?: string, options?: ToastOptions) => {
    return show(message, 'error', { duration: 7000, ...options, title: title || options?.title })
  }

  const warning = (message: string, title?: string, options?: ToastOptions) => {
    return show(message, 'warning', { duration: 6000, ...options, title: title || options?.title })
  }

  const info = (message: string, title?: string, options?: ToastOptions) => {
    return show(message, 'info', { ...options, title: title || options?.title })
  }

  const clear = () => {
    toasts.value = []
  }

  return {
    toasts: readonly(toasts),
    show,
    remove,
    success,
    error,
    warning,
    info,
    clear
  }
}
