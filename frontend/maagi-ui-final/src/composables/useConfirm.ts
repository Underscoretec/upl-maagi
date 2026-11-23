import { ref } from 'vue'
import { useTranslation } from 'i18next-vue'
import type { ConfirmationType } from '@/components/ui/ConfirmationDialog.vue'

interface ConfirmOptions {
  title?: string
  message: string
  type?: ConfirmationType
  confirmText?: string
  cancelText?: string
}

export function useConfirm() {
  const { t } = useTranslation()
  const isOpen = ref(false)
  const options = ref<ConfirmOptions>({
    message: '',
    type: 'default',
  })
  let resolvePromise: ((value: boolean) => void) | null = null

  const confirm = (opts: ConfirmOptions): Promise<boolean> => {
    return new Promise((resolve) => {
      options.value = {
        title: opts.title || t('common.confirmAction', 'Confirm Action'),
        message: opts.message,
        type: opts.type || 'default',
        confirmText: opts.confirmText || t('common.buttons.confirm', 'Confirm'),
        cancelText: opts.cancelText || t('common.buttons.cancel', 'Cancel'),
      }
      resolvePromise = resolve
      isOpen.value = true
    })
  }

  const handleConfirm = () => {
    if (resolvePromise) {
      resolvePromise(true)
      resolvePromise = null
    }
    isOpen.value = false
  }

  const handleCancel = () => {
    if (resolvePromise) {
      resolvePromise(false)
      resolvePromise = null
    }
    isOpen.value = false
  }

  return {
    isOpen,
    options,
    confirm,
    handleConfirm,
    handleCancel,
  }
}

// Global confirm instance
let globalConfirmInstance: ReturnType<typeof useConfirm> | null = null

export function getGlobalConfirm() {
  if (!globalConfirmInstance) {
    globalConfirmInstance = useConfirm()
  }
  return globalConfirmInstance
}

// Convenience function for simple confirmations
export async function confirmAction(
  message: string,
  options?: {
    title?: string
    type?: ConfirmationType
    confirmText?: string
    cancelText?: string
  },
): Promise<boolean> {
  const confirm = getGlobalConfirm()
  return confirm.confirm({
    message,
    ...options,
  })
}

