# Agency Configuration Portal - Implementation Roadmap

**Version**: 1.0
**Date**: 2025-11-22
**Status**: Ready for Implementation

---

## Overview

This roadmap provides a clear path for implementing the Agency Configuration Portal (Option 2: Modular Configuration Dashboard) with maximum reuse of existing infrastructure. The implementation is broken down into manageable sprints with clear deliverables and dependencies.

## Documentation Structure

Before starting implementation, familiarize yourself with these documents:

### 1. **[REVISED_IMPLEMENTATION_PLAN.md](./REVISED_IMPLEMENTATION_PLAN.md)** ⭐ PRIMARY REFERENCE
- **Use this as your main implementation guide**
- Maximizes reuse of existing infrastructure
- 12-14 weeks total effort (50% reduction from original)
- Complete backend and frontend specifications
- Gap analysis showing what exists vs. what's needed

### 2. **[SCHEDULING_AND_EVENTS_ARCHITECTURE.md](./SCHEDULING_AND_EVENTS_ARCHITECTURE.md)** 🔧 TECHNICAL DEEP-DIVE
- Universal scheduler service design
- NATS event-driven integration
- Outbox/Inbox pattern implementation
- Migration from module-specific to reusable scheduler
- **Critical for notification scheduling features**

### 3. **[QUICK_START.md](./QUICK_START.md)** 🚀 DEVELOPER GUIDE
- Step-by-step implementation instructions
- Code examples and patterns
- Quick reference for common tasks

### 4. **[IMPLEMENTATION_PLAN.md](./IMPLEMENTATION_PLAN.md)** 📚 REFERENCE ONLY
- Original comprehensive plan (superseded by REVISED plan)
- Keep for detailed API specifications and frontend component patterns
- **DO NOT** use for database schema design - use REVISED plan instead

---

## Critical Decisions Already Made

### ✅ Infrastructure Reuse Strategy

**Use Existing:**
- `user_management.team_invitations` table (complete)
- `tenant.tenant_settings` JSONB key-value store (for all configurations)
- `documents_management.brand_settings` table and API (complete)
- `documents_management.templates` table (complete)
- Notification routes and handlers (extend only)
- Payment processing infrastructure (extend only)
- NATS JetStream event bus (fully functional)

**New Tables Needed:**
- `messaging.schedule_definitions` (global schedule templates)
- `messaging.tenant_schedules` (per-tenant schedule instances)
- `messaging.schedule_execution_history` (optional auditing)

**Existing Tables to Reuse:**
- ✅ `messaging.event_outbox` (already exists - reliable event publishing)
- ✅ `messaging.event_inbox` (already exists - idempotent event processing)

**Total New Tables**: 2 required + 1 optional (vs. 5 new schemas in original plan)

### ✅ Event-Driven Architecture

**Pattern**: Outbox/Inbox with NATS JetStream
- Schedules trigger → Events stored in outbox → Published to NATS → Module handlers consume
- Guarantees at-least-once delivery
- Idempotent processing via inbox pattern
- Scalable, asynchronous execution

---

## Implementation Phases

### **Phase 1: Foundation & Scheduling Infrastructure** (Weeks 1-3)

**Goal**: Establish reusable scheduling framework and event-driven infrastructure

#### Sprint 1.1: Database & Domain Models (Week 1)
**Tasks:**
- [ ] Create database migration for scheduling tables in `messaging` schema:
  - `messaging.schedule_definitions`
  - `messaging.tenant_schedules`
  - `messaging.schedule_execution_history` (optional)
  - **Note**: `messaging.event_outbox` and `messaging.event_inbox` already exist!
- [ ] Create domain models:
  - `ScheduleDefinition`
  - `TenantSchedule`
  - `ScheduleTriggeredEvent`
- [ ] Create repositories:
  - `ScheduleDefinitionRepository`
  - `TenantScheduleRepository`
  - `OutboxRepository`
  - `InboxRepository`
- [ ] Seed initial schedule definitions (rent reminders, owner statements, etc.)

**Deliverables:**
- ✅ Database schema ready
- ✅ Domain models implemented
- ✅ Repositories with unit tests
- ✅ Migration files tested in dev environment

