# Inbox Pattern Guide

**Pattern Type**: Idempotent Event Consumption
**Purpose**: Ensure events are processed exactly once
**Status**: Production Ready
**Last Updated**: 2025-11-08

---

## Overview

The Inbox Pattern guarantees exactly-once event processing by tracking which events have been processed by each handler, preventing duplicate processing on message redelivery.

### The Problem

**At-Least-Once Delivery**: NATS JetStream and most message brokers guarantee at-least-once delivery, meaning messages may be delivered multiple times:

```go
// PROBLEM: Not idempotent!
func (h *EmailHandler) Handle(ctx context.Context, event *UserCreatedEvent) error {
    // Sends email EVERY time event is received
    // On retry, user receives duplicate emails!
    return h.emailService.SendWelcomeEmail(event.Email)
}
```

**Causes of Redelivery**:
1. ❌ Consumer crashes after processing but before acknowledging
2. ❌ Network timeouts causing NATS to redeliver
3. ❌ Consumer restarts during processing
4. ❌ Manual message replay for disaster recovery

**Impact of Non-Idempotent Handlers**:
- 📧 Duplicate emails sent to users
- 💰 Duplicate payments processed
- 📊 Duplicate database records created
- 🔔 Duplicate notifications sent

### The Solution

The Inbox Pattern solves this by:
1. Recording each processed event in a database table before handling
2. Checking if an event has been processed before executing the handler
3. Skipping processing if the event was already handled

```
┌──────────────────────────────────────────────────────────────┐
│                    Inbox Pattern Flow                         │
└──────────────────────────────────────────────────────────────┘

Event Received from NATS
         │
         ▼
┌─────────────────────┐
│ Is event already    │
│ processed?          │
│ Check inbox table   │
└──────┬──────────────┘
       │
       ├─── YES ──→ Skip processing (idempotency!)
       │            Return success
       │
       └─── NO ──→ Execute handler
                          │
                          ▼
                   ┌──────────────────┐
                   │ BEGIN TRANSACTION│
                   └──────┬───────────┘
                          │
                          ▼
                   Execute business logic
                          │
                          ▼
                   Record in inbox table
                          │
                          ▼
                   ┌──────────────────┐
                   │ COMMIT           │
                   └──────────────────┘
```

---

## Implementation

### Database Schema

The inbox table tracks processed events per handler:

```sql
CREATE TABLE messaging.event_inbox (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    UUID NOT NULL,
    message_id   VARCHAR(255) NOT NULL,
    handler_name VARCHAR(255) NOT NULL,
    event_type   VARCHAR(255) NOT NULL,
    payload      JSONB NOT NULL,
    processed_at TIMESTAMP NOT NULL DEFAULT NOW(),
    created_at   TIMESTAMP NOT NULL DEFAULT NOW(),

    -- Unique constraint ensures exactly-once processing per handler
    CONSTRAINT idx_inbox_message_handler UNIQUE (message_id, handler_name)
);

CREATE INDEX idx_inbox_tenant ON messaging.event_inbox(tenant_id);
CREATE INDEX idx_inbox_event_type ON messaging.event_inbox(event_type);
CREATE INDEX idx_inbox_processed_at ON messaging.event_inbox(processed_at);
```

**Key Design Decisions**:
- `message_id` + `handler_name` composite unique key prevents duplicates
- Each handler tracks its own processing independently
- Payload stored for debugging and potential replay scenarios

### InboxStore Implementation

**File**: `internal/shared/infrastructure/messaging/inbox/store.go`

