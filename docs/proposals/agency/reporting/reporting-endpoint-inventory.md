# Reporting Endpoint Inventory

**Date:** 2026-05-08
**Status:** Living reference — regenerate when adding/removing reporting endpoints
**Purpose:** Catalogue every HTTP endpoint that produces a report, statistic, summary, KPI, dashboard payload, analytic, aggregation, or roll-up — so we can see what exists, what overlaps, and where the gaps are before adding new endpoints.

> **How to use this document:** Before writing a new "give me totals for X" endpoint, search this file. The handler you're about to write probably has a sibling that already does ~80% of the job under a slightly different URL.

## Revision History

| Date | Change |
|------|--------|
| 2026-05-08 | Initial catalogue — ~99 reporting/analytics/aggregation endpoints across 15 modules, plus cross-cutting observations on overlaps, reusable patterns, gaps, and auth inconsistencies. |
| 2026-05-08 | Agency Roll-Up Reports landed (`/api/v1/analytics/agency/reports` × 5 + `/api/v1/realtime/sse/reports`). Reporting Module table extended; `/api/v1/expenses/statistics` marked deprecated; the "no per-entity × yearly-bucketed reports" gap moved to closed. |

---

## Summary by Module

| Module | Endpoint Count | Notes |
|--------|----:|-------|
| Reporting | 17 | Generic report/dashboard CRUD + analytics |
| Financial | 28 | Largest surface — revenue, payments, expenses, accounts, dashboards, reporting subgroup |
| Tax | 10 | Dedicated reports group; PDF statements |
| Maintenance | 8 | Dedicated reports + analytics handler |
| Owner | 9 | Per-owner financials + portfolio dashboard |
| Health | 11 | Platform-wide ops, system:admin only |
| Property | 2 | CSV export + unit stats |
| Engagement | 1 | Statistics |
| Notifications | 1 | Channel/status stats |
| Audit | 1 | Compliance report (POST) |
| Tenant | 2 | Platform onboarding metrics |
| User | 4 | Activity + security analytics |
| Messaging | 1 | Per-announcement |
| Search | 1 | Search analytics |
| Rental | 3 | Lease payment summary, renter export, payments financial summary |
| **Total** | **~99** | |

---

## Reporting Module — `internal/modules/reporting/`

The "first-class reporting" module — generic CRUD for saved reports/dashboards plus the analytics endpoints.

