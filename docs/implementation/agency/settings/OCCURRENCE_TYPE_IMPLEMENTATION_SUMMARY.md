# Occurrence Type Implementation Summary

**Date**: 2025-11-24
**Status**: ✅ Completed
**Related ADR**: [ADR-004: Calendar Events with Occurrence Type](./ARCHITECTURE_DECISIONS.md#adr-004-calendar-events-with-occurrence-type)

## Overview

This document summarizes the implementation of the `occurrence_type` field to differentiate between one-time calendar events and recurring schedules in the MAAGI system.

## Implementation Details

### 1. Database Migration

**File**: `internal/infrastructure/database/migrations/20251124000001_add_occurrence_type.sql`

**Changes**:
- Added `occurrence_type` column to `messaging.tenant_schedules` table
  - Type: `VARCHAR(20)`
  - Default: `'recurring'`
  - NOT NULL constraint
  - CHECK constraint: `IN ('one_time', 'recurring')`

- Created 2 indexes:
  - `idx_tenant_schedules_occurrence_type` - General occurrence type queries
  - `idx_tenant_schedules_one_time_events` - Optimized for one-time event queries by date range

- Backfilled existing records with `'recurring'` value

**Migration Status**: ✅ Successfully applied (version 20251124000001)
**Migration Time**: 43.86ms

### 2. Domain Model Updates

**File**: `internal/shared/domain/scheduling/tenant_schedule.go`

**Changes**:

#### Type Definitions
```go
type OccurrenceType string

const (
    OccurrenceTypeOneTime   OccurrenceType = "one_time"
    OccurrenceTypeRecurring OccurrenceType = "recurring"
)
```

#### Struct Fields
- Added `OccurrenceType` field to `TenantSchedule` struct
- Added 11 calendar event fields:
  - `CalendarEventType`, `EventTitle`, `EventDescription`, `EventLocation`
  - `EventStartTime`, `EventEndTime`, `EventAttendees`
  - `EventReminderMinutes`, `IsAllDay`, `IsCalendarEvent`, `CalendarEventMetadata`

#### Validation Methods
- `IsValidOccurrenceType()` - Validates occurrence type value
- `ValidateOccurrenceTypeFields()` - Validates fields based on occurrence type
- `ValidateCalendarEventFields()` - Validates calendar event-specific fields
- `IsOneTime()` - Helper to check if one-time event
- `IsRecurring()` - Helper to check if recurring schedule
- `ShouldRegisterWithCron()` - Determines if schedule should register with cron scheduler

#### Helper Methods
- `GetEventAttendees()` / `SetEventAttendees()` - Manage JSONB attendees
- `GetCalendarEventMetadata()` / `SetCalendarEventMetadata()` - Manage JSONB metadata
- `ParseOccurrenceType()` - Parse string to OccurrenceType

### 3. Service Layer Updates

**File**: `internal/shared/application/services/universal_scheduler_service.go`

**Changes**:

#### Updated CreateScheduleRequest
Added fields for occurrence type and calendar events:
- `OccurrenceType scheduling.OccurrenceType`
- Calendar event fields: `CalendarEventType`, `EventTitle`, `EventDescription`, etc.

#### Updated CreateSchedule Method
- Sets occurrence type on schedule (defaults to recurring)
- Sets calendar event fields when `IsCalendarEvent` is true
- Only registers with cron scheduler if `schedule.ShouldRegisterWithCron()` returns true
- This ensures one-time events are NOT registered with cron

### 4. Verification Results

#### Column Creation
```sql
SELECT column_name, data_type, column_default
FROM information_schema.columns
WHERE table_name = 'tenant_schedules'
AND column_name = 'occurrence_type';
```
✅ `occurrence_type | character varying(20) | 'recurring'::character varying`

#### Constraint Creation
```sql
SELECT conname, pg_get_constraintdef(oid)
FROM pg_constraint
WHERE conname = 'chk_tenant_schedules_occurrence_type';
```
✅ `CHECK (occurrence_type IN ('one_time', 'recurring'))`

#### Index Creation
```sql
SELECT indexname FROM pg_indexes
WHERE tablename = 'tenant_schedules'
AND indexname LIKE '%occurrence%';
```
✅ `idx_tenant_schedules_occurrence_type`
✅ `idx_tenant_schedules_one_time_events`

#### Data Backfill
```sql
SELECT id, name, occurrence_type FROM messaging.tenant_schedules;
```
✅ All 3 existing schedules have `occurrence_type = 'recurring'`

### 5. Build Verification
```bash
make build
```
✅ Build succeeded with no compilation errors

## Usage Examples

### Creating a One-Time Calendar Event

```go
// API Request
req := services.CreateScheduleRequest{
    TenantID:           tenantID,
    DefinitionID:       calendarInterviewDefinitionID,
    Name:               "Interview with John Doe",
    OccurrenceType:     scheduling.OccurrenceTypeOneTime,
    IsCalendarEvent:    true,
    CalendarEventType:  "interview",
    EventTitle:         "Interview with John Doe",
    EventDescription:   "Phone interview for 2BR apartment",
    EventLocation:      "123 Main St, Apt Office",
    EventStartTime:     &interviewTime,
    EventEndTime:       &interviewEndTime,
    EventReminderMinutes: ptr.Int(30),
    CronExpression:     "0 0 1 1 *", // Placeholder (required but not used)
    Timezone:           "America/New_York",
    CreatedBy:          userID,
}

schedule, err := schedulerService.CreateSchedule(ctx, req)
// schedule.ShouldRegisterWithCron() returns false
// Schedule is NOT registered with cron scheduler
```

### Creating a Recurring Notification

```go
// API Request
req := services.CreateScheduleRequest{
    TenantID:           tenantID,
    DefinitionID:       leaseExpirationDefinitionID,
    Name:               "Lease Expiration Warnings",
    OccurrenceType:     scheduling.OccurrenceTypeRecurring,
    IsCalendarEvent:    false,
    CronExpression:     "0 9 * * *", // Daily at 9 AM
    Timezone:           "America/New_York",
    Config: map[string]interface{}{
        "warning_days": 30,
    },
    CreatedBy:          userID,
}

schedule, err := schedulerService.CreateSchedule(ctx, req)
// schedule.ShouldRegisterWithCron() returns true
// Schedule IS registered with cron scheduler
```

### Querying One-Time Events

```go
// Query one-time events for a date range
schedules, err := repo.FindByOccurrenceTypeAndDateRange(
    ctx,
    tenantID,
    scheduling.OccurrenceTypeOneTime,
    startDate,
    endDate,
)
```

## Decision Matrix

| occurrence_type | is_calendar_event | Uses cron_expression? | Uses event_start_time? | Cron Registration? |
|----------------|-------------------|---------------------|----------------------|-------------------|
| `one_time` | `true` | No (placeholder) | ✅ Required | ❌ No |
| `one_time` | `false` | No (placeholder) | ✅ Required | ❌ No |
| `recurring` | `true` | ✅ Required | Optional | ✅ Yes |
| `recurring` | `false` | ✅ Required | Optional | ✅ Yes |

## Next Steps

According to [ADR-004](./ARCHITECTURE_DECISIONS.md#adr-004-calendar-events-with-occurrence-type), the following tasks remain:

### Backend
- [ ] Add repository methods:
  - `FindCalendarEventsByDateRange(ctx, tenantID, startDate, endDate)`
  - `FindOneTimeEventsByDateRange(ctx, tenantID, startDate, endDate)`
  - `FindRecurringSchedules(ctx, tenantID)`

- [ ] Add API endpoints:
  - `GET /api/v1/schedules/calendar` - Get calendar view of events
  - `GET /api/v1/schedules/upcoming` - Get upcoming one-time events
  - `POST /api/v1/schedules/events` - Create one-time calendar event
  - `POST /api/v1/schedules/recurring` - Create recurring schedule

- [ ] Add service methods:
  - `GetCalendarEvents(tenantID, startDate, endDate)` - Get all events for calendar display
  - `GetUpcomingEvents(tenantID, limit)` - Get next N one-time events

### Frontend
- [ ] Update schedule creation form:
  - Add "Event Type" selector (One-time / Recurring)
  - Show/hide cron expression field based on type
  - Show/hide date/time picker based on type

- [ ] Create calendar view:
  - Display one-time events by date
  - Display recurring schedule execution times
  - Support day/week/month views

- [ ] Add event management:
  - Create one-time event UI
  - Edit/delete calendar events
  - Event detail modal

### Testing
- [ ] Unit tests:
  - Domain model validation tests
  - Service layer tests for one-time vs recurring

- [ ] Integration tests:
  - Create one-time event and verify NOT registered with cron
  - Create recurring schedule and verify IS registered with cron
  - Query calendar events by date range

- [ ] API tests:
  - Test new calendar endpoints
  - Test occurrence type validation
  - Test cron registration filtering

## References

- [ADR-004: Calendar Events with Occurrence Type](./ARCHITECTURE_DECISIONS.md#adr-004-calendar-events-with-occurrence-type)
- [Cron Scheduler Implementation](../../../../internal/shared/infrastructure/scheduler/cron_scheduler.go)
- [Domain Model](../../../../internal/shared/domain/scheduling/tenant_schedule.go)
- [Service Layer](../../../../internal/shared/application/services/universal_scheduler_service.go)
