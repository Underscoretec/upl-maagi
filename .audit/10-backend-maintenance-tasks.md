# Phase 1 wave 2 — maintenance + tasks (finding prefix `MNT-`)

## Status: complete

Static audit at commit `4a1761f32`. Route-level authZ for maintenance is already covered by `AZA-07` (no staff permission gate) and `AZA-10` (renter unit-history scope) in `10-backend-authz-sweep-a.md`; not repeated here. This file is business logic, money, dates, events, concurrency, vendor workflow and the `tasks` module.

## 1. Scope covered

| Area | Files read |
|---|---|
| Routes / wiring | `internal/modules/maintenance/presentation/routes/{maintenance_routes,renter_maintenance_routes}.go`, `cmd/api/bootstrap/modules/{maintenance,maintenance_adapters,maintenance_renter_scope_adapter,tasks,tasks_adapters,tasks_river,tasks_river_adapters,my_work_adapters}.go` |
| Maintenance domain | `domain/{maintenance_request,work_order,contractor}.go`, `domain/events.go` (event-type constants) |
| Maintenance services | `application/services/{maintenance_request_service,*_lifecycle,*_query,work_order_service,contractor_service,renter_maintenance_service,preventive_maintenance_service,reporting_service,contractor_onboarding_service}.go` |
| Maintenance handlers | `presentation/handlers/{maintenance_request_handler*,work_order_handler_lifecycle,contractor_handler,renter_maintenance_handler,preventive_maintenance_handler,reporting_handler,error_status}.go` (read selectively) |
| Maintenance persistence | repositories (`pgx_helpers`, request/work-order/contractor repos), sqlc query files (`maintenance_request.sql`, `work_order.sql`, `contractor.sql`, `statistics.sql`), baseline DDL for `maintenance.*` tables, constraints/indexes/RLS |
| Events | `infrastructure/events/event_publisher.go`, `configs/events/event_streams.json`, `event_type_registrar.go`, `nats_event_bus_streams.go`, bus consume loop, financial `work_order_completed_expense_handler.go`, `ExpenseService.Create`, reporting `kpi_maintenance_subscriber.go`, realtime `sse_handler.go` (maintenance streams) |
| Tasks | `internal/modules/tasks/**` (routes, handler, service, domain, repository + SQL, River sweep service/worker), `my_work_items_service.go`, reporting route/handler for `/reporting/my-work*` |

**Skipped / not deep-read:** `property_integration_service.go`, `rental_integration_service.go`, `integration_handler.go`, `infrastructure/adapters/*` (not wired: the routes file comments them out and `NewPropertyServiceAdapter` is never called), `contractor_selection_service.go` and `contractor_performance_service.go` (read-only scoring over tenant-scoped repos), the 3 sqlc `gen/` files (generated), maintenance tests. The file-storage internals (type sniffing, size limits, presigned URLs) belong to the documents-files slice.

## 2. Summary table

| ID | Severity | Area | Title | Confidence |
|---|---|---|---|---|
| MNT-01 | High | Events / Money | Work-order-completed expense posting is not idempotent (no dedupe key; bus redelivers; concurrent completes both fire; event errors ignored) | Confirmed (code path); triggers Likely |
| MNT-02 | High | Work orders | Work-order number is `count+1` per tenant but the DB unique key is global: cross-tenant and same-tenant collisions break creation | Confirmed |
| MNT-03 | High | Request lifecycle | The auto-created work order for every non-approval request is orphaned: the link step always fails and the error is swallowed | Confirmed (code); Needs verification (integration test) |
| MNT-04 | Medium | Request lifecycle | Two state machines disagree: config-driven transitions offer actions the domain rejects or the switch does not implement (`schedule`), stranding `assigned` requests | Confirmed |
| MNT-05 | Medium | Concurrency | No optimistic locking anywhere (`version` columns unused, full-row UPDATE, affected rows ignored): concurrent transitions and contractor workload counters lose updates | Confirmed |
| MNT-06 | Medium | Money / approvals | Work-order budget approval and actual cost are advisory: no threshold, no precondition on start/complete, unbounded vs estimate, free-form currency | Confirmed |
| MNT-07 | Medium | Audit trail | Approver / assigner / starter identity is client-asserted and ~20 service paths stamp a random UUID as actor | Confirmed |
| MNT-08 | Medium | AuthZ (My Work) | `/reporting/my-work/items?scope=all` returns every open task, maintenance case and lease-terms approval of the agency to any staff user, bypassing the `tasks:read` gate | Confirmed |
| MNT-09 | Medium | Renter portal | A renter can cancel an own request in any non-terminal state (including scheduled / in progress); the work order and contractor workload are not touched | Confirmed |
| MNT-10 | Medium | Renter portal | Renter endpoints serialise the whole request aggregate (internal assessment, costs, cost allocation, staff and contractor IDs, communication log) | Confirmed |
| MNT-11 | Medium | Contractors | Contractor rating is overwritten by the latest single rating; a work order can be re-rated without limit | Confirmed |
| MNT-12 | Medium | Preventive / onboarding | Preventive schedules, executions, contractor onboarding and report export are stubs that answer 200/201 without persisting | Confirmed |
| MNT-13 | Medium | Money | Reports sum costs across currencies as `float8` and label them XOF; contractor rates are `float64`; materials are not reconciled with cost | Confirmed |
| MNT-14 | Low | Events | Event catalogue mismatch: `maintenance.workorder.*` published; registrar and hard-coded fallback streams list `maintenance.work_order.*`; SSE listens on the wrong prefix; several events have no consumer | Confirmed |
| MNT-15 | Low | Data integrity | `UnitValidator` is never wired; property, unit, assignee and contractor IDs are not validated; unit FK is an existence oracle across tenants | Confirmed |
| MNT-16 | Low | Dates | Recurrence math uses server-local `time.Now()` and `AddDate` month overflow; interval unvalidated; weekday checks use the request's zone | Confirmed |
| MNT-17 | Low | Tasks | Tasks are tenant-scoped but not assignee-scoped; IDs and lengths unvalidated; domain events never published; stale writes reset reminder markers | Confirmed |
| MNT-18 | Low | Tasks | Reminder sweep is send-then-mark (at-least-once) and has no age cutoff for overdue alerts | Confirmed |
| MNT-19 | Low | Errors | `SendErrorResponse` puts raw `err.Error()` in `details`, including for 500s in maintenance handlers (19 direct sites + 62 via `sendMaintenanceServiceError`) | Confirmed |
| MNT-20 | Low | Performance | My Work maintenance scan truncates before filtering; reports and dashboard load full result sets | Confirmed |
| MNT-21 | Info | Vendor workflow | Contractors are contact records; there is no vendor login, token link or notification path | Confirmed |

