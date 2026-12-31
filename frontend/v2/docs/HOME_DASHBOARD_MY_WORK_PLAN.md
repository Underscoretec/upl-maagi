# Home Dashboard and My Work: implementation plan (v2)

Status: **approved. Phases 0-17 built.**

## Decisions

| Topic                           | Decision                                                                                                            |
| ------------------------------- | ------------------------------------------------------------------------------------------------------------------- |
| Menu                            | A Home group with two items, Dashboard and My Work                                                                  |
| Date picker                     | Removed                                                                                                             |
| KPI change                      | Percentage, worked out from the count change                                                                        |
| To watch, with `financial:read` | Named list as the mockup, from `GET /payment-exceptions`                                                            |
| To watch, without it            | The old count alerts                                                                                                |
| Portfolio                       | Old app's rows: occupied and vacant always; reserved, maintenance and other when above 0. Clicking opens Properties |
| Payments to prepare             | "View details" opens the Ledger                                                                                     |
| Record payment (quick action)   | Opens the Ledger                                                                                                    |
| Recent activity                 | From the overview's `recent_activity`; tabs by event type; "View all" expands inside the card                       |
| Where clicks go                 | As the old app (table in section 3)                                                                                 |
| Lease data                      | The dashboard calls no lease API; it only links to the Leases pages                                                 |
| Lease approval items            | Open the v2 prospect page                                                                                           |
| Cancel task                     | Asks to confirm                                                                                                     |
| My Work look                    | No mockup: old content, current v2 design, polished                                                                 |

Sources: old app (`maagi-ui/src/features/home/`, `services/reportingApi.ts`, `services/tasksApi.ts`),
API docs (`docs/api/paths/reporting.yaml`, `tasks.yaml`), current v2 code, and the dashboard mockup.

## 1. How the old app works

### Dashboard (`/agency/overview`, `OverviewView.vue`)

| Block                                                                                     | Data                                                                                 | Click goes to                                                        |
| ----------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------ | -------------------------------------------------------------------- |
| 5 KPIs: active owners, managed properties, units, active leases, occupancy                | `kpis`, `portfolio.total`, `trends`                                                  | Owners (active), Properties, Properties, Leases (active), Properties |
| Portfolio ring: occupied, vacant, maintenance, reserved, total                            | `portfolio`                                                                          | Properties; legend rows open the Units list                          |
| Engagements by type, split Active / In setup / Closed                                     | `kpi-dashboard` → `engagement_stats.by_type_and_status`, fallback `mandates.by_type` | Engagements                                                          |
| Financial cycle (needs `financial:view`): collection rate, overdue accounts, to reconcile | `financial_cycle`                                                                    | Accounts                                                             |
| Leasing: prospects, viewings, applications, move-ins, expiring ≤60 days                   | `leasing`                                                                            | Prospects, Leases                                                    |
| To watch: counts only, non-zero, max 5, fixed priority order                              | `to_watch`, `financial_cycle`, `leasing`                                             | The matching list                                                    |
| Quick actions (6)                                                                         | static                                                                               | Create pages                                                         |
| Recent activity                                                                           | `recent_activity`                                                                    | nothing                                                              |

Engagement status buckets: `active` → Active; `draft`, `paused` → In setup; anything else → Closed.

### My Work (`/agency/my-work`, `MyWorkView.vue`)

- KPIs: My open (`counts.mine`), Overdue and Due today (`my-work.kpi_counts`), Agency queue (`counts.agency`).
- Queue (`GET /reporting/my-work/items?scope=mine|all|unassigned&limit=100`): tabs with counts, filters
  (work type, priority, search), 8 rows a page. Filtering and paging happen in the browser.
- Right rail: My agenda (`my-work.my_agenda`) and Quick actions.
- New task (`POST /tasks`): title required (max 200), category, priority (default medium), assignee
  (default me), due date, description (max 2000).
- Row actions for task rows: Start (open or snoozed), Complete, Reassign, Log time (tasks only; `45`,
  `1h30`, `1:30`), Snooze (24 h), Cancel. All through `PATCH /tasks/{id}`.
- Rows owned by another module link out: maintenance → request; approval of a prospect → approval
  screen; payment exception → Payments approvals; succession review → owner.

## 2. API