```go
type InboxStore struct {
    db     *gorm.DB
    tracer EventTracer
}

func NewInboxStore(db *gorm.DB) *InboxStore {
    return &InboxStore{
        db:     db,
        tracer: nil,
    }
}

// IsProcessed checks if an event has been processed by a handler
func (s *InboxStore) IsProcessed(ctx context.Context, messageID string, handlerName string) (bool, error) {
    // Start distributed trace span
    var span trace.Span
    if s.tracer != nil && s.tracer.IsEnabled() {
        ctx, span = s.tracer.StartInboxCheckSpan(ctx, messageID, handlerName)
        defer s.tracer.End(span)
    }

    var count int64
    err := s.db.WithContext(ctx).
        Model(&InboxEvent{}).
        Where("message_id = ?", messageID).
        Where("handler_name = ?", handlerName).
        Count(&count).Error

    if err != nil {
        if s.tracer != nil {
            s.tracer.RecordError(span, err, "Failed to check inbox")
        }
        return false, fmt.Errorf("failed to check if event is processed: %w", err)
    }

    alreadyProcessed := count > 0
    if s.tracer != nil {
        s.tracer.AddInboxAttributes(span, alreadyProcessed, "")
        s.tracer.SetSpanStatus(span, nil)
    }

    return alreadyProcessed, nil
}

// ProcessIdempotent executes a handler only if the event hasn't been processed
func (s *InboxStore) ProcessIdempotent(
    ctx context.Context,
    tenantID, messageID, handlerName, eventType string,
    payload json.RawMessage,
    handler func(ctx context.Context) error,
) error {
    // Start distributed trace span
    var span trace.Span
    if s.tracer != nil && s.tracer.IsEnabled() {
        ctx, span = s.tracer.StartInboxProcessSpan(ctx, messageID, handlerName, eventType)
        defer s.tracer.End(span)
    }

    // Check if already processed
    processed, err := s.IsProcessed(ctx, messageID, handlerName)
    if err != nil {
        if s.tracer != nil {
            s.tracer.RecordError(span, err, "Failed to check idempotency")
        }
        return fmt.Errorf("failed to check idempotency: %w", err)
    }

    if processed {
        // Already processed - skip silently (idempotency success!)
        if s.tracer != nil {
            s.tracer.AddInboxAttributes(span, true, tenantID)
            s.tracer.SetSpanStatus(span, nil)
        }
        return nil
    }

    // Not processed yet - execute in transaction
    if s.tracer != nil {
        s.tracer.AddInboxAttributes(span, false, tenantID)
    }

    err = s.db.Transaction(func(tx *gorm.DB) error {
        // Execute business logic
        if err := handler(ctx); err != nil {
            return fmt.Errorf("handler execution failed: %w", err)
        }

        // Record in inbox (same transaction)
        inboxEvent := &InboxEvent{
            TenantID:    tenantID,
            MessageID:   messageID,
            HandlerName: handlerName,
            EventType:   eventType,
            Payload:     payload,
            ProcessedAt: time.Now(),
            CreatedAt:   time.Now(),
        }

        if err := tx.WithContext(ctx).Create(inboxEvent).Error; err != nil {
            if isDuplicateKeyError(err) {
                // Race condition: another instance processed concurrently
                // Transaction will rollback - this is safe
                return fmt.Errorf("event processed concurrently")
            }
            return fmt.Errorf("failed to mark as processed: %w", err)
        }

        return nil
    })

    if err != nil {
        if s.tracer != nil {
            s.tracer.RecordError(span, err, "Failed to process event idempotently")
        }
        return err
    }

    // Success!
    if s.tracer != nil {
        s.tracer.SetSpanStatus(span, nil)
    }

    return nil
}
```

---

## Usage Examples

### Basic Usage

```go
type UserEventHandler struct {
    inboxStore  *inbox.InboxStore
    emailService *EmailService
    logger      domain.Logger
}

func (h *UserEventHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
    // Serialize payload for inbox storage
    payload, _ := json.Marshal(event)

    // Process idempotently
    return h.inboxStore.ProcessIdempotent(
        ctx,
        event.GetTenantID().String(),
        event.GetEventID().String(), // Use event ID as message ID
        "UserEventHandler",           // Handler name
        event.GetEventType(),
        payload,
        func(ctx context.Context) error {
            // Business logic here
            userEvent := event.(*UserCreatedEvent)
            return h.emailService.SendWelcomeEmail(userEvent.Email)
        },
    )
}
```

