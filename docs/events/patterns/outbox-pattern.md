# Outbox Pattern Guide

**Pattern Type**: Transactional Event Publishing
**Purpose**: Ensure atomic event publishing with database changes
**Status**: Production Ready
**Last Updated**: 2025-11-08

---

## Overview

The Outbox Pattern guarantees that domain events are published atomically with database state changes, solving the dual-write problem in distributed systems.

### The Problem

**Dual-Write Problem**: Publishing events and saving database changes are two separate operations that can fail independently:

```go
// PROBLEM: Not atomic!
func (s *Service) CreateUser(ctx context.Context, user *User) error {
    // Step 1: Save to database
    if err := s.db.Create(user).Error; err != nil {
        return err
    }

    // Step 2: Publish event
    event := NewUserCreatedEvent(user)
    if err := s.eventBus.Publish(ctx, event); err != nil {
        // Database saved but event NOT published!
        // System is now inconsistent
        return err
    }

    return nil
}
```

**Failure Scenarios**:
1. ❌ Database succeeds, event publish fails → Inconsistent state
2. ❌ Event publishes, database fails → Duplicate processing on retry
3. ❌ Network partition between steps → Lost events

### The Solution

The Outbox Pattern solves this by:
1. Saving events in the same database transaction as domain changes
2. Using a background worker to publish events asynchronously
3. Marking events as published after successful NATS acknowledgment

```
┌──────────────────────────────────────────────────────────────┐
│                    Outbox Pattern Flow                        │
└──────────────────────────────────────────────────────────────┘

1. Business Transaction          2. Background Publisher
   ┌─────────────┐                  ┌──────────────────┐
   │   Service   │                  │  Outbox Worker   │
   └──────┬──────┘                  └────────┬─────────┘
          │                                  │
          ▼                                  │
   BEGIN TRANSACTION                         │
          │                                  │
          ▼                                  │
   Save Entity to DB                         │
          │                                  │
          ▼                                  │
   Save Event to Outbox  ◄──────────────────┘
          │                    Polls for
          ▼                  unpublished events
   COMMIT TRANSACTION
          │
          │
   [Atomically Guaranteed]
          │
          ▼
   Background Worker Publishes
          │
          ▼
   Mark as Published in Outbox
```

---

## Implementation

### Database Schema

The outbox table stores events until they're successfully published:

```sql
CREATE TABLE messaging.event_outbox (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id           UUID NOT NULL,
    aggregate_type      VARCHAR(255) NOT NULL,
    aggregate_id        UUID NOT NULL,
    event_type          VARCHAR(255) NOT NULL,
    event_version       INT NOT NULL DEFAULT 1,
    payload             JSONB NOT NULL,
    metadata            JSONB DEFAULT '{}',
    created_at          TIMESTAMP NOT NULL DEFAULT NOW(),
    published_at        TIMESTAMP NULL,
    published_attempts  INT NOT NULL DEFAULT 0,
    last_error          TEXT NULL
);

CREATE INDEX idx_outbox_unpublished ON messaging.event_outbox(created_at)
WHERE published_at IS NULL;

CREATE INDEX idx_outbox_tenant ON messaging.event_outbox(tenant_id);
```

**Field Descriptions**:
- `id`: Unique identifier for outbox entry
- `tenant_id`: Multi-tenancy support
- `aggregate_type`/`aggregate_id`: Domain entity reference
- `event_type`: Event type name (e.g., "user.created")
- `payload`: Serialized event data (JSONB)
- `metadata`: Additional context (correlation IDs, trace context)
- `published_at`: NULL until successfully published
- `published_attempts`: Retry counter
- `last_error`: Last publishing error message

### OutboxStore Implementation

**File**: `internal/shared/infrastructure/messaging/outbox/store.go`

