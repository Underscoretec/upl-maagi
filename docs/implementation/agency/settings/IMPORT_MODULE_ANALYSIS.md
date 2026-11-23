# Import Module Analysis & Scheduling Framework Alignment

**Date**: 2025-11-22
**Purpose**: Analyze the existing import module job system and align the scheduling framework proposal

---

## Overview

The import module (`internal/modules/import`) implements a **job-based async processing system** for CSV imports. This analysis identifies reusable patterns and gaps compared to the proposed scheduling framework.

---

## Import Module Job System

### Architecture Overview

```
┌─────────────────────────────────────────────────────────────┐
│                     Import Job Flow                          │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  1. User uploads CSV                                         │
│         ↓                                                    │
│  2. ImportOrchestrator.CreateImportJob()                    │
│         ↓                                                    │
│  3. Save ImportJob to DB (import_management.import_jobs)    │
│         ↓                                                    │
│  4. Publish ImportJobCreatedEvent to NATS                   │
│         ↓                                                    │
│  5. ImportJobEventHandler receives event                    │
│         ↓                                                    │
│  6. Launch background goroutine                             │
│         ↓                                                    │
│  7. ImportOrchestrator.ProcessImportJob()                   │
│         ↓                                                    │
│  8. Process records, update progress                        │
│         ↓                                                    │
│  9. Publish status/progress events (NATS)                   │
│         ↓                                                    │
│ 10. Send real-time updates (WebSocket)                      │
│         ↓                                                    │
│ 11. Mark job as completed/failed                            │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

### Database Schema

**Table**: `import_management.import_jobs`

```sql
CREATE TABLE import_management.import_jobs (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,
    type VARCHAR(50) NOT NULL,              -- 'owners', 'properties', 'leases'
    file_name VARCHAR(255) NOT NULL,
    total_records INT NOT NULL DEFAULT 0,
    processed_records INT NOT NULL DEFAULT 0,
    successful_records INT NOT NULL DEFAULT 0,
    failed_records INT NOT NULL DEFAULT 0,
    status VARCHAR(50) NOT NULL DEFAULT 'pending',  -- Status tracking
    validation_errors JSONB,                 -- Flexible error storage
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    created_by UUID NOT NULL
);
```

**Key Indexes:**
- `idx_import_jobs_tenant_id` - Tenant isolation
- `idx_import_jobs_status` - Status filtering
- `idx_import_jobs_tenant_status` - Composite query optimization

### Domain Model

**File**: `internal/modules/import/domain/import_job.go`

```go
type ImportJobStatus string

const (
    ImportJobStatusPending    ImportJobStatus = "pending"
    ImportJobStatusValidating ImportJobStatus = "validating"
    ImportJobStatusProcessing ImportJobStatus = "processing"
    ImportJobStatusCompleted  ImportJobStatus = "completed"
    ImportJobStatusFailed     ImportJobStatus = "failed"
)

type ImportJob struct {
    domain.Entity
    Type              ImportJobType
    FileName          string
    TotalRecords      int
    ProcessedRecords  int
    SuccessfulRecords int
    FailedRecords     int
    Status            ImportJobStatus
    ValidationErrors  []ValidationError  // JSONB in DB
    StartedAt         *time.Time
    CompletedAt       *time.Time
}

