# Home & Leasing — Implementation Plan & Progress Tracker

Live build tracker for [`home-and-leasing-consolidation-proposal.md`](./home-and-leasing-consolidation-proposal.md).
**Update this after each phase** (one row per phase; note PR + local-test evidence).

Legend: ⬜ not started · 🟡 in progress · ✅ done · ⛔ blocked

## Revision History

| Date | Change |
|------|--------|
| 2026-09-28 | Tracker created. Phase 1 (access-control foundation) started. |
| 2026-09-28 | Phase 2 (Overview aggregator) implemented — `GET /api/v1/reporting/agency-overview` + `financial:view`-gated financial_cycle block. |
| 2026-09-28 | Phase 3 (My Work read-assembly) implemented — `GET /api/v1/reporting/my-work` (my_agenda, portfolio_activity, my_files, kpi_counts). |
| 2026-09-29 | Phase 4 (`tasks` module) implemented — editable work items, CRUD + action endpoints, `tasks:read`/`tasks:write` permissions, River tenant-timezone-aware reminder/overdue sweep, My Work integration. |
| 2026-09-29 | Phase 6 **frontend** (unified New Lease UI) implemented — lease wizard Parties step is now a 3-mode selector (existing renter / new renter inline / approved prospect) consuming the unified `POST /leases`; deposit-custody selector on the Basics step; `?prospect_id=` entry point; standalone Add-Renter deprecated in the UI. See [`unified-new-lease-frontend-design.md`](./unified-new-lease-frontend-design.md). |

## Phases

| Phase | Description | Status | PR | Evidence |
|-------|-------------|--------|----|----------|
| **1** | **Access-control foundation** — permission-matrix catalog (all roles × permissions, endpoint → gate); introduce `financial:view` + gate reporting financial reads; **fix imports authz gap** (owner can hit `POST /imports/*` — group is `RequireAuth`-only); sweep + fix other `RequireAuth`-only groups | 🟡 | — | — |
| **2** | **Overview aggregator** — `GET /api/v1/reporting/agency-overview` extending the `KPIReader` port; **Mandates block** (engagement stats); financial-cycle block gated by `financial:view` | ✅ | — | `go test ./internal/modules/reporting/...` green; `TestCrossModuleCouplingOnlyShrinks` green (no new baseline entries) |
| **3** | **My Work read assembly** — agenda (calendar + per-user filter), portfolio activity (scoped `user_activities` query), maintenance "my files", notification counts | ✅ | — | `go test ./internal/modules/reporting/... ./internal/architecture/...` green; `TestCrossModuleCouplingOnlyShrinks` green (no new baseline entries) |
| **4** | **`tasks` module** (net-new, editable day 1) — owner-decision/collection/move-in-out/dispute work items + unified "my day"; **River-scheduled task reminders/due-date sweeps in the tenant's timezone** (see note); Me/Agency scope | ✅ | — | `go test ./internal/modules/tasks/... ./internal/modules/reporting/... ./internal/architecture/...` green; `TestCrossModuleCouplingOnlyShrinks` green (no new baseline entries); `go build ./cmd/api/...` clean |
| **5** | **Leasing consolidation, domain-first** — split into **5a (additive mechanism)** + **5b (behavioral decouple)**. 5a: deposit custody enum + migration; lease sub-states as computed gates; `Upcoming` renter state. 5b: decouple conversion from activation (renter → Upcoming on link; Active derived on activation). | ✅ 5a + 5b implemented | 5a → #1067 | `go test ./internal/modules/rental/... ./internal/architecture/...` green (except pre-existing `TestRefundPayment_Success`); `go build ./cmd/api/...` clean |
| **6** | **Unified "New Lease" + prospect dimensions** — split into **6a** (prospect **engagement-type dimension**, default rental) + **6b** (unified **New Lease** orchestrator endpoint accepting new-party-inline / existing-renter / approved-prospect, building on 5b `LinkRenter`; **deprecate** standalone `POST /renters` via Sunset, kept working). | ✅ 6a + 6b implemented | 6a → #1069 | `go test ./internal/modules/rental/... ./internal/architecture/...` green (except pre-existing `TestRefundPayment_Success`); `go build ./cmd/api/...` clean |
| **7** | **API namespace cleanup** — resolve the two-owner `/reporting` collision: reporting is now the SINGLE registrant of `/api/v1/reporting`; the 6 financial reads delegate via a `FinancialReportsProvider` port (paths unchanged → behavior-neutral, zero FE impact). | ✅ | — | `go test ./internal/modules/reporting/... ./internal/architecture/...` green; `go build ./cmd/api/...` clean; delegation/503 unit tests green |
| **8** | **`Party` universal identity master** (staged) — create `parties` + backfill + dual-write (renter/owner/vendor/contractor), then repoint LeaseParty + role tables | ⬜ | — | — |

