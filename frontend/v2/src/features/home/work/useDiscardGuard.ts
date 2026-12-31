import { ref, watch, type Ref } from 'vue'

import { useLeaveGuard } from '@/composables/useLeaveGuard'

/**
 * A form dialog that asks before unsaved input is lost, on closing or leaving
 * the page. Render ConfirmLeaveDialog with `asking`, `stay` and `discard`, and
 * call `release` once saved.
 */
export function useDiscardGuard(isDirty: Ref<boolean>, close: () => void, saving: Ref<boolean>) {
  const dirty = ref(false)
  watch(isDirty, (value) => {
    dirty.value = value
  })
  const guard = useLeaveGuard(dirty)
  const closing = ref(false)

  return {
    asking: () => closing.value || guard.open.value,
    release: guard.release,
    requestClose() {
      if (saving.value) return
      if (dirty.value) closing.value = true
      else close()
    },
    discard() {
      if (guard.open.value) guard.leave()
      else {
        guard.release()
        close()
      }
    },
    stay() {
      closing.value = false
      guard.stay()
    },
  }
}
