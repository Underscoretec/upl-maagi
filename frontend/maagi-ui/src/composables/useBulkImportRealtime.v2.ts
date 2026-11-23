/**
 * Bulk Import Real-Time Status Updates Composable (v2 - Consolidated)
 *
 * Provides real-time bulk import job status updates using the unified WebSocket service.
 * This is a backward-compatible migration from the standalone WebSocket implementation.
 *
 * Features:
 * - Uses unified WebSocket service (single shared connection)
 * - Topic-based subscriptions for import events
 * - Reactive state for job status tracking
 * - Event listeners for job-specific callbacks
 * - Automatic cleanup on component unmount
 *
 * Migration: Replaces useBulkImportRealtime.ts
 * Created: 2025-01-05
 * Part of WebSocket Consolidation Implementation
 */

import { ref, computed, onUnmounted, type Ref } from 'vue'
import {
  connect,
  disconnect,
  subscribe,
  getConnectionState,
  ConnectionState,
  type MessageHandler,
  type UnsubscribeFunction
} from '@/services/websocket.service'

// ===== Type Definitions =====

interface BulkImportStatusUpdate {
  job_id: string
  old_status: string
  new_status: string
  message?: string
  tenant_id: string
  success_count?: number
  failed_count?: number
}

// ===== Reactive State =====

// Map of job IDs to their current status
const jobStatuses = ref<Map<string, BulkImportStatusUpdate>>(new Map())

// Listeners for job status changes: Map<jobId, Set<callback>>
const listeners = new Map<string, Set<(update: BulkImportStatusUpdate) => void>>()

// Track active subscriptions for cleanup
const activeUnsubscribers: UnsubscribeFunction[] = []

/**
 * Composable for handling bulk import real-time status updates via unified WebSocket
 *
 * Listens to the topic: "import.>" (NATS wildcard for all import events)
 * Provides reactive state and callbacks for job status updates
 *
 * Updated: 2025-01-05 (Migrated to unified WebSocket service)
 */
export function useBulkImportRealtime() {
  /**
   * Handle status update from WebSocket
   */
  const handleStatusUpdate = (data: BulkImportStatusUpdate) => {
    const jobId = data.job_id

    // Update job status map
    jobStatuses.value.set(jobId, data)

    // Notify listeners for this specific job
    const jobListeners = listeners.get(jobId)
    if (jobListeners) {
      jobListeners.forEach(callback => {
        try {
          callback(data)
        } catch (error) {
          console.error('[BulkImportRealtime] Error in listener callback:', error)
        }
      })
    }

    // Notify listeners for all jobs (wildcard "*")
    const allListeners = listeners.get('*')
    if (allListeners) {
      allListeners.forEach(callback => {
        try {
          callback(data)
        } catch (error) {
          console.error('[BulkImportRealtime] Error in wildcard listener callback:', error)
        }
      })
    }
  }

  /**
   * Message handler for import topic
   */
  const handleImportMessage: MessageHandler<BulkImportStatusUpdate> = (topic, data, message) => {
    console.log('[BulkImportRealtime] Received import update:', { topic, data })

    // Handle both new and legacy topic names
    if (topic === 'import.job.status_changed' ||
        topic === 'import.job.completed' ||
        topic === 'shared.bulk_import.status_changed') {
      handleStatusUpdate(data)
    }
  }

  /**
   * Connect to WebSocket and subscribe to import topics
   */
  const connectAndSubscribe = () => {
    // Connect to WebSocket (idempotent - won't reconnect if already connected)
    connect({ debug: false, autoReconnect: true })

    // Subscribe to all import topics using wildcard pattern
    // This matches: import.job.status_changed, import.job.completed, etc.
    const unsubscribe = subscribe('import.>', handleImportMessage)

    activeUnsubscribers.push(unsubscribe)

    console.log('[BulkImportRealtime] ✅ Subscribed to import topics (import.>)')
  }

  /**
   * Get the status of a specific job
   * @param jobId - Job ID to query
   * @returns Job status or undefined if not found
   */
  const getJobStatus = (jobId: string): BulkImportStatusUpdate | undefined => {
    return jobStatuses.value.get(jobId)
  }

  /**
   * Listen for status updates for a specific job
   * @param jobId - Job ID to listen to, or "*" for all jobs
   * @param callback - Callback function to invoke on status update
   * @returns Unsubscribe function
   */
  const onStatusUpdate = (
    jobId: string,
    callback: (update: BulkImportStatusUpdate) => void
  ): (() => void) => {
    if (!listeners.has(jobId)) {
      listeners.set(jobId, new Set())
    }

    listeners.get(jobId)!.add(callback)

    // Return unsubscribe function
    return () => {
      const jobListeners = listeners.get(jobId)
      if (jobListeners) {
        jobListeners.delete(callback)
        if (jobListeners.size === 0) {
          listeners.delete(jobId)
        }
      }
    }
  }

  /**
   * Check if a job is complete (success or failed)
   * @param jobId - Job ID to check
   * @returns True if job is in terminal state
   */
  const isJobComplete = (jobId: string): boolean => {
    const status = getJobStatus(jobId)
    if (!status) return false

    const terminalStatuses = ['completed', 'failed', 'cancelled']
    return terminalStatuses.includes(status.new_status.toLowerCase())
  }

  /**
   * Clear status for a specific job
   * @param jobId - Job ID to clear
   */
  const clearJobStatus = (jobId: string): void => {
    jobStatuses.value.delete(jobId)
  }

  /**
   * Clear all job statuses
   */
  const clearAllStatuses = (): void => {
    jobStatuses.value.clear()
  }

  // Auto-connect on first use
  connectAndSubscribe()

  // Cleanup on component unmount
  onUnmounted(() => {
    // Unsubscribe from topics
    activeUnsubscribers.forEach(unsub => unsub())
    activeUnsubscribers.length = 0

    console.log('[BulkImportRealtime] Unsubscribed from import topics')

    // Note: We don't disconnect the WebSocket here because it's shared
    // The unified service maintains the connection for other features
  })

  // Computed connection state
  const connectionState = getConnectionState()
  const isConnected = computed(() => connectionState.value === ConnectionState.CONNECTED)
  const reconnectAttempts = ref(0) // Kept for backward compatibility

  return {
    // Connection state
    isConnected,
    reconnectAttempts,

    // Job status state
    jobStatuses,

    // Methods
    connect: connectAndSubscribe,
    disconnect: () => {
      // Just unsubscribe, don't actually disconnect
      activeUnsubscribers.forEach(unsub => unsub())
      activeUnsubscribers.length = 0
    },
    getJobStatus,
    onStatusUpdate,
    isJobComplete,
    clearJobStatus,
    clearAllStatuses
  }
}
