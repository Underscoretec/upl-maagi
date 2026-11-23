/**
 * Unified WebSocket Service
 *
 * Consolidates WebSocket connection management for all real-time features.
 * Provides topic-based routing, automatic reconnection, and subscription management.
 *
 * Features:
 * - Single shared WebSocket connection
 * - Topic-based message routing (NATS wildcard patterns)
 * - Automatic reconnection with exponential backoff
 * - Subscription lifecycle management
 * - Type-safe message handlers
 *
 * Created: 2025-01-05
 * Part of WebSocket Consolidation Implementation
 */

import { ref, type Ref } from 'vue'
import { useAuthStore } from '@/stores/auth'

// ===== Type Definitions =====

/**
 * Generic WebSocket message structure from backend
 */
export interface WebSocketMessage<T = any> {
  id: string
  type: 'event' | 'subscribe' | 'unsubscribe' | 'ping' | 'pong'
  topic: string
  timestamp: number
  data: T
  metadata?: {
    source?: string
    priority?: string
    [key: string]: any
  }
}

/**
 * Message handler callback
 */
export type MessageHandler<T = any> = (topic: string, data: T, message: WebSocketMessage<T>) => void

/**
 * Unsubscribe function returned when subscribing
 */
export type UnsubscribeFunction = () => void

/**
 * WebSocket connection options
 */
export interface WebSocketOptions {
  /** Enable automatic reconnection */
  autoReconnect?: boolean
  /** Maximum reconnection attempts (default: 5) */
  maxReconnectAttempts?: number
  /** Initial reconnection delay in ms (default: 1000) */
  reconnectDelay?: number
  /** Maximum reconnection delay in ms (default: 30000) */
  maxReconnectDelay?: number
  /** Enable debug logging */
  debug?: boolean
}

/**
 * Connection state enum
 */
export enum ConnectionState {
  DISCONNECTED = 'DISCONNECTED',
  CONNECTING = 'CONNECTING',
  CONNECTED = 'CONNECTED',
  RECONNECTING = 'RECONNECTING',
  FAILED = 'FAILED'
}

// ===== Singleton State =====

let ws: WebSocket | null = null
const connectionState = ref<ConnectionState>(ConnectionState.DISCONNECTED)
const reconnectAttempts = ref<number>(0)
let reconnectTimer: ReturnType<typeof setTimeout> | null = null

// Topic subscriptions: Map<topicPattern, Set<handler>>
const handlers = new Map<string, Set<MessageHandler>>()

// Topics subscribed on server: Set<topicPattern>
const subscribedTopics = new Set<string>()

// Pending subscriptions (queue while connecting)
const pendingSubscriptions = new Set<string>()

// Configuration
let options: Required<WebSocketOptions> = {
  autoReconnect: true,
  maxReconnectAttempts: 5,
  reconnectDelay: 1000,
  maxReconnectDelay: 30000,
  debug: false
}

// ===== Private Helper Functions =====

/**
 * Check if a topic matches a NATS wildcard pattern
 * Supports NATS wildcard syntax:
 * - '*' matches a single token (e.g., 'kpi.*' matches 'kpi.owner' but not 'kpi.owner.created')
 * - '>' matches one or more tokens (e.g., 'kpi.>' matches 'kpi.owner' and 'kpi.owner.created')
 */
function topicMatches(topic: string, pattern: string): boolean {
  if (pattern === topic) return true

  // Convert NATS pattern to regex
  // '>' at end means "match everything after this"
  if (pattern.endsWith('.>')) {
    const prefix = pattern.slice(0, -2)
    return topic === prefix || topic.startsWith(prefix + '.')
  }

  // '*' means "match single token"
  const regex = new RegExp('^' + pattern.split('.').map(segment => {
    if (segment === '*') return '[^.]+'
    if (segment === '>') return '.*'
    return segment.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  }).join('\\.') + '$')

  return regex.test(topic)
}

/**
 * Route incoming message to matching handlers
 */
function routeMessage(message: WebSocketMessage): void {
  const { topic, data } = message

  // Always log incoming messages for debugging
  console.log(`[WebSocketService] 📨 Routing message:`, { topic, patterns: Array.from(handlers.keys()) })

  let handlerCount = 0
  handlers.forEach((handlerSet, pattern) => {
    const matches = topicMatches(topic, pattern)
    console.log(`[WebSocketService] Pattern '${pattern}' ${matches ? '✅ MATCHES' : '❌ no match'} topic '${topic}'`)

    if (matches) {
      handlerSet.forEach(handler => {
        try {
          handler(topic, data, message)
          handlerCount++
        } catch (error) {
          console.error(`[WebSocketService] Error in handler for pattern '${pattern}':`, error)
        }
      })
    }
  })

  if (handlerCount === 0) {
    console.warn(`[WebSocketService] ⚠️ No handlers processed message for topic: ${topic}`)
  } else {
    console.log(`[WebSocketService] ✅ Routed to ${handlerCount} handler(s)`)
  }
}

/**
 * Send subscribe message to server
 */
