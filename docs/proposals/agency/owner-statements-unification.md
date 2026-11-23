# Owner Statements — Unifying the Three Computation Paths

**Date:** 2026-05-27
**Status:** Shipped — code-verified 2026-08-08 (see docs/BACKLOG.md §B).
**Severity:** P1 (correctness) — the PDF assembler drops Partial and Overpaid payments from the "Total loyers encaissés" line, producing 0 FCFA for periods where rent was demonstrably received. The persisted DB row, the PDF, and the portal annual view each pull from a different SQL source with no enforcement that they agree.
**Related:**
- `docs/proposals/agency/financial/owner-revenue-data-flow-proposal.md` (owner revenue pipeline overview)
- `docs/proposals/bug-fixes/bug-463-allow-overpayment.md` (overpaid status semantics; portal annual view already special-cases `'overpaid'` at `owner_portal_repository.go:2079`)
- `docs/proposals/bug-fixes/bug-448-receipt-partial-payment.md` (partial-payment receipts; same status family that the assembler drops)
- Recent fixes already merged in `populateStatementData` (P9 active-lease filter, `IncludeEmpty` gating, Phase-2 ledger overrides at `owner_statement_service.go:920`)

## Revision History

| Date       | Change |
|------------|--------|
| 2026-05-27 | Initial proposal. Identifies three independent owner-statement computation paths producing drifting numbers. Proposes a single `OwnerStatementAggregator` shared between persisted-row generation, PDF assembly, and portal annual view. Migration is 4 steps; the partial/overpaid bug becomes a 1-line change once Step 1 lands. |
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Proposal — awaiting confirmation"). Evidence: owner/.../aggregator/owner_statement_aggregator.go, commit fb93860b. Tracked in docs/BACKLOG.md §B. |

---

## 1. Why now

A user reported the PDF for an owner statement showed **0 FCFA** under "Total loyers encaissés" for July despite a 200,000 FCFA partial payment, and ignored an 800,000 FCFA overpayment in April. The persisted `owner_statement` row for the same period showed different numbers. The portal annual view, hitting the same data again, would have shown a third set.

The root cause is structural, not local: there is no single producer of the "what rent did this owner recover in this period" answer. Three independent paths compute it three ways:

| | Persisted DB row (Path A) | PDF (Path B) | Portal annual view (Path C) |
|---|---|---|---|
| Data source | `owner.owner_rental_incomes` JOIN `owner.owner_statements` (child rows of prior statements) | Raw `rental.rent_payments` rows via `FindByLease` | Raw `rental.rent_payments` rows via a third, hand-rolled SQL |
| Definition of "recovered" | Sum of pre-existing `OwnerRentalIncome.RentReceived`, populated event-by-event via `RentalEventHandler.HandlePaymentReceived` | `if payment.Status == PaymentStatusPaid { amountRecovered += AmountPaid }` — drops Partial, Overpaid, Pending | SQL `COALESCE … include 'overpaid'` (see comment at `owner_portal_repository.go:2079`) |
| Includes partial | Depends on whether `OnRentPaymentReceived` fired and what amount it stamped | **No (bug)** | Yes |
| Includes overpaid | Same as above | **No (bug)** | Yes (clamped) |
| Includes pending-clearance | Same as above | No | Currently no — open question §10 |

The persisted row and the PDF are visibly the *same statement* to the user. They drift silently. Fixing the assembler's status check in isolation makes the bug go away for now but does not stop the next drift.

## 2. Current-state matrix (path-by-path)

### Path A — Agency-side statement generation (persisted DB row)