| Route | Handler:line | Scope | Time | Grouping | Output | Permission |
|-------|--------------|-------|------|----------|--------|------------|
| `GET /api/v1/reporting/kpi-dashboard` | `api/handlers/kpi_handler.go:34` | tenant | none | by entity type (owner/property/renter) | JSON | `reports:view` |
| `POST/GET /api/v1/reports` | `api/handlers/report_handler.go` | tenant | n/a | n/a | JSON | `reports:view` |
| `GET/PUT/DELETE /api/v1/reports/:id` | `api/handlers/report_handler.go` | tenant | n/a | n/a | JSON | `reports:view` |
| `POST /api/v1/reports/:id/execute` | `api/handlers/report_handler.go` | tenant | varies by config | varies | JSON | `reports:view` |
| `GET /api/v1/reports/executions` | `api/handlers/report_handler.go` | tenant | n/a | n/a | JSON | `reports:view` |
| `POST/GET /api/v1/dashboards` + CRUD | `api/handlers/dashboard_handler.go` | tenant | n/a | n/a | JSON | `reports:view` |
| `POST /api/v1/dashboards/:id/refresh` | `api/handlers/dashboard_handler.go` | tenant | n/a | n/a | JSON | `reports:view` |
| `POST/PUT/DELETE /api/v1/dashboards/:id/widgets/:widget_id` | `api/handlers/dashboard_handler.go` | tenant | n/a | n/a | JSON | `reports:view` |
| `GET /api/v1/dashboards/:id/widgets/:widget_id/data` | `api/handlers/dashboard_handler.go` | tenant | n/a | per widget | JSON | `reports:view` |
| `GET /api/v1/analytics/financial` | `api/handlers/analytics_handler.go:40` | tenant | start/end_date | none | JSON | `reports:view` |
| `GET /api/v1/analytics/property` | `api/handlers/analytics_handler.go` | tenant | start/end_date | none | JSON | `reports:view` |
| `GET /api/v1/analytics/listing` | `api/handlers/analytics_handler.go` | tenant | start/end_date | none | JSON | `reports:view` |
| `GET /api/v1/analytics/rental` | `api/handlers/analytics_handler.go` | tenant | start/end_date | none | JSON | `reports:view` |
| `GET /api/v1/analytics/maintenance` | `api/handlers/analytics_handler.go` | tenant | start/end_date | none | JSON | `reports:view` |
| `GET /api/v1/analytics/user` | `api/handlers/analytics_handler.go` | tenant | start/end_date | none | JSON | `reports:view` |
| `GET /api/v1/analytics/comprehensive` | `api/handlers/analytics_handler.go` | tenant | start/end_date | none | JSON | `reports:view` |
| `POST /api/v1/analytics/aggregate` | `api/handlers/analytics_handler.go` | tenant | varies | varies | JSON | `reports:view` |
| `POST /api/v1/analytics/agency/reports` | `api/handlers/agency_rollup_handler.go` | tenant | start/end_date in `params` | per `report_type` × year × bearer | JSON inline / CSV in storage | `reports:view` |
| `GET /api/v1/analytics/agency/reports` | `api/handlers/agency_rollup_handler.go` | tenant + per-user | n/a | paginated | JSON | `reports:view` |
| `GET /api/v1/analytics/agency/reports/:job_id` | `api/handlers/agency_rollup_handler.go` | tenant | n/a | status snapshot | JSON | `reports:view` |
| `GET /api/v1/analytics/agency/reports/:job_id/result` | `api/handlers/agency_rollup_handler.go` | tenant | n/a | once-only download (410 Gone on retry) | JSON inline / 302 → CSV | `reports:view` |
| `GET /api/v1/analytics/agency/reports/catalogue` | `api/handlers/agency_rollup_handler.go` | tenant | n/a | static catalogue with i18n keys | JSON | `reports:view` |
| `GET /api/v1/realtime/sse/reports` | `realtime/handlers/sse_handler.go:StreamReports` | tenant + per-user | live | push | text/event-stream | `realtime:read` |

**Pattern (analytics group):** handler reads `start_date`/`end_date` + tenant from context → calls service Command → returns typed Metrics struct (`FinancialMetrics`, `RentalMetrics`, etc.) → DTO. **This is the pattern to mimic** for any new agency-wide rollup.

**Agency rollup async pattern (NEW):** the `/analytics/agency/reports` endpoints follow a different pattern — async submission with NATS-driven worker, persistence in `reporting.report_executions`, 3-second inline-completion fast path, SSE push notification, once-only download with 7-day TTL. See `docs/proposals/agency/reporting/agency-financial-rollup-reports.md` for the full design.

---

## Financial Module — `internal/modules/financial/`

The largest reporting surface, split across many handlers.

