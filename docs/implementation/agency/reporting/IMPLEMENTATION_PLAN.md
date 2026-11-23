# Agency-Wide Financial Roll-Up Reports — Implementation Plan

**Reference Proposal:** [`docs/proposals/agency/reporting/agency-financial-rollup-reports.md`](../../../proposals/agency/reporting/agency-financial-rollup-reports.md)
**Companion Doc:** [`PROGRESS.md`](./PROGRESS.md) — live status tracker; updated at the end of each phase.
**Created:** 2026-05-08
**Status:** AWAITING APPROVAL

---

## Revision History

| Date | Change |
|------|--------|
| 2026-05-08 | Initial plan covering 7 phases (Foundation → Frontend → Deprecation/Docs). |

---

## Goals

Deliver the async, agency-wide financial roll-up reporting feature as specified in the proposal:

- Single submission endpoint `POST /api/v1/analytics/agency/reports` accepting `report_type` (`renter_balances` / `owner_disbursements` / `expenses_by_bearer`), `granularity` (`rollup` / `detail`), `format` (`json` / `csv`), and per-type `params`.
- Async execution with 3-second inline-completion fast path, NATS-driven worker, and SSE push notification on completion (no polling).
- Off-session in-app + email notification for long-running CSV exports.
- Once-only result download with 7-day TTL on the binary blob.
- 5-job concurrency cap per tenant.
- Catalogue endpoint with i18n keys (frontend resolves display names via vue-i18n in `en` + `fr`).
- Detail-mode SQL functions shared with existing `GET /expenses` etc. so semantics can't drift.

---

## Non-Goals (Explicitly Out of Scope)

- New report types beyond the three named (vendor spend, sales, etc. — tracked as v2).
- Multi-currency tenants — single currency per tenant assumption.
- Centralization of `rental.rent_payments` into the financial schema.
- Cancellation endpoint (no `DELETE` for v1).
- Saving / scheduling reports (separate from `POST /reports/:id/execute`).

---

## Architectural Decisions Locked Before Starting

These come from the proposal's "Decisions" section. The implementation must respect them — re-opening these is a proposal change, not an implementation change.

| Decision | Constraint |
|----------|-----------|
| Inline-completion threshold | 3 seconds |
| Result TTL | 7 days from `completed_at` |
| Once-only download | First fetch succeeds; subsequent fetches `410 Gone` |
| Off-session notification | Fires for jobs that took > 3s AND used `format=csv` |
| Concurrency cap | 5 in-flight per tenant; 6th gets `429 Too Many Requests` + `Retry-After` |
| Drill-down links | Each rollup entity row carries `_links.{...}` |
| Detail-mode JSON | Paginated; default `page_size=50`, hard ceiling `500` |
| Storage reuse | `reporting.report_executions` (existing) — extend, do not duplicate |
| SQL dedup | Detail-mode worker + list endpoints share query functions |
| Currency | Single per tenant (XOF) |
| i18n strategy | Backend returns keys; frontend resolves in vue-i18n |

---

## Phase Overview

| # | Phase | Status | Effort | Owner |
|---|-------|--------|--------|-------|
| 0 | Foundation: schema + domain types | NOT STARTED | ~6 h | backend-api-architect |
| 1 | Worker + persistence (headless) | NOT STARTED | ~16 h | backend-api-architect |
| 2 | HTTP endpoints (submit / status / result / list / catalogue) | NOT STARTED | ~12 h | backend-api-architect |
| 3 | SSE notification + off-session notifications | NOT STARTED | ~6 h | backend-api-architect |
| 4 | Detail-mode SQL dedup with list endpoints | NOT STARTED | ~6 h | backend-api-architect |
| 5 | Result lifecycle (TTL cleanup, once-only download) | NOT STARTED | ~4 h | backend-api-architect |
| 6 | Frontend (reports page, submit form, SSE client, i18n EN+FR) | NOT STARTED | ~16 h | vue-frontend-architect |
| 7 | API specs + deprecation headers + docs | NOT STARTED | ~3 h | backend-api-architect |
| | **Total** | | **~69 h** | |

