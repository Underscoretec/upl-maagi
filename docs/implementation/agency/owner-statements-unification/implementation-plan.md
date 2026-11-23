# Owner Statements Unification — Implementation Plan

**Date:** 2026-05-28
**Status:** Plan — awaiting approval before agent fan-out
**Companion docs:**
- `progress-tracker.md` — phase-by-phase status (updated after each main phase)
- `decisions.md` — captured answers to the open questions in the proposal
- Source proposal: `docs/proposals/agency/owner-statements-unification.md`

## Revision History

| Date       | Change |
|------------|--------|
| 2026-05-28 | Initial plan. Step 2 of the source proposal already shipped (per-row partial/overpaid handling + French month labels + SQL ledger sum lockstep + 8 tests). This plan covers Steps 1, 3, 4 + cross-cutting concerns (RLS preservation, API guideline compliance, test discipline, i18n for any new UI). |

---

## 1. Scope

Three remaining steps from the source proposal:

| Step | Goal | Effort | Risk |
|------|------|-------:|------|
| **1** | Extract `OwnerStatementAggregator` — single producer of the snapshot, consumed by today's assembler with no behaviour change | ~1.5d | Low |
| **3** | Switch `OwnerStatementService.populateStatementData` to call the aggregator instead of `GetRentalIncomesByPeriod` | ~3-5d | Medium |
| **4** | Switch `OwnerPortalService.GetAnnualStatement` to loop the aggregator 12× | ~3-5d | Medium |

**Out of scope** (deferred per `decisions.md`):
- Dropping `owner.owner_rental_incomes` rows entirely (Q3).
- Disbursement-side numbers — `CumulativeRemitted` / `OutstandingBalance` stay on `owner_disbursements` (Q4).
- Owner-portal monthly view (Q5) — not yet built; capture as future work after Step 4 lands.

## 2. Phases

Each phase ships independently. The progress tracker updates after each phase completes.

### Phase A — Aggregator extraction (Step 1)

**Owner:** one agent (sequential, no parallelism opportunity).
**Blocks:** Phase B + Phase C (both depend on the aggregator).

**Deliverables:**
1. New package `internal/modules/owner/application/services/aggregator/` (or sibling file in `services/`) with:
   - `OwnerStatementSnapshot` struct — the canonical output shape (Properties, Tenants, Expenses, Adjustments, Totals, Currency).
   - `OwnerStatementAggregator` interface + implementation.
   - `Aggregate(ctx, tenantID, ownerID, period, opts) → *OwnerStatementSnapshot` — pure function over the underlying tables.
2. `OwnerStatementAssembler.AssembleData` refactored to: call `aggregator.Aggregate(...)` → project snapshot into the existing template map. No template-key changes — PDF output identical.
3. Existing aggregation tests (`owner_statement_aggregation_test.go`, 8 tests) move to the new package and become aggregator-level unit tests with a simpler fixture (no need for renter/property/lease repos — just payments).
4. Existing assembler end-to-end tests stay as the regression net for the projection layer.
5. Bootstrap wiring updated wherever `NewOwnerStatementAssembler` is constructed (single site in `cmd/api/bootstrap/modules/`).

**Acceptance criteria:**
- `make test-unit` passes.
- `make test-integration` passes.
- PDF regenerated for a known prospect → byte-equivalent output to pre-extraction (or, if formatting drifts, every numeric value identical).
- No DB changes, no API changes, no RLS changes.

**API guidelines impact:** none — internal refactor, no HTTP surface.
**RLS impact:** none — same SQL through the same `database.GetDB(ctx, db)` plumbing.
**i18n impact:** none — no UI changes.

### Phase B — `populateStatementData` rewrite (Step 3)

**Owner:** one agent. Blocked by Phase A.
**Runs in parallel with Phase C** once A lands.

**Deliverables:**
1. `internal/modules/owner/application/services/owner_statement_service.go`:
   - `populateStatementData` replaces `financialRepo.GetRentalIncomesByPeriod(...)` with `aggregator.Aggregate(...)`.
   - Snapshot's `Tenants[]` map to `OwnerRentalIncome` rows via existing `AddRentalIncome` API on the aggregate.
   - Phase-2 ledger override block (around `:920`) reviewed; `GrossRentalIncome` override deletes (aggregator produces it). `TotalExpenses` override may stay until expense aggregation moves into the aggregator (defer to a later phase if needed).
