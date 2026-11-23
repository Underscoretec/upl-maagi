# Allocation-level payment idempotency

**Status:** Scope / design proposal. Makes `CorrelatePayment` idempotent so a payment can be correlated at most once, keyed on its receipt reference. This is the prerequisite that lets IF-11 drop the import's shadow `rent_payments` row (today the shadow's `FindByLeaseAndDueDate` dedup is the only thing preventing a re-import from double-settling invoices), and it protects go-forward double-submits.
**Relates to:** `17-cutover.md` §4 (records this as the IF-11 prerequisite), [`reimport-invoice-first-behavior.md`](../../../implementation/agency/financial/invoice/reimport-invoice-first-behavior.md) §8 (record+flag), `09-invoice-ledger-reconciliation.md`, `08-legacy-invoice-import.md`.

## Revision History

| Date | Change |
|------|--------|
| 2026-08-22 | Initial scope. Problem, idempotency key, mechanism (app pre-check + DB partial-unique), interactions (FIFO/by-ref, overpayment→credit, financial.payments), and a slice plan. |
| 2026-08-22 | Slice 1 shipped: `FindByReceiptRef` + app pre-check in `CorrelatePayment` (idempotent no-op on a seen receipt — no re-allocation, re-settlement, or extra credit). |
| 2026-08-22 | Slices 2 + 3 shipped. Slice 2: DB partial-unique + race backstop. Slice 3: importer counts/warns on invoice-mode settlements with no `transaction_reference` (un-keyed → not re-import-safe); `no_stable_ref=N` in the job summary + queryable via empty `receipt_ref`. Only IF-11 (drop shadow) remains. |
| 2026-08-22 | Slice 2 shipped: DB partial-unique `(tenant_id, receipt_ref, invoice_id) WHERE receipt_ref<>''` (migration) + `CorrelatePayment` treats the unique violation as the idempotent path (concurrency backstop). Unit test (simulated race) + integration test (index physically rejects a duplicate). |

## 1. Problem

`PaymentCorrelationService.CorrelatePayment` (`payment_correlation_service.go:110`) allocates a payment across open invoices, settles them, and routes any overpayment to renter credit — all keyed on the caller's `PaymentID`. It has **no dedup**: call it twice for the same real-world payment and it allocates twice, settling the invoice again (or, once settled, routing the second run's amount to **credit**). `AddCredit` (`RenterCreditPort`) is likewise not keyed to the payment, so it re-adds on a re-run.

Today this never fires because the **import shadow `rent_payments` row** dedups upstream (`FindByLeaseAndDueDate`) before the bridge reaches `CorrelatePayment`. That coupling is exactly what blocks IF-11 from removing the shadow: remove it and a re-import double-settles. It also means the go-forward `/payments/invoice-settlement` endpoint has no protection against a double-submit that carries the same receipt.

**Goal:** make correlating a given payment idempotent at the settlement layer, so re-import and double-submit are safe regardless of the shadow row.

## 2. Where it belongs

`CorrelatePayment` is the single funnel both write paths use (import → `InvoicePaymentBridge` → correlation; go-forward → `InvoicePaymentService.RecordInvoicePayment` → correlation). Putting the guard here covers both callers once. The whole transaction (allocations + invoice saves + credit) must be under one idempotency decision — it already runs in one `tx.RunInTransaction`.

## 3. The idempotency key — `ReceiptRef`

Both callers already pass `ReceiptRef` into `CorrelatePaymentInput`:
- **Import:** the CSV `transaction_reference`.
- **Go-forward:** the payment's receipt reference from the request.

`ReceiptRef` (scoped by `tenant_id`) is the stable business identity of a payment across runs — `PaymentID` is not (a re-import mints a fresh one each run). So the key is **`(tenant_id, receipt_ref)`**.

