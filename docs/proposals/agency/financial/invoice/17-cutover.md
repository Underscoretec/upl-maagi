# IF-10 — cutover: stop the schedule feeder, make invoices authoritative

**Status:** Design proposal + first slice. Phase 3 of the invoice-first plan. Per-lease, `billing_mode`-gated, **no flag-day**. Turns the flag-ON state from "invoice-authoritative ledger with leftover `rent_payments` schedule rows" into "invoices + allocations only, no schedule side."
**Relates to:** [`reimport-invoice-first-behavior.md`](../../../implementation/agency/financial/invoice/reimport-invoice-first-behavior.md) (behavior analysis), `16-payment-convergence.md` (payment paths), IF-9 (feeder exclusivity — done), IF-12/13 (first-invoice-on-activation — done), IF-5a (rolling generator — done), IF-11 (backfill — after).

## Revision History

| Date | Change |
|------|--------|
| 2026-08-21 | Initial proposal + slice 1: gate the schedule generator on `billing_mode` (invoice-mode leases stop getting `rent_payments` schedule rows). |
| 2026-08-21 | Slice 3: service-level assertion that `CreateLease` for an invoice-mode lease writes zero `rent_payments` rows (the guard is reached through the real create path). Recorded slice-2 (record+flag) status and the remaining optional cleanup. |

## 1. What cutover means

With the flag ON, an invoice-mode lease is already ledger-fed by invoices (IF-9 skips the schedule 4-leg; `InvoiceLedgerPoster` posts; IF-7 reads from invoices). But two schedule-side **writes** still happen redundantly:

1. **`LeaseService.generatePaymentSchedule`** still lays down `rental.rent_payments` schedule rows at lease creation/renewal (`lease_service.go:878`, `:1423`) — with no `billing_mode` guard today.
2. **The importer** still writes `rent_payments` (`write_rent_payments = true`); the inline invoice bridge runs only as a shadow.

Cutover stops both, per lease, keyed on `billing_mode`:

| Step | Change | File |
|---|---|---|
| **A** | `generatePaymentSchedule` skips invoice-mode leases | `lease_service.go` |
| **B** | Importer sets `write_rent_payments = false` for invoice-mode leases; the inline bridge becomes authoritative | import processors + `renter_payment_invoice_bridge.go` |
| **C** | First-invoice-on-activation + rolling generator remain the sole rent feeder for invoice-mode leases (already shipped — IF-12/13, IF-5a) | — |

Because everything is `billing_mode`-gated and the flag is OFF (every lease `schedule`), the whole change is a **no-op in production** until an invoice-mode lease exists. There is no flag-day: leases cut over individually as they are created invoice-mode.

## 2. Why it's safe to skip the schedule for invoice-mode leases

An invoice-mode lease does not need `rent_payments` rows:

- **First period** — `FirstInvoiceOnActivation.OnLeaseActivated` generates the first invoice (flag-gated; `first_invoice_on_activation.go:89`).
- **Subsequent periods** — the IF-5a rolling generator issues invoices per cadence.
- **Deposit / prepaid** — the first-payment row (`lease_service.go:855-876`) is a separate block, **not** part of `generatePaymentSchedule`, so it is unaffected.
- **Reads** — owner statements, analytics, renter balances, the rental invoice assembler, and arrears all read from invoices for invoice-mode leases (IF-6/IF-7).

So the schedule rows are pure redundancy for invoice-mode leases; skipping them removes a shadow write, it does not remove billing.

## 3. This slice (1) — gate the schedule generator

Add a `billing_mode` guard so invoice-mode leases generate **no** schedule:

- `generatePaymentSchedule` (the mutating generator, all callers): early-return for `BillingModeInvoice` with an info log; schedule-mode is unchanged.
- `PreviewPaymentSchedule` (its pure read-only twin, which must always agree): return `{Count: 0, Suppressed: true}` for `BillingModeInvoice`.

Guarding inside the two functions (rather than at each call site) covers create + renew uniformly and keeps the generator/preview pair in lock-step.

**Safety:** flag OFF → every lease is `schedule` → guard never fires → byte-identical behavior. The guard only changes behavior for a genuinely invoice-mode lease, which only exists with the flag ON.

## 4. IF-10 slices — status

- **Slice 1 ✅** — schedule-generator guard (above).
- **Slice 2 ✅** — importer gap handling. Shipped as **record + flag** (per the re-import decision) rather than a blanket `write_rent_payments = false`: for invoice-mode leases a payment that can't be tied to an invoice is recorded and flagged `ledger_status='unlinked'` for reconciliation, not dropped and not silently shadowed. The inline bridge is authoritative for invoice-mode. See [`reimport-invoice-first-behavior.md`](../../../implementation/agency/financial/invoice/reimport-invoice-first-behavior.md) §8.
- **Slice 3 ✅** — service-level cutover assertion: `CreateLease` for an invoice-mode lease (flag ON, generation not suppressed) writes **zero** `rent_payments` rows — proving the slice-1 guard is reached through the real create path. The schedule feeder only writes at **create** (activation issues a first *invoice*, and the live pay path settles invoices via allocations — neither writes schedule rows), so the create-path assertion covers the schedule-origin writer end to end.

### Remaining (optional cleanup, non-blocking)

- **Settled invoice-mode payments still leave a shadow `rent_payments` row on import** (record+flag only governs the *unlinked* subset). Dropping the shadow for successfully-settled invoice-mode payments is harmless-today (all reads are invoice-sourced, IF-7) but is **not a safe standalone change** and is deferred to **IF-11**: the importer's re-import idempotency currently keys off the shadow row (`FindByLeaseAndDueDate`), and `CorrelatePayment` has **no allocation-level dedup** (it allocates on the caller's `PaymentID` with no receipt-ref guard). Removing the shadow before re-homing idempotency onto allocations would let a re-run double-settle invoices. Prerequisite: dedup `CorrelatePayment` by receipt/transaction ref, *then* drop the shadow.
- **Renewal + matcher-hook audit** — confirm every remaining `rent_payments` writer is `billing_mode`-gated (renewal calls the now-guarded `generatePaymentSchedule`; the import matcher hook is IF-9-gated).

## 5. After IF-10

The re-import (with the flag ON) lands invoice-native: leases invoice-mode, invoices as source of truth, no schedule rows written. IF-11 then backfills any pre-existing legacy leases and removes the dual-run scaffolding.