| | |
|---|---|
| HTTP | `POST /api/v1/owners/:id/statements` |
| Handler | `OwnerFinancialHandler.GenerateStatement` (`internal/modules/owner/interfaces/http/handlers/owner_financial_handler.go:54`) |
| Service | `OwnerStatementService.GenerateStatement` (`internal/modules/owner/application/services/owner_statement_service.go:217`) |
| Populator | `populateStatementData` (`internal/modules/owner/application/services/owner_statement_service.go:775`) |
| Data source | `financialRepo.GetRentalIncomesByPeriod(...)` (`internal/modules/owner/infrastructure/repositories/owner_financial_repository.go:564`) — JOINs `owner.owner_rental_incomes` ON `owner.owner_statements` for the period |
| Output shape | Persisted `OwnerStatement` aggregate + child `OwnerRentalIncome[]` rows |
| Side effect | Fires async PDF generation: `documentService.GenerateDocument(EntityRef: "owner:<id>")` (`owner_statement_service.go:1080`) — this triggers Path B |
| Important caveat | Reads *previously created* rental_income rows. It does **not** compute from `rental.rent_payments`. The Phase-2 ledger overrides at `owner_statement_service.go:920` paper over this for `GrossRentalIncome` / `TotalExpenses` *scalars*, but the *line items* persisted into `owner.owner_rental_incomes` still come from whatever the event handler wrote. |

### Path B — PDF assembly (executed async from Path A)

| | |
|---|---|
| Trigger | `DocumentService.GenerateDocument` invokes the registered assembler |
| Assembler | `OwnerStatementAssembler.AssembleData` (`internal/modules/documents/application/services/assemblers/owner_statement_assembler.go:71`) |
| Data source | `rentPaymentRepo.FindByLease(ctx, lease.ID, tenantID)` (`owner_statement_assembler.go:385`) — raw `rental.rent_payments` rows |
| Aggregation | In-memory loop at `owner_statement_assembler.go:402-419`. Pseudocode: <br><br>`rentDue += payment.AmountDue.Amount`<br>`if payment.Status == PaymentStatusPaid { amountRecovered += payment.AmountPaid.Amount; monthsRecovered++ }`<br>`unpaid := rentDue - amountRecovered` |
| Output shape | `map[string]interface{}` template data: `{ properties[], tenants[], totals, ... }` |
| Bug | The `Status == PaymentStatusPaid` filter drops every other status family — including `PaymentStatusPartial` and `PaymentStatusOverpaid`, which represent rent that was actually received. The correct per-row contribution is `payment.AmountPaid.Amount` (or `payment.AmountDue.Amount - payment.GetRemainingBalance().Amount`) for any status that is not `pending` / `voided`. |
| Arrears branch | Computed separately at `owner_statement_assembler.go:394-400` using `payment.GetRemainingBalance()` — i.e. the arrears computation already knows the right way to read partial balances. The "recovered" computation 8 lines later disagrees with it. |

### Path C — Owner portal annual view (JSON only)

| | |
|---|---|
| HTTP | `GET /api/v1/owners/me/reports/annual-statement` |
| Handler | `OwnerPortalHandler.GetMyAnnualStatement` (`internal/modules/owner/interfaces/http/handlers/owner_portal_handler.go:1048`) |
| Service | `OwnerPortalService.GetAnnualStatement` (`internal/modules/owner/application/services/owner_portal_service.go:1030`) |
| Data source | `portalRepo.GetAnnualStatement(ctx, tenantID, ownerID, year)` (`internal/modules/owner/infrastructure/repositories/owner_portal_repository.go:2003`) — hand-rolled SQL aggregating `rental.rent_payments` JOIN `rental.leases` JOIN `rental.renters` JOIN `property.properties` JOIN `owner.property_owners` |
| Output shape | `AnnualOwnerStatement` (`internal/modules/owner/domain/portal_repository.go:443`) — month-by-month grid per property/tenant |
| Definition of "recovered" | SQL-side `COALESCE` with explicit handling of `'overpaid'`, separate from Path B's Go-side filter |
| Tests of equality with Path A or Path B | None |

### Path A's upstream feeder

The `owner.owner_rental_incomes` rows Path A reads are written by `RentalEventHandler.HandlePaymentReceived` → `FinancialIntegrationService.OnRentPaymentReceived` (`internal/modules/owner/infrastructure/events/rental_event_handler.go:89`). This is a separate write path with its own correctness model (idempotency keyed on payment ID, owner lookup via property ownership). Any event that fails to fire — backfilled payments, payments imported via legacy migration, payments created during the brief window when the event subscriber was down — never produces a rental income row, so Path A's "recovered" silently understates reality.

