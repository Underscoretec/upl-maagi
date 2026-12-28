import { computed } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { useRoute, useRouter, type LocationQueryRaw } from 'vue-router'

import { listAssignableRoles, listPendingInvitations, listTeamUsers, teamKeys } from '../api'
import {
  buildMembers,
  countMembers,
  filterMembers,
  MEMBER_SORTS,
  sortMembers,
  type MemberSort,
} from '../members'
import {
  MEMBER_STATUSES,
  TEAM_PAGE_SIZE,
  TEAM_PAGE_SIZES,
  type MemberStatus,
  type TeamFilters,
} from '../types'

const first = (value: unknown) => (Array.isArray(value) ? value[0] : value)

/** The staff list: filters and page live in the URL, the rows come from two queries. */
export function useTeamList() {
  const route = useRoute()
  const router = useRouter()

  const users = useQuery({
    queryKey: teamKeys.users(),
    queryFn: ({ signal }) => listTeamUsers(signal),
  })
  const invitations = useQuery({
    queryKey: teamKeys.invitations(),
    queryFn: ({ signal }) => listPendingInvitations(signal),
  })

  const roles = useQuery({
    queryKey: teamKeys.roles(),
    queryFn: ({ signal }) => listAssignableRoles(signal),
    staleTime: 5 * 60_000,
  })

  const filters = computed<TeamFilters>(() => {
    const search = first(route.query.search)
    const status = first(route.query.status)
    const role = first(route.query.role)
    return {
      search: typeof search === 'string' ? search.slice(0, 100) : '',
      status: (MEMBER_STATUSES as readonly unknown[]).includes(status)
        ? (status as MemberStatus)
        : null,
      role: typeof role === 'string' && role ? role : null,
    }
  })

  const members = computed(() => buildMembers(users.data.value ?? [], invitations.data.value ?? []))
  const counts = computed(() => (users.data.value ? countMembers(members.value) : undefined))
  const sort = computed<MemberSort | null>(() => {
    const by = MEMBER_SORTS.find((column) => column === first(route.query.sort))
    return by ? { by, dir: first(route.query.dir) === 'desc' ? 'desc' : 'asc' } : null
  })
  const filtered = computed(() =>
    sortMembers(filterMembers(members.value, filters.value), sort.value),
  )
  const pageSize = computed(() => {
    const asked = Number(first(route.query.size))
    return (TEAM_PAGE_SIZES as readonly number[]).includes(asked) ? asked : TEAM_PAGE_SIZE
  })
  const totalPages = computed(() => Math.ceil(filtered.value.length / pageSize.value))
  /** A page past the end (the last row went, or an old link) shows the last one. */
  const page = computed(() => {
    const asked = Number(first(route.query.page))
    const valid = Number.isSafeInteger(asked) && asked > 0 ? asked : 1
    return Math.min(valid, Math.max(totalPages.value, 1))
  })
  const rows = computed(() =>
    filtered.value.slice((page.value - 1) * pageSize.value, page.value * pageSize.value),
  )

  /** A new filter starts again from page 1. */
  function setQuery(changes: LocationQueryRaw) {
    void router.replace({ query: { ...route.query, page: undefined, ...changes } })
  }

  return {
    users,
    invitations,
    filters,
    members,
    counts,
    roles,
    rows,
    page,
    pageSize,
    total: computed(() => filtered.value.length),
    totalPages,
    setSearch: (search: string) => setQuery({ search: search.trim() || undefined }),
    setStatus: (status: string | null) => setQuery({ status: status ?? undefined }),
    setRole: (role: string | null) => setQuery({ role: role ?? undefined }),
    setPageSize: (size: number) => setQuery({ size: size === TEAM_PAGE_SIZE ? undefined : size }),
    setPage: (next: number) => setQuery({ page: next > 1 ? next : undefined }),
    sort,
    /** Ascending, then descending, then the server's order again. */
    toggleSort: (by: MemberSort['by']) => {
      const dir = sort.value?.by === by ? sort.value.dir : null
      setQuery({
        sort: dir === 'desc' ? undefined : by,
        dir: dir === 'asc' ? 'desc' : undefined,
      })
    },
    clear: () => setQuery({ search: undefined, status: undefined, role: undefined }),
  }
}
