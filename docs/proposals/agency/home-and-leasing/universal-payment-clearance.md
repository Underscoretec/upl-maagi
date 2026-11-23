# Universal payment clearance (invoice-mode parity)

## Revision history
- 2026-10-02 — initial design.
- 2026-10-02 — reference model confirmed: the staged payment's settlement
  reference is the **existing, nullable** `financial.payments.invoice_id` (no new
  field/abstraction). It is OPTIONAL — `CorrelatePayment` settles by it when
  present, else falls back to client-FIFO — so a payment with no reference still
  clears. (Chosen over a generic `reference_id`/`reference_type` pair, which would
  add a thin abstraction over an invoice-only settler.)

## Goal
A payment made with an **async-settling method** (cheque, bank transfer, bank
deposit — `settles_async=true` in the payment-method catalog) must stage as
**pending clearance** and only mark the obligation **paid** when an operator marks
it **cleared** — the same in BOTH billing modes. Today this holds only for
schedule-mode (`rent_payments` via `PaymentService.ProcessPayment`); the
invoice-mode path (`/payments/invoice-settlement` → `RecordInvoicePayment` →
`CorrelatePayment`) settles the invoice **immediately**, bypassing clearance.

User decision (2026-10-02): keep the clearance step, and make it **universal**.

## Current behaviour
- Schedule-mode: `ProcessPayment` — when `async_payment_clearance_enabled` AND
  `!isMethodSynchronous(method)` → `RecordPendingPayment` (clearance_status=
  pending, status untouched). A later `PATCH /rent-payments/:id {action:clear}` →
  `ApplyClearance` → settles + posts.
- Invoice-mode: `RecordInvoicePayment` always creates a `financial.payments` row
  as **completed** and `CorrelatePayment` allocates + settles the invoice right
  away. No clearance gate.

## Design
Keep the two subsystems but apply the **same clearance decision** in the
invoice-settlement path, representing the staged state on the `financial.payments`
row (which already has `pending` / `completed` statuses — no schema change).

### Backend
1. **Stage on record** — in `InvoicePaymentService.RecordInvoicePayment`, when
   `asyncClearanceActive() && !isMethodSynchronous(method)`:
   - create the `financial.payments` row with status **pending** (not completed),
     carrying the cheque metadata + receipt ref,
   - **do NOT** call `CorrelatePayment` (no allocation; the invoice stays unpaid),
   - return a result flagged `pending_clearance=true`.
   The async-clearance gate (feature flag + method catalog) is injected into the
   service so the decision matches `PaymentService.ProcessPayment` exactly.
2. **Clear action** — `PATCH /api/v1/payments/invoice-settlement/:paymentId
   {action:"clear", clearance_reference}` (or reuse the financial payment PATCH):
   - loads the pending payment, transitions it to **completed**,
   - runs `CorrelatePayment` (allocate + settle the invoice + ledger), atomically,
   - idempotent by receipt ref (re-clear is a no-op).
3. **Surface clearance on the invoice-mode row** — `invoiceToRentPayment` looks up
   the invoice's most-recent pending `financial.payments` row (by client+receipt or
   a new "pending payment for invoice" probe) and maps
   `clearance_status=pending` + `pending_amount` onto the row, so the existing FE
   badge + clear action light up for invoice-mode too.
4. **Activation gate** — already keys on `FirstInvoiceSettled`; because a pending
   cheque leaves the invoice unsettled, the gate stays closed until clearance.
   No change needed — verify with a test.

### Frontend
- The payment row already renders `clearance_status === 'pending'` (badge, staged
  amount, paid-on fallback). Route the **Clear** action for an invoice-mode row to
  the invoice clear endpoint (vs the schedule-mode `rent-payments/:id` PATCH).
- RecordPaymentModal invoice-settlement branch: on a pending result, show
  "staged for clearance" messaging rather than "paid".

### Out of scope / follow-up resolutions
- **Partial cheque clearance for invoice-mode — NOT APPLICABLE (resolved, won't
  build).** A cheque is an atomic instrument: the bank clears it in full or it
  bounces. Schedule-mode's partial `pending_amount` exists for multi-intent rows,
  which invoice-mode (one staged payment per obligation) doesn't have. A bounce is
  handled by reversal, not partial clearance.
- **Reversal — pending cancel implemented; post-clearance reversal is a separate
  slice.** In the clearance workflow the reversal need is at the PENDING stage (a
  cheque that won't clear / was recorded in error): `ReverseInvoiceSettlement`
  cancels the staged payment (the invoice was never settled). Reversing an
  ALREADY-CLEARED payment (post-clearance bounce) is deliberately deferred — it
  needs an invoice status-machine transition that doesn't exist today (paid/partial
  → sent, see `isValidStatusTransition`), an append-only reversing allocation, and
  a ledger reversal when the ledger is enabled. It returns a clear
  `post_clearance_reversal_unsupported` error rather than a partial un-settlement.
  `PATCH /payments/invoice-settlement/:paymentId {action:"reverse"}`.

## Phasing
1. Backend: stage-on-record + clear endpoint + row clearance mapping + tests.
2. Frontend: clear-action routing + pending messaging.
3. E2E: extend `smoke-e2e-invoice-payment.sh` with a cheque → pending → clear →
   paid path; assert the activation gate stays closed while pending.