## 3. Target architecture

### 3.1 Single producer: `OwnerStatementAggregator`

Introduce one component in the **owner module** (since it owns the policy of how owner revenue is computed) with this interface (illustrative; exact placement TBD during Step 1):

```
package services // internal/modules/owner/application/services

type OwnerStatementAggregator interface {
    // Aggregate returns the canonical view of an owner's financial position for
    // a closed [start, end] period. Pure function over (tenantID, ownerID, period):
    // no writes, no event emission, deterministic given the underlying tables.
    Aggregate(
        ctx context.Context,
        tenantID sharedDomain.ID,
        ownerID sharedDomain.ID,
        period Period,
        opts AggregateOptions,
    ) (*OwnerStatementSnapshot, error)
}
```

`OwnerStatementSnapshot` is the union of what all three consumers need today:

```
type OwnerStatementSnapshot struct {
    Owner      OwnerHeader               // name, code, etc.
    Period     Period
    Currency   string
    Properties []PropertySnapshot        // properties with at least one active lease in period
    Tenants    []TenantSnapshot          // flattened per-lease rows (PDF needs this)
    Expenses   []ExpenseLine             // approved expenses in period
    Adjustments []AdjustmentLine
    Totals     SnapshotTotals            // GrossRentalIncome, TotalExpenses, Commissions, NetAmount
}
```

The shape is informed by `OwnerStatementAssembler` (PDF template variables) ∪ `OwnerStatement` aggregate (persisted scalars) ∪ `AnnualOwnerStatement` (monthly grid). All three become projections of the snapshot, not independent computations.

### 3.2 One definition of "recovered"

Inside the aggregator, recovered amount per payment is computed exactly once. The contract:

| Status | Contribution to `recovered` |
|---|---|
| `paid` | `AmountPaid.Amount` |
| `partial` | `AmountPaid.Amount` (= `AmountDue - GetRemainingBalance()`) |
| `overpaid` | `min(AmountPaid.Amount, AmountDue.Amount)` (excess is renter credit, see §10) |
| `pending` | `0` (open question §10 — does pending-clearance count?) |
| `voided` / `refunded` / `disputed` | `0` |

`unpaid` per payment is `GetRemainingBalance().Amount` (clamped at zero for overpaid). The PDF assembler's current `rentDue - amountRecovered` aggregation produces the same number when each row is summed correctly, but using `GetRemainingBalance()` per-row is the source-of-truth — it's the method the domain entity already uses for arrears at `owner_statement_assembler.go:398`.

### 3.3 How each path changes

| Path | Today | After |
|---|---|---|
| A — `populateStatementData` | Reads `owner_rental_incomes` JOIN | Calls `aggregator.Aggregate(...)`, then writes the snapshot back into the `OwnerStatement` aggregate's scalars **and** materialises one `OwnerRentalIncome` row per `TenantSnapshot`. The `owner_rental_incomes` table becomes a **derived cache** of the aggregator's output, not an independent truth. |
| B — `OwnerStatementAssembler.AssembleData` | Reads `rent_payments`, computes recovered with buggy filter | Calls `aggregator.Aggregate(...)`, projects snapshot → PDF template map. Status filter logic deletes; in-memory aggregation deletes. |
| C — `OwnerPortalService.GetAnnualStatement` | Calls `portalRepo.GetAnnualStatement` (separate SQL) | Calls `aggregator.Aggregate(...)` twelve times (one per month) and assembles into `AnnualOwnerStatement`. Hand-rolled SQL repository method is deprecated. |

### 3.4 What this fixes by construction

1. **The partial/overpaid bug disappears.** There is one place that maps `payment.Status` → contribution; the table in §3.2 is the entire definition.
2. **The PDF cannot drift from the DB row.** They project the same in-memory snapshot. Any divergence would require code changes in both the persistence step and the template-projection step — visible in code review.
3. **The portal annual view stops being a parallel SQL universe.** Same producer → same numbers → reconciliation by construction.
4. **Event-driven population stops being load-bearing.** The persisted `owner_rental_incomes` row becomes a *cache* with a deterministic recovery path: re-running `Aggregate` will reproduce it. Missed events become a non-issue.

