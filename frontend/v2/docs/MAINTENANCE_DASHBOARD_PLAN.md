# Maintenance Dashboard: plan

**Date:** 2026-12-29
**Scope:** `operations/maintenance` (today `released: false`). Maintenance requests, move-in / move-out and
contractors are separate tasks.
**Design:** the Figma image `01_Maintenance Dashboard` shows the agency Home page content, so it is used here
for visual style only (decided 2026-12-29). The page content follows the old app.

## Sources

- Old app: `maagi-ui/src/features/maintenance/` (`MaintenanceDashboardView.vue`, `useMaintenanceAgency.ts`,
  `maintenanceAgencyApi.ts`), route `/agency/maintenance`.
- Live API spec (`/openapi.yaml`). The dashboard, activity, emergency and overdue responses there are only
  `data: object`. All maintenance endpoints: [MAINTENANCE_API_ANALYSIS.md](MAINTENANCE_API_ANALYSIS.md).
- Read-only calls to the dev API on 2026-12-29. **That agency has no maintenance records**, so all lists were empty.

## What the old page shows

| Block           | Content                                                                                     | Source                      |
| --------------- | ------------------------------------------------------------------------------------------- | --------------------------- |
| Header          | Live / Polling indicator, Refresh, Create request                                           |                             |
| Alerts          | Emergency banner and overdue banner, only when the count is above 0                         | emergency and overdue lists |
| 4 cards         | Open, In progress, Completed this month, Average resolution time (with satisfaction rating) | dashboard                   |
| Quick actions   | Emergencies, Overdue, Process approvals (each with a count), Contractors                    |                             |
| By category     | Bar, count and percentage per category                                                      | dashboard                   |
| Recent activity | Latest 5: title, description, property, time, View                                          | activity                    |
| By property     | Table of requests per property                                                              | never appears (see below)   |

Updates: server-sent events (`/realtime/sse/maintenance`), a WebSocket, and 60 s polling as fallback.

### Old-app problems we will not copy

1. When a request fails, it shows **made-up sample data** (dashboard, activity). We show an error with Retry.
2. Average resolution time is hard-coded to 0, so the card always reads "N/A".
3. The "By property" table is fed a hard-coded empty list, so it never shows.
4. "Pending approval" falls back to the open count when the pending count is 0.
5. Emergency and overdue counts on the cards come from this month only; the banners use the full lists.
6. Raw responses are printed to the browser console.

## API

All `GET`, under `/api/v1/maintenance`.

| Endpoint              | Used for          | Response seen on dev                                                                                                                                                                                                              |
| --------------------- | ----------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `/dashboard`          | cards, categories | `quick_stats{open_requests, in_progress_requests, completed_this_month, pending_requests, overdue_items, …}`, `current_month.metrics{completion_rate, average_rating, total_requests, …}`, `year_to_date`, `category_breakdown[]` |
| `/activity?limit=5`   | recent activity   | `data: []`                                                                                                                                                                                                                        |
| `/requests/emergency` | banner and count  | `data: []`                                                                                                                                                                                                                        |
| `/requests/overdue`   | banner and count  | `data: []`                                                                                                                                                                                                                        |

`/analytics/kpis` also exists; the old dashboard does not call it and neither will we.

### Not verified (no data to look at)

- The fields of an activity item, a category item and an emergency / overdue request. They will be taken
  from the old app's types.
- Whether `completion_rate` and category `percentage` are 0–100 or 0–1.
- Whether `limit` works on `/activity` (we also cut to 5 in the browser).

These are typed as optional, and a missing field hides that piece of the row. **Before this page is called done,
it must be checked once against an agency that has records.**

## Page in v2

Top to bottom, restyled like the Figma (cards, spacing, header):

1. Title, subtitle, Refresh, Create Request.
2. Alert banners (emergency in destructive tone, overdue in warning tone).
3. Four cards: Open Requests, In Progress, Completed This Month, Avg. Resolution Time (satisfaction rating under it).
4. Requests by category (wide) and Quick actions (narrow).
5. Recent activity.

**Content follows the old app** (decided 2026-12-29): same wording and the same four cards, so the fourth stays
"Avg. Resolution Time" ("N/A", as in the old app) with the satisfaction rating under it. This replaces items 2
and 3 above where they differ. The requests list, create form and contractors are not in v2 yet: their links and
buttons show as "coming soon".

**Look:** the figure cards use v2's current card design (`StatCard`), not the Figma's (decided 2026-12-29). The
blocks below follow the Figma: cards with a
title and a link at the top right, in the Figma's three-column arrangement (categories and recent activity wide,
quick actions in the narrow right column). Not taken from the Figma, because the API has no data for them: the
date filter and the "vs last month" changes.

## Code structure

```
src/features/maintenance/
  api.ts            maintenanceKeys, getDashboard, listActivity, listEmergency, listOverdue
  types.ts
  display.ts        category and activity labels, percentages
  composables/useMaintenanceDashboard.ts
  components/       MaintenanceAlerts, MaintenanceStats, CategoryBreakdown, MaintenanceActivity,
                    MaintenanceLoadError
  views/MaintenanceDashboardView.vue
src/locales/{en,fr}/maintenance.json
```

Plus: the route in `workspaces/agency/routes.ts` and removing `released: false` from `maintenance` in
`navigation.ts`. TanStack Query for data; no new dependency.

## Phases

### 1. Data, route and the four cards

- `api.ts`, types, route, menu entry, locales, page header with Refresh.
- Edge cases: all zeros is a normal state, not an error; large numbers must not break the cards; a response
  without `quick_stats` is an error (`invalid_response`), never a row of zeros.
