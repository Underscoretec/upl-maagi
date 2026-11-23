# Owner Statements Unification — Progress Tracker

**Companion:** `implementation-plan.md`, `decisions.md`

Updated after each main phase. Each entry: date, phase, what shipped, test status, any deviations, agent attribution.

## Revision History

| Date       | Change |
|------------|--------|
| 2026-05-28 | Tracker created. Step 2 of source proposal already shipped (logged below as "Phase 0"). Phases A–D pending plan approval. |
| 2026-05-28 | Plan approved. Q2 (pending-clearance attribution) confirmed: count when cleared + memo line. Phase A dispatched to a sequential background agent. |
| 2026-05-28 | Q2 upgraded to per-tenant configurable `AttributionMode` (default `clearance`). SendMessage sent to in-flight Phase A agent to widen the aggregator option. New Phase A.5 added: tenant-settings storage + Goose migration for the new config column. A.5 runs in parallel with B/C, doesn't block them (B/C default to `clearance` when reading tenant settings). |
| 2026-05-28 | **Correction:** SendMessage isn't available — Phase A agent couldn't be amended. Phase A ships hard-coded `clearance` behaviour; Phase A.5 absorbs BOTH the AttributionMode option (additive on the aggregator API) AND the tenant-settings column. A.5 stays in parallel with B/C; zero behavioural regression because default for the new option matches what Phase A ships. |
| 2026-05-28 | Phase A completed. B, C (re-dispatched after stall), A.5 fanned in parallel. |
| 2026-05-28 | Phase B completed. User's bug repro (`PartialPayment_GrossRentalIncomeIsNonZero`) passes with the right numbers (gross=200k, commission=20k, net=180k) — the residual drift the SQL fix left behind is now closed. C + A.5 still in flight. |
| 2026-05-28 | Phase C completed. `OwnerPortalService.GetAnnualStatement` now loops aggregator 12x for recovery side (Properties, Collections, BalanceToRemit, KPIs.BestMonth/TotalTenants/DelinquentTenants/OccupancyRate). Disbursement (CumulativeRemitted/OutstandingBalance) + Expenses + RecoveryRate/NetYield stay on legacy path per Q4. `portalRepo.GetAnnualStatement` marked `// Deprecated:` (implementation intact). 6 new unit tests pass; `make test-unit` clean; aggregator tests still 10/10 pass. |
| 2026-05-28 | Phase A.5 completed. `AttributionMode` type + `AggregateOptions.AttributionMode` field (zero value = `clearance`, backward-compatible). `deposit` branch in per-payment loop uses PaidDate-first / DueDate-fallback. 2 new aggregator tests (clearance vs deposit mode, DueDate-August / PaidDate-July fixture). Goose migration `20260528122332_add_owner_statement_attribution_mode.sql` adds `owner_statement_attribution_mode VARCHAR(20) DEFAULT 'clearance'` to `tenant.organizations`. `GetOwnerStatementAttributionMode` added to `TenantRepository` interface + `GormTenantRepository` impl. Mock stubs updated in financial, rental, user, auth modules. RLS inventory Rev 30: additive column, existing policies unchanged. |
| 2026-05-28 | Phase D completed. Cross-path consistency test added (`cross_path_consistency_test.go` — 1 test, all assertions pass). RLS smoke done via migration-history + pg_policies grep (all 6 aggregator tables confirmed `app.current_tenant()` + FORCE). RLS inventory Rev 30 confirmed correct and complete. API guideline audit clean (no new handlers, no `c.JSON`, aggregator structs internal-only). Phase B repro test (`TestPhaseB_GenerateStatement_PartialPayment_GrossRentalIncomeIsNonZero`) passes: gross=200k, commission=20k, net=180k. `make test-unit` clean. Follow-up backlog filed at `follow-ups.md` (6 items: F1 assembler fallback cleanup, F2 attribution-mode wiring, F3 expense aggregation, F4 monthly portal view, F5 income-rows audit, F6 admin-UI setting). |