Counts: **Critical 0 · High 3 · Medium 10 · Low 7 · Info 1**.

## 3. Findings

### MNT-01 | High | Events / Money | Work-order-completed expense posting is not idempotent
**Evidence:**
- Producer: `internal/modules/maintenance/application/services/work_order_service.go` `CompleteWorkOrder` publishes `WorkOrderCompletedEvent` with `req.ActualCost` and ignores the publish error (`s.eventPublisher.PublishEvent(ctx, &completedEvent)`).
- Consumer: `internal/modules/financial/infrastructure/events/work_order_completed_expense_handler.go:121-160` creates an expense on every delivery:
```go
req := financialServices.CreateExpenseRequest{ ... SourceType: financialDomain.ExpenseSourceWorkOrder,
    SourceID: &woid, VendorID: e.ContractorID, ... }
expense, err := h.expenseService.Create(ctx, req, tenantID, actorID)
```
- `ExpenseService.Create` (`financial/application/services/expense_service.go:155-242`) has no lookup by `(source_type, source_id)`. The baseline DDL has no unique index on `financial.expenses(tenant_id, source_type, source_id)` (only plain indexes, `20261103201816_baseline_schema.sql:17310-17337`).
- The bus assumes idempotent handlers: `nats_event_bus_consume.go:188-192` NAKs the message when *any* handler fails and re-runs *all* handlers, with no inbox dedup in the consume path.
- `actorID = e.CompletedBy`, which is `domain.NewID()` ("Placeholder") in `CompleteWorkOrder`, so every auto-expense carries a non-existent `created_by`.

**Impact:** Any redelivery (ack failure, crash between insert and ack, restart mid-delivery) or two concurrent completes of the same work order (no row lock, see MNT-05) produce duplicate owner-bearer expenses for the same job. They are created as draft with no bearer, so a human must approve them, but nothing flags the duplicate, and an approved duplicate double-accrues the owner ledger and can be paid twice. The opposite failure also exists: when the outbox insert fails the error is ignored and the expense is never created, with no retry. The amount and currency come straight from the staff-supplied `actual_cost` (MNT-06).
**Confidence:** Confirmed (producer → bus → handler → service → table, no dedupe at any layer); runtime duplicate triggers Likely.
**Suggested direction:** Add a unique key on `(tenant_id, source_type, source_id)` (or a lookup in the handler) and make the handler a no-op on conflict. Check the publish error in the work-order flow and use the real actor.

### MNT-02 | High | Work orders | Work-order number collides across tenants and under concurrency
**Evidence:**
- Number generation: `work_order_repository.go:322-330` `GetNextSequenceNumber` = `count(*) WHERE category = $1 AND tenant_id = $2` + 1; `domain/work_order.go:501-524` `GenerateWorkOrderNumber` = `WO-<CAT>-<%04d seq>-<yymmdd>` (server-local date, no tenant component).
- Constraint: `20261103201816_baseline_schema.sql:14938` `ADD CONSTRAINT work_orders_work_order_number_key UNIQUE (work_order_number)` — global, not `(tenant_id, work_order_number)`. No later migration touches it.
- Callers: `createWorkOrderForRequest`, `WorkOrderService.CreateWorkOrder`, `createNextRecurrence`.

