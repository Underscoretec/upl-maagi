# IF-11 — remaining read-surface re-sourcing (G2 / G5 / G9)

**Status:** Design proposal (implementation to follow). Closes the last three gaps in the [`rent-payments-consumer-gap-register.md`](../../../implementation/agency/financial/invoice/rent-payments-consumer-gap-register.md): the invoice-native **read rebuilds** that couldn't be handled by the per-lease/per-tenant overlays already shipped (G1/G3/G6/G7/G8/G10 + the G4 fence). Unlike those, these surfaces return **lists / documents**, not scalars, so they need new invoice-native reads, not a re-point.
**Relates to:** `19-decommission.md`, the gap register, `13`/`14`/`15` (owner/reporting re-sourcing patterns), `10-target-accounting-model.md`.

## Revision History

| Date | Change |
|------|--------|
| 2026-08-23 | Initial design for G2 (renter portal), G5 (agency payment lists), G9 (receipt PDF). |
| 2026-08-23 | G5 shipped: G5a (per-lease) + G5b (tenant-wide lists). Open pagination decision resolved — tenant-wide lists source from invoices when the tenant has zero rent_payments rows (all-invoice / re-import case); mixed-tenant schedule+invoice merge deferred as a documented fast-follow. |
| 2026-08-25 | Updated the cross-module boundary reference: the bootstrap wiring file `if7_arrears_wiring.go` was renamed to `cmd/api/bootstrap/modules/financial_invoice_adapters.go`. |

## 1. The shared model mapping

Every legacy surface here shows **schedule rows** (`rental.rent_payments`). The invoice-native equivalents:

| Legacy concept (rent_payments) | Invoice-native source |
|---|---|
| a scheduled period row | a **`financial.invoices`** row (`period_start`/`period_end`, `total_amount`, `outstanding_amount`, `status`) |
| amount due / paid on that row | invoice `total_amount` / (`total − outstanding`) = Σ its `payment_allocations` |
| a payment the renter made | a **`financial.payments`** row (provider=`manual`) + its `payment_allocations` |
| overdue / pending status | invoice `status` + `due_date` vs today + `outstanding > 0` |

So each list surface maps **invoices → the existing DTO** (`RenterPayment` / `PaymentResponse`), filling the DTO's amount/paid/status/due-date fields from the invoice (+ allocations for the paid detail).

## 2. Shared principles (consistent with G1/G3/G6/G7)

- **Per-lease `billing_mode` routing.** Invoice-mode leases read invoices; schedule-mode read `rent_payments`. Tenant-wide list surfaces (G5 list/overdue/pending, G2 history) **combine** both — schedule rows (which exist only for schedule-mode leases) + invoice rows **restricted to invoice-mode leases** (`JOIN rental.leases WHERE billing_mode='invoice'`) so schedule-mode leases' dual-run **shadow invoices are never double-listed** (the trap fixed in G3/G7).
- **Cross-module boundary:** rental/documents define narrow ports; bootstrap wires financial `InvoiceRepository`/`PaymentAllocationRepository` adapters (the established IF-7 pattern; reuse `cmd/api/bootstrap/modules/financial_invoice_adapters.go`, formerly `if7_arrears_wiring.go`).
- **Flag/`billing_mode`-gated, nil-safe:** with the flag OFF (no invoice-mode leases) every surface is byte-identical to today.
- **Reuse existing financial readers:** `InvoiceRepository.GetByLease` / `GetByClient` / `GetByStatus` / `GetOverdueInvoices` / `GetByDateRange` (all paginated) + `PaymentAllocationRepository.FindByInvoice`. Add only what's missing (a client/tenant payments+allocations list for G2 history).

## 3. G2 — renter portal (largest; split into sub-slices)

`RenterLeaseInfo` doesn't carry `billing_mode` today — **plumb it through** the dashboard/leases queries first (prerequisite for routing).

