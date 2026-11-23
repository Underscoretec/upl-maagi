# Critical Fix: Scheduling Execution & Calendar Events Expansion

**Date**: 2025-11-23
**Status**: Critical Issue Identified
**Priority**: High
**Impact**: Schedules created via API are not executing

---

## Table of Contents

1. [Executive Summary](#executive-summary)
2. [Root Cause Analysis](#root-cause-analysis)
3. [Outbox Pattern Analysis](#outbox-pattern-analysis)
4. [Immediate Fix Required](#immediate-fix-required)
5. [Calendar Events Expansion](#calendar-events-expansion)
6. [Implementation Roadmap](#implementation-roadmap)

---

## Executive Summary

### Problem Statement

**Issue**: Schedules created via the API (e.g., hourly notifications) are stored in the database but **never execute**, resulting in empty execution history.

**Severity**: Critical - Core scheduling functionality is non-operational

**Root Cause**: Missing schedule recovery/registration code on application startup

**Impact**:
- ❌ All user-created schedules are dormant
- ❌ No automated tasks are running
- ❌ Execution history remains empty
- ❌ Users see "0 executions" for all schedules

### Current vs Expected Behavior

| Aspect | Current (Broken) | Expected (Fixed) |
|--------|------------------|------------------|
| Schedule Creation | ✅ Saved to DB | ✅ Saved to DB + Registered with Cron |
| App Startup | ❌ Schedules ignored | ✅ All active schedules loaded & registered |
| Execution | ❌ Never runs | ✅ Runs at scheduled time |
| Execution History | ❌ Empty (0 records) | ✅ Populated with execution records |
| Event Publishing | ❌ No events | ✅ Events published to NATS |

---

## Root Cause Analysis

### Architectural Flow (As Designed)

```
┌─────────────────────────────────────────────────────────────────────┐
│                     Schedule Lifecycle                               │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│  1. User creates schedule via API                                   │
│     POST /api/v1/schedules                                          │
│     └─> Saved to scheduling.tenant_schedules table ✅               │
│                                                                      │
│  2. Application Startup                                             │
│     └─> Load all active schedules from DB                           │
│         └─> Register each with CronScheduler                        │
│             └─> Cron jobs start monitoring ✅                       │
│                                                                      │
│  3. Schedule Triggers (at scheduled time)                           │
│     └─> CronScheduler calls ScheduleExecutor.ExecuteSchedule()     │
│         └─> Create execution record in schedule_executions ✅       │
│         └─> Publish ScheduleTriggeredEvent to NATS ✅               │
│             └─> Event handler performs work (send notification) ✅  │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

### Current Implementation (Broken)

```
┌─────────────────────────────────────────────────────────────────────┐
│                     Actual Behavior                                  │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│  1. User creates schedule via API                                   │
│     POST /api/v1/schedules                                          │
│     └─> Saved to scheduling.tenant_schedules table ✅               │
│                                                                      │
│  2. Application Startup                                             │
│     └─> CronScheduler created ✅                                    │
│     └─> ScheduleExecutor created ✅                                 │
│     └─> Load active schedules? ❌ MISSING                           │
│     └─> Register with cron? ❌ MISSING                              │
│                                                                      │
│  3. Schedule Triggers                                               │
│     └─> NEVER HAPPENS ❌                                            │
│         └─> No cron jobs registered                                 │
│         └─> No execution records created                            │
│         └─> No events published                                     │
│         └─> Execution history remains empty                         │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

### Evidence from Codebase

**File**: `cmd/api/bootstrap/modules/configuration.go`

**Lines 88-106** - Infrastructure initialization:
```go
// === Phase 2: Initialize Infrastructure Services ===
app.Logger.Info("Initializing scheduling infrastructure...")

// Create event publisher adapter
eventPublisher := &eventBusAdapter{eventBus: app.EventSystem.GetEventBus()}

// Create executor first (it doesn't depend on cron scheduler)
m.executor = schedInfra.NewScheduleExecutor(
    m.tenantScheduleRepo,
    m.executionRepo,
    m.scheduleDefRepo,
    eventPublisher,
)

// Create cron scheduler (passing executor)
m.cronScheduler = schedInfra.NewCronScheduler(m.executor)

app.Logger.Info("Scheduling infrastructure initialized")
```

**Problem**: After creating `m.cronScheduler` on line 103, there is **NO CODE** to:
- Load active schedules from the database
- Register them with the cron scheduler
- Verify registration succeeded

**Lines 107-127** - Service initialization continues without schedule loading:
```go
// === Phase 3: Initialize Application Services ===
app.Logger.Info("Initializing scheduling services...")

m.schedulerService = schedServices.NewUniversalSchedulerService(
    m.scheduleDefRepo,
    m.tenantScheduleRepo,
    m.cronScheduler,
    eventPublisher,
)

// ... more initialization ...

app.Logger.Info("Configuration module started successfully")
return nil  // Returns without loading schedules!
```

### Why This Happens

The `CronScheduler` is an **empty scheduler** on startup:
- It initializes the cron library (`github.com/robfig/cron/v3`)
- It starts the cron daemon
- But it has **ZERO registered jobs** because nothing tells it about existing schedules

**Analogy**: It's like starting a todo app but never loading saved todos from the database.

---

## Outbox Pattern Analysis

### Current Implementation: NO OUTBOX PATTERN ❌

**Critical Finding**: The scheduling system does **NOT** use the outbox pattern for schedule creation or updates.

#### Evidence

**File**: `internal/shared/infrastructure/repositories/postgres_tenant_schedule_repository.go`

**Lines 30-41** - Create method:
```go
// Create creates a new tenant schedule
func (r *PostgresTenantScheduleRepository) Create(ctx context.Context, schedule *scheduling.TenantSchedule) error {
    if err := schedule.IsValid(); err != nil {
        return fmt.Errorf("invalid tenant schedule: %w", err)
    }

    // Direct database write - NO outbox!
    if err := r.db.WithContext(ctx).Create(schedule).Error; err != nil {
        return fmt.Errorf("failed to create tenant schedule: %w", err)
    }

    return nil  // No event emission, no outbox
}
```

**Lines 135-157** - Update method:
```go
// Update updates an existing tenant schedule
func (r *PostgresTenantScheduleRepository) Update(ctx context.Context, schedule *scheduling.TenantSchedule) error {
    if err := schedule.IsValid(); err != nil {
        return fmt.Errorf("invalid tenant schedule: %w", err)
    }

    // Update timestamp
    schedule.UpdatedAt = domain.NewTimestamp()

    // Direct database write - NO outbox!
    result := r.db.WithContext(ctx).
        Model(&scheduling.TenantSchedule{}).
        Where("id = ?", schedule.ID).
        Updates(schedule)

    if result.Error != nil {
        return fmt.Errorf("failed to update tenant schedule: %w", result.Error)
    }

    return nil  // No event emission, no outbox
}
```

### Comparison with Other Modules

**Import Module** (Using Outbox Pattern ✅):
```go
// File: internal/modules/import/infrastructure/repositories/import_job_repository.go
func (r *PostgresImportJobRepository) Save(ctx context.Context, job *importDomain.ImportJob) error {
    return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
        // 1. Save the import job
        if err := tx.Save(job).Error; err != nil {
            return fmt.Errorf("failed to save import job: %w", err)
        }

        // 2. Save domain events to outbox (SAME TRANSACTION!)
        for _, event := range job.GetEvents() {
            if err := r.outboxStore.SaveEvent(ctx, tx, event); err != nil {
                return fmt.Errorf("failed to save event to outbox: %w", err)
            }
        }

        // 3. Clear events after saving to outbox
        job.ClearEvents()
        return nil
    })
}
```

### Why Scheduling Doesn't Use Outbox

**Architectural Decision**: The scheduling system uses a **different event pattern**:

1. **Schedule CRUD operations** → Direct DB writes (no events needed)
2. **Schedule execution** → Publishes events via `ScheduleExecutor`

**Rationale**:
- Schedule creation/updates are **configuration changes**, not business events
- The important events are **schedule executions**, not schedule CRUD
- Events are published **when schedules trigger**, not when they're created

**Event Flow**:
```
Schedule Created
  └─> Saved to DB (no event)
  └─> Registered with cron scheduler

Schedule Triggers (at scheduled time)
  └─> ScheduleExecutor.ExecuteSchedule() called
  └─> Creates execution record
  └─> Publishes ScheduleTriggeredEvent to NATS ✅
      └─> Event handlers consume event
      └─> Perform actual work (send notification, generate report, etc.)
```

### Should Scheduling Use Outbox Pattern?

**Current Approach**: ✅ **Acceptable for current use case**

**Reasoning**:
- Schedule CRUD is user-driven configuration (not business events)
- Execution events ARE published via outbox (through event bus)
- No risk of event loss because execution creates transactional record first

**When to Add Outbox**:
- ❌ **NOT needed** for schedule creation/update
- ✅ **Already used** for schedule execution events (via EventBus)
- ⚠️ **Consider adding** if you need to:
  - Notify external systems when schedules are created
  - Audit log all schedule configuration changes
  - Sync schedules to external calendar systems

### Recommendation

**Keep current approach** BUT add:
1. Domain events for schedule lifecycle (created, updated, deleted) - optional
2. Audit logging for schedule changes - recommended
3. Webhook notifications for schedule changes - if needed

**Example enhancement** (optional):
```go
func (r *PostgresTenantScheduleRepository) Create(ctx context.Context, schedule *scheduling.TenantSchedule) error {
    return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
        // 1. Save schedule
        if err := tx.Create(schedule).Error; err != nil {
            return err
        }

        // 2. OPTIONAL: Emit domain event
        event := ScheduleCreatedEvent{
            ScheduleID: schedule.ID,
            TenantID:   schedule.TenantID,
            ScheduleType: schedule.ScheduleType,
            CronExpression: schedule.CronExpression,
        }

        // 3. OPTIONAL: Save to outbox for external notifications
        if r.outboxStore != nil {
            if err := r.outboxStore.SaveEvent(ctx, tx, event); err != nil {
                return err
            }
        }

        return nil
    })
}
```

---

## Immediate Fix Required

### Solution: Add Schedule Recovery on Startup

Add this code to `cmd/api/bootstrap/modules/configuration.go` after line 127:

```go
// === Phase 5: Load and Register Active Schedules ===
app.Logger.Info("Loading and registering active schedules...")

// Load all active schedules from database
activeSchedules, err := m.tenantScheduleRepo.FindAllActive(ctx)
if err != nil {
    app.Logger.Error("Failed to load active schedules",
        domain.Field{Key: "error", Value: err.Error()})
} else {
    // Convert to ScheduleInfo format for cron scheduler
    scheduleInfos := make([]schedInfra.ScheduleInfo, 0, len(activeSchedules))
    for _, schedule := range activeSchedules {
        scheduleInfos = append(scheduleInfos, schedInfra.ScheduleInfo{
            ID:             schedule.ID,
            CronExpression: schedule.CronExpression,
            Timezone:       schedule.Timezone,
        })
    }

    // Register all active schedules with cron scheduler
    if err := m.cronScheduler.RecoverJobs(scheduleInfos); err != nil {
        app.Logger.Error("Failed to recover cron jobs",
            domain.Field{Key: "error", Value: err.Error()})
    } else {
        app.Logger.Info(fmt.Sprintf("Successfully registered %d active schedules",
            len(scheduleInfos)))
    }
}
```

### Required Repository Method

Add this method to `internal/shared/infrastructure/repositories/postgres_tenant_schedule_repository.go`:

```go
// FindAllActive retrieves all active schedules (not deleted, not paused)
func (r *PostgresTenantScheduleRepository) FindAllActive(ctx context.Context) ([]*scheduling.TenantSchedule, error) {
    var schedules []*scheduling.TenantSchedule

    err := r.db.WithContext(ctx).
        Where("is_active = ?", true).
        Where("status = ?", scheduling.StatusActive).
        Where("deleted_at IS NULL").
        Find(&schedules).Error

    if err != nil {
        return nil, fmt.Errorf("failed to find active schedules: %w", err)
    }

    return schedules, nil
}
```

### Testing the Fix

1. **Restart the application**
2. **Check logs** for: `"Successfully registered N active schedules"`
3. **Verify cron jobs** are registered:
   ```go
   // Add debug endpoint (temporary)
   GET /api/v1/schedules/debug/cron-jobs

   Response:
   {
       "registered_jobs": 3,
       "schedule_ids": [
           "d65094fa-dfff-445a-b2e0-1a7306921427",
           "..."
       ]
   }
   ```
4. **Wait for schedule execution** (or trigger manually)
5. **Verify execution history** is populated:
   ```bash
   GET /api/v1/schedules/d65094fa-dfff-445a-b2e0-1a7306921427/history

   Response:
   {
       "data": {
           "executions": [
               {
                   "id": "...",
                   "status": "completed",
                   "triggered_at": "2025-11-23T14:00:00Z"
               }
           ],
           "total": 1
       }
   }
   ```

---

## Calendar Events Expansion

### Vision: Agency-Wide Calendar System

Transform the scheduling system from **automated task scheduler** to **comprehensive calendar platform** supporting:

- 📅 **Property Viewings** - Schedule and track property showings
- 🤝 **Prospect Interviews** - Schedule applicant meetings
- ✍️ **Contract Signings** - Schedule lease signing appointments
- 🔔 **Follow-up Reminders** - Track follow-ups with prospects/tenants
- 📞 **Maintenance Appointments** - Schedule vendor visits
- 💰 **Payment Due Dates** - Display rent due dates on calendar
- 📊 **Agency Events** - Team meetings, training sessions

### Architecture Overview

```
┌───────────────────────────────────────────────────────────────────┐
│                 Unified Scheduling Platform                        │
├───────────────────────────────────────────────────────────────────┤
│                                                                    │
│  ┌────────────────────────────┬────────────────────────────────┐ │
│  │   Automated Tasks          │   Calendar Events              │ │
│  │   (Current)                │   (New)                        │ │
│  ├────────────────────────────┼────────────────────────────────┤ │
│  │ • Invoice generation       │ • Property viewings            │ │
│  │ • Payment reminders        │ • Prospect interviews          │ │
│  │ • Monthly reports          │ • Contract signings            │ │
│  │ • Statement generation     │ • Follow-up meetings           │ │
│  │                            │ • Maintenance appointments     │ │
│  └────────────────────────────┴────────────────────────────────┘ │
│                           │                                        │
│  ┌────────────────────────▼──────────────────────────────────┐   │
│  │         Shared Infrastructure                             │   │
│  │  • Same database tables (schedule_definitions,            │   │
│  │    tenant_schedules, schedule_executions)                 │   │
│  │  • Same cron scheduler                                    │   │
│  │  • Same event bus (NATS)                                  │   │
│  │  • Same execution tracking                                │   │
│  └───────────────────────────────────────────────────────────┘   │
│                                                                    │
└───────────────────────────────────────────────────────────────────┘
```

### Database Schema Extension

**No new tables needed!** Extend existing tables:

```sql
-- Add calendar event columns to tenant_schedules table
ALTER TABLE scheduling.tenant_schedules
ADD COLUMN event_title VARCHAR(255),
ADD COLUMN event_description TEXT,
ADD COLUMN event_location VARCHAR(500),
ADD COLUMN event_start_time TIMESTAMP WITH TIME ZONE,
ADD COLUMN event_end_time TIMESTAMP WITH TIME ZONE,
ADD COLUMN is_all_day BOOLEAN DEFAULT FALSE,
ADD COLUMN participants JSONB DEFAULT '[]',  -- Array of user IDs
ADD COLUMN reminder_intervals INT[] DEFAULT '{15, 60, 1440}',  -- Minutes before event
ADD COLUMN event_color VARCHAR(7),  -- Hex color for calendar display
ADD COLUMN recurrence_rule TEXT,  -- iCal RRULE format for recurring events
ADD COLUMN external_calendar_id VARCHAR(255);  -- For Google Calendar sync

-- Add indexes for calendar queries
CREATE INDEX idx_tenant_schedules_event_start
ON scheduling.tenant_schedules(event_start_time)
WHERE schedule_type = 'CALENDAR_EVENT';

CREATE INDEX idx_tenant_schedules_participants
ON scheduling.tenant_schedules USING gin(participants);

-- Add new schedule definition types
INSERT INTO scheduling.schedule_definitions (
    schedule_type,
    event_type,
    event_stream,
    name,
    description,
    category,
    is_system,
    config_schema
) VALUES
-- Property viewing
('CALENDAR_EVENT', 'property.viewing_scheduled', 'property-events',
 'Property Viewing', 'Schedule property showing for prospect',
 'PROPERTY_MANAGEMENT', false,
 '{"required":["property_id","prospect_id","agent_id"],"properties":{"property_id":{"type":"string"},"prospect_id":{"type":"string"},"agent_id":{"type":"string"},"viewing_type":{"type":"string","enum":["in_person","virtual"]}}}'
),

-- Prospect interview
('CALENDAR_EVENT', 'prospect.interview_scheduled', 'rental-events',
 'Prospect Interview', 'Schedule applicant interview',
 'TENANT_MANAGEMENT', false,
 '{"required":["prospect_id","interviewer_id"],"properties":{"prospect_id":{"type":"string"},"interviewer_id":{"type":"string"},"interview_type":{"type":"string","enum":["initial","follow_up","final"]}}}'
),

-- Contract signing
('CALENDAR_EVENT', 'lease.signing_scheduled', 'rental-events',
 'Contract Signing', 'Schedule lease agreement signing',
 'TENANT_MANAGEMENT', false,
 '{"required":["tenant_id","property_id","agent_id"],"properties":{"tenant_id":{"type":"string"},"property_id":{"type":"string"},"agent_id":{"type":"string"},"signing_type":{"type":"string","enum":["in_person","electronic"]}}}'
),

-- Follow-up reminder
('CALENDAR_EVENT', 'followup.scheduled', 'rental-events',
 'Follow-up Reminder', 'Schedule follow-up with prospect or tenant',
 'CUSTOMER_ENGAGEMENT', false,
 '{"required":["related_entity_id"],"properties":{"related_entity_id":{"type":"string"},"related_entity_type":{"type":"string","enum":["prospect","tenant","owner"]},"followup_reason":{"type":"string"}}}'
),

-- Maintenance appointment
('CALENDAR_EVENT', 'maintenance.appointment_scheduled', 'maintenance-events',
 'Maintenance Appointment', 'Schedule vendor maintenance visit',
 'MAINTENANCE', false,
 '{"required":["property_id","vendor_id"],"properties":{"property_id":{"type":"string"},"vendor_id":{"type":"string"},"work_order_id":{"type":"string"},"appointment_type":{"type":"string","enum":["inspection","repair","installation"]}}}'
);
```

### Frontend: Agency-Wide Calendar Component

**File**: `frontend/maagi-ui/src/features/calendar/AgencyCalendar.vue`

```vue
<template>
  <div class="agency-calendar">
    <div class="calendar-header">
      <h1>Agency Calendar</h1>
      <div class="calendar-actions">
        <!-- Filter by event type -->
        <select v-model="selectedEventTypes" multiple>
          <option value="property.viewing">Property Viewings</option>
          <option value="prospect.interview">Interviews</option>
          <option value="lease.signing">Contract Signings</option>
          <option value="followup">Follow-ups</option>
          <option value="maintenance">Maintenance</option>
        </select>

        <!-- Filter by team member -->
        <select v-model="selectedUsers" multiple>
          <option v-for="user in teamMembers" :key="user.id" :value="user.id">
            {{ user.fullName }}
          </option>
        </select>

        <!-- Create new event -->
        <button @click="showCreateModal = true">
          <PlusIcon /> New Event
        </button>
      </div>
    </div>

    <!-- Calendar Component (FullCalendar.js) -->
    <FullCalendar
      ref="calendar"
      :options="calendarOptions"
      :events="filteredEvents"
      @event-click="handleEventClick"
      @date-click="handleDateClick"
      @event-drop="handleEventDrop"
      @event-resize="handleEventResize"
    />

    <!-- Event Details Modal -->
    <EventDetailsModal
      v-if="selectedEvent"
      :event="selectedEvent"
      @close="selectedEvent = null"
      @update="handleEventUpdate"
      @delete="handleEventDelete"
    />

    <!-- Create Event Modal -->
    <CreateEventModal
      v-if="showCreateModal"
      :initial-date="selectedDate"
      @close="showCreateModal = false"
      @created="handleEventCreated"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import FullCalendar from '@fullcalendar/vue3'
import dayGridPlugin from '@fullcalendar/daygrid'
import timeGridPlugin from '@fullcalendar/timegrid'
import interactionPlugin from '@fullcalendar/interaction'
import { PlusIcon } from '@heroicons/vue/24/outline'
import { scheduleService } from '@/services/scheduling/schedule.service'
import type { TenantSchedule } from '@/types/scheduling'

// State
const schedules = ref<TenantSchedule[]>([])
const selectedEventTypes = ref<string[]>(['property.viewing', 'prospect.interview'])
const selectedUsers = ref<string[]>([])
const selectedEvent = ref<TenantSchedule | null>(null)
const showCreateModal = ref(false)
const selectedDate = ref<Date | null>(null)

// Calendar configuration
const calendarOptions = ref({
  plugins: [dayGridPlugin, timeGridPlugin, interactionPlugin],
  initialView: 'dayGridMonth',
  headerToolbar: {
    left: 'prev,next today',
    center: 'title',
    right: 'dayGridMonth,timeGridWeek,timeGridDay'
  },
  editable: true,
  selectable: true,
  selectMirror: true,
  dayMaxEvents: true,
  weekends: true,
  businessHours: {
    daysOfWeek: [1, 2, 3, 4, 5], // Monday - Friday
    startTime: '09:00',
    endTime: '18:00'
  },
  slotMinTime: '07:00:00',
  slotMaxTime: '21:00:00'
})

// Computed
const filteredEvents = computed(() => {
  return schedules.value
    .filter(s => s.scheduleType === 'CALENDAR_EVENT')
    .filter(s => {
      // Filter by event type
      if (selectedEventTypes.value.length > 0) {
        return selectedEventTypes.value.some(type =>
          s.eventType.includes(type)
        )
      }
      return true
    })
    .filter(s => {
      // Filter by participant
      if (selectedUsers.value.length > 0) {
        return s.participants?.some(p =>
          selectedUsers.value.includes(p)
        )
      }
      return true
    })
    .map(s => ({
      id: s.id,
      title: s.eventTitle || s.config.name,
      start: s.eventStartTime,
      end: s.eventEndTime,
      allDay: s.isAllDay,
      backgroundColor: s.eventColor || getEventTypeColor(s.eventType),
      borderColor: s.eventColor || getEventTypeColor(s.eventType),
      extendedProps: {
        schedule: s,
        location: s.eventLocation,
        description: s.eventDescription,
        participants: s.participants
      }
    }))
})

// Methods
const handleEventClick = (info: any) => {
  selectedEvent.value = info.event.extendedProps.schedule
}

const handleDateClick = (info: any) => {
  selectedDate.value = info.date
  showCreateModal.value = true
}

const handleEventDrop = async (info: any) => {
  const schedule = info.event.extendedProps.schedule
  const updatedSchedule = {
    ...schedule,
    eventStartTime: info.event.start,
    eventEndTime: info.event.end
  }

  try {
    await scheduleService.updateSchedule(schedule.id, updatedSchedule)
  } catch (error) {
    console.error('Failed to update event:', error)
    info.revert() // Revert the drop
  }
}

const getEventTypeColor = (eventType: string): string => {
  const colors = {
    'property.viewing': '#3B82F6',        // Blue
    'prospect.interview': '#10B981',       // Green
    'lease.signing': '#8B5CF6',           // Purple
    'followup': '#F59E0B',                // Amber
    'maintenance.appointment': '#EF4444'  // Red
  }

  for (const [key, color] of Object.entries(colors)) {
    if (eventType.includes(key)) return color
  }

  return '#6B7280' // Gray default
}

const loadSchedules = async () => {
  try {
    const response = await scheduleService.listSchedules({
      scheduleType: 'CALENDAR_EVENT',
      status: 'active'
    })
    schedules.value = response.schedules
  } catch (error) {
    console.error('Failed to load calendar events:', error)
  }
}

// Lifecycle
onMounted(() => {
  loadSchedules()
})
</script>

<style scoped>
.agency-calendar {
  padding: 2rem;
}

.calendar-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 2rem;
}

.calendar-actions {
  display: flex;
  gap: 1rem;
}
</style>
```

### Backend: Event Type Handlers

**File**: `internal/modules/rental/application/events/calendar_event_handler.go`

```go
package events

import (
    "context"
    "fmt"

    "maagi/internal/shared/domain"
    "maagi/internal/shared/infrastructure/scheduler"
    "maagi/internal/modules/notification/application/services"
)

// CalendarEventHandler handles calendar event triggers
type CalendarEventHandler struct {
    notificationService *services.NotificationService
    logger              domain.Logger
}

// HandleScheduleTriggered handles calendar event triggers (reminders)
func (h *CalendarEventHandler) HandleScheduleTriggered(
    ctx context.Context,
    event scheduler.ScheduleTriggeredEvent,
) error {
    // Parse event type
    switch event.EventType {
    case "property.viewing_scheduled":
        return h.handlePropertyViewingReminder(ctx, event)

    case "prospect.interview_scheduled":
        return h.handleInterviewReminder(ctx, event)

    case "lease.signing_scheduled":
        return h.handleSigningReminder(ctx, event)

    case "followup.scheduled":
        return h.handleFollowupReminder(ctx, event)

    case "maintenance.appointment_scheduled":
        return h.handleMaintenanceReminder(ctx, event)

    default:
        return fmt.Errorf("unknown calendar event type: %s", event.EventType)
    }
}

func (h *CalendarEventHandler) handlePropertyViewingReminder(
    ctx context.Context,
    event scheduler.ScheduleTriggeredEvent,
) error {
    // Parse config
    var config struct {
        PropertyID string `json:"property_id"`
        ProspectID string `json:"prospect_id"`
        AgentID    string `json:"agent_id"`
    }

    if err := json.Unmarshal(event.Config, &config); err != nil {
        return err
    }

    // Send reminder notification
    notification := services.CreateNotificationRequest{
        Type:      "CALENDAR_REMINDER",
        Title:     "Property Viewing Reminder",
        Message:   "You have a property viewing scheduled in 1 hour",
        RecipientIDs: []domain.ID{
            domain.MustParseID(config.ProspectID),
            domain.MustParseID(config.AgentID),
        },
        Channels: []string{"email", "push", "in_app"},
        Data: map[string]interface{}{
            "property_id": config.PropertyID,
            "event_type":  "property_viewing",
        },
    }

    return h.notificationService.SendNotification(ctx, notification)
}

// ... similar handlers for other event types ...
```

---

## Implementation Roadmap

### Phase 1: Critical Fix (Immediate - 1 day)

**Priority**: Critical
**Effort**: Low

- [ ] Add `FindAllActive()` method to repository
- [ ] Add schedule recovery code to `configuration.go`
- [ ] Test with existing schedules
- [ ] Verify execution history is populated
- [ ] Deploy to production

### Phase 2: Monitoring & Debugging (1-2 days)

**Priority**: High
**Effort**: Low

- [ ] Add debug endpoint: `GET /api/v1/schedules/debug/cron-status`
- [ ] Add metrics for cron job count
- [ ] Add logging for schedule execution attempts
- [ ] Create admin UI to view registered cron jobs
- [ ] Add health check for scheduler

### Phase 3: Calendar Events Foundation (1 week)

**Priority**: Medium
**Effort**: Medium

- [ ] Extend database schema with calendar event columns
- [ ] Add new schedule definition types
- [ ] Update domain models for calendar events
- [ ] Implement reminder scheduling logic
- [ ] Create event type handlers

### Phase 4: Frontend Calendar UI (1-2 weeks)

**Priority**: Medium
**Effort**: High

- [ ] Install and configure FullCalendar.js
- [ ] Create AgencyCalendar.vue component
- [ ] Implement event creation modal
- [ ] Implement event details modal
- [ ] Add drag-and-drop rescheduling
- [ ] Add multi-user view filtering
- [ ] Add event type filtering
- [ ] Mobile-responsive design

### Phase 5: Integration & Features (1 week)

**Priority**: Low
**Effort**: Medium

- [ ] Integrate with prospect management
- [ ] Integrate with property management
- [ ] Integrate with maintenance module
- [ ] Add recurring event support (iCal RRULE)
- [ ] Add external calendar sync (Google Calendar)
- [ ] Add calendar export (iCal format)
- [ ] Add calendar sharing/permissions

---

## Conclusion

### Critical Action Required

**MUST FIX**: Add schedule recovery code on startup (Phase 1)

Without this fix, the scheduling system is **non-functional** for all users.

### Long-Term Vision

Transform scheduling from **background task automation** to **comprehensive agency calendar platform**, enabling teams to manage all time-based activities in one place.

### Benefits

✅ **Immediate**: Schedules will execute as designed
✅ **Short-term**: Better monitoring and debugging
✅ **Long-term**: Unified calendar for all agency operations
✅ **Business value**: Improved coordination, reduced missed appointments, better client experience

---

**Document Version**: 1.0
**Last Updated**: 2025-11-23
**Next Review**: After Phase 1 completion
