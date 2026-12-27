import { onScopeDispose, readonly, shallowRef, watch } from 'vue'
import { useDocumentVisibility } from '@vueuse/core'

import { useAuthStore } from '@/features/auth/store'
import { api, isApiError } from '@/lib/api'
import { createEventParser } from '../sse'

const PATH = '/realtime/sse/notifications'
/** Event names that can mean a new notification (heartbeats are ignored). */
const SIGNALS = ['message', 'notification']
const FIRST_RETRY_MS = 2_000
export const MAX_RETRY_MS = 60_000
/** A connection that lasted this long was healthy: retry quickly again. */
const HEALTHY_MS = 30_000

function wait(ms: number, signal: AbortSignal) {
  return new Promise<void>((resolve) => {
    const timer = setTimeout(resolve, ms)
    signal.addEventListener('abort', () => {
      clearTimeout(timer)
      resolve()
    })
  })
}

/**
 * Keeps one notification stream open while the tab is visible and signed in,
 * and calls `onSignal` when something may have changed. Call it once per page.
 */
export function useNotificationStream(onSignal: () => void) {
  const auth = useAuthStore()
  const visibility = useDocumentVisibility()
  const connected = shallowRef(false)

  let controller: AbortController | null = null
  /** The server will not serve this user a stream: polling is all there is. */
  let refused = false
  /** Something may have been missed since the last connection. */
  let missed = false

  async function read(body: ReadableStream<Uint8Array>, signal: AbortSignal) {
    const reader = body.getReader()
    const cancel = () => void reader.cancel().catch(() => {})
    signal.addEventListener('abort', cancel)
    const decoder = new TextDecoder()
    const parse = createEventParser((name) => {
      if (SIGNALS.includes(name)) onSignal()
    })
    try {
      while (!signal.aborted) {
        const { done, value } = await reader.read()
        if (done) return
        parse(decoder.decode(value, { stream: true }))
      }
    } finally {
      signal.removeEventListener('abort', cancel)
      cancel()
    }
  }

  async function run(signal: AbortSignal) {
    let failures = 0
    while (!signal.aborted) {
      const startedAt = Date.now()
      let busy = false
      try {
        const body = await api.stream(PATH, { signal })
        if (signal.aborted) return void body?.cancel()
        if (body) {
          connected.value = true
          if (missed) onSignal()
          missed = true
          await read(body, signal)
        }
      } catch (error) {
        if (signal.aborted) return
        const status = isApiError(error) ? error.status : undefined
        if (status === 401 || status === 403 || status === 404) {
          refused = true
          return
        }
        busy = status === 429
      }
      // An aborted run must not overwrite the state of the one that replaced it.
      if (signal.aborted) return
      connected.value = false
      failures = Date.now() - startedAt >= HEALTHY_MS ? 0 : failures + 1
      const delay = busy ? MAX_RETRY_MS : Math.min(FIRST_RETRY_MS * 2 ** failures, MAX_RETRY_MS)
      // Spread out, so a server restart is not answered by every tab at once.
      await wait(delay * (0.8 + Math.random() * 0.4), signal)
    }
  }

  function stop() {
    controller?.abort()
    controller = null
    connected.value = false
  }

  watch(
    [visibility, () => auth.isAuthenticated, () => auth.user?.agencyId],
    ([visible, signedIn]) => {
      stop()
      if (visible === 'hidden' || !signedIn || refused) return
      controller = new AbortController()
      void run(controller.signal)
    },
    { immediate: true },
  )
  onScopeDispose(stop)

  return { connected: readonly(connected) }
}
