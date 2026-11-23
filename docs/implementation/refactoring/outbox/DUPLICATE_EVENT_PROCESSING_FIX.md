# Duplicate Event Processing Fix - Root Cause Analysis & Solutions

**Date**: 2025-11-26
**Status**: ✅ VERIFIED - Fix Confirmed Working
**Issue**: Team invitations sending 19-32 emails instead of expected 3

## Executive Summary

Investigation into duplicate email sending for team invitations revealed **multiple root causes** in the outbox/inbox pattern implementation. After applying code fixes, duplicates persisted due to an **operational issue**: multiple stale API server processes running simultaneously.

### Final Root Cause: Multiple Stale API Processes

The primary cause of persistent duplicates was **15+ stale API server processes** running from previous development sessions. Each process ran its own:
- **Outbox processor** polling the database every 5 seconds
- **NATS consumer** subscribing to `user.invitation.created` events

This caused the same events to be processed multiple times by different processes, each generating unique EventIDs in the inbox.

## Verification Results

| Metric | Before Fix | After Fix |
|--------|------------|-----------|
| Emails sent | 19-32 | **3** ✅ |
| Outbox events | 3 | **3** ✅ |
| Inbox events | 19 | **3** ✅ |
| Team invitations | 3 | **3** ✅ |
| NATS consumers | Multiple | **1** ✅ |

## Problem Statement

When creating 3 team invitations through the Staff Management UI:
- **Expected**: 3 invitation emails
- **Actual**: 19-32 emails received

The inbox pattern was receiving duplicate events with different EventIDs, bypassing idempotency checks.

## Root Cause Analysis

### Primary Cause: Multiple Stale API Processes

**Discovery**: Running `ps aux | grep api` revealed 15+ API server processes from various dates (15Nov25, Sun, etc.), all still running and processing events.

**Impact Analysis**:
```
Event Flow with Multiple Processes:
┌─────────────────────────────────────────────────────────────────────┐
│                        Single Outbox Event                          │
│                     (ID: abc-123, invitation 1)                     │
└─────────────────────────────────────────────────────────────────────┘
                                    │
                    ┌───────────────┼───────────────┐
                    ▼               ▼               ▼
            ┌───────────────┐ ┌───────────────┐ ┌───────────────┐
            │  Process A    │ │  Process B    │ │  Process C    │
            │ (Nov 15)      │ │ (Nov 20)      │ │ (Nov 26)      │
            ├───────────────┤ ├───────────────┤ ├───────────────┤
            │ Outbox Proc   │ │ Outbox Proc   │ │ Outbox Proc   │
            │ NATS Consumer │ │ NATS Consumer │ │ NATS Consumer │
            └───────┬───────┘ └───────┬───────┘ └───────┬───────┘
                    │               │               │
                    ▼               ▼               ▼
            ┌───────────────┐ ┌───────────────┐ ┌───────────────┐
            │ Publish with  │ │ Publish with  │ │ Publish with  │
            │ EventID: X    │ │ EventID: Y    │ │ EventID: Z    │
            └───────┬───────┘ └───────┬───────┘ └───────┬───────┘
                    │               │               │
                    ▼               ▼               ▼
            ┌─────────────────────────────────────────────────────┐
            │              NATS JetStream                          │
            │  (Delivers to ALL consumers for each publish)        │
            └─────────────────────────────────────────────────────┘
                    │               │               │
                    ▼               ▼               ▼
            ┌───────────────┐ ┌───────────────┐ ┌───────────────┐
            │ Inbox: X      │ │ Inbox: Y      │ │ Inbox: Z      │
            │ → Email 1     │ │ → Email 2     │ │ → Email 3     │
            └───────────────┘ └───────────────┘ └───────────────┘

Result: 3 invitations × N processes = 3N emails
```

**Evidence from Database Analysis**:
- Inbox had 19 records with 19 unique `message_id` values
- Outbox had only 3 records (correct)
- Only 3 inbox `message_id` values matched outbox IDs
- 16 extra `message_id` values came from other API processes publishing with different EventIDs

### Secondary Causes (Fixed in Code)

#### 1. Dual Publishing to NATS (2x Multiplier)

**Location**: `internal/shared/infrastructure/events/nats_event_bus.go:138-146`

**Issue**: The `Publish` method was publishing each event TWICE:
```go
// First: Publish to JetStream
_, err = js.PublishMsg(ctx, msg)

// Second: ALSO publish to core NATS (causing duplicates!)
if err := bus.conn.Publish(subject, data); err != nil {
    // ...
}
```

**Fix**: Removed the secondary Core NATS publish.

#### 2. Non-functional LISTEN/NOTIFY Configuration

**Location**: `internal/shared/infrastructure/messaging/outbox/processor.go`

