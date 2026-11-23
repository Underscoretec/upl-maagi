# Reusable Scheduling & Event-Driven Notification Architecture

**Version**: 1.0
**Date**: 2025-11-22
**Status**: Architecture Design

---

## Table of Contents

1. [Overview](#overview)
2. [Existing Infrastructure Analysis](#existing-infrastructure-analysis)
3. [Reusable Scheduling Abstraction](#reusable-scheduling-abstraction)
4. [NATS Event-Driven Integration](#nats-event-driven-integration)
5. [Outbox/Inbox Pattern Implementation](#outboxinbox-pattern-implementation)
6. [Migration Strategy](#migration-strategy)
7. [Implementation Guide](#implementation-guide)

---

## Overview

### Current State

**Existing Scheduling Infrastructure:**
- ✅ `FinancialScheduler` in `internal/modules/financial/infrastructure/scheduler/` using `github.com/robfig/cron/v3`
- ✅ `RecurringInvoiceSchedule` domain model for recurring invoice generation
- ✅ NATS JetStream event bus in `internal/shared/infrastructure/events/nats_event_bus.go`
- ✅ Event-aware unit of work pattern

**Problem:**
- Scheduling is module-specific (financial, invoice modules)
- No reusable abstraction for other modules (notifications, owner statements, tax reminders)
- Not event-driven - direct service calls instead of asynchronous events

### Proposed Architecture

**Reusable Scheduling Framework** with:
1. Generic scheduler abstraction (wraps cron)
2. Schedule configuration stored in database
3. Event-driven execution via NATS
4. Outbox/Inbox pattern for reliable event delivery
5. Multi-tenant support with tenant-specific schedules

**Benefits:**
- ✅ Reuse scheduling infrastructure across all modules
- ✅ Event-driven, scalable architecture
- ✅ Reliable message delivery with outbox/inbox pattern
- ✅ Easy to add new scheduled tasks (notifications, reports, reminders)
- ✅ Centralized schedule management UI

---

## Existing Infrastructure Analysis

### 1. Financial Scheduler (Current Implementation)

**Location**: `internal/modules/financial/infrastructure/scheduler/financial_scheduler.go`

```go
type FinancialScheduler struct {
    cron                              *cron.Cron
    recurringInvoiceGenerationService *financialServices.RecurringInvoiceGenerationService
    logger                            sharedDomain.Logger
    jobs                              map[string]cron.EntryID
}

// Schedules jobs using cron expressions
func (s *FinancialScheduler) scheduleJob(name, cronExpr string, job func()) error {
    id, err := s.cron.AddFunc(cronExpr, job)
    // ...
}
```

**Issues:**
- ❌ Tightly coupled to financial module
- ❌ Hardcoded service dependencies
- ❌ No database-driven configuration
- ❌ No event-driven execution
- ❌ No multi-tenant scheduling support

### 2. Recurring Schedule Domain Model

**Location**: `internal/modules/financial/domain/recurring_schedule.go`

```go
type RecurringInvoiceSchedule struct {
    Frequency      RecurringScheduleFrequency  // weekly, monthly, etc.
    StartDate      time.Time
    EndDate        *time.Time
    NextGeneration time.Time
    Status         RecurringScheduleStatus     // active, paused, completed
    MaxOccurrences *int
}
```

**Good Patterns to Reuse:**
- ✅ Frequency types (weekly, monthly, quarterly, annually)
- ✅ Status management (active, paused, completed, cancelled)
- ✅ Next generation calculation
- ✅ Occurrence tracking

### 3. NATS Event Bus (Existing)

**Location**: `internal/shared/infrastructure/events/nats_event_bus.go`

**Already Has:**
- ✅ JetStream integration with streams
- ✅ Event publishing and subscription
- ✅ Consumer groups
- ✅ Event envelope with metadata
- ✅ Distributed tracing support
- ✅ Metrics and monitoring

**Streams Already Configured:**
```go
"financial-events": [
    "invoice.created", "invoice.paid", "payment.completed"
]
"rental-events": [
    "rental.payment.due", "rental.payment.overdue", "rental.lease.expiration_warning"
]
"tenant-events": [
    "tenant.settings.updated", "tenant.configuration.updated"
]
```

---

## Reusable Scheduling Abstraction

### Architecture Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                     Scheduling Framework                         │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌────────────────────────────────────────────────────────┐    │
│  │           Schedule Configuration (Database)             │    │
│  │  - schedule_definitions (global schedule templates)     │    │
│  │  - tenant_schedules (per-tenant schedule instances)     │    │
│  └────────────────────────────────────────────────────────┘    │
│                          │                                       │
│  ┌────────────────────────▼──────────────────────────────┐    │
│  │          Universal Scheduler Service                    │    │
│  │  - Loads schedules from DB                             │    │
│  │  - Manages cron jobs dynamically                       │    │
│  │  - Publishes events when schedules trigger             │    │
│  └────────────────────────────────────────────────────────┘    │
│                          │                                       │
│  ┌────────────────────────▼──────────────────────────────┐    │
│  │              NATS Event Bus                            │    │
│  │  - schedule.triggered (published when cron fires)      │    │
│  │  - Consumed by module-specific handlers                │    │
│  └────────────────────────────────────────────────────────┘    │
│                          │                                       │
│  ┌────────────────────────▼──────────────────────────────┐    │
│  │         Module Event Handlers (Subscribers)            │    │
│  │  - NotificationScheduleHandler                         │    │
│  │  - OwnerStatementHandler                               │    │
│  │  - TaxReminderHandler                                  │    │
│  │  - RecurringInvoiceHandler (migrated)                  │    │
│  └────────────────────────────────────────────────────────┘    │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

### Database Schema

#### 1. Schedule Definitions (Global Templates)

```sql
-- Migration: Create scheduling infrastructure in messaging schema
-- Purpose: Enable reusable scheduling framework with event-driven execution
-- Date: 2025-11-23
-- Pattern: Reuses import module's job tracking patterns

-- +goose Up

-- Create schedule_definitions table (global templates)
CREATE TABLE IF NOT EXISTS messaging.schedule_definitions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Schedule identification
    schedule_type VARCHAR(100) NOT NULL UNIQUE,  -- 'rent_reminder', 'owner_statement', etc.
    name VARCHAR(255) NOT NULL,
    description TEXT,
    category VARCHAR(50) NOT NULL,  -- 'financial', 'notification', 'reporting', 'maintenance'

    -- Event to publish when schedule triggers
    event_type VARCHAR(100) NOT NULL,  -- 'schedule.rent_reminder.triggered'
    event_stream VARCHAR(100) NOT NULL,  -- NATS stream name: 'notification-events'

    -- Default configuration (can be overridden per tenant)
    default_cron_expression VARCHAR(100),  -- '0 9 * * *' (daily at 9am)
    default_enabled BOOLEAN DEFAULT true,
    default_config JSONB DEFAULT '{}',  -- Default parameters

    -- Validation rules
    required_config_fields JSONB DEFAULT '[]',  -- ['property_id', 'amount']
    config_schema JSONB,  -- JSON schema for validation

    -- System flags
    is_system_schedule BOOLEAN DEFAULT false,  -- System schedules can't be deleted
    requires_tenant_config BOOLEAN DEFAULT true,  -- Must be configured per tenant

    -- Metadata
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by UUID REFERENCES user_management.users(id)
);

CREATE INDEX IF NOT EXISTS idx_schedule_definitions_type
    ON messaging.schedule_definitions(schedule_type);
CREATE INDEX IF NOT EXISTS idx_schedule_definitions_category
    ON messaging.schedule_definitions(category);

COMMENT ON TABLE messaging.schedule_definitions IS
    'Global schedule type definitions that can be instantiated per tenant';

-- Seed with initial schedule types
INSERT INTO messaging.schedule_definitions
(schedule_type, name, description, category, event_type, event_stream, default_cron_expression, is_system_schedule)
VALUES
-- Notification schedules
('rent_reminder', 'Rent Payment Reminders', 'Automated rent payment reminder notifications',
 'notification', 'schedule.rent_reminder.triggered', 'notification-events',
 '0 9 * * *', true),  -- Daily at 9am

('lease_renewal_reminder', 'Lease Renewal Reminders', 'Automated lease expiration reminders',
 'notification', 'schedule.lease_renewal.triggered', 'notification-events',
 '0 10 * * *', true),  -- Daily at 10am

-- Financial schedules
('owner_statement_generation', 'Owner Statement Generation', 'Generate monthly owner statements',
 'financial', 'schedule.owner_statement.triggered', 'financial-events',
 '0 6 11,20 * *', true),  -- 11th and 20th at 6am

('recurring_invoice_generation', 'Recurring Invoice Generation', 'Generate recurring invoices',
 'financial', 'schedule.recurring_invoice.triggered', 'financial-events',
 '0 6 * * *', true),  -- Daily at 6am

-- Tax schedules
('tax_payment_reminder', 'Property Tax Payment Reminders', 'Quarterly tax payment reminders',
 'tax', 'schedule.tax_reminder.triggered', 'notification-events',
 '0 9 * * *', true),  -- Daily at 9am

-- Reporting schedules
('daily_operations_report', 'Daily Operations Report', 'Daily operational summary report',
 'reporting', 'schedule.daily_report.triggered', 'reporting-events',
 '0 18 * * *', false);  -- Daily at 6pm

-- Create tenant_schedules table (per-tenant instances)
CREATE TABLE IF NOT EXISTS messaging.tenant_schedules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.organizations(id) ON DELETE CASCADE,
    schedule_definition_id UUID NOT NULL REFERENCES messaging.schedule_definitions(id),

    -- Schedule configuration
    cron_expression VARCHAR(100) NOT NULL,
    timezone VARCHAR(100) DEFAULT 'UTC',

    -- Configuration specific to this tenant instance
    config JSONB NOT NULL DEFAULT '{}',
    /* Example config for rent_reminder:
    {
        "channels": ["email", "sms", "whatsapp"],
        "days_before": [7, 3, 1],
        "time": "09:00",
        "target_audience": "renters",
        "template_id": "uuid..."
    }
    */

    -- Status
    is_active BOOLEAN DEFAULT true,

    -- Execution tracking
    last_run_at TIMESTAMP,
    next_run_at TIMESTAMP,
    last_run_status VARCHAR(20),  -- 'success', 'failed', 'skipped'
    last_error TEXT,
    total_runs INT DEFAULT 0,
    successful_runs INT DEFAULT 0,
    failed_runs INT DEFAULT 0,

    -- Limits
    max_runs INT,  -- Null = unlimited
    start_date TIMESTAMP,
    end_date TIMESTAMP,

    -- Metadata
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by UUID REFERENCES user_management.users(id),
    updated_by UUID REFERENCES user_management.users(id),

    UNIQUE(tenant_id, schedule_definition_id)
);

CREATE INDEX IF NOT EXISTS idx_tenant_schedules_tenant
    ON messaging.tenant_schedules(tenant_id);
CREATE INDEX IF NOT EXISTS idx_tenant_schedules_definition
    ON messaging.tenant_schedules(schedule_definition_id);
CREATE INDEX IF NOT EXISTS idx_tenant_schedules_active
    ON messaging.tenant_schedules(is_active) WHERE is_active = true;
CREATE INDEX IF NOT EXISTS idx_tenant_schedules_next_run
    ON messaging.tenant_schedules(next_run_at) WHERE is_active = true;

-- Composite index for tenant-scoped queries (pattern from import module)
CREATE INDEX IF NOT EXISTS idx_tenant_schedules_tenant_active
    ON messaging.tenant_schedules(tenant_id, is_active);

COMMENT ON TABLE messaging.tenant_schedules IS
    'Per-tenant schedule instances with custom configuration';

-- Create schedule_execution_history table (audit trail with progress tracking)
-- Pattern: Adopts import_jobs progress tracking model
CREATE TABLE IF NOT EXISTS messaging.schedule_execution_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_schedule_id UUID NOT NULL REFERENCES messaging.tenant_schedules(id) ON DELETE CASCADE,

    -- Execution details
    executed_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP,
    status VARCHAR(20) NOT NULL DEFAULT 'triggered',  -- 'triggered', 'processing', 'completed', 'failed'
    duration_ms INT,

    -- Event details
    event_id UUID,  -- NATS event ID published
    event_type VARCHAR(100),

    -- Progress tracking (pattern from import_jobs)
    items_processed INT DEFAULT 0,
    items_successful INT DEFAULT 0,
    items_failed INT DEFAULT 0,

    -- Error tracking (pattern from import_jobs validation_errors)
    error_message TEXT,
    execution_errors JSONB DEFAULT '[]',  -- Detailed errors like import validation_errors

    -- Metadata
    metadata JSONB DEFAULT '{}',

    -- Constraints (pattern from import_jobs)
    CONSTRAINT chk_schedule_execution_status
        CHECK (status IN ('triggered', 'processing', 'completed', 'failed')),

    CONSTRAINT chk_schedule_execution_items
        CHECK (items_processed >= 0 AND items_successful >= 0 AND items_failed >= 0)
);

CREATE INDEX IF NOT EXISTS idx_schedule_history_tenant_schedule
    ON messaging.schedule_execution_history(tenant_schedule_id);
CREATE INDEX IF NOT EXISTS idx_schedule_history_executed_at
    ON messaging.schedule_execution_history(executed_at DESC);
CREATE INDEX IF NOT EXISTS idx_schedule_history_status
    ON messaging.schedule_execution_history(status);

COMMENT ON TABLE messaging.schedule_execution_history IS
    'Execution history with progress tracking (pattern from import_jobs)';

COMMENT ON COLUMN messaging.schedule_execution_history.status IS
    'Execution status: triggered → processing → completed/failed';

COMMENT ON COLUMN messaging.schedule_execution_history.execution_errors IS
    'JSONB array of detailed errors (similar to import_jobs.validation_errors)';

-- +goose Down

-- Drop indexes
DROP INDEX IF EXISTS messaging.idx_schedule_history_status;
DROP INDEX IF EXISTS messaging.idx_schedule_history_executed_at;
DROP INDEX IF EXISTS messaging.idx_schedule_history_tenant_schedule;
DROP INDEX IF EXISTS messaging.idx_tenant_schedules_tenant_active;
DROP INDEX IF EXISTS messaging.idx_tenant_schedules_next_run;
DROP INDEX IF EXISTS messaging.idx_tenant_schedules_active;
DROP INDEX IF EXISTS messaging.idx_tenant_schedules_definition;
DROP INDEX IF EXISTS messaging.idx_tenant_schedules_tenant;
DROP INDEX IF EXISTS messaging.idx_schedule_definitions_category;
DROP INDEX IF EXISTS messaging.idx_schedule_definitions_type;

-- Drop tables
DROP TABLE IF EXISTS messaging.schedule_execution_history;
DROP TABLE IF EXISTS messaging.tenant_schedules;
DROP TABLE IF EXISTS messaging.schedule_definitions;
```

### Domain Model

```go
// File: internal/shared/domain/scheduling/schedule.go
package scheduling

import (
    "time"
    "github.com/robfig/cron/v3"
    sharedDomain "maagi/internal/shared/domain"
)

// ScheduleDefinition represents a global schedule type
type ScheduleDefinition struct {
    ID                     sharedDomain.ID
    ScheduleType           string    // 'rent_reminder', 'owner_statement', etc.
    Name                   string
    Description            string
    Category               string    // 'financial', 'notification', 'reporting'
    EventType              string    // Event to publish: 'schedule.rent_reminder.triggered'
    EventStream            string    // NATS stream: 'notification-events'
    DefaultCronExpression  string
    DefaultEnabled         bool
    DefaultConfig          map[string]interface{}
    RequiredConfigFields   []string
    ConfigSchema           map[string]interface{}
    IsSystemSchedule       bool
    RequiresTenantConfig   bool
}

// TenantSchedule represents a tenant-specific schedule instance
type TenantSchedule struct {
    sharedDomain.AggregateRoot

    ScheduleDefinitionID sharedDomain.ID
    ScheduleDefinition   *ScheduleDefinition  // Loaded via join

    // Configuration
    CronExpression string
    Timezone       string
    Config         map[string]interface{}  // Tenant-specific config

    // Status
    IsActive       bool

    // Execution tracking
    LastRunAt      *time.Time
    NextRunAt      *time.Time
    LastRunStatus  string  // 'success', 'failed', 'skipped'
    LastError      string
    TotalRuns      int
    SuccessfulRuns int
    FailedRuns     int

    // Limits
    MaxRuns    *int
    StartDate  *time.Time
    EndDate    *time.Time
}

// CanRun checks if schedule can execute now
func (s *TenantSchedule) CanRun() bool {
    if !s.IsActive {
        return false
    }

    now := time.Now()

    // Check start/end dates
    if s.StartDate != nil && now.Before(*s.StartDate) {
        return false
    }
    if s.EndDate != nil && now.After(*s.EndDate) {
        return false
    }

    // Check max runs
    if s.MaxRuns != nil && s.TotalRuns >= *s.MaxRuns {
        return false
    }

    // Check next run time
    if s.NextRunAt != nil && now.Before(*s.NextRunAt) {
        return false
    }

    return true
}

// MarkExecuted records successful execution
func (s *TenantSchedule) MarkExecuted(nextRunTime time.Time) {
    now := time.Now()
    s.LastRunAt = &now
    s.NextRunAt = &nextRunTime
    s.LastRunStatus = "success"
    s.LastError = ""
    s.TotalRuns++
    s.SuccessfulRuns++

    // Auto-disable if max runs reached
    if s.MaxRuns != nil && s.TotalRuns >= *s.MaxRuns {
        s.IsActive = false
    }
}

// MarkFailed records failed execution
func (s *TenantSchedule) MarkFailed(err error, nextRunTime time.Time) {
    now := time.Now()
    s.LastRunAt = &now
    s.NextRunAt = &nextRunTime
    s.LastRunStatus = "failed"
    s.LastError = err.Error()
    s.TotalRuns++
    s.FailedRuns++

    // Auto-pause after too many failures
    if s.FailedRuns >= 5 {
        s.IsActive = false
    }
}

// CalculateNextRun calculates next execution time based on cron expression
func (s *TenantSchedule) CalculateNextRun() (time.Time, error) {
    schedule, err := cron.ParseStandard(s.CronExpression)
    if err != nil {
        return time.Time{}, err
    }

    location, err := time.LoadLocation(s.Timezone)
    if err != nil {
        location = time.UTC
    }

    now := time.Now().In(location)
    return schedule.Next(now), nil
}
```

---

## NATS Event-Driven Integration

### Event Flow

```
┌──────────────────┐
│  Cron Scheduler  │ Fires at scheduled time
└────────┬─────────┘
         │
         ▼
┌──────────────────────────────────────────────────────┐
│  Universal Scheduler Service                         │
│  - Checks which tenant schedules should run          │
│  - For each active schedule:                         │
│    1. Verify CanRun()                                │
│    2. Create ScheduleTriggeredEvent                  │
│    3. Store in Outbox table                          │
│    4. Update NextRunAt                               │
└────────┬─────────────────────────────────────────────┘
         │
         ▼
┌──────────────────────────────────────────────────────┐
│  Outbox Publisher (Background Worker)                │
│  - Polls outbox table every 1-5 seconds              │
│  - Publishes events to NATS                          │
│  - Marks as published in outbox                      │
└────────┬─────────────────────────────────────────────┘
         │
         ▼
┌──────────────────────────────────────────────────────┐
│  NATS JetStream                                      │
│  Stream: notification-events, financial-events, etc. │
│  Subject: schedule.{type}.triggered                  │
└────────┬─────────────────────────────────────────────┘
         │
         ▼
┌──────────────────────────────────────────────────────┐
│  Module Event Handlers (Consumers)                   │
│  - RentReminderHandler                               │
│  - OwnerStatementHandler                             │
│  - RecurringInvoiceHandler                           │
│  Each handler:                                       │
│    1. Receives event from NATS                       │
│    2. Stores in Inbox table (idempotency)            │
│    3. Processes business logic                       │
│    4. Marks inbox message as processed               │
└──────────────────────────────────────────────────────┘
```

### Event Definitions

```go
// File: internal/shared/events/schedule_events.go
package events

import (
    "time"
    sharedDomain "maagi/internal/shared/domain"
)

// ScheduleTriggeredEvent is published when a schedule executes
type ScheduleTriggeredEvent struct {
    // Event metadata
    EventID       sharedDomain.ID    `json:"event_id"`
    EventType     string             `json:"event_type"`  // 'schedule.rent_reminder.triggered'
    OccurredAt    time.Time          `json:"occurred_at"`

    // Schedule context
    TenantID              sharedDomain.ID `json:"tenant_id"`
    TenantScheduleID      sharedDomain.ID `json:"tenant_schedule_id"`
    ScheduleType          string          `json:"schedule_type"`  // 'rent_reminder'
    ScheduleCategory      string          `json:"schedule_category"`  // 'notification'

    // Execution context
    ScheduledExecutionTime time.Time             `json:"scheduled_execution_time"`
    ActualExecutionTime    time.Time             `json:"actual_execution_time"`
    Config                 map[string]interface{} `json:"config"`  // Tenant schedule config

    // Tracking
    RunNumber             int  `json:"run_number"`  // Which execution is this (1st, 2nd, etc.)
}

// Implement domain.DomainEvent interface
func (e *ScheduleTriggeredEvent) GetEventID() sharedDomain.ID {
    return e.EventID
}

func (e *ScheduleTriggeredEvent) GetEventType() string {
    return e.EventType
}

func (e *ScheduleTriggeredEvent) GetAggregateID() sharedDomain.ID {
    return e.TenantScheduleID
}

func (e *ScheduleTriggeredEvent) GetAggregateType() string {
    return "TenantSchedule"
}

func (e *ScheduleTriggeredEvent) GetOccurredAt() time.Time {
    return e.OccurredAt
}

func (e *ScheduleTriggeredEvent) GetTenantID() sharedDomain.ID {
    return e.TenantID
}

func (e *ScheduleTriggeredEvent) GetUserID() sharedDomain.ID {
    return sharedDomain.ID{}  // System user
}

func (e *ScheduleTriggeredEvent) GetPayload() interface{} {
    return e
}
```

### NATS Stream Configuration

Add to `configs/events/event_streams.json`:

```json
{
  "version": "1.0",
  "streams": [
    {
      "name": "schedule-events",
      "subjects": [
        "schedule.*.triggered",
        "schedule.*.completed",
        "schedule.*.failed"
      ],
      "description": "Schedule execution events",
      "retention_policy": "interest",
      "max_messages": 100000,
      "max_age_hours": 168,
      "max_message_size_bytes": 1048576
    }
  ],
  "event_types": {
    "schedule.rent_reminder.triggered": {
      "stream": "schedule-events",
      "category": "scheduling",
      "version": "1.0",
      "description": "Published when rent reminder schedule executes"
    },
    "schedule.owner_statement.triggered": {
      "stream": "schedule-events",
      "category": "scheduling",
      "version": "1.0",
      "description": "Published when owner statement generation schedule executes"
    },
    "schedule.recurring_invoice.triggered": {
      "stream": "schedule-events",
      "category": "scheduling",
      "version": "1.0",
      "description": "Published when recurring invoice schedule executes"
    }
  }
}
```

---

## Outbox/Inbox Pattern Implementation

### Using Existing Tables

**✅ The outbox and inbox tables already exist in the `messaging` schema!**

Created by migration: `internal/infrastructure/database/migrations/20251024000001_create_messaging_schema.sql`

#### Existing Outbox Table: `messaging.event_outbox`

**Schema:**
```sql
-- Already exists - DO NOT recreate
CREATE TABLE messaging.event_outbox (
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
```

**Indexes:**
- `idx_outbox_unpublished` - Efficient polling of unpublished events
- `idx_outbox_tenant_aggregate` - Query by tenant and aggregate
- `idx_outbox_failed_attempts` - Monitor failed publishing attempts

#### Existing Inbox Table: `messaging.event_inbox`

**Schema:**
```sql
-- Already exists - DO NOT recreate
CREATE TABLE messaging.event_inbox (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    message_id VARCHAR(255) UNIQUE NOT NULL,
    handler_name VARCHAR(255) NOT NULL,
    event_type VARCHAR(255) NOT NULL,
    payload JSONB NOT NULL,
    processed_at TIMESTAMP NOT NULL DEFAULT NOW(),
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);
```

**Indexes:**
- `idx_inbox_message_handler` - Unique constraint (message_id, handler_name) for idempotency
- `idx_inbox_message_id` - Efficient message_id lookups
- `idx_inbox_tenant_event_type` - Query by tenant and event type
- `idx_inbox_processed_at` - Cleanup of old processed events

### Outbox Publisher Service

```go
// File: internal/shared/infrastructure/events/outbox_publisher.go
package events

import (
    "context"
    "encoding/json"
    "time"
    "maagi/internal/shared/domain"
)

type OutboxPublisher struct {
    eventBus      domain.EventBus  // NATS event bus
    outboxRepo    OutboxRepository
    logger        domain.Logger
    pollInterval  time.Duration
    batchSize     int
    stopChan      chan struct{}
}

func NewOutboxPublisher(
    eventBus domain.EventBus,
    outboxRepo OutboxRepository,
    logger domain.Logger,
) *OutboxPublisher {
    return &OutboxPublisher{
        eventBus:     eventBus,
        outboxRepo:   outboxRepo,
        logger:       logger,
        pollInterval: 2 * time.Second,  // Poll every 2 seconds
        batchSize:    100,
        stopChan:     make(chan struct{}),
    }
}

// Start starts the outbox publisher background worker
func (p *OutboxPublisher) Start(ctx context.Context) error {
    p.logger.Info("Starting outbox publisher")

    ticker := time.NewTicker(p.pollInterval)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            p.logger.Info("Outbox publisher stopped")
            return ctx.Err()

        case <-p.stopChan:
            p.logger.Info("Outbox publisher stopped via stop channel")
            return nil

        case <-ticker.C:
            if err := p.publishPendingEvents(ctx); err != nil {
                p.logger.Error("Failed to publish pending events",
                    domain.Field{Key: "error", Value: err.Error()})
            }
        }
    }
}

// publishPendingEvents publishes all pending outbox events
func (p *OutboxPublisher) publishPendingEvents(ctx context.Context) error {
    // Get pending events from outbox
    events, err := p.outboxRepo.GetPending(ctx, p.batchSize)
    if err != nil {
        return err
    }

    if len(events) == 0 {
        return nil
    }

    p.logger.Info("Publishing outbox events",
        domain.Field{Key: "count", Value: len(events)})

    for _, event := range events {
        if err := p.publishEvent(ctx, event); err != nil {
            p.logger.Error("Failed to publish outbox event",
                domain.Field{Key: "event_id", Value: event.EventID},
                domain.Field{Key: "error", Value: err.Error()})

            // Mark as failed
            p.outboxRepo.MarkFailed(ctx, event.ID, err.Error())
        } else {
            // Mark as published
            p.outboxRepo.MarkPublished(ctx, event.ID)

            p.logger.Info("Outbox event published",
                domain.Field{Key: "event_id", Value: event.EventID},
                domain.Field{Key: "event_type", Value: event.EventType})
        }
    }

    return nil
}

// publishEvent publishes a single outbox event to NATS
func (p *OutboxPublisher) publishEvent(ctx context.Context, event *OutboxEvent) error {
    // Reconstruct domain event from outbox payload
    var payload map[string]interface{}
    if err := json.Unmarshal(event.Payload, &payload); err != nil {
        return err
    }

    domainEvent := &DomainEventImpl{
        EventID:       event.EventID,
        EventType:     event.EventType,
        AggregateID:   event.AggregateID,
        AggregateType: event.AggregateType,
        OccurredAt:    event.CreatedAt,
        TenantID:      event.TenantID,
        Payload:       payload,
    }

    // Publish to NATS
    return p.eventBus.Publish(ctx, domainEvent)
}

// Stop stops the outbox publisher
func (p *OutboxPublisher) Stop() {
    close(p.stopChan)
}
```

### Inbox Processor (Event Handler Wrapper)

```go
// File: internal/shared/infrastructure/events/inbox_processor.go
package events

import (
    "context"
    "encoding/json"
    "maagi/internal/shared/domain"
)

type InboxProcessor struct {
    inboxRepo    InboxRepository
    logger       domain.Logger
    consumerName string
}

func NewInboxProcessor(
    inboxRepo InboxRepository,
    logger domain.Logger,
    consumerName string,
) *InboxProcessor {
    return &InboxProcessor{
        inboxRepo:    inboxRepo,
        logger:       logger,
        consumerName: consumerName,
    }
}

// ProcessWithInbox wraps event handler with inbox pattern for idempotency
func (p *InboxProcessor) ProcessWithInbox(
    ctx context.Context,
    event domain.DomainEvent,
    handler func(context.Context, domain.DomainEvent) error,
) error {
    // Use event ID as message_id (matches existing schema)
    messageID := event.GetEventID().String()
    tenantID := event.GetTenantID()

    // Check if already processed (idempotency)
    exists, err := p.inboxRepo.Exists(ctx, messageID, p.consumerName)
    if err != nil {
        return err
    }

    if exists {
        p.logger.Info("Event already processed (idempotent)",
            domain.Field{Key: "message_id", Value: messageID},
            domain.Field{Key: "consumer", Value: p.consumerName})
        return nil  // Already processed, skip
    }

    // Store in inbox (matches existing messaging.event_inbox schema)
    payloadJSON, _ := json.Marshal(event.GetPayload())
    inboxEvent := &InboxEvent{
        MessageID:    messageID,
        EventType:    event.GetEventType(),
        HandlerName:  p.consumerName,
        TenantID:     tenantID,
        Payload:      payloadJSON,
    }

    if err := p.inboxRepo.Create(ctx, inboxEvent); err != nil {
        // If unique constraint violation, event already exists (race condition)
        if isUniqueViolation(err) {
            p.logger.Info("Event already in inbox (race condition)",
                domain.Field{Key: "message_id", Value: messageID})
            return nil
        }
        return err
    }

    // Execute handler
    if err := handler(ctx, event); err != nil {
        p.logger.Error("Event processing failed",
            domain.Field{Key: "message_id", Value: messageID},
            domain.Field{Key: "error", Value: err.Error()})
        return err
    }

    p.logger.Info("Event processed successfully",
        domain.Field{Key: "message_id", Value: messageID},
        domain.Field{Key: "consumer", Value: p.consumerName})

    return nil
}

func isUniqueViolation(err error) bool {
    // Check if error is PostgreSQL unique constraint violation
    // Implementation depends on DB driver
    return false  // Simplified
}
```

---

## Migration Strategy

### Phase 1: Add Scheduling Infrastructure (Week 1-2)

**Steps:**
1. ✅ Create database migrations for schedule tables
2. ✅ Create domain models (`ScheduleDefinition`, `TenantSchedule`)
3. ✅ Create repositories
4. ✅ Seed initial schedule definitions
5. ✅ Create outbox/inbox tables and services

**Deliverables:**
- Database schema ready
- Domain models implemented
- Repositories tested

### Phase 2: Build Universal Scheduler Service (Week 2-3)

**Steps:**
1. ✅ Create `UniversalSchedulerService`
2. ✅ Implement cron job management
3. ✅ Integrate with outbox pattern
4. ✅ Add NATS event publishing
5. ✅ Create background outbox publisher worker

**Implementation:**

```go
// File: internal/shared/infrastructure/scheduler/universal_scheduler.go
package scheduler

import (
    "context"
    "time"
    "github.com/robfig/cron/v3"
    "maagi/internal/shared/domain"
    "maagi/internal/shared/domain/scheduling"
    "maagi/internal/shared/events"
)

type UniversalScheduler struct {
    cron           *cron.Cron
    scheduleRepo   scheduling.TenantScheduleRepository
    outboxRepo     events.OutboxRepository
    logger         domain.Logger
    jobs           map[string]cron.EntryID
    mu             sync.RWMutex
}

func NewUniversalScheduler(
    scheduleRepo scheduling.TenantScheduleRepository,
    outboxRepo events.OutboxRepository,
    logger domain.Logger,
) *UniversalScheduler {
    c := cron.New(
        cron.WithLocation(time.UTC),
        cron.WithSeconds(),
        cron.WithChain(
            cron.SkipIfStillRunning(cron.DefaultLogger),
            cron.Recover(cron.DefaultLogger),
        ),
    )

    return &UniversalScheduler{
        cron:         c,
        scheduleRepo: scheduleRepo,
        outboxRepo:   outboxRepo,
        logger:       logger,
        jobs:         make(map[string]cron.EntryID),
    }
}

// Start loads all active tenant schedules and starts cron
func (s *UniversalScheduler) Start(ctx context.Context) error {
    s.logger.Info("Starting universal scheduler")

    // Load all active schedules from database
    schedules, err := s.scheduleRepo.GetAllActive(ctx)
    if err != nil {
        return err
    }

    // Register each schedule
    for _, schedule := range schedules {
        if err := s.registerSchedule(schedule); err != nil {
            s.logger.Error("Failed to register schedule",
                domain.Field{Key: "schedule_id", Value: schedule.ID},
                domain.Field{Key: "error", Value: err.Error()})
        }
    }

    // Start cron
    s.cron.Start()
    s.logger.Info("Universal scheduler started",
        domain.Field{Key: "schedules_count", Value: len(schedules)})

    return nil
}

// registerSchedule adds a tenant schedule to cron
func (s *UniversalScheduler) registerSchedule(schedule *scheduling.TenantSchedule) error {
    s.mu.Lock()
    defer s.mu.Unlock()

    jobKey := schedule.ID.String()

    // Remove existing job if present
    if existingID, exists := s.jobs[jobKey]; exists {
        s.cron.Remove(existingID)
        delete(s.jobs, jobKey)
    }

    // Parse cron expression
    _, err := cron.ParseStandard(schedule.CronExpression)
    if err != nil {
        return err
    }

    // Add cron job
    entryID, err := s.cron.AddFunc(schedule.CronExpression, func() {
        s.executeSchedule(context.Background(), schedule)
    })

    if err != nil {
        return err
    }

    s.jobs[jobKey] = entryID
    s.logger.Info("Schedule registered",
        domain.Field{Key: "schedule_id", Value: schedule.ID},
        domain.Field{Key: "cron", Value: schedule.CronExpression})

    return nil
}

// executeSchedule executes a tenant schedule and publishes event
func (s *UniversalScheduler) executeSchedule(ctx context.Context, schedule *scheduling.TenantSchedule) {
    s.logger.Info("Executing schedule",
        domain.Field{Key: "schedule_id", Value: schedule.ID},
        domain.Field{Key: "tenant_id", Value: schedule.TenantID})

    // Check if can run
    if !schedule.CanRun() {
        s.logger.Info("Schedule cannot run",
            domain.Field{Key: "schedule_id", Value: schedule.ID},
            domain.Field{Key: "is_active", Value: schedule.IsActive})
        return
    }

    // Create event
    event := &events.ScheduleTriggeredEvent{
        EventID:                domain.NewID(),
        EventType:              schedule.ScheduleDefinition.EventType,
        OccurredAt:             time.Now(),
        TenantID:               schedule.TenantID,
        TenantScheduleID:       schedule.ID,
        ScheduleType:           schedule.ScheduleDefinition.ScheduleType,
        ScheduleCategory:       schedule.ScheduleDefinition.Category,
        ScheduledExecutionTime: *schedule.NextRunAt,
        ActualExecutionTime:    time.Now(),
        Config:                 schedule.Config,
        RunNumber:              schedule.TotalRuns + 1,
    }

    // Store in outbox (transactional)
    if err := s.storeInOutbox(ctx, event); err != nil {
        s.logger.Error("Failed to store event in outbox",
            domain.Field{Key: "schedule_id", Value: schedule.ID},
            domain.Field{Key: "error", Value: err.Error()})

        // Mark schedule as failed
        nextRun, _ := schedule.CalculateNextRun()
        schedule.MarkFailed(err, nextRun)
        s.scheduleRepo.Update(ctx, schedule)
        return
    }

    // Update schedule
    nextRun, _ := schedule.CalculateNextRun()
    schedule.MarkExecuted(nextRun)

    if err := s.scheduleRepo.Update(ctx, schedule); err != nil {
        s.logger.Error("Failed to update schedule",
            domain.Field{Key: "schedule_id", Value: schedule.ID},
            domain.Field{Key: "error", Value: err.Error()})
    }

    s.logger.Info("Schedule executed successfully",
        domain.Field{Key: "schedule_id", Value: schedule.ID},
        domain.Field{Key: "next_run", Value: nextRun})
}

// storeInOutbox stores event in outbox table
func (s *UniversalScheduler) storeInOutbox(ctx context.Context, event *events.ScheduleTriggeredEvent) error {
    payloadJSON, err := json.Marshal(event)
    if err != nil {
        return err
    }

    outboxEvent := &events.OutboxEvent{
        EventID:       event.EventID,
        EventType:     event.EventType,
        EventStream:   "schedule-events",
        EventSubject:  event.EventType,  // e.g., 'schedule.rent_reminder.triggered'
        Payload:       payloadJSON,
        TenantID:      event.TenantID,
        AggregateID:   event.TenantScheduleID,
        AggregateType: "TenantSchedule",
        Status:        "pending",
    }

    return s.outboxRepo.Create(ctx, outboxEvent)
}
```

### Phase 3: Migrate Financial Scheduler (Week 3-4)

**Steps:**
1. ✅ Create schedule definition for `recurring_invoice_generation`
2. ✅ Migrate existing `RecurringInvoiceSchedule` data to `TenantSchedule`
3. ✅ Create event handler for `schedule.recurring_invoice.triggered`
4. ✅ Test side-by-side with old scheduler
5. ✅ Deprecate `FinancialScheduler`

**Event Handler:**

```go
// File: internal/modules/financial/infrastructure/events/recurring_invoice_schedule_handler.go
package events

import (
    "context"
    "maagi/internal/shared/domain"
    "maagi/internal/shared/events"
    "maagi/internal/shared/infrastructure/events"
    financialServices "maagi/internal/modules/financial/application/services"
)

type RecurringInvoiceScheduleHandler struct {
    invoiceService     *financialServices.RecurringInvoiceGenerationService
    inboxProcessor     *events.InboxProcessor
    logger             domain.Logger
}

func NewRecurringInvoiceScheduleHandler(
    invoiceService *financialServices.RecurringInvoiceGenerationService,
    inboxRepo events.InboxRepository,
    logger domain.Logger,
) *RecurringInvoiceScheduleHandler {
    return &RecurringInvoiceScheduleHandler{
        invoiceService: invoiceService,
        inboxProcessor: events.NewInboxProcessor(inboxRepo, logger, "RecurringInvoiceHandler"),
        logger:         logger,
    }
}

// Handle processes schedule.recurring_invoice.triggered event
func (h *RecurringInvoiceScheduleHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
    // Wrap with inbox pattern for idempotency
    return h.inboxProcessor.ProcessWithInbox(ctx, event, h.processEvent)
}

func (h *RecurringInvoiceScheduleHandler) processEvent(ctx context.Context, event domain.DomainEvent) error {
    // Cast to ScheduleTriggeredEvent
    scheduleEvent, ok := event.(*events.ScheduleTriggeredEvent)
    if !ok {
        return domain.NewDomainError("invalid_event", "Expected ScheduleTriggeredEvent")
    }

    h.logger.Info("Processing recurring invoice schedule trigger",
        domain.Field{Key: "tenant_id", Value: scheduleEvent.TenantID},
        domain.Field{Key: "schedule_id", Value: scheduleEvent.TenantScheduleID})

    // Generate scheduled invoices for this tenant
    result, err := h.invoiceService.GenerateScheduledInvoices(ctx, scheduleEvent.TenantID)
    if err != nil {
        return err
    }

    h.logger.Info("Recurring invoices generated",
        domain.Field{Key: "tenant_id", Value: scheduleEvent.TenantID},
        domain.Field{Key: "generated", Value: result.SuccessfulGenerated},
        domain.Field{Key: "failed", Value: result.FailedGenerated})

    return nil
}

// Subscribe to NATS events
func (h *RecurringInvoiceScheduleHandler) Subscribe(eventBus domain.EventBus) error {
    return eventBus.Subscribe("schedule.recurring_invoice.triggered", h)
}
```

### Phase 4: Add Notification Schedules (Week 4-5)

**Steps:**
1. ✅ Create schedule definitions for notification types
2. ✅ Create notification schedule event handlers
3. ✅ Build UI for schedule configuration
4. ✅ Test end-to-end

---

## Implementation Guide

### Step 1: Database Setup

```bash
# Create migrations
cd internal/infrastructure/database/migrations

# Create schedule tables
touch 20251123000001_create_schedule_infrastructure.sql

# Copy SQL from "Database Schema" section above
```

### Step 2: Domain Models

```bash
# Create scheduling domain package
mkdir -p internal/shared/domain/scheduling

# Create files
touch internal/shared/domain/scheduling/schedule_definition.go
touch internal/shared/domain/scheduling/tenant_schedule.go
touch internal/shared/domain/scheduling/repositories.go
```

### Step 3: Event Infrastructure

```bash
# Create event outbox/inbox
touch internal/shared/infrastructure/events/outbox_publisher.go
touch internal/shared/infrastructure/events/inbox_processor.go
touch internal/shared/infrastructure/events/outbox_repository.go
touch internal/shared/infrastructure/events/inbox_repository.go

# Create schedule events
touch internal/shared/events/schedule_events.go
```

### Step 4: Universal Scheduler

```bash
# Create universal scheduler
mkdir -p internal/shared/infrastructure/scheduler
touch internal/shared/infrastructure/scheduler/universal_scheduler.go
```

### Step 5: Wire Everything Together

```go
// File: cmd/api/main.go - Updated initialization

func main() {
    // ... existing setup ...

    // Create outbox/inbox repositories
    outboxRepo := events.NewPostgresOutboxRepository(db, logger)
    inboxRepo := events.NewPostgresInboxRepository(db, logger)

    // Create schedule repository
    scheduleRepo := scheduling.NewPostgresScheduleRepository(db, logger)

    // Create universal scheduler
    universalScheduler := scheduler.NewUniversalScheduler(
        scheduleRepo,
        outboxRepo,
        logger,
    )

    // Start universal scheduler
    go universalScheduler.Start(context.Background())

    // Start outbox publisher
    outboxPublisher := events.NewOutboxPublisher(natsEventBus, outboxRepo, logger)
    go outboxPublisher.Start(context.Background())

    // Subscribe event handlers
    recurringInvoiceHandler := financialEvents.NewRecurringInvoiceScheduleHandler(
        recurringInvoiceService,
        inboxRepo,
        logger,
    )
    recurringInvoiceHandler.Subscribe(natsEventBus)

    // ... start HTTP server ...
}
```

---

## Benefits Summary

✅ **Reusable** - One scheduling framework for all modules
✅ **Event-Driven** - Asynchronous, scalable architecture
✅ **Reliable** - Outbox/Inbox pattern ensures no message loss
✅ **Multi-Tenant** - Each tenant has isolated schedules
✅ **Observable** - Full audit trail and execution history
✅ **Configurable** - Database-driven schedule configuration
✅ **Extensible** - Easy to add new schedule types
✅ **Idempotent** - Inbox pattern prevents duplicate processing

---

**Next Steps:**
1. Review this architecture with the team
2. Create database migrations
3. Implement universal scheduler service
4. Migrate financial scheduler
5. Add notification schedules
6. Build configuration UI