function sendSubscribe(topicPattern: string): void {
  if (!ws || ws.readyState !== WebSocket.OPEN) {
    if (options.debug) {
      console.warn(`[WebSocketService] Cannot subscribe to '${topicPattern}' - WebSocket not open`)
    }
    pendingSubscriptions.add(topicPattern)
    return
  }

  const message = {
    type: 'subscribe',
    topic: topicPattern
  }

  ws.send(JSON.stringify(message))
  subscribedTopics.add(topicPattern)

  if (options.debug) {
    console.log(`[WebSocketService] ✅ Subscribed to topic: ${topicPattern}`)
  }
}

/**
 * Send unsubscribe message to server
 */
function sendUnsubscribe(topicPattern: string): void {
  if (!ws || ws.readyState !== WebSocket.OPEN) {
    if (options.debug) {
      console.warn(`[WebSocketService] Cannot unsubscribe from '${topicPattern}' - WebSocket not open`)
    }
    return
  }

  const message = {
    type: 'unsubscribe',
    topic: topicPattern
  }

  ws.send(JSON.stringify(message))
  subscribedTopics.delete(topicPattern)

  if (options.debug) {
    console.log(`[WebSocketService] ❌ Unsubscribed from topic: ${topicPattern}`)
  }
}

/**
 * Calculate reconnection delay with exponential backoff
 */
function getReconnectDelay(): number {
  const delay = Math.min(
    options.reconnectDelay * Math.pow(2, reconnectAttempts.value),
    options.maxReconnectDelay
  )
  return delay
}

/**
 * Attempt to reconnect to WebSocket server
 */
function attemptReconnect(): void {
  if (reconnectAttempts.value >= options.maxReconnectAttempts) {
    console.error('[WebSocketService] ❌ Max reconnection attempts reached')
    connectionState.value = ConnectionState.FAILED
    return
  }

  reconnectAttempts.value++
  connectionState.value = ConnectionState.RECONNECTING

  const delay = getReconnectDelay()
  console.log(`[WebSocketService] Attempting reconnection ${reconnectAttempts.value}/${options.maxReconnectAttempts} in ${delay}ms...`)

  reconnectTimer = setTimeout(() => {
    connect()
  }, delay)
}

/**
 * Handle WebSocket open event
 */
function handleOpen(): void {
  console.log('✅ [WebSocketService] WebSocket connected successfully')
  connectionState.value = ConnectionState.CONNECTED
  reconnectAttempts.value = 0

  // Resubscribe to all topics
  const topicsToSubscribe = new Set([...subscribedTopics, ...pendingSubscriptions])
  subscribedTopics.clear()
  pendingSubscriptions.clear()

  topicsToSubscribe.forEach(topic => {
    sendSubscribe(topic)
  })
}

/**
 * Handle WebSocket message event
 */
function handleMessage(event: MessageEvent): void {
  if (options.debug) {
    console.log('[WebSocketService] Raw message received:', event.data)
  }

  // Handle multiple JSON messages separated by newlines
  const rawData = String(event.data)
  const messages = rawData.split('\n').filter(line => line.trim())

  for (const messageStr of messages) {
    try {
      const message: WebSocketMessage = JSON.parse(messageStr)

      if (options.debug) {
        console.log('[WebSocketService] Parsed message:', message)
      }

      // Handle different message types
      switch (message.type) {
        case 'event':
          routeMessage(message)
          break

        case 'ack':
          // Handle acknowledgment messages (subscriptions confirmed)
          if (options.debug) {
            console.log('[WebSocketService] Received ack for topic:', message.topic)
          }
          break

        case 'pong':
          // Handle ping/pong for connection health
          if (options.debug) {
            console.log('[WebSocketService] Received pong')
          }
          break

        default:
          if (options.debug) {
            console.log(`[WebSocketService] Unhandled message type: ${message.type}`)
          }
      }
    } catch (error) {
      console.error('[WebSocketService] Error parsing WebSocket message:', error)
      console.error('[WebSocketService] Raw message data:', messageStr)
    }
  }
}

/**
 * Handle WebSocket error event
 */
function handleError(error: Event): void {
  console.error('❌ [WebSocketService] WebSocket error occurred:', error)
  connectionState.value = ConnectionState.FAILED
}

/**
 * Handle WebSocket close event
 */
function handleClose(event: CloseEvent): void {
  console.log(`[WebSocketService] WebSocket closed (code: ${event.code}, reason: ${event.reason})`)
  ws = null

  if (connectionState.value !== ConnectionState.DISCONNECTED) {
    connectionState.value = ConnectionState.DISCONNECTED

    // Attempt reconnection if enabled
    if (options.autoReconnect && reconnectAttempts.value < options.maxReconnectAttempts) {
      attemptReconnect()
    }
  }
}

// ===== Public API =====

/**
 * Connect to WebSocket server.
 * Ensures a valid (non-expired) token before opening the connection.
 * @param opts - Connection options
 */
