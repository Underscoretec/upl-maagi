import { apiClient } from '@/services/apiClient'
import { formatTimestamp } from '@/utils/date'

interface Notification {
  id: string
  title: string
  message: string
  type: 'info' | 'warning' | 'error' | 'success'
  priority: 'low' | 'medium' | 'high' | 'urgent'
  is_read: boolean
  category: 'payment' | 'maintenance' | 'lease' | 'general' | 'emergency'
  created_at: string
  read_at?: string
  action_url?: string
  property_id?: string
}

interface Message {
  id: string
  sender_name: string
  sender_type: 'property_manager' | 'maintenance' | 'system' | 'tenant'
  subject: string
  message: string
  is_read: boolean
  thread_id?: string
  created_at: string
  read_at?: string
  attachments?: Array<{
    id: string
    name: string
    url: string
    type: string
  }>
  property_id?: string
}

interface Conversation {
  id: string
  subject: string
  type: string
  status: string
  participant_count: number
  message_count: number
  last_message_at?: string
  created_at: string
  updated_at: string
  participants: Array<{
    id: string
    user_id: string
    user_name: string
    role: string
    is_muted: boolean
    joined_at: string
  }>
  last_message?: {
    id: string
    sender_name: string
    content: string
    created_at: string
  }
}

interface CommunicationStats {
  unread_notifications: number
  unread_messages: number
  new_announcements: number
  total_unread: number
}

class CommunicationApiService {
  // Note: apiClient already has /api/v1 as baseURL, so we don't add it here for API calls
  private readonly baseUrl = ''
  // SSE connections use EventSource directly (not axios), so they need the full URL path
  private readonly sseBaseUrl = '/api/v1'

  // ===== NOTIFICATIONS =====
  async getNotifications(filters: {
    is_read?: boolean
    category?: string
    priority?: string
    property_id?: string
    limit?: number
    page?: number
  } = {}): Promise<Notification[]> {
    try {
      // Build query params
      const params: Record<string, string> = {}
      if (filters.limit) params.page_size = String(filters.limit)
      if (filters.page) params.page = String(filters.page)
      if (filters.is_read !== undefined) params.unread_only = String(!filters.is_read)

      const response = await apiClient.get(`${this.baseUrl}/notifications`, { params })

      // Handle API response wrapper
      const data = response.data?.data || response.data
      // New format: data.items; legacy: data.notifications
      const notifications = data?.items || data?.notifications || []

      return notifications.map((notif: any) => ({
        id: notif.id,
        title: notif.title,
        message: notif.message || notif.content,
        type: this.mapNotificationType(notif.type),
        priority: notif.priority || 'medium',
        is_read: notif.is_read || notif.read_at !== null,
        category: this.mapNotificationCategory(notif.context_type),
        created_at: notif.created_at,
        read_at: notif.read_at,
        action_url: notif.action_url || this.buildActionUrl(notif.context_type, notif.context_id),
        property_id: notif.property_id
      }))
    } catch (error) {
      console.warn('Notifications endpoint error, using fallback:', error)
      return []
    }
  }

  async markNotificationAsRead(notificationId: string): Promise<void> {
    try {
      await apiClient.put(`${this.baseUrl}/notifications/${notificationId}/read`)
    } catch (error) {
      console.warn('Mark notification read endpoint error:', error)
      throw error
    }
  }

  async markAllNotificationsAsRead(): Promise<void> {
    try {
      await apiClient.put(`${this.baseUrl}/notifications/bulk-read`, {
        notification_ids: [] // Empty array means mark all
      })
    } catch (error) {
      console.warn('Mark all notifications read endpoint error:', error)
      throw error
    }
  }

