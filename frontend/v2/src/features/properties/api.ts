import { api, ApiError, toPaginated, type ApiPaginatedData } from '@/lib/api'
import { neutralizeCsvColumns, parseCsv } from '@/lib/csv'
import { readBlobText } from '@/lib/download'
import {
  PROPERTY_SORTS,
  type ApiProperty,
  type ApiPropertyImage,
  type ApiUnit,
  type BulkUnitsResult,
  type CreatePropertyPayload,
  type CreateUnitPayload,
  type PropertyListFilters,
  type UpdatePropertyPayload,
  type UnitStatus,
  type UpdateUnitPayload,
} from './types'

/** Properties per page. The backend default is 20, its maximum 100. */
export const PROPERTIES_PAGE_SIZE = 20

export const propertyKeys = {
  all: ['properties'] as const,
  lists: () => [...propertyKeys.all, 'list'] as const,
  list: (filters: PropertyListFilters) => [...propertyKeys.lists(), filters] as const,
  detail: (id: string) => [...propertyKeys.all, 'detail', id] as const,
  units: (id: string) => [...propertyKeys.all, 'units', id] as const,
  /** Under `all`: any change to the properties or their units refreshes it. */
  unitStats: (id: string) => [...propertyKeys.all, 'unit-stats', id] as const,
  stats: () => [...propertyKeys.all, 'stats'] as const,
  openRepairs: (id: string) => [...propertyKeys.all, 'open-repairs', id] as const,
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
 * What GET /properties/export holds at most: the server reads 10,000 properties
 * and stops there, without saying so. A file with this many rows may be cut.
 */
export const PROPERTY_EXPORT_LIMIT = 10_000

/** Columns of the export that hold text typed by people: made safe to open in a spreadsheet. */
export const PROPERTY_CSV_TEXT_COLUMNS = [
  'title',
  'address',
  'district',
  'estate',
  'lot_number',
  'block',
  'parcel',
  'city',
  'neighborhood',
  'region',
  'country',
  'owner_name',
  'legacy_property_id',
  'legacy_owner_id',
] as const

export interface PropertyExportFile {
  file: Blob
  /** Properties in the file. */
  rows: number
  /** The file reached the server's limit, so properties may be missing from it. */
  truncated: boolean
}

/**
 * GET /properties/export → every property of the agency as a CSV file. Not the
 * list's filters: it takes none. By default the server leaves out inactive,
 * terminated and sold properties; `includeAll` asks for them too
 * (include_all_statuses=true). Before it is offered for download the text columns
 * are made safe to open in a spreadsheet (a title that starts with "=" would run
 * as a formula) and a UTF-8 mark is added so Excel reads the accents. An answer
 * that is not a CSV file is refused with `export_invalid`.
 */
export async function exportPropertiesCsv(
  options: { includeAll?: boolean } = {},
  signal?: AbortSignal,
): Promise<PropertyExportFile> {
  const blob = await api.blob('/properties/export', {
    query: { include_all_statuses: options.includeAll ? 'true' : undefined },
    signal,
  })
  if (blob.type && !/csv|text\/plain/i.test(blob.type)) {
    throw new ApiError(502, 'export_invalid', 'The answer is not a CSV file')
  }
  const text = await readBlobText(blob)
  const header = text.split('\n', 1)[0] ?? ''
  if (!text.trim() || !header.includes(',')) {
    throw new ApiError(502, 'export_invalid', 'The answer is not a CSV file')
  }
  const rows = Math.max(0, parseCsv(text).filter((row) => row.some((c) => c !== '')).length - 1)
  const safe = neutralizeCsvColumns(text, PROPERTY_CSV_TEXT_COLUMNS)
  return {
    file: new Blob(['\uFEFF', safe], { type: 'text/csv;charset=utf-8' }),
    rows,
    truncated: rows >= PROPERTY_EXPORT_LIMIT,
  }
}

/**
 * GET /properties → data: the standard page (SendPaginatedResponse).
 *
 * Query: page, page_size, include=units, status (incl. draft), owner_id,
 * search (title, description, code, city, neighbourhood, owner name), type,
 * min_price / max_price (the property's current value, minor units),
 * min_bedrooms, min_area / max_area (m²), city, sortBy / sortOrder. Every
 * filter combines with the others, and without `status` the deleted, sold and
 * terminated properties are left out, for `search` and `owner_id` too. A bad
 * number answers 400, so the list screen only sends valid ones.
 * Search ignores accents, case, apostrophes and hyphens ("kouame" finds
 * "Kouamé"); its text is sent as typed (the server escapes it). Units come
 * with include=units whether or not there is a search.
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
      type: filters.type,
      min_price: filters.minValue,
      max_price: filters.maxValue,
      min_bedrooms: filters.minBedrooms,
      min_area: filters.minArea,
      max_area: filters.maxArea,
      city: filters.city,
      sortBy: filters.sort ? PROPERTY_SORTS[filters.sort].sortBy : undefined,
      sortOrder: filters.sort ? PROPERTY_SORTS[filters.sort].sortOrder : undefined,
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

/**
 * PUT /properties/{id} → { property }. Only the fields sent change (the
 * address is merged). A broken rule answers 400 with a code (see
 * propertyErrorTarget).
 */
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
/**
 * The link to show a photo small: its thumbnail when that is an API path the
 * app can download, else the full image. Hosted sends thumbnails as the
 * storage server's own address (http://garage:3902/…), which no browser can
 * reach, so those are skipped.
 */
export function photoThumbnailSource(image: Pick<ApiPropertyImage, 'image_url' | 'thumbnail_url'>) {
  const thumb = image.thumbnail_url
  return thumb && thumb.startsWith('/api/v1/') ? thumb : image.image_url
}

/** Maintenance request statuses that are not finished (completed, rejected or cancelled). */
const OPEN_REPAIR_STATUSES = [
  'submitted',
  'reviewing',
  'assessing',
  'approved',
  'assigned',
  'scheduled',
  'in_progress',
  'on_hold',
  'follow_up',
].join(',')

/**
 * GET /maintenance/requests?propertyId=…&status=… (one row asked): the
 * number of the property's maintenance requests still open, from `total`.
 */
export async function countOpenRepairs(propertyId: string, signal?: AbortSignal) {
  const data = await api.get<{ total?: unknown } | null>('/maintenance/requests', {
    query: { propertyId, status: OPEN_REPAIR_STATUSES, page: 1, page_size: 1 },
    signal,
  })
  if (typeof data?.total !== 'number') {
    throw new ApiError(502, 'invalid_response', 'The open repairs cannot be read')
  }
  return data.total
}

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
 * GET /properties/{id}/units/stats (UnitStatisticsResponse): how many units a
 * property has by status, and its occupancy rate. The backend counts the units
 * of any property (the docs say "multi-unit", it does not check), and
 * `occupancy_rate` is rented units out of the units that can be let (not
 * inactive, not owner-occupied), as a percent.
 */
export interface UnitStatistics {
  property_id?: string
  total_units: number
  available_units: number
  rented_units: number
  owner_occupied_units: number
  maintenance_units: number
  renovation_units: number
  reserved_units: number
  inactive_units: number
  /** Percent from 0 to 100; null when the API sent anything else. */
  occupancy_rate: number | null
}

const COUNT_FIELDS = [
  'available_units',
  'rented_units',
  'owner_occupied_units',
  'maintenance_units',
  'renovation_units',
  'reserved_units',
  'inactive_units',
] as const

const isCount = (value: unknown): value is number =>
  typeof value === 'number' && Number.isInteger(value) && value >= 0 && value <= 1_000_000

/**
 * The statistics from an API answer, or null when it is not usable: not an
 * object, no valid total, or a count that is negative, fractional or not a
 * number. A missing count is 0. The screen then falls back on what it knows.
 */
export function parseUnitStatistics(raw: unknown): UnitStatistics | null {
  if (typeof raw !== 'object' || raw === null) return null
  const data = raw as Record<string, unknown>
  if (!isCount(data.total_units)) return null
  const counts: Record<string, number> = {}
  for (const field of COUNT_FIELDS) {
    const value = data[field]
    if (value === undefined || value === null) counts[field] = 0
    else if (isCount(value)) counts[field] = value
    else return null
  }
  const rate = data.occupancy_rate
  return {
    ...(typeof data.property_id === 'string' ? { property_id: data.property_id } : {}),
    total_units: data.total_units,
    ...(counts as Pick<UnitStatistics, (typeof COUNT_FIELDS)[number]>),
    occupancy_rate:
      typeof rate === 'number' && Number.isFinite(rate) && rate >= 0 && rate <= 100 ? rate : null,
  }
}

/** GET /properties/{id}/units/stats → the statistics, or null when the answer is not usable. */
export async function getPropertyUnitStats(propertyId: string, signal?: AbortSignal) {
  const data = await api.get<unknown>(`/properties/${encodeURIComponent(propertyId)}/units/stats`, {
    signal,
  })
  return parseUnitStatistics(data)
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