- **G2a — dashboard account-summary money.** Extend the existing `repointOutstanding` overlay (already re-points `TotalOutstanding`) to also re-point `CurrentMonthDue` / `CurrentMonthPaid` / `TotalArrears` / `ArrearsCount` for invoice-mode leases, using the per-lease figures reader (`OwnerStatementFiguresForLease`, already wired for G6). Additive over the schedule SQL (invoice-mode leases contribute 0 there). *Smallest, highest-value — the numbers the renter sees.*
- **G2b — payment history list** (`GetRenterPayments`). Build the list from the renter's invoices (`GetByClient`, paginated) mapped to `RenterPayment` (period, amount, paid=Σ allocations, status). For a mixed renter, merge with the schedule-mode rows. New financial read may be needed for the paid detail (allocations by client).
- **G2c — dashboard next/recent + documents.** Next payment = next due invoice; recent = recent allocations. Document receipt-links (`JOIN rent_payments`) re-keyed to invoice/allocation ids — or accept as a documents-module follow-up (receipts regenerate on demand).

Sub-slices ship independently; G2a first.

## 4. G5 — agency payment lists

`PaymentService.ListPayments` / `GetOverduePayments` / `GetPendingPayments` / `GetPaymentsByLease` / `GetPaymentsDueInRange` → add invoice-native results for invoice-mode leases, combined with the schedule rows:

| Method | Invoice source |
|---|---|
| `GetPaymentsByLease` | `InvoiceRepository.GetByLease` (per-lease → route by `billing_mode`) |
| `GetOverduePayments` | `GetOverdueInvoices` (invoice-mode leases only) |
| `GetPendingPayments` | invoices with `outstanding>0`, `due_date>=today`, invoice-mode leases |
| `GetPaymentsDueInRange` | `GetByDateRange` on `due_date`, invoice-mode leases |
| `ListPayments` | all invoices for invoice-mode leases + schedule rows |

Each maps invoice → `PaymentResponse`/`RentPayment` DTO. Pagination: for mixed tenants, the clean approach is to page each source and merge; for the re-import (all invoice-mode) tenant the schedule side is empty so it's a straight invoice list. **Resolved:** the tenant-wide lists route to invoices only when the tenant has **zero rent_payments rows** (`PaymentService.useInvoiceTenantSource` → `paymentRepo.Count == 0`) — the all-invoice / re-import case, where the schedule source is empty and no schedule-mode shadow invoices exist to double-list. `GetPaymentsByLease` (per-lease) routes on `billing_mode`. A mixed tenant (any rent_payments rows) keeps today's schedule-only lists; the merge-then-page combine for mixed tenants is the deferred fast-follow.

## 5. G9 — tenant receipt PDF

`lease_receipt_assembler` (`FindByLease` → `buildTemplateDataFromLease` fallback when no schedule row matches the month). For an invoice-mode lease, assemble the receipt from the **invoice + its allocations** (the actual billed period + payments), not the lease template. Route by `billing_mode`; add an invoice-arrears/figures reader port to the assembler (mirrors the already-shipped `rental_invoice_assembler` R5 pattern). Nil-safe fallback preserved.

## 6. Slice plan & order

1. **G2a** — renter dashboard/account-summary money re-point (+ `billing_mode` plumbed into `RenterLeaseInfo`).
2. **G5** — agency payment lists (per-lease + overdue/pending/due-range/list).
3. **G2b** — renter payment-history list.
4. **G9** — receipt PDF from invoice + allocations.
5. **G2c** — renter dashboard next/recent + document receipt-links.

Each is its own verified PR (`billing_mode`-gated, tested), following the established port+adapter pattern. Order is by user impact and by building the shared invoice→DTO mappers early (G2a/G5) for reuse.

## 7. Non-goals / notes

- No schema changes expected (all reads); any new financial query is a reporting read (RLS via tenant_id), like `InvoiceModeTenantTotalsForPeriod`.
- Pagination for mixed schedule+invoice tenants is the main open question (§4) — resolve per surface, defaulting to the re-import (all-invoice) case.
- These are read-empty/display gaps (no money corruption), so they can land after the re-import if needed — but the register isn't closed until they do.