| Route | Handler:line | Scope | Time | Grouping | Output | Permission |
|-------|--------------|-------|------|----------|--------|------------|
| `GET /api/v1/invoices/stats` | `presentation/handlers/invoice_handler.go` | tenant | none | by status | JSON | `financial:read` |
| `GET /api/v1/revenue/stats` | `presentation/handlers/revenue_handler.go` | tenant | none | by category | JSON | `financial:read` |
| `GET /api/v1/revenue/growth-analysis` | `presentation/handlers/revenue_handler.go` | tenant | start/end_date | by period | JSON | `reports:view` |
| `GET /api/v1/revenue/category-report` | `presentation/handlers/revenue_handler.go` | tenant | date range | by category | JSON | `reports:view` |
| `GET /api/v1/revenue/projections` | `presentation/handlers/revenue_handler.go` | tenant | future projection | by period | JSON | `reports:view` |
| `GET /api/v1/revenue/report` | `presentation/handlers/revenue_handler.go` | tenant | from/to_date | none | JSON | `financial:read` |
| `GET /api/v1/revenue/time-series` | `presentation/handlers/revenue_handler.go` | tenant | date range | by period | JSON | `financial:read` |
| `GET /api/v1/payments/stats` | `presentation/handlers/payment_handler.go` | tenant | date range | by status | JSON | `financial:read` |
| `GET /api/v1/payments/method-analytics` | `presentation/handlers/payment_handler.go` | tenant | date range | by payment method | JSON | `reports:view` |
| `GET /api/v1/accounts/renters/stats` | `presentation/handlers/account_handler.go` | tenant | none | none | JSON | `financial:read` |
| `GET /api/v1/accounts/owners/stats` | `presentation/handlers/account_handler.go` | tenant | none | none | JSON | `financial:read` |
| `GET /api/v1/accounts/agency/stats` | `presentation/handlers/account_handler.go` | agency-account | none | none | JSON | `financial:read` |
| `GET /api/v1/reporting/financial-summary` | `presentation/handlers/reporting_handler.go:46` | tenant | from/to_date (default 30d) | none | JSON | `financial:read` |
| `GET /api/v1/reporting/financial-report` | `presentation/handlers/reporting_handler.go:115` | tenant | period type (daily/weekly/monthly/quarterly/annual) | by period | JSON | `reports:view` |
| `GET /api/v1/reporting/agent-performance` | `presentation/handlers/reporting_handler.go` | tenant | date range | by agent | JSON | `reports:view` |
| `GET /api/v1/reporting/anomalies` | `presentation/handlers/reporting_handler.go` | tenant | date range | by category | JSON | `system:admin` |
| `GET /api/v1/reporting/transaction-stats` | `presentation/handlers/reporting_handler.go` | tenant | date range | by type | JSON | `financial:read` |
| `GET /api/v1/reporting/commission-stats` | `presentation/handlers/reporting_handler.go` | tenant | date range | by agent | JSON | `financial:read` |
| `GET /api/v1/recurring-schedules/stats` | `presentation/handlers/recurring_schedule_handler.go` | tenant | none | none | JSON | `financial:read` |
| `GET /api/v1/expenses/statistics` ⚠️ **DEPRECATED** | `presentation/handlers/expense_handler.go` | tenant | none | by category/status | JSON | `financial:read` |
| `GET /api/v1/expenses/schedules` | `presentation/handlers/recurring_expense_schedule_handler.go` | tenant | none | none | JSON | `financial:read` |
| `GET /api/v1/owners/advances` | `presentation/handlers/owner_advance_handler.go` | tenant | none | by status | JSON | `financial:read` |
| `GET /api/v1/owners/advances/statistics` | `presentation/handlers/owner_advance_handler.go` | tenant | none | by owner/status | JSON | `financial:read` |
| `GET /api/v1/owners/advances/aging` | `presentation/handlers/owner_advance_handler.go` | tenant | as_of date | by aging bucket (0-30, 31-60, 61-90, 90+) | JSON | `financial:read` |
| `GET /api/v1/owners/advances/exposure-summary` | `presentation/handlers/dashboard_handler.go:143` | tenant | as_of date | by owner/aging bucket | JSON | `financial:read` |
| `GET /api/v1/vendors/payables/aging` | `presentation/handlers/dashboard_handler.go:69` | tenant | as_of date | by vendor/age bucket | JSON | `financial:read` |
| `GET /api/v1/dashboards/financial/expenses-summary` | `presentation/handlers/dashboard_handler.go` | tenant | none | none | JSON | `financial:read` |
| `GET /api/v1/dashboards/agency/expenses-kpi` | `presentation/handlers/dashboard_handler.go` | tenant | none | none | JSON | `financial:read` |
| `GET /api/v1/dashboards/property-manager/expenses-kpi` | `presentation/handlers/dashboard_handler.go` | tenant | none | none | JSON | `financial:read` |

---

## Tax Module — `internal/modules/tax/`

Dedicated reports group with PDF statement generation.

