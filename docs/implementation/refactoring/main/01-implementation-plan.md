# Main.go Refactoring - Implementation Plan

**Status**: In Progress
**Created**: 2025-10-24
**Approach**: Alternative 1+ (Hybrid Modular Bootstrapping)
**Reference**: [Refactoring Proposal](../../proposals/refactor/main-go-refactoring-proposal.md)

## Overview

This document outlines the step-by-step implementation plan for refactoring `cmd/api/main.go` (1690 lines) into a modular bootstrap architecture with event reliability patterns.

## Goals

1. ✅ Reduce main.go to < 150 lines
2. ✅ Implement module-based organization with single `Startup()` method
3. ✅ Add transactional outbox/inbox patterns for event reliability
4. ✅ Maintain backward compatibility during migration
5. ✅ Ensure all tests pass throughout
6. ✅ Zero downtime deployment capability

## Implementation Phases

### Phase 1: Foundation & Infrastructure (Days 1-2)
**Goal**: Set up core bootstrap infrastructure and outbox/inbox messaging

#### 1.1 Create Bootstrap Package Structure
```bash
cmd/api/bootstrap/
├── application.go       # Application orchestration
├── infrastructure.go    # Database, NATS, Redis initialization
├── registry.go         # Service/Repository registries
└── modules/            # Module bootstrap implementations
```

**Tasks**:
- [ ] Create `cmd/api/bootstrap` directory
- [ ] Implement `Application` struct with infrastructure dependencies
- [ ] Implement `ServiceRegistry` and `RepositoryRegistry`
- [ ] Create `Module` interface with single `Startup()` method

**Files to Create**:
- `cmd/api/bootstrap/application.go`
- `cmd/api/bootstrap/infrastructure.go`
- `cmd/api/bootstrap/registry.go`
- `cmd/api/bootstrap/module.go`

#### 1.2 Implement Messaging Infrastructure (Outbox/Inbox)
**Goal**: Add event reliability with transactional patterns

**Tasks**:
- [ ] Create `messaging` schema migration
- [ ] Implement `event_outbox` and `event_inbox` tables
- [ ] Create outbox processor for background publishing
- [ ] Create inbox store for idempotency checking
- [ ] Add transaction middleware

**Files to Create**:
- `internal/infrastructure/database/migrations/20251024000001_create_messaging_schema.sql`
- `internal/shared/infrastructure/messaging/outbox/processor.go`
- `internal/shared/infrastructure/messaging/outbox/store.go`
- `internal/shared/infrastructure/messaging/outbox/middleware.go`
- `internal/shared/infrastructure/messaging/inbox/store.go`
- `internal/shared/infrastructure/messaging/inbox/middleware.go`

**Migration Script**:
```sql
-- +goose Up
CREATE SCHEMA IF NOT EXISTS messaging;

CREATE TABLE IF NOT EXISTS messaging.event_outbox (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    aggregate_type VARCHAR(255) NOT NULL,
    aggregate_id UUID NOT NULL,
    event_type VARCHAR(255) NOT NULL,
    event_version INT NOT NULL DEFAULT 1,
    payload JSONB NOT NULL,
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    published_at TIMESTAMP NULL,
    published_attempts INT NOT NULL DEFAULT 0,
    last_error TEXT NULL
);

CREATE INDEX idx_outbox_unpublished ON messaging.event_outbox(created_at)
WHERE published_at IS NULL;

CREATE TABLE IF NOT EXISTS messaging.event_inbox (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    message_id VARCHAR(255) UNIQUE NOT NULL,
    handler_name VARCHAR(255) NOT NULL,
    event_type VARCHAR(255) NOT NULL,
    payload JSONB NOT NULL,
    processed_at TIMESTAMP NOT NULL DEFAULT NOW(),
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_inbox_message_id ON messaging.event_inbox(message_id);
```

**Testing**:
- [ ] Unit tests for outbox processor
- [ ] Unit tests for inbox store
- [ ] Integration test for event publishing with rollback
- [ ] Integration test for idempotent processing

---

### Phase 2: Module Migration (Days 3-4)
**Goal**: Migrate existing modules to new bootstrap pattern

