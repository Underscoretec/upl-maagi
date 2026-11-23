# IF-3 — `rental.rent_payments` reader census

**Status:** Complete (census). Read-only discovery — the input to **IF-7** (re-point reads onto `invoices` + `payment_allocations`) and the cutover/decommission gates (IF-10 stops writes, IF-11 removes the table). No code changes.

**What this is:** every surface that **reads** `rental.rent_payments` today, so IF-7 can re-point each one and prove a *before → after* count of `0` business reads. Writers are listed separately — they are retired by IF-10/IF-11, not re-pointed.

## Revision History

| Date | Change |
|------|--------|
| 2026-08-19 | Initial census. Enumerated read + write surfaces across rental / documents / owner / reporting / financial via `grep -rn 'rental\.rent_payments\|RentPayment'`. |

## How the count is taken

```bash
# Business reads of rent_payments (excludes tests, the GORM model TableName,
# RLS/table-list plumbing, and writers). Re-run after each IF-7 slice; the goal
# is this list going to empty (only writers remain until IF-10).
grep -rnE "rental\.rent_payments|RentPaymentRepository" --include='*.go' internal/ \
  | grep -vE "_test\.go|TableName|integration_test_setup|tenant_service.go"
```

Baseline (2026-08-19): **~11 read surfaces** across 5 modules (below). Writers: 4.

---

## Read surfaces (IF-7 must re-point → invoices + allocations)

### A. Rental — renter-facing

| # | Surface | File (approx lines) | Reads / produces | IF-7 target |
|---|---------|---------------------|------------------|-------------|
| R1 | **RentPayment repository** (core read API) | `rental/infrastructure/repositories/rent_payment_repository.go` — `FindOverduePayments` (87), criteria list (322), outstanding (424/435), aggregate figures (456), list (710) | The primary query surface over `rent_payments`; consumed by the assembler, portals, reporting | Back with invoices+allocations, or shim the repo to read invoices; **highest-leverage** — many surfaces go through it |
| R2 | **Rent-payment queries** (payment-application UI backing) | `rental/application/queries/rent_payment_query.go` (74, 112, 138) | Payment list/detail for the payment-application UI | invoices + allocations list |
| R3 | **Renter portal repository** | `rental/infrastructure/repositories/renter_portal_repository.go` (396, 442, 650, 849, 904, 1425, 1539, 1576) | Renter portal: payment history, `total_arrears` (amount_due − amount_paid, overdue), upcoming payments, receipt links | invoice outstanding + allocations |
| R4 | **Renter handler** (inline query) | `rental/presentation/handlers/renter_handler.go` (966) | Renter endpoint inline aggregate | via R1/R2 |

### B. Documents — rental invoice / receipt assembly

| # | Surface | File (approx lines) | Reads / produces | IF-7 target |
|---|---------|---------------------|------------------|-------------|
| R5 | **Rental invoice assembler** (`RentalInvoiceAssembler`) | `documents/application/services/assemblers/rental_invoice_assembler.go` (22, 69, 283, 292) | Builds the tenant-facing rent invoice / receipt PDF from `RentPaymentRepository` (payments + overdue). Distinct from `invoice_assembler.go`'s `InvoiceAssembler`, which already works off the `financial.invoices` entity. | Assemble from `invoices` + `payment_allocations` (the invoice entity becomes the tenant-facing document) |

### C. Owner-facing

| # | Surface | File (approx lines) | Reads / produces | IF-7 target |
|---|---------|---------------------|------------------|-------------|
| R6 | **Owner statement service + aggregator** | `owner/application/services/owner_statement_service.go` (113, 938), `owner/application/services/aggregator/owner_statement_aggregator.go` (702) | Owner statements read `rent_payments` directly for collected rent | **⚠ Undesigned — the largest IF-7 open decision** (owner-statement re-sourcing from invoices+allocations+owner ledger). See worklist open design decision #2 |
| R7 | **Owner portal repository** | `owner/infrastructure/repositories/owner_portal_repository.go` (1839, 1903, 2113, 2150, 2189) | Owner portal: rent collected, collection base, per-property statements | owner ledger (rent_collection slice) + invoices |
| R8 | **Owner payout batch** | `owner/application/services/payment_batch_service.go` (331, 346) | `TotalRentCollected`, `TotalProperties` for payout waves | owner ledger (collected balance) |
| R9 | **Owner handler** (inline query) | `owner/presentation/handlers/owner_handler.go` (1069) | Owner endpoint inline aggregate | via R7 |

### D. Reporting / KPI

| # | Surface | File (approx lines) | Reads / produces | IF-7 target |
|---|---------|---------------------|------------------|-------------|
| R10 | **Reporting aggregators** | `reporting/application/services/aggregators/renter_balances_aggregator.go` (99), `reporting/domain/agency_rollup.go` (239), `reporting/application/services/aggregators/runner.go` (25) | Renter-balances aggregate + agency rollup source; feeds `kpi_tracker_service.go` | invoices + allocations (or the reconciliation-backed balances) |

### E. Financial

| # | Surface | File (approx lines) | Reads / produces | IF-7 target |
|---|---------|---------------------|------------------|-------------|
| R11 | **Owner rental-income sum** | `financial/infrastructure/repositories/ledger_repository.go` (495 — `SumOwnerRentalIncomeByPeriod`) | Owner statement income-by-period | owner ledger rent-collection entries (already ledger-native elsewhere) |

---

## Write surfaces (NOT re-pointed — retired by IF-10 / IF-11)

| # | Writer | File | Fate |
|---|--------|------|------|
| W1 | Schedule generator (`generatePaymentSchedule`) | rental lease activation / schedule service | **IF-10** stops it for new leases |
| W2 | Import processors (`write_rent_payments`) | lease/legacy import processors | **IF-10** sets `write_rent_payments=false` |
| W3 | Status update | `rental/infrastructure/repositories/rent_payment_repository.go` (430 — `UPDATE rental.rent_payments`) | retired with the schedule feeder |
| W4 | Payment link-back | `financial/infrastructure/events/payment_received_event_handler.go` (387–391 — `UPDATE rent_payments SET payment_id`) | retired once payments settle invoices (IF-8) not schedule rows |

## Non-business references (ignore in the count)

- `tenant/application/services/tenant_service.go` (810) — RLS/table-list plumbing.
- `rental/infrastructure/repositories/integration_test_setup.go` (138, 154) — test RLS setup.
- `rental/domain/rent_payment.go` (725 — `TableName`) — the GORM model itself.
- Assorted doc comments referencing the table.

## Handoff to IF-7

Sequence the re-point by leverage: **R1 first** (the shared repo funnels R3/R4/R5/parts of reporting), then the rental invoice assembler (R5), then reporting (R10), then the owner cluster (R6–R9, R11) — which is gated on resolving the **owner-statement re-sourcing** design decision. Each slice keeps legacy leases working via a fallback until IF-10 cutover, and drops this census's read count toward zero.
