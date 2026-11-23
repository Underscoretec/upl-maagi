# #6 — Invoice settlement creates allocation but doesn't settle the invoice

## Symptom
Agency records the initial obligation payment (cash) on an invoice-mode lease via
`POST /api/v1/payments/invoice-settlement`. Returns 200. But the invoice stays
**Overdue / 0 collected / full outstanding** in the UI, and the lease activated
anyway.

## Root cause (verified against the dev DB)
A **lost update** between the settlement write and the async avis/PDF render —
NOT a transaction/allocation problem.

For the E2E invoice `4551481e` (lease `49f6e392`), the DB showed:
- `status='sent'`, `paid_amount_json={"amount":0}`, `outstanding_amount=634150`
  (full, unreduced) — i.e. **not settled**.
- A `financial.payment_allocations` row DID exist: payment → invoice, **634150**,
  cash. So the settlement allocated correctly.
- `metadata.pdf_generated_at = 2026-10-01T02:33:40Z`, **identical** to the
  invoice's `updated_at = 02:33:40.934`.

Timeline:
1. `02:33:38.7` — lease signed → First Invoice `4551481e` created (unpaid) →
   `invoice.created` published.
2. `~02:33:38.8` — async `InvoicePDFEventHandler` → `InvoiceService.EnsureInvoicePDF`
   loads the invoice (**unpaid**) and begins rendering the avis PDF (Documents
   module + S3 upload — ~2s).
3. `02:33:39` — `/payments/invoice-settlement` → `CorrelatePayment` creates the
   allocation and settles the invoice (`status=paid`, `outstanding=0`). **Correct.**
4. `02:33:40.934` — the render finishes and `updateInvoiceWithPDFInfo` calls
   `InvoiceRepository.Update(invoice)` with its **stale** (step-2, unpaid)
   snapshot. `Update` rewrites the WHOLE aggregate (mirrors GORM `Save`), so it
   overwrites `status`/`paid_amount`/`outstanding` back to the unpaid values while
   adding `pdf_path` — clobbering the settlement.

So the settlement write was not lost in its own right (the allocation + the paid
write both landed); it was **overwritten seconds later** by the PDF-info save of a
stale in-memory invoice.

**Why earlier theories were wrong:** the `InvoiceRepository.Update` tx-enlistment
(`RunInTenantTx` own-tx vs `InTenantTx` enlist) does not matter here — a direct
`CorrelatePayment` integration test persists `paid` correctly either way. The
`FirstInvoiceGenerator` is also exonerated: its `CreateInvoice` is a plain INSERT
(no upsert) guarded by a `(lease, first, period_start)` probe, and only one
invoice row exists for the lease.

## Fix
`updateInvoiceWithPDFInfo` now persists the **metadata column only**, via a new
column-targeted write:
- sqlc `UpdateInvoiceMetadata` (`SET metadata, updated_at, updated_by WHERE
  id+tenant_id`).
- `InvoiceRepository.UpdateInvoiceMetadataOnTx` / `.UpdateMetadata` (leaf, own-tx).
- The service reaches it through a narrow `invoiceMetadataUpdater` type-assertion
  (no change to `domain.InvoiceRepository`, so no mock churn); test mocks fall
  back to the full `Update`.

Because the render never rewrites `status`/`paid_amount`/`outstanding`, a
concurrent settlement can no longer be clobbered — regardless of ordering.

## Regression tests
`internal/modules/financial/integration_tests/invoice_settlement_atomic_test.go`:
- `TestInvoicePDFInfo_MetadataOnly_PreservesSettlement` — settle an invoice, then
  apply `UpdateMetadata` from a stale pre-settlement snapshot → invoice stays
  `paid`/`outstanding=0` and records `pdf_path`.
- `TestInvoiceFullUpdate_StaleSnapshot_ClobbersSettlement` — the counter-proof: a
  full `Update` of the same stale snapshot reverts the invoice to `sent` (the bug
  the fix removes).

## Follow-up (not in this fix)
- The activation gate reads the invoice's settled state via
  `FirstInvoiceStatusReader.FirstInvoiceSettled`; with the clobber gone that
  signal is now reliable. Worth a smoke pass to confirm activation blocks an
  unsettled invoice end-to-end.