#### 2.1 Auth Module (Priority 1)
**Why First**: Foundation for all other modules, most critical

**Tasks**:
- [ ] Create `cmd/api/bootstrap/modules/auth.go`
- [ ] Extract auth initialization from main.go
- [ ] Implement `Startup()` method
- [ ] Register event handlers in module (not main.go)
- [ ] Update to use outbox for event publishing
- [ ] Add unit tests for auth module bootstrap
- [ ] Verify auth endpoints work

**Pattern**:
```go
type AuthModule struct {
    authService *authServices.AuthenticationService
    // other services
}

func (m *AuthModule) Startup(ctx context.Context, app *Application) error {
    // 1. Initialize repositories
    // 2. Register in repository registry
    // 3. Initialize services
    // 4. Register in service registry
    // 5. Initialize handlers
    // 6. Register HTTP routes
    // 7. Register event handlers (module-owned!)
    // 8. Subscribe to outbox events
    return nil
}
```

#### 2.2 Property Module (Priority 2)
**Tasks**:
- [ ] Create `cmd/api/bootstrap/modules/property.go`
- [ ] Extract property initialization
- [ ] Implement module pattern
- [ ] Migrate event handlers to module
- [ ] Add tests

#### 2.3 Owner Module (Priority 3)
**Tasks**:
- [ ] Create `cmd/api/bootstrap/modules/owner.go`
- [ ] Extract owner initialization
- [ ] Implement module pattern
- [ ] Add tests

#### 2.4 Financial Module (Priority 4)
**Tasks**:
- [ ] Create `cmd/api/bootstrap/modules/financial.go`
- [ ] Extract financial initialization
- [ ] Implement module pattern
- [ ] Add tests

#### 2.5 User & Tenant Modules (Priority 5)
**Tasks**:
- [ ] Create `cmd/api/bootstrap/modules/user.go`
- [ ] Create `cmd/api/bootstrap/modules/tenant.go`
- [ ] Extract initialization code
- [ ] Implement module pattern
- [ ] Add tests

#### 2.6 Supporting Modules (Priority 6)
**Modules**: Rental, Maintenance, Tax, Notification, Files, Search, Import, Realtime

**Tasks**:
- [ ] Create bootstrap file for each module
- [ ] Extract initialization
- [ ] Implement module pattern
- [ ] Add tests

---

### Phase 3: Main.go Simplification (Day 5)
**Goal**: Reduce main.go to orchestration only

#### 3.1 Refactor main.go
**Tasks**:
- [ ] Create new simplified main.go
- [ ] Initialize Application struct
- [ ] Start outbox processor
- [ ] Register all modules
- [ ] Call Startup() on each module
- [ ] Remove all module-specific code
- [ ] Keep only: config loading, signal handling, graceful shutdown

**Target Structure**:
```go
func main() {
    // 1. Load configuration
    // 2. Initialize infrastructure (DB, NATS, Redis)
    // 3. Create Application
    // 4. Start outbox processor
    // 5. Register modules
    // 6. Start modules
    // 7. Start server
    // 8. Handle graceful shutdown
}
```

**Target Size**: < 150 lines

#### 3.2 Clean Up
**Tasks**:
- [ ] Remove mock implementations to separate package
- [ ] Remove adapter types to appropriate modules
- [ ] Remove helper functions to bootstrap package
- [ ] Update imports

---

### Phase 4: Testing & Validation (Day 5-6)
**Goal**: Ensure everything works correctly

#### 4.1 Unit Tests
**Tasks**:
- [ ] Test each module's Startup() method
- [ ] Test service registry operations
- [ ] Test repository registry operations
- [ ] Test outbox processor
- [ ] Test inbox idempotency
- [ ] Run `make test-unit` - ensure passing

#### 4.2 Integration Tests
**Tasks**:
- [ ] Test complete application startup
- [ ] Test event publishing with outbox
- [ ] Test event handling with inbox
- [ ] Test module dependencies
- [ ] Test graceful shutdown
- [ ] Run `make test-integration` - ensure passing