### 3.5 What this does NOT change

- **HTTP routes and triggers stay as they are.** `POST /owners/:id/statements`, `GET /owners/me/reports/annual-statement`, and the async PDF callback all keep their current external contract.
- **Persisted `OwnerStatement` row and `OwnerRentalIncome` line items stay in the database.** Frontend list views, audit history, and existing exports continue to read them. They become derivable, not optional.
- **PDF rendering pipeline stays.** `OwnerStatementAssembler` keeps its registration with the documents module; only its internal implementation changes.
- **`RentalEventHandler.HandlePaymentReceived` keeps firing.** It can either continue writing through (cache-aside pattern) or be deprecated in favour of write-through on aggregator invocations. Step 3 makes this call.

## 4. Migration plan

Four steps, each independently shippable. Sequencing matters only for **risk**, not correctness — Step 2 is required for the user-reported bug and can ship before Step 1 if needed.

### Step 1 — Extract the aggregator (code motion, no behaviour change)

**Scope:** Move the body of `OwnerStatementAssembler.AssembleData` (the per-lease loop at `owner_statement_assembler.go:385-450`-ish) into a new `OwnerStatementAggregator.Aggregate` method. The assembler becomes a thin shim: `Aggregate(...)` → `projectSnapshotToTemplateMap(...)`. No other caller is rewired yet.

**Effort:** S (≈1-2 days). Mostly mechanical. The new component lives in `internal/modules/owner/application/services/` (owner module owns the policy) and is consumed by `internal/modules/documents/application/services/assemblers/`. Cross-module wiring follows the same pattern as `OwnerStatementService → DocumentService` today.

**Risk:** Low. Same SQL, same in-memory logic, just moved.

**Behavioural change:** None. PDF still has the partial/overpaid bug.

**Tests:** No new tests required. Existing assembler tests (`owner_statement_assembler_test.go:572-848`+) keep passing as a regression net.

### Step 2 — Fix the partial/overpaid bug

**Scope:** Replace the `if payment.Status == PaymentStatusPaid` filter (currently at `owner_statement_assembler.go:415`) with the status-matrix table from §3.2.

**Effort:** XS (≈0.5 days). One file, one function, four test cases.

**Risk:** Low — narrowly-scoped logic change. The new logic is what `GetRemainingBalance()` already does at the arrears branch 15 lines above; the two branches will agree by construction.

**Behavioural change:** PDFs start showing the correct recovered amount for periods containing Partial or Overpaid payments. **This is the short-term fix shipping now for the reported bug.**

- If Step 1 has landed: this is a 1-line edit inside the aggregator, picked up by the assembler automatically.
- If Step 1 has not landed: this ships standalone inside `OwnerStatementAssembler.AssembleData`. Step 1 can re-extract later with no further behaviour change.

**Tests:** New unit tests in `owner_statement_assembler_test.go` (or `owner_statement_aggregator_test.go` if Step 1 landed first):
- Period with one `paid` payment → recovered = `AmountPaid`
- Period with one `partial` payment of 200k against 300k due → recovered = 200k, unpaid = 100k
- Period with one `overpaid` payment of 800k against 0k due (the April case) → recovered = clamped per §10 decision
- Period with one `pending` payment → recovered = 0 (or whatever §10 decides)
- Period with mixed statuses → totals correct

### Step 3 — Switch `populateStatementData` to use the aggregator

**Scope:** Replace the `financialRepo.GetRentalIncomesByPeriod` call at `owner_statement_service.go:825-829` (inside the `sp_rental_incomes` savepoint) with an `aggregator.Aggregate(...)` call. Persist the resulting `TenantSnapshot[]` as `OwnerRentalIncome` rows via the existing `AddRentalIncome` API on the aggregate. The Phase-2 ledger override block at `owner_statement_service.go:920` is reviewed; the per-property scalars produced by the aggregator should make most of it redundant — keep the override only for any scalar the aggregator demonstrably cannot produce today (TBD during the step).

