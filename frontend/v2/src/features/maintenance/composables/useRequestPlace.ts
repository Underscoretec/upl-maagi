import { computed, type Ref } from 'vue'
import { useQuery } from '@tanstack/vue-query'

import { listLeases } from '@/features/leases/api'
import { getProperty } from '@/features/properties/api'
import type { RequestDetail } from '../requests/types'

/**
 * The property and lease behind a request. Both are extras: when one cannot be
 * read (or the role may not), the card shows what the request itself says.
 */
export function useRequestPlace(request: Ref<RequestDetail | undefined>) {
  const propertyId = computed(() => request.value?.propertyId ?? '')
  const property = useQuery({
    queryKey: computed(() => ['maintenance', 'place', 'property', propertyId.value]),
    queryFn: ({ signal }) => getProperty(propertyId.value, signal),
    enabled: computed(() => !!propertyId.value),
    retry: false,
  })

  const leases = useQuery({
    queryKey: computed(() => ['maintenance', 'place', 'leases', request.value?.property]),
    queryFn: ({ signal }) =>
      listLeases({ page: 1, status: 'active', search: request.value!.property }, signal),
    enabled: computed(() => !!request.value?.property),
    retry: false,
  })
  /** The lease of the request's unit, else of its requester. Never just any lease. */
  const lease = computed(() => {
    const current = request.value
    if (!current) return undefined
    return leases.data.value?.items.find(
      (item) =>
        item.property_id === current.propertyId &&
        (current.unitId
          ? item.unit_id === current.unitId
          : !!current.requester && item.renter_name === current.requester),
    )
  })

  return { property: computed(() => property.data.value), lease }
}