#### 4.3 End-to-End Tests
**Tasks**:
- [ ] Test all API endpoints
- [ ] Test authentication flows
- [ ] Test CRUD operations
- [ ] Test event-driven workflows
- [ ] Run `make test-api` - ensure passing

#### 4.4 Performance Testing
**Tasks**:
- [ ] Measure startup time (target: < 3s)
- [ ] Measure event publishing latency (target: < 5ms outbox overhead)
- [ ] Measure memory usage (should be similar to current)
- [ ] Profile CPU usage
- [ ] Check for resource leaks

---

### Phase 5: Documentation & Deployment (Day 6)
**Goal**: Document changes and deploy safely

#### 5.1 Documentation
**Tasks**:
- [ ] Update CLAUDE.md with new architecture
- [ ] Document module creation pattern
- [ ] Document event reliability patterns
- [ ] Update API documentation
- [ ] Create migration guide for developers

#### 5.2 Deployment
**Tasks**:
- [ ] Create feature branch: `refactor/main-go-hybrid-bootstrap`
- [ ] Commit changes incrementally (one phase at a time)
- [ ] Create pull request with detailed description
- [ ] Code review
- [ ] Merge to main
- [ ] Deploy to staging environment
- [ ] Smoke tests in staging
- [ ] Deploy to production
- [ ] Monitor for issues

---

## Success Criteria

### Quantitative Metrics
- ✅ main.go reduced from 1690 to < 150 lines (90% reduction)
- ✅ Module count: ~10-12 modules
- ✅ Test coverage maintained or improved (currently ~75%)
- ✅ Startup time: < 3 seconds
- ✅ Event publishing latency: < 5ms overhead (outbox)
- ✅ Memory usage: ±10% of current
- ✅ Zero failing tests

### Qualitative Metrics
- ✅ Clear separation of concerns
- ✅ Easy to add new modules
- ✅ Testable in isolation
- ✅ Self-contained module initialization
- ✅ Event handlers owned by modules
- ✅ At-least-once event delivery guarantee
- ✅ Idempotent event processing
- ✅ Easier onboarding for new developers

---

## Risk Mitigation

### Risk 1: Breaking Existing Functionality
**Mitigation**:
- Incremental migration (one module at a time)
- Comprehensive test suite running after each module
- Backward compatibility maintained
- Feature flag for new bootstrap system (if needed)

### Risk 2: Event Delivery Issues
**Mitigation**:
- Thorough testing of outbox pattern
- Monitor event publishing metrics
- Implement circuit breakers
- Keep fallback to direct publishing

### Risk 3: Performance Regression
**Mitigation**:
- Benchmark before and after
- Profile memory and CPU usage
- Load testing in staging
- Gradual rollout

### Risk 4: Team Adoption
**Mitigation**:
- Clear documentation
- Code examples for new modules
- Pair programming sessions
- Internal training

---

## Timeline

| Phase | Duration | Days | Status |
|-------|----------|------|--------|
| Phase 1: Foundation | Infrastructure setup | 1-2 | 🔵 Not Started |
| Phase 2: Module Migration | Extract modules | 3-4 | 🔵 Not Started |
| Phase 3: Main.go Simplification | Refactor main | 5 | 🔵 Not Started |
| Phase 4: Testing | Comprehensive testing | 5-6 | 🔵 Not Started |
| Phase 5: Documentation | Docs & deployment | 6 | 🔵 Not Started |

**Total Estimated Time**: 5-6 days

---

## Next Steps

1. ✅ Review and approve this implementation plan
2. ⏩ Create feature branch: `refactor/main-go-hybrid-bootstrap`
3. ⏩ Start Phase 1: Foundation & Infrastructure
4. ⏩ Track progress in `02-progress-tracker.md`

---

## References

- [Main Refactoring Proposal](../../proposals/refactor/main-go-refactoring-proposal.md)
- [EDA Golang Comparison](../../proposals/refactor/eda-golang-comparison.md)
- [Goose Migration Documentation](https://github.com/pressly/goose)
- [NATS JetStream Documentation](https://docs.nats.io/nats-concepts/jetstream)
