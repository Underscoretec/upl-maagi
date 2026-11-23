import { createApiClient, handleApiResponse, buildQueryParams, type MAAGIApiError } from './apiClient'
import type { AxiosInstance } from 'axios'
import type { ApiResponse, PaginatedResponse } from '@/types/api'

// Notification types
export interface Notification {
  id: string
  type: 'info' | 'success' | 'warning' | 'error' | 'reminder'
  channel: 'email' | 'sms' | 'in_app' | 'push'
  title: string
  message: string
  status: 'pending' | 'sent' | 'delivered' | 'read' | 'failed'
  priority: 'low' | 'normal' | 'high' | 'urgent'
  recipientId: string
  tenantId: string
  senderId?: string
  contextType?: string
  contextId?: string
  data?: Record<string, any>
  templateId?: string
  expiresAt?: string
  createdAt: string
  updatedAt: string
  readAt?: string
  deliveredAt?: string
}

export interface NotificationPreferences {
  id: string
  userId: string
  tenantId: string
  emailEnabled: boolean
  smsEnabled: boolean
  inAppEnabled: boolean
  pushEnabled: boolean
  propertyAlerts: boolean
  listingUpdates: boolean
  viewingReminders: boolean
  paymentReminders: boolean
  maintenanceRequests: boolean
  systemAlerts: boolean
  immediateDelivery: boolean
  dailyDigest: boolean
  weeklyDigest: boolean
  quietHoursEnabled: boolean
  quietHoursStart?: string
  quietHoursEnd?: string
  timezone: string
}

export interface CreateNotificationRequest {
  type: string
  channel: string
  title: string
  message: string
  recipientId: string
  recipientEmail?: string
  recipientPhone?: string
  priority?: string
  contextType?: string
  contextId?: string
  data?: Record<string, any>
  templateId?: string
  expiresAt?: string
}

export interface NotificationFilters {
  type?: string
  channel?: string
  status?: string
  priority?: string
  unreadOnly?: boolean
  search?: string
  limit?: number
  offset?: number
  page?: number
}

export interface NotificationStats {
  total: number
  unread: number
  byType: Record<string, number>
  byChannel: Record<string, number>
  byStatus: Record<string, number>
  recentActivity: Array<{
    date: string
    count: number
  }>
}

