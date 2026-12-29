import { computed, ref } from 'vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'

import { useToast } from '@/composables/useToast'
import { isApiError } from '@/lib/api'
import { maintenanceKeys } from '../api'
import { getTransitions } from '../requests/api'
import { requestActionErrorKey } from '../requests/errors'
import type { RequestAction } from '../requests/types'

/**
 * One change to a request, as every action dialog sends it: after a refusal it
 * checks whether the request moved on (then it cannot be sent again), and the
 * page behind is re-read either way.
 */
export function useRequestChange<T>(options: {
  id: string
  action: RequestAction
  send: (values: T) => Promise<unknown>
  done: () => string
  onDone: () => void
}) {
  const toast = useToast()
  const queryClient = useQueryClient()
  const moved = ref(false)

  const mutation = useMutation({
    mutationFn: async (values: T) => {
      try {
        await options.send(values)
      } catch (error) {
        if (isApiError(error) && (error.status === 400 || error.status === 409)) {
          const allowed = await getTransitions(options.id).catch(() => null)
          moved.value = !!allowed && !allowed.includes(options.action)
        }
        throw error
      }
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: maintenanceKeys.all })
      toast.success(options.done())
      options.onDone()
    },
    onError: () => queryClient.invalidateQueries({ queryKey: maintenanceKeys.all }),
  })

  const errorKey = computed(() => {
    if (moved.value) return 'maintenance.requests.action.errors.changed'
    return mutation.error.value ? requestActionErrorKey(mutation.error.value) : ''
  })
  const pending = computed(() => mutation.isPending.value)

  function send(values: T) {
    if (!pending.value && !moved.value) mutation.mutate(values)
  }

  return { send, pending, moved, errorKey }
}
