import { watch, type WatchSource } from 'vue'
import { toast } from 'vue-sonner'

/**
 * The one way the app shows a toast. Messages are already translated and are
 * shown as text, never as HTML.
 *
 *   const toast = useToast()
 *   toast.success(t('account.profile.saved'))
 */
type Kind = 'success' | 'warning' | 'error'
export type ToastOptions = NonNullable<Parameters<typeof toast.success>[1]>

function show(kind: Kind, message: string, options: ToastOptions = {}) {
  // A problem stays until the user closes it; a success goes away by itself.
  const duration = kind === 'success' ? 5000 : Infinity
  toast[kind](message, { duration, ...options })
}

/** What a page's own notice state looks like as a toast. */
export type Notice = ToastOptions & { message: string; kind?: Kind }

/**
 * Show a page's notice state as a toast each time it is set. The page keeps
 * its state; `clear` resets it when the toast goes, so the same notice can
 * show again. Call in setup.
 */
function follow<T>(
  source: WatchSource<T>,
  render: (value: NonNullable<T>) => Notice,
  clear?: () => void,
) {
  watch(
    source,
    (value) => {
      if (!value) return
      const { message, kind = 'success', ...options } = render(value)
      show(kind, message, {
        ...options,
        ...(clear && { onDismiss: clear, onAutoClose: clear }),
      })
    },
    { immediate: true },
  )
}

export function useToast() {
  return {
    follow,
    show,
    success: (message: string, options?: ToastOptions) => show('success', message, options),
    warning: (message: string, options?: ToastOptions) => show('warning', message, options),
    error: (message: string, options?: ToastOptions) => show('error', message, options),
    /** Close every toast. */
    clear: () => {
      toast.dismiss()
    },
  }
}

/** For dialogs and sheets: using a toast on top of one must not close it. */
export function keepOpenOnToast(event: Event) {
  const target = event.target
  if (target instanceof Element && target.closest('[data-sonner-toaster]')) event.preventDefault()
}