**Impact:**
- Two agencies that each create their Nth work order of the same category on the same day get the same number; the second insert fails with a unique violation (and, because the index is global, the failure also reveals that another tenant used that number).
- Within one agency, two concurrent creations read the same count and collide.
- Failure handling differs by caller: `CreateMaintenanceRequest` swallows the error (`workOrder, _ = ...`), so the request silently has no work order; `AssignMaintenanceRequest` with `create_work_order` and `POST /work-orders` return 500; recurrence creation is swallowed.
- The risk grows with the number of tenants.

**Confidence:** Confirmed (generator and constraint read directly).
**Suggested direction:** Make the unique key per tenant and generate numbers from a tenant-scoped counter with a lock (the financial numbering module already exists), or use a DB sequence per tenant.

### MNT-03 | High | Request lifecycle | Auto-created work order is orphaned on every non-approval request
**Evidence:** `maintenance_request_service_lifecycle.go:114-120` calls `createWorkOrderForRequest` for requests that do not need approval (low/medium/emergency priority) with the request still in `submitted`. Inside, `maintenance_request_service.go` creates the work order, publishes `WorkOrderCreated` and `WorkOrderStatusChanged`, then:
```go
if err := request.CreateWorkOrder(workOrder.ID); err != nil {   // domain/maintenance_request.go
    return nil, fmt.Errorf("failed to link work order to request: %w", err)
}
```
`MaintenanceRequest.CreateWorkOrder` only accepts `assigned` or `approved` status. A new request is `submitted`, so the call always errors. The caller discards the result (`workOrder, _ = s.createWorkOrderForRequest(...)`), so the HTTP response is 201 with no work order.
**Impact:**
- Every default-priority request leaves a pending work order row (with `maintenance_request_id` set) that the request does not reference (`work_order_id` NULL). It is counted in KPIs (events already published) and in the work-order list.
- Later assignment with `create_work_order` creates a second work order for the same request.
- Starting or completing the orphan cannot move the request: `StartWorkOrder` and `completeRelatedMaintenanceRequest` ignore the failed `StartWork`/`Complete`. The orphan's completion still posts an expense (MNT-01).
- Sequence numbers are consumed (feeds MNT-02).

**Confidence:** Confirmed from the code path; Needs verification with an integration test (no test covers the creation path with the real domain method).
**Suggested direction:** Link before changing state with the right precondition (or create the work order only after approval/assignment), and surface the creation error instead of swallowing it.

### MNT-04 | Medium | Request lifecycle | Config-driven transitions disagree with the domain guards and the dispatch switch
**Evidence:**
- `computeConfigDrivenTransitions` (`maintenance_request_service.go`) offers only the *next* active stage plus universals; `hardcodedTransitions` offers several actions.
- `TransitionMaintenanceRequest` (`..._lifecycle.go`) switch has no case for `TransitionActionSchedule`; it falls to `default: unknown action` (400). From `assigned`, the default workflow's next stage is `scheduled`, so `schedule` is offered but unimplemented, and `start_work` is not offered.
- `approve` is offered from `submitted` in the hard-coded fallback but `Approve()` requires `reviewing`/`assessing`. If a tenant disables stages (workflow overrides), the forward action no longer matches the domain precondition (`approve` from `submitted`, `assign` from `reviewing`, `start_work` from `approved`).
- The deprecated per-action routes and `PATCH /:id` (`PatchMaintenanceRequest` dispatches to `Approve/Reject/Assign/Complete/Cancel`) use `CanBeApproved/CanBeAssigned/CanBeCancelled` and ignore the tenant workflow.
- Stages are enabled by default (`shared/domain/workflow.go:155-165`), and `NextActiveStage` returns "" when the current status is not in the active list, so a request sitting in a stage the tenant later disables has no forward action at all.
- The workflow definition has a terminal `closed` stage (`configs/reference/workflow_definitions.json`), but `closed` is not a valid request status (CHECK constraint, `IsValidMaintenanceRequestStatus`) and `completed` only leads to `follow_up`, so there is no "closed".

**Impact:** A request assigned without a work order cannot progress on the unified endpoint (only cancel/hold/reject, or via a work order start). Tenants who customise stages (and `AZA-05` lets renter and owner tokens do so) can dead-end requests. Legacy and unified endpoints can produce different outcomes for the same request. "Who may approve/close" has no authoritative answer beyond "any staff" (AZA-07).
**Confidence:** Confirmed.
**Suggested direction:** One transition table drives both the offered actions and the domain preconditions; implement or drop `schedule`; map `closed`.

