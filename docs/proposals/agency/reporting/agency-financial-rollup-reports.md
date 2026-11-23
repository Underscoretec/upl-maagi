# Agency-Wide Financial Roll-Up Reports

**Date:** 2026-05-08
**Status:** Shipped — code-verified 2026-08-08 (see docs/BACKLOG.md §C).
**Supersedes:** the original "baseline reconciliation reports — API" proposal in `bulk-import/legacy-migration/`. Migration baseline is now one of several use cases below.
**Companion:** [Baseline Reconciliation Reports — Script (Proposal B)](../bulk-import/legacy-migration/baseline-reconciliation-reports-script.md) — the lighter ops-script alternative still applies for short-term reconciliation needs.
**See also:** [Reporting Endpoint Inventory](./reporting-endpoint-inventory.md) — the catalog of what exists today and where the gaps are.

## Revision History

| Date | Change |
|------|--------|
| 2026-05-08 | Initial draft as "Baseline Reconciliation Reports — Proposal A" under `bulk-import/legacy-migration/`. Three sync `GET /api/v1/reports/baseline/*` endpoints scoped to migration verification. |
| 2026-05-08 | Repositioned and renamed. Moved to `agency/reporting/`. Endpoints relocated to `/api/v1/analytics/agency/*` to mimic the existing analytics handler pattern. Migration baseline became one of several listed use cases (year-end review, owner statement summary, arrears, tax filing, audit). |
| 2026-05-08 | Switched to async execution. Three sync endpoints collapsed into one `POST /api/v1/analytics/agency/reports` submission with a `report_type` discriminator (`renter_balances` / `owner_disbursements` / `expenses_by_bearer`); status + result fetched via `:job_id` siblings. Reuses existing `reporting.report_executions` persistence and the NATS-driven worker pattern from `import_event_handler.go`. |
| 2026-05-08 | Replaced status polling with SSE push. New SSE channel `GET /api/v1/realtime/sse/reports` reuses the existing realtime-module pattern (`internal/modules/realtime/handlers/sse_handler.go`) — NATS subject `analytics.report.<tenant_id>.<user_id>`. Status endpoint stays for reconnect/snapshot, but the steady-state flow is push-notification + single result fetch. WebSocket reuse considered and rejected as overkill (one-way, low-frequency, no upstream messages). |
| 2026-05-08 | Updated `rental.renter_profiles` references to `rental.renters` (table renamed in migration `20251217000001_rename_renter_profiles_to_renters.sql`). Added "Why the renter query reads `rental.*` while the owner query reads `financial.*`" subsection clarifying that `financial.renter_accounts` exists and is symmetric with `financial.owner_accounts`, and explaining that the per-period due-vs-paid concept lives in the rental module's schedule. Added open question 11 on centralizing the rent schedule into the financial schema as a separate future proposal. |
| 2026-05-08 | Added `granularity` parameter to the submission body (`rollup` default, `detail` for raw line items). Each report type now documents its detail-mode column set sourced directly from `rental.rent_payments` / `financial.owner_advances` / `financial.ledger_entries` / `financial.expenses`. CSV section split into per-mode shapes. Use cases table expanded with detail-mode rows for migration row-by-row diff, owner statement supporting line items, single-renter arrears drill-down, and per-category audit. Added open questions 12 (detail-mode JSON guardrails) and 13 (dedup detail-mode with existing list endpoints). |
| 2026-05-08 | Resolved all 13 open questions; replaced "Open Questions" section with "Decisions" + "Follow-ups". Spec'd inline-completion fast path at 3s; once-only download with 410 Gone after first fetch; 7-day result TTL; concurrent-job cap of 5 per tenant with 429 + Retry-After; off-session in-app + email notification for long-running (>3s) CSV exports; `_links` drill-down on rollup entity rows; detail-mode JSON paginated with hard `page_size` ceiling of 500. Naming kept descriptive; added a `GET /api/v1/analytics/agency/reports/catalogue` endpoint returning i18n keys (`display_name_key`, `description_key`) for frontend translation. Multi-currency assumption stated explicitly (one currency per tenant). Detail-mode SQL extracted into shared functions reused by `GET /expenses` etc. so filter semantics cannot drift. Committed deprecation of `/api/v1/expenses/statistics` as a follow-up. |
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Draft"). Evidence: `AgencyRollupHandler` + 3 report types (`agency_rollup.go:15`) + routes `reporting_routes.go:172`. Tracked in docs/BACKLOG.md §C. |

---

## Problem

Across the codebase we have:

- **Per-entity endpoints** — `GET /rental/leases/:id/payment-summary`, `GET /accounts/owners/:id/ledger`, `GET /expenses` (list-only). They show one entity at a time and require the caller to iterate.
- **Tenant-wide single-number metrics** — `GET /api/v1/analytics/financial` returns `TotalRevenue`, `TotalExpenses`, `NetProfit` for a date range. No grouping by entity.
- **Per-period reports** — `GET /api/v1/reporting/financial-report?report_type=annual` returns one row per period for the whole tenant.

Nothing in between produces an **agency-wide rollup grouped by entity AND broken down by year**, which is what the agency actually needs for:

| Use case | Today | What's needed |
|----------|-------|---------------|
| Year-end agency review | Pull every owner ledger one by one, manually pivot in Excel | One endpoint: per-owner totals × year |
| Owner statement summary across portfolio | Hit `GET /owners/:id/balance` per owner | One endpoint: per-owner balance + yearly disbursement total |
| Renter portfolio review (who owes what, how long) | Hit `GET /rental/leases/:id/payment-summary` per lease | One endpoint: per-renter due/paid/outstanding × year |
| Expense audit by bearer category | Manual SQL on `financial.expenses` | One endpoint: per-bearer expense total × year × category |
| Migration reconciliation (pre/post final-data import) | No tool — operators run ad-hoc SQL | Same endpoints with `import_job_id` filter |
| Tax filing input (year-by-year totals per owner) | Manual aggregation | Same endpoints, filtered by year |

