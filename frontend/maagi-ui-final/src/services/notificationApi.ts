import { apiClient } from './apiClient'

interface ApiResponse<T> {
  success: boolean
  message?: string
  data: T
}

export interface NotificationItem {
  id: string
  type?: string
  channel?: string
  title: string
  message: string
  status?: string
  read_at?: string
  created_at: string
  [key: string]: unknown
}

export interface NotificationListResponse {
  notifications: NotificationItem[]
  total?: number
  unread_count?: number
}

export interface NotificationPreferences {
  email_enabled?: boolean
  sms_enabled?: boolean
  in_app_enabled?: boolean
  push_enabled?: boolean
  [key: string]: unknown
}

class NotificationApiService {
  async getNotifications(params?: {
    limit?: number
    offset?: number
    unread_only?: boolean
    type?: string
  }): Promise<NotificationListResponse> {
    const response = await apiClient.get<ApiResponse<NotificationListResponse>>('/notifications', {
      params: params ?? {},
    })
    const data = response.data?.data ?? response.data
    return {
      notifications: data?.notifications ?? [],
      total: data?.total ?? 0,
      unread_count: data?.unread_count ?? 0,
    }
  }

  async getUnreadCount(): Promise<number> {
    const response = await apiClient.get<ApiResponse<{ unread_count: number }>>(
      '/notifications/unread-count',
    )
    const data = response.data?.data ?? response.data
    return data?.unread_count ?? 0
  }

  async getNotification(id: string): Promise<NotificationItem> {
    const response = await apiClient.get<ApiResponse<NotificationItem>>(`/notifications/${id}`)
    return (response.data?.data ?? response.data) as NotificationItem
  }

  async markAsRead(id: string): Promise<void> {
    await apiClient.put(`/notifications/${id}/read`)
  }

  async markAllAsRead(): Promise<void> {
    await apiClient.put('/notifications/bulk-read')
  }

  async getPreferences(): Promise<NotificationPreferences> {
    const response = await apiClient.get<ApiResponse<NotificationPreferences>>(
      '/notifications/preferences',
    )
    return (response.data?.data ?? response.data) as NotificationPreferences
  }

  async updatePreferences(prefs: Partial<NotificationPreferences>): Promise<NotificationPreferences> {
    const response = await apiClient.put<ApiResponse<NotificationPreferences>>(
      '/notifications/preferences',
      prefs,
    )
    return (response.data?.data ?? response.data) as NotificationPreferences
  }

  async getStats(): Promise<{ total: number; unread: number; [key: string]: unknown }> {
    const response = await apiClient.get<ApiResponse<{ total?: number; unread?: number }>>(
      '/notifications/stats',
    )
    const data = response.data?.data ?? response.data
    return {
      total: data?.total ?? 0,
      unread: (data as { unread_count?: number })?.unread_count ?? 0,
    }
  }
}

export const notificationApi = new NotificationApiService()