```go
type OutboxStore struct {
    db     *gorm.DB
    tracer EventTracer
}

func NewOutboxStore(db *gorm.DB) *OutboxStore {
    return &OutboxStore{
        db:     db,
        tracer: nil,
    }
}

// SaveEvent saves an event to the outbox in the same transaction
func (s *OutboxStore) SaveEvent(ctx context.Context, tx *gorm.DB, event domain.DomainEvent) error {
    // Start distributed trace span
    var span trace.Span
    if s.tracer != nil && s.tracer.IsEnabled() {
        ctx, span = s.tracer.StartOutboxSaveSpan(ctx, event)
        defer s.tracer.End(span)
    }

    // Serialize event payload
    payload, err := json.Marshal(event)
    if err != nil {
        if s.tracer != nil {
            s.tracer.RecordError(span, err, "Failed to marshal event")
        }
        return fmt.Errorf("failed to marshal event payload: %w", err)
    }

    // Create metadata
    metadata := map[string]interface{}{
        "timestamp":      event.GetOccurredAt(),
        "event_id":       event.GetEventID(),
        "correlation_id": ctx.Value("correlation_id"),
    }
    metadataJSON, _ := json.Marshal(metadata)

    // Create outbox event
    outboxEvent := &OutboxEvent{
        TenantID:      event.GetTenantID().String(),
        AggregateType: event.GetAggregateType(),
        AggregateID:   event.GetAggregateID().String(),
        EventType:     event.GetEventType(),
        EventVersion:  1,
        Payload:       payload,
        Metadata:      metadataJSON,
        CreatedAt:     time.Now(),
    }

    // Use provided transaction
    db := s.db
    if tx != nil {
        db = tx
    }

    if err := db.WithContext(ctx).Create(outboxEvent).Error; err != nil {
        if s.tracer != nil {
            s.tracer.RecordError(span, err, "Failed to save to outbox")
        }
        return fmt.Errorf("failed to save event to outbox: %w", err)
    }

    // Add trace attributes
    if s.tracer != nil {
        s.tracer.AddOutboxAttributes(span, outboxEvent.ID, false, 0)
        s.tracer.SetSpanStatus(span, nil)
    }

    return nil
}
```

### Outbox Publisher Worker

The background worker polls for unpublished events and publishes them:

```go
type OutboxPublisher struct {
    outboxStore *outbox.OutboxStore
    eventBus    domain.EventBus
    logger      domain.Logger
    interval    time.Duration
    batchSize   int
}

func (p *OutboxPublisher) Start(ctx context.Context) {
    ticker := time.NewTicker(p.interval)
    defer ticker.Stop()

    for {
        select {
        case <-ticker.C:
            p.publishBatch(ctx)
        case <-ctx.Done():
            return
        }
    }
}

func (p *OutboxPublisher) publishBatch(ctx context.Context) error {
    // 1. Fetch unpublished events
    events, err := p.outboxStore.GetUnpublishedEvents(ctx, p.batchSize)
    if err != nil {
        p.logger.Error("Failed to fetch outbox events",
            domain.Field{Key: "error", Value: err.Error()})
        return err
    }

    if len(events) == 0 {
        return nil
    }

    p.logger.Debug("Publishing outbox batch",
        domain.Field{Key: "count", Value: len(events)})

    // 2. Publish each event
    var publishedIDs []string
    for _, outboxEvent := range events {
        // Deserialize event
        var event domain.DomainEvent
        if err := json.Unmarshal(outboxEvent.Payload, &event); err != nil {
            p.outboxStore.RecordPublishingError(ctx, outboxEvent.ID, err)
            continue
        }

        // Publish to NATS
        if err := p.eventBus.Publish(ctx, event); err != nil {
            p.outboxStore.RecordPublishingError(ctx, outboxEvent.ID, err)
            p.logger.Warn("Failed to publish event",
                domain.Field{Key: "event_id", Value: outboxEvent.ID},
                domain.Field{Key: "event_type", Value: outboxEvent.EventType},
                domain.Field{Key: "error", Value: err.Error()})
            continue
        }

        publishedIDs = append(publishedIDs, outboxEvent.ID)
    }

    // 3. Mark as published
    if len(publishedIDs) > 0 {
        if err := p.outboxStore.MarkManyAsPublished(ctx, publishedIDs); err != nil {
            p.logger.Error("Failed to mark events as published",
                domain.Field{Key: "error", Value: err.Error()})
            return err
        }

        p.logger.Info("Published outbox batch",
            domain.Field{Key: "count", Value: len(publishedIDs)})
    }

    return nil
}
```

