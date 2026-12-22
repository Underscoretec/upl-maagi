import { computed, toValue, type MaybeRefOrGetter } from 'vue'
import { useQuery } from '@tanstack/vue-query'

import { getPropertyUnitStats, propertyKeys } from '../api'
import type { ApiProperty, ApiUnit } from '../types'
import { resolveOccupancy } from './occupancy'

/**
 * The detail page's occupancy: GET /properties/{id}/units/stats, with the
 * fallbacks of resolveOccupancy when it has nothing to say. The request waits
 * for the property (no request for an id that may not exist), is cached per
 * property, and is refreshed with the other property queries when units
 * change. A failure (no access, offline, 5xx) is not an error on the page: the
 * card falls back, and a 4xx is not retried (lib/query.ts).
 */
export function usePropertyOccupancy(
  propertyId: MaybeRefOrGetter<string>,
  property: MaybeRefOrGetter<ApiProperty | undefined>,
  units: MaybeRefOrGetter<readonly ApiUnit[] | undefined>,
) {
  const stats = useQuery({
    queryKey: computed(() => propertyKeys.unitStats(toValue(propertyId))),
    queryFn: ({ signal }) => getPropertyUnitStats(toValue(propertyId), signal),
    enabled: computed(() => !!toValue(property)),
  })

  const occupancy = computed(() =>
    resolveOccupancy({
      property: toValue(property),
      stats: stats.data.value,
      units: toValue(units),
      loading: stats.isLoading.value,
    }),
  )

  return { occupancy, stats }
}