  // ===== MESSAGES (via Conversations) =====
  async getConversations(filters: {
    status?: string
    type?: string
    property_id?: string
    limit?: number
    page?: number
  } = {}): Promise<Conversation[]> {
    try {
      const params: Record<string, string> = {}
      if (filters.limit) params.page_size = String(filters.limit)
      if (filters.page) params.page = String(filters.page)
      if (filters.status) params.status = filters.status
      if (filters.type) params.type = filters.type
      if (filters.property_id) params.property_id = filters.property_id

      const response = await apiClient.get(`${this.baseUrl}/conversations`, { params, timeout: 5000 })

      // Handle API response wrapper
      const data = response.data?.data || response.data
      // New format: data.items; legacy: data.conversations
      const conversations = data?.items || data?.conversations || []

      return conversations.map((conv: any) => ({
        id: conv.id,
        subject: conv.subject,
        type: conv.type,
        status: conv.status,
        participant_count: conv.participant_count,
        message_count: conv.message_count,
        last_message_at: conv.last_message_at,
        created_at: conv.created_at,
        updated_at: conv.updated_at,
        participants: (conv.participants || []).map((p: any) => ({
          id: p.id,
          user_id: p.user_id,
          user_name: p.user_name,
          role: p.role,
          is_muted: p.is_muted,
          joined_at: p.joined_at
        })),
        last_message: conv.last_message
      }))
    } catch (error) {
      console.warn('Conversations endpoint error:', error)
      return []
    }
  }

  // Legacy getMessages - now returns conversations as message threads
  async getMessages(filters: {
    is_read?: boolean
    thread_id?: string
    sender_type?: string
    property_id?: string
    limit?: number
    page?: number
  } = {}): Promise<Message[]> {
    try {
      // Get conversations and transform them to message format for backward compatibility
      const conversations = await this.getConversations({
        property_id: filters.property_id,
        limit: filters.limit,
        page: filters.page
      })

      // Transform conversations to message format
      return conversations.map((conv) => ({
        id: conv.id,
        sender_name: this.getOtherParticipantName(conv.participants, conv.last_message),
        sender_type: this.inferSenderType(conv.participants, conv.type) as Message['sender_type'],
        subject: conv.subject,
        message: conv.last_message?.content || '',
        is_read: true, // Will be updated when we fetch unread counts
        thread_id: conv.id,
        created_at: conv.last_message_at || conv.created_at,
        read_at: undefined,
        property_id: filters.property_id
      }))
    } catch (error) {
      console.warn('Messages endpoint error:', error)
      return []
    }
  }

  async getConversationMessages(conversationId: string, page = 1, pageSize = 50): Promise<any[]> {
    try {
      const response = await apiClient.get(
        `${this.baseUrl}/conversations/${conversationId}/messages`,
        { params: { page, page_size: pageSize } }
      )

      const data = response.data?.data || response.data
      return data?.messages || []
    } catch (error) {
      console.warn('Get conversation messages error:', error)
      return []
    }
  }

  async markMessageAsRead(messageId: string): Promise<void> {
    // For conversations, we mark all messages in the conversation as read
    try {
      await apiClient.put(`${this.baseUrl}/conversations/${messageId}/read`)
    } catch (error) {
      console.warn('Mark message read endpoint error:', error)
      throw error
    }
  }

  async sendMessage(data: {
    recipient_id?: string
    recipient_type?: 'property_manager' | 'maintenance' | 'system'
    subject: string
    message: string
    thread_id?: string
    property_id?: string
  }): Promise<Message> {
    try {
      if (data.thread_id) {
        // Send message to existing conversation
        const response = await apiClient.post(
          `${this.baseUrl}/conversations/${data.thread_id}/messages`,
          { content: data.message, content_type: 'text' }
        )
        const msgData = response.data?.data || response.data
        return {
          id: msgData.id,
          sender_name: 'You',
          sender_type: 'tenant',
          subject: data.subject,
          message: msgData.content,
          is_read: true,
          thread_id: data.thread_id,
          created_at: msgData.created_at
        }
      } else {
        // Create new conversation with initial message
        // For renters creating support conversations, we set creator_type to 'renter'
        // This allows staff to see unclaimed support conversations
        const response = await apiClient.post(`${this.baseUrl}/conversations`, {
          subject: data.subject,
          type: 'support',
          creator_type: 'renter', // Identify creator as a renter
          property_id: data.property_id,
          participants: data.recipient_id ? [{
            user_id: data.recipient_id,
            participant_type: data.recipient_type || 'staff',
            role: 'member'
          }] : [],
          initial_message: data.message
        })
        const convData = response.data?.data || response.data
        return {
          id: convData.id,
          sender_name: 'You',
          sender_type: 'tenant',
          subject: data.subject,
          message: data.message,
          is_read: true,
          thread_id: convData.id,
          created_at: convData.created_at
        }
      }
    } catch (error) {
      console.warn('Send message error:', error)
      throw error
    }
  }

