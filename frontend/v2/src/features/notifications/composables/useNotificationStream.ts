import { createEventHook } from '@vueuse/core'

import { useEventStream } from '@/composables/useEventStream'

const signals = createEventHook<void>()

/**
 * For pages that also care about a new notification: they listen to the bell's
 * stream instead of opening a second one. Stops with the caller's scope.
 */
export const onNotificationSignal = (listener: () => void) => void signals.on(listener)

/** Calls `onSignal` when there may be a new notification. */
export const useNotificationStream = (onSignal: () => void) =>
  useEventStream('/realtime/sse/notifications', ['message', 'notification'], () => {
    onSignal()
    void signals.trigger()
  })
