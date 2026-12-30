import { computed } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { useRoute, useRouter } from 'vue-router'

import {
  CONTRACTOR_STATUSES,
  contractorKeys,
  contractorStatus,
  listContractors,
  SPECIALTIES,
} from '../requests/contractors'

export const CONTRACTOR_PAGE_SIZES = [10, 20, 50, 100] as const
const PAGE_SIZE = 20

type QueryName = 'q' | 'status' | 'specialty' | 'emergency' | 'page' | 'size' | 'contractor'

const first = (value: unknown) => String((Array.isArray(value) ? value[0] : value) ?? '')
const oneOf = (value: string, allowed: readonly string[]) =>
  allowed.includes(value) ? value : undefined
/** "Koné" is found by "kone". */
const plain = (value: string) => value.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase()

/**
 * The contractors page. The server sends them all at once with no total, so
 * search, filters and pages are applied here; they live in the URL.
 */
export function useContractorList() {
  const route = useRoute()
  const router = useRouter()

  const list = useQuery({
    queryKey: contractorKeys.all,
    queryFn: ({ signal }) => listContractors(signal),
  })
  const all = computed(() => list.data.value ?? [])

  const filters = computed(() => ({
    search: first(route.query.q).trim().slice(0, 100),
    status: oneOf(first(route.query.status), CONTRACTOR_STATUSES),
    specialty: oneOf(first(route.query.specialty), SPECIALTIES),
    emergency: first(route.query.emergency) === 'true',
  }))
  const narrowed = computed(() => Object.values(filters.value).some(Boolean))

  const matches = computed(() => {
    const { search, status, specialty, emergency } = filters.value
    const words = plain(search)
    return all.value.filter(
      (item) =>
        (!status || contractorStatus(item.status) === status) &&
        (!specialty || item.specialties.includes(specialty)) &&
        (!emergency || item.emergency) &&
        (!words ||
          [item.company, item.contact, item.email, item.phone].some((value) =>
            plain(value).includes(words),
          )),
    )
  })

  const pageSize = computed(
    () =>
      CONTRACTOR_PAGE_SIZES.find((size) => size === Number(first(route.query.size))) ?? PAGE_SIZE,
  )
  const totalPages = computed(() => Math.max(1, Math.ceil(matches.value.length / pageSize.value)))
  /** A page past the end (an old link) is the last one. */
  const page = computed(() => {
    const asked = Math.floor(Number(first(route.query.page)))
    return Number.isSafeInteger(asked) && asked > 1 ? Math.min(asked, totalPages.value) : 1
  })
  const rows = computed(() =>
    matches.value.slice((page.value - 1) * pageSize.value, page.value * pageSize.value),
  )

  /** Over every contractor; the average leaves out those never rated. */
  const figures = computed(() => {
    if (!list.data.value) return undefined
    const count = (status: string) =>
      all.value.filter((item) => contractorStatus(item.status) === status).length
    const rated = all.value.filter((item) => item.rating > 0)
    return {
      total: all.value.length,
      active: count('active'),
      pending: count('pending'),
      rating: rated.length
        ? rated.reduce((sum, item) => sum + item.rating, 0) / rated.length
        : undefined,
    }
  })

  function setQuery(patch: Partial<Record<QueryName, string | undefined>>) {
    void router.replace({ query: { ...route.query, ...patch } })
  }
  /** A new filter starts again from page 1. */
  const setFilter = (name: 'q' | 'status' | 'specialty' | 'emergency', value: string | null) =>
    setQuery({ [name]: value || undefined, page: undefined })
  const setPage = (value: number) => setQuery({ page: value > 1 ? String(value) : undefined })
  const setPageSize = (size: number) =>
    setQuery({ size: size === PAGE_SIZE ? undefined : String(size), page: undefined })
  const clearFilters = () =>
    setQuery({
      q: undefined,
      status: undefined,
      specialty: undefined,
      emergency: undefined,
      page: undefined,
    })

  /** The contractor whose panel is open: `?contractor=<id>`. */
  const openedId = computed(() => first(route.query.contractor))
  const opened = computed(() => all.value.find((item) => item.id === openedId.value))
  const open = (id?: string) => setQuery({ contractor: id })

  return {
    list,
    filters,
    narrowed,
    matches,
    rows,
    figures,
    page,
    pageSize,
    totalPages,
    openedId,
    opened,
    open,
    setFilter,
    setPage,
    setPageSize,
    clearFilters,
  }
}
