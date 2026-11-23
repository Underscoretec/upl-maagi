# Event-Driven Bulk Import Processing

**Status**: Draft
**Date**: 2025-11-01
**Author**: System Architecture Team
**Related Issues**: Bulk Import Prospects Not Creating Records

## Executive Summary

This proposal outlines the migration of the bulk import system from a two-step HTTP API approach to a fully event-driven architecture using NATS JetStream and the Outbox pattern. This change will improve reliability, scalability, and consistency with the existing event-driven architecture while eliminating the need for manual API calls to trigger import processing.

## Problem Statement

### Current Architecture

The bulk import system currently implements a two-step process:

```
Step 1: POST /api/v1/imports/jobs
    ↓
Upload CSV → Create Job (pending) → Return Job ID

Step 2: POST /api/v1/imports/jobs/{id}/process
    ↓
Trigger Processing → Process Records → Update Job Status
```

### Issues with Current Approach

1. **User Experience**: Requires two separate API calls, creating confusion
   - Users upload a file and nothing happens
   - No clear indication that a second step is needed
   - Frontend must implement additional logic to trigger processing

2. **Inconsistent Architecture**: Diverges from established patterns
   - Other modules use NATS JetStream for async operations
   - No use of the Outbox pattern for reliability
   - Manual goroutine spawning instead of event-driven processing

3. **Limited Reliability**:
   - No automatic retry on failure
   - No transaction guarantees between job creation and processing trigger
   - Processing errors logged to stdout without proper error handling

4. **Scaling Challenges**:
   - Goroutines spawn directly in HTTP handlers
   - No queue management or backpressure
   - Difficult to distribute processing across multiple instances

## Proposed Solution

### Event-Driven Architecture

Implement an event-driven bulk import processing system leveraging existing NATS JetStream infrastructure:

```
POST /api/v1/imports/jobs
    ↓
Upload CSV → Create Job → Publish Event (via Outbox)
                              ↓
                         NATS JetStream
                              ↓
                    Event Subscriber (Background)
                              ↓
                    Process Import Job Automatically
                              ↓
                    Update Job Status → Publish Completion Events
```

### Key Components

#### 1. Domain Events

**File**: `internal/shared/domain/bulk_import_events.go`

```go
// BulkImportJobCreatedEvent is published when a new import job is created
type BulkImportJobCreatedEvent struct {
    BaseDomainEvent
    JobID        ID                `json:"job_id"`
    JobType      BulkImportType    `json:"job_type"`
    TenantID     ID                `json:"tenant_id"`
    UserID       ID                `json:"user_id"`
    FileURL      string            `json:"file_url"`
    FileName     string            `json:"file_name"`
    ValidateOnly bool              `json:"validate_only"`
}

func (e *BulkImportJobCreatedEvent) EventType() string {
    return "shared.bulk_import.job_created"
}

// BulkImportJobCompletedEvent is published when import job completes
type BulkImportJobCompletedEvent struct {
    BaseDomainEvent
    JobID            ID                `json:"job_id"`
    JobType          BulkImportType    `json:"job_type"`
    TenantID         ID                `json:"tenant_id"`
    Status           string            `json:"status"` // completed, failed
    TotalRecords     int               `json:"total_records"`
    SuccessfulRecords int              `json:"successful_records"`
    FailedRecords    int               `json:"failed_records"`
    ErrorSummary     string            `json:"error_summary,omitempty"`
}

func (e *BulkImportJobCompletedEvent) EventType() string {
    return "shared.bulk_import.job_completed"
}

// BulkImportJobFailedEvent is published when import job fails critically
type BulkImportJobFailedEvent struct {
    BaseDomainEvent
    JobID        ID                `json:"job_id"`
    JobType      BulkImportType    `json:"job_type"`
    TenantID     ID                `json:"tenant_id"`
    ErrorMessage string            `json:"error_message"`
    FailureType  string            `json:"failure_type"` // file_read_error, validation_error, processing_error
}

func (e *BulkImportJobFailedEvent) EventType() string {
    return "shared.bulk_import.job_failed"
}
```

#### 2. Event Publisher

**File**: `internal/shared/infrastructure/events/bulk_import_event_publisher.go`