**Effort:** M (≈3-5 days). The persistence side is unchanged (the aggregate still serialises the same way); the populator gets simpler.

**Risk:** Medium. Persisted rows for *new* statements will have line items derived from the aggregator instead of from event-driven `OwnerRentalIncome` writes. Existing rows in the database are not migrated — backward compat with historical statements relies on them remaining readable, which they do (same table, same shape).

**Behavioural change:** Persisted `OwnerStatement` scalars and child `OwnerRentalIncome` rows now match the PDF for the same statement, by construction. Drift detection becomes a regression test rather than a production incident.

**Tests:**
- Integration: generate a statement → fetch persisted row → render the PDF → assert `OwnerStatement.GrossRentalIncome == sum(PDF.totals.recovered)`. This is the test that *should have existed* and would have caught the reported bug.
- Update: existing `payment_statement_sync_integration_test.go` cases (e.g. `internal/modules/owner/integration_tests/payment_statement_sync_integration_test.go:407+`) need their assertions revisited — they currently assert that `HandlePaymentReceived` populates `owner_rental_incomes`. After Step 3 they should assert *either* that the row exists *or* that re-running `populateStatementData` produces it (cache-aside semantics).

### Step 4 — Switch `GetAnnualStatement` to loop the aggregator

**Scope:** Rewrite `OwnerPortalService.GetAnnualStatement` (`owner_portal_service.go:1030`) to call `aggregator.Aggregate(...)` twelve times (Jan-Dec of the requested year) and assemble the results into the existing `AnnualOwnerStatement` shape. Deprecate `portalRepo.GetAnnualStatement` and the supporting Raw SQL at `owner_portal_repository.go:2003-2200`-ish.

**Effort:** M (≈3-5 days). The `AnnualOwnerStatement` shape (`portal_repository.go:443`) has fields the per-period snapshot doesn't directly produce — `ArrearsRecovered`, `CumulativeRemitted`, `OutstandingBalance` — those need explicit projection logic on top of the per-month snapshots. Some may need an additional aggregator method (`AggregateArrearsRecovered(period)`) or a query against the disbursement ledger.

**Risk:** Medium. Twelve aggregator calls per request vs one bespoke SQL query. Performance section §7 below.

**Behavioural change:** Portal annual view numbers reconcile exactly with the per-period statement and the PDF. The `'overpaid'` special case currently hand-coded at `owner_portal_repository.go:2079` becomes redundant — the aggregator already handles it.

**Tests:**
- Integration: portal annual view for year Y == sum-by-month of (Path A statement for each month of Y).
- Performance: assert p95 latency stays under existing SLO (TBD — see §7).

## 5. Blast radius

### Files modified (by step)

**Step 1:**
- `internal/modules/documents/application/services/assemblers/owner_statement_assembler.go` (extract method)
- New: `internal/modules/owner/application/services/owner_statement_aggregator.go`
- New: `internal/modules/owner/application/services/owner_statement_aggregator_test.go`
- Wiring: wherever `OwnerStatementAssembler` is constructed (the assembler-registration site, grep `NewOwnerStatementAssembler`) — adds the aggregator dependency.

**Step 2:**
- `internal/modules/documents/application/services/assemblers/owner_statement_assembler.go` (if Step 1 not done)
- OR `internal/modules/owner/application/services/owner_statement_aggregator.go` (if Step 1 done)
- `internal/modules/documents/application/services/assemblers/owner_statement_assembler_test.go` — at least four new cases per §4 Step 2

**Step 3:**
- `internal/modules/owner/application/services/owner_statement_service.go` — `populateStatementData` body around `:825`; possibly slim down Phase-2 override block at `:920`
- `internal/modules/owner/infrastructure/repositories/owner_financial_repository.go` — `GetRentalIncomesByPeriod` becomes call-by-step-3-only (keep for cache-aside read path)
- `internal/modules/owner/integration_tests/payment_statement_sync_integration_test.go` — assertion updates
- `internal/modules/owner/integration_tests/financial_automation_integration_test.go` — review
- New: integration test asserting persisted-row == PDF-totals