### MNT-05 | Medium | Concurrency | No optimistic locking; lost updates on requests, work orders, contractors
**Evidence:**
- `version integer` columns exist on `maintenance_requests`, `work_orders`, `contractors` (baseline) but no maintenance query references `version`.
- `UpdateMaintenanceRequest` / `UpdateWorkOrder` / `UpdateContractor` rewrite the entire row `WHERE id = $1` (`maintenance_request.sql:47-126`), and the repos discard the `:execrows` count (`maintenance_request_repository.go:124-137`, `work_order_repository.go:130-143`, `contractor_repository.go:114-127`).
- Every service does read → mutate in memory → write; status preconditions are checked on the in-memory copy only. Contractor workload is a counter inside the `availability_schedule` JSON (`IncrementWorkload`/`DecrementWorkload`), updated by read-modify-write.

**Impact:** Two staff acting at once both pass the status check (approve vs reject, two completes), the later write wins, and both events are emitted (feeds MNT-01). Contractor workload and other contractor fields drift or are overwritten by stale copies. An UPDATE that matches no row (e.g. hidden by RLS) reports success.
**Confidence:** Confirmed.
**Suggested direction:** `WHERE id = $1 AND version = $2` with version increment and a 409 on zero rows; lock or `FOR UPDATE` for transitions.

### MNT-06 | Medium | Money / approvals | Budget approval and cost are advisory
**Evidence:**
- `WorkOrder.ApproveBudget` (`domain/work_order.go`) only sets a flag; `Start()` and `Complete()` do not require `BudgetApproved`, and `ActualCost` has no comparison with `EstimatedCost` or any threshold. `ApprovalRequired` on requests is set only from priority (`..._lifecycle.go:90-93`: high/urgent) and is only read by `CanBeAssigned`.
- `domain.Money.Currency` is a free string (`shared/domain/value_objects.go:401-404`); `CompleteWorkOrderRequest.ActualCost` is not validated for currency or sign (a negative amount is silently skipped by the expense handler). Defaults are hard-coded `"XOF"` (`createWorkOrderForRequest`) and `"USD"` (`NewWorkOrder`).
- Any staff role can call `POST /work-orders/:id/approve-budget` (AZA-07). A second approve is rejected only by an in-memory check (MNT-05).

**Impact:** There is no spending control: a coordinator can complete a job at any cost in any currency and that cost flows to an owner expense (MNT-01). The approval carries no segregation of duties.
**Confidence:** Confirmed.
**Suggested direction:** Define a per-tenant threshold, require budget approval before start/complete above it, validate currency against the tenant's, and restrict approval to a permission.

### MNT-07 | Medium | Audit trail | Approver identity is client-asserted; placeholder actors everywhere
**Evidence:**
- `maintenance_request_handler_lifecycle.go:220-233,285-297,350-363`, `work_order_handler_lifecycle.go:188-201,303-316,516-529` set the actor from the JWT only `if req.<X>By.IsEmpty()`; the body value wins. DTOs: `ApprovedBy`, `RejectedBy`, `AssignedBy`, `StartedBy` (`json:"..._by"`).
- 20 `domain.NewID() // Placeholder - should be from authenticated user` sites: `contractor_service.go` (7), `maintenance_request_service.go` (1), `..._lifecycle.go` (6), `work_order_service.go` (6). They set `created_by`/`updated_by` of contractors and work orders, the vendor row, and the event `user_id`.

**Impact:** A staff user can record someone else as approver, assigner or starter; `approved_by` on requests and budgets is untrustworthy. Contractor, work-order and vendor `created_by` values point to non-existent users, and the real-time stream (which matches `user_id`) drops these events. Forensics on approvals is not possible.
**Confidence:** Confirmed.
**Suggested direction:** Take the actor only from the auth context; thread the real user ID through the service signatures.

### MNT-08 | Medium | AuthZ (My Work) | Agency-wide work queue bypasses the `tasks:read` gate
**Evidence:** `reporting_routes.go:180-185` registers `GET /reporting/my-work/items` with only `RequireAuth + TenantContext + DataAccess` (no permission). `GetMyWorkItems` (`my_work_items_service.go:117-210`): `scope=all` (alias `agency`) or `unassigned` returns every open task (title, description as `subtitle`, category, assignee), every non-terminal maintenance case of the tenant (`ListOpenCases` → `List(tenant)`), and pending lease-terms approvals. The route comment says "every block is scoped to the caller", which is true only for the default `mine`. `/api/v1/tasks` is gated by `tasks:read` (`tasks/interfaces/http/routes.go:30-33`), which `finance_manager` and `accountant` do not hold (`real-estate-professional.yaml`).
**Impact:** Finance, accounting and any other staff role without `tasks:read` can read all agency tasks (owner decisions, disputes, collections, move in/out), maintenance cases and pending approvals. Personas are blocked by the DataAccess persona gate (`/reporting/*` is not in `routes.yaml`). Other tenants are blocked by tenant scope.
**Confidence:** Confirmed.
**Suggested direction:** Apply `tasks:read` (and the maintenance equivalent) to the agency/unassigned scopes, or restrict those scopes by permission inside the service.