// Business methods
func (j *ImportJob) StartProcessing() error
func (j *ImportJob) Complete()
func (j *ImportJob) Fail()
func (j *ImportJob) IncrementProcessed()
func (j *ImportJob) GetProgress() float64
```

### Event-Driven Processing

**Events Published:**

1. **ImportJobCreatedEvent** - Triggers async processing
   ```go
   type ImportJobCreatedEvent struct {
       JobID      domain.ID
       TenantID   domain.ID
       EntityType EntityType
       FileID     domain.ID
       TotalRows  int
       Status     ImportStatus
   }
   ```

2. **ImportJobStatusChangedEvent** - Progress updates
   ```go
   type ImportJobStatusChangedEvent struct {
       JobID           domain.ID
       OldStatus       ImportStatus
       NewStatus       ImportStatus
       TotalRows       int
       ProcessedRows   int
       SuccessCount    int
       FailedCount     int
       ProgressPercent float64
   }
   ```

3. **ImportJobCompletedEvent** - Final summary
   ```go
   type ImportJobCompletedEvent struct {
       JobID        domain.ID
       Status       ImportStatus
       TotalRows    int
       SuccessCount int
       FailedCount  int
       Duration     int64  // milliseconds
   }
   ```

### Processing Pattern

**Background Async Processing:**

```go
func (h *ImportJobEventHandler) HandleJobCreatedEvent(ctx context.Context, eventData []byte) error {
    var event ImportJobCreatedEvent
    json.Unmarshal(eventData, &event)

    // Launch background goroutine
    go func() {
        bgCtx := context.Background()

        if err := h.orchestrator.ProcessImportJob(bgCtx, event.JobID, event.TenantID, event.FileID); err != nil {
            h.logger.Error("Failed to process import job", ...)
            h.sendErrorNotification(event.TenantID, event.JobID, err)
        }
    }()

    return nil
}
```

**Progress Tracking:**

```go
func (o *ImportOrchestrator) ProcessImportJob(...) error {
    job.StartProcessing()

    for rowNum, record := range records {
        result, err := processor.ProcessRecord(ctx, record, ...)

        if result.Success {
            job.IncrementSuccessful()
        } else {
            job.IncrementFailed()
        }

        job.IncrementProcessed()

        // Update DB and publish progress every 100 records
        if job.ProcessedRecords % 100 == 0 {
            jobRepository.Update(ctx, job)
            publishProgressEvent(ctx, job)
        }
    }

    job.Complete()
    publishCompletedEvent(ctx, job)
}
```

### Real-Time Notifications

**WebSocket Integration:**

```go
func (h *ImportJobEventHandler) HandleJobStatusChangedEvent(...) error {
    message := map[string]interface{}{
        "type":  "event",
        "topic": "import.job.status_changed",
        "data": map[string]interface{}{
            "job_id":           event.JobID,
            "status":           event.NewStatus,
            "progress_percent": event.ProgressPercent,
            "processed_rows":   event.ProcessedRows,
            "total_rows":       event.TotalRows,
        },
    }

    // Broadcast to all tenant users
    h.realtimeNotifier.BroadcastToTenant(event.TenantID, message)
}
```

---

## Comparison: Import Jobs vs. Scheduling Framework

### Similarities ✅

| Feature | Import Module | Scheduling Framework |
|---------|--------------|---------------------|
| **Status Tracking** | pending → processing → completed/failed | Same pattern applies |
| **Progress Tracking** | `processed_records`, `successful_records`, `failed_records` | `total_runs`, `successful_runs`, `failed_runs` |
| **Event-Driven** | NATS events trigger processing | NATS events from schedule triggers |
| **Multi-Tenant** | `tenant_id` column | `tenant_id` in schedule instances |
| **Audit Trail** | `started_at`, `completed_at` | `last_run_at`, `next_run_at` |
| **JSONB Flexibility** | `validation_errors` JSONB | `config` JSONB for schedule params |
| **Real-Time Updates** | WebSocket progress notifications | Same pattern for schedule execution |

### Key Differences ⚠️

| Aspect | Import Jobs | Scheduling Framework |
|--------|-------------|---------------------|
| **Trigger Type** | **One-time** (user uploads CSV) | **Recurring** (cron-based) |
| **Processing Model** | Background goroutine | Cron scheduler + event publishing |
| **Job Definition** | Ad-hoc (every upload creates new job) | **Template-based** (`schedule_definitions`) |
| **Outbox/Inbox** | ❌ Direct event publishing | ✅ Uses `messaging.event_outbox/inbox` |
| **Execution Context** | File processing | Generic event trigger |
| **Cancellation** | Can cancel in-progress jobs | Pause/resume schedules |
| **Reliability** | Best-effort event delivery | Transactional outbox guarantees |

### Gaps in Import Module 🔴

1. **No Outbox/Inbox Pattern**
   - Import module publishes events directly to NATS
   - If NATS is down, events are lost
   - **Risk**: Job created but event never published → job stuck in pending

2. **No Job Templates**
   - Every import is a new ad-hoc job
   - No concept of reusable job definitions
   - Cannot preconfigure import types

3. **Goroutine-Based Async**
   - Simple but not horizontally scalable
   - If server restarts, in-progress jobs are lost
   - No distributed processing support

4. **No Idempotency Guarantee**
   - If event is redelivered, job could process twice
   - No inbox pattern to deduplicate events

---

## Reusable Patterns from Import Module

### 1. Status Progression Model ✅

**Use in schedules:**
```go
type ScheduleExecutionStatus string