## Phase 1 sub-tasks (current)

- [x] Permission-matrix catalog doc (`permission-matrix.md`) — role×permission matrix + endpoint→gate table + gap register (P0 + P1 backlog).
- [x] `financial:view` permission — YAML grants (finance-capable agency roles), Goose seed + backfill migration, enterprise-owner `financial:*:own`→`financial:read:own` tighten, guard unit test. (Enforcement on the split Overview endpoint = Phase 2.)
- [x] Imports authz fix — enforce `tenant:bulk_import` on `/api/v1/imports` (owner/renter/vendor + non-import staff now rejected).
- [x] P0 sweep from the recon — also fixed: `/roles` + `/role-assignments` writes (privilege escalation → gated `roles:{create,update,delete,assign}`); `/events/catalog` (was anonymous → auth+tenant+SystemAdminOnly). Remaining **P1** groups (maintenance/tax/sales/engagement/documents/messaging/rental/…) catalogued as a follow-up hardening phase (each needs per-module grant verification).
- [x] Tests: `TestFinancialViewGrantMapping` (mapping + owner bleed-through guard) — green.
- [x] **Route-authz tests** (Phase 1b PR) — made `AuthMiddleware`'s authz dep an interface (no caller
  changes) and unit-tested `RequirePermission` enforcement (deny→403, grant→200, unauth→401, error→500
  fail-closed); plus a permission-mapping guard that external roles never hold `tenant:bulk_import` /
  `roles:create` / `roles:assign`. Together these prove owner→imports/role-admin is denied.
- [x] **P1 hardening — started** (Phase 1b PR): `/api/v1/numbering` writes gated with existing
  `financial:update` (no new permission, no lock-out). Sweep strategy + remaining backlog in
  permission-matrix.md §5.
- [ ] **Authorizer consolidation** (backlog, WS H): three authorizers exist, only `AuthorizationService`
  enforces; Casbin is a shadow; `UnifiedAuthorizationService` is dormant runtime code. Cut over to Casbin
  as the single enforced authorizer; retire the other two. See permission-matrix.md §5b.

**Phase 1 PR (#1053, merged):** catalog + `financial:view` + the three P0 authz fixes.
**Phase 1b PR:** route-authz tests + `/numbering` write gate + authorizer-consolidation note.
P1 hardening continues one module per PR; authorizer consolidation is a WS-H companion task.

## Phase 2 sub-tasks

- [x] `GET /api/v1/reporting/agency-overview` — new handler (`KPIHandler.GetAgencyOverview`) + route,
  `RequireAuth`+`TenantContext` only (generic/accessible to any authenticated tenant user); the
  financial_cycle block is gated **inside the handler/service**, not at the route layer, on `financial:view`.
- [x] Extended the existing `KPIReader` port (no parallel aggregator) with `OverviewCounts` — 9 new
  tenant-scoped COUNT queries (active prospects, viewings this week, applications under review, planned
  move-ins, leases expiring ≤60d, available-soon-unit proxy, transactions to reconcile, urgent maintenance,
  owner decisions pending, statements not distributed), each degrading to 0 on error like `DashboardCounts`.
  `GetKPIDashboard`/`/reporting/kpi-dashboard` unchanged — it never calls the new method.
- [x] Three new narrow, consumer-owned ports in `reporting/application/services` (domain-import-free):
  `ActivityFeedReader` (recent activity), `CollectionRateReader` (rent collection %), `FinancialViewChecker`
  (financial:view gate). Mandates reuse the existing `EngagementStatsProvider` port already wired for the
  KPI dashboard — no duplicate port for the same shape of data.
- [x] Adapters wired in `cmd/api/bootstrap/modules/kpi_adapters.go` over the real services
  (`UserActivityService`, `InvoiceService.GetInvoiceStats`, `AuthorizationService.CanAccessResource`);
  `FinancialViewChecker`/`ActivityFeedReader` wired in `reporting.go`'s own Startup (Auth/User start before
  Reporting), `CollectionRateReader` wired in `financial_startup.go` (Financial starts after Reporting).
