import { api } from '@/lib/api'
import { isApiError } from '@/lib/api/errors'
import {
  COLLECTION_KPIS,
  type CollectionsFilters,
  type CollectionsKpis,
  type CollectionsPage,
} from './types'

export const collectionKeys = {
  all: ['collections'] as const,
  list: (filters: CollectionsFilters) => ['collections', 'list', filters] as const,
}

/**
 * One page of incoming payments with the header figures (GET /collections).
 * Go nil slices arrive as null and a missing figure counts as zero.
 */
export async function listCollections(
  filters: CollectionsFilters,
  signal?: AbortSignal,
): Promise<CollectionsPage> {
  const data = await api.get<Partial<CollectionsPage> | null>('/collections', {
    query: {
      tab: filters.tab,
      search: filters.search.trim() || undefined,
      channel: filters.channel || undefined,
      date_from: filters.dateFrom || undefined,
      date_to: filters.dateTo || undefined,
      page: filters.page,
      page_size: filters.pageSize,
    },
    signal,
  })
  const kpis = {} as CollectionsKpis
  for (const id of COLLECTION_KPIS) {
    kpis[id] = data?.kpis?.[id] ?? { amount: 0, count: 0, currency: '' }
  }
  return {
    kpis,
    items: data?.items ?? [],
    total: data?.total ?? 0,
    page: data?.page ?? filters.page,
    page_size: data?.page_size ?? filters.pageSize,
    total_pages: data?.total_pages ?? 0,
  }
}

/** The message for a failed read: its code when known, else a generic one. */
export function collectionErrorKey(error: unknown, te: (key: string) => boolean): string {
  if (isApiError(error)) {
    if (error.status === 403) return 'collections.errors.forbidden'
    if (error.code === 'network_error') return 'collections.errors.network'
    const key = `collections.errors.codes.${error.code}`
    if (error.code && te(key)) return key
  }
  return 'collections.errors.generic'
}
