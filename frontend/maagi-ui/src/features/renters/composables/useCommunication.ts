import { reactive, computed, watch, onMounted, onUnmounted, ref } from 'vue'
import { useAuthStore } from '@/stores/auth'
import communicationApi from '../services/communicationApi'
import type {
  Notification,
  Message,
  Conversation,
  CommunicationStats
} from '../services/communicationApi'

interface CommunicationState {
  // Data
  notifications: Notification[]
  messages: Message[]
  conversations: Conversation[]
  stats: CommunicationStats | null

  // UI State
  loading: boolean
  error: string | null

  // Pagination
  notifications_pagination: {
    page: number
    limit: number
    total: number
    has_more: boolean
  }
  messages_pagination: {
    page: number
    limit: number
    total: number
    has_more: boolean
  }

  // SSE Connection State
  sse_connected: boolean
  sse_reconnecting: boolean

  // Meta
  last_updated: Date | null
  has_loaded_initial_data: boolean
}

export function useCommunication() {
  const authStore = useAuthStore()

  // SSE EventSource references
  const notificationEventSource = ref<EventSource | null>(null)
  const messagingEventSource = ref<EventSource | null>(null)

  // Reactive state
  const state = reactive<CommunicationState>({
    notifications: [],
    messages: [],
    conversations: [],
    stats: null,
    loading: false,
    error: null,
    notifications_pagination: {
      page: 1,
      limit: 20,
      total: 0,
      has_more: false
    },
    messages_pagination: {
      page: 1,
      limit: 20,
      total: 0,
      has_more: false
    },
    sse_connected: false,
    sse_reconnecting: false,
    last_updated: null,
    has_loaded_initial_data: false
  })

  // Polling interval reference (fallback when SSE is unavailable)
  let pollingInterval: number | null = null
  let reconnectTimeout: number | null = null
  const MAX_SSE_RETRIES = 2
  let sseRetryCount = 0

  // Computed properties
  const unreadNotifications = computed(() =>
    state.notifications.filter(n => !n.is_read)
  )

  const unreadMessages = computed(() =>
    state.messages.filter(m => !m.is_read)
  )

  const urgentNotifications = computed(() =>
    state.notifications.filter(n => !n.is_read && n.priority === 'urgent')
  )

  const highPriorityNotifications = computed(() =>
    state.notifications.filter(n => !n.is_read && (n.priority === 'urgent' || n.priority === 'high'))
  )

  const totalUnreadCount = computed(() => {
    return (state.stats?.total_unread || 0) ||
           (unreadNotifications.value.length + unreadMessages.value.length)
  })

  const hasUrgentCommunications = computed(() => {
    return urgentNotifications.value.length > 0
  })

  // Error handling
  const setError = (error: string | null): void => {
    state.error = error
  }

  const clearError = (): void => {
    state.error = null
  }

  // ===== SSE REALTIME CONNECTIONS =====

  const connectSSE = (): void => {
    if (!authStore.isAuthenticated) return

    // Connect to notifications SSE
    notificationEventSource.value = communicationApi.connectToRealtimeNotifications((event) => {
      handleNotificationEvent(event)
    })

    // Connect to messaging SSE
    messagingEventSource.value = communicationApi.connectToRealtimeMessaging((event) => {
      handleMessagingEvent(event)
    })

    if (notificationEventSource.value || messagingEventSource.value) {
      state.sse_connected = true
      state.sse_reconnecting = false
      sseRetryCount = 0
      // Stop polling since we have SSE
      stopPolling()
    }

    // Setup reconnection handlers
    if (notificationEventSource.value) {
      notificationEventSource.value.onerror = () => {
        handleSSEError()
      }
    }

    if (messagingEventSource.value) {
      messagingEventSource.value.onerror = () => {
        handleSSEError()
      }
    }
  }

  const disconnectSSE = (): void => {
    if (notificationEventSource.value) {
      notificationEventSource.value.close()
      notificationEventSource.value = null
    }

    if (messagingEventSource.value) {
      messagingEventSource.value.close()
      messagingEventSource.value = null
    }

    state.sse_connected = false

    if (reconnectTimeout) {
      clearTimeout(reconnectTimeout)
      reconnectTimeout = null
    }
  }

  const handleSSEError = (): void => {
    state.sse_connected = false

    if (!state.sse_reconnecting && sseRetryCount < MAX_SSE_RETRIES) {
      state.sse_reconnecting = true
      sseRetryCount++

      // Try to reconnect after 5 seconds
      reconnectTimeout = window.setTimeout(() => {
        state.sse_reconnecting = false
        if (authStore.isAuthenticated) {
          disconnectSSE()
          connectSSE()
        }
      }, 5000)
    } else if (sseRetryCount >= MAX_SSE_RETRIES) {
      // Stop retrying SSE, fall back to polling only
      disconnectSSE()
      startPolling(60000) // 60 seconds polling as fallback
    }
  }

  const handleNotificationEvent = (event: any): void => {
    console.log('SSE Notification event:', event)

    // Handle different notification event types
    if (event.type === 'notification') {
      // Add new notification to the top of the list
      const newNotification: Notification = {
        id: event.data?.id || `notif-${Date.now()}`,
        title: event.data?.title || 'New Notification',
        message: event.data?.message || event.data?.content || '',
        type: event.data?.type || 'info',
        priority: event.data?.priority || 'medium',
        is_read: false,
        category: event.data?.category || 'general',
        created_at: event.timestamp || new Date().toISOString(),
        action_url: event.data?.action_url,
        property_id: event.data?.property_id
      }

      // Add to beginning of list
      state.notifications.unshift(newNotification)

      // Update stats
      if (state.stats) {
        state.stats.unread_notifications++
        state.stats.total_unread++
      }
    }

    state.last_updated = new Date()
  }

  const handleMessagingEvent = (event: any): void => {
    console.log('SSE Messaging event:', event)

    // Get event type - be permissive to handle different backend formats
    const eventType = event.event_type || event.type || ''

    // Handle message-related events
    if (eventType === 'message' || eventType === 'new_message' ||
        eventType === 'messaging_update' || eventType === '' || !eventType) {
      // New message received - refresh messages/conversations
      console.log('Renter communication - Refreshing messages due to event:', eventType || 'unknown')
      fetchMessages({ limit: 20 })
      if (state.stats) {
        state.stats.unread_messages++
        state.stats.total_unread++
      }
    }

    // Handle conversation events
    if (eventType === 'conversation') {
      // Conversation update (new, archived, etc.)
      fetchConversations({ limit: 10 })
    }

    // Handle read receipt events
    if (eventType === 'read_receipt') {
      // Update read status in conversations if applicable
      fetchMessages({ limit: 20 })
    }

    state.last_updated = new Date()
  }

  // ===== DATA FETCHING METHODS =====

  const fetchNotifications = async (options: {
    page?: number
    limit?: number
    append?: boolean
    filters?: {
      is_read?: boolean
      category?: string
      priority?: string
    }
  } = {}): Promise<void> => {
    try {
      const { page = 1, limit = 20, append = false, filters = {} } = options

      const notifications = await communicationApi.getNotifications({
        ...filters,
        page,
        limit
      })

      if (append) {
        state.notifications.push(...notifications)
      } else {
        state.notifications = notifications
      }

      // Update pagination
      state.notifications_pagination = {
        page,
        limit,
        total: notifications.length,
        has_more: notifications.length === limit
      }

    } catch (error) {
      console.error('Failed to fetch notifications:', error)
      setError('Failed to load notifications')
    }
  }

  const fetchConversations = async (options: {
    page?: number
    limit?: number
    filters?: {
      status?: string
      type?: string
      property_id?: string
    }
  } = {}): Promise<void> => {
    try {
      const { page = 1, limit = 20, filters = {} } = options

      const conversations = await communicationApi.getConversations({
        ...filters,
        page,
        limit
      })

      state.conversations = conversations

    } catch (error) {
      console.error('Failed to fetch conversations:', error)
      setError('Failed to load conversations')
    }
  }

  const fetchMessages = async (options: {
    page?: number
    limit?: number
    append?: boolean
    filters?: {
      is_read?: boolean
      thread_id?: string
      sender_type?: string
    }
  } = {}): Promise<void> => {
    try {
      const { page = 1, limit = 20, append = false, filters = {} } = options

      const messages = await communicationApi.getMessages({
        ...filters,
        page,
        limit
      })

      if (append) {
        state.messages.push(...messages)
      } else {
        state.messages = messages
      }

      // Update pagination
      state.messages_pagination = {
        page,
        limit,
        total: messages.length,
        has_more: messages.length === limit
      }

    } catch (error) {
      console.error('Failed to fetch messages:', error)
      setError('Failed to load messages')
    }
  }

  const fetchConversationMessages = async (conversationId: string, page = 1): Promise<any[]> => {
    try {
      return await communicationApi.getConversationMessages(conversationId, page)
    } catch (error) {
      console.error('Failed to fetch conversation messages:', error)
      setError('Failed to load messages')
      return []
    }
  }

  const fetchCommunicationStats = async (propertyId?: string): Promise<void> => {
    try {
      const stats = await communicationApi.getCommunicationStats(propertyId)
      state.stats = stats
    } catch (error) {
      console.error('Failed to fetch communication stats:', error)
      setError('Failed to load communication statistics')
    }
  }

  const fetchAllCommunicationData = async (propertyId?: string): Promise<void> => {
    if (!authStore.isAuthenticated) {
      setError('User not authenticated')
      return
    }

    state.loading = true
    clearError()

    try {
      // Fetch all data in parallel
      await Promise.allSettled([
        fetchNotifications({ limit: 10 }),
        fetchMessages({ limit: 10 }),
        fetchConversations({ limit: 10 }),
        fetchCommunicationStats(propertyId)
      ])

      state.last_updated = new Date()
      state.has_loaded_initial_data = true
    } catch (error) {
      console.error('Failed to fetch communication data:', error)
      setError('Failed to load communication information')
    } finally {
      state.loading = false
    }
  }

  // ===== ACTION METHODS =====

  const markNotificationAsRead = async (notificationId: string): Promise<void> => {
    try {
      await communicationApi.markNotificationAsRead(notificationId)

      // Update local state
      const notification = state.notifications.find(n => n.id === notificationId)
      if (notification) {
        notification.is_read = true
        notification.read_at = new Date().toISOString()
      }

      // Refresh stats
      await fetchCommunicationStats()
    } catch (error) {
      console.error('Failed to mark notification as read:', error)
      setError('Failed to mark notification as read')
    }
  }

  const markAllNotificationsAsRead = async (): Promise<void> => {
    try {
      await communicationApi.markAllNotificationsAsRead()

      // Update local state
      state.notifications.forEach(notification => {
        if (!notification.is_read) {
          notification.is_read = true
          notification.read_at = new Date().toISOString()
        }
      })

      // Refresh stats
      await fetchCommunicationStats()
    } catch (error) {
      console.error('Failed to mark all notifications as read:', error)
      setError('Failed to mark notifications as read')
    }
  }

  const markMessageAsRead = async (messageId: string): Promise<void> => {
    try {
      await communicationApi.markMessageAsRead(messageId)

      // Update local state
      const message = state.messages.find(m => m.id === messageId)
      if (message) {
        message.is_read = true
        message.read_at = new Date().toISOString()
      }

      // Refresh stats
      await fetchCommunicationStats()
    } catch (error) {
      console.error('Failed to mark message as read:', error)
      setError('Failed to mark message as read')
    }
  }

  const sendMessage = async (messageData: {
    recipient_type?: 'property_manager' | 'maintenance' | 'system'
    subject: string
    message: string
    thread_id?: string
    property_id?: string
  }): Promise<void> => {
    try {
      const newMessage = await communicationApi.sendMessage(messageData)

      // Add to local state
      state.messages.unshift(newMessage)

      // Refresh conversations
      await fetchConversations({ limit: 10 })
    } catch (error) {
      console.error('Failed to send message:', error)
      setError('Failed to send message')
      throw error
    }
  }

  // ===== POLLING (Fallback) =====

  const startPolling = (intervalMs: number = 120000): void => { // 2 minutes default
    if (pollingInterval) {
      clearInterval(pollingInterval)
    }

    pollingInterval = window.setInterval(async () => {
      if (authStore.isAuthenticated) {
        await fetchAllCommunicationData()
      }
    }, intervalMs)
  }

  const stopPolling = (): void => {
    if (pollingInterval) {
      clearInterval(pollingInterval)
      pollingInterval = null
    }
  }

  const refreshCommunicationData = async (): Promise<void> => {
    await fetchAllCommunicationData()
  }

  // ===== LIFECYCLE =====

  // Watch for authentication changes
  watch(() => authStore.isAuthenticated, async (isAuthenticated) => {
    if (isAuthenticated) {
      await fetchAllCommunicationData()
      // Try SSE first, fall back to polling
      connectSSE()
      if (!state.sse_connected) {
        startPolling()
      }
    } else {
      disconnectSSE()
      stopPolling()
      // Reset state
      Object.assign(state, {
        notifications: [],
        messages: [],
        conversations: [],
        stats: null,
        loading: false,
        error: null,
        notifications_pagination: { page: 1, limit: 20, total: 0, has_more: false },
        messages_pagination: { page: 1, limit: 20, total: 0, has_more: false },
        sse_connected: false,
        sse_reconnecting: false,
        last_updated: null,
        has_loaded_initial_data: false
      })
    }
  }, { immediate: true })

  // Lifecycle management
  onMounted(() => {
    if (authStore.isAuthenticated && !state.has_loaded_initial_data) {
      fetchAllCommunicationData()
      connectSSE()
      if (!state.sse_connected) {
        startPolling()
      }
    }
  })

  onUnmounted(() => {
    disconnectSSE()
    stopPolling()
  })

  return {
    // State
    state,

    // Computed properties
    unreadNotifications,
    unreadMessages,
    urgentNotifications,
    highPriorityNotifications,
    totalUnreadCount,
    hasUrgentCommunications,

    // Data fetching
    fetchNotifications,
    fetchMessages,
    fetchConversations,
    fetchConversationMessages,
    fetchCommunicationStats,
    fetchAllCommunicationData,
    refreshCommunicationData,

    // Actions
    markNotificationAsRead,
    markAllNotificationsAsRead,
    markMessageAsRead,
    sendMessage,

    // Error handling
    clearError,

    // Connection management
    connectSSE,
    disconnectSSE,
    startPolling,
    stopPolling
  }
}

export type { CommunicationState }
export default useCommunication