```go
type BulkImportEventPublisher struct {
    eventBus    domain.EventBus
    logger      domain.Logger
    outboxStore *outbox.OutboxStore
}

func NewBulkImportEventPublisher(
    eventBus domain.EventBus,
    logger domain.Logger,
    outboxStore *outbox.OutboxStore,
) *BulkImportEventPublisher {
    return &BulkImportEventPublisher{
        eventBus:    eventBus,
        logger:      logger,
        outboxStore: outboxStore,
    }
}

// PublishJobCreated publishes a bulk import job created event to outbox
// This ensures the event is saved transactionally with the job
func (p *BulkImportEventPublisher) PublishJobCreated(
    ctx context.Context,
    tx *gorm.DB,
    event *domain.BulkImportJobCreatedEvent,
) error {
    p.logger.Info("Publishing bulk import job created event",
        domain.Field{Key: "job_id", Value: event.JobID.String()},
        domain.Field{Key: "job_type", Value: string(event.JobType)})

    if err := p.outboxStore.SaveEvent(ctx, tx, event); err != nil {
        p.logger.Error("Failed to save bulk import job created event to outbox",
            domain.Field{Key: "error", Value: err.Error()},
            domain.Field{Key: "job_id", Value: event.JobID.String()})
        return fmt.Errorf("failed to save event to outbox: %w", err)
    }

    return nil
}

// PublishJobCompleted publishes a job completion event
func (p *BulkImportEventPublisher) PublishJobCompleted(
    ctx context.Context,
    tx *gorm.DB,
    event *domain.BulkImportJobCompletedEvent,
) error {
    // Similar implementation
}

// PublishJobFailed publishes a job failure event
func (p *BulkImportEventPublisher) PublishJobFailed(
    ctx context.Context,
    tx *gorm.DB,
    event *domain.BulkImportJobFailedEvent,
) error {
    // Similar implementation
}
```

#### 3. Event Subscriber/Handler

**File**: `internal/shared/infrastructure/events/bulk_import_event_handler.go`

```go
type BulkImportEventHandler struct {
    bulkImportService *application.BulkImportService
    logger            domain.Logger
}

func NewBulkImportEventHandler(
    bulkImportService *application.BulkImportService,
    logger domain.Logger,
) *BulkImportEventHandler {
    return &BulkImportEventHandler{
        bulkImportService: bulkImportService,
        logger:            logger,
    }
}

// HandleJobCreated processes the bulk import job created event
func (h *BulkImportEventHandler) HandleJobCreated(
    ctx context.Context,
    event *domain.BulkImportJobCreatedEvent,
) error {
    // Skip validation-only jobs
    if event.ValidateOnly {
        h.logger.Info("Skipping processing for validation-only job",
            domain.Field{Key: "job_id", Value: event.JobID.String()})
        return nil
    }

    h.logger.Info("Processing bulk import job from event",
        domain.Field{Key: "job_id", Value: event.JobID.String()},
        domain.Field{Key: "job_type", Value: string(event.JobType)},
        domain.Field{Key: "tenant_id", Value: event.TenantID.String()})

    // Process the import job
    if err := h.bulkImportService.ProcessImportJob(ctx, event.JobID); err != nil {
        h.logger.Error("Failed to process bulk import job",
            domain.Field{Key: "error", Value: err.Error()},
            domain.Field{Key: "job_id", Value: event.JobID.String()})
        return fmt.Errorf("failed to process import job: %w", err)
    }

    h.logger.Info("Successfully processed bulk import job",
        domain.Field{Key: "job_id", Value: event.JobID.String()})

    return nil
}
```

#### 4. Event Subscriber Registry

**File**: `internal/shared/infrastructure/events/bulk_import_subscriber_registry.go`