| Route | Handler:line | Scope | Time | Grouping | Output | Permission |
|-------|--------------|-------|------|----------|--------|------------|
| `GET /api/v1/tax/dashboard` | `presentation/handlers/consolidated_tax_handler.go` | tenant | quarterly | by quarter | JSON | `reports:view` |
| `GET /api/v1/tax/property-manager/:id/dashboard` | `presentation/handlers/consolidated_tax_handler.go` | per PM | none | by owner | JSON | `reports:view` |
| `GET /api/v1/tax/property-manager/:id/owner/:owner_id/summary` | `presentation/handlers/consolidated_tax_handler.go` | per owner | none | none | JSON | `reports:view` |
| `GET /api/v1/tax/legal-proceedings/stats` | `presentation/handlers/consolidated_tax_handler.go` | tenant | none | by status | JSON | `reports:view` |
| `GET /api/v1/tax/reports/collection-summary` | `presentation/handlers/tax_reports_handler.go:47` | tenant | annual (year param) | by owner/status | JSON | `reports:view` |
| `GET /api/v1/tax/reports/delinquency` | `presentation/handlers/tax_reports_handler.go:79` | tenant | annual | by owner/amount | JSON | `reports:view` |
| `GET /api/v1/tax/reports/payment-trends` | `presentation/handlers/tax_reports_handler.go:111` | tenant | annual + monthly/quarterly | by period | JSON | `reports:view` |
| `GET /api/v1/tax/reports/owner-status` | `presentation/handlers/tax_reports_handler.go:145` | tenant | annual | by owner/status | JSON | `reports:view` |
| `POST /api/v1/tax/statements/owner` | `presentation/handlers/tax_reports_handler.go` | per owner | none | none | **PDF** | `reports:view` |
| `POST /api/v1/tax/statements/yearly-summary` | `presentation/handlers/tax_reports_handler.go` | per owner | annual | none | **PDF** | `reports:view` |

---

## Maintenance Module — `internal/modules/maintenance/`

| Route | Handler:line | Scope | Time | Grouping | Output | Permission |
|-------|--------------|-------|------|----------|--------|------------|
| `POST /api/v1/maintenance/reports/generate` | `presentation/handlers/reporting_handler.go:38` | tenant | date range | by category/status/contractor | JSON | `reports:view` |
| `GET /api/v1/maintenance/reports/history` | `presentation/handlers/reporting_handler.go` | tenant | none | by date | JSON | `reports:view` |
| `POST /api/v1/maintenance/reports/:report_id/export` | `presentation/handlers/reporting_handler.go` | per report | none | none | **CSV / PDF** | `reports:view` |
| `GET /api/v1/maintenance/analytics` | `presentation/handlers/reporting_handler.go:96` | tenant | date range | by property/category/granularity | JSON | `reports:view` |
| `GET /api/v1/maintenance/analytics/metrics` | `presentation/handlers/reporting_handler.go` | tenant | date range | by status/category | JSON | `reports:view` |
| `GET /api/v1/maintenance/analytics/kpis` | `presentation/handlers/reporting_handler.go` | tenant | date range | by status/severity | JSON | `reports:view` |
| `GET /api/v1/maintenance/dashboard` | `presentation/handlers/reporting_handler.go` | tenant | none | by status | JSON | `reports:view` |
| `GET /api/v1/maintenance/activity` | `presentation/handlers/reporting_handler.go` | tenant | none | by type | JSON | `reports:view` |

---

## Owner Module — `internal/modules/owner/`

Per-owner financials plus a few agency-wide endpoints.

| Route | Handler:line | Scope | Time | Grouping | Output | Permission |
|-------|--------------|-------|------|----------|--------|------------|
| `GET /api/v1/owners/:id/analytics` | `presentation/handlers/owner_handler.go` | per owner | none | by property/date | JSON | `reports:view` |
| `GET /api/v1/owners/:id/properties/stats` | `presentation/handlers/owner_handler.go` | per owner | none | by property/status | JSON | `reports:view` |
| `GET /api/v1/owners/:id/payment-schedule` | `interfaces/http/handlers/owner_financial_handler.go` | per owner | none | none | JSON | `financial:read` |
| `GET /api/v1/owners/:id/balance` | `interfaces/http/handlers/owner_financial_handler.go` | per owner | none | none | JSON | `financial:read` |
| `GET /api/v1/owners/:id/financial-summary` | `interfaces/http/handlers/owner_financial_handler.go` | per owner | none | none | JSON | `financial:read` |
| `GET /api/v1/owners/payment-waves/schedule` | `interfaces/http/handlers/owner_financial_handler.go` | tenant | none | by date | JSON | `financial:read` |
| `GET /api/v1/owners/pending-statements` | `interfaces/http/handlers/owner_financial_handler.go` | tenant | none | by owner/status | JSON | `financial:read` |
| `GET /api/v1/owners/financial-dashboard` | `interfaces/http/handlers/owner_financial_handler.go` | tenant | none | by owner/property | JSON | `financial:read` |
| `GET /api/v1/owners/:id/statements` | `interfaces/http/handlers/owner_financial_handler.go` | per owner | none | by date | JSON | `financial:read` |

