import { computed, watch } from 'vue'
import { keepPreviousData, useQuery } from '@tanstack/vue-query'
import { useRoute, useRouter } from 'vue-router'

import {
  ADVANCE_STATUSES,
  getAdvanceAging,
  getOwner,
  isOwnerId,
  listAdvances,
  ownerDisplayName,
  ownerErrorKey,
  ownerKeys,
  type AdvanceStatus,
  type ApiAdvance,
} from '@/features/owners'

export const PAGE_SIZES = [20, 50, 100] as const
/** Shorter text asks nothing; longer is cut. */
export const SEARCH_MIN = 2
export const SEARCH_MAX = 100

export const searchText = (value: string) => {
  const text = value.trim().slice(0, SEARCH_MAX)
  return text.length >= SEARCH_MIN ? text : ''
}

const single = (value: unknown) => String((Array.isArray(value) ? value[0] : value) ?? '')

/**
 * Finance → Owner advances: the table and the totals. What is shown lives in
 * the URL: ?status=, ?owner=, ?search=, ?page=, ?size=, and the open advance as
 * ?advance= with its owner ?of= (both are needed to read it). A value the API
 * cannot take is ignored, never sent.
 */
export function useAgencyAdvances() {
  const route = useRoute()
  const router = useRouter()

  function setQuery(patch: Record<string, string | undefined>) {
    const query = { ...route.query }
    for (const [key, value] of Object.entries(patch)) {
      if (value) query[key] = value
      else delete query[key]
    }
    void router.replace({ query })
  }

  const status = computed<AdvanceStatus | null>({
    get: () => ADVANCE_STATUSES.find((s) => s === single(route.query.status)) ?? null,
    set: (value) => setQuery({ status: value ?? undefined, page: undefined }),
  })
  const ownerId = computed<string | null>({
    get: () => (isOwnerId(single(route.query.owner)) ? single(route.query.owner) : null),
    set: (value) => setQuery({ owner: value ?? undefined, search: undefined, page: undefined }),
  })
  /** Typed text replaces a picked owner: the table follows what the box says. */
  const search = computed<string>({
    get: () => searchText(single(route.query.search)),
    set: (value) =>
      setQuery({ search: searchText(value) || undefined, owner: undefined, page: undefined }),
  })
  const page = computed<number>({
    get: () => {
      const asked = Number(single(route.query.page))
      return Number.isSafeInteger(asked) && asked > 0 ? asked : 1
    },
    set: (value) => setQuery({ page: value > 1 ? String(value) : undefined }),
  })
  const pageSize = computed<number>({
    get: () => PAGE_SIZES.find((s) => String(s) === single(route.query.size)) ?? PAGE_SIZES[0],
    set: (value) =>
      setQuery({ size: value === PAGE_SIZES[0] ? undefined : String(value), page: undefined }),
  })
  const hasFilters = computed(() => !!status.value || !!ownerId.value || !!search.value)
  const clearFilters = () =>
    setQuery({ status: undefined, owner: undefined, search: undefined, page: undefined })

  const filters = computed(() => ({
    page: page.value,
    pageSize: pageSize.value,
    status: status.value ?? undefined,
    ownerId: ownerId.value ?? undefined,
    search: search.value || undefined,
  }))
  const list = useQuery({
    queryKey: computed(() => ownerKeys.agencyAdvances(filters.value)),
    queryFn: ({ signal }) => listAdvances(filters.value, signal),
    placeholderData: keepPreviousData,
  })
  // A page past the end (an old link): go to the last one.
  watch(
    () => list.data.value,
    (data) => {
      if (!data || list.isPlaceholderData.value || data.total === 0) return
      if (page.value > data.totalPages) page.value = Math.max(1, data.totalPages)
    },
  )

  const aging = useQuery({
    queryKey: ownerKeys.advanceAging(),
    queryFn: ({ signal }) => getAdvanceAging(signal),
  })

  /** The name of the owner filtered on: a shared link only has the id. */
  const filteredOwner = useQuery({
    queryKey: computed(() => ownerKeys.detail(ownerId.value ?? '')),
    queryFn: ({ signal }) => getOwner(ownerId.value ?? '', signal),
    enabled: computed(() => !!ownerId.value),
    retry: false,
  })
  const ownerName = computed(() =>
    filteredOwner.data.value
      ? ownerDisplayName(filteredOwner.data.value)
      : (list.data.value?.items.find((a) => a.owner_id === ownerId.value)?.owner_name ?? ''),
  )

  /** The advance open in the drawer. */
  const opened = computed(() => {
    const id = single(route.query.advance)
    const of = single(route.query.of)
    return isOwnerId(id) && isOwnerId(of) ? { id, ownerId: of } : null
  })
  const openAdvance = (advance: Pick<ApiAdvance, 'id' | 'owner_id'>) =>
    setQuery({ advance: advance.id, of: advance.owner_id })
  const closeAdvance = () => setQuery({ advance: undefined, of: undefined })

  return {
    status,
    ownerId,
    ownerName,
    search,
    page,
    pageSize,
    hasFilters,
    clearFilters,
    list,
    listErrorKey: computed(() => (list.isError.value ? ownerErrorKey(list.error.value) : null)),
    aging,
    opened,
    openAdvance,
    closeAdvance,
  }
}