```go
type BulkImportSubscriberRegistry struct {
    eventBus domain.EventBus
    handler  *BulkImportEventHandler
    logger   domain.Logger
}

func NewBulkImportSubscriberRegistry(
    eventBus domain.EventBus,
    handler *BulkImportEventHandler,
    logger domain.Logger,
) *BulkImportSubscriberRegistry {
    return &BulkImportSubscriberRegistry{
        eventBus: eventBus,
        handler:  handler,
        logger:   logger,
    }
}

// RegisterAllSubscribers registers all bulk import event subscribers
func (r *BulkImportSubscriberRegistry) RegisterAllSubscribers() error {
    r.logger.Info("Registering bulk import event subscribers")

    // Register job created event handler
    if err := r.registerJobCreatedHandler(); err != nil {
        return err
    }

    r.logger.Info("Successfully registered all bulk import event subscribers")
    return nil
}

func (r *BulkImportSubscriberRegistry) registerJobCreatedHandler() error {
    eventType := "shared.bulk_import.job_created"

    return r.eventBus.Subscribe(eventType, func(ctx context.Context, data []byte) error {
        var event domain.BulkImportJobCreatedEvent
        if err := json.Unmarshal(data, &event); err != nil {
            r.logger.Error("Failed to unmarshal bulk import job created event",
                domain.Field{Key: "error", Value: err.Error()})
            return fmt.Errorf("failed to unmarshal event: %w", err)
        }

        return r.handler.HandleJobCreated(ctx, &event)
    })
}
```

#### 5. Modified BulkImportService

**Changes to**: `internal/shared/application/bulk_import_service.go`

```go
type BulkImportService struct {
    csvParser         *utils.CSVParser
    validator         *utils.ImportValidator
    ownerService      OwnerImportService
    propertyService   PropertyImportService
    renterService     RenterImportService
    prospectService   ProspectImportService
    jobRepository     BulkImportJobRepository
    fileService       FileService
    eventPublisher    *events.BulkImportEventPublisher  // NEW
    db                *gorm.DB                           // NEW (for transactions)
}

// CreateImportJob creates a new bulk import job and publishes event
func (s *BulkImportService) CreateImportJob(
    ctx context.Context,
    jobType domain.BulkImportType,
    file io.Reader,
    fileName string,
    fileSize int64,
    options domain.ImportOptions,
    tenantID, userID domain.ID,
) (*domain.BulkImportJob, error) {
    // Save uploaded file
    fileURL, err := s.fileService.SaveUploadedFile(ctx, file, fileName, "text/csv", tenantID)
    if err != nil {
        return nil, fmt.Errorf("failed to save uploaded file: %w", err)
    }

    // Create import job
    job := domain.NewBulkImportJob(jobType, fileName, fileURL, fileSize, options, tenantID, userID)

    // Save job and publish event transactionally
    err = s.db.Transaction(func(tx *gorm.DB) error {
        // Save job
        if err := s.jobRepository.SaveWithTx(ctx, tx, job); err != nil {
            return fmt.Errorf("failed to save import job: %w", err)
        }

        // Publish event to outbox (transactional)
        event := &domain.BulkImportJobCreatedEvent{
            BaseDomainEvent: domain.NewBaseDomainEvent(job.ID, tenantID, userID),
            JobID:           job.ID,
            JobType:         jobType,
            TenantID:        tenantID,
            UserID:          userID,
            FileURL:         fileURL,
            FileName:        fileName,
            ValidateOnly:    options.ValidateOnly,
        }

        if err := s.eventPublisher.PublishJobCreated(ctx, tx, event); err != nil {
            return fmt.Errorf("failed to publish event: %w", err)
        }

        return nil
    })

    if err != nil {
        return nil, err
    }

    return job, nil
}

// ProcessImportJob remains the same but now publishes completion/failure events
func (s *BulkImportService) ProcessImportJob(ctx context.Context, jobID domain.ID) error {
    job, err := s.jobRepository.FindByID(ctx, jobID)
    if err != nil {
        return fmt.Errorf("failed to find job: %w", err)
    }

    // ... existing processing logic ...

    // At the end, publish completion event
    err = s.db.Transaction(func(tx *gorm.DB) error {
        if err := s.jobRepository.UpdateWithTx(ctx, tx, job); err != nil {
            return err
        }

        // Publish completion event
        completionEvent := &domain.BulkImportJobCompletedEvent{
            BaseDomainEvent:   domain.NewBaseDomainEvent(job.ID, job.TenantID, job.UserID),
            JobID:             job.ID,
            JobType:           job.JobType,
            TenantID:          job.TenantID,
            Status:            string(job.Status),
            TotalRecords:      job.TotalRecords,
            SuccessfulRecords: job.SuccessfulRecords,
            FailedRecords:     job.FailedRecords,
        }

        return s.eventPublisher.PublishJobCompleted(ctx, tx, completionEvent)
    })

    return err
}
```