| Endpoint                                                             | Used for                | Permission                                   |
| -------------------------------------------------------------------- | ----------------------- | -------------------------------------------- |
| `GET /reporting/agency-overview`                                     | Dashboard               | `financial_cycle` only with `financial:view` |
| `GET /reporting/kpi-dashboard`                                       | Engagement split        | not documented                               |
| `GET /reporting/my-work`                                             | KPIs, agenda            | any signed-in user                           |
| `GET /reporting/my-work/items`                                       | Queue (`limit` max 200) | not documented                               |
| `POST /tasks`, `PATCH /tasks/{id}`                                   | Create and act          | `tasks:write` (per old app)                  |
| `GET /payment-exceptions`                                            | Dashboard "To watch"    | `financial:read`                             |
| `GET /users`                                                         | Assignee picker         | as in `properties/staff.ts`                  |
| `GET /realtime/sse/{properties,maintenance,financial,notifications}` | Live refresh            |                                              |

The API docs give no response schema for these (`APIResponse` only), except an example for
`my-work/items`. The field shapes come from the old app's types, so Phase 0 checks them on real responses.
The old app mentions a `month` parameter for the overview and says the backend does not read it.

**Owner Activities** (`/owners/me/activities`, `/recent`, `/urgent`) return the activity of the signed-in
owner. They belong to the owner portal, so agency users cannot use them for this card (to confirm on a real
call). The other sources are `recent_activity` in the overview and `GET /maintenance/activity`.

## 3. Screen behaviour

### Dashboard

- **KPI cards**: change = `delta / (value − delta)`; occupancy uses points. No line when there is no
  baseline or the base is 0.
- **To watch (finance)**: oldest first, first 4 as in the mockup. Name = `payee_name`, tag = the `kind`
  label already translated for Payouts, "waiting N days" from `since` (left out when null), amount.
  A row opens Payouts → approvals only with `disbursements:prepare`, else it is not a link.
  Empty list → "all caught up". 403 or failure → its own message, the rest of the page works.
- **To watch (others)**: old counts, only those above 0, max 5, each linking to the filtered list; a link
  the person may not open is plain text.
- **Ledger links** need `financial_control:view`; without it the link and the quick action are hidden.
- **Portfolio**: v2 has no Units list, so every row opens Properties.

- **Activity tabs**: Maintenance = `maintenance`; Finance = `payment`; Properties = `property`, `lease`,
  `move_in`, `move_out`, `owner`. Unknown types show under All only. Rows are not clickable, as in the old app.

### Where each click goes (old app → v2 route)

| Click                                                      | v2 destination                                                                |
| ---------------------------------------------------------- | ----------------------------------------------------------------------------- |
| Active owners                                              | `agency.owners?status=active`                                                 |
| Managed properties, Units, Occupancy                       | `agency.properties`                                                           |
| Active leases, Move-ins                                    | `agency.leases?status=active`                                                 |
| Portfolio "View details" and rows                          | `agency.properties`                                                           |
| Engagements "View details"                                 | `agency.engagements`                                                          |
| Payments to prepare: "View details", overdue, to reconcile | `agency.ledger`                                                               |
| Leasing "View details", Prospects, Applications            | `agency.prospects`                                                            |
| Viewings                                                   | not clickable                                                                 |
| Leases expiring ≤60 days                                   | `agency.leases?expiring=1`                                                    |
| Urgent maintenance                                         | `agency.maintenanceRequests`, open statuses, highest priority (see section 7) |
| New maintenance                                            | `agency.maintenanceRequests?status=submitted`                                 |
| Owner decisions                                            | `agency.owners`                                                               |
| Statements to distribute                                   | `agency.statements`                                                           |
| Add property / Add owner                                   | `agency.properties.new` / `agency.owners.new`                                 |
| New lease / New engagement                                 | `agency.leases.new` / `agency.engagements.new`                                |
| Record payment                                             | `agency.ledger`                                                               |
| Create work order                                          | `agency.maintenanceRequests.new`                                              |

A destination the person has no permission for is not offered as a link.

### My Work (proposed layout, for your approval)

1. Header: title, subtitle, live marker, last updated, "New task".
2. Four KPI cards (`StatCard`): My open, Overdue, Due today, Agency queue.
3. Main column: pill tabs (My work, Agency queue, Unassigned) with counts; search and filters; table with
   title, type badge, unit, priority, due date, actions menu; pagination. Cards instead of a table on phones.
4. Side column (below on small screens): My agenda, Quick actions.

## 4. Design in v2

- New folder `features/home/` (`api.ts`, `types.ts`, `display.ts`, `schemas.ts`, `components/`,
  `composables/`, `views/`), strings in `locales/{en,fr}/`.
