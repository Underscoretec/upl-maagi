# Unapplied-payments KPI surfacing + legacy Dashboard retirement

## Revision History

| Date       | Author | Change |
|------------|--------|--------|
| 2026-10-06 | sdeby  | Initial proposal — where to surface the unapplied-payments reconciliation KPI; plan to retire the legacy `/dashboard` in favour of Home → Overview |

## Context

Reconciling the KCRA invoice-first re-import surfaced a material, previously-invisible gap:

- **Payments recorded = 369.1M** XOF, but **only 187.7M actually applied to invoices** (`financial.payment_allocations`), which matches the ledger (owner_rent 175.6M + commission 11.3M = 186.9M) and the invoice `paid_amount` (187.7M) — three views agree.
- → **~182M of payments are unapplied** (received but not settled against any invoice). ~half the receipts.

This is money the agency has collected but not reconciled to a receivable. It usually means one of: the target invoice was never created (597 of 2,207 raw invoices didn't resolve to a lease on import), an over-payment landed as renter credit, or a payment-to-invoice matching gap. **Today nothing in the UI shows it**, so no one takes corrective action — and a "Total Rent Collected" KPI that naively sums the raw payments table reads ~2× the truth (the likely cause of the overstated pre-import figures).

The data already exists: unapplied receipts are modelled as **`financial.renter_credit_entries`** (overpayments recorded via `RenterCreditPort`), and `invoice_ledger_reconciliation_service.go` already computes applied-vs-credit figures. So this is a surfacing problem, not a new-computation problem.

## Part 1 — Surface "Unapplied Payments" as a reconciliation KPI

**The metric.** *Unapplied Payments* = receipts not yet applied to an invoice =
`Σ payments − Σ payment_allocations` for the tenant, which equals the outstanding
`renter_credit_entries` balance. Report it as an **amount + a count of affected
renters**, and (derived) an **application rate** = applied / received.

### 1a. Home → Overview (canonical, at-a-glance)

Overview (`frontend/maagi-ui/src/features/home/views/OverviewView.vue`) is the new
command centre and the right place for the headline number. Add it to the backend
Overview KPI contract — the mechanism is already generic:

- Add `UnappliedPayments domain.Money` (+ `UnappliedPaymentsRenterCount int`) to
  `OverviewKPIs` (`reporting/.../agency_overview_service.go:63`).
- Add one line to `trackedOverviewMetrics()` (`:272`) — e.g.
  `"unapplied_payments": kpis.UnappliedPayments.Amount` — and it gets the daily
  **snapshot + trend arrow** for free (storage is generic JSONB; see
  [[project_overview_kpi_snapshot_trends]]). A rising arrow is itself the alert.
- Feed it from a reader over the reconciliation service / `renter_credit_entries`
  (read-only, tenant-scoped).
- **Placement:** a cell in the existing **Revenue Pulse** card (next to MTD Income /
  Net Balance), or a small **"Reconciliation"** tile. Style it as a warning when
  `> 0` (semantic colour, not the accent). Must be **realtime** via the existing
  Overview SSE/WS path ([[feedback_home_ui_realtime]]) so corrective action reflects
  immediately.

### 1b. Finance → Account Ledger → Renter Ledgers (actionable)

Overview shows *that* there's a gap; the Account Ledger is where it gets **fixed**.
On `localhost:5173/financial/accounts` (Renter Ledgers tab):

- Add a tenant-level summary card alongside the existing "In Arrears / Outstanding":
  **"Unapplied Credit — 182M across N renters."**
- Add a per-renter **Unapplied Credit** column, and a row action to **allocate**
  (apply the credit to an open invoice) or **refund**. This closes the loop:
  surface → drill in → act.

### 1c. (Optional) Payment Center — a "needs allocation" worklist

A filtered queue of payments with unapplied balances, for bulk reconciliation.
Defer unless 1a/1b prove insufficient.

> **Why both 1a and 1b:** a single Overview number is not actionable on its own —
> the agent needs the per-renter breakdown to resolve it. Overview = awareness +
> trend; Account Ledger = the corrective workflow.

## Part 2 — Retire the legacy `/dashboard`

The legacy agency Dashboard (`/dashboard` →
`frontend/maagi-ui/src/features/dashboard/views/DashboardView.vue`, registered at
`router/index.ts:366`) is **superseded by Home → Overview**, which already carries
the same Portfolio / Leasing / Revenue-Pulse / Engagements / Maintenance tiles in a
realtime, role-aware command-centre layout. Running both splits attention and risks
divergent numbers (exactly the kind of inconsistency this reconciliation exposed).

**Retirement plan (staged, reversible):**
1. **Redirect** `/dashboard` → the Overview route (keep the path working for
   bookmarks/deep links); drop the Dashboard entry from the primary navigation.
2. **Soak** one release — confirm no profile relies on a Dashboard-only panel that
   Overview lacks (audit the 7 UI profiles; port any gap into Overview first).
3. **Delete** `DashboardView.vue` + dashboard-only components
   (`components/dashboard/*` that have no other consumer) and the route; add a
   note so nothing re-adds it.

**Sequencing:** do Part 1 first (Overview becomes the single, *correct* financial-
health surface), then Part 2 (retire the old view). Gating the retirement on the
reconciliation KPI landing ensures Overview is strictly a superset before the
Dashboard goes away.

## Out of scope / follow-ups
- Fixing the **root cause** of the 182M (the 597 unresolved invoices on import + the
  payment-to-invoice matching gap) — tracked separately; this proposal only makes
  the gap *visible* and *actionable*.
- Confirming the existing "Total Rent Collected" KPI reads the **allocated/settled**
  figure, not the raw payments sum.
