# Frontend Alerts & Notifications Integration Guide

**Date**: 2025-11-03
**Status**: ✅ Active
**Related**: WEBSOCKET-INTEGRATION-GUIDE.md, PHASE1-FOUNDATION.md

## Overview

This guide explains how the frontend can display real-time alerts and notifications for import job status changes using the unified NATS event approach. Unlike the legacy system with separate `job_failed` events, the new system uses a **unified event model** with priority-based metadata.

## Event Architecture

### Unified vs Separate Events

**❌ Old Approach (Legacy)**:
```
- shared.bulk_import.job_created
- shared.bulk_import.job_status_changed
- shared.bulk_import.job_completed
- shared.bulk_import.job_failed          ← Separate failure event
```

**✅ New Approach (NATS-based)**:
```
- import.job.created
- import.job.status_changed              ← Handles all status transitions
- import.job.completed                   ← Includes both success and failure
- import.record.processed
```

### Why Unified Events?

**Advantages**:
- ✅ Simpler event model (fewer event types)
- ✅ All status transitions in one place
- ✅ Priority metadata for easy alert routing
- ✅ Single subscription point for all status changes
- ✅ Consistent event structure

**Trade-offs**:
- ⚠️ Frontend must check status/priority fields
- ⚠️ Cannot subscribe to failures only (need to filter)

## WebSocket Message Structure

### Complete Event Schema

```typescript
interface WebSocketMessage {
  id: string                    // Unique message ID
  type: 'event'                 // Message type
  topic: string                 // NATS subject (e.g., "import.job.status_changed")
  timestamp: number             // Unix timestamp

  data: {
    // Job identification
    job_id: string
    tenant_id: string
    entity_type: string         // "prospects" | "owners" | "properties"

    // Status transition
    old_status: string          // "pending" | "processing" | "completed" | "failed"
    new_status: string          // "pending" | "processing" | "completed" | "failed"
    message?: string            // Status message
    error_message?: string      // Present when new_status = "failed"

    // Progress metrics
    total_rows?: number
    processed_rows?: number
    success_count?: number
    failed_count?: number
    skipped_count?: number
    progress_percent?: number   // 0-100
  }

  metadata: {
    source: 'import'            // Event source
    priority: string            // "high" | "medium" | "low"
    entity_type?: string        // Quick access to entity type
  }
}
```

### Priority Mapping (Backend)

The backend automatically assigns priority based on job status:

```go
func getPriority(status ImportStatus) string {
    switch status {
    case ImportStatusFailed:
        return "high"           // 🔴 Red alert - job failed
    case ImportStatusCompleted:
        return "medium"         // 🟢 Success - job completed
    case ImportStatusProcessing:
        return "low"            // 🔵 Info - progress update
    default:
        return "low"
    }
}
```

## Frontend Integration

### Step 1: Update Type Definitions

Update `useBulkImportRealtime.ts` to include all fields:

```typescript
interface BulkImportStatusUpdate {
  job_id: string
  entity_type: string           // ← Add this
  old_status: string
  new_status: string
  message?: string
  error_message?: string        // ← Add this for failures
  tenant_id: string

  // Progress fields
  total_rows?: number
  processed_rows?: number
  success_count?: number
  failed_count?: number
  skipped_count?: number
  progress_percent?: number
}

interface WebSocketMessage {
  id: string
  type: 'event'
  topic: string
  timestamp: number
  data: BulkImportStatusUpdate
  metadata: {
    source: string
    priority: string            // ← Use this for alert routing
    entity_type?: string
  }
}
```

### Step 2: Add Toast Notification Function

