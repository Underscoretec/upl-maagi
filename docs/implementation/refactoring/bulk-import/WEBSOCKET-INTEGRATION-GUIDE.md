# WebSocket Integration Guide - Bulk Import Notifications

**Purpose**: Guide for frontend developers on how to distinguish between different entity types (prospects, owners, properties, renters) when receiving import job notifications via WebSocket.

---

## Overview

The bulk import system sends real-time WebSocket notifications for:
- Job creation
- Status changes (pending → processing → completed/failed)
- Progress updates (every 100 records)
- Job completion

Each notification **includes the `entity_type` field** so the frontend can filter and display updates for specific import types.

---

## WebSocket Message Structure

All import notifications follow this structure:

```json
{
  "id": "msg-uuid",
  "type": "event",
  "topic": "import.job.status_changed",
  "timestamp": 1699200000,
  "data": {
    "job_id": "job-uuid",
    "entity_type": "prospects",      // ✅ Entity type for filtering
    "old_status": "pending",
    "new_status": "processing",
    "message": "Job status changed...",
    "tenant_id": "tenant-uuid",
    "total_rows": 1000,
    "processed_rows": 450,
    "success_count": 445,
    "failed_count": 5,
    "progress_percent": 45.0
  },
  "metadata": {
    "source": "import",
    "priority": "low",
    "entity_type": "prospects"       // ✅ Also in metadata for quick access
  }
}
```

---

## Entity Types

The system supports 4 entity types:

| Entity Type | Value | Description |
|-------------|-------|-------------|
| Prospects | `"prospects"` | Rental prospects import |
| Owners | `"owners"` | Property owners import |
| Properties | `"properties"` | Properties import |
| Renters | `"renters"` | Renters/tenants import |

---

## Frontend Integration Examples

### 1. Vue 3 Composable with Entity Type Filtering

```typescript
// composables/useImportNotifications.ts
import { ref, onMounted, onUnmounted } from 'vue'
import type { EntityType } from '@/types/import'

interface ImportNotification {
  jobId: string
  entityType: EntityType
  status: string
  progressPercent: number
  processedRows: number
  totalRows: number
  successCount: number
  failedCount: number
}

export function useImportNotifications(entityType?: EntityType) {
  const notifications = ref<Map<string, ImportNotification>>(new Map())
  const latestNotification = ref<ImportNotification | null>(null)

  const handleWebSocketMessage = (message: any) => {
    // Filter by topic
    if (!message.topic?.includes('import.job')) return

    // Filter by entity type if specified
    if (entityType && message.data.entity_type !== entityType) {
      return // Ignore notifications for other entity types
    }

    const notification: ImportNotification = {
      jobId: message.data.job_id,
      entityType: message.data.entity_type,
      status: message.data.new_status,
      progressPercent: message.data.progress_percent || 0,
      processedRows: message.data.processed_rows || 0,
      totalRows: message.data.total_rows || 0,
      successCount: message.data.success_count || 0,
      failedCount: message.data.failed_count || 0,
    }

    // Update notifications map
    notifications.value.set(notification.jobId, notification)
    latestNotification.value = notification
  }

  onMounted(() => {
    // Subscribe to WebSocket
    window.addEventListener('websocket:message', handleWebSocketMessage)
  })

  onUnmounted(() => {
    window.removeEventListener('websocket:message', handleWebSocketMessage)
  })

  return {
    notifications,
    latestNotification,
  }
}
```

---

### 2. Component Usage - Prospects Import Page

