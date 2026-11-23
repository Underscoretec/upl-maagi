import { createApiClient, handleApiResponse, buildQueryParams } from './apiClient'
import type { AxiosInstance } from 'axios'
import type { ApiResponse } from '@/types/api'
import type {
  Engagement,
  CreateEngagementRequest,
  UpdateEngagementRequest,
  EngagementFilters,
  EngagementListResponse,
  EngagementStatistics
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
    if (filters) {
      if (filters.page) backendParams.offset = ((filters.page - 1) * (filters.limit || 20))
      if (filters.limit) backendParams.limit = filters.limit
      if (filters.status) backendParams.status = filters.status
      if (filters.engagement_type) backendParams.type = filters.engagement_type
      if (filters.property_id) backendParams.property_id = filters.property_id
      if (filters.owner_id) backendParams.owner_id = filters.owner_id
      if (filters.search) backendParams.search = filters.search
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
        offset: apiResponse.data.offset || 0,
        limit: apiResponse.data.page_size || apiResponse.data.limit || 20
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
  async activateEngagement(id: string): Promise<Engagement> {
    const response = await this.client.patch<ApiResponse<Engagement>>(`/engagements/${id}`, { action: 'activate' })
    return handleApiResponse(response)
  }

  async pauseEngagement(id: string): Promise<Engagement> {
    const response = await this.client.patch<ApiResponse<Engagement>>(`/engagements/${id}`, { action: 'pause' })
    return handleApiResponse(response)
  }

  async closeEngagement(id: string): Promise<Engagement> {
    const response = await this.client.patch<ApiResponse<Engagement>>(`/engagements/${id}`, { action: 'close' })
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