Phases 0–5 can be parallelized partially (see "Coordination" below). Phase 6 starts once Phase 2 ships the API contract. Phase 7 closes out.

---

## Phase 0 — Foundation: schema + domain types

**Goal:** lay down the schema and Go types every later phase depends on. Nothing user-visible.

### Tasks

| # | Task | Files | Acceptance |
|---|------|-------|-----------|
| 0.1 | Goose migration to extend `reporting.report_executions` | `internal/infrastructure/database/migrations/<ts>_extend_report_executions_for_agency_rollups.sql` | Adds nullable `report_id` (drops NOT NULL); adds `report_type` VARCHAR(50), `granularity` VARCHAR(20), `format` VARCHAR(10), `tenant_id` UUID NOT NULL, `submitted_by_user_id` UUID NOT NULL, `first_downloaded_at` TIMESTAMPTZ, `download_count` INT NOT NULL DEFAULT 0, `result_expires_at` TIMESTAMPTZ. Index on `(tenant_id, status)` and `(tenant_id, submitted_by_user_id, created_at DESC)`. Plain SQL, no `DO $$` per memory `feedback_goose_migrations`. |
| 0.2 | Goose migration: index on `rental.rent_payments(tenant_id, period_end)` | Same file or new sibling | `CREATE INDEX IF NOT EXISTS idx_rent_payments_tenant_period`. Verified with `EXPLAIN`. |
| 0.3 | Domain types for agency rollups | `internal/modules/reporting/domain/agency_rollup.go` (new) | Defines `AgencyRollupReportType` (string enum: `renter_balances`, `owner_disbursements`, `expenses_by_bearer`), `AgencyRollupGranularity` (`rollup`, `detail`), `AgencyRenterBalanceRollup`, `AgencyOwnerDisbursementRollup`, `AgencyExpenseBearerRollup` per the proposal's result payload shapes. All fields tagged `json:"snake_case"` per memory `feedback_api_snake_case`. Money fields use `domain.Money`, never raw int with hardcoded ×100 (memory `feedback_money_conversion`). |
| 0.4 | Submission Command type | `internal/modules/reporting/application/services/agency_rollup_commands.go` (new) | `SubmitAgencyRollupCommand` struct with discriminated `params` validated per `report_type`. Validation rejects `granularity=detail` + `format=json` + `page_size > 500` at this layer. |
| 0.5 | Update `ReportExecution` model to support nullable ReportID | `internal/modules/reporting/domain/report.go` | `ReportID` becomes `*domain.ID`; the FK constraint stays but is satisfied by nil for ad-hoc rollups. |
| 0.6 | Unit tests | `*_test.go` | Cover validators (good params per type, bad combinations rejected), domain type marshal/unmarshal round-trip. |

### Acceptance Criteria

- [ ] Migrations run cleanly on a fresh DB (`make dev-services` + restart API).
- [ ] Existing tests for `reporting` module still pass (`go test ./internal/modules/reporting/...`).
- [ ] New types compile and are used nowhere yet (no behavior change observable).

---

## Phase 1 — Worker + persistence (headless)

**Goal:** the rollup engine runs end-to-end via NATS, but only test code can submit. No HTTP yet.

### Tasks