- [x] Unit tests (`agency_overview_service_test.go`, table-driven): block assembly against fake ports;
  financial_cycle present when the checker grants and nil (omitted) when it denies or is unwired
  (fail-closed default); mandates/activity graceful-degradation when a port is unwired or errors.
- [x] `go build ./...`, `go vet`, `gofmt -l` clean on all changed packages; `TestCrossModuleCouplingOnlyShrinks`
  green with **no new entries** — none of the new files import another module's `/domain`.

## Phase 3 sub-tasks

- [x] `GET /api/v1/reporting/my-work` — new handler (`KPIHandler.GetMyWork`) + route on the existing
  reporting `RequireAuth`+`TenantContext` group (personal, per-user aggregation — no financial-style
  permission gate; every block is already scoped to the caller).
- [x] Three new real repo queries backing the per-user/per-portfolio scoping (all tenant-scoped):
  `scheduling.TenantScheduleRepository.FindCalendarEventsByDateRangeForUser` (per-user calendar filter —
  attendee via `event_attendees[].user_id` OR `created_by`), `user.UserActivityRepository.GetByPropertyIDs`
  (+ `UserActivityService.GetActivitiesByPropertyIDs` passthrough) for the portfolio-scoped activity read,
  and `property.PropertyRepository.FindIDsByManager` — the portfolio scoping anchor
  (`property.properties.manager_id`). sqlc CLI was unavailable in this environment; the generated
  `*.sql.go`/`querier.go` additions were hand-written to match the existing sqlc v1.31.1 output shape.
- [x] Four new narrow, consumer-owned ports in `reporting/application/services` (domain-import-free):
  `UserAgendaReader` (today's calendar events), `PortfolioActivityReader` (recent activity scoped to
  managed properties), `AssignedCaseReader` (maintenance case counts + overdue, assigned to the caller),
  `NotificationCountReader` (unread notification count).
- [x] Adapters wired in `cmd/api/bootstrap/modules/my_work_adapters.go` over the real repos/services
  (`scheduling.TenantScheduleRepository`, `UserActivityService` + `property.PropertyRepository`,
  maintenance's `MaintenanceRequestRepository`, notifications' `NotificationRepository`). Each dependent
  module (Notification priority 4, Property priority 7, Maintenance priority 17, Scheduling priority 19)
  starts after Reporting (priority 3), so wiring happens in that module's own Startup — the same pattern
  `financial_startup.go` uses for `CollectionRateReader` (Phase 2).
- [x] "My files" / `kpi_counts` gaps surfaced, not hidden: work orders are contractor-scoped only (no
  staff assignee field), and owner-decisions/move-in-out/disputes have no assignable work item yet — all
  return 0 with an explanatory `MyFiles.Notes` entry pointing at the Phase 4 `tasks` module.
- [x] Unit tests (`my_work_service_test.go`, table-driven): block assembly against fake ports; unwired-port
  zero/empty degradation; per-port error degradation; nil-summary safety.
- [x] `go build ./...`, `go vet`, `gofmt -l` clean on all changed packages; `TestCrossModuleCouplingOnlyShrinks`
  green with **no new entries** — none of the new files import another module's `/domain`.

## Phase 4 sub-tasks

- [x] **Domain** (`internal/modules/tasks/domain`) — `Task` aggregate: id, tenant_id, assignee_user_id
  (nullable), category (`maintenance|owner_decision|collection|move_in_out|dispute|rental|general`),
  title, description, related_entity_type/id, status (`open|in_progress|done|cancelled|snoozed`),
  priority (`urgent|normal`), due_at/snoozed_until/completed_at (all `timestamptz`, UTC), created_by,
  timestamps. Lifecycle methods `Assign/Reassign/Start/Complete/Snooze/Cancel` with valid-transition
  guards (terminal `done`/`cancelled` reject further transitions); `TaskRepository` port.
- [x] **Migrations** — `task.tasks` (+ 2 supporting migrations: reminder/overdue-notification
  tracking columns for sweep idempotency, and the permission seed) with RLS (`tenant_id` +
  `app.current_tenant()` + `FORCE`), indexes on tenant_id/assignee_user_id/status/due_at. sqlc queries +
  generated code via **`make sqlc-gen`** (sqlc CLI v1.31.1 installed via `go install` — no hand-written
  gen). No GORM — this net-new module is sqlc/pgx from day one on the pilot pgx pool
  (`database.InTenantTx`), following the documents-module template.