---

## Proposed Solution

### Async, single submission endpoint

These reports can be expensive on large tenants — a multi-year, per-renter aggregation across thousands of payments is not a request you want a browser tab waiting on, and CSV exports for similar rollups can run into tens of MB. So **one async submission endpoint** dispatched by `report_type`, with sibling status + result endpoints. This mirrors the existing `POST /api/v1/reports/:id/execute` pattern (which already returns 202 with a `ReportExecutionResponse` carrying `Status`, `OutputURL`, timings, and error fields) — just without requiring a pre-saved report definition.

```
POST /api/v1/analytics/agency/reports          → 202 with { job_id, status: queued, ... }
GET  /api/v1/realtime/sse/reports              → SSE stream — pushes events as jobs complete (no polling)
GET  /api/v1/analytics/agency/reports/:job_id  → on-demand status snapshot (used on reconnect / page reload)
GET  /api/v1/analytics/agency/reports/:job_id/result → JSON or CSV result (fetched once after the SSE event)
GET  /api/v1/analytics/agency/reports          → list recent jobs for this tenant ("My reports")
```

#### Submission body

```json
{
  "report_type": "renter_balances" | "owner_disbursements" | "expenses_by_bearer",
  "granularity": "rollup" | "detail",     // optional; default "rollup"
  "format": "json" | "csv",
  "params": { /* type-specific — see "Report types" below */ }
}
```

#### Granularity modes

| Mode | Returns | Use cases |
|------|---------|-----------|
| `rollup` (default) | Per-entity totals × year, plus tenant-wide totals — the shapes documented under each report type. | Year-end review, owner statement summary, arrears overview, tax filing input, dashboard tiles. |
| `detail` | Every matching source row, no aggregation — one row per `rental.rent_payments` / `financial.owner_advances` / `financial.expenses` record. | Migration reconciliation (row-by-row diff against legacy CSVs), audit (who paid what, when), spot-checking arrears, tax-filing supporting documentation. |

Same `params` and date window apply to both modes — only the result shape changes. A typical workflow is to submit a `rollup` first to spot a number that needs explaining, then re-submit with `granularity=detail` and an additional filter (e.g. `renter_id=<id>`) to drill into the underlying rows.

**Practical constraint:** detail mode results can be large (a single year of payments can be thousands of rows). Two delivery shapes:

- `granularity=detail` + `format=csv` — the natural pairing. The worker streams the entire result to file storage; the result endpoint serves the CSV in one download. No size cap beyond the worker timeout.
- `granularity=detail` + `format=json` — paginated. The submission accepts `page` (default `1`) and `page_size` (default `50`, **hard ceiling `500`**) inside `params`. Submissions with `page_size > 500` are rejected at the validator. The result payload includes pagination metadata (`page`, `page_size`, `total_rows`, `total_pages`) alongside the `rows` array. To page through the full result, the consumer submits successive jobs with incrementing `page` values — each is a cheap query because the same SQL is run with `LIMIT/OFFSET`.

**Relationship to existing list endpoints:** detail mode largely overlaps with the existing list endpoints (`GET /expenses`, `GET /owners/advances`, etc.) — it returns the same rows under the same filters. The difference is the **delivery channel**: list endpoints are paginated JSON for interactive UI; detail mode is async (CSV export or paginated JSON job) designed for reconciliation, audit, and migration workflows. Both are kept; they serve different consumers — but the underlying query function is **shared** (see "Where the Code Lives") so filter semantics can't drift between the two paths.

#### Job lifecycle

```
                       submitted
   POST .../reports ─────────────►  queued
                                      │
                          worker picks │
                                      ▼
                                   running ──── error ──► failed (error_message persisted)
                                      │
                                      ▼
                                 completed (result_data inline if small, else result_url to S3/Garage)
```

- Status persisted in `reporting.report_executions` (existing table — already supports `Status`, `OutputPath`, `OutputURL`, `QueryTime`, `ProcessTime`, `ExportTime`, `ErrorMessage`).
- Worker is a goroutine subscribed via NATS — same pattern as `internal/modules/import/application/import_event_handler.go` (`ProcessImportJob`).
- **Inline-completion fast path:** if the worker finishes within **3 seconds** of receiving the job, the submission response short-circuits and returns `status=completed` with `result_data` inline (still ≤ 2 MB). The UI never enters the IN PROGRESS state for fast jobs.
- For longer jobs the result is written to file storage and surfaced as a presigned `result_url`.
- **Result TTL:** completed result blobs are purged from file storage **7 days** after completion (the metadata row in `reporting.report_executions` stays for audit). The TTL governs the binary blob only — the user has 7 days to download from when the job completed before the file disappears. Configurable per tenant if a customer needs a different retention window.
- **Once-only download:** the result endpoint serves the blob successfully on its first fetch, then returns `410 Gone` for subsequent requests. This avoids confusion if the underlying data has shifted between the first download and a re-download. To re-run, submit a new job.
- **Concurrent-job cap:** at most **5 in-flight jobs per tenant** (queued or running). A 6th submission while 5 are in flight returns `429 Too Many Requests` with a `Retry-After` header. The cap is per tenant, not per user.

#### Push notification via SSE (no polling)

The frontend opens a long-lived SSE connection on app load and listens for completion events — it never polls the status endpoint in steady state. The wizard / report page renders **IN PROGRESS** until the SSE event arrives, then transitions to **READY** and fetches the result.

```
GET /api/v1/realtime/sse/reports
Content-Type: text/event-stream
```

