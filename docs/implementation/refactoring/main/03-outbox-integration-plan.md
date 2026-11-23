# Outbox Pattern Integration Plan

## Executive Summary

This document provides a comprehensive plan for integrating the **Transactional Outbox Pattern** into MAAGI's event-driven architecture. The infrastructure for outbox/inbox processing is complete, but integration with domain services is deferred as technical debt.

**Status**: Infrastructure Complete | Integration Pending
**Priority**: Medium (not blocking Phase 3 refactoring)
**Estimated Effort**: 3-5 days for full integration
**Risk Level**: Medium (requires careful testing, potential for event delivery issues)

---

## Table of Contents

1. [Current State](#current-state)
2. [Architecture Overview](#architecture-overview)
3. [Scope of Changes](#scope-of-changes)
4. [Implementation Approach](#implementation-approach)
5. [Step-by-Step Integration Guide](#step-by-step-integration-guide)
6. [Testing Strategy](#testing-strategy)
7. [Rollout Plan](#rollout-plan)
8. [Risk Mitigation](#risk-mitigation)
9. [Prerequisites](#prerequisites)
10. [References](#references)

---

## Current State

### What's Complete ✅

#### 1. Database Tables
- **`messaging.event_outbox`**: Stores unpublished events with retry tracking
- **`messaging.event_inbox`**: Tracks processed events for idempotency
- Schema created via migrations: `20250828120000_infrastructure.sql`

#### 2. Outbox Infrastructure (`internal/shared/infrastructure/messaging/outbox/`)
- **`store.go`** (242 lines): Complete outbox store implementation
  - `SaveEvent()`: Transactional event persistence
  - `GetUnpublishedEvents()`: Batch event retrieval
  - `MarkAsPublished()`: Publishing confirmation
  - `RecordPublishingError()`: Retry tracking
  - `CleanupPublishedEvents()`: Maintenance operations
  - Metrics: `CountUnpublished()`, `CountFailed()`

- **`processor.go`** (260 lines): Event publishing worker
  - Polling-based processor with configurable intervals
  - Batch processing (default: 100 events/batch)
  - Automatic retries (default: 3 attempts)
  - Cleanup scheduling (default: 7-day retention)
  - Graceful shutdown support
  - Metrics tracking: `GetMetrics()`

#### 3. Inbox Infrastructure (`internal/shared/infrastructure/messaging/inbox/`)
- **`store.go`** (239 lines): Idempotency management
  - `IsProcessed()`: Duplicate detection
  - `MarkAsProcessed()`: Event tracking
  - `ProcessIdempotent()`: Transactional handler execution
  - Cleanup: `CleanupProcessedEvents()`
  - Metrics: `CountProcessed()`, `CountProcessedByHandler()`

### What's Missing ❌

#### 1. Service Integration
**22 services** currently use direct `eventBus.Publish()` instead of transactional outbox:

**Owner Module** (7 files):
- `owner/infrastructure/events/financial_event_handler.go`
- `owner/infrastructure/events/payment_event_handler.go`
- `owner/application/services/owner_statement_service.go`
- `owner/application/services/owner_portal_service.go`
- `owner/application/services/financial_integration_service.go`
- `owner/application/services/payment_batch_service.go`
- `owner/application/services/commission_service.go`

**Financial Module** (5 files):
- `financial/application/services/invoice_service.go`
- `financial/application/services/commission_service.go`
- `financial/application/services/workflow_service.go`
- `financial/application/services/payment_service.go`
- `financial/application/services/transaction_service.go`

**Tenant Module** (4 files):
- `tenant/application/services/tenant_service.go`
- `tenant/application/services/onboarding_service.go`
- `tenant/application/services/self_registration_service.go`
- `tenant/infrastructure/events/tenant_event_publisher.go`

**User Module** (2 files):
- `user/application/services/user_provisioning_service.go`
- `user/application/services/user_service.go`

**Rental Module** (2 files):
- `rental/infrastructure/events/event_publisher.go`
- `rental/infrastructure/events/owner_event_publisher.go`

**Auth Module** (1 file):
- `auth/application/services/registration_service.go`

**Tax Module** (1 file):
- `tax/application/services/consolidated_tax_service.go`

#### 2. Outbox Processor Startup
The outbox processor is not started in `main.go` or module initialization.

#### 3. Event Handler Idempotency
Event handlers don't use inbox store for duplicate detection.

#### 4. Monitoring & Alerting
No metrics collection for outbox/inbox operations.

---

## Architecture Overview

### The Transactional Outbox Pattern

#### Problem
When publishing events, we need **atomicity** between database changes and event delivery:
- ❌ **Current**: Service updates DB → publishes event (2 operations, not atomic)
- ✅ **Outbox**: Service updates DB + saves event in same transaction → processor publishes event

#### Solution Flow

```
┌─────────────────────────────────────────────────────────────┐
│ 1. Application Service (e.g., PaymentService)               │
│    ┌─────────────────────────────────────────────────┐      │
│    │ Begin Transaction                               │      │
│    │   - Update payment status in DB                 │      │
│    │   - Save "PaymentProcessed" event to outbox     │      │
│    │ Commit Transaction (atomic!)                    │      │
│    └─────────────────────────────────────────────────┘      │
└─────────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────┐
│ 2. Outbox Processor (background worker)                     │
│    ┌─────────────────────────────────────────────────┐      │
│    │ Poll every 1 second                             │      │
│    │   - Fetch unpublished events (batch of 100)     │      │
│    │   - Publish each event to NATS                  │      │
│    │   - Mark as published                           │      │
│    │   - Handle retries on failure                   │      │
│    └─────────────────────────────────────────────────┘      │
└─────────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────┐
│ 3. Event Handler (e.g., NotificationHandler)                │
│    ┌─────────────────────────────────────────────────┐      │
│    │ Receive event from NATS                         │      │
│    │   - Check inbox: already processed?             │      │
│    │   - If no: Execute handler + mark in inbox      │      │
│    │   - If yes: Skip (idempotent)                   │      │
│    └─────────────────────────────────────────────────┘      │
└─────────────────────────────────────────────────────────────┘
```

#### Benefits
1. **At-least-once delivery**: Events guaranteed to be published (retries on failure)
2. **Exactly-once processing**: Inbox prevents duplicate handler execution
3. **Data consistency**: DB changes and events committed together
4. **Resilience**: Survives NATS downtime, application crashes
5. **Auditability**: Complete event history in database

---

## Scope of Changes

### By Module

| Module | Services | Event Types | Complexity |
|--------|----------|-------------|------------|
| Owner | 7 | OwnerStatementGenerated, PaymentProcessed, CommissionCalculated | High |
| Financial | 5 | InvoiceCreated, PaymentReceived, CommissionApproved | High |
| Tenant | 4 | TenantCreated, TenantActivated, OnboardingCompleted | Medium |
| User | 2 | UserCreated, UserProvisioned | Medium |
| Rental | 2 | RentalCreated, OwnerNotified | Low |
| Auth | 1 | UserRegistered | Low |
| Tax | 1 | TaxReportGenerated | Low |

**Total**: 22 service files requiring modification

### Change Categories

1. **Service Constructor Changes**: Add `outboxStore` dependency
2. **Event Publishing Logic**: Replace `eventBus.Publish()` with `outboxStore.SaveEvent()`
3. **Transaction Management**: Ensure all event publishes happen within transactions
4. **Event Handler Updates**: Wrap handlers with inbox idempotency checks
5. **Startup Integration**: Initialize and start outbox processor

---

## Implementation Approach

### Pattern 1: Service Constructor Update

**Before**:
```go
type PaymentService struct {
    paymentRepo *repositories.PaymentRepository
    eventBus    *events.EventBus
    logger      domain.Logger
}

func NewPaymentService(
    paymentRepo *repositories.PaymentRepository,
    eventBus *events.EventBus,
    logger domain.Logger,
) *PaymentService {
    return &PaymentService{
        paymentRepo: paymentRepo,
        eventBus:    eventBus,
        logger:      logger,
    }
}
```

**After**:
```go
type PaymentService struct {
    paymentRepo *repositories.PaymentRepository
    eventBus    *events.EventBus    // Keep for backward compatibility
    outboxStore *outbox.OutboxStore // NEW: For transactional events
    logger      domain.Logger
}

func NewPaymentService(
    paymentRepo *repositories.PaymentRepository,
    eventBus *events.EventBus,
    outboxStore *outbox.OutboxStore, // NEW parameter
    logger domain.Logger,
) *PaymentService {
    return &PaymentService{
        paymentRepo: paymentRepo,
        eventBus:    eventBus,
        outboxStore: outboxStore,
        logger:      logger,
    }
}
```

### Pattern 2: Event Publishing Update

**Before** (non-transactional):
```go
func (s *PaymentService) ProcessPayment(ctx context.Context, paymentID domain.ID) error {
    // Update payment in database
    if err := s.paymentRepo.UpdateStatus(ctx, paymentID, "processed"); err != nil {
        return err
    }

    // Publish event (NOT in same transaction - can fail independently!)
    event := NewPaymentProcessedEvent(paymentID)
    if err := s.eventBus.Publish(ctx, event.EventType(), event); err != nil {
        s.logger.Error(fmt.Sprintf("Failed to publish event: %v", err))
        // Payment updated but event not published - INCONSISTENCY!
    }

    return nil
}
```

**After** (transactional with outbox):
```go
func (s *PaymentService) ProcessPayment(ctx context.Context, paymentID domain.ID) error {
    // Start transaction
    return s.paymentRepo.WithinTransaction(ctx, func(tx *gorm.DB) error {
        // Update payment in database
        if err := s.paymentRepo.UpdateStatusTx(ctx, tx, paymentID, "processed"); err != nil {
            return err
        }

        // Save event to outbox IN SAME TRANSACTION
        event := NewPaymentProcessedEvent(paymentID)
        if err := s.outboxStore.SaveEvent(ctx, tx, event); err != nil {
            return fmt.Errorf("failed to save event to outbox: %w", err)
        }

        // Both succeed or both fail - ATOMIC!
        return nil
    })
}
```

### Pattern 3: Event Handler with Idempotency

**Before**:
```go
func (h *NotificationHandler) HandlePaymentProcessed(ctx context.Context, event PaymentProcessedEvent) error {
    // Send notification
    return h.emailService.SendPaymentConfirmation(ctx, event.PaymentID)
    // Can be executed multiple times if NATS redelivers!
}
```

**After** (idempotent with inbox):
```go
func (h *NotificationHandler) HandlePaymentProcessed(ctx context.Context, event PaymentProcessedEvent) error {
    messageID := event.EventID().String()
    handlerName := "NotificationHandler.HandlePaymentProcessed"

    // Use inbox for idempotency
    return h.inboxStore.ProcessIdempotent(
        ctx,
        event.TenantID().String(),
        messageID,
        handlerName,
        event.EventType(),
        event.Payload(),
        func(ctx context.Context) error {
            // This will only execute once, even if event is redelivered
            return h.emailService.SendPaymentConfirmation(ctx, event.PaymentID)
        },
    )
}
```

---

## Step-by-Step Integration Guide

### Phase 1: Infrastructure Setup (1 day)

#### Step 1.1: Create Outbox Store in Application Bootstrap

**File**: `cmd/api/bootstrap/application.go`

```go
type Application struct {
    // ... existing fields ...
    OutboxStore *outbox.OutboxStore // NEW
    InboxStore  *inbox.InboxStore   // NEW
}

func (app *Application) InitializeMessaging() error {
    // ... existing event bus initialization ...

    // Create outbox and inbox stores
    app.OutboxStore = outbox.NewOutboxStore(app.DB)
    app.InboxStore = inbox.NewInboxStore(app.DB)

    app.Logger.Info("Outbox and inbox stores initialized")
    return nil
}
```

#### Step 1.2: Start Outbox Processor in main.go

**File**: `cmd/api/main.go`

Add after event system initialization:

```go
// Start outbox processor
outboxConfig := outbox.DefaultProcessorConfig()
outboxConfig.PollInterval = 1 * time.Second
outboxConfig.BatchSize = 100
outboxConfig.MaxRetries = 3

outboxProcessor := outbox.NewOutboxProcessor(
    app.OutboxStore,
    app.GetEventBus(),
    outboxConfig,
    domainLogger,
)

outboxProcessor.Start(ctx)

// Ensure graceful shutdown
defer func() {
    shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    if err := outboxProcessor.Stop(shutdownCtx); err != nil {
        log.Printf("Error stopping outbox processor: %v", err)
    }
}()
```

#### Step 1.3: Add Metrics Endpoint

**File**: `cmd/api/main.go` or health check handler

```go
// Add outbox metrics to health endpoint
func (h *HealthHandler) GetOutboxMetrics(c *gin.Context) {
    ctx := c.Request.Context()

    metrics, err := h.outboxProcessor.GetMetrics(ctx)
    if err != nil {
        c.JSON(500, gin.H{"error": err.Error()})
        return
    }

    c.JSON(200, gin.H{
        "unpublished_count": metrics.UnpublishedCount,
        "failed_count":      metrics.FailedCount,
    })
}
```

### Phase 2: Module-by-Module Integration (2-3 days)

#### Recommended Order (by risk/complexity):

1. **User Module** (lowest risk, 2 services)
2. **Auth Module** (1 service, simple)
3. **Rental Module** (2 services, medium complexity)
4. **Tenant Module** (4 services, medium risk)
5. **Tax Module** (1 service, low usage)
6. **Financial Module** (5 services, HIGH RISK - critical for payments)
7. **Owner Module** (7 services, HIGH RISK - complex integrations)

#### Per-Module Checklist:

- [ ] Update service constructors to accept `outboxStore`
- [ ] Update module bootstrap to pass `outboxStore` when creating services
- [ ] Replace `eventBus.Publish()` with `outboxStore.SaveEvent()`
- [ ] Ensure all event publishes happen within transactions
- [ ] Update event handlers to use inbox idempotency
- [ ] Add integration tests for transactional behavior
- [ ] Test rollback scenarios (event should not be published if transaction fails)

#### Example: User Module Integration

**File**: `cmd/api/bootstrap/modules/user.go`

```go
func (m *UserModule) InitializeCrossModuleServices(
    app *bootstrap.Application,
    authUserRepo *authRepos.UserRepository,
    authRoleRepo *authRepos.RoleRepository,
    activationCodeRepo *authRepos.ActivationCodeRepository,
    emailService notificationInterfaces.EmailService,
    teamInvitationEmailService *userEmail.TeamInvitationEmailService,
    baseURL string,
) error {
    // ... existing code ...

    // Create user provisioning service with outbox store
    m.userProvisioningService = userServices.NewUserProvisioningService(
        authUserRepo,
        authRoleRepo,
        activationCodeRepo,
        emailService,
        app.GetEventBus(),
        app.OutboxStore, // NEW: Pass outbox store
        app.Logger,
        m.roleTemplateService,
        m.onboardingProgressService,
    )

    // ... rest of initialization ...
}
```

**File**: `internal/modules/user/application/services/user_provisioning_service.go`

```go
type UserProvisioningService struct {
    // ... existing fields ...
    outboxStore *outbox.OutboxStore // NEW
}

func NewUserProvisioningService(
    userRepo *authRepos.UserRepository,
    roleRepo *authRepos.RoleRepository,
    activationCodeRepo *authRepos.ActivationCodeRepository,
    emailService notificationInterfaces.EmailService,
    eventBus *events.EventBus,
    outboxStore *outbox.OutboxStore, // NEW parameter
    logger domain.Logger,
    roleTemplateService *RoleTemplateService,
    onboardingProgressService *OnboardingProgressService,
) *UserProvisioningService {
    return &UserProvisioningService{
        // ... existing fields ...
        outboxStore: outboxStore,
    }
}

// Update methods to use transactional outbox
func (s *UserProvisioningService) ProvisionNewUser(ctx context.Context, req ProvisionRequest) error {
    return s.userRepo.WithinTransaction(ctx, func(tx *gorm.DB) error {
        // Create user in DB
        user, err := s.createUser(ctx, tx, req)
        if err != nil {
            return err
        }

        // Save event to outbox (in same transaction)
        event := NewUserProvisionedEvent(user)
        if err := s.outboxStore.SaveEvent(ctx, tx, event); err != nil {
            return fmt.Errorf("failed to save event: %w", err)
        }

        return nil
    })
}
```

### Phase 3: Testing & Validation (1 day)

#### Integration Tests

**File**: `internal/modules/user/application/services/user_provisioning_service_test.go`

```go
func TestUserProvisioningService_OutboxIntegration(t *testing.T) {
    // Setup test database with outbox table
    db := setupTestDB(t)
    outboxStore := outbox.NewOutboxStore(db)

    service := NewUserProvisioningService(
        userRepo,
        roleRepo,
        activationCodeRepo,
        emailService,
        eventBus,
        outboxStore, // Pass real outbox store
        logger,
        roleTemplateService,
        onboardingProgressService,
    )

    // Test: User creation should save event to outbox
    t.Run("saves event to outbox on success", func(t *testing.T) {
        err := service.ProvisionNewUser(ctx, validRequest)
        require.NoError(t, err)

        // Verify event in outbox
        events, err := outboxStore.GetUnpublishedEvents(ctx, 10)
        require.NoError(t, err)
        require.Len(t, events, 1)
        require.Equal(t, "UserProvisioned", events[0].EventType)
    })

    // Test: Transaction rollback should not save event
    t.Run("does not save event on transaction rollback", func(t *testing.T) {
        // Force a failure after user creation but before commit
        err := service.ProvisionNewUser(ctx, invalidRequest)
        require.Error(t, err)

        // Verify NO event in outbox
        events, err := outboxStore.GetUnpublishedEvents(ctx, 10)
        require.NoError(t, err)
        require.Len(t, events, 0) // No events should be saved
    })
}
```

#### End-to-End Tests

**File**: `test/integration/outbox_e2e_test.go`

```go
func TestOutboxPattern_E2E(t *testing.T) {
    // Start application with outbox processor
    app := startTestApplication(t)
    defer app.Shutdown()

    t.Run("payment processing publishes event via outbox", func(t *testing.T) {
        // 1. Process payment (should save to outbox)
        paymentID := createTestPayment(t, app)
        err := app.PaymentService.ProcessPayment(ctx, paymentID)
        require.NoError(t, err)

        // 2. Verify event in outbox (unpublished)
        events, err := app.OutboxStore.GetUnpublishedEvents(ctx, 10)
        require.NoError(t, err)
        require.Len(t, events, 1)
        require.Equal(t, "PaymentProcessed", events[0].EventType)

        // 3. Wait for outbox processor to publish
        time.Sleep(2 * time.Second) // Wait for poll interval

        // 4. Verify event published (marked in outbox)
        events, err = app.OutboxStore.GetUnpublishedEvents(ctx, 10)
        require.NoError(t, err)
        require.Len(t, events, 0) // Should be marked as published

        // 5. Verify event handler executed
        // (Check notification sent, inbox record exists, etc.)
    })
}
```

#### Manual Testing

1. **Verify Outbox Processor Running**:
```bash
# Check logs for outbox processor startup
make run-local | grep "Outbox processor"
# Expected: "Outbox processor started (poll interval: 1s, batch size: 100)"
```

2. **Verify Event Flow**:
```bash
# 1. Create a payment via API
curl -X POST http://localhost:8080/api/v1/payments \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"amount": 100, "property_id": "..."}'

# 2. Check outbox table
psql -h localhost -U maagi_user -d maagi_db -c \
  "SELECT id, event_type, published_at FROM messaging.event_outbox ORDER BY created_at DESC LIMIT 5;"

# 3. Wait for processor (1-2 seconds)

# 4. Verify event published
psql -h localhost -U maagi_user -d maagi_db -c \
  "SELECT id, event_type, published_at FROM messaging.event_outbox WHERE published_at IS NOT NULL ORDER BY published_at DESC LIMIT 5;"
```

3. **Test Idempotency**:
```bash
# Check inbox for processed events
psql -h localhost -U maagi_user -d maagi_db -c \
  "SELECT message_id, handler_name, event_type, processed_at FROM messaging.event_inbox ORDER BY processed_at DESC LIMIT 10;"
```

4. **Test Failure Scenarios**:
```bash
# Stop NATS to simulate failure
podman stop maagi-nats-dev

# Process a payment (should save to outbox)
curl -X POST http://localhost:8080/api/v1/payments ...

# Check outbox for unpublished events with retry attempts
psql -h localhost -U maagi_user -d maagi_db -c \
  "SELECT id, event_type, published_attempts, last_error FROM messaging.event_outbox WHERE published_at IS NULL;"

# Restart NATS
podman start maagi-nats-dev

# Wait for processor to retry and publish
# Verify events are published
```

---

## Rollout Plan

### Strategy: Gradual Module-by-Module Migration

#### Week 1: Low-Risk Modules
- **Day 1**: Infrastructure setup + User module integration
- **Day 2**: Auth module integration + initial testing
- **Day 3**: Rental module integration + validation

#### Week 2: Medium-Risk Modules
- **Day 1**: Tenant module integration
- **Day 2**: Tax module integration
- **Day 3**: Comprehensive integration testing

#### Week 3: High-Risk Modules (Financial + Owner)
- **Day 1-2**: Financial module integration (CRITICAL - payment processing)
- **Day 3**: Owner module integration (COMPLEX - 7 services)
- **Day 4**: End-to-end testing with production-like scenarios
- **Day 5**: Performance testing, monitoring setup, documentation

### Feature Flag Support (Optional)

For safer rollout, implement feature flag to toggle between direct publish and outbox:

```go
type PaymentService struct {
    // ... fields ...
    useOutbox bool // Feature flag
}

func (s *PaymentService) publishEvent(ctx context.Context, tx *gorm.DB, event domain.Event) error {
    if s.useOutbox {
        // New path: Transactional outbox
        return s.outboxStore.SaveEvent(ctx, tx, event)
    } else {
        // Old path: Direct publish
        return s.eventBus.Publish(ctx, event.EventType(), event)
    }
}
```

Environment variable control:
```bash
export MAAGI_USE_OUTBOX_PATTERN=true
make run-local
```

---

## Risk Mitigation

### Risk 1: Event Loss During Migration
**Probability**: Medium
**Impact**: High (data inconsistency, missing notifications)

**Mitigation**:
- [ ] Deploy with feature flag initially disabled
- [ ] Run dual-publish mode (both direct + outbox) for 1 week
- [ ] Compare event counts: `SELECT COUNT(*) FROM event_outbox` vs NATS metrics
- [ ] Enable full outbox mode only after validation

### Risk 2: Outbox Processor Failure
**Probability**: Low
**Impact**: High (event delivery stops)

**Mitigation**:
- [ ] Add health check endpoint for outbox processor
- [ ] Configure alerting on `unpublished_count > 1000`
- [ ] Set up dead letter queue for events exceeding max retries
- [ ] Document manual intervention procedures

### Risk 3: Performance Degradation
**Probability**: Medium
**Impact**: Medium (slower writes due to outbox inserts)

**Mitigation**:
- [ ] Benchmark critical endpoints before/after migration
- [ ] Monitor outbox table size and query performance
- [ ] Configure automatic cleanup (7-day retention)
- [ ] Add database indexes if needed:
  ```sql
  CREATE INDEX idx_outbox_unpublished ON messaging.event_outbox(published_at) WHERE published_at IS NULL;
  CREATE INDEX idx_outbox_retry ON messaging.event_outbox(published_attempts) WHERE published_at IS NULL;
  ```

### Risk 4: Transaction Boundary Issues
**Probability**: Medium
**Impact**: High (events saved without DB changes or vice versa)

**Mitigation**:
- [ ] Comprehensive integration tests for each service
- [ ] Code review checklist for transaction boundaries
- [ ] Test rollback scenarios explicitly
- [ ] Use repository pattern's `WithinTransaction()` consistently

### Risk 5: Inbox Table Growth
**Probability**: High
**Impact**: Low (storage costs)

**Mitigation**:
- [ ] Enable automatic cleanup (default: 7 days)
- [ ] Monitor table size and cleanup effectiveness
- [ ] Consider partitioning by `processed_at` for large datasets

---

## Prerequisites

Before starting integration, ensure:

### 1. Database
- [ ] Migrations applied: `messaging.event_outbox` and `messaging.event_inbox` tables exist
- [ ] Verify schema:
  ```bash
  psql -h localhost -U maagi_user -d maagi_db -c "\d messaging.event_outbox"
  psql -h localhost -U maagi_user -d maagi_db -c "\d messaging.event_inbox"
  ```

### 2. Code Dependencies
- [ ] `internal/shared/infrastructure/messaging/outbox/` package available
- [ ] `internal/shared/infrastructure/messaging/inbox/` package available
- [ ] All domain services implement transactional repository methods (e.g., `UpdateStatusTx()`)

### 3. Testing Infrastructure
- [ ] Test database with outbox/inbox tables
- [ ] Mock outbox/inbox stores for unit tests
- [ ] Integration test harness with outbox processor

### 4. Monitoring
- [ ] Prometheus metrics for outbox/inbox (optional but recommended)
- [ ] Logging for outbox processor events
- [ ] Alerting rules for failed events

---

## References

### Internal Documentation
- **Main Refactoring Plan**: `docs/implementation/refactoring/01-main-go-refactoring-plan.md`
- **Progress Tracker**: `docs/implementation/refactoring/02-progress-tracker.md`
- **DDD Architecture**: `docs/architecture/domain-driven-design.md`
- **Event-Driven Architecture**: `docs/architecture/event-driven-architecture.md`

### External Resources
- **Transactional Outbox Pattern**: https://microservices.io/patterns/data/transactional-outbox.html
- **Inbox Pattern**: https://microservices.io/patterns/communication-style/idempotent-consumer.html
- **NATS JetStream**: https://docs.nats.io/nats-concepts/jetstream

### Code Locations
- **Outbox Infrastructure**: `internal/shared/infrastructure/messaging/outbox/`
- **Inbox Infrastructure**: `internal/shared/infrastructure/messaging/inbox/`
- **Event Bus**: `internal/shared/infrastructure/events/`
- **Domain Events**: `internal/shared/domain/events.go`

---

## Appendix A: Service Modification Checklist

For each service file identified in [Scope of Changes](#scope-of-changes):

### Step 1: Update Constructor
```go
// Add outboxStore parameter
func NewXxxService(
    // ... existing parameters ...
    outboxStore *outbox.OutboxStore, // NEW
) *XxxService {
    return &XxxService{
        // ... existing fields ...
        outboxStore: outboxStore,
    }
}
```

### Step 2: Replace Event Publishing
Find all occurrences of:
```go
s.eventBus.Publish(ctx, eventType, eventData)
```

Replace with transactional outbox:
```go
return s.repo.WithinTransaction(ctx, func(tx *gorm.DB) error {
    // Domain logic...

    // Save event to outbox
    event := NewXxxEvent(...)
    if err := s.outboxStore.SaveEvent(ctx, tx, event); err != nil {
        return err
    }

    return nil
})
```

### Step 3: Update Module Bootstrap
```go
// In module.go, pass outboxStore when creating service
xxxService := services.NewXxxService(
    repo,
    eventBus,
    app.OutboxStore, // NEW
    logger,
)
```

### Step 4: Test
```bash
# Run unit tests
go test ./internal/modules/xxx/application/services/...

# Run integration tests
go test -tags=integration ./internal/modules/xxx/...
```

---

## Appendix B: Monitoring Queries

### Outbox Health Queries

```sql
-- Unpublished events count
SELECT COUNT(*) as unpublished
FROM messaging.event_outbox
WHERE published_at IS NULL;

-- Failed events (exceeded retries)
SELECT id, event_type, published_attempts, last_error, created_at
FROM messaging.event_outbox
WHERE published_at IS NULL AND published_attempts >= 3
ORDER BY created_at DESC;

-- Average publishing delay
SELECT AVG(EXTRACT(EPOCH FROM (published_at - created_at))) as avg_delay_seconds
FROM messaging.event_outbox
WHERE published_at IS NOT NULL
  AND published_at > NOW() - INTERVAL '1 hour';

-- Events by type (last hour)
SELECT event_type, COUNT(*) as count
FROM messaging.event_outbox
WHERE created_at > NOW() - INTERVAL '1 hour'
GROUP BY event_type
ORDER BY count DESC;
```

### Inbox Health Queries

```sql
-- Processed events count
SELECT COUNT(*) as processed
FROM messaging.event_inbox;

-- Duplicate attempts (should be 0 with proper idempotency)
SELECT message_id, COUNT(*) as duplicate_count
FROM messaging.event_inbox
GROUP BY message_id
HAVING COUNT(*) > 1;

-- Processing by handler
SELECT handler_name, COUNT(*) as processed_count
FROM messaging.event_inbox
WHERE processed_at > NOW() - INTERVAL '1 day'
GROUP BY handler_name
ORDER BY processed_count DESC;
```

---

## Appendix C: Emergency Rollback Procedure

If outbox integration causes critical issues:

### Step 1: Disable Outbox Processor
```bash
# Kill the processor
pkill -f "outbox-processor"

# Or set feature flag
export MAAGI_USE_OUTBOX_PATTERN=false
make restart
```

### Step 2: Revert Service Changes
```bash
# Checkout previous commit
git checkout <commit-before-outbox-integration>

# Rebuild and deploy
make build
make deploy
```

### Step 3: Drain Outbox Queue
```bash
# Manually publish stuck events
psql -h localhost -U maagi_user -d maagi_db << EOF
-- Get unpublished events
SELECT id, event_type, payload FROM messaging.event_outbox
WHERE published_at IS NULL
ORDER BY created_at ASC;
EOF

# Use NATS CLI to manually publish critical events
# Then mark as published
```

### Step 4: Post-Incident Review
- [ ] Document what went wrong
- [ ] Update rollout plan
- [ ] Add additional safeguards
- [ ] Plan re-attempt timeline

---

**Document Version**: 1.0
**Last Updated**: 2025-10-24
**Author**: MAAGI Development Team
**Status**: Technical Debt Documentation