const (
    ExecutionStatusPending    ScheduleExecutionStatus = "pending"
    ExecutionStatusTriggered  ScheduleExecutionStatus = "triggered"
    ExecutionStatusProcessing ScheduleExecutionStatus = "processing"
    ExecutionStatusCompleted  ScheduleExecutionStatus = "completed"
    ExecutionStatusFailed     ScheduleExecutionStatus = "failed"
)
```

### 2. Progress Tracking Metrics ✅

**Apply to schedule execution history:**
```sql
CREATE TABLE messaging.schedule_execution_history (
    id UUID PRIMARY KEY,
    tenant_schedule_id UUID NOT NULL,
    status VARCHAR(20) NOT NULL,

    -- Reuse progress tracking pattern
    items_processed INT DEFAULT 0,
    items_successful INT DEFAULT 0,
    items_failed INT DEFAULT 0,

    executed_at TIMESTAMP NOT NULL,
    completed_at TIMESTAMP,
    duration_ms INT,
    error_message TEXT
);
```

### 3. JSONB for Flexible Error Storage ✅

**Use for schedule errors:**
```sql
ALTER TABLE messaging.schedule_execution_history
ADD COLUMN execution_errors JSONB DEFAULT '[]';
```

### 4. Real-Time Progress Events ✅

**Publish schedule execution progress:**
```go
type ScheduleExecutionProgressEvent struct {
    ScheduleID      domain.ID
    ExecutionID     domain.ID
    ItemsProcessed  int
    ItemsTotal      int
    ProgressPercent float64
}

// Publish every N items processed (like import module does every 100 records)
if itemsProcessed % 100 == 0 {
    publishProgressEvent(ctx, execution)
}
```

### 5. Tenant-Scoped Queries ✅

**Reuse index patterns:**
```sql
CREATE INDEX idx_tenant_schedules_tenant_status
    ON messaging.tenant_schedules(tenant_id, status);
```

---

## Gaps to Address in Scheduling Framework

### Gap 1: Outbox/Inbox Pattern (CRITICAL)

**Problem**: Import module doesn't use outbox/inbox
**Solution**: Scheduling framework MUST use outbox/inbox for reliability

**Import module current (risky):**
```go
// Direct publish - fails if NATS is down
eventPublisher.Publish(ctx, event)
```

**Scheduling framework (reliable):**
```go
// Store in outbox (transactional with schedule update)
outboxRepo.Create(ctx, &OutboxEvent{
    EventID:   eventID,
    EventType: "schedule.rent_reminder.triggered",
    Payload:   eventJSON,
})

// Background worker publishes from outbox
// Inbox ensures idempotent processing
```

### Gap 2: Horizontal Scalability

**Problem**: Import goroutines don't scale horizontally
**Solution**: Use NATS consumer groups for distributed processing

```go
// Multiple scheduler instances can run
// NATS ensures only one processes each schedule trigger
eventBus.Subscribe("schedule.*.triggered", handler, WithConsumerGroup("schedule-processors"))
```

### Gap 3: Job Recovery After Restart

**Problem**: Import jobs lost if server restarts
**Solution**: Persist schedule execution state

```sql
CREATE TABLE messaging.schedule_execution_history (
    -- Track every execution attempt
    -- Can resume failed executions
);
```

---

## Recommended Alignments

### 1. Adopt Import Module's Status Model ✅

```go
// Consistent status progression
type ScheduleExecutionStatus string

