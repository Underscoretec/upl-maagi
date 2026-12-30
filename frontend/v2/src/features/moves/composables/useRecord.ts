import { useMutation, useQueryClient } from '@tanstack/vue-query'

import { useToast } from '@/composables/useToast'
import { moveKeys } from '../api'

/**
 * Adds an entry to one of the handover's logs. An entry cannot be removed, so
 * one is sent at a time and, whatever the answer, the log is read again: after
 * a lost connection it says whether the entry arrived.
 */
export function useRecord<T>(options: {
  moveId: () => string
  send: (values: T) => Promise<unknown>
  added: () => void
  message: () => string
}) {
  const queryClient = useQueryClient()
  const toast = useToast()
  const mutation = useMutation({
    mutationFn: options.send,
    onSuccess: () => {
      options.added()
      toast.success(options.message())
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey: moveKeys.detail(options.moveId()) }),
  })
  function add(values: T) {
    if (!mutation.isPending.value) mutation.mutate(values)
  }
  return { add, busy: mutation.isPending, error: mutation.error }
}
