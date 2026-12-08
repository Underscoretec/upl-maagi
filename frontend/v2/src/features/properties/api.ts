import { api, toPaginated, type ApiPaginatedData } from '@/lib/api'
import type { ApiProperty, PropertyListFilters } from './types'

/** Properties per page. The backend default is 20, its maximum 100. */
export const PROPERTIES_PAGE_SIZE = 20

export const propertyKeys = {
  all: ['properties'] as const,
  lists: () => [...propertyKeys.all, 'list'] as const,
  list: (filters: PropertyListFilters) => [...propertyKeys.lists(), filters] as const,
}

/**
 * GET /properties → data: the standard page (SendPaginatedResponse).
 *
 * What the handler (property_handler_crud.go, ListProperties) really does,
 * whatever the OpenAPI file says:
 * - Query: page, page_size, status, owner_id, search (title, description,
 *   code, city, neighbourhood), include=units. It ignores property_type and city.
 * - With owner_id (and no search) it ignores status: useProperties never sends both.
 * - With search it never returns units.
 */
export async function listProperties(filters: PropertyListFilters, signal?: AbortSignal) {
  const data = await api.get<ApiPaginatedData<ApiProperty>>('/properties', {
    query: {
      page: filters.page,
      page_size: PROPERTIES_PAGE_SIZE,
      include: 'units',
      status: filters.status,
      owner_id: filters.ownerId,
      search: filters.search,
    },
    signal,
  })
  return toPaginated(data)
}
