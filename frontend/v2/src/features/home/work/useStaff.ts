import { computed } from 'vue'
import { useQuery } from '@tanstack/vue-query'

import { useAuthStore } from '@/features/auth/store'
import { listAssignees, workKeys } from './api'

/** Who a task can be given to: me first, then every other user of the agency. */
export function useStaff(meLabel: () => string) {
  const auth = useAuthStore()
  const users = useQuery({
    queryKey: workKeys.assignees(),
    queryFn: ({ signal }) => listAssignees(signal),
  })
  const myId = auth.user?.id ?? ''
  const options = computed(() => [
    { value: myId, label: meLabel() },
    ...(users.data.value?.people ?? [])
      .filter((person) => person.id !== myId)
      .map((person) => ({ value: person.id, label: person.name })),
  ])
  return {
    myId,
    options,
    failed: computed(() => users.isError.value),
    incomplete: computed(() => !!users.data.value?.incomplete),
  }
}