#### 6. Bootstrap Integration

**Changes to**: `cmd/api/bootstrap/application.go` or similar

```go
// In application bootstrap
func SetupBulkImportEvents(app *Application) error {
    // Create event publisher
    bulkImportEventPublisher := events.NewBulkImportEventPublisher(
        app.EventBus,
        app.Logger,
        app.OutboxStore,
    )

    // Update bulk import service with event publisher
    bulkImportService := application.NewBulkImportServiceWithEvents(
        // ... existing dependencies ...
        bulkImportEventPublisher,
        app.DB,
    )

    // Create event handler
    bulkImportEventHandler := events.NewBulkImportEventHandler(
        bulkImportService,
        app.Logger,
    )

    // Create and register subscriber registry
    subscriberRegistry := events.NewBulkImportSubscriberRegistry(
        app.EventBus,
        bulkImportEventHandler,
        app.Logger,
    )

    if err := subscriberRegistry.RegisterAllSubscribers(); err != nil {
        return fmt.Errorf("failed to register bulk import subscribers: %w", err)
    }

    return nil
}
```

### Architecture Diagrams

#### Current Architecture (Two-Step)

```
┌─────────────┐
│   Frontend  │
└──────┬──────┘
       │ 1. POST /imports/jobs (upload CSV)
       ├──────────────────────────────────────┐
       │                                      │
       ↓                                      ↓
┌─────────────────┐                   ┌──────────────┐
│ HTTP Handler    │──────────────────→│ File Storage │
│ CreateImportJob │                   └──────────────┘
└────────┬────────┘
         │
         ↓
┌──────────────────┐
│ Save Job (pending)│
│ to Database       │
└────────┬──────────┘
         │
         ↓ Return Job ID
┌─────────────┐
│   Frontend  │
└──────┬──────┘
       │ 2. POST /imports/jobs/{id}/process (manual trigger)
       │
       ↓
┌─────────────────┐
│ HTTP Handler    │──→ spawn goroutine ──→ ProcessImportJob()
│ ProcessImportJob│                              ↓
└─────────────────┘                    ┌──────────────────┐
                                        │ Parse CSV        │
                                        │ Import Records   │
                                        │ Update Job Status│
                                        └──────────────────┘
```

**Problems**:
- Frontend needs two API calls
- No reliability guarantees
- Manual goroutine management
- No automatic retry

#### Proposed Architecture (Event-Driven)

```
┌─────────────┐
│   Frontend  │
└──────┬──────┘
       │ 1. POST /imports/jobs (upload CSV)
       │
       ↓
┌─────────────────┐                   ┌──────────────┐
│ HTTP Handler    │──────────────────→│ File Storage │
│ CreateImportJob │                   └──────────────┘
└────────┬────────┘
         │
         ↓ Transaction {
┌──────────────────┐
│ Save Job (pending)│
│ to Database       │
└────────┬──────────┘
         │
         ↓
┌────────────────────┐
│ Save Event to      │
│ Outbox (atomic)    │
└────────┬───────────┘
         } // End Transaction
         │
         ↓ Return Job ID immediately
┌─────────────┐
│   Frontend  │ (Done! No second call needed)
└─────────────┘

         ↓ Async: Outbox Processor
┌────────────────────┐
│ NATS JetStream     │
│ (durable queue)    │
└────────┬───────────┘
         │
         ↓ Event: BulkImportJobCreatedEvent
┌────────────────────┐
│ Event Subscriber   │
│ (background worker)│
└────────┬───────────┘
         │
         ↓ Auto-triggered
┌──────────────────┐
│ ProcessImportJob │
│ - Parse CSV      │
│ - Import Records │
│ - Update Status  │
│ - Publish Events │
└──────────────────┘
```

**Benefits**:
- Single API call from frontend
- Transactional event publication (Outbox pattern)
- Automatic processing via NATS
- Built-in retry and error handling
- Scalable across multiple instances

