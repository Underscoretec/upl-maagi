import { onBeforeUnmount, onMounted, ref, type Ref } from 'vue'
import {
  onBeforeRouteLeave,
  onBeforeRouteUpdate,
  useRouter,
  type RouteLocationNormalized,
  type RouteLocationRaw,
} from 'vue-router'

/**
 * Ask before leaving a form with unsaved changes (docs/DEVELOPMENT_GUIDE.md §9):
 * in-app navigation opens a confirmation (render ConfirmLeaveDialog with
 * `open`, `stay` and `leave`); closing or reloading the tab uses the browser's
 * own prompt. Call `release()` once the form is saved, so leaving is free.
 *
 * A change within the same route (a tab in the query) does not leave it: pass
 * `asksOnUpdate` when such a change also takes the form away.
 */
export function useLeaveGuard(
  dirty: Ref<boolean>,
  options: {
    asksOnUpdate?: (to: RouteLocationNormalized, from: RouteLocationNormalized) => boolean
  } = {},
) {
  const router = useRouter()
  const open = ref(false)
  let pending: RouteLocationRaw | null = null
  let released = false

  function ask(to: RouteLocationNormalized) {
    if (released || !dirty.value) return true
    pending = to.fullPath
    open.value = true
    return false
  }
  onBeforeRouteLeave(ask)
  const { asksOnUpdate } = options
  if (asksOnUpdate) onBeforeRouteUpdate((to, from) => !asksOnUpdate(to, from) || ask(to))

  function onBeforeUnload(event: BeforeUnloadEvent) {
    if (released || !dirty.value) return
    event.preventDefault()
    // Older browsers show the prompt only when returnValue is set.
    event.returnValue = ''
  }
  onMounted(() => window.addEventListener('beforeunload', onBeforeUnload))
  onBeforeUnmount(() => window.removeEventListener('beforeunload', onBeforeUnload))

  return {
    /** The confirmation is showing. */
    open,
    /** Stay on the form. */
    stay() {
      open.value = false
      pending = null
    },
    /** Discard the changes and go where the user was going. */
    leave() {
      open.value = false
      released = true
      if (pending) void router.push(pending)
    },
    /** Saved: no more questions. */
    release() {
      released = true
    },
  }
}