### MNT-09 | Medium | Renter portal | Renter can cancel a request in any non-terminal state
**Evidence:** `RenterMaintenanceService.Cancel` (`renter_maintenance_service.go:~205-225`) only checks `CanBeCancelled()` (`!= completed && != cancelled`, so `assigned`, `scheduled`, `in_progress`, `on_hold`, `rejected` are all allowed) and then calls `CancelMaintenanceRequest`, which updates the request only. It does not cancel the linked work order, free the contractor workload, or notify anyone. Ownership is the unit-based scope from AZA-10.
**Impact:** A renter can cancel work that has been approved, scheduled or is in progress; the work order stays open and the contractor slot stays reserved. The unit-based scope (AZA-10) lets a new tenant cancel a previous occupant's open request.
**Confidence:** Confirmed.
**Suggested direction:** Limit renter cancellation to pre-approval states and cascade (or block) when a work order exists.

### MNT-10 | Medium | Renter portal | Renter responses expose the full request aggregate
**Evidence:** `GET/POST /renters/me/maintenance*` return `MaintenanceRequestResponse` = embedded `*domain.MaintenanceRequest` (`maintenance_request_service.go`, struct with JSON tags) — `initial_assessment` (severity, safety considerations, notes), `estimated_cost`, `actual_cost`, `cost_allocation`, `approved_by`, `assigned_to`, `assigned_by`, `rejection_reason`, `communication_log` (with `is_internal` flag), `warranty_details`, `created_by`, `updated_by`. `renter_maintenance_handler.go` sends it as is.
**Impact:** Renters see internal cost, who-pays (owner vs tenant), internal staff/contractor IDs and assessment notes. Combined with AZA-10 this includes predecessors' requests. The `communication_log` only receives system entries today, but any internal entry added later would be exposed.
**Confidence:** Confirmed.
**Suggested direction:** A dedicated renter DTO with an allow-list of fields.

### MNT-11 | Medium | Contractors | Rating is the last rating; unlimited re-rating
**Evidence:** `Contractor.UpdateRating` (`domain/contractor.go:424-431`) sets `c.Rating = newRating` (no averaging). `WorkOrderService.SetQualityRating` calls it with the single rating ×4 on every call, and `SetQualityRating` on the work order has no "already rated" guard (`domain/work_order.go`). `POST /contractors/:id/rating` sets four dimensions directly. `FindBestContractors` ranks by rating.
**Impact:** One rating on one job replaces the contractor's overall score; repeating the call on the same work order rewrites it. Staff (any role, AZA-07) can steer contractor selection.
**Confidence:** Confirmed.
**Suggested direction:** Store ratings per work order once, and derive the average.

### MNT-12 | Medium | Preventive / onboarding | Stub features answer success without persisting
**Evidence:**
- `PreventiveMaintenanceService.CreatePreventiveMaintenanceSchedule` ("In a real implementation, save to database"), `GeneratePreventiveWorkOrders` (returns an empty slice), `ExecutePreventiveMaintenance` (not saved); `GetPreventiveSchedules` returns an empty list (`preventive_maintenance_handler.go:290-316`). The `maintenance.preventive_schedules` table has no query in the module.
- `ContractorOnboardingService.GetOnboardingStatus` returns a fabricated status for any ID; `ListPendingOnboardings` returns empty; `AdvanceOnboardingStage` operates on a freshly built object (its completion branch is unreachable); `StartOnboarding` is not routed.
- `ReportingService.ExportReport` returns a `download_url` to `/api/v1/maintenance/reports/{id}/download`, which is not registered.
- `routes.SetupMaintenanceRoutes` rebuilds the selection, performance, onboarding, preventive and reporting services with a `nil` event publisher, so the events those services would emit never publish.

**Impact:** A staff user who creates a preventive schedule gets 201 and the data is gone; no recurring generation exists, so "duplicate generation on job retry" does not apply today (there is no job). Misleading success on lost data.
**Confidence:** Confirmed.
**Suggested direction:** Return 501 until persisted, or implement with a unique `(schedule_id, due_date)` key before any generation job is added.

### MNT-13 | Medium | Money | Cross-currency totals as float; float rates
**Evidence:**
- `statistics.sql` `StatWorkOrderCosts`, `StatRequestCosts`: `SUM((actual_cost->>'amount')::numeric)::float8` with no currency filter; `maintenance_statistics_repository.go:56` wraps results as `xof(float64)`. `reporting_service.go:429-435,916` hard-code `Currency: "XOF"`; `:566-640` take the currency of the last row.
- `Contractor.HourlyRate`, `MinimumCharge` are `*float64` (`numeric(15,2)` columns); `WorkOrderMaterial.Quantity` is `float64`, and `TotalCost` is not checked against `Quantity*UnitCost` or against `ActualCost`.
- No `*100` / `/100` conversion on money exists in the module (checked).