**Issue**: `UseListenNotify` was enabled but no PostgreSQL triggers existed to send NOTIFY signals. The listener fell back to polling at `FallbackPollInterval`, creating TWO polling loops (listener + processor).

**Fix**: Set `UseListenNotify: false` to use only the primary polling processor.

#### 3. CHECK-THEN-PROCESS Inbox Pattern (Race Condition)

**Location**: `internal/shared/infrastructure/messaging/inbox/store.go`

**Issue**: The original pattern checked for existing records before processing, allowing concurrent processors to both pass the check and send emails.

**Fix**: INSERT-FIRST pattern - claim ownership by inserting first, then process.

## Solutions Applied

### Operational Fix: Kill Stale Processes

```bash
# 1. Kill ALL API processes
pkill -9 -f "go run.*api"
pkill -9 -f "/exe/api"
pkill -9 -f "go-build.*api"
pkill -9 -f "bin/api"

# 2. Verify no processes remain
ps aux | grep -E "(api|go run)" | grep -v grep | wc -l
# Expected: 0

# 3. Delete all NATS consumers (prevents stale consumer reuse)
nats -s nats://localhost:4222 consumer rm user-events --all

# 4. Clean database
podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db -c "
  DELETE FROM messaging.event_inbox WHERE event_type = 'user.invitation.created';
  DELETE FROM messaging.event_outbox WHERE event_type = 'user.invitation.created';
  DELETE FROM user_management.team_invitations;
"

# 5. Clear MailHog
curl -X DELETE http://localhost:8025/api/v1/messages

# 6. Start SINGLE fresh API server
make run-local
```

### Code Fix 1: Remove Dual Publishing ✅

**File**: `internal/shared/infrastructure/events/nats_event_bus.go`

```go
// BEFORE (removed):
// ALSO publish to core NATS for real-time subscribers
if err := bus.conn.Publish(subject, data); err != nil {
    bus.logger.Warn(fmt.Sprintf("Failed to publish to core NATS: %v", err))
}

// AFTER:
// NOTE: Removed dual publishing to core NATS
// JetStream consumers will receive events through the stream
// Dual publishing was causing duplicate event delivery
```

### Code Fix 2: Disable LISTEN/NOTIFY ✅

**File**: `internal/shared/infrastructure/messaging/outbox/processor.go`

```go
func DefaultProcessorConfig() ProcessorConfig {
    return ProcessorConfig{
        PollInterval:         5 * time.Second,
        UseListenNotify:      false,  // Disabled - causes duplicates without proper triggers
        FallbackPollInterval: 30 * time.Second,
        // ...
    }
}
```

### Code Fix 3: INSERT-FIRST Inbox Pattern ✅

**File**: `internal/shared/infrastructure/messaging/inbox/store.go`

```go
func (s *InboxStore) ProcessIdempotent(...) error {
    // INSERT-FIRST PATTERN: Try to claim this event by inserting first
    inboxEvent := &InboxEvent{...}

    // Try to insert first to claim ownership
    if err := s.db.WithContext(ctx).Create(inboxEvent).Error; err != nil {
        if isDuplicateKeyError(err) {
            // Event already claimed by another processor, skip silently
            return nil
        }
        return fmt.Errorf("failed to claim event: %w", err)
    }

    // We successfully claimed the event, now execute the handler
    if err := handler(ctx); err != nil {
        // Delete the inbox record to allow retry
        s.db.WithContext(ctx).Delete(inboxEvent)
        return fmt.Errorf("handler execution failed: %w", err)
    }

    return nil
}
```

## LISTEN/NOTIFY: Trade-offs and Alternatives

### Why LISTEN/NOTIFY Was Disabled

The original intent of LISTEN/NOTIFY was to **eliminate continuous polling** and achieve sub-100ms event processing latency. However, it was disabled because:

1. **Missing PostgreSQL Triggers**: No triggers existed to send NOTIFY signals on outbox inserts
2. **Dual Polling Loop**: Without triggers, the listener fell back to `FallbackPollInterval` polling, creating two independent polling loops
3. **Race Conditions**: Both listener and processor could fetch the same events before row-level locking took effect

### Impact of Disabling LISTEN/NOTIFY

| Aspect | With LISTEN/NOTIFY | With Polling Only |
|--------|-------------------|-------------------|
| **Latency** | <100ms (push-based) | 0-5 seconds (poll interval) |
| **Database Load** | Minimal (event-driven) | Constant queries every 5s |
| **Complexity** | Requires triggers + listener | Simple polling loop |
| **Reliability** | Connection-dependent | Robust to disconnections |
| **Scalability** | Single listener per DB | Multiple pollers possible |

**Current Configuration** (Polling at 5-second intervals):
- Average latency: 2.5 seconds
- Database queries: ~12/minute per processor
- No connection management complexity