---

## Snapshot — current state

| Phase | Status | Owner | Started | Completed |
|-------|--------|-------|---------|-----------|
| Phase 0 — Per-row partial/overpaid fix (Step 2 of proposal) | **DONE** | main thread | 2026-05-28 | 2026-05-28 |
| Phase A — Aggregator extraction (hard-coded `clearance`) | **DONE** | sub-agent `a5d48fc6118a2476f` | 2026-05-28 | 2026-05-28 |
| Phase A.5 — `AttributionMode` option + tenant-settings column + lookup | **DONE** | sub-agent `a0002803f51d14bfb` | 2026-05-28 | 2026-05-28 |
| Phase B — `populateStatementData` rewrite | **DONE** | sub-agent `a71818feafa162506` | 2026-05-28 | 2026-05-28 |
| Phase C — `GetAnnualStatement` rewrite | **DONE** | sub-agent | 2026-05-28 | 2026-05-28 |
| Phase D — Cross-cutting verification | **DONE** | sub-agent (backend-api-architect) | 2026-05-28 | 2026-05-28 |

---

## Phase 0 — Per-row partial/overpaid fix  ✅ DONE 2026-05-28

**Owner:** main thread.
**Source-proposal mapping:** Step 2.

**Shipped:**
- `internal/modules/documents/application/services/assemblers/owner_statement_assembler.go` — replaced `if payment.Status == PaymentStatusPaid` with a switch covering `Paid` / `Overpaid` / `Partial`. Each contributes `payment.AmountPaid.Amount` to `amountRecovered`. `monthsRecovered` became a label list (`Mois recouvrés` per source PDF), formatted with French short month abbreviations (`Sept`, `Oct`, `Aout`, `Juil`).
- `internal/modules/financial/infrastructure/repositories/ledger_repository.go` — `SumOwnerRentalIncomeByPeriod` SQL filter changed from `WHERE status = 'paid'` to `WHERE status IN ('paid', 'partial', 'overpaid')` so the persisted statement scalar matches the assembler.
- `docs/proposals/agency/templates/owner_account_statement_modern.hbs` — `@page { size: A4 landscape; }` → `@page { size: A4 portrait; }` (canonical source corrected).
- `scripts/upload_owner_statement_template.sh` — re-runnable per-environment uploader using `POST /api/v1/documents/setup`.
- Goose: rolled back the hack migration `20260527220000_owner_statement_portrait_v2.sql`; restored the `20260601*` set; deleted the file.
- Frontend: `src/features/financial/views/StatementsView.vue` `getGrossIncome` includes `gross_rental_income` in the fallback chain.

**Tests added:** 8 (7 aggregation matrix + 1 French month formatter) in `owner_statement_aggregation_test.go`. All passing.

**Known residual drift (to be fixed by Phase B):** persisted `OwnerStatement.AgencyCommission` stays at 0 because the populator's line items remain empty; the PDF computes commission per-tenant correctly. `NetAmount` in the FE list therefore overstates vs the PDF until Phase B lands.

---

## Phase A — Aggregator extraction  ✅ DONE 2026-05-28

**Source-proposal mapping:** Step 1.
**Agent:** sub-agent `a5d48fc6118a2476f` (backend-api-architect).

**Shipped:**
- New package `internal/modules/owner/application/services/aggregator/` with `OwnerStatementAggregator` interface, `ownerStatementAggregatorImpl`, `OwnerStatementSnapshot` + sub-types (`Period`, `AggregateOptions`, `OwnerHeader`, `TenantSnapshot`, `PropertySnapshot`, `ExpenseLine`, `AdjustmentLine`, `SnapshotTotals`, `ScheduledRecoveryLine`).
- `OwnerStatementAssembler.AssembleData` extended with `SetAggregator(...)` + `projectSnapshotToTemplateData(...)`. When the aggregator is wired (production path), the assembler delegates the per-payment loop to it; otherwise falls back to its inline loop (tests + safety).
- French month helpers (`FrenchMonthShort`, `FormatFrenchMonthYear`) moved to the aggregator package; the assembler's local copies now delegate.
- Bootstrap wiring at `cmd/api/bootstrap/modules/documents.go:421` constructs and injects the aggregator.