**Impact:** Agencies with mixed-currency jobs get wrong totals labelled XOF; float rounding on large sums; materials and cost can disagree.
**Confidence:** Confirmed.
**Suggested direction:** Group by currency, use integer minor units end to end.

### MNT-14 | Low | Events | Event catalogue inconsistencies
**Evidence:**
- Code constants publish `maintenance.workorder.*` (`domain/events.go:285-294`). `configs/events/event_streams.json` (the primary, loaded config) lists `maintenance.workorder.*` and 31 subjects, so the live path binds. `nats_event_bus_streams.go:139-155` (fallback after 5 failed config loads) and `event_type_registrar.go:790-840` list `maintenance.work_order.*` and omit `status_changed`, `onhold`, `resumed` and 5 alert/report events. `RegisterEventTypesAtStartup` is never called.
- `realtime/handlers/sse_handler.go:219-220,471-472,544-545` subscribe to `maintenance.work_order.>`, which never matches the published `maintenance.workorder.*` (work-order live updates are never delivered; request events work).
- Consumers: only financial (`workorder.completed`) and the reporting KPI subscriber (core NATS, non-durable, `status_changed` and `request.created`). Nothing sends a notification or email to renters, contractors or staff on assignment, approval or completion. No inbox dedup.

**Impact:** If config loading ever fails and the fallback streams are used, the expense handler (MNT-01) silently stops. SSE work-order updates are dead. Core-NATS KPI delivery is at-most-once, and with several app instances each instance receives every message.
**Confidence:** Confirmed.
**Suggested direction:** One event catalogue; fix the SSE prefix; durable consumers for KPI.

### MNT-15 | Low | Data integrity | Reference IDs are not validated
**Evidence:** `WithUnitValidator` is defined (`maintenance_request_service.go:81`) but never called anywhere in the repo, so the unit-belongs-to-property check is dead for staff-created and updated requests. `AssignMaintenanceRequest` and `TransitionActionAssign` accept any `assigned_to` UUID with no existence, tenant or contractor-status check (only the work-order path checks `CanAcceptJobs` and specialty). `PropertyID`, `MaintenanceRequestID`, `ContractorID` have no FK in the baseline (only `unit_id` → `property.units` and `engagement_id`).
**Impact:** Requests can point at units of another property or tenant. The `unit_id` FK makes an insert an existence oracle for foreign tenants' unit UUIDs (FK checks bypass RLS). Blacklisted or foreign IDs can be assigned. The renter path forces property and unit from the lease and is not affected.
**Confidence:** Confirmed.
**Suggested direction:** Wire the validator and check assignee and property in the tenant.

### MNT-16 | Low | Dates | Recurrence and scheduling date math
**Evidence:** `WorkOrder.GetNextRecurringDate` and `calculateNextScheduledDate` use `time.Now()` (server zone) with `AddDate` (Jan 31 + 1 month = Mar 2/3; no month-end clamp); `RecurrencePattern.Interval` is not validated (0 returns the same date, negative returns the past); `createNextRecurrence` runs at completion with no uniqueness on the parent. `ScheduleWorkOrder` compares with `time.Now().Truncate(24h)` (UTC day); `IsAvailableOnDate` takes `date.Weekday()` in the client's zone although contractors have `time_zone` default `Africa/Dakar`.
**Impact:** Wrong next dates at month ends, off-by-one weekday for clients in other zones, possible past-dated recurrences.
**Confidence:** Confirmed.
**Suggested direction:** Compute in the tenant zone with clamping; validate interval ≥ 1.

### MNT-17 | Low | Tasks | Tenant-scoped, not assignee-scoped; assorted gaps
**Evidence:**
- Gates verified 4/4: `GET ""` and `GET /:id` need `tasks:read`; `POST` and `PATCH /:id` need `tasks:write` (`tasks/interfaces/http/routes.go:30-33`, plus `RequireAuth`, `TenantContext`, `DataAccess`). Every repo call carries `tenant_id` in SQL plus RLS (`GetTaskByID`, `UpdateTask`). List/count SQL is built with positional parameters only.
- `Start/Complete/Snooze/Cancel/Reassign` take the actor but never compare with `assignee_user_id`; any `tasks:write` holder can act on any task. `assignee_user_id` and `related_entity_id` are not validated against the tenant; title, description and `reason` have no length limit.
- The aggregate's domain events (`AddEvent`) are never published (no `GetEvents`/publisher in the module). `taskRowToDomain` does not load `version`, and `UpdateTask` has no version predicate, although `touch()` increments it.
- `UpdateTask` rewrites `reminder_sent_at`/`overdue_notified_at` from the copy read earlier, so a user PATCH racing with the sweep resets the markers.

