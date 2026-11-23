# Owner-portal remainder — re-sourcing R7–R11 from invoices

**Status:** Design proposal + first implementation slice. Classifies the owner-side read surfaces the census ([`03-if3-rent-payments-reader-census.md`](../../../implementation/agency/financial/invoice/03-if3-rent-payments-reader-census.md)) grouped as the "owner cluster" (R7–R11) after the owner-statement aggregator itself (R6) was re-sourced in [`13-owner-statement-resourcing.md`](./13-owner-statement-resourcing.md). Establishes which surfaces are **live** (need re-pointing), **dead** (no caller — remove, don't re-point), or **already handled** (overwritten by the canonical aggregator).
**Relates to:** `13-owner-statement-resourcing.md` (R6, shipped), `14-outstanding-reads-and-reporting-resourcing.md` (reporting R10), `10-target-accounting-model.md`, `11-owner-agency-ledger-legs-decision.md`.

## Revision History

| Date | Change |
|------|--------|
| 2026-08-21 | Initial proposal + slice 7. Classifies R7–R11; re-points the live `GetOwnerAnalytics` dashboard reads (collection rate + actual-revenue trend) to include invoice-mode leases. |
| 2026-08-21 | Slice 8 (cluster closeout). Inspected R8/R9: R8 (`PaymentBatchService.calculateBatchSummary`) is **dormant** (handler never route-registered; `TotalProperties` query references a non-existent `rent_payments.property_id` column → always errors to 0), R9 is a **document-linkage** join, not a rent-figure read. Removed the dead R11 (`SumOwnerRentalIncomeByPeriod`). No live money-read re-point remains in the owner cluster. |

## 1. Why a separate doc

Doc 13 re-sourced the **owner statement** — the financial document. The census also lists four more owner-side surfaces (R7–R11). On inspection they are **not** all live re-point work: two are dead or already-superseded. Recording that here prevents the next slice from "re-pointing" code that no caller exercises.

## 2. Classification

| Census # | Surface | Verdict | Evidence / action |
|---|---|---|---|
| **R7a** | `OwnerPortalRepository.GetOwnerAnalytics` — collection rate + actual-revenue trend | **Live** | `GET /owners/:id/analytics`. Counts `rent_payments` by status; invoice-mode leases have no `rent_payments` rows so they were **silently dropped** from both figures. **Re-pointed in this slice.** |
| **R7b** | `OwnerPortalRepository.GetAnnualStatement` — current-year recovery cells | **Already handled** | `OwnerPortalService.GetAnnualStatement` loops the canonical aggregator 12× and **overwrites** the recovery-side fields (Properties[], Collections, per-tenant monthly cells). The `rent_payments` reads at the repo lines 2113/2150 feed values the service discards. Left in place until the disbursement-side split (a Phase D follow-up already noted in the method's own deprecation comment). |
| **R7c** | `GetAnnualStatement` — prior-year arrears + arrears-recovery sections | **Live (deferred)** | These sections (`arrRows`, `recRows`) are still `rent_payments`-native and are *not* overwritten by the aggregator. Re-point deferred to a later slice — annual arrears is lower-traffic than the monthly dashboard and needs the prior-year invoice history that IF-11 backfill provides. |
| **R8** | `PaymentBatchService.calculateBatchSummary` | **Dormant** | The owner-module `PaymentBatchHandler` is **never instantiated or route-registered** in `cmd/api/bootstrap` (only the financial module's handler is), and `CreatePaymentBatch` has no event subscriber — so `calculateBatchSummary` is unreachable. Corroborated by its `TotalProperties` query counting `rp.property_id`, a column that **does not exist** on `rental.rent_payments` (the query always errors → 0; a live payout path would not ship that). **No re-point** while dormant — if the payout batch is ever activated, `TotalRentCollected` should source collected cash from `payment_allocations` / the owner ledger, and the broken property count must be fixed. |
| **R9** | `owner_handler` inline query (owner_handler.go ~1069) | **Not a money read** | The `rent_payments` reference is a **document-linkage** subquery — it maps documents whose `related_entity = 'payment:<rp.id>'` to an owner's leases. It reads no rent figure. Re-point deferred until invoice-mode settlement documents are keyed by invoice/allocation id (a documents-module concern, not an owner-figure one). |
| **R11** | `LedgerRepository.SumOwnerRentalIncomeByPeriod` | **Removed (dead)** | Had no production caller — only its interface declaration, impl, and three test mocks (its interface doc even described a ledger-based body that had drifted from the actual `rent_payments` impl). **Removed in slice 8** across `account_repositories.go`, `ledger_repository.go`, and the three mocks. |

## 3. This slice — `GetOwnerAnalytics` (R7a)

### The bug

Both live reads in `GetOwnerAnalytics` funnel through `rental.rent_payments`:

- **Collection rate** = `paid / (paid + pending)` counting `rent_payments` rows by status for the current month.
- **Actual-revenue trend** = per month, Σ `monthly_rent` for leases with a `paid` `rent_payments` row that month (falling back to a projected figure when zero).

Invoice-mode leases carry **no** `rent_payments` rows, so once generation is enabled they vanish from both figures — the collection rate would silently exclude them and the trend would fall to the projected fallback.

### The fix

Per-lease `billing_mode` split, mirroring slices 3–6:

- **Schedule-mode leases** keep the existing `rent_payments` reads, now gated with `l.billing_mode IS DISTINCT FROM 'invoice'` (null-safe; default is `'schedule'`).
- **Invoice-mode leases** are folded back in from the invoice ledger via two helpers:
  - `invoiceModeCollectionCounts` — an owner's invoice-mode invoices for the month, split paid (`outstanding <= 0`) vs pending (`outstanding > 0`), keyed by `lease_id` **or** `contract_id`.
  - `invoiceModeRevenueForMonth` — Σ `monthly_rent` for invoice-mode leases that had a settlement allocation applied in the month (clearance-date), mirroring the schedule-mode "monthly_rent when paid" proxy.

Both helpers **degrade to zero on error** — a dashboard analytic must not fail the whole page.

### Module boundary

These are raw-SQL **reporting** reads. Crossing from the owner repository into `financial.invoices` / `financial.payment_allocations` in SQL does **not** create a Go import edge, so the owner module stays free of a financial package dependency — the same boundary the aggregator port preserves at the Go level, and the same cross-schema reporting-read pattern already blessed on `LedgerRepository.SumOwnerRentalIncomeByPeriod`. A Go-level port would be disproportionate for a dashboard query issued in a per-month loop.

### Safety

`billing_mode` is the gate, not the feature flag directly: with `invoice_generation_enabled` OFF everywhere every lease is `schedule`, so the invoice branch matches zero rows and the analytics output is byte-identical to today. The change only becomes visible once a lease is genuinely invoice-mode.

## 4. Owner-cluster status after slice 8

The owner cluster holds **no live money-read re-point work** remaining:

| Surface | State |
|---|---|
| R7a analytics | ✅ Re-pointed (slice 7) |
| R6 owner statement | ✅ Re-pointed (slice 6, doc 13) |
| R7b annual recovery | Superseded by the aggregator |
| R11 income sum | ✅ Removed (dead) |
| R8 payout batch | Dormant — no action while unreachable |
| R9 document join | Not a money read |
| R7c annual arrears | **Deferred — gated on IF-11** prior-year invoice history |

### Genuinely-remaining follow-ups

1. **R7c** — annual-statement arrears / arrears-recovery re-point, once IF-11 backfill provides prior-year invoice history.
2. **R7b** — split the disbursement-side annual query into its own repo method so the discarded recovery-side `rent_payments` reads can be dropped.
3. **R8** — if the owner payout batch is ever activated: fix the broken `TotalProperties` query and source `TotalRentCollected` from `payment_allocations` / the owner ledger. (Currently dormant — not IF-7 work until then.)

The owner half of IF-7 is otherwise complete; the census read count for the owner module is down to the dormant/deferred surfaces above.