### Alternatives to Continuous Polling

#### Option 1: Implement PostgreSQL LISTEN/NOTIFY Properly (Recommended for Low Latency)

**Migration Script**:
```sql
-- Migration: Add outbox notification trigger
-- File: 20251127000001_add_outbox_notify_trigger.sql

-- Create notification function
CREATE OR REPLACE FUNCTION messaging.notify_outbox_insert()
RETURNS TRIGGER AS $$
BEGIN
    -- Notify with event type for selective listening
    PERFORM pg_notify('outbox_events', json_build_object(
        'id', NEW.id,
        'event_type', NEW.event_type,
        'tenant_id', NEW.tenant_id
    )::text);
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger on outbox table
DROP TRIGGER IF EXISTS outbox_notify_trigger ON messaging.event_outbox;
CREATE TRIGGER outbox_notify_trigger
    AFTER INSERT ON messaging.event_outbox
    FOR EACH ROW
    EXECUTE FUNCTION messaging.notify_outbox_insert();

-- Add index for efficient polling (backup mechanism)
CREATE INDEX IF NOT EXISTS idx_outbox_unpublished_created
    ON messaging.event_outbox (created_at)
    WHERE published_at IS NULL;
```

**Processor Changes**:
```go
func ProductionProcessorConfig() ProcessorConfig {
    return ProcessorConfig{
        PollInterval:         5 * time.Second,   // Primary for single-process mode
        UseListenNotify:      true,              // Enable after trigger is created
        FallbackPollInterval: 30 * time.Second,  // Safety net only
        BatchSize:            100,
        MaxRetries:           5,
        RetryDelay:           10 * time.Second,
        CleanupEnabled:       true,
        CleanupInterval:      6 * time.Hour,
        CleanupRetention:     30 * 24 * time.Hour,
    }
}
```

**Benefits**:
- Sub-100ms event processing latency
- Minimal database load (no continuous queries)
- Immediate response to new events

**Considerations**:
- Requires dedicated listener connection
- Must handle connection drops gracefully
- Only one listener should process events (use processor lock or leader election)

#### Option 2: Adaptive Polling with Exponential Backoff

**Concept**: Start with fast polling when events are detected, slow down when idle.

```go
type AdaptiveProcessorConfig struct {
    MinPollInterval   time.Duration // 100ms when active
    MaxPollInterval   time.Duration // 30s when idle
    BackoffMultiplier float64       // 2.0
    ActiveThreshold   int           // Events processed to reset to min
}

func (p *OutboxProcessor) adaptiveProcessLoop(ctx context.Context) {
    currentInterval := p.config.MinPollInterval

    for {
        select {
        case <-ctx.Done():
            return
        default:
            processed, _, _ := p.processBatch(ctx)

            if processed > 0 {
                // Events found - reset to fast polling
                currentInterval = p.config.MinPollInterval
            } else {
                // No events - exponentially back off
                currentInterval = time.Duration(
                    float64(currentInterval) * p.config.BackoffMultiplier,
                )
                if currentInterval > p.config.MaxPollInterval {
                    currentInterval = p.config.MaxPollInterval
                }
            }

            time.Sleep(currentInterval)
        }
    }
}
```

**Benefits**:
- No database changes required
- Low latency when events are frequent
- Reduced database load during idle periods

**Considerations**:
- More complex than fixed-interval polling
- Latency varies based on activity patterns

#### Option 3: Hybrid Approach with Change Data Capture (CDC)

**Concept**: Use Debezium or similar CDC tool to stream outbox changes to a message queue.

```
┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐
│   PostgreSQL    │────▶│    Debezium     │────▶│   NATS/Kafka    │
│  (event_outbox) │ WAL │ (CDC Connector) │     │    (Stream)     │
└─────────────────┘     └─────────────────┘     └─────────────────┘
                                                        │
                                                        ▼
                                                ┌─────────────────┐
                                                │ Outbox Consumer │
                                                │ (No Polling!)   │
                                                └─────────────────┘
```

**Benefits**:
- Zero polling overhead
- Guaranteed event ordering via WAL
- Scales independently of application

**Considerations**:
- Additional infrastructure (Debezium, Kafka Connect)
- Operational complexity
- Overkill for single-instance deployments

#### Option 4: Application-Level Notification via Redis Pub/Sub

**Concept**: After inserting into outbox, publish to Redis. Processor subscribes to Redis channel.

```go
// In outbox SaveEvent:
func (s *OutboxStore) SaveEvent(ctx context.Context, tx *gorm.DB, event domain.DomainEvent) error {
    // ... save to database ...

    // Notify via Redis
    s.redis.Publish(ctx, "outbox:new_event", event.GetEventType())
    return nil
}

// In processor:
func (p *OutboxProcessor) listenForEvents(ctx context.Context) {
    pubsub := p.redis.Subscribe(ctx, "outbox:new_event")
    for msg := range pubsub.Channel() {
        // Wake up and process immediately
        p.processBatch(ctx)
    }
}
```

