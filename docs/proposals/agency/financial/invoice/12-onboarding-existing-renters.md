# Onboarding Existing (Inherited) Renters into Invoice-First — No First Invoice

**Status:** Shipped (P1–P4). Addresses a gap surfaced during IF-5a: an agency joining MAAGI (or an agency going invoice-first) inherits **existing mid-lease renters** whose deposit + prepaid rent were already collected under their previous system. There is no First Invoice to issue for them — but their **recurring rent must still bill going forward** under invoice-first.
**Relates to:** [`05-invoice-first-target-model.md`](./05-invoice-first-target-model.md), [`07-go-forward-generation.md`](./07-go-forward-generation.md), [`02-if5a-rolling-generator-progress`](../../../implementation/agency/financial/invoice/02-if5a-rolling-generator-progress.md); `BACKLOG.md §A` IF-9 (billing_mode), IF-11 (backfill), IF-13 (account-on-activation).

## Revision History

| Date | Change |
|------|--------|
| 2026-08-17 | Initial proposal. Confirms the rolling generator does not require a First Invoice; identifies the 3 real coupling points (account-creation, activation-only entry, period anchoring) and proposes the inherited-renter onboarding path (invoice-mode + billing anchor + account ensure + optional opening balance, no First Invoice). |
| 2026-08-18 | Shipped P1–P4: billing anchor (P2), account-ensure decoupled + flips an existing account to invoice (P1), `convert_to_invoice_billing` action (P3), and the opening-balance seeder (P4 — `billing_role=opening_balance`, optional `opening_balance` on convert). All live-verified delta-0 on the populated dev DB. Owner-side treatment of carried-forward arrears deferred to IF-4-rem / policy. |

---

## 1. The scenario

Two flavours of "existing renter", both needing recurring billing **without** a First Invoice:

1. **New agency onboarding.** An agency joins MAAGI and imports its current renter book. Those leases are mid-term; deposit + prepaid were collected months/years ago. MAAGI should bill **only the rent going forward**, from the onboarding month.
2. **Existing MAAGI leases going invoice-first.** Leases currently on the legacy `schedule` feeder that we flip to `invoice` mode (this is IF-11 backfill; the mechanics below are shared).

In both cases: **no deposit, no prepaid, no First Invoice** — the obligation MAAGI owns is the *next unbilled rent period onward*.

## 2. What already works — the generator does NOT require a First Invoice

The IF-5a rolling generator (`RecurringSweeper` → `RecurringInvoiceGenerator`) issues `billing_role=recurring` invoices purely from the lease's **billing plan** (`EffectiveSchedule.DuePeriodsToIssue`) and the set of already-issued periods. It never reads or requires a First Invoice. So the *generation* side is already decoupled — a lease with zero First Invoice still gets recurring invoices, provided the three coupling points in §3 are handled.

## 3. The three real coupling points (why it doesn't "just work" today)

| # | Coupling | Effect on an inherited renter |
|---|---|---|
| **C1** | `renter_account` creation is done **only inside `FirstInvoiceOnActivation`** (IF-13), and only when the first-invoice composition resolves `ok=true` (something billable). | Deposit/prepaid already paid → `ok=false` → **no account created** → the recurring charge (G4) silently no-ops (`InvoiceLedgerPoster.resolveRenterAccount` returns nil) → reconciliation can't see the lease. |
| **C2** | The go-forward path is triggered **only by `rental.lease.activated`**. | An imported, already-active lease emits no activation event → the go-forward wiring never runs for it. |
| **C3** | `DuePeriodsToIssue` anchors at the lease's **first canonical period** (`FirstCanonicalMonth(leaseStart, prepaid)`). | A lease that started long ago → the sweep would generate a **backlog of historical periods already paid** under the old system. |

## 4. Proposal

### P1 — Decouple `renter_account` creation from the First Invoice
Ensure the account for **every `invoice`-mode lease** at onboarding, regardless of whether a First Invoice is billable. Extract the `ensureRenterAccount` step from `FirstInvoiceOnActivation` into a small idempotent `RenterAccountEnsurer.EnsureForLease(lease)` used by:
- the activation path (unchanged behaviour for new leases), and
- the **inherited-renter onboarding path** (P3), which ensures the account but issues **no** First Invoice.

