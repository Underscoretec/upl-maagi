/**
 * Pagination utilities for MAAGI frontend.
 *
 * The backend has migrated to a standardized pagination format:
 * {
 *   items: T[],
 *   total: number,
 *   page: number,
 *   page_size: number,
 *   total_pages: number,
 *   has_next: boolean,
 *   has_previous: boolean
 * }
 *
 * These utilities handle both the new standard format and legacy formats
 * during the transition period.
 */

export interface PaginatedResponse<T> {
  items: T[]
  total: number
  page: number
  page_size: number
  total_pages: number
  has_next: boolean
  has_previous: boolean
}

export interface PaginationParams {
  page?: number
  page_size?: number
  sort_by?: string
  sort_order?: 'asc' | 'desc'
}

const EMPTY_PAGINATED = <T>(): PaginatedResponse<T> => ({
  items: [],
  total: 0,
  page: 1,
  page_size: 20,
  total_pages: 0,
  has_next: false,
  has_previous: false,
})

/**
 * Known legacy array keys used by different endpoints before the pagination
 * standardization migration.
 */
const KNOWN_LEGACY_KEYS = [
  'owners',
  'properties',
  'leases',
  'invoices',
  'payments',
  'renters',
  'renter_profiles',
  'work_orders',
  'documents',
  'conversations',
  'notifications',
  'engagements',
  'requests',
  'accounts',
  'messages',
  'activities',
  'announcements',
  'schedules',
  'templates',
  'tax_accounts',
  'users',
]

/**
 * Parse a paginated API response, handling both new standard format and legacy formats.
 *
 * New format:  data.items, data.total, data.page, data.page_size, data.total_pages,
 *              data.has_next, data.has_previous
 * Legacy:      data.{resourceName}, data.total_count, data.meta.*, data.pagination.*,
 *              data.limit instead of data.page_size
 *
 * @param data       The `.data` portion of the unwrapped API response (after removing
 *                   the `{ success, message, data }` envelope).
 * @param legacyKey  Optional explicit legacy array key (e.g. "owners"). When provided
 *                   it is tried before the automatic scan of KNOWN_LEGACY_KEYS.
 */
export function parsePaginatedResponse<T>(data: any, legacyKey?: string): PaginatedResponse<T> {
  if (!data) return EMPTY_PAGINATED<T>()

  // New standard format — backend returns data.items directly
  if (data.items !== undefined) {
    return {
      items: data.items || [],
      total: data.total ?? 0,
      page: data.page ?? 1,
      page_size: data.page_size ?? 20,
      total_pages: data.total_pages ?? 0,
      has_next: data.has_next ?? false,
      has_previous: data.has_previous ?? false,
    }
  }

  // If data is an array directly (no wrapper)
  if (Array.isArray(data)) {
    return {
      items: data as T[],
      total: data.length,
      page: 1,
      page_size: data.length || 20,
      total_pages: 1,
      has_next: false,
      has_previous: false,
    }
  }

  // Helper to build response from a found array + metadata on the data object
  const buildFromArray = (arr: T[]): PaginatedResponse<T> => {
    const meta = data.meta || data.pagination || {}
    return {
      items: arr,
      total: meta.total ?? data.total ?? data.total_count ?? arr.length,
      page: meta.page ?? data.page ?? 1,
      page_size: meta.page_size ?? meta.limit ?? data.page_size ?? data.limit ?? 20,
      total_pages: meta.total_pages ?? data.total_pages ?? 0,
      has_next: meta.has_next ?? data.has_next ?? false,
      has_previous: meta.has_previous ?? data.has_previous ?? false,
    }
  }

  // Explicit legacy key provided by the caller
  if (legacyKey && Array.isArray(data[legacyKey])) {
    return buildFromArray(data[legacyKey] as T[])
  }

  // Scan known legacy array keys
  for (const key of KNOWN_LEGACY_KEYS) {
    if (Array.isArray(data[key])) {
      return buildFromArray(data[key] as T[])
    }
  }

  return EMPTY_PAGINATED<T>()
}
