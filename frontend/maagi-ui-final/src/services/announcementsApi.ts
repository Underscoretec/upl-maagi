import { apiClient } from './apiClient'

interface ApiResponse<T> {
  success: boolean
  message?: string
  data: T
}

export interface AnnouncementItem {
  id: string
  tenant_id?: string
  title: string
  content: string
  priority?: string
  status?: string
  target_audience?: { type?: string; property_ids?: string[]; user_ids?: string[] }
  delivery_channels?: string[]
  requires_acknowledgment?: boolean
  acknowledged?: boolean
  scheduled_at?: string
  published_at?: string
  expires_at?: string
  view_count?: number
  acknowledgment_count?: number
  created_by?: string
  created_at: string
  updated_at?: string
}

export interface ListAnnouncementsResponse {
  announcements: AnnouncementItem[]
  pagination?: {
    page: number
    page_size: number
    total: number
    total_pages?: number
  }
}

class AnnouncementsApiService {
  async listAnnouncements(params?: {
    page?: number
    page_size?: number
    status?: string
    priority?: string
  }): Promise<ListAnnouncementsResponse> {
    const response = await apiClient.get<ApiResponse<ListAnnouncementsResponse>>('/announcements', {
      params: {
        page: params?.page ?? 1,
        page_size: params?.page_size ?? 20,
        ...(params?.status && { status: params.status }),
        ...(params?.priority && { priority: params.priority }),
      },
    })
    const data = response.data?.data ?? response.data
    return {
      announcements: data?.announcements ?? [],
      pagination: data?.pagination,
    }
  }

  async getAnnouncement(id: string): Promise<AnnouncementItem> {
    const response = await apiClient.get<ApiResponse<AnnouncementItem>>(`/announcements/${id}`)
    return (response.data?.data ?? response.data) as AnnouncementItem
  }
}

export const announcementsApi = new AnnouncementsApiService()
