import { api, toPaginated, type ApiPaginatedData } from '@/lib/api'
import type { ApiOwner, OwnerListFilters } from './types'

/** Rows per page of the owners list. The backend default is 20, its maximum 100. */
export const OWNERS_PAGE_SIZE = 20

export const ownerKeys = {
  all: ['owners'] as const,
  lists: () => [...ownerKeys.all, 'list'] as const,
  list: (filters: OwnerListFilters) => [...ownerKeys.lists(), filters] as const,
  directory: () => [...ownerKeys.all, 'directory'] as const,
  detail: (id: string) => [...ownerKeys.all, 'detail', id] as const,
}

/** The most owners one request can return (the backend caps page_size at 100). */
export const OWNER_DIRECTORY_SIZE = 100

/**
 * GET /owners → data: the standard page (SendPaginatedResponse).
 * Query: page, page_size, search (name, company, email, owner code), status.
 */
export async function listOwners(filters: OwnerListFilters, signal?: AbortSignal) {
  const data = await api.get<ApiPaginatedData<ApiOwner>>('/owners', {
    query: {
      page: filters.page,
      page_size: OWNERS_PAGE_SIZE,
      status: filters.status,
      search: filters.search,
    },
    signal,
  })
  return toPaginated(data)
}

/**
 * The agency's owners for pickers and name lookups: the first
 * OWNER_DIRECTORY_SIZE, unfiltered. `total` tells whether some are missing.
 */
export async function listOwnerDirectory(signal?: AbortSignal) {
  const data = await api.get<ApiPaginatedData<ApiOwner>>('/owners', {
    query: { page: 1, page_size: OWNER_DIRECTORY_SIZE },
    signal,
  })
  return toPaginated(data)
}

/** GET /owners/{id}: one owner, sensitive fields masked. */
export function getOwner(id: string, signal?: AbortSignal) {
  return api.get<ApiOwner>(`/owners/${encodeURIComponent(id)}`, { signal })
}
