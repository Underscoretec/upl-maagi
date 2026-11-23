/**
 * useEventBus Composable
 *
 * Vue composable for easy event bus integration in components
 */

import { onUnmounted, type Ref } from 'vue'
import { eventBus, type ApplicationEvents } from '@/utils/event-bus'
import type { UnsubscribeFunction } from '@/utils/event-bus'

/**
 * Composable for event-driven architecture
 *
 * @example
 * ```vue
 * <script setup>
 * import { useEventBus } from '@/composables/useEventBus'
 *
 * const { on, emit, once } = useEventBus()
 *
 * on('property:created', (payload) => {
 * })
 *
 * emit('property:created', { propertyId: '123', property: {} })
 * </script>
 * ```
 */
export function useEventBus() {
  const subscriptions: UnsubscribeFunction[] = []

  /**
   * Subscribe to an event
   * Automatically unsubscribes when component is unmounted
   */
  function on<T extends keyof ApplicationEvents>(
    event: T,
    handler: (payload: ApplicationEvents[T]) => void,
  ): UnsubscribeFunction {
    const unsubscribe = eventBus.on(event, handler)
    subscriptions.push(unsubscribe)
    return unsubscribe
  }

  /**
   * Subscribe to an event once
   */
  function once<T extends keyof ApplicationEvents>(
    event: T,
    handler: (payload: ApplicationEvents[T]) => void,
  ): UnsubscribeFunction {
    const unsubscribe = eventBus.once(event, handler)
    subscriptions.push(unsubscribe)
    return unsubscribe
  }

  /**
   * Emit an event
   */
  function emit<T extends keyof ApplicationEvents>(event: T, payload: ApplicationEvents[T]): void {
    eventBus.emit(event, payload)
  }

  /**
   * Unsubscribe from an event
   */
  function off<T extends keyof ApplicationEvents>(
    event: T,
    handler: (payload: ApplicationEvents[T]) => void,
  ): void {
    eventBus.off(event, handler as (payload: ApplicationEvents[T]) => void)
  }

  /**
   * Wait for an event (returns a promise that resolves when event is emitted)
   */
  function waitFor<T extends keyof ApplicationEvents>(
    event: T,
    timeout?: number,
  ): Promise<ApplicationEvents[T]> {
    return new Promise((resolve, reject) => {
      let cleanup: UnsubscribeFunction | null = null

      const timer = timeout
        ? setTimeout(() => {
            if (cleanup) cleanup()
            reject(new Error(`Event ${String(event)} timed out after ${timeout}ms`))
          }, timeout)
        : null

      cleanup = once(event, (payload) => {
        if (timer) clearTimeout(timer)
        resolve(payload)
      }) as UnsubscribeFunction

      subscriptions.push(cleanup)
    })
  }

  // Cleanup on unmount
  onUnmounted(() => {
    subscriptions.forEach((unsubscribe) => unsubscribe())
    subscriptions.length = 0
  })

  return {
    on,
    once,
    emit,
    off,
    waitFor,
  }
}

/**
 * Composable for reactive event state
 * Updates a ref when an event is emitted
 *
 * @example
 * ```vue
 * <script setup>
 * import { ref } from 'vue'
 * import { useReactiveEvent } from '@/composables/useEventBus'
 *
 * const lastProperty = ref(null)
 * useReactiveEvent('property:created', lastProperty, (payload) => payload.property)
 * </script>
 * ```
 */
export function useReactiveEvent<T extends keyof ApplicationEvents, R>(
  event: T,
  ref: Ref<R | null>,
  transform?: (payload: ApplicationEvents[T]) => R,
) {
  const { on } = useEventBus()

  on(event, (payload) => {
    ref.value = transform ? transform(payload) : (payload as unknown as R)
  })
}
