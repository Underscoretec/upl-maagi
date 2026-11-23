# Owner Module GORM → sqlc Migration Strategy

> Per-module exit plan for `internal/modules/owner`. Follows the conventions in
> `gorm-exit-master-plan.md` (five-category model §1, per-flow recipe §2, regression
> rule) and `gorm-to-sqlc-migration.md`. Companion to the completed
> `rental-gorm-to-sqlc-migration.md`, whose phased shape this mirrors.

## Revision History

| Date       | Change                                                              |
| ---------- | ------------------------------------------------------------------- |
| 2026-09-26 | Initial plan. Owner is the next module (biggest cluster: 21 files). |
| 2026-09-26 | Progress: Phases 1–2 done (#994–#1000), Phase 3 in progress (#1002–#1005 + entities). Baseline 87→76. insurance/document were dead → deleted. See §10. |
| 2026-09-26 | **sqlc-first retro-conversion** (master-plan priority: sqlc → narg → pgx only for complex). All static owner queries moved off hand-pgx onto generated `ownerdb`; shared `pgconv` helpers replace per-repo pgtype↔domain converters. Dynamic (List/Search), the 51-col statement writer, aggregates, ghost tables, and GORM analytics stay pgx by design. See §10.1. |
| 2026-09-26 | **Statement CRUD → sqlc.** owner_statements reads/writer/delete → sqlc; `GetStatementsByOwner` → sqlc.narg (filters + `<> ALL(text[])` exclude-list + whitelisted CASE sort, replacing raw SortBy interpolation). `OwnerStatementDTO` removed. Remaining GORM in `owner_financial_repository.go`: expenses (schema drift) + `GetOwnerBalance`/`ProcessPaymentBatch`/`FindIssued` (ledger cluster). See §10. |
| 2026-09-27 | **Portal slice 1 → sqlc.** `owner_portal_repository` payment-status CRUD (RenterPaymentStatus) → sqlc (narg filtered list + whitelisted CASE sort). Renamed misnamed column `owner.renter_payment_status.tenant_display_name` → `renter_display_name` (Goose migration) to match the domain `RenterDisplayName`. Portal repo now carries a `pilotPool` alongside `db` for the slice-by-slice migration. Only slices 2–5 of the portal repo remain on GORM. |
| 2026-09-27 | **Portal slices 2–5 → sqlc/pgx — `owner_portal_repository.go` fully GORM-free** (removed from the ratchet baseline; `db` field + constructor param dropped). Legal documents, messages (+ thread/unread), and activities (+ recent/urgent) → sqlc (narg + CASE sort); the aggregation reads (home dashboard, properties, financial balance/summary, statements, agreements, engagements, analytics + invoice-mode helpers, maintenance, annual statement) → hand-pgx (`RunInTenantTx`; `pgx.CollectRows`/`RowToStructByPos` for struct-slices). **The entire `owner` module infrastructure is now GORM-free.** Obsolete GORM sqlmock/testcontainer portal tests deleted; replaced by Testbed CRUD + aggregation-smoke suites. |
| 2026-09-26 | **Ledger cluster → sqlc/pgx — `owner_financial_repository.go` fully GORM-free** (`gorm.io/gorm` removed, out of the ratchet baseline). Expenses/balance/CreateExpense → sqlc; ProcessPaymentBatch → pgx tx; FindIssued ghost table fixed (`property_ownerships`→`property_owners`, `property_management.property_units`→`property.units`). `owner_expenses` drift reconciled (CreateExpense derives owner_id + expense_date). Only `owner_portal_repository` GORM remains. See §10. |

## 1. Purpose & why owner is next

Owner is the **largest remaining GORM cluster** (21 non-test files) and sits on the
money-adjacent surface — payouts, statements, owner financial accounts — where
feature work keeps landing. Per the master plan's impact-ordering, finishing owner
removes the "convert-first" tax (the ratchet forbids any new GORM importer, so new
owner persistence already must be pgx) and lets owner writes compose in one pgx
unit-of-work instead of straddling the GORM/pgx driver line.

Owner is **partially started**: an `owner_pgx_writer` exists but is dormant, and
`owner_portal_reader` / `payment_batch_summary_reader` / `owner_payment_batch_writer`
are already pgx. This plan finishes the job.

## 2. Where things stand

- **No `ownerdb` sqlc block yet** — Phase 0 stands one up (like `propertydb`/`rentaldb`).
- Some repos are **dual-path** (`owner_repository` carries a `pilotPool` beside its
  `*gorm.DB`); others are **pure GORM leaves** (`property_owner_repository` has only
  `db *gorm.DB`). Migration = move the remaining GORM reads/writes to pgx, then drop
  the `*gorm.DB` param and update wiring.
- **Cross-module risk is LOW**: owner-module accounts are **not** wired to the ledger
  projector (that's financial's own `owner_account`). Owner emits/consumes events but
  those payloads stay stable behind unchanged `ownerDomain` interfaces.
- Owner **has** an integration-test package (`internal/modules/owner/integration_tests`)
  — but two suites **hand-roll a minimal `owner.property_owners`** (only
  `id, tenant_id, owner_id, property_id`). Converting the repo to read/write the full
  column set requires extending those hand-rolled DDLs (same class as the #981 sqlc_pilot
  drift) — see Risks.

## 3. The 21 files, categorized

| Category | Files | Conversion |
|----------|-------|------------|
| **(A) Leaf/CRUD repos** (own table, no enclosing tx) | `property_owner_repository` (99), `insurance_repository` (108), `bank_account_repository` (130), `document_repository` (105), `owner_group_repository` (208), `agreement_repository` (338) | Mechanical: sqlc for fixed rows / hand-pgx for dynamic, `RunInTenantTx`. Anytime. |
| **(A/B) Owner-core** | `owner_repository` (786, dual-path today ↔ dormant `owner_pgx_writer`), coupled to `invitation_event_handler` (293, GORM tx) | Activate the pgx writer; convert the invitation flow's tx boundary WITH it (regression rule). |
| **(B) Statements / financial cluster** | `owner_financial_repository` (1014), `owner_financial_account_repository` (302), `owner_statement_reader` (87), `owner_statement_tx_writer` (117) + outbox-coupled `financial_event_handler` (879, GORM tx + outbox) | Whole-flow → `RunInTenantTx` + `SaveEventCtx`. Highest-value, highest-care (money). |
| **(B) Large reader** | `owner_portal_repository` (2591 — the biggest file; raw cross-schema reads, GORM sibling of the already-pgx `owner_portal_reader`) | Large but mechanical read conversion (like `renter_portal_repository`); do after leaves so patterns settle. |
| **(C) Event handlers** | `payment_event_handler` (464, payment-batch — readers/writer already pgx), `rental_event_handler` (335), `event_subscribers` (263) | After their repos are pgx; drop each handler's own `db *gorm.DB`. |
| **(C) Presentation** | `presentation/handlers/owner_handler` (1596), `presentation/routes/agreement_routes` (61) | Last — depend on converted repos; drop the GORM handle/param. |
| **(D) Domain tags** | `domain/financial.go` (814, **91 `gorm:""` tags**) | LAST — after every owner-financial repo is GORM-free. Keep tags until no AutoMigrate harness reads the structs (per #945 guardrail). |
| **(E) Orthogonal** | `infrastructure/encryption/data_migration.go` (452, encryption CLI) | Independent of the repo tier; convert opportunistically or leave for the shared-core sweep. |

## 4. Transactional / outbox coupling (the critical path)

Two owner flows embed a GORM tx + outbox and must convert **whole-flow** (writes move
with their tx boundary — never flip a writer to a separate pgx pool while its enclosing
flow is still one GORM tx; that's the renter_account/engagement `23503` scar):

| Flow | Tx boundary today | Notes |
|------|-------------------|-------|
| **Owner-core / invitation** | `invitation_event_handler` GORM tx around `owner_repository` writes | Activate `owner_pgx_writer` + `RunInTenantTx`; route the outbox via `SaveEventCtx`. |
| **Statements / financial** | `financial_event_handler` GORM tx + outbox around `owner_financial(_account)` + `owner_statement_tx_writer` | The money path — convert behind unchanged interfaces, run the owner + financial integration suites. |

The payment-batch handler (`payment_event_handler`) is lower-risk — its reader/writer
are already pgx; it just needs its own GORM handle removed once callers are pgx.

## 5. RLS & pre-tenant reads

Owner tables are tenant-scoped (`owner.owners`, `property_owners`, `agreements`,
`bank_accounts`, `insurance`, `owner_groups`, `owner_financial_accounts`,
`owner_statements`, …) — reads/writes run under `RunInTenantTx` (SET LOCAL ROLE +
tenant GUC). Where a service holds `tenantID` but sqlc derives it from ctx, seed it
(`ctx = database.ContextWithTenant(ctx, tenantID.String())`) — the GORM path masked this.
Any cross-tenant/pre-tenant read (e.g. an invitation-token lookup, if present) goes
through a narrow `SECURITY DEFINER` function under `RunInSystemTx` (search_path
`pg_catalog, owner`), added to the SD inventory. No owner repo uses the auth/user
superuser handles.

## 6. Cross-module contracts (keep stable)

- **financial**: owner-module accounts are distinct from `financial.owner_account`
  (ledger). Keep event payloads (`RentCollectedEvent`, payout events) + any table
  shapes financial reads stable. Convert behind unchanged `ownerDomain` interfaces.
- **rental / property**: `rental_event_handler` consumes rental events; property/owner
  linkage via `property_owners`. Interfaces unchanged.
- Convert readers/writers **behind the existing `ownerDomain` interfaces** so no
  consumer changes.

## 7. Phased plan

Each phase is its own PR, gated by `make pre-push` (both lanes) + the CI-gated owner
integration suite; the money cluster additionally runs the financial suites.

### Phase 0 — Foundation & wiring (no behavior change)
Stand up the `ownerdb` sqlc block (+ `ownersqlc.NewQuerier`, `rls_bypass_lint_test`);
route all owner repo construction through a pool-aware path (pass the real `PilotPool`,
retire nil-pool factory branches); activate the dormant `owner_pgx_writer` seam. Nothing
flips yet.

### Phase 1 — Mechanical leaf repos (low risk, parallelizable)
`property_owner`, `insurance`, `bank_account`, `document`, `owner_group`, `agreement`
→ pgx behind unchanged interfaces. Extend the hand-rolled test DDLs to the full column
set (Risks). **This is the recommended first PR (increment 1).**

### Phase 2 — Owner-core + large reader
`owner_repository` writes → activate `owner_pgx_writer` (`*OnTx`, enlisted via
`InTenantTx`); `owner_portal_repository` (2591) large read conversion. Convert the
`invitation_event_handler` tx boundary together with the owner-core writes.

### Phase 3 — Statements / financial cluster (highest value, highest care)
Whole-flow: `owner_financial_repository`, `owner_financial_account_repository`,
`owner_statement_reader/tx_writer` + `financial_event_handler` (GORM tx + outbox →
`RunInTenantTx` + `SaveEventCtx`). Money path — run owner + financial integration suites.

### Phase 4 — Remaining event handlers
`payment_event_handler`, `rental_event_handler`, `event_subscribers` — drop each
handler's `db *gorm.DB` once its repos are pgx.

### Phase 5 — Handlers
`owner_handler`, `agreement_routes` — last, because they call the converted repos.

### Phase 6 — Domain tag sweep
Once owner is import-free of `gorm.io/gorm` and no AutoMigrate reads them, strip the 91
inert `gorm:""` tags in `domain/financial.go` (Cat D). Encryption CLI folds into the
shared-core sweep.

## 8. Risks & verification

| Risk | Mitigation |
|------|------------|
| **Hand-rolled test-schema drift** (owner integration suites create a minimal `property_owners`; other owner tables likewise) | Extend each hand-rolled DDL to the real column set as its repo converts (the #981 lesson); prefer the Goose-migrated shared testbed where feasible. |
| **Money-path correctness** (statements / financial cluster) | Convert behind unchanged interfaces; run owner + financial integration suites; smoke on the populated dev DB. |
| **Atomicity regression** (flip a writer off GORM while its flow is still one GORM tx) | Writes migrate WITH their tx boundary (invitation + financial flows converted whole, not piecemeal). |
| **jsonb Money + column renames** (`acquisition_price` jsonb; `start_date`←`AcquisitionDate`; `is_active`/`is_primary`) | Map against the LIVE table columns (source of truth), not struct field names; COALESCE nullable text/enums (pgx won't coerce NULL→string as GORM did). |
| **Dev superuser masks RLS/grants** | Run RLS-real assertions under `SetExecutionRole("app_user")`; smoke on dev DB. |
| **Cross-module test callers** | `make pre-push` before every push; grep callers repo-wide incl. `_test.go`. |
| **Domain tags stripped too early** breaks AutoMigrate harnesses | Keep `domain/financial.go` tags until Phase 6 (per the #945 guardrail). |

Per-flow recipe (master plan §2): swap transactor → `pgxTransactor`; reads via
sqlc/pgx sibling, writes via `*OnTx` dispatched by `database.InTenantTx`; outbox via
`SaveEventCtx`; delete the GORM impl; seed ctx tenant; convert parity tests to pgx-only;
remove migrated files from `gorm_infra_baseline.txt` (ratchet down); `make pre-push` +
run the flow's integration tests. **No push until asked.**

## 9. Open decisions for reviewers

1. **sqlc vs hand-pgx for `owner_portal_repository` (2591)** — its cross-schema raw reads
   likely don't fit sqlc cleanly (like `renter_portal_repository` / search); hand-pgx is
   the expected path. Confirm.
2. **`encryption/data_migration.go`** — convert in-module or defer to the shared-core
   sweep (it's an orthogonal CLI, not on the request path).
3. Whether to bundle Phase 4 handlers into their repo phases or keep a dedicated PR.

## 10. Completion status

Owner GORM baseline (non-test importers in `gorm_infra_baseline.txt`): **87 → 76**.

**Phase 1 — leaf repos: DONE (merged).**
- `property_owner` (#994), `owner_group` (#995), financial-account pair
  `bank_account` + `owner_financial_account` (#997), `agreement` + sub-entities (#998).
- `insurance_repository` + `document_repository` were **dead code** (tables
  `owner.insurances` / `owner.documents` never existed) → **deleted, not converted** (#994).
- JSONB consolidation: `owner.JSONB` → shared `domain.JSONMap` (#996).
- Consolidated Goose-Testbed integration suite `internal/shared/integration_tests/owner` (#999).

**Phase 2 — owner-core: DONE (merged).**
- `owner_repository` → pgx-only (#1000); reuses `owner_pgx_writer` Create/Update;
  property-ownership delegates to the pgx `PropertyOwnerRepository`.
- Retired legacy/broken paths as typed `domain.ErrNotSupported`: owner-scoped bank
  accounts (used `financial.bank_accounts`, which has **no `owner_id`** — superseded by
  `owner_financial_accounts`), and insurance/document (ghost tables). No live callers.
- `agreement_routes.go` dropped its GORM handle (both it and `owner_repository` left the baseline).

**Phase 3 — statements / financial cluster: IN PROGRESS.**
- ✅ dormant statement write primitives (#1002); statement `tx_writer` → pgx +
  `StatementPersister` iface (#1003); statement `reader` → pgx + `StatementReader`
  iface, fixed the `period_start`→`period_start_date` bug (#1004); `payment_schedules`
  → pgx (#1005); rental-income + adjustment methods → pgx (this PR).
- Interface-extraction (StatementPersister/StatementReader) keeps ~49 statement
  service/handler unit tests DB-free; real pgx paths covered by the Testbed suite.
- ✅ statement CRUD → sqlc (this branch): `GetStatementByID`/`ByPeriod`/`GetPendingStatements`
  + `DeleteStatement` + the Create/Update/UpdateDocumentPath writer twins; `GetStatementsByOwner`
  → **sqlc.narg** (all optional filters via narg, exclude-list via `<> ALL(text[])`, dynamic
  sort via a whitelisted CASE ORDER BY — replacing the prior raw `SortBy` interpolation).
  `OwnerStatementDTO` (+ GORM `datatypes.JSON`/`gorm.DeletedAt` tags on it) deleted.
- ✅ ledger cluster → sqlc/pgx (this branch): **`owner_financial_repository.go` is now
  fully GORM-free** (`gorm.io/gorm` import removed; the `db` field + constructor param
  dropped). Expenses reads/update + `GetOwnerBalance` (4 aggregates) + `CreateExpense`
  → sqlc; `ProcessPaymentBatch` → pgx tenant tx (sqlc `MarkStatementPaid` + one raw exec
  for the conditional schedule-advance CASE sqlc can't express); `FindIssuedStatementForLeasePayment`
  → sqlc with the **ghost table fixed** (`owner.property_ownerships` → `owner.property_owners`,
  and `property_management.property_units` → `property.units`) — it was silently returning
  nil before. **`owner_expenses` drift reconciled**: `CreateExpense` derives the NOT-NULL
  `owner_id` from the statement and `expense_date` from `invoice_date`/`created_at`.
  Obsolete GORM `owner_financial_repository_test.go` (sqlmock) deleted; covered by the
  Testbed ledger suite.
- ⬜ `financial_event_handler` (879, GORM tx + outbox); `owner_financial_account_repository`
  already pgx (Phase 1).

**Phases 4–6 — not started:** remaining event handlers (`payment_event_handler`,
`rental_event_handler`, `event_subscribers`), `owner_portal_repository` (2591),
`presentation/handlers/owner_handler`, domain-tag sweep (`domain/financial.go`),
encryption CLI.

### 10.1 sqlc-first retro-conversion (this branch)

Per the master-plan priority — **sqlc first → `sqlc.narg` → hand-pgx/squirrel only
for genuinely complex cases** — every *static* owner query was moved off hand-pgx
onto the generated `ownerdb` package (`internal/modules/owner/infrastructure/sqlc`).
A shared `internal/shared/infrastructure/database/pgconv` package replaces the
per-repo `pgtype`↔domain converters (`idToPgUUID`/`pgText`/`nilIfEmpty`/…), so the
~17 modules that still carry private copies can collapse onto it over time.

**Converted to sqlc (static):**
- `payment_schedules`, `property_owner`, `owner_group` (CRUD + members),
  `owner_financial_accounts` (bank + encrypted repos, incl. count/exists),
  owner-core `owners` (all `GetBy*` lookups, `FindBy*`, property joins, code-exists,
  soft-delete, link-user, `CreateOwner`/`UpdateOwner` writer),
  statement reader (`StatementExistsForBatchAndOwner`, `ActiveLeasePropertyIDs`),
  `rental_incomes` + `adjustments` (Money jsonb column overrides),
  `owner_payments` insert, portal admin lookups.
- jsonb column overrides added for every owner jsonb/Money column (defaults do **not**
  cover them — each needs an explicit `column:` override in `sqlc.yaml`).

**Deliberately kept hand-pgx (complex / dynamic / ghost), per the priority:**
- Dynamic filter+sort+paginate: `owner_group.List`, `owner_repository.List`/`Search`.
- `agreement` + sub-entities — 51-col aggregate with `uuid[]` arrays and multiple
  jsonb/Money columns; the pgx path already relies on domain Valuer/Scanner.
- 51-col `owner_statement_pgx_writer` (statement money path), `payment_batch_summary_reader`
  (dynamic aggregate), `MarkBatchApproved` (**ghost table** `owner.payment_batches` —
  absent from schema by design; best-effort, error swallowed).
- GORM analytics repos `owner_portal_repository` + `owner_financial_repository`
  statement reads — the separate Phase 3/4 statement-and-portal effort (below).

All conversions verified against the Testbed owner integration suite
(`internal/shared/integration_tests/owner`).

---

Update this section + Revision History + `gorm_infra_baseline.txt` after every merged
PR (the baseline file is the source of truth). See also
`owner-phase3-statements-financial-migration.md` for the money-path detail.
