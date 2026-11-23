# Owner Annual Statement — Single-Pass Aggregation & Invoice-Mode Recovery KPIs

> **Status:** Design — awaiting review before implementation.
> **Relates to:** `owner-statements-unification.md` (this aggregator is Phase C of that work),
> `../../implementation/agency/owner-statements-unification/decisions.md` (attribution/recovery rules),
> and `../architecture/rent-payments-reader-audit.md` item #4 (the perf defect this addresses).

## Revision History

| Date | Change |
|------|--------|
| 2026-10-04 | Initial design. Root-caused the slow annual statement (12× aggregator fan-out) and the 0 % recovery KPIs (expected rent sourced from the invoice-mode-empty legacy `rent_payments` path). Proposed a single-pass `AggregateYear` + batched invoice reader + KPI recomputation, with an equivalence test guaranteeing behaviour-neutral figures. |

## Problem

`GET /api/v1/owners/me/reports/annual-statement` is **slow**, and its recovery KPIs are **wrong** for
invoice-mode tenants.

Reproduced on Dev — **KCRA Homes** (`d0cfb0c3-9498-415b-8e66-dfafc5a6c0bd`, 100 % invoice-mode:
302 active + 338 terminated + 3 pending leases; 2 538 invoices / 1 037 payments), owner
*Koutouan Tchimou — P-X9HTM* (5 properties, 44 tenants). The statement renders correct amounts
(≈20 M FCFA of collections across Jan–May) but:

- the request is slow; and
- **Taux de Recouvrement** and **Rendement Net** both show **0 %** despite the real collections.

## Root cause

### Speed — 12× repeated fan-out
`OwnerPortalService.GetAnnualStatement` (`owner_portal_dashboard.go:348`) calls
`populateRecoveryFromAggregator` (`owner_portal_service.go:459`), which loops the canonical aggregator
**once per calendar month**:

```
for m := Jan..Dec {
    snap := stmtAggregator.Aggregate(ctx, tenantID, ownerID, monthPeriod(m), opts)
    // bucket snap into month m
}
```

Each `Aggregate` call (`owner_statement_aggregator.go:373`) re-runs the full owner fan-out, almost all
of which is **period-independent** and therefore pure waste when repeated 12×:

| Fetch | Scope | Period-dependent? |
|-------|-------|-------------------|
| `ownerRepo.GetByID` | 1 / call | no |
| `propertyRepo.FindByOwner` | 1 / call | no |
| `leaseRepo.FindByProperty` | 1 / property / call | no |
| `renterRepo.GetByIDWithTenant` | 1 / lease / call | no |
| `leaseScheduleAttrProvider.GetLeaseScheduleAttributes` | 1 / lease / call | no |
| `rentPaymentRepo.FindByLease` (schedule-mode) | 1 / lease / call | no (fetches all, filtered in memory) |
| `invoiceReader.OwnerStatementFiguresForLease` (invoice-mode) | 1 / lease / call | **yes** |
| `expenseReader.ListByOwnerInPeriod` | 1 / call | **yes** |

For KCRA (5 properties, 44 leases) a single month ≈ `1 + 1 + 5 + 44 + 44(invoice figures) + 1(expenses)`
≈ **95 queries**, ×12 ≈ **1 140 queries/request** — plus the legacy `portalRepo.GetAnnualStatement`
(a handful of set-based queries). This matches the reader audit's ~1 900 estimate.

### 0 % recovery KPIs — expected rent from the empty legacy path
In the same method the KPI block is a documented **no-op** (`owner_portal_service.go:728-737`):
`RecoveryRate` and `NetYield` keep the **legacy** values. Those come from
`OwnerPortalRepository.GetAnnualStatement` (`owner_portal_repo_analytics.go:227`), whose *expected rent*
denominator is derived from `rental.rent_payments`. That table is **empty for invoice-mode leases**
(collections live in `financial.invoices`/`payments`), so expected rent = 0 → the ratios collapse to
0 % even though collections are ~20 M. (BestMonth / DelinquentTenants / OccupancyRate are already
recomputed from the refreshed recovery side and are correct — only the expected-rent-denominated ratios
are broken.)

## Design

### 1. `AggregateYear` — single-pass annual aggregation
Add to the `OwnerStatementAggregator` interface (`owner_statement_aggregator.go:280`) and implement:

```go
AggregateYear(ctx, tenantID, ownerID sharedDomain.ID, year int, opts AggregateOptions)
    ([]*OwnerStatementSnapshot /* length 12, index 0 = January */, error)
```

- Fetch every **period-independent** input **once** (owner, properties, per-property leases, per-lease
  renter, per-lease schedule attrs, per-lease `rent_payments`).