2. Bootstrap wiring: inject the aggregator into `OwnerStatementService`.
3. Integration test: generate a statement for a period containing one Partial and one Overpaid payment → assert `statement.GrossRentalIncome == sum(snapshot.tenants[].recovered)`. This is the test that would have caught the original reported bug.
4. Existing `payment_statement_sync_integration_test.go` (`:407+`) assertions revisited — they assert `HandlePaymentReceived` populates `owner_rental_incomes`. After this step the rows can come from either the event handler (cache-aside) or the aggregator (write-through). Update assertions to be method-agnostic.
5. `RentalEventHandler.HandlePaymentReceived` is NOT deleted — it has commission-journal side effects beyond statement-line writes. Audit it during this phase to confirm those side effects survive (per the source proposal §7 risk).

**Acceptance criteria:**
- `make test-unit` passes.
- `make test-integration` passes.
- New integration test asserts persisted row matches the rendered PDF for the same statement.
- Generating a statement for the user's "July partial 200 000" case shows non-zero `GrossRentalIncome` AND a commission deducted from `NetAmount` (resolves the residual drift flagged at the end of the SQL fix).
- FE list view (`StatementsView.vue`) shows both REVENU BRUT and MONTANT NET correctly — re-test the user's repro.

**API guidelines impact:** none — internal refactor of an existing service method, no HTTP surface change.
**RLS impact:** none — the aggregator inherits the same `database.GetDB(ctx, db)` plumbing the populator already uses. Update `docs/implementation/security/dynamic-credentials/rls-table-inventory.md` ONLY if a new table or policy is touched (we don't expect any).
**i18n impact:** none — backend-only.

### Phase C — `GetAnnualStatement` rewrite (Step 4)

**Owner:** one agent. Blocked by Phase A.
**Runs in parallel with Phase B** once A lands.

**Deliverables:**
1. `internal/modules/owner/application/services/owner_portal_service.go` — `GetAnnualStatement` rewritten to:
   - Loop the aggregator 12× (Jan–Dec of the requested year).
   - Project each `OwnerStatementSnapshot` into the existing `AnnualOwnerStatement` shape.
   - `CumulativeRemitted` / `OutstandingBalance` stay sourced from `owner_disbursements` (per Q4) — those fields remain populated by their existing query path.
2. Deprecation of `portalRepo.GetAnnualStatement` and the supporting Raw SQL at `owner_portal_repository.go:2003-2200`-ish:
   - Mark the method `// Deprecated:` with a successor pointer. Don't delete in this phase — only delete after the next deploy proves stability.
   - The interface entry on `portal_repository.go:74` keeps its method until the implementation is removed; both can be deleted in a small follow-up PR.
3. Performance test: assert p95 latency for the annual endpoint stays within today's SLO (current p95 TBD — measure first as part of the phase setup). If 12 SELECTs is too slow, add an `AggregateMany(periods []Period)` method to the aggregator and use it here.
4. The `'overpaid'` special-case at `owner_portal_repository.go:2079` becomes dead code once the loop replaces the SQL — verify no other caller depends on it before deleting.

**Acceptance criteria:**
- `make test-unit` passes.
- `make test-integration` passes.
- New integration test: portal annual view for year Y equals sum-by-month of (Phase B statement for each month of Y).
- New performance test: p95 latency within current SLO.
- Owner-portal annual view in the FE renders unchanged for a fixture year (no UI changes — same JSON shape).

**API guidelines impact:** none — handler signature unchanged, response shape unchanged.
**RLS impact:** none — aggregator inherits RLS plumbing.
**i18n impact:** none — no new UI strings.

### Phase D — Cross-cutting verification

**Owner:** one agent. Runs after B + C land.

**Deliverables:**
1. RLS smoke test against a real tenant: log in as `king@kcra.com`, generate a statement, fetch the persisted row, render the PDF, fetch the annual view. All four reads return the same owner's data, never a different tenant's. Document in the progress tracker.
2. Update `docs/implementation/security/dynamic-credentials/rls-table-inventory.md` ONLY if any new table or policy was touched. Expected: no entry change for this work (refactor only — no schema changes anticipated). If schema does change in B or C, the responsible phase MUST add the inventory entry as part of its own deliverable, not defer to this phase.
3. API guideline compliance review: any new or modified handler must use `presentation.SendSuccessResponse` / `presentation.SendErrorResponseWithCode`, snake_case JSON tags, tenant extraction per `CLAUDE-API-GUIDELINES.md` §Handler Template. We don't expect new handlers in this work, but verify.
4. End-to-end smoke: regenerate the user's July partial-payment statement → confirm PDF, FE list view, and owner-portal annual view all agree numerically.

**Acceptance criteria:**
- `make test-unit` passes.
- `make test-integration` passes.
- All three paths produce identical numbers for the same period.

## 3. Agent fan-out & coordination

```
Phase A (sequential — single agent)
   │
   ▼
   ┌─────────────────────┬─────────────────────┐
   ▼                     ▼                     │
Phase B               Phase C                  │
(populator)           (portal annual)          │
   │                     │                     │
   └─────────────┬───────┘                     │
                 ▼                             │
            Phase D (verification)             │
```

**Coordination rules:**
1. Phase A spawns one agent. Main thread waits for completion before fanning Phase B + C.
2. Phase B + C run in parallel via two background agents. Each writes its progress entries into `progress-tracker.md` so the main thread can check status.
3. Each agent's task description includes: file:line refs from this plan, the acceptance criteria for its phase, and explicit instructions to run `make test-unit` + `make test-integration` before reporting completion.
4. Each agent reports back with:
   - List of files modified
   - Test counts (added / updated / passing / failing)
   - Any deviation from this plan (with reason)
   - Any newly discovered open questions that need user input
5. The main thread reviews every agent's report before marking the phase complete in the tracker. Trust-but-verify: read the diff for at least one file per phase.

## 4. Test discipline (applies to every phase)

- After backend changes: run `make test-unit` AND `make test-integration` before declaring a phase done.
- Pre-existing test failures (the ones we've documented across this thread) are noted but don't block — the bar is "no new failures introduced".
- Integration tests assume Postgres + NATS are available via `make dev-services`.
- Performance tests in Phase C run against the dev Postgres (no need for prod-scale data — the assertion is "no regression vs baseline", measured at the same scale).

## 5. Database / RLS / API guidelines compliance

- **DB changes via Goose only.** No expected schema changes in this work (the data model is stable; only the read path changes). If a phase discovers it needs a column or table, the agent writes a Goose migration following project conventions (plain SQL preferred, `+goose StatementBegin/End` if `DO $$` is unavoidable, idempotent matchers, `app.current_tenant()` + `FORCE ROW LEVEL SECURITY` for any new RLS-enabled table).
- **RLS inventory** at `docs/implementation/security/dynamic-credentials/rls-table-inventory.md` updates ONLY if a new table or policy is touched. Phases B + C do not anticipate any.
- **API guidelines** per `CLAUDE-API-GUIDELINES.md`: no new handlers expected. If one becomes necessary, follow the §Handler Template structure: tenant + user extraction → request bind → service call → error switch → `SendSuccessResponse`. snake_case JSON tags. RFC-clean status codes.
- **Frontend i18n**: no UI changes expected. If a phase surfaces a new label, both EN (`src/locales/enhanced/en/`) and FR (`src/locales/enhanced/fr/`) must ship together.

## 6. Risks (carried from source proposal §7)

1. **Backward compat with existing `owner_rental_incomes` rows.** Historical rows persist with old line-item content. Read path stays compatible (same table, same shape). Recomputing an old statement would change its numbers — operational decision, not in scope for this work.
2. **Performance** in Phase C — 12 SQL queries vs one. Mitigated by the `AggregateMany` fallback if measured p95 regresses. Decision is data-driven, not architectural.
3. **`RentalEventHandler.HandlePaymentReceived` side effects** — Phase B audit confirms commission journal entries and owner-balance updates continue to fire. Do NOT delete this handler in Phase B.
4. **`Phase-2 ledger override block`** at `owner_statement_service.go:920` — Phase B reviews whether the `TotalExpenses` override still has reason to exist after aggregator output replaces the `GrossRentalIncome` half.
5. **Pending-clearance semantics** — see `decisions.md` Q2; default is "count when cleared" + memo line for "scheduled but not yet cleared". Confirm with user before locking it into the aggregator.

## 7. Open items requiring user input

Captured in `decisions.md` — see Q2 (pending-clearance attribution). Q1/Q3/Q4/Q5 answered.

## 8. Out-of-scope follow-ups (file as backlog items after this work)

- Owner-portal monthly view (Q5) — UI + endpoint design. Estimate later.
- Removal of event-driven `OwnerRentalIncome` writes (Q3) — depends on confirming no other caller reads those rows independently of `OwnerStatement`.
- Backfill historical statements with re-computed values (operational decision; needs explicit user approval per statement or per tenant).
