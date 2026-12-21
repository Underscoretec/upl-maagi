# Insights as a top-level menu

## Revision History

| Version | Date | Change |
|---------|------|--------|
| 0.1 | 2026-12-06 | Initial proposal: Insights becomes a top-level menu gated by `agency_financials:view`; agency admin sees it only while its full access is temporary. Implements Phase 4 of the dashboard positioning plan. |
| 0.2 | 2026-12-06 | Own permission `insights:view` (agency owner, finance manager, accountant). `agency_financials:view` also guards the statements that operational roles need, so it stays as it is. |

> **Status: Increment 1 BUILT on `feat/agency-workflows-wave1` (2026-12-06)** — Insights group
> (EN "Insights", FR "Pilotage") with Reports at `/insights/reports`; old report addresses redirect.
> Increments 2 and 3 not started. Part of the agency workflows wave. Builds on
> [`dashboard-positioning-and-financial-operations-review.md`](../dashboard-positioning-and-financial-operations-review.md)
> §11 and Phase 4 of [`dashboard-positioning-implementation-plan.md`](../dashboard-positioning-implementation-plan.md).

## 1. Problem

Analysis screens are scattered and partly hidden:

- "Financial Reports" sits under Operations (`/analytics/reports`) and its route has no permission check.
- "Performance Analytics" is commented out of the menu; the same `ReportsView` is served by four routes
  (`/reports`, `/financial/reports`, `/financial/owner-reports`, `/agency/multi-owner-reports`).
- `/operations/analytics` is a "coming soon" stub; tax reports live under Tax.

The data blocker for Phase 4 (bug #254, owner revenue) is fixed.

## 2. Target

A top-level **Insights** menu with:

| Item | Content |
|------|---------|
| Portfolio performance | Occupancy, vacancy, rent roll, collections rate, trends (from the daily KPI snapshots). |
| Financial performance | Agency revenue, commission, expenses, owner payouts over time (moved out of Finance). |
| Reports | The report list (agency roll-up, owner reports, tax reports), one route. |

Unchanged: Home → Overview, Finance → Control Center, and the Portfolio and Leasing groups.

## 3. Access

- Gated by its own permission, **`insights:view`**. Without it, the menu is hidden and the Insights
  routes refuse. The menu stays hidden while permissions are loading.
- Granted to **agency owner, finance manager and accountant** (role catalog, role templates, and a
  migration for existing agencies).
- `agency_financials:view` is **not** used: it also guards the owner and renter statements and the
  cleared-funds check, which operational roles (collections agent, agency manager, office manager,
  legal manager) need every day. They keep it, and don't see Insights.
- **Agency admin sees Insights only through its temporary full access** (granted in #1329 for
  verification), which is to be removed before go-live (backlog: "RBAC: narrow `agency_admin`").

## 4. Increments

1. Menu group and Reports home: move Financial Reports, owner reports and tax reports under Insights; one
   route; permission meta on every `/insights/*` and legacy route; legacy routes redirect.
2. Portfolio performance from the existing KPI snapshot store.
3. Financial performance (depends on the agency economics data in
   `business-performance-insights-dashboard.md`).

The menu edit lands first in the wave, since it touches the shared menu file
(`StableEnhancedNavigation.vue`, and `FinancialEnhancedNavigation.vue` for finance managers).
