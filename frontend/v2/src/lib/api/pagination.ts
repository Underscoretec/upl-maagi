/**
 * One page of a list, whatever shape the endpoint sends it in
 * (docs/DEVELOPMENT_GUIDE.md §7, Pagination). Each feature's api.ts converts
 * its response with toPaginated, so screens never care.
 */
export interface Paginated<T> {
  items: T[]
  total: number
  /** From 1. */
  page: number
  pageSize: number
  totalPages: number
}

/** The backend's standard page (SendPaginatedResponse → data). */
export interface ApiPaginatedData<T> {
  items: T[] | null
  total: number
  page: number
  page_size: number
  total_pages: number
  has_next: boolean
  has_previous: boolean
}

export function toPaginated<T>(data: ApiPaginatedData<T>): Paginated<T> {
  const pageSize = data.page_size || 1
  return {
    items: data.items ?? [],
    total: data.total,
    page: data.page,
    pageSize,
    totalPages: data.total_pages || Math.ceil(data.total / pageSize),
  }
}
