# Data Layer Evolution — GORM → sqlc (or better-performing alternative)

**Date:** 2026-09-04
**Status:** ADOPTED — the full GORM exit is committed (Open Question #1 answered: yes). App layer is already driver-free (guardrail at zero); infra migration in progress, tracked by a ratcheting baseline (`internal/architecture/gorm_infra_baseline.txt`, currently 202 files, only-shrinks). Financial pilot Phase 0 done; Phase 2 per-request pgx UoW delivered.
**Severity:** N/A (architectural)
**Author:** Architecture review
**Related:**
- `docs/proposals/architecture/authz/authz-casbin-transition.md` — already assumes a "planned GORM exit" (dropped `gorm-adapter` for that reason). This proposal is where that exit is actually evaluated.
- Memory: `feedback_raw_sql_outside_gorm_needs_set_role.md`, `feedback_rls_policy_convention.md`, `feedback_prefer_security_definer_for_cross_rls_reads.md` — the tenant-isolation contract any replacement must preserve.
- `internal/modules/financial/infrastructure/jobs/river_runtime.go` — precedent for a pgx pool coexisting with the lib/pq + GORM app pool.

## Revision History

| Date | Change |
|------|--------|
| 2026-09-15 | **Decision ADOPTED (full exit) + infra burn-down guardrail armed.** Open Question #1 resolved: commit to the complete GORM exit (Phase 4), not just "stop new GORM." Stood up `TestInfraGormFootprintOnlyShrinks` (`internal/architecture/gorm_infra_exit_test.go`) — a ratchet over `gorm_infra_baseline.txt` (the 202 non-test files under `internal/` that import `gorm.io/gorm`): a new GORM importer fails the build, and a baseline entry that stopped importing GORM must be pruned (the burn-down). Mirrors the app-layer guardrail that reached zero. Per-module conversions (owner→rental→property→tax/maintenance→user/auth→rest, parallel-capable via the Phase-2 UoW) ratchet this to zero; at zero the guardrail flips to forbid `gorm.io/gorm` entirely and the baseline is deleted. Sequencing/priorities recorded in `docs/BACKLOG.md`. |
| 2026-09-04 | Initial draft. Surveyed the current GORM/RLS data layer (43k LOC of repositories, 850+ `.Where`, 583 raw `.Raw`/`.Exec`, 355 `type:jsonb` tags, 29 `RunInBackgroundRLSContext` + 6 `RunInSystemContext` call sites). Options comparison (sqlc / pgx-direct / sqlx / bun / ent / keep-GORM) scored against the RLS + per-tx `SET ROLE` + tenant-GUC constraint. Recommends **sqlc with the `database/sql` driver** so generated queriers accept the existing per-request `*sql.Tx`, plus a small dynamic-query builder for the filter minority. Phased, coexistence-first plan with financial as the pilot. |
| 2026-09-04 | **Driver decision changed to pgx** (`sql_package: "pgx/v5"`) per direction. Since a pgx querier cannot ride the current lib/pq request `*sql.Tx`, the pilot uses a **dedicated, fenced `pgxpool`** (River-style) alongside the untouched GORM/lib/pq pool, collapsing to a single pgx pool only when GORM is retired (downsides of a single pool *now* — app-wide driver swap + Vault-connector rework + it doesn't unify the tx — recorded in §5.2a). Adds the concrete **RLS-on-`pgx.Tx` convention** (`RunInTenantTx`/`RunInSystemTx`, `SET LOCAL ROLE` + GUC, fail-closed) shared by the Casbin adapter (Track B) and sqlc (Track C). Supersedes the driver choice in §3.2 / §4 / §5.1; §5.2 retained as the alternative and as the mechanics GORM keeps. See **§5.2a**. |
| 2026-09-06 | **Track C progress + forward roadmap (§5.5a).** The financial **WRITE** path is fully on pgx and **default-ON** — every invoice writer (HTTP, recurring generation, rolling sweep, first-invoice, legacy import) plus avis issuance persist atomically via `RunInTenantTx` (probe + gap-free numbering + insert + transactional outbox). Validated in prod on a real tenant (1,610-invoice invoice-first re-import + a live first-invoice-on-activation, gap-free scheme numbers, outbox fully relayed, zero write-path errors). Forward roadmap restated as Phase 0 → 4 with the **per-request pgx unit-of-work as the critical-path enabler** (§5.5a). Records the four prod `NOINHERIT`/`SET ROLE` fixes the first stale-prod deploy surfaced (River pool #737, inbox claim #738, scheduling startup #742 — see `feedback_dedicated_pgx_pool_needs_afterconnect_set_role`) and the **scheduling-on-River consolidation** (#743) as a GORM-removal *contributor* (it retires the GORM-backed `messaging.tenant_schedules` subsystem outright). |
| 2026-09-06 | **Optimizations + Phase 2 foundation (§5.5a).** Reframed the effort to parallelize GORM removal: (1) schema.sql is now **generated from the Goose migrations** (`make sqlc-schema` → real-Postgres pg_dump; #761), so sqlc covers all modules' tables with no hand-editing (sqlc's own parser can't replay the 400+ migrations, even in managed mode — pg_dump pipeline required); (2) the AutoMigrate→Goose **test-harness** conversion is decoupled — prod schema is already Goose-owned (#756), so it's folded into each module's sqlc work, not a separate sweep (maintenance done #758, CI-fixed #760); (3) **Phase 2 per-request pgx unit-of-work delivered** (`database.PgxUoW` + `RequestTx`, attached lazily by `TenantContextMiddleware`, committed/rolled-back with the response; integration-tested) — the hard cross-module gate is now in place, so modules migrate in parallel. |
| 2026-09-06 | **Phase 0 COMPLETE (§5.5a; PRs #745–#753).** The financial write path is now pgx-only with no GORM write fallback: flag gating removed (#745), each writer's GORM branch deleted (#746–#751, incl. the opening-balance seeder #751 which had never had a pgx path), the numberers' GORM `Next`/`Assign` + `numbering.Repository` fields retired (#752), and the `SQLC_FINANCIAL_PILOT_WRITES_ENABLED` flag removed end to end (#753). Convention set: keep the GORM vs sqlc/pgx implementations in **separate files per repository** so GORM removal is a file delete. **Phase 1 begun** — migrate the remaining financial **reads** (invoices, payments, ledger) to sqlc behind the reads flag (`SQLC_FINANCIAL_PILOT_ENABLED`, still ON), using the renter-statement read path as the reference (per-method GORM/sqlc dispatch, GORM retained as fallback until the reads flag is retired at Phase 1 close). |

---

## 1. Executive summary

MAAGI's data layer is GORM (`gorm.io/gorm v1.31.0`, `gorm.io/driver/postgres v1.6.0`) over a `database/sql` pool backed by **lib/pq** (`internal/shared/infrastructure/database/postgres.go:44,114`). Multi-tenant isolation is enforced by PostgreSQL Row-Level Security, and the tenant context for every request is bound to a **raw `*sql.Tx`** that carries `SET ROLE app_user` + `set_config('app.current_tenant_id', …)` (`internal/shared/presentation/middleware/tenant_context.go:137-170`). GORM only reaches that transaction through a bespoke callback + `ConnPool` shim (`internal/shared/infrastructure/database/tenant_context.go:104-277`).

The pain is real but **narrow**: GORM's reflection-driven query building, its opaque callback pipeline, and the fragility of the RLS shim (guarded by a static-analysis lint test — `internal/modules/financial/infrastructure/repositories/rls_bypass_lint_test.go`) cost more in correctness risk and cognitive load than in raw throughput. The team already writes a large amount of hand SQL through GORM's `.Raw`/`.Exec` escape hatch (583 call sites in modules), which is exactly the surface sqlc replaces best.

**Recommendation: adopt `sqlc` generated against the `database/sql` (lib/pq) driver, repo-by-repo, coexisting with GORM.** The decisive reason: sqlc's `database/sql` output takes a `DBTX` interface (`ExecContext`/`QueryContext`/`QueryRowContext`) that is **already satisfied by the exact `*sql.Tx` the RLS middleware puts in context**. The tenant-isolation contract is preserved verbatim — no new pool, no new role plumbing, no re-implementation of `SET ROLE` + GUC. Do **not** adopt sqlc's pgx output for tenant writes: a separate pgx pool cannot see the request's lib/pq `*sql.Tx` and would silently escape RLS (the River pool at `river_runtime.go:6-9` is deliberately fenced off from tenant writes for this reason).

Dynamic/filtered list queries — the one thing static SQL can't express — are a **minority** and are handled by a thin query builder (`squirrel`) writing to the same `DBTX`, or by keeping those specific methods on GORM during transition.

Headline: ~1 pilot module to de-risk, then incremental per-repo migration; no big-bang; rollback is per-repo (the GORM implementation stays until its sqlc replacement is proven). Fits the 4 vCPU / 8 GB prod envelope (sqlc adds **zero** runtime dependencies — it is a build-time code generator).

---

## 2. Problem / motivation (grounded)

### 2.1 What GORM costs here

1. **A fragile, hand-built RLS shim tightly coupled to GORM internals.** To make GORM honour the per-request tenant transaction, the codebase implements `SavepointConnPool` and `savepointTx` against GORM's unexported-in-spirit `gorm.ConnPool` / `gorm.ConnPoolBeginner` / `gorm.TxCommitter` interfaces, plus five callback registrations that rewrite `db.Statement.ConnPool` mid-flight (`internal/shared/infrastructure/database/tenant_context.go:104-277`). This is ~280 lines of infrastructure whose correctness depends on GORM's internal callback ordering (`Before("gorm:begin_transaction")`, etc.). A GORM minor upgrade can move that ground.

2. **The shim is so easy to bypass it needs a build-failing lint.** `TestNoBareRDBWithContext` (`internal/modules/financial/infrastructure/repositories/rls_bypass_lint_test.go:33-110`) scans source for `r.db.WithContext(` because that bare pattern skips the tenant transaction and "silently works in dev … but fails in production with `permission denied for schema financial`." The data layer's safety currently rests on a regex.

3. **RLS routing is not uniform, precisely because the ORM path is optional.** Reads per module of `GetDB(ctx, r.db)` (RLS-tx routed) vs bare `r.db.WithContext` (relies on an explicit `tenant_id = ?` predicate):

   | Module | `GetDB` sites | bare `r.db` sites |
   |---|---|---|
   | financial | 292 | 10 |
   | owner | 153 | 51 |
   | rental | 114 | 56 |
   | property | 51 | 49 |
   | maintenance | 4 | 105 |
   | tax | 0 | 131 |

   Two isolation strategies coexist (transaction-scoped GUC vs in-query predicate). That inconsistency is a defect surface, not a feature.

4. **Reflection and N+1 exposure.** GORM builds statements by reflecting over structs and tags at runtime; there are 355 `type:jsonb` tags and 39 `serializer:json` tags to reflect over. Relationship eager-loading (`.Preload`) is used in only ~25 places, so the codebase already leans toward explicit SQL — but every `.Preload`/lazy path is a latent N+1 that the compiler cannot see. sqlc makes the SQL (and its joins) explicit and reviewed.

5. **The team is already writing SQL — through the ORM.** ~583 `.Raw(`/`.Exec(` call sites across modules (216 `.Raw` + 367 `.Exec` module-wide; a meaningful share lives in services/tests, not just repositories), including the SECURITY DEFINER call `Raw("SELECT * FROM app.list_role_permissions(?)", …)` (`internal/modules/user/infrastructure/repositories/role_repository.go:284`) and the numbering UPSERT with `RETURNING` (`internal/shared/numbering/repository.go:91-102`). These get **no** type safety from GORM today — the result is `.Scan`'d into a struct with runtime column matching (314 `.Scan` sites). sqlc gives exactly these call sites compile-time-checked params and result structs.

### 2.3 Migration surface (scope honesty)

The GORM call-site surface across `internal/modules/` (the 12 most common methods) is roughly **4,200 sites**: `.Where` 850, `.Create` 860, `.Exec` 367, `.Scan` 314, `.Save` 222, `.Raw` 216, `.Find` 134, `.Delete` 133, `.First` 78, `.Preload` 22, `.Joins` 2. Two facts stand out: only **2** `.Joins` and **22** `.Preload` (relations are already resolved with raw joins, not ORM magic — a strong sqlc signal), and the raw `.Exec`/`.Scan`/`.Raw` trio alone is ~900 sites. This is a large but *shallow* surface — most sites are simple fixed-shape queries that sqlc generates directly; the effort concentrates in the dynamic-filter and complex-CTE minority (§5.3).

### 2.2 What GORM is NOT costing us (be honest)

- There is no evidence of a systemic throughput problem attributable to GORM reflection; the prod box is small and load is modest. **This is a maintainability/correctness proposal first, a performance proposal second.** The realistic performance win is from eliminating N+1 in the eager-loading paths and from pgx-class drivers *if* we later move the read pool — not from "sqlc is faster than GORM" in the abstract.
- GORM's migration features are **not** in scope — schema is owned by Goose (`internal/infrastructure/database/migrations/`), not GORM AutoMigrate. Removing GORM does not touch migrations.

---

## 3. The crux — RLS + per-transaction tenant context (the hard constraint)

Any replacement MUST preserve this exact contract. It is the single most important acceptance criterion.

### 3.1 How isolation works today

```mermaid
flowchart TD
  A[HTTP request] --> B[AuthMiddleware sets tenant_id and role]
  B --> C[TenantContextMiddleware]
  C --> D[sqlDB.BeginTx raw sql.Tx]
  D --> E[SET ROLE app_user]
  E --> F[set_config app.current_tenant_id and app.current_user_role]
  F --> G[store tx in context via ContextWithRLSConn and WithTx]
  G --> H[handler and repositories]
  H --> I[GetDB ctx returns the request tx]
  I --> J[query runs on the SAME connection so SET LOCAL applies]
  J --> K[Postgres RLS filters on tenant_id equals app.current_tenant]
  H --> L[commit on 2xx, rollback on 5xx]
```

Load-bearing facts (all must survive a migration):

- **Same physical connection.** `SET LOCAL`/`set_config(…, true)` is transaction-scoped, so the query must run on the *same* `*sql.Tx`. Today GORM's callback rewrites `ConnPool` to that tx (`tenant_context.go:254-277`); background work opens its own tx and does the `SET ROLE` + `set_config` itself (`RunInBackgroundRLSContext`, `tenant_context.go:288-361`).
- **`SET ROLE` is mandatory in prod.** The LOGIN role (`maagi_app`, and Vault dynamic creds) is `NOINHERIT` and has had direct table grants revoked (migration `20260312000005_revoke_direct_maagi_app_table_access.sql`); queries must run as `app_user`. Any raw SQL path outside this wrapper fails with `permission denied` (memory: `feedback_raw_sql_outside_gorm_needs_set_role.md`).
- **Cross-tenant reads use SECURITY DEFINER functions, not RLS bypass.** e.g. `app.list_role_permissions`, `app.find_permission_by_slug`, plus the `20260430000002_role_lookup_function.sql` / `20260428000003_membership_lookup_function.sql` family. These are just SQL functions — portable to any query layer.
- **System/background contexts.** `RunInBackgroundRLSContext` (29 non-test call sites) and `RunInSystemContext` (6) are the only sanctioned ways to touch tenant data off the request path. Savepoint-per-operation error isolation is layered on top (`SavepointConnPool`) — used heavily by imports.

### 3.2 Why this makes the driver choice non-negotiable

The tenant tx is a **lib/pq `database/sql` `*sql.Tx`**. Therefore:

- A query layer that accepts `database/sql`'s `*sql.Tx` (i.e. anything taking an `interface{ ExecContext; QueryContext; QueryRowContext }`) **plugs straight in** — hand it `RLSConnFromContext(ctx)` and isolation is preserved for free.
- A query layer that requires its **own pgx pool/conn** (pgx-native sqlc, bun-on-pgx, pgx-direct) **does not see** the request tx. You would have to either (a) re-open a pgx tx and re-issue `SET ROLE` + `set_config` per call — doubling the connection budget and creating two truth-sources for isolation — or (b) migrate the *entire* middleware + all 35 background wrappers to pgx at once (big-bang, high risk). The River precedent (`river_runtime.go`) shows the project's chosen answer: pgx pools are allowed, but **fenced off from tenant writes**.

**Conclusion:** the replacement must speak `database/sql`, at least until/unless a separate, deliberate "move the pool to pgx" project is undertaken.

---

## 4. Options comparison

Scored against the six axes the task requires. "RLS/SET ROLE fit" is weighted highest because §3 makes it a gate, not a preference.

| Option | (a) RLS + per-tx SET ROLE / GUC | (b) ambient-tx `GetDB(ctx)` | (c) dynamic filters / pagination | (d) JSONB + custom Valuer/Scanner | (e) coexist with GORM, repo-by-repo | (f) multi-query transactions |
|---|---|---|---|---|---|---|
| **sqlc (database/sql)** — *recommended* | **Excellent.** Generated `Queries` take a `DBTX` iface satisfied by the existing `*sql.Tx`; wrap `New(RLSConnFromContext(ctx))`. Zero changes to middleware/roles. | **Excellent** via a small `querierFromCtx(ctx)` helper mirroring `GetDB`. | **Weak natively** (static SQL) — needs `squirrel` or `sqlc.narg`/`COALESCE` tricks for optional filters; pagination (LIMIT/OFFSET + COUNT) is trivial. | **Excellent.** `overrides` map columns to the existing `domain.Money`/`JSONMap`/`StatementOpenInvoices` types; they already implement `driver.Valuer`/`sql.Scanner` (`value_objects.go:656-698`). | **Excellent.** Pure additive codegen; one repo can return sqlc structs while its neighbour stays GORM. No shared runtime state. | **Excellent.** `WithTx(tx)` on the generated `Queries`; pass the same `*sql.Tx`. Savepoints still available via raw `ExecContext`. |
| **pgx-direct (pgxpool + hand SQL)** | **Poor for tenant writes** unless the whole pool moves to pgx; a second pgx pool bypasses the request tx (see §3.2). Fine for the *already-fenced* System/background paths. | Would need a parallel pgx `GetDB`. | Full control (hand-built), but hand-mapped rows = the type-safety we're trying to gain is lost. | Manual scan; custom types work but no codegen safety. | Hard to coexist — different connection object than GORM's `*sql.Tx`. | Native pgx tx, but not the request's tx. |
| **sqlx** | Good — it wraps `database/sql`, so it accepts the request `*sql.Tx`. | Good, similar helper. | Manual (`sqlx.In`, string building) — same dynamic problem, less codegen. | Manual `StructScan`; custom types fine. | Good (additive). | Good (`*sqlx.Tx` over the same conn). | 
| **bun** | Conditional — bun can run on `database/sql`/pq, so RLS tx is reachable; but bun is another reflection ORM (re-introduces the class of problem we're leaving). | Bun `IDB` from ctx — reimplements today's shim in a new dialect. | **Strong** (fluent builder handles optional filters well). | Good (bun hooks/types). | Coexists but competes conceptually with GORM. | Good. |
| **ent** | **Poor fit.** Schema-as-Go-code + generated client wants to own the connection and (ideally) pgx; wiring the request `*sql.Tx` + `SET ROLE` through ent's driver is invasive; ent also wants to own migrations (we use Goose). | Requires ent's own tx-in-ctx. | **Strong** (generated predicates). | Custom types via ent fields — significant re-modelling of 355 jsonb columns. | **Poor** — all-or-nothing modelling; heavy coexistence friction. | Good. |
| **Keep GORM + optimize** | Already works (the shim). | Already works (`GetDB`). | Already works (chained `.Where`). | Already works. | N/A. | Already works (`RunInTransaction`). |

Notes:
- **sqlc's Achilles heel is (c) dynamic filters** — acknowledged and addressed in §5.3. Everything else favours it.
- **bun** is the strongest *ORM* alternative and its dynamic-query story beats sqlc, but it keeps us in reflection-ORM land and would mean rebuilding the RLS shim in a new framework for little correctness gain.
- **ent** is powerful but its "owns the client + schema + prefers pgx" model collides with both Goose and the lib/pq RLS tx. Not recommended here.
- **pgx-direct** is the right tool only for the paths that are *already* off the RLS tx (System/background, the River queue). It is a poor default for the 400+ tenant-scoped call sites.

---

## 5. Recommendation and phased plan

### 5.1 Recommendation

**Adopt sqlc generated against `database/sql` (lib/pq), migrating repository-by-repository, coexisting with GORM.** Use `squirrel` (a `database/sql`-native builder) for the minority of genuinely dynamic list/search queries. Keep pgx strictly for the fenced background/queue paths (as today with River). Defer any "move the runtime pool to pgx" decision to a separate, later proposal — it is orthogonal and independently reversible.

Why sqlc over "keep GORM + optimize": the goal is to (1) make every tenant query's SQL explicit and compile-time-checked, (2) shrink the RLS attack surface to a *single* typed entrypoint instead of a regex-guarded convention, and (3) delete the ~280-line callback/ConnPool shim once the last GORM repo is gone. "Optimize GORM" (see §7 baseline) addresses none of these structurally.

### 5.2 The RLS wrapper under sqlc (the hard part, made concrete)

> **Superseded by §5.2a** for the chosen **pgx** driver. This `database/sql` version is retained as the alternative and because it is exactly how **GORM** keeps reaching the RLS tx during coexistence.

One helper replaces `GetDB` and becomes the *only* way to obtain a querier. It centralises what today is a regex-enforced convention:

```
// db returns a sqlc Querier bound to the request's RLS transaction when present,
// else the app pool. Mirrors database.GetDB but returns *sqlc.Queries.
func querier(ctx context.Context, pool sqlc.DBTX) *sqlc.Queries {
    if tx := database.RLSConnFromContext(ctx); tx != nil {
        return sqlc.New(tx)     // same *sql.Tx that carries SET ROLE + set_config
    }
    return sqlc.New(pool)
}
```

- Request path: `RLSConnFromContext(ctx)` is the `*sql.Tx` from `tenant_context.go:173` → isolation preserved with zero new plumbing.
- Background path: `RunInBackgroundRLSContext` / `RunInSystemContext` already produce a raw `*sql.Tx` with `SET ROLE` + GUC (`tenant_context.go:306-361`); expose that tx in ctx (it already is, via `ContextWithRLSConn`) and `querier` picks it up identically. **These wrappers do not change.**
- SECURITY DEFINER lookups (`app.list_role_permissions`, etc.) become ordinary named sqlc queries — they are already plain `SELECT * FROM app.fn(?)`.
- The `SavepointConnPool` savepoint-per-op behaviour is a GORM-write concern; sqlc writes go straight to the `*sql.Tx`. For import batch isolation, issue explicit `SAVEPOINT`/`ROLLBACK TO` via `tx.ExecContext` (the same primitive `savepointTx` uses today, `tenant_context.go:190-200`) — simpler and more visible than the ConnPool trick.
- Replace the regex lint (`rls_bypass_lint_test.go`) with a stronger one: forbid `sqlc.New(` anywhere except the single `querier` helper, so no code can obtain a non-RLS querier by accident.

### 5.2a Decision amendment (2026-09-04) — sqlc on pgx, dedicated pool

Per direction, sqlc is generated for **pgx** (`sql_package: "pgx/v5"`). This changes *only* the RLS-transaction ownership; the coexistence sequencing, dynamic-filter tiers (§5.3), JSONB overrides (§5.4), and financial-first pilot are unchanged. `pgx/v5` is already a dependency (River, `river_runtime.go:34`), so no new module.

**Why the driver choice is load-bearing (recap of §3.2):** the request's tenant tx is a lib/pq `*sql.Tx`; a pgx querier needs a `pgx.Tx` and *cannot* ride it. Running sqlc-pgx on a pool that lacks the tenant GUC would **silently bypass RLS** — the one unacceptable outcome. So going pgx forces a deliberate choice of *who owns the RLS tx*.

**Pilot topology — dedicated, fenced `pgxpool` (two pools), collapsing to one later.** sqlc-pgx gets its **own small `pgxpool`**, fenced exactly like River's, while GORM stays on the proven lib/pq pool **untouched**. This confines all pgx risk (type strictness vs lib/pq across the 583 raw-SQL sites + 355 jsonb columns; re-wiring the Vault dynamic-creds connector at `postgres.go:102`) to the new financial repos instead of swapping the driver under all existing GORM traffic. Downsides of going single-pool *now* (via `stdlib.OpenDBFromPool`): it is an app-wide driver + Vault-connector change coupled to an unproven migration, it still does **not** let GORM and sqlc share one transaction (different tx objects even on one pool), and it needs two RLS-setup paths regardless. **End-state:** once GORM is retired, collapse to a single pgx pool and drop lib/pq — reversible and deferred, not on the pilot's critical path.

**Invariants (independent of the driver):**
- **Never** a GORM write and a sqlc write in one transaction — they are different tx objects even on one pool. Cross-module writes stay event/outbox-driven (already the MAAGI pattern). Within the financial module, one `RunInTenantTx` spans all of a request's sqlc ops (atomic + single RLS setup).
- Budget the dedicated pool (small; `MaxConns` ~5–10 for the pilot) together with GORM's pool and River's against Postgres `max_connections` (100 in dev).

**The RLS wrapper (pgx form).** Two helpers in `internal/shared/infrastructure/database`, mirroring `RunInBackgroundRLSContext`/`RunInSystemContext` but on `pgx.Tx`, reusing the same `executionRole` (`DB_EXECUTION_ROLE` — `app_user` in prod, empty→skipped in dev). They use **`SET LOCAL ROLE`** + `set_config(…, is_local=true)` — both transaction-scoped, so a pooled pgx connection can never leak the role (an improvement over today's non-local `SET ROLE`) — and they **fail closed** (a tenant op with empty `tenantID` errors rather than running unscoped):

```go
// RunInTenantTx runs fn inside a pgx tx with RLS established (SET LOCAL ROLE +
// tenant/user GUCs). sqlc queriers bind to the tx: q := financialdb.New(tx).
func RunInTenantTx(ctx context.Context, pool *pgxpool.Pool, tenantID, userRole string,
    fn func(ctx context.Context, tx pgx.Tx) error) (err error) {
    if tenantID == "" {
        return fmt.Errorf("RunInTenantTx: empty tenantID (use RunInSystemTx for cross-tenant work)")
    }
    tx, err := pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() {
        if err != nil {
            _ = tx.Rollback(ctx)
        }
    }()

    if executionRole != "" { // controlled config identifier, not user input
        if _, err = tx.Exec(ctx, "SET LOCAL ROLE "+pgx.Identifier{executionRole}.Sanitize()); err != nil {
            return fmt.Errorf("SET LOCAL ROLE %s: %w", executionRole, err)
        }
    }
    if _, err = tx.Exec(ctx,
        "SELECT set_config('app.current_tenant_id', $1, true), set_config('app.current_user_role', $2, true)",
        tenantID, userRole); err != nil {
        return err
    }
    if err = fn(ctx, tx); err != nil {
        return err
    }
    return tx.Commit(ctx)
}

// RunInSystemTx: SET LOCAL ROLE, no tenant GUC — for cross-tenant/system reads
// that go through SECURITY DEFINER functions (e.g. app.list_role_permissions).
// Also the entry point the Casbin adapter (Track B) uses to load its policy catalog.
func RunInSystemTx(ctx context.Context, pool *pgxpool.Pool,
    fn func(ctx context.Context, tx pgx.Tx) error) (err error) {
    tx, err := pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer func() {
        if err != nil {
            _ = tx.Rollback(ctx)
        }
    }()
    if executionRole != "" {
        if _, err = tx.Exec(ctx, "SET LOCAL ROLE "+pgx.Identifier{executionRole}.Sanitize()); err != nil {
            return fmt.Errorf("SET LOCAL ROLE %s: %w", executionRole, err)
        }
    }
    if err = fn(ctx, tx); err != nil {
        return err
    }
    return tx.Commit(ctx)
}
```

**Guardrails (mirror the existing RLS lint):**
- sqlc `New(...)` may be called **only** inside these helpers (bind the querier to the RLS tx). A source-grep test forbids `New(` on any sqlc-generated package elsewhere — the pgx analogue of `rls_bypass_lint_test.go`.
- **Parity test:** assert `RunInTenantTx` sets the identical role + GUC keys/values as `RunInBackgroundRLSContext`, so the two isolation paths cannot drift while both exist.
- **Fail-closed spike (the go/no-go before any write migrates):** prove that a query issued on the dedicated pool *outside* these helpers is denied by RLS/grants (no rows / permission denied) — i.e. the pool carries no ambient tenant visibility.

**Shared with Casbin (Track B):** the Casbin adapter's policy load reads the system-scoped `user_management` catalog (RLS-hidden from tenant context; today via `app.list_role_permissions` SECURITY DEFINER). It uses `RunInSystemTx` (or those functions directly) — so Tracks B and C build on this one convention instead of inventing two RLS-in-raw-SQL patterns.

### 5.3 Dynamic filters and pagination (sqlc's weak axis)

Three tiers, apply the cheapest that fits each method:

1. **Fixed-shape queries (the majority)** — e.g. `GetByID`, `ListByStatus`, the numbering UPSERT+`RETURNING`, count queries: one `.sql` query each, fully generated. Pagination = a `-- name: ListX :many` with `LIMIT $n OFFSET $m` plus a `CountX :one`, matching today's `(items, total)` repo signature and the `PaginationParams`/`SendPaginatedResponse` envelope (`internal/shared/presentation/pagination.go`).
2. **A few optional filters** — use `sqlc.narg` + `COALESCE`/`(@x::type IS NULL OR col = @x)` to make a single static query handle nullable filters. Good up to ~3-4 optional predicates.
3. **Genuinely combinatorial search** — the conditional-reassignment idiom (`query = query.Where(...)` per non-nil field) appears in **41 repository files**. Canonical case: `SearchByCriteria`/`Search` with ~25 optional predicates (`internal/modules/maintenance/infrastructure/repositories/maintenance_request_repository.go:306-360`; also the 89-`.Where` `search/.../postgres_search_repository.go`, and `property_repository.go:267-297` with subquery `NOT IN`/`EXISTS` filters). Build these with **squirrel** against the same `DBTX`, or leave them on GORM until last. Do not contort sqlc for these.

**Hardest-to-migrate repository** (do it last, or leave on hand-SQL): `internal/modules/owner/infrastructure/repositories/owner_portal_repository.go` (~2,591 lines, 35 `.Raw` sites) — multiple CTEs (`:1951`, `:1981`), `COUNT(*) FILTER (WHERE …)`, correlated `EXISTS`, cross-schema joins (owner/rental/property/financial), JSONB money extraction (`(amount_due->>'amount')::BIGINT`, `:1007`), and `jsonb_array_elements_text(...)::uuid` unnesting (`:1073`). Runner-up: `rental/.../renter_portal_repository.go` (~1,618 lines, 25 `.Raw`). These complex CTEs are actually a **good** sqlc target (static SQL, typed results) *except* where they also build filters dynamically — those parts stay on squirrel. One genuine window-function case exists (`LAG(...) OVER (…)`, `health/.../service_health_snapshot_repository.go:319`) and ports cleanly as a named sqlc query.

### 5.4 JSONB and custom types

sqlc `overrides` point the generated columns at the existing domain types, which already satisfy `driver.Valuer`/`sql.Scanner`:
- `Money` → JSON `{amount,currency}` (`internal/shared/domain/value_objects.go:645-682`, `GormDataType()="jsonb"`).
- `JSONMap` (`value_objects.go:687-706`), `StatementOpenInvoices` (`internal/modules/financial/domain/renter_statement.go:24-45`), and the ~40 other Valuer/Scanner enums/slices catalogued across financial/rental.
Because Value/Scan are driver-agnostic (`json.Marshal`/`Unmarshal`), they work identically under sqlc's `database/sql` output — **no re-modelling** of the 355 `type:jsonb` columns.

### 5.5 Pilot and sequencing

```mermaid
flowchart LR
  P0[Phase 0 spike: sqlc config plus querier helper plus RLS integration test] --> P1[Phase 1 pilot: numbering plus one financial read repo]
  P1 --> P2[Phase 2 financial module writes with savepoints and RETURNING]
  P2 --> P3[Phase 3 roll module-by-module, dynamic search stays on squirrel or GORM]
  P3 --> P4[Phase 4 delete GORM callback shim when last repo migrates]
```

- **Phase 0 — spike (de-risk the crux).** Add sqlc config (`sql_package: database/sql`, `engine: postgresql`, overrides for Money/JSONMap). Generate one trivial query. Write an **integration test on the populated dev DB** (not a testcontainer — memory: `feedback_smoke_on_populated_db_not_testcontainer.md`) proving: (i) a sqlc query through `querier(ctx)` sees only the tenant's rows, (ii) it fails closed as `maagi_app` without `SET ROLE`, (iii) `RunInBackgroundRLSContext` + sqlc isolates correctly. This test is the acceptance gate for the whole effort.
- **Phase 1 — pilot.** Migrate `internal/shared/numbering/repository.go` (self-contained, has the UPSERT+`RETURNING` and RLS via `GetDB`) and one financial **read** repo. Financial is chosen deliberately: it is the most RLS-tx-routed module (292 `GetDB` sites), so it exercises the hard isolation path, and it has the strongest test coverage (`rls_context_propagation_test.go`, the bypass lint).
- **Phase 2 — financial writes.** Prove Create/Update/Delete + savepoint isolation for imports, + the SECURITY DEFINER reads.
- **Phase 3 — roll out** module-by-module. For each repo: port fixed-shape queries to sqlc; keep dynamic `SearchByCriteria` on squirrel/GORM. Modules that are *not* RLS-tx-routed today (maintenance, tax — see §2.1) get their isolation upgraded to the `querier`/RLS-tx path as a correctness bonus during migration.
- **Phase 4 — decommission.** When the last GORM repo is gone, delete `RegisterTenantContextCallbacks`, `SavepointConnPool`, and the callback shim (`tenant_context.go:104-277`); GORM leaves `go.mod`.

### 5.5a Progress + forward roadmap (2026-09-06)

The original §5.5 phasing (spike → pilot → writes → rollout → decommission) is partly delivered. This subsection is the current authority on **what is done** and the **forward sequence**; §5.5 is retained as the original framing.

**Done (financial pilot):**
- Phase-0 spike + RLS fail-closed gate; fenced pilot `pgxpool` wired at startup behind `SQLC_FINANCIAL_PILOT_ENABLED` (default ON).
- Financial **reads** pilot: renter-statement `FindByID`/`FindByLease`/`ListForTenant` on sqlc.
- pgx **numbering** (`InvoiceNumberer.NextOnTx` over `numbering.PgxRepository`) — gap-free, in the caller's tx.
- pgx **transactional outbox** writer (`outbox.SaveEventOnTx`) — additive; relay reads raw SQL (driver-agnostic); 51 GORM `SaveEvent` callers untouched.
- Financial **writes** fully on pgx and **GORM-free** (Phase 0 complete — see below): `InvoiceService.CreateInvoice` (HTTP + recurring-generation), `RecurringInvoiceGenerator` (rolling sweep), `FirstInvoiceGenerator` (activation), `OpeningBalanceGenerator` (carried-arrears seed), `LegacyInvoiceImportService.UpsertLegacyInvoice`, and avis issuance — each persists atomically via `RunInTenantTx` (probe + gap-free numbering + insert + outbox), with the GORM write branches, the numbering-GORM path, and the writes flag all removed. Prod-validated.
- Prod `NOINHERIT`/`SET ROLE` hardening surfaced by the first stale-prod deploy: River pool `AfterConnect SET ROLE` (#737), inbox-claim `RunInSystemContext` (#738), scheduling-startup `RunInSystemContext` (#742). See `feedback_dedicated_pgx_pool_needs_afterconnect_set_role`.

**Forward phases:**

- **✅ Phase 0 — close out financial writes — COMPLETE (PRs #745–#753).** The dual GORM/pgx write dispatch is gone: every invoice writer + the avis issuer persist pgx-only. Delivered as verified per-writer increments — flag gating removed to make pgx mandatory (Step 1, #745); GORM write branch deleted per writer — legacy import (#746), recurring (#747), first-invoice (#748), invoice service (#749), avis issuer (#750), opening-balance (#751, the last writer, which had never had a pgx path); the numberers' GORM `Next`/`Assign` + `numbering.Repository` fields retired (#752); and the `SQLC_FINANCIAL_PILOT_WRITES_ENABLED` flag definition removed end to end (#753). **One-way door passed** — there is no GORM write fallback left in the financial module. The GORM/sqlc split is kept per-repository (e.g. `invoice_repository.go` GORM vs `invoice_pgx_writer.go` pgx) so the eventual GORM deletion is a file removal, not a surgical edit.
- **Phase 1 — finish the financial module.** Migrate the remaining financial **reads** to sqlc (invoices, payments, ledger) behind the reads flag, and the remaining financial **writes** (payments, ledger legs, expenses, disbursements, owner accounts) to pgx. Endpoint: financial touches zero GORM → the fenced pilot pool becomes financial's only pool.
- **⭐ Phase 2 — per-request pgx unit-of-work — FOUNDATION DELIVERED.** `database.PgxUoW` is a lazy, tenant-scoped pgx tx that `TenantContextMiddleware` attaches to every tenant request; a migrated handler/repo gets it via `database.RequestTx(ctx)`, and it commits/rolls-back with the response, mirroring the GORM tx. **Lazy + coexisting**: it opens no pgx connection unless a handler calls `RequestTx`, so it's a no-op until a handler opts in, and it runs alongside the GORM RLS tx during the migration (two txns per request until a handler is fully on pgx; collapses to one when GORM is gone). RLS-setup posture is shared with `RunInTenantTx` via `beginTenantTx` (SET LOCAL ROLE + tenant GUCs, fail-closed). Wired from `SetPilotPool` at startup; integration-tested (lazy, RLS-scoped commit, rollback, fail-closed, `RequestTx`). **Remaining:** migrate handlers onto `RequestTx` and move the ~51 outbox `SaveEvent` callers onto the request tx as modules move. The `SET ROLE`/`NOINHERIT` discipline (the recurring prod-bug class) is now the UoW default, not a per-caller concern.
- **Phase 3 — module-by-module (vertical slices, flag-gated, parity-tested).** Per module: `schema.sql` + sqlc queries + pgx repos wired into the Phase-2 UoW; replicate GORM hooks in mappers (as done for `InvoiceItem.BeforeCreate`); GORM↔pgx parity tests. Suggested order by entanglement/risk: owner → rental → property → tax/maintenance → user/auth → the rest.
- **Phase 4 — collapse pools + delete GORM.** Drop the lib/pq/GORM pool, remove the GORM dependency, collapse to a single pgx pool, delete `RegisterTenantContextCallbacks` / `SavepointConnPool` / the callback shim and all dual-dispatch flags.

**Optimizations (2026-09-06) — force-multipliers to parallelize the removal:**

- **Schema is Goose-owned already; the AutoMigrate→Goose test-harness conversion is NOT a prerequisite for sqlc.** Runtime GORM AutoMigrate was deleted (#756), so prod schema is 100% Goose-owned and sqlc generates against the real schema regardless of a module's *test* harness. Convert a module's harness (AutoMigrate→Goose) *as part of that module's sqlc work* (you need real-schema tests then anyway) — not as a separate up-front module-by-module sweep. maintenance is done (#758, CI-fixed #760); do not chase the other harnesses on their own.
- **Schema.sql is generated from the migrations (#761).** `make sqlc-schema` applies all Goose migrations to a throwaway Postgres and `pg_dump`s the whole-DB schema → `internal/infrastructure/database/sqlc/schema.sql`; `omit_unused_structs` keeps each queries dir's gen scoped. Authoring sqlc queries for **any** module now needs zero schema hand-editing. (sqlc's own parser can't replay our 400+ migrations — StatementBegin/enum-ALTER — even in `managed` mode; the pg_dump pipeline is required.)
- **With the UoW (Phase 2) + generated schema, modules migrate in PARALLEL, not financial-first-serial.** A module's independent read-repos share no files (only the wired pool) → draftable concurrently; reads run via `RequestTx`/`RunInTenantTx`, writes via the UoW. Same-file repos (the ~36-read invoice repo) stay internally serial; integration-test verification is container-serial. The only hard cross-module gate — the per-request pgx UoW — is now in place.

**Scheduling-on-River (parallel GORM-removal contributor).** Consolidating all scheduling onto River (retiring the robfig/cron `financial_scheduler` + the `messaging.tenant_schedules` cron scheduler — backlog #743) deletes a GORM-backed subsystem outright (`PostgresTenantScheduleRepository` + the `SchedulingModule` CRUD surface), so it counts toward GORM removal and can proceed independently of the module ordering above.

### 5.6 Verification / benchmark approach

- Correctness gate per repo: the Phase-0 RLS integration test, re-run against each migrated repo; keep/extend `rls_context_propagation_test.go`.
- Parity: run old (GORM) and new (sqlc) implementations behind the repository interface in test and diff results on the dev DB.
- Performance: micro-benchmark the hottest list endpoints (dashboard queries) old vs new with `go test -bench` + `pprof`; the expected win is fewer allocations (no reflection) and eliminated N+1, not driver speed. Publish before/after in this doc's revision history. Do **not** claim a perf win without numbers.

---

## 6. Risks and rollback

| Risk | Likelihood | Mitigation / rollback |
|---|---|---|
| A sqlc repo silently escapes RLS (new pool / wrong querier) | Med | Single `querier` entrypoint + lint forbidding `sqlc.New` elsewhere; Phase-0 fail-closed test; smoke on populated dev DB where prod-like `NOINHERIT` bites (memory: `feedback_smoke_on_populated_db_not_testcontainer.md`). |
| Dynamic search queries don't fit sqlc | High (known) | Explicitly out-of-scope for sqlc — squirrel or stay-on-GORM (§5.3). Not a blocker. |
| GORM/sqlc coexistence bugs (shared `*sql.Tx`) | Low | Both speak the same `database/sql` tx; savepoints keep failures isolated; per-repo rollback (revert one file). |
| lib/pq is in maintenance mode; sqlc `database/sql` output tuned for pgx-stdlib | Low-Med | Works with lib/pq today; if a driver swap is wanted, `pgx`'s `stdlib` adapter is drop-in for `database/sql` and would let the *same* sqlc code and the *same* `*sql.Tx` plumbing run on pgx — a future, separate optimization, not a prerequisite. |
| Scope creep into a big-bang rewrite | Med | Coexistence is mandatory; no phase migrates more than one module; GORM stays until Phase 4. |
| Team unfamiliarity with sqlc workflow | Low | sqlc is build-time only, no runtime concepts; smaller surface than GORM's callback model. |

**Rollback posture:** every phase is independently reversible because the GORM implementation of each repository stays in place behind the interface until its sqlc replacement passes the parity + RLS gates. There is no point at which the system depends on a half-migrated repo.

---

## 7. Baseline — "do nothing" / "optimize GORM instead"

A fair comparison must include not migrating:

- **Do nothing.** Zero cost, zero risk today. The debts persist: the regex-guarded RLS shim, non-uniform isolation across modules (§2.1), and 583 untyped `.Raw`/`.Exec` sites. Acceptable if data-layer churn is low and no team pain is reported — but it leaves the authz-Casbin proposal's assumed "GORM exit" unfulfilled.
- **Optimize GORM in place** (cheaper middle path):
  1. Make the RLS tx path mandatory — replace bare `r.db.WithContext` in maintenance/tax/property with `GetDB(ctx, r.db)` and extend the bypass lint repo-wide. Closes the *isolation-uniformity* gap without any new dependency. **Recommend doing this regardless** — it is strictly good and is a prerequisite cleanup either way.
  2. Add `dbresolver`/prepared-statement caching and audit `.Preload` sites for N+1. Modest, measurable throughput wins.
  3. Convert the highest-risk untyped `.Raw` sites to reviewed SQL with explicit result structs (a manual sqlc, essentially).
  This retires the *performance* and *uniformity* concerns but not the *structural* ones (reflection, callback fragility, no compile-time SQL). It is the right choice if the org wants improvement without a multi-quarter migration.

**Guidance:** if the appetite is "reduce risk now, cheaply," do the §7 optimize-GORM cleanup (especially item 1) and defer sqlc. If the appetite is "make the data layer boring, explicit, and compiler-checked, and finish the GORM exit the authz work already assumes," adopt sqlc per §5. The two are compatible: §7 item 1 is a no-regret prerequisite for either.

---

## 8. Open questions

1. **Do we commit to the eventual GORM exit, or only to stopping new GORM?** The phased plan works either way, but Phase 4 (deleting the shim) only pays off if we finish.
2. **lib/pq vs pgx-stdlib for the runtime pool.** Out of scope here, but sqlc-on-`database/sql` makes a later pgx-stdlib swap low-risk. Worth a follow-up proposal.
3. **squirrel vs `sqlc.narg`+COALESCE for the dynamic minority** — pick one convention to avoid two styles. Recommend squirrel for >4 optional predicates, `narg` below.
4. **Ownership of `.sql` files** — colocate `queries/*.sql` per module (mirrors the DDD layout) vs a central `db/queries` dir. Recommend per-module to keep bounded contexts intact.
5. **Interaction with the Casbin proposal** — the custom Casbin adapter reads `user_management.*`; if it lands first, generate its adapter queries with sqlc from day one rather than GORM `.Raw`.
</content>
</invoke>