  // ===== COMMUNICATION STATS =====
  async getCommunicationStats(propertyId?: string): Promise<CommunicationStats> {
    try {
      // Fetch notification unread count
      const notifResponse = await apiClient.get(`${this.baseUrl}/notifications/unread-count`)
      const notifData = notifResponse.data?.data || notifResponse.data
      const unreadNotifications = notifData?.unread_count || 0

      // Fetch conversation unread counts
      let unreadMessages = 0
      try {
        const convResponse = await apiClient.get(`${this.baseUrl}/conversations/unread-counts`, { timeout: 5000 })
        const convData = convResponse.data?.data || convResponse.data
        const counts = convData?.counts || {}
        unreadMessages = Object.values(counts).reduce((sum: number, count) => sum + (count as number), 0)
      } catch {
        // Conversations unread counts may not be available
      }

      return {
        unread_notifications: unreadNotifications,
        unread_messages: unreadMessages,
        new_announcements: 0, // Could be fetched from announcements if needed
        total_unread: unreadNotifications + unreadMessages
      }
    } catch (error) {
      console.warn('Communication stats error:', error)
      return {
        unread_notifications: 0,
        unread_messages: 0,
        new_announcements: 0,
        total_unread: 0
      }
    }
  }

  // ===== SSE REALTIME CONNECTION =====
  connectToRealtimeNotifications(onMessage: (event: any) => void): EventSource | null {
    try {
      const token = localStorage.getItem('maagi_access_token') || localStorage.getItem('token')
      if (!token) {
        console.warn('No auth token available for SSE connection')
        return null
      }

      // EventSource doesn't use axios, so we need the full URL path including /api/v1
      const eventSource = new EventSource(
        `${this.sseBaseUrl}/realtime/sse/notifications?token=${encodeURIComponent(token)}`
      )

      eventSource.onmessage = (event) => {
        try {
          const data = JSON.parse(event.data)
          onMessage(data)
        } catch (e) {
          console.warn('Failed to parse SSE message:', e)
        }
      }

      eventSource.onerror = (error) => {
        console.warn('SSE notifications connection error:', error)
      }

      return eventSource
    } catch (error) {
      console.warn('Failed to establish SSE connection:', error)
      return null
    }
  }

  connectToRealtimeMessaging(onMessage: (event: any) => void): EventSource | null {
    try {
      const token = localStorage.getItem('maagi_access_token') || localStorage.getItem('token')
      if (!token) {
        console.warn('No auth token available for SSE connection')
        return null
      }

      // EventSource doesn't use axios, so we need the full URL path including /api/v1
      const eventSource = new EventSource(
        `${this.sseBaseUrl}/realtime/sse/messaging?token=${encodeURIComponent(token)}`
      )

      eventSource.addEventListener('messaging_update', (event: MessageEvent) => {
        try {
          const data = JSON.parse(event.data)
          onMessage(data)
        } catch (e) {
          console.warn('Failed to parse SSE messaging message:', e)
        }
      })

      eventSource.onerror = (error) => {
        console.warn('SSE messaging connection error:', error)
      }

      return eventSource
    } catch (error) {
      console.warn('Failed to establish SSE messaging connection:', error)
      return null
    }
  }

  connectToRealtimeAnnouncements(onMessage: (event: any) => void): EventSource | null {
    try {
      const token = localStorage.getItem('maagi_access_token') || localStorage.getItem('token')
      if (!token) {
        console.warn('No auth token available for SSE announcements connection')
        return null
      }

      // EventSource doesn't use axios, so we need the full URL path including /api/v1
      const eventSource = new EventSource(
        `${this.sseBaseUrl}/realtime/sse/announcements?token=${encodeURIComponent(token)}`
      )

      eventSource.addEventListener('announcement_update', (event: MessageEvent) => {
        try {
          const data = JSON.parse(event.data)
          console.log('Received realtime announcement:', data)
          onMessage(data)
        } catch (e) {
          console.warn('Failed to parse SSE announcement message:', e)
        }
      })

      eventSource.onerror = (error) => {
        console.warn('SSE announcements connection error:', error)
      }

      eventSource.onopen = () => {
        console.log('SSE announcements connection established')
      }

      return eventSource
    } catch (error) {
      console.warn('Failed to establish SSE announcements connection:', error)
      return null
    }
  }