| # | Task | Files | Acceptance |
|---|------|-------|-----------|
| 1.1 | `AgencyRollupService` — submit/get/list | `internal/modules/reporting/application/services/agency_rollup_service.go` (new) | `Submit` validates command, enforces 5-job cap (returns `ErrTooManyConcurrentJobs`), persists `ReportExecution` row with `Status=StatusPending`, publishes NATS event `reporting.agency_rollup.requested.<job_id>`. `GetByID`, `ListForTenant` straightforward reads. |
| 1.2 | `AgencyRollupEventHandler` — NATS subscriber | `internal/modules/reporting/application/handlers/agency_rollup_event_handler.go` (new) | Subscribed to `reporting.agency_rollup.requested.>`; mirrors `import_event_handler.go` pattern. Picks up job, transitions to `Running`, dispatches to per-type aggregator, transitions to `Completed`/`Failed`, publishes `analytics.report.<tenant>.<user>` notification event. Idempotent — same job can't be processed twice (uses `UPDATE … WHERE status='pending' RETURNING …`). |
| 1.3 | Aggregator: `renter_balances` rollup | `internal/modules/reporting/application/services/aggregators/renter_balances_aggregator.go` (new) | SQL per the proposal (lines under "SQL (per-renter aggregation)"). Returns `AgencyRenterBalanceRollup`. Hydrates `renter_code` and `renter_name` from `rental.renters`. |
| 1.4 | Aggregator: `renter_balances` detail | Same file | Returns `[]RenterPaymentDetailRow` with all columns from the proposal's "Detail mode columns" table. Pagination: applies `LIMIT/OFFSET` from `params.page` & `params.page_size`. |
| 1.5 | Aggregator: `owner_disbursements` rollup + detail | `internal/modules/reporting/application/services/aggregators/owner_disbursements_aggregator.go` (new) | Handles `mode=advances_only` / `ledger_only` / `all`. Detail mode includes `source_table` discriminator. |
| 1.6 | Aggregator: `expenses_by_bearer` rollup + detail | `internal/modules/reporting/application/services/aggregators/expenses_by_bearer_aggregator.go` (new) | Joins `expenses → owners / renters / vendors` for label hydration. |
| 1.7 | Result writer | `internal/modules/reporting/application/services/result_writer.go` (new) | If `format=json` AND payload size ≤ 2 MB, stores inline in `result_data`. Else writes to file storage (Garage / S3) via existing storage abstraction; sets `output_path` + presigned `output_url` + `result_expires_at = completed_at + 7 days`. |
| 1.8 | Inline-completion fast path | In `Submit()` | If aggregator returns within 3 s of dispatch, skip persisting `Running` state and return `Completed` with inline `result_data` directly in the submission response. Implementation: select on done-channel + 3s timer; if timer fires first, fall through to async path. |
| 1.9 | Concurrency cap implementation | In `Submit()` | `SELECT COUNT(*) FROM reporting.report_executions WHERE tenant_id = $1 AND status IN ('pending','running')` — if ≥ 5, return `ErrTooManyConcurrentJobs`. |
| 1.10 | Unit tests for each aggregator | `*_test.go` per aggregator | Use sqlmock or testcontainers (existing pattern in the codebase). Verify: rollup aggregation correctness, detail pagination, SQL injection safety, multi-tenant isolation. |
| 1.11 | Integration test: submit → worker → completed | `internal/modules/reporting/application/services/agency_rollup_integration_test.go` | Spins up Postgres + NATS, seeds fixtures, submits a `renter_balances` job, asserts the resulting `ReportExecution` row has `status=completed` and the `result_data` matches the seeded fixture totals. |
| 1.12 | Integration test: 5-job cap | Same file | Submits 5 jobs, asserts 6th returns `ErrTooManyConcurrentJobs`. |

### Acceptance Criteria

- [ ] All aggregators produce correct results against seeded fixtures (covered by integration tests).
- [ ] Inline fast path verified: a job that completes within 3 s returns inline; one that takes longer goes async.
- [ ] Concurrency cap verified.
- [ ] No flaky tests; CI passes.

---

## Phase 2 — HTTP endpoints

**Goal:** the API surface specified in the proposal is callable; matches `CLAUDE-API-GUIDELINES.md` exactly.

### Tasks

