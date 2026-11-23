# Outstanding-read audit + reporting renter-balances re-sourcing (IF-7)

**Status:** Design proposal. Scopes the next IF-7 read-repointing slice. Written before implementation (per request) because a code audit changed the target: the naive "agency stats" candidate is dead code, and the real remaining `rent_payments` outstanding read is the **reporting renter-balances report** (census R10).
**Relates to:** [`03-if3-rent-payments-reader-census.md`](../../../implementation/agency/financial/invoice/03-if3-rent-payments-reader-census.md) (R10), IF-7 slices 1–3 (#647/#648/#649), IF-9 (`billing_mode` feeder exclusivity), `13-owner-statement-resourcing.md` (the owner cluster, separate).

## Revision History

| Date | Change |
|------|--------|
| 2026-08-21 | Initial proposal. Audits the tenant/agency outstanding reads; retargets the slice from the (dead) `GetPaymentStatistics` to the reporting renter-balances aggregator; designs the `billing_mode`-routed re-source. |

## 1. Audit — the outstanding-read landscape

The planned slice was "the agency stats `TotalOutstanding`". The audit found that name resolves to three different things, only one of which needs work:

| Read | Source today | State | Action |
|------|--------------|-------|--------|
| `rental … StatisticsRepository.GetPaymentStatistics` (collected / outstanding / rate from `rent_payments`) | `rent_payments` | **Dead** — zero callers in the codebase (grep `GetPaymentStatistics(`) | **None.** Don't re-point dead code; optionally delete later. |
| `financial … RenterAccountService.GetTotalOutstanding` (agency account view, `account_handler.go:537`) | `renter_accounts.balance` | **Already invoice-aware** — the balance is maintained by the invoice-first charge/payment legs (IF-9) for invoice-mode leases | **None.** Already correct. |
| **Reporting "renter balances" report** (`RenterBalancesAggregator`, summary + detail) | `rental.rent_payments` | **Stale for invoice-mode leases** — the arrears report reads `rent_payments`, which the invoice feeder does not write | **Re-point (this slice).** |

So the only real re-point is the reporting renter-balances aggregator — census **R10**.

## 2. Target — the renter-balances report

`internal/modules/reporting/application/services/aggregators/renter_balances_aggregator.go`, two modes:

- **Summary (`aggregateRollup`)** — per `(renter, lease, year)`: `due = Σ amount_due`, `paid = Σ amount_paid`, `outstanding = Σ GREATEST(due − paid, 0)` (Bug #463 per-row clamp), from `rent_payments ⋈ leases`.
- **Detail (`aggregateDetail`)** — paginated per-payment rows.

Consumed by the agency analytics reports API + CSV export. This is the agency's arrears report.

## 3. Design — `billing_mode`-routed sourcing

The reporting module already reads cross-module by design (`rent_payments`, `leases`, `renters`, `financial.*` — see `aggregators/runner.go`), so — unlike the rental/documents slices — **no bootstrap adapter is needed**; the aggregator can read `financial.invoices` + `payment_allocations` directly.

Route **per lease by `billing_mode`** (IF-9's exclusivity — a lease is fed by exactly one side, so there is no double count):

- **Schedule-mode leases** → the existing `rent_payments` query, scoped with `AND l.billing_mode = 'schedule'`.
- **Invoice-mode leases** → a parallel query over `financial.invoices` (+ `payment_allocations`), scoped `AND l.billing_mode = 'invoice'`, grouped the same way:
  - `due` = Σ billed invoice total for the period's year (rent portion; `billing_role` in recurring/first),
  - `paid` = Σ allocations (or `total − outstanding`),
  - `outstanding` = Σ `outstanding_amount` (clamped ≥ 0, matching the report's semantics).
- **Combine** the two sides with a `UNION ALL` inside the aggregator query (each lease appears on exactly one side), so the existing grouping/pagination/CSV path is unchanged downstream.

`period_start` (invoice) supplies the `year` grouping key that `due_date` supplies today. Opening-balance invoices carry a NULL `period_start` (noted on #649) — bucket them under the lease start year or a dedicated "carried-forward" row; **open question** below.

## 4. Safety

- **`billing_mode` is the gate** (not a separate flag): while `invoice_generation_enabled` is OFF, every lease is `schedule`, the invoice side of the `UNION` returns nothing, and the report is byte-identical to today — **zero prod change**. The invoice side only contributes for invoice-mode leases (flag-ON envs).
- **No double count** by construction (per-lease exclusivity + the `billing_mode` scoping on each side).
- **Reconciliation-consistent** — the invoice-side outstanding is the same `outstanding_amount` the IF-1b reconciliation proves delta-0.

## 5. Scope for the slice

1. Summary mode (`aggregateRollup`) first — the headline arrears numbers. Add the invoice-side `UNION` + `billing_mode` scoping on the schedule side.
2. Detail mode (`aggregateDetail`) second — per-row invoice lines (a follow-up commit in the same slice if clean, else its own slice).
3. Integration test on a real schema: a tenant with one schedule-mode and one invoice-mode lease reports each from its correct source, summing without double count.

## 6. Open questions (defaults proposed)

1. **Opening-balance invoices (NULL `period_start`) in the year grouping.** Default: bucket under the lease's start year so carried-forward arrears still surface; revisit with the inherited-renter arrears follow-up.
2. **`due` for invoice-mode = rent only, or full invoice total?** Default: **rent portion** (consistent with the schedule report, which is rent + late fee, not deposits/fees), reusing the rent-line notion from IF-4-rem.
3. **Detail-mode row identity** — invoices have no `payment_id`; use `invoice_id` as the row key in detail mode (schema already tolerant via string ids).
