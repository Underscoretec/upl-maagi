import { ref } from 'vue'

import { useAuthStore } from '../store'

/**
 * Sign out after a confirmation. `ask` opens the dialog; `confirm` signs out
 * (the session watcher in features/auth/session.ts then goes to login). While
 * it runs the dialog stays open and locked, so it cannot be sent twice.
 */
export function useSignOut() {
  const auth = useAuthStore()
  const confirming = ref(false)
  const pending = ref(false)

  function ask() {
    confirming.value = true
  }

  function cancel() {
    if (!pending.value) confirming.value = false
  }

  async function confirm() {
    if (pending.value) return
    pending.value = true
    try {
      await auth.logout()
    } finally {
      pending.value = false
      confirming.value = false
    }
  }

  return { confirming, pending, ask, cancel, confirm }
}
