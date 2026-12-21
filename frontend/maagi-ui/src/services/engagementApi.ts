import { createApiClient, handleApiResponse, buildQueryParams } from './apiClient'
import type { AxiosInstance } from 'axios'
import type { ApiResponse } from '@/types/api'
import type {
  Engagement,
  CreateEngagementRequest,
  UpdateEngagementRequest,
  EngagementFilters,
  EngagementListResponse,
  EngagementStatistics,
  PropertyEngagementsFilters,
  PropertyEngagementsResponse
} from '@/types/engagement'

class EngagementApiService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({
      timeout: 15000
    })
  }

  async getEngagements(filters?: EngagementFilters): Promise<EngagementListResponse> {
    const backendParams: Record<string, string | number> = {}
    const pageSize = filters?.limit || 20
    const page = filters?.page || 1
    if (filters) {
      backendParams.page = page
      backendParams.page_size = pageSize
      if (filters.status) backendParams.status = filters.status
      if (filters.engagement_type) backendParams.type = filters.engagement_type
      if (filters.property_id) backendParams.property_id = filters.property_id
      if (filters.owner_id) backendParams.owner_id = filters.owner_id
      if (filters.expiring) backendParams.expiring = 'true'
      if (filters.search) backendParams.q = filters.search
      if (filters.sortBy) backendParams.sort_by = filters.sortBy
      if (filters.sortOrder) backendParams.sort_order = filters.sortOrder
    }
    const queryParams = buildQueryParams(backendParams)
    const response = await this.client.get(`/engagements?${queryParams}`)
    const apiResponse = response.data

    if (apiResponse.success && apiResponse.data) {
      return {
        engagements: apiResponse.data.items || apiResponse.data.engagements || [],
        total: apiResponse.data.total || 0,
        offset: (page - 1) * pageSize,
        limit: apiResponse.data.page_size || pageSize
      }
    }

    throw new Error('Invalid API response structure')
  }

  /** One page of properties with their engagements (current first, then history). */
  async getPropertiesWithEngagements(filters?: PropertyEngagementsFilters): Promise<PropertyEngagementsResponse> {
    const params: Record<string, string | number> = {}
    if (filters?.q) params.q = filters.q
    if (filters?.property_id) params.property_id = filters.property_id
    if (filters?.owner_id) params.owner_id = filters.owner_id
    if (filters?.type) params.type = filters.type
    if (filters?.status) params.status = filters.status
    if (filters?.expiring) params.expiring = 'true'
    if (filters?.without_active_rental) params.without_active_rental = 'true'
    params.page = filters?.page || 1
    params.page_size = filters?.page_size || 20
    const response = await this.client.get(`/engagements/properties?${buildQueryParams(params)}`)
    const apiResponse = response.data
    if (apiResponse.success && apiResponse.data) {
      const d = apiResponse.data
      return {
        items: (d.items ?? []).map((it: PropertyEngagementsResponse['items'][number]) => ({
          ...it,
          lease_overrides: it.lease_overrides ?? 0,
          engagements: it.engagements ?? []
        })),
        total: d.total ?? 0,
        matching_engagements: d.matching_engagements ?? 0,
        page: d.page ?? params.page,
        page_size: d.page_size ?? params.page_size
      }
    }
    throw new Error('Invalid API response structure')
  }

  async getEngagement(id: string): Promise<Engagement> {
    const response = await this.client.get<ApiResponse<Engagement>>(`/engagements/${id}`)
    return handleApiResponse(response)
  }

  async createEngagement(data: CreateEngagementRequest): Promise<Engagement> {
    const response = await this.client.post<ApiResponse<Engagement>>('/engagements', data)
    return handleApiResponse(response)
  }

  async updateEngagement(id: string, data: UpdateEngagementRequest): Promise<Engagement> {
    const response = await this.client.patch<ApiResponse<Engagement>>(`/engagements/${id}`, data)
    return handleApiResponse(response)
  }

  // Lifecycle transitions go through PATCH /engagements/:id with { action }
  // (no action verbs in URLs — API item 6; the POST /:id/{activate,pause,close}
  // routes are deprecated).
  /**
   * Activate (or schedule, when the start date is in the future).
   * `replaceActive` hands the property's service over from the active engagement now.
   */
  async activateEngagement(id: string, options?: { replaceActive?: boolean }): Promise<Engagement> {
    const body: Record<string, unknown> = { action: 'activate' }
    if (options?.replaceActive) body.replace_active = true
    const response = await this.client.patch<ApiResponse<Engagement>>(`/engagements/${id}`, body)
    return handleApiResponse(response)
  }

  /** Cancel a schedule: scheduled -> draft. */
  async unscheduleEngagement(id: string): Promise<Engagement> {
    const response = await this.client.patch<ApiResponse<Engagement>>(`/engagements/${id}`, { action: 'unschedule' })
    return handleApiResponse(response)
  }

  async pauseEngagement(id: string): Promise<Engagement> {
    const response = await this.client.patch<ApiResponse<Engagement>>(`/engagements/${id}`, { action: 'pause' })
    return handleApiResponse(response)
  }

  /** Closes the engagement; `endDate` (YYYY-MM-DD, not in the future) defaults to today on the server. */
  async closeEngagement(id: string, endDate?: string): Promise<Engagement> {
    const response = await this.client.patch<ApiResponse<Engagement>>(
      `/engagements/${id}`,
      endDate ? { action: 'close', end_date: endDate } : { action: 'close' }
    )
    return handleApiResponse(response)
  }

  async getByProperty(propertyId: string): Promise<Engagement[]> {
    const response = await this.client.get<ApiResponse<Engagement[]>>(`/properties/${propertyId}/engagements`)
    return handleApiResponse(response)
  }

  async getStatistics(): Promise<EngagementStatistics> {
    const response = await this.client.get<ApiResponse<EngagementStatistics>>('/engagements/statistics')
    return handleApiResponse(response)
  }
}

export const engagementApi = new EngagementApiService()