const (
    ExecutionStatusPending    = "pending"     // Scheduled but not yet triggered
    ExecutionStatusTriggered  = "triggered"   // Cron fired, event published
    ExecutionStatusProcessing = "processing"  // Handler executing
    ExecutionStatusCompleted  = "completed"   // Success
    ExecutionStatusFailed     = "failed"      // Error
)
```

### 2. Reuse Progress Tracking Pattern ✅

```sql
CREATE TABLE messaging.schedule_execution_history (
    -- Same fields as import_jobs
    executed_at TIMESTAMP NOT NULL,
    completed_at TIMESTAMP,
    status VARCHAR(20) NOT NULL,
    items_processed INT DEFAULT 0,
    items_failed INT DEFAULT 0,
    duration_ms INT,
    error_message TEXT,
    execution_errors JSONB  -- Like import validation_errors
);
```

### 3. Adopt Real-Time Notification Pattern ✅

```go
// Schedule execution progress events
func (h *ScheduleExecutionHandler) publishProgress(schedule *TenantSchedule, execution *ScheduleExecution) {
    message := map[string]interface{}{
        "type":  "event",
        "topic": "schedule.execution.progress",
        "data": map[string]interface{}{
            "schedule_id":      schedule.ID,
            "execution_id":     execution.ID,
            "status":           execution.Status,
            "items_processed":  execution.ItemsProcessed,
            "progress_percent": execution.GetProgress(),
        },
    }

    realtimeNotifier.BroadcastToTenant(schedule.TenantID, message)
}
```

### 4. Keep Separate Schema Locations

- **Import Jobs**: `import_management.import_jobs` ✅ Correct location
- **Schedules**: `messaging.schedule_definitions`, `messaging.tenant_schedules` ✅ Correct location
- **Events**: `messaging.event_outbox`, `messaging.event_inbox` ✅ Already exists

**Rationale**: Different domains, different lifecycle, different access patterns

---

## Migration File Format (Goose)

### ❌ Incorrect (Current Proposal)

```sql
-- Migration: Create schedule_definitions table
CREATE TABLE messaging.schedule_definitions (
    ...
);

-- Seed with initial data
INSERT INTO messaging.schedule_definitions (...) VALUES (...);
```

### ✅ Correct (Goose Format)

```sql
-- Migration: Create scheduling infrastructure
-- Purpose: Enable reusable scheduling framework
-- Date: 2025-11-23

-- +goose Up
CREATE TABLE IF NOT EXISTS messaging.schedule_definitions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    schedule_type VARCHAR(100) NOT NULL UNIQUE,
    ...
);

CREATE INDEX IF NOT EXISTS idx_schedule_definitions_type
    ON messaging.schedule_definitions(schedule_type);

COMMENT ON TABLE messaging.schedule_definitions IS
    'Global schedule type definitions that can be instantiated per tenant';

-- Seed initial schedule types
INSERT INTO messaging.schedule_definitions
(schedule_type, name, description, category, event_type, event_stream, default_cron_expression, is_system_schedule)
VALUES
('rent_reminder', 'Rent Payment Reminders', 'Automated rent payment reminder notifications',
 'notification', 'schedule.rent_reminder.triggered', 'schedule-events', '0 9 * * *', true);

-- +goose Down
DROP INDEX IF EXISTS messaging.idx_schedule_definitions_type;
DROP TABLE IF EXISTS messaging.schedule_definitions;
```

**Key differences:**
1. `-- +goose Up` and `-- +goose Down` markers
2. `CREATE TABLE IF NOT EXISTS` for idempotency
3. `CREATE INDEX IF NOT EXISTS` for idempotency
4. `DROP` statements in reverse order in Down section
5. Proper comments with purpose and date

---

## Action Items

### 1. Update SCHEDULING_AND_EVENTS_ARCHITECTURE.md ✅
- [x] Use Goose migration format
- [x] Add IF NOT EXISTS to all CREATE statements
- [x] Add proper Down migration

### 2. Consider Enhancing Import Module (Future)
- [ ] Add outbox/inbox pattern for reliability
- [ ] Add idempotency checks
- [ ] Consider schedule-based imports (recurring imports)

### 3. Align Scheduling Framework
- [ ] Adopt progress tracking pattern from import module
- [ ] Use same status progression model
- [ ] Implement real-time progress notifications
- [ ] Use similar JSONB error storage

---

## Conclusion

**Key Takeaways:**

1. ✅ **Import module has excellent patterns** for job tracking, progress updates, and real-time notifications
2. ✅ **Scheduling framework should reuse** these patterns where applicable
3. ⚠️ **Import module lacks** outbox/inbox pattern - scheduling framework must include it
4. ✅ **Keep schemas separate** - import_management vs. messaging (correct)
5. 🔧 **Use Goose migration format** consistently across all migrations

**Import module patterns to adopt:**
- Status progression model
- Progress tracking metrics
- JSONB for flexible error storage
- Real-time WebSocket notifications
- Tenant-scoped composite indexes

**Import module gaps to avoid:**
- Direct event publishing (use outbox/inbox)
- Goroutine-based async (use NATS consumers)
- No idempotency (use inbox pattern)

The scheduling framework proposal is sound, but should incorporate the proven patterns from the import module while adding the missing reliability guarantees (outbox/inbox).
