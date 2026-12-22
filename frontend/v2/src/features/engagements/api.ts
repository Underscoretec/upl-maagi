import type { ApiLease } from '@/features/properties/detail/api'
import { api, isApiError, toPaginated, type ApiPaginatedData } from '@/lib/api'
import type {
  ApiEngagement,
  ApiEngagementStatistics,
  CreateEngagementPayload,
  EngagementListFilters,
  UpdateEngagementPayload,
} from './types'

/**
 * The engagement endpoints (engagement/presentation/handlers/engagement_handler.go).
 * Permissions: the backend does not enforce `engagements:*` yet (it is on the
 * backend team's list), so the screens offer engagements to every agency user.
 * The backend stays the security boundary.
 */

/** Rows per page of the list. The backend default is 20, its maximum 100. */
export const ENGAGEMENTS_PAGE_SIZE = 20

export const engagementKeys = {
  all: ['engagements'] as const,
  lists: () => [...engagementKeys.all, 'list'] as const,
  list: (filters: EngagementListFilters) => [...engagementKeys.lists(), filters] as const,
  statistics: () => [...engagementKeys.all, 'statistics'] as const,
  detail: (id: string) => [...engagementKeys.all, 'detail', id] as const,
  ofProperty: (propertyId: string) => [...engagementKeys.all, 'property', propertyId] as const,
  /** Under `all`: a handover (which moves leases) refreshes it too. */
  leases: (id: string) => [...engagementKeys.all, 'leases', id] as const,
}

/**
 * GET /engagements → data: the standard page (SendPaginatedResponse: `items`,
 * paged with page and page_size, as the OpenAPI file now documents).
 * Query: page, page_size, type, status, q (property title, owner name or
 * reference), expiring=true (active, ending within 30 days).
 */
export async function listEngagements(filters: EngagementListFilters, signal?: AbortSignal) {
  const data = await api.get<ApiPaginatedData<ApiEngagement>>('/engagements', {
    query: {
      page: filters.page,
      page_size: ENGAGEMENTS_PAGE_SIZE,
      type: filters.type,
      status: filters.status,
      q: filters.search,
      expiring: filters.expiring ? 'true' : undefined,
    },
    signal,
  })
  return toPaginated(data)
}

/** GET /engagements/statistics: counts for the whole agency, whatever the list shows. */
export function getEngagementStatistics(signal?: AbortSignal) {
  return api.get<ApiEngagementStatistics>('/engagements/statistics', { signal })
}

/** GET /engagements/{id}, with the property and owner names. 404 ENGAGEMENT_NOT_FOUND. */
export function getEngagement(id: string, signal?: AbortSignal) {
  return api.get<ApiEngagement>(`/engagements/${encodeURIComponent(id)}`, { signal })
}

/** GET /properties/{id}/engagements → data: every engagement of the property (no page). */
export async function listEngagementsOfProperty(propertyId: string, signal?: AbortSignal) {
  const data = await api.get<ApiEngagement[] | null>(
    `/properties/${encodeURIComponent(propertyId)}/engagements`,
    { signal },
  )
  return data ?? []
}

/** POST /engagements → the new engagement, in draft (without the property and owner names). */
export function createEngagement(payload: CreateEngagementPayload) {
  return api.post<ApiEngagement>('/engagements', payload)
}

/** PATCH /engagements/{id} without `action`: a partial update. */
export function updateEngagement(id: string, payload: UpdateEngagementPayload) {
  return api.patch<ApiEngagement>(`/engagements/${encodeURIComponent(id)}`, payload)
}

export type EngagementAction =
  /**
   * Draft or paused → active; with a start date still to come → scheduled.
   * 409 ENGAGEMENT_ALREADY_ACTIVE when another engagement of the service is
   * active on the property: send replaceActive to end that one and move its
   * current leases (a handover).
   */
  | { action: 'activate'; replaceActive?: boolean }
  /** Scheduled → draft. */
  | { action: 'unschedule' }
  /** Active → paused. */
  | { action: 'pause' }
  /** → closed, ending on endDate (YYYY-MM-DD, not in the future; default today). */
  | { action: 'close'; endDate?: string }

