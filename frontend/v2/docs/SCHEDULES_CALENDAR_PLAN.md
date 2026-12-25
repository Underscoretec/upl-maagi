# Schedules and Calendar in v2: implementation plan

Status: draft, waiting on the [open questions](#9-open-questions). Written 2026-12-24.

## 1. Scope

| In | Out |
| --- | --- |
| `agency.schedules` (`operations/schedules`): list, details, create, edit, pause, resume, delete, run now, run history | Preventive maintenance management pages |
| `agency.calendar` (`operations/calendar`): month, week, day, list; create event; event details | Editing or deleting an event from the calendar (the old app has neither) |
| Preventive maintenance items shown on the calendar | "Test notification": the old app has no button, and the server does not send anything yet |
| | `run-due`, `upcoming`, cron status: no old screen uses them |

Both menu entries already exist in `workspaces/agency/navigation.ts` and show "coming soon".

Decisions taken: preventive maintenance on the calendar only; old bugs are fixed, not copied; FullCalendar for the calendar; backend code may be read once to learn the API shapes.

Old sources: `maagi-ui/src/views/{SchedulingView,CalendarView}.vue`, `components/scheduling/*`, `composables/scheduling/*`, `features/calendar/components/CreateEventModal.vue`.

## 2. API contract

The published spec describes these bodies only as `object`. The shapes below come from reading the Go handlers on 2026-12-24. **They have not been checked against a running server** (Phase 0).

### Calls

| Use | Call | Notes |
| --- | --- | --- |
| Types | `GET /schedules/definitions?active_only=true` (`category`) | `{ definitions, total }` |
| List | `GET /schedules?status&limit&offset` | `{ schedules, total, limit, offset }`. No search, no type filter. Not `page`/`page_size`, so `toPaginated` needs an adapter |
| One | `GET /schedules/{id}` | |
| Create | `POST /schedules` | `definition_id*`, `name*`, `description`, `cron_expression`, `timezone`, `config`, `start_date`, `end_date`, `occurrence_type`, `event_start_time`, `event_end_time` |
| Edit | `PUT /schedules/{id}` | Every field optional; an absent field is unchanged |
| Delete | `DELETE /schedules/{id}` | |
| Pause, resume | `POST /schedules/{id}/pause`, `/resume` | Returns the schedule |
| Run now | `POST /schedules/{id}/run-now?force=true` | 202. Without `force`, 409 unless the schedule is already due |
| History | `GET /schedules/{id}/history?limit&offset` | `{ executions, total }` |
| Events | `GET /schedules/calendar?start_date&end_date` | RFC3339. Returns an array |
| New event | `POST /schedules/events` | `definition_id*`, `calendar_event_type*`, `event_title*`, `event_start_time*`, `event_end_time`, `is_all_day`, `event_location`, `event_description`, `timezone` |
| Maintenance | `GET /maintenance/preventive/calendar?start_date&end_date` | `YYYY-MM-DD`, 90 days at most |

### Behaviour that shapes the design

1. **Type settings** are described by `config_schema` on the definition: `{ field: { type, required, default, validation, description } }`. `required_fields` and `optional_fields`, which the old form reads, are never filled.
2. **A schedule response has no** `occurrence_type`, `schedule_type`, `last_error` or event fields. One-time means an empty `cron_expression`. The type name comes from `schedule_definition_id`.
3. **`success_rate` is already 0 to 100.** Run counts are `total_executions`, `successful_executions`, `failed_executions`.
4. **One recurring schedule per type per agency** (invoice generation: per lease). A second one returns 409.
5. **For a one-time schedule, never send `cron_expression` or `timezone` on edit**: the server tries to work out a next run from an empty expression and answers 500.
6. **Many user mistakes come back as 500**, not 400: bad cron, missing or mistyped setting, pause of a non-active schedule, resume of a non-paused one, edit of a completed or cancelled one, edit conflict. The client must prevent these.
7. **Completed and cancelled** schedules cannot be edited.
8. **The calendar returns only events made with `POST /schedules/events`.** Schedules made with `POST /schedules`, including "one-time", never appear there.
9. A **recurring** calendar event is returned whatever the date range, without repeats. Place it at `event_start_time ?? next_run_at`; skip it if both are empty.
10. **Paused** events are not returned.
11. The **maintenance calendar** returns work orders of every kind. Keep `type === 'preventive'`. Items are in `scheduled_activities`.
12. The server assumes `America/New_York` when `timezone` is missing. Always send one.

## 3. Old bugs fixed in v2

Found by reading the code, not by running the old app.

| Old behaviour | v2 |
| --- | --- |
| Type settings never show, so types with a required setting cannot be created | Build fields from `config_schema` |
| "Run Now" calls `/trigger`, which does not exist | `/run-now` |
| Success rate is multiplied by 100 again (100% shows as 10000.0%) | Show as sent |
| Detail metrics read `total_runs`, `successful_runs`, `failed_runs`, which are not sent | Read `*_executions` |
| Page 2 of the list is empty (the page is cut twice) | Page once |
| "All" keeps the previous status filter; "With failures" does nothing | Filters work, and live in the URL |
| Edit shows UTC times as local, so each save shifts them | Convert both ways |
| A new event's local time is saved as UTC | Convert local to UTC |
| Clicking a day can pre-fill the day before, east of UTC | Use the local calendar date |
| `Africa/Abidjan` is not in the timezone list | All zones from `Intl.supportedValuesOf('timeZone')`, browser zone by default |
| Clearing a description is not saved | Send `""` |
| Detail page and history are partly English only | EN and FR |

## 4. Structure

```
features/schedules/
  api.ts  types.ts  schemas.ts  cron.ts  configSchema.ts  status.ts  errors.ts  routes.ts
  composables/  useScheduleList.ts  useScheduleActions.ts
  components/   ScheduleTable, ScheduleStatusBadge, ScheduleFormDialog, CronField,
                ScheduleConfigFields, ScheduleHistory
  views/        SchedulesListView, ScheduleDetailView
features/calendar/
  api.ts  types.ts  schemas.ts  events.ts  dates.ts
  composables/  useCalendarEvents.ts
  components/   CalendarBoard (FullCalendar), EventFormDialog, EventDetailDialog
  views/        CalendarView
locales/{en,fr}/  schedules.json  calendar.json
```

State owners and contracts (from the `vue-best-practices` skill; read its four core references before coding):

| Owner | Holds | Contract |
| --- | --- | --- |
| `SchedulesListView` | URL filters, search, page; which dialog is open | Passes rows down; receives `view`, `edit`, `action` |
| `ScheduleTable` | Row selection | `rows`, `pending` in; emits actions with ids |
| `useScheduleActions` | Mutations, pending ids, bulk summary, query invalidation | Used by list and detail |
| `ScheduleFormDialog` | Form values, dirty state, save | `open`, `scheduleId?` in; `update:open`, `saved` out |
| `ScheduleHistory` | Its own paged query | `scheduleId` in |
| `CalendarView` | Type filter; which dialog is open | Passes merged events down; receives `range`, `pickDate`, `pickEvent` |
| `CalendarBoard` | The FullCalendar instance and its lifecycle | `events`, `locale` in; no API calls |
| `useCalendarEvents` | Events and maintenance queries for the visible range, merged and normalised | `range` in; `events`, `isLoading`, `errors`, `refetch` out |

- Server data through TanStack Query with key factories; every call takes the `AbortSignal`.
- Forms with zod and vee-validate. Controls are shadcn (`Dialog`, `Table`, `Select`, `Badge`, `Empty`, `Skeleton`, `ConfirmActionDialog`, `DatePicker` plus `Input type="time"`).
- New route: `operations/schedules/:id` (`agency.schedules.view`, `navRoute: 'agency.schedules'`).
- New dependency: `@fullcalendar/{core,vue3,daygrid,timegrid,list,interaction}`, loaded only by the calendar route, themed with tokens from `main.css`. Record the size change in the pull request.

## 5. Phases

Each phase ends with `type-check`, `lint`, `vitest` and `build` passing, EN and FR, light and dark, 360 px and desktop. One pull request per phase.

### Phase 0: confirm the contract

- With a test account on dev, record one real response per GET call and compare with section 2.
- Check whether calendar types exist in the definitions list.
- Raise the [backend issues](#8-backend-issues-to-report).

Done when section 2 is confirmed or corrected.

### Phase 1: Schedules, read only

- `api.ts`, `types.ts`, list and detail routes.
- List: name and description, type, schedule in words (raw cron as fallback), status, next run, success rate and counts. Filters: all, active, paused, with failures. Search on name, description and type. 20 per page. Filters, search and page in the URL.
- Header counts: total, active, paused, with failures.
- Detail: metadata, four metrics, settings (readable values, no raw JSON dumps), dates, run history with "load more".

Search and "with failures" have no server parameter. Plan: fetch all schedules in batches of 100 (cap 1,000, with a notice if reached) and filter in the browser. This departs from the guide's "do the work on the server" rule; see question 1.

Done when every value matches the API response.

### Phase 2: create and edit

- Dialog, as in the old app: type, recurring or one-time, name, description, frequency (presets: hourly, daily 9:00, Monday 9:00, 1st of month 9:00, weekdays 9:00, every 15 minutes, custom), timezone, start and end, type settings.
- Settings by field type: string (with allowed values as a select; pattern), integer (min, max), boolean, date, array (multi-select for allowed values, chips otherwise). Pre-fill defaults.
- Cron: five fields, each range checked. No six-field (seconds) expressions.
- Edit sends only changed fields. `config` is sent whole, keeping keys the form does not show.
- One-time: event time is read only on edit (question 3).
- Unsaved-changes warning; submit disabled while saving.

Done when a create and an edit round-trip with no time shift in a non-UTC browser zone.

### Phase 3: actions

- Pause (active only), resume (paused only), delete, run now, bulk pause, resume and delete.
- Confirm delete, bulk delete and run now. The run-now text says it really runs: messages may be sent and invoices created.
- Bulk: only rows the action applies to, a few requests at a time, then one summary ("3 paused, 1 failed") naming the failures. Failed rows stay selected.
- After success or failure, refetch.

### Phase 4: calendar

- Month, week, day, list; today, previous, next; French locale; at most 3 events per day cell, then "+n".
- Type filter: the old six plus follow-up and delivery, which the old create form offers but the filter did not.
- New event dialog: title, type, date, all day, start, end, location, description. Opened by the button or by clicking a day.
- Event details dialog.
- "Upcoming, next 30 days" panel (question 4).

Done when an event created in one time zone shows at the right time in another, and an all-day event stays on the same date.

### Phase 5: preventive maintenance on the calendar

- Second query for the visible range; keep preventive items; own colour, label and filter entry; read-only details (no link, Maintenance is not released). No cost or contractor fields.
- If this call fails or returns 403, the rest of the calendar still works, with a small notice.

### Phase 6: hardening

- Edge cases below, accessibility pass (keyboard, labels, not colour alone), tests, docs (`folder_structure.md`).
- Playwright and screenshots only if asked.

## 6. Edge cases and errors

| Case | Handling |
| --- | --- |
| No schedules; no match for filters | Two different empty states; "clear filters" on the second |
| Loading; load failure | Skeletons; error with retry |
| Bad or unknown id, other agency's id (400, 404) | "Schedule not found" with a way back |
| Page number past the end (after delete or bad URL) | Go to the last page |
| 409 on create | "A schedule of this type already exists" |
| 409 on run now | Explain it is not due or not active |
| 500 on pause, resume, edit | Say the action failed, refetch so the real state shows |
| 401 | The shared client refreshes, then signs out |
| 403 | "You do not have access"; hide the action |
| Offline or timeout | Message with retry. Never auto-retry create or run now: it could run twice |
| Double click | Button disabled while pending |
| Unknown status, type or setting type from the server | Neutral badge or raw label; a required setting that cannot be edited blocks create with a reason |
| Deleted or inactive definition | Show "Unknown type"; editing name and timing still works |
| Invoice generation (needs an object setting) | Not offered in the type list (question 2) |
| End before start; event end before start; past date | Blocked; blocked; allowed with a warning |
| Recurring start date after end date; end date already past | Blocked; warned |
| Clearing a saved start or end date | Not possible through the API; the field says so |
| Daylight saving changes | Convert with `Intl`, test with a zone that has them |
| Calendar types missing | New event disabled with a reason. "Delivery" uses the meeting definition, as before |
| Fast month changes | Abort older requests |
| Week or month view spanning a year | Test date math; maintenance range stays under 90 days |

API messages are never shown to users; map status and code to text in `errors.json`.

## 7. Security

- Titles, descriptions, locations, settings and run errors are rendered as text only. No `v-html`, including FullCalendar event content.
- Event colours come from a fixed map of our tokens, never from API data.
- Never send `tenant_id` or a user id. Encode ids in paths.
- No schedule or event data in `localStorage` or logs. Clear the query cache on sign-out (existing behaviour).
- Run errors may contain recipient data: show only on the detail page.
- Recipient lists (financial report): validate as email addresses and confirm before saving.
- Hiding a button is not protection; see below.

## 8. Backend issues to report

Seen in code, not tested against a server. The first is serious and should be raised before release.

1. **Schedule routes check no permission.** Only sign-in and agency context are applied; the permission-checking registration exists but is not used. Any signed-in user of an agency, possibly a renter or owner portal user, could create, run or delete schedules. There are also no `schedules:*` permissions, so v2 cannot hide actions by permission.
2. User mistakes answer 500 instead of 400 or 409 (section 2, point 6).
3. Test notification reports "queued" but sends nothing.
4. Schedule responses lack `occurrence_type`, event fields and `last_error`.
5. A generic "one-time" schedule does not appear on the calendar.
6. The list has no search or failure filter.
7. The spec has no request or response schemas for Scheduling and Preventive Maintenance.

## 9. Decisions (2026-12-25)

These replace anything above that says otherwise.

| Topic | Decision |
| --- | --- |
| Search, "with failures" filter and count | Held: the API cannot do it, and filtering is server side only |
| Calendar event type filter | Held for the same reason (the calendar API has no type parameter) |
| Invoice generation | Listed; not offered in the create form (it needs structured `invoice_config`). The old app has no working way to create it from a lease |
| "One-time" option | Kept, as in the old app. Such schedules never appear on the calendar |
| "Upcoming 30 days" and lease expiries | Built; expiries need `leases:read`, and only future ones exist |
| Platform admin | `admin.schedules` and `admin.schedules.view`, linked from the admin home page |
| "Run now" | `force=true`, behind a confirmation |
| Who sees the pages | All agency staff, until the server has permissions |

Phase 0 (checking the response shapes against a running server) is **not done**: no
test account was available. The shapes in §2 come from the server code.