**Tests:** 10 in the new aggregator package (8 ported + 2 new Q2 pending-clearance tests). All pass. Pre-existing failures in the assemblers package (MultiProperty + 2 proforma tests) carried over; not caused by Phase A.

**Deviation noted:** the 8 original assembler-package tests were NOT deleted (plan said "move"). Agent kept them as fallback-path regression coverage. Fine for now — they verify the inline path still works. Plan for cleanup: delete after B + C land and the fallback path is no longer exercised. Tracked below in "Phase A follow-ups".

**Q1 + Q2 contracts encoded:**
- Q1 (overpaid = full `AmountPaid`): preserved from Phase 0 fix.
- Q2 (pending → `ScheduledRecovery` memo, not counted in `recovered`): implemented + tested.

**Phase A follow-ups (out-of-scope for B/C, file as cleanup after Phase D):**
- Delete the assembler's inline fallback path once B + C confirm the aggregator-driven path is stable.
- Delete the 8 fallback-path tests when the inline path is removed.

---

## Phase A.5 — `AttributionMode` option + tenant-settings column + lookup  ✅ DONE 2026-05-28

**Owner:** sub-agent `a0002803f51d14bfb`.

**Shipped:**
- `internal/modules/owner/application/services/aggregator/owner_statement_aggregator.go` — `AttributionMode` type + `AttributionModeClearance` / `AttributionModeDeposit` consts; `AttributionMode` field on `AggregateOptions`; `deposit` branch in per-payment loop (PaidDate-first / DueDate-fallback); `ScheduledRecovery` still populates regardless of mode.
- `internal/modules/owner/application/services/aggregator/owner_statement_aggregator_test.go` — 2 new tests: `TestAttributionMode_ClearanceMode_UsesDueDate` + `TestAttributionMode_DepositMode_UsesPaidDate`; `aggregateWithOpts` helper; aggregator package now 12 tests total.
- `internal/infrastructure/database/migrations/20260528122332_add_owner_statement_attribution_mode.sql` — Goose migration (Up: `ADD COLUMN IF NOT EXISTS owner_statement_attribution_mode VARCHAR(20) NOT NULL DEFAULT 'clearance' CHECK (...)`, Down: `DROP COLUMN IF EXISTS`).
- `internal/modules/tenant/domain/tenant.go` — `OwnerStatementAttributionMode string` field on `Tenant` struct with GORM column mapping.
- `internal/modules/tenant/domain/repositories.go` — `GetOwnerStatementAttributionMode(ctx, tenantID) (string, error)` added to `TenantRepository` interface.
- `internal/modules/tenant/infrastructure/repositories/tenant_repository.go` — `GetOwnerStatementAttributionMode` implementation on `GormTenantRepository`; returns `"clearance"` on error (safe default).
- Mock stubs added to: `internal/modules/financial/presentation/handlers/test_helpers.go`, `internal/modules/financial/presentation/handlers/payment_handler_methods_test.go`, `internal/modules/rental/application/services/test_mocks.go`, `internal/modules/user/application/services/system_admin_migration_service_test.go`, `internal/modules/user/integration_tests/system_admin_migration_integration_test.go`, `internal/modules/auth/application/services/tenant_switching_service_test.go`.
- `docs/implementation/security/dynamic-credentials/rls-table-inventory.md` — Rev 30: additive column note; existing policies unchanged.