/** PATCH /engagements/{id} with `action`: a status change. */
export function runEngagementAction(id: string, change: EngagementAction) {
  const body =
    change.action === 'activate'
      ? { action: 'activate', ...(change.replaceActive ? { replace_active: true } : {}) }
      : change.action === 'close'
        ? { action: 'close', ...(change.endDate ? { end_date: change.endDate } : {}) }
        : { action: change.action }
  return api.patch<ApiEngagement>(`/engagements/${encodeURIComponent(id)}`, body)
}

/** Error codes the handler sends that have a sentence (engagements.errors.codes.*). */
const KNOWN_CODES = new Set([
  'ENGAGEMENT_NOT_FOUND',
  'ENGAGEMENT_ALREADY_ACTIVE',
  'ENGAGEMENT_ALREADY_SCHEDULED',
  'ENGAGEMENT_NOT_SCHEDULED',
  'ENGAGEMENT_START_DATE_REQUIRED',
  'ENGAGEMENT_CANNOT_ACTIVATE',
  'ENGAGEMENT_CANNOT_SCHEDULE',
  'ENGAGEMENT_CANNOT_PAUSE',
  'ENGAGEMENT_CANNOT_CLOSE',
  'ENGAGEMENT_END_BEFORE_START',
  'ENGAGEMENT_CLOSE_DATE_IN_FUTURE',
  'ENGAGEMENT_END_DATE_INVALID',
  'ENGAGEMENT_COMMISSION_TYPE_INVALID',
  'ENGAGEMENT_COMMISSION_RATE_INVALID',
  'ENGAGEMENT_COMMISSION_AMOUNT_INVALID',
  'ENGAGEMENT_COMMISSION_TIERS_REQUIRED',
  'ENGAGEMENT_COMMISSION_TIERS_NOT_ASCENDING',
  'ENGAGEMENT_COMMISSION_TIER_OPEN_NOT_LAST',
  'ENGAGEMENT_COMMISSION_TIER_OPEN_REQUIRED',
  'ENGAGEMENT_COMMISSION_TIER_RATE_INVALID',
  'ENGAGEMENT_COMMISSION_TIER_MODE_INVALID',
  'ENGAGEMENT_PROPERTY_REQUIRED',
  'ENGAGEMENT_OWNER_REQUIRED',
  'ENGAGEMENT_START_DATE_LOCKED',
  'ENGAGEMENT_PROPERTY_NOT_FOUND',
  'ENGAGEMENT_PROPERTY_HAS_NO_OWNER',
])

/**
 * The i18n key of a failed engagement request: a sentence per known code,
 * else by kind. Never the backend's own text.
 */
export function engagementErrorKey(error: unknown): string {
  if (!isApiError(error)) return 'engagements.errors.generic'
  if (KNOWN_CODES.has(error.code)) return `engagements.errors.codes.${error.code}`
  if (error.status === 403) return 'engagements.errors.forbidden'
  if (error.code === 'network_error') return 'engagements.errors.network'
  return 'engagements.errors.generic'
}

/** Leases one request shows on the engagement's page; `total` tells when there are more. */
export const ENGAGEMENT_LEASES_PAGE_SIZE = 50

/**
 * GET /leases?engagement_id= → data: the standard page (`items`; the OpenAPI
 * file says `leases`, the handler sends `items`). The leases signed under this
 * engagement, scoped to the agency by the backend.
 */
export async function listEngagementLeases(engagementId: string, signal?: AbortSignal) {
  const data = await api.get<ApiPaginatedData<ApiLease>>('/leases', {
    query: { engagement_id: engagementId, page: 1, page_size: ENGAGEMENT_LEASES_PAGE_SIZE },
    signal,
  })
  return toPaginated(data)
}