**Impact:** Collaboration-by-design could be intended, but the proposal's "my tasks" semantics are not enforced; stale writes can cause repeated reminders.
**Confidence:** Confirmed.
**Suggested direction:** Decide the rule (assignee or manager) and enforce it; add a version predicate and exclude marker columns from user updates.

### MNT-18 | Low | Tasks | Reminder sweep semantics
**Evidence:** `reminder_sweep_service.go:171-237`: the notification is sent and then `MarkReminderSent`/`MarkOverdueNotified` runs, and a mark failure is ignored (`markErr == nil` only counts); River retries the whole job. Tenant IDs come from `tenant.list_tenants_for_workflow_reconciler()` via `RunInSystemTx`, then each repo call uses that tenant (trusted DB source; the River worker context carries no user). The overdue query has no age cutoff (`OverdueAsOf` + `OverdueNotificationPending`, limit 500 per tenant per run). The in-app message embeds the user-controlled `task.Title` (`tasks_river_adapters.go:96-106`).
**Impact:** At-least-once delivery means a crash or mark failure double-sends. The first run after deploy, or after the notifier is wired, alerts every historical overdue task (500 per tenant per hour). The title must be escaped by the frontend (not verified).
**Confidence:** Confirmed.
**Suggested direction:** Mark before send with an outbox, or key notifications by `(task_id, kind, due_at)`; add a max age.

### MNT-19 | Low | Errors | Raw error text returned in `details`
**Evidence:** `shared/presentation/errors.go:53-64` sets `Details = err.Error()` for every `SendErrorResponse`. In maintenance, `sendMaintenanceServiceError` sets a generic message for 5xx but still passes `err`, so `details` carries the wrapped DB/internal text (62 call sites), and 19 handlers pass `err` on explicit 500s (e.g. `reporting_handler.go:74,152,183`, preventive handlers, `sendRenterMaintenanceError` default branch). `UNKNOWN_ACTION` in tasks echoes `req.Action`.
**Impact:** Table, column and constraint names (e.g. the work-order number unique violation, MNT-02) reach clients, including renters on `/renters/me/maintenance`.
**Confidence:** Confirmed.
**Suggested direction:** Omit `details` for 5xx and for non-sentinel errors.

### MNT-20 | Low | Performance / correctness | Truncated or unbounded scans
**Evidence:** `assignedCaseAdapter.ListOpenCases` (`my_work_adapters.go`) calls `List(tenant, 0, limit)` (newest first) and filters completed/cancelled in Go, so open cases beyond the first 300 newest requests vanish and the Agency/Unassigned/Mine counts are wrong. `GenerateMaintenanceReport` and the dashboard (`collectAllActiveRequests`: 9 sequential `FindByStatus`) load full sets with no max date range. `ILIKE` search input is not escaped for `%`/`_`. List endpoints are capped (≤100).
**Impact:** Wrong My Work counts for busy agencies; memory pressure from large reports (tenant-scoped).
**Confidence:** Confirmed.
**Suggested direction:** Filter open statuses in SQL; cap report ranges.

### MNT-21 | Info | Vendor workflow | How vendors actually work
**Evidence:**
- `maintenance.contractors` has no user link (no `user_id`); contractors are contact records managed by staff. No maintenance route is public or token-based (`maintenance_routes.go`: all under `RequireAuth + TenantContext + DataAccess`). There is no magic link, SMS, OTP or public work-order URL in the module.
- The `vendor` persona has no route grants and no token at login (`routes.yaml:34-36`, `persona.go`); `authentication_service.go:511` (AZA). Tenant switching can still issue a vendor-role token (AZA cross-module lead 1), which the DA persona gate then refuses on `/maintenance/*`.
- No consumer sends anything to a contractor: `WorkOrderAssigned/Scheduled/Started/Cancelled` events have no notification subscriber (MNT-14).
- Contractor create/update/status changes sync into `financial.vendors` with the same UUID (`maintenance_adapters.go`, `contractor_service.go`); errors abort the request (not swallowed).

**Verdict:** vendors do not log in or receive anything. Agency staff run the workflow on their behalf (assign, schedule, start, complete, rate) by phone/off-platform, and a work order's `StartedBy`/`ApprovedBy` are staff-entered. The `VENDOR_PORTAL` UI profile has no backend.
**Confidence:** Confirmed.

## 4. AuthZ matrix additions (only where beyond AZA-07 / AZA-10)

