import { computed } from 'vue'
import { keepPreviousData, useQuery } from '@tanstack/vue-query'
import { useRoute, useRouter, type LocationQueryRaw } from 'vue-router'

import { listOwners, ownerKeys } from '../api'
import {
  OWNER_CONTACT_FILTERS,
  OWNER_DOCUMENTS_FILTERS,
  OWNER_ENGAGEMENT_FILTERS,
  OWNER_PAYOUT_FILTERS,
  OWNER_PROPERTIES_FILTERS,
  OWNER_SORTS,
  OWNER_STATUSES,
  OWNER_TYPES,
  type OwnerListFilters,
  type OwnerStatus,
  type OwnerType,
} from '../types'

const first = (value: unknown) => (Array.isArray(value) ? value[0] : value)

/** The longest search sent to the API (the box allows as much). */
export const SEARCH_MAX = 100

/** Read the filters from the URL; anything invalid falls back to the default. */
export function filtersFromQuery(query: Record<string, unknown>): OwnerListFilters {
  const page = Number(first(query.page))
  const status = first(query.status)
  const ownerType = first(query.type)
  const search = first(query.search)
  const contactName = first(query.contact_name)
  return {
    page: Number.isInteger(page) && page > 0 ? page : 1,
    ...((OWNER_STATUSES as readonly unknown[]).includes(status)
      ? { status: status as OwnerStatus }
      : {}),
    ...((OWNER_TYPES as readonly unknown[]).includes(ownerType)
      ? { ownerType: ownerType as OwnerType }
      : {}),
    ...(typeof search === 'string' && search.trim()
      ? { search: search.trim().slice(0, SEARCH_MAX) }
      : {}),
    ...(typeof contactName === 'string' && contactName.trim()
      ? { contactName: contactName.trim().slice(0, SEARCH_MAX) }
      : {}),
    ...pick('contact', first(query.contact), OWNER_CONTACT_FILTERS),
    ...pick('properties', first(query.props), OWNER_PROPERTIES_FILTERS),
    ...pick('engagement', first(query.eng), OWNER_ENGAGEMENT_FILTERS),
    ...pick('payoutAccount', first(query.payout), OWNER_PAYOUT_FILTERS),
    ...pick('documents', first(query.docs), OWNER_DOCUMENTS_FILTERS),
    ...pick('sort', first(query.sort), Object.keys(OWNER_SORTS) as (keyof typeof OWNER_SORTS)[]),
  }
}

/** `{ [key]: value }` when the value is one of the allowed ones, else nothing. */
function pick<K extends keyof OwnerListFilters, T extends string>(
  key: K,
  value: unknown,
  allowed: readonly T[],
) {
  return (allowed as readonly unknown[]).includes(value) ? { [key]: value as T } : {}
}

/** The URL key of each filter the list sets through `setFilter`. */
const QUERY_KEYS = {
  contact: 'contact',
  contactName: 'contact_name',
  properties: 'props',
  engagement: 'eng',
  payoutAccount: 'payout',
  documents: 'docs',
  sort: 'sort',
} as const
export type OwnerQueryFilter = keyof typeof QUERY_KEYS

/** Whether anything narrows the list (the order does not). */
export function hasOwnerFilters(f: OwnerListFilters) {
  return !!(
    f.status ||
    f.ownerType ||
    f.search ||
    f.contact ||
    f.contactName ||
    f.properties ||
    f.engagement ||
    f.payoutAccount ||
    f.documents
  )
}

/**
 * The owners list: filters live in the URL query (shareable, survive reload,
 * back button), and the page of owners comes from TanStack Query.
 */
export function useOwnerList() {
  const route = useRoute()
  const router = useRouter()

  const filters = computed(() => filtersFromQuery(route.query))

  const query = useQuery({
    queryKey: computed(() => ownerKeys.list(filters.value)),
    queryFn: ({ signal }) => listOwners(filters.value, signal),
    // Keep showing the current page while the next one loads.
    placeholderData: keepPreviousData,
  })

  function setQuery(changes: LocationQueryRaw) {
    void router.replace({ query: { ...route.query, ...changes } })
  }

  return {
    filters,
    query,
    /** null shows every status. A new filter starts again from page 1. */
    setStatus: (status: OwnerStatus | null) =>
      setQuery({ status: status ?? undefined, page: undefined }),
    /** null shows every type. A new filter starts again from page 1. */
    setOwnerType: (ownerType: OwnerType | null) =>
      setQuery({ type: ownerType ?? undefined, page: undefined }),
    /** '' shows every owner. A new search starts again from page 1. */
    setSearch: (search: string) =>
      setQuery({ search: search.trim().slice(0, SEARCH_MAX) || undefined, page: undefined }),
    setPage: (page: number) => setQuery({ page: page > 1 ? page : undefined }),
    /** null removes the filter (or goes back to the default order); from page 1. */
    setFilter: (key: OwnerQueryFilter, value: string | null) =>
      setQuery({ [QUERY_KEYS[key]]: value?.trim() ? value.trim().slice(0, SEARCH_MAX) : undefined, page: undefined }),
  }
}