export async function connect(opts?: WebSocketOptions): Promise<void> {
  // Merge options with defaults
  if (opts) {
    options = { ...options, ...opts }
  }

  // Prevent duplicate connections
  if (ws && (ws.readyState === WebSocket.CONNECTING || ws.readyState === WebSocket.OPEN)) {
    if (options.debug) {
      console.log('[WebSocketService] WebSocket already connected or connecting')
    }
    return
  }

  // Ensure we have a fresh token before connecting
  let token: string | null = null
  try {
    const { authApi } = await import('./authApi')
    token = await authApi.ensureValidToken()
  } catch (error) {
    console.warn('[WebSocketService] Token refresh failed, falling back to stored token')
  }

  // Fall back to store token if ensureValidToken didn't return one
  if (!token) {
    const authStore = useAuthStore()
    token = authStore.token
  }

  if (!token) {
    console.warn('[WebSocketService] No auth token available, cannot connect to WebSocket')
    return
  }

  // Construct WebSocket URL
  const isDevelopment = import.meta.env.DEV
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'

  let wsUrl: string
  if (isDevelopment) {
    wsUrl = `ws://localhost:8080/api/v1/realtime/ws?token=${encodeURIComponent(token)}`
  } else {
    wsUrl = `${protocol}//${window.location.host}/api/v1/realtime/ws?token=${encodeURIComponent(token)}`
  }

  if (options.debug) {
    console.log('[WebSocketService] Connecting to:', wsUrl.replace(/token=[^&]+/, 'token=***'))
  }

  connectionState.value = ConnectionState.CONNECTING

  try {
    ws = new WebSocket(wsUrl)

    ws.onopen = handleOpen
    ws.onmessage = handleMessage
    ws.onerror = handleError
    ws.onclose = handleClose
  } catch (error) {
    console.error('[WebSocketService] Failed to create WebSocket:', error)
    connectionState.value = ConnectionState.FAILED
  }
}

/**
 * Disconnect from WebSocket server
 */
export function disconnect(): void {
  if (reconnectTimer) {
    clearTimeout(reconnectTimer)
    reconnectTimer = null
  }

  connectionState.value = ConnectionState.DISCONNECTED
  reconnectAttempts.value = 0

  if (ws) {
    ws.close(1000, 'Client disconnecting')
    ws = null
  }

  if (options.debug) {
    console.log('[WebSocketService] Disconnected')
  }
}

/**
 * Subscribe to a topic pattern
 * @param topicPattern - NATS wildcard pattern (e.g., 'kpi.>', 'import.*')
 * @param handler - Callback function for matching messages
 * @returns Unsubscribe function
 */
export function subscribe<T = any>(
  topicPattern: string,
  handler: MessageHandler<T>
): UnsubscribeFunction {
  console.log(`[WebSocketService] 📝 Registering handler for pattern: '${topicPattern}'`)

  // Register handler
  if (!handlers.has(topicPattern)) {
    handlers.set(topicPattern, new Set())
  }
  handlers.get(topicPattern)!.add(handler as MessageHandler)

  console.log(`[WebSocketService] Handler count for '${topicPattern}': ${handlers.get(topicPattern)!.size}`)

  // Subscribe on server if this is the first handler for this pattern
  if (handlers.get(topicPattern)!.size === 1) {
    sendSubscribe(topicPattern)
  }

  // Return unsubscribe function
  return () => {
    console.log(`[WebSocketService] 🗑️ Unsubscribing handler from pattern: '${topicPattern}'`)
    const handlerSet = handlers.get(topicPattern)
    if (handlerSet) {
      handlerSet.delete(handler as MessageHandler)

      // Unsubscribe from server if no more handlers
      if (handlerSet.size === 0) {
        handlers.delete(topicPattern)
        if (subscribedTopics.has(topicPattern)) {
          sendUnsubscribe(topicPattern)
        }
      }
    }
  }
}

/**
 * Get current connection state
 */
export function getConnectionState(): Ref<ConnectionState> {
  return connectionState
}

/**
 * Check if WebSocket is connected
 */
export function isConnected(): Ref<boolean> {
  return ref(connectionState.value === ConnectionState.CONNECTED)
}

/**
 * Get number of reconnection attempts
 */
export function getReconnectAttempts(): Ref<number> {
  return reconnectAttempts
}

/**
 * Reset reconnection attempts counter
 */
export function resetReconnectAttempts(): void {
  reconnectAttempts.value = 0
}

/**
 * Get all active topic subscriptions
 */
export function getActiveSubscriptions(): string[] {
  return Array.from(handlers.keys())
}

/**
 * Send a message to the server
 * @param message - Message to send
 */
export function send(message: any): void {
  if (!ws || ws.readyState !== WebSocket.OPEN) {
    console.warn('[WebSocketService] Cannot send message - WebSocket not open')
    return
  }

  ws.send(JSON.stringify(message))
}

// ===== Auto-connect on first subscription =====
// This ensures WebSocket connects when first handler subscribes

let hasAutoConnected = false

/**
 * Enable auto-connect on first subscription
 * Call this during app initialization
 */
export function enableAutoConnect(opts?: WebSocketOptions): void {
  if (!hasAutoConnected) {
    hasAutoConnected = true

    // Override subscribe to auto-connect
    const originalSubscribe = subscribe

    // Note: This is already the exported subscribe function above,
    // so we don't need to wrap it. Auto-connect will happen via
    // composables calling connect() explicitly.
  }
}
