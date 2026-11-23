# sqlc Financial Pilot (Track C) — Progress and Status Register

**This is the single current entry point for the sqlc financial pilot.** The
authoritative design is `gorm-to-sqlc-migration.md` (esp. §5.2a "Decision
amendment — sqlc on pgx, dedicated pool" and §5.5 "Pilot and sequencing"). This
file tracks what is actually shipped vs pending for the pilot, code-verified.

**Status:** Living index — code-verified 2026-09-04.
**Gate result:** **GO** (Phase 0 fail-closed RLS spike passed — see §4/§5).
**Authority note:** the proposal's `**Status:**` header drifts; this file is the
code-verified truth for the pilot's increment state.

## Revision History

| Date | Change |
|------|--------|
| 2026-09-04 | Initial register. Increment 1 (Phase 0 spike + Phase 1 pilot query) shipped: pgx RLS helpers, fenced pilot pool, sqlc config + generated `GetRenterStatementByID`/`CountRenterStatements` with Money/JSONB overrides, `NewQuerier` binding, and the fail-closed RLS spike. Gate = **GO**. |
| 2026-09-04 | Increment 2 (Phase 1 pilot cut-over) shipped: pilot pgx pool now wired into bootstrap (flag-gated, `Close()` on shutdown); the first standalone financial read — `RenterStatementRepository.FindByID` — migrated to sqlc behind its unchanged interface (GORM retained as fallback); guardrail lint forbidding `financialdb.New(` outside `NewQuerier`; integration + mapping tests added. |
| 2026-09-04 | Increment 3 (Phase 2 — finish `RenterStatementRepository` reads): `FindByLease` migrated to sqlc (new `ListRenterStatementsByLease :many`); `ListForTenant` (optional renter/lease filters × LatestPerLease × pagination) migrated to sqlc via the **`sqlc.narg` "NULL OR =" idiom** + a DISTINCT-ON subquery, dispatched on `LatestPerLease`, over `RunInTenantTx`. `FindByLeasePeriod` deliberately **left on GORM** — its sole caller is the issuer idempotency probe inside a GORM write tx, so it is not standalone. New integration tests (FindByLease + ListForTenant all modes + cross-tenant + GORM parity) run and **pass** against real Postgres 17. |
| 2026-09-04 | C-writes increment 1 (numbering-on-pgx capability) shipped: `numbering.PgxRepository` reserves the gap-free counter and reads the active scheme on a `pgx.Tx` using SQL byte-identical to the GORM path; `TemplateGenerator` narrowed to a `SequenceReserver` interface so the SAME pure formatter drives both drivers (no duplication); **no runtime caller rewired** — invoice + statement numbering stay on GORM. Integration tests (gap-free sequential + concurrent, rollback-releases, GORM parity, GetActiveScheme parity) run and **pass** against real Postgres 17. |
| 2026-09-04 | C-writes increment 2 (renter-statement WRITE on one pgx tx) shipped: the LIVE avis-issuance mutation — idempotency probe + gap-free number reservation + `Create` — now runs inside ONE `database.RunInTenantTx` when the pilot flag is on; gather-reads (invoice/account/arrears) + renter-code resolution stay on GORM/plain reads outside the tx; GORM write path retained as the flag-off fallback (today's exact behavior). New sqlc `FindRenterStatementByLeasePeriod`/`CreateRenterStatement`; tx-bound `FindByLeasePeriodOnTx`/`CreateOnTx` on the repo (off the domain interface); `StatementNumberer.NextOnTx` + `ResolveRenterCode`; issuer `WithSQLCPilot`. Integration tests (happy-path RLS-scoped, idempotent redelivery, rollback-releases-number, GORM↔pgx parity) run and **pass** against real Postgres 17. |
| 2026-09-04 | Increment 3 revision: **dropped the squirrel dependency**. `ListForTenant`'s first cut used squirrel, but with only 2 optional filters + 1 LatestPerLease toggle it fits sqlc's `narg` tier, not squirrel's combinatorial tier. Reimplemented with four generated queries (list/count × all-periods/latest-per-lease) using `sqlc.narg`; `github.com/Masterminds/squirrel` removed from go.mod/go.sum. squirrel deferred until a genuinely combinatorial query needs it. |

---

## 1. Objective

De-risk the GORM→sqlc migration by proving, on the hardest constraint (RLS +
per-transaction `SET ROLE` + tenant GUCs), that generated sqlc code running on a
**dedicated pgx pool** isolates tenants exactly like the existing GORM/lib-pq
path — and fails **closed** when misused. This increment is the pilot's go/no-go
gate. It ships no runtime behaviour change: no request path calls the new code
yet; GORM is untouched.

Driver decision (governing): **sqlc on `pgx/v5` over a dedicated, RLS-fenced
`pgxpool`**, per `gorm-to-sqlc-migration.md` §5.2a. This reverses the original
§5.2 `database/sql` sub-decision; the rationale and the preserved isolation
contract are documented there.

## 2. What shipped this increment (files)

| Area | File | Notes |
|---|---|---|
| pgx RLS helpers | `internal/shared/infrastructure/database/pgx_tenant_context.go` | `RunInTenantTx` / `RunInSystemTx`; reuse the existing package-level `executionRole` and the `app.current_tenant_id` / `app.current_user_role` GUC keys; `SET LOCAL ROLE` (tx-scoped) via `pgx.Identifier{}.Sanitize()`; empty tenantID fails closed |
| Fenced pilot pool | `internal/shared/infrastructure/database/pgx_pilot_pool.go` | `NewPilotPgxPool` (`MaxConns: 5`), modelled on `jobs.NewRiverPool`; startup wiring left as a documented TODO (see §6) |
| sqlc config | `sqlc.yaml` (repo root) | `sql_package: pgx/v5`; overrides map jsonb→`domain.JSONMap`, the three Money columns→`domain.Money`, `open_invoices`→`financialdomain.StatementOpenInvoices` (aliased to avoid the two-`domain`-package collision) |
| sqlc schema input | `internal/infrastructure/database/sqlc/schema.sql` | generated by `make sqlc-schema` (pg_dump of the migrated DB); whole-DB, codegen-only| mirrors the columns of the `renter_statements` migration; not executed, codegen-only |
| Pilot queries | `internal/modules/financial/infrastructure/sqlc/queries/renter_statement.sql` | `GetRenterStatementByID :one` (RLS-scoped, no tenant predicate) + `CountRenterStatements :one` |
| Generated code | `internal/modules/financial/infrastructure/sqlc/gen/*.go` | `sqlc v1.31.1`, pgx/v5 output; regenerate with `make sqlc-gen` |
| Querier binding | `internal/modules/financial/infrastructure/sqlc/querier.go` | `financialsqlc.NewQuerier(tx pgx.Tx)` — the ONLY sanctioned way to get a querier |
| Build target | `Makefile` (`sqlc-gen`) | installs sqlc if missing, runs `sqlc generate` |
| RLS spike test | `internal/shared/integration_tests/sqlc_pilot/sqlc_rls_spike_test.go` | own test binary (isolates the `executionRole` global); uses `SetupTestDatabase` |

## 2b. What shipped in Increment 2 (Phase 1 cut-over)

This increment turns the pilot from "proven in a spike" into "a real request-path
read runs on sqlc", behind a flag, with GORM retained as the fallback.

| Area | File | Notes |
|---|---|---|
| Feature flag | `internal/shared/config/feature_flags.go` | `SQLCFinancialPilotEnabled` (json `financial.sqlc_pilot_enabled`), **default ON**; env override `SQLC_FINANCIAL_PILOT_ENABLED`; accessor `IsSQLCFinancialPilotEnabled()` on the global-flags system (same mechanism as `InvoiceGenerationEnabled`) |
| Bootstrap wiring | `cmd/api/main.go` | opens one `NewPilotPgxPool(cfg.GetAppDatabaseDSN())` at startup when the flag is on (non-fatal on error → falls back to GORM), stores it on `Application.PilotPgxPool` before modules initialise |
| App container | `cmd/api/bootstrap/application.go` | new `PilotPgxPool *pgxpool.Pool` field; `Shutdown` calls `PilotPgxPool.Close()` **before** the app DB close (`app.Shutdown` runs from `bootstrap.StartServers` on SIGINT/SIGTERM) |
| Module injection | `cmd/api/bootstrap/modules/financial.go` | `NewRenterStatementRepository(app.DB, app.PilotPgxPool)` — nil pool ⇒ GORM path |
| Migrated read | `internal/modules/financial/infrastructure/repositories/renter_statement_repository.go` | `FindByID` now dispatches: `findByIDSQLC` (via `RunInTenantTx` + `NewQuerier`) when a pilot pool is present, else `findByIDGORM` (unchanged). Interface + signature unchanged; adds sqlc→domain mapping helpers |
| Extended pilot query | `internal/modules/financial/infrastructure/sqlc/queries/renter_statement.sql` | `GetRenterStatementByID` now also selects `period_start/period_end/created_at/updated_at/created_by/updated_by` so the sqlc result fully populates the domain entity (the DTO needs the periods). Regenerated via `make sqlc-gen`; row type is now the full `FinancialRenterStatement` model |
| Guardrail lint | `internal/modules/financial/infrastructure/sqlc/rls_bypass_lint_test.go` | build-failing static test: forbids `financialdb.New(` anywhere except `querier.go` (`NewQuerier`) and the generated `gen/` package. Verified it fails on a planted violation |
| Integration test | `internal/shared/integration_tests/sqlc_pilot/renter_statement_read_test.go` | drives `FindByID` through the real repository seam (sqlc path + GORM path) and asserts tenant-scoped result, cross-tenant invisibility, and GORM↔sqlc parity |
| Mapping unit test | `internal/modules/financial/infrastructure/repositories/renter_statement_sqlc_mapping_test.go` | DB-free proof of the sqlc-row→domain mapping (periods, money/JSONB, audit fields, null handling); CI-runnable without testcontainers |

### Why `FindByID` is a safe first read

It is genuinely standalone: the only caller is `loadStatementFromPath` in the
renter-statement GET handlers. Those are read-only requests — no GORM write
executes earlier in the same request — so routing this read to a **separate**
short pgx tx cannot break read-your-writes. (The request still opens an ambient
GORM RLS tx via `TenantContextMiddleware`, but nothing has written to it before
`FindByID` runs.) The sqlc query has no `tenant_id` predicate by design; RLS on
the `RunInTenantTx` connection provides the same scoping the GORM predicate did,
so a cross-tenant id resolves to `(nil, nil)` exactly as before.

`tenantID` comes from the method arg (as the GORM path received it); `userRole`
is read from the request context via `database.UserRoleFromContext`, the same
value `TenantContextMiddleware` set for the GORM RLS tx.

### Increment 2 test execution status

- **Build/vet:** `go build ./cmd/api/... ./internal/shared/... ./internal/modules/financial/...` is green; the touched packages `go vet` clean (the one pre-existing `GetSnapshot` "copies lock value" warning on `feature_flags.go` predates this work).
- **Guardrail lint + mapping units + flag tests:** pass locally (`sqlc`, `repositories`, `config` packages). The lint was confirmed to **fail** on a planted `financialdb.New(` call, so it is not vacuous.
- **Integration test (`renter_statement_read_test.go`):** compiles + vets and is CI-runnable, but could **not** be executed on this workstation — the same testcontainers/podman blocker as the Phase-0 spike (a stale podman gvproxy left the docker-compat forward socket missing; the running dev stack made restarting the machine inadvisable). Re-run on any host with a working testcontainers runtime: `go test ./internal/shared/integration_tests/sqlc_pilot/ -run Integration -v`.

## 2c. What shipped in Increment 3 (Phase 2 — finish this repo's reads)

Phase 2 completes the migration of `RenterStatementRepository`'s standalone
reads — all on **plain sqlc** (the `narg` idiom covers the optional filters; no
query builder needed yet).

| Area | File | Notes |
|---|---|---|
| Fixed-shape read | `internal/modules/financial/infrastructure/repositories/renter_statement_repository.go` | `FindByLease` now dispatches: `findByLeaseSQLC` (via `RunInTenantTx` + `NewQuerier`) when a pilot pool is present, else `findByLeaseGORM` (unchanged) |
| New sqlc query | `internal/modules/financial/infrastructure/sqlc/queries/renter_statement.sql` | `ListRenterStatementsByLease :many` — one bound param (`lease_id`), no tenant predicate (RLS scopes); `ORDER BY as_of_date DESC`. Regenerated via `make sqlc-gen` |
| Filtered/paginated read | `renter_statement_repository.go` | `ListForTenant` now dispatches: `listForTenantSQLC` (generated queriers over `RunInTenantTx`, rows mapped via `renterStatementRowToDomain`) when a pilot pool is present, else `listForTenantGORM` (unchanged). Selects the all-periods or LatestPerLease query pair on `filter.LatestPerLease`; optional UUID filters bound as nil `pgtype.UUID` when unset (`optionalPgUUID` helper) |
| New sqlc queries | `queries/renter_statement.sql` | Four narg-based queries: `ListRenterStatementsForTenant`/`CountRenterStatementsForTenant` (all periods) and `ListLatestRenterStatementsPerLease`/`CountLatestRenterStatementsPerLease` (DISTINCT ON collapse in a subquery so pagination composes). Optional filters via `(sqlc.narg('x')::uuid IS NULL OR col = sqlc.narg('x'))`; no tenant predicate (RLS); ordering mirrors GORM for parity |
| Dependencies | `go.mod` / `go.sum` | **No new dependency.** (An earlier cut of `ListForTenant` used `github.com/Masterminds/squirrel`; it was dropped in favor of the sqlc `narg` approach and removed via `go mod tidy`.) |
| Integration test | `internal/shared/integration_tests/sqlc_pilot/renter_statement_list_read_test.go` | drives `FindByLease` and `ListForTenant` (all modes) through the real repo seam; asserts ordering/collapse, cross-tenant invisibility (RLS), and GORM↔sqlc parity across five filter combinations |

### `FindByLeasePeriod` is intentionally NOT migrated

Its **only** caller is `RenterStatementIssuer.IssueForInvoice`'s idempotency
probe, which runs inside the issuing event handler's GORM **write** transaction
(`database.RunInBackgroundRLSContext` → `numberer.Next` → `Create`, one tx). The
probe must observe that transaction's snapshot; routing it onto the pilot pool's
separate pgx tx would split the read from the write it guards — violating the
pilot's standalone-reads-only rule and the "never a GORM write + sqlc in one tx"
invariant. Its doc comment records this. It stays on GORM until the issuer's whole
write unit-of-work moves to pgx/sqlc (a Phase-2/3 writes increment).

### Why plain sqlc (not squirrel) for `ListForTenant`

`ListForTenant` has only **two** optional equality filters plus one
`LatestPerLease` toggle — that is sqlc's `narg` tier, not squirrel's
combinatorial tier (`gorm-to-sqlc-migration.md` §5.3). The optional filters ride
on the `(sqlc.narg('x')::uuid IS NULL OR col = sqlc.narg('x'))` idiom in a single
static query each (a nil narg short-circuits its branch to TRUE), and the
`LatestPerLease` toggle is a plain two-way dispatch between the all-periods query
pair and the DISTINCT-ON query pair. No query is combinatorial, so no builder is
warranted. Row mapping reuses `renterStatementRowToDomain`, so the generated-model
row type is the single mapping for every read. squirrel stays deferred until a
genuinely combinatorial query (many independent optional predicates) needs it.

### Increment 3 test execution status

- **Build/vet:** `go build ./cmd/api/... ./internal/shared/... ./internal/modules/financial/...` green; `go vet ./internal/shared/integration_tests/sqlc_pilot/` clean; `go mod tidy` run (leaves no squirrel in go.mod/go.sum).
- **Guardrail lint:** `TestNoDirectFinancialDBNew` still passes (every read goes through `NewQuerier`/`RunInTenantTx`, no direct `financialdb.New`).
- **Integration tests:** executed against real Postgres 17 via testcontainers/podman (`make test-integration` runtime, PR #717). `TestRenterStatementListReadsSQLCIntegration`, `TestRenterStatementFindByIDSQLCReadIntegration`, and the Phase-0 spike all **PASS**.

## 3. Phased checklist

Phases follow `gorm-to-sqlc-migration.md` §5.5.

```mermaid
flowchart LR
  P0[Phase 0 spike: config, pgx helpers, RLS gate] --> P1[Phase 1 pilot: one financial read + numbering]
  P1 --> P2[Phase 2 financial writes: savepoints, RETURNING]
  P2 --> P3[Phase 3 roll module-by-module]
  P3 --> P4[Phase 4 delete GORM callback shim]
```

| # | Phase 0 item | Status |
|---|---|---|
| 0.1 | sqlc config targeting pgx/v5 for financial, with Money/JSONB overrides | Done |
| 0.2 | Generate one pilot query as proof | Done (`GetRenterStatementByID` + `CountRenterStatements`) |
| 0.3 | pgx RLS helpers mirroring the GORM contract (same role + GUC keys) | Done |
| 0.4 | Dedicated fenced pgxpool constructor | Done (`NewPilotPgxPool`) |
| 0.5 | Single sanctioned `NewQuerier(tx)` binding | Done |
| 0.6 | Fail-closed RLS spike (the gate) | Done — **GO** (§4) |
| 0.7 | `make sqlc-gen` reproducible generation | Done |

| # | Phase 1 item | Status |
|---|---|---|
| 1.2 | Migrate one financial **read** repo behind its interface (parity vs GORM) | Done — `RenterStatementRepository.FindByID` (GORM fallback retained) |
| 1.3 | Wire `NewPilotPgxPool` into bootstrap + shutdown | Done — flag-gated in `cmd/api/main.go`; `Close()` in `Application.Shutdown` |
| G.1 | Lint forbidding `financialdb.New(` outside `NewQuerier` | Done — `sqlc/rls_bypass_lint_test.go` |

| # | Phase 2 item | Status |
|---|---|---|
| 2.1 | Migrate `FindByLease` (fixed-shape read) to sqlc, GORM fallback retained | Done — `ListRenterStatementsByLease :many` |
| 2.2 | Migrate `ListForTenant` (optional filters + pagination) to sqlc via `narg` + DISTINCT-ON over `RunInTenantTx` | Done — GORM fallback retained; no new dep (squirrel dropped) |
| 2.3 | `FindByLeasePeriod` caller-path audit | Done — **left on GORM** (sole caller is a probe inside a GORM write tx; not standalone) |
| 2.4 | Integration tests: tenant-scoped + cross-tenant + GORM parity per read | Done — pass on real PG 17 |

| # | Later phases (not this increment) | Status |
|---|---|---|
| 1.1 | Migrate `internal/shared/numbering` (UPSERT + RETURNING) to sqlc | Pending |
| 2.x | Financial **writes**: savepoints, RETURNING, SECURITY DEFINER reads; then `FindByLeasePeriod` can follow its write path onto sqlc | Pending |
| 3.x | Roll module-by-module; dynamic search stays on squirrel/GORM | Pending |
| 4.x | Delete the GORM callback shim when the last repo migrates | Pending |

## 4. Test plan and the go/no-go gate

The gate is the fail-closed RLS spike in
`internal/shared/integration_tests/sqlc_pilot/`. It stands up a `renter_statements`
table with FORCE RLS and the `app.current_tenant()` policy, seeds **2** rows for
tenant A and **1** for tenant B as the container superuser (RLS-bypassing), then
runs every enforcement assertion on the dedicated pilot pgx pool authenticated as
a plain **NOINHERIT login role** that must `SET LOCAL ROLE` into a NOLOGIN
**execution role** (which holds the only table grants) — the prod posture.

Assertions (all must hold for GO):

| # | Assertion | Mechanism |
|---|---|---|
| a1 | `RunInTenantTx(tenantA)` → `CountRenterStatements` returns exactly **2** | RLS scoping under the tenant GUC |
| a2 | `RunInTenantTx(tenantA)` → `GetRenterStatementByID(A1)` succeeds; Money override decodes `{80000, XOF}`; `StatementOpenInvoices` decodes | pgx scan through the domain `sql.Scanner`s |
| a3 | `RunInTenantTx(tenantA)` → `GetRenterStatementByID(B1)` returns `pgx.ErrNoRows` | RLS hides the other tenant's row |
| a4 | `RunInTenantTx(tenantB)` → count returns exactly **1** | scope switches with the GUC |
| b1 | Bare `pool.QueryRow(...)` **outside** the helpers is rejected | no role assumed → `permission denied for table renter_statements` (SQLSTATE 42501) |
| b2 | `RunInTenantTx("")` (empty tenantID) returns an error; `fn` never runs | explicit fail-closed guard |
| b3 | `RunInSystemTx` (role assumed, no tenant GUC) → count returns **0** | tenant RLS sees NULL → zero rows, not all rows |
| b4 | nil pool → error, not panic | guard |

### Result — GO

Verified end-to-end against a real PostgreSQL 17 instance on 2026-09-04. All
assertions passed; the bare-pool denial was `ERROR: permission denied for table
renter_statements (SQLSTATE 42501)`.

**Environment note (how it was verified):** in this workstation the
testcontainers docker-compat socket was not reachable (a stale podman gvproxy
forward-socket; the running dev stack made killing it inadvisable). The committed
gate test uses `SetupTestDatabase` per the test-framework convention and passes
`go vet`/compile; the identical assertions were executed live via an isolated,
throwaway database on the running dev Postgres (own database + throwaway
NOINHERIT login/execution roles, dropped afterward — no `maagi_db` data touched),
exercising the **real** generated sqlc querier, the **real** pgx helpers, and the
**real** pilot pool. Re-run the committed gate on any host with a working
testcontainers runtime:

```bash
make test-integration            # picks up *Integration via -run
# or directly:
go test ./internal/shared/integration_tests/sqlc_pilot/ -run Integration -v
```

## 5. Go/No-go decision

**GO.** The dedicated-pgx-pool driver shape preserves the tenant-isolation
contract verbatim (same execution role, same GUC keys), fails closed on misuse,
and the generated code decodes the Money/JSONB domain types with zero
re-modelling. Proceed to Phase 1 (numbering + one financial read repo behind its
interface, with GORM-vs-sqlc parity on the dev DB).

## 5b. Phase 1 done — what Phase 2 covers

Phase 1 (this increment) proved the pilot on a **standalone read** with the pool
wired and flag-gated. Phase 2 takes on the harder cases:

1. **Financial writes on sqlc.** Prove `INSERT/UPDATE ... RETURNING` through the
   pilot pool under `RunInTenantTx`, including per-operation **savepoints** (the
   GORM path gets these from `SavepointConnPool`). Hard invariant carried
   forward: **never a GORM write and a sqlc write in one tx** — a write cut-over
   must move the whole unit of work, not straddle both pools.
2. **The numbering repo (1.1).** `internal/shared/numbering` (UPSERT + RETURNING)
   — gap-free sequence reservation; must stay inside the same tx that persists
   the numbered row.
3. **More reads + SECURITY DEFINER.** Migrate the remaining `renter_statements`
   reads (`FindByLease`, `ListForTenant`, `FindByLeasePeriod`) and prove the
   cross-tenant/system pattern (`RunInSystemTx` + narrow `lookup_*` SECURITY
   DEFINER fns) for the reads that need it.
4. **Read-your-writes audit.** Before migrating any read that *can* run after a
   write in the same request, confirm it is not nested in a GORM write tx (the
   separate-pool split is only safe for genuinely standalone reads, as 1.2 was).

## 5c. C-writes increment 1 — numbering on pgx (capability, no rewiring)

The renter-statement `Create` cannot move to sqlc alone: the issuer reserves a
**gap-free** statement number in the SAME transaction that persists the row, and
that reservation goes through the SHARED `internal/shared/numbering` package
(invoice numbering uses it too). Gap-free ⇔ the counter reservation runs in the
caller's tx (a rollback must release the reserved number). So before the write
can move to a pgx `RunInTenantTx`, numbering must be able to reserve on a
`pgx.Tx`. This increment adds exactly that capability — and nothing else.

**What shipped (files):**

| Area | File | Notes |
|------|------|-------|
| Reserver/reader interfaces | `internal/shared/numbering/scheme.go` | New `SequenceReserver` (just `NextSequenceValue`) and `SchemeReader` (just `GetActiveScheme`) — subsets of `Repository`, so every existing `Repository` value still satisfies them. `TemplateGenerator` now depends on `SequenceReserver`, not the full `Repository`. |
| pgx numbering | `internal/shared/numbering/pgx_repository.go` | `PgxRepository` bound to a single `pgx.Tx` via `NewPgxRepository(tx)`. `NextSequenceValue` = the SAME UPSERT + `RETURNING next_value - 1` as the GORM path; `GetActiveScheme` = the SAME `replaced_at IS NULL` SELECT. Only placeholder syntax differs (`$N` vs `?`). |
| Tests | `internal/shared/numbering/pgx_repository_integration_test.go` | `//go:build integration`; runs over `RunInTenantTx` on the fenced pilot pool. |

**Same-tx, RLS-scoped.** Callers construct `NewPgxRepository(tx)` inside
`database.RunInTenantTx`, so the reservation runs under the same `SET LOCAL ROLE`
+ `app.current_tenant_id` GUC as the write it will accompany. Binding to a bare
pool/connection is deliberately not offered (it would escape RLS).

**No formatting duplication.** Narrowing `TemplateGenerator` to `SequenceReserver`
means the one pure formatter (`Generate`) serves both drivers:
`NewTemplateGenerator(NewPgxRepository(tx))` and
`NewTemplateGenerator(NewGormRepository(db))` render identically.

**No runtime rewiring — coexistence.** `repository.go` (GORM), `StatementNumberer`,
`InvoiceNumberer`, the issuer, and all bootstrap wiring are UNCHANGED. Invoice and
statement numbering keep running on GORM. The pgx path is exercised only by the
integration tests until C-writes increment 2 wires the issuer. The GORM numbering
path remains for **invoice** callers even after the statement write migrates — a
single numbering path arrives only once invoice creation also migrates to pgx.

**Test results (real Postgres 17, `-tags integration -run Integration`):**

- gap-free + monotonic (sequential, single tx) — `1,2,3,4,5`; a new scope starts at `1`.
- gap-free + unique under concurrency — 25 goroutines, one `RunInTenantTx` each → exactly `{1..25}`, each once (no gaps, no dupes).
- rollback releases — commit→`1`, reserve→`2` then roll back, next commit→`2` again (committed counter never advanced).
- GORM vs pgx parity — two fresh tenants, identical scheme + starting counter → byte-identical numbers through the shared `TemplateGenerator`.
- `GetActiveScheme` parity — pgx reads exactly what GORM wrote; unconfigured doc type → `(nil, nil)`.

**C-writes increment 2 (next).** Move the issuer's statement-`Create` unit of work
onto a single `RunInTenantTx`: the idempotency probe + arrears read + **this**
numbering reservation + the `renter_statements` INSERT all on one pgx tx, so the
gap-free number and the row commit or roll back together. Hard invariant carried
forward from §5b: never a GORM write and a sqlc write in one tx — the whole unit
of work moves, it does not straddle both pools.

## 5d. C-writes increment 2 — the renter-statement WRITE on one pgx tx

Increment 1 gave numbering a pgx capability; this increment uses it to move the
LIVE avis-issuance write onto a single pgx transaction. The atomic mutation set
— **idempotency probe + gap-free number reservation + `Create`** — now commits or
rolls back together on ONE `database.RunInTenantTx`. The gather-reads (invoice,
renter account, arrears snapshot) and the renter-code resolution are plain reads
that run FIRST, in the handler's GORM RLS context / as ordinary reads, and are
**not** migrated — there is only one write, so no cross-tx write-atomicity concern.

**What shipped (files):**

| Area | File | Notes |
|------|------|-------|
| sqlc write + probe | `internal/modules/financial/infrastructure/sqlc/queries/renter_statement.sql` | `CreateRenterStatement :exec` (all columns incl. the jsonb Money + `open_invoices`); `FindRenterStatementByLeasePeriod :one` reproducing the GORM month-truncation match (`date_trunc('month', period_start) = date_trunc('month', $period)`), no tenant predicate (RLS). Regenerated via `make sqlc-gen` |
| Tx-bound repo methods | `internal/modules/financial/infrastructure/repositories/renter_statement_repository.go` | `FindByLeasePeriodOnTx` + `CreateOnTx` bind the generated querier to a caller-supplied `pgx.Tx` (they run INSIDE the issuer's `RunInTenantTx`, never open their own). Deliberately OFF `domain.RenterStatementRepository` — the interface `FindByLeasePeriod`/`Create` stay GORM-only as the fallback. Adds write-direction pgtype mapping helpers |
| pgx numbering method | `internal/modules/financial/application/services/statement_numberer.go` | `NextOnTx(ctx, tx, tenantID, renterCode)` reads the active scheme + reserves the `{SEQ}` counter on `tx` via `numbering.NewPgxRepository` + the shared `TemplateGenerator`; `ResolveRenterCode` resolves the renter-code token (a read) BEFORE the tx opens |
| Issuer write path | `internal/modules/financial/application/services/renter_statement_issuer.go` | `WithSQLCPilot(pool, writer, enabled)` wires the pilot; `usePgxWritePath()` gates on pool+writer+flag. `IssueForInvoice` dispatches to `issueOnPgxTx` (atomic mutation on one `RunInTenantTx`) or `issueOnGORM` (unchanged). `gatherStatement` (the arrears gather-read + entity build, no number) is shared; `logIssued` unified. New narrow `StatementPgxWriter` port keeps the domain interface pgx-free |
| Bootstrap wiring | `cmd/api/bootstrap/modules/financial.go` | when `app.PilotPgxPool != nil`, the issuer is decorated with `WithSQLCPilot(pool, repo.(StatementPgxWriter), IsSQLCFinancialPilotEnabled)`. Nil pool / flag off ⇒ GORM write path |
| Integration test | `internal/shared/integration_tests/sqlc_pilot/renter_statement_write_test.go` | full Goose stack + fenced NOINHERIT pool; drives the real `IssueForInvoice` pgx path |

**Atomicity + gap-free.** Inside the tx: probe → (if found, no-op, commit clean)
→ `NextOnTx` reserves the number on the same `tx` → `CreateOnTx` inserts on the
same `tx`. Any error rolls the tx back, releasing the reserved counter — so a
failed persist never burns a number.

**Flag dispatch + fallback.** The write path is gated by
`IsSQLCFinancialPilotEnabled()` AND a wired pilot pool. Flag off (or nil pool) =
today's exact GORM path: probe + `numberer.Next` + `Create` in the handler's
ambient GORM tx. The tx-bound sqlc methods live off the domain interface, so the
interface `Create`/`FindByLeasePeriod` remain GORM-only for every other caller.

**Test results (real Postgres 17, `-run Integration`):**

- happy-path — pgx write persists the numbered statement (`AV-R-1-<year>-0001`, current/arrears/total, snapshot, audit); readable back; RLS-scoped (own tenant sees it, another tenant does not).
- idempotent redelivery — two `IssueForInvoice` for the same lease+period → exactly ONE row; the redelivery burns no number (a fresh different-lease issue gets `0002`, not `0003`).
- rollback releases — a forced `CreateOnTx` failure rolls back; nothing persisted; the next issue reuses `0001` (gap-free).
- GORM↔pgx parity — identical inputs across two fresh tenants → identical number + persisted figures whether routed through pgx or GORM.

## 6. Open items for the lead

1. **Connection budget confirmation.** The pilot pool now opens at startup
   (`MaxConns: 5`) beside the 100-conn app pool + River's 4 on the 4 vCPU / 8 GB
   box. It is flag-gated (`financial.sqlc_pilot_enabled`, default ON) and
   non-fatal on open failure (falls back to GORM), but please confirm 5 is the
   right cap before pilot traffic grows.
2. **Default-ON in prod.** The flag defaults ON in all envs. The migrated read is
   behaviourally identical to GORM (same RLS isolation, parity-tested) and
   read-only, so ON-by-default is low-risk — but flag it here in case the lead
   wants a staged per-env rollout via `SQLC_FINANCIAL_PILOT_ENABLED` instead.
3. **Write path default — reads vs writes share ONE flag (decision needed).**
   C-writes increment 2 puts a LIVE mutation (avis issuance) behind the SAME
   a **separate** `financial.sqlc_pilot_writes_enabled` flag (env
   `SQLC_FINANCIAL_PILOT_WRITES_ENABLED`), **default OFF** — decided by the lead.
   Rationale: a write cut-over is higher-risk than a read (it reserves official
   gap-free numbers and inserts the row), so it ships opt-in per env, decoupled
   from the default-ON reads flag. Default-OFF in code makes prod safe by
   construction (no reliance on env plumbing remembering to disable it); it also
   still requires `IsInvoiceGenerationEnabled()` (the issuer's own gate) to fire.
   **Enable in dev/test** by setting `SQLC_FINANCIAL_PILOT_WRITES_ENABLED=true`
   (e.g. in `.env.local`); leave unset in prod until soak-tested on a populated
   dev/staging DB. The GORM write remains the fallback when the flag is off.