| # | Task | Files | Acceptance |
|---|------|-------|-----------|
| 2.1 | Submission DTOs | `internal/modules/reporting/api/dto/agency_rollup_request.go`, `…/agency_rollup_response.go` (new) | Request struct with `report_type`, `granularity`, `format`, `params`. Per-type params validators. All response fields tagged `json:"snake_case"`. |
| 2.2 | Handler: `POST /api/v1/analytics/agency/reports` | `internal/modules/reporting/api/handlers/agency_rollup_handler.go` (new) | Follows the handler template from `CLAUDE-API-GUIDELINES.md`: extract tenant_id + user_id from context, parse + validate body, call `AgencyRollupService.Submit`. Returns `202 Accepted` with `presentation.SendSuccessResponse` envelope (or `200 OK` if inline-completed). On `ErrTooManyConcurrentJobs` → `429` + `Retry-After: 30`. Swagger annotations. |
| 2.3 | Handler: `GET /api/v1/analytics/agency/reports/:job_id` | Same file | Returns the `ReportExecution` row mapped to a public DTO. 404 if not found, 403 if not in caller's tenant. |
| 2.4 | Handler: `GET /api/v1/analytics/agency/reports/:job_id/result` | Same file | Streams inline JSON if `result_data` populated, else redirects (302) to presigned URL OR streams the blob from storage (decision: redirect for simplicity unless storage layer doesn't support presigned URLs — verify). On second fetch, returns `410 Gone` (sets `first_downloaded_at` on first successful fetch via `UPDATE … WHERE first_downloaded_at IS NULL RETURNING first_downloaded_at`). |
| 2.5 | Handler: `GET /api/v1/analytics/agency/reports` | Same file | Lists jobs for the caller's tenant, scoped optionally by `submitted_by_user_id` (default = caller). Uses `presentation.SendPaginatedResponse`. |
| 2.6 | Handler: `GET /api/v1/analytics/agency/reports/catalogue` | Same file | Returns the static catalogue (3 report types × supported granularities/formats × i18n keys). Hardcoded; no DB read. |
| 2.7 | Route registration | `internal/modules/reporting/api/routes/reporting_routes.go` | Sub-group `analytics.Group("/agency")` → `reports.Group("/reports")`. All routes guarded by `RequirePermission("reports", "view")`. |
| 2.8 | OpenAPI/Swagger annotations | All new handlers | `@Summary`, `@Description`, `@Tags Analytics - Agency`, `@Param`, `@Success`, `@Failure`, `@Router`, `@Security BearerAuth`. Run `make swagger` to regenerate. |
| 2.9 | Handler unit tests | `agency_rollup_handler_test.go` | Mock `AgencyRollupService`. Cover: 202 happy path, 200 inline path, 400 invalid body, 401 missing auth, 403 cross-tenant, 404 missing job, 410 second download, 429 concurrency cap, 500 service error. |
| 2.10 | API integration test | `test/api/agency_rollup_test.go` (new) | Real HTTP + DB + NATS. End-to-end submission → status fetch → result fetch → second result fetch (expect 410). |

### Acceptance Criteria

- [ ] All endpoints return responses in the standard envelope shape (`{success, message, data}` or `{error, message, details, code}`).
- [ ] All struct fields use `json:"snake_case"` tags (memory `feedback_api_snake_case`).
- [ ] All queries scoped by tenant_id (memory: tenant isolation rule).
- [ ] Swagger spec regenerated; `make api-lint` clean for new endpoints.
- [ ] No direct `c.JSON()`, no `gin.H` for response wrappers, no custom `respondWith*` helpers.

---

## Phase 3 — SSE notification + off-session notifications

**Goal:** frontend never polls.

### Tasks

| # | Task | Files | Acceptance |
|---|------|-------|-----------|
| 3.1 | SSE handler `StreamReports` | `internal/modules/realtime/handlers/sse_handler.go` (extend) | New method following the existing `StreamNotifications` / `StreamFinancialUpdates` pattern. Subscribes to `analytics.report.<tenant_id>.<user_id>` and `analytics.report.<tenant_id>.*` (the wildcard for team-feed view, opt-in). 25 s heartbeat. |
| 3.2 | SSE route registration | `internal/modules/realtime/routes/realtime_routes.go` | `sse.GET("/reports", r.sseHandler.StreamReports)` next to the other 8 channels. |
| 3.3 | Worker publishes completion event | `agency_rollup_event_handler.go` (extend) | After persisting `Completed`/`Failed`, publish to NATS subject `analytics.report.<tenant_id>.<user_id>` with payload from the proposal's "NATS subject convention" section. |
| 3.4 | Off-session notification trigger | `agency_rollup_event_handler.go` (extend) | On `Completed` AND `duration > 3 s` AND `format == csv`, publish a domain event consumed by the existing notifications module. Payload: `{report_type, job_id, result_url, duration_ms}`. |
| 3.5 | Notifications i18n templates | `configs/notifications/templates/` (or wherever existing templates live) | Add `report_completed` template in EN and FR for both in-app and email channels. |
| 3.6 | SSE integration test | `test/sse/agency_rollup_sse_test.go` | Connects to `/realtime/sse/reports`, submits a job in another goroutine, asserts the `report_completed` event arrives within 5 s. |

### Acceptance Criteria

- [ ] SSE endpoint returns `text/event-stream` with the standard headers (`Cache-Control: no-cache`, `X-Accel-Buffering: no`, etc.) per existing pattern.
- [ ] Long-running CSV jobs trigger an in-app notification visible in the notifications feed.
- [ ] Inline-completed jobs do NOT trigger off-session notifications.
- [ ] No regressions on the other 8 SSE channels.

---

## Phase 4 — Detail-mode SQL dedup with list endpoints

**Goal:** detail-mode results are produced by the same query functions backing the existing list endpoints; filter semantics cannot drift.

### Tasks

| # | Task | Files | Acceptance |
|---|------|-------|-----------|
| 4.1 | Extract `RentPayment` query function | `internal/modules/rental/application/queries/rent_payment_query.go` (new) | Pure function: `(tenant, filters) → SQL builder + params`. Used by both the `renter_balances` detail aggregator AND the existing rent payments list handler. |
| 4.2 | Extract `OwnerAdvance` + `OwnerLedger` query functions | `internal/modules/financial/application/queries/owner_disbursement_query.go` (new) | Same idea; covers both `mode=advances_only` and `mode=ledger_only`. Used by the detail aggregator AND `GET /owners/advances`, `GET /accounts/owners/:id/ledger`. |
| 4.3 | Extract `Expense` query function | `internal/modules/financial/application/queries/expense_query.go` (new) | Used by both detail aggregator AND `GET /expenses`. |
| 4.4 | Refactor existing list handlers | Touched handler files | Replace inline SQL with calls to the shared query functions. No behavior change observable from the API. |
| 4.5 | Refactor detail aggregators | Phase 1 aggregators | Drop their inline SQL; call shared query functions. |
| 4.6 | Snapshot tests | `*_test.go` | Generate the SQL string from the query function with a fixed set of inputs and pin it as a snapshot. Catches accidental drift. |

### Acceptance Criteria

- [ ] All existing list-endpoint tests still pass.
- [ ] A change to a filter semantic (e.g. include vs. exclude `cancelled`) propagates to both delivery channels.

---

## Phase 5 — Result lifecycle

**Goal:** TTL cleanup + once-only download enforcement go from "spec'd" to "operational".

### Tasks

| # | Task | Files | Acceptance |
|---|------|-------|-----------|
| 5.1 | Once-only download | Already covered in 2.4; add a focused test here | `UPDATE reporting.report_executions SET first_downloaded_at = NOW() WHERE id = $1 AND first_downloaded_at IS NULL RETURNING first_downloaded_at` — if zero rows updated, return `410 Gone`. |
| 5.2 | TTL cleanup cron | `internal/modules/reporting/application/services/result_cleanup_service.go` (new) + scheduler registration | Runs daily. Selects `WHERE result_expires_at < NOW() AND output_path IS NOT NULL AND output_path != ''`. For each, deletes the blob from file storage and clears `output_path`/`output_url`. Row stays for audit. |
| 5.3 | Cron registration | `cmd/api/bootstrap/scheduler.go` (or wherever scheduled jobs are registered) | Daily 03:00 UTC. |
| 5.4 | Test: TTL purge | `result_cleanup_service_test.go` | Seeds two rows: one expired, one not. Runs cleanup. Asserts only the expired one's blob is purged and the row updated. |

### Acceptance Criteria

- [ ] Result fetched twice → second fetch returns `410 Gone` consistently (concurrency-safe).
- [ ] After TTL elapses, the blob is purged but the metadata row remains for audit.

---

## Phase 6 — Frontend

**Goal:** an agency user can submit, watch, and download reports from the UI in EN or FR.

### Tasks

| # | Task | Files | Acceptance |
|---|------|-------|-----------|
| 6.1 | Reports list page | `frontend/maagi-ui/src/features/reports/views/ReportsListView.vue` (new) | Lists jobs from `GET /api/v1/analytics/agency/reports`. Columns: report type (i18n display name), submitted at, status, duration, format, action (download / view). Refresh button + auto-update via SSE. |
| 6.2 | Submit form | `frontend/maagi-ui/src/features/reports/components/SubmitReportForm.vue` (new) | Loads catalogue from `GET /api/v1/analytics/agency/reports/catalogue` on mount. Renders a dynamic form per selected report type (params schema is type-specific). |
| 6.3 | Status detail / result viewer | `frontend/maagi-ui/src/features/reports/views/ReportDetailView.vue` (new) | Shows status, params, duration. For `completed` JSON jobs, renders the rollup payload as tables with drill-down `_links` rendered as router-links. For CSV jobs, shows a "Download" button that hits the result URL once. |
| 6.4 | Reports API service | `frontend/maagi-ui/src/services/reportsApi.ts` (new) | Mirrors the existing `propertyApi` style. Wraps the 5 endpoints. |
| 6.5 | SSE subscription composable | `frontend/maagi-ui/src/composables/useReportNotifications.ts` (new) | Opens `EventSource` to `/api/v1/realtime/sse/reports` on app load (auth-gated). Pushes `report_completed` / `report_failed` events into a Pinia store; the list/detail views subscribe to that store and update reactively. Reconnect handling delegated to `EventSource` native auto-reconnect. |
| 6.6 | Pinia store for reports | `frontend/maagi-ui/src/stores/reports.ts` (new) | Holds: `jobs[]`, `activeJob`, `catalogue`. Actions: `submitJob`, `fetchJobs`, `fetchResult`. SSE events update jobs in-place. |
| 6.7 | Routes | `frontend/maagi-ui/src/router/index.ts` | `/reports` (list), `/reports/submit`, `/reports/:job_id`. Authenticated. Memory: must not delete other routes (memory `feedback_router_regression`). |
| 6.8 | i18n: English | `frontend/maagi-ui/src/locales/en.json` (or `enhanced/en/reports.json` per existing pattern) | Keys: `reports.agency.renter_balances.display_name`, `…description`, `reports.agency.owner_disbursements.*`, `reports.agency.expenses_by_bearer.*`, plus all UI labels (submit button, status badges, error messages, drill-down link labels). |
| 6.9 | i18n: French | `frontend/maagi-ui/src/locales/fr.json` (mirror) | Complete French translations for every key added in 6.8 (memory `feedback_always_translate`). |
| 6.10 | Vitest unit tests | Per component | Render tests for the form and list. Snapshot tests for the catalogue-driven form. |
| 6.11 | Playwright E2E | `frontend/maagi-ui-final/tests/e2e/reports/agency-rollup.spec.ts` (or wherever E2E lives for the active frontend — see memory `project_active_frontend`: it's `maagi-ui`, so use `frontend/maagi-ui/tests/e2e/`) | Logs in as an agency user; submits a `renter_balances` rollup with last-90-days window; waits for the SSE-pushed completion event (max 30 s); verifies the result page shows a non-empty totals block. |

### Acceptance Criteria

- [ ] The reports page renders identically in EN and FR (no untranslated keys).
- [ ] SSE-driven status updates land within 5 s of completion (verified by Playwright).
- [ ] Drill-down links navigate to the correct per-entity routes.
- [ ] Reload-mid-job test: refresh during IN PROGRESS → status reconciliation fetches once on reconnect → UI lands in the right state.
- [ ] Bundle size delta < 50 KB gzipped for the new feature.

---

## Phase 7 — API specs + deprecation + docs

### Tasks

| # | Task | Files | Acceptance |
|---|------|-------|-----------|
| 7.1 | Add new paths to OpenAPI | `docs/api/paths/analytics.yaml` (new or extend existing) | Documents all 5 endpoints with request/response schemas. Reuses the existing `components/schemas/common.yaml#/APIResponse`. |
| 7.2 | Add SSE channel doc | `docs/api/asyncapi-spec.yaml` | The `/realtime/sse/reports` channel + `report_completed` / `report_failed` event payloads. |
| 7.3 | Deprecation header on `/api/v1/expenses/statistics` | `internal/modules/financial/presentation/handlers/expense_handler.go` | Add `Deprecation` and `Sunset` headers per RFC 8594. Add a `Link` header pointing to the new flow. Don't remove the endpoint yet. |
| 7.4 | Update `docs/api/API_REFERENCE.md` | API Reference markdown | New section "Analytics — Agency Roll-Up Reports" with the submission/status/result/list/catalogue endpoints documented. |
| 7.5 | Update `docs/api/CHANGELOG.md` | Changelog | Entry: "Added `/api/v1/analytics/agency/*` endpoints; deprecated `/api/v1/expenses/statistics`." |
| 7.6 | Update inventory | `docs/proposals/agency/reporting/reporting-endpoint-inventory.md` | Add the 5 new endpoints to the "Reporting Module" table. Mark `/api/v1/expenses/statistics` as deprecated with a pointer to the new submission flow. |

### Acceptance Criteria

- [ ] `make api-lint` clean for the new endpoints (pre-existing issues left as-is).
- [ ] Deprecation header visible in `curl -I /api/v1/expenses/statistics`.

---

## Coordination & Fan-Out

Once the plan is approved, work fans out as follows. Strict gates:

```
Phase 0 ─────┐
             ├──► Phase 1 ──┐
             │              ├──► Phase 2 ──► Phase 3 ──► Phase 4 ──► Phase 5
             │              │                                          │
             │              └──► Phase 4 (parallel)                    │
             │                                                          │
             └──────────────────────────────────────────────────────────┘
                                                                        │
                                                                        ▼
                                                                    Phase 6
                                                                        │
                                                                        ▼
                                                                    Phase 7
```

- **Phase 0** is the gating phase — nothing else proceeds until it's merged.
- **Phase 1 + Phase 4** can run in parallel after Phase 0 (different files, different ownership). The detail aggregators in Phase 1 and the shared query functions in Phase 4 land in the same area; whoever lands second rebases on top.
- **Phase 2** depends on Phase 1's service interface.
- **Phase 3** depends on Phase 2's worker (needs the completion publish hook).
- **Phase 5** depends on Phase 2's result endpoint (once-only enforcement) but the cron is independent.
- **Phase 6** can start as soon as Phase 2's API contract is frozen — even if Phase 3's SSE isn't done, the frontend can be developed against the status-snapshot endpoint and SSE wired in last.
- **Phase 7** runs last; it documents what landed.

### Agent Assignments (post-approval)

- **`backend-api-architect`** owns Phases 0, 1, 2, 3, 4, 5, 7. Each phase is one agent dispatch with a tight scope. Phases 1 and 4 can run as concurrent agent dispatches.
- **`vue-frontend-architect`** owns Phase 6. Single dispatch once Phase 2 is merged.
- The orchestrating session (this one) verifies each agent's output against the acceptance criteria, runs the build/test commands, and updates `PROGRESS.md` after each phase.

### Tight-coordination rules

1. Each agent dispatch returns: list of files changed, test command run + result, summary of what's left.
2. The orchestrator re-runs the build/test before declaring a phase complete (memory: agents' summaries describe intent, not effect).
3. Phase complete means: tests pass + acceptance criteria checked + `PROGRESS.md` updated with the actual files changed and any deviations from plan.
4. A phase that introduced new follow-ups (TODOs, `XXX` markers) does not count complete until the follow-ups are either resolved or filed as separate issues with explicit links.

---

## Testing Strategy

### Backend

- **Unit tests** for every aggregator, validator, and service method. Run with `go test ./internal/modules/reporting/...`.
- **Integration tests** for the worker pipeline (Postgres + NATS via testcontainers, or `make test-integration`).
- **Handler tests** for HTTP layer with mocked services.
- **API tests** end-to-end against a running stack (`make test-api`).
- **Snapshot tests** for the shared SQL query functions to detect drift.

### Frontend

- **Vitest** unit tests for components and the Pinia store.
- **Playwright** E2E covering the full submit → SSE → result flow.

### Acceptance test before declaring the feature done

A scripted end-to-end run, captured as a single Playwright spec:

1. Log in as `admin@maagi-demo.com`.
2. Navigate to `/reports`.
3. Submit `renter_balances` rollup for the past year.
4. Verify the SSE-pushed `report_completed` event arrives within 30 s.
5. Click the result; verify a non-empty totals block in EN.
6. Switch language to FR; verify all labels translate (no raw keys visible).
7. Submit `expenses_by_bearer` detail in CSV format.
8. Wait for the off-session notification banner to appear.
9. Click the download link; verify a CSV downloads.
10. Re-click the same download link; verify a 410 error is shown.

---

## Rollback Plan

- **Phase 0 migration** is additive; rollback drops the new columns. Easy.
- **Phases 1–5** are additive at the API layer (new endpoints, new worker subscription). Disable the route group + stop the NATS subscriber to roll back without DB changes.
- **Phase 4 (SQL dedup refactor)** is the riskiest — it touches existing list endpoints. Mitigation: snapshot tests on the SQL output (acceptance 4.6); deploy behind a feature flag if the refactor is non-trivial.
- **Phase 6 (frontend)** can be hidden behind a route guard / feature flag until validated.

---

## Open Implementation Notes

- **Feature flag plumbing.** Existing pattern: `configs/features/feature_flags.json`. Recommend a flag `agency_rollup_reports_enabled` (default false in prod, true in dev) for the rollout. Removed once stable.
- **Permission scope.** All new endpoints require `reports:view`. If a more granular permission is needed later (e.g. `reports:submit`), add to the permission matrix and update the seed data.
- **Result-storage backend.** The codebase supports AWS S3 / Garage / MinIO / local FS via the storage abstraction. The cleanup cron must call into that abstraction, not a specific backend.
- **Currency display.** Backend stores money as JSONB `{amount, currency}`. CSV output formats amounts as integer minor units; the frontend formats them via the existing money-display utility.
- **i18n key namespace.** All new keys live under `reports.agency.*` to keep the namespace clean. Avoid mixing with existing `reports.*` keys until/unless they're consolidated.