### Multiple Handlers Per Event

Different handlers can process the same event independently:

```go
// Email handler
type EmailHandler struct {
    inboxStore *inbox.InboxStore
    emailSvc   *EmailService
}

func (h *EmailHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
    payload, _ := json.Marshal(event)

    return h.inboxStore.ProcessIdempotent(
        ctx,
        event.GetTenantID().String(),
        event.GetEventID().String(),
        "EmailHandler", // Unique handler name
        event.GetEventType(),
        payload,
        func(ctx context.Context) error {
            return h.emailSvc.SendEmail(event)
        },
    )
}

// Notification handler (processes same event)
type NotificationHandler struct {
    inboxStore      *inbox.InboxStore
    notificationSvc *NotificationService
}

func (h *NotificationHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
    payload, _ := json.Marshal(event)

    return h.inboxStore.ProcessIdempotent(
        ctx,
        event.GetTenantID().String(),
        event.GetEventID().String(),
        "NotificationHandler", // Different handler name
        event.GetEventType(),
        payload,
        func(ctx context.Context) error {
            return h.notificationSvc.SendNotification(event)
        },
    )
}
```

**Result**: Same event processed once by each handler independently.

### With Distributed Tracing

```go
func (h *AnalyticsHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
    // Create inbox store with tracer
    inboxStore := inbox.NewInboxStoreWithTracer(h.db, h.tracer)

    payload, _ := json.Marshal(event)

    return inboxStore.ProcessIdempotent(
        ctx,
        event.GetTenantID().String(),
        event.GetEventID().String(),
        "AnalyticsHandler",
        event.GetEventType(),
        payload,
        func(ctx context.Context) error {
            // Tracing automatically captures:
            // - inbox.check span (idempotency check)
            // - inbox.process span (handler execution)
            // - already_processed attribute
            // - error recording if processing fails
            return h.updateAnalytics(ctx, event)
        },
    )
}
```

### Transaction-Safe Processing

```go
func (h *PropertyHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
    payload, _ := json.Marshal(event)

    return h.inboxStore.ProcessIdempotent(
        ctx,
        event.GetTenantID().String(),
        event.GetEventID().String(),
        "PropertyHandler",
        event.GetEventType(),
        payload,
        func(ctx context.Context) error {
            // Business logic with database transaction
            return h.db.Transaction(func(tx *gorm.DB) error {
                property := NewProperty(event)
                if err := tx.Create(property).Error; err != nil {
                    return err
                }

                // Update related records
                return h.updateListing(tx, property)
            })

            // Note: Inbox record is saved in outer transaction
            // ensuring atomicity with handler execution
        },
    )
}
```

---

## Configuration

### Cleanup Configuration

Periodically clean up old processed events:

```go
type CleanupConfig struct {
    Enabled    bool          // Enable cleanup
    Interval   time.Duration // Cleanup interval (default: 24 hours)
    RetainFor  time.Duration // Retain duration (default: 30 days)
}

func DefaultCleanupConfig() CleanupConfig {
    return CleanupConfig{
        Enabled:   true,
        Interval:  24 * time.Hour,
        RetainFor: 30 * 24 * time.Hour, // 30 days
    }
}

// Background cleanup worker
func (s *InboxStore) RunCleanup(ctx context.Context, config CleanupConfig) {
    ticker := time.NewTicker(config.Interval)
    defer ticker.Stop()

    for {
        select {
        case <-ticker.C:
            deleted, err := s.CleanupProcessedEvents(ctx, config.RetainFor)
            if err == nil {
                logger.Info("Cleaned up inbox events",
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
# Total processed events
nats_events_inbox_messages_total{status="processed"}

# Duplicate detections (idempotency working!)
nats_events_inbox_messages_total{status="duplicate"}

# Processing duration
histogram_quantile(0.95,
  rate(nats_events_inbox_processing_duration_seconds_bucket[5m])
)

# Inbox table size
nats_events_inbox_records_total
```

