# Mobile Money — Invoice Settlement Path Unification

> **Status (reviewed 2026-11-15): implemented** in #986. The correlator is the only invoice settler and emits `invoice.paid` in the same transaction; the #983 fallback is kept, as proposed. Later work built on the same path (universal clearance, commission resolution). See the [index](README.md).

## Revision History

| Version | Date | Change |
|---------|------|--------|
| 0.1 | 2026-09-25 | Initial proposal (findings from the #983 payment-method fix). |
| 0.2 | 2026-11-15 | Status reviewed against the code; status note added at the top. Indexed in the folder README. |

## Problem

On `payment.completed` an invoice-mode payment is settled in **two** places that
were never reconciled:

1. **`PaymentCompletedLedgerHandler`** →
   `PaymentService.postCompletedPaymentToLedger` posts the double-entry ledger
   **and** calls `invoiceMarker.MarkInvoicePaid(...)`, which:
   - sets the invoice `paid` (outstanding → 0), recording the method on the
     invoice / `financial.payments`, but writes **no** `payment_allocations`
     row; and
   - emits the **`invoice.paid`** domain event (via
     `updateInvoiceAndEventsOnPgx` → outbox).
2. **`PaymentCompletedInvoiceApplicationHandler`** →
   `PaymentService.ApplyCompletedPaymentToInvoice` → `CorrelatePayment`, which
   allocates the payment to the invoice and **writes the
   `payment_allocations` row** (carrying `method`, `receipt_ref`, `applied_at`)
   and marks the invoice paid via `AllocatePayment` → `invoices.Save`.

Both handlers subscribe to the same event and dispatch sequentially in
registration order — **ledger first**. So handler #1 settles the invoice before
handler #2 runs; `CorrelatePayment` then finds nothing open to allocate and
writes **no allocation row**.

### Consequences

- Paid invoice-mode invoices frequently have **zero `payment_allocations`**, even
  though the payment method exists on `financial.payments`. This is what broke
  the renter portal's PAYMENT METHOD column — patched in #983 by making
  `ListRenterInvoicePayments` fall back to `financial.payments.payment_method`.
  That fallback is a workaround for the missing allocation, not a root-cause fix.
- Two writers "racing" to settle the same invoice is fragile and confusing;
  reconciliation, receipts, and any future per-invoice settlement analytics have
  no single source of truth.

## Key constraint discovered

`invoice.paid` is a **cross-module event**: the rental module consumes it
(`rental_event_handlers.go` → `handleInvoicePaid`). It is emitted **only** by the
`MarkInvoicePaid` path (`updateInvoiceAndEventsOnPgx` saves the aggregate's
enqueued events to the outbox). The correlator's `InvoiceRepository.Save` →
`Update` does **NOT** publish domain events. Therefore **naively removing
`MarkInvoicePaid` (or reordering the handlers) would drop the `invoice.paid`
event** and silently break rental-side handling. Any unification must preserve
`invoice.paid` emission.

## Proposed design

Make `ApplyCompletedPaymentToInvoice` / `CorrelatePayment` the **single invoice
settler**, and strip invoice-settlement responsibility from the ledger handler:

1. **Ledger handler does only ledger.** Remove the `MarkInvoicePaid` call from
   `postCompletedPaymentToLedger`. It keeps posting the double-entry ledger and
   nothing else (its name already implies this).
2. **Correlator becomes the settler that also emits `invoice.paid`.** Give the
   invoice-application path the ability to publish the invoice's enqueued domain
   events after a successful settle — the cleanest option is to route the
   correlator's invoice persistence through the **same outbox emission** that
   `MarkInvoicePaid` uses (i.e. after `invoices.Save`, flush
   `invoice.GetEvents()` to `outboxStore.SaveEventCtx` within the same tx), so
   the `invoice.paid` event fires exactly once, from the settler that also wrote
   the allocation.
3. **Result:** every settled invoice has (a) status `paid`, (b) a
   `payment_allocations` row with `method`/`receipt_ref`, and (c) exactly one
   `invoice.paid` event — with no double ledger/commission posting.

After this, #983's `financial.payments` fallback in `ListRenterInvoicePayments`
becomes belt-and-braces (harmless, keep it), and per-invoice settlement facts
have a single authoritative source (`payment_allocations`).

### Why not just reorder the handlers?

Registering the invoice-application handler before the ledger handler would let
the correlator allocate against the still-open invoice (writing the allocation),
and `MarkInvoicePaid` would then no-op on the already-paid invoice. **But** the
no-op path (`MarkAsPaid` early-returns when already paid) would **not** emit
`invoice.paid`, and the correlator's `Save` doesn't emit it either → the event is
dropped. Reordering alone is unsafe for the same reason removal is. The event
emission must move with the settlement.

## Risks & mitigations

| Risk                                              | Mitigation                                                                 |
| ------------------------------------------------- | -------------------------------------------------------------------------- |
| Dropping the cross-module `invoice.paid` event    | Move emission into the correlator settle path (step 2); test it fires once |
| Double ledger / commission posting                | Ledger handler is untouched except removing the invoice-mark; verify one post |
| Timing change (paid now set by the async correlator only) | Both handlers already run on the same async event; net timing is unchanged |
| Partial payments / multi-invoice allocation       | `AllocatePayment` already handles partial/credit; only fully-settled emits `invoice.paid` |
| Redelivery / idempotency                          | Inbox `(event_id, handler_name)` + the allocation unique index already dedupe |

## Test plan

Integration (Goose-backed) asserting, after a single `payment.completed`:

- invoice status = `paid` and outstanding = 0;
- exactly **one** `payment_allocations` row exists, with the correct `method`
  and `receipt_ref`;
- exactly **one** `invoice.paid` event is emitted (assert the rental handler /
  outbox sees it once);
- the ledger has exactly one set of entries for the payment (no double post);
- redelivery of the event mints no second allocation and no second `invoice.paid`.

Plus a regression that a partial payment does **not** emit `invoice.paid` and
leaves the invoice `partial` with an allocation.

## Rollout

Single backend PR (no migration): the change is handler wiring + moving event
emission. Verify on the populated dev DB with a real mock-momo payment
(allocation present + method shown natively, without relying on the #983
fallback), then ship. Keep the #983 fallback in place permanently as a safety net.
