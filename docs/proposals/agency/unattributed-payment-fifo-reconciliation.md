# Unattributed-Payment FIFO Reconciliation

## Revision History

| Date       | Author | Change |
|------------|--------|--------|
| 2026-10-06 | sdeby  | Initial design. Grounded in the KCRA re-import reconciliation: 71 unattributed payments (35.8 M XOF), 67 of which have an open invoice for the same payer and are therefore auto-matchable by the existing client-FIFO engine. |

## 1. Summary (TL;DR)

After the KCRA re-import, **281,130,150 XOF** of the **365,103,050 XOF** received is credited to
invoices ("Total Rent Collected"). The **83,972,900 XOF** remainder splits into **48,150,000 XOF**
legitimate overpayments (already routed to renter credit) and **35,822,900 XOF across 71 payments
that carry no invoice reference** and sit flagged `needs_reconciliation` — real money received,
never dropped, but not yet credited to any invoice. These 71 are the gap behind the ~4.5 M
"shortfall" vs the pre-GORM-exit import (which is itself an **attribution** difference, not lost
money — see §3).

**The matching engine to resolve them already exists.** `PaymentCorrelationService.CorrelatePayment`,
called with `InvoiceID == nil`, already performs **payer-scoped, penalty-last, oldest-due-first FIFO**
allocation across a client's open invoices, routes any overpayment to renter credit, posts the ledger
legs, and is idempotent by receipt reference. The 71 payments are unattributed *only because the
legacy-import path records-and-flags them (`RecordUnlinkedPayment`) instead of invoking that engine.*

This proposal therefore adds a thin **reconciliation sweep** (reader + application method + admin
action + optional scheduled worker) that feeds each flagged payment through the existing FIFO engine,
clears the flag on success, and leaves genuinely un-matchable payments flagged. **67 of the 71
(≈34 M XOF) settle immediately**; the remaining 4 stay on the worklist (their payer has no open
invoice — they belong to the unresolved-invoice source gap, out of scope here).

## 2. Problem & evidence

