# Clear-and-reimport → invoice-first: expected behavior + what IF-10 brings

**Status:** Behavior analysis / operational readiness. Answers: given the plan to **clear all data and re-import** owners → properties → renters → leases, then payments (each tied to an invoice, with a few gaps), what happens today, and what has to change to land an **invoice-first** portfolio. Companion to [`close-out-worklist.md`](./close-out-worklist.md), [`go-forward-readiness.md`](./go-forward-readiness.md), and design doc [`16-payment-convergence.md`](../../../../proposals/agency/financial/invoice/16-payment-convergence.md). IF-10 implementation design is tracked separately in proposal `17`.

## Revision History

| Date | Change |
|------|--------|
| 2026-08-21 | Initial analysis. Code-grounded walkthrough of re-import behavior under flag OFF / flag ON / IF-10, and the path to an invoice-first re-import. |
| 2026-08-21 | Added §7 (periods & coverage without a schedule) and §8 (gap handling on re-import — decision: record + flag). Renumbered the bottom line to §9. |
| 2026-08-21 | Gap B (arrears): confirmed the legacy-invoice import pass is **already shipped** (standalone Invoices import); documented the re-import sequence + file-shape note; locked the arrears guarantee with an assertion (imported unpaid invoice → outstanding = total). |
| 2026-08-25 | Imported invoices now **post the renter-AR charge leg** on the flag-ON invoice-first path (§3 table row + Gap B): `LegacyInvoiceImportService` emits `invoice.created` in-tx (`BuildImportedInvoiceCreatedEvent`, `AutoGeneratePDF=false`) → `InvoiceLedgerPostingHandler.PostCharge`, double-gated on the flag **and** `billing_mode=invoice`. Noted the dedicated invoice-native `renter_payments_invoice` importer (no `rent_payments` shadow) as the invoice-first payment path (§5, §7). |

## 1. The one fact that decides everything

`billing_mode` is stamped **per lease, at creation time, from the global `invoice_generation_enabled` flag** — `lease_service.go:715` (`GetGlobalFlags().IsInvoiceGenerationEnabled()` → `BillingModeInvoice`, else `BillingModeSchedule`). All three import processors create leases through `LeaseService.CreateLease`:

- `lease_import_processor.go:699`
- `lease_onboarding_import_processor.go:517`
- `legacy_combo_import_processor.go` (interface `CreateLease` at line 67; `createLease` at 3315)

So the flag's state **at the moment leases are imported** fixes whether the re-imported portfolio is invoice-native or legacy-schedule. It is **not retroactive** — flipping the flag after import does not change existing leases' `billing_mode`.

`billing_mode` is the durable per-lease gate for all three feeders (IF-9). It is denormalized onto `financial.renter_accounts` (`renter_account.go`).

## 2. Re-import behavior **today** (flag OFF — current default)

| Step | Behavior |
|---|---|
| Import owners / properties / renters / leases | Leases stamped `billing_mode = schedule` |
| Lease creation | Writes `rental.rent_payments` schedule rows (`write_rent_payments = true`) |
| Payment import (row carries an `invoice_*` block) | Posts the legacy **4-leg** (authoritative) via `PaymentReceivedEventHandler`, **and** `maybeSettleInlineInvoice` (`renter_payment_invoice_bridge.go:108`) upserts the invoice + `payment_allocations` rows |
| Invoice ledger leg (`InvoiceLedgerPoster`) | **Not posted** — double-gated OFF by the flag |
| Reads (owner statements, analytics, renter balances) | Sourced from `rent_payments` (schedule mode) |

**Net: a clean re-import today produces the legacy schedule model with an invoice/allocation _shadow_ beside it — not invoice-first.** Invoices and allocations are written but are not authoritative and drive no ledger.

## 3. Re-import behavior with the flag ON (before importing leases)

| | Flag OFF (today) | Flag ON, pre-IF-10 | Flag ON + IF-10 |
|---|---|---|---|
| Imported lease mode | schedule | **invoice** | invoice |
| First / rolling invoices | none | generated (IF-12/13 activation + IF-5a rolling) | generated |
| Invoice issue → ledger | none (no invoices) | **AR charge leg posts** on `invoice.created` (G4/IF-4) | same |
| Payment → ledger | 4-leg (schedule) | **4-leg skipped (IF-9); invoice feeder posts** | invoice feeder only |
| `rent_payments` rows | written, authoritative | **still written** (now redundant shadow) | **not written** |
| Reads | schedule | **invoice-sourced** (IF-7) | invoice-sourced |
| Source of truth | schedule | invoice ledger; schedule rows leftover | **invoices + allocations only** |