**Benefits**:
- No PostgreSQL trigger changes
- Fast notification (sub-10ms)
- Works with existing Redis infrastructure

**Considerations**:
- Redis becomes a critical dependency
- Must handle Redis disconnections
- Notifications can be lost (use polling as fallback)

### Recommended Approach

For MAAGI's current architecture, the **recommended path** is:

1. **Short-term** (Current): Keep polling at 5-second intervals
   - Simple, reliable, sufficient for most use cases
   - Average latency of 2.5 seconds is acceptable for email invitations

2. **Medium-term**: Implement PostgreSQL LISTEN/NOTIFY with proper triggers
   - Add migration for trigger
   - Update processor config to enable LISTEN/NOTIFY
   - Keep polling as fallback mechanism

3. **Long-term**: Evaluate CDC if event volume grows significantly
   - Consider when processing >10,000 events/hour
   - Useful for multi-region deployments

## Complete List of Identified Duplication Sources

| # | Source | Impact | Fix Applied | Status |
|---|--------|--------|-------------|--------|
| 1 | Multiple stale API processes | Nx | Kill all processes | ✅ Operational |
| 2 | Dual publishing (JetStream + Core NATS) | 2x | Removed Core NATS | ✅ Code |
| 3 | LISTEN/NOTIFY without triggers | 2x polling | Disabled LISTEN/NOTIFY | ✅ Code |
| 4 | CHECK-THEN-PROCESS inbox pattern | Race | INSERT-FIRST pattern | ✅ Code |
| 5 | Multiple NATS consumers | Nx | Single process | ✅ Operational |
| 6 | Listener + Processor race | 2x | Only processor runs | ✅ Code |

## Files Modified

| File | Change |
|------|--------|
| `internal/shared/infrastructure/events/nats_event_bus.go` | Removed dual Core NATS publish |
| `internal/shared/infrastructure/messaging/outbox/processor.go` | Set `UseListenNotify: false` |
| `internal/shared/infrastructure/messaging/inbox/store.go` | INSERT-FIRST pattern |

## Prevention Recommendations

### Development Environment

1. **Process Management Script**: Add to Makefile
   ```makefile
   .PHONY: kill-api
   kill-api:
   	@echo "Killing all API processes..."
   	@pkill -9 -f "bin/api" 2>/dev/null || true
   	@pkill -9 -f "go run.*api" 2>/dev/null || true
   	@echo "Waiting for cleanup..."
   	@sleep 2
   	@echo "Remaining processes:"
   	@ps aux | grep -E "api" | grep -v grep || echo "None"

   .PHONY: run-local
   run-local: kill-api  # Add dependency to kill before starting
   	@echo "Starting fresh API server..."
   	# ... existing run-local commands ...
   ```

2. **Startup Check**: Add process detection on startup
   ```go
   func checkForExistingProcesses() error {
       // Check if another API is already listening on port 8080
       conn, err := net.DialTimeout("tcp", "localhost:8080", time.Second)
       if err == nil {
           conn.Close()
           return fmt.Errorf("another API server is already running on port 8080")
       }
       return nil
   }
   ```

### Production Environment

1. **Single Instance Enforcement**: Use process managers (systemd, supervisord)
2. **Leader Election**: For multi-instance, implement leader election for outbox processor
3. **Consumer Naming**: Use deterministic NATS consumer names with instance ID
4. **Monitoring**: Alert on multiple consumers for same event type

## Monitoring

### Key Metrics to Watch

1. **Outbox unpublished count**: Should stay near 0
2. **Inbox duplicate key errors**: Should be rare, not the norm
3. **Email send count vs invitation count**: Should be 1:1
4. **NATS consumer count per event type**: Should be 1 in single-instance

### Alerting Thresholds

- Outbox unpublished > 100 for > 5 minutes: Alert
- Inbox duplicates > 10% of total: Investigate
- Email/invitation ratio > 1.5: Critical
- Multiple consumers for same event type: Warning

## Related Documentation

- [Outbox Pattern Implementation Plan](./IMPLEMENTATION_PLAN.md)
- [Progress Update - Context-Based Transactions](./PROGRESS_UPDATE.md)
- [Architecture Analysis](../../../architecture/OUTBOX_TRANSACTIONAL_CONSISTENCY.md)

---

*Document created: 2025-11-26*
*Last updated: 2025-11-26*
*Authors: Claude Code Assistant*
*Status: ✅ VERIFIED - Fix Confirmed Working*
