# Option A — Invoice-as-Projection: Implementation Plan

> **⚠️ Reframed by [`05-invoice-first-target-model.md`](./05-invoice-first-target-model.md).** Projection is **no longer the permanent flow** — the go-forward model is **invoice-first** (`05`). This plan now describes the **legacy backfill only** (Profile 1: payments-only agencies, where real invoices were never captured and must be reconstructed). Its mechanics (event/one-shot projector, ledger-neutral, idempotent on `rent_payment_id`) apply to that one-time backfill. Do not implement it as the ongoing flow.

**Status:** Plan (pre-implementation) — **scoped to legacy backfill** per `05`. Projects a `financial.Invoice` *from* existing `rental.rent_payments` rows, **without changing the import write path**, for agencies that have no real historical invoices.
**Branch:** `feat/invoice-projection`
**Companion to:** [`02-consolidation-spike.md`](./02-consolidation-spike.md) (plan), [`03-spike-findings.md`](./03-spike-findings.md) (findings + go/no-go), [`05-invoice-first-target-model.md`](./05-invoice-first-target-model.md) (the go-forward model this feeds into). Follows the completed retirement (`00`/`01`).

---

## Revision History

| Date | Change | Author |
|---|---|---|
| 2026-08-02 | Initial plan. Grounded in a read-only seam survey of the current code. Phased, test-first. Phase 1 = recurring-invoice projection (zero write-path change, ledger-neutral, idempotent); Phase 2 = First Invoice; Phase 3 deferred. | Platform engineering |

---

## Goal & scope

**Deliver real `/invoices` data** by projecting an issued `financial.Invoice` from each `rental.rent_payments` obligation — giving the shipped `/invoices` REST resource, per-document dunning, and an immutable *issued* receivable, **without touching the hard-won import/sub-ledger write path** (the S–M, low-risk path the spike recommended).

**In scope:** an event-driven projector (`financial` consumer) that turns `rent_payments` rows into `financial.Invoice` rows; idempotency; feature-flagged rollout; tests + end-to-end validation on KCRA.