  // ===== UTILITY METHODS =====
  private mapNotificationType(type: string): 'info' | 'warning' | 'error' | 'success' {
    switch (type?.toLowerCase()) {
      case 'error':
      case 'failure':
        return 'error'
      case 'warning':
      case 'alert':
        return 'warning'
      case 'success':
      case 'completed':
        return 'success'
      default:
        return 'info'
    }
  }

  private mapNotificationCategory(contextType: string): Notification['category'] {
    switch (contextType?.toLowerCase()) {
      case 'payment':
      case 'invoice':
      case 'financial':
        return 'payment'
      case 'maintenance':
      case 'work_order':
        return 'maintenance'
      case 'lease':
      case 'rental':
        return 'lease'
      case 'emergency':
        return 'emergency'
      default:
        return 'general'
    }
  }

  private buildActionUrl(contextType: string, contextId: string): string | undefined {
    if (!contextType || !contextId) return undefined

    switch (contextType.toLowerCase()) {
      case 'payment':
      case 'invoice':
        return `/renter/payments/${contextId}`
      case 'maintenance':
      case 'work_order':
        return `/renter/maintenance/${contextId}`
      case 'lease':
        return `/renter/lease`
      default:
        return undefined
    }
  }

  private getOtherParticipantName(participants: Conversation['participants'], lastMessage?: any): string {
    // Try to get name from last_message sender first
    if (lastMessage?.sender_name) {
      return lastMessage.sender_name
    }

    // Find the first participant that's not the current user (simplified)
    if (participants && participants.length > 0) {
      const other = participants.find(p => p.role === 'admin' || p.role === 'owner')
      if (other?.user_name) return other.user_name
      if (participants[0]?.user_name) return participants[0].user_name
    }

    // Default to "Property Manager" instead of "Unknown" for a better user experience
    return 'Property Manager'
  }

  private inferSenderType(participants: Conversation['participants'], conversationType?: string): string {
    // Infer from conversation type if available
    if (conversationType) {
      const type = conversationType.toLowerCase()
      if (type === 'maintenance') return 'maintenance'
      if (type === 'support') return 'property_manager'
    }

    // Try to infer from participants
    if (participants && participants.length > 0) {
      const other = participants.find(p => p.role === 'admin' || p.role === 'owner')
      if (other?.user_name) {
        const name = other.user_name.toLowerCase()
        if (name.includes('maintenance') || name.includes('repair')) return 'maintenance'
        if (name.includes('manager') || name.includes('property')) return 'property_manager'
      }
    }

    // Default to property_manager for staff-initiated conversations
    return 'property_manager'
  }

  formatNotificationTime(createdAt: string): string {
    const date = new Date(createdAt)
    const now = new Date()
    const diffMs = now.getTime() - date.getTime()
    const diffHours = Math.floor(diffMs / (1000 * 60 * 60))
    const diffDays = Math.floor(diffHours / 24)

    if (diffHours < 1) {
      return 'Just now'
    } else if (diffHours < 24) {
      return `${diffHours}h ago`
    } else if (diffDays < 7) {
      return `${diffDays}d ago`
    } else {
      return formatTimestamp(date)
    }
  }

  getNotificationIcon(category: string): string {
    switch (category) {
      case 'payment':
        return 'CreditCardIcon'
      case 'maintenance':
        return 'WrenchScrewdriverIcon'
      case 'lease':
        return 'DocumentTextIcon'
      case 'emergency':
        return 'ExclamationTriangleIcon'
      case 'general':
      default:
        return 'BellIcon'
    }
  }

  getNotificationPriorityColor(priority: string): string {
    switch (priority) {
      case 'urgent':
        return 'red'
      case 'high':
        return 'orange'
      case 'medium':
        return 'yellow'
      case 'low':
      default:
        return 'blue'
    }
  }
}

export const communicationApi = new CommunicationApiService()
export default communicationApi

export type { Notification, Message, Conversation, CommunicationStats }
