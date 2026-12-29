import { onBeforeUnmount, watch, type Ref } from 'vue'

export const POLL_EVERY_MS = 10_000
export const POLL_FOR_MS = 120_000

/**
 * Fallback when the live stream is down: while something is being read from the DGI, refreshes every 10 seconds
 * for up to 2 minutes from when it started. Does nothing while the stream is connected.
 */
export function useReadingPoll(reading: Ref<boolean>, live: Ref<boolean>, refresh: () => void | Promise<void>) {
  let timer: ReturnType<typeof setInterval> | undefined
  let startedAt = 0

  function stop(): void {
    if (timer) clearInterval(timer)
    timer = undefined
    startedAt = 0
  }

  function start(): void {
    if (timer) return
    startedAt = Date.now()
    timer = setInterval(() => {
      if (Date.now() - startedAt >= POLL_FOR_MS || !reading.value || live.value) return stop()
      void refresh()
    }, POLL_EVERY_MS)
  }

  watch(
    [reading, live],
    ([isReading, isLive]) => {
      if (isReading && !isLive) start()
      else stop()
    },
    { immediate: true }
  )
  onBeforeUnmount(stop)
}