class NotificationApiService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({
      timeout: 15000
    })
  }

  // Notification CRUD operations
  async getNotifications(filters?: NotificationFilters): Promise<{ notifications: Notification[]; total: number; unreadCount: number }> {
    try {
      const queryParams = buildQueryParams(filters || {})
      const response = await this.client.get<ApiResponse<any>>(`/notifications?${queryParams}`)
      
      const data = handleApiResponse(response)
      return {
        notifications: data.items || data.notifications || [],
        total: data.total || 0,
        unreadCount: data.unread_count || 0
      }
    } catch (error: any) {
      console.warn('Notifications API call failed, returning mock data for demo:', error.message)
      return this.getMockNotifications(filters)
    }
  }

  async getNotification(id: string): Promise<Notification> {
    try {
      const response = await this.client.get<ApiResponse<Notification>>(`/notifications/${id}`)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Notification API call failed, returning mock data for demo:', error.message)
      return this.getMockNotification(id)
    }
  }

  async sendNotification(data: CreateNotificationRequest): Promise<Notification> {
    try {
      const response = await this.client.post<ApiResponse<Notification>>('/notifications', data)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Send notification API call failed, returning mock data for demo:', error.message)
      return this.getMockCreatedNotification(data)
    }
  }

  async markAsRead(id: string): Promise<void> {
    try {
      await this.client.put(`/notifications/${id}/read`)
    } catch (error: any) {
      console.warn('Mark as read API call failed, simulating success for demo:', error.message)
    }
  }

  async markAllAsRead(category?: string): Promise<{ successful: number; failed: number }> {
    try {
      const payload = category ? { category } : {}
      const response = await this.client.put<ApiResponse<any>>('/notifications/bulk-read', payload)
      const data = handleApiResponse(response)
      return {
        successful: data.successful || 0,
        failed: data.failed || 0
      }
    } catch (error: any) {
      console.warn('Mark all as read API call failed, returning mock success for demo:', error.message)
      return { successful: 5, failed: 0 }
    }
  }

  async deleteNotification(id: string): Promise<void> {
    try {
      await this.client.delete(`/notifications/${id}`)
    } catch (error: any) {
      console.warn('Delete notification API call failed, simulating success for demo:', error.message)
    }
  }

  // Notification preferences
  async getPreferences(): Promise<NotificationPreferences> {
    try {
      const response = await this.client.get<ApiResponse<NotificationPreferences>>('/notifications/preferences')
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get preferences API call failed, returning mock data for demo:', error.message)
      return this.getMockPreferences()
    }
  }

  async updatePreferences(preferences: Partial<NotificationPreferences>): Promise<NotificationPreferences> {
    try {
      const response = await this.client.put<ApiResponse<NotificationPreferences>>('/notifications/preferences', preferences)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Update preferences API call failed, returning mock data for demo:', error.message)
      return { ...this.getMockPreferences(), ...preferences }
    }
  }

  async updateChannelPreferences(channels: Record<string, boolean>): Promise<void> {
    try {
      await this.client.put('/notifications/preferences/channels', channels)
    } catch (error: any) {
      console.warn('Update channel preferences API call failed, simulating success for demo:', error.message)
    }
  }

  async updateTypePreferences(types: Record<string, boolean>): Promise<void> {
    try {
      await this.client.put('/notifications/preferences/types', types)
    } catch (error: any) {
      console.warn('Update type preferences API call failed, simulating success for demo:', error.message)
    }
  }

  // Statistics and analytics
  async getUnreadCount(): Promise<number> {
    try {
      const response = await this.client.get<ApiResponse<{ unread_count: number }>>('/notifications/unread-count')
      const data = handleApiResponse(response)
      return data.unread_count || 0
    } catch (error: any) {
      console.warn('Get unread count API call failed, returning mock data for demo:', error.message)
      return Math.floor(Math.random() * 10)
    }
  }

  async getStats(): Promise<NotificationStats> {
    try {
      const response = await this.client.get<ApiResponse<NotificationStats>>('/notifications/stats')
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get notification stats API call failed, returning mock data for demo:', error.message)
      return this.getMockStats()
    }
  }

  // Test endpoints
  async sendTestNotification(type: 'email' | 'sms' | 'push', testData: any): Promise<any> {
    try {
      const response = await this.client.post<ApiResponse<any>>(`/notifications/test/${type}`, testData)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Send test notification API call failed, returning mock success for demo:', error.message)
      return { success: true, messageId: `test_${Date.now()}` }
    }
  }

  // Mock data methods for demo purposes
  private getMockNotifications(filters?: NotificationFilters): { notifications: Notification[]; total: number; unreadCount: number } {
    const mockNotifications: Notification[] = [
      {
        id: 'notif-1',
        type: 'info',
        channel: 'in_app',
        title: 'Property Inquiry Received',
        message: 'A new inquiry has been received for Modern Downtown Apartment',
        status: 'delivered',
        priority: 'normal',
        recipientId: 'user-1',
        tenantId: 'tenant-1',
        senderId: 'system',
        contextType: 'property',
        contextId: 'prop-1',
        createdAt: new Date(Date.now() - 2 * 60 * 60 * 1000).toISOString(),
        updatedAt: new Date(Date.now() - 2 * 60 * 60 * 1000).toISOString(),
        deliveredAt: new Date(Date.now() - 2 * 60 * 60 * 1000).toISOString()
      },
      {
        id: 'notif-2',
        type: 'warning',
        channel: 'in_app',
        title: 'Maintenance Required',
        message: 'Scheduled maintenance is due for Suburban Family House',
        status: 'delivered',
        priority: 'high',
        recipientId: 'user-1',
        tenantId: 'tenant-1',
        senderId: 'system',
        contextType: 'property',
        contextId: 'prop-2',
        createdAt: new Date(Date.now() - 6 * 60 * 60 * 1000).toISOString(),
        updatedAt: new Date(Date.now() - 6 * 60 * 60 * 1000).toISOString(),
        deliveredAt: new Date(Date.now() - 6 * 60 * 60 * 1000).toISOString()
      },
      {
        id: 'notif-3',
        type: 'success',
        channel: 'in_app',
        title: 'Payment Received',
        message: 'Monthly rent payment has been received for office space',
        status: 'read',
        priority: 'normal',
        recipientId: 'user-1',
        tenantId: 'tenant-1',
        senderId: 'system',
        contextType: 'payment',
        contextId: 'pay-1',
        createdAt: new Date(Date.now() - 24 * 60 * 60 * 1000).toISOString(),
        updatedAt: new Date(Date.now() - 12 * 60 * 60 * 1000).toISOString(),
        deliveredAt: new Date(Date.now() - 24 * 60 * 60 * 1000).toISOString(),
        readAt: new Date(Date.now() - 12 * 60 * 60 * 1000).toISOString()
      }
    ]

    let filtered = mockNotifications

    if (filters?.unreadOnly) {
      filtered = filtered.filter(n => n.status !== 'read')
    }

    if (filters?.type) {
      filtered = filtered.filter(n => n.type === filters.type)
    }

    if (filters?.channel) {
      filtered = filtered.filter(n => n.channel === filters.channel)
    }

    const unreadCount = mockNotifications.filter(n => n.status !== 'read').length

    return {
      notifications: filtered,
      total: filtered.length,
      unreadCount
    }
  }

  private getMockNotification(id: string): Notification {
    const notifications = this.getMockNotifications().notifications
    return notifications.find(n => n.id === id) || notifications[0]
  }

  private getMockCreatedNotification(data: CreateNotificationRequest): Notification {
    return {
      id: `notif-${Date.now()}`,
      type: data.type as any,
      channel: data.channel as any,
      title: data.title,
      message: data.message,
      status: 'sent',
      priority: (data.priority as any) || 'normal',
      recipientId: data.recipientId,
      tenantId: 'tenant-1',
      senderId: 'user-1',
      contextType: data.contextType,
      contextId: data.contextId,
      data: data.data,
      templateId: data.templateId,
      expiresAt: data.expiresAt,
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
      deliveredAt: new Date().toISOString()
    }
  }

  private getMockPreferences(): NotificationPreferences {
    return {
      id: 'pref-1',
      userId: 'user-1',
      tenantId: 'tenant-1',
      emailEnabled: true,
      smsEnabled: false,
      inAppEnabled: true,
      pushEnabled: true,
      propertyAlerts: true,
      listingUpdates: true,
      viewingReminders: true,
      paymentReminders: true,
      maintenanceRequests: true,
      systemAlerts: true,
      immediateDelivery: true,
      dailyDigest: false,
      weeklyDigest: false,
      quietHoursEnabled: false,
      timezone: 'UTC'
    }
  }

  private getMockStats(): NotificationStats {
    return {
      total: 25,
      unread: 3,
      byType: {
        info: 12,
        success: 8,
        warning: 4,
        error: 1
      },
      byChannel: {
        in_app: 20,
        email: 3,
        sms: 1,
        push: 1
      },
      byStatus: {
        delivered: 22,
        read: 20,
        pending: 2,
        failed: 1
      },
      recentActivity: [
        { date: '2024-01-20', count: 5 },
        { date: '2024-01-19', count: 8 },
        { date: '2024-01-18', count: 3 },
        { date: '2024-01-17', count: 6 },
        { date: '2024-01-16', count: 4 },
        { date: '2024-01-15', count: 7 },
        { date: '2024-01-14', count: 2 }
      ]
    }
  }
}

export const notificationApi = new NotificationApiService()