**Explicitly OUT of scope (deferred):** `invoice_type += vendor`; re-sourcing the documents render path (keep rendering the CI Facture from `rent_payments`); closing the charge-leg gap for unpaid obligations (touches the ledger drain); `financial.payment_allocations` (proposal #12); anything in Option B (invoices becoming the obligation / import rewrite).

---

## Architecture decisions (from the seam survey)

| # | Decision | Why |
|---|---|---|
| D1 | **Event-driven projector**, as a new `financial` inbox consumer of `rental.payment.scheduled` (`lease_service.go:1720-1741`; subject bound `event_streams.json:200`). Additive alongside the existing Temporal subscriber. | Recurring rows already publish this event → **zero write-path change** for Phase 1. |
| D2 | **Ledger-neutral — the projector posts NOTHING to `financial.transactions`.** | The import drain (`ledger_posting_service.go`) is the sole rent-ledger writer; posting a charge on invoice issue would **double-post** settled rows. Closing the charge-leg gap for *unpaid* rows is a separate, deferred concern (Phase 3). |
| D3 | **Projector creates invoices with `AutoGenerate=false` / `AutoSend=false`.** | `CreateInvoice` emits `invoice.created` → `InvoicePDFEventHandler.EnsureInvoicePDF` renders a PDF. Without this, projecting thousands of rows mass-renders PDFs via chromedp. Documents keep rendering the CI Facture from `rent_payments` (Seam 5). |
| D4 | **Idempotent on `rent_payment_id`** — new nullable column on `financial.invoices` + partial unique index; guard-check before `CreateInvoice` (mirrors `EnsureInvoicePDF`'s metadata guard). | Re-projection- and redelivery-safe. `invoice_number` is a fresh timestamp code (`invoice.go:638`) and cannot be the key; `(lease,period)` breaks on the 101 multi-row periods the spike found. |
| D5 | **Run inside `RunInBackgroundRLSContext`** (`tenant_context.go:288`). | Event handlers run outside HTTP middleware; `app.current_tenant()` is unset → RLS would filter to zero rows. |
| D6 | **Renter = client**, resolved via `lease → renter profile` (as `rental_invoice_assembler.go:161` already does). | The `rent_payments` row carries only `LeaseID`, not client identity. |
| D7 | **Invoices are created in `Draft`** (`NewInvoice` default) and stay draft until settled (per findings Q3). | Keeps them mutable for placeholder-overwrite-style corrections; matches immutability strategy. |
| D8 | **Default-OFF feature flag** `financial.invoice_projection_enabled` gates the consumer. | Repo convention for new flags; lets us enable per-env and instantly disable. |

---

## Phases

### Phase 1 — Recurring rental invoice projection (MVP, zero write-path change)

The safe first slice — the triggering event already exists.

1. **Migration** (Goose, today's UTC): add `rent_payment_id UUID NULL` to `financial.invoices` + `CREATE UNIQUE INDEX ... ON financial.invoices(rent_payment_id) WHERE rent_payment_id IS NOT NULL`. Plain SQL (no `DO $$`). Map the column on the domain `Invoice` + repository.
2. **Projector service** `financial` — `RentInvoiceProjector`:
   - Consume `rental.payment.scheduled` (inbox consumer; flag D8).
   - `RunInBackgroundRLSContext` (D5) → load the `rent_payments` row by `PaymentID` → **skip if an invoice already exists for `rent_payment_id`** (D4).
   - Resolve renter via lease→renter (D6); build `CreateInvoiceRequest` (`Type:"rental"`, one rent line item from the row, `DueDate`, `Currency` from `AmountDue`, `PaidAmount` from the row's `AmountPaid`, `ClientID/Name/Email` from renter, `AutoGenerate:false` D3), stamp `rent_payment_id`.
   - Call `InvoiceService.CreateInvoice`; ledger-neutral (D2).
3. **Wire** the consumer in the financial bootstrap behind the flag (D8).
4. **Tests (test-first, RED→GREEN):** projector unit test (row→request mapping, idempotency guard, RLS wrap, AutoGenerate=false); event→invoice integration test; end-to-end on KCRA (enable flag, replay/emit events, assert #invoices == #recurring rows, reconcile invoice totals vs `rent_payments` JSONB `amount_due`).

**Exit:** recurring `rent_payments` rows produce exactly one `financial.Invoice` each, idempotently, no ledger writes, no mass PDF, reconciling to the JSONB obligation totals.

### Phase 2 — First Invoice projection (fast-follow)

Higher business value (deposit + prepaid + fees composition; one per lease; `line_items` populated 640/640).

1. **One write-path edit:** emit an outbox event when the first-payment row is created (`lease_service.go:837-839`, mirroring the recurring publish at `:1720-1741`) — a `first_payment`-flavored `PaymentScheduledEvent` (subject already bound).
2. **Line-item composition mapping:** map `LineItem.Kind`/`Code` → invoice `ItemType`/`Category` (the `AddItem`/`assembleInvoice` gap at `invoice.go:300`, `:278-287` drops these today) — via a richer add path or post-construction set.
3. Project the First Invoice (`Type:"rental"`, all composition lines) through the same projector; same idempotency/RLS/ledger-neutral/AutoGenerate=false.
4. **Tests:** first-payment event emission; composition mapping (deposit+prepaid+fees → items); end-to-end on KCRA (640 First Invoices, composition totals reconcile).

**Exit:** every lease has one First Invoice carrying its full first-payment composition.

### Phase 3 — Deferred (separate efforts)

- `invoice_type += 'vendor'` (+ `InvoiceTypeVendor`) — only when vendor AP lands.
- Re-source `RentalInvoiceAssembler` from `financial.Invoice` (documents driven by the projection) — spike Q4b; keep the country-aware template.
- Close the charge-leg gap for **unpaid** obligations (post charge on issue, drop the drain's charge leg) — touches the ledger drain.
- `financial.payment_allocations` (proposal #12) — the gateway to per-invoice settlement and Option B.

---

## Risks & mitigations

| Risk | Mitigation |
|---|---|
| **Ledger double-post** on settled rows | D2 — projector is ledger-neutral; the drain stays the sole rent-ledger writer. |
| **Mass PDF render** (invoice.created → EnsureInvoicePDF) | D3 — `AutoGenerate=false`; documents keep rendering from `rent_payments`. |
| **Duplicate invoices** on redelivery / re-import | D4 — `rent_payment_id` partial unique index + pre-create guard. |
| **RLS filters to zero rows** in the background handler | D5 — `RunInBackgroundRLSContext`. |
| **Money mis-scaling** | Read JSONB `amount_due`/`amount_paid` (numeric cols are 0 on KCRA); all via `NewMoney` (XOF exp 0, no ×100). |
| **Two persisted obligation representations drift** (row vs projected invoice) | Accepted trade-off of Option A (findings §4); the row stays authoritative, the invoice is the issued snapshot; re-projectable. |

---

## Testing strategy

Test-first (RED→GREEN) per repo norm; use the existing testcontainers framework (`SetupTestDatabase` in `internal/shared/integration_tests/`). Unit: projector mapping + idempotency + AutoGenerate=false. Integration: `rental.payment.scheduled` → one `financial.Invoice`, redelivery → still one. End-to-end (dev, KCRA `d0cfb0c3-…`): enable the flag, drive events, assert counts + reconcile against the JSONB obligation totals (recurring due 1 212 481 250 XOF; First-Invoice due 425 006 500 XOF). Never push without explicit instruction.

---

## Status

| Phase | Status |
|---|---|
| 1 — Recurring projection (MVP) | Not started |
| 2 — First Invoice | Not started |
| 3 — Deferred items | Not started |