```typescript
import { useToast } from 'vue-toastification' // Or your toast library
import { useRouter } from 'vue-router'

/**
 * Show toast notification based on import status
 */
const showImportNotification = (
  update: BulkImportStatusUpdate,
  metadata?: { priority?: string, entity_type?: string }
) => {
  const toast = useToast()
  const router = useRouter()
  const priority = metadata?.priority || 'low'
  const entityType = update.entity_type || metadata?.entity_type || 'records'

  // 🔴 HIGH PRIORITY: Show red error toast for failures
  if (priority === 'high' || update.new_status === 'failed') {
    const errorMessage = update.error_message || update.message || 'Import job failed'
    const failedCount = update.failed_count || 0
    const totalRows = update.total_rows || 0

    toast.error(`Import Failed: ${entityType}`, {
      timeout: 8000,              // Show longer for errors
      closeOnClick: false,
      pauseOnHover: true,
      draggable: true,
      icon: '❌',

      // Optional: Add action button
      onClick: () => {
        router.push(`/imports/${update.job_id}`)
      }
    })

    console.error('[Import Alert]', {
      job_id: update.job_id,
      entity_type: entityType,
      error: errorMessage,
      failed_count: failedCount,
      total_rows: totalRows
    })

    // Optional: Play error sound
    playErrorSound()

    // Optional: Browser notification for background failures
    if ('Notification' in window && Notification.permission === 'granted') {
      new Notification('Import Failed', {
        body: `${entityType} import failed: ${errorMessage}`,
        icon: '/icons/error-icon.png',
        tag: update.job_id,
        requireInteraction: true  // Keeps notification visible
      })
    }
  }

  // 🟢 MEDIUM PRIORITY: Show success toast for completion
  else if (priority === 'medium' || update.new_status === 'completed') {
    const successCount = update.success_count || 0
    const failedCount = update.failed_count || 0

    toast.success(`Import Completed: ${entityType}`, {
      timeout: 5000,
      icon: '✅',
      onClick: () => {
        router.push(`/imports/${update.job_id}`)
      }
    })

    console.log('[Import Success]', {
      job_id: update.job_id,
      entity_type: entityType,
      success_count: successCount,
      failed_count: failedCount
    })
  }

  // 🔵 LOW PRIORITY: Show info toast for progress (optional)
  else if (update.new_status === 'processing') {
    // Only show for significant milestones to avoid notification spam
    const progress = update.progress_percent || 0

    if (progress > 0 && progress % 25 === 0) {
      toast.info(`Import Progress: ${entityType}`, {
        timeout: 3000,
        icon: 'ℹ️'
      })
    }
  }
}

/**
 * Play error sound (optional)
 */
const playErrorSound = () => {
  const audio = new Audio('/sounds/error.mp3')
  audio.volume = 0.5
  audio.play().catch(err => console.warn('Could not play error sound:', err))
}
```

### Step 3: Update Message Handler

Modify the WebSocket message handler to pass metadata:

```typescript
ws.value.onmessage = (event) => {
  try {
    const message: WebSocketMessage = JSON.parse(event.data)

    // Filter for import job status change events
    if (message.type === 'event' &&
        (message.topic === 'import.job.status_changed' ||
         message.topic === 'shared.bulk_import.status_changed')) {

      console.log('[BulkImportRealtime] Received status update:', message)

      // Pass metadata to handler for priority-based alerts
      handleStatusUpdate(message.data, message.metadata)
    }
  } catch (error) {
    console.error('[BulkImportRealtime] Error parsing WebSocket message:', error)
  }
}
```

### Step 4: Update handleStatusUpdate Function

```typescript
const handleStatusUpdate = (
  update: BulkImportStatusUpdate,
  metadata?: { priority?: string, entity_type?: string }
) => {
  console.log('[BulkImportRealtime] Processing status update:', update)

  // Update job status map
  jobStatuses.value.set(update.job_id, update)

  // 🔔 Show toast notification based on priority
  showImportNotification(update, metadata)

  // Notify job-specific listeners
  const jobListeners = listeners.get(update.job_id)
  if (jobListeners) {
    jobListeners.forEach(callback => {
      try {
        callback(update)
      } catch (error) {
        console.error('[BulkImportRealtime] Error in job listener:', error)
      }
    })
  }

  // Notify global listeners
  const globalListeners = listeners.get('*')
  if (globalListeners) {
    globalListeners.forEach(callback => {
      try {
        callback(update)
      } catch (error) {
        console.error('[BulkImportRealtime] Error in global listener:', error)
      }
    })
  }
}
```

## Detection Methods

### Method 1: Priority-Based (Recommended)

Use the `metadata.priority` field for simple routing:

```typescript
if (metadata?.priority === 'high') {
  // 🔴 ALERT: Job failed
  showErrorToast()
}
else if (metadata?.priority === 'medium') {
  // 🟢 SUCCESS: Job completed
  showSuccessToast()
}
else if (metadata?.priority === 'low') {
  // 🔵 INFO: Progress update
  showInfoToast()
}
```