## Implementation Plan

### Phase 1: Core Event Infrastructure (Week 1)

1. **Define Domain Events**
   - Create `bulk_import_events.go`
   - Add event types to constants
   - Write unit tests

2. **Implement Event Publisher**
   - Create `bulk_import_event_publisher.go`
   - Integrate with Outbox pattern
   - Add transaction support

3. **Implement Event Handler**
   - Create `bulk_import_event_handler.go`
   - Add error handling and logging
   - Write unit tests

4. **Create Subscriber Registry**
   - Create `bulk_import_subscriber_registry.go`
   - Register event subscribers
   - Add startup integration

### Phase 2: Service Integration (Week 1-2)

1. **Update BulkImportService**
   - Add event publisher dependency
   - Modify `CreateImportJob` to publish events
   - Add transaction support to job creation
   - Update `ProcessImportJob` to publish completion events

2. **Update Repository Layer**
   - Add `SaveWithTx` method for transactional saves
   - Add `UpdateWithTx` method for transactional updates
   - Ensure proper transaction handling

3. **Bootstrap Integration**
   - Wire up event publisher in bootstrap
   - Register event subscribers on startup
   - Add health checks for NATS connectivity

### Phase 3: Testing & Migration (Week 2)

1. **Integration Testing**
   - Test event publishing
   - Test event handling
   - Test end-to-end flow
   - Test failure scenarios

2. **Backward Compatibility**
   - Keep existing `/process` endpoint temporarily
   - Add deprecation notice
   - Monitor usage

3. **Documentation**
   - Update API documentation
   - Add architecture diagrams
   - Write runbook for operations

### Phase 4: Cleanup (Week 3)

1. **Remove Old Code**
   - Remove goroutine spawning in handler
   - Remove manual `/process` endpoint (after migration period)
   - Clean up unused code

2. **Performance Monitoring**
   - Add metrics for event processing
   - Monitor NATS queue depth
   - Set up alerts for failures

## Benefits

### 1. Improved Reliability

- **Transactional Guarantees**: Outbox pattern ensures events are never lost
- **Automatic Retry**: NATS JetStream handles retries with exponential backoff
- **Durable Processing**: Events are persisted until successfully processed

### 2. Better User Experience

- **Single API Call**: Frontend just uploads and is done
- **Immediate Response**: No waiting for processing to complete
- **Progress Tracking**: Can implement real-time updates via events/websockets

### 3. Architectural Consistency

- **Follows Established Patterns**: Uses same event-driven approach as other modules
- **Outbox Pattern**: Consistent with tenant, user, and rental modules
- **NATS Integration**: Leverages existing messaging infrastructure

### 4. Scalability

- **Horizontal Scaling**: Multiple instances can process events concurrently
- **Backpressure Management**: NATS handles queue management
- **Resource Isolation**: Processing happens outside HTTP request cycle

### 5. Observability

- **Event Tracking**: All events logged and traceable
- **Metrics**: Can monitor processing time, success rate, etc.
- **Debugging**: Event history provides audit trail

## Risks & Mitigation

### Risk 1: Event Processing Delays

**Risk**: Events might not process immediately if NATS is under load

**Mitigation**:
- Set reasonable timeout expectations (process within 30s-1min)
- Add job status polling endpoint for frontend
- Implement real-time status updates via WebSocket/SSE

### Risk 2: Outbox Processor Failure

**Risk**: Outbox processor could fail, blocking all event processing

**Mitigation**:
- Monitor outbox processor health
- Set up alerts for processing delays
- Add manual outbox replay capability
- Implement circuit breaker pattern

### Risk 3: Migration Complexity

**Risk**: Existing jobs in progress during migration

**Mitigation**:
- Keep existing `/process` endpoint during migration
- Process old jobs through existing mechanism
- Gradual rollout with feature flag

### Risk 4: Increased Database Load

**Risk**: Transactional event saves add database overhead

**Mitigation**:
- Outbox processor batches event publication
- Connection pooling already in place
- Monitor database performance metrics

## Trade-offs

### Complexity vs Reliability

**Increases Complexity**:
- More code (events, publishers, handlers, subscribers)
- Additional monitoring requirements
- Debugging becomes distributed