---

## Rental Module — `internal/modules/rental/`

| Route | Handler:line | Scope | Time | Grouping | Output | Permission |
|-------|--------------|-------|------|----------|--------|------------|
| `GET /api/v1/rental/leases/:id/payment-summary` | `presentation/handlers/lease_handler.go` | per lease | from/to (defaults to lease lifetime) | none | JSON | `financial:read` |
| `GET /api/v1/rental/renters/export` | `presentation/handlers/renter_handler.go` | tenant | none | by status | **CSV** | `financial:read` |
| `GET /api/v1/rental/payments/financial-summary` | `presentation/handlers/payment_handler.go` | tenant | none | by status/lease | JSON | `financial:read` |

---

## Property Module — `internal/modules/property/`

| Route | Handler:line | Scope | Time | Grouping | Output | Permission |
|-------|--------------|-------|------|----------|--------|------------|
| `GET /api/v1/properties/export` | `presentation/handlers/property_handler.go` | tenant | none | by status/type | **CSV** | `financial:read` |
| `GET /api/v1/properties/:id/units/statistics` | `presentation/handlers/unit_handler.go` | per property | none | by status/type | JSON | `financial:read` |

---

## Engagement Module — `internal/modules/engagement/`

| Route | Handler:line | Scope | Time | Grouping | Output | Permission |
|-------|--------------|-------|------|----------|--------|------------|
| `GET /api/v1/engagements/statistics` | `presentation/handlers/engagement_handler.go` | tenant | none | by status/type | JSON | `reports:view` |

---

## Notifications Module — `internal/modules/notifications/`

| Route | Handler:line | Scope | Time | Grouping | Output | Permission |
|-------|--------------|-------|------|----------|--------|------------|
| `GET /api/v1/notifications/stats` | `presentation/handlers/notification_handler.go` | tenant | none | by channel/status | JSON | `reports:view` |

---

## Audit Module — `internal/modules/audit/`

| Route | Handler:line | Scope | Time | Grouping | Output | Permission |
|-------|--------------|-------|------|----------|--------|------------|
| `POST /api/v1/audit/reports/sensitive-data` | `interfaces/http/handlers/compliance_report_handler.go:55` | tenant | start/end_date (max 90d) | by user/resource/classification/access level | JSON | `system:admin` |

---

## User Module — `internal/modules/user/`

| Route | Handler:line | Scope | Time | Grouping | Output | Permission |
|-------|--------------|-------|------|----------|--------|------------|
| `GET /api/v1/communications/:id/metrics` | `presentation/handlers/user_communication_handler.go` | per comm | none | by status | JSON | `reports:view` |
| `GET /api/v1/users/:id/activities/analytics` | `presentation/handlers/user_activity_handler.go` | per user | none | by type/status | JSON | `reports:view` |
| `GET /api/v1/activities/analytics/security` | `presentation/handlers/user_activity_handler.go` | tenant | none | by severity/type | JSON | `reports:view` |
| `GET /api/v1/activities/analytics/performance` | `presentation/handlers/user_activity_handler.go` | tenant | none | by metric/user | JSON | `reports:view` |

---

## Messaging Module — `internal/modules/messaging/`

| Route | Handler:line | Scope | Time | Grouping | Output | Permission |
|-------|--------------|-------|------|----------|--------|------------|
| `GET /api/v1/announcements/:id/analytics` | `interfaces/http/announcement_handler.go:511` | per announcement | none | by status/recipient | JSON | `reports:view` |