**Caveat — empty refs.** `ReceiptRef` is optional. A payment with no ref cannot be deduped by this key. Decision:
- **Import that is meant to be re-runnable MUST carry a stable `transaction_reference`** per row. Auto-generated timestamp refs (the importer's fallback) are **not** stable across runs and defeat idempotency — the importer should reject / warn on missing refs when idempotent re-import is required, rather than silently generating an unstable one.
- **Go-forward** payments are genuinely new each time; when a client wants double-submit protection it supplies a stable client-side ref (many already do). No ref → no dedup, same as today (acceptable — there is no re-run notion for a live single submit).

## 4. Mechanism

Two layers — a fast app-level check plus a DB backstop for races:

1. **App pre-check** (in `CorrelatePayment`, when `ReceiptRef != ""`): look up existing allocations for `(tenant_id, receipt_ref)`. If any exist, this payment was already correlated → return an **idempotent no-op** result (report the existing allocations/credit; create nothing, settle nothing, add no credit). Needs a new repo method `FindByReceiptRef(ctx, tenantID, receiptRef)` (today only `FindByPayment` exists).
2. **DB partial-unique index** as the concurrency backstop: `UNIQUE (tenant_id, receipt_ref, invoice_id) WHERE receipt_ref <> ''`. This tolerates the legitimate one-payment-across-many-invoices shape (a partial payment produces several allocations sharing one `receipt_ref`, each to a **different** `invoice_id`) while rejecting a second allocation of the same receipt to the same invoice. On conflict, `CreateBatch` fails → correlation treats it as "already correlated" → idempotent path.

The app check makes the common re-import path clean and cheap; the DB constraint guarantees correctness under concurrency and is the true invariant.

## 5. Behavior on a duplicate

A re-correlation of an already-seen `receipt_ref`:
- creates **no** new allocations,
- does **not** re-settle invoices (no `outstanding` change),
- adds **no** renter credit,
- returns the prior correlation result (or a clear "already applied" marker) so callers stay non-fatal.

This makes the whole `CorrelatePayment` transaction exactly-once per receipt.

## 6. Interactions

- **By-reference vs FIFO:** the key is the receipt, independent of how invoices are resolved — both modes dedup identically.
- **Overpayment → credit:** the credit add is inside the same transaction; the pre-check short-circuits before it, so credit is not re-added. (No separate credit idempotency key needed once correlation is idempotent — but note credit lives on the lease today via `RenterCreditPort`; the dedup must wrap the credit call, not just the allocations.)
- **`financial.payments` row:** correlation dedup makes *settlement* exactly-once, but the callers still create a `financial.payments` row per run (and import still writes the shadow `rent_payments`). Full re-import exactly-once = **this slice + payment-row dedup**; this scope covers the settlement half (the one that moves money in the invoice ledger). Payment-row dedup + shadow removal remain IF-11, now unblocked.
- **Reconciliation (IF-1):** idempotent correlation keeps delta-0 stable across re-runs (no phantom double-allocations to reconcile).

## 7. Slice plan

1. **Repo + app check ✅ (shipped)** — added `FindByReceiptRef` (domain interface + repo); `CorrelatePayment` short-circuits to an idempotent no-op when allocations already exist for the receipt (no re-allocation, re-settlement, or extra credit). Unit-tested (`TestCorrelatePayment_Idempotent_SameReceiptRef`). Note: this is the app-level guard; the DB partial-unique (slice 2) is still needed as the concurrency backstop.
2. **DB partial-unique index ✅ (shipped)** — Goose migration `uq_payment_allocations_receipt_invoice UNIQUE (tenant_id, receipt_ref, invoice_id) WHERE receipt_ref IS NOT NULL AND receipt_ref <> ''`; `CorrelatePayment` catches the violation (`database.IsUniqueViolation`) and re-reads → idempotent no-op (race backstop). Unit test (simulated lost race) + integration test (real index rejects a duplicate).
3. **Importer stable-ref enforcement ✅ (shipped)** — the payment importer counts + warns loudly when an **invoice-mode** payment settles an invoice with no `transaction_reference` (its allocation is un-keyed → not dedupable by slices 1/2 → a re-run would double-settle it). Still settles (the import must not drop the payment); surfaced in the per-job summary (`no_stable_ref=N`) and as a durable, queryable signal (allocations with empty `receipt_ref`). Chosen warn-not-reject to stay consistent with the record+flag philosophy; a hard-reject job option can follow if wanted. Unit-tested (`TestMaybeSettleInlineInvoice_StableRef`).
4. **(IF-11, after this) remove the shadow `rent_payments`** for settled invoice-mode import payments, now that dedup no longer depends on it; add payment-row dedup.

## 8. Edge cases & testing

- Partial payment across N invoices, re-run → still exactly N allocations (not 2N); each invoice settled once.
- Overpayment, re-run → credit added once.
- Same receipt, different amount on re-run (data edit) → treat as already-applied (idempotent) and **surface a warning** for reconciliation rather than silently diverging; do not create a second allocation.
- Empty receipt → no dedup (documented); covered by the importer stable-ref rule (slice 3).
- Concurrency: two simultaneous same-receipt correlations → exactly one wins via the DB constraint; the other takes the idempotent path.

## 9. Non-goals

- Payment-row (`financial.payments`) dedup and shadow-row removal (IF-11, unblocked by this).
- Changing the FIFO/by-reference allocation logic itself.
- A general cross-entity idempotency framework — this is scoped to payment correlation.