**Step 4:**
- `internal/modules/owner/application/services/owner_portal_service.go` — `GetAnnualStatement` rewrite
- `internal/modules/owner/infrastructure/repositories/owner_portal_repository.go` — deprecate `GetAnnualStatement` at `:2003` and the supporting `Raw(...)` blocks
- `internal/modules/owner/domain/portal_repository.go:74` — `GetAnnualStatement` interface entry can be removed once no production caller remains
- `internal/modules/owner/application/services/owner_portal_service_test.go` — `MockOwnerPortalRepository.GetAnnualStatement` (`:825`) becomes unused

### Test count estimate

| Step | New tests | Updated tests |
|---|---:|---:|
| 1 | 0 | 0 (regression net only) |
| 2 | ~4-6 unit | 0 |
| 3 | ~2 integration | ~4-6 in `payment_statement_sync_integration_test.go` and `financial_automation_integration_test.go` |
| 4 | ~3 integration + 1 performance | ~3 in `owner_portal_service_test.go` |

## 6. Test plan

### Aggregator-level (unit)

The status × period matrix is the entire contract:

| Test name | Setup | Assertion |
|---|---|---|
| `TestAggregator_Recovered_Paid` | 1 payment, status=paid, due=300k, paid=300k | recovered=300k, unpaid=0 |
| `TestAggregator_Recovered_Partial` | 1 payment, status=partial, due=300k, paid=200k | recovered=200k, unpaid=100k |
| `TestAggregator_Recovered_Overpaid` | 1 payment, status=overpaid, due=0, paid=800k | recovered per §10 decision |
| `TestAggregator_Recovered_Pending` | 1 payment, status=pending | recovered per §10 decision |
| `TestAggregator_Recovered_Voided` | 1 payment, status=voided | recovered=0 |
| `TestAggregator_OutsidePeriod_Excluded` | 1 payment, due_date before period | not included in totals |
| `TestAggregator_Arrears_PriorPeriod` | 1 unpaid payment, due_date before period | included in arrears, not in recovered |
| `TestAggregator_MultipleLeases_PerPropertyTotals` | 2 leases on 1 property | property subtotal = sum of lease subtotals |

### Cross-path consistency (integration, Postgres testcontainer)

| Test name | Scenario | Assertion |
|---|---|---|
| `TestStatement_PersistedRow_MatchesPDF` | Generate a statement (Path A) for a period containing one Partial and one Overpaid payment. Render the PDF (Path B). | `statement.GrossRentalIncome == sum(pdf.tenants[].recovered)`. **This is the test that would have caught the reported bug.** |
| `TestAnnualView_MatchesPerMonthStatements` | Generate 12 statements for year Y, then fetch the portal annual view for Y. | `annualView.collections.months[i] == sum(month_i_statement.tenants[].recovered)` for every i. |
| `TestEventReplay_Cache_Idempotent` | Generate a statement, fire the same `PaymentReceivedEvent` twice, regenerate the statement. | `OwnerRentalIncome` rows are produced once; totals unchanged. |

## 7. Risks

### Backward compat with existing `owner.owner_rental_incomes` rows

Historical rows persisted before Step 3 may have line items computed by the event handler with the old definition of "recovered" (whatever `OnRentPaymentReceived` decided to stamp at the time). The aggregator's output may not exactly reproduce them. Two mitigations:

- **Read path** unchanged: `GetRentalIncomesByPeriod` keeps working; old statements render with old numbers. No backfill needed.
- **Forward path**: new statements use aggregator output. Re-generation of an old statement would change its numbers — flag this as a deliberate operational decision (likely behind an explicit "recompute" action).

### Performance — aggregator per call vs cached row

