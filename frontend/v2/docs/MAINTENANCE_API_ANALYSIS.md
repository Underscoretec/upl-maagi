# Maintenance API: analysis

**Date:** 2026-12-29
**Sources:** `https://dev.api.maagi.utplco.com/openapi.yaml` (the file behind `/api-docs`), and `GET` calls on dev
as an agency admin. The agency has **no maintenance records**. No write endpoint was called, the live stream
was not opened, and other roles were not tried.

**87 endpoints**, 19 of them deprecated. Deprecated ones have a replacement and are not used in v2.

Result column: the status seen on dev. "Not called" means it writes data.
`{id}` calls used a made-up ID, so 404 is the correct answer there.

## Fix before relying on these (backend team)

| Endpoint | Problem |
| --- | --- |
| `GET /analytics/maintenance` | Returns **sample figures** for an empty agency: 25 requests, 20 completed, 15000 USD. |
| `GET /maintenance/contractors/onboarding/{id}` | Returns 200 with a **made-up record** for any ID. |
| `GET /maintenance/preventive/schedules/{id}/history` | Always 400 "invalid UUID length: 0". |
| `GET /maintenance/preventive/schedules/{id}/effectiveness` | Same. |
| `GET /maintenance/work-orders/{id}/timeline` | 501 not implemented. |
| `GET /maintenance/work-orders/routes/optimize/{contractor_id}` | 501 not implemented (with `date`). |
| `GET /maintenance/analytics/metrics` | Its required parameter `metric` is undocumented. `start_date` and `end_date` look ignored: the answer always says `period: month`. |

## Dashboard, KPIs and reports

| Endpoint | Result | Notes |
| --- | --- | --- |
| `GET /maintenance/dashboard` | 200 | `quick_stats`, `current_month.metrics`, `year_to_date.metrics`, `category_breakdown`, `recent_activities`, `upcoming_scheduled`, `alerts_and_warnings` |
| `GET /maintenance/analytics/kpis` | 200 | flat figures: active work orders, pending, emergency, overdue, completion rate, rating, monthly spend, available contractors |
| `GET /maintenance/analytics` | 200 with `start_date`, `end_date` | request, cost, performance, trend (12 months), category and contractor metrics |
| `GET /maintenance/analytics/metrics` | 200 with `metric` | `cost`, `performance`, `requests`, `contractors`, `categories`, `trends` (2026-12-30). `requests` has total, pending, in progress, completed, cancelled and priorities; no submitted, in review or approved |
| `GET /analytics/maintenance` | 200 with dates | **sample data, do not use** |
| `GET /maintenance/activity` | 200, `[]` | recent activity |
| `GET /maintenance/reports/history` | 200, `[]` | past reports |
| `POST /maintenance/reports/generate` | Not called | |
| `POST /maintenance/reports/{report_id}/export` | Not called | |
| `GET /realtime/sse/maintenance` | Not opened | live updates; optional `request_id` |

## Requests

| Endpoint | Result | Notes |
| --- | --- | --- |
| `GET /maintenance/requests` | 200 | **Two shapes**: `items` + `page_size` without filters, `requests` + `limit` with them. Send `page_size`; a `limit` parameter is ignored. See [the requests plan](MAINTENANCE_REQUESTS_PLAN.md) for what each filter does |
| `GET /maintenance/requests/emergency` | 200, `[]` | |
| `GET /maintenance/requests/overdue` | 200, `[]` | |
| `GET /maintenance/requests/{id}` | 404 | response fields documented: id, property_id, unit_id, unit_number, title, description, priority, status, category, created_at, updated_at |
| `GET /maintenance/requests/{id}/transitions` | 404 | allowed next actions |
| `POST /maintenance/requests` | Not called | required: `property_id`, `title`, `description`, `priority`; optional `unit_id`, `category` |
| `PUT /maintenance/requests/{id}` | Not called | unit_id, title, description, priority, category |
| `PATCH /maintenance/requests/{id}` | Not called | with `action`: approve, reject, assign, complete, cancel; without it, a partial update |
| `POST /maintenance/requests/{id}/transition` | Not called | body undocumented |
| `POST /maintenance/requests/{id}/attachments` | Not called | body undocumented |
| `POST /maintenance/requests/{id}/rating` | Not called | body undocumented |
| Deprecated | | `approve`, `assign`, `cancel`, `complete`, `reject` (use PATCH), `POST search` |

