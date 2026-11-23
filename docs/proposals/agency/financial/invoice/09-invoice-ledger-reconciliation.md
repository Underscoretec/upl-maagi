# IF-1 — Invoice ↔ Ledger Reconciliation Check (dual-run gate)

**Status:** **Renter AR slice implemented** (read-only harness, both the reconciliation service and its endpoint are live). Owner rent-payable and agency rent-commission reconciliation (the other two rows of the "What to reconcile" table below) are a **documented follow-up, not yet built** — see "Renter-slice implementation notes" below.
**Gates:** all invoice-first cutover work (`05-invoice-first-target-model.md` §9; `BACKLOG.md` §A IF-1..IF-10)
**Scope:** read-only; no behavior change

## Revision History

| Date | Change |
|------|--------|
| 2026-08-08 | Initial plan. Spun out from the invoice-first close-out (BACKLOG IF-1). |
| 2026-08-08 | Renter AR slice implemented and status updated. Added "Renter-slice implementation notes" documenting what shipped, the deliberate owner/agency follow-up, and the design decisions made beyond the original plan text (draft/cancelled invoice exclusion, credit reported but not netted into delta, currency-mismatch forcing `mismatch`). |

## Why

During Phase-1 dual-run the obligation/settlement is written on two sides that are **computed independently from the same events**:
- **Accounting (authoritative):** `*_accounts.balance`, maintained by `LedgerProjector` from the schedule-driven 4-leg (`ledger_projector.go`).
- **Invoice-first (shadow):** `financial.invoices` outstanding = `total − SUM(payment_allocations)`, plus `renter_credit_entries`.

Nothing checks these agree. We cannot safely stop the schedule feeder (IF-9 cutover) or re-point reads (IF-7) until we've *proven* the invoice-fed balance reproduces the accounting balance. This check is that proof.

## What to reconcile

Per tenant, per lease, per period (and a tenant-level rollup). **Scope: the invoice-derived (rent-billing) slice ONLY** — not the whole account balance. `agency_accounts` and `owner_accounts` are general ledgers with many non-rent feeders (expenses, vendor AP, sales commission, owner advances, refunds); reconciling the *whole* balance would never converge. See [`10-target-accounting-model.md`](./10-target-accounting-model.md).

| Accounting side (invoice-derived slice) | Invoice-first side | Must agree |
|---|---|---|
| renter AR (`renter_accounts`, rent categories) | Σ invoice outstanding − renter credit balance | renter net position |
| owner rent-payable (`owner_accounts`, rent-income + payout categories) | Σ owner-payable derived from settled invoices | owner receivable |
| agency rent-commission (`agency_accounts`, `category='rent_collection'` only) | Σ commission derived from settled invoices | agency commission |

All three accounts share the one rent feeder, so the check covers all three — but each **scoped to its rent-billing categories**. Non-rent categories (`expense_payment`, `vendor_payment`, `sales_commission`, `owner_advance_*`, `renter_refund`, …) are GL-native and explicitly **out of scope**.

## Approach

- A **read-only reconciliation service** (`ReconcileInvoiceVsLedger`) that, for a tenant, walks leases and compares the two computations, emitting a diff report: `{lease_id, period, account_type, ledger_balance, invoice_balance, delta}`.
- Surface it as (a) an admin/report endpoint (fits the reporting rollup job pattern — `AgencyRollupHandler`) and (b) a CI/ops script for the KCRA tenant.
- Tolerance: exact for XOF (exponent 0); document any rounding rule per currency (use `NewMoney`, never ×100).
- Must be safe on the shadow gaps: today most invoices only exist for imported rows with an `invoice_legacy_id`; the report should classify `no_invoice` vs `mismatch` vs `match` so we can see coverage grow as IF-4/IF-6 land.

## Success criteria (the gate)

- On a fully invoice-fed tenant (after IF-4 charge-leg-on-issue + IF-6 flag-on), **delta = 0** for all three account types across all leases.
- Any non-zero delta is explained (classified) — no silent drift.
- Runs in CI against KCRA and is green before IF-9 cutover proceeds.

## Where it plugs in

- Compare source: `LedgerService`/`renter|owner|agency_account` repos vs `payment_allocation_repository.go` + `invoice` outstanding + `RenterCreditRepository`.
- Reuses the reporting job substrate (`internal/modules/reporting/api/handlers/agency_rollup_handler.go`) for the async report.
- Read-only — no writes, honors RLS via the standard helpers.

## Explicitly out of scope

Fixing drift (that's IF-4's job), re-pointing reads (IF-7), or changing the feeder (IF-9). This ticket only *measures* and *gates*.

## Renter-slice implementation notes (2026-08-08)

