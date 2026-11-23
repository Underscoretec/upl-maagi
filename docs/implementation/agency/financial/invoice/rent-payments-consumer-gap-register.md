# `rent_payments` consumer gap register — pre-re-import audit

**Status:** Audit finding / pre-cutover blocker list. Answers "is every business-logic surface that reads/writes `rental.rent_payments` corrected for invoice-mode leases?" — **No.** IF-7 re-pointed the surfaces it explicitly tracked (R2, R5, R6, R7, R10 + the `LeaseArrearsResolver` primitive), but a sweep found surfaces that were never re-pointed. An invoice-mode lease has **zero** `rent_payments` rows, so any un-guarded reader returns empty/zero and any un-guarded writer lays down a stray row.
**Companion to:** `03-if3-rent-payments-reader-census.md` (the R1–R11 census), `19-decommission.md`, `invoice-first-reimport-runbook.md`.

## Revision History

| Date | Change |
|------|--------|
| 2026-08-23 | Initial register from the pre-re-import sweep. G1/G3/G10 code-verified by hand; others from the sweep, ranked by impact. |

## How to read this

Each gap is a surface still reading/writing `rent_payments` with **no `billing_mode` branch and no invoice-native overlay**. "Impact" = what an invoice-mode lease sees. Decide per gap before the re-import: **fix**, **fence off** (disable the flow for re-imported tenants), or **accept** (known-empty, low harm).

## Blockers — money-moving (decide before re-import)

| # | Surface | File:line | Impact on an invoice-mode lease | Verified |
|---|---|---|---|---|
| **G1** | Move-out settlement — deposit refund deductions | `rental/application/services/settlement_service.go:110` (`addOutstandingPayments` → `paymentRepo.FindByLease`) | Unpaid-rent + late-fee deductions are built only from `rent_payments`, so a tenant who owes back rent (in `financial.invoices`) yields **zero deductions** → agency refunds the **full deposit** while rent is outstanding. Reachable via the termination/settlement endpoint. | ✅ hand-verified |
| **G4** | Owner payout batch — collected rent | `owner/application/services/payment_batch_service.go:331,346` (`rp.paid_amount`/`rp.payment_date` sums) | `TotalRentCollected`=0 for invoice-mode → `NetOwedToOwners` **under-pays owners**. Census R8, dormant (doc 15 — owner `PaymentBatchHandler` not route-registered). **✅ Fenced:** `calculateBatchSummary` now refuses (returns an error + logs) when the tenant has invoice-mode leases, so the dormant path can't silently under-pay if activated. Re-source collected rent from the owner ledger before supporting invoice-mode payouts. | ✅ fenced |

## Blockers — invariant / stray writes

| # | Surface | File:line | Impact | Verified |
|---|---|---|---|---|
| **G10** | `CreateLease` first-payment/deposit row | `rental/application/services/lease_service.go:870` (`paymentRepo.Create(fpRow)`) — gated only on `leaseSettingsResolver != nil`, **not** `billing_mode` | Lease import goes through `CreateLease`; with the flag ON an invoice-mode lease still gets a **stray `first_payment` `rent_payments` row** (only `generatePaymentSchedule` was guarded in IF-10 slice 1). Violates the "zero rows" invariant and double-represents the deposit (row + invoice line). Known-deferred in doc 17 §7. | ✅ hand-verified |

## Renter / agency-facing (empty or wrong, not money-losing)