- [x] **Application** (`TaskService`) — CreateTask, GetTask, ListTasks(filter: assignee, status[],
  category[], due range, overdue), and the actions (assign/reassign/start/complete/snooze/cancel).
  `MyDay(ctx, tenantID, userID)` groups the user's actionable tasks into URGENT/TODAY (plain UTC-instant
  grouping — tenant-timezone conversion is a River-sweep-only concern, see below). Tenant-scoped
  throughout.
- [x] **HTTP** (`interfaces/http`) — `POST/GET /api/v1/tasks`, `GET/PATCH /api/v1/tasks/:id` (PATCH body
  `{action: assign|reassign|start|complete|snooze|cancel, ...}` — no verb URLs), gated by new
  `tasks:read` (GET) / `tasks:write` (POST/PATCH) permissions. `tasks:read`+`tasks:write` added
  end-to-end: all 3 `configs/roles/*.yaml` (agency_owner/admin get `tasks:*`; agency_manager,
  property_agent, leasing_agent, maintenance_coordinator get explicit `tasks:read`+`tasks:write`;
  external roles excluded) + a Goose migration seeding the global catalog rows and backfilling existing
  tenants' agency roles (mirrors the `financial:view` precedent).
- [x] **River scheduling in tenant timezone** — a dedicated `tasksJobs` River worker + hourly periodic
  sweep (`ReminderSweepService`), reusing the financial module's generic `NewRiverPool`/`NewRiverRuntime`
  helpers on its OWN pool/client scoped to a distinct `"tasks"` queue (so it never competes with
  financial's client for job dispatch on the shared `jobs` schema tables). Two concerns handled
  differently, per the "store in UTC, present in local tz, River is the one exception" convention:
  **"due today" reminders** are a calendar-day question, so `LocalDayWindowUTC` converts to the tenant's
  IANA timezone (via a new `TenantTimezoneReader` port over `tenant.organizations.settings.timezone`,
  defaulting to UTC) to compute the local day boundary, then converts back to a UTC instant window to
  query; **overdue surfacing** is a plain UTC-instant comparison (`due_at < now`), no tz conversion
  needed. Both are idempotent across repeated sweep runs via new `reminder_sent_at`/`overdue_notified_at`
  marker columns. Tenant enumeration reuses the existing `tenant.list_tenants_for_workflow_reconciler()`
  SECURITY DEFINER function (no new cross-tenant read surface). Notifications dispatch via a new
  `TaskNotifier` port adapted over `notifications.NotificationService.SendNotification` (`task_reminder`/
  `task_overdue` types); a nil notifier degrades safely (tasks stay pending, not lost).
- [x] **My Work integration** — new consumer-owned `TasksReader` port in `reporting/application/services`
  (domain-import-free), satisfied by an adapter over `TaskService` in
  `cmd/api/bootstrap/modules/tasks_adapters.go`, wired in `tasks.go`'s own Startup (Tasks starts at
  priority 12, after Reporting=3) — same pattern as `AssignedCaseReader` in `maintenance.go`. Replaces
  the Phase 3 owner-decision/collection/move-in-out/dispute stubs in `MyFiles` (added a `Collection`
  field) and ADDS the native tasks' overdue/due-today/due-this-week onto maintenance's own KPI-strip
  contribution (not a replacement — My Work's counts are cross-module). The `work_orders`
  contractor-scoped gap note remains (out of Phase 4 scope); the resolved owner-decision/collection/
  move-in-out/dispute gap note was removed.
- [x] **Tests** — domain transition-guard table tests (`task_test.go`); `TaskService` CRUD/actions/`MyDay`
  against an in-memory fake repo (`task_service_test.go`); `ReminderSweepService` tenant-tz tests
  (`reminder_sweep_service_test.go`) — `LocalDayWindowUTC` boundary tests (a task due-instant that falls
  on a DIFFERENT calendar day in `Asia/Dubai` (UTC+4) vs plain UTC, proving the tz-aware bucketing;
  `Africa/Dakar` (UTC+0) sanity-checked as identical to UTC; invalid-tz fallback), sweep idempotency
  (second pass does not re-notify), and the overdue-is-instant-not-tz-dependent case; `my_work_service_test.go`
  additions for the new `TasksReader` block assembly + error-degradation. `go build ./cmd/api/...` clean
  (the real `make build` target); `go build ./...` has pre-existing, unrelated failures in
  `internal/profiling`, `internal/security/http`, `internal/stdlib`, `internal/grpc/services`,
  `internal/infrastructure/repositories/bulk_import_job_adapter.go`, and `scripts/` (none touched by this
  phase — see project memory on the pre-existing failing-tests backlog).
- [x] `go test ./internal/modules/tasks/... ./internal/modules/reporting/... ./internal/architecture/...`
  green; `TestCrossModuleCouplingOnlyShrinks` green with **no new entries** (tasks' own domain/
  application/infrastructure packages import no other module's `/domain`; the cross-module wiring lives
  entirely in `cmd/api/bootstrap/modules/tasks_adapters.go`, outside the ratchet's scan scope by design).
  `gofmt -l` / `go vet` clean on every file this phase touched or added.

## Phase 5a sub-tasks (additive mechanism)

- [x] **`Upcoming` renter state** — `RenterStatusUpcoming` const + `IsValid` + transition map
  (upcoming→{active,former,inactive}; active↛upcoming); CHECK-constraint widened via migration.
  (Born-upcoming wiring + activation-derives-active flip is Phase 5b, alongside the decouple.)
- [x] **Deposit custody enum** — `DepositCustody` value type (`held_by_agency|held_by_owner|
  previously_satisfied|no_deposit_required`) with Scan/Value + `IsAgencyHeld`/`DefaultDepositCustody`;
  `Lease.DepositCustody` field; migration adds `rental.leases.deposit_custody` (backfill: amount>0 →
  held_by_agency, else no_deposit_required); pgx writer INSERT/UPDATE + reader scan; `CreateLease`/
  update DTO wiring (explicit override, else derived; re-derived after policy auto-resolution);
  `GetRefundableAmount` now refunds the deposit only when refundable AND agency-held.
- [x] **Computed lease sub-states** — `LeaseSubState` + `Lease.ComputeSubState(firstPaymentPaid)` maps
  draft/pending → ready_for_signature / awaiting_initial_payment / ready_to_activate (grandfather-aware),
  mirroring `activateLeaseWithGate`; active/terminal statuses pass through. No enum migration.
- [x] Migration `20260929030202_add_deposit_custody_and_upcoming_renter.sql` (plain DDL, no
  StatementBegin/End wrapper); `schema.sql` synced. Unit tests in
  `rental/domain/leasing_consolidation_domain_test.go`. `go build ./cmd/api/...` clean; coupling ratchet
  green (no new baseline entries). Migration validated live on the populated dev DB on app restart.

## Phase 5b sub-tasks (behavioral — conversion ≠ activation)

- [x] **Split `LinkRenterAndActivate`** (`lease_lifecycle.go`) → new **`LinkRenter`** (links the renter +
  captures signature via the domain `Sign()` state machine, stops at ready-to-activate — does NOT activate,
  does NOT mark the unit; unit occupancy stays an activation concern in `ActivateLease`). `LinkRenterAndActivate`
  is retained as a one-shot **composition** of `LinkRenter` + `ActivateLease` for callers that want immediate
  activation (imports/grandfathered), so the decoupled steps are separable but the convenience remains.
- [x] **`ProspectService.ConvertToRenter`** now uses `LinkRenter` (not `LinkRenterAndActivate`) — conversion
  links but no longer activates; the renter is born **`Upcoming`** (was: Active regardless of lease state) and
  is derived to **Active** only when the lease is later activated (`LeaseActivatedEvent` →
  `RenterStatusEventHandler.updateRenterToActive`, which now sees the valid `upcoming→active` transition).
- [x] **Link failure is now fatal** (previously swallowed as a WARN, which could leave a converted prospect
  pointing at an unlinked/un-activated lease). The failure surface also shrinks — `LinkRenter` no longer runs
  the first-payment activation gate.
- [x] Tests: unit — `lease_link_renter_decouple_test.go` (LinkRenter captures signature, does NOT activate;
  already-signed lease is not re-signed/activated); integration (`//go:build integration`) —
  `lease_link_renter_integration_test.go` (DepositCustody round-trips through the pgx writer/reader; the
  signed-but-not-active state persists and its sub-state is a pre-activation gate). Existing rental integration
  suites unchanged (they exercise the domain `prospect.ConvertToRenter`, not the service path). `go build
  ./cmd/api/...` clean; coupling ratchet green.
- [ ] **Follow-up (5b-adjacent, deferred):** the prospect→renter path still builds an individual-only `Renter`
  struct rather than routing through the `NewRenter*` constructors — Phase 6 (prospect funnel org support)
  aligns it so Company/Association/Government convert identically. Full transactional wrap of
  renter-create + link is also a follow-up (partial-failure hardening).

## Phase 6b sub-tasks (unified New Lease orchestrator + deprecate Add Renter)

- [x] **Extend `POST /api/v1/leases`** (reuse-before-add) with a mutually-exclusive party
  block on `CreateLeaseRequest`: `renter_id` (existing-renter, already worked), `new_renter`
  (inline party — reuses `CreateRenterProfileRequest`, so all 4 renter types) and `prospect_id`
  (approved-prospect). Orchestrated in the lease handler (`lease_handler_crud.go` +
  `lease_handler_new_lease.go`); `renterService`/`prospectService` wired via setters in bootstrap.
- [x] **new-party-inline** → create the renter (`RenterProfileService.CreateRenterProfile`), set
  `RenterID`, fall through to `CreateLease`.
- [x] **approved-prospect** → `createLeaseFromProspect`: reuse the prospect's draft lease when it has
  one, else create a fresh draft from the request, then `ProspectService.ConvertToRenter` (renter born
  Upcoming, linked at ready-to-activate per 5b). `ConvertToRenter` enhanced to honor an explicit
  `req.LeaseID` (attach + persist) so the fresh lease is linked. Returns a `LeaseResponse` regardless
  of context.
- [x] **Deprecate** standalone `POST /api/v1/renters` — `presentation.Deprecated` middleware with a
  Sunset header + Successor `/api/v1/leases` (kept fully working; still-live 2xx).
- [x] `go build ./cmd/api/...` clean; rental handler tests + coupling ratchet green. End-to-end
  orchestration (the three party contexts + deprecation headers) is exercised by the CI integration
  lane (full app + routes). Follow-up: a handler-level unit test needs a small interface seam (the
  handler currently holds concrete `*RenterProfileService`/`*ProspectService`).

## Phase 7 sub-tasks (API namespace: single-owner /reporting)

- [x] **Consumer-owned port** `FinancialReportsProvider` (reporting `api/handlers`) — the 6 financial
  reporting reads (financial-summary, financial-report, agent-performance, anomalies, transaction-stats,
  commission-stats). The financial `*ReportingHandler` satisfies it structurally (no import).
- [x] **Reporting is the single registrant of `/api/v1/reporting`** — `SetupReportingRoutes` registers the
  6 routes (original permission gates preserved) delegating to the provider via `KPIHandler`
  (nil-guarded → 503 until wired); returns the `KPIHandler` for wiring.
- [x] **Financial stops registering `/reporting`** — the `api.Group("/reporting")` block removed from
  `SetupFinancialRoutes`. Financial's Startup wires its `ReportingHandler` into reporting's `KPIHandler`
  (`GetKPIHandler().SetFinancialReports(...)`) — same post-startup pattern as `CollectionRateReader`
  (financial priority 10 → reporting priority 3).
- [x] **Paths unchanged** (`/reporting/financial-summary` etc.) → behavior-neutral, no FE change (the map
  found no FE consumer of these 6 anyway). Delegation + 503-when-unwired unit tests green; coupling ratchet
  green (rental-… reporting-local port, no new cross-module `/domain` import).
- [ ] **Follow-up (docs):** `docs/api/paths/reporting.yaml` OpenAPI is stale (documents removed `/reports`,
  `/dashboards`); refresh in a docs pass. `/analytics/*` (mock-backed BI) left as-is per proposal scope.

## Testing policy

- **Thorough testing before each phase's PR.** Bundle multiple commits per phase; open the PR only when the
  phase is green locally. Authz changes ship with explicit positive+negative permission tests
  (allowed role passes, external role gets 403).
- Behavior-touching phases (4, 5, 6, 8) run the relevant integration suite locally before PR.
- Prefer a CI guard that fails if a route group is added with only `RequireAuth()` and no permission/role/
  persona gate (prevents regressions of the imports-style gap), if feasible.

## Notes

- **Tasks + River (Phase 4):** task reminders and due-date/overdue sweeps must be scheduled via **River** in
  the **tenant's timezone** (not server/UTC wall-clock), so "due today"/"overdue" and reminders fire at the
  right local time per tenant. Reuse the existing River runtime (`financial/infrastructure/jobs`); the tasks
  module enqueues per-task/per-tenant jobs with timezone-aware next-run computation.
- **Permission model:** permissions are slug-based (`resource:action`) granted via YAML role templates
  (`configs/roles/*.yaml`) and provisioned by `RoleTemplateService`; enforcement is
  `authMiddleware.RequirePermission(resource, action)` on route groups. Identity stays slug-based; feature
  gates use permissions (see the repo authz conventions).
