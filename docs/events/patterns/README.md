# Event Pattern Guides

This directory contains architectural pattern documentation for the MAAGI event-driven system.

## Available Patterns

### Core Patterns
- [Outbox Pattern](./outbox-pattern.md) - Transactional event publishing
- [Inbox Pattern](./inbox-pattern.md) - Idempotent event consumption
- [Event Registry Pattern](./event-registry-pattern.md) - Type-safe event management

## Pattern Overview

### Transactional Patterns

| Pattern | Purpose | Use When |
|---------|---------|----------|
| **Outbox** | Ensure events are published atomically with database changes | Publishing events from domain services |
| **Inbox** | Ensure events are processed exactly once | Consuming events in event handlers |

### Discovery Patterns

| Pattern | Purpose | Use When |
|---------|---------|----------|
| **Event Registry** | Centralized event type management | Need to validate or discover events at runtime |
| **Stream Configuration** | Declarative stream setup | Managing multiple streams and retention policies |

---

## Pattern Selection Guide

### Decision Tree

```
Are you PUBLISHING events?
├─ YES → Use Outbox Pattern
│         (Guarantees atomicity with DB changes)
│
└─ NO → Are you CONSUMING events?
         ├─ YES → Use Inbox Pattern
         │         (Guarantees exactly-once processing)
         │
         └─ NO → Are you DISCOVERING events?
                   └─ YES → Use Event Registry Pattern
                             (Enables runtime type validation)
```

### Common Combinations

#### 1. Complete Event-Driven Service

Use **all three patterns** together:

```go
// Publishing side (Outbox)
func (s *PropertyService) RegisterProperty(ctx context.Context, req Request) error {
    return s.db.Transaction(func(tx *gorm.DB) error {
        property := NewProperty(req)
        tx.Create(property)

        event := NewPropertyRegisteredEvent(property)
        s.outboxStore.SaveEvent(ctx, tx, event) // Outbox
        return nil
    })
}

// Consumption side (Inbox + Registry)
func (h *PropertyEventHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
    // Validate against registry
    if !h.registry.IsEventTypeRegistered(event.GetEventType()) {
        return fmt.Errorf("unknown event type: %s", event.GetEventType())
    }

    // Process idempotently
    return h.inboxStore.ProcessIdempotent(
        ctx,
        event.GetTenantID().String(),
        event.GetEventID().String(),
        "PropertyEventHandler",
        event.GetEventType(),
        payload,
        func(ctx context.Context) error {
            return h.processEvent(ctx, event)
        },
    )
}
```

#### 2. Read-Only Event Consumer

Use **Inbox Pattern** only:

```go
// Analytics service - only consumes events
func (h *AnalyticsHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
    return h.inboxStore.ProcessIdempotent(
        ctx,
        event.GetTenantID().String(),
        event.GetEventID().String(),
        "AnalyticsHandler",
        event.GetEventType(),
        payload,
        func(ctx context.Context) error {
            return h.updateAnalytics(ctx, event)
        },
    )
}
```

#### 3. Event Publisher Without State

Use **Event Registry** for validation:

```go
// Notification service - publishes but doesn't modify DB
func (s *NotificationService) NotifyUsers(ctx context.Context, userIDs []ID) error {
    for _, userID := range userIDs {
        event := NewNotificationSentEvent(userID)

        // Validate event type
        if !s.registry.IsEventTypeRegistered(event.GetEventType()) {
            return fmt.Errorf("unregistered event: %s", event.GetEventType())
        }

        s.eventBus.Publish(ctx, event)
    }
    return nil
}
```

---

## Anti-Patterns to Avoid

### ❌ Anti-Pattern 1: Direct Event Publishing from Transaction

**Problem**: Events published before transaction commits

```go
// BAD: Event published even if transaction fails
func (s *Service) CreateUser(ctx context.Context, req Request) error {
    user := NewUser(req)

    // Event published immediately
    s.eventBus.Publish(ctx, NewUserCreatedEvent(user))

    // Transaction might fail after event is published!
    return s.db.Create(user).Error
}
```

**Solution**: Use Outbox Pattern

```go
// GOOD: Event only published if transaction succeeds
func (s *Service) CreateUser(ctx context.Context, req Request) error {
    return s.db.Transaction(func(tx *gorm.DB) error {
        user := NewUser(req)
        tx.Create(user)

        event := NewUserCreatedEvent(user)
        s.outboxStore.SaveEvent(ctx, tx, event) // Atomic
        return nil
    })
}
```

### ❌ Anti-Pattern 2: No Idempotency Protection

**Problem**: Events processed multiple times on retry

```go
// BAD: No idempotency check
func (h *Handler) Handle(ctx context.Context, event Event) error {
    // Creates duplicate records on retry!
    return h.createNotification(ctx, event)
}
```

**Solution**: Use Inbox Pattern

```go
// GOOD: Idempotent processing
func (h *Handler) Handle(ctx context.Context, event Event) error {
    return h.inboxStore.ProcessIdempotent(
        ctx,
        event.TenantID,
        event.MessageID,
        "NotificationHandler",
        event.EventType,
        payload,
        func(ctx context.Context) error {
            return h.createNotification(ctx, event)
        },
    )
}
```