Live figures, KCRA Homes (`d0cfb0c3-…`), Dev, after the settle-on-import fix (#1161):

```
Gross payments received:        365,103,050   (996 payments, all completed)
  → Allocated to invoices:      281,130,150   ← "Total Rent Collected" KPI (925 allocations)
  → Unallocated:                 83,972,900
       • 48,150,000  — overpayments on 166 matched payments (already → renter credit)
       • 35,822,900  — 71 payments, invoice_id NULL, metadata needs_reconciliation=true
```

Of the **71 unattributed** payments, **67 have ≥1 open (`sent`/`partial`) invoice whose
`client_id` equals the payment's `payer_id`** — i.e. the payer is known and still owes money, so a
payer-FIFO match applies cleanly. Only **4** have no open invoice for their payer. Method mix of the
71: cash 23 (24.8 M), orange_money 22 (3.26 M), wave 14 (2.70 M), bank_transfer 5 (1.78 M),
bank_deposit 4 (0.37 M), check 2 (2.52 M), unknown 1 (0.40 M).

## 3. Why the old-vs-new delta is benign (context)

The pre-GORM-exit import showed 285,640,150 collected / 19,024,040 commission; the new import shows
281,130,150 / 18,818,140 (−4,510,000 / −205,900, ≈11 fewer settled invoices). This is **not lost
money**: the new run actually received *more* gross cash (365.1 M) and is holding 35.8 M unattributed.
The lower *allocated* figure is purely a payment→invoice **matching** artifact. Running this
reconciliation is expected to lift Total Rent Collected and commission **past** the old figures.

## 4. Why they're unattributed today (root of the gap)

`renter_payment_invoice_import_processor.go:218-233`: when a payment row has an empty
`invoice_legacy_id`, the processor resolves the payer (`client.ClientID`) but then calls
`recorder.RecordUnlinkedPayment(ctx, in, "no invoice reference on payment row")`
(`invoice_payment_service.go:323`). That records a completed `financial.payments` row,
`MarkNeedsReconciliation(reason)`, **no correlation, no allocation**. This is the deliberate IF-11
"record + flag, never drop, surface on a worklist" behaviour. It is correct — it just leaves the
money uncredited until someone resolves the worklist, and no worklist resolver exists yet.

## 5. What already exists (reuse, don't rebuild)

| Capability | Location | Notes |
|---|---|---|
| **Client-FIFO allocation** | `PaymentCorrelationService.CorrelatePayment`, `InvoiceID == nil` branch (`payment_correlation_service.go:150,193-198`) | Resolves open invoices via `FindOpenByClient`, allocates via `domain.AllocatePayment`, saves touched invoices, posts ledger legs, routes overpay → credit. |
| **Penalty-last, oldest-first ordering** | `ListOpenInvoicesByClient` (`invoice.sql.go:2329`) | "rent/other first, PENALTIES LAST, each oldest-due first" — the renter flexible-payment policy. |
| **Waterfall + overpayment** | `domain.AllocatePayment` (`payment_allocation.go:65`) | One allocation per touched invoice; leftover returned as `credit`. |
| **Idempotency** | receipt-ref dedup in `CorrelatePayment` (`:163-172`) + partial-unique index backstop (`:283-287`) | Re-running the sweep is a safe no-op per already-correlated receipt. |
| **Flag domain model** | `Payment.MarkNeedsReconciliation` / `MetadataKeyNeedsReconciliation` (`payment.go:283-300`) | Needs a complementary `ClearNeedsReconciliation`. |
| **Per-lease FIFO scoping** | `CorrelatePaymentInput.LeaseID` (`payment_correlation_service.go:126-129`) → `FindOpenByClientAndLease` | Restricts the waterfall to one lease's open invoices — used for multi-lease renters (see §6.2). |
| **Background sweep framework** | River queue `financial_sweeps` + `FinancialSweepJobConfig` (`jobs/financial_sweep_worker.go:92`), wired in `cmd/api/bootstrap/modules/financial_startup.go:758-770` | The registration point for an optional scheduled run. |

> **Party key:** the invoice domain has **no `renter_id`** — the renter *is* `invoice.client_id`, and
> the payment's payer is `payment.payer_id`. The import sets both to the same resolved renter id, so
> the match key is simply `payment.payer_id == invoice.client_id` (confirmed: 67/71 match on it).

> **Not to be confused with** the *existing* `reconciliation.Sweeper` (`SweepOnce`), which drives
> **stuck pending mobile-money** payments to a terminal state via `financial.list_stuck_pending_payments`.
> That is a different concern; nothing today reads `needs_reconciliation` rows. Our sweep is **additive**
> — a new job in the same River runtime, not a change to the stuck-payment sweeper.

The only thing missing is (i) a way to **list** the flagged payments, (ii) a method that **feeds each
through `CorrelatePayment` and clears the flag**, and (iii) a way to **trigger** it.

## 6. Design

### 6.1 Reader — list flagged payments

Add to the payment repository + its sqlc reader:

```go
// FindNeedsReconciliation returns completed payments flagged for reconciliation
// (metadata->>'needs_reconciliation' = 'true') that still have NO allocation,
// tenant-scoped, oldest payment_date first, capped by limit. Payments already
// resolved by a prior sweep (flag cleared) or with any allocation are excluded.
FindNeedsReconciliation(ctx context.Context, tenantID sharedDomain.ID, limit int) ([]*domain.Payment, error)
```

sqlc query: `payments` where `status='completed'` AND `metadata->>'needs_reconciliation'='true'`
AND `NOT EXISTS (select 1 from payment_allocations pa where pa.payment_id = payments.id)`,
`ORDER BY payment_date ASC, id ASC LIMIT $n`. (The `NOT EXISTS` guard makes the sweep self-healing —
a payment allocated by a previous run is never reprocessed even if the flag write lagged.)

### 6.2 Application service — `ReconcileUnattributedPayments`

New method on a small `PaymentReconciliationService` (or on `InvoicePaymentService`, which already
owns `correlation` + `payments`). Two modes: **preview** (no writes) and **apply**.

```go
type ReconcileInput struct {
    TenantID sharedDomain.ID
    By       sharedDomain.ID
    Limit    int   // batch size; 0 → a sane default (e.g. 500)
    Preview  bool  // true → compute matches, write nothing
}

type ReconcileResult struct {
    Scanned        int
    Matched        int                 // payment fully/partly allocated to ≥1 invoice
    Unmatched      int                 // payer has no open invoice → stays flagged
    AmountApplied  sharedDomain.Money  // Σ allocations created
    AmountCredited sharedDomain.Money  // Σ overpayment routed to renter credit
    Items          []ReconcileItem     // per-payment outcome (payment id, payer, applied, invoices, status)
}

func (s *…) ReconcileUnattributedPayments(ctx, in ReconcileInput) (ReconcileResult, error)
```

Per flagged payment:
1. Build `CorrelatePaymentInput{ PaymentID, TenantID, ClientID: payment.PayerID, By, Amount,
   At: payment.PaymentDate, Method, ReceiptRef: payment.ExternalReference, InvoiceID: nil,
   LeaseID: leaseScopeOrNil(payment) }`.
   - **Lease scoping (safety):** a renter with **more than one lease** could otherwise have a payment
     waterfalled onto a *different* lease's oldest invoice. When the payment carries a lease/contract
     (`payment.contract_id`), pass `LeaseID` so FIFO is restricted to that lease
     (`FindOpenByClientAndLease`); when it doesn't, fall back to client-wide FIFO (`FindOpenByClient`).
     **Measured on the live KCRA data:** the 71 flagged rows have `contract_id = NULL` (and
     `property_id = NULL`) — they don't carry the lease today — while **2 of the 55 flagged payers
     hold >1 open lease**. So without scoping, those 2 payers' payments would waterfall across both
     leases' oldest invoices. The import's `ResolvedInvoiceClient` **already resolves `LeaseID`**
     (`invoice_import_processor.go`), so the fix is small: **persist the resolved lease onto the
     unlinked payment** (`payment.contract_id`) in `RecordUnlinkedPayment`'s input, so the sweep can
     scope. Until that lands, the sweep degrades safely to client-wide FIFO (correct for 53/55 payers;
     the 2 multi-lease payers should be resolved per-lease — do them via the single-payment action
     §6.4 with an explicit invoice, or land the lease-capture follow-up first).
2. In **preview**, call a read-only estimate (reuse `FindOpenByClient` + `domain.AllocatePayment` in
   memory) and record the projected outcome — no persistence.
3. In **apply**, call `s.correlation.CorrelatePayment(ctx, in)` (its own tx; idempotent by receipt).
   - If it produced ≥1 allocation → `payment.ClearNeedsReconciliation()`, and if exactly one invoice
     was touched set `payment.InvoiceID` to it (nice-to-have for traceability); persist via
     `payments.Update`. Accumulate `AmountApplied` / `AmountCredited`.
   - If it produced **zero** allocations (payer has no open invoice) → leave the flag, record
     `Unmatched`.
4. One payment's failure must not abort the batch — collect the error into its `ReconcileItem` and
   continue (the sweep is a best-effort worklist drainer). Each payment is its own transaction, so a
   bad row rolls back only itself.

Note: `CorrelatePayment` already emits no `invoice.paid` events unless `EmitSettlementEvents` is set
(we leave it false for reconciliation, matching the bulk-import bridge — we don't want to re-fire
settlement notifications for historical money).

### 6.3 Domain — clear the flag

```go
// ClearNeedsReconciliation removes the needs_reconciliation marker once the
// payment has been correlated to an invoice. Non-destructive to other metadata.
func (p *Payment) ClearNeedsReconciliation() { … delete both keys … p.IncrementVersion() }
```

### 6.4 API — operator-triggered (PATCH-with-action, repo convention)

Two surfaces under the existing `api.Group("/payments")` (agency/finance persona, `financial:*`
grants), following the no-action-verbs-in-URLs + PATCH-with-action convention:

- **Bulk sweep:** `PATCH /api/v1/payments/reconciliation` with body `{"action":"reconcile","preview":true|false,"limit":N}`
  → returns `ReconcileResult`. (Or `POST /api/v1/payments/reconciliation:preview` is **not** used —
  prefer the PATCH-action shape for consistency.)
- **Single payment (manual worklist resolve):** `PATCH /api/v1/payments/:id` with `{"action":"reconcile"}`
  → runs the same FIFO for that one payment; useful when an operator wants to resolve a specific row.

Both use `presentation.SendSuccessResponse` / `SendErrorResponseWithCode` and extract tenant + user
context. Preview is the safe default in the UI (show "what would be matched" before applying).

### 6.5 Optional — scheduled sweep worker

For ongoing operations (not just the one-time migration), add a River worker mirroring
`financial_sweep_worker.go` that calls `ReconcileUnattributedPayments{Preview:false}` per tenant on a
cadence (e.g. hourly). Flag-gated and off by default; the migration itself just invokes the bulk
endpoint once. This keeps live cash from accumulating on the worklist when a renter pays without an
invoice reference.

### 6.6 Import-time behaviour — unchanged

We deliberately **keep** the import's record-and-flag path (§4). Auto-FIFO *during* import would make
the import non-deterministic (allocation depends on invoice-creation order within the same run) and
would couple payment import to invoice state. Reconciliation stays a separate, re-runnable,
previewable step that runs *after* all invoices and payments are loaded — when the full open-invoice
set is known. (A future toggle could auto-run the sweep at the end of an import job.)

**One small import change is worth bundling** (§6.2 lease scoping): have `RecordUnlinkedPayment`
persist the already-resolved `ResolvedInvoiceClient.LeaseID` onto the payment (`contract_id`). It
costs nothing at import time and lets the sweep scope FIFO per-lease, which the live data shows
matters for 2 multi-lease payers. This is additive and behaviour-neutral for single-lease renters.

## 7. Behaviour & safety

- **Idempotent:** receipt-ref dedup + the `NOT EXISTS allocation` reader guard ⇒ re-running the sweep
  never double-allocates. Payments with no receipt ref are still safe because the reader excludes any
  payment that already has an allocation.
- **RLS / tenant:** `CorrelatePayment` seeds `ContextWithTenant`; the sweep runs per tenant.
- **Partial & overpay:** inherited from `AllocatePayment` — a payment larger than the payer's open
  balance settles what it can and the remainder is routed to renter credit (not left dangling).
- **The 4 un-matchable:** stay flagged (payer has no open invoice). They map to the unresolved-invoice
  source gap and are reported in `ReconcileResult.Items` as `unmatched` — not an error.
- **No new settlement events** (see §6.2) → no spurious invoice.paid notifications for historical cash.
- **Commission/ledger:** each allocation posts its G4 payment leg in the same tx, so agency/owner
  ledgers (and the commission KPI) move in lockstep with Rent Collected.

## 8. Verification

- **Unit (domain):** `ClearNeedsReconciliation` removes both keys, preserves other metadata, bumps
  version.
- **Unit (service):** with a fake correlation + fake reader — a flagged payment whose payer has an
  open invoice → `Matched`, flag cleared, `InvoiceID` set when single-invoice; a flagged payment with
  no open invoice → `Unmatched`, flag intact; one erroring payment doesn't abort the batch; preview
  writes nothing.
- **Integration** (`internal/shared/integration_tests/financial/…`, migrate-once + template-clone):
  seed invoices + flagged payments, run `ReconcileUnattributedPayments{Preview:false}`, assert
  allocations created, invoices → partial/paid, flags cleared, overpay → credit, and that a second run
  is a no-op (idempotency).
- **Live smoke (Dev KCRA, `king@kcra.com`):** `PATCH /payments/reconciliation {action:reconcile,
  preview:true}` → expect ~67 matched / ~34 M applied; then `preview:false`; confirm Total Rent
  Collected and Total Commissions rise accordingly and the 71-row worklist drops to ~4. Capture
  before/after KPI numbers.
- **Lanes:** `make test-unit` + `make test-integration PKGS="./internal/shared/integration_tests/financial ./internal/modules/financial/..."` (capture `MAKE_EXIT`, not via `| tail`). Run sqlc/arch guards since a new query is added.

## 9. Rollout

- Branch off fresh `main` (e.g. `feat/unattributed-payment-fifo-reconciliation`). No push until unit +
  integration are green locally and the user says "push it".
- Endpoint ships usable immediately (preview-first). The scheduled worker (§6.5) is flag-gated, default
  off; enable per-tenant after the one-time KCRA sweep is validated.
- This realises the "Unattributed" bucket action described in
  `docs/proposals/agency/unapplied-payments-kpi-and-dashboard-retirement.md` (the KPI surfaces the
  worklist; this drains it).

## 10. Out of scope

- The **68 recoverable invoices** (37 renter-not-found, 31 missing-property) and the **529
  missing-renter-id** source gap — those are *invoice* resolution (transform/source), not *payment*
  matching. A separate `idbat→property` crosswalk recovers the 31; the rest need a legacy re-export.
- **Post-clearance reversal** of an already-settled payment (unchanged; still returns the explicit
  `post_clearance_reversal_unsupported` error).
- Schedule-mode (`rental.rent_payments`) reconciliation — this proposal is invoice-mode.
