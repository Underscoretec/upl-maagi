# Business Performance / Insights dashboard ("Performance")

> **Status:** Draft (scoping). **Dependency-gated** — the agency-economics layer must
> wait on the finance-model separation (see "Critical dependency"). A portfolio-performance
> slice can ship earlier.

## Revision History

| Date | Rev | Notes |
|---|---|---|
| 2026-10-19 | 0.1 (draft) | Initial scope from PMS Dashboard Positioning companion §4–11. Layers, the accounting-rule gating dependency, phased delivery, prioritization. |

## Problem / Context

The companion positions **Business Performance / Performance** (under **Pilotage /
Insights**) as a **separate leadership, multi-period** view answering *"is the agency
healthy and improving?"* — deliberately **distinct** from the current-month **Financial
Control** cockpit (§4, §8–9). It must not overload Financial Operations with strategic
analytics, and it must present **true agency economics**, not gross collections.

Current state in code:
- A reporting module exists — `reporting/api/handlers/{analytics_handler,agency_rollup_handler,kpi_handler}.go`
  (3 rollup report types; Control-Center/close KPIs), `AnalyticsDashboard.vue`,
  `ReportsView.vue`, and the Overview **daily KPI snapshot trends** (JSONB store).
- **But** some analytics are **mock-backed** (`reporting/infrastructure/repositories/mock_data_aggregator.go`),
  and there is **no** Business-Performance view with real **agency economics** (commission
  revenue, expenses, gross margin, revenue/unit) separated from funds held for owners.

## Goals

A multi-period leadership dashboard with four layers (companion §4):

| Layer | Metrics |
|---|---|
| **Agency economics** | commission revenue, fees, operating expenses, **gross margin**, avg management revenue/unit, cash available to the agency, growth trends |
| **Portfolio performance** | occupancy, vacancy loss, arrears, collection rate, lease renewal |
| **Relationship health** | owner retention, renter retention, disputes, SLA compliance |
| **Operational efficiency** | time to reconcile / clear / disburse / resolve |

Filters: period, agency, owner segment, property manager, service type. Report export. A
"portfolios to watch" table (occupancy / collection / margin / trend → drill). Leadership-
gated (`agency_financials:view`), with per-column visibility (Full for owner/director,
configurable for manager, financial-subset for finance_manager, none for operational roles).

## Non-goals

- Replacing Financial Control (current-month exception cockpit) or the Overview landing.
- Record-level editing (read-only analytics; drill-downs open the owning workspace).

## Critical dependency — the accounting rule (why this is gated)

The companion is explicit (§4 Accounting Rule, §2/§5 Naming): build the agency-economics
layer **only once the accounting model reliably distinguishes agency-earned revenue from
funds held for owners.** A high collection total is **not** agency revenue — renter
payments, deposits and owner funds are liabilities/client funds until the accounting event
makes an amount agency revenue (the commission).

What that requires from the finance backlog (see `docs/BACKLOG.md` invoice-first close-out):
1. **IF-4 commission/owner split completion** — agency-commission + owner-payable legs post
   today for **rent** collections, but **mixed invoices (deposit/fee composition) are
   conservatively skipped**. Margin/revenue-per-unit can't be trusted tenant-wide until the
   fee/deposit composition split lands.
2. **Schedule-mode tail retirement (IF-8 / IF-11)** — while invoice-first coexists with
   legacy schedule-mode leases, economics are computed inconsistently across tenants.
3. **Ledger `source_id` write-path fix** — the projector doesn't stamp `source_type`/
   `source_id`, undermining the reconciliation/traceability that any trustworthy economics
   roll up from.

Building the agency-economics UI before these land would surface misleading "agency
revenue" — exactly what the companion warns against.

## Phased delivery (dependency-ordered)

- **Phase 1 — Portfolio-performance slice (shippable early).** Occupancy, vacancy loss,
  arrears, collection rate, lease renewal + multi-period trends. These need **no**
  agency-revenue separation — they come from property/lease/invoice data already present
  (arrears is live; occupancy/vacancy from property+lease; collection rate from invoices).
  Reuse the daily snapshot store for trends. Ships leadership value without waiting on the
  finance close-out.
- **Phase 2 — Agency economics (gated).** Commission revenue, fees, expenses, **gross
  margin**, revenue/unit, cash-to-agency, growth — built once IF-4 split + the schedule-mode
  tail + `source_id` land. Replace the mock aggregator with real ledger/commission rollups.
- **Phase 3 — Relationship health + operational efficiency.** Retention, disputes, SLA,
  time-to-reconcile/clear/disburse/resolve. Disputes depends on the arrears dispute data
  model (separate backlog slice); SLA/efficiency on the Collections follow-up + move-event
  timestamps.

## Data model

- **Extend the daily KPI snapshot store** (JSONB) to carry the performance layers' metrics
  per period for multi-period trends (the Overview trends already use this pattern).
- **Real aggregators** replacing `mock_data_aggregator.go`: portfolio (property/lease),
  collection (invoices/allocations), economics (ledger commission legs + expenses),
  relationship/efficiency (retention + Collections/move-event timings).
- No new transactional tables expected — this is a read/rollup surface over existing stores.

## API

`GET /api/v1/performance` (or `/reporting/performance`) returning the layer metrics +
trends for the filter set; `GET …/performance/export` for the report. Gated
`agency_financials:view`. Per-column/layer visibility resolved server-side by role.

## Authorization

`agency_financials:view` (leadership), already granted to the finance/leadership roles by
the access-matrix work. Operational roles (property/leasing/maintenance/collections agents)
get **none** per the matrix. Finance_manager gets the financial subset.

## Frontend

**Pilotage / Insights → Performance** (`features/analytics/` or a new `features/insights/`):
KPI cards per layer, multi-period charts (reuse the charting already used on Overview),
filter bar, "portfolios to watch" table with trend + drill into the owning workspace,
export. EN + FR. Builds on `AnalyticsDashboard.vue` rather than a greenfield surface.

## Verification & rollout

- Phase 1: assert portfolio metrics against seeded KCRA data (occupancy/arrears already
  verifiable); snapshot-trend backfill.
- Phase 2: reconcile agency-economics numbers against the ledger commission legs (delta 0)
  — the gate for shipping the economics layer.
- Live smoke as a leadership user (owner/director); confirm operational roles get 403 /
  no nav.
- Lanes green; no push until "push it".

## Delivery increments

1. (Phase 1) Portfolio-performance aggregators (real) + snapshot-store extension + `GET /performance` + `agency_financials:view` gate.
2. (Phase 1) FE Insights → Performance dashboard (portfolio layer + trends + filters + export).
3. (Phase 2, gated) Agency-economics aggregators (commission revenue/expenses/margin/revenue-per-unit) once IF-4 split + schedule-mode tail + source_id land; replace the mock aggregator.
4. (Phase 2) FE economics layer + "portfolios to watch".
5. (Phase 3) Relationship health + operational efficiency (depends on disputes model + Collections/move-event timings).

## Prioritization (vs backlog)

**Sequence after the finance-model separation.** The agency-economics layer is gated on
IF-4 (fee/deposit commission split) + the schedule-mode tail (IF-8/IF-11) + the `source_id`
write-path fix — all already on the backlog. **Phase 1 (portfolio performance) can ship
earlier** and is the recommended way to deliver Insights value now without risking
misleading revenue numbers. Relative rank: **below the real-bug fixes and below
Move-ins/Move-outs** as a feature; Phase 2/3 follow the finance close-out.
