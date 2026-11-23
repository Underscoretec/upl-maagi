# Agency-Wide Calendar — Proposal

**Status:** Partially shipped — code-verified 2026-08-08. Residual: aggregating CalendarProjectionService (unified feed) (see docs/BACKLOG.md §C).  
**Date:** 2026-04-25  
**Author:** Engineering

---

## Revision History

| Date | Change |
|------|--------|
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Proposal"). Evidence: calendar-event migration `20251123000001…` + `GetCalendarEvents` + `/calendar` UI; `CalendarProjectionService` absent. Tracked in docs/BACKLOG.md §C. |

---

## 1. Problem Statement

MAAGI has scheduling-adjacent features spread across isolated modules with no unified calendar:

- **Prospect visits** — exist only as a status transition (`visiting`) on the Prospect entity with no time-slot or calendar record. The frontend `ProspectCalendarPage.vue` renders a FullCalendar but loads zero events (TODO stub).
- **Sales viewings** — have a proper `SalesViewing` entity with `ScheduledAt` and `DurationMinutes`, but only accessible within the sales engagement context.
- **Maintenance work orders** — store `ScheduledStartDate`/`ScheduledEndDate` but have no calendar projection.
- **Lease milestones** — start date, end date, move-in, renewal deadlines exist as fields but are never surfaced in a calendar.
- **Payment deadlines** — exist in payment schedules but have no calendar representation.

The result: agents have no single place to see "what is happening today/this week across all my properties and prospects."

## 2. Current State

### Backend (already exists)

- `messaging.tenant_schedules` table has 11 calendar-specific columns (event_title, event_start_time, event_end_time, event_location, event_attendees JSONB, is_calendar_event, calendar_event_type, etc.)
- 8 calendar event schedule definitions seeded (interview, viewing, follow_up, contract_signing, inspection, deadline, close_date, meeting)
- API routes exist: `GET /schedules/calendar`, `POST /schedules/events`, full CRUD on schedules
- `UniversalSchedulerService` and `ScheduleExecutionService` in `internal/shared/application/services/`
- Domain entities: `ScheduleDefinition`, `TenantSchedule`, `ScheduleExecution`

### Frontend (partially exists)

- `ScheduleCalendar.vue` — FullCalendar v6 with dayGrid, timeGrid, list, interaction plugins. Calls `schedulesApi.getCalendarEvents()`.
- `GoogleCalendarEventModal.vue` — Event creation modal with property picker, recurrence, attendees, date/time pickers.
- `ProspectCalendar.vue` — Prospect-specific FullCalendar, currently renders empty data.
- `CalendarScheduleModal.vue` — Prospect scheduling modal with vee-validate form.
- `schedulesApi.ts` — Full API service with `getCalendarEvents()`, `createCalendarEvent()`, CRUD.

### What's missing

None of the existing domain entities (prospect visits, sales viewings, work orders, leases) write calendar events into the `tenant_schedules` table. The infrastructure is ready but unconnected.

## 3. Proposed Solution

**Event Projection + Direct Calendar Events**

Two categories:
1. **Projected events** — Automatically created when domain entities change (viewing scheduled, work order assigned, lease activated). Read-only projections maintained by domain event handlers.
2. **Direct calendar events** — Manually created by agents (meetings, follow-ups). Use existing `POST /schedules/events` API.

### CalendarProjectionService

New service subscribing to domain events and creating/updating `TenantSchedule` records with `is_calendar_event = true`.

| Source Event | Calendar Event Type | Title Template |
|---|---|---|
| Prospect -> `visiting` | `viewing` | "Visit: {property} - {prospect}" |
| `ViewingScheduledEvent` | `viewing` | "Viewing: {property} - {viewer}" |
| `WorkOrder.Schedule()` | `maintenance` | "WO: {title} - {property}" |
| Lease activated | `deadline` | "Lease start: {property} - {renter}" |
| Lease end approaching | `deadline` | "Lease expiring: {property}" |
| Payment due date | `deadline` | "Rent due: {property} - {renter}" |
| Prospect -> `delivering` | `delivery` | "Key handover: {property} - {prospect}" |

## 4. Data Model

**No new tables required.** The existing `messaging.tenant_schedules` schema is sufficient.