- **Path A** (statement generation) was already running expensive joins, no regression expected.
- **Path B** (PDF) was already querying `rent_payments` via `FindByLease`. The aggregator does the same query in the same place. No regression expected. If anything, the aggregator's snapshot can be passed *into* the assembler from Path A's call site (avoiding a second SQL round-trip), opening an optimisation lane for free.
- **Path C** (annual view) goes from 1 hand-rolled SQL to 12 aggregator calls. Worst case: 12× the SQL round-trips. Mitigation options to evaluate during Step 4: (a) add an `AggregateMany(periods []Period)` method that issues one SQL covering all 12 months and partitions client-side; (b) accept 12 calls if measured p95 stays within SLO. Both are valid; the choice is data-driven, not architectural.

### Event-driven population is currently load-bearing for some flows — verify

`RentalEventHandler.HandlePaymentReceived` (`rental_event_handler.go:89`) → `FinancialIntegrationService.OnRentPaymentReceived` may have side effects beyond writing `owner_rental_incomes` (commission journal entries, owner-balance updates, …). Step 3 deprecates the read of those rows but **does not** deprecate the writes. The handler keeps firing. Before merging Step 3, audit `OnRentPaymentReceived` to confirm every side effect is either (a) still needed for non-statement reasons, or (b) re-derivable from aggregator output. **Do not** delete the handler in Step 3.

### Frontend response shape

The persisted `OwnerStatement` row is consumed by the frontend statement-list and statement-detail views. Step 3 changes how line items are produced but not the shape of `OwnerRentalIncome` rows (same table, same columns). Frontend should be unaffected; verify by running the existing E2E suite on the statement profile.

### `Phase-2 ledger override block` interaction

The override block at `owner_statement_service.go:920` exists specifically because `GetRentalIncomesByPeriod` returns nothing for freshly-generated statements. Once Step 3 replaces that with aggregator output, the override block's reason-to-exist evaporates for the `GrossRentalIncome` field. The `TotalExpenses` override may still be needed (the aggregator doesn't currently know about ledger-side expense rollups) — review during Step 3.

## 8. Open questions

1. **Overpaid contribution.** For an `overpaid` payment, does "recovered" mean `AmountDue` (what was actually owed to the owner for that month — excess goes onto renter credit, not owner remittance) or `AmountPaid` (cash received in the period, regardless of attribution)? Today, Path C clamps at the paid amount with a special-case comment; Path B drops the row entirely. Recommend `min(AmountPaid, AmountDue)` with the excess tracked separately as a renter-credit line — but this is a **product decision**, not a code decision.

2. **Pending-clearance payments.** A cheque deposited in July with `ClearanceStatus = pending` clears in August. Does it count toward July (the recorded period) or August (the cleared period)? Today, Path B's `Status == paid` filter implicitly excludes it (the payment status is not yet `paid`); Path C does the same by SQL. Recommend: **explicit `ClearanceStatus`-aware policy in the aggregator** with a default of "count when cleared", and a separate "scheduled but not yet cleared" field in the snapshot so the PDF can show it as a memo line. **Product decision needed.**

3. **Should `populateStatementData` keep writing `owner_rental_incomes` rows at all?** Once the aggregator is the source of truth and re-running it reproduces the rows, the persisted child rows are an optimisation (avoid recomputing on every list-view fetch). If the list view never reads individual line items — only `OwnerStatement` scalars — then the rows can be dropped entirely in a later step. **Out of scope for this proposal**, but worth tracking.

4. **Disbursement-side numbers (`CumulativeRemitted`, `OutstandingBalance` on `AnnualOwnerStatement`).** Those are not "what rent was recovered" — they're "what has been paid out to the owner". Step 4 needs to confirm those continue to be sourced from `owner_disbursements` (or wherever today) and are not folded into the aggregator. Recommendation: keep them as a separate concern; the aggregator only owns the *recovery* side of the ledger.

5. **Owner-portal monthly view (if any).** This proposal covers the *annual* portal view. If there is a *monthly* portal endpoint that hits the same data with a fourth code path, it should be folded in during Step 4 — verify during scoping.
