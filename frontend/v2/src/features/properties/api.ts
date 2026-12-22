import { api, toPaginated, type ApiPaginatedData } from '@/lib/api'
import type {
  ApiProperty,
  ApiUnit,
  BulkUnitsResult,
  CreatePropertyPayload,
  CreateUnitPayload,
  PropertyListFilters,
  UpdatePropertyPayload,
  UnitStatus,
  UpdateUnitPayload,
} from './types'

/** Properties per page. The backend default is 20, its maximum 100. */
export const PROPERTIES_PAGE_SIZE = 20

export const propertyKeys = {
  all: ['properties'] as const,
  lists: () => [...propertyKeys.all, 'list'] as const,
  list: (filters: PropertyListFilters) => [...propertyKeys.lists(), filters] as const,
  detail: (id: string) => [...propertyKeys.all, 'detail', id] as const,
  units: (id: string) => [...propertyKeys.all, 'units', id] as const,
  stats: () => [...propertyKeys.all, 'stats'] as const,
}

/** GetPropertyStats in property_handler_ownership_codes.go (services.PropertyStatusCounts). */
export interface PropertyStatusCounts {
  /** Every property of the agency except inactive (deleted) ones. */
  total: number
  /** Per PropertyStatus; a status with no property is 0. */
  by_status: Partial<Record<string, number>>
}

/**
 * GET /properties/stats → data: the agency's property counts by status, for
 * the list's KPI cards (independent of the list's filters and pages). No
 * history: there is no change vs last month.
 */
export function getPropertyStats(signal?: AbortSignal) {
  return api.get<PropertyStatusCounts>('/properties/stats', { signal })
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

/**
 * POST /properties → { property }. No permission check of its own; the app
 * offers it to users with properties:create. Errors: 409
 * entitlement.quota_exceeded when the plan's property limit is reached; a
 * broken rule answers 400 with a code: `validation.<field>` (e.g.
 * validation.title) or `property_draft_incomplete` (see propertyErrorTarget).
 */
export async function createProperty(payload: CreatePropertyPayload) {
  const data = await api.post<{ property: ApiProperty }>('/properties', payload)
  return data.property
}

/**
 * POST /properties/{id}/images: one photo per request, multipart field
 * "image"; `is_primary` makes it the cover.
 */
export function uploadPropertyImage(propertyId: string, file: File, isPrimary: boolean) {
  const form = new FormData()
  form.append('image', file)
  form.append('is_primary', String(isPrimary))
  return api.post<unknown>(`/properties/${encodeURIComponent(propertyId)}/images`, form)
}

/** GET /properties/{id} → { property }: 404 for an unknown one. */
export async function getProperty(id: string, signal?: AbortSignal) {
  const data = await api.get<{ property: ApiProperty }>(`/properties/${encodeURIComponent(id)}`, {
    signal,
  })
  return data.property
}

/** PUT /properties/{id} → { property }. Broken rules come back as a 500 with `details`. */
export async function updateProperty(id: string, payload: UpdatePropertyPayload) {
  const data = await api.put<{ property: ApiProperty }>(
    `/properties/${encodeURIComponent(id)}`,
    payload,
  )
  return data.property
}

/** DELETE /properties/{id}/files/{image id}: removes a photo (image id from `images`). */
export function deletePropertyImage(propertyId: string, imageId: string) {
  return api.delete<unknown>(
    `/properties/${encodeURIComponent(propertyId)}/files/${encodeURIComponent(imageId)}`,
  )
}

/** PATCH /properties/{id}/images/{image id}/primary: makes a photo the cover. */
export function setPrimaryPropertyImage(propertyId: string, imageId: string) {
  return api.patch<unknown>(
    `/properties/${encodeURIComponent(propertyId)}/images/${encodeURIComponent(imageId)}/primary`,
  )
}

/**
 * A photo's content as a Blob, for an object-URL preview. Its URL is an API
 * path that needs the session's token, which goes in the header (never in an
 * <img src>). Other URLs (public storage) are used as they are: null.
 */
export function fetchPropertyImage(url: string, signal?: AbortSignal): Promise<Blob> | null {
  const path = url.replace(/^\/api\/v1(?=\/)/, '')
  if (path === url) return null
  return api.blob(path, { signal })
}

/**
 * PATCH /properties/{id}/status (needs properties:approve) → { property }.
 * The app uses it only to publish a draft (status "available"): the handler
 * does not check the status it is given, so nothing else is ever sent.
 * Once available, the backend moves it to partially or fully rented as
 * leases start and end.
 */
export async function publishProperty(propertyId: string) {
  const data = await api.patch<{ property: ApiProperty }>(
    `/properties/${encodeURIComponent(propertyId)}/status`,
    { status: 'available', reason: 'Published' },
  )
  return data.property
}

/** Saved with "Save as draft": not published yet (a status only the database knows). */
export const isDraft = (property: Pick<ApiProperty, 'property_status'>) =>
  property.property_status === 'draft'

/** GET /properties/{id}/units → { units }. */
export async function listPropertyUnits(propertyId: string, signal?: AbortSignal) {
  const data = await api.get<{ units: ApiUnit[] | null }>(
    `/properties/${encodeURIComponent(propertyId)}/units`,
    { signal },
  )
  return data.units ?? []
}

/**
 * POST /properties/{id}/units/bulk: 1 to 100 units. Each is checked on its
 * own (a duplicate number fails only that unit): 207 lists the failures.
 * Creating units makes the property multi-unit.
 */
export function createUnitsBulk(propertyId: string, units: CreateUnitPayload[]) {
  return api.post<BulkUnitsResult>(`/properties/${encodeURIComponent(propertyId)}/units/bulk`, {
    units,
  })
}

/** PUT /units/{id}. */
export function updateUnit(unitId: string, payload: UpdateUnitPayload) {
  return api.put<ApiUnit>(`/units/${encodeURIComponent(unitId)}`, payload)
}

/**
 * PATCH /units/{id}/status: any UnitStatus; the app uses it to archive a unit
 * (inactive), which keeps its history, unlike DELETE.
 */
export function setUnitStatus(unitId: string, status: UnitStatus) {
  return api.patch<unknown>(`/units/${encodeURIComponent(unitId)}/status`, { status })
}

/** DELETE /units/{id}: refused for a rented unit. */
export function deleteUnit(unitId: string) {
  return api.delete<unknown>(`/units/${encodeURIComponent(unitId)}`)
}