What shipped is the **renter AR row only** of the "What to reconcile" table above — the cleanest of the three per `10-target-accounting-model.md` ("renter_accounts — essentially all rent-billing"). Owner rent-payable and agency rent-commission reconciliation are **not built**; they need scoping to specific ledger categories (`rent_collection` + payout for owner; `rent_collection`-commission only for agency, per `10-target-accounting-model.md`'s per-account slice table) rather than a straight balance-vs-invoice comparison, and are left as a follow-up ticket.

- **Service:** `InvoiceLedgerReconciliationService` — `internal/modules/financial/application/services/invoice_ledger_reconciliation_service.go`. `Reconcile(ctx, tenantID, filter)` returns `{Rows, Summary}`; `filter.LeaseID` scopes to one lease, otherwise it sweeps every renter account for the tenant (paginated).
- **Read-only guarantee:** the service depends only on four narrow reader ports (`ReconciliationRenterAccountReader`, `ReconciliationInvoiceReader`, `ReconciliationAllocationReader`, `ReconciliationCreditReader`) — none expose a write method, so the service has no way to mutate `renter_accounts`, `invoices`, `payment_allocations`, or `renter_credit_entries`. Verified by an integration test that runs `Reconcile` twice and diffs row counts + the renter account's own balance before/after.
- **Invoice listing:** `InvoiceRepository` had no lease-scoped read. Added `GetByLease(ctx, leaseID, tenantID) ([]*Invoice, error)` as a narrow helper on the concrete `*repositories.InvoiceRepository` (infra layer) — deliberately **not** added to the `domain.InvoiceRepository` interface, so it doesn't ripple through the four existing hand-written mocks of that interface. The reconciliation service depends on it via the narrow `ReconciliationInvoiceReader` port instead (structural typing).
- **Design decisions made beyond the plan text above** (needed to make "match/mismatch/no_invoice" precise):
  - `invoiceOutstanding` excludes **draft** invoices (not yet issued, so G4's charge leg was never posted) and **cancelled** invoices (voided, no receivable) — otherwise they'd manufacture a phantom delta.
  - The renter credit balance is reported in its own column but is **not** subtracted from `Delta` — `Delta = LedgerBalance.Amount − InvoiceOutstanding.Amount`, exactly.
  - A currency mismatch between the ledger balance and invoice outstanding forces `Status = mismatch` even if the raw minor-unit delta happens to be zero.
  - `Summary.TotalAbsDelta` sums `|Delta|` across **all** rows (including `no_invoice` ones) — it's a magnitude-of-drift indicator, not scoped to mismatches only.
- **Endpoint:** `GET /api/v1/financial/reconciliation/invoice-ledger?lease_id=<uuid>` (`financial:read`), wired in `financial_routes.go` (`SetupInvoiceLedgerReconciliationRoutes`) and `cmd/api/bootstrap/modules/financial.go`. Chosen over a standalone script because the codebase already has an established "additive route function called from `FinancialModule.RegisterRoutes`" pattern (`SetupFinancialDashboardRoutes`, `SetupPhase11Routes`) that composes cleanly with existing tenant/auth/RLS middleware — a script would have had to reimplement tenant-context resolution from scratch.
- **Tests:** unit tests against fakes (`invoice_ledger_reconciliation_service_test.go`) plus real-Postgres integration tests via the existing `TestMain`-shared testcontainer (`internal/modules/financial/integration_tests/invoice_ledger_reconciliation_integration_test.go`) — fully paid / partially paid → match, no invoices → no_invoice, deliberate divergence → mismatch with exact delta, overpayment/credit reported without affecting delta, mixed-set summary counts, and the read-only-no-writes assertion.

## Live KCRA run (2026-08-08, full-tenant sweep)

First authoritative run via the harness (`GET /financial/reconciliation/invoice-ledger?summary_only=true`) over all **636** KCRA renter ledgers:

| status | leases |
|---|---|
| match (delta 0) | 119 |
| mismatch | 149 |
| no_invoice | 368 |
| total abs delta | 98,506,181 XOF |

**Interpretation:** ~58% of leases have no rental invoice and ~23% mismatch — the legacy inline (per-appel) invoices do **not** reproduce the per-period schedule ledger. This is a coverage/shape gap in the legacy data, **not** a defect in the G4 ledger legs. Real parity requires **go-forward invoices** (flag-on, fresh lease → delta-0 by construction) or the **IF-10 legacy backfill** (one invoice per period). KCRA validates *coverage*, not *parity*.

Params: default = full-tenant sweep (summary covers every lease); `?lease_id=` scopes one lease; `?summary_only=true` returns counts without the per-lease rows.