**Gains Reliability**:
- Transactional event publication
- Automatic retry on failure
- Durable processing

**Decision**: Accept complexity for production-grade reliability

### Immediate Processing vs Async

**Current**: Goroutine spawns immediately in same process
**Proposed**: Event published → NATS → Subscriber processes

**Latency Impact**: ~100-500ms additional delay
**Acceptable**: Yes, bulk imports are inherently async operations

### Storage Overhead

**Outbox Tables**: Additional storage for events (cleaned up periodically)
**Event History**: Can implement event archiving strategy
**Cost**: Minimal compared to benefits

## Success Metrics

### Functional Metrics

- ✅ 100% of import jobs processed automatically after creation
- ✅ Zero lost import jobs due to processing failures
- ✅ <1% event processing failures (with retry)

### Performance Metrics

- 📊 Event processing latency: <2 seconds (p95)
- 📊 End-to-end import time: unchanged from current
- 📊 Database transaction time: <100ms increase

### Operational Metrics

- 🔍 Outbox processor health: >99.9% uptime
- 🔍 NATS connectivity: >99.9% uptime
- 🔍 Event replay success rate: >99%

## Alternative Approaches Considered

### Alternative 1: Keep Goroutine Approach

**Pros**: Simpler, already implemented
**Cons**: Not reliable, inconsistent architecture, doesn't scale
**Decision**: Rejected due to reliability concerns

### Alternative 2: Job Queue (e.g., Redis Queue)

**Pros**: Simpler than full event-driven architecture
**Cons**: Introduces new dependency (Redis for queueing), inconsistent with existing patterns
**Decision**: Rejected in favor of using existing NATS infrastructure

### Alternative 3: Immediate Synchronous Processing

**Pros**: Simplest approach, immediate feedback
**Cons**: Blocks HTTP request, poor UX for large files, doesn't scale
**Decision**: Rejected - bulk imports are inherently async

### Alternative 4: Frontend Automatic Trigger

**Pros**: No backend changes needed
**Cons**: Unreliable (user might close browser), adds latency, poor UX
**Decision**: Rejected - processing should be server-side

## Rollout Strategy

### Phase 1: Parallel Run (Week 1)

- Deploy event-driven code alongside existing code
- Events published but also spawn goroutine (dual mode)
- Monitor both paths for comparison

### Phase 2: Gradual Migration (Week 2)

- Feature flag to enable event-driven for new jobs
- Monitor for issues
- Keep old code path for fallback

### Phase 3: Full Migration (Week 3)

- Switch all new jobs to event-driven
- Process remaining old jobs through legacy path
- Remove old code after confirmation

### Phase 4: Cleanup (Week 4)

- Remove feature flags
- Remove legacy code paths
- Update documentation

## Open Questions

1. **Event Retention**: How long should we keep processed events in outbox?
   - Proposal: 7 days, configurable

2. **Max Retry Attempts**: How many times should we retry failed jobs?
   - Proposal: 5 attempts with exponential backoff, then mark as failed

3. **Dead Letter Queue**: What to do with persistently failing jobs?
   - Proposal: Move to DLQ, alert operations team

4. **Real-time Updates**: Should we implement WebSocket/SSE for job status?
   - Proposal: Phase 2 feature, not MVP

5. **Bulk Processing Priority**: Should some job types have higher priority?
   - Proposal: Single queue initially, add priority later if needed

## Conclusion

The proposed event-driven architecture for bulk import processing provides significant improvements in reliability, scalability, and consistency with the existing system architecture. While it introduces some complexity, the benefits far outweigh the costs, particularly in terms of production-grade reliability and operational excellence.

The implementation plan provides a clear, phased approach to migration with minimal risk and clear rollback paths. The success metrics and monitoring strategy ensure we can validate the improvements quantitatively.

## Next Steps

1. Review and approve this proposal
2. Create implementation tickets for Phase 1
3. Assign engineering resources
4. Begin implementation of core event infrastructure

---

**Approval Required From**:
- [ ] Engineering Lead
- [ ] Product Owner
- [ ] DevOps/Platform Team
- [ ] Security Team (for outbox data retention policy)