**Reference**: [SCHEDULING_AND_EVENTS_ARCHITECTURE.md - Database Schema](./SCHEDULING_AND_EVENTS_ARCHITECTURE.md#database-schema)

#### Sprint 1.2: Universal Scheduler Service (Week 2)
**Tasks:**
- [ ] Implement `UniversalScheduler` service
- [ ] Integrate with `github.com/robfig/cron/v3`
- [ ] Add schedule registration and cron job management
- [ ] Implement outbox event storage
- [ ] Create `OutboxPublisher` background worker
- [ ] Add schedule execution tracking

**Deliverables:**
- ✅ Universal scheduler service operational
- ✅ Outbox publisher running
- ✅ Integration tests passing

**Reference**: [SCHEDULING_AND_EVENTS_ARCHITECTURE.md - Phase 2](./SCHEDULING_AND_EVENTS_ARCHITECTURE.md#phase-2-build-universal-scheduler-service-week-2-3)

#### Sprint 1.3: NATS Integration & Event Handlers (Week 3)
**Tasks:**
- [ ] Add `schedule-events` stream to NATS configuration
- [ ] Implement `InboxProcessor` for idempotent event handling
- [ ] Create base event handler template
- [ ] Add metrics and monitoring
- [ ] Wire up scheduler in `main.go`
- [ ] Create health checks

**Deliverables:**
- ✅ NATS streams configured
- ✅ Event infrastructure operational
- ✅ End-to-end smoke test passing
- ✅ Monitoring dashboards updated

**Reference**: [SCHEDULING_AND_EVENTS_ARCHITECTURE.md - NATS Integration](./SCHEDULING_AND_EVENTS_ARCHITECTURE.md#nats-event-driven-integration)

---

### **Phase 2: Team Management** (Weeks 4-5)

**Goal**: Implement team invitation and role assignment features

#### Sprint 2.1: Backend Extensions (Week 4)
**Tasks:**
- [ ] Verify `team_invitations` table completeness
- [ ] Create/verify team invitation API endpoints:
  - `GET /api/v1/configuration/team/invitations`
  - `POST /api/v1/configuration/team/invitations`
  - `POST /api/v1/configuration/team/invitations/:id/resend`
  - `POST /api/v1/configuration/team/invitations/:id/revoke`
  - `POST /api/v1/configuration/team/invitations/bulk`
- [ ] Implement bulk CSV upload handler
- [ ] Add invitation email notifications
- [ ] Write API tests

**Deliverables:**
- ✅ Team invitation APIs functional
- ✅ Email notifications working
- ✅ API documentation updated

**Reference**: [REVISED_IMPLEMENTATION_PLAN.md - Team Management APIs](./REVISED_IMPLEMENTATION_PLAN.md)

#### Sprint 2.2: Frontend Implementation (Week 5)
**Tasks:**
- [ ] Create configuration module structure
- [ ] Build team invitation components:
  - Team invitation list
  - Invitation form
  - Bulk upload CSV component
  - Status tracking
- [ ] Add i18n translations (EN/FR)
- [ ] Implement service adapters
- [ ] Add Pinia stores
- [ ] Write E2E tests

**Deliverables:**
- ✅ Team invitation UI complete
- ✅ Full translation coverage
- ✅ E2E tests passing

**Reference**: [REVISED_IMPLEMENTATION_PLAN.md - Frontend Components](./REVISED_IMPLEMENTATION_PLAN.md)

---

### **Phase 3: Notification Scheduling** (Weeks 6-8)

**Goal**: Implement automated notification schedules with multi-channel support

#### Sprint 3.1: Notification Configuration Storage (Week 6)
**Tasks:**
- [ ] Design notification config schema for `tenant_settings`
- [ ] Create tenant schedule instances for notification types:
  - Rent reminders
  - Lease renewal reminders
  - Tax payment reminders
- [ ] Implement notification channel config API:
  - Email (existing)
  - SMS (Twilio integration)
  - WhatsApp Business API (Twilio)
- [ ] Store channel credentials securely in `tenant_settings`

**Deliverables:**
- ✅ Notification configs in `tenant_settings`
- ✅ Channel configuration APIs
- ✅ Secure credential storage

**Reference**: [REVISED_IMPLEMENTATION_PLAN.md - Notification Schedules](./REVISED_IMPLEMENTATION_PLAN.md)

#### Sprint 3.2: Notification Event Handlers (Week 7)
**Tasks:**
- [ ] Create `RentReminderHandler` (consumes `schedule.rent_reminder.triggered`)
- [ ] Create `LeaseRenewalHandler` (consumes `schedule.lease_renewal.triggered`)
- [ ] Create `TaxReminderHandler` (consumes `schedule.tax_reminder.triggered`)
- [ ] Implement inbox pattern for each handler
- [ ] Add notification template rendering
- [ ] Implement multi-channel sending logic

**Deliverables:**
- ✅ Event handlers operational
- ✅ Notifications sent successfully
- ✅ Idempotency guaranteed

**Reference**: [SCHEDULING_AND_EVENTS_ARCHITECTURE.md - Phase 4](./SCHEDULING_AND_EVENTS_ARCHITECTURE.md#phase-4-add-notification-schedules-week-4-5)

#### Sprint 3.3: Frontend Notification Configuration UI (Week 8)
**Tasks:**
- [ ] Build notification schedule configuration components
- [ ] Create channel configuration forms (Email, SMS, WhatsApp)
- [ ] Add schedule timing UI (days before, time, timezone)
- [ ] Implement test notification feature
- [ ] Add preview and template editor
- [ ] Complete i18n translations

**Deliverables:**
- ✅ Notification configuration UI complete
- ✅ Test notifications working
- ✅ Full translation coverage

---

### **Phase 4: Financial Scheduler Migration** (Weeks 9-10)

**Goal**: Migrate existing `FinancialScheduler` to universal scheduler

#### Sprint 4.1: Financial Event Handlers (Week 9)
**Tasks:**
- [ ] Create `RecurringInvoiceScheduleHandler`
- [ ] Create `OwnerStatementHandler`
- [ ] Migrate existing `RecurringInvoiceSchedule` data to `TenantSchedule`
- [ ] Test side-by-side with old scheduler
- [ ] Validate invoice generation accuracy

**Deliverables:**
- ✅ Financial handlers operational
- ✅ Data migration successful
- ✅ Parallel testing complete

**Reference**: [SCHEDULING_AND_EVENTS_ARCHITECTURE.md - Phase 3](./SCHEDULING_AND_EVENTS_ARCHITECTURE.md#phase-3-migrate-financial-scheduler-week-3-4)

#### Sprint 4.2: Deprecation & Cleanup (Week 10)
**Tasks:**
- [ ] Switch production to universal scheduler
- [ ] Monitor for issues (1 week)
- [ ] Deprecate `FinancialScheduler`
- [ ] Remove old scheduler code
- [ ] Update documentation

**Deliverables:**
- ✅ Universal scheduler handling all financial schedules
- ✅ Old scheduler removed
- ✅ Documentation updated

---

### **Phase 5: Payment & Agency Settings** (Weeks 11-12)

**Goal**: Complete payment configuration and agency branding features

#### Sprint 5.1: Payment Gateway Configuration (Week 11)
**Tasks:**
- [ ] Design payment gateway config schema for `tenant_settings`
- [ ] Create payment gateway configuration API:
  - Stripe
  - Orange Money
  - Wave
  - MTN Money
  - Bank Transfer
- [ ] Implement gateway activation/deactivation
- [ ] Add test connection feature
- [ ] Secure API key storage

**Deliverables:**
- ✅ Payment gateway APIs complete
- ✅ Secure credential management
- ✅ Test connection working

**Reference**: [REVISED_IMPLEMENTATION_PLAN.md - Payment Configuration](./REVISED_IMPLEMENTATION_PLAN.md)

#### Sprint 5.2: Agency Settings UI (Week 12)
**Tasks:**
- [ ] Extend existing brand settings API if needed
- [ ] Create agency settings components:
  - Company information
  - Logo upload (reuse existing API)
  - Color scheme (reuse existing API)
  - Regional settings (timezone, currency, language)
- [ ] Payment gateway configuration UI
- [ ] Add i18n translations
- [ ] Write E2E tests

**Deliverables:**
- ✅ Agency settings UI complete
- ✅ Payment configuration UI complete
- ✅ Full translation coverage

---

### **Phase 6: Testing & Polish** (Weeks 13-14)

**Goal**: Comprehensive testing, performance optimization, and production readiness

#### Sprint 6.1: Testing & Bug Fixes (Week 13)
**Tasks:**
- [ ] Run full E2E test suite across all UI profiles
- [ ] Performance testing and optimization
- [ ] Accessibility audit (WCAG 2.1 AA)
- [ ] Cross-browser testing (Chrome, Firefox, Safari)
- [ ] Mobile responsiveness testing
- [ ] Load testing (scheduler performance)
- [ ] Fix all critical and high-priority bugs

**Deliverables:**
- ✅ All E2E tests passing
- ✅ Performance targets met
- ✅ Accessibility compliance
- ✅ Bug backlog cleared

#### Sprint 6.2: Documentation & Deployment Prep (Week 14)
**Tasks:**
- [ ] Update API documentation (Swagger/OpenAPI)
- [ ] Create user guides (English & French)
- [ ] Write deployment runbook
- [ ] Create rollback procedures
- [ ] Set up monitoring dashboards
- [ ] Prepare production migrations
- [ ] Conduct security review

**Deliverables:**
- ✅ Complete API documentation
- ✅ User guides ready
- ✅ Deployment plan finalized
- ✅ Production ready

---

## Third-Party Integrations

These integrations are **not included** in the 12-14 week timeline and should be scoped separately:

### SMS & WhatsApp (Twilio)
**Estimated Effort**: 1-2 weeks
- Twilio account setup
- SMS API integration
- WhatsApp Business API integration
- Webhook handling for delivery status
- Testing and certification

### Mobile Money Gateways
**Estimated Effort**: 2-4 weeks per gateway
- **Orange Money**: API integration, webhook handling, testing
- **Wave**: API integration, webhook handling, testing
- **MTN Money**: API integration, webhook handling, testing

**Total Third-Party Integration Effort**: 5-10 weeks (depending on priorities)

---

## Key Development Patterns

### 1. API Development
**Always follow**: [API Guidelines](../../../../CLAUDE-API-GUIDELINES.md)
```go
// Extract tenant context
tenantID, err := presentation.ExtractTenantID(c)

// Use standard response wrappers
presentation.SendSuccessResponse(c, http.StatusOK, "Team invitation created", result)
presentation.SendErrorResponse(c, http.StatusBadRequest, "validation_error", err.Error())
```

### 2. Configuration Storage
**Use existing `tenant.tenant_settings`**:
```sql
INSERT INTO tenant.tenant_settings (tenant_id, setting_key, setting_value)
VALUES (
    '<tenant-id>',
    'notification_schedule_rent_reminder',
    '{"enabled": true, "channels": ["email", "sms"], "days_before": [7, 3, 1]}'::jsonb
);
```

### 3. Schema Organization
**All event-related tables in `messaging` schema:**
- ✅ `messaging.event_outbox` (already exists)
- ✅ `messaging.event_inbox` (already exists)
- 🆕 `messaging.schedule_definitions` (new)
- 🆕 `messaging.tenant_schedules` (new)
- 🆕 `messaging.schedule_execution_history` (new, optional)

### 4. Event-Driven Execution
**Use existing `messaging.event_outbox` and `messaging.event_inbox` tables**:
```go
// In scheduler - store in messaging.event_outbox
outboxEvent := &OutboxEvent{
    TenantID:      tenantID,
    AggregateType: "TenantSchedule",
    AggregateID:   scheduleID,
    EventType:     "schedule.rent_reminder.triggered",
    Payload:       eventJSON,
}
outboxRepo.Create(ctx, outboxEvent)

// In handler - check messaging.event_inbox for idempotency
messageID := event.GetEventID().String()
if inboxRepo.Exists(ctx, messageID, "RentReminderHandler") {
    return nil // Already processed
}
```

### 5. Internationalization
**Always use i18n keys**:
```vue
<template>
  <h1>{{ $t('configuration.teamManagement.title') }}</h1>
</template>
```

```json
// en/configuration.json
{
  "configuration": {
    "teamManagement": {
      "title": "Team Management"
    }
  }
}
```

---

## Testing Strategy

### Unit Tests (Go)
```bash
# Test individual services and domain logic
go test ./internal/shared/infrastructure/scheduler/...
go test ./internal/shared/domain/scheduling/...
```

### Integration Tests (Go)
```bash
# Test database interactions and event flow
make test-integration
```

### API Tests (Go)
```bash
# Test HTTP endpoints
make test-api
```

### Frontend Unit Tests (Vitest)
```bash
cd frontend/maagi-ui
npm run test:unit
```

### E2E Tests (Playwright)
```bash
cd frontend/maagi-ui
npm run test:e2e

# Test specific profiles
npx playwright test tests/e2e/profiles/agency-dashboard.spec.ts
```

---

## Monitoring & Observability

### Metrics to Track

**Scheduler Metrics:**
- Schedule execution count
- Schedule execution duration
- Failed schedule executions
- Outbox queue length
- Event publishing lag

**Notification Metrics:**
- Notifications sent by channel (email, SMS, WhatsApp)
- Notification delivery success rate
- Notification failures by reason

**Performance Metrics:**
- API response times
- Database query performance
- NATS message throughput

### Grafana Dashboards

Update existing dashboards or create new:
- `configs/monitoring/grafana/dashboards/scheduling.json`
- `configs/monitoring/grafana/dashboards/notifications.json`

### Alerting

Set up alerts for:
- Schedule execution failures (>5% failure rate)
- Outbox queue backup (>1000 pending events)
- Event publishing lag (>5 minutes)
- Notification delivery failures (>10% failure rate)

---

## Common Pitfalls & Solutions

### Pitfall 1: Creating New Schema
❌ **Don't**: Create new `configuration_management` schema
✅ **Do**: Use existing `user_management` and `tenant` schemas

### Pitfall 2: Ignoring Existing APIs
❌ **Don't**: Create new brand settings API
✅ **Do**: Use existing `documents_management.brand_settings` API

### Pitfall 3: Direct Service Calls
❌ **Don't**: Call services directly from scheduler
✅ **Do**: Publish events to NATS, handlers consume asynchronously

### Pitfall 4: Missing Idempotency
❌ **Don't**: Process events without deduplication
✅ **Do**: Use inbox pattern to guarantee idempotent processing

### Pitfall 5: Hardcoded Strings
❌ **Don't**: Use hardcoded strings in UI
✅ **Do**: Always use i18n keys with EN/FR translations

---

## Success Criteria

### Phase 1 Success
- [ ] Universal scheduler running with at least one test schedule
- [ ] Outbox publisher processing events successfully
- [ ] NATS events flowing end-to-end
- [ ] Zero data loss in event delivery

### Phase 2 Success
- [ ] Team invitations can be sent and accepted
- [ ] Bulk CSV upload working
- [ ] Email notifications sent for invitations
- [ ] UI available in English and French

### Phase 3 Success
- [ ] Automated rent reminders sent 7, 3, 1 days before due date
- [ ] Multi-channel notifications (email, SMS, WhatsApp) working
- [ ] Schedule timing configurable per tenant
- [ ] No duplicate notifications sent

### Phase 4 Success
- [ ] Recurring invoices generated via universal scheduler
- [ ] Owner statements generated on schedule
- [ ] Old FinancialScheduler completely removed
- [ ] No regression in invoice accuracy

### Phase 5 Success
- [ ] Payment gateways configurable via UI
- [ ] Test connection feature working
- [ ] Agency branding (logo, colors) customizable
- [ ] Regional settings (timezone, currency) configurable

### Phase 6 Success
- [ ] All E2E tests passing (>95% success rate)
- [ ] Page load times <3s (dashboard), <4s (mobile)
- [ ] WCAG 2.1 AA compliance achieved
- [ ] Production deployment successful with zero downtime

---

## Getting Started

### Immediate Next Steps

1. **Read Documentation** (1 day)
   - Review [REVISED_IMPLEMENTATION_PLAN.md](./REVISED_IMPLEMENTATION_PLAN.md)
   - Study [SCHEDULING_AND_EVENTS_ARCHITECTURE.md](./SCHEDULING_AND_EVENTS_ARCHITECTURE.md)
   - Check [QUICK_START.md](./QUICK_START.md) for code examples

2. **Set Up Environment** (1 day)
   ```bash
   # Start dev services
   make dev-services

   # Verify NATS is running
   podman ps | grep nats

   # Check database
   podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db -c "\dn"
   ```

3. **Create First Migration** (Week 1)
   ```bash
   cd internal/infrastructure/database/migrations
   touch 20251123000001_create_schedule_infrastructure.sql
   # Copy SQL from SCHEDULING_AND_EVENTS_ARCHITECTURE.md
   ```

4. **Implement Domain Models** (Week 1)
   ```bash
   mkdir -p internal/shared/domain/scheduling
   touch internal/shared/domain/scheduling/schedule_definition.go
   touch internal/shared/domain/scheduling/tenant_schedule.go
   # Copy code from SCHEDULING_AND_EVENTS_ARCHITECTURE.md
   ```

5. **Start Sprint 1.1** (Week 1)
   - Follow task checklist above
   - Reference architecture documents
   - Write tests as you go
   - Commit frequently

---

## Questions & Support

### Documentation Issues
- Review [README.md](./README.md) for overview
- Check [Gap Analysis](./README.md#gap-analysis-summary)

### Technical Questions
- Consult [SCHEDULING_AND_EVENTS_ARCHITECTURE.md](./SCHEDULING_AND_EVENTS_ARCHITECTURE.md)
- Review existing scheduler: `internal/modules/financial/infrastructure/scheduler/`
- Check NATS event bus: `internal/shared/infrastructure/events/nats_event_bus.go`

### API Guidelines
- Follow [API Guidelines](../../../../CLAUDE-API-GUIDELINES.md)
- Check existing handlers for patterns

---

**Ready to start? Begin with Sprint 1.1: Database & Domain Models**

Good luck! 🚀