---

## Usage Examples

### Basic Usage

```go
func (s *PropertyService) RegisterProperty(ctx context.Context, req RegisterPropertyRequest) error {
    // Use database transaction
    return s.db.Transaction(func(tx *gorm.DB) error {
        // 1. Create and save property
        property := NewProperty(req)
        if err := tx.Create(property).Error; err != nil {
            return err
        }

        // 2. Create domain event
        event := NewPropertyRegisteredEvent(property)

        // 3. Save to outbox (same transaction)
        if err := s.outboxStore.SaveEvent(ctx, tx, event); err != nil {
            return err
        }

        // 4. Both operations committed atomically
        return nil
    })
}
```

### With Multiple Events

```go
func (s *LeaseService) TerminateLease(ctx context.Context, leaseID domain.ID) error {
    return s.db.Transaction(func(tx *gorm.DB) error {
        // 1. Update lease
        lease, _ := s.repo.FindByID(ctx, leaseID)
        lease.Terminate()
        tx.Save(lease)

        // 2. Save multiple events to outbox
        events := []domain.DomainEvent{
            NewLeaseTerminatedEvent(lease),
            NewInvoiceCancelledEvent(lease.InvoiceID),
            NewNotificationSentEvent(lease.TenantID),
        }

        for _, event := range events {
            if err := s.outboxStore.SaveEvent(ctx, tx, event); err != nil {
                return err
            }
        }

        return nil
    })
}
```

### With Distributed Tracing

```go
func (s *UserService) CreateUser(ctx context.Context, req CreateUserRequest) error {
    // Create OutboxStore with tracer
    outboxStore := outbox.NewOutboxStoreWithTracer(s.db, s.tracer)

    return s.db.Transaction(func(tx *gorm.DB) error {
        user := NewUser(req)
        tx.Create(user)

        event := NewUserCreatedEvent(user)

        // Tracing automatically captures:
        // - outbox.save span
        // - event attributes (type, ID, aggregate)
        // - error recording if save fails
        return outboxStore.SaveEvent(ctx, tx, event)
    })
}
```

---

## Configuration

### Publisher Worker Configuration

```go
type PublisherConfig struct {
    Interval    time.Duration // Poll interval (default: 5s)
    BatchSize   int           // Events per batch (default: 100)
    MaxRetries  int           // Max publish attempts (default: 5)
}

func DefaultPublisherConfig() PublisherConfig {
    return PublisherConfig{
        Interval:   5 * time.Second,
        BatchSize:  100,
        MaxRetries: 5,
    }
}
```

### Cleanup Configuration

Periodically clean up old published events:

```go
type CleanupConfig struct {
    Enabled    bool          // Enable cleanup
    Interval   time.Duration // Cleanup interval (default: 1 hour)
    RetainFor  time.Duration // Retain duration (default: 7 days)
}

func (p *OutboxPublisher) RunCleanup(ctx context.Context) {
    ticker := time.NewTicker(p.cleanupConfig.Interval)
    defer ticker.Stop()

    for {
        select {
        case <-ticker.C:
            deleted, err := p.outboxStore.CleanupPublishedEvents(
                ctx,
                p.cleanupConfig.RetainFor,
            )
            if err == nil {
                p.logger.Info("Cleaned up outbox events",
                    domain.Field{Key: "deleted", Value: deleted})
            }
        case <-ctx.Done():
            return
        }
    }
}
```

---

## Monitoring

### Prometheus Metrics

```promql
# Outbox backlog (unpublished events)
nats_events_outbox_messages_total{status="pending"}

# Publishing rate
rate(nats_events_outbox_messages_total{status="published"}[5m])

# Failed publishing attempts
nats_events_outbox_messages_total{status="failed"}

# Publishing duration
histogram_quantile(0.95,
  rate(nats_events_outbox_processing_duration_seconds_bucket[5m])
)
```

### Health Checks

```go
func (s *OutboxStore) GetHealth(ctx context.Context) (*OutboxHealth, error) {
    unpublished, _ := s.CountUnpublished(ctx)
    failed, _ := s.CountFailed(ctx, 3) // 3+ attempts

    return &OutboxHealth{
        UnpublishedCount: unpublished,
        FailedCount:      failed,
        Healthy:          failed < 10 && unpublished < 1000,
    }, nil
}
```