---

## Search Module — `internal/modules/search/`

| Route | Handler:line | Scope | Time | Grouping | Output | Permission |
|-------|--------------|-------|------|----------|--------|------------|
| `GET /api/v1/search/analytics` | `presentation/handlers/search_handler.go` | tenant | none | by query/result | JSON | `reports:view` |

---

## Health Module — `internal/modules/health/` (system:admin only)

| Route | Handler:line | Scope | Time | Grouping | Output | Permission |
|-------|--------------|-------|------|----------|--------|------------|
| `GET /api/v1/health/metrics` | `interfaces/http/health_handlers.go:41` | platform | none | by service/metric | JSON | `system:admin` |
| `GET /api/v1/health/metrics/:serviceName/:metricName/history` | `interfaces/http/health_handlers.go:43` | per service | date range | by time | JSON | `system:admin` |
| `GET /api/v1/health/analytics/trends` | `interfaces/http/health_handlers.go:62` | platform | time range | by service | JSON | `system:admin` |
| `GET /api/v1/health/analytics/availability/:serviceName` | `interfaces/http/health_handlers.go:63` | per service | time range | by period | JSON | `system:admin` |
| `GET /api/v1/health/analytics/performance/:serviceName` | `interfaces/http/health_handlers.go:64` | per service | time range | by metric | JSON | `system:admin` |
| `GET /api/v1/health/dashboard` | `interfaces/http/health_handlers.go:67` | platform | none | by service | JSON | `system:admin` |
| `GET /api/v1/health/dashboard/export` | `interfaces/http/health_handlers.go:68` | platform | none | by service | **CSV** | `system:admin` |
| `GET /api/v1/health/tenants/:id/score` | `interfaces/http/tenant_health_handlers.go:44` | per tenant | as_of | none | JSON | `system:admin` |
| `GET /api/v1/health/platform/overview` | `interfaces/http/tenant_health_handlers.go:102` | platform | none | by tenant | JSON | `system:admin` |
| `GET /health/outbox` | `interfaces/http/routes/health_routes.go:71` | platform | none | none | JSON | `system:admin` |
| `GET /health/inbox` | `interfaces/http/routes/health_routes.go:102` | platform | none | by handler/event type | JSON | `system:admin` |

---

## Tenant Module — `internal/modules/tenant/` (platform admin)

| Route | Handler:line | Scope | Time | Grouping | Output | Permission |
|-------|--------------|-------|------|----------|--------|------------|
| `GET /api/v1/tenants/stats` | `presentation/handlers/tenant_handler.go` | platform | none | none | JSON | `system:admin` |
| `GET /api/v1/tenants/onboarding/metrics` | `presentation/handlers/tenant_handler.go` | platform | none | by status | JSON | `system:admin` |

---

## Cross-Cutting Observations

### Overlapping endpoints (consolidation candidates)

- **Financial summary vs revenue report:** `/reporting/financial-summary` and `/revenue/report` produce overlapping aggregations with different shapes. Consumers have to pick.
- **Aging reports — three flavors:** `/owners/advances/aging`, `/vendors/payables/aging`, `/tax/reports/delinquency` all use the same `(0-30, 31-60, 61-90, 90+)` bucket pattern but live in different handlers with different response shapes.
- **Dashboards scattered:** `/reporting/kpi-dashboard`, `/maintenance/dashboard`, `/health/dashboard`, `/owners/financial-dashboard`, `/tax/dashboard`, `/dashboards/{financial,agency,property-manager}/expenses-kpi`, plus generic `/dashboards/:id` — at least 7 different "dashboard" payloads with no shared schema.
- **Stats endpoints:** `/invoices/stats`, `/revenue/stats`, `/payments/stats`, `/expenses/statistics`, `/recurring-schedules/stats`, `/notifications/stats`, `/engagements/statistics`, `/tenants/stats` — same name pattern but every response is bespoke.
- **Per-owner balance vs financial summary:** `/owners/:id/balance`, `/owners/:id/financial-summary`, `/accounts/owners/:id`, `/accounts/owners/:id/ledger` — four endpoints answer "what does this owner have/owe" with different cuts of the same data.

