# Inbox Pattern Integration Plan

**Start Date**: 2025-11-08
**Target Completion**: 2025-11-12 (4 days)
**Priority**: CRITICAL - Production Blocker

---

## Executive Summary

This plan details the integration of the **Inbox Pattern** for consumer-side idempotency in the MAAGI event-driven architecture. While the outbox pattern (producer side) is complete, event handlers currently lack idempotency guarantees, creating a **HIGH RISK** of duplicate processing on NATS message redelivery.

**Current State:**
- ✅ Inbox infrastructure complete (`InboxStore`, database schema, bootstrap)
- ❌ Event handlers do not use inbox pattern
- ⚠️ Risk of duplicate emails, notifications, database records, API calls

**Target State:**
- ✅ All event handlers use inbox pattern for exactly-once processing
- ✅ Integration tests verify idempotency
- ✅ Monitoring and metrics in place
- ✅ Production-ready event-driven architecture

---

## Architecture Overview

### Current Architecture (At-Least-Once)

```
Producer (Outbox) → NATS → Consumer (No Idempotency)
                           ↓
                           ⚠️ May execute multiple times on redelivery
```

### Target Architecture (Exactly-Once)

```
Producer (Outbox) → NATS → Consumer (Inbox Pattern)
                           ↓
                           ✅ Check inbox.IsProcessed()
                           ✅ Execute once
                           ✅ Mark inbox.MarkAsProcessed()
```

---

## Implementation Phases

### Phase 1: Infrastructure Verification & Setup (Day 1 - 2 hours)

**Goal**: Verify inbox infrastructure and prepare for handler integration

**Tasks:**
1. Verify `InboxStore` implementation
2. Verify database schema (`messaging.event_inbox`)
3. Verify application bootstrap
4. Create helper utilities for testing
5. Document current event handler inventory

**Deliverables:**
- Infrastructure verification report
- Event handler inventory spreadsheet
- Test utilities for idempotency testing

---

### Phase 2: High-Priority Event Handlers (Days 1-2 - 8 hours)

**Goal**: Integrate inbox pattern in critical financial and owner event handlers

**Modules:**
- Owner Module (Financial, Payment handlers)

**Handlers (12 total):**

**File**: `internal/modules/owner/infrastructure/events/financial_event_handler.go`
1. HandleStatementIssued
2. HandleStatementPaid
3. HandleStatementOverdue
4. HandlePayoutScheduled
5. HandlePayoutCompleted
6. HandlePayoutFailed
7. HandleOwnerBalanceUpdated
8. HandleOwnerFinancialMetricsUpdated

**File**: `internal/modules/owner/infrastructure/events/payment_event_handler.go`
9. HandlePaymentCompleted
10. HandlePaymentFailed
11. HandlePaymentRefunded
12. HandleRecurringPaymentScheduled

**Implementation Pattern:**
```go
func (h *FinancialEventHandler) HandleStatementIssued(ctx context.Context, event OwnerStatementIssuedEvent) error {
    messageID := event.EventID().String()
    handlerName := "FinancialEventHandler.HandleStatementIssued"

    return h.inboxStore.ProcessIdempotent(
        ctx,
        event.TenantID.String(),
        messageID,
        handlerName,
        event.EventType(),
        event.Payload(),
        func(ctx context.Context) error {
            // Original handler logic here
            return h.doWork(ctx, event)
        },
    )
}
```

**Acceptance Criteria:**
- All 12 handlers use inbox pattern
- Handler constructors accept `inboxStore` parameter
- Module bootstrap passes `app.InboxStore`
- Build succeeds
- Unit tests pass
- Integration tests verify idempotency

---

### Phase 3: Medium-Priority Event Handlers (Day 3 - 6 hours)

**Goal**: Integrate inbox pattern in property, user, and tenant event handlers

**Modules:**
- Property Module
- User Module
- Tenant Module

**Handlers:**

**Property Module** (`internal/modules/property/infrastructure/events/property_event_handlers.go`):
- All property lifecycle event handlers

