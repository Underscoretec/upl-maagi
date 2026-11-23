# Move-ins / Move-outs — Operations workspace ("Entrées / sorties")

> **Status:** Draft (scoping). Recommended as the next feature build — operationally
> self-contained, low finance-model coupling.

## Revision History

| Date | Rev | Notes |
|---|---|---|
| 2026-10-19 | 0.1 (draft) | Initial scope from PMS Dashboard Positioning companion §20–23 (+ My Work / Overview surfaces). Domain, data model, lifecycle, API, authz, FE, phasing, prioritization. |

## Problem / Context

The companion positions **"Entrées / sorties" (Move-ins / Move-outs)** as a top-level
**Operations** destination — the workspace that runs the physical handover at both ends
of a lease: readiness, condition inspection (**état des lieux**), meter readings, key
custody, and (on exit) deposit settlement. Today this lifecycle is fragmented:

- A `rental.TenantMoveInEvent` exists (`move_in_date`, `keys_handed_over`) but there is
  **no operations workspace** and no durable handover records behind it.
- The **renter portal** has `RenterMoveInChecklistView.vue` / `RenterMoveOutProcessView.vue`
  (renter-facing checklists) — but no **agency-side** operations surface to schedule,
  run, and track handovers across the portfolio.
- There is **no condition-report / état-des-lieux data model**, no **meter-reading**
  record, and no **key-custody/inventory** record (only a lone `property_inspection`
  column on the property table).
- Lease **activation on the effective date** is in place (IF-13), and **deposit-return
  settlement** exists (`rental/application/services/settlement_service.go`) — but neither
  is driven by a handover record, so the readiness guards the companion describes
  (Contract · Financial · Property-readiness · Handover · Effective-time) aren't enforced.

