# Async Job Endpoints — Audit & Consolidation

**Date:** 2026-08-07
**Status:** Mostly shipped — PR-1 (#614) + API-spec sync (#615) + per-domain convergence all landed; **only the unified `/jobs` read façade remains parked** behind the authz-engine eval. See Revision History + §Convergence.
**Related:**
- Backlog B15 ("API endpoint explosion")
- [`rest_api_review_and_optimization_recommendations.md`](./rest_api_review_and_optimization_recommendations.md)
- [`patch-on-action-migration-tenant-admin-actions.md`](./patch-on-action-migration-tenant-admin-actions.md) (no-action-verbs precedent — relevant to the import ledger sub-actions)
- `scripts/legacy-migrate/reimport.sh` (already had to hard-code the `data.job` nesting quirk — see §Inconsistencies #3)

**Severity:** P3 — three independent async-job subsystems with divergent contracts. No single blast radius, but the drift already cost real debugging time (reimport poller + `importApi.getJobStatus` both broke on the response-shape mismatch).

## Revision History

| Date       | Change |
|------------|--------|
| 2026-08-07 | Initial audit. Catalogued all three async-job families (import, OCR, reporting rollup) + the synchronous "bulk" ops, documented return codes / response shapes / inconsistencies, and proposed a unified async-Job contract with a low-risk quick-win path. |
| 2026-08-07 | Revised Target shape to **domain-scoped creates + unified `/jobs` read façade** (Option B) after evaluating a single `POST /jobs` with `type` in the body. Added a Pros & cons section comparing both layouts. |
| 2026-08-09 | Completed the audit against the *registered* route set: added the 3 template read endpoints (previously omitted); clarified `GET /imports/jobs/:id/report` is the reference flat shape and the `column`↔`field` mismatch that breaks the CSV download. Corrected the OCR sync path (`POST /ocr/extract`, **not** `extract-sync`) and noted the dead `sync:true` body flag on `POST /ocr/jobs`. Expanded the rollout into a per-change **Backend / Frontend / API-spec + deprecation** matrix, and **bundled the inline-error-display + CSV fix** into the first contained PR. |
| 2026-08-09 | **PR-1 shipped** (#614): flattened import status, paginated the list, deleted the dead v1 BE handler, inline import errors + CSV fix. **API-spec sync shipped** (#615, openapi v1.24.0). |
| 2026-08-09 | **Convergence shipped** (everything except the unified `/jobs` façade): OCR always-202 (dropped dead sync flag); import ledger `PATCH /imports/jobs/:id {action}` dispatcher (verb routes deprecated); reporting roll-up moved to `/reporting/jobs` (old path deprecated) + always-202 with body-signalled `inlined`; deleted the dead FE v1 client (`import.service.ts`/`useImport.ts`), onboarding import migrated to v2; status vocab documented. **Only the unified `/jobs` read façade remains parked** behind the authz-engine eval. |
| 2026-09-04 | **Code re-verification (no code change).** Convergence confirmed shipped: `/reporting/jobs` canonical with `/analytics/agency/reports` deprecated alias (`reporting_routes.go:192,204-206`, `rollupDeprecationHeaders`); OCR `POST /ocr/jobs` (async) + `POST /ocr/extract` (sync) (`ocr_routes.go:27-28`); import ledger `PATCH /imports/jobs/:id {action}` dispatcher live. **Two follow-ups still open:** (1) the cross-domain `/jobs` read façade remains parked behind the authz-engine eval (needs in-handler per-domain read authz + tenant-scoped List/Cancel added to OCR — `ocr/service.go GetJob` takes no tenant arg); (2) **the deprecated job aliases are due for 410 on `Sunset: 2026-10-01`** (import `post-ledger`/`skip-ledger`, `/analytics/agency/reports*`) — not yet elapsed. Tracked in `docs/BACKLOG.md` §A. |

---

## Scope

MAAGI has grown **three separate async-job subsystems**, each of which independently reinvents *create / status / list / cancel / result*, its own status vocabulary, and its own response DTO. There is no shared "job" abstraction. This audit catalogues them, records the concrete inconsistencies, and proposes a single contract they can converge on.

Synchronous "bulk" mutation endpoints (no job entity, no polling) are listed separately for contrast — they are **not** in scope for the job contract but are noted where they blur the line (the synchronous import endpoints).

## Audit — async job endpoints by family

| Family | Method · Path | Purpose | Sync/Async | Success code | Response shape |
|---|---|---|---|---|---|
| **Import** | `POST /imports/jobs` | create | **async** (NATS) | **202** | `data.job{…}` + `polling_url` |
| Import | `GET /imports/jobs/:id` | status | read | 200 | **`data.job{…}`** (nested) |
| Import | `GET /imports/jobs` | list | read | 200 | `data.jobs[]` + pagination |
| Import | `DELETE /imports/jobs/:id` | cancel | — | **204** | empty |
| Import | `GET /imports/jobs/:id/report` | errors/preview | read | 200 | `data{errors,summary,preview}` |
| Import | `POST /imports/jobs/:id/post-ledger` | ledger post | sync | 200 | `data{result}` |
| Import | `PATCH /imports/jobs/:id/skip-ledger` | ledger skip | sync | 200 | `data{result}` |
| Import | `GET /imports/jobs/:id/ledger-status` | ledger status | read | 200 | `data{summary}` |
| Import *(specialized, sync)* | `POST /imports/owners-properties` · `owners-renters` · `owners` · `migration` | combined imports | **sync (in-request)** | 200 | ad-hoc |
| Import *(admin, sync)* | `POST /imports/post-pending-payments` | drain pending | sync | 200 | ad-hoc |
| Import *(templates, read — out of scope)* | `GET /imports/templates` · `/templates/:entity_type` · `/templates/:entity_type/download` | template metadata / CSV download | read | 200 | `data` / file |
| **OCR** | `POST /ocr/jobs` | submit | **async 202 *or* sync 200** (dual) | 202 / 200 | `data = jobToResponse` |
| OCR | `GET /ocr/jobs/:id` | status | read | 200 | `data = jobToResponse` |
| **Reporting** | `POST /agency/reports` | submit rollup | **async 202 *or* sync 200** (dual) | 202 / 200 | `data = DTO` |
| Reporting | `GET /agency/reports` | list | read | 200 | `data = list DTO` |
| Reporting | `GET /agency/reports/:job_id` | status | read | 200 | `data = DTO` (**flat**) |
| Reporting | `GET /agency/reports/:job_id/result` | result | read | 200 | `data = ResultData` |
| Reporting | `DELETE /agency/reports/:job_id` | delete | — | **204** | empty |
| Reporting | `GET /agency/reports/catalogue` | catalogue | read | 200 | `data = catalogue` |

### Not jobs — synchronous batch mutations (for contrast, out of scope)

No job entity, no polling; processed in-request and returned 200/201:
`POST /rental/documents/bulk/rent-receipts`, `/rental/documents/bulk/lease-renewals`,
`POST /rental/leases/bulk/status`, `POST /financial/.../ledger/batch`,
`POST /properties/:id/units/bulk`, `POST /tax/declarations/bulk-delete`,
`POST /role-assignments/bulk`, `POST /health/metrics/batch`.

### Dead code

The legacy `import_handler.go` (singular `/api/v1/import/validate`, `/execute`, `/jobs/:id`, …) is **not mounted** — superseded by `import_handler_v2.go`. It still uses a different verb set. Candidate for deletion.

## Inconsistencies (the "why consolidate")

1. **Three parallel job subsystems, no shared abstraction.** Each reimplements create/status/list/cancel/result, its own status enum, and its own DTO.
2. **Resource naming diverges.** `/imports/jobs` and `/ocr/jobs` live under `/jobs`; reporting jobs live at `/agency/reports` — no `/jobs` segment.
3. **Response shape diverges — and this already bit us.** Import *status* nests under `data.job`; import *list* uses `data.jobs`; reporting status is **flat** `data`; OCR uses `jobToResponse`. The nesting mismatch is exactly what broke `reimport.sh`'s poller (it now hard-codes `data.job.status`) and `importApi.getJobStatus` (which reads flat `data.*`).
4. **Dual-code create (202 *or* 200).** OCR `SubmitJob` and reporting `SubmitJob` return **200** when they can compute an inline/cached result and **202** when queued — on the *same* endpoint. Every caller must branch on the status code. Import always returns 202.
5. **Async/sync split inside import.** The generic `/imports/jobs` is async and job-tracked, but `/imports/owners-properties | owners-renters | owners | migration` run synchronously in-request and are **not** job-tracked (no history row, no polling, no cancel).
6. **Feature-parity gaps.** OCR has no list and no cancel; import has report + ledger sub-actions; reporting has result + catalogue. No common contract to hold them to.
7. **Ledger sub-actions are action-verb routes.** `POST /imports/jobs/:id/post-ledger` and `PATCH …/skip-ledger` violate the [no-action-verbs-in-URLs](../../../CLAUDE-API-GUIDELINES.md) rule — candidates for a single `PATCH /imports/jobs/:id { action }` dispatcher (same pattern as the tenant-admin migration).

## Target shape — one shared async-Job contract

The recommended layout **splits create (writes) from status/list (reads)**: domain-scoped creates keep per-domain authz middleware and payload shapes, while a single read façade gives the FE and scripts one polling surface. Job IDs are globally-unique UUIDs, so `GET /jobs/:id` can resolve the owning domain internally.

```
# Create — domain-scoped (different permissions + payloads per domain)
POST   /imports/jobs           → 202 + Location/polling_url, multipart file, returns a Job
POST   /ocr/jobs               → 202, image/file, returns a Job
POST   /reporting/jobs         → 202, JSON params, returns a Job

# Read / cancel — unified façade (one shape, all job types)
GET    /jobs/:id               → 200, Job (single, FLAT: data = {id, type, status, …})
GET    /jobs?type=&status=     → 200, { jobs: [...], pagination }
DELETE /jobs/:id               → 204, cancel
GET    /jobs/:id/result        → 200, unified result payload
```

- **Shared contract regardless of path.** One `Job` DTO + one status enum: `pending | validating | processing | completed | completed_with_errors | failed | cancelled`. Single, **flat** response shape (`data = {id, type, status, counts, …}`) backed by a shared jobs service/registry — this is ~90% of the benefit and is path-independent.
- **Creates stay domain-scoped** — see the pros/cons below for why a single `POST /jobs` was rejected.
- **Reads/cancel move to a unified `/jobs` façade** — one poll shape for the FE and `reimport.sh`; `?type=` / `?status=` filters on the list.
- **Move reporting create under `/reporting/jobs`** so it matches import + OCR (today it lives at `/agency/reports`).
- **Kill the dual 202/200.** Always 202 + a Job record; if a result is instantly ready, the Job returns `completed` immediately. For OCR's genuinely-synchronous path, keep the separate explicit **`POST /ocr/extract`** (already exists; used by cheque validation in `ChequePaymentFields.vue`) rather than overloading the create endpoint's status code. Note the `sync:true` **body flag** on `POST /ocr/jobs` is **dead** — no caller sets it (sync goes through `/ocr/extract`), so "always 202 on `/ocr/jobs`" just deletes dead code. *(`/ocr/extract`, not `/ocr/jobs/sync`: a sync extraction returns its result inline, creates no resource, and has nothing to poll or cancel — it is not a job, so it should not live under `/jobs`.)*
- **`GET /imports/jobs/:id/report` is the reference shape.** It already returns a flat `data{ errors, summary, preview }` — the shape status/list should converge to. Keep it (façade form: `GET /jobs/:id/report`). Its error entries use `{ row, column, message, value }`; the FE `downloadErrors`/inline table expect `{ row, field, value, message, code }` — this `column`↔`field` (+ absent `code`) mismatch is why the CSV download is broken in the new Data Management tab. Normalize on read.
- **Fold the synchronous import endpoints** (`owners-properties`, `migration`, …) into the async job model, or relabel them clearly as non-job sync ops so the "some imports are jobs, some aren't" surprise goes away.
- **Ledger sub-actions →** `PATCH /imports/jobs/:id { action: post-ledger | skip-ledger }`; keep `GET …/ledger-status`.
- **Delete** the dead legacy import handler.

## Pros & cons — single `POST /jobs` (type in body) vs domain-scoped creates

The tempting maximal consolidation is one endpoint, `POST /jobs`, with the domain as a `type` field in the body. We evaluated it and **rejected it for creates, adopted it for reads.**

### Option A — single `/jobs` for everything (type in body)

**Pros**
- One route, one handler, one polling URL — the cleanest "consolidation" on paper.
- Trivially uniform for callers: same path for every job type.
- New job types need no new route — just a new `type` value.

**Cons**
- **Authz can't be gated at the route.** Each domain requires different permissions (import → `tenant.bulk_import`, reporting → reporting perms, OCR → its own). MAAGI enforces authz with route-group middleware; a single route forces per-`type` permission checks *inside* the handler — the opposite of our route-allowlist convention, and easy to get wrong.
- **Payloads are fundamentally different.** Import is `multipart/form-data` (file), OCR is an image/file, reporting is JSON params. One endpoint discriminating multipart-vs-JSON on a `type` field is awkward to implement and to express in OpenAPI.
- **Cross-module coupling.** Import/OCR/reporting are separate DDD modules with separate bootstrap + route registration. A single create route needs a central dispatcher reaching into all three — coupling the module boundaries were designed to prevent.
- **Harder to evolve independently.** A per-type quirk (e.g. import's ledger sub-actions) has to be special-cased in the shared handler.

### Option B — domain-scoped creates + unified read façade (recommended)

**Pros**
- **Authz stays declarative** — each `POST /{domain}/jobs` keeps its own route-group middleware and permission set.
- **Payloads stay honest** — multipart where it's a file, JSON where it's params; clean OpenAPI per endpoint.
- **Module boundaries intact** — each module owns its create route; no central create dispatcher.
- **Callers still get one poll surface** — `GET /jobs/:id`, `GET /jobs`, `DELETE /jobs/:id` are unified, which is the part the FE and scripts actually consume.
- **Shared DTO/status/codes** deliver the bulk of the consolidation value without collapsing the path.

**Cons**
- Slightly less "pure" — creates remain three paths, not one.
- The unified read façade needs a **cross-domain job lookup** (resolve `:id` → owning domain). Cheap given UUID job IDs + a small registry, but it is one shared component to build and to tenant-scope correctly.
- List authz must be enforced in-handler (filter to job types the caller may see) rather than at the route — the one place Option B still needs per-type checks, but read-only and lower-risk than gating writes.

**Verdict:** Option B. It captures the real wins (uniform DTO/status/codes + a single read/poll surface) while keeping writes aligned with the codebase's authz, payload, and module conventions.

## Rollout — quick wins first

Low-risk, high-value, no contract redesign required. **PR-1 (contained)** bundles the response-shape cleanup, the dead-code delete, and the inline-error display + CSV fix — every row lists Backend / Frontend / API-spec so nothing is a backend-only half-change:

| # | Change | Backend | Frontend | API spec + deprecation |
|---|---|---|---|---|
| 1 | **Flatten import status** `data.job{…}` → `data{…}` | `GetImportJob` (`import_handler_v2.go`) | `importApi.getJobStatus`; `scripts/legacy-migrate/reimport.sh` `poll_job` | swaggo `@Success` on `/imports/jobs/:id`; regen `docs/api/openapi.yaml` + `docs/swagger.json`. *Same-repo response-shape change; no external consumer → change in place, no Sunset window.* |
| 2 | **Normalize list** → `data.items` via `SendPaginatedResponse` (drop hand-rolled `data.jobs[]`) | `ListImportJobs` | `importApi.listJobs` (read `data.items`/`data.total`) | swaggo `@Success` on `/imports/jobs`; regen specs |
| 3 | **Delete dead v1 handler** `import_handler.go` | remove file (unregistered) | grep-confirm no v1 caller (`/import/validate`, `/execute`) | none — no live route; strip any stale swaggo annotations |
| 4 | **Inline error display + CSV fix** | reuse `GET /imports/jobs/:id/report` (normalize `column`→`field`, drop phantom `code` on the FE mapping) | error table in `ImportProgress.vue` (shown in the Data Management detail modal); regenerate CSV from the same fetched `report.errors` — fixes the broken **Download Error Report** button | none |

> Dry-run/validate note: there is **no** standalone validate endpoint — dry-run is `POST /imports/jobs` with `dry_run=true` (surfaced as `data.preview` on `/report`). Deleting the BE v1 handler loses nothing (its `ValidateCSV` was the old standalone validate and its routes were never mounted).
>
> **Follow-up (out of PR-1 scope):** a second, dead FE client `frontend/maagi-ui/src/services/import.service.ts` (used by `composables/useImport.ts`) still calls the **singular** `/import/*` routes (`/import/validate`, `/import/execute`, `/import/jobs/:id/report/download`, …) — none of which are registered, so those calls already 404 today. This is pre-existing and independent of deleting the BE v1 handler; the FE should be consolidated onto `importApi.ts` (`/imports/*`). Tracked as a separate FE cleanup.

Also part of PR-1 output: **document the shared status vocabulary** (`pending | validating | processing | completed | completed_with_errors | failed | cancelled`) so new job types adopt it rather than inventing a fourth.

### Convergence — SHIPPED (everything except the unified `/jobs` façade)

The per-domain convergence landed without introducing the new cross-domain route group:

- **OCR** `POST /ocr/jobs` is always **202** — the dead `sync:true` body flag is gone (sync stays on `POST /ocr/extract`).
- **Import** ledger actions go through **`PATCH /imports/jobs/:id { action: post-ledger | skip-ledger }`**; the old `POST …/post-ledger` + `PATCH …/skip-ledger` remain as deprecated aliases (Deprecation/Sunset 2026-10-01 headers).
- **Reporting** agency roll-up moved to the canonical **`/reporting/jobs`** namespace (submit/list/get/result/delete/catalogue); `/analytics/agency/reports` stays as a deprecated alias with the headers. `SubmitJob` is always **202** — the inline fast path is signalled in the body (`inlined:true` + `status:completed` + embedded `result_data`), not the status code.
- **FE dead-client removal**: the singular `/import/*` v1 chain (`import.service.ts` ← `useImport.ts`) is deleted; onboarding import + `TemplateDownload` migrated onto the v2 `importApi`/`useImportStore`.
- **Status vocabulary** documented (`pending | validating | processing | completed | completed_with_errors | failed | cancelled`). Per-module enums are **not** force-aligned (that's domain churn) — the vocab is the reference for new job types and the OpenAPI enums.

Deprecated aliases follow the tenant precedent (`internal/modules/tenant/presentation/handlers/deprecation.go`): `Deprecation: true` + `Sunset` + `X-Deprecation-Message` now; `410 Gone` (`ENDPOINT_REMOVED`) a release before deletion.

### Still parked — the unified `/jobs` read façade (behind the authz-engine eval)

The one remaining piece: a single read/poll surface — `GET /jobs/:id`, `GET /jobs?type=&status=`, `DELETE /jobs/:id`, `GET /jobs/:id/result`, `GET /jobs/:id/report` — backed by a **cross-domain resolver** over the three separate stores (`import_jobs`, `ocr_jobs`, reporting rollup) and a **new `/jobs` route group with its own authz**. That new authz surface is why it's sequenced behind the pending authz-engine evaluation (so route guards aren't rebuilt twice).

## Where it lives in code

- **Import:** `internal/modules/import/interfaces/http/handlers/import_handler_v2.go`; routes in `cmd/api/bootstrap/modules/import.go`. (The dead v1 `import_handler.go` was deleted in #614.)
- **OCR:** `internal/shared/infrastructure/ocr/http/handler.go`; routes in `internal/shared/infrastructure/ocr/routes/ocr_routes.go`.
- **Reporting rollup:** `internal/modules/reporting/api/handlers/agency_rollup_handler.go`; routes in `internal/modules/reporting/api/routes/reporting_routes.go`.
- **Consumers of the divergent shapes:** `frontend/maagi-ui/src/services/importApi.ts` (`getJobStatus` / `listJobs` / `getJobReport` / `downloadErrors`); `scripts/legacy-migrate/reimport.sh` (`poll_job`).
- **Inline-error surfaces:** `frontend/maagi-ui/src/features/import/components/ImportProgress.vue` (emits `download-error-report`); `frontend/maagi-ui/src/features/settings/views/DataManagementView.vue` (`downloadErrors`, detail modal). Legacy working reference: the `/import-history` route’s view.
- **API spec:** `docs/api/openapi.yaml` (+ generated `docs/swagger.json`, `docs/swagger/swagger.json`). Deprecation helper precedent: `internal/modules/tenant/presentation/handlers/deprecation.go`.