| # | Surface | File:line | Impact | Verified |
|---|---|---|---|---|
| **G2** | Renter portal — payment history + dashboard | `rental/infrastructure/repositories/renter_portal_repository.go` (history `:826/:904`; summary `:598/:650`; dashboard `:396/:442`; receipts `:1425+`) | Only `TotalOutstanding` was re-pointed. **Fixed:** (G2a) account-summary money fields (current-month due/paid, arrears) re-pointed onto the invoice ledger for invoice-mode leases via `LeaseInvoiceFiguresReader`. (G2b) payment **history list** (`GetRenterPayments`) now sources from invoices via `RenterInvoicePaymentsReader`/`renterInvoicePaymentsAdapter` + `InvoiceRepository.RenterInvoicePayments` (synthetic paid/overdue/partial/pending status, allocation clearance date) **when the renter has zero rent_payments rows** (all-invoice case); a mixed renter keeps the schedule-only history (merge deferred). (G2c) dashboard next/recent-payment cards now source from invoices via `RenterInvoiceDashboardReader` + `InvoiceRepository.RenterNextDueInvoice`/`RenterInvoicePayments` when the schedule path yields none. Receipt links track under G9 (receipt PDF). | ✅ (mixed-renter merge + receipt links via G9 deferred) |
| **G3** | Agency financial summary (KPI) | `rental/application/services/payment_service.go:1505` `GetFinancialSummary`; route `GET /rental/payments/financial-summary` | Collected / outstanding / collection-rate **exclude every invoice-mode lease**. | ✅ route verified |
| **G5** | Agency payment lists — list / overdue / pending / due-range / by-lease | `rent_payment_repository.go:100/111/121/248/346`; routes `GET /rental/payments`, `.../overdue`, `.../pending`, `.../due`, `GET /rental/leases/:id/payments` | Each returned **empty** for invoice-mode leases. **Fixed:** (G5a) `GetPaymentsByLease` routes invoice-mode leases to their invoices (mapped to payment rows) via `LeaseInvoicePaymentsReader`/`invoiceLeasePaymentsAdapter`, billing_mode-gated. (G5b) the four **tenant-wide, paginated** lists (list/overdue/pending/due-range) source from invoices via `TenantInvoicePaymentsReader`/`invoiceTenantPaymentsAdapter` + `InvoiceRepository.AgencyInvoicePayments` **when the tenant has zero rent_payments rows** (the doc-20 default: re-imported, all-invoice tenant — no schedule source, no shadow-invoice trap). A **mixed** tenant (any rent_payments rows) keeps the schedule-only lists; the schedule+invoice merge for mixed tenants is a documented fast-follow. | ✅ (mixed-tenant merge deferred) |
| **G6** | Per-lease payment summary | `lease_service.go:2457` → `rent_payment_repository.go:465`; route `GET /rental/leases/:id/payment-summary` | TotalDue/Paid/Arrears/collection-rate all **0**. | sweep |
| **G7** | Rent reminders (scheduled job) | `rental/application/services/reminder_service.go:154,201` | Invoice-mode renters get **no rent-due and no overdue reminders**. | sweep |
| **G8** | Monthly invoice preview arrears/penalties | `rental/application/services/invoice_preview_service.go:96` | Preview shows **zero arrears** even when invoices are outstanding. | sweep |
| **G9** | Tenant receipt PDF | `documents/.../assemblers/lease_receipt_assembler.go:129` | Fell back to **lease-template** data for invoice-mode instead of the actual invoice/allocation. **Fixed:** for an invoice-mode lease the assembler builds a synthetic RentPayment from the invoice + its allocations (paid = Σ allocations, payment date = latest `applied_at`, method + cheque details from the allocation/payment) via `InvoiceReceiptReader`/`invoiceReceiptReaderAdapter`, reusing the existing `buildTemplateData` — so the receipt shows real billed/paid figures. Covers both entry paths (paymentID = invoice id, and lease+billingMonth). Schedule-mode unchanged. | ✅ |

## Confirmed already invoice-aware (no action)

R2 (`rent_payment_query.go` `BillingMode` filter), R5 (`rental_invoice_assembler` invoice-arrears branch), R6 (`owner_statement_aggregator` invoice reader), R7 (`GetOwnerAnalytics` billing_mode split; `GetAnnualStatement` via the aggregator-overwrite service path), R10 (`renter_balances_aggregator` schedule/invoice merge), R11 (`SumOwnerRentalIncomeByPeriod` — no live callers), and the `LeaseArrearsResolver` primitive. Writers W1 (schedule generator, guarded), W2 (invoice-native import writes none; schedule feeder billing_mode-gated), W3/W4 (no-op for invoice-mode). See the sweep for guard line numbers.

## Status — all gaps resolved before the re-import

1. **G1 + G10** (money/invariant blockers) — ✅ fixed. G1 re-sources move-out deductions from invoices; G10 `billing_mode`-guards the first-payment row.
2. **G4** (owner payout batch) — ✅ fenced. Refuses to run against a tenant with invoice-mode leases until the collected-rent source is moved off `rent_payments`; the path stays unwired.
3. **G2 (a/b/c) / G3 / G5 (a/b) / G6 / G7 / G8 / G9** — ✅ fixed. Every agency/renter read surface now routes to the invoice ledger for invoice-mode leases (billing_mode-gated; byte-identical no-op with the flag OFF).
4. **Remaining (intentional fast-follow):** the schedule+invoice **merge for mixed tenants/renters** on the tenant-wide agency lists (G5b), renter history (G2b), and dashboard cards (G2c). The re-import target is all-invoice, so this does not block it — a mixed tenant keeps today's schedule-only lists until the merge ships. Tracked in doc 20 §4.

The re-import verification (runbook §5) will show `rent_payments`=0; with every surface above now invoice-aware, that no longer reads as "tenant owes nothing."