### Method 2: Status-Based

Check the `new_status` field directly:

```typescript
switch (update.new_status) {
  case 'failed':
    showErrorToast(update.error_message)
    break
  case 'completed':
    showSuccessToast(`Imported ${update.success_count} records`)
    break
  case 'processing':
    showProgressToast(update.progress_percent)
    break
}
```

### Method 3: Hybrid Approach

Combine both for maximum flexibility:

```typescript
const isFailure = (metadata?.priority === 'high') || (update.new_status === 'failed')
const isSuccess = (metadata?.priority === 'medium') || (update.new_status === 'completed')

if (isFailure) {
  showErrorToast()
} else if (isSuccess) {
  showSuccessToast()
}
```

## Toast Library Examples

### Using vue-toastification

```typescript
import { useToast } from 'vue-toastification'

const toast = useToast()

// Error toast
toast.error('Import Failed', {
  timeout: 8000,
  closeOnClick: false,
  pauseOnHover: true,
  draggable: true
})

// Success toast
toast.success('Import Completed', {
  timeout: 5000
})

// Info toast
toast.info('Import Progress: 50%', {
  timeout: 3000
})
```

### Using Custom Notification Store

```typescript
import { useNotificationStore } from '@/stores/notifications'

const notificationStore = useNotificationStore()

// Error notification
notificationStore.addNotification({
  type: 'error',
  title: 'Import Failed',
  message: errorMessage,
  duration: 8000,
  action: {
    label: 'View Details',
    handler: () => router.push(`/imports/${jobId}`)
  }
})

// Success notification
notificationStore.addNotification({
  type: 'success',
  title: 'Import Completed',
  message: `Successfully imported ${successCount} prospects`,
  duration: 5000
})
```

### Using Naive UI Notification

```typescript
import { useNotification } from 'naive-ui'

const notification = useNotification()

// Error notification
notification.error({
  title: 'Import Failed',
  content: errorMessage,
  duration: 8000,
  keepAliveOnHover: true
})

// Success notification
notification.success({
  title: 'Import Completed',
  content: `Imported ${successCount} records`,
  duration: 5000
})
```

## Visual Examples

### 🔴 Error Toast (High Priority)

```
┌─────────────────────────────────────────┐
│ ❌ Import Failed: prospects             │
│                                         │
│ Failed to validate email format         │
│ 5 records failed, 0 succeeded           │
│                                         │
│                      [View Details] [×] │
└─────────────────────────────────────────┘
```

**Triggered by**:
- `metadata.priority === "high"`
- `data.new_status === "failed"`
- `data.error_message` present

### 🟢 Success Toast (Medium Priority)

```
┌─────────────────────────────────────────┐
│ ✅ Import Completed: prospects          │
│                                         │
│ Successfully imported 100 prospects     │
│ Duration: 2.5 seconds                   │
│                                         │
│                                     [×] │
└─────────────────────────────────────────┘
```

**Triggered by**:
- `metadata.priority === "medium"`
- `data.new_status === "completed"`
- `data.success_count > 0`

### 🔵 Progress Toast (Low Priority)

```
┌─────────────────────────────────────────┐
│ ℹ️  Import Progress: prospects          │
│                                         │
│ ██████████░░░░░░░░░░ 50%                │
│ 250 of 500 records processed            │
│                                     [×] │
└─────────────────────────────────────────┘
```

**Triggered by**:
- `metadata.priority === "low"`
- `data.new_status === "processing"`
- `data.progress_percent` at milestone (25%, 50%, 75%)

## Browser Notifications

For background jobs, enable browser notifications:

```typescript
// Request permission on app load
if ('Notification' in window && Notification.permission === 'default') {
  Notification.requestPermission()
}

// Show notification for failures when tab is not active
const showBrowserNotification = (update: BulkImportStatusUpdate) => {
  if ('Notification' in window &&
      Notification.permission === 'granted' &&
      document.hidden) {  // Only if tab not active

    new Notification('Import Failed', {
      body: `${update.entity_type} import failed: ${update.error_message}`,
      icon: '/icons/error-icon.png',
      badge: '/icons/badge.png',
      tag: update.job_id,
      requireInteraction: true,  // Keeps notification until dismissed
      actions: [
        { action: 'view', title: 'View Details' },
        { action: 'dismiss', title: 'Dismiss' }
      ]
    })
  }
}
```