Priority: `low, medium, high, emergency`. The spec's status list starts at `pending`; real requests start at
`submitted` and go through `reviewing`, `assessing`, `approved`. Create also requires `requestor_type`, which the
spec omits.

## Work orders

| Endpoint | Result | Notes |
| --- | --- | --- |
| `GET /maintenance/work-orders` | 200 | same paging shape; **`items` is `null` when empty** |
| `GET /maintenance/work-orders/overdue` | 200 | **`data` is `null` when empty** |
| `GET /maintenance/work-orders/{id}` | 404 | |
| `GET …/{id}/timeline`, `…/routes/optimize/{contractor_id}` | 501 | |
| `POST /maintenance/work-orders`, `/batch`, `/auto-schedule`, `/recurring-template` | Not called | bodies undocumented |
| `PUT`, `PATCH /maintenance/work-orders/{id}` | Not called | actions: assign, schedule, start, complete, cancel, suspend, resume |
| `POST …/{id}/approve-budget`, `/progress`, `/rating` | Not called | |
| Deprecated | | `assign`, `cancel`, `complete`, `resume`, `schedule`, `start`, `suspend` (use PATCH), `POST search` |

## Contractors

| Endpoint | Result | Notes |
| --- | --- | --- |
| `GET /maintenance/contractors` | 200, `[]` | no paging documented |
| `GET …/available`, `…/emergency` | 200 with `category` | 400 without it |
| `GET …/expiring-certifications`, `…/expiring-insurance` | 200, `[]` | |
| `GET …/{id}` | 404 | |
| `GET …/onboarding`, `…/onboarding/{id}` | 200 | `{id}` is made-up data, see above |
| `POST /maintenance/contractors` | Not called | body undocumented |
| `PUT`, `PATCH …/{id}` | Not called | actions: activate, deactivate, suspend, blacklist |
| `PUT …/{id}/availability`, `POST …/{id}/rating` | Not called | |
| `POST …/find-best`, `…/performance/report` | Not called | |
| `POST …/onboarding/{id}/advance`, `/reject` | Not called | |
| Deprecated | | `activate`, `blacklist`, `deactivate`, `suspend` (use PATCH), `POST search` |

## Preventive maintenance

| Endpoint | Result | Notes |
| --- | --- | --- |
| `GET …/preventive/calendar` | 200 | `start_date` and `end_date` required, at most 90 days. Used by the v2 Calendar |
| `GET …/preventive/schedules` | 200, `[]` | |
| `GET …/preventive/schedules/{id}` | 404 | |
| `GET …/{id}/history`, `…/effectiveness` | 400 | broken, see above |
| `POST`, `PUT`, `DELETE` schedules, `…/{id}/execute`, `…/generate-work-orders` | Not called | bodies undocumented |

## Owner and renter portals (not part of the agency app)

| Endpoint | Result as agency admin |
| --- | --- |
| `GET /owners/me/maintenance` | **401** "no owner profile". v2 may treat a 401 as an ended session, so never call it for agency users |
| `GET /renters/me/maintenance`, `…/{id}` | 404 `RENTER_PROFILE_NOT_FOUND` |
| `POST /renters/me/maintenance`, `PATCH …/{id}`, `PUT …/{id}/rating` | Not called |

## What this means for v2

- **Dashboard:** `/dashboard`, `/activity`, `/requests/emergency` and `/requests/overdue` all respond, so
  [the plan](MAINTENANCE_DASHBOARD_PLAN.md) stands. `/analytics/kpis` repeats the dashboard figures.
  Money can arrive with an empty currency when the amount is 0.
- **Requests (next module):** the best documented group. Use `page_size`, and `PATCH` with `action`.
- **Work orders, contractors, preventive:** request bodies are undocumented, so forms need the backend team's
  field lists first. Treat `null` lists as empty.