### Alerts

```yaml
# Alert on large outbox backlog
- alert: OutboxBacklog
  expr: nats_events_outbox_messages_total{status="pending"} > 1000
  for: 5m
  annotations:
    summary: "Large outbox backlog"
    description: "Outbox has {{ $value }} unpublished events"

# Alert on high failure rate
- alert: OutboxPublishFailures
  expr: rate(nats_events_outbox_messages_total{status="failed"}[5m]) > 0.1
  for: 5m
  annotations:
    summary: "High outbox publish failure rate"
```

---

## Best Practices

### 1. Always Use Transactions

```go
// GOOD: Outbox in transaction
return s.db.Transaction(func(tx *gorm.DB) error {
    tx.Create(entity)
    return s.outboxStore.SaveEvent(ctx, tx, event)
})

// BAD: Outbox without transaction
s.db.Create(entity)
s.outboxStore.SaveEvent(ctx, nil, event) // Not atomic!
```

### 2. Handle Serialization Errors

```go
// GOOD: Check serialization
payload, err := json.Marshal(event)
if err != nil {
    return fmt.Errorf("event not serializable: %w", err)
}

// BAD: Assume serialization works
json.Marshal(event) // May fail silently
```

### 3. Set Appropriate Batch Size

```go
// GOOD: Reasonable batch size
config := PublisherConfig{
    BatchSize: 100, // Process 100 events per poll
}

// BAD: Too large (memory issues)
config := PublisherConfig{
    BatchSize: 10000, // May cause OOM
}

// BAD: Too small (inefficient)
config := PublisherConfig{
    BatchSize: 1, // Too many queries
}
```

### 4. Monitor Failed Events

```go
// Periodically check for permanently failed events
failedEvents, _ := outboxStore.GetFailedEvents(ctx, 5, 100)
for _, event := range failedEvents {
    logger.Error("Event failed after retries",
        domain.Field{Key: "event_id", Value: event.ID},
        domain.Field{Key: "event_type", Value: event.EventType},
        domain.Field{Key: "attempts", Value: event.PublishedAttempts},
        domain.Field{Key: "error", Value: *event.LastError})
}
```

---

## Troubleshooting

### Issue: Events Not Being Published

**Symptoms**: Events saved to outbox but not appearing in NATS

**Diagnosis**:
```sql
-- Check unpublished events
SELECT id, event_type, created_at, published_attempts, last_error
FROM messaging.event_outbox
WHERE published_at IS NULL
ORDER BY created_at DESC
LIMIT 10;
```

**Possible Causes**:
1. Publisher worker not running
2. NATS connection down
3. Events failing validation

**Resolution**:
```bash
# Check worker status
ps aux | grep outbox-publisher

# Check NATS connectivity
curl http://localhost:8080/api/v1/health

# Manual retry
curl -X POST http://localhost:8080/api/v1/events/outbox/retry
```

### Issue: Growing Outbox Table

**Symptoms**: Outbox table size increasing

**Diagnosis**:
```sql
-- Check table size
SELECT pg_size_pretty(pg_total_relation_size('messaging.event_outbox'));

-- Check retention
SELECT
    COUNT(*) FILTER (WHERE published_at IS NOT NULL) as published,
    COUNT(*) FILTER (WHERE published_at IS NULL) as unpublished
FROM messaging.event_outbox;
```

**Resolution**:
```go
// Enable automatic cleanup
deleted, err := outboxStore.CleanupPublishedEvents(ctx, 7*24*time.Hour)
logger.Info("Cleaned outbox", domain.Field{Key: "deleted", Value: deleted})
```

---

## See Also

- [Inbox Pattern](./inbox-pattern.md) - Complementary consumption pattern
- [Event Registry Pattern](./event-registry-pattern.md) - Type-safe events
- [Event Catalog](../event-catalog.md) - All available events
- [NATS Architecture](../../architecture/nats-event-driven-architecture.md) - System design

---

**Last Updated**: 2025-11-08
**Version**: 1.0
