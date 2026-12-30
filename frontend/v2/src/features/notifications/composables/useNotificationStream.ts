import { useEventStream } from '@/composables/useEventStream'

/** Calls `onSignal` when there may be a new notification. */
export const useNotificationStream = (onSignal: () => void) =>
  useEventStream('/realtime/sse/notifications', ['message', 'notification'], onSignal)
