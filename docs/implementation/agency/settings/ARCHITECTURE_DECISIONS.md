# Architecture Decisions - Agency Configuration Portal

**Document Purpose**: Records key architectural and design decisions made during implementation
**Last Updated**: 2025-11-22
**Status**: Living Document

---

## Table of Contents

1. [ADR-001: Tenant Isolation for Schedule Definitions](#adr-001-tenant-isolation-for-schedule-definitions)
2. [ADR-002: Event-Driven Architecture with Outbox Pattern](#adr-002-event-driven-architecture-with-outbox-pattern)
3. [ADR-003: Cron Scheduler Integration](#adr-003-cron-scheduler-integration)
4. [ADR-004: Calendar Events with Occurrence Type](#adr-004-calendar-events-with-occurrence-type)

---

## ADR-001: Tenant Isolation for Schedule Definitions

**Date**: 2025-11-22
**Status**: ✅ Accepted
**Deciders**: Backend Team
**Tags**: `multi-tenancy`, `security`, `api-design`

### Context

In the Agency Configuration Portal, we have two primary data models:
- **Schedule Definitions**: Global templates for schedule types (e.g., `rent_reminder`, `lease_expiry_notice`)
- **Tenant Schedules**: Tenant-specific schedule instances created from definitions

We needed to decide whether Schedule Definition endpoints should be tenant-isolated.

### Decision

**Schedule Definition endpoints are NOT tenant-isolated.**

| Endpoint | Method | Tenant Isolated? | Rationale |
|----------|--------|------------------|-----------|
| `GET /api/v1/schedules/definitions` | GET | ❌ No | Global catalog |
| `GET /api/v1/schedules/definitions/:type` | GET | ❌ No | Template discovery |
| `POST /api/v1/schedules` | POST | ✅ Yes | Creates tenant data |
| `GET /api/v1/schedules` | GET | ✅ Yes | Returns tenant data |
| `GET /api/v1/schedules/:id` | GET | ✅ Yes | Returns tenant data |
| `PUT /api/v1/schedules/:id` | PUT | ✅ Yes | Modifies tenant data |
| `DELETE /api/v1/schedules/:id` | DELETE | ✅ Yes | Deletes tenant data |

### Rationale

#### Why Schedule Definitions Are NOT Tenant-Isolated

1. **System-Wide Templates**
   - Schedule definitions are global templates seeded during database migrations
   - Same set of schedule types available to all tenants
   - Reduces duplication and simplifies maintenance

2. **No Sensitive Data**
   - Definitions contain only:
     - Schedule type name (e.g., "rent_reminder")
     - Event type (e.g., "notification.rent.reminder")
     - Configuration schema (field definitions, validation rules)
     - Available channels (email, SMS, WhatsApp)
   - No tenant-specific information stored

3. **Template Discovery**
   - Tenants need to see available schedule types before creating schedules
   - Acts as a "menu" or "catalog" of options
   - Similar to product catalogs, notification type lists, etc.

4. **Read-Only Access**
   - API provides read-only access to definitions
   - Only system administrators can add new schedule types (via migrations)
   - Tenants cannot modify global definitions

5. **Authentication Still Required**
   - Both endpoints require valid authentication token
   - Prevents unauthorized access to the catalog
   - User must be logged in to view available schedules

#### Why Tenant Schedules ARE Tenant-Isolated

1. **Contains Tenant Data**
   - Actual schedule configurations (cron expressions, recipients, settings)
   - Tenant-specific customizations
   - Execution history and statistics

2. **Privacy & Security**
   - Tenant A cannot see Tenant B's schedules
   - Prevents data leakage between tenants
   - Enforces strict multi-tenancy boundaries

3. **Data Segregation**
   - Uses `FindByIDAndTenant()` for all read operations
   - Validates `tenant_id` on all write operations
   - Prevents cross-tenant access

### Architecture Analogy

Think of the system like a restaurant menu application:

| Component | Example | Tenant-Isolated? |
|-----------|---------|------------------|
| **Menu Items** (Schedule Definitions) | "Burger, Pizza, Salad" | ❌ No - Everyone sees the same menu |
| **Customer Orders** (Tenant Schedules) | "Customer A ordered Burger with extra cheese" | ✅ Yes - Private to that customer |

### Database Schema

```sql
-- Schedule Definitions (Global)
messaging.schedule_definitions
  - id (UUID)
  - schedule_type (VARCHAR) -- 'rent_reminder', 'lease_expiry_notice'
  - name (VARCHAR)
  - description (TEXT)
  - category (VARCHAR) -- 'notification', 'financial', 'reporting'
  - event_type (VARCHAR)
  - event_stream (VARCHAR)
  - is_active (BOOLEAN)
  - config_schema (JSONB) -- Defines available configuration options
  - available_channels (TEXT[]) -- ['email', 'sms', 'whatsapp']
  - created_at (TIMESTAMP)
  - updated_at (TIMESTAMP)

-- Tenant Schedules (Tenant-Isolated)
messaging.tenant_schedules
  - id (UUID)
  - tenant_id (UUID) ⚡ Tenant isolation field
  - schedule_definition_id (UUID FK)
  - name (VARCHAR)
  - cron_expression (VARCHAR)
  - timezone (VARCHAR)
  - status (VARCHAR) -- 'active', 'paused', 'completed'
  - config (JSONB) -- Tenant-specific configuration
  - next_run_at (TIMESTAMP)
  - last_run_at (TIMESTAMP)
  - created_by (UUID)
  - created_at (TIMESTAMP)
  - updated_at (TIMESTAMP)
```

### Security Considerations

**Is this secure?** ✅ Yes

| Security Aspect | Implementation | Status |
|----------------|----------------|--------|
| Authentication | Both endpoints require valid JWT token | ✅ Enforced |
| Authorization | User must have `schedules:read` permission | ✅ Enforced |
| No Sensitive Data | Definitions contain only template metadata | ✅ Safe |
| Read-Only Access | No CREATE/UPDATE/DELETE on definitions via API | ✅ Protected |
| Tenant Data Isolated | All tenant schedules require tenant_id match | ✅ Enforced |

**Attack Vector Analysis:**

❌ **Can Tenant A access Tenant B's schedules?**
No - All tenant schedule endpoints use `FindByIDAndTenant()` which enforces tenant isolation.

❌ **Can tenants modify global definitions?**
No - API provides read-only access. Only system admins via migrations can modify.

❌ **Can unauthenticated users see definitions?**
No - Both endpoints require authentication token.

✅ **Can tenants see what schedule types exist?**
Yes - This is by design and necessary for template discovery.

### Code Evidence

**Schedule Definition Handler** (No Tenant Isolation):
```go
// internal/shared/interfaces/http/scheduling/handlers/schedule_definition_handler.go

func (h *ScheduleDefinitionHandler) ListDefinitions(c *gin.Context) {
    // ✅ Requires authentication
    _, exists := c.Get("user_id")
    if !exists {
        return Unauthorized
    }

    // ❌ No tenant filter applied - returns ALL global definitions
    filter := &scheduling.ScheduleDefinitionFilter{}

    if category != "" {
        cat := scheduling.ScheduleCategory(category)
        filter.Category = &cat
    }

    definitions, err := h.scheduleDefRepo.FindAll(ctx, filter)

    // Returns: All global schedule definition templates
}
```

**Tenant Schedule Handler** (Tenant Isolated):
```go
// internal/shared/interfaces/http/scheduling/handlers/tenant_schedule_handler.go

func (h *TenantScheduleHandler) CreateSchedule(c *gin.Context) {
    // ✅ Extract tenant context
    tenantID, exists := c.Get("tenant_id")
    if !exists {
        return Unauthorized
    }

    // ✅ Tenant isolation enforced - only creates for this tenant
    serviceReq := services.CreateScheduleRequest{
        TenantID:       tenantID.(domain.ID),
        DefinitionID:   definitionID,
        Name:           req.Name,
        CronExpression: req.CronExpression,
        // ... other fields
    }

    schedule, err := h.schedulerService.CreateSchedule(ctx, serviceReq)
}

func (h *TenantScheduleHandler) GetSchedule(c *gin.Context) {
    tenantID, _ := c.Get("tenant_id")
    scheduleID, _ := domain.ParseID(c.Param("id"))

    // ✅ Tenant isolation enforced at repository level
    schedule, err := h.tenantScheduleRepo.FindByIDAndTenant(ctx, scheduleID, tenantID)

    // Returns: Schedule ONLY if it belongs to this tenant
}
```

### Alternative Design Considered

**Option: Tenant-Specific Definitions**

We considered allowing tenants to create custom schedule definitions:

```sql
messaging.schedule_definitions:
  + tenant_id (UUID, NULLABLE)

Global definitions: tenant_id = NULL (available to all tenants)
Custom definitions: tenant_id = specific tenant (only that tenant sees it)

Query: WHERE (tenant_id = $1 OR tenant_id IS NULL)
```

**Why We Rejected This:**

1. ❌ **Complexity**: Adds complexity to queries, migrations, and UI
2. ❌ **Maintenance**: Hard to maintain global definitions when some are custom
3. ❌ **Limited Value**: Most tenants use the same notification types
4. ❌ **Code Duplication**: Each tenant would recreate similar definitions
5. ❌ **Migration Overhead**: Need to sync global definitions to all tenants

**When This Might Be Needed:**

- If tenants need completely custom schedule types not applicable to others
- If different tenants have different regulatory requirements
- If the system evolves to support tenant-specific event streams

For now, the simpler global catalog approach is sufficient.

### Consequences

**Positive:**

✅ Simple, clean API design
✅ Reduced database storage (one definition vs. thousands)
✅ Easier system maintenance and upgrades
✅ Faster template discovery (no tenant filtering needed)
✅ Follows SaaS best practices (shared schema, isolated data)

**Negative:**

❌ Tenants cannot create fully custom schedule types
❌ All tenants see the same schedule type catalog
❌ Global definitions require migrations to add new types

**Mitigation:**

- Tenant customization happens at the **schedule instance level** (config, cron, channels)
- Rich configuration schema allows extensive tenant-specific behavior
- Future: Could add tenant-specific definitions if demand arises

### Follow-Up Actions

- [ ] Document API endpoints with tenant isolation markers in OpenAPI spec
- [ ] Add tenant isolation tests to handler test suite
- [ ] Create security audit checklist for multi-tenant endpoints
- [x] Document decision in ARCHITECTURE_DECISIONS.md

### References

- `internal/shared/interfaces/http/scheduling/handlers/schedule_definition_handler.go`
- `internal/shared/interfaces/http/scheduling/handlers/tenant_schedule_handler.go`
- `internal/shared/domain/scheduling/schedule_definition.go`
- `internal/shared/domain/scheduling/tenant_schedule.go`
- Database migrations: `20251122000001_create_scheduling_infrastructure.sql`

---

## ADR-002: Event-Driven Architecture with Outbox Pattern

**Date**: 2025-11-22
**Status**: ✅ Accepted
**Deciders**: Backend Team
**Tags**: `event-driven`, `reliability`, `nats`, `messaging`

### Context

The scheduling system needs to:
1. Publish domain events when schedules are created/updated/deleted
2. Trigger scheduled notifications at specific times
3. Ensure reliable event delivery even if NATS is temporarily unavailable
4. Track event processing and handle failures

### Decision

**Implement event-driven architecture using the Outbox Pattern with NATS JetStream.**

### Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                     Event Flow                               │
└─────────────────────────────────────────────────────────────┘

1. API Handler → Service → Outbox Publisher
   POST /schedules → CreateSchedule() → PublishEvent()
                                            ↓
2. Outbox Table (Transactional)
   INSERT into messaging.event_outbox
   {
     event_type: "ScheduleCreated",
     event_data: {...},
     stream_name: "schedule-events",
     status: "pending"
   }
                                            ↓
3. Background Worker (polls every 5s)
   FindPending() → Batch(100) → PublishToNATS()
                                            ↓
4. NATS JetStream
   Publishes to stream → Subscribers consume
                                            ↓
5. Event Handlers
   ScheduleEventHandler → HandleScheduleCreated()
                       → RegisterJob(cron)
```

### Rationale

**Why Outbox Pattern?**

1. **Transactional Guarantees**
   - Event persistence happens in same transaction as business logic
   - No lost events if NATS is down
   - At-least-once delivery semantics

2. **Resilience**
   - Events survive application crashes
   - Automatic retry on NATS failures (max 5 attempts)
   - Background worker restarts automatically

3. **Debugging**
   - Full audit trail of all events
   - Easy to inspect failed events
   - Can replay events if needed

4. **Performance**
   - Async processing doesn't block API responses
   - Batch processing (100 events per poll)
   - Configurable poll interval (default 5s)

**Why NATS JetStream?**

1. Already integrated in MAAGI infrastructure
2. Persistent streams with guaranteed delivery
3. Built-in message deduplication
4. Horizontal scalability

### Implementation Details

**Outbox Table Schema:**
```sql
messaging.event_outbox (
  id UUID PRIMARY KEY,
  aggregate_type VARCHAR(100),
  aggregate_id UUID,
  event_type VARCHAR(255),
  event_data JSONB,
  stream_name VARCHAR(100),
  subject VARCHAR(255),
  status VARCHAR(50) DEFAULT 'pending',
  retry_count INTEGER DEFAULT 0,
  error_message TEXT,
  created_at TIMESTAMP,
  published_at TIMESTAMP,
  failed_at TIMESTAMP
)

CREATE INDEX idx_outbox_status_created
  ON messaging.event_outbox(status, created_at);
```

**Background Worker:**
- Polls outbox table every 5 seconds
- Fetches up to 100 pending events
- Publishes to NATS in batches
- Updates status to 'published' or increments retry_count
- Max 5 retry attempts before marking as 'failed'

**Event Types:**
- `ScheduleCreatedEvent`
- `ScheduleUpdatedEvent`
- `SchedulePausedEvent`
- `ScheduleResumedEvent`
- `ScheduleDeletedEvent`
- `ScheduleTriggeredEvent`
- `ExecutionStartedEvent`
- `ExecutionCompletedEvent`
- `ExecutionFailedEvent`

### Consequences

**Positive:**

✅ Guaranteed event delivery
✅ Decoupled system components
✅ Easy to add new event subscribers
✅ Full audit trail
✅ Resilient to NATS outages

**Negative:**

❌ Additional database table to maintain
❌ Background worker adds operational complexity
❌ Eventual consistency (slight delay in event processing)

### Monitoring

- Track outbox table size
- Monitor event processing lag
- Alert on high retry counts
- Dashboard for failed events

### References

- `internal/shared/infrastructure/events/outbox_publisher.go`
- `internal/shared/infrastructure/events/postgres_outbox_repository.go`
- `internal/shared/application/events/schedule_event_handler.go`

---

## ADR-003: Cron Scheduler Integration

**Date**: 2025-11-22
**Status**: ✅ Accepted
**Deciders**: Backend Team
**Tags**: `scheduling`, `cron`, `robfig`

### Context

Need to execute schedules at specific times (daily, weekly, custom cron expressions) with:
- Timezone support
- Dynamic job registration (add/remove jobs at runtime)
- Recovery after server restarts
- Thread-safe operations

### Decision

**Use robfig/cron/v3 library with custom integration layer.**

### Rationale

1. **Battle-Tested Library**
   - Widely used in Go ecosystem
   - Supports standard cron syntax
   - Built-in timezone handling

2. **Second Precision**
   - Supports 6-field cron expressions
   - More flexible than minute-precision

3. **Dynamic Job Management**
   - Add/remove jobs at runtime
   - Update job schedules without restart

4. **Recovery Support**
   - `RecoverJobs()` method re-registers all active schedules on startup
   - Prevents missed executions after deployment

### Implementation

**Cron Scheduler Wrapper:**
```go
type CronSchedulerImpl struct {
    cron     *cron.Cron
    jobs     map[domain.ID]cron.EntryID
    executor ScheduleExecutor
    mu       sync.RWMutex
}

// Thread-safe operations
func RegisterJob(scheduleID, cronExpr, timezone)
func UnregisterJob(scheduleID)
func UpdateJob(scheduleID, cronExpr, timezone)
func IsRegistered(scheduleID) bool
```

**Execution Flow:**
```
Cron fires → ScheduleExecutor.ExecuteSchedule()
          → Creates ScheduleExecution record
          → Publishes ScheduleTriggeredEvent
          → NotificationHandler processes event
```

### Consequences

**Positive:**

✅ Reliable cron execution
✅ Timezone-aware scheduling
✅ Dynamic job updates
✅ Thread-safe operations

**Negative:**

❌ In-memory job registry (lost on crash, but recoverable)
❌ Single-node execution (need distributed lock for multi-instance)

### Future Considerations

- Add distributed locking for multi-instance deployments
- Consider event-based scheduling as alternative to cron

### References

- `internal/shared/infrastructure/scheduler/cron_scheduler.go`
- `internal/shared/infrastructure/scheduler/schedule_executor.go`

---

## ADR-004: Calendar Events with Occurrence Type

**Date**: 2025-11-23
**Status**: ✅ Accepted
**Deciders**: Backend Team
**Tags**: `calendar-events`, `scheduling`, `architecture`, `one-time-events`

### Context

The initial scheduling system was designed for **recurring cron-based schedules** (hourly notifications, daily reminders, etc.). However, calendar events have different requirements:

1. **One-time events**: "Interview with John Doe on Nov 25 at 2 PM" - happens once
2. **Recurring calendar events**: "Team standup every Monday at 9 AM" - repeats on schedule
3. **Specific date/time**: Calendar events need exact start/end times, not just cron expressions
4. **Calendar queries**: Need to query events by date range for calendar view display

**The Problem:**
- Cron expressions cannot represent "run once at specific date/time"
- Current system requires cron_expression (NOT NULL), making one-time events impossible
- No clear way to differentiate between recurring schedules and one-time events

**Real-World Examples:**

| Type | Example | Current Support? |
|------|---------|-----------------|
| One-time calendar event | Interview on Nov 25, 2 PM | ❌ No |
| Recurring calendar event | Weekly team meeting, Mondays 9 AM | ✅ Yes (with cron) |
| One-time notification | Lease expiry on Dec 31, 2025 | ❌ No |
| Recurring notification | Monthly rent reminder, 1st at 9 AM | ✅ Yes (with cron) |

### Decision

**Add an explicit `occurrence_type` field to distinguish one-time from recurring events.**

```sql
ALTER TABLE messaging.tenant_schedules
ADD COLUMN occurrence_type VARCHAR(20) DEFAULT 'recurring'
CHECK (occurrence_type IN ('one_time', 'recurring'));
```

**Architecture:**

| occurrence_type | is_calendar_event | Uses cron_expression? | Uses event_start_time? | Cron Registration? |
|----------------|-------------------|---------------------|----------------------|-------------------|
| `one_time` | `true` | No (placeholder) | ✅ Required | ❌ No |
| `one_time` | `false` | No (placeholder) | ✅ Required | ❌ No |
| `recurring` | `true` | ✅ Required | Optional | ✅ Yes |
| `recurring` | `false` | ✅ Required | Optional | ✅ Yes |

### Rationale

**Why Add occurrence_type Field?**

1. **Explicit and Self-Documenting**
   - Code reads naturally: `if schedule.IsOneTimeEvent()`
   - Database queries are clear: `WHERE occurrence_type = 'one_time'`
   - No confusion about whether cron is used

2. **Database-Enforced Validation**
   - CHECK constraint ensures only valid values
   - Cannot accidentally set invalid occurrence type
   - Prevents data inconsistencies

3. **Supports All Use Cases**
   - ✅ One-time calendar events (interview, viewing)
   - ✅ Recurring calendar events (weekly meeting)
   - ✅ One-time notifications (lease expiry)
   - ✅ Recurring notifications (rent reminders)

4. **Clean Separation of Concerns**
   - `occurrence_type` → When it happens (once vs repeating)
   - `is_calendar_event` → What it is (calendar event vs system notification)
   - `event_start_time` → Specific date/time (for one-time or first occurrence)
   - `cron_expression` → Repetition pattern (for recurring only)

**Alternatives Considered:**

| Approach | Pros | Cons | Decision |
|----------|------|------|----------|
| **Make cron_expression nullable** | Simple | Implicit logic, harder to query, NULL checks everywhere | ❌ Rejected |
| **Use sentinel cron value** | No schema change | Magic strings, confusing, error-prone | ❌ Rejected |
| **Check if event_start_time is set** | No new field | Ambiguous (recurring can also have start time), not self-documenting | ❌ Rejected |
| **Add occurrence_type field** | Explicit, clear, validated | One more field | ✅ **Accepted** |

### Implementation Details

**Domain Model:**

```go
type OccurrenceType string

const (
    OccurrenceTypeOneTime   OccurrenceType = "one_time"
    OccurrenceTypeRecurring OccurrenceType = "recurring"
)

type TenantSchedule struct {
    // Scheduling Configuration
    CronExpression  string          `gorm:"column:cron_expression;not null"`
    OccurrenceType  OccurrenceType  `gorm:"column:occurrence_type;default:recurring"`

    // Calendar Event Fields
    EventStartTime  *time.Time `gorm:"column:event_start_time"`
    EventEndTime    *time.Time `gorm:"column:event_end_time"`
    IsCalendarEvent bool       `gorm:"column:is_calendar_event"`
}

// RequiresCronRegistration determines if this needs cron scheduler
func (ts *TenantSchedule) RequiresCronRegistration() bool {
    return ts.OccurrenceType == OccurrenceTypeRecurring && ts.IsActive
}
```

**Service Logic:**

```go
func (s *Service) CreateSchedule(cmd *CreateScheduleCommand) (*TenantSchedule, error) {
    if cmd.OccurrenceType == OccurrenceTypeOneTime {
        // One-time event: require event_start_time
        if cmd.EventStartTime == nil {
            return nil, errors.New("event_start_time required for one-time events")
        }
        // Use placeholder cron (required by DB schema but not used)
        cmd.CronExpression = "0 0 * * *"
    } else {
        // Recurring event: require valid cron expression
        if cmd.CronExpression == "" {
            return nil, errors.New("cron_expression required for recurring events")
        }
    }

    // ... save schedule ...

    // Only register with cron if recurring
    if schedule.RequiresCronRegistration() {
        s.cronScheduler.RegisterJob(schedule.ID, schedule.CronExpression, schedule.Timezone)
    }
}
```

**Query Patterns:**

```go
// Get all calendar events in date range (for calendar view)
FindCalendarEventsByDateRange(startDate, endDate) {
    WHERE is_calendar_event = true
    AND (
        (occurrence_type = 'one_time' AND event_start_time BETWEEN start AND end)
        OR occurrence_type = 'recurring'  // Frontend expands cron for display
    )
}

// Get one-time events only
FindOneTimeEvents(startDate, endDate) {
    WHERE occurrence_type = 'one_time'
    AND event_start_time BETWEEN start AND end
}

// Recovery on startup (only recurring schedules)
FindSchedulesForCronRegistration() {
    WHERE occurrence_type = 'recurring'
    AND is_active = true
    AND deleted_at IS NULL
}
```

### Consequences

**Positive:**

✅ **Supports all event types**: One-time and recurring, calendar and notifications
✅ **Self-documenting code**: `schedule.IsOneTimeEvent()` is immediately clear
✅ **Database validation**: CHECK constraint prevents invalid states
✅ **Efficient queries**: Can filter by occurrence_type with index
✅ **Cron optimization**: Only recurring events registered with cron scheduler
✅ **Calendar view support**: Easy to query events by date range
✅ **Backward compatible**: Existing schedules default to `recurring`

**Negative:**

❌ **Schema change required**: Need migration to add field
❌ **Additional field**: One more column in tenant_schedules table
❌ **Validation logic**: Need to enforce rules (one_time requires event_start_time, etc.)

**Migration Strategy:**

1. Add `occurrence_type` column with DEFAULT 'recurring'
2. Backfill existing schedules as 'recurring'
3. Update domain model and service logic
4. Add validation in CreateSchedule/UpdateSchedule
5. Update cron recovery to filter by occurrence_type

### Decision Matrix: When to Use What

| Use Case | occurrence_type | cron_expression | event_start_time | Example |
|----------|----------------|-----------------|------------------|---------|
| **Interview (one-time)** | `one_time` | `"0 0 * * *"`* | Required | "Interview with John on Nov 25 at 2 PM" |
| **Weekly team meeting** | `recurring` | `"0 0 9 * * 1"` | Optional** | "Team standup every Monday at 9 AM" |
| **Monthly rent reminder** | `recurring` | `"0 0 9 1 * *"` | Optional | "Rent due reminder, 1st of month at 9 AM" |
| **Lease expiry notice** | `one_time` | `"0 0 * * *"`* | Required | "Lease expires on Dec 31, 2025" |

\* Placeholder value (DB requires NOT NULL, but not used for execution)
\** Optional: Can specify first occurrence, or starts from today

### API Examples

**Create One-Time Calendar Event:**
```json
POST /api/v1/schedules
{
  "schedule_type": "calendar_interview",
  "name": "Interview with John Doe",
  "occurrence_type": "one_time",
  "is_calendar_event": true,
  "event_start_time": "2025-11-25T14:00:00Z",
  "event_end_time": "2025-11-25T15:00:00Z",
  "event_location": "Office Building A, Room 301",
  "event_attendees": [
    {"name": "John Doe", "email": "john@example.com", "role": "prospect"}
  ]
}
```

**Create Recurring Calendar Event:**
```json
POST /api/v1/schedules
{
  "schedule_type": "calendar_meeting",
  "name": "Weekly Team Standup",
  "occurrence_type": "recurring",
  "is_calendar_event": true,
  "cron_expression": "0 0 9 * * 1",
  "timezone": "America/New_York",
  "event_start_time": "2025-11-25T09:00:00Z",  // Optional: first occurrence
  "is_active": true
}
```

**Query Calendar Events:**
```
GET /api/v1/schedules/calendar?start_date=2025-11-01&end_date=2025-11-30
```

### Follow-Up Actions

- [x] Create migration: `20251124000001_add_occurrence_type.sql`
- [ ] Update domain model: `internal/shared/domain/scheduling/tenant_schedule.go`
- [ ] Update service: `internal/shared/application/services/universal_scheduler_service.go`
- [ ] Add repository methods: `FindCalendarEventsByDateRange()`, `FindOneTimeEventsByDateRange()`
- [ ] Add API endpoints: `GET /schedules/calendar`, `GET /schedules/upcoming`
- [ ] Update frontend: Add one-time event creation UI
- [ ] Add tests: One-time event creation, calendar queries, cron registration filtering

### References

- Database Migration: `internal/infrastructure/database/migrations/20251124000001_add_occurrence_type.sql`
- Domain Model: `internal/shared/domain/scheduling/tenant_schedule.go`
- Service Layer: `internal/shared/application/services/universal_scheduler_service.go`
- Repository: `internal/shared/infrastructure/repositories/postgres_tenant_schedule_repository.go`
- Related: ADR-003 (Cron Scheduler Integration)
- Phase 3 Migration: `20251123000001_add_calendar_event_support.sql` (calendar event fields)

---

## Future Decisions

### Under Consideration

1. **Multi-Instance Cron Coordination**
   - Distributed locking mechanism
   - Leader election for cron execution
   - Prevent duplicate executions

2. **Event Stream Partitioning**
   - Partition NATS streams by tenant
   - Improve scalability and isolation

3. **Tenant-Specific Definitions**
   - Allow custom schedule types per tenant
   - Trade-offs vs. global catalog approach

---

## Document Maintenance

**Adding New Decisions:**

1. Copy the ADR template below
2. Fill in all sections
3. Increment ADR number
4. Update Table of Contents
5. Link to relevant code/docs

**ADR Template:**

```markdown
## ADR-XXX: [Decision Title]

**Date**: YYYY-MM-DD
**Status**: [Proposed | Accepted | Deprecated | Superseded]
**Deciders**: [Team Name]
**Tags**: `tag1`, `tag2`

### Context
[What is the issue we're addressing?]

### Decision
[What did we decide?]

### Rationale
[Why did we make this decision?]

### Consequences
**Positive:**
- [Benefits]

**Negative:**
- [Trade-offs]

### References
- [Links to code, docs, issues]
```

---

## ADR-005: Scheduling HTTP Layer Location - Move to internal/shared

**Date**: 2025-11-24
**Status**: ✅ Implemented (2025-11-24)
**Deciders**: Backend Team
**Tags**: `architecture`, `ddd`, `module-structure`, `refactoring`

### Context

The previous `internal/modules/configuration` module had a structural problem:

**Previous Structure (Incorrect):**
```
internal/modules/configuration/
└── interfaces/
    └── http/              ← Only HTTP layer, no domain/application/infrastructure
        ├── handlers/
        ├── routes/
        └── dto/
```

**Actual Domain Lives Elsewhere:**
```
internal/shared/
├── domain/scheduling/           ← Domain entities
├── application/services/        ← Business logic
└── infrastructure/
    ├── repositories/            ← Data access
    ├── scheduler/               ← Cron integration
    └── events/                  ← Event handling
```

**The Problem:**
1. ❌ **Not a proper DDD module** - Module lacks domain/application/infrastructure layers
2. ❌ **Violates bounded context principle** - Just an HTTP interface without a business domain
3. ❌ **Inconsistent architecture** - Other modules (notifications, property, rental) have full DDD structure
4. ❌ **Confusing naming** - "Configuration" doesn't represent scheduling domain
5. ❌ **Split architecture** - Domain in `shared/`, interfaces in `modules/`

### Decision

**Move scheduling HTTP interfaces to `internal/shared/interfaces/http/scheduling/` and eliminate the `configuration` module.**

**New Structure:**
```
internal/shared/
├── domain/scheduling/           ← Already here ✅
├── application/services/        ← Already here ✅
├── infrastructure/              ← Already here ✅
│   ├── repositories/
│   ├── scheduler/
│   └── events/
└── interfaces/                  ← NEW: Move here ✅
    └── http/
        └── scheduling/
            ├── handlers/
            │   ├── schedule_definition_handler.go
            │   └── tenant_schedule_handler.go
            ├── routes/
            │   └── schedule_routes.go
            └── dto/
                └── schedule_dto.go
```

### Rationale

**Why Scheduling Should Be in internal/shared:**

1. **Scheduling is Infrastructure, Not a Business Domain**
   - Scheduling is a **cross-cutting technical capability**
   - Not a bounded context like "Property Management" or "Rental Operations"
   - Shared by all business domains (financial, maintenance, reporting)

2. **Architectural Consistency**
   - Domain, Application, Infrastructure already in `internal/shared/`
   - Presentation layer should also be in `shared/` for cohesion
   - Follows single responsibility: all scheduling code in one location

3. **DDD Module Pattern**
   - True DDD modules (property, rental, financial) have complete layers:
     ```
     internal/modules/{domain}/
     ├── domain/
     ├── application/
     ├── infrastructure/
     └── presentation/
     ```
   - Scheduling doesn't fit this pattern - it's a shared service

4. **Eliminates Split Architecture**
   - Current: Domain in `shared/`, HTTP in `modules/` → confusing
   - After: Everything in `shared/` → clear and cohesive

**Why "Configuration" Module Should Be Eliminated:**

1. ❌ **Misnamed** - "Configuration" doesn't describe scheduling
2. ❌ **Incomplete** - Only has HTTP layer, not a real module
3. ❌ **Confusing** - Developers expect agency configuration, find scheduling
4. ❌ **Maintenance Overhead** - Extra directory with no real purpose

### Comparison: Modules vs. Shared

| Aspect | Business Modules (property, rental) | Shared Services (scheduling, auth) |
|--------|-------------------------------------|-----------------------------------|
| **Bounded Context** | Yes - distinct business domain | No - technical capability |
| **Full DDD Layers** | ✅ Domain, Application, Infrastructure, Presentation | ✅ Domain, Application, Infrastructure, Presentation (all in shared/) |
| **Location** | `internal/modules/{domain}/` | `internal/shared/` |
| **Used By** | Specific business workflows | Multiple domains |
| **Example** | Property listing, lease management | Cron scheduling, event streaming |

### Implementation Plan

**Phase 1: Create New Structure**
```bash
mkdir -p internal/shared/interfaces/http/scheduling/{handlers,routes,dto}
```

**Phase 2: Move Files**
```bash
# Move handlers
mv internal/modules/configuration/interfaces/http/handlers/*_handler.go \
   internal/shared/interfaces/http/scheduling/handlers/

# Move routes
mv internal/modules/configuration/interfaces/http/routes/schedule_routes.go \
   internal/shared/interfaces/http/scheduling/routes/

# Move DTOs
mv internal/modules/configuration/interfaces/http/dto/schedule_dto.go \
   internal/shared/interfaces/http/scheduling/dto/
```

**Phase 3: Update Import Paths**

Change all imports from:
```go
import "github.com/your-org/maagi/internal/modules/configuration/interfaces/http/handlers"
```

To:
```go
import "github.com/your-org/maagi/internal/shared/interfaces/http/scheduling/handlers"
```

**Files to Update:**
- `cmd/api/main.go` - Route registration
- All handler files - Package declarations
- All test files - Import paths
- Any other modules importing configuration handlers

**Phase 4: Delete Old Module**
```bash
rm -rf internal/modules/configuration
```

**Phase 5: Update Documentation**
- Update ADR references to new paths
- Update README files
- Update API documentation

### Migration Checklist

- [x] Create new directory structure in `internal/shared/interfaces/http/scheduling/`
- [x] Move handler files and update package declarations
- [x] Move route files and update package declarations
- [x] Move DTO files and update package declarations
- [x] Update all import paths across the codebase
- [x] Update route registration in `cmd/api/bootstrap/modules/configuration.go`
- [x] Run tests to verify no breakage
- [x] Update documentation references
- [x] Delete `internal/modules/configuration/`
- [x] Verify build succeeds
- [x] Update this ADR status to "Implemented"

### Consequences

**Positive:**

✅ **Architectural Clarity** - All scheduling code in one logical location
✅ **DDD Compliance** - Proper separation between modules (business domains) and shared (infrastructure)
✅ **Easier Navigation** - Developers find all scheduling code under `internal/shared/`
✅ **Consistent Patterns** - Follows existing patterns for shared services
✅ **Reduced Confusion** - No more "why is scheduling in configuration module?"
✅ **Better Cohesion** - Domain, application, infrastructure, presentation all together

**Negative:**

❌ **Refactoring Effort** - Need to update import paths across codebase
❌ **Temporary Disruption** - Active branches may have merge conflicts
❌ **Documentation Updates** - Need to update all references to old paths

**Mitigation:**
- Perform refactoring in one atomic commit
- Communicate change to team before merging
- Update all documentation in same PR
- Use IDE refactoring tools for import path updates

### Alternative Considered: Create Full Scheduling Module

**Option: Move to `internal/modules/scheduling/`**

```
internal/modules/scheduling/
├── domain/              ← Move from internal/shared/domain/scheduling
├── application/         ← Move from internal/shared/application/services
├── infrastructure/      ← Move from internal/shared/infrastructure/repositories
└── interfaces/http/     ← Move from internal/modules/configuration
```

**Why Rejected:**

1. ❌ **Scheduling is not a business domain** - It's technical infrastructure
2. ❌ **Creates duplication** - Multiple business domains need scheduling
3. ❌ **Violates DRY** - Would need to import scheduling module everywhere
4. ❌ **Reduces cohesion** - Shared services belong in `shared/`
5. ❌ **More refactoring** - Would need to move even more code

The `internal/shared/` location is correct because scheduling is a **foundational capability** used by multiple business domains, not a bounded context itself.

### Implementation Checklist

- ✅ **Created new directory structure** - `internal/shared/interfaces/http/scheduling/{handlers,routes,dto}/`
- ✅ **Moved all files** - Migrated from `internal/modules/configuration/interfaces/http/`
- ✅ **Updated import paths** - All 15+ references across codebase updated
- ✅ **Deleted old module** - Removed `internal/modules/configuration/` directory
- ✅ **Renamed bootstrap module** - `configuration.go` → `scheduling.go`
- ✅ **Updated module registration** - Changed from `ConfigurationModule` to `SchedulingModule`
- ✅ **Updated main.go** - Module instantiation and route registration updated
- ✅ **Verified build** - `make build` succeeds with no errors
- ✅ **Updated ADR references** - ADR-001 paths corrected

### Follow-Up Actions

- [ ] Add architecture diagram showing module structure
- [ ] Document guidelines for when to create module vs. use shared
- [ ] Review other potential misplaced modules
- [ ] Update IMPLEMENTATION_PROGRESS.md with new paths
- [ ] Update QUICK_START.md with new directory structure

### References

- **Implemented location**: `internal/shared/interfaces/http/scheduling/`
- **Bootstrap module**: `cmd/api/bootstrap/modules/scheduling.go` (renamed from configuration.go)
- **Module name**: `SchedulingModule` (renamed from ConfigurationModule)
- **Related ADRs**: ADR-001 (Tenant Isolation), ADR-002 (Event-Driven), ADR-003 (Cron), ADR-004 (Calendar Events)
- **Domain Model**: `internal/shared/domain/scheduling/`
- **Service Layer**: `internal/shared/application/services/`
- **Infrastructure**: `internal/shared/infrastructure/`

---

**End of Document**