The account is created with an **opening balance of 0** (or the carried-over arrears — see P4), so reconciliation starts clean.

### P2 — A per-lease billing anchor (`billing_anchor_period`)
Add an explicit anchor: the first period MAAGI is responsible for billing. `DuePeriodsToIssue` starts at `max(firstCanonicalPeriod, billingAnchorPeriod)` so no pre-onboarding period is ever generated.
- **Source:** a new nullable `rental.leases.billing_anchor_date` (or reuse the existing `ImportGrandfatheredAt` as the default anchor — it already marks "entered MAAGI outside the native flow"). Explicit field is clearer; grandfather timestamp is a zero-migration fallback.
- **Semantics:** anchor = the first period whose rent MAAGI collects. Everything before it is the old system's / an opening balance (P4).
- **New leases:** anchor is unset → behaves exactly as today (first canonical period).

### P3 — The onboarding entry point (replaces C2 for inherited leases)
Inherited leases don't fire `lease.activated`, so add an explicit onboarding step that:
1. sets `billing_mode = invoice` (IF-9),
2. sets `billing_anchor_period` (P2),
3. ensures the `renter_account` (P1),
4. optionally seeds an opening-balance invoice (P4),
5. issues **no** First Invoice.

Two triggers, same routine:
- **Import:** the lease/onboarding import processor calls it when the tenant is invoice-first (today imports default to `schedule`; this is the invoice-first import variant, and the IF-11 backfill uses the same routine for existing MAAGI leases).
- **Manual/API:** a `PATCH /rental/leases/:id` `action=convert_to_invoice_billing` for one-off conversions.

The rolling sweeper then picks the lease up on its next run and bills from the anchor forward — no code change to the sweeper.

### P4 — Opening balance for carried-over arrears (optional)
If the agency carries real outstanding arrears for an inherited renter, seed a single **carried-forward invoice** (per `05` §3 "opening balance") at onboarding, so the ledger + invoice sides both reflect it and reconciliation stays delta-0. If there are no arrears, skip it (account opens at 0).

### P5 — First Invoice stays opt-in, never required
`FirstInvoiceOnActivation` already returns cleanly on `ok=false`; with P1 the account no longer depends on it. So the First Invoice is issued **only** for genuinely new leases where deposit/prepaid is collected at MAAGI. Inherited leases never get one. This is the "First Invoice is not gating" guarantee.

## 5. Reconciliation

For an inherited lease: account opens at 0 (or opening balance) → each recurring invoice posts its charge (G4) and its outstanding, equal on both sides → **delta-0** by construction, identical to the clean go-forward proof (`02-if5a-rolling-generator-progress` — first + recurring both reconciled delta-0). No First Invoice means no deposit/prepaid legs, which is correct (they were never MAAGI money).

## 6. Code touch-points (for implementation)

- `first_invoice_on_activation.go` — extract `EnsureForLease` (P1).
- `rental/domain/lease.go` + migration — `billing_anchor_date` (P2).
- `rental/domain/recurring_schedule.go` — `DuePeriodsToIssue` honours the anchor (P2).
- `cmd/api/bootstrap/modules/recurring_invoice_wiring.go` — planner passes the anchor.
- import processors (`lease_onboarding_import_processor.go`, `legacy_combo_import_processor.go`) + a lease `convert_to_invoice_billing` action — the onboarding routine (P3).
- `financial` opening-balance invoice helper (P4).

## 7. Open questions

- **Anchor granularity:** period (month/quarter) vs exact date. Period aligns with the canonical-anchor math; a date needs rounding to the enclosing period.
- **Reuse `ImportGrandfatheredAt` or add `billing_anchor_date`?** Grandfather = zero migration but conflates "skipped activation gates" with "billing start"; explicit field is cleaner. Recommend the explicit field, defaulting to the grandfather timestamp when unset.
- **Opening-balance policy** (P4): always seed vs only when arrears provided in the import; who supplies the arrears figure.
- **Relationship to IF-11:** this onboarding routine IS the IF-11 backfill mechanism for existing MAAGI leases; confirm one shared implementation rather than two.