- Errors: skeletons while loading; failure shows message and Retry; 403 shows "you don't have access" without
  Retry; 401 is handled by the shared client; a failed refresh keeps the last figures and says they are old.
- Tests: figures, zeros, loading, error, retry, 403, bad response, French.

### 2. Alerts, categories and quick actions

- Emergency and overdue queries, banners, category bars, the old Quick Actions card with its counts (listed
  as "coming soon" until the pages exist). The "Process Approvals" count is `pending_requests` only; the old app
  fell back to the open count.
- Edge cases: no banner at 0; singular and plural; one list failing does not hide the other or the cards, and a
  failed list says "couldn't check" instead of silently showing no alert; unknown category shown as readable text;
  empty breakdown has an empty state; percentages clamped to 0–100; missing percentage computed from counts.
- Accessibility: bars carry their value as text; alerts are not colour-only.

### 3. Recent activity

- Latest 5, newest first: icon per type, title, description, property, relative time (as the old app words it).
- "View All Activity" is coming soon; the old per-row "View" returns with the request detail page.
- Edge cases: empty state; unknown type gets a generic icon; missing property or date leaves no gap or
  "Invalid Date"; long text truncates; its own loading, error and Retry.

### 4. Refresh and polish

- Refetch every 60 s while the tab is visible, on window focus, and on Refresh (all four queries).
- Refresh is disabled while running; failed background refreshes do not flash the page.
- A part that was refused (403) is not asked for again until the person presses Refresh.
- **Status 2026-12-29:** phases 1–4 are built. Still to do: the check against real records, and a look in a
  browser (screen sizes, dark mode).
- Phone to wide screen, light and dark, keyboard, French lengths.
- `type-check`, `lint`, `vitest`, `build`; then the check against real records.

## Security

- The backend decides what the agency and user may see; the UI never sends a tenant id.
- API text is rendered as text only (no `v-html`).
- No console logging of responses (they can hold names and addresses).
- Ids from the API are checked before they are put in a link.
- The dashboard is read-only: nothing on it changes data.

## Permissions

The old menu entry has no permission check, and the spec names none for these endpoints. v2 keeps the entry open
to agency profiles and relies on the 403 state.

## Open decisions

| #   | Question                                                                                                          | Plan assumes |
| --- | ----------------------------------------------------------------------------------------------------------------- | ------------ |
| A   | Resolution time: keep "N/A", or show the figure from `/maintenance/analytics` (unit not documented)?              | "N/A"        |
| C   | Live updates: 60 s refetch, or also the server-sent events stream like the old app? v2 has no stream support yet. | 60 s refetch |

## Maintenance Requests (next)

See [MAINTENANCE_REQUESTS_PLAN.md](MAINTENANCE_REQUESTS_PLAN.md), which also records what real records showed.

## Redesign (2026-12-29)

Follows the portfolio dashboard design the user sent, with maintenance data. The
four stat cards are unchanged.

Order: title and Refresh; alerts; stat cards; quick actions bar; requests by
category (bars) beside requests by status (donut); recent activity.

- Status counts reuse the request list's tab counts (same query key). "Other" is
  the total minus the four shown stages.
- Colours come from the brand's `--primary`. Donut shades: 52, 68, 84, 100%.
  With the default brand, light mode passes the ordinal palette check; dark mode
  misses one step gap by 0.001. The legend carries every number.
- Activity: 50 rows asked, five shown, "Load more" adds five. "Showing X of Y"
  counts the fetched rows.
- Left out: date range, "vs last month" trends, activity type tabs (only one type
  exists), actor and unit tags (not sent).
- The overdue list and contractor management: see CONTRACTORS_AND_OVERDUE_PLAN.md (built 2026-12-30).
- `category_breakdown` on dev totals 5 while the request list has 7.

## KPIs (2026-12-29)

The cards are now `GET /maintenance/analytics/kpis`: pending requests, emergency
requests, overdue items, completion rate. The banners and quick-action counts use
the same response, so `/maintenance/requests/emergency` and `/overdue` are no longer
called. `/maintenance/dashboard` now supplies only the category chart.

`completion_rate` has only been seen as 0 on dev; it is read as 0 to 100.
Open, In progress, Completed this month and the rating are no longer shown.

## Status card and recent activity (2026-12-29)

- Requests by status follows the design's Occupancy card: completed share in the
  ring (the KPI completion rate), status rows and a total.
- The emergency and overdue banners are removed: the cards already say it.
- Recent activity is a table with clickable rows.
- Recent activity now shows the newest requests (`GET /maintenance/requests`),
  because the activity feed sends no category. Tabs are the categories the
  dashboard reports, kept in `?activity=`. `/maintenance/activity` is not called.

## Requests by Status from the dashboard API (2026-12-30)

The card asked `GET /maintenance/requests` five times, once per status, on every load and refresh. It now reads
`quick_stats` of `GET /maintenance/dashboard`, which the page already loads: pending, in progress, completed this
month. Seen on dev with 5 requests: pending 3, in progress 2 (approved ones count as in progress); `open_requests`
repeats pending. Rejected, cancelled and older completed requests are not in it. No API gives
submitted, in review and approved apart, so the requests list counts them itself (MAINTENANCE_REQUESTS_PLAN.md).

## Live updates and satisfaction rating (2026-12-30)

- The page listens to `GET /realtime/sse/maintenance` (`useMaintenanceLive`, on the shared `useEventStream`). The "Live"
  badge shows only while that stream is open.
- The satisfaction rating is under the status totals: `average_rating` of this month, or of the year when the month has
  none, as the old card. "N/A" when nobody has rated.