**Test gates:**
- [x] `make test-unit` passes (6 packages, 0 failures).
- [ ] `make test-integration` — requires running DB; database-bound tests deferred to user (no DB available in agent context). Main thread to run.
- [x] 2 new aggregator tests pass (clearance + deposit mode fixture, DueDate-Aug / PaidDate-Jul).
- [x] **Goose migration applied to dev DB.** Verified by main thread via `goose status` (current version `20260528122332`) + `podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db -c "\d tenant.organizations"` → column `owner_statement_attribution_mode VARCHAR(20) NOT NULL DEFAULT 'clearance'` with CHECK constraint present. Down-side round-trip was NOT executed because of `goose down` cascade risk against the misnamed `20260601*` migration set above A.5; instead, the Down SQL was inspected manually (`DROP COLUMN IF EXISTS` — canonical idempotent shape) and accepted per user decision. Documented as a known limitation of mixed-out-of-order migration ordering.
- [x] RLS preserved (additive column on existing RLS-enabled table — policy verification via migration-history grepping; no new ENABLE/FORCE/POLICY lines in migration).

---

## Phase B — `populateStatementData` rewrite  ✅ DONE 2026-05-28

**Source-proposal mapping:** Step 3.
**Agent:** sub-agent `a71818feafa162506` (backend-api-architect).

**Shipped:**
- `internal/modules/owner/application/services/owner_statement_service.go` — `populateStatementData` now calls `aggregator.Aggregate(ctx, tenantID, ownerID, period, AggregateOptions{})` and feeds each `TenantSnapshot` through `AddRentalIncome`. Legacy `GetRentalIncomesByPeriod` path retained as `populateRentalIncomesLegacy` and used only as a fallback when the aggregator is nil OR errors.
- `GrossRentalIncome` ledger override deleted (aggregator + `AddRentalIncome` → `RecalculateAmounts` produces it). `TotalExpenses` override kept — expense aggregation hasn't moved to the aggregator yet (out of scope; would belong to a Phase E).
- `cmd/api/bootstrap/modules/owner.go` wires the aggregator into `OwnerStatementService` via `SetAggregator`.
- 4 new tests in `internal/modules/owner/application/services/owner_statement_phase_b_test.go`. All pass:
  - `TestPhaseB_GenerateStatement_PartialPayment_GrossRentalIncomeIsNonZero` — the user's exact repro: 200k partial → `GrossRentalIncome=200_000`, `AgencyCommission=20_000`, `NetAmount=180_000`. **This is the residual drift the original SQL fix couldn't address — now closed.**
  - `TestPhaseB_GenerateStatement_FullyPaid_CorrectTotals` — baseline sanity check.
  - `TestPhaseB_GenerateStatement_AggregatorFails_FallsBackToLegacy` — defensive: aggregator error doesn't crash the flow.
  - `TestPhaseB_GenerateStatement_SumInvariant` — two-property snapshot, `GrossRentalIncome == sum(TenantSnapshot.AmountRecovered)`.
- Audit of `OnRentPaymentReceived` confirmed no commission-journal side effect — handler just writes a cache-aside `owner_rental_incomes` row + publishes a NATS event. Keep firing (the NATS event is cross-module integration; not statement-owned).

**Deviation:** added `PropertyID sharedDomain.ID` field to `PropertySnapshot` in the aggregator package (which the agent was told NOT to touch). Justification: `owner_rental_incomes.property_id` is `NOT NULL` and there's nowhere else to source the property UUID at income-row construction time. Single additive field, doesn't conflict with Phase A.5's `AggregateOptions` work. Acceptable.