This reuses the existing realtime infrastructure in `internal/modules/realtime/handlers/sse_handler.go`. That module already exposes 8 SSE channels (`/realtime/sse/notifications`, `/realtime/sse/financial`, etc.) using the same scaffolding: NATS subscription, 25s heartbeat, standard SSE headers. Adding `StreamReports` is a ~30-line handler method following the existing pattern; the route is registered alongside the others in `realtime_routes.go`.

#### NATS subject convention

When the worker transitions a job to `completed` or `failed`, it publishes:

```
Subject: analytics.report.<tenant_id>.<user_id>
Payload:
{
  "type": "report_completed" | "report_failed",
  "job_id": "01J9...",
  "report_type": "renter_balances",
  "status": "completed",
  "completed_at": "2026-05-08T14:22:09Z",
  "duration_ms": 7421,
  "row_count": 87,
  "format": "csv",
  "result_url": "/api/v1/analytics/agency/reports/01J9.../result",
  "result_expires_at": "2026-05-15T14:22:09Z",
  "error_message": null
}
```

The `<user_id>` segment scopes the event to the submitter so other agency users don't see notifications for jobs they didn't trigger. (Optional second subject `analytics.report.<tenant_id>.*` would enable a "team feed" view if needed later — same wildcard pattern the notifications stream already uses.)

#### Frontend flow

```
   submit ──► POST /analytics/agency/reports
              ◄── 202 { job_id, status: "queued" }
              UI shows: IN PROGRESS

   (SSE channel already open from app load)
              ◄── SSE event: report_completed { job_id, result_url }
              UI shows: READY, button "Download" / "View"

   user clicks ──► GET /analytics/agency/reports/:job_id/result
                   ◄── JSON or CSV
```

#### Reconnect / page-reload behaviour

If the user reloads the page or the SSE connection drops mid-job, the frontend:

