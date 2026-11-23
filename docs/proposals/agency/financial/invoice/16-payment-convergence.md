# IF-8 — payment convergence onto the invoice-settlement path

**Status:** Design proposal + first (cleanup) slice. Maps every payment WRITE/settlement surface, corrects the BACKLOG's shorthand about where the "4-leg" lives, and defines what convergence can safely land **before** cutover (IF-10) versus what is cutover-gated.
**Relates to:** `10-target-accounting-model.md` (rent-billing legs; agency-P&L scoping), `05-invoice-first-target-model.md` (§9 sequence), IF-9 (per-lease `billing_mode` feeder exclusivity — **done**), IF-10 (cutover), `03-if3-rent-payments-reader-census.md` (W4 writer).

## Revision History

| Date | Change |
|------|--------|
| 2026-08-21 | Initial proposal + slice 1. Full write-path map; corrects the "ProcessPayment→4-leg" locus; establishes that substantive convergence is cutover-gated; retires the dead `PaymentWorkflowOrchestrator`. |

## 1. Correcting the target

The BACKLOG phrases IF-8 as "retire `payment_service.ProcessPayment`→4-leg." Inspection shows the 4-leg is **not** in any `ProcessPayment`:

- `financial/.../orchestrators/payment_workflow_orchestrator.go` has **no `ProcessPayment`** and posts **no ledger** — it is a state-machine wrapper (`ProcessPaymentWithWorkflow`) with **zero non-test callers**. Dead scaffolding.
- The real legacy 4-leg is posted by **`PaymentReceivedEventHandler`** (`financial/infrastructure/events/payment_received_event_handler.go`) on the `rental.payment.received` event, via `LedgerService.PostRentPaymentDoubleEntry`. The event is published by **rental** `payment_service.go:550 ProcessPayment`, which operates on a `rental.rent_payments` row.

So "converge payment endpoints; retire the 4-leg" means: retire the **schedule-driven `rent_payments` → `rental.payment.received` → 4-leg** feeder, in favour of the invoice-settlement path.

## 2. The two settlement paths today

| | Schedule-mode | Invoice-mode |
|---|---|---|
| Ingress | rental `ProcessPayment` (on a `rent_payments` row) | `POST /payments/invoice-settlement` |
| Event | publishes `rental.payment.received` | — (settles inline) |
| Ledger | `PaymentReceivedEventHandler` posts the 4-leg | `PaymentCorrelationService` allocates → settles invoices → posts the (flag+mode-gated) renter-AR leg → routes overpayment to credit |
| `financial.payments` | written by `createFinancialPaymentRecord` + `UPDATE rent_payments.payment_id` | written by `InvoicePaymentService` |
| Authoritative when | flag OFF (all leases) | flag ON + lease `billing_mode = invoice` |

**The `financial.payments` row is the shared join point** — written by both paths (plus the gateway-intake `PaymentService.InitiatePayment`). IF-8 preserves it.

**IF-9 already forks the sink**: `PaymentReceivedEventHandler` no-ops the 4-leg for `billing_mode = invoice` (writes only the bridge row); `InvoiceLedgerPoster` only posts for invoice-mode accounts. The two paths cannot double-count.

## 3. Key finding — substantive convergence is cutover-gated

Invoice-mode leases have **no `rent_payments` rows** (IF-9 gates the schedule feeder off), so they cannot traverse the rental `ProcessPayment` path — their payments come only through `/payments/invoice-settlement`. Schedule-mode leases are the mirror image and remain **authoritative** until IF-10 cutover.

Therefore the two paths must **coexist** until cutover; the 4-leg feeder cannot be removed while any lease is schedule-mode (i.e. everywhere, with the flag OFF). "One settlement path" is the **end-state after IF-10/IF-11**, when no lease is schedule-mode and the rental `ProcessPayment` 4-leg feeder becomes dead and is deleted.

What this means for IF-8 sequencing:

- **Safe before cutover:** remove dead scaffolding; document the exact retire-list so IF-10/IF-11 can execute deterministically; optionally harden the invoice-mode edge (below).
- **Cutover-gated (IF-10):** stop the schedule feeder for new leases; the 4-leg feeder stops naturally as leases become invoice-mode.
- **Decommission (IF-11):** once no schedule-mode lease remains, delete the rental `ProcessPayment` 4-leg feeder + `PaymentReceivedEventHandler`'s 4-leg branch, keeping the `financial.payments` bridge write.

## 4. This slice (1) — retire the dead orchestrator

`PaymentWorkflowOrchestrator` (`ProcessPaymentWithWorkflow` + the per-method workflow helpers) has no production caller and posts no ledger. It is the misleadingly-named "ProcessPayment" that the BACKLOG's shorthand can be confused with. Removing it (and its test) removes a dead, confusing symbol from the payment area with zero behavioural risk, and is a clean first step of "retire scaffolding."

## 5. Retire-list for IF-10 / IF-11 (recorded now, executed later)

1. rental `payment_service.go` `ProcessPayment` + `generatePaymentSchedule` feeder (schedule writes) — stop for new leases at IF-10, delete at IF-11.
2. `PaymentReceivedEventHandler` — drop the schedule 4-leg branch (lines ~168-265) at IF-11; **keep** `createFinancialPaymentRecord` (the `financial.payments` bridge) and the invoice-mode branch.
3. Census **W4** (`UPDATE rent_payments SET payment_id`) — retires with the `rent_payments` writes.
4. Manual/admin ledger tools `AccountHandler.PostPayment` (deprecated) + `PostDoubleEntryPayment` — evaluate for removal once no operator flow depends on the 4-leg shape.

## 6. Open consideration — the invoice-mode event edge

If a `rent_payments` row ever exists for an invoice-mode lease (e.g. a lease flipped to invoice-mode after having schedule rows, or a dual-run import), a payment on it would fire `rental.payment.received`, and `PaymentReceivedEventHandler` would write the bridge row but **not** settle the invoice (settlement lives on the `/payments/invoice-settlement` path). In normal go-forward flow this is unreachable (invoice-mode leases have no schedule rows). Options if we want defence-in-depth before cutover: route the event handler's invoice-mode branch through `PaymentCorrelationService`, or assert-and-alert. Deferred — recorded here so cutover testing covers it.