### ❌ Anti-Pattern 3: Unregistered Event Types

**Problem**: Typos and invalid events published

```go
// BAD: Typo in event type
event := &DomainEventImpl{
    EventType: "user.regisered", // Typo!
}
s.eventBus.Publish(ctx, event) // Silently published
```

**Solution**: Use Event Registry

```go
// GOOD: Validation prevents typos
event := &DomainEventImpl{
    EventType: "user.registered",
}

// Registry validates before publishing
if !s.registry.IsEventTypeRegistered(event.GetEventType()) {
    return fmt.Errorf("invalid event type: %s", event.GetEventType())
}

s.eventBus.Publish(ctx, event)
```

---

## Pattern Comparison

### Guarantees

| Pattern | Atomicity | Idempotency | Type Safety | Observability |
|---------|-----------|-------------|-------------|---------------|
| **Outbox** | ✅ Yes | ❌ No | ❌ No | ⚠️ Partial |
| **Inbox** | ❌ No | ✅ Yes | ❌ No | ⚠️ Partial |
| **Registry** | ❌ No | ❌ No | ✅ Yes | ✅ Yes |

**Recommendation**: Use all three patterns together for complete event safety.

### Performance Impact

| Pattern | Overhead | Throughput Impact | Latency Impact |
|---------|----------|-------------------|----------------|
| **Outbox** | Low | ~5% | +1-2ms (DB write) |
| **Inbox** | Low | ~5% | +1-2ms (DB check) |
| **Registry** | Negligible | <1% | <1ms (memory lookup) |

---

## Implementation Checklist

### Outbox Pattern Setup

- [ ] Create `messaging.event_outbox` table
- [ ] Implement OutboxStore
- [ ] Add outbox publisher worker
- [ ] Configure cleanup job
- [ ] Add monitoring metrics

### Inbox Pattern Setup

- [ ] Create `messaging.event_inbox` table
- [ ] Implement InboxStore
- [ ] Update all event handlers to use `ProcessIdempotent()`
- [ ] Configure cleanup job
- [ ] Add monitoring metrics

### Event Registry Setup

- [ ] Create EventRegistry singleton
- [ ] Register all event types at startup
- [ ] Add validation to Publish() method
- [ ] Expose discovery API endpoints
- [ ] Configure Grafana dashboards

---

## Testing Strategies

### Testing Outbox Pattern

```go
func TestOutboxPattern(t *testing.T) {
    // Test 1: Event saved in transaction
    tx := db.Begin()
    event := NewTestEvent()
    err := outboxStore.SaveEvent(ctx, tx, event)
    assert.NoError(t, err)
    tx.Commit()

    // Verify event in outbox
    events, _ := outboxStore.GetUnpublishedEvents(ctx, 10)
    assert.Len(t, events, 1)

    // Test 2: Transaction rollback doesn't save event
    tx = db.Begin()
    outboxStore.SaveEvent(ctx, tx, event)
    tx.Rollback()

    events, _ = outboxStore.GetUnpublishedEvents(ctx, 10)
    assert.Len(t, events, 1) // Still just the first event
}
```

### Testing Inbox Pattern

```go
func TestInboxPattern(t *testing.T) {
    // Test 1: First processing succeeds
    callCount := 0
    err := inboxStore.ProcessIdempotent(
        ctx, tenantID, msgID, "Handler", "event.type", payload,
        func(ctx context.Context) error {
            callCount++
            return nil
        },
    )
    assert.NoError(t, err)
    assert.Equal(t, 1, callCount)

    // Test 2: Duplicate processing skipped
    err = inboxStore.ProcessIdempotent(
        ctx, tenantID, msgID, "Handler", "event.type", payload,
        func(ctx context.Context) error {
            callCount++
            return nil
        },
    )
    assert.NoError(t, err)
    assert.Equal(t, 1, callCount) // Handler not called again
}
```

---

## Monitoring

### Key Metrics

```promql
# Outbox metrics
nats_events_outbox_messages_total{status="pending"}
nats_events_outbox_processing_duration_seconds
nats_events_outbox_messages_total{status="failed"}

# Inbox metrics
nats_events_inbox_messages_total{status="processed"}
nats_events_inbox_messages_total{status="duplicate"}
nats_events_inbox_processing_duration_seconds

# Registry metrics
nats_events_event_types_registered
nats_events_registry_operations_total{operation="lookup"}
```

### Health Checks

```bash
# Check outbox backlog
curl http://localhost:8080/api/v1/events/outbox/stats

# Check inbox processing
curl http://localhost:8080/api/v1/events/inbox/stats

# Check registry health
curl http://localhost:8080/api/v1/events/catalog/health
```

---

## See Also

- [Event Catalog](../event-catalog.md) - Complete event reference
- [Module Guides](../modules/README.md) - Module-specific documentation
- [NATS Architecture](../../architecture/nats-event-driven-architecture.md) - System architecture
- [Enhancement Plan](../../implementation/refactoring/nats-events/07-event-enhancement-plan.md) - Implementation details

---

**Last Updated**: 2025-11-08
**Version**: 1.0