### Health Checks

```go
func (s *InboxStore) GetHealth(ctx context.Context) (*InboxHealth, error) {
    totalProcessed, _ := s.CountProcessed(ctx)
    recentlyProcessed, _ := s.CountProcessedSince(ctx, time.Now().Add(-1*time.Hour))

    return &InboxHealth{
        TotalProcessed:    totalProcessed,
        RecentlyProcessed: recentlyProcessed,
        Healthy:           recentlyProcessed > 0,
    }, nil
}
```

### Monitoring Queries

```sql
-- Events processed in last hour
SELECT COUNT(*)
FROM messaging.event_inbox
WHERE processed_at > NOW() - INTERVAL '1 hour';

-- Most active handlers
SELECT handler_name, COUNT(*) as processed_count
FROM messaging.event_inbox
WHERE processed_at > NOW() - INTERVAL '24 hours'
GROUP BY handler_name
ORDER BY processed_count DESC
LIMIT 10;

-- Event type distribution
SELECT event_type, COUNT(*) as count
FROM messaging.event_inbox
WHERE processed_at > NOW() - INTERVAL '24 hours'
GROUP BY event_type
ORDER BY count DESC;

-- Inbox table size
SELECT pg_size_pretty(pg_total_relation_size('messaging.event_inbox'));
```

---

## Best Practices

### 1. Use Stable Message IDs

```go
// GOOD: Use event ID as message ID
return h.inboxStore.ProcessIdempotent(
    ctx,
    event.GetTenantID().String(),
    event.GetEventID().String(), // Stable, deterministic ID
    "Handler",
    eventType,
    payload,
    handler,
)

// BAD: Use random ID
return h.inboxStore.ProcessIdempotent(
    ctx,
    tenantID,
    uuid.New().String(), // Different every time!
    "Handler",
    eventType,
    payload,
    handler,
)
```

### 2. Use Descriptive Handler Names

```go
// GOOD: Clear, specific names
"UserEmailNotificationHandler"
"PropertySearchIndexer"
"InvoicePaymentProcessor"

// BAD: Generic names
"Handler1"
"Processor"
"EventHandler"
```

### 3. Keep Handler Logic Idempotent

Even with inbox pattern, handlers should be naturally idempotent when possible:

```go
// GOOD: Idempotent database operation
func (h *Handler) updateProperty(ctx context.Context, event *PropertyUpdatedEvent) error {
    // ON CONFLICT UPDATE is idempotent
    query := `
        INSERT INTO properties (id, name, status, updated_at)
        VALUES ($1, $2, $3, $4)
        ON CONFLICT (id) DO UPDATE
        SET name = EXCLUDED.name,
            status = EXCLUDED.status,
            updated_at = EXCLUDED.updated_at
    `
    return h.db.Exec(query, event.PropertyID, event.Name, event.Status, time.Now()).Error
}

// ACCEPTABLE: Inbox pattern provides idempotency
func (h *Handler) sendEmail(ctx context.Context, event *UserCreatedEvent) error {
    // Not naturally idempotent, but inbox pattern prevents duplicates
    return h.emailService.Send(event.Email, "Welcome!")
}
```

### 4. Handle Concurrent Processing

The inbox pattern handles race conditions automatically:

```go
// Scenario: Two instances process same event concurrently
// Instance A                          Instance B
// ─────────────────────────────────   ─────────────────────────────────
// Check inbox (not processed)         Check inbox (not processed)
// Execute handler                     Execute handler
// Save to inbox (SUCCESS)             Save to inbox (DUPLICATE KEY ERROR)
// Commit transaction                  Rollback transaction
//
// Result: Only one processes, other safely rolls back
```