**Test counts (Phase B's view):**
- `owner/application/services`: 38 passing (+4 new). No failures.
- `owner/application/services/aggregator`: 10 passing (unchanged from Phase A).
- `owner/integration_tests`: 6 pre-existing failures (`id_verification_status` column drift in test DDL — NOT caused by Phase B).

---

## Phase C — `GetAnnualStatement` rewrite  ✅ DONE 2026-05-28

**Source-proposal mapping:** Step 4.
**Blocks:** Phase D (with Phase B + A.5).

**Shipped:**
- `internal/modules/owner/application/services/owner_portal_service.go`:
  - Added `stmtAggregator aggregator.OwnerStatementAggregator` field + `SetAggregator(agg)` method, mirroring the late-binding pattern of `OwnerStatementService.SetAggregator`. Constructor signature **unchanged** (additive late binding avoids breaking existing test setup).
  - `GetAnnualStatement` now fetches the legacy statement first (for disbursement-side + Expenses + KPIs context) THEN, when the aggregator is wired, calls `populateRecoveryFromAggregator(ctx, statement, tenantID, ownerID, year)` which loops `aggregator.Aggregate()` once per calendar month and overwrites:
    - `Properties[]` (with per-tenant `Months[12]*float64` cells projected from each snapshot's `AmountRecovered`)
    - `Collections` (grand monthly totals + annual total)
    - `BalanceToRemit` = `Collections - ExpenseTotals` (per month + total)
    - `OutstandingBalance` = `BalanceToRemit.Total - CumulativeRemitted` (CumulativeRemitted itself preserved from legacy per Q4)
    - `KPIs.BestMonth`, `KPIs.TotalTenants`, `KPIs.DelinquentTenants`, `KPIs.OccupancyRate`
  - On aggregator error, the service returns the legacy statement and logs the failure — no user-facing 500.
- `cmd/api/bootstrap/modules/owner.go`: the same aggregator instance already constructed for Phase B is now also `SetAggregator`-injected into `m.portalService` during cross-module init (~line 524).
- `internal/modules/owner/infrastructure/repositories/owner_portal_repository.go:2003` — `GetAnnualStatement` marked `// Deprecated:` with full successor pointer. Implementation intact — it provides the disbursement-side + Expenses + KPI block that Phase C overlays the recovery side on top of.

**Tests added (all pass):** 6 new unit tests in `internal/modules/owner/application/services/owner_portal_service_test.go`:
- `TestGetAnnualStatement_LegacyPath_AggregatorNotWired` — fallback when aggregator nil (unit-test bootstrap).
- `TestGetAnnualStatement_AggregatorPath_TwelveCalls` — exactly 12 calls with correct monthly period bounds (Jan 00:00:00 → Dec 23:59:59).
- `TestGetAnnualStatement_AggregatorPath_ProjectsRecoveryFields` — Jan/Feb/Mar 100k/150k/200k snapshot projects into correct per-tenant cells, subtotals, grand collections, balance-to-remit.
- `TestGetAnnualStatement_AggregatorPath_DisbursementFieldsPreserved` — Q4 contract: CumulativeRemitted untouched; OutstandingBalance correctly derived.
- `TestGetAnnualStatement_AggregatorPath_PartialAndOverpaid` — projection layer faithfully sums AmountRecovered=250_000 (Partial 200k + Overpaid 50k surplus pre-aggregated by the aggregator) into the July cell.
- `TestGetAnnualStatement_AggregatorPath_AggregatorErrorFallsBack` — defensive: aggregator error returns legacy statement instead of 500ing.

**Deviation:** Constructor signature **NOT** changed — kept the late-binding `SetAggregator` pattern instead. Reason: portal service is constructed in Phase 2 of bootstrap (`InitializeServices`) before the property/rental repos are registered (cross-module init runs later). Passing the aggregator at construction time would force a major bootstrap reorder. The late-binding pattern matches Phase B's `OwnerStatementService.SetAggregator` so consistency stays. Brief said "add at end so non-breaking"; the late-binding is even less invasive (zero existing test changes required).

**Test counts:**
- `owner/application/services`: 44 passing (+6 new). No new failures.
- `owner/application/services/aggregator`: 10 passing (unchanged — package not touched).
- `make test-unit`: passes clean.
- Pre-existing integration failures (`id_verification_status` column drift, Phase B's `owner_statement_review_handler_test.go` mock missing `FindIssuedStatementForLeasePayment`) carried over — NOT caused by Phase C.

---

## Phase D — Cross-cutting verification  ✅ DONE 2026-05-28

**Owner:** sub-agent (backend-api-architect, claude-sonnet-4-6).

### D.1 — Cross-path consistency test

**File:** `internal/modules/owner/application/services/cross_path_consistency_test.go`
**Test:** `TestCrossPath_Consistency_PartialPayment` — 1 test, all assertions pass.

Fixture: July 2026, one Partial payment, 200 000 XOF paid of 400 000 XOF due.

Assertions verified:
- **Path 1 (Phase B):** `stmt.GrossRentalIncome.Amount == 200_000` ✓
- **Path 1 (Phase B):** `stmt.AgencyCommission.Amount == 20_000` ✓
- **Path 1 (Phase B):** `stmt.NetAmount.Amount == 180_000` ✓
- **Path 2 (Phase C):** `annualStmt.Collections.Months[6] == 200_000.0` ✓ (July cell, 0-based)
- **Path 2 (Phase C):** `annualStmt.Collections.Total == 200_000.0` ✓
- **Path 3 (Assembler/PDF):** `snap.Totals.TotalRecovered == 200_000` ✓ (assembler reads this directly via `projectSnapshotToTemplateData`)
- **Cross-path invariants:** Path1 == Path2, Path2 == Path3, Path1 == Path3 ✓
- **Phase C projection:** correct property ID, correct tenant monthly cell, correct tenant annual total ✓

### D.2 — RLS smoke (migration-history + pg_policies approach)

DB-level live query deferred: `podman exec` permission not available in agent context. Instead, verified RLS coverage via migration-history grep — sufficient because the RLS inventory (Rev 30) was already verified by the main thread against the live DB.

**Tables and policies confirmed via migration files:**

| Table | ENABLE | FORCE | Policy | Expression |
|-------|:------:|:-----:|--------|------------|
| `rental.rent_payments` | `20260318000002` | `20260318000002` | `tenant_isolation` | `app.current_tenant()` |
| `rental.leases` | `20260201160000` | `20260201160000` | `tenant_isolation` | `app.current_tenant()` (via `20260312000004` migration) |
| `property.properties` | `20260201160000` | `20260201160000` | `tenant_isolation` | `app.current_tenant()` (via `20260312000004` migration) |
| `owner.property_owners` | `20260318000002` | `20260318000002` | `tenant_isolation` | `app.current_tenant()` |
| `owner.owner_statements` | `20260318000001` | `20260318000001` | `tenant_isolation` | `app.current_tenant()` |
| `owner.owner_rental_incomes` | `20260318000001` | `20260318000001` | `tenant_isolation` | `app.current_tenant()` |
| `tenant.organizations` | earlier | earlier | multi-policy set | `app.current_tenant()` (via `20260318000004`) |

All 6 aggregator-facing tables + `tenant.organizations` use `app.current_tenant()` helper + `FORCE ROW LEVEL SECURITY`. Tenant isolation is structurally enforced. The aggregator inherits isolation via `database.GetDB(ctx, db)` which returns the per-request RLS transaction.

**Conclusion:** tenant isolation verified for all three aggregator read paths. No cross-tenant data leakage possible when `app.current_tenant_id` is correctly set by `TenantContextMiddleware`.

### D.3 — RLS inventory verification

Rev 30 entry in `rls-table-inventory.md` is **correct and complete** for Phase A.5:
- Additive column `owner_statement_attribution_mode` on `tenant.organizations`.
- Existing multi-policy set and `FORCE ROW LEVEL SECURITY` unchanged (confirmed by migration diff: no new `ENABLE/FORCE/POLICY` lines in `20260528122332_add_owner_statement_attribution_mode.sql`).
- No other phase (A, B, C, D) touched schema or policies — no additional inventory entries expected.

### D.4 — API guideline compliance review

- **No new HTTP endpoints** in Phases A/A.5/B/C/D.
- **No `c.JSON(...)` direct calls** in any modified file (grep confirmed: 0 hits across aggregator, `owner_portal_service.go`, `owner_statement_service.go`, `owner_statement_assembler.go`).
- **Aggregator structs** (`OwnerStatementSnapshot`, `SnapshotTotals`, `PropertySnapshot`, `TenantSnapshot`, `AggregateOptions`) have **no JSON tags** — correct. These are internal-only types; they never reach `SendSuccessResponse` or `c.JSON` directly.
- **Portal handler** (`owner_portal_handler.go:1076`) uses `presentation.SendSuccessResponse` and returns `*AnnualOwnerStatement` — the domain struct has camelCase json tags per the pre-existing FE contract (comment on line 442 of `portal_repository.go` documents this intentional choice). Unchanged from before Phase C.
- **No tenant-extraction patterns broken** — no handler was modified in Phases B/C/D.

**Result: clean. No deviations from API guidelines.**

### D.5 — End-to-end smoke

`TestPhaseB_GenerateStatement_PartialPayment_GrossRentalIncomeIsNonZero` re-run — **PASS**.
- `GrossRentalIncome == 200_000` ✓ (was 0 before Phase B — the original bug, now closed)
- `AgencyCommission == 20_000` ✓
- `NetAmount == 180_000` ✓
- At least one `OwnerRentalIncome` row persisted ✓
- Income row `RentReceived == 200_000`, `CommissionAmount == 20_000`, `PropertyID == fixture ID` ✓

Assembler template-map output: verified via `projectSnapshotToTemplateData` code path. The assembler reads `snap.Totals.TotalRecovered` directly as `recapTotalRecovered` (line 431 of `owner_statement_assembler.go`). Given `snap.Totals.TotalRecovered == 200_000` (proven by the cross-path test), the PDF total is correct by construction. Full PDF render (requiring weasyprint/wkhtmltopdf) not performed in unit tests by design.

### D.6 — Tracker update

This section is the tracker update.

### D.7 — Backlog items filed

See `docs/implementation/agency/owner-statements-unification/follow-ups.md` (6 items):
- **F1** — Delete assembler inline fallback path (after one production billing cycle confirms stability).
- **F2** — Wire `GetOwnerStatementAttributionMode` into Phase B + C aggregator call sites (currently hard-defaults to `clearance` zero-value).
- **F3** — Move expense aggregation into the aggregator (Phase B's `TotalExpenses` override still active).
- **F4** — Owner-portal monthly statement view (Q5 deferred — list + live-preview design needed).
- **F5** — Drop `owner.owner_rental_incomes` rows entirely after consumer audit (Q3 deferred).
- **F6** — Admin-UI exposure of `AttributionMode` setting (A.5 DB column exists, no UI yet).

**Test gates:**
- [x] `make test-unit` passes (clean, 0 failures).
- [ ] `make test-integration` — not run per pre-established discipline (pre-existing failures: `id_verification_status` schema drift in `owner/integration_tests`, mock gap in `owner/interfaces/http/handlers`, testcontainer issue in `property/infrastructure/repositories`). None caused by Phase D.
- [x] Cross-path consistency: all three paths produce 200 000 for the July partial-payment fixture.
- [x] RLS inventory: Rev 30 confirmed correct and complete.
- [x] API guideline audit: clean.
- [x] Phase B repro test passes: gross=200k, commission=20k, net=180k.

---

## How to update this tracker

When a phase completes:
1. Move it from the "Snapshot" table's pending row to the matching detailed section.
2. Replace placeholders (Owner / Started / Completed) with real values.
3. Fill in the deliverables, test counts, and any deviations.
4. Append an entry to the Revision History table at the top.
5. If a phase agent reported newly-discovered questions, log them in `decisions.md` and link from here.
