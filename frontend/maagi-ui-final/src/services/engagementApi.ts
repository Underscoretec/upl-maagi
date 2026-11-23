import type { AxiosInstance } from 'axios'
import { apiClient } from './apiClient'
import type {
  Engagement,
  CreateEngagementRequest,
  UpdateEngagementRequest,
  EngagementFilters,
  EngagementListResponse,
  EngagementStatistics,
} from '@/types/engagement'

const client: AxiosInstance = apiClient
const BASE = '/engagements'

function getData<T>(response: { data?: { data?: T } }): T {
  const inner = response.data?.data
  if (inner === undefined) return response.data as unknown as T
  return inner as T
}

/** List engagements with filters. Backend: GET /api/v1/engagements */
export async function getEngagements(filters?: EngagementFilters): Promise<EngagementListResponse> {
  const params: Record<string, string | number> = {}
  if (filters) {
    if (filters.limit != null) params.limit = filters.limit
    if (filters.offset != null) params.offset = filters.offset
    else if (filters.page != null && filters.limit != null) params.offset = (filters.page - 1) * filters.limit
    if (filters.status) params.status = filters.status
    if (filters.engagement_type) params.type = filters.engagement_type
    if (filters.property_id) params.property_id = filters.property_id
    if (filters.owner_id) params.owner_id = filters.owner_id
    if (filters.search) params.search = filters.search
    if (filters.sortBy) params.sort_by = filters.sortBy
    if (filters.sortOrder) params.sort_order = filters.sortOrder
  }
  const response = await client.get(BASE, { params })
  const res = getData<EngagementListResponse>(response)
  return {
    engagements: (res as any)?.items ?? res?.engagements ?? [],
    total: res?.total ?? 0,
    offset: res?.offset ?? 0,
    limit: res?.limit ?? 20,
  }
}

/** Single engagement. Backend: GET /api/v1/engagements/:id */
export async function getEngagement(id: string): Promise<Engagement> {
  const response = await client.get(`${BASE}/${id}`)
  return getData<Engagement>(response)
}

/** Create engagement (draft). Backend: POST /api/v1/engagements */
export async function createEngagement(data: CreateEngagementRequest): Promise<Engagement> {
  const response = await client.post(BASE, data)
  return getData<Engagement>(response)
}

/** Update engagement. Backend: PATCH /api/v1/engagements/:id */
export async function updateEngagement(id: string, data: UpdateEngagementRequest): Promise<Engagement> {
  const response = await client.patch(`${BASE}/${id}`, data)
  return getData<Engagement>(response)
}

/** Activate engagement. Backend: POST /api/v1/engagements/:id/activate */
export async function activateEngagement(id: string): Promise<Engagement> {
  const response = await client.post(`${BASE}/${id}/activate`)
  return getData<Engagement>(response)
}

/** Pause engagement. Backend: POST /api/v1/engagements/:id/pause */
export async function pauseEngagement(id: string): Promise<Engagement> {
  const response = await client.post(`${BASE}/${id}/pause`)
  return getData<Engagement>(response)
}

/** Close engagement. Backend: POST /api/v1/engagements/:id/close */
export async function closeEngagement(id: string): Promise<Engagement> {
  const response = await client.post(`${BASE}/${id}/close`)
  return getData<Engagement>(response)
}

/** Engagements for a property. Backend: GET /api/v1/properties/:id/engagements */
export async function getByProperty(propertyId: string): Promise<Engagement[]> {
  const response = await client.get(`/properties/${propertyId}/engagements`)
  const data = getData<Engagement[] | { engagements?: Engagement[] }>(response)
  if (Array.isArray(data)) return data
  return (data as { engagements?: Engagement[] }).engagements ?? []
}

/** Statistics. Backend: GET /api/v1/engagements/statistics (must be before /:id) */
export async function getStatistics(): Promise<EngagementStatistics> {
  const response = await client.get(`${BASE}/statistics`)
  const data = getData<EngagementStatistics>(response)
  return {
    total: data?.total ?? 0,
    by_status: data?.by_status ?? {},
    by_type: data?.by_type ?? {},
    by_type_and_status: data?.by_type_and_status ?? {},
    expiring_soon: data?.expiring_soon ?? 0,
    drafts_count: data?.drafts_count ?? 0,
  }
}

export const engagementApi = {
  getEngagements,
  getEngagement,
  createEngagement,
  updateEngagement,
  activateEngagement,
  pauseEngagement,
  closeEngagement,
  getByProperty,
  getStatistics,
}