---

## Troubleshooting

### Issue: Handler Called Multiple Times

**Symptoms**: Side effects occurring multiple times (duplicate emails, records)

**Diagnosis**:
```sql
-- Check if inbox recording is working
SELECT message_id, handler_name, COUNT(*)
FROM messaging.event_inbox
GROUP BY message_id, handler_name
HAVING COUNT(*) > 1;
-- Should return 0 rows
```

**Possible Causes**:
1. Not using ProcessIdempotent()
2. Using non-deterministic message IDs
3. Handler name changes between executions

**Resolution**:
```go
// Ensure using ProcessIdempotent
return h.inboxStore.ProcessIdempotent(/* ... */)

// Use stable IDs
messageID := event.GetEventID().String() // Not uuid.New()

// Use consistent handler names
const HandlerName = "UserEmailHandler" // Not dynamic
```

### Issue: Growing Inbox Table

**Symptoms**: Inbox table consuming too much disk space

**Diagnosis**:
```sql
-- Check table size and row count
SELECT
    pg_size_pretty(pg_total_relation_size('messaging.event_inbox')) as size,
    COUNT(*) as rows,
    MIN(processed_at) as oldest,
    MAX(processed_at) as newest
FROM messaging.event_inbox;
```

**Resolution**:
```go
// Enable automatic cleanup
deleted, err := inboxStore.CleanupProcessedEvents(ctx, 30*24*time.Hour)
logger.Info("Cleaned inbox", domain.Field{Key: "deleted", Value: deleted})
```

### Issue: Concurrent Processing Errors

**Symptoms**: "event processed concurrently" errors in logs

**Status**: ✅ This is expected and safe!

**Explanation**: When two instances try to process the same event simultaneously, one will fail with a duplicate key error. The transaction rolls back safely and the event is not re-queued (it was already processed by the other instance).

**Action**: No action needed - this is the pattern working correctly.

---

## Performance Considerations

### Index Optimization

```sql
-- Essential indexes
CREATE UNIQUE INDEX idx_inbox_message_handler
ON messaging.event_inbox(message_id, handler_name);

CREATE INDEX idx_inbox_processed_at
ON messaging.event_inbox(processed_at)
WHERE processed_at > NOW() - INTERVAL '30 days';

-- Partial index for recent events (hot data)
CREATE INDEX idx_inbox_recent
ON messaging.event_inbox(processed_at DESC)
WHERE processed_at > NOW() - INTERVAL '7 days';
```

### Cleanup Strategy

```go
// Strategy 1: Time-based cleanup (recommended)
deleted, _ := inboxStore.CleanupProcessedEvents(ctx, 30*24*time.Hour)

// Strategy 2: Count-based cleanup (for high-volume systems)
// Keep only last N records per handler
// (Custom implementation needed)
```

### Query Optimization

```go
// GOOD: Use index-friendly queries
func (s *InboxStore) IsProcessed(ctx context.Context, messageID string, handlerName string) (bool, error) {
    var count int64
    err := s.db.Model(&InboxEvent{}).
        Where("message_id = ? AND handler_name = ?", messageID, handlerName).
        Count(&count).Error
    return count > 0, err
}

// BAD: Full table scan
func (s *InboxStore) IsProcessed(ctx context.Context, messageID string) (bool, error) {
    var count int64
    err := s.db.Model(&InboxEvent{}).
        Where("message_id = ?", messageID). // Missing handler_name
        Count(&count).Error
    return count > 0, err
}
```

---

## See Also

- [Outbox Pattern](./outbox-pattern.md) - Complementary publishing pattern
- [Event Registry Pattern](./event-registry-pattern.md) - Type-safe events
- [Event Catalog](../event-catalog.md) - All available events
- [NATS Architecture](../../architecture/nats-event-driven-architecture.md) - System design

---

**Last Updated**: 2025-11-08
**Version**: 1.0