The companion surfaces that need this: the Operations nav item, My Work tasks ("Prepare
move-in inspection", "Condition assessment", "Key handover"), the Overview "planned
move-ins" KPI, and the agenda (visit / condition assessment / key handover).

## Goals

- One **agency Operations workspace** listing planned / in-progress / completed move-ins
  and move-outs, filterable, with a per-case drawer that runs the handover end to end.
- Durable handover records: **condition report** (état des lieux, entry + exit) with
  room/item lines + photos + acceptance, **meter readings**, and **key custody/inventory**.
- The **readiness guards** that gate lease **activation** (move-in) and **deposit
  settlement** (move-out), wired to the existing activation + settlement paths.
- Feed the existing surfaces: My Work tasks, Overview KPI, calendar/agenda.

## Non-goals

- Replacing the renter-portal checklists (they stay; the agency workspace complements them).
- A general facilities/maintenance inspection system (move-handover inspection only;
  maintenance has its own work-order flow).
- Full IoT/meter-provider integration (meter **readings** are captured manually here).

## Domain model

A **MoveEvent** is one handover for a lease — `direction` = `move_in | move_out` — moving
through a small lifecycle and owning the handover artifacts.

```mermaid
stateDiagram-v2
    [*] --> scheduled: book date + assignee
    scheduled --> in_progress: begin handover
    in_progress --> inspection_done: condition report captured
    inspection_done --> completed: keys + meters recorded (+ deposit on move-out)
    scheduled --> cancelled
    in_progress --> cancelled
    completed --> [*]
    cancelled --> [*]
```

Artifacts owned by a MoveEvent:
- **ConditionReport** (état des lieux) — a header + **line items** (area/item, condition,
  notes, photo refs) + acceptance (who signed, when). One entry report on move-in, one
  exit report on move-out; the exit report diffs against the entry report to drive
  deductions.
- **MeterReading** — per utility (water/electricity/gas), value + unit + reading date +
  photo ref.
- **KeyCustody** — key/badge inventory handed over or returned, count + holder + timestamp.

### Readiness guards (companion §22 "Lease activation timing")

Move-in **gates lease activation**: a lease may be signed with a future effective date;
activation fires automatically at the effective timestamp **only when** the guards pass,
else raise an exception for authorized resolution.

| Guard | Requirement |
|---|---|
| Contract | all required signatures; approved version; no superseding amendment |
| Financial | first-payment components confirmed per active policy (IF-13 already ensures the first invoice/account) |
| Property readiness | no blocking inspection defect; utilities/access ready |
| Handover | key inventory + delivery acceptance recorded |
| Effective time | now ≥ lease effective timestamp |

Move-out **gates deposit settlement**: the exit condition report + meter finals feed the
existing `settlement_service` (deductions → deposit return); occupancy/lease close, but
the **renter account/debt stays open** if a balance remains (companion "Debt rule").

## Data model

New tables in the **`rental`** schema (handover is a rental/operations concern), Money as
JSONB where applicable, forced RLS (`tenant_id = app.current_tenant()`), `app_user` CRUD
via schema default privileges (confirm the `rental` schema has the same default-priv setup
as `financial`; else add explicit grants). All `migration_role`-runnable.

| Table | Key columns |
|---|---|
| `rental.move_events` | `id, tenant_id, lease_id, direction (move_in\|move_out), status, scheduled_at, started_at, completed_at, assignee_id, notes, created/updated_*` |
| `rental.condition_reports` | `id, tenant_id, move_event_id, kind (entry\|exit), signed_by, signed_at, acceptance (jsonb), created/updated_*` |
| `rental.condition_report_items` | `id, tenant_id, condition_report_id, area, item, condition, notes, photo_file_ids (uuid[] → files module)` |
| `rental.meter_readings` | `id, tenant_id, move_event_id, utility, value (numeric), unit, read_at, photo_file_id` |
| `rental.key_custody` | `id, tenant_id, move_event_id, label, count, holder_id, action (handed_over\|returned), occurred_at` |

Photos reuse the **files module** (file ids), not blobs in these tables. Indexes on
`(tenant_id, lease_id)`, `(tenant_id, status)`, `(tenant_id, scheduled_at)` for the queue.

## API

Workspace + sub-resources under Operations. Snake_case; PATCH-with-action for lifecycle
(no action verbs in URLs); standard success/error envelopes.

| Method | Path | Purpose |
|---|---|---|
| `GET` | `/api/v1/move-events?direction=&status=&from=&to=&page=` | Queue (list) |
| `POST` | `/api/v1/move-events` | Schedule a move-in/out for a lease |
| `GET` | `/api/v1/move-events/{id}` | Case detail (report + meters + keys) |
| `PATCH` | `/api/v1/move-events/{id}` | `{action: start\|complete\|cancel}` + field edits |
| `PUT/PATCH` | `/api/v1/move-events/{id}/condition-report` | Create/update the entry/exit report + items |
| `POST` | `/api/v1/move-events/{id}/meter-readings` | Record a reading |
| `POST` | `/api/v1/move-events/{id}/keys` | Record a handover/return |

On move-in `complete`: evaluate the activation guards and (if passed) trigger lease
activation; else surface the failing guard. On move-out `complete`: hand the exit report +
meter finals to `settlement_service` for deposit settlement.

## Authorization

New permission **`operations:move:manage`** (write) + **`operations:move:view`** (read),
or reuse an operations slug if one fits. Granted to `property_manager`, `leasing_agent`,
`maintenance_coordinator`, `agency_manager`, `office_manager`, `agency_admin`,
`agency_owner`. Renter portal keeps its own `/renters/me` checklist endpoints. Gate via
`RequirePermission`; the new roles fall through `DataAccessMiddleware` to the route gate
(same posture as the arrears/promise routes).

## Frontend

- **Operations → Move-ins / Move-outs** (`features/operations/`): a queue (KPIs: planned
  move-ins/outs, overdue readiness, keys outstanding) + filterable table + a **case drawer**
  (readiness checklist, condition report w/ photo capture, meter readings, key custody,
  complete/cancel). Reuse `formatMoney`/`utils/date`, `PermissionGuard`, the arrears drawer
  pattern for consistency.
- Reuse the renter-portal `RenterMoveInChecklistView`/`RenterMoveOutProcessView` for the
  renter side; the agency drawer is the operations counterpart.
- Wire into My Work tasks, the Overview "planned move-ins" KPI, and the calendar/agenda.
- EN + FR (`locales/enhanced/{en,fr}/`), French-default tenants stay French; backend returns
  status/condition **codes**, FE localizes.

## Events

`MoveInScheduled` / `MoveInCompleted` / `MoveOutScheduled` / `MoveOutCompleted` /
`ConditionReportRecorded` domain events, each bound to a JetStream stream subject (new event
types need a stream binding). `MoveInCompleted` is the natural trigger to confirm lease
activation; `MoveOutCompleted` triggers deposit settlement. The existing
`TenantMoveInEvent` is superseded/absorbed by `MoveInCompleted` (migrate its one consumer).

## Verification & rollout

- Unit: MoveEvent lifecycle + guard evaluation; exit-vs-entry diff → deduction inputs.
- Integration (existing framework): schedule → inspection → keys/meters → complete →
  lease activates (move-in) / deposit settles (move-out); RLS isolation.
- Live smoke on the populated dev DB as a real-tenant property/leasing user.
- Lanes green before push; no push until "push it".

## Delivery increments

1. Migrations (move_events + condition_reports/items + meter_readings + key_custody, RLS/grants) + domain MoveEvent + guard logic + repository.
2. `operations:move:manage`/`:view` permission + grants (YAML + migration).
3. API (queue + CRUD + sub-resources) + guard-gated activation hook (move-in).
4. Move-out → deposit-settlement wiring.
5. FE Operations workspace + case drawer + photo capture + i18n; wire My Work / Overview / calendar.
6. Events + stream bindings; absorb `TenantMoveInEvent`.

## Prioritization (vs backlog)

**Can start now.** Low finance-model coupling — depends on lease **activation** (IF-13,
done) and **deposit settlement** (exists). Overlaps the lease lifecycle (adds the
pre-delivery/delivering/keys states as a MoveEvent, rather than bloating `LeaseStatus`),
the files module (photos), My Work (shipped), and the agency-wide calendar projection
(a separate §C partial — nice-to-have, not a blocker). Parallelizable with the finance
close-out + the real-bug fixes. Size: **large / multi-increment** (≈ arrears-sized).