**User Module** (`internal/modules/user/application/eventhandlers/role_provisioning_handler.go`):
- HandleUserProvisioned
- HandleRoleAssigned
- Other user/role event handlers

**Tenant Module** (Cross-module handlers):
- Tenant onboarding event handlers
- Configuration update handlers

**Acceptance Criteria:**
- All identified handlers use inbox pattern
- Build succeeds
- Unit tests pass
- Integration tests verify idempotency

---

### Phase 4: Testing & Validation (Day 4 - 4 hours)

**Goal**: Comprehensive testing of idempotency across all handlers

**Tasks:**

1. **Unit Tests** (2 hours)
   - Test idempotency for each handler
   - Test race conditions (concurrent processing)
   - Test inbox store error handling

2. **Integration Tests** (2 hours)
   - End-to-end event flow with redelivery
   - Verify no duplicate side effects
   - Test across module boundaries

**Test Template:**
```go
func TestHandler_Idempotency(t *testing.T) {
    // Setup
    db := setupTestDB(t)
    inboxStore := inbox.NewInboxStore(db)
    handler := NewHandler(..., inboxStore)
    event := createTestEvent()

    // First execution
    err := handler.HandleEvent(ctx, event)
    require.NoError(t, err)
    assertSideEffectOccurred(t)

    // Second execution (simulate redelivery)
    err = handler.HandleEvent(ctx, event)
    require.NoError(t, err)
    assertSideEffectOccurredOnce(t) // Should NOT duplicate

    // Verify inbox record
    processed, err := inboxStore.IsProcessed(ctx, event.EventID().String(), "Handler.HandleEvent")
    require.NoError(t, err)
    require.True(t, processed)
}
```

**Acceptance Criteria:**
- All unit tests pass
- All integration tests pass
- Idempotency verified for all handlers
- No performance degradation (< 10ms overhead)

---

### Phase 5: Monitoring & Metrics (Day 4 - 2 hours)

**Goal**: Add monitoring and metrics for inbox pattern

**Tasks:**

1. **Inbox Metrics Endpoint** (1 hour)
   - Add `GET /api/v1/health/inbox` endpoint
   - Return processed event counts
   - Return counts by handler
   - Return counts by event type

2. **Monitoring Queries** (0.5 hours)
   - Document SQL queries for monitoring
   - Create monitoring runbook

3. **Cleanup Job** (0.5 hours)
   - Schedule automatic cleanup (7-day retention)
   - Add cleanup metrics

**Metrics Endpoint Response:**
```json
{
  "success": true,
  "data": {
    "total_processed": 12450,
    "processed_last_hour": 234,
    "processed_last_24h": 5678,
    "by_handler": {
      "FinancialEventHandler.HandleStatementIssued": 450,
      "PaymentEventHandler.HandlePaymentCompleted": 890,
      "...": "..."
    },
    "by_event_type": {
      "owner.statement.issued": 450,
      "payment.completed": 890,
      "...": "..."
    },
    "storage_mb": 45.2,
    "oldest_event": "2025-11-01T10:30:00Z"
  }
}
```

**Acceptance Criteria:**
- Metrics endpoint implemented and tested
- Monitoring queries documented
- Cleanup job scheduled
- No errors in production logs

---

## Event Handler Inventory

### High Priority (Financial Impact)

| Module | File | Handler | Priority | Estimated Time |
|--------|------|---------|----------|----------------|
| Owner | financial_event_handler.go | HandleStatementIssued | P0 | 30 min |
| Owner | financial_event_handler.go | HandleStatementPaid | P0 | 30 min |
| Owner | financial_event_handler.go | HandleStatementOverdue | P0 | 30 min |
| Owner | financial_event_handler.go | HandlePayoutScheduled | P0 | 30 min |
| Owner | financial_event_handler.go | HandlePayoutCompleted | P0 | 30 min |
| Owner | financial_event_handler.go | HandlePayoutFailed | P0 | 30 min |
| Owner | financial_event_handler.go | HandleOwnerBalanceUpdated | P0 | 30 min |
| Owner | financial_event_handler.go | HandleOwnerFinancialMetricsUpdated | P0 | 30 min |
| Owner | payment_event_handler.go | HandlePaymentCompleted | P0 | 30 min |
| Owner | payment_event_handler.go | HandlePaymentFailed | P0 | 30 min |
| Owner | payment_event_handler.go | HandlePaymentRefunded | P0 | 30 min |
| Owner | payment_event_handler.go | HandleRecurringPaymentScheduled | P0 | 30 min |

