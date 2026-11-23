# Outbox Pattern Transactional Consistency Analysis

## Executive Summary

This document analyzes a critical architectural issue in MAAGI's implementation of the Transactional Outbox Pattern. The current implementation **does not provide true transactional consistency** between entity persistence and event publishing, which can lead to data inconsistencies in failure scenarios.

## Table of Contents

1. [Problem Statement](#problem-statement)
2. [Current Implementation Analysis](#current-implementation-analysis)
3. [Impact Assessment](#impact-assessment)
4. [Proposed Solutions](#proposed-solutions)
5. [Solution 5: AppendTx Pattern (Industry Best Practice)](#solution-5-appendtx-pattern-industry-best-practice)
6. [Viability Analysis for MAAGI](#viability-analysis-for-maagi)
7. [Recommended Approach](#recommended-approach)
8. [Migration Strategy](#migration-strategy)
9. [References](#references)

---

## Problem Statement

### What is the Transactional Outbox Pattern?

The Transactional Outbox Pattern ensures that database changes and event publishing occur atomically. When saving an entity and publishing an event:

1. **Both succeed together** - Entity is saved AND event is published
2. **Both fail together** - If either fails, neither persists

This guarantees **exactly-once delivery semantics** and prevents scenarios where:
- An entity is saved but the event is never published (lost event)
- An event is published but the entity save fails (phantom event)

### The Issue in MAAGI

In MAAGI's current implementation, **the repository and the outbox store use different database connections**, breaking transactional atomicity:

```go
// Current pattern in tenant_service.go, user_service.go, team_invitation_service.go
err = s.db.Transaction(func(tx *gorm.DB) error {
    // PROBLEM: This uses s.tenantRepo's internal db connection, NOT tx
    if err := s.tenantRepo.Create(ctx, tenant); err != nil {
        return fmt.Errorf("failed to save tenant: %w", err)
    }

    // This correctly uses tx
    if err := s.outboxStore.SaveEvent(ctx, tx, event); err != nil {
        return err
    }

    return nil
})
```

**What actually happens:**

1. `s.tenantRepo.Create(ctx, tenant)` → Uses `repo.db` (separate connection) → **COMMITTED IMMEDIATELY**
2. `s.outboxStore.SaveEvent(ctx, tx, event)` → Uses `tx` (transaction) → Pending commit

If step 2 fails, the transaction rolls back, but **the entity from step 1 is already committed**.

---

## Current Implementation Analysis

### Repository Pattern

All repositories in MAAGI follow this pattern:

```go
// internal/modules/user/infrastructure/repositories/team_invitation_repository.go
type PostgresTeamInvitationRepository struct {
    db *gorm.DB  // Repository's own database connection
}

func (r *PostgresTeamInvitationRepository) Create(ctx context.Context, invitation *userDomain.TeamInvitation) error {
    return r.db.WithContext(ctx).Create(invitation).Error
    // Uses r.db, not any transaction passed in context
}
```

### Service Transaction Pattern

Services attempt to use transactions but the pattern is flawed:

```go
// internal/modules/tenant/application/services/tenant_service.go:208-222
err = s.db.Transaction(func(tx *gorm.DB) error {
    // Save tenant - uses repo's db, NOT tx
    if err := s.tenantRepo.Create(ctx, tenant); err != nil {
        return fmt.Errorf("failed to save tenant: %w", err)
    }

    // Publish events - correctly uses tx
    if err := s.publishTenantEvents(ctx, tx, tenant); err != nil {
        return err
    }

    return nil
})
```

### Affected Modules

This pattern exists across multiple modules:

| Module | Service | Affected Methods |
|--------|---------|-----------------|
| `tenant` | `TenantService` | `CreateTenant`, `UpdateTenant`, `DeleteTenant` |
| `user` | `UserService` | `CreateUser`, `UpdateUser` |
| `user` | `TeamInvitationService` | `CreateInvitation` |
| `user` | `UserProvisioningService` | `ProvisionUser` |
| `financial` | `InvoiceService` | `CreateInvoice`, `UpdateInvoice` |
| `rental` | `RentalService` | `CreateLease` |

---

## Impact Assessment

### Failure Scenarios

#### Scenario 1: Outbox Save Fails
```
1. Entity saved to database ✓ (committed)
2. Outbox event save fails ✗
3. Transaction rollback (but entity already committed!)
4. Result: Entity exists but event never published
```

**Business Impact:**
- Invitation created but email never sent
- Tenant created but downstream services never notified
- Payment recorded but financial reports incorrect

#### Scenario 2: Transaction Commit Fails
```
1. Entity saved (appears successful in repo)
2. Outbox event saved to transaction buffer
3. Transaction commit fails due to constraint/connection issue
4. Result: Entity committed, event lost
```

#### Scenario 3: Connection Pool Issues
```
1. Repository uses connection A
2. Transaction uses connection B
3. Database under load, connection A commits
4. Connection B times out
5. Result: Inconsistent state
```

### Risk Level: **MEDIUM-HIGH**

- **Likelihood**: Low (requires specific failure timing)
- **Impact**: High (data inconsistency, lost events, broken workflows)
- **Detection**: Difficult (silent failures, delayed symptoms)

---

## Proposed Solutions

### Solution 1: Context-Based Transaction Propagation

**Approach**: Pass transactions through context, extract in repositories.

```go
// pkg/database/transaction.go
type txKey struct{}

func WithTransaction(ctx context.Context, tx *gorm.DB) context.Context {
    return context.WithValue(ctx, txKey{}, tx)
}

func GetDB(ctx context.Context, defaultDB *gorm.DB) *gorm.DB {
    if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
        return tx
    }
    return defaultDB
}
```

**Repository changes:**
```go
func (r *PostgresTeamInvitationRepository) Create(ctx context.Context, invitation *userDomain.TeamInvitation) error {
    db := database.GetDB(ctx, r.db)
    return db.WithContext(ctx).Create(invitation).Error
}
```

**Service changes:**
```go
err = s.db.Transaction(func(tx *gorm.DB) error {
    ctx = database.WithTransaction(ctx, tx)

    if err := s.invitationRepo.Create(ctx, invitation); err != nil {
        return err
    }

    if err := s.outboxStore.SaveEvent(ctx, tx, event); err != nil {
        return err
    }

    return nil
})
```

**Pros:**
- Minimal repository interface changes
- Backward compatible (falls back to default db)
- Existing code continues to work

**Cons:**
- Implicit behavior (transaction in context)
- Easy to forget to propagate context
- Debugging complexity

---

### Solution 2: Repository Transaction Methods

**Approach**: Add explicit transaction-aware methods to repositories.

```go
// Repository interface
type TeamInvitationRepository interface {
    Create(ctx context.Context, invitation *TeamInvitation) error
    CreateWithTx(ctx context.Context, tx *gorm.DB, invitation *TeamInvitation) error
}

// Implementation
func (r *PostgresTeamInvitationRepository) CreateWithTx(ctx context.Context, tx *gorm.DB, invitation *userDomain.TeamInvitation) error {
    return tx.WithContext(ctx).Create(invitation).Error
}
```

**Service usage:**
```go
err = s.db.Transaction(func(tx *gorm.DB) error {
    if err := s.invitationRepo.CreateWithTx(ctx, tx, invitation); err != nil {
        return err
    }

    if err := s.outboxStore.SaveEvent(ctx, tx, event); err != nil {
        return err
    }

    return nil
})
```

**Pros:**
- Explicit and clear
- No implicit behavior
- Easy to audit for correctness

**Cons:**
- Interface duplication
- More boilerplate
- All callers must choose correct method

---

### Solution 3: Unit of Work Pattern

**Approach**: Implement a Unit of Work that manages all operations in a single transaction.

```go
// pkg/uow/unit_of_work.go
type UnitOfWork struct {
    db          *gorm.DB
    tx          *gorm.DB
    outboxStore *outbox.OutboxStore
    repositories map[string]interface{}
}

func (uow *UnitOfWork) Begin(ctx context.Context) error {
    uow.tx = uow.db.WithContext(ctx).Begin()
    return uow.tx.Error
}

func (uow *UnitOfWork) Commit() error {
    return uow.tx.Commit().Error
}

func (uow *UnitOfWork) Rollback() error {
    return uow.tx.Rollback().Error
}

func (uow *UnitOfWork) InvitationRepo() TeamInvitationRepository {
    return &transactionalInvitationRepo{tx: uow.tx}
}

func (uow *UnitOfWork) SaveEvent(ctx context.Context, event domain.DomainEvent) error {
    return uow.outboxStore.SaveEvent(ctx, uow.tx, event)
}
```

**Service usage:**
```go
func (s *TeamInvitationService) CreateInvitation(ctx context.Context, req CreateInvitationRequest) (*TeamInvitation, error) {
    uow := s.uowFactory.Create()
    if err := uow.Begin(ctx); err != nil {
        return nil, err
    }
    defer uow.Rollback() // No-op if committed

    invitation, err := domain.NewTeamInvitation(...)
    if err != nil {
        return nil, err
    }

    if err := uow.InvitationRepo().Create(ctx, invitation); err != nil {
        return nil, err
    }

    if err := uow.SaveEvent(ctx, NewInvitationCreatedEvent(invitation)); err != nil {
        return nil, err
    }

    if err := uow.Commit(); err != nil {
        return nil, err
    }

    return invitation, nil
}
```

**Pros:**
- Clean separation of concerns
- All operations guaranteed same transaction
- DDD-aligned pattern

**Cons:**
- Significant refactoring required
- Learning curve
- Additional abstraction layer

---

### Solution 4: GORM Nested Transactions with SavePoint

**Approach**: Use GORM's SavePoint feature for nested transaction support.

```go
func (r *PostgresTeamInvitationRepository) Create(ctx context.Context, invitation *userDomain.TeamInvitation) error {
    db := r.db.WithContext(ctx)

    // Check if we're in a transaction by looking for a connection
    if tx := extractTxFromSession(db); tx != nil {
        return tx.Create(invitation).Error
    }

    return db.Create(invitation).Error
}
```

**Note**: This is complex with GORM and not recommended.

---

## Solution 5: AppendTx Pattern (Industry Best Practice)

This solution is based on the industry best practice described in ["Outbox Done Right in Go: Building Resilient Event-Driven Systems with NATS and SQL"](https://dev.to/zanzythebar/outbox-done-right-in-go-building-resilient-event-driven-systems-with-nats-and-sql-32gh).

### Core Philosophy

The key insight is: **"Domain updates and outbox inserts occur in a single transaction."** This is achieved by having the outbox repository accept an active transaction as a parameter, not by relying on context propagation or implicit behavior.

### Database Schema

The reference implementation uses an optimized schema:

```sql
CREATE TABLE outbox (
  id UUID PRIMARY KEY,
  topic TEXT NOT NULL,
  payload BYTEA NOT NULL,
  headers JSONB,
  attempts INT NOT NULL DEFAULT 0,
  next_attempt_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  last_error TEXT
);

-- Optimized index for efficient polling
CREATE INDEX ON outbox (
  (COALESCE(next_attempt_at, '-infinity'::timestamptz)),
  created_at
);
```

**Comparison with MAAGI's current schema:**

| Feature | Reference Implementation | MAAGI Current |
|---------|-------------------------|---------------|
| Retry tracking | `attempts`, `next_attempt_at` | `published_attempts`, `last_error` |
| Headers/Metadata | `headers JSONB` | `metadata JSONB` |
| Index optimization | Composite index on retry time | Basic index |
| Exponential backoff | Built into schema | Implemented in code |

MAAGI's schema is similar but could benefit from the composite index optimization.

### The AppendTx Pattern

The critical interface design that ensures atomicity:

```go
// OutboxRepository with transaction-aware methods
type OutboxRepository interface {
    // Append - for standalone operations (auto-commit)
    Append(ctx context.Context, msg OutboxMessage) error

    // AppendTx - for transactional operations (caller manages transaction)
    AppendTx(ctx context.Context, tx Transaction, msg OutboxMessage) error

    // Retrieval and status management
    DequeueBatch(ctx context.Context, limit int) ([]OutboxMessage, error)
    MarkDone(ctx context.Context, id string) error
    MarkFailed(ctx context.Context, id string, nextAttempt time.Time, errMsg string) error
}
```

**Key insight**: The `AppendTx` method explicitly accepts a transaction, making it impossible to accidentally use a different connection.

### Correct Usage Pattern

```go
// Service layer - TRUE atomic operation
func (s *OrderService) CreateOrder(ctx context.Context, order Order) error {
    // Begin transaction
    tx, err := s.db.BeginTx(ctx, nil)
    if err != nil {
        return err
    }
    defer tx.Rollback() // No-op if committed

    // Save order within transaction
    if err := s.orderRepo.CreateTx(ctx, tx, order); err != nil {
        return err
    }

    // Save event to outbox within SAME transaction
    event := OrderCreatedEvent{OrderID: order.ID, ...}
    envelope := EventEnvelope{Subject: "orders.created", Payload: event}
    payload, _ := json.Marshal(envelope)

    msg := OutboxMessage{
        Topic:     "orders.created",
        Payload:   payload,
        CreatedAt: time.Now().UTC(),
    }

    if err := s.outbox.AppendTx(ctx, tx, msg); err != nil {
        return err  // Transaction rolls back, order NOT saved
    }

    // Commit - both order AND event saved atomically
    return tx.Commit()
}
```

### Dispatcher Implementation

The background processor that delivers events to NATS:

```go
type OutboxDispatcher struct {
    repo      OutboxRepository
    publisher NATSPublisher
    interval  time.Duration
    batchSize int
}

func (d *OutboxDispatcher) Run(ctx context.Context) {
    ticker := time.NewTicker(d.interval)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            return
        case <-ticker.C:
            d.processBatch(ctx)
        }
    }
}

func (d *OutboxDispatcher) processBatch(ctx context.Context) {
    msgs, err := d.repo.DequeueBatch(ctx, d.batchSize)
    if err != nil {
        log.Printf("Failed to dequeue: %v", err)
        return
    }

    for _, m := range msgs {
        if err := d.publisher.PublishRaw(ctx, m.Topic, m.Payload); err != nil {
            // Schedule retry with exponential backoff
            nextAttempt := time.Now().Add(d.calculateBackoff(m.Attempts))
            _ = d.repo.MarkFailed(ctx, m.ID, nextAttempt, err.Error())
            continue
        }
        _ = d.repo.MarkDone(ctx, m.ID)
    }
}

func (d *OutboxDispatcher) calculateBackoff(attempts int) time.Duration {
    // Exponential backoff: 5s, 10s, 20s, 40s, ...
    base := 5 * time.Second
    return base * time.Duration(1<<uint(attempts))
}
```

### Event Envelope Pattern

Every message carries metadata for traceability and idempotency:

```go
type EventEnvelope struct {
    ID        string    `json:"id"`         // Unique event ID for idempotency
    Subject   string    `json:"subject"`    // Topic/subject for routing
    Payload   any       `json:"payload"`    // The actual event data
    Timestamp time.Time `json:"timestamp"`  // When event occurred
    Version   int       `json:"version"`    // Schema version
}
```

### Subject Resolution Pattern

Consistent subject naming improves observability:

```go
func SubjectFor(event any) string {
    switch e := event.(type) {
    case TeamInvitationCreatedEvent:
        return "user.invitation.created"
    case TenantCreatedEvent:
        return "tenant.created"
    case InvoiceCreatedEvent:
        return "financial.invoice.created"
    default:
        return fmt.Sprintf("unknown.%T", e)
    }
}
```

### NATS Integration

Support for both core NATS and JetStream:

```go
type NATSPublisher struct {
    conn  *nats.Conn
    js    nats.JetStreamContext
    useJS bool
}

func (p *NATSPublisher) PublishRaw(ctx context.Context, subject string, payload []byte) error {
    if p.useJS {
        // JetStream provides acknowledgements and persistence
        _, err := p.js.Publish(subject, payload)
        return err
    }
    // Core NATS - fire and forget
    return p.conn.Publish(subject, payload)
}
```

### Error Handling Best Practices

From the reference article:

1. **Narrow batch sizes under backpressure** - Reduce `batchSize` when failures increase
2. **Widen tick intervals** - Increase `interval` to reduce load during issues
3. **Bounded channels** - Use explicit "not now" acknowledgements with JetStream
4. **Avoid exotic retry rhythms** - 5-second base delay is a reasonable baseline

---

## Viability Analysis for MAAGI

### Comparison: Current MAAGI vs. AppendTx Pattern

| Aspect | MAAGI Current | AppendTx Pattern | Gap |
|--------|---------------|------------------|-----|
| Transaction atomicity | ❌ Broken | ✓ Guaranteed | **Critical** |
| Outbox store | ✓ Exists | ✓ Required | None |
| Dispatcher | ✓ OutboxProcessor | ✓ Required | Minor enhancements |
| NATS integration | ✓ JetStream | ✓ JetStream | None |
| Retry mechanism | ✓ Basic | ✓ Exponential backoff | Enhancement |
| Event envelope | ✓ DomainEvent | ✓ EventEnvelope | Compatible |

### What MAAGI Already Has

MAAGI's infrastructure is **well-positioned** to adopt this pattern:

1. **OutboxStore** (`internal/shared/infrastructure/messaging/outbox/store.go`)
   - Already has `SaveEvent(ctx, tx *gorm.DB, event)` that accepts transaction
   - Schema includes retry tracking fields

2. **OutboxProcessor** (`internal/shared/infrastructure/messaging/outbox/processor.go`)
   - Background polling already implemented
   - NATS JetStream integration working

3. **Domain Events** (`internal/shared/domain/events.go`)
   - `DomainEvent` interface with ID, type, timestamp
   - Compatible with envelope pattern

### What Needs to Change

The **only missing piece** is ensuring repositories use the same transaction:

#### Option A: Repository Transaction Methods (Recommended)

Add `CreateTx` methods to repositories:

```go
// Add to repository interface
type TeamInvitationRepository interface {
    Create(ctx context.Context, invitation *TeamInvitation) error
    CreateTx(ctx context.Context, tx *gorm.DB, invitation *TeamInvitation) error  // NEW
}

// Implementation
func (r *PostgresTeamInvitationRepository) CreateTx(ctx context.Context, tx *gorm.DB, invitation *userDomain.TeamInvitation) error {
    return tx.WithContext(ctx).Create(invitation).Error
}
```

#### Option B: GORM Transaction Wrapper

Create a wrapper that ensures all operations use the same transaction:

```go
// internal/shared/infrastructure/database/transactional.go
type TransactionalDB struct {
    tx *gorm.DB
}

func BeginTransaction(db *gorm.DB) (*TransactionalDB, error) {
    tx := db.Begin()
    if tx.Error != nil {
        return nil, tx.Error
    }
    return &TransactionalDB{tx: tx}, nil
}

func (t *TransactionalDB) Commit() error {
    return t.tx.Commit().Error
}

func (t *TransactionalDB) Rollback() error {
    return t.tx.Rollback().Error
}

func (t *TransactionalDB) DB() *gorm.DB {
    return t.tx
}
```

Service usage:

```go
func (s *TeamInvitationService) CreateInvitation(ctx context.Context, req CreateInvitationRequest) (*TeamInvitation, error) {
    txDB, err := database.BeginTransaction(s.db)
    if err != nil {
        return nil, err
    }
    defer txDB.Rollback()

    // Create repository that uses transaction
    txRepo := repositories.NewPostgresTeamInvitationRepository(txDB.DB())

    // All operations now use same transaction
    if err := txRepo.Create(ctx, invitation); err != nil {
        return nil, err
    }

    if err := s.outboxStore.SaveEvent(ctx, txDB.DB(), event); err != nil {
        return nil, err
    }

    return invitation, txDB.Commit()
}
```

### Implementation Effort Assessment

| Task | Effort | Risk |
|------|--------|------|
| Add `CreateTx` to affected repositories | Low | Low |
| Update service methods to use transactions | Medium | Medium |
| Add integration tests | Low | Low |
| Update existing tests | Low | Low |

**Total estimated effort**: 2-3 days for core modules

### Recommendation

**The AppendTx pattern is highly viable for MAAGI** because:

1. ✓ Infrastructure already exists (OutboxStore, OutboxProcessor)
2. ✓ NATS JetStream integration is working
3. ✓ Schema is compatible
4. ✓ Only repository layer needs updates
5. ✓ Can be migrated incrementally

**Recommended approach**: Implement Option A (Repository Transaction Methods) for affected repositories, starting with the most critical paths:
1. `TeamInvitationService.CreateInvitation`
2. `TenantService.CreateTenant`
3. `UserService.CreateUser`

---

## Recommended Approach

Based on the analysis above, we recommend a **two-phase approach** combining the AppendTx pattern with context-based propagation for maximum compatibility:

### Phase 1: AppendTx Pattern for Critical Paths (Immediate)

**Why**: Explicit, guaranteed atomicity, industry-proven pattern.

**Priority 1 - Critical Services:**
1. Add `CreateTx` methods to affected repositories
2. Update `TeamInvitationService.CreateInvitation` - Currently broken
3. Update `TenantService.CreateTenant` - High business impact
4. Update `UserService.CreateUser` - User onboarding critical path

**Implementation:**
```go
// 1. Update repository interface
type TeamInvitationRepository interface {
    Create(ctx context.Context, invitation *TeamInvitation) error
    CreateTx(ctx context.Context, tx *gorm.DB, invitation *TeamInvitation) error
}

// 2. Update service to use AppendTx pattern
func (s *TeamInvitationService) CreateInvitation(ctx context.Context, req CreateInvitationRequest) (*TeamInvitation, error) {
    tx := s.db.Begin()
    if tx.Error != nil {
        return nil, tx.Error
    }
    defer tx.Rollback()

    invitation, err := domain.NewTeamInvitation(...)
    if err != nil {
        return nil, err
    }

    // Use transaction for entity save
    if err := s.invitationRepo.CreateTx(ctx, tx, invitation); err != nil {
        return nil, err
    }

    // Use same transaction for outbox
    if err := s.outboxStore.SaveEvent(ctx, tx, event); err != nil {
        return nil, err
    }

    if err := tx.Commit().Error; err != nil {
        return nil, err
    }

    return invitation, nil
}
```

### Phase 2: Context-Based Propagation (Short-term)

**Why**: Backward compatible, gradual migration for non-critical paths.

1. Create `internal/shared/infrastructure/database/transaction_context.go`
2. Update base repository to check context for transaction
3. Migrate remaining services incrementally
4. Add comprehensive integration tests

### Phase 3: Optional Enhancements (Long-term)

**If needed:**
1. Implement Unit of Work pattern for complex multi-aggregate operations
2. Add optimized index for outbox polling (from reference implementation)
3. Implement adaptive backpressure handling in OutboxProcessor

---

## Migration Strategy

### Step 1: Add Transaction Context Utilities

```go
// internal/shared/infrastructure/database/transaction_context.go
package database

import (
    "context"
    "gorm.io/gorm"
)

type transactionKey struct{}

// WithTx adds a transaction to the context
func WithTx(ctx context.Context, tx *gorm.DB) context.Context {
    return context.WithValue(ctx, transactionKey{}, tx)
}

// TxFromContext retrieves transaction from context, returns nil if not present
func TxFromContext(ctx context.Context) *gorm.DB {
    tx, _ := ctx.Value(transactionKey{}).(*gorm.DB)
    return tx
}

// GetDB returns the transaction from context if present, otherwise returns the default db
func GetDB(ctx context.Context, defaultDB *gorm.DB) *gorm.DB {
    if tx := TxFromContext(ctx); tx != nil {
        return tx
    }
    return defaultDB
}
```

### Step 2: Update Base Repository

```go
// internal/shared/infrastructure/repositories/base_repository.go
package repositories

import (
    "context"
    "gorm.io/gorm"
    "maagi/internal/shared/infrastructure/database"
)

type BaseRepository struct {
    db *gorm.DB
}

func (r *BaseRepository) GetDB(ctx context.Context) *gorm.DB {
    return database.GetDB(ctx, r.db).WithContext(ctx)
}
```

### Step 3: Update Repositories Incrementally

```go
// Before
func (r *PostgresTeamInvitationRepository) Create(ctx context.Context, invitation *userDomain.TeamInvitation) error {
    return r.db.WithContext(ctx).Create(invitation).Error
}

// After
func (r *PostgresTeamInvitationRepository) Create(ctx context.Context, invitation *userDomain.TeamInvitation) error {
    return r.GetDB(ctx).Create(invitation).Error
}
```

### Step 4: Update Services

```go
// Before
err = s.db.Transaction(func(tx *gorm.DB) error {
    if err := s.invitationRepo.Create(ctx, invitation); err != nil {
        return err
    }
    // ...
})

// After
err = s.db.Transaction(func(tx *gorm.DB) error {
    txCtx := database.WithTx(ctx, tx)

    if err := s.invitationRepo.Create(txCtx, invitation); err != nil {
        return err
    }
    // ...
})
```

### Step 5: Add Integration Tests

```go
func TestTransactionalOutbox_RollbackOnEventFailure(t *testing.T) {
    // Setup: Create a failing outbox store
    failingOutbox := &FailingOutboxStore{}

    service := NewTeamInvitationService(
        repo, userRepo, roleRepo, emailService,
        failingOutbox, db, logger, baseURL,
    )

    // Act: Create invitation (should fail on outbox)
    _, err := service.CreateInvitation(ctx, request)

    // Assert: Error returned
    assert.Error(t, err)

    // Assert: No invitation in database (rolled back)
    invitations, _ := repo.FindByEmailAndTenant(ctx, request.Email, request.TenantID)
    assert.Empty(t, invitations)
}
```

---

## References

### Related Code Files

- `internal/modules/tenant/application/services/tenant_service.go` - Original pattern
- `internal/modules/user/application/services/user_service.go` - Same pattern
- `internal/modules/user/application/services/team_invitation_service.go` - Recent implementation
- `internal/shared/infrastructure/messaging/outbox/store.go` - Outbox store

### External Resources

- [Outbox Done Right in Go: Building Resilient Event-Driven Systems with NATS and SQL](https://dev.to/zanzythebar/outbox-done-right-in-go-building-resilient-event-driven-systems-with-nats-and-sql-32gh) - **Primary reference for AppendTx pattern**
- [Microservices Patterns: Transactional Outbox](https://microservices.io/patterns/data/transactional-outbox.html)
- [GORM Transactions](https://gorm.io/docs/transactions.html)
- [Unit of Work Pattern - Martin Fowler](https://martinfowler.com/eaaCatalog/unitOfWork.html)

### Related Issues

- Consider creating a GitHub issue to track this architectural debt
- Link to this document from the issue for context

---

## Appendix: Quick Reference

### Current (Problematic) Pattern
```go
s.db.Transaction(func(tx *gorm.DB) error {
    s.repo.Create(ctx, entity)  // ❌ Uses repo.db, not tx
    s.outbox.SaveEvent(ctx, tx, event)  // ✓ Uses tx
    return nil
})
```

### Corrected Pattern
```go
s.db.Transaction(func(tx *gorm.DB) error {
    txCtx := database.WithTx(ctx, tx)
    s.repo.Create(txCtx, entity)  // ✓ Uses tx from context
    s.outbox.SaveEvent(txCtx, tx, event)  // ✓ Uses tx
    return nil
})
```

---

*Document created: 2025-11-25*
*Last updated: 2025-11-25*
*Author: Claude Code Assistant*
*Status: Analysis Complete - Context-Based Pattern Implemented*

### Change Log

| Date | Changes |
|------|---------|
| 2025-11-25 | Initial analysis of transactional consistency issue |
| 2025-11-25 | Added Solution 5: AppendTx Pattern based on industry best practices |
| 2025-11-25 | Added viability analysis comparing MAAGI with reference implementation |
| 2025-11-25 | Updated recommendations to prioritize AppendTx pattern for critical paths |
| 2025-11-25 | **UPDATED**: Discovered existing context-based transaction utilities in codebase |
| 2025-11-25 | **IMPLEMENTED**: Context-based pattern for financial module (cleaner than AppendTx) |

---

## Implementation Update: Context-Based Pattern (Final Recommendation)

### Discovery

After initial implementation using the AppendTx pattern (`CreateTx`/`UpdateTx` methods), we discovered that MAAGI already has **context-based transaction utilities** in `internal/shared/infrastructure/database/transaction_context.go`:

```go
// GetDB returns the transaction from context if present, otherwise returns default db
func GetDB(ctx context.Context, defaultDB *gorm.DB) *gorm.DB {
    if tx := TxFromContext(ctx); tx != nil {
        return tx
    }
    return defaultDB
}

// RunInTransaction executes a function within a transaction
func RunInTransaction(ctx context.Context, db *gorm.DB, fn func(ctx context.Context, tx *gorm.DB) error) error {
    return db.Transaction(func(tx *gorm.DB) error {
        txCtx := WithTx(ctx, tx)
        return fn(txCtx, tx)
    })
}
```

### Why Context-Based Pattern is Better

| Aspect | AppendTx Pattern | Context-Based Pattern |
|--------|-----------------|----------------------|
| Interface changes | Requires adding `CreateTx`/`UpdateTx` methods | **No changes needed** |
| Repository changes | Implement new `*Tx` methods | **Minimal** - just add `GetDB(ctx, r.db)` |
| Service changes | Call `CreateTx` instead of `Create` | Use `RunInTransaction`, pass `txCtx` |
| Boilerplate | High - duplicate methods | **Low** |
| Backward compatibility | Maintains both patterns | **Full** - non-tx usage unchanged |

### Final Implementation Pattern

#### Repository (No Interface Changes Needed)
```go
func (r *CommissionRepository) Create(ctx context.Context, commission *domain.Commission) error {
    db := database.GetDB(ctx, r.db)  // Automatically uses tx if present in context
    if err := db.WithContext(ctx).Create(commission).Error; err != nil {
        return fmt.Errorf("failed to create commission: %w", err)
    }
    return nil
}

func (r *CommissionRepository) Update(ctx context.Context, commission *domain.Commission) error {
    db := database.GetDB(ctx, r.db)  // Automatically uses tx if present in context
    if err := db.WithContext(ctx).Save(commission).Error; err != nil {
        return fmt.Errorf("failed to update commission: %w", err)
    }
    return nil
}
```

#### Service (Transaction Block)
```go
err = database.RunInTransaction(ctx, s.db, func(txCtx context.Context, tx *gorm.DB) error {
    // Repository picks up transaction from txCtx automatically
    if err := s.commissionRepo.Create(txCtx, commission); err != nil {
        return fmt.Errorf("failed to create commission: %w", err)
    }

    // Save event to outbox in same transaction
    if err := s.outboxStore.SaveEvent(txCtx, tx, event); err != nil {
        return fmt.Errorf("failed to save event to outbox: %w", err)
    }

    return nil
})
```

### Implementation Status

| Module | Status | Pattern |
|--------|--------|---------|
| Financial | ✅ Complete | Context-based |
| User | ⏳ Pending migration | Currently AppendTx |
| Auth | ⏳ Pending migration | Currently AppendTx |
| Tenant | ⏳ Pending migration | Currently AppendTx |

### Migration Path

For modules still using AppendTx pattern:

1. **Update repository implementation**: Add `database.GetDB(ctx, r.db)` to `Create`/`Update` methods
2. **Remove `*Tx` methods**: No longer needed
3. **Update repository interface**: Remove `CreateTx`/`UpdateTx` declarations
4. **Update service**: Change `db.Transaction` to `database.RunInTransaction`, use `txCtx` for repo calls

See `docs/implementation/refactoring/outbox/PROGRESS_UPDATE.md` for detailed progress.