Add structured metadata via `calendar_event_metadata` JSONB:
```json
{
  "source_type": "sales_viewing",
  "source_id": "uuid-of-viewing",
  "source_module": "sales",
  "property_id": "uuid-of-property",
  "prospect_id": "uuid-of-prospect",
  "color": "#10B981",
  "read_only": true
}
```

Enables bidirectional navigation: calendar event -> source entity, and source entity -> its calendar event.

Existing index `idx_tenant_schedules_event_date_range` on `(tenant_id, event_start_time, event_end_time)` already optimizes date-range queries.

## 5. Integration Points

| Module | Trigger | Calendar Event |
|--------|---------|---------------|
| **Prospects** | Status -> `visiting` | Viewing event with property + prospect |
| **Prospects** | Status -> `delivering` | Key handover appointment |
| **Sales** | `NewSalesViewing()` | Viewing with viewer + agent attendees |
| **Maintenance** | `WorkOrder.Schedule()` | Maintenance appointment |
| **Leases** | Lease activation | All-day deadlines: end date, rent due (recurring), move-in |

## 6. UI Design

### Calendar Page (`/calendar`)

Extend existing `ScheduleCalendar.vue`:

- **Views:** Day / Week / Month (already supported by FullCalendar)
- **Filter toolbar:** Event type, property, agent, show/hide completed
- **Color coding** by event type (viewing=green, maintenance=red, deadline=dark red, meeting=indigo, etc.)
- **Event click popover:** Title, time, location, linked entity link, quick actions (confirm/cancel/reschedule)
- **Date click:** Opens `GoogleCalendarEventModal.vue` pre-filled with date/time
- **Navigation:** Add "Calendar" to main sidebar

### Dashboard Widget

"Today's Schedule" card on the agency dashboard showing upcoming events.

## 7. External Integrations (Future)

- Google Calendar OAuth sync (two-way)
- iCal feed endpoint for read-only subscription
- Phase 6; not needed for MVP.

## 8. Implementation Phases

| Phase | Scope | Effort |
|-------|-------|--------|
| **1** | Calendar page + filters + navigation link. Wire `GET /schedules/calendar` with filtering. | 1-2 weeks |
| **2** | Prospect visit integration. Wire `CalendarScheduleModal` to `POST /schedules/events`. Create projection on status -> `visiting`. | 1 week |
| **3** | Sales viewing projection. Event handler for `ViewingScheduledEvent`. | 3-5 days |
| **4** | Maintenance + lease projections. Work order scheduling, lease deadline events. | 1 week |
| **5** | Dashboard widget, event popovers, reminder notifications. | 3-5 days |
| **6** | Google Calendar sync (future). | TBD |

**Phase 1+2 are the MVP** — a working calendar with visit scheduling.

## 9. Key Files

### Backend (build on existing)

| File | Purpose |
|------|---------|
| `internal/shared/domain/scheduling/tenant_schedule.go` | Calendar event entity (all fields exist) |
| `internal/shared/application/services/universal_scheduler_service.go` | Extend for projections |
| `internal/shared/interfaces/http/scheduling/handlers/tenant_schedule_handler.go` | Calendar API (GetCalendarEvents, CreateCalendarEvent exist) |
| `internal/shared/interfaces/http/scheduling/routes/schedule_routes.go` | Routes registered |
| `internal/modules/sales/domain/viewing.go` | SalesViewing with ScheduledAt |
| `internal/modules/maintenance/domain/work_order.go` | WorkOrder with scheduled dates |
| `internal/modules/rental/domain/prospect.go` | Prospect lifecycle timestamps |
| `internal/modules/rental/domain/lease.go` | Lease timeline dates |

### Frontend (build on existing)

| File | Purpose |
|------|---------|
| `src/components/schedules/ScheduleCalendar.vue` | Reusable FullCalendar component |
| `src/components/schedules/GoogleCalendarEventModal.vue` | Event creation modal |
| `src/views/ProspectCalendarPage.vue` | Prospect calendar (wire up) |
| `src/components/prospects/CalendarScheduleModal.vue` | Visit scheduling modal |
| `src/services/schedulesApi.ts` | API service (fully functional) |
| `src/types/schedule.ts` | TypeScript types |

## Verification

1. Open `/calendar` — see day/week/month views with no errors
2. Schedule a prospect visit — event appears on calendar
3. Create a maintenance work order with scheduled date — event appears
4. Activate a lease — deadline events created for end date and rent dues
5. Click a calendar event — navigate to source entity
6. Filter by property — only that property's events show