- Data with TanStack Query. Each block loads, fails and retries on its own, as on the maintenance dashboard.
- Reuse: `StatCard` (already has change, label and "view details"), `Card`, `Tabs` (pill), `Table`,
  `Dialog`, `Select`, `DropdownMenu`, `DatePicker`, `Skeleton`, `Empty`, `ListPagination`, `ListSearch`,
  `FilterPill`, `useEventStream`.
- No chart library: ring in SVG and bars in HTML, with theme tokens (light and dark).
- Forms with zod + vee-validate. Queue filters, tab and page kept in the URL.
- No WebSocket (the old app used one for counters): live streams plus a timed refresh instead.

## 5. Edge cases and errors

**Loading and failures**

- First load: skeletons per block. One failed block shows its own message and Retry; the rest work.
- Failed refresh: keep the last figures and say they may be out of date.
- 403: "no access" message, no automatic retry. 401: handled by the API client. Network and 5xx: Retry.
- Messages come from error codes, never the API's English text.

**Data**

- `null` or missing arrays and blocks count as empty; unknown `type`, `status`, `work_type`, `priority`
  fall back to a neutral label and icon.
- `trends` missing (no baseline yet) → no change line. `financial_cycle` missing → hide the card, do not
  show zeros.
- Total units 0 → empty ring, no division by zero. Rates kept within 0 to 100.
- Long names and French strings truncate with the full text on hover.
- Date-only due dates are compared by calendar day. The old app can mark a task due today as overdue.

**Queue and tasks**

- More items than the limit: say "showing 100 of N", because tab counts cover everything.
- Filters or an action leaving the page empty → go to the last page with rows.
- Separate empty states for "nothing to do" and "no match" (with Clear filters).
- One action per row at a time; buttons disabled while it runs.
- Tasks opened by a module cannot be completed or cancelled (409 `TASK_MANAGED_BY_SOURCE`). The queue row
  does not say which tasks these are, so show a clear message on 409 and refresh.
- 404 or conflict on a task someone else changed → message and refresh.
- Cancel asks for confirmation.
- No `tasks:write` → no New task button and no row actions.
- `GET /users` refused or failing → assignee offers "Me" only, with a note.
- Dialogs: keep input after a failed save, block double submit, warn on unsaved changes.
- Time entry: whole minutes, limit 31 days, clear format hint.
- A link to a page that is not released (tax) or not permitted is shown as plain text.

## 6. Phases

Each phase is small and ends with type-check, lint, unit tests and build. Playwright only when you ask.

| Phase | Work                                                               | Done when                                 |
| ----- | ------------------------------------------------------------------ | ----------------------------------------- |
| 0     | Settle section 7; check real responses (read-only, with your OK)   | Response shapes written down              |
| 1     | Dashboard data: types, API calls, query keys, mappings, unit tests | Null and unknown values covered           |
| 2     | Home group in the menu, two routes, page shells, EN/FR             | Both pages reachable                      |
| 3     | Dashboard header and five KPI cards with loading and error states  | Figures match the API                     |
| 4     | Portfolio card                                                     | Zero units handled                        |
| 5     | Engagements by type                                                | Missing matrix falls back                 |
| 6     | Payments to prepare and Leasing cards                              | Links and permissions correct             |
| 7     | To watch: named list and count alerts                              | Both roles tested                         |
| 8     | Quick actions                                                      | Hidden without permission                 |
| 9     | Recent activity: tabs, date groups, expand                         | Unknown types shown under All             |
| 10    | My Work data and KPI cards                                         | Null and unknown values covered           |
| 11    | Queue: tabs, table, filters, paging, links                         | Works on phone and desktop                |
| 12    | Agenda and side column                                             | Empty states handled                      |
| 13    | New task dialog                                                    | Validation and failed save tested         |
| 14    | Row actions: start, complete, snooze, cancel                       | 409 and 404 tested                        |
| 15    | Reassign and log time                                              | User list failure tested                  |
| 16    | Live refresh on both pages                                         | A change elsewhere appears without reload |
| 17    | Polish: dark mode, keyboard, FR, responsive; e2e specs written     | Full checks pass                          |

## 7. To check before or during Phase 0

1. **Activity tabs**: lease, move and owner events are placed under Properties. The old app had no tabs, so
   say if they belong elsewhere.
2. **Urgent maintenance**: the old link filters `priority=urgent`, but v2 knows `low`, `medium`, `high` and
   `emergency`. Real data will show which one the overview counts.
3. **Task records in tax**: tax is not released in v2, so those links are plain text.
4. **Real responses**: Phase 0 needs your OK to sign in to the dev API and read (no writes).