| Route group | Route-level gate | Handler/service-level check | renter | owner | vendor | other-tenant |
|---|---|---|---|---|---|---|
| Maintenance approvals (`POST|PATCH requests/:id` approve/assign/…, `work-orders/:id/approve-budget`) | A+TC+DA, no permission | none; actor from body wins (`maintenance_request_handler_lifecycle.go:220`, `work_order_handler_lifecycle.go:516`) | ✅ (DA) | ✅ (DA) | ✅ (no token) | ✅ (RLS + `tenant_id`) — any staff ❌ (MNT-06/07, AZA-07) |
| Maintenance work-order → expense (event) | n/a | handler uses event `tenant_id`; no dedupe (`work_order_completed_expense_handler.go`) | n/a | n/a | n/a | ✅ trusted producer; duplicate risk MNT-01 |
| Renter cancel `PATCH /renters/me/maintenance/:id` | A+TC+DA (renter grant) | `getOwned` scope, then `CanBeCancelled` only | ⚠️ any non-terminal state (MNT-09) | ✅ | ✅ | ✅ |
| `/api/v1/tasks*` (4 routes) | A+TC+DA + `tasks:read` / `tasks:write` | tenant in SQL + RLS; no assignee check | ✅ | ✅ | ✅ | ✅ — staff with perm ❌ act on any task (MNT-17) |
| `/api/v1/reporting/my-work/items` | A+TC+DA, no permission | scope filter only (`mine` default) | ✅ (not in `routes.yaml`) | ✅ | ✅ | ✅ — staff without `tasks:read` ❌ read all (MNT-08) |

IDOR check: every `:id` route in maintenance and tasks loads with `GetByIDWithTenant` / `WHERE id AND tenant_id` and FORCE RLS on `maintenance.*` and `task.tasks`; no cross-tenant read or write path found. The one cross-tenant signal is the global work-order-number unique index (MNT-02) and the unit FK (MNT-15).

## 5. Cross-module leads
1. **Financial:** expense creation from work orders has no dedupe key (`financial.expenses` has no unique `(tenant_id, source_type, source_id)`); the expense approval/payment path then needs a second look for double payment (MNT-01).
2. **Events / platform:** `RegisterEventTypesAtStartup` is dead and the hard-coded default streams differ from `event_streams.json`; the bus re-runs all handlers on any failure and has no inbox dedup (the comment claims idempotent handlers). Audit every subscriber for idempotency.
3. **Realtime (SSE):** subscribes to `maintenance.work_order.>` (never matches); `/realtime/sse` is a persona grant, so confirm what a renter stream receives (payload `requestor_id` filter only).
4. **Reporting:** `/reporting/my-work/items` scope leak (MNT-08); `/analytics/maintenance` is another maintenance read path to check against AZA-07.
5. **Notifications:** no consumer for any maintenance event; `taskNotifierAdapter` passes `SenderID = recipient` and an unvalidated assignee as `RecipientID`.
6. **Shared presentation:** `SendErrorResponse` always includes `err.Error()` in `details` (all modules).
7. **Auth:** tenant switching can issue a vendor-role token (AZA lead 1); here it only reaches non-DA groups.
8. **Files:** renters can read agency files via `/files/entity/*` (AZA-06), which includes all maintenance photos (`entity_type=maintenance_request`).

## 6. Doc vs code mismatches
1. `maintenance_routes.go` startup log claims "67 endpoints" and `maintenance.go` summary lists per-area counts; the file registers 92 routes (AZA inventory).
2. `CreateMaintenanceRequest` comment says a failed work-order creation "can be created later via assignment"; in fact the creation always leaves an orphan (MNT-03).
3. `ContractorOnboardingService` and `PreventiveMaintenanceService` carry "in a real implementation…" comments yet are routed and documented in Swagger as working (MNT-12).
4. `reporting_routes.go:178-183` says every My Work block is "scoped to the caller"; `scope=all` is agency-wide (MNT-08).
5. The sweep doc says "an overlapping or retried sweep never double-notifies"; mark-after-send and the stale-write overwrite make that untrue (MNT-17/18).
6. `WorkOrderCompletedExpenseHandler` doc references `maintenance.workorder.completed` correctly, while `nats_event_bus_streams.go` and the registrar use `work_order` (MNT-14).
7. `workflow_definitions.json` defines a terminal `closed` stage that is not a request status (MNT-04).
8. `domain/maintenance_request.go` comments on `CanBe*` say "Deprecated: pre-transition validation moved to the service layer", but the PATCH dispatcher and the legacy routes still depend on them.

## 7. Not verified statically and why
- Real concurrency behaviour (MNT-01, 02, 05): needs two parallel requests against a DB.
- Whether the integration tests confirm the orphan work order (MNT-03): no test was run.
- Whether the frontend uses the unified transition endpoint or the legacy per-action ones (affects the reach of MNT-04), and whether it escapes task titles and renders `before_images`/`document_urls` safely.
- Whether `domain.Money` JSON binding rejects an empty currency (`binding` tags are not on the nested struct; not run).
- Files module behaviour for maintenance uploads (type sniffing, size, per-entity access) — documents-files slice.
- Casbin enforcement of `tasks:read/write` at runtime (`AUTHZ_CASBIN_ENFORCE_ENABLED`, enforcer load).
- Whether `financial.expenses` rows created by the handler can be approved without a bearer in practice (expense approval flow is out of slice).