```vue
<template>
  <div class="prospect-import-page">
    <h2>Prospect Import</h2>

    <!-- File Upload -->
    <FileUpload
      entity-type="prospects"
      @upload-success="handleUploadSuccess"
    />

    <!-- Real-time Progress Display -->
    <div v-if="latestNotification" class="import-progress">
      <h3>Import Status: {{ latestNotification.status }}</h3>

      <ProgressBar
        :value="latestNotification.progressPercent"
        :max="100"
      />

      <div class="stats">
        <span>Processed: {{ latestNotification.processedRows }} / {{ latestNotification.totalRows }}</span>
        <span>Success: {{ latestNotification.successCount }}</span>
        <span>Failed: {{ latestNotification.failedCount }}</span>
      </div>
    </div>

    <!-- Active Import Jobs (Prospects Only) -->
    <div class="active-jobs">
      <h3>Active Prospect Imports</h3>
      <div v-for="[jobId, notification] in notifications" :key="jobId" class="job-card">
        <span>Job: {{ jobId }}</span>
        <span>Progress: {{ notification.progressPercent.toFixed(1) }}%</span>
        <span>Status: {{ notification.status }}</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useImportNotifications } from '@/composables/useImportNotifications'

// Only listen to PROSPECT notifications
const { notifications, latestNotification } = useImportNotifications('prospects')

const handleUploadSuccess = (jobId: string) => {
  console.log('Prospect import job created:', jobId)
}
</script>
```

---

### 3. Component Usage - Properties Import Page

```vue
<template>
  <div class="property-import-page">
    <h2>Property Import</h2>

    <FileUpload
      entity-type="properties"
      @upload-success="handleUploadSuccess"
    />

    <!-- This component will ONLY receive property import updates -->
    <div v-if="latestNotification" class="import-progress">
      <h3>Property Import Status: {{ latestNotification.status }}</h3>
      <ProgressBar :value="latestNotification.progressPercent" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { useImportNotifications } from '@/composables/useImportNotifications'

// Only listen to PROPERTY notifications
const { notifications, latestNotification } = useImportNotifications('properties')
</script>
```

---

### 4. Dashboard - All Import Types

```vue
<template>
  <div class="import-dashboard">
    <h2>All Import Jobs</h2>

    <!-- Show all entity types, grouped by type -->
    <div v-for="type in ['prospects', 'owners', 'properties', 'renters']" :key="type">
      <h3>{{ type }} Imports</h3>

      <div v-for="[jobId, notification] in filterByEntityType(type)" :key="jobId" class="job-card">
        <span>Job: {{ jobId }}</span>
        <span>Type: {{ notification.entityType }}</span>
        <span>Progress: {{ notification.progressPercent.toFixed(1) }}%</span>
        <span>Status: {{ notification.status }}</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useImportNotifications } from '@/composables/useImportNotifications'

// Listen to ALL entity types
const { notifications } = useImportNotifications()

const filterByEntityType = (entityType: string) => {
  return computed(() => {
    const filtered = new Map()
    for (const [jobId, notification] of notifications.value) {
      if (notification.entityType === entityType) {
        filtered.set(jobId, notification)
      }
    }
    return filtered
  })
}
</script>
```

---

## Notification Topics

The system sends notifications on these topics:

### 1. `import.job.status_changed`
Sent when job status changes or progress updates occur.

**When Sent**:
- Job starts processing
- Every 100 records processed
- Job completes or fails

**Data Includes**: `entity_type`, `old_status`, `new_status`, progress info

---

### 2. `import.job.completed`
Sent when job finishes (success or failure).

**When Sent**:
- Job completes successfully
- Job fails

**Data Includes**: `entity_type`, final statistics, duration

---

### 3. `import.job.failed`
Sent when job encounters an error.

**When Sent**:
- Critical error occurs during processing

**Data Includes**: `entity_type`, `error_message`

---

## Filtering Strategies

### Strategy 1: Filter at Composable Level (Recommended)

```typescript
// Only receive notifications for specific entity type
const { notifications } = useImportNotifications('prospects')
```

**Pros**:
- Clean component code
- Reduced memory usage
- Better performance

**Cons**:
- Less flexible if you need multiple types

---

### Strategy 2: Filter in Component

```typescript
// Receive all notifications, filter in component
const { notifications } = useImportNotifications()

const prospectJobs = computed(() => {
  return Array.from(notifications.value.values())
    .filter(n => n.entityType === 'prospects')
})
```

**Pros**:
- More flexible
- Can show multiple types

**Cons**:
- More memory usage
- Slightly worse performance

---

### Strategy 3: Multiple Composables

```typescript
// Multiple composables for different entity types
const prospectNotifications = useImportNotifications('prospects')
const ownerNotifications = useImportNotifications('owners')
const propertyNotifications = useImportNotifications('properties')
```

