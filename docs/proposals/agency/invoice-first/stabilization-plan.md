# Invoice-first stabilization plan — prioritized breakdown

## Revision History

| Date | Version | Change |
|------|---------|--------|
| 2026-10-11 | 0.2 | `invoice_generation_enabled` flipped **default ON** (go-live, PR #1185). Added the **Go-live gate: first-sweep ledger reconciliation** section — the first prod sweep backfills every unissued period, and the sweeper posts renter-AR charges async (outbox→JetStream→G4), so a burst under consumer downtime can drop charges (#498). |
| 2026-10-11 | 0.1 | Initial consolidation of outstanding items into P0–P3 with status, dependencies, and a recommended sequence. |

## Purpose
Consolidate the many outstanding items (KCRA import, invoice-first go-forward, ledger
accuracy, config framework) into one prioritized, dependency-ordered plan so we can
stabilize the platform and ship in a controlled sequence. "Status" reflects where each item
is as of 2026-10-11.

## Guiding order
1. **Make the data correct** (nothing downstream is trustworthy until the import data + ledger
   reconcile).
2. **Make generation reliable + configurable** (how/when invoices + statements are produced).
3. **Turn on invoice-first** (flag go-live) once 1–2 hold.
4. **Features + cleanup** on top.

---

## Shipped this session (on branch `verify-779`, NOT pushed)
Context so we don't re-litigate — these are done + locally verified:
- Server-side renter/owner ledger search + clear-search + Clear-filters; removed "Batch Operations".
- **Disbursement ledger legs** posted synchronously on import (trust cash no longer overstated).
- **Renter-AR charges** posted synchronously on invoice import (read-after-write fix: readers + `Update` → `InTenantTx`; inline-created invoices get a charge).
- **Backdated** renter-AR legs to real `occurred_at`; **source linkage** (invoice/allocation) stamped on renter legs.
- **0015-class silent-drop** fixed (54 `invoice_not_found` + the premier batch now settle).
- **Standing credit** surfaced on the renter Account Ledger.
- `CreateTransactionRequest.NetAmount` override.
- Trust identity verified balanced after each fix.

## Designs written, awaiting sign-off → build
- **Async bus durability** — `docs/proposals/architecture/async-ledger-event-delivery-interest-retention.md` (task #498).
- **On-demand renter statement generation** — `docs/proposals/agency/renter-statement-on-demand-generation.md`.
- **Import ↔ sweeper reconciliation + prepaid consumption** — `docs/proposals/agency/schedule-reconciliation-with-import.md` (v0.4; includes the statement-schedule-day resolution).
- **Config inventory by level (L0–L4)** — `docs/proposals/customizations/09-config-inventory-by-level.md` (in progress).

---

## P0 — Data correctness (blocking everything)

| # | Item | Status | Depends on | Notes |
|---|------|--------|-----------|-------|
| P0.1 | **Source data fix — inflated `amount_paid`** (per-payment, not cumulative; some rows are 3–4× real). | Open — **data-side, user-owned** | — | Review file: `~/Downloads/renter_overpayment_credit_review.csv`. Distinguish genuine prepayment (clean multiples of monthly rent — e.g. Amadou Gon 14.4M=12×1.2M) from true data errors. |
| P0.2 | **Re-import** after P0.1. | Open | P0.1 | Validates charges/payments/credit; I re-run the credit extract to confirm the spurious credit collapsed. |
| P0.3 | **Import ↔ sweeper reconciliation + prepaid consumption** (backfill historical cadence schedule, merge w/ appels keeping `legacy_invoice_id`, consume prepaid credit, no future pre-creation). | Designed (v0.4) — **build** | P0.1, P0.2 | Converts genuine prepayment into recognized rent + owner payouts; drains spurious credit/trust-cash. Background job + completion indicator. |

## P1 — Generation reliability + configurability (go-live enablers)

| # | Item | Status | Depends on | Notes |
|---|------|--------|-----------|-------|
| P1.1 | **Generation-timing config** — absolute `statement_schedule_day` (default **25**) + keep relative `lead_time_days`; resolver-backed L0→L3; **surface in Financial settings UI** (closes the existing lead-time UI gap). | Designed — build | — | On the schedule day, generate invoice + renter statement + send, before due. |
| P1.2 | **`DueDay` default → 25** + surfaced/overridable in UI. | Open | — | Currently L0 default = 1; separate from the generation date. |
| P1.3 | **Async bus durability (#498)** OR formal decision to keep sync-in-import as go-forward. | Designed — decide/build | — | Interest-retention drops events while a consumer is down; charges/disbursements already sync. Decide scope. |
| P1.4 | **Invoice-generation flag go-live** (flip committed default ON). | Pending — **after P0** | P0.1–P0.3 | Safe for schedule leases (per-lease `billing_mode`; sweeper skips schedule). Dev already ON. Needs restart. |

## P2 — Features

| # | Item | Status | Depends on | Notes |
|---|------|--------|-----------|-------|
| P2.1 | **On-demand renter statement generation** (whole-period bulk + targeted renter/period). | Designed — build | P0, P1.1 | Keep async issuance; add on-demand. Reuses arrears snapshot. |
| P2.2 | **Credit visibility on the avis / "paid by credit" line** (#494). | Open | P2.1 | Account Ledger already shows standing credit; mirror on the statement. |
| P2.3 | **Owner opening-balance import** generalization (#497). | Open | — | Generic core + party strategy (renter done). |
| P2.4 | **Proration policy** (first recurring period after prepaid; configurable). | Open — design | P0.3 | Separate configurable policy; whole-period fills in v1. |

## P3 — Tech debt / smaller fixes

| # | Item | Status | Notes |
|---|------|--------|-------|
| P3.1 | `calendar.*` bound to no JetStream stream (`nats: no response from stream`). | Open | Bind subject or remove stray publisher. |
| P3.2 | #481 balanceDelta cleanup (unsigned + drop Path-1 Negate hack). | Open | Ledger projector hygiene. |
| P3.3 | Disbursement date parse producing year `0200` on some rows. | Open | Data/parse guard in the disbursement import. |
| P3.4 | Config-framework rollout — generalize `ConfigResolver[T]`, surface unshipped knobs (per the inventory). | Open — program | Larger customizations-framework effort; the inventory is the map. |
| P3.5 | **Re-organize / consolidate configuration** (agency-flagged: config is too complex today). Rationalize the L0–L4 knobs + settings UX into the logical groups, close the UI gaps, exercise L1. | Open — design | Program-level; driven by `09-config-inventory-by-level.md`. Own proposal before building. |

---

## Recommended sequence
1. **P0.1 → P0.2 → P0.3** (data fix → re-import → reconciliation). Nothing else is trustworthy first.
2. **P1.1 + P1.2** (generation-timing + due-day config) — small, unblocks predictable generation.
3. **P1.4** (flip the flag) once P0 holds — invoice-first goes live for invoice-mode leases.
4. **P2.1 → P2.2** (on-demand statements + credit on the avis).
5. **P1.3 / P3.x** (bus durability + cleanup) as capacity allows.
6. **P3.4** (config-framework rollout) as its own program, guided by the inventory.

## Go-live gate — first-sweep ledger reconciliation

**Context.** `invoice_generation_enabled` now defaults ON (PR #1185), so the first prod deploy
activates the rolling sweeper. The sweeper catches up **every unissued period** back to the
invoice-first floor for each invoice-mode lease — a large one-time backfill (observed **1229
invoices on KCRA dev** for a single catch-up; see `scripts/ops/smoke-e2e-invoice-generation.sh`).

**Risk.** Each generated invoice posts its renter-AR charge **asynchronously**: the generator
emits `invoice.created` via the transactional outbox, and the **G4 subscriber** posts the charge
+ renders the PDF (`recurring_invoice_generator.go` — *"renter-AR charge is posted by the
invoice.created subscriber, not here"*). This is durable on publish (outbox + relay), but the
`financial-events` JetStream stream uses **interest retention**, so a burst while the consumer is
down/restarting can drop events (#498) → invoices with **no renter-AR ledger legs**. The import
path avoids this by posting charges **synchronously**; the sweeper does not.

**Gate (operational, per deploy that first enables generation).**
1. After the first sweep drains (and periodically during rollout), run the
   **`InvoiceLedgerReconciliationService`** to detect + repair invoices missing their charge legs.
2. Verify the trust identity holds (cash = owner payables + deposit + renter_credit + agency).
3. Watch the outbox relay + G4 consumer lag during the burst.

**Durable fix (choose one; tracked):**
- Resolve **#498** — move `financial-events` to limits/work-queue retention + `DeliverAll`, so a
  down consumer never loses events (`docs/proposals/architecture/async-ledger-event-delivery-interest-retention.md`).
- OR make the sweeper's charge-posting **synchronous** (mirror the import path's
  `PostChargeForInvoice`), eliminating the async window for generated invoices.

Recommended: ship the durable-delivery fix (#498) before enabling generation for a large
backlog tenant in prod; until then, the reconciliation pass above is the safety net.

## Decisions needed from the agency (to unblock)
- P0.1: confirm the `amount_paid` correction approach (and which renters are prepayment vs error).
- P1.3: async-bus durability vs sync-in-import as the go-forward posture.
- P1.4: timing of the flag flip (immediately after P0, or staged).
- P2.4: proration policy rules.