- Produce the 12 monthly `OwnerStatementSnapshot`s by bucketing each lease's contribution into the
  month(s) it belongs to:
  - **schedule-mode** — one pass over the lease's `rent_payments`; the existing attribution
    (`FirstCoveredMonth` + clearance/deposit rules, `owner_statement_aggregator.go:620-700`) already
    yields the target month, so each payment lands in exactly one month bucket (vs today's re-scan of
    all payments 12×).
  - **invoice-mode** — the period-dependent figures come from the batched reader (§2), falling back to
    12 per-month `OwnerStatementFiguresForLease` calls if the batch call fails.
  - **expenses** — fetch once for a Jan 1–Dec 31 period and bucket by `incurred_date` month (this
    removes the per-month dedup seen-set currently in `populateRecoveryFromAggregator`).
- **Shared core:** extract the per-lease/per-property computation into one helper used by **both**
  `Aggregate(period)` (retained for invoice-preview's single-period use) and `AggregateYear`, so there
  is exactly one implementation of the recovery/arrears/commission rules.

### 2. Batched invoice figures
`internal/modules/financial/infrastructure/repositories/invoice_repository.go` + `invoice_sqlc_reader.go`
+ a new query in `infrastructure/sqlc/queries/invoice.sql`:

```go
OwnerStatementFiguresForLeaseMonths(ctx, leaseID, tenantID sharedDomain.ID, year int)
    ([12]OwnerStatementLeaseFigures, error)
```

One query returning billed / recovered / unpaid grouped by month (the same two sub-queries that back
`OwnerStatementFiguresForLease`, `invoice.sql.go:3039/3072`, `GROUP BY` period month), plus the running
pre-month arrears. Exposed on the aggregator's `invoiceReader` interface
(`owner_statement_aggregator.go:325`) and its bridge. **Fallback preserved** so the fetch-once win lands
even if the batch query is deferred.

### 3. Recovery KPI recomputation
In `populateRecoveryFromAggregator`:
- Call `AggregateYear` **once**; keep the existing accumulation over the 12 returned snapshots
  (property/tenant buckets, collections, expenses) unchanged.
- Accumulate **annual expected rent** from each snapshot's per-tenant `RentDue` (the expected figure
  the aggregator already computes for invoice- and schedule-mode alike).
- Replace the no-op block with:
  - `RecoveryRate = 100 * grandCollections.Total / expectedRent` (guard `expectedRent > 0`);
  - `NetYield = 100 * (grandCollections.Total - grandExpenseTotals.Total) / expectedRent`.

### Before / after (KCRA, 5 properties / 44 leases)

| | Queries / request |
|---|---|
| Today | ≈1 140 (aggregator) + legacy set-based |
| After (per-month invoice fallback) | ≈ `1 + 1 + 5 + 44 + 44×12 + 1` ≈ **580** |
| After (batched invoice reader) | ≈ `1 + 1 + 5 + 44 + 44 + 1` ≈ **96** |

## Behaviour-neutrality guarantee

The displayed collection/expense/arrears figures **must not change** — only latency and the two KPI
ratios. The safety net is an equivalence test:

> For a seeded owner, `AggregateYear(year)[m-1]` is field-for-field equal to
> `Aggregate(monthPeriod(m))` for every month `m`, for **both** an invoice-mode and a schedule-mode
> fixture.

The KPI change is additive (previously 0 % by defect).

## Verification & rollout

- **Equivalence integration test** (critical) in `internal/shared/integration_tests/owner/`, patterned
  on `owner_portal_aggregation_integration_test.go`.
- **Perf (structural) unit test** with counting repo mocks: `AggregateYear` fetches owner/properties/
  leases once, not 12×.
- **KPI test:** invoice-mode fixture with collections → `RecoveryRate > 0`, `NetYield` consistent.
- **Live smoke:** rebuild, hit `GET /api/v1/owners/me/reports/annual-statement?year=2026` on Dev as the
  KCRA owner (`king@kcra.com`); confirm figures match the current screenshot, KPIs non-zero, latency
  markedly lower.
- **Lanes:** `make test-unit` + `make test-integration PKGS="./internal/shared/integration_tests/owner ./internal/modules/owner/..."`; arch guards if the sqlc file set changes.

## Out of scope
- Schedule-mode data gap (UAT LLC has leases + rents but no materialized `rent_payments`) — audit #3.
- The two un-fenced readers (owner document listing #8, generic `rent_payment_query` List/Search #9) —
  audit #1/#2. Neither affects this endpoint.
- Full retirement of `rental.rent_payments` — audit #5.
