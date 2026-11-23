/**
 * Real-time messaging composable
 * Provides WebSocket-based real-time updates for the Communication Center
 */

import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import {
  connect as wsConnect,
  disconnect as wsDisconnect,
  subscribe as wsSubscribe,
  send as wsSend,
  getConnectionState,
  isConnected as wsIsConnected,
  ConnectionState
} from '@/services/websocket.service'
import type { Message, Conversation } from '@/stores/customerExperience'

export interface RealtimeMessage {
  id: string
  conversation_id: string
  sender_id: string
  sender_name: string
  content: string
  content_type: string
  created_at: string
  is_system_message: boolean
}

export interface RealtimeTypingIndicator {
  conversation_id: string
  user_id: string
  user_name: string
  is_typing: boolean
}

export interface RealtimeConversationUpdate {
  conversation_id: string
  type: 'new_message' | 'status_changed' | 'participant_joined' | 'participant_left'
  data: any
}

export function useMessagingRealtime() {
  const isConnected = ref(false)
  const connectionState = ref<ConnectionState>(ConnectionState.DISCONNECTED)
  const typingUsers = ref<Map<string, Set<string>>>(new Map())
  const unreadCounts = ref<Map<string, number>>(new Map())

  // Event callbacks
  const onNewMessage = ref<((message: RealtimeMessage) => void) | null>(null)
  const onTypingUpdate = ref<((indicator: RealtimeTypingIndicator) => void) | null>(null)
  const onConversationUpdate = ref<((update: RealtimeConversationUpdate) => void) | null>(null)
  const onUnreadCountUpdate = ref<((conversationId: string, count: number) => void) | null>(null)

  // Subscriptions
  const subscriptions: (() => void)[] = []

  /**
   * Initialize real-time messaging connection
   */
  const connect = async () => {
    try {
      wsConnect({
        autoReconnect: true,
        maxReconnectAttempts: 10
      })

      // Subscribe to messaging topics
      subscribeToTopics()

      console.log('Real-time messaging connected')
    } catch (error) {
      console.error('Failed to connect to real-time messaging:', error)
    }
  }

  /**
   * Subscribe to messaging-related WebSocket topics
   */
  const subscribeToTopics = () => {
    // New messages
    const msgSub = wsSubscribe<RealtimeMessage>('message.created', (_topic, data) => {
      console.log('Real-time: New message received', data)
      if (onNewMessage.value) {
        onNewMessage.value(data)
      }
      // Update unread count
      const currentCount = unreadCounts.value.get(data.conversation_id) || 0
      unreadCounts.value.set(data.conversation_id, currentCount + 1)
      if (onUnreadCountUpdate.value) {
        onUnreadCountUpdate.value(data.conversation_id, currentCount + 1)
      }
    })
    subscriptions.push(msgSub)

    // Typing indicators
    const typingSub = wsSubscribe<RealtimeTypingIndicator>('message.typing', (_topic, data) => {
      console.log('Real-time: Typing indicator', data)
      updateTypingUsers(data)
      if (onTypingUpdate.value) {
        onTypingUpdate.value(data)
      }
    })
    subscriptions.push(typingSub)

    // Conversation updates
    const convSub = wsSubscribe<RealtimeConversationUpdate>('conversation.>', (_topic, data) => {
      console.log('Real-time: Conversation update', data)
      if (onConversationUpdate.value) {
        onConversationUpdate.value(data)
      }
    })
    subscriptions.push(convSub)

    // Messages read
    const readSub = wsSubscribe<{ conversation_id: string; user_id: string }>('message.read', (_topic, data) => {
      console.log('Real-time: Messages read', data)
      unreadCounts.value.set(data.conversation_id, 0)
      if (onUnreadCountUpdate.value) {
        onUnreadCountUpdate.value(data.conversation_id, 0)
      }
    })
    subscriptions.push(readSub)
  }

  /**
   * Update typing users map
   */
  const updateTypingUsers = (indicator: RealtimeTypingIndicator) => {
    const convId = indicator.conversation_id
    if (!typingUsers.value.has(convId)) {
      typingUsers.value.set(convId, new Set())
    }

    const users = typingUsers.value.get(convId)!
    if (indicator.is_typing) {
      users.add(indicator.user_name)
    } else {
      users.delete(indicator.user_name)
    }

    // Auto-remove after 5 seconds
    if (indicator.is_typing) {
      setTimeout(() => {
        users.delete(indicator.user_name)
      }, 5000)
    }
  }

  /**
   * Send typing indicator
   */
  const sendTypingIndicator = (conversationId: string, isTyping: boolean) => {
    wsSend({
      type: 'publish',
      topic: 'message.typing',
      data: {
        conversation_id: conversationId,
        is_typing: isTyping
      }
    })
  }

  /**
   * Mark messages as read (sends to server)
   */
  const markAsRead = (conversationId: string) => {
    wsSend({
      type: 'publish',
      topic: 'message.read',
      data: {
        conversation_id: conversationId
      }
    })
    unreadCounts.value.set(conversationId, 0)
  }

  /**
   * Get typing users for a conversation
   */
  const getTypingUsers = (conversationId: string): string[] => {
    return Array.from(typingUsers.value.get(conversationId) || [])
  }

  /**
   * Get unread count for a conversation
   */
  const getUnreadCount = (conversationId: string): number => {
    return unreadCounts.value.get(conversationId) || 0
  }

  /**
   * Disconnect from real-time messaging
   */
  const disconnect = () => {
    subscriptions.forEach(unsub => unsub())
    subscriptions.length = 0
    wsDisconnect()
    console.log('Real-time messaging disconnected')
  }

  // Watch connection state
  const wsConnectionStateRef = getConnectionState()
  const wsIsConnectedRef = wsIsConnected()

  watch(wsConnectionStateRef, (newState) => {
    connectionState.value = newState
  }, { immediate: true })

  watch(wsIsConnectedRef, (connected) => {
    isConnected.value = connected
  }, { immediate: true })

  // Cleanup on unmount
  onUnmounted(() => {
    subscriptions.forEach(unsub => unsub())
    subscriptions.length = 0
  })

  return {
    // State
    isConnected: computed(() => isConnected.value),
    connectionState: computed(() => connectionState.value),
    typingUsers,
    unreadCounts,

    // Methods
    connect,
    disconnect,
    sendTypingIndicator,
    markAsRead,
    getTypingUsers,
    getUnreadCount,

    // Event handlers (set these to receive events)
    onNewMessage,
    onTypingUpdate,
    onConversationUpdate,
    onUnreadCountUpdate
  }
}