**Pros**:
- Independent state management
- Type-safe

**Cons**:
- Multiple event listeners
- More complex

---

## Complete WebSocket Message Examples

### Example 1: Prospect Import Progress Update

```json
{
  "id": "msg-550e8400-e29b-41d4-a716-446655440000",
  "type": "event",
  "topic": "import.job.status_changed",
  "timestamp": 1699200000,
  "data": {
    "job_id": "job-123e4567-e89b-12d3-a456-426614174000",
    "entity_type": "prospects",
    "old_status": "processing",
    "new_status": "processing",
    "message": "Progress: 500/1000 records processed",
    "tenant_id": "tenant-550e8400-e29b-41d4-a716-446655440001",
    "total_rows": 1000,
    "processed_rows": 500,
    "success_count": 485,
    "failed_count": 15,
    "progress_percent": 50.0
  },
  "metadata": {
    "source": "import",
    "priority": "low",
    "entity_type": "prospects"
  }
}
```

---

### Example 2: Property Import Completion

```json
{
  "id": "msg-uuid",
  "type": "event",
  "topic": "import.job.completed",
  "timestamp": 1699200300,
  "data": {
    "job_id": "job-uuid",
    "entity_type": "properties",
    "status": "completed",
    "tenant_id": "tenant-uuid",
    "total_rows": 250,
    "success_count": 245,
    "failed_count": 5,
    "skipped_count": 0,
    "duration_ms": 45000,
    "error_message": ""
  },
  "metadata": {
    "source": "import",
    "priority": "medium",
    "entity_type": "properties"
  }
}
```

---

### Example 3: Owner Import Started

```json
{
  "id": "msg-uuid",
  "type": "event",
  "topic": "import.job.status_changed",
  "timestamp": 1699200000,
  "data": {
    "job_id": "job-uuid",
    "entity_type": "owners",
    "old_status": "pending",
    "new_status": "processing",
    "message": "Job status changed from pending to processing",
    "tenant_id": "tenant-uuid",
    "total_rows": 500,
    "processed_rows": 0,
    "success_count": 0,
    "failed_count": 0,
    "progress_percent": 0.0
  },
  "metadata": {
    "source": "import",
    "priority": "low",
    "entity_type": "owners"
  }
}
```

---

## Handling Multiple Concurrent Imports

The frontend can have multiple imports running simultaneously for different entity types:

```typescript
interface ActiveImports {
  prospects: Map<string, ImportNotification>
  owners: Map<string, ImportNotification>
  properties: Map<string, ImportNotification>
  renters: Map<string, ImportNotification>
}

export function useAllImportNotifications() {
  const activeImports = ref<ActiveImports>({
    prospects: new Map(),
    owners: new Map(),
    properties: new Map(),
    renters: new Map(),
  })

  const handleWebSocketMessage = (message: any) => {
    if (!message.topic?.includes('import.job')) return

    const entityType = message.data.entity_type
    const jobId = message.data.job_id

    const notification: ImportNotification = {
      jobId,
      entityType,
      status: message.data.new_status,
      progressPercent: message.data.progress_percent || 0,
      // ... other fields
    }

    // Update the appropriate map based on entity type
    if (activeImports.value[entityType]) {
      activeImports.value[entityType].set(jobId, notification)
    }

    // Remove from map when completed or failed
    if (notification.status === 'completed' || notification.status === 'failed') {
      setTimeout(() => {
        activeImports.value[entityType].delete(jobId)
      }, 5000) // Remove after 5 seconds
    }
  }

  // ... setup event listener

  return {
    activeImports,
    prospectImports: computed(() => activeImports.value.prospects),
    ownerImports: computed(() => activeImports.value.owners),
    propertyImports: computed(() => activeImports.value.properties),
    renterImports: computed(() => activeImports.value.renters),
  }
}
```

---

## Best Practices

### 1. ✅ Always Filter by Entity Type
```typescript
// Good - filtered
const { notifications } = useImportNotifications('prospects')

// Bad - unfiltered when not needed
const { notifications } = useImportNotifications()
```