1. Reopens the SSE channel (the browser's `EventSource` reconnects automatically).
2. Hits `GET /analytics/agency/reports/:job_id` **once** to reconcile state — if the job already completed during the disconnect, the UI jumps straight to **READY**.

This single snapshot fetch on reconnect is *not* polling — there's no recurring timer. It only fires on connect/reconnect.

#### Off-session notification for long-running CSV exports

SSE only fires while the user has the app open. For jobs that exceed the inline-completion threshold (i.e. anything that took longer than 3 seconds to complete) **and** were submitted with `format=csv`, the worker also emits an in-app persistent notification + email via the existing notifications module:

- The notification carries the `job_id` and a deep-link to the result URL.
- The user can close the tab right after submitting and still see the report ready in their notification feed when they return.
- For inline-completed (< 3 s) jobs and JSON-format jobs, no off-session notification fires — these are interactive flows where the user is expected to be watching.

Implementation: when the worker transitions a job to `completed` and it qualifies (over-threshold + CSV), it publishes a domain event consumed by the notifications module's existing handler — same path used today for other in-app/email notifications.

#### Why SSE, not WebSockets

The existing realtime module has WebSocket infrastructure (`internal/modules/realtime/hub/`) that we could reuse. SSE chosen because:

- **One-way only** — server pushes status; the client never sends anything back over the same channel. Submission is a normal POST.
- **No new client lib** — `EventSource` is built into every browser; native auto-reconnect.
- **Cheaper to scale** — SSE is plain HTTP/1.1 chunked-transfer (or HTTP/2 stream). Proxy-friendly. WebSockets need sticky sessions and protocol upgrade handling.
- **Already used for similar flows** — notifications, financial updates, dashboards all use the same SSE channel pattern. Adding WS for reports would diverge from convention.

#### Submission response (202)

```json
{
  "job_id": "01J9...",
  "report_type": "renter_balances",
  "format": "csv",
  "status": "queued",
  "submitted_at": "2026-05-08T14:22:01Z",
  "submitted_by": "user_uuid",
  "params": { "start_date": "2024-01-01", "end_date": "2026-05-08" },
  "_links": {
    "self":   "/api/v1/analytics/agency/reports/01J9...",
    "result": "/api/v1/analytics/agency/reports/01J9.../result"
  }
}
```

#### Status response

```json
{
  "job_id": "01J9...",
  "report_type": "renter_balances",
  "status": "completed",
  "submitted_at": "2026-05-08T14:22:01Z",
  "started_at":   "2026-05-08T14:22:02Z",
  "completed_at": "2026-05-08T14:22:09Z",
  "duration_ms": 7421,
  "row_count": 87,
  "format": "csv",
  "result_url": "/api/v1/analytics/agency/reports/01J9.../result",
  "result_expires_at": "2026-05-15T14:22:09Z",
  "error_message": null
}
```

For `status=failed`, `result_url` is null and `error_message` carries the cause.

### Why `/analytics/agency/*` rather than `/reports/baseline/*`

- Lives next to the existing `/api/v1/analytics/{financial,property,rental,maintenance,user,comprehensive}` endpoints, which are the established pattern for tenant-wide rollups.
- The `agency` subgroup mirrors `/api/v1/dashboards/agency/expenses-kpi`, which already uses the same scoping convention.
- Keeps `/api/v1/reports/*` reserved for the saved-report-definition CRUD (current shape) and avoids confusing the migration-baseline use case as the headline.
- The migration-baseline workflow becomes a *consumer* of these endpoints (submit with `import_job_id=<job>`, `end_date=<cutoff>`), not a special path.

### Why one submission endpoint instead of three

- **Uniform job lifecycle** — status polling, result download, listing, and TTL apply identically regardless of `report_type`. One client integration covers all three.
- **Easy to add the next report** (vendor spend, tax filing, owner statement bundle) — just a new `report_type` enum value, a new validator for `params`, and a new aggregation function. No new HTTP surface.
- **Easier UI** — a "My reports" page lists all submissions in one feed without merging three endpoints.
- **Mirrors existing pattern** — `POST /api/v1/reports/:id/execute` already returns 202 with the same shape; this proposal extends that style to ad-hoc submissions.

### Relationship to existing `POST /reports/:id/execute`

The existing endpoint runs a **saved** report definition. We could lean on it by seeding three system-managed report definitions per tenant (e.g. `system:agency_renter_balances`) and pointing this proposal at it. **Not chosen** because:

- Tenant-onboarding seed adds operational coupling.
- The saved-report shape is generic (arbitrary parameters JSON, arbitrary output format) — a typed, validated submission endpoint catches bad inputs at the HTTP boundary instead of inside the executor.
- The agency rollups are a small, fixed catalogue — they don't benefit from "saving" anything.

But the underlying execution + persistence machinery should be **the same** (see "Where the Code Lives" below).

---

## Report Types

Each section below specifies one valid value of `report_type` in the submission body, the `params` schema, and the resulting payload (returned inline for `format=json` jobs, or serialized to CSV for `format=csv` jobs).

### Catalogue & i18n

The three report types are also exposed via a **catalogue endpoint** so the frontend can render a "select a report" picker without hardcoding the list:

```
GET /api/v1/analytics/agency/reports/catalogue
```

Response:

```json
{
  "report_types": [
    {
      "id": "renter_balances",
      "display_name_key": "reports.agency.renter_balances.display_name",
      "description_key": "reports.agency.renter_balances.description",
      "supported_granularities": ["rollup", "detail"],
      "supported_formats": ["json", "csv"],
      "params_schema_ref": "/api/v1/analytics/agency/reports/catalogue/renter_balances/params"
    },
    { "id": "owner_disbursements", "display_name_key": "reports.agency.owner_disbursements.display_name", ... },
    { "id": "expenses_by_bearer",  "display_name_key": "reports.agency.expenses_by_bearer.display_name",  ... }
  ]
}
```

`display_name_key` and `description_key` are i18n keys that the frontend resolves via the existing vue-i18n setup (English + French). The backend never returns localized strings — the frontend is the source of truth for translations, consistent with how the rest of the UI handles labels. Each key has entries in both `src/locales/enhanced/{en,fr}/reports.json` (or wherever the agency reports namespace lands).

The descriptive `report_type` ids (`renter_balances` etc.) are kept because there will be sibling variants under each category (e.g. `renter_payments_by_method`, `owner_disbursements_by_property`) — terser names like `renters` would force a rename when those land.

---

## Report type: `renter_balances`

Mimics `GET /rental/leases/:id/payment-summary` but agency-wide, per-renter, with a yearly breakdown.

### `params` schema

| Param | Type | Default | Notes |
|-------|------|---------|-------|
| `start_date` | date | (none — all-time) | Lower bound on `period_end` |
| `end_date` | date | today | Upper bound on `period_end` |
| `import_job_id` | uuid | (all) | Only payments from a specific import job — for migration use case |
| `source` | enum | (all) | `manual` / `import` / `api` |
| `status` | enum (multi) | (all) | `pending`, `partial`, `paid`, `overdue`, `waived` |
| `renter_id` | uuid | (all) | Single-renter drill-down |
| `min_outstanding` | int | (none) | Only return renters with outstanding ≥ this — useful for arrears reports |

### Result payload

```json
{
  "period": { "start_date": "2024-01-01", "end_date": "2026-05-08" },
  "currency": "XOF",
  "totals": {
    "total_due": 14820000,
    "total_paid": 12340000,
    "total_outstanding": 2480000,
    "renter_count": 87
  },
  "renters": [
    {
      "renter_id": "...", "renter_code": "R-A1B2C", "renter_name": "Aïssatou Diallo",
      "lease_count": 2,
      "total_due": 4320000, "total_paid": 3960000, "total_outstanding": 360000,
      "by_year": [
        { "year": 2024, "due": 1440000, "paid": 1440000, "outstanding": 0 },
        { "year": 2025, "due": 1440000, "paid": 1440000, "outstanding": 0 },
        { "year": 2026, "due": 1440000, "paid": 1080000, "outstanding": 360000 }
      ],
      "_links": {
        "renter":   "/api/v1/rental/renters/<renter_id>",
        "leases":   "/api/v1/rental/leases?renter_id=<renter_id>",
        "payments": "/api/v1/accounts/renters/<renter_id>/ledger"
      }
    }
  ]
}
```

### SQL (per-renter aggregation, executed by the worker)

```sql
SELECT
  l.tenant_user_id                          AS renter_id,
  EXTRACT(YEAR FROM rp.period_end)::int     AS year,
  SUM(rp.total_amount)                      AS due,
  SUM(rp.paid_amount)                       AS paid,
  SUM(rp.balance)                           AS outstanding
FROM rental.rent_payments rp
JOIN rental.leases l ON l.id = rp.lease_id
WHERE rp.tenant_id = $1
  AND ($2::date IS NULL OR rp.period_end >= $2)
  AND ($3::date IS NULL OR rp.period_end <= $3)
  AND ($4::uuid IS NULL OR rp.import_job_id = $4)
GROUP BY l.tenant_user_id, EXTRACT(YEAR FROM rp.period_end);
```

Service rolls into `by_year[]` per renter; handler hydrates `renter_code` and `renter_name` from `rental.renters`.

### Detail mode columns (`granularity=detail`)

One row per `rental.rent_payments` record matching `params`. Order: `renter_code, lease_id, period_end`.

| Column | Source |
|--------|--------|
| `payment_id` | `rent_payments.id` |
| `lease_id` | `rent_payments.lease_id` |
| `lease_number` | `leases.lease_number` |
| `renter_id` | `leases.tenant_user_id` |
| `renter_code` | `renters.renter_code` |
| `renter_name` | `renters.first_name` + `last_name` |
| `property_id` | `leases.property_id` |
| `unit_id` | `leases.unit_id` |
| `period_start` | `rent_payments.period_start` |
| `period_end` | `rent_payments.period_end` |
| `due_date` | `rent_payments.due_date` |
| `total_amount` | `rent_payments.total_amount` |
| `paid_amount` | `rent_payments.paid_amount` |
| `balance` | `rent_payments.balance` |
| `late_fee` | `rent_payments.late_fee` |
| `status` | `rent_payments.status` |
| `source` | `rent_payments.source` |
| `import_job_id` | `rent_payments.import_job_id` |
| `currency` | from amount JSONB |

---

## Report type: `owner_disbursements`

Mimics `GET /accounts/owners/:id/ledger` but agency-wide, per-owner, with a yearly breakdown.

### `params` schema

| Param | Type | Default | Notes |
|-------|------|---------|-------|
| `start_date` | date | (none) | Lower bound on disbursement date |
| `end_date` | date | today | Upper bound |
| `mode` | enum | `all` | `advances_only` / `ledger_only` / `all` — see "Disbursement definition" below |
| `import_job_id` | uuid | (all) | |
| `owner_id` | uuid | (all) | Single-owner drill-down |

### Result payload

```json
{
  "period": { "start_date": "2024-01-01", "end_date": "2026-05-08" },
  "currency": "XOF",
  "totals": {
    "total_disbursed": 28400000,
    "owner_count": 34
  },
  "owners": [
    {
      "owner_id": "...", "owner_code": "O-VLN-001", "owner_name": "SCI Konan Yapi",
      "property_count": 3,
      "total_disbursed": 4200000,
      "by_year": [
        { "year": 2024, "disbursed": 1800000, "advance_count": 12, "ledger_debit_count": 0 },
        { "year": 2025, "disbursed": 1800000, "advance_count": 12, "ledger_debit_count": 0 },
        { "year": 2026, "disbursed":  600000, "advance_count":  4, "ledger_debit_count": 0 }
      ],
      "_links": {
        "owner":    "/api/v1/owners/<owner_id>",
        "ledger":   "/api/v1/accounts/owners/<owner_id>/ledger",
        "advances": "/api/v1/owners/<owner_id>/advances"
      }
    }
  ]
}
```

### Disbursement definition

"Disbursement" is ambiguous — `mode` lets the caller pick:

- `advances_only` — `financial.owner_advances` rows where `status IN ('disbursed','fully_recouped')`, bucketed by `disbursed_at`. Use when reporting cash-advances-against-future-rent.
- `ledger_only` — `financial.ledger_entries` where `account_type='owner' AND entry_type IN ('debit','payment') AND source_type <> 'owner_advance_disbursement'` (avoid double counting), bucketed by `occurred_at`. Use when reporting net-rent-paid-out.
- `all` — UNION of both. Default.

### Detail mode columns (`granularity=detail`)

One row per source record. With `mode=advances_only`, every row comes from `financial.owner_advances`; with `mode=ledger_only`, from `financial.ledger_entries`; with `mode=all`, the two are unioned and the `source_table` column disambiguates. Order: `owner_code, occurred_at`.

| Column | `advances_only` source | `ledger_only` source |
|--------|------------------------|---------------------|
| `record_id` | `owner_advances.id` | `ledger_entries.id` |
| `source_table` | `owner_advances` | `ledger_entries` |
| `owner_id` | `owner_advances.owner_id` | `owner_accounts.owner_id` (via `account_id`) |
| `owner_code` | from `owners.code` | from `owners.code` |
| `owner_name` | from `owners.display_name` | from `owners.display_name` |
| `property_id` | `owner_advances.property_id` | `ledger_entries.property_id` |
| `occurred_at` | `owner_advances.disbursed_at` | `ledger_entries.occurred_at` |
| `amount` | `owner_advances.principal_amount` | `ledger_entries.amount` |
| `currency` | from amount JSONB | from amount JSONB |
| `status` | `owner_advances.status` | n/a |
| `entry_type` | n/a | `ledger_entries.entry_type` |
| `transaction_id` | `owner_advances.disbursement_transaction_id` | `ledger_entries.transaction_id` |
| `source_type` | `'owner_advance'` | `ledger_entries.source_type` |
| `source_id` | `owner_advances.id` | `ledger_entries.source_id` |
| `import_job_id` | (via `source_id` lookup) | (via `source_id` lookup) |

---

## Report type: `expenses_by_bearer`

Mimics `GET /expenses/statistics` but grouped by `(bearer_type, bearer_id)` with a yearly breakdown.

### `params` schema

| Param | Type | Default | Notes |
|-------|------|---------|-------|
| `start_date` | date | (none) | Lower bound on `incurred_date` |
| `end_date` | date | today | Upper bound |
| `bearer_type` | enum | (all) | `owner` / `renter` / `agency` / `passthrough` |
| `source_type` | enum | (all) | `manual` / `import` / `work_order` / `recurring` / `tax` |
| `import_job_id` | uuid | (all) | |
| `category` | string (multi) | (all) | `maintenance`, `utilities`, etc. |

### Result payload

```json
{
  "period": { "start_date": "2024-01-01", "end_date": "2026-05-08" },
  "currency": "XOF",
  "totals": {
    "total_expenses": 8420000,
    "by_bearer_type": {
      "owner":  { "amount": 5200000, "count": 142 },
      "renter": { "amount":  720000, "count":  18 },
      "agency": { "amount": 2500000, "count":  64 }
    }
  },
  "bearers": [
    {
      "bearer_type": "owner", "bearer_id": "...", "bearer_name": "SCI Konan Yapi",
      "total": 1850000,
      "by_year_and_category": [
        { "year": 2024, "category": "maintenance", "amount": 600000 },
        { "year": 2025, "category": "maintenance", "amount": 700000 },
        { "year": 2025, "category": "utilities",   "amount": 180000 },
        { "year": 2026, "category": "tax",         "amount": 370000 }
      ],
      "_links": {
        "bearer":   "/api/v1/owners/<bearer_id>",          // resolves per bearer_type: owner|renter|agency
        "expenses": "/api/v1/expenses?bearer_type=owner&bearer_id=<bearer_id>"
      }
    }
  ]
}
```

### Detail mode columns (`granularity=detail`)

One row per `financial.expenses` record matching `params`. Order: `bearer_type, bearer_label, incurred_date`.

| Column | Source |
|--------|--------|
| `expense_id` | `expenses.id` |
| `bearer_type` | `expenses.bearer_type` |
| `bearer_id` | `expenses.bearer_id` |
| `bearer_label` | `owners.code` / `renters.renter_code` / `'agency'` |
| `bearer_name` | `owners.display_name` / `renters.first_name + last_name` / `'agency'` |
| `property_id` | `expenses.property_id` |
| `vendor_id` | `expenses.vendor_id` |
| `vendor_name` | `vendors.display_name` (joined) |
| `category` | `expenses.category` |
| `description` | `expenses.description` |
| `amount` | `expenses.amount` |
| `tax_amount` | `expenses.tax_amount` |
| `total_amount` | `expenses.total_amount` |
| `currency` | from amount JSONB |
| `incurred_date` | `expenses.incurred_date` |
| `paid_date` | `expenses.paid_date` |
| `status` | `expenses.status` |
| `source_type` | `expenses.source_type` |
| `source_id` | `expenses.source_id` |
| `import_job_id` | (via `source_id` lookup when `source_type='import'`) |

---

## CSV Format

When the submission specified `format: "csv"`, the worker writes a single flat CSV to file storage (Garage / S3) and the result endpoint streams it back. The header depends on `granularity`:

### `granularity=rollup` — one shape across all three report types

```
report_kind,entity_type,entity_id,entity_code,entity_name,year,due,paid,outstanding,disbursed,expense_amount,category,bearer_type,currency,start_date,end_date
```

Empty cells for fields that don't apply. This single shape lets the agency paste all three reports into one spreadsheet for cross-cutting analysis (and for the migration use case, lets the operator diff pre/post rollup snapshots in Excel directly).

### `granularity=detail` — one shape per report type

Each report type's "Detail mode columns" table above defines the CSV header for that type. The shapes intentionally differ — a renter-payment row and an expense row don't share enough columns to flatten cleanly. Consumers that mix detail exports across types should treat them as separate sheets.

---

## Where the Code Lives

Mirrors the existing async report-execution structure:

| Layer | File | Existing precedent |
|-------|------|---------------------|
| Handler | `internal/modules/reporting/api/handlers/agency_rollup_handler.go` (new) — `SubmitJob`, `GetJob`, `GetResult`, `ListJobs` | `report_handler.go` (`ExecuteReport`, `GetReportExecution`, `ListReportExecutions`) |
| Submission DTO | `internal/modules/reporting/api/dto/agency_rollup_request.go` (new) — typed `report_type` discriminator + per-type `params` validators | `ExecuteReportRequest` |
| Service | `internal/modules/reporting/application/services/agency_rollup_service.go` (new) — accepts a `SubmitAgencyRollupCommand`, persists a `ReportExecution`, emits a NATS event | `report_service.go` (`ExecuteReport`) |
| Worker | `internal/modules/reporting/application/handlers/agency_rollup_event_handler.go` (new) — subscribed to `reporting.agency_rollup.requested`, runs SQL, writes result inline or to file storage, transitions execution status, publishes `analytics.report.<tenant>.<user>` on completion/failure | `import/application/import_event_handler.go` (`ProcessImportJob`) |
| Detail-mode query functions | Extract the SQL-building logic for renter payments / owner advances / expenses into shared functions used by **both** the worker (detail mode) and the existing list handlers (`GET /expenses`, `GET /owners/advances`, etc.). Filter semantics stay identical across the two delivery channels. | — |
| Concurrent-job gate | Submission handler counts in-flight jobs (`status IN ('queued','running')`) for the tenant; rejects with `429` + `Retry-After` if ≥ 5 | — |
| Off-session notification handler | When the worker completes a job that took > 3 s **and** has `format=csv`, publish a domain event consumed by the existing notifications module to fire in-app + email | Existing notifications module |
| Result download once-only enforcement | The result endpoint marks the row as downloaded on first successful fetch and returns `410 Gone` thereafter | — |
| Result-blob TTL cleanup | Scheduled job (cron) purges blobs from file storage 7 days after `completed_at`; row stays for audit | — |
| Catalogue endpoint | `GET /api/v1/analytics/agency/reports/catalogue` returns the static list of `report_type`s with i18n keys for display name/description | — |
| SSE handler | `internal/modules/realtime/handlers/sse_handler.go` — add `StreamReports` method (~30 lines, mirrors `StreamNotifications` / `StreamFinancialUpdates`); register `GET /api/v1/realtime/sse/reports` in `realtime_routes.go` next to the other 8 channels | Existing `StreamNotifications` (`sse_handler.go:86`), `StreamFinancialUpdates` |
| Domain types | `internal/modules/reporting/domain/agency_rollup.go` (new) — `AgencyRenterBalanceRollup`, `AgencyOwnerDisbursementRollup`, `AgencyExpenseBearerRollup` | `aggregation.go` (`FinancialMetrics`, `RentalMetrics`) |
| Persistence | Reuse `reporting.report_executions` (existing) — already has `Status`, `OutputPath`, `OutputURL`, `QueryTime`, `ProcessTime`, `ExportTime`, `ErrorMessage`, `Parameters` (JSONB), `Filters` (JSONB) fields | — |
| Result storage | Reuse the file-storage abstraction for CSV blobs; presigned URLs for download | Already used for invoice PDFs, statements |
| Routes | Add to existing `analytics` group in `reporting_routes.go:117-131` (sub-group `analytics.Group("/agency")`) | Same group as `/analytics/financial` |
| CSV writer | Reuse the streaming pattern from `ExportRentersCSV` (`renter_handler.go`) — but write to storage rather than streaming to the client | — |
| Authz | `RequirePermission("reports", "view")` for submit/status/list; same for `result` (no separate permission needed since result inherits from job) | `financial_routes.go:100-102` |
| Result TTL cleanup | Existing or new scheduled job (cron) to purge expired result blobs and mark executions `result_expired` | — |

No new tables. The existing `reporting.report_executions` table already carries every field we need (`Parameters` and `Filters` JSONB columns hold the submission params; `OutputURL`/`OutputPath` carry the result location; `Status`, `StartedAt`, `CompletedAt`, `ErrorMessage` cover the lifecycle).

---

## Underlying Tables

| Table | Columns Used |
|-------|--------------|
| `rental.rent_payments` | `lease_id`, `period_end`, `total_amount`, `paid_amount`, `balance`, `status`, `source`, `import_job_id`, `tenant_id` |
| `rental.leases` | `id`, `tenant_user_id` |
| `rental.renters` | `id`, `renter_code`, `first_name`, `last_name` |
| `financial.owner_advances` | `owner_id`, `principal_amount` (JSONB), `disbursed_at`, `status` |
| `financial.ledger_entries` | `account_id`, `account_type`, `entry_type`, `amount` (JSONB), `occurred_at`, `source_type` |
| `financial.owner_accounts` | `owner_id`, `tenant_id` |
| `owner.owners` | `id`, `code`, `display_name` (or `company_name` / `first_name` + `last_name`) |
| `financial.expenses` | `bearer_type`, `bearer_id`, `total_amount` (JSONB), `incurred_date`, `category`, `source_type`, `tenant_id` |

Recommended index for performance on large tenants (cheap, additive):

```sql
CREATE INDEX IF NOT EXISTS idx_rent_payments_tenant_period
  ON rental.rent_payments(tenant_id, period_end);
```

**Single-currency assumption:** every tenant operates in one currency (XOF for production agencies). The `currency` field is returned for clarity and future-proofing but the rollup never mixes currencies inside a single response. If a multi-currency tenant ever exists, this proposal does not handle it — a separate effort would be needed to add per-currency totals.

### Why the renter query reads `rental.*` while the owner query reads `financial.*`

This looks asymmetric on the surface but reflects a real domain difference, not an oversight:

| Concern | Owner side | Renter side |
|---------|-----------|-------------|
| Operational schedule (per-period due/paid) | None — owners don't have "due dates"; cash flows when rent is collected | `rental.rent_payments` — one row per `(lease, period_end)` with `total_amount`, `paid_amount`, `balance`, `status`, owned by the rental module as part of the lease lifecycle |
| Financial accounting (running balance, status) | `financial.owner_accounts` (balance) + `financial.ledger_entries` (account_type='owner') | `financial.renter_accounts` (balance, status: `current` / `in_arrears` / `settling` / …) + `financial.ledger_entries` (account_type='renter') |
| Cash flow events | `financial.owner_advances` + ledger debits | Ledger payment entries; `rental.rent_payments.paid_amount` updated on collection |

**`financial.renter_accounts` does exist** (`internal/modules/financial/domain/renter_account.go:99`) and is fully symmetric with `financial.owner_accounts`. The reason `renter_balances` queries `rental.rent_payments` instead is that the report wants **per-period due-vs-paid**, which is the rent schedule — a lease-lifecycle concept, not a financial-accounting concept. Reconstructing "what was due in period X" from `financial.ledger_entries` would require reaggregating charge entries, and `period_end` isn't a first-class field on ledger rows.

**Alternative source (rejected for v1):** query `financial.ledger_entries` where `account_type='renter'`, bucket by `EXTRACT(YEAR FROM occurred_at)`. Trade-off — gains schema symmetry, loses the per-period due/paid distinction the agency actually wants in this report. Centralizing the rent schedule into `financial.*` was explicitly considered and rejected (see "Decisions" §11).

---

## Use Cases (the "not just baseline" framing)

Each row submits to `POST /api/v1/analytics/agency/reports` with the listed `report_type` + `granularity` + `params`, then waits for the SSE completion event and downloads via `_links.result`.

| Use case | `report_type` | `granularity` | Notable `params` |
|----------|---------------|---------------|------------------|
| Migration baseline rollup (pre Stage 2) | All three | `rollup` | `import_job_id=<job>`, `end_date=<cutoff>` |
| Migration row-by-row diff vs legacy CSV | All three | `detail` | `import_job_id=<job>`, `format=csv` |
| Migration verification (post Stage 2) | All three | `rollup` | `end_date=<cutoff>` |
| Year-end agency review | All three | `rollup` | `start_date=YYYY-01-01`, `end_date=YYYY-12-31`, `format=csv` |
| Owner annual statement summary | `owner_disbursements` | `rollup` | `owner_id=<id>`, full year window |
| Owner statement supporting line items | `owner_disbursements` | `detail` | `owner_id=<id>`, full year window, `format=csv` |
| Arrears chase list | `renter_balances` | `rollup` | `min_outstanding=1`, `status=overdue,partial` |
| Drill into one renter's overdue periods | `renter_balances` | `detail` | `renter_id=<id>`, `status=overdue,partial` |
| Tax filing input (per owner per year) | `owner_disbursements` | `rollup` + `detail` | Year window per filing period, `format=csv` |
| Audit — who paid for what (totals) | `expenses_by_bearer` | `rollup` | All bearer types, filter by `category` |
| Audit — every expense in a category | `expenses_by_bearer` | `detail` | `category=maintenance`, `format=csv` |
| Vendor spend by year (future) | `vendor_spend` (new enum value, not in v1) | — | — |

The migration verification checklist in `migration-overview.md` §6 still applies — it just submits jobs against this endpoint instead of pulling new baseline-specific routes.

---

## Pros / Cons (vs. sync-per-type endpoints)

### Pros

- **One feature serves many needs** — migration is one consumer; year-end reviews, audits, tax prep, owner statements are all the same shape.
- **One client integration covers all report types** — submit / SSE-listen / download flow is identical regardless of `report_type`. Adding a new report type is enum + validator + aggregation function, no new HTTP surface.
- **No polling** — SSE pushes the completion event; the frontend transitions IN PROGRESS → READY on receipt and fetches the result once. The status snapshot endpoint is only hit on reconnect.
- **No browser-tab timeouts** — large-tenant rollups and multi-MB CSVs are not bound to the request lifetime.
- **Reuses existing async-job machinery** — same persistence (`reporting.report_executions`), same NATS-driven worker pattern (mirrors `import_event_handler.go`), same SSE infrastructure (`internal/modules/realtime/handlers/sse_handler.go`), same file-storage abstraction. Not a new architectural concept.
- **Status + retry visible in UI** — failed jobs surface `error_message`; users can resubmit with adjusted params without engineering involvement.
- **No schema change** — additive index only; existing `report_executions` table already carries every needed field.
- **Consistent authz** — `reports:view` permission already exists and is wired across the financial reporting routes.
- **Discoverable** — lives in the same `/api/v1/analytics/*` namespace product/UX already documents.
- **CSV in the same shape** — lets agency users self-serve through Excel without engineering involvement.

### Cons

- **Async overhead for trivially small tenants** — for a 5-renter agency, the submit-then-await-SSE flow adds latency over a synchronous endpoint. Mitigation: the **3-second inline-completion fast path** short-circuits the submission and returns `status=completed` with `result_data` inline — UI never enters the IN PROGRESS state. Trivial tenants effectively see synchronous behaviour.
- **SSE connection required for instant feedback** — if the client environment blocks long-lived HTTP (some corporate proxies), SSE events won't arrive. Mitigation: the status snapshot endpoint stays available; UI can fall back to a slow poll (e.g. every 30s) only after detecting SSE failure.
- **"Disbursement" definition** — needs the `mode` param to disambiguate; could trip up callers. Mitigation: default `mode=all` returns the union and clearly labels source counts.
- **Cardinality on very big tenants** — a tenant with 10,000 renters × 5 years = 50,000 rows in the result. Mitigation: the worker writes large results to file storage as CSV; JSON results paginate with hard `page_size` ceiling of 500.
- **Result storage cost** — completed CSV blobs accumulate. Mitigation: 7-day TTL cleanup job; once-only download closes the loop further.

---

## Decisions

All open questions from earlier revisions have been resolved. Snapshot of decisions in effect:

| # | Topic | Decision |
|---|-------|----------|
| 1 | Inline-completion threshold | **3 seconds.** Jobs that finish within 3 s of pickup return inline; longer jobs go async with SSE notification. |
| 2 | Result TTL | **7 days** from `completed_at`. Governs the binary blob in file storage; the metadata row in `reporting.report_executions` stays for audit. Configurable per tenant if a customer asks. |
| 3 | Re-downloadable results | **Once-only.** First successful fetch of `/result` succeeds; subsequent fetches return `410 Gone`. Re-running a report is a fresh submission. |
| 4 | Off-session notifications | **Yes for long-running CSV exports.** Jobs that exceeded the 3 s threshold AND used `format=csv` fire an in-app notification + email via the existing notifications module. Inline-completed jobs and JSON-format jobs do not. |
| 5 | Cancellation | **No.** No `DELETE` endpoint in v1. Jobs run to completion or failure. |
| 6 | Multi-currency tenants | **No.** One currency per tenant (XOF). Stated as a design assumption in "Underlying Tables". |
| 7 | Drill-down links | **Yes** (cheap to add). Each rollup entity row includes `_links` pointing to the per-entity endpoints for renter / owner / bearer drill-downs. |
| 8 | Naming | **Keep descriptive ids** (`renter_balances`, `owner_disbursements`, `expenses_by_bearer`) since variants under each category are coming. Frontend renders **i18n display names** resolved from `display_name_key` returned by the catalogue endpoint. |
| 9 | Deprecate `/api/v1/expenses/statistics` | **Yes** — once `expenses_by_bearer` is shipped, mark the legacy endpoint deprecated and remove on a later release. Tracked under "Follow-ups". |
| 10 | Concurrent-job cap per tenant | **Yes — 5 in-flight jobs.** 6th submission gets `429 Too Many Requests` + `Retry-After`. |
| 11 | Centralize rent schedule into `financial` schema | **No.** `rental.rent_payments` stays in the rental module. `renter_balances` continues to read from `rental.*`; the architectural rationale is in "Why the renter query reads `rental.*` …". |
| 12 | Detail-mode JSON guardrails | **Pagination with hard ceiling.** `granularity=detail` + `format=json` accepts `page` (default 1) and `page_size` (default 50, max 500). Submissions with `page_size > 500` rejected at the validator. |
| 13 | Detail-mode dedup with existing list endpoints | **Yes.** Extract the SQL-building logic into shared functions used by both the detail-mode worker and the existing list handlers (`GET /expenses`, `GET /owners/advances`, etc.) so filter semantics can't drift. |

## Follow-ups (out of scope for this proposal but committed)

- **Deprecate `/api/v1/expenses/statistics`** once `expenses_by_bearer` ships. Add a deprecation header on the legacy endpoint pointing to the new submission flow; remove on a later release.
- **Track sibling report variants** (e.g. `renter_payments_by_method`, `owner_disbursements_by_property`) for v2. The descriptive `report_type` ids leave room for these.
- **Centralize rent schedule into `financial` schema** — explicitly *not* doing this; if revisited later, lives under `docs/proposals/agency/financial/`.
