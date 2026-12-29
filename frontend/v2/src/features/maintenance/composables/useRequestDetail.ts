import { computed, toValue, type MaybeRefOrGetter } from 'vue'
import { useQuery } from '@tanstack/vue-query'

import { ApiError, isApiError } from '@/lib/api'
import { isClosed } from '../requests/display'
import { getRequest, getTransitions, requestKeys } from '../requests/api'
import { requestLoadErrorKey } from '../requests/errors'
import { REQUEST_ACTIONS } from '../requests/types'

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i

/** One request and what may be done with it. */
export function useRequestDetail(id: MaybeRefOrGetter<string>) {
  /** Anything else is never put in a URL: it is simply not found. */
  const valid = () => UUID.test(toValue(id))

  const query = useQuery({
    queryKey: computed(() => requestKeys.detail(toValue(id))),
    queryFn: ({ signal }) => {
      if (!valid()) throw new ApiError(404, 'not_found', 'No such maintenance request')
      return getRequest(toValue(id), signal)
    },
    retry: false,
  })
  const request = computed(() => query.data.value)
  const transitions = useQuery({
    queryKey: computed(() => requestKeys.transitions(toValue(id))),
    queryFn: ({ signal }) => getTransitions(toValue(id), signal),
    enabled: computed(() => !!request.value),
  })

  const offered = computed(() =>
    request.value && !isClosed(request.value.status) ? (transitions.data.value ?? []) : [],
  )

  return {
    query,
    request,
    transitions,
    actions: computed(() => REQUEST_ACTIONS.filter((action) => offered.value.includes(action))),
    loadErrorKey: computed(() =>
      !request.value && query.error.value ? requestLoadErrorKey(query.error.value) : '',
    ),
    canRetry: computed(() => {
      const error = query.error.value
      return !(isApiError(error) && [400, 403, 404].includes(error.status))
    }),
  }
}
