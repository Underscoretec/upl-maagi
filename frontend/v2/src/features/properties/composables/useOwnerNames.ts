import { computed, type MaybeRefOrGetter, toValue } from 'vue'
import { useQueries, useQuery } from '@tanstack/vue-query'

import { getOwner, listOwnerDirectory, ownerKeys } from '@/features/owners/api'
import { ownerDisplayName } from '@/features/owners/display'

/** Owner names change rarely: one directory request serves the whole session for a while. */
const STALE = 5 * 60_000

/**
 * Owner names for the properties list, whose rows carry only owner_id
 * (GET /properties sends no name yet).
 *
 * One request loads the agency's first 100 owners: the owner filter's choices
 * and, for most agencies, every name. Owners beyond those are fetched one by
 * one, only for the ids on screen.
 */
export function useOwnerNames(ownerIds: MaybeRefOrGetter<readonly string[]>) {
  const directory = useQuery({
    queryKey: ownerKeys.directory(),
    queryFn: ({ signal }) => listOwnerDirectory(signal),
    staleTime: STALE,
  })

  const known = computed(
    () =>
      new Map((directory.data.value?.items ?? []).map((o) => [o.id, ownerDisplayName(o)] as const)),
  )

  // Only once the directory answered, and only for ids it does not have.
  const missing = computed(() =>
    directory.isSuccess.value
      ? [...new Set(toValue(ownerIds))].filter((id) => id && !known.value.has(id))
      : [],
  )

  const details = useQueries({
    queries: computed(() =>
      missing.value.map((id) => ({
        queryKey: ownerKeys.detail(id),
        queryFn: ({ signal }: { signal: AbortSignal }) => getOwner(id, signal),
        staleTime: STALE,
      })),
    ),
  })

  const names = computed(() => {
    const map = new Map(known.value)
    for (const result of details.value) {
      if (result.data) map.set(result.data.id, ownerDisplayName(result.data))
    }
    return map
  })

  /** Choices for the owner filter, by name. */
  const options = computed(() =>
    [...known.value]
      .map(([value, label]) => ({ value, label }))
      .sort((a, b) => a.label.localeCompare(b.label)),
  )

  return {
    /** The owner's name, or undefined while unknown (loading, no access, deleted). */
    nameOf: (id: string) => names.value.get(id),
    /** Still looking names up: show a placeholder rather than "unknown". */
    loading: computed(
      () => directory.isPending.value || details.value.some((result) => result.isPending),
    ),
    options,
  }
}
