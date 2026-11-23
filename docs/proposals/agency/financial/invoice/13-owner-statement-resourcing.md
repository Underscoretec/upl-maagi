# Owner-statement re-sourcing — from `rent_payments` to invoices + ledger

**Status:** Design proposal. Resolves the largest open Phase-2 decision (worklist "Open design decisions" #2 / IF-7 owner cluster): how owner statements derive their rent figures once `rent_payments` is retired. Unblocks the owner half of IF-7 (readers R6–R9, R11 in [`03-if3-rent-payments-reader-census.md`](../../../implementation/agency/financial/invoice/03-if3-rent-payments-reader-census.md)).
**Relates to:** `10-target-accounting-model.md` (owner_accounts = invoice-driven rent income), `11-owner-agency-ledger-legs-decision.md` (cash-basis legs, Option A), IF-4-rem + IF-1b (owner/agency legs now post + reconcile delta-0), `09-invoice-ledger-reconciliation.md`.

## Revision History

| Date | Change |
|------|--------|
| 2026-08-19 | Initial proposal. Maps the owner-statement snapshot contract onto invoices + allocations + the owner/agency ledger; defines the dual-run fallback, attribution-mode handling, and edge cases. |
| 2026-08-21 | Implemented the aggregator re-source (IF-7 owner cluster, R6). `ownerStatementAggregatorImpl.aggregateProperty` routes invoice-mode leases through `OwnerStatementInvoiceReader` (financial `OwnerStatementFiguresForLease`): arrears/rent-due/unpaid from `invoices`, recovered from `payment_allocations` (clearance-date). `billing_mode` gates the route; schedule-mode leases keep `rent_payments`; reader errors fall back. Wired via bootstrap adapter (no financial import into owner). |

## 1. The problem

The owner statement aggregator (`owner_statement_aggregator.go`) reads `rental.rent_payments` directly to build, per property per billing period, a `TenantSnapshot`:

| Field | Meaning today (from `rent_payments`) |
|-------|--------------------------------------|
| `RentDue` | Σ `amount_due` for in-period rows (rent **billed** in the period) |
| `AmountRecovered` | Σ `amount_paid` for in-period cleared rows (rent **collected**) |
| `Arrears` | Σ remaining balance for **pre-period** unpaid rows |
| `UnpaidAmount` | in-period remaining balance |
| `AgencyCommission` | `AmountRecovered × commissionRate / 100` |

Expenses already come from the financial ledger (`FinancialExpenseRow`), not `rent_payments` — only the **rent** figures need re-sourcing. An `AttributionMode` (clearance vs recorded date) chooses which date anchors a payment to a period.

## 2. The insight

Every figure above is now derivable from data the invoice-first path already maintains:

- **Billing (accrual)** lives in `invoices` — a recurring/first invoice's **rent lines** (`rentCommissionablePortion`, the same helper IF-4-rem/IF-1b use) are the billed rent for its period.
- **Collection (cash)** lives in `payment_allocations` — an allocation's rent portion is rent collected, anchored by `applied_at`.
- **Owner net + commission** are already posted **cash-basis to the owner/agency ledger** by IF-4-rem, and **reconciled delta-0** by IF-1b. So the statement's collected-net-of-commission and commission figures can read the ledger's rent-collection slice directly — the authoritative, already-reconciled source.

So there are two coherent sourcing options; we pick a hybrid that matches each field's nature.

## 3. The mapping (decision)

Per property, per period `[start, end]`, over the owner's leases:

| Snapshot field | Re-sourced from | Derivation |
|----------------|-----------------|------------|
| `RentDue` | **invoices** | Σ rent portion of invoices whose `period_start ∈ [start,end]` (recurring + first; `billing_role != opening_balance`) |
| `AmountRecovered` | **allocations** | Σ rent portion of allocations whose attribution date ∈ [start,end], per invoice's rent fraction |
| `Arrears` | **invoices + allocations** | Σ (rent billed − rent collected) for invoices with `period_start < start` still outstanding |
| `UnpaidAmount` | derived | `RentDue − AmountRecovered` (in-period) |
| `AgencyCommission` | **agency ledger** (authoritative) | Σ `agency_commission` entries (source_type) for the period + property; falls back to `AmountRecovered × rate` if the ledger slice is absent (legacy leases) |
| Owner net credit (payout base) | **owner ledger** | Σ `owner_rent_collection` entries for the period + property — the disbursable balance, already reconciled (IF-1b) |

**Why hybrid, not pure-ledger:** the ledger is cash-basis, so it has `AmountRecovered`/commission/owner-net but **not** `RentDue`/`Arrears` (accrual, uncollected). Those must come from invoices. Conversely, reading collected-net + commission from the ledger (vs recomputing from allocations) reuses the **already-reconciled** numbers — no second commission computation that could drift from the poster. This keeps the statement consistent with the ledger the owner is actually paid from.

**Attribution mode** maps directly: `AttributionModeClearance` → `allocation.applied_at` / ledger `occurred_at`; the recorded-date mode → the payment's recorded timestamp. Both already exist on allocations/ledger entries.

## 4. Dual-run + fallback (safety)

Re-pointing must not break legacy (schedule-fed) leases that have no invoices yet.

- **Per-lease routing** (mirrors IF-9's `billing_mode` exclusivity): for an **invoice-mode** lease, the statement reads invoices+ledger; for a **schedule-mode** lease, it keeps reading `rent_payments`. A property with a mix aggregates both and sums — no double count, because each lease is in exactly one mode.
- The aggregator gains an `invoice-native` code path selected by the lease's `billing_mode`, behind the same `invoice_generation_enabled` posture (the ledger slice only exists when the flag was on when the rent was collected).
- **Reconciliation gate:** IF-1b already proves owner/agency delta-0 per invoice-mode lease. The statement re-sourcing ships only for leases that reconcile — a mismatched lease falls back to the legacy read and is flagged, never silently mis-stated.

## 5. Edge cases

- **Partial payments:** allocations already model partial settlement; `AmountRecovered` sums allocation rent portions, `UnpaidAmount` is the residual. No special-casing.
- **Deposits / fees on a mixed (first) invoice:** excluded from every rent figure via `rentCommissionablePortion` (deposit = held liability, fee = agency revenue) — consistent with IF-4-rem, so the statement never shows a deposit as owner rent income.
- **Opening-balance (inherited arrears):** excluded (owner-side deferred, per IF-4-rem/P4). Carried-forward arrears are a renter-AR concern, not owner rent income, until a policy decision says otherwise.
- **Refunds / adjustments:** owner-ledger adjustments already flow through the ledger slice; reading the ledger for owner-net picks them up for free.
- **Pending-clearance (Q2):** an allocation recorded but not cleared maps to the existing pending-clearance bucket via its clearance flag/date — same as today.

## 6. Implementation shape (for IF-7)

1. Add an **invoice-native aggregator path**: a reader over `invoices` + `payment_allocations` + the owner/agency ledger rent slice (reusing `SumBySource` / a period+property variant) producing the same `TenantSnapshot`/`PropertySnapshot` fields.
2. Route per lease by `billing_mode`; sum invoice-native + legacy per property.
3. Gate on the per-lease reconciliation status (IF-1b) — fall back + flag on mismatch.
4. Re-point R6–R9, R11 onto this path; keep R1–R5/R10 (renter + rental invoice assembler + reporting) on their own IF-7 slices.
5. After cutover (IF-10) + backfill (IF-11) every lease is invoice-mode and the legacy path is removed.

## 7. Open sub-questions (defaults proposed)

1. **Read the owner-net from the ledger, or recompute from allocations?** Default: **ledger** (authoritative, reconciled). Recompute only as the fallback for pre-flag collections.
2. **Historical statements (pre-flag periods):** Default: keep serving them from `rent_payments` (they predate invoice data) — re-sourcing applies to periods where invoice-mode collection occurred. Backfill (IF-11) can extend coverage later.
3. **Commission-rate source:** reuse `OwnerAccount.CommissionRate` / the ledger's recorded commission (same as the poster) — never re-derive from `StatementConfig.DefaultCommissionRate` when a per-owner rate exists.