## Best Practices

### 1. Avoid Notification Spam

```typescript
// Only show progress at milestones
const shouldShowProgress = (progress: number) => {
  return progress > 0 && progress % 25 === 0
}

// Debounce rapid updates
const debouncedNotification = debounce((update) => {
  showImportNotification(update)
}, 1000)
```

### 2. Prioritize Critical Alerts

```typescript
// Always show failures immediately
if (priority === 'high') {
  showImportNotification(update, metadata)
}
// Batch success notifications
else if (priority === 'medium') {
  queueSuccessNotification(update)
}
// Throttle progress updates
else {
  throttledProgressNotification(update)
}
```

### 3. Provide User Control

```typescript
// Allow users to disable notifications
const userPreferences = {
  showProgressUpdates: false,   // Disable noisy progress
  showSuccessNotifications: true,
  showFailureAlerts: true,       // Always show failures
  playSound: false
}

if (priority === 'high' || userPreferences.showFailureAlerts) {
  showErrorToast()
}
```

### 4. Add Contextual Actions

```typescript
toast.error('Import Failed', {
  onClick: () => {
    // Navigate to job details
    router.push(`/imports/${update.job_id}`)
  },
  actions: [
    {
      label: 'Retry',
      onClick: () => retryImport(update.job_id)
    },
    {
      label: 'Download Errors',
      onClick: () => downloadErrorReport(update.job_id)
    }
  ]
})
```

## Testing

### Mock WebSocket Messages

```typescript
// Test error notification
const mockFailureMessage: WebSocketMessage = {
  id: 'test-1',
  type: 'event',
  topic: 'import.job.status_changed',
  timestamp: Date.now(),
  data: {
    job_id: 'job-123',
    tenant_id: 'tenant-1',
    entity_type: 'prospects',
    old_status: 'processing',
    new_status: 'failed',
    error_message: 'Invalid email format in row 5',
    total_rows: 100,
    processed_rows: 5,
    success_count: 0,
    failed_count: 5
  },
  metadata: {
    source: 'import',
    priority: 'high'
  }
}

// Trigger notification
handleStatusUpdate(mockFailureMessage.data, mockFailureMessage.metadata)
```

## Migration from Legacy System

### Updating Existing Code

**Before (Legacy)**:
```typescript
// Separate event handlers
ws.onmessage = (event) => {
  const message = JSON.parse(event.data)

  if (message.topic === 'shared.bulk_import.job_failed') {
    showErrorToast(message.data)
  }
  else if (message.topic === 'shared.bulk_import.job_completed') {
    showSuccessToast(message.data)
  }
}
```

**After (NATS)**:
```typescript
// Unified event handler with priority routing
ws.onmessage = (event) => {
  const message = JSON.parse(event.data)

  if (message.topic === 'import.job.status_changed') {
    // Route based on priority or status
    if (message.metadata.priority === 'high') {
      showErrorToast(message.data)
    }
    else if (message.metadata.priority === 'medium') {
      showSuccessToast(message.data)
    }
  }
}
```

## Summary

The unified NATS event approach provides:

✅ **Single event subscription** for all status changes
✅ **Priority metadata** for easy alert routing
✅ **Rich context** with progress metrics and error details
✅ **Flexible detection** via priority or status fields
✅ **Backward compatibility** with legacy topics

No separate `job_failed` event needed - failures are detected through:
1. `metadata.priority === "high"`
2. `data.new_status === "failed"`
3. `data.error_message` presence

This approach simplifies the event model while maintaining full alert functionality for the frontend.

## Related Documentation

- [WEBSOCKET-INTEGRATION-GUIDE.md](./WEBSOCKET-INTEGRATION-GUIDE.md) - WebSocket connection setup
- [PHASE1-FOUNDATION.md](./PHASE1-FOUNDATION.md) - Import system architecture
- [IMPLEMENTATION-COMPLETE.md](./IMPLEMENTATION-COMPLETE.md) - Full implementation details