### 2. ✅ Clean Up Completed Jobs
```typescript
// Remove completed/failed jobs after a delay
if (notification.status === 'completed') {
  setTimeout(() => {
    notifications.value.delete(jobId)
  }, 5000)
}
```

### 3. ✅ Show User-Friendly Entity Names
```typescript
const entityTypeLabels = {
  prospects: 'Rental Prospects',
  owners: 'Property Owners',
  properties: 'Properties',
  renters: 'Renters/Tenants'
}

const displayName = entityTypeLabels[notification.entityType]
```

### 4. ✅ Handle Disconnections
```typescript
// Fallback to polling if WebSocket disconnects
if (websocketDisconnected) {
  const job = await api.get(`/imports/jobs/${jobId}`)
  // Update UI from API response
}
```

### 5. ✅ Show Progress Visually
```typescript
// Use progress bars, not just percentages
<ProgressBar
  :value="notification.progressPercent"
  :color="getProgressColor(notification.status)"
  :animated="notification.status === 'processing'"
/>
```

---

## TypeScript Types

```typescript
// types/import.ts
export type EntityType = 'prospects' | 'owners' | 'properties' | 'renters'

export type ImportStatus = 'pending' | 'processing' | 'completed' | 'failed' | 'cancelled'

export interface ImportNotification {
  jobId: string
  entityType: EntityType
  status: ImportStatus
  progressPercent: number
  processedRows: number
  totalRows: number
  successCount: number
  failedCount: number
  message?: string
}

export interface WebSocketImportMessage {
  id: string
  type: 'event'
  topic: string
  timestamp: number
  data: {
    job_id: string
    entity_type: EntityType
    old_status: ImportStatus
    new_status: ImportStatus
    message: string
    tenant_id: string
    total_rows: number
    processed_rows: number
    success_count: number
    failed_count: number
    progress_percent: number
  }
  metadata: {
    source: 'import'
    priority: 'low' | 'medium' | 'high'
    entity_type: EntityType
  }
}
```

---

## Testing WebSocket Notifications

### Manual Testing with Browser DevTools

```javascript
// Subscribe to WebSocket messages in console
window.addEventListener('websocket:message', (event) => {
  const message = event.detail
  if (message.topic.includes('import.job')) {
    console.log('Import Notification:', {
      entityType: message.data.entity_type,
      jobId: message.data.job_id,
      status: message.data.new_status,
      progress: message.data.progress_percent
    })
  }
})
```

### Unit Testing with Mock WebSocket

```typescript
import { describe, it, expect, vi } from 'vitest'
import { useImportNotifications } from '@/composables/useImportNotifications'

describe('useImportNotifications', () => {
  it('filters notifications by entity type', () => {
    const { notifications } = useImportNotifications('prospects')

    // Simulate prospect notification
    window.dispatchEvent(new CustomEvent('websocket:message', {
      detail: {
        topic: 'import.job.status_changed',
        data: {
          job_id: 'job-1',
          entity_type: 'prospects',
          new_status: 'processing',
          progress_percent: 50
        }
      }
    }))

    // Simulate property notification (should be ignored)
    window.dispatchEvent(new CustomEvent('websocket:message', {
      detail: {
        topic: 'import.job.status_changed',
        data: {
          job_id: 'job-2',
          entity_type: 'properties',
          new_status: 'processing',
          progress_percent: 30
        }
      }
    }))

    expect(notifications.value.size).toBe(1)
    expect(notifications.value.get('job-1')).toBeDefined()
    expect(notifications.value.get('job-2')).toBeUndefined()
  })
})
```

---

## Summary

**Key Points**:
1. ✅ All import notifications include `entity_type` in both `data` and `metadata`
2. ✅ Frontend can filter notifications by entity type at the composable level
3. ✅ Each import page (prospects, owners, properties, renters) only sees its notifications
4. ✅ Dashboard can show all types by filtering the notifications map
5. ✅ Multiple concurrent imports are supported with proper isolation

**Entity Type Location in Message**:
```json
{
  "data": {
    "entity_type": "prospects"  // ← Primary location
  },
  "metadata": {
    "entity_type": "prospects"  // ← Quick access
  }
}
```

This ensures the frontend can easily distinguish between different import types and provide a clean, filtered user experience!
