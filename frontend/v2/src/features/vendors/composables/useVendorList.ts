import { computed, watch } from 'vue'
import { keepPreviousData, useQuery } from '@tanstack/vue-query'
import { useRoute, useRouter } from 'vue-router'

import { listVendors, VENDOR_PAGE_SIZES, VENDORS_PAGE_SIZE, vendorKeys } from '../api'
import { VENDOR_KINDS, VENDOR_STATUSES, type VendorListFilters } from '../types'

export type VendorFilterName = 'q' | 'kind' | 'status'

const first = (value: unknown) => String((Array.isArray(value) ? value[0] : value) ?? '')

function oneOf<T extends string>(value: string, allowed: readonly T[]): T | undefined {
  return allowed.includes(value as T) ? (value as T) : undefined
}

/**
 * The vendors list: search, filters and page live in the URL (unknown values
 * are ignored) and the server applies them.
 */
export function useVendorList() {
  const route = useRoute()
  const router = useRouter()

  const filters = computed<VendorListFilters>(() => {
    const q = route.query
    const page = Math.floor(Number(first(q.page)))
    const size = Number(first(q.size))
    return {
      page: Number.isSafeInteger(page) && page > 1 ? page : 1,
      pageSize: VENDOR_PAGE_SIZES.find((n) => n === size) ?? VENDORS_PAGE_SIZE,
      kind: oneOf(first(q.kind), VENDOR_KINDS),
      status: oneOf(first(q.status), VENDOR_STATUSES),
      search: first(q.q).trim().slice(0, 100) || undefined,
    }
  })
  const narrowed = computed(
    () => !!(filters.value.search || filters.value.kind || filters.value.status),
  )

  function replaceQuery(
    patch: Partial<Record<VendorFilterName | 'page' | 'size', string | undefined>>,
  ) {
    void router.replace({ query: { ...route.query, ...patch } })
  }
  /** A new filter starts again from page 1. */
  function setFilter(name: VendorFilterName, value: string | null) {
    replaceQuery({ [name]: value || undefined, page: undefined })
  }
  function setPage(page: number) {
    replaceQuery({ page: page > 1 ? String(page) : undefined })
  }
  function setPageSize(size: number) {
    replaceQuery({ size: size === VENDORS_PAGE_SIZE ? undefined : String(size), page: undefined })
  }
  const clearFilters = () =>
    replaceQuery({ q: undefined, kind: undefined, status: undefined, page: undefined })

  const list = useQuery({
    queryKey: computed(() => vendorKeys.list(filters.value)),
    queryFn: ({ signal }) => listVendors(filters.value, signal),
    // The old rows stay, dimmed, while the next ones load.
    placeholderData: keepPreviousData,
  })

  // A page past the end (an old link): go to the last one.
  watch(
    () => list.data.value,
    (data) => {
      if (!list.isPlaceholderData.value && data && data.total > 0) {
        if (filters.value.page > data.totalPages) setPage(data.totalPages)
      }
    },
  )

  return { filters, narrowed, list, setFilter, setPage, setPageSize, clearFilters }
}
