# Reporting Module GORM → sqlc/pgx Migration Strategy

> Companion to the per-module plans + the [master plan](./gorm-exit-master-plan.md).
> Reporting is **mostly pgx already** (`kpi_reader`, `kpi_snapshot_store`,
> `report_execution_store`, `tenant_locale_resolver`, `result_cleanup_store` are all
> pgx). Three GORM files remain, all tied to the agency-rollup aggregators that still
> run on raw `database/sql`.

## Revision History
| Date | Change |
|------|--------|
| 2026-10-02 | Initial plan from module catalog. 3 files, all gated on moving the agency-rollup aggregators off `database/sql`/GORM onto the pgx pool. |

## 1. The 3 files, categorized
| File (lines) | Role | Coupling | Conversion | Risk |
|--------------|------|----------|------------|------|
| `infrastructure/repositories/rls_aggregation_runner.go` (31) | RLS-context runner port (`Run(ctx, tenantID, fn)`); holds `db` only for `database.RunInBackgroundRLSContext` | background RLS context | Replace with a pgx-pool-backed runner once the aggregators take the pgx pool (gated). Wired at `reporting_routes.go:112`. | LOW |
| `infrastructure/subscribers/kpi_maintenance_subscriber.go` (319) | NATS event handler (maintenance → KPI); holds `db` only to wrap `kpiTracker` calls in `RunInBackgroundRLSContext` (3 sites) | background RLS context | Swap the RLS wrapper for the pgx background-RLS twin (shared-core); drop `db`. Gated on KPITracker write path being pgx. | LOW-MED |
| `api/routes/reporting_routes.go` (216) | Route wiring; takes BOTH `db` and `pool` | Builds `NewGormRLSAggregationRunner(db)` + `aggrSQLDB,_ := db.DB()` fed to the 3 roll-up aggregators (raw `database/sql`) | Once the aggregators + runner take the pgx pool, drop the `db` param. | LOW |

## 2. The real gate: the agency-rollup aggregators
The three files above all exist because the **agency-rollup aggregators** consume a raw
`*sql.DB` (from `db.DB()`) and run under a GORM-established background-RLS context. The
conversion is therefore: (1) move the aggregators to the pgx pool (`RunInTenantTx` +
`pgx.CollectRows`), (2) replace the GORM `rls_aggregation_runner` with a pgx-pool runner,
(3) drop `db` from `reporting_routes.go`. All three land together.

Prerequisite: the pgx **background-RLS twin** of `RunInBackgroundRLSContext` (shared-core
plan) — or just use `RunInTenantTx(pool, tenantID, RoleAppUser, …)` directly in the runner.

## 3. Cross-module contracts (keep stable)
- The `Run(ctx, tenantID, fn)` port consumed by the agency-rollup service — unchanged (driver swap only).
- KPI event-subscriber behavior (maintenance counts) — unchanged.

## 4. Phased plan
1. Move the agency-rollup aggregators off `database/sql` → pgx pool (`RunInTenantTx` + `CollectRows`).
2. `rls_aggregation_runner` → pgx-pool runner; drop `db`. (−1)
3. `kpi_maintenance_subscriber` → pgx background-RLS twin; drop `db`. (−1)
4. `reporting_routes` → drop the `db` param + `db.DB()` wiring. (−1)

## 5. Risks & verification
| Risk | Mitigation |
|------|------------|
| Agency-rollup RLS correctness (cross-tenant aggregation is RLS-fenced) | Keep the tenant RLS context around each aggregator run; assert under `SetExecutionRole("app_user")`. |
| KPI idempotency on maintenance events | Preserve inbox idempotency; test the subscriber. |
| Wiring signature churn (`reporting_routes` callers) | Count routes before/after; `make pre-push`. |