Flag ON alone already yields an **invoice-authoritative ledger** — every invoice **posts an AR charge leg on issue** via `invoice.created` → `InvoiceLedgerPostingHandler.PostCharge` (double-gated on the flag **and** the account's `billing_mode=invoice`), and this fires for **imported** invoices too, not just runtime-generated ones: `LegacyInvoiceImportService` emits the same `invoice.created` event in-tx (`BuildImportedInvoiceCreatedEvent`, PDF suppressed). `PaymentReceivedEventHandler` then skips the 4-leg for invoice-mode (IF-9), the invoice feeder settles via allocations, and reads come from invoices (IF-7). What flag-ON does **not** do is stop the now-redundant `rent_payments` schedule writes. That is IF-10's job.

## 4. What IF-10 brings

IF-10 is the **cutover** (Phase 3) — per-lease, no flag-day:

1. Stop `generatePaymentSchedule` (no more `rent_payments` schedule rows) for invoice-mode / new leases — `lease_service.go:1648`.
2. Set import `write_rent_payments = false` — the importer stops writing `rent_payments`; the inline invoice bridge (`renter_payment_invoice_bridge.go:110`) becomes **authoritative** instead of a shadow.
3. Make the schedule-driven 4-leg's absence the standing posture (already skipped per-lease by IF-9).

**IF-10 turns "invoice-authoritative ledger with leftover schedule rows" into "invoices + allocations only, no schedule side."** For a clear-and-reimport it means the importer writes invoices directly as source of truth and never lays down a schedule.

## 5. The path to an invoice-first re-import

Clearing and re-importing fresh is the ideal moment: there is **no legacy schedule data to convert**, so it **largely sidesteps IF-11 backfill** (whose job is to migrate _pre-existing_ legacy leases). Sequence:

1. **Flip the global flag ON** → imported leases stamped `invoice`.
2. **Import entities** (owners → properties → renters → leases). Invoice-mode leases; first invoices on activation.
3. **IF-10 in effect** (`write_rent_payments = false`) → importer writes invoices + allocations as source of truth, no schedule rows.
4. **Import payments** via the dedicated invoice-native importer (`EntityTypeRenterPaymentsInvoice`, IF-11) — each payment correlates to an already-imported invoice and settles it through `payment_allocations` (allocate → settle → overpayment → renter credit), writing **no `rent_payments` shadow**. (The older path — an `invoice_*` block on the `renter_payments` processor that upserts the invoice inline and settles via `CorrelatePayment` — still exists for schedule-mode; the invoice-first re-import uses the standalone `renter_payments_invoice` type instead. See the [runbook](./invoice-first-reimport-runbook.md) §7 for why.)

## 6. Gaps and prerequisites to decide before flipping

- **Payments with no matching invoice** ("the few gaps"): in invoice-mode, `CorrelatePayment` FIFO-allocates to any open invoice; with none matching, the money becomes **renter credit** (not lost — applied to the next invoice). Decide whether credit is acceptable or those rows should synthesize a catch-up invoice.
- **G5 fee composition** — first invoices currently carry deposit + prepaid rent only; if imported invoices need the full catalog fee set, that work is still pending.
- **The flag is process-wide, not per-tenant** (`GetGlobalFlags()`) — flipping it affects every tenant that creates leases while it is on. A staged per-tenant rollout would need a per-tenant gate; a full clear-and-reimport does not.
- **Historical multi-period payments** need a matching invoice per period; the import bridge creates them from the CSV `invoice_*` block, so the export must carry those blocks.

## 7. Periods & coverage without a schedule

Today, `generatePaymentSchedule` pre-creates one `rental.rent_payments` row **per period for the whole lease term** — paid and unpaid — at lease import. Each row (`due_date`, `amount_due`, `amount_paid`) *is* a period. After IF-10 slice 1, invoice-mode leases generate **no** schedule rows, so periods are no longer pre-materialized.

**In the invoice model a "period" exists only where an invoice exists.** Invoices arrive from three sources:

1. **First period** — `FirstInvoiceOnActivation` on lease activation (deposit + prepaid).
2. **Go-forward periods** — the recurring sweeper (`recurring_sweeper.go`) issues an invoice per cadence **as time advances** — a rolling generator, not a full up-front schedule.
3. **Historical periods (re-import)** — created on the fly during **payment import**: each payment row's `invoice_*` block is upserted into an invoice by the inline bridge (`renter_payment_invoice_bridge.go`), and the payment is allocated to it.

### How coverage is computed now

Not from schedule rows — from **invoices + `payment_allocations`**:

| Concept | Old (schedule) | Now (invoice) |
|---|---|---|
| Period | a `rent_payments` row (`due_date`) | an invoice (`period_start` / `period_end`) |
| Billed | row exists | invoice exists |
| Covered / paid | `amount_paid >= amount_due` | `outstanding_amount <= 0` |
| Partially covered | `0 < amount_paid < amount_due` | `outstanding_amount > 0` with allocations present |
| In arrears | unpaid past-due rows | invoices with `period_start` before the cutoff and `outstanding > 0` (IF-7 `ArrearsForLeaseBefore`) |
| "Recovered in month X" | `amount_paid` on the row dated X | `payment_allocations.applied_at` (clearance date) in X |

Owner statements, analytics, renter balances, arrears, and the rental invoice assembler all read coverage this way now (IF-6 / IF-7).

### The consequence for a re-import — two distinct gaps

Because coverage is invoice-derived, an invoice must exist for **every period you want represented, paid or not**. Two independent gaps follow:

- **Gap A — a payment with no invoice.** The payment row carries no resolvable `invoice_*` block (or its named invoice fails to settle). Handled by the §8 policy below.
- **Gap B — an unpaid period with no payment.** When historical invoices ride on payment rows (the intended export shape here), a month that was **never paid** has no payment row → no invoice → **its arrears are invisible**. Gap B is *not* solved by any payment-side policy; it needs invoices for unpaid periods, via either a dedicated legacy-invoice import (one invoice per billed period, paid and unpaid) or a per-lease opening-balance seed (`opening_balance_generator`) that lumps prior arrears into a single carried-forward invoice.

  **Decision: legacy-invoice import pass — and the importer already exists.** The mechanism is the shipped **standalone Invoices import** (`EntityTypeInvoices`, `invoice_import_processor.go` → `LegacyInvoiceImportService.UpsertLegacyInvoice`), delivered under proposal [`08-legacy-invoice-import.md`](../../../../proposals/agency/financial/invoice/08-legacy-invoice-import.md) (Phases 0/A/B/C/D) and exposed in the bulk-import wizard. Each imported invoice is created via `NewImportedInvoice` + `Send` (draft→sent) with **no payment applied**, so `outstanding_amount = total` — an imported unpaid invoice **is** arrears, exactly the figure IF-7 `ArrearsForLeaseBefore` sums (unit-verified: `TestUpsertLegacyInvoice_Regenerate_CreatesIssued`). **Nothing new needs to be built for Gap B.**

  **On the invoice-first path the imported invoice also posts to the ledger.** With the flag ON and the lease in `billing_mode=invoice`, the import emits `invoice.created` in the same tx (`BuildImportedInvoiceCreatedEvent`) → `InvoiceLedgerPostingHandler.PostCharge` writes the renter-AR charge leg (idempotent per invoice, IF-14). So an imported unpaid invoice is arrears **both** as an invoice-derived read (IF-7) **and** as a posted ledger charge — not merely a read-side derivation. (Under flag OFF the charge is dormant, per §2.)

  **Re-import sequence:**
  1. Owners → properties → renters → leases (flag ON → invoice-mode).
  2. **Standalone Invoices import** — one invoice per billed period, **paid and unpaid**. Unpaid-period invoices land fully outstanding → arrears.
  3. Payments — settle their invoices (by-reference or inline block); paid-period invoices drop to `outstanding = 0`.

  **Operational note on file shape:** an unpaid period has no payment, so it **cannot** ride on the payment file's inline `invoice_*` block — it must come through the standalone Invoices import. Plan for two inputs: a payments file (paid periods, invoice inline or by-reference) and an invoices file (all billed periods, especially the unpaid ones). Named-but-missing invoices referenced by a payment are a hard error (doc 08 §11); genuinely unreferenced payments follow §8's record + flag.

## 8. Gap handling on re-import — decision: record + flag

**Context:** the export attaches historical invoices to payments, so one file carries both, and most payment rows settle their invoice cleanly. Dropping a payment because its invoice is missing is unacceptable (no data loss). **Decision: record + flag** for Gap A.

**Behavior (invoice-mode leases):** when a payment cannot be tied to an invoice, still write the `rent_payments` row and the `financial.payments` join row, do **not** fail the import, and mark the payment with a durable, queryable **"unlinked payment"** flag for later reconciliation. (Schedule-mode leases are unaffected — they keep today's non-fatal shadow behavior.)

**Why safe:** the flagged row posts **no** ledger leg (IF-9 skips the schedule 4-leg and there is no allocation), so nothing double-counts. It is an unallocated record, not a balance change.

**Side effects (the cost of the safety):**

1. **Invisible to the invoice-first views.** The money is in `rent_payments` + `financial.payments` but not allocated to any invoice; since all reads are invoice-sourced (IF-7), it does not reduce any invoice `outstanding` — so the renter still shows as **owing** what they paid, and owner statements / analytics show **less collected** than received, until reconciled.
2. **Breaks delta-0 for that lease.** The invoice↔ledger reconciliation (IF-1) correctly reports a gap for any lease with flagged rows; those leases will not reconcile clean until fixed.
3. **A reconciliation backlog, not a resolution.** Flagged rows accumulate as a queryable worklist (create/point the invoice + allocate, or route to credit). It defers the divergence rather than removing it.
4. **Blocks full decommission (IF-11).** `rent_payments` writes cannot be dropped while flagged rows still live there — they are the dual-run remnant that must be reconciled first.

Given the common case carries invoices with payments, the flagged set should be small. The flag must be **durable and queryable** (a marker on the payment / `financial.payments` row, surfaced by a reconciliation report) — an import-log warning alone is not actionable after the run.

## 9. Bottom line

IF-10 is the missing piece that makes the re-import truly invoice-first. Because the data is being cleared anyway, the cleanest route is: land **IF-10** (per-lease cutover / `write_rent_payments = false`), flip the flag ON, then re-import — the portfolio comes up invoice-native from day one, with the `rent_payments` schedule feeder never engaged for the new data.