### Patterns reusable for new reports

| Pattern | Best example | Suitable for |
|---------|-------------|--------------|
| **Analytics handler** (`start_date`/`end_date` → typed Metrics struct → DTO) | `reporting/api/handlers/analytics_handler.go:40` | Any tenant-wide aggregation with a date window |
| **Aging bucket** (0-30 / 31-60 / 61-90 / 90+ days) | `financial/.../owner_advance_handler.go` | Any "who's behind on what" report |
| **Period-type report** (`daily/weekly/monthly/quarterly/annual`) | `financial/.../reporting_handler.go:115` | Time-series rollups |
| **As-of-date report** | `vendors/payables/aging`, `health/tenants/:id/score` | Snapshot reports |
| **CSV streaming export** | `rental/.../renter_handler.go` (`ExportRentersCSV`) | Any list-export to spreadsheet |

### Notable gaps

- ~~**No per-entity-grouped + yearly-bucketed reports**~~ — **CLOSED 2026-05-08.** The `/api/v1/analytics/agency/reports` family (5 endpoints + SSE channel) now provides per-renter / per-owner / per-bearer × year aggregations with rollup and detail modes, async dispatch, SSE push, and CSV export. See [Agency Roll-Up proposal](./agency-financial-rollup-reports.md). The `/api/v1/expenses/statistics` endpoint is deprecated in favor of submitting `report_type="expenses_by_bearer"` to the new endpoint.
- **Sparse CSV/PDF export coverage** — only 5 endpoints offer non-JSON output (renter export, property export, maintenance reports, health dashboard, tax statements). Most agency-facing reports can't be opened in Excel without custom client code.
- **No Excel/XLSX support** anywhere.
- **Owner-portal asymmetry** — owners see `/owners/me/financial/advances` but there's no parallel renter-portal `/renters/me/payment-history` aggregation.
- **Date-range default inconsistency** — `/reporting/financial-summary` defaults to last 30 days; `/analytics/financial` requires explicit dates; `/tax/reports/*` defaults to current year. No project-wide convention.

### Auth permission inconsistencies

- **`reports:view` vs `financial:read`** — The financial module mixes both. Operational stats (e.g., `/invoices/stats`) use `financial:read`; analytical endpoints (e.g., `/revenue/growth-analysis`) use `reports:view`. The split is not documented; same data via different routes can require different permissions.
- **Tax module** — uses `reports:view` uniformly for everything in `/tax/reports/*`, including PDF statements. This is more consistent than the financial module.
- **Health/audit** — locked to `system:admin`. Correct.
- **Risk:** an agency role granted `reports:view` but not `financial:read` can read `/revenue/growth-analysis` but not `/invoices/stats` — confusing for both UI authors and end users.

### Architectural placement

- **`internal/modules/reporting/`** owns the generic CRUD (`/reports`, `/dashboards`) and the headline analytics (`/analytics/*`).
- **`internal/modules/financial/presentation/handlers/reporting_handler.go`** — also called "reporting handler" but lives in financial. Not a sub-package of reporting; just shares the name.
- **`internal/modules/financial/presentation/handlers/dashboard_handler.go`** — also called "dashboard handler" but is unrelated to `/dashboards/*` CRUD. Serves the financial-specific KPI groups under `/dashboards/{financial,agency,property-manager}/...`.
- **Implication:** searching for "reporting" or "dashboard" code paths will hit both the reporting module and several financial-module files. New contributors will likely guess wrong about where to add a new endpoint.

---

## How to Keep This Document Honest

When you add or remove a reporting/aggregation endpoint:

1. Update the right module section above (table row).
2. Update the **Summary by Module** count.
3. If your endpoint introduces a new pattern (or duplicates an existing one), add a line to **Cross-Cutting Observations**.
4. If you're consolidating an endpoint listed here, mark it **deprecated** in the row and link the replacement.

The list was last regenerated by an exhaustive grep across `internal/modules/*/presentation/handlers/`, `internal/modules/*/api/handlers/`, and `internal/modules/*/interfaces/http/handlers/` on 2026-05-08.