**Subtotal**: 12 handlers, 6 hours

### Medium Priority (Business Logic)

| Module | File | Handler | Priority | Estimated Time |
|--------|------|---------|----------|----------------|
| Owner | rental_event_handler.go | Various rental handlers | P1 | 2 hours |
| Property | property_event_handlers.go | All property handlers | P1 | 2 hours |
| User | role_provisioning_handler.go | User/role handlers | P1 | 1 hour |
| Tenant | Various | Tenant handlers | P1 | 1 hour |

**Subtotal**: 20+ handlers, 6 hours

### Total Estimate

- **Handler Integration**: 12 hours
- **Testing**: 4 hours
- **Monitoring**: 2 hours
- **Buffer**: 2 hours
- **Total**: 20 hours (~2.5 days)

---

## Risk Assessment

| Risk | Probability | Impact | Mitigation |
|------|-------------|--------|------------|
| Handler crashes during migration | Low | High | Thorough testing, incremental rollout |
| Performance degradation | Low | Medium | Benchmark before/after, indexed queries |
| Inbox table growth | High | Low | Automatic cleanup, monitoring |
| Integration test failures | Medium | Medium | Comprehensive test coverage |
| Breaking existing functionality | Low | High | Unit tests, integration tests, manual testing |

---

## Rollback Plan

If critical issues arise during implementation:

1. **Identify Issue**: Monitor logs, metrics, error rates
2. **Assess Impact**: Determine if rollback necessary
3. **Rollback Procedure**:
   - Revert handler changes (remove inbox integration)
   - Deploy previous version
   - Verify system stability
4. **Root Cause Analysis**: Investigate and fix issue
5. **Re-deploy**: With fixes applied

---

## Success Criteria

**Phase Completion:**
- [ ] All high-priority handlers use inbox pattern
- [ ] All medium-priority handlers use inbox pattern
- [ ] All tests pass (unit, integration)
- [ ] Metrics endpoint implemented
- [ ] Monitoring queries documented
- [ ] Cleanup job scheduled
- [ ] No performance degradation
- [ ] Documentation updated

**Production Readiness:**
- [ ] No duplicate event processing observed
- [ ] Idempotency verified in production
- [ ] Metrics show expected behavior
- [ ] No errors in logs
- [ ] Team trained on new patterns

---

## Timeline

| Day | Phase | Activities | Deliverables |
|-----|-------|------------|--------------|
| Day 1 | Phase 1 + Phase 2 Start | Infrastructure verification, begin owner module integration | Verified infrastructure, 6 handlers complete |
| Day 2 | Phase 2 Complete | Complete owner module integration | All 12 high-priority handlers complete |
| Day 3 | Phase 3 | Property, User, Tenant module integration | All medium-priority handlers complete |
| Day 4 | Phase 4 + Phase 5 | Testing, validation, monitoring | All tests passing, metrics endpoint live |

---

## Dependencies

- ✅ InboxStore implementation (`internal/shared/infrastructure/messaging/inbox/store.go`)
- ✅ Database schema (`messaging.event_inbox`)
- ✅ Application bootstrap (InboxStore initialized)
- ✅ NATS JetStream operational
- ✅ Outbox pattern complete

---

## References

- **Architecture Doc**: `docs/architecture/nats-event-driven-architecture.md`
- **Outbox Progress Tracker**: `docs/implementation/refactoring/main/04-outbox-progress-tracker.md`
- **InboxStore Implementation**: `internal/shared/infrastructure/messaging/inbox/store.go`
- **Bootstrap**: `cmd/api/bootstrap/application.go`

---

**Document Version**: 1.0
**Created**: 2025-11-08
**Author**: MAAGI Platform Team